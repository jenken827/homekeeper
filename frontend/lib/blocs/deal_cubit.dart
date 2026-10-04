import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/deal_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

/// 往来页状态
class DealState {
  final bool isLoading;
  final List<DealEntryItem> entries;
  final int totalReceivable;
  final int totalPayable;
  final int openCount;
  final int overdueCount;
  final DealDirection? filterDirection;
  final DealStatus? filterStatus;
  final String? error;

  DealState({
    this.isLoading = false,
    this.entries = const [],
    this.totalReceivable = 0,
    this.totalPayable = 0,
    this.openCount = 0,
    this.overdueCount = 0,
    this.filterDirection,
    this.filterStatus,
    this.error,
  });

  DealState copyWith({
    bool? isLoading,
    List<DealEntryItem>? entries,
    int? totalReceivable,
    int? totalPayable,
    int? openCount,
    int? overdueCount,
    DealDirection? filterDirection,
    DealStatus? filterStatus,
    String? error,
  }) {
    return DealState(
      isLoading: isLoading ?? this.isLoading,
      entries: entries ?? this.entries,
      totalReceivable: totalReceivable ?? this.totalReceivable,
      totalPayable: totalPayable ?? this.totalPayable,
      openCount: openCount ?? this.openCount,
      overdueCount: overdueCount ?? this.overdueCount,
      filterDirection: filterDirection ?? this.filterDirection,
      filterStatus: filterStatus ?? this.filterStatus,
      error: error,
    );
  }
}

class DealCubit extends Cubit<DealState> {
  final ServerRepository _repo;

  DealCubit(this._repo) : super(DealState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final listRes = await _repo.dealEntryList(
        direction: state.filterDirection,
        status: state.filterStatus,
      );
      if (!listRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: listRes.message ?? '加载往来失败',
        ));
        return;
      }
      final summaryRes = await _repo.dealSummary();
      emit(state.copyWith(
        isLoading: false,
        entries: listRes.data?.list ?? const [],
        totalReceivable: summaryRes.data?.totalReceivable.toInt() ?? 0,
        totalPayable: summaryRes.data?.totalPayable.toInt() ?? 0,
        openCount: summaryRes.data?.openCount.toInt() ?? 0,
        overdueCount: summaryRes.data?.overdueCount.toInt() ?? 0,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 方向筛选；传 null 表示全部
  Future<void> filterByDirection(DealDirection? direction) async {
    emit(DealState(
      filterDirection: direction,
      filterStatus: state.filterStatus,
    ));
    await load();
  }

  /// 结清状态筛选；传 null 表示全部
  Future<void> filterByStatus(DealStatus? status) async {
    emit(DealState(
      filterDirection: state.filterDirection,
      filterStatus: status,
    ));
    await load();
  }

  Future<void> createEntry({
    required DealDirection direction,
    required int amount,
    required int assetAccountId,
    DealKind? kind,
    String? counterparty,
    int? categoryId,
    String? recordDate,
    String? dueDate,
    String? note,
  }) async {
    final res = await _repo.dealEntryCreate(
      direction: direction,
      amount: amount,
      assetAccountId: assetAccountId,
      kind: kind,
      counterparty: counterparty,
      categoryId: categoryId,
      recordDate: recordDate,
      dueDate: dueDate,
      note: note,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '创建失败'));
      return;
    }
    await load();
  }

  Future<void> updateEntry({
    required int id,
    DealKind? kind,
    String? counterparty,
    int? amount,
    int? assetAccountId,
    int? categoryId,
    String? recordDate,
    String? dueDate,
    String? note,
  }) async {
    final res = await _repo.dealEntryUpdate(
      id: id,
      kind: kind,
      counterparty: counterparty,
      amount: amount,
      assetAccountId: assetAccountId,
      categoryId: categoryId,
      recordDate: recordDate,
      dueDate: dueDate,
      note: note,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '更新失败'));
      return;
    }
    await load();
  }

  Future<void> deleteEntry(int id) async {
    final res = await _repo.dealEntryDelete(id);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '删除失败'));
      return;
    }
    await load();
  }

  /// 创建结算单（核销）
  Future<void> createSettlement({
    required DealDirection direction,
    required int amount,
    required int assetAccountId,
    required List<DealAllocationInput> allocations,
    int fee = 0,
    int? transferAccountId,
    String? recordDate,
    String? note,
  }) async {
    final res = await _repo.dealSettlementCreate(
      direction: direction,
      amount: amount,
      assetAccountId: assetAccountId,
      allocations: allocations,
      fee: fee,
      transferAccountId: transferAccountId,
      recordDate: recordDate,
      note: note,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '结算失败'));
      return;
    }
    await load();
  }

  Future<void> deleteSettlement(int id) async {
    final res = await _repo.dealSettlementDelete(id);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '删除结算失败'));
      return;
    }
    await load();
  }
}
