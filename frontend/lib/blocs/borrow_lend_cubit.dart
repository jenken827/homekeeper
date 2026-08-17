import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/borrow_lend_api.pb.dart';

class BorrowLendState {
  final bool isLoading;
  final List<BorrowLendItem> items;
  final int totalLendOut;
  final int totalBorrowed;
  final String? error;
  // 归还列表相关
  final List<BorrowLendRepaymentItem> repayments;
  final int repayBorrowLendId;
  final bool repayLoading;
  final int repaidAmount;
  final int remainingAmount;
  final bool isSettled;

  BorrowLendState({
    this.isLoading = false,
    this.items = const [],
    this.totalLendOut = 0,
    this.totalBorrowed = 0,
    this.error,
    this.repayments = const [],
    this.repayBorrowLendId = 0,
    this.repayLoading = false,
    this.repaidAmount = 0,
    this.remainingAmount = 0,
    this.isSettled = false,
  });

  BorrowLendState copyWith({
    bool? isLoading,
    List<BorrowLendItem>? items,
    int? totalLendOut,
    int? totalBorrowed,
    String? error,
    List<BorrowLendRepaymentItem>? repayments,
    int? repayBorrowLendId,
    bool? repayLoading,
    int? repaidAmount,
    int? remainingAmount,
    bool? isSettled,
  }) {
    return BorrowLendState(
      isLoading: isLoading ?? this.isLoading,
      items: items ?? this.items,
      totalLendOut: totalLendOut ?? this.totalLendOut,
      totalBorrowed: totalBorrowed ?? this.totalBorrowed,
      error: error,
      repayments: repayments ?? this.repayments,
      repayBorrowLendId: repayBorrowLendId ?? this.repayBorrowLendId,
      repayLoading: repayLoading ?? this.repayLoading,
      repaidAmount: repaidAmount ?? this.repaidAmount,
      remainingAmount: remainingAmount ?? this.remainingAmount,
      isSettled: isSettled ?? this.isSettled,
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
      emit(state.copyWith(
        isLoading: false,
        items: allItems,
        // 汇总由后端按剩余金额计算（扣除已归还部分）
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

  /// 加载指定借贷条目的归还记录列表
  Future<void> loadRepayments(int borrowLendId) async {
    emit(state.copyWith(
      repayLoading: true,
      repayBorrowLendId: borrowLendId,
      error: null,
    ));
    try {
      final res = await _repo.borrowLendRepaymentList(borrowLendId);
      if (!res.success) {
        emit(state.copyWith(
          repayLoading: false,
          error: res.message ?? '加载归还记录失败',
        ));
        return;
      }
      final data = res.data;
      emit(state.copyWith(
        repayLoading: false,
        repayments: data?.list ?? const [],
        repaidAmount: data?.repaidAmount.toInt() ?? 0,
        remainingAmount: data?.remainingAmount.toInt() ?? 0,
        isSettled: data?.isSettled ?? false,
      ));
    } catch (e) {
      emit(state.copyWith(repayLoading: false, error: e.toString()));
    }
  }

  /// 添加归还记录（成功后刷新归还列表与主列表）
  Future<void> addRepayment({
    required int borrowLendId,
    required int amount,
    required int assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    try {
      final res = await _repo.borrowLendRepaymentCreate(
        borrowLendId: borrowLendId,
        amount: amount,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '添加归还失败'));
        return;
      }
      await loadRepayments(borrowLendId);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  /// 删除归还记录（成功后刷新归还列表与主列表）
  Future<void> deleteRepayment(int id, int borrowLendId) async {
    try {
      final res = await _repo.borrowLendRepaymentDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除归还失败'));
        return;
      }
      await loadRepayments(borrowLendId);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
