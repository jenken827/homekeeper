import 'package:fixnum/fixnum.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';

/// 统计时间模式
enum StatsPeriodMode {
  monthly, // 按月/年
  custom, // 自定义区间
}

class StatsState {
  final bool isLoading;
  final StatsPeriodMode periodMode;

  // 按月/年模式
  final DateTime currentMonth;
  final bool isYearly;

  // 自定义区间模式
  final DateTime? customStartDate;
  final DateTime? customEndDate;

  // 数据
  final TransactionSummaryRespData? summary;
  final TransactionType categoryStatsType;
  final List<CategoryStat> categoryStats;
  final List<AssetAccountStat> accountStats;
  final List<TagStat> tagStats;

  /// 折线图数据（已按展示粒度补齐空档）
  final List<TransactionTrendPoint> trend;
  final TrendGranularity trendGranularity;
  /// 我的 / 群组共享账
  final DataScope scope;
  final int? groupId;
  final String? error;

  StatsState({
    this.isLoading = false,
    this.periodMode = StatsPeriodMode.monthly,
    DateTime? currentMonth,
    this.isYearly = false,
    this.customStartDate,
    this.customEndDate,
    this.summary,
    this.categoryStatsType = TransactionType.EXPENSE,
    this.categoryStats = const [],
    this.accountStats = const [],
    this.tagStats = const [],
    this.trend = const [],
    this.trendGranularity = TrendGranularity.TREND_DAY,
    this.scope = DataScope.DATA_SCOPE_PRIVATE,
    this.groupId,
    this.error,
  }) : currentMonth = currentMonth ?? DateTime.now();

  StatsState copyWith({
    bool? isLoading,
    StatsPeriodMode? periodMode,
    DateTime? currentMonth,
    bool? isYearly,
    DateTime? customStartDate,
    DateTime? customEndDate,
    TransactionSummaryRespData? summary,
    TransactionType? categoryStatsType,
    List<CategoryStat>? categoryStats,
    List<AssetAccountStat>? accountStats,
    List<TagStat>? tagStats,
    List<TransactionTrendPoint>? trend,
    TrendGranularity? trendGranularity,
    DataScope? scope,
    int? groupId,
    String? error,
  }) {
    return StatsState(
      isLoading: isLoading ?? this.isLoading,
      periodMode: periodMode ?? this.periodMode,
      currentMonth: currentMonth ?? this.currentMonth,
      isYearly: isYearly ?? this.isYearly,
      customStartDate: customStartDate ?? this.customStartDate,
      customEndDate: customEndDate ?? this.customEndDate,
      summary: summary ?? this.summary,
      categoryStatsType: categoryStatsType ?? this.categoryStatsType,
      categoryStats: categoryStats ?? this.categoryStats,
      accountStats: accountStats ?? this.accountStats,
      tagStats: tagStats ?? this.tagStats,
      trend: trend ?? this.trend,
      trendGranularity: trendGranularity ?? this.trendGranularity,
      scope: scope ?? this.scope,
      groupId: groupId ?? this.groupId,
      error: error,
    );
  }
}

class StatsCubit extends Cubit<StatsState> {
  final ServerRepository _repo;

  StatsCubit(this._repo) : super(StatsState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    await _fetch();
  }

