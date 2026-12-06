import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/asset_account_api.pb.dart';
import 'package:homekeeper/proto/native/category_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/tag_api.pb.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';

class TransactionListState {
  final bool isLoading;
  final List<TransactionItem> transactions;
  final TransactionType filterType;
  final bool hasMore;
  final int page;
  final String? error;
  final int refreshToken;
  final double scrollOffset;
  final bool needsScrollRestore;

  // 月份筛选
  final int selectedYear;
  final int selectedMonth;

  // 多维筛选
  final int? selectedCategoryId;
  final int? selectedAccountId;
  final List<int> selectedTagIds;

  // 搜索
  final String keyword;

  /// 我的 / 群组共享流水
  final DataScope scope;
  final int? groupId;

  // 筛选用的数据源
  final Map<int, Category> categoryMap;
  final List<AssetAccountView> accounts;
  final List<Tag> tags;

  TransactionListState({
    this.isLoading = false,
    this.transactions = const [],
    this.filterType = TransactionType.EXPENSE,
    this.hasMore = true,
    this.page = 1,
    this.error,
    this.refreshToken = 0,
    this.scrollOffset = 0.0,
    this.needsScrollRestore = false,
    int? selectedYear,
    int? selectedMonth,
    this.selectedCategoryId,
    this.selectedAccountId,
    this.selectedTagIds = const [],
    this.keyword = '',
    this.scope = DataScope.DATA_SCOPE_PRIVATE,
    this.groupId,
    this.categoryMap = const {},
    this.accounts = const [],
    this.tags = const [],
  })  : selectedYear = selectedYear ?? DateTime.now().year,
        selectedMonth = selectedMonth ?? DateTime.now().month;

  TransactionListState copyWith({
    bool? isLoading,
    List<TransactionItem>? transactions,
    TransactionType? filterType,
    bool? hasMore,
    int? page,
    String? error,
    int? refreshToken,
    double? scrollOffset,
    bool? needsScrollRestore,
    int? selectedYear,
    int? selectedMonth,
    int? selectedCategoryId,
    bool clearCategoryId = false,
    int? selectedAccountId,
    bool clearAccountId = false,
    List<int>? selectedTagIds,
    String? keyword,
    DataScope? scope,
    int? groupId,
    Map<int, Category>? categoryMap,
    List<AssetAccountView>? accounts,
    List<Tag>? tags,
  }) {
    return TransactionListState(
      isLoading: isLoading ?? this.isLoading,
      transactions: transactions ?? this.transactions,
      filterType: filterType ?? this.filterType,
      hasMore: hasMore ?? this.hasMore,
      page: page ?? this.page,
      error: error,
      refreshToken: refreshToken ?? this.refreshToken,
      scrollOffset: scrollOffset ?? this.scrollOffset,
      needsScrollRestore: needsScrollRestore ?? this.needsScrollRestore,
      selectedYear: selectedYear ?? this.selectedYear,
      selectedMonth: selectedMonth ?? this.selectedMonth,
      selectedCategoryId:
          clearCategoryId ? null : (selectedCategoryId ?? this.selectedCategoryId),
      selectedAccountId:
          clearAccountId ? null : (selectedAccountId ?? this.selectedAccountId),
      selectedTagIds: selectedTagIds ?? this.selectedTagIds,
      keyword: keyword ?? this.keyword,
      scope: scope ?? this.scope,
      groupId: groupId ?? this.groupId,
      categoryMap: categoryMap ?? this.categoryMap,
      accounts: accounts ?? this.accounts,
      tags: tags ?? this.tags,
    );
  }

  /// 当前月份的起止日期字符串
  /// startDate: 本月1号
  /// endDate: 下月1号（查询时用 < 而非 <=，避免漏掉月末有时间分量的记录）
  String get startDate =>
      '$selectedYear-${selectedMonth.toString().padLeft(2, '0')}-01';
  String get endDate {
    final nextMonth = selectedMonth == 12 ? 1 : selectedMonth + 1;
    final nextYear = selectedMonth == 12 ? selectedYear + 1 : selectedYear;
    return '$nextYear-${nextMonth.toString().padLeft(2, '0')}-01';
  }

  /// 是否有任何额外筛选条件
  bool get hasActiveFilters =>
      selectedCategoryId != null ||
      selectedAccountId != null ||
      selectedTagIds.isNotEmpty ||
      keyword.isNotEmpty;
}

class TransactionListCubit extends Cubit<TransactionListState> {
  final ServerRepository _repo;

  TransactionListCubit(this._repo) : super(TransactionListState());

  Future<void> load() async {
    emit(state.copyWith(
      isLoading: true,
      error: null,
      page: 1,
      transactions: [],
      hasMore: true,
    ));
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
        startDate: state.startDate,
        endDate: state.endDate,
        categoryId: state.selectedCategoryId,
        assetAccountId: state.selectedAccountId,
        tagIds: state.selectedTagIds,
        scope: state.scope,
        groupId: state.groupId,
      );

