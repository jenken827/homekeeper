package auth

import "jenken827.com/jenken827/homekeeper/internal/config"

// LocalLoginEnabled 是否允许本地密码登录。
//
// 配置显式指定时以配置为准；否则启用 OIDC 后默认关闭普通用户本地登录，
// 只保留 CLI 建号/重置/诊断能力作为故障时的应急手段。
func LocalLoginEnabled() bool {
	cfg := config.GetConfig()
	if cfg == nil {
		return true
	}
	if cfg.Auth.LocalLoginEnabled != nil {
		return *cfg.Auth.LocalLoginEnabled
	}
	return !cfg.Auth.OIDC.Enabled
}

// OIDCEnabled 是否启用 Authentik/OIDC 登录
func OIDCEnabled() bool {
	cfg := config.GetConfig()
	return cfg != nil && cfg.Auth.OIDC.Enabled
}
