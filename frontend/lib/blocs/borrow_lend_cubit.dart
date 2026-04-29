import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/borrow_lend_api.pb.dart';

class BorrowLendState {
  final bool isLoading;
  final List<BorrowLendItem> items;
  final int totalLendOut;
  final int totalBorrowed;
  final String? error;

  BorrowLendState({
    this.isLoading = false,
    this.items = const [],
    this.totalLendOut = 0,
    this.totalBorrowed = 0,
    this.error,
  });

  BorrowLendState copyWith({
    bool? isLoading,
    List<BorrowLendItem>? items,
    int? totalLendOut,
    int? totalBorrowed,
    String? error,
  }) {
    return BorrowLendState(
      isLoading: isLoading ?? this.isLoading,
      items: items ?? this.items,
      totalLendOut: totalLendOut ?? this.totalLendOut,
      totalBorrowed: totalBorrowed ?? this.totalBorrowed,
      error: error,
    );
  }
}

class BorrowLendCubit extends Cubit<BorrowLendState> {
  final ServerRepository _repo;

  BorrowLendCubit(this._repo) : super(BorrowLendState());

  Future<void> load({BorrowLendType? type, bool? isReturned}) async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final res = await _repo.borrowLendList(
        type: type,
        isReturned: isReturned,
      );
      final data = res.data;
      emit(state.copyWith(
        isLoading: false,
        items: data?.list ?? [],
        totalLendOut: data?.totalLendOut.toInt() ?? 0,
        totalBorrowed: data?.totalBorrowed.toInt() ?? 0,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  Future<void> create({
    required BorrowLendType type,
    required int amount,
    required String counterparty,
    int? assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    try {
      await _repo.borrowLendCreate(
        type: type,
        amount: amount,
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      );
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> update({
    required int id,
    BorrowLendType? type,
    int? amount,
    String? counterparty,
    int? assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    try {
      await _repo.borrowLendUpdate(
        id: id,
        type: type,
        amount: amount,
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      );
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> delete(int id) async {
    try {
      await _repo.borrowLendDelete(id);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> setReturned(int id, bool isReturned) async {
    try {
      await _repo.borrowLendReturn(id, isReturned);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
