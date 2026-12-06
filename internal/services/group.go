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

// GroupAccess 当前用户在当前群组里的身份与权限
type GroupAccess struct {
	GroupId   uint32
	Role       native.GroupRole
	Permission native.GroupPermission
}

// CanWrite 是否能操作共享数据（记账、消耗库存）
func (a *GroupAccess) CanWrite() bool {
	return a != nil && a.Permission == native.GroupPermission_GROUP_PERMISSION_WRITE
}

// IsOwner 是否是群组创建者
func (a *GroupAccess) IsOwner() bool {
	return a != nil && a.Role == native.GroupRole_GROUP_ROLE_OWNER
}

// GroupAccessOf 查询用户所在群组；没加入群组返回 (nil, nil)
func GroupAccessOf(userId string) (*GroupAccess, error) {
	m, err := db.GroupMemberGetByUser(userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	if m.GroupId == nil || *m.GroupId == 0 {
		return nil, nil
	}
	role := native.GroupRole_GROUP_ROLE_MEMBER
	if m.Role != nil && *m.Role != 0 {
		role = native.GroupRole(*m.Role)
	}
	permission := native.GroupPermission_GROUP_PERMISSION_READ
	if m.Permission != nil && *m.Permission != 0 {
		permission = native.GroupPermission(*m.Permission)
	}
	return &GroupAccess{GroupId: *m.GroupId, Role: role, Permission: permission}, nil
}

// mustGroup 取当前群组，没有就报错（需要群组的接口用）
func mustGroup(userId string) (*GroupAccess, *models.Err) {
	access, err := GroupAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if access == nil {
		return nil, &models.Err{E: errors.New("还没有加入群组"), C: native.RespCode_PERMISSION_DENIED}
	}
	return access, nil
}

// mustGroupOwner 只有群组创建者能管理成员
func mustGroupOwner(userId string) (*GroupAccess, *models.Err) {
	access, e := mustGroup(userId)
	if e != nil {
		return nil, e
	}
	if !access.IsOwner() {
		return nil, &models.Err{E: errors.New("只有群组创建者可以操作"), C: native.RespCode_PERMISSION_DENIED}
	}
	return access, nil
}

// resolveDataScope 把请求里的 DataScope 归一成 db 层作用域
//
// 缺省按 PRIVATE；GROUP 需要真的在群组里；ALL 只在列表类接口允许。
func resolveDataScope(userId string, raw native.DataScope, allowAll bool) (db.DataScope, *models.Err) {
	access, err := GroupAccessOf(userId)
	if err != nil {
		return db.DataScope{}, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	switch raw {
	case native.DataScope_DATA_SCOPE_GROUP:
		if access == nil {
			return db.DataScope{}, &models.Err{E: errors.New("还没有加入群组"), C: native.RespCode_PERMISSION_DENIED}
		}
		return db.GroupScope(access.GroupId), nil
	case native.DataScope_DATA_SCOPE_ALL:
		if !allowAll {
			return db.DataScope{}, &models.Err{E: errors.New("这个接口不支持全部范围"), C: native.RespCode_PARAMS_ERROR}
		}
		if access == nil {
			return db.PrivateScope(userId), nil
		}
		return db.AllScope(userId, access.GroupId), nil
	default:
		return db.PrivateScope(userId), nil
	}
}

// GroupGet 查询当前用户所在群组
func GroupGet(ctx context.Context, userId string) (*native.GroupGetRespData, *models.Err) {
	access, err := GroupAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if access == nil {
		return &native.GroupGetRespData{}, nil
	}

	f, err := db.GroupGetById(access.GroupId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &native.GroupGetRespData{}, nil
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	view, e := buildGroupView(ctx, f, access)
	if e != nil {
		return nil, e
	}
	return &native.GroupGetRespData{Group: view}, nil
}

// buildGroupView 组装群组 + 成员展示信息
func buildGroupView(ctx context.Context, f *entity.GroupORM, access *GroupAccess) (*native.GroupView, *models.Err) {
	members, err := db.GroupMembers(derefUint32(f.Id))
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

	view := &native.GroupView{
		Id:           f.Id,
		Name:         f.Name,
		OwnerUserId:  f.OwnerUserId,
		MyRole:       access.Role.Enum(),
		MyPermission: access.Permission.Enum(),
	}
	for _, m := range members {
		item := &native.GroupMemberView{
			UserId:     m.UserId,
			Role:       (*native.GroupRole)(m.Role),
			Permission: (*native.GroupPermission)(m.Permission),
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

// GroupCreate 创建群组，创建者自动成为 OWNER
func GroupCreate(ctx context.Context, userId string, req *native.GroupCreateReq) (*native.GroupGetRespData, *models.Err) {
	existing, err := GroupAccessOf(userId)
	if err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if existing != nil {
		return nil, &models.Err{E: errors.New("已经在一个群组里，先退出或解散才能新建"), C: native.RespCode_ALREADY_EXISTS}
	}

	name := strings.TrimSpace(req.GetName())
	if name == "" {
		name = "我的群组"
	}
	if utf8.RuneCountInString(name) > 32 {
		return nil, &models.Err{E: errors.New("群组名称最多 32 个字"), C: native.RespCode_PARAMS_ERROR}
	}

	ownerId := userId
	f := &entity.GroupORM{Name: &name, OwnerUserId: &ownerId}
	role := int32(native.GroupRole_GROUP_ROLE_OWNER)
	permission := int32(native.GroupPermission_GROUP_PERMISSION_WRITE)
	member := &entity.GroupMemberORM{
		UserId:     &userId,
		Role:       &role,
		Permission: &permission,
	}
	if err := db.GroupCreate(f, member); err != nil {
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return GroupGet(ctx, userId)
}

// GroupUpdate 修改群组名称（仅创建者）
func GroupUpdate(ctx context.Context, userId string, req *native.GroupUpdateReq) *models.Err {
	access, e := mustGroupOwner(userId)
	if e != nil {
		return e
	}
	name := strings.TrimSpace(req.GetName())
	if name == "" {
		return &models.Err{E: errors.New("群组名称不能为空"), C: native.RespCode_PARAMS_ERROR}
	}
	if utf8.RuneCountInString(name) > 32 {
		return &models.Err{E: errors.New("群组名称最多 32 个字"), C: native.RespCode_PARAMS_ERROR}
	}
	if err := db.GroupUpdateName(access.GroupId, name); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// normalizePermission 把成员权限归一（缺省只读）
func normalizePermission(raw native.GroupPermission) native.GroupPermission {
	if raw == native.GroupPermission_GROUP_PERMISSION_WRITE {
		return native.GroupPermission_GROUP_PERMISSION_WRITE
	}
	return native.GroupPermission_GROUP_PERMISSION_READ
}

// GroupAddMember 按用户名把已注册用户加入群组（仅创建者）
func GroupAddMember(ctx context.Context, userId string, req *native.GroupAddMemberReq) *models.Err {
	access, e := mustGroupOwner(userId)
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
	inGroup, err := GroupAccessOf(targetId)
	if err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if inGroup != nil {
		return &models.Err{E: errors.New("该用户已经在别的群组里"), C: native.RespCode_ALREADY_EXISTS}
	}

	role := int32(native.GroupRole_GROUP_ROLE_MEMBER)
	permission := int32(normalizePermission(req.GetPermission()))
	member := &entity.GroupMemberORM{
		GroupId:   &access.GroupId,
		UserId:     &targetId,
		Role:       &role,
		Permission: &permission,
	}
	if err := db.GroupMemberCreate(member); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// GroupUpdateMember 修改成员权限（仅创建者；不能改创建者自己）
func GroupUpdateMember(ctx context.Context, userId string, req *native.GroupUpdateMemberReq) *models.Err {
	access, e := mustGroupOwner(userId)
	if e != nil {
		return e
	}
	member, e := groupMemberTarget(access.GroupId, req.GetUserId())
	if e != nil {
		return e
	}
	permission := int32(normalizePermission(req.GetPermission()))
	if err := db.GroupMemberUpdatePermission(derefUint32(member.Id), permission); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// groupMemberTarget 取要操作的成员；不允许对创建者做降权/移除
func groupMemberTarget(groupId uint32, rawUserId string) (*entity.GroupMemberORM, *models.Err) {
	targetId := strings.TrimSpace(rawUserId)
	if targetId == "" {
		return nil, &models.Err{E: errors.New("缺少成员"), C: native.RespCode_PARAMS_ERROR}
	}
	member, err := db.GroupMemberGet(groupId, targetId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &models.Err{E: errors.New("该用户不在群组里"), C: native.RespCode_NOT_FOUND}
		}
		return nil, &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	if member.Role != nil && *member.Role == int32(native.GroupRole_GROUP_ROLE_OWNER) {
		return nil, &models.Err{E: errors.New("不能修改或移除群组创建者"), C: native.RespCode_PERMISSION_DENIED}
	}
	return member, nil
}

// GroupRemoveMember 移除成员（仅创建者）
func GroupRemoveMember(ctx context.Context, userId string, req *native.GroupRemoveMemberReq) *models.Err {
	access, e := mustGroupOwner(userId)
	if e != nil {
		return e
	}
	member, e := groupMemberTarget(access.GroupId, req.GetUserId())
	if e != nil {
		return e
	}
	if err := db.GroupMemberDelete(derefUint32(member.Id)); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// GroupLeave 退出群组（创建者不行，得先解散）
func GroupLeave(ctx context.Context, userId string) *models.Err {
	access, e := mustGroup(userId)
	if e != nil {
		return e
	}
	if access.IsOwner() {
		return &models.Err{E: errors.New("创建者不能直接退出，请解散群组"), C: native.RespCode_PERMISSION_DENIED}
	}
	if err := db.GroupMemberDeleteByUser(userId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	return nil
}

// GroupDissolve 解散群组（仅创建者）
func GroupDissolve(ctx context.Context, userId string) *models.Err {
	access, e := mustGroupOwner(userId)
	if e != nil {
		return e
	}
	if err := db.GroupDissolve(access.GroupId); err != nil {
		return &models.Err{E: err, C: native.RespCode_DB_ERROR}
	}
	// 共享账户回到私有、流水改挂，统计口径整体变化，直接清空缓存
	db.ClearAllStatsCache()
	return nil
}

// int32Enum 已不需要：proto 枚举的指针可直接在 *int32 之间转换

// groupIdFor 当前用户的群组 ID（0 = 没加入群组）
func groupIdFor(userId string) uint32 {
	access, err := GroupAccessOf(userId)
	if err != nil || access == nil {
		return 0
	}
	return access.GroupId
}
