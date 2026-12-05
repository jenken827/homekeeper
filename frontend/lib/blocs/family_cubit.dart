import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/family_api.pb.dart';

/// 家庭（共享空间）状态
class FamilyState {
  final bool isLoading;
  final FamilyView? family;
  final String? error;
  final String? notice;

  FamilyState({
    this.isLoading = false,
    this.family,
    this.error,
    this.notice,
  });

  bool get hasFamily => family != null;
  bool get isOwner =>
      family?.myRole == FamilyRole.FAMILY_ROLE_OWNER;
  bool get canWrite =>
      isOwner ||
      family?.myPermission == FamilyPermission.FAMILY_PERMISSION_WRITE;

  FamilyState copyWith({
    bool? isLoading,
    FamilyView? family,
    bool clearFamily = false,
    String? error,
    String? notice,
  }) {
    return FamilyState(
      isLoading: isLoading ?? this.isLoading,
      family: clearFamily ? null : (family ?? this.family),
      error: error,
      notice: notice,
    );
  }
}

class FamilyCubit extends Cubit<FamilyState> {
  final ServerRepository _repo;

  FamilyCubit(this._repo) : super(FamilyState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null, notice: null));
    final res = await _repo.familyGet();
    if (!res.success) {
      emit(state.copyWith(isLoading: false, error: res.message));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      family: res.data?.family,
      clearFamily: res.data == null || !res.data!.hasFamily(),
    ));
  }

  Future<bool> create(String name) async {
    final res = await _repo.familyCreate(name);
    return _apply(res, '创建家庭失败');
  }

  Future<bool> rename(String name) async {
    final res = await _repo.familyUpdate(name);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '修改家庭名称失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> addMember(
    String username,
    FamilyPermission permission,
  ) async {
    final res =
        await _repo.familyAddMember(username: username, permission: permission);
    return _apply(res, '添加成员失败');
  }

  Future<bool> updateMember(String userId, FamilyPermission permission) async {
    final res = await _repo.familyUpdateMember(
      userId: userId,
      permission: permission,
    );
    return _apply(res, '修改权限失败');
  }

  Future<bool> removeMember(String userId) async {
    final res = await _repo.familyRemoveMember(userId);
    return _apply(res, '移除成员失败');
  }

  Future<bool> leave() async {
    final res = await _repo.familyLeave();
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '退出家庭失败'));
      return false;
    }
    emit(state.copyWith(clearFamily: true, notice: '已退出家庭'));
    return true;
  }

  Future<bool> dissolve() async {
    final res = await _repo.familyDissolve();
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '解散家庭失败'));
      return false;
    }
    emit(state.copyWith(clearFamily: true, notice: '家庭已解散，共享数据已回到各自私有'));
    return true;
  }

  bool _apply(ApiResult<FamilyGetRespData> res, String fallback) {
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? fallback));
      return false;
    }
    emit(state.copyWith(
      family: res.data?.family,
      clearFamily: res.data == null || !res.data!.hasFamily(),
      notice: '已保存',
    ));
    return true;
  }
}
