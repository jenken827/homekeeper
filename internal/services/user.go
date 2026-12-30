package services

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"gorm.io/gorm"
	"jenken827.com/jenken827/homekeeper/internal/auth"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/llog"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// 账号约束
const minPasswordLen = 6

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

// UserCreate 创建本地用户
//
// 创建时会在同一事务内为该用户生成一份常用分类（原「系统分类」）。
// 若这是首个用户，还会自动接管旧认证体系遗留的历史数据，返回接管行数。
func UserCreate(username, password, nickname string) (*entity.UserORM, int64, *models.Err) {
	username = strings.TrimSpace(username)
	if !usernamePattern.MatchString(username) {
		return nil, 0, &models.Err{
			E: errors.New("用户名只能是 3-32 位字母、数字、下划线或短横线"),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	if len(password) < minPasswordLen {
		return nil, 0, &models.Err{
			E: fmt.Errorf("密码至少 %d 位", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}
	if strings.TrimSpace(nickname) == "" {
		nickname = username
	}

	if _, err := db.UserGetByUsername(username); err == nil {
		return nil, 0, &models.Err{E: errors.New("用户名已存在"), C: native.RespCode_ALREADY_EXISTS}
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
	orm := &entity.UserORM{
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
	if !auth.LocalLoginEnabled() {
		return nil, &models.Err{E: errors.New("已启用 Authentik 登录，本地密码登录已关闭；请使用 Authentik 登录"), C: native.RespCode_PERMISSION_DENIED}
	}
	username := strings.TrimSpace(req.GetUsername())
	password := req.GetPassword()
	if username == "" || password == "" {
		return nil, &models.Err{E: errors.New("用户名和密码不能为空"), C: native.RespCode_PARAMS_ERROR}
	}

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 不区分账号不存在与密码错误，避免账号探测
			return nil, &models.Err{E: errors.New("用户名或密码不对"), C: native.RespCode_PARAMS_ERROR}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if u.Disabled != nil && *u.Disabled {
		return nil, &models.Err{E: errors.New("该用户已停用"), C: native.RespCode_PERMISSION_DENIED}
	}
	if !auth.VerifyPassword(derefStr(u.PasswordHash), password) {
		return nil, &models.Err{E: errors.New("用户名或密码不对"), C: native.RespCode_PARAMS_ERROR}
	}

	token, expiresAt, err := auth.GenerateToken(
		derefUint32(u.Id), derefStr(u.Username), derefUint32(u.TokenVersion))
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
//
// 密码更新会递增 token_version，使其它设备上的旧 token 立即失效；
// 同时为当前设备换发一个新 token，避免改完密码立刻把自己踢下线。
func UserChangePassword(ctx context.Context, userId string, req *native.UserChangePasswordReq) (*native.UserChangePasswordRespData, *models.Err) {
	if !auth.LocalLoginEnabled() {
		return nil, &models.Err{E: errors.New("已启用 Authentik 登录，密码由 Authentik 管理；本地密码修改已关闭"), C: native.RespCode_PERMISSION_DENIED}
	}
	if len(req.GetNewPassword()) < minPasswordLen {
		return nil, &models.Err{
			E: fmt.Errorf("新密码至少 %d 位", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	u, err := getUserById(userId)
	if err != nil {
		return nil, err
	}
	if !auth.VerifyPassword(derefStr(u.PasswordHash), req.GetOldPassword()) {
		return nil, &models.Err{E: errors.New("原密码不对"), C: native.RespCode_PARAMS_ERROR}
	}

	hash, herr := auth.HashPassword(req.GetNewPassword())
	if herr != nil {
		return nil, &models.Err{E: herr, C: native.RespCode_INTERNAL_ERROR}
	}
	id := derefUint32(u.Id)
	if err := db.UserUpdatePassword(id, hash); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	version, verr := db.UserTokenVersion(id)
	if verr != nil {
		return nil, &models.Err{E: verr, C: native.RespCode_DB_ERROR}
	}
	token, expiresAt, gerr := auth.GenerateToken(id, derefStr(u.Username), version)
	if gerr != nil {
		return nil, &models.Err{E: gerr, C: native.RespCode_INTERNAL_ERROR}
	}

	return &native.UserChangePasswordRespData{
		AccessToken: &token,
		ExpiresAt:   &expiresAt,
	}, nil
}

// UserResetPassword 重置指定用户的密码（不需要旧密码，供 CLI 使用）
func UserResetPassword(username, newPassword string) *models.Err {
	username = strings.TrimSpace(username)
	if len(newPassword) < minPasswordLen {
		return &models.Err{
			E: fmt.Errorf("密码至少 %d 位", minPasswordLen),
			C: native.RespCode_PARAMS_ERROR,
		}
	}

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: fmt.Errorf("用户 %s 不存在", username), C: native.RespCode_NOT_FOUND}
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
// 返回被删除的用户与各表清理行数（含标签关联表）。
func UserDelete(username string, force bool) (*entity.UserORM, map[string]int64, *models.Err) {
	username = strings.TrimSpace(username)

	u, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil, &models.Err{E: fmt.Errorf("用户 %s 不存在", username), C: native.RespCode_NOT_FOUND}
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
				E: errors.New("不能删掉最后一个用户；确实要删请加 --force"),
				C: native.RespCode_PERMISSION_DENIED,
			}
		}
	}

	userId := strconv.FormatUint(uint64(derefUint32(u.Id)), 10)

	// 群组关系先处理：创建者转给别人或解散，避免留下没有主人的群组
	if ferr := db.GroupHandleUserDelete(userId); ferr != nil {
		return nil, nil, &models.Err{E: ferr, C: native.RespCode_DB_ERROR}
	}

	// 先清理业务数据再删账号：中途失败只会留下"有账号无数据"，不会留下"无账号有数据"
	counts, perr := db.UserPurgeData(userId)
	if perr != nil {
		return nil, nil, &models.Err{E: perr, C: native.RespCode_DB_ERROR}
	}

	if err := db.UserDelete(derefUint32(u.Id)); err != nil {
		return nil, nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	db.ClearAllStatsCache()
	return u, counts, nil
}

// getUserById 按字符串 user id 查询用户
func getUserById(userId string) (*entity.UserORM, *models.Err) {
	id, err := strconv.ParseUint(userId, 10, 32)
	if err != nil {
		return nil, &models.Err{E: errors.New("用户不存在"), C: native.RespCode_TOKEN_INVALID}
	}

	u, err := db.UserGetById(uint32(id))
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("用户不存在"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return u, nil
}

// toUserInfo 转换为对外用户信息（不包含密码哈希）
func toUserInfo(u *entity.UserORM) *native.UserInfo {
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
