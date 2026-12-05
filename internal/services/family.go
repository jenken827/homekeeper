package services

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"google.golang.org/protobuf/types/known/timestamppb"
	"jenken827.com/jenken827/homekeeper/internal/db"
	"jenken827.com/jenken827/homekeeper/internal/models"
	"jenken827.com/jenken827/homekeeper/proto/gen/entity"
	"jenken827.com/jenken827/homekeeper/proto/gen/native"
)

// FamilyAccess 当前用户在当前家庭里的身份与权限
type FamilyAccess struct {
	FamilyId   uint32
	Role       native.FamilyRole
	Permission native.FamilyPermission
}

// CanWrite 是否能操作共享数据（记账、消耗库存）
func (a *FamilyAccess) CanWrite() bool {
	return a != nil && a.Permission == native.FamilyPermission_FAMILY_PERMISSION_WRITE
}

// IsOwner 是否是家庭创建者
func (a *FamilyAccess) IsOwner() bool {
	return a != nil && a.Role == native.FamilyRole_FAMILY_ROLE_OWNER
}

// FamilyAccessOf 查询用户所在家庭；没加入家庭返回 (nil, nil)
func FamilyAccessOf(userId string) (*FamilyAccess, error) {
	m, err := db.FamilyMemberGetByUser(userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if m.FamilyId == nil || *m.FamilyId == 0 {
		return nil, nil
	}
	role := native.FamilyRole_FAMILY_ROLE_MEMBER
	if m.Role != nil && *m.Role != 0 {
		role = native.FamilyRole(*m.Role)
	}
	permission := native.FamilyPermission_FAMILY_PERMISSION_READ
	if m.Permission != nil && *m.Permission != 0 {
		permission = native.FamilyPermission(*m.Permission)
	}
	return &FamilyAccess{FamilyId: *m.FamilyId, Role: role, Permission: permission}, nil
}

// mustFamily 取当前家庭，没有就报错（需要家庭的接口用）
func mustFamily(userId string) (*FamilyAccess, *models.Err) {
	access, err := FamilyAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if access == nil {
		return nil, &models.Err{E: errors.New("还没有加入家庭"), C: native.RespCode_PERMISSION_DENIED}
	}
	return access, nil
}

// mustFamilyOwner 只有家庭创建者能管理成员
func mustFamilyOwner(userId string) (*FamilyAccess, *models.Err) {
	access, e := mustFamily(userId)
	if e != nil {
		return nil, e
	}
	if !access.IsOwner() {
		return nil, &models.Err{E: errors.New("只有家庭创建者可以操作"), C: native.RespCode_PERMISSION_DENIED}
	}
	return access, nil
}

// resolveDataScope 把请求里的 DataScope 归一成 db 层作用域
//
// 缺省按 PRIVATE；FAMILY 需要真的在家庭里；ALL 只在列表类接口允许。
func resolveDataScope(userId string, raw native.DataScope, allowAll bool) (db.DataScope, *models.Err) {
	access, err := FamilyAccessOf(userId)
	if err != nil {
		return db.DataScope{}, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	switch raw {
	case native.DataScope_DATA_SCOPE_FAMILY:
		if access == nil {
			return db.DataScope{}, &models.Err{E: errors.New("还没有加入家庭"), C: native.RespCode_PERMISSION_DENIED}
		}
		return db.FamilyScope(access.FamilyId), nil
	case native.DataScope_DATA_SCOPE_ALL:
		if !allowAll {
			return db.DataScope{}, &models.Err{E: errors.New("这个接口不支持全部范围"), C: native.RespCode_PARAMS_ERROR}
		}
		if access == nil {
			return db.PrivateScope(userId), nil
		}
		return db.AllScope(userId, access.FamilyId), nil
	default:
		return db.PrivateScope(userId), nil
	}
}

// FamilyGet 查询当前用户所在家庭
func FamilyGet(ctx context.Context, userId string) (*native.FamilyGetRespData, *models.Err) {
	access, err := FamilyAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if access == nil {
		return &native.FamilyGetRespData{}, nil
	}

	f, err := db.FamilyGetById(access.FamilyId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &native.FamilyGetRespData{}, nil
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	view, e := buildFamilyView(ctx, f, access)
	if e != nil {
		return nil, e
	}
	return &native.FamilyGetRespData{Family: view}, nil
}

// buildFamilyView 组装家庭 + 成员展示信息
func buildFamilyView(ctx context.Context, f *entity.FamilyORM, access *FamilyAccess) (*native.FamilyView, *models.Err) {
	members, err := db.FamilyMembers(derefUint32(f.Id))
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}

	ids := make([]uint32, 0, len(members))
	for _, m := range members {
		if id, err := strconv.ParseUint(derefStr(m.UserId), 10, 32); err == nil {
			ids = append(ids, uint32(id))
		}
	}
	users, err := db.UsersByIds(ids)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	userMap := make(map[string]*entity.UserORM, len(users))
	for _, u := range users {
		userMap[strconv.FormatUint(uint64(derefUint32(u.Id)), 10)] = u
	}

	view := &native.FamilyView{
		Id:           f.Id,
		Name:         f.Name,
		OwnerUserId:  f.OwnerUserId,
		MyRole:       access.Role.Enum(),
		MyPermission: access.Permission.Enum(),
	}
	for _, m := range members {
		item := &native.FamilyMemberView{
			UserId:     m.UserId,
			Role:       (*native.FamilyRole)(m.Role),
			Permission: (*native.FamilyPermission)(m.Permission),
		}
		if m.CreatedAt != nil {
			item.JoinedAt = timestamppb.New(*m.CreatedAt)
		}
		if u, ok := userMap[derefStr(m.UserId)]; ok {
			item.Username = u.Username
			item.Nickname = u.Nickname
		}
		view.Members = append(view.Members, item)
	}
	return view, nil
}

// FamilyCreate 创建家庭，创建者自动成为 OWNER
func FamilyCreate(ctx context.Context, userId string, req *native.FamilyCreateReq) (*native.FamilyGetRespData, *models.Err) {
	existing, err := FamilyAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing != nil {
		return nil, &models.Err{E: errors.New("已经在一个家庭里，先退出或解散才能新建"), C: native.RespCode_ALREADY_EXISTS}
	}

	name := strings.TrimSpace(req.GetName())
	if name == "" {
		name = "我的家庭"
	}
	if utf8.RuneCountInString(name) > 32 {
		return nil, &models.Err{E: errors.New("家庭名称最多 32 个字"), C: native.RespCode_PARAMS_ERROR}
	}

	ownerId := userId
	f := &entity.FamilyORM{Name: &name, OwnerUserId: &ownerId}
	role := int32(native.FamilyRole_FAMILY_ROLE_OWNER)
	permission := int32(native.FamilyPermission_FAMILY_PERMISSION_WRITE)
	member := &entity.FamilyMemberORM{
		UserId:     &userId,
		Role:       &role,
		Permission: &permission,
	}
	if err := db.FamilyCreate(f, member); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return FamilyGet(ctx, userId)
}

// FamilyUpdate 修改家庭名称（仅创建者）
func FamilyUpdate(ctx context.Context, userId string, req *native.FamilyUpdateReq) *models.Err {
	access, e := mustFamilyOwner(userId)
	if e != nil {
		return e
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return &models.Err{E: errors.New("家庭名称不能为空"), C: native.RespCode_PARAMS_ERROR}
	}
	if utf8.RuneCountInString(name) > 32 {
		return &models.Err{E: errors.New("家庭名称最多 32 个字"), C: native.RespCode_PARAMS_ERROR}
	}
	if err := db.FamilyUpdateName(access.FamilyId, name); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// normalizePermission 把成员权限归一（缺省只读）
func normalizePermission(raw native.FamilyPermission) native.FamilyPermission {
	if raw == native.FamilyPermission_FAMILY_PERMISSION_WRITE {
		return native.FamilyPermission_FAMILY_PERMISSION_WRITE
	}
	return native.FamilyPermission_FAMILY_PERMISSION_READ
}

// FamilyAddMember 按用户名把已注册用户加入家庭（仅创建者）
func FamilyAddMember(ctx context.Context, userId string, req *native.FamilyAddMemberReq) *models.Err {
	access, e := mustFamilyOwner(userId)
	if e != nil {
		return e
	}

	username := strings.TrimSpace(req.GetUsername())
	if username == "" {
		return &models.Err{E: errors.New("用户名不能为空"), C: native.RespCode_PARAMS_ERROR}
	}
	target, err := db.UserGetByUsername(username)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &models.Err{E: fmt.Errorf("用户 %s 不存在，请先在服务端创建账号", username), C: native.RespCode_NOT_FOUND}
		}
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if target.Disabled != nil && *target.Disabled {
		return &models.Err{E: errors.New("该账号已停用"), C: native.RespCode_PERMISSION_DENIED}
	}

	targetId := strconv.FormatUint(uint64(derefUint32(target.Id)), 10)
	inFamily, err := FamilyAccessOf(targetId)
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if inFamily != nil {
		return &models.Err{E: errors.New("该用户已经在别的家庭里"), C: native.RespCode_ALREADY_EXISTS}
	}

	role := int32(native.FamilyRole_FAMILY_ROLE_MEMBER)
	permission := int32(normalizePermission(req.GetPermission()))
	member := &entity.FamilyMemberORM{
		FamilyId:   &access.FamilyId,
		UserId:     &targetId,
		Role:       &role,
		Permission: &permission,
	}
	if err := db.FamilyMemberCreate(member); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// FamilyUpdateMember 修改成员权限（仅创建者；不能改创建者自己）
func FamilyUpdateMember(ctx context.Context, userId string, req *native.FamilyUpdateMemberReq) *models.Err {
	access, e := mustFamilyOwner(userId)
	if e != nil {
		return e
	}
	member, e := familyMemberTarget(access.FamilyId, req.GetUserId())
	if e != nil {
		return e
	}
	permission := int32(normalizePermission(req.GetPermission()))
	if err := db.FamilyMemberUpdatePermission(derefUint32(member.Id), permission); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// familyMemberTarget 取要操作的成员；不允许对创建者做降权/移除
func familyMemberTarget(familyId uint32, rawUserId string) (*entity.FamilyMemberORM, *models.Err) {
	targetId := strings.TrimSpace(rawUserId)
	if targetId == "" {
		return nil, &models.Err{E: errors.New("缺少成员"), C: native.RespCode_PARAMS_ERROR}
	}
	member, err := db.FamilyMemberGet(familyId, targetId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("该用户不在家庭里"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if member.Role != nil && *member.Role == int32(native.FamilyRole_FAMILY_ROLE_OWNER) {
		return nil, &models.Err{E: errors.New("不能修改或移除家庭创建者"), C: native.RespCode_PERMISSION_DENIED}
	}
	return member, nil
}

// FamilyRemoveMember 移除成员（仅创建者）
func FamilyRemoveMember(ctx context.Context, userId string, req *native.FamilyRemoveMemberReq) *models.Err {
	access, e := mustFamilyOwner(userId)
	if e != nil {
		return e
	}
	member, e := familyMemberTarget(access.FamilyId, req.GetUserId())
	if e != nil {
		return e
	}
	if err := db.FamilyMemberDelete(derefUint32(member.Id)); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// FamilyLeave 退出家庭（创建者不行，得先解散）
func FamilyLeave(ctx context.Context, userId string) *models.Err {
	access, e := mustFamily(userId)
	if e != nil {
		return e
	}
	if access.IsOwner() {
		return &models.Err{E: errors.New("创建者不能直接退出，请解散家庭"), C: native.RespCode_PERMISSION_DENIED}
	}
	if err := db.FamilyMemberDeleteByUser(userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// FamilyDissolve 解散家庭（仅创建者）
func FamilyDissolve(ctx context.Context, userId string) *models.Err {
	access, e := mustFamilyOwner(userId)
	if e != nil {
		return e
	}
	if err := db.FamilyDissolve(access.FamilyId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// 共享账户回到私有、流水改挂，统计口径整体变化，直接清空缓存
	db.ClearAllStatsCache()
	return nil
}

// int32Enum 已不需要：proto 枚举的指针可直接在 *int32 之间转换

// familyIdFor 当前用户的家庭 ID（0 = 没加入家庭）
func familyIdFor(userId string) uint32 {
	access, err := FamilyAccessOf(userId)
	if err != nil || access == nil {
		return 0
	}
	return access.FamilyId
}
