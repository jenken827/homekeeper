import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

class AssetAccountState {
  final bool isLoading;
  final List<AssetAccount> accounts;
  final String? error;

  AssetAccountState({
    this.isLoading = false,
    this.accounts = const [],
    this.error,
  });

  AssetAccountState copyWith({
    bool? isLoading,
    List<AssetAccount>? accounts,
    String? error,
  }) {
    return AssetAccountState(
      isLoading: isLoading ?? this.isLoading,
      accounts: accounts ?? this.accounts,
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
      final res = await _repo.assetAccountList();
      emit(state.copyWith(isLoading: false, accounts: res.data?.list ?? []));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  Future<void> createAccount({
    required String name,
    required AssetAccountType type,
  }) async {
    try {
      await _repo.assetAccountCreate(name: name, type: type);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> deleteAccount(int id) async {
    try {
      await _repo.assetAccountDelete(id);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
