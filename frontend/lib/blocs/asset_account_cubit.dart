import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/asset_account_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';

class AssetAccountState {
  final bool isLoading;
  final List<AssetAccountView> accounts;
  final AssetAccountSummaryRespData? summary;
  final DataScope scope;
  final String? error;

  AssetAccountState({
    this.isLoading = false,
    this.accounts = const [],
    this.summary,
    this.scope = DataScope.DATA_SCOPE_PRIVATE,
    this.error,
  });

  AssetAccountState copyWith({
    bool? isLoading,
    List<AssetAccountView>? accounts,
    AssetAccountSummaryRespData? summary,
    DataScope? scope,
    String? error,
  }) {
    return AssetAccountState(
      isLoading: isLoading ?? this.isLoading,
      accounts: accounts ?? this.accounts,
      summary: summary ?? this.summary,
      scope: scope ?? this.scope,
      error: error,
    );
  }
}

class AssetAccountCubit extends Cubit<AssetAccountState> {
  final ServerRepository _repo;

  AssetAccountCubit(this._repo) : super(AssetAccountState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final accRes = await _repo.assetAccountList(scope: state.scope);
      if (!accRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: accRes.message ?? 'Failed to load accounts',
        ));
        return;
      }

      final sumRes = await _repo.assetAccountSummary(scope: state.scope);
      if (!sumRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: sumRes.message ?? 'Failed to load summary',
        ));
        return;
      }

      emit(state.copyWith(
        isLoading: false,
        accounts: accRes.data?.list ?? [],
        summary: sumRes.data,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 切换「我的 / 家庭」视图
  void setScope(DataScope scope) {
    if (scope == state.scope) return;
    emit(state.copyWith(scope: scope, accounts: const [], summary: null));
    load();
  }

  Future<void> createAccount({
    required String name,
    String? icon,
    int? currentBalance,
    AccountType? accountType,
    DataScope? scope,
  }) async {
    try {
      final res = await _repo.assetAccountCreate(
        name: name,
        icon: icon,
        currentBalance: currentBalance,
        accountType: accountType,
        scope: scope ?? state.scope,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建账户失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> updateAccount({
    required int id,
    String? name,
    String? icon,
    int? currentBalance,
    AccountType? accountType,
    DataScope? scope,
  }) async {
    try {
      final res = await _repo.assetAccountUpdate(
        id: id,
        name: name,
        icon: icon,
        currentBalance: currentBalance,
        accountType: accountType,
        scope: scope,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '更新账户失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> deleteAccount(int id) async {
    try {
      final res = await _repo.assetAccountDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除账户失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