  Future<void> _fetch() async {
    try {
      if (state.periodMode == StatsPeriodMode.custom) {
        // 自定义区间模式
        if (state.customStartDate == null || state.customEndDate == null) {
          emit(state.copyWith(isLoading: false));
          return;
        }
        final startDate = DateFormat('yyyy-MM-dd').format(state.customStartDate!);
        final endDate = DateFormat('yyyy-MM-dd').format(state.customEndDate!);
        final granularity = _granularityFor(
          yearly: false,
          start: state.customStartDate,
          end: state.customEndDate,
        );
        // 两个请求并行发出，别串行等
        final batchFuture = _repo.transactionStatsBatch(
          startDate: startDate,
          endDate: endDate,
          categoryStatsType: state.categoryStatsType,
          scope: state.scope, groupId: state.groupId,
        );
        final trendFuture = _repo.transactionTrend(
          startDate: startDate,
          endDate: endDate,
          granularity: granularity,
          scope: state.scope, groupId: state.groupId,
        );
        final batchRes = await batchFuture;
        final trendRes = await trendFuture;
        
        if (!batchRes.success) {
          emit(state.copyWith(
            isLoading: false,
            error: batchRes.message ?? 'Failed to load stats',
          ));
          return;
        }
        
        final batchData = batchRes.data;
        emit(state.copyWith(
          isLoading: false,
          summary: batchData?.summary,
          categoryStats: batchData?.categoryStats ?? [],
          accountStats: batchData?.accountStats ?? [],
          tagStats: batchData?.tagStats ?? [],
          trend: _fillGaps(
            trendRes.data?.points ?? const [],
            state.customStartDate!,
            state.customEndDate!,
            granularity,
          ),
          trendGranularity: granularity,
        ));
      } else {
        // 按月/年模式
        final year = state.currentMonth.year;
        final month = state.isYearly ? null : state.currentMonth.month;
        final rangeStart = state.isYearly
            ? DateTime(year, 1, 1)
            : DateTime(year, state.currentMonth.month, 1);
        final rangeEnd = state.isYearly
            ? DateTime(year, 12, 31)
            : DateTime(year, state.currentMonth.month + 1, 0);
        final granularity = _granularityFor(yearly: state.isYearly);
        final batchFuture = _repo.transactionStatsBatch(
          year: year,
          month: month,
          categoryStatsType: state.categoryStatsType,
          scope: state.scope, groupId: state.groupId,
        );
        final trendFuture = _repo.transactionTrend(
          startDate: DateFormat('yyyy-MM-dd').format(rangeStart),
          endDate: DateFormat('yyyy-MM-dd').format(rangeEnd),
          granularity: granularity,
          scope: state.scope, groupId: state.groupId,
        );
        final batchRes = await batchFuture;
        final trendRes = await trendFuture;
        
        if (!batchRes.success) {
          emit(state.copyWith(
            isLoading: false,
            error: batchRes.message ?? 'Failed to load stats',
          ));
          return;
        }
        
        final batchData = batchRes.data;
        emit(state.copyWith(
          isLoading: false,
          summary: batchData?.summary,
          categoryStats: batchData?.categoryStats ?? [],
          accountStats: batchData?.accountStats ?? [],
          tagStats: batchData?.tagStats ?? [],
          trend: _fillGaps(
            trendRes.data?.points ?? const [],
            rangeStart,
            rangeEnd,
            granularity,
          ),
          trendGranularity: granularity,
        ));
      }
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 切换「我的 / 群组」统计
  void setScope(DataScope scope, {int? groupId}) {
    if (scope == state.scope && groupId == state.groupId) return;
    emit(state.copyWith(scope: scope, groupId: groupId ?? state.groupId));
    load();
  }

  void setPeriodMode(StatsPeriodMode mode) {
    emit(state.copyWith(periodMode: mode));
    load();
  }

  void previousMonth() {
    final prev = state.isYearly
        ? DateTime(state.currentMonth.year - 1, 1)
        : DateTime(state.currentMonth.year, state.currentMonth.month - 1);
    emit(state.copyWith(currentMonth: prev));
    load();
  }

  void nextMonth() {
    final next = state.isYearly
        ? DateTime(state.currentMonth.year + 1, 1)
        : DateTime(state.currentMonth.year, state.currentMonth.month + 1);
    if (next.isAfter(DateTime.now())) return;
    emit(state.copyWith(currentMonth: next));
    load();
  }

  void setMonth(DateTime month) {
    emit(state.copyWith(currentMonth: DateTime(month.year, month.month)));
    load();
  }

  void setYear(bool isYearly) {
    emit(state.copyWith(isYearly: isYearly));
    load();
  }

  void setCustomStartDate(DateTime date) {
    emit(state.copyWith(customStartDate: date));
    if (state.customEndDate != null) {
      load();
    }
  }

  void setCustomEndDate(DateTime date) {
    emit(state.copyWith(customEndDate: date));
    if (state.customStartDate != null) {
      load();
    }
  }

  void setCategoryStatsType(TransactionType type) {
    emit(state.copyWith(categoryStatsType: type));
    load();
  }
}

/// 折线图粒度规则（用户口径）：
/// - 月度视图 → 按天；年度视图 → 按月
/// - 自定义区间：> 60 天按月，≤ 60 天按天
TrendGranularity _granularityFor({
  required bool yearly,
  DateTime? start,
  DateTime? end,
}) {
  if (start != null && end != null) {
    final days = end.difference(start).inDays + 1;
    return days > 60
        ? TrendGranularity.TREND_MONTH
        : TrendGranularity.TREND_DAY;
  }
  return yearly ? TrendGranularity.TREND_MONTH : TrendGranularity.TREND_DAY;
}

/// 把后端返回的稀疏点补齐成连续序列（没流水的日子补 0），折线才不会断
List<TransactionTrendPoint> _fillGaps(
  List<TransactionTrendPoint> points,
  DateTime start,
  DateTime end,
  TrendGranularity granularity,
) {
  final byLabel = {for (final p in points) p.label: p};
  final out = <TransactionTrendPoint>[];

  if (granularity == TrendGranularity.TREND_MONTH) {
    var cur = DateTime(start.year, start.month, 1);
    final last = DateTime(end.year, end.month, 1);
    while (!cur.isAfter(last)) {
      final label = DateFormat('yyyy-MM').format(cur);
      out.add(byLabel[label] ??
          TransactionTrendPoint(label: label, income: Int64(0), expense: Int64(0)));
      cur = DateTime(cur.year, cur.month + 1, 1);
    }
  } else {
    var cur = DateTime(start.year, start.month, start.day);
    final last = DateTime(end.year, end.month, end.day);
    while (!cur.isAfter(last)) {
      final label = DateFormat('yyyy-MM-dd').format(cur);
      out.add(byLabel[label] ??
          TransactionTrendPoint(label: label, income: Int64(0), expense: Int64(0)));
      // 用构造函数而不是 add(Duration(days:1))，避免夏令时下跳日
      cur = DateTime(cur.year, cur.month, cur.day + 1);
    }
  }
  return out;
}
