import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';

/// 群组（共享空间）状态
///
/// 一个用户可以加入多个群组；页面上的「共享」范围始终对应 [selectedGroup]。
class GroupState {
  final bool isLoading;
  final List<GroupView> groups;
  final int? selectedGroupId;
  final String? error;
  final String? notice;

  GroupState({
    this.isLoading = false,
    this.groups = const [],
    this.selectedGroupId,
    this.error,
    this.notice,
  });

  bool get hasGroup => groups.isNotEmpty;

  GroupView? get group {
    if (groups.isEmpty) return null;
    for (final g in groups) {
      if (g.id == selectedGroupId) return g;
    }
    return groups.first;
  }

  /// 当前选中的群组（没有就返回第一个）
  GroupView? get selectedGroup => group;

  bool get isOwner => group?.myRole == GroupRole.GROUP_ROLE_OWNER;
  bool get canWrite =>
      isOwner || group?.myPermission == GroupPermission.GROUP_PERMISSION_WRITE;

  GroupState copyWith({
    bool? isLoading,
    List<GroupView>? groups,
    int? selectedGroupId,
    bool clearSelectedGroup = false,
    String? error,
    String? notice,
  }) {
    return GroupState(
      isLoading: isLoading ?? this.isLoading,
      groups: groups ?? this.groups,
      selectedGroupId:
          clearSelectedGroup ? null : (selectedGroupId ?? this.selectedGroupId),
      error: error,
      notice: notice,
    );
  }
}

class GroupCubit extends Cubit<GroupState> {
  final ServerRepository _repo;

  GroupCubit(this._repo) : super(GroupState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null, notice: null));
    final res = await _repo.groupGet();
    if (!res.success) {
      emit(state.copyWith(isLoading: false, error: res.message));
      return;
    }
    _applyGroups(res.data?.groups ?? const []);
  }

  /// 切换当前操作的群组（只改本地选择，不重新拉数据）
  void select(int groupId) {
    if (state.selectedGroupId == groupId) return;
    if (!state.groups.any((g) => g.id == groupId)) return;
    emit(state.copyWith(selectedGroupId: groupId));
  }

  Future<bool> create(String name) async {
    final res = await _repo.groupCreate(name);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '创建群组失败'));
      return false;
    }
    final groups = res.data?.groups ?? const <GroupView>[];
    // 新建的群组排在最后，直接选中它
    final newId = groups.isEmpty ? null : groups.last.id;
    _applyGroups(groups, selectedGroupId: newId, notice: '群组已创建');
    return true;
  }

  Future<bool> rename(int groupId, String name) async {
    final res = await _repo.groupUpdate(groupId, name);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '修改群组名称失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> addMember(
    int groupId,
    String username,
    GroupPermission permission,
  ) async {
    final res = await _repo.groupAddMember(
      groupId: groupId,
      username: username,
      permission: permission,
    );
    return _apply(res, '添加成员失败');
  }

  Future<bool> updateMember(
    int groupId,
    String userId,
    GroupPermission permission,
  ) async {
    final res = await _repo.groupUpdateMember(
      groupId: groupId,
      userId: userId,
      permission: permission,
    );
    return _apply(res, '修改权限失败');
  }

  Future<bool> removeMember(int groupId, String userId) async {
    final res = await _repo.groupRemoveMember(groupId, userId);
    return _apply(res, '移除成员失败');
  }

  Future<bool> leave(int groupId) async {
    final res = await _repo.groupLeave(groupId);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '退出群组失败'));
      return false;
    }
    final left = state.groups.where((g) => g.id != groupId).toList();
    _applyGroups(left, notice: '已退出群组');
    return true;
  }

  Future<bool> dissolve(int groupId) async {
    final res = await _repo.groupDissolve(groupId);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '解散群组失败'));
      return false;
    }
    final left = state.groups.where((g) => g.id != groupId).toList();
    _applyGroups(left, notice: '群组已解散，共享数据已回到各自私有');
    return true;
  }

  void _applyGroups(
    List<GroupView> groups, {
    int? selectedGroupId,
    String? notice,
  }) {
    int? nextId = selectedGroupId ?? state.selectedGroupId;
    if (nextId == null || !groups.any((g) => g.id == nextId)) {
      nextId = groups.isEmpty ? null : groups.first.id;
    }
    emit(state.copyWith(
      isLoading: false,
      groups: groups,
      selectedGroupId: nextId,
      clearSelectedGroup: groups.isEmpty,
      notice: notice,
    ));
  }

  bool _apply(ApiResult<GroupGetRespData> res, String fallback) {
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? fallback));
      return false;
    }
    _applyGroups(res.data?.groups ?? const [], notice: '已保存');
    return true;
  }
}
