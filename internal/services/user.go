package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"jenken827.com/jenken827/money-tracker/internal/auth"
	"jenken827.com/jenken827/money-tracker/internal/config"
	"jenken827.com/jenken827/money-tracker/internal/db"
	"jenken827.com/jenken827/money-tracker/internal/llog"
	"jenken827.com/jenken827/money-tracker/internal/models"
	"jenken827.com/jenken827/money-tracker/proto/gen/native"
	"gorm.io/gorm"
)

// 账号约束
const minPasswordLen = 6

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// UserCreate 创建本地用户
//
// 若这是首个用户，会自动接管旧认证体系遗留的历史数据，返回接管行数。
func UserCreate(username, password, nickname string) (*native.UserORM, int64, *models.Err) {
	username = strings.TrimSpace(username)
	if !usernamePattern.MatchString(username) {
		return nil, 0, &models.Err{
			E: errors.New("username must be 3-32 characters of letters, digits, _ or -"),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	if len(password) < minPasswordLen {
		return nil, 0, &models.Err{
			E: fmt.Errorf("password must be at least %d characters", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	if strings.TrimSpace(nickname) == "" {
		nickname = username
	}

	if _, err := db.UserGetByUsername(username); err == nil {
		return nil, 0, &models.Err{E: errors.New("username already exists"), C: native.RespCode_ALREADY_EXISTS}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	// 是否为首个用户，决定创建后是否接管历史数据
	count, err := db.UserCount()
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}

	disabled := false
	orm := &native.UserORM{
		Username:     &username,
		PasswordHash: &hash,
		Nickname:     &nickname,
		Disabled:     &disabled,
	}
	if err := db.UserCreate(orm); err != nil {
		return nil, 0, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	var adopted int64
	if count == 0 {
		adopted, err = db.AdoptLegacyData(derefUint32(orm.Id))
		if err != nil {
			// 接管失败不影响账号可用性，仅记录日志
			llog.L().Errorf("adopt legacy data failed: %v", err)
		} else if adopted > 0 {
			llog.L().Infof("adopted %d legacy rows to user %d(%s)", adopted, derefUint32(orm.Id), username)
		}
	}

	return orm, adopted, nil
}

// UserLogin 校验账号密码并签发 token
func UserLogin(ctx context.Context, req *native.UserLoginReq) (*native.UserLoginRespData, *models.Err) {
	username := strings.TrimSpace(req.GetUsername())
	password := req.GetPassword()
	if username == "" || password == "" {
		return nil, &models.Err{E: errors.New("username and password are required"), C: native.RespCode_PARAMS_ERROR}
	}

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不区分账号不存在与密码错误，避免账号探测
			return nil, &models.Err{E: errors.New("invalid username or password"), C: native.RespCode_PARAMS_ERROR}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if u.Disabled != nil && *u.Disabled {
		return nil, &models.Err{E: errors.New("user is disabled"), C: native.RespCode_PERMISSION_DENIED}
	}
	if !auth.VerifyPassword(derefStr(u.PasswordHash), password) {
		return nil, &models.Err{E: errors.New("invalid username or password"), C: native.RespCode_PARAMS_ERROR}
	}

	token, expiresAt, err := auth.GenerateToken(derefUint32(u.Id), derefStr(u.Username))
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_INTERNAL_ERROR}
	}

	return &native.UserLoginRespData{
		AccessToken: &token,
		ExpiresAt:   &expiresAt,
		User:        toUserInfo(u),
	}, nil
}

// UserProfile 查询当前用户资料
func UserProfile(ctx context.Context, userId string) (*native.UserProfileRespData, *models.Err) {
	u, err := getUserById(userId)
	if err != nil {
		return nil, err
	}
	return &native.UserProfileRespData{User: toUserInfo(u)}, nil
}

// UserChangePassword 修改当前用户密码
func UserChangePassword(ctx context.Context, userId string, req *native.UserChangePasswordReq) *models.Err {
	if len(req.GetNewPassword()) < minPasswordLen {
		return &models.Err{
			E: fmt.Errorf("new password must be at least %d characters", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	u, err := getUserById(userId)
	if err != nil {
		return err
	}
	if !auth.VerifyPassword(derefStr(u.PasswordHash), req.GetOldPassword()) {
		return &models.Err{E: errors.New("old password is incorrect"), C: native.RespCode_PARAMS_ERROR}
	}

	hash, herr := auth.HashPassword(req.GetNewPassword())
	if herr != nil {
		return &models.Err{E: herr, C: native.RespCode_INTERNAL_ERROR}
	}
	if err := db.UserUpdatePassword(derefUint32(u.Id), hash); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// UserResetPassword 重置指定用户的密码（不需要旧密码，供 CLI 使用）
func UserResetPassword(username, newPassword string) *models.Err {
	username = strings.TrimSpace(username)
	if len(newPassword) < minPasswordLen {
		return &models.Err{
			E: fmt.Errorf("password must be at least %d characters", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: fmt.Errorf("user %s not found", username), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	hash, herr := auth.HashPassword(newPassword)
	if herr != nil {
		return &models.Err{E: herr, C: native.RespCode_INTERNAL_ERROR}
	}
	if err := db.UserUpdatePassword(derefUint32(u.Id), hash); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// UserDelete 删除用户并清理其全部业务数据（硬删除）
//
// 删除最后一个用户需要 force=true，避免把自己锁在门外。
// 返回被删除的用户与各表清理行数（含软删除行与标签关联表）。
func UserDelete(username string, force bool) (*native.UserORM, map[string]int64, *models.Err) {
	username = strings.TrimSpace(username)

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, &models.Err{E: fmt.Errorf("user %s not found", username), C: native.RespCode_NOT_FOUND}
		}
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	if !force {
		count, cerr := db.UserCount()
		if cerr != nil {
			return nil, nil, &models.Err{E: cerr, C: native.RespCode_DB_ERROR}
		}
		if count <= 1 {
			return nil, nil, &models.Err{
				E: errors.New("refusing to delete the last user, use --force to override"),
				C: native.RespCode_PERMISSION_DENIED,
			}
		}
	}

	// 先清理业务数据再删账号：中途失败只会留下"有账号无数据"，不会留下"无账号有数据"
	userId := strconv.FormatUint(uint64(derefUint32(u.Id)), 10)
	counts, perr := db.UserPurgeData(userId)
	if perr != nil {
		return nil, nil, &models.Err{E: perr, C: native.RespCode_DB_ERROR}
	}

	if err := db.UserDelete(derefUint32(u.Id)); err != nil {
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return u, counts, nil
}

// EnsureSeedUser 首次启动（users 表为空）时按配置创建管理员账号
func EnsureSeedUser() {
	cfg := config.GetConfig().Auth

	count, err := db.UserCount()
	if err != nil {
		llog.L().Errorf("check user count failed: %v", err)
		return
	}
	if count > 0 {
		return
	}

	if cfg.AdminUsername == "" || cfg.AdminPassword == "" {
		llog.L().Warn("users 表为空且未配置 auth.admin_username / auth.admin_password，" +
			"当前无法登录；请配置后重启，或用 -useradd/-userpass 创建账号")
		return
	}

	u, adopted, e := UserCreate(cfg.AdminUsername, cfg.AdminPassword, cfg.AdminNickname)
	if e != nil {
		llog.L().Errorf("create seed admin user failed: %v", e.E)
		return
	}
	llog.L().Infof("seed admin user created: %s (id=%d)", derefStr(u.Username), derefUint32(u.Id))
	if adopted > 0 {
		llog.L().Infof("adopted %d legacy rows to seed user", adopted)
	}
}

// getUserById 按字符串 user id 查询用户
func getUserById(userId string) (*native.UserORM, *models.Err) {
	id, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		return nil, &models.Err{E: errors.New("invalid user id"), C: native.RespCode_TOKEN_INVALID}
	}

	u, err := db.UserGetById(uint32(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("user not found"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return u, nil
}

// toUserInfo 转换为对外用户信息（不包含密码哈希）
func toUserInfo(u *native.UserORM) *native.UserInfo {
	return &native.UserInfo{
		Id:       u.Id,
		Username: u.Username,
		Nickname: u.Nickname,
		Email:    u.Email,
		Avatar:   u.Avatar,
	}
}

// derefStr 安全解引用 string 指针（ORM 字段均为可选字段）
func derefStr(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// derefUint32 安全解引用 uint32 指针
func derefUint32(v *uint32) uint32 {
	if v == nil {
		return 0
	}
	return *v
}
