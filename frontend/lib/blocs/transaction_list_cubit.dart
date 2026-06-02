import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/category_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';

class TransactionListState {
  final bool isLoading;
  final List<TransactionItem> transactions;
  final TransactionType filterType;
  final bool hasMore;
  final int page;
  final String? error;
  final int refreshToken; // 用于触发刷新
  final Map<int, Category> categoryMap;
  final double scrollOffset; // 保存滚动位置
  final bool needsScrollRestore; // 刷新后需要恢复滚动位置

  TransactionListState({
    this.isLoading = false,
    this.transactions = const [],
    this.filterType = TransactionType.EXPENSE,
    this.hasMore = true,
    this.page = 1,
    this.error,
    this.refreshToken = 0,
    this.categoryMap = const {},
    this.scrollOffset = 0.0,
    this.needsScrollRestore = false,
  });

  TransactionListState copyWith({
    bool? isLoading,
    List<TransactionItem>? transactions,
    TransactionType? filterType,
    bool? hasMore,
    int? page,
    String? error,
    int? refreshToken,
    Map<int, Category>? categoryMap,
    double? scrollOffset,
    bool? needsScrollRestore,
  }) {
    return TransactionListState(
      isLoading: isLoading ?? this.isLoading,
      transactions: transactions ?? this.transactions,
      filterType: filterType ?? this.filterType,
      hasMore: hasMore ?? this.hasMore,
      page: page ?? this.page,
      error: error,
      refreshToken: refreshToken ?? this.refreshToken,
      categoryMap: categoryMap ?? this.categoryMap,
      scrollOffset: scrollOffset ?? this.scrollOffset,
      needsScrollRestore: needsScrollRestore ?? this.needsScrollRestore,
    );
  }
}

class TransactionListCubit extends Cubit<TransactionListState> {
  final ServerRepository _repo;

  TransactionListCubit(this._repo) : super(TransactionListState());

  Future<void> load() async {
    emit(
      state.copyWith(
        isLoading: true,
        error: null,
        page: 1,
        transactions: [],
        hasMore: true,
      ),
    );
    await _fetch(page: 1);
  }

  Future<void> loadMore() async {
    if (state.isLoading || !state.hasMore) return;
    final nextPage = state.page + 1;
    emit(state.copyWith(isLoading: true, page: nextPage));
    await _fetch(page: nextPage, append: true);
  }

  Future<void> _fetch({required int page, bool append = false}) async {
    try {
      final txRes = await _repo.transactionList(
        page: page,
        pageSize: 20,
        type: state.filterType,
      );
      
      // 检查 API 调用是否成功
      if (!txRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: txRes.message ?? 'Failed to load transactions',
        ));
        return;
      }
      
      final catRes = await _repo.categoryList();

      final newList = txRes.data?.list ?? [];
      final allList = append ? [...state.transactions, ...newList] : newList;
      final catMap = <int, Category>{
        for (var c in (catRes.data?.list ?? <Category>[])) c.id.toInt(): c,
      };

      emit(
        state.copyWith(
          isLoading: false,
          transactions: List<TransactionItem>.from(allList),
          hasMore: newList.length >= 20,
          categoryMap: catMap,
        ),
      );
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  void setTypeFilter(TransactionType type) {
    emit(
      state.copyWith(
        filterType: type,
        page: 1,
        transactions: [],
        hasMore: true,
        refreshToken: state.refreshToken + 1,
      ),
    );
    load();
  }

  void saveScrollOffset(double offset) {
    emit(state.copyWith(scrollOffset: offset));
  }

  void clearScrollRestoreFlag() {
    emit(state.copyWith(needsScrollRestore: false));
  }

  /// 刷新列表但不清空数据，保持滚动位置
  Future<void> refreshPreservingScroll() async {
    emit(state.copyWith(
      refreshToken: state.refreshToken + 1,
      needsScrollRestore: true,
    ));
    await _fetch(page: 1);
  }

  void refresh() {
    emit(state.copyWith(refreshToken: state.refreshToken + 1));
    load();
  }

  Future<void> deleteTransaction(int id) async {
    try {
      await _repo.transactionDelete(id);
      final updated = state.transactions
          .where((t) => t.id.toInt() != id)
          .toList();
      emit(state.copyWith(transactions: updated));
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
