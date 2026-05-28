import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';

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
        final batchRes = await _repo.transactionStatsBatch(
          startDate: startDate,
          endDate: endDate,
          categoryStatsType: state.categoryStatsType,
        );
        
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
        ));
      } else {
        // 按月/年模式
        final year = state.currentMonth.year;
        final month = state.isYearly ? null : state.currentMonth.month;
        final batchRes = await _repo.transactionStatsBatch(
          year: year,
          month: month,
          categoryStatsType: state.categoryStatsType,
        );
        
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
        ));
      }
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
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
