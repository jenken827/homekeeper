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

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final res = await _repo.borrowLendList();
      if (!res.success) {
        emit(state.copyWith(
          isLoading: false,
          error: res.message ?? 'Failed to load borrow/lend records',
        ));
        return;
      }
      final data = res.data;
      final allItems = data?.list ?? <BorrowLendItem>[];
      // 汇总仅统计未归还的
      int lendOut = 0, borrowed = 0;
      for (final item in allItems) {
        if (!item.isReturned) {
          if (item.type == BorrowLendType.LEND) {
            lendOut += item.amount.toInt();
          } else {
            borrowed += item.amount.toInt();
          }
        }
      }
      emit(state.copyWith(
        isLoading: false,
        items: allItems,
        totalLendOut: lendOut,
        totalBorrowed: borrowed,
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
      final res = await _repo.borrowLendCreate(
        type: type,
        amount: amount,
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建失败'));
        return;
      }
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
      final res = await _repo.borrowLendUpdate(
        id: id,
        type: type,
        amount: amount,
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '更新失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> delete(int id) async {
    try {
      final res = await _repo.borrowLendDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> setReturned(int id, bool isReturned) async {
    try {
      final res = await _repo.borrowLendReturn(id, isReturned);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '更新状态失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