      if (!txRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: txRes.message ?? 'Failed to load transactions',
        ));
        return;
      }

      // 按关键词前端过滤
      var newList = txRes.data?.list ?? <TransactionItem>[];
      if (state.keyword.isNotEmpty) {
        final kw = state.keyword.toLowerCase();
        newList = newList.where((tx) {
          final noteMatch = tx.note.toLowerCase().contains(kw);
          final catMatch = tx.categoryName.toLowerCase().contains(kw);
          final accountMatch =
              tx.assetAccountName.toLowerCase().contains(kw);
          return noteMatch || catMatch || accountMatch;
        }).toList();
      }

      final allList = append ? [...state.transactions, ...newList] : newList;

      emit(state.copyWith(
        isLoading: false,
        transactions: List<TransactionItem>.from(allList),
        hasMore: newList.length >= 20,
      ));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  /// 加载筛选所需数据（分类、账户、标签）
  Future<void> loadFilterData() async {
    try {
      final results = await Future.wait([
        _repo.categoryList(),
        _repo.assetAccountList(),
        _repo.tagList(),
      ]);

      final catRes = results[0] as dynamic;
      final accRes = results[1] as dynamic;
      final tagRes = results[2] as dynamic;

      emit(state.copyWith(
        categoryMap: {
          for (var c in (catRes.data?.list ?? <Category>[]))
            c.id.toInt(): c,
        },
        accounts: accRes.data?.list ?? <AssetAccountView>[],
        tags: tagRes.data?.list ?? <Tag>[],
      ));
    } catch (_) {
      // 筛选数据加载失败不影响主列表
    }
  }

  /// 切换「我的 / 群组」流水
  void setScope(DataScope scope, {int? groupId}) {
    if (scope == state.scope && groupId == state.groupId) return;
    emit(state.copyWith(
      scope: scope,
      groupId: groupId ?? state.groupId,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void setTypeFilter(TransactionType type) {
    emit(state.copyWith(
      filterType: type,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void setMonth(int year, int month) {
    emit(state.copyWith(
      selectedYear: year,
      selectedMonth: month,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void previousMonth() {
    final y = state.selectedYear;
    final m = state.selectedMonth;
    setMonth(m == 1 ? y - 1 : y, m == 1 ? 12 : m - 1);
  }

  void nextMonth() {
    final y = state.selectedYear;
    final m = state.selectedMonth;
    setMonth(m == 12 ? y + 1 : y, m == 12 ? 1 : m + 1);
  }

  void setCategoryFilter(int? categoryId) {
    emit(state.copyWith(
      selectedCategoryId: categoryId,
      clearCategoryId: categoryId == null,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void setAccountFilter(int? accountId) {
    emit(state.copyWith(
      selectedAccountId: accountId,
      clearAccountId: accountId == null,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void setTagFilter(List<int> tagIds) {
    emit(state.copyWith(
      selectedTagIds: tagIds,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  /// 一次性应用多个筛选条件，避免多次 emit+load 导致状态互相覆盖
  void applyFilters({int? categoryId, int? accountId, required List<int> tagIds}) {
    emit(state.copyWith(
      selectedCategoryId: categoryId,
      clearCategoryId: categoryId == null,
      selectedAccountId: accountId,
      clearAccountId: accountId == null,
      selectedTagIds: tagIds,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void setKeyword(String keyword) {
    emit(state.copyWith(
      keyword: keyword,
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void clearAllFilters() {
    emit(state.copyWith(
      selectedCategoryId: null,
      clearCategoryId: true,
      selectedAccountId: null,
      clearAccountId: true,
      selectedTagIds: [],
      keyword: '',
      page: 1,
      transactions: [],
      hasMore: true,
      refreshToken: state.refreshToken + 1,
    ));
    load();
  }

  void saveScrollOffset(double offset) {
    emit(state.copyWith(scrollOffset: offset));
  }

  void clearScrollRestoreFlag() {
    emit(state.copyWith(needsScrollRestore: false));
  }

  /// 刷新列表并尝试保持滚动位置
  Future<void> refreshPreservingScroll() async {
    final savedOffset = state.scrollOffset;
    emit(state.copyWith(
      refreshToken: state.refreshToken + 1,
      page: 1,
      transactions: [],
      hasMore: true,
      needsScrollRestore: true,
      scrollOffset: savedOffset,
    ));
    await _fetch(page: 1);
  }

  void refresh() {
    emit(state.copyWith(refreshToken: state.refreshToken + 1));
    load();
  }

  Future<void> deleteTransaction(int id) async {
    try {
      final res = await _repo.transactionDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除失败'));
        return;
      }
      final updated = state.transactions
          .where((t) => t.id.toInt() != id)
          .toList();
      emit(state.copyWith(transactions: updated));
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
