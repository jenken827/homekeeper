package pfm

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
)

const (
	connectTTL      = 10 * time.Minute
	connectPollWait = 2 * time.Second
)

var (
	connectHTTPClient = &http.Client{Timeout: 20 * time.Second}
	prefixSegmentRE   = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	connectPollers    sync.Map // userID -> struct{}
)

// BindingView 给前端的绑定状态视图（不返回明文凭据）。
type BindingView struct {
	Connected        bool       `json:"connected"`
	BaseUrl          string     `json:"base_url"`
	Prefix           string     `json:"prefix"`
	PfmUserId        string     `json:"pfm_user_id"`
	PfmUsername      string     `json:"pfm_username"`
	ConnectedAt      *time.Time `json:"connected_at"`
	Pending          bool       `json:"pending"`
	PendingBaseUrl   string     `json:"pending_base_url"`
	PendingPrefix    string     `json:"pending_prefix"`
	ConnectUrl       string     `json:"connect_url"`
	ConnectExpiresAt *time.Time `json:"connect_expires_at"`
	LastError        string     `json:"last_error"`
}

// NormalizeBaseURL 校验用户填写的 PFM 地址，返回去掉尾斜杠的地址。
func NormalizeBaseURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("PFM 地址不能为空")
	}
	if len(raw) > 2048 {
		return "", errors.New("PFM 地址过长")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("PFM 地址格式不对: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", errors.New("PFM 地址必须以 http:// 或 https:// 开头")
	}
	if u.Host == "" {
		return "", errors.New("PFM 地址缺少主机名")
	}
	if u.User != nil {
		return "", errors.New("PFM 地址里不要带用户名密码")
	}
	if u.RawQuery != "" || u.Fragment != "" {
		return "", errors.New("PFM 地址里不要带查询参数或片段")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// NormalizePrefix 校验 PFM 目录前缀：允许空（用用户根目录），否则为安全路径段。
func NormalizePrefix(raw string) (string, error) {
	prefix := strings.Trim(strings.TrimSpace(raw), "/")
	if prefix == "" {
		return "", nil
	}
	if len(prefix) > 255 {
		return "", errors.New("PFM 目录前缀过长")
	}
	for _, seg := range strings.Split(prefix, "/") {
		if seg == "" || seg == "." || seg == ".." || !prefixSegmentRE.MatchString(seg) {
			return "", errors.New("PFM 目录前缀只能由字母、数字、下划线、短横线、点组成，用 / 分层")
		}
	}
	return prefix, nil
}

// StartConnect 向 PFM 登记连接请求，并保存待授权状态。
// 若已有生效绑定，旧凭据在重新授权完成前继续保留。
func StartConnect(userID uint32, baseURL, prefix string) (connectURL string, err error) {
	baseURL, err = NormalizeBaseURL(baseURL)
	if err != nil {
		return "", err
	}
	prefix, err = NormalizePrefix(prefix)
	if err != nil {
		return "", err
	}
	requestID, err := randomConnectToken(32)
	if err != nil {
		return "", err
	}
	pollSecret, err := randomConnectToken(48)
	if err != nil {
		return "", err
	}

	if err := registerConnectRequest(baseURL, requestID, pollSecret, prefix); err != nil {
		return "", err
	}

	row, gerr := db.PfmBindingGetByUser(userID)
	if gerr != nil {
		row = &db.PfmBinding{UserId: userID, Status: BindingPending}
	}
	secretCipher, serr := Seal(pollSecret)
	if serr != nil {
		return "", fmt.Errorf("加密轮询密钥失败: %w", serr)
	}
	expires := time.Now().Add(connectTTL)
	row.PendingBaseUrl = baseURL
	row.PendingPathPrefix = prefix
	row.ConnectRequestId = requestID
	row.ConnectSecretCipher = secretCipher
	row.ConnectExpiresAt = &expires
	row.LastError = ""
	if row.Status != BindingConnected || row.CredentialCipher == "" {
		row.Status = BindingPending
	}
	if err := db.PfmBindingSave(row); err != nil {
		return "", fmt.Errorf("保存 PFM 待授权状态失败: %w", err)
	}
	StartPoller(userID)
	return baseURL + "/connect/homekeeper?request_id=" + url.QueryEscape(requestID), nil
}

// EnsurePolling 检查该用户是否有待授权请求；有则恢复轮询（服务重启/页面刷新后使用）。
func EnsurePolling(userID uint32) {
	row, err := db.PfmBindingGetByUser(userID)
	if err != nil || row.ConnectRequestId == "" || row.ConnectSecretCipher == "" {
		return
	}
	if row.ConnectExpiresAt != nil && time.Now().After(*row.ConnectExpiresAt) {
		expirePending(userID)
		return
	}
	StartPoller(userID)
}

// ResumePending 启动时恢复所有未完成的授权轮询。
func ResumePending() {
	rows, err := db.PfmBindingListPending()
	if err != nil {
		llog.L().Warnf("list pending PFM connect requests failed: %v", err)
		return
	}
	for _, row := range rows {
		EnsurePolling(row.UserId)
	}
}

// StartPoller 为该用户启动后台轮询（同一用户不会重复启动）。
func StartPoller(userID uint32) {
	if _, loaded := connectPollers.LoadOrStore(userID, struct{}{}); loaded {
		return
	}
	go func() {
		defer connectPollers.Delete(userID)
		for {
			row, err := db.PfmBindingGetByUser(userID)
			if err != nil || row.ConnectRequestId == "" || row.ConnectSecretCipher == "" {
				return
			}
			if row.ConnectExpiresAt != nil && time.Now().After(*row.ConnectExpiresAt) {
				expirePending(userID)
				return
			}
			done, perr := PollOnce(userID)
			if done {
				return
			}
			if perr != nil {
				llog.L().Warnf("poll PFM connect status failed: user=%d err=%v", userID, perr)
			}
			time.Sleep(connectPollWait)
		}
	}()
}

// PollOnce 向 PFM 查询一次授权结果；done=true 表示待授权流程已结束（成功/拒绝/过期）。
func PollOnce(userID uint32) (done bool, err error) {
	row, gerr := db.PfmBindingGetByUser(userID)
	if gerr != nil {
		return true, nil
	}
	if row.ConnectRequestId == "" || row.ConnectSecretCipher == "" {
		return true, nil
	}
	if row.ConnectExpiresAt != nil && time.Now().After(*row.ConnectExpiresAt) {
		expirePending(userID)
		return true, nil
	}
	secret, serr := Open(row.ConnectSecretCipher)
	if serr != nil {
		row.LastError = "无法解密 PFM 授权状态，请重新发起连接"
		clearPending(row)
		if row.Status != BindingConnected || row.CredentialCipher == "" {
			row.Status = BindingError
		}
		_ = db.PfmBindingSave(row)
		return true, nil
	}
	statusURL := strings.TrimRight(row.PendingBaseUrl, "/") + "/api/app-connect/status"
	payload, _ := json.Marshal(map[string]string{
		"request_id": row.ConnectRequestId, "poll_secret": secret,
	})
	req, rerr := http.NewRequestWithContext(context.Background(), http.MethodPost, statusURL, bytes.NewReader(payload))
	if rerr != nil {
		return false, rerr
	}
	req.Header.Set("Content-Type", "application/json")
	resp, herr := connectHTTPClient.Do(req)
	if herr != nil {
		return false, herr
	}
	defer func() { _ = resp.Body.Close() }()
	body, rerr := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if rerr != nil {
		return false, rerr
	}
	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("PFM 返回 HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	var st struct {
		Status       string `json:"status"`
		Token        string `json:"token"`
		CredentialID uint32 `json:"credential_id"`
		Prefix       string `json:"prefix"`
		PfmUserID    string `json:"pfm_user_id"`
		PfmUsername  string `json:"pfm_username"`
		Error        string `json:"error"`
	}
	if jerr := json.Unmarshal(body, &st); jerr != nil {
		return false, fmt.Errorf("解析 PFM 状态失败: %w", jerr)
	}
	switch st.Status {
	case "pending":
		return false, nil
	case "approved":
		if strings.TrimSpace(st.Token) == "" {
			return true, errors.New("PFM 已同意但未返回凭据")
		}
		cipher, cerr := Seal(st.Token)
		if cerr != nil {
			return true, fmt.Errorf("加密 PFM 凭据失败: %w", cerr)
		}
		now := time.Now()
		row.BaseUrl = row.PendingBaseUrl
		row.PathPrefix = st.Prefix
		if row.PathPrefix == "" && strings.TrimSpace(st.Prefix) == "" {
			row.PathPrefix = row.PendingPathPrefix
		}
		row.CredentialCipher = cipher
		row.CredentialId = st.CredentialID
		row.PfmUserId = st.PfmUserID
		row.PfmUsername = st.PfmUsername
		row.Status = BindingConnected
		row.ConnectedAt = &now
		clearPending(row)
		if serr := db.PfmBindingSave(row); serr != nil {
			return true, fmt.Errorf("保存 PFM 绑定失败: %w", serr)
		}
		llog.L().Infof("PFM binding connected: user=%d pfm_user=%s prefix=%q", userID, st.PfmUsername, row.PathPrefix)
		return true, nil
	case "denied", "error":
		row.LastError = st.Error
		if row.LastError == "" {
			row.LastError = "PFM 授权失败"
		}
		clearPending(row)
		if row.Status != BindingConnected || row.CredentialCipher == "" {
			row.Status = BindingError
		}
		_ = db.PfmBindingSave(row)
		return true, nil
	case "not_found":
		row.LastError = "PFM 授权请求已失效，请重新发起连接"
		clearPending(row)
		if row.Status != BindingConnected || row.CredentialCipher == "" {
			row.Status = BindingError
		}
		_ = db.PfmBindingSave(row)
		return true, nil
	default:
		return false, fmt.Errorf("PFM 返回未知状态 %q", st.Status)
	}
}

func expirePending(userID uint32) {
	row, err := db.PfmBindingGetByUser(userID)
	if err != nil {
		return
	}
	if row.ConnectRequestId == "" {
		return
	}
	row.LastError = "PFM 授权请求已过期，请重新发起连接"
	clearPending(row)
	if row.Status != BindingConnected || row.CredentialCipher == "" {
		row.Status = BindingError
	}
	_ = db.PfmBindingSave(row)
}

func clearPending(row *db.PfmBinding) {
	row.PendingBaseUrl = ""
	row.PendingPathPrefix = ""
	row.ConnectRequestId = ""
	row.ConnectSecretCipher = ""
	row.ConnectExpiresAt = nil
}

// BindingStatus 返回当前绑定状态（不返回凭据）。
func BindingStatus(userID uint32) BindingView {
	row, err := db.PfmBindingGetByUser(userID)
	if err != nil {
		return BindingView{}
	}
	connected := row.Status == BindingConnected && row.CredentialCipher != ""
	lastError := row.LastError
	if connected {
		if _, openErr := Open(row.CredentialCipher); openErr != nil {
			connected = false
			lastError = "PFM 凭据无法解密，请重新连接"
		}
	}
	v := BindingView{
		Connected:        connected,
		BaseUrl:          row.BaseUrl,
		Prefix:           row.PathPrefix,
		PfmUserId:        row.PfmUserId,
		PfmUsername:      row.PfmUsername,
		ConnectedAt:      row.ConnectedAt,
		Pending:          row.ConnectRequestId != "",
		PendingBaseUrl:   row.PendingBaseUrl,
		PendingPrefix:    row.PendingPathPrefix,
		ConnectExpiresAt: row.ConnectExpiresAt,
		LastError:        lastError,
	}
	if v.Pending {
		v.ConnectUrl = strings.TrimRight(row.PendingBaseUrl, "/") + "/connect/homekeeper?request_id=" + url.QueryEscape(row.ConnectRequestId)
	}
	return v
}

// Disconnect 删除本地绑定。PFM 侧凭据不会自动撤销，需要用户在 PFM 应用凭据页手动撤销。
func Disconnect(userID uint32) error {
	return db.PfmBindingDelete(userID)
}

func registerConnectRequest(baseURL, requestID, pollSecret, prefix string) error {
	payload, _ := json.Marshal(map[string]string{
		"client_id": "homekeeper", "request_id": requestID, "poll_secret": pollSecret, "prefix": prefix,
	})
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost,
		strings.TrimRight(baseURL, "/")+"/api/app-connect/request", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := connectHTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("无法连接 PFM: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if resp.StatusCode != http.StatusOK {
		var e struct {
			Error string `json:"error"`
		}
		_ = json.Unmarshal(body, &e)
		if e.Error != "" {
			return fmt.Errorf("PFM 拒绝连接请求: %s", e.Error)
		}
		return fmt.Errorf("PFM 返回 HTTP %d", resp.StatusCode)
	}
	return nil
}

func randomConnectToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
