package agent

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

// defaultUserAgent 标识本应用，避免使用 Go 默认的 Go-http-client。
const defaultUserAgent = "money-tracker/1.0"

// NewSessionID 生成一个会话 ID（同一轮对话内复用，便于服务端路由与缓存）。
func NewSessionID() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err == nil {
		return "mt-" + hex.EncodeToString(buf[:])
	}
	return "mt-" + time.Now().UTC().Format("20060102150405.000000000")
}

// isOpenCode 判断是否 OpenCode 系列提供商（Go / Console）。
func isOpenCode(cfg Config) bool {
	if strings.HasPrefix(strings.ToLower(cfg.Provider), "opencode") {
		return true
	}
	return strings.Contains(strings.ToLower(cfg.BaseURL), "opencode.ai")
}

// applyRequestHeaders 写入提供商要求的固定头与会话头。
func applyRequestHeaders(req *http.Request, cfg Config) {
	if req.Header.Get("User-Agent") == "" {
		req.Header.Set("User-Agent", defaultUserAgent)
	}
	for key, value := range cfg.Headers {
		if key == "" || value == "" {
			continue
		}
		req.Header.Set(key, value)
	}
	if isOpenCode(cfg) && cfg.SessionID != "" {
		// OpenCode 要求每次对话稳定发送，用于路由与 prompt caching。
		req.Header.Set("x-opencode-session", cfg.SessionID)
	}
}
