package mcp

import (
	"strings"
	"time"

	"jenken827.com/jenken827/money-tracker/globals"
	"jenken827.com/jenken827/money-tracker/internal/config"
)

// 缺省值
const (
	// DefaultPath 端点路径
	DefaultPath = "/mcp"
	// DefaultCallTimeoutSeconds 单次工具调用超时（秒）
	DefaultCallTimeoutSeconds = 30
	// DefaultTokenRatePerMinute 每个令牌每分钟的调用上限
	DefaultTokenRatePerMinute = 120
)

// Settings MCP 服务的运行时参数。
//
// 配置里的缺省与越界在这里统一收敛一次，运行期只认这份值，
// 避免每个工具各写一遍「如果没配就用默认」。
type Settings struct {
	// AllowWrite 是否允许写工具（还要令牌的 allow_write 也打开）
	AllowWrite bool
	// AllowOrigins 允许的浏览器 Origin（防 DNS rebinding）；空 = 不校验
	AllowOrigins []string
	// CallTimeout 单次工具调用超时
	CallTimeout time.Duration
	// TokenPerMin 每个令牌每分钟的调用上限
	TokenPerMin int
	// Version 宿主版本（serverInfo 用）
	Version string
}

// LoadSettings 从全局配置构造运行时参数
func LoadSettings() Settings {
	cfg := config.GetConfig()
	mc := cfg.Mcp

	timeoutSeconds := mc.CallTimeoutSeconds
	if timeoutSeconds <= 0 {
		timeoutSeconds = DefaultCallTimeoutSeconds
	}

	perMinute := mc.TokenRatePerMinute
	if perMinute <= 0 {
		perMinute = DefaultTokenRatePerMinute
	}

	return Settings{
		AllowWrite:   mc.AllowWrite,
		AllowOrigins: mc.AllowOrigins,
		CallTimeout:  time.Duration(timeoutSeconds) * time.Second,
		TokenPerMin:  perMinute,
		Version:      globals.Version,
	}
}

// EndpointPath 端点路径（缺省 /mcp，统一补前导斜杠、去尾斜杠）
func EndpointPath() string {
	path := strings.TrimSpace(config.GetConfig().Mcp.Path)
	if path == "" {
		return DefaultPath
	}
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	path = strings.TrimRight(path, "/")
	if path == "" {
		return DefaultPath
	}
	return path
}

// EffectiveWrite 有效写权限 = 宿主配置开关 且 令牌开关
func (s Settings) EffectiveWrite(principal *Principal) bool {
	return s.AllowWrite && principal != nil && principal.AllowWrite
}
