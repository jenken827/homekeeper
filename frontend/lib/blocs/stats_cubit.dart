import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';

class StatsState {
  final bool isLoading;
  final DateTime currentMonth;
  final bool isYearly;
  final TransactionSummaryRespData? summary;
  final TransactionType categoryStatsType;
  final List<CategoryStat> categoryStats;
  final List<AssetAccountStat> accountStats;
  final String? error;

  StatsState({
    this.isLoading = false,
    DateTime? currentMonth,
    this.isYearly = false,
    this.summary,
    this.categoryStatsType = TransactionType.EXPENSE,
    this.categoryStats = const [],
    this.accountStats = const [],
    this.error,
  }) : currentMonth = currentMonth ?? DateTime.now();

  StatsState copyWith({
    bool? isLoading,
    DateTime? currentMonth,
    bool? isYearly,
    TransactionSummaryRespData? summary,
    TransactionType? categoryStatsType,
    List<CategoryStat>? categoryStats,
    List<AssetAccountStat>? accountStats,
    String? error,
  }) {
    return StatsState(
      isLoading: isLoading ?? this.isLoading,
      currentMonth: currentMonth ?? this.currentMonth,
      isYearly: isYearly ?? this.isYearly,
      summary: summary ?? this.summary,
      categoryStatsType: categoryStatsType ?? this.categoryStatsType,
      categoryStats: categoryStats ?? this.categoryStats,
      accountStats: accountStats ?? this.accountStats,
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
      final year = state.currentMonth.year;
      final month = state.isYearly ? null : state.currentMonth.month;

      final summaryRes = await _repo.transactionSummary(
        year: year,
        month: month,
      );
      final catStatsRes = await _repo.transactionCategoryStats(
        year: year,
        month: month,
        type: state.categoryStatsType,
      );
      final accStatsRes = await _repo.transactionAssetAccountStats(
        year: year,
        month: month,
      );

      emit(
        state.copyWith(
          isLoading: false,
          summary: summaryRes.data,
          categoryStats: catStatsRes.data?.list ?? [],
          accountStats: accStatsRes.data?.list ?? [],
        ),
      );
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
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

  void setCategoryStatsType(TransactionType type) {
    emit(state.copyWith(categoryStatsType: type));
    load();
  }
}
