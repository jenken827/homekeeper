package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/auth"
	"jenken827.com/jenken827/homekeeper/internal/config"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/internal/oidcflow"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

func oidcBool(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func oidcAllowed(claims *oidcflow.Claims) bool {
	cfg := config.GetConfig()
	if cfg == nil || len(cfg.Auth.OIDC.AllowedGroups) == 0 {
		return true
	}
	allow := make(map[string]bool, len(cfg.Auth.OIDC.AllowedGroups))
	for _, g := range cfg.Auth.OIDC.AllowedGroups {
		allow[strings.TrimSpace(g)] = true
	}
	for _, g := range claims.Groups {
		if allow[g] {
			return true
		}
	}
	return false
}

func oidcLocalUsername(claims *oidcflow.Claims) string {
	u := strings.TrimSpace(claims.Username)
	if usernamePattern.MatchString(u) {
		return u
	}
	var b strings.Builder
	for _, r := range claims.Subject {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	s := b.String()
	if len(s) > 12 {
		s = s[:12]
	}
	if len(s) < 3 {
		s = fmt.Sprintf("%s%03d", s, len(claims.Subject))
	}
	return "oidc_" + s
}

// OIDCResolveUser 按 OIDC 身份找到本地用户：已绑定直接返回；首次登录按配置
// 自动关联同名本地用户或创建本地用户，并写入 user_oidc_identities。
func OIDCResolveUser(ctx context.Context, claims *oidcflow.Claims) (*entity.UserORM, *models.Err) {
	if claims == nil || claims.Subject == "" {
		return nil, &models.Err{E: errors.New("OIDC 身份信息缺失"), C: native.RespCode_PARAMS_ERROR}
	}
	if !oidcAllowed(claims) {
		return nil, &models.Err{E: errors.New("当前 Authentik 账号不在允许登录的组内"), C: native.RespCode_PERMISSION_DENIED}
	}

	if ident, err := db.OIDCIdentityGet(claims.Issuer, claims.Subject); err == nil {
		id, perr := strconv.ParseUint(ident.UserId, 10, 32)
		if perr != nil {
			return nil, &models.Err{E: errors.New("OIDC 绑定的本地用户 ID 不合法"), C: native.RespCode_INTERNAL_ERROR}
		}
		u, gerr := db.UserGetById(uint32(id))
		if gerr != nil {
			return nil, &models.Err{E: errors.New("OIDC 绑定的本地用户不存在"), C: native.RespCode_NOT_FOUND}
		}
		if u.Disabled != nil && *u.Disabled {
			return nil, &models.Err{E: errors.New("该用户已停用"), C: native.RespCode_PERMISSION_DENIED}
		}
		return u, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &models.Err{E: fmt.Errorf("查询 OIDC 绑定失败: %w", err), C: native.RespCode_DB_ERROR}
	}

	cfg := config.GetConfig()
	username := oidcLocalUsername(claims)
	u, err := db.UserGetByUsername(username)
	if err == nil {
		if u.Disabled != nil && *u.Disabled {
			return nil, &models.Err{E: errors.New("该用户已停用"), C: native.RespCode_PERMISSION_DENIED}
		}
		userID := strconv.FormatUint(uint64(derefUint32(u.Id)), 10)
		// 已绑定到该 issuer 下别的 subject：拒绝覆盖，避免两个 Authentik 账号抢同一本地号。
		if existing, ierr := db.OIDCIdentityGetByUser(userID, claims.Issuer); ierr == nil {
			return nil, &models.Err{
				E: fmt.Errorf("本地用户 %s 已绑定其他 Authentik 账号（%s），请联系管理员处理", username, existing.Subject),
				C: native.RespCode_ALREADY_EXISTS,
			}
		} else if !errors.Is(ierr, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: fmt.Errorf("查询 OIDC 绑定失败: %w", ierr), C: native.RespCode_DB_ERROR}
		}
		if !oidcBool(cfg.Auth.OIDC.LinkExistingByUsername, true) {
			return nil, &models.Err{
				E: fmt.Errorf("本地已存在同名用户 %s，但未开启按用户名关联；请管理员先在后台绑定 OIDC 身份", username),
				C: native.RespCode_PERMISSION_DENIED,
			}
		}
		if err := db.OIDCIdentityCreate(&db.OIDCIdentity{
			UserId: userID, Issuer: claims.Issuer, Subject: claims.Subject,
		}); err != nil {
			return nil, &models.Err{E: fmt.Errorf("保存 OIDC 绑定失败: %w", err), C: native.RespCode_DB_ERROR}
		}
		return u, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, &models.Err{E: fmt.Errorf("查询本地用户失败: %w", err), C: native.RespCode_DB_ERROR}
	}

	if !oidcBool(cfg.Auth.OIDC.AutoCreateUsers, true) {
		return nil, &models.Err{
			E: fmt.Errorf("本地不存在 OIDC 用户 %s，且未开启自动创建；请联系管理员", username),
			C: native.RespCode_PERMISSION_DENIED,
		}
	}

	nickname := strings.TrimSpace(claims.Name)
	if nickname == "" {
		nickname = username
	}
	disabled := false
	orm := &entity.UserORM{
		Username:     &username,
		PasswordHash: strPtrValue(""), // 无本地密码；本地登录关闭后不可用
		Nickname:     &nickname,
		Disabled:     &disabled,
	}
	if claims.Email != "" {
		email := claims.Email
		orm.Email = &email
	}
	if err := db.UserCreate(orm); err != nil {
		return nil, &models.Err{E: fmt.Errorf("创建本地用户失败: %w", err), C: native.RespCode_DB_ERROR}
	}
	userID := strconv.FormatUint(uint64(derefUint32(orm.Id)), 10)
	if err := db.OIDCIdentityCreate(&db.OIDCIdentity{
		UserId: userID, Issuer: claims.Issuer, Subject: claims.Subject,
	}); err != nil {
		// 并发登录时另一个请求可能已建好绑定：回查后复用，否则报错。
		if ident, gerr := db.OIDCIdentityGet(claims.Issuer, claims.Subject); gerr == nil {
			if id, perr := strconv.ParseUint(ident.UserId, 10, 32); perr == nil {
				if got, uerr := db.UserGetById(uint32(id)); uerr == nil {
					return got, nil
				}
			}
		}
		return nil, &models.Err{E: fmt.Errorf("保存 OIDC 绑定失败: %w", err), C: native.RespCode_DB_ERROR}
	}
	return orm, nil
}

// OIDCLogin 完成 OIDC 回调后的用户解析并签发本地 JWT。
func OIDCLogin(ctx context.Context, claims *oidcflow.Claims) (token string, expiresAt int64, user *entity.UserORM, err *models.Err) {
	u, e := OIDCResolveUser(ctx, claims)
	if e != nil {
		return "", 0, nil, e
	}
	token, expiresAt, gerr := auth.GenerateToken(derefUint32(u.Id), derefStr(u.Username), derefUint32(u.TokenVersion))
	if gerr != nil {
		return "", 0, nil, &models.Err{E: gerr, C: native.RespCode_INTERNAL_ERROR}
	}
	return token, expiresAt, u, nil
}
