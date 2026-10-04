import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

class AssetAccountState {
  final bool isLoading;
  final List<AssetAccount> accounts;
  final AssetAccountSummaryRespData? summary;
  final String? error;

  AssetAccountState({
    this.isLoading = false,
    this.accounts = const [],
    this.summary,
    this.error,
  });

  AssetAccountState copyWith({
    bool? isLoading,
    List<AssetAccount>? accounts,
    AssetAccountSummaryRespData? summary,
    String? error,
  }) {
    return AssetAccountState(
      isLoading: isLoading ?? this.isLoading,
      accounts: accounts ?? this.accounts,
      summary: summary ?? this.summary,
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
      final accRes = await _repo.assetAccountList();
      if (!accRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: accRes.message ?? 'Failed to load accounts',
        ));
        return;
      }
      
      final sumRes = await _repo.assetAccountSummary();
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

  Future<void> createAccount({
    required String name,
    String? icon,
    int? currentBalance,
    AccountType? accountType,
  }) async {
    try {
      final res = await _repo.assetAccountCreate(
        name: name,
        icon: icon,
        currentBalance: currentBalance,
        accountType: accountType,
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
  }) async {
    try {
      final res = await _repo.assetAccountUpdate(
        id: id,
        name: name,
        icon: icon,
        currentBalance: currentBalance,
        accountType: accountType,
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
