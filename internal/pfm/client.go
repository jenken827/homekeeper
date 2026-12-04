// Package pfm 把 PFM 接成 homekeeper 的附件文件后端。
//
// 定位：附件字节存到 PFM（按内容 BLAKE3 去重），homekeeper 的 attachments 表只留
// pfm_file_id 与状态；于是「记账小票」与「相册自动备份」里的同一张图在物理上只有一份。
//
// 绑定方式（一人一凭据）：config 的 `pfm.users` 是「homekeeper 用户名 → PFM 应用凭据」。
// 凭据只能操作它在 PFM 里绑定的那棵子树，所以即使 homekeeper 被攻破，攻击者拿到的
// 也只是该用户在 PFM 上那个命名空间（看不见相册、也签不出新凭据）。
package pfm

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jenken827/pfm-proto/client"

	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
)

// 附件在 PFM 侧的状态（写进 attachments.pfm_state）
const (
	// StateLocal 只落本地（没配 PFM 或显式关掉）
	StateLocal = "local"
	// StatePending 想存 PFM 但失败了（本地有副本，等下次读取时自愈）
	StatePending = "pending"
	// StateStored 字节在 PFM（本地没有副本）
	StateStored = "stored"
)

// maxResponseBytes 单次取字节的上限：与附件上限同量级，防坏响应打爆内存
const maxResponseBytes = 32 << 20

// Enabled 总开关：配置里开启且填了地址
func Enabled() bool {
	cfg := config.GetConfig()
	if cfg == nil || !cfg.Pfm.Enabled || strings.TrimSpace(cfg.Pfm.BaseURL) == "" {
		return false
	}
	return Mode() != "off"
}

// Mode 归一化的模式：auto（默认）/ require / off
func Mode() string {
	cfg := config.GetConfig()
	if cfg == nil {
		return "off"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Pfm.Mode)) {
	case "require":
		return "require"
	case "off":
		return "off"
	default:
		return "auto"
	}
}

// TokenFor 取某个用户绑定的 PFM 凭据（attachments.user_id 是数字 id 的字符串）
func TokenFor(userID string) (string, bool) {
	cfg := config.GetConfig()
	if cfg == nil || len(cfg.Pfm.Users) == 0 {
		return "", false
	}
	id, err := strconv.ParseUint(strings.TrimSpace(userID), 10, 32)
	if err != nil {
		return "", false
	}
	user, err := db.UserGetById(uint32(id))
	if err != nil || user == nil || user.Username == nil {
		return "", false
	}
	token := strings.TrimSpace(cfg.Pfm.Users[*user.Username])
	if token == "" {
		return "", false
	}
	return token, true
}

// EnabledFor 该用户当前是否走 PFM
func EnabledFor(userID string) bool {
	if !Enabled() {
		return false
	}
	_, ok := TokenFor(userID)
	return ok
}

// clientFor 为某个用户构造 SDK 客户端（创建是纯内存操作，无需缓存）
func clientFor(userID string) (*client.Client, error) {
	cfg := config.GetConfig()
	token, ok := TokenFor(userID)
	if !ok {
		return nil, fmt.Errorf("用户 %s 没有绑定 PFM 凭据", userID)
	}
	timeout := time.Duration(cfg.Pfm.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 60 * time.Second
	}
	return client.New(client.Config{
		BaseURL:    cfg.Pfm.BaseURL,
		Token:      token,
		UserAgent:  "homekeeper",
		HTTPClient: &http.Client{Timeout: timeout},
	})
}

// NamespaceDir PFM 命名空间根下的目录（prefix/YYYY/MM；prefix 为空时就是 YYYY/MM）。
//
// 每个用户有独立的 PFM 凭据与命名空间根，所以这里不用再按用户分目录。
func NamespaceDir(now time.Time) string {
	prefix := strings.Trim(config.GetConfig().Pfm.PathPrefix, "/")
	month := now.Format("2006/01")
	// 前缀留空表示"直接用命名空间根"（凭据已经绑了一棵子树时不用再套一层同名目录）
	if prefix == "" {
		return month
	}
	return prefix + "/" + month
}

// Upload 上传一份字节，返回 PFM 的 file_id。
//
// 幂等性靠调用方给的文件名（内容 hash 派生）：同名同 hash 在 PFM 侧走秒传，
// 重试不会产生重复记录。
func Upload(ctx context.Context, userID, fileName string, data []byte) (string, error) {
	c, err := clientFor(userID)
	if err != nil {
		return "", err
	}
	dir, err := c.EnsureDir(ctx, NamespaceDir(time.Now()))
	if err != nil {
		return "", fmt.Errorf("确保 PFM 目录失败: %w", err)
	}
	up, err := c.Upload(ctx, client.UploadInput{ParentID: dir, Name: fileName, Data: data})
	if err != nil {
		return "", fmt.Errorf("上传到 PFM 失败: %w", err)
	}
	if up.FileID == "" {
		return "", fmt.Errorf("PFM 未返回 file_id")
	}
	llog.L().Infof("attachment stored to pfm: user=%s file_id=%s size=%d dedup=%v",
		userID, up.FileID, len(data), up.Exists)
	return up.FileID, nil
}

// Load 从 PFM 取字节（thumb=true 取缩略图档，mime 由调用方按附件行决定）
func Load(ctx context.Context, userID, fileID string, thumb bool) ([]byte, error) {
	c, err := clientFor(userID)
	if err != nil {
		return nil, err
	}
	opt := client.ContentOptions{}
	if thumb {
		opt.Thumb = "large"
	} else {
		opt.Original = true
	}
	body, _, err := c.Content(ctx, fileID, opt)
	if err != nil {
		return nil, err
	}
	defer func() { _ = body.Close() }()
	data, err := io.ReadAll(io.LimitReader(body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("读取 PFM 响应失败: %w", err)
	}
	return data, nil
}

// Hash 内容指纹（BLAKE3 十六进制），PFM 秒传与去重都用它
func Hash(data []byte) string { return client.HashBLAKE3(data) }
