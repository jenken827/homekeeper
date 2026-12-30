// Package pfm 把 PFM 接成 homekeeper 的附件文件后端。
//
// 定位：附件字节存到 PFM（按内容 BLAKE3 去重），homekeeper 的 attachments 表只留
// pfm_file_id 与状态；于是「记账小票」与「相册自动备份」里的同一张图在物理上只有一份。
//
// 绑定方式（一人一凭据）：用户在界面填写 PFM 地址/目录前缀并完成 PFM 授权后，凭据加密
// 存进 pfm_bindings。凭据只能操作它在 PFM 里绑定的那棵子树，所以即使 homekeeper 被攻破，
// 攻击者拿到的也只是该用户在 PFM 上那个命名空间（看不见相册、也签不出新凭据）。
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

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
)

// 附件在 PFM 侧的状态（写进 attachments.pfm_state）
const (
	// StateLocal 只落本地（没绑定 PFM 或上传失败回退）
	StateLocal = "local"
	// StatePending 想存 PFM 但失败了（本地有副本，等下次读取时自愈）
	StatePending = "pending"
	// StateStored 字节在 PFM（本地没有副本）
	StateStored = "stored"
)

// maxResponseBytes 单次取字节的上限：与附件上限同量级，防坏响应打爆内存
const maxResponseBytes = 32 << 20

// Binding 状态值（pfm_bindings.status）
const (
	BindingPending   = "pending"
	BindingConnected = "connected"
	BindingError     = "error"
)

const requestTimeout = 60 * time.Second

func bindingForUser(userID string) (*db.PfmBinding, string, error) {
	id, err := strconv.ParseUint(strings.TrimSpace(userID), 10, 32)
	if err != nil {
		return nil, "", fmt.Errorf("invalid user id %q", userID)
	}
	b, err := db.PfmBindingGetByUser(uint32(id))
	if err != nil {
		return nil, "", fmt.Errorf("用户 %s 没有绑定 PFM", userID)
	}
	token, err := Open(b.CredentialCipher)
	if err != nil {
		return nil, "", fmt.Errorf("解密 PFM 凭据失败: %w", err)
	}
	return b, token, nil
}

// EnabledFor 该用户当前是否已连接 PFM（有生效凭据）
func EnabledFor(userID string) bool {
	b, token, err := bindingForUser(userID)
	return err == nil && b.Status == BindingConnected && strings.TrimSpace(token) != ""
}

// clientFor 为某个用户构造 SDK 客户端（创建是纯内存操作，无需缓存）
func clientFor(userID string) (*client.Client, *db.PfmBinding, error) {
	b, token, err := bindingForUser(userID)
	if err != nil {
		return nil, nil, err
	}
	baseURL := strings.TrimRight(strings.TrimSpace(b.BaseUrl), "/")
	if b.Status != BindingConnected || baseURL == "" || token == "" {
		return nil, nil, fmt.Errorf("用户 %s 的 PFM 连接尚未生效", userID)
	}
	c, err := client.New(client.Config{
		BaseURL:    baseURL,
		Token:      token,
		UserAgent:  "homekeeper",
		HTTPClient: &http.Client{Timeout: requestTimeout},
	})
	if err != nil {
		return nil, nil, err
	}
	return c, b, nil
}

// namespaceDir 是 PFM 应用凭据根下的目录（YYYY/MM）。
// 授权时 PFM 会把凭据根绑定到用户填写的目录前缀；这里不能再重复拼前缀。
func namespaceDir(now time.Time) string {
	return now.Format("2006/01")
}

// Upload 上传一份字节，返回 PFM 的 file_id。
//
// 幂等性靠调用方给的文件名（内容 hash 派生）：同名同 hash 在 PFM 侧走秒传，
// 重试不会产生重复记录。
func Upload(ctx context.Context, userID, fileName string, data []byte) (string, error) {
	c, _, err := clientFor(userID)
	if err != nil {
		return "", err
	}
	dir, err := c.EnsureDir(ctx, namespaceDir(time.Now()))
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
	c, _, err := clientFor(userID)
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
