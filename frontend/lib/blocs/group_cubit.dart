import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';

/// 群组（共享空间）状态
class GroupState {
  final bool isLoading;
  final GroupView? group;
  final String? error;
  final String? notice;

  GroupState({
    this.isLoading = false,
    this.group,
    this.error,
    this.notice,
  });

  bool get hasGroup => group != null;
  bool get isOwner =>
      group?.myRole == GroupRole.GROUP_ROLE_OWNER;
  bool get canWrite =>
      isOwner ||
      group?.myPermission == GroupPermission.GROUP_PERMISSION_WRITE;

  GroupState copyWith({
    bool? isLoading,
    GroupView? group,
    bool clearGroup = false,
    String? error,
    String? notice,
  }) {
    return GroupState(
      isLoading: isLoading ?? this.isLoading,
      group: clearGroup ? null : (group ?? this.group),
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
    emit(state.copyWith(
      isLoading: false,
      group: res.data?.group,
      clearGroup: res.data == null || !res.data!.hasGroup(),
    ));
  }

  Future<bool> create(String name) async {
    final res = await _repo.groupCreate(name);
    return _apply(res, '创建群组失败');
  }

  Future<bool> rename(String name) async {
    final res = await _repo.groupUpdate(name);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '修改群组名称失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> addMember(
    String username,
    GroupPermission permission,
  ) async {
    final res =
        await _repo.groupAddMember(username: username, permission: permission);
    return _apply(res, '添加成员失败');
  }

  Future<bool> updateMember(String userId, GroupPermission permission) async {
    final res = await _repo.groupUpdateMember(
      userId: userId,
      permission: permission,
    );
    return _apply(res, '修改权限失败');
  }

  Future<bool> removeMember(String userId) async {
    final res = await _repo.groupRemoveMember(userId);
    return _apply(res, '移除成员失败');
  }

  Future<bool> leave() async {
    final res = await _repo.groupLeave();
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '退出群组失败'));
      return false;
    }
    emit(state.copyWith(clearGroup: true, notice: '已退出群组'));
    return true;
  }

  Future<bool> dissolve() async {
    final res = await _repo.groupDissolve();
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '解散群组失败'));
      return false;
    }
    emit(state.copyWith(clearGroup: true, notice: '群组已解散，共享数据已回到各自私有'));
    return true;
  }

  bool _apply(ApiResult<GroupGetRespData> res, String fallback) {
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? fallback));
      return false;
    }
    emit(state.copyWith(
      group: res.data?.group,
      clearGroup: res.data == null || !res.data!.hasGroup(),
      notice: '已保存',
    ));
    return true;
  }
}
