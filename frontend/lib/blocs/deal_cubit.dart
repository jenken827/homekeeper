import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/deal_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

/// 往来页状态
///
/// 页面默认展示**分组**（按 往来账户 + 方向 + 场景 聚合）：信用卡一个月上百笔消费
/// 逐条铺开会把借贷这类少量但重要的账目淹没。点开某个分组才加载它的明细。
class DealState {
  final bool isLoading;
  final List<DealEntryGroup> groups;

  /// 当前展开的分组；为空表示在分组列表层
  final DealEntryGroup? activeGroup;

  /// 展开分组的明细
  final List<DealEntryItem> entries;

  final int totalReceivable;
  final int totalPayable;
  final int openCount;
  final int overdueCount;
  final DealDirection? filterDirection;

  /// 是否展示已结清；默认 false
  final bool includeSettled;
  final String? error;

  DealState({
    this.isLoading = false,
    this.groups = const [],
    this.activeGroup,
    this.entries = const [],
    this.totalReceivable = 0,
    this.totalPayable = 0,
    this.openCount = 0,
    this.overdueCount = 0,
    this.filterDirection,
    this.includeSettled = false,
    this.error,
  });

  DealState copyWith({
    bool? isLoading,
    List<DealEntryGroup>? groups,
    DealEntryGroup? activeGroup,
    bool clearActiveGroup = false,
    List<DealEntryItem>? entries,
    int? totalReceivable,
    int? totalPayable,
    int? openCount,
    int? overdueCount,
    DealDirection? filterDirection,
    bool clearFilterDirection = false,
    bool? includeSettled,
    String? error,
  }) {
    return DealState(
      isLoading: isLoading ?? this.isLoading,
      groups: groups ?? this.groups,
      activeGroup: clearActiveGroup ? null : (activeGroup ?? this.activeGroup),
      entries: entries ?? this.entries,
      totalReceivable: totalReceivable ?? this.totalReceivable,
      totalPayable: totalPayable ?? this.totalPayable,
      openCount: openCount ?? this.openCount,
      overdueCount: overdueCount ?? this.overdueCount,
      filterDirection:
          clearFilterDirection ? null : (filterDirection ?? this.filterDirection),
      includeSettled: includeSettled ?? this.includeSettled,
      error: error,
    );
  }
}

class DealCubit extends Cubit<DealState> {
  final ServerRepository _repo;

  DealCubit(this._repo) : super(DealState());

  /// 加载分组列表（页面主视图）
  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final groupRes = await _repo.dealEntryGroupList(
        direction: state.filterDirection,
        includeSettled: state.includeSettled,
      );
      if (!groupRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: groupRes.message ?? '加载往来失败',
        ));
        return;
      }
      final summaryRes = await _repo.dealSummary();
      emit(state.copyWith(
        isLoading: false,
        groups: groupRes.data?.list ?? const [],
        clearActiveGroup: true,
        entries: const [],
        totalReceivable: summaryRes.data?.totalReceivable.toInt() ?? 0,
        totalPayable: summaryRes.data?.totalPayable.toInt() ?? 0,
        openCount: summaryRes.data?.openCount.toInt() ?? 0,
        overdueCount: summaryRes.data?.overdueCount.toInt() ?? 0,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 展开某个分组的明细
  Future<void> openGroup(DealEntryGroup group) async {
    emit(state.copyWith(isLoading: true, activeGroup: group, error: null));
    try {
      final res = await _repo.dealEntryList(
        direction: group.direction,
        assetAccountId: group.assetAccountId,
        includeSettled: state.includeSettled,
        pageSize: 200,
      );
      if (!res.success) {
        emit(state.copyWith(
          isLoading: false,
          error: res.message ?? '加载明细失败',
        ));
        return;
      }
      emit(state.copyWith(
        isLoading: false,
        entries: res.data?.list ?? const [],
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 返回分组列表层
  void closeGroup() {
    emit(state.copyWith(clearActiveGroup: true, entries: const []));
  }

  /// 方向筛选；传 null 表示全部
  Future<void> filterByDirection(DealDirection? direction) async {
    emit(DealState(
      filterDirection: direction,
      includeSettled: state.includeSettled,
    ));
    await load();
  }

  /// 是否展示已结清
  Future<void> toggleIncludeSettled(bool value) async {
    emit(DealState(
      filterDirection: state.filterDirection,
      includeSettled: value,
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
  ///
  /// [autoFifo] = true 时按 [scope] 自动核销，不需要 [allocations]。
  Future<void> createSettlement({
    required DealDirection direction,
    required int amount,
    required int assetAccountId,
    List<DealAllocationInput> allocations = const [],
    int fee = 0,
    int? transferAccountId,
    String? recordDate,
    String? note,
    bool autoFifo = false,
    DealSettleScope? scope,
    int? categoryId,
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
      autoFifo: autoFifo,
      scope: scope,
      categoryId: categoryId,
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
