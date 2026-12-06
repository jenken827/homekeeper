import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/group_cubit.dart';
import 'package:homekeeper/blocs/transaction_list_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/services/services.dart';
import 'package:homekeeper/utils/utils.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';
import 'package:homekeeper/widgets/scope_selector.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

class TransactionsPage extends StatefulWidget {
  final TransactionType initialFilterType;

  const TransactionsPage({
    super.key,
    this.initialFilterType = TransactionType.EXPENSE,
  });

  @override
  State<TransactionsPage> createState() => _TransactionsPageState();
}

class _TransactionsPageState extends State<TransactionsPage> {
  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider(
          create: (_) {
            final cubit =
                TransactionListCubit(context.read<ServerRepository>());
            cubit.setTypeFilter(widget.initialFilterType);
            cubit.loadFilterData();
            return cubit;
          },
        ),
        BlocProvider(
          create: (_) => GroupCubit(context.read<ServerRepository>())..load(),
        ),
      ],
      child: const _TransactionsView(),
    );
  }
}

class _TransactionsView extends StatefulWidget {
  const _TransactionsView();

  @override
  State<_TransactionsView> createState() => _TransactionsViewState();
}

class _TransactionsViewState extends State<_TransactionsView> {
  final ScrollController _scrollController = ScrollController();
  bool _isSearchMode = false;
  final TextEditingController _searchController = TextEditingController();

  @override
  void initState() {
    super.initState();
    _scrollController.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollController.removeListener(_onScroll);
    _scrollController.dispose();
    _searchController.dispose();
    super.dispose();
  }

  void _onScroll() {
    if (_scrollController.hasClients) {
      final cubit = context.read<TransactionListCubit>();
      if (!cubit.state.isLoading && !cubit.state.needsScrollRestore) {
        cubit.saveScrollOffset(_scrollController.offset);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<TransactionListCubit, TransactionListState>(
      listenWhen: (prev, curr) =>
          curr.error != null &&
          prev.error != curr.error &&
          curr.transactions.isNotEmpty,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(state.error!),
            backgroundColor: Colors.red,
          ),
        );
      },
      child: Scaffold(
        appBar: _isSearchMode ? _buildSearchBar(al) : _buildNormalAppBar(al),
        body: Column(
          children: [
            if (context.watch<GroupCubit>().state.hasGroup)
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
                child: Builder(builder: (context) {
                  final group = context.watch<GroupCubit>().state;
                  final tx = context.watch<TransactionListCubit>().state;
                  return ScopeSelector(
                    scope: tx.scope,
                    groups: group.groups,
                    groupId: tx.groupId ?? group.selectedGroupId,
                    onChanged: (v, gid) {
                      if (gid != null) {
                        context.read<GroupCubit>().select(gid);
                      }
                      context
                          .read<TransactionListCubit>()
                          .setScope(v, groupId: gid);
                    },
                  );
                }),
              ),
            _MonthSelector(),
            _FilterBar(),
            _ActiveFilterChips(),
            Expanded(
              child: BlocBuilder<TransactionListCubit, TransactionListState>(
                builder: (context, state) {
                  if (state.isLoading && state.transactions.isEmpty) {
                    return const Center(child: CircularProgressIndicator());
                  }
  
                  if (state.error != null && state.transactions.isEmpty) {
                    return Center(
                      child: Column(
                        mainAxisAlignment: MainAxisAlignment.center,
                        children: [
                          Icon(Icons.error_outline,
                              size: 48,
                              color: Theme.of(context).colorScheme.error),
                          const SizedBox(height: 16),
                          Text(
                            state.error!,
                            textAlign: TextAlign.center,
                            style: TextStyle(
                                color: Theme.of(context).colorScheme.error),
                          ),
                          const SizedBox(height: 16),
                          ElevatedButton(
                            onPressed: () =>
                                context.read<TransactionListCubit>().load(),
                            child: Text(al.transactionRetry),
                          ),
                        ],
                      ),
                    );
                  }
  
                  final transactions = state.transactions;
                  if (transactions.isEmpty) {
                    return Center(child: Text(al.transactionNoData));
                  }
  
                  return BlocListener<TransactionListCubit,
                      TransactionListState>(
                    listenWhen: (prev, curr) =>
                        curr.needsScrollRestore &&
                        !curr.isLoading &&
                        curr.transactions.isNotEmpty,
                    listener: (context, state) {
                      final cubit = context.read<TransactionListCubit>();
                      cubit.clearScrollRestoreFlag();
                      WidgetsBinding.instance.addPostFrameCallback((_) {
                        if (!_scrollController.hasClients) return;
                        final offset = cubit.state.scrollOffset;
                        if (offset > 0) {
                          final maxExtent =
                              _scrollController.position.maxScrollExtent;
                          _scrollController.jumpTo(
                              offset <= maxExtent ? offset : maxExtent);
                        }
                      });
                    },
                    child: ListView.builder(
                      controller: _scrollController,
                      padding: const EdgeInsets.only(bottom: 80),
                      itemCount: transactions.length + (state.hasMore ? 1 : 0),
                      itemBuilder: (context, index) {
                        if (index >= transactions.length) {
                          context
                              .read<TransactionListCubit>()
                              .loadMore();
                          return const Center(
                            child: Padding(
                              padding: EdgeInsets.all(16),
                              child: CircularProgressIndicator(),
                            ),
                          );
                        }
                        // 列表按 record_date DESC 排序，同一天的流水是连续的：
                        // 只在「换了一天」的地方画浅色分隔线，同一天内部不画。
                        final tx = transactions[index];
                        final isNewDate = index > 0 &&
                            tx.recordDate !=
                                transactions[index - 1].recordDate;
                        return Column(
                          mainAxisSize: MainAxisSize.min,
                          crossAxisAlignment: CrossAxisAlignment.stretch,
                          children: [
                            if (isNewDate) const _DateGroupDivider(),
                            _TransactionTile(transaction: tx),
                          ],
                        );
                      },
                    ),
                  );
                },
              ),
            ),
          ],
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-transactions',
          onReturn: () => context.read<TransactionListCubit>().refresh(),
        ),
        bottomNavigationBar:
            const MainBottomNav(currentIndex: MainTab.transactions),
      ),
    );
  }

  Future<void> _openAddTransaction() async {
    final cubit = context.read<TransactionListCubit>();
    final currentType = cubit.state.filterType;
    final typeStr = currentType == TransactionType.INCOME
        ? 'INCOME'
        : currentType == TransactionType.TRANSFER
            ? 'TRANSFER'
            : 'EXPENSE';
    final result = await context.push<TransactionType>(
      TransactionAddRoute(initialType: typeStr).location,
    );
    if (!mounted) return;
    if (result != null && result != cubit.state.filterType) {
      cubit.setTypeFilter(result);
    } else {
      cubit.refresh();
    }
  }

  PreferredSizeWidget _buildNormalAppBar(AppLocalizations al) {
    return AppBar(
      title: Text(al.transactionTitle),
      actions: [
        IconButton(
          icon: const Icon(Icons.search),
          onPressed: () {
            setState(() => _isSearchMode = true);
          },
        ),
        IconButton(
          icon: const Icon(Icons.filter_list),
          onPressed: () => _showFilterSheet(context),
        ),
        IconButton(
          tooltip: al.transactionAdd,
          icon: const Icon(Icons.add),
          onPressed: _openAddTransaction,
        ),
      ],
    );
  }

  PreferredSizeWidget _buildSearchBar(AppLocalizations al) {
    return AppBar(
      leading: IconButton(
        icon: const Icon(Icons.arrow_back),
        onPressed: () {
          setState(() => _isSearchMode = false);
          _searchController.clear();
          context.read<TransactionListCubit>().setKeyword('');
        },
      ),
      title: TextField(
        controller: _searchController,
        autofocus: true,
        decoration: InputDecoration(
          hintText: '${al.transactionTitle}...',
          border: InputBorder.none,
        ),
        onChanged: (value) {
          context.read<TransactionListCubit>().setKeyword(value);
        },
      ),
      actions: [
        IconButton(
          icon: const Icon(Icons.clear),
          onPressed: () {
            _searchController.clear();
            context.read<TransactionListCubit>().setKeyword('');
          },
        ),
      ],
    );
  }

  void _showFilterSheet(BuildContext context) {
    final cubit = context.read<TransactionListCubit>();
    final state = cubit.state;
    final al = AppLocalizations.of(context)!;

    // 临时状态
    int? tempCategoryId = state.selectedCategoryId;
    int? tempAccountId = state.selectedAccountId;
    List<int> tempTagIds = List.from(state.selectedTagIds);

    showModalBottomSheet(
      context: context,
      isScrollControlled: true,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setSheetState) {
          return DraggableScrollableSheet(
            initialChildSize: 0.6,
            minChildSize: 0.3,
            maxChildSize: 0.85,
            expand: false,
            builder: (ctx, scrollController) {
              return Column(
                children: [
                  // 拖拽指示条
                  Container(
                    margin: const EdgeInsets.only(top: 8),
                    width: 40,
                    height: 4,
                    decoration: BoxDecoration(
                      color: Colors.grey[300],
                      borderRadius: BorderRadius.circular(2),
                    ),
                  ),
                  Padding(
                    padding: const EdgeInsets.all(16),
                    child: Row(
                      children: [
                        Text(al.transactionTitle,
                            style: Theme.of(context).textTheme.titleLarge),
                        const Spacer(),
                        TextButton(
                          onPressed: () {
                            setSheetState(() {
                              tempCategoryId = null;
                              tempAccountId = null;
                              tempTagIds = [];
                            });
                          },
                          child: Text('重置'),
                        ),
                      ],
                    ),
                  ),
                  Expanded(
                    child: ListView(
                      controller: scrollController,
                      padding: const EdgeInsets.symmetric(horizontal: 16),
                      children: [
                        // 分类筛选
                        _buildSectionTitle('分类'),
                        Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          children: [
                            FilterChip(
                              label: Text('全部'),
                              selected: tempCategoryId == null,
                              onSelected: (_) {
                                setSheetState(() => tempCategoryId = null);
                              },
                            ),
                            ...state.categoryMap.values
                                .map((c) => FilterChip(
                                      label: Text(c.name),
                                      selected:
                                          tempCategoryId == c.id.toInt(),
                                      onSelected: (_) {
                                        setSheetState(() =>
                                            tempCategoryId =
                                                tempCategoryId == c.id.toInt()
                                                    ? null
                                                    : c.id.toInt());
                                      },
                                    )),
                          ],
                        ),
                        const SizedBox(height: 16),

                        // 账户筛选
                        _buildSectionTitle('账户'),
                        Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          children: [
                            FilterChip(
                              label: Text('全部'),
                              selected: tempAccountId == null,
                              onSelected: (_) {
                                setSheetState(() => tempAccountId = null);
                              },
                            ),
                            ...state.accounts.map((a) => FilterChip(
                                  label: Text(a.name),
                                  selected:
                                      tempAccountId == a.id.toInt(),
                                  onSelected: (_) {
                                    setSheetState(() =>
                                        tempAccountId =
                                            tempAccountId == a.id.toInt()
                                                ? null
                                                : a.id.toInt());
                                  },
                                )),
                          ],
                        ),
                        const SizedBox(height: 16),

                        // 标签筛选
                        _buildSectionTitle('标签'),
                        Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          children: state.tags.map((t) {
                            final id = t.id.toInt();
                            return FilterChip(
                              label: Text(t.name),
                              selected: tempTagIds.contains(id),
                              onSelected: (selected) {
                                setSheetState(() {
                                  if (selected) {
                                    tempTagIds.add(id);
                                  } else {
                                    tempTagIds.remove(id);
                                  }
                                });
                              },
                            );
                          }).toList(),
                        ),
                        const SizedBox(height: 24),
                      ],
                    ),
                  ),
                  // 应用按钮
                  SafeArea(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: SizedBox(
                        width: double.infinity,
                        child: ElevatedButton(
                          onPressed: () {
                            cubit.applyFilters(
                              categoryId: tempCategoryId,
                              accountId: tempAccountId,
                              tagIds: tempTagIds,
                            );
                            Navigator.pop(ctx);
                          },
                          child: Text('应用筛选'),
                        ),
                      ),
                    ),
                  ),
                ],
              );
            },
          );
        },
      ),
    );
  }

  Widget _buildSectionTitle(String title) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(title,
          style: const TextStyle(
              fontWeight: FontWeight.bold, fontSize: 14)),
    );
  }
}

/// 月份选择器
class _MonthSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionListCubit, TransactionListState>(
      buildWhen: (prev, curr) =>
          prev.selectedYear != curr.selectedYear ||
          prev.selectedMonth != curr.selectedMonth,
      builder: (context, state) {
        final label = '${state.selectedYear}年${state.selectedMonth.toString().padLeft(2, '0')}月';
        return Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          child: Row(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              IconButton(
                icon: const Icon(Icons.chevron_left),
                onPressed: () =>
                    context.read<TransactionListCubit>().previousMonth(),
              ),
              GestureDetector(
                onTap: () async {
                  final picked = await showDatePicker(
                    context: context,
                    initialDate:
                        DateTime(state.selectedYear, state.selectedMonth),
                    firstDate: DateTime(2020),
                    lastDate: DateTime.now(),
                  );
                  if (picked != null && context.mounted) {
                    context
                        .read<TransactionListCubit>()
                        .setMonth(picked.year, picked.month);
                  }
                },
                child: Text(
                  label,
                  style: const TextStyle(
                      fontSize: 16, fontWeight: FontWeight.w600),
                ),
              ),
              IconButton(
                icon: const Icon(Icons.chevron_right),
                onPressed: () =>
                    context.read<TransactionListCubit>().nextMonth(),
              ),
            ],
          ),
        );
      },
    );
  }
}

/// 类型切换 + 搜索/筛选按钮
class _FilterBar extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionListCubit, TransactionListState>(
      buildWhen: (prev, curr) => prev.filterType != curr.filterType,
      builder: (context, state) {
        return Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          child: ToggleButtons(
            isSelected: [
              state.filterType == TransactionType.EXPENSE,
              state.filterType == TransactionType.INCOME,
              state.filterType == TransactionType.TRANSFER,
            ],
            onPressed: (index) {
              final type = index == 0
                  ? TransactionType.EXPENSE
                  : index == 1
                      ? TransactionType.INCOME
                      : TransactionType.TRANSFER;
              context.read<TransactionListCubit>().setTypeFilter(type);
            },
            borderRadius: BorderRadius.circular(8),
            constraints:
                const BoxConstraints(minHeight: 36, minWidth: 56),
            children: [
              Text(al.transactionTypeExpense),
              Text(al.transactionTypeIncome),
              Text(al.transactionTypeTransfer),
            ],
          ),
        );
      },
    );
  }
}

/// 已选筛选条件 Chip 展示
class _ActiveFilterChips extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionListCubit, TransactionListState>(
      buildWhen: (prev, curr) =>
          prev.selectedCategoryId != curr.selectedCategoryId ||
          prev.selectedAccountId != curr.selectedAccountId ||
          prev.selectedTagIds != curr.selectedTagIds ||
          prev.keyword != curr.keyword,
      builder: (context, state) {
        if (!state.hasActiveFilters) return const SizedBox.shrink();

        final cubit = context.read<TransactionListCubit>();
        final chips = <Widget>[];

        if (state.selectedCategoryId != null) {
          final cat =
              state.categoryMap[state.selectedCategoryId];
          chips.add(Chip(
            label: Text('分类: ${cat?.name ?? "?"}'),
            onDeleted: () => cubit.setCategoryFilter(null),
            visualDensity: VisualDensity.compact,
          ));
        }

        if (state.selectedAccountId != null) {
          final acc = state.accounts
              .where((a) => a.id.toInt() == state.selectedAccountId)
              .firstOrNull;
          chips.add(Chip(
            label: Text('账户: ${acc?.name ?? "?"}'),
            onDeleted: () => cubit.setAccountFilter(null),
            visualDensity: VisualDensity.compact,
          ));
        }

        for (final tagId in state.selectedTagIds) {
          final tag = state.tags
              .where((t) => t.id.toInt() == tagId)
              .firstOrNull;
          if (tag != null) {
            chips.add(Chip(
              label: Text('标签: ${tag.name}'),
              onDeleted: () {
                final updated =
                    List<int>.from(state.selectedTagIds)..remove(tagId);
                cubit.setTagFilter(updated);
              },
              visualDensity: VisualDensity.compact,
            ));
          }
        }

        if (state.keyword.isNotEmpty) {
          chips.add(Chip(
            label: Text('搜索: ${state.keyword}'),
            onDeleted: () => cubit.setKeyword(''),
            visualDensity: VisualDensity.compact,
          ));
        }

        if (chips.isEmpty) return const SizedBox.shrink();

        return Container(
          width: double.infinity,
          padding:
              const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          child: Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              ...chips,
              if (chips.length > 1)
                ActionChip(
                  label: const Text('清除全部',
                      style: TextStyle(fontSize: 12)),
                  onPressed: () => cubit.clearAllFilters(),
                  visualDensity: VisualDensity.compact,
                ),
            ],
          ),
        );
      },
    );
  }
}

/// 日期分组之间的浅色分隔线
///
/// 同一天的多笔流水之间不画线，避免密集列表被切碎。
class _DateGroupDivider extends StatelessWidget {
  const _DateGroupDivider();

  @override
  Widget build(BuildContext context) {
    // outlineVariant 是 Material 3 给分隔线用的浅色调，明暗主题都合适
    return Divider(
      height: 1,
      thickness: 1,
      color: Theme.of(context).colorScheme.outlineVariant,
    );
  }
}

class _TransactionTile extends StatelessWidget {
  final TransactionItem transaction;

  const _TransactionTile({required this.transaction});

  void _showActionMenu(BuildContext context, TransactionItem tx) {
    final al = AppLocalizations.of(context)!;
    final userId = (GetIt.I<LocalStorage>().user?.id ?? 0).toString();
    final isMine =
        tx.operatorUserId.isEmpty || tx.operatorUserId == userId;

    showModalBottomSheet(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (!isMine)
              ListTile(
                leading: const Icon(Icons.lock_outline),
                title: Text(al.recordedBy),
                subtitle: Text(tx.operatorName),
              )
            else ...[
            ListTile(
              leading: const Icon(Icons.copy),
              title: Text(al.transactionCopyAndEdit),
              onTap: () {
                Navigator.pop(ctx);
                _copyTransaction(context, tx);
              },
            ),
            ListTile(
              leading: const Icon(Icons.edit),
              title: Text(al.edit),
              onTap: () async {
                Navigator.pop(ctx);
                await context.push(
                    TransactionEditRoute(id: tx.id.toInt()).location);
                if (context.mounted) {
                  context
                      .read<TransactionListCubit>()
                      .refreshPreservingScroll();
                }
              },
            ),
            ListTile(
              leading: const Icon(Icons.delete, color: Colors.red),
              title: Text(al.delete,
                  style: TextStyle(color: Colors.red)),
              onTap: () {
                Navigator.pop(ctx);
                _confirmDelete(context, tx);
              },
            ),
            ],
          ],
        ),
      ),
    );
  }

  void _copyTransaction(
      BuildContext context, TransactionItem tx) async {
    final repo = context.read<ServerRepository>();
    final result = await repo.transactionCreate(
      amount: tx.amount.toInt(),
      type: tx.type,
      categoryId: tx.categoryId.toInt(),
      assetAccountId: tx.assetAccountId.toInt(),
      note: tx.note,
      tagIds: tx.tags.map((t) => t.id.toInt()).toList(),
    );
    if (result.success &&
        result.data != null &&
        result.data!.list.isNotEmpty &&
        context.mounted) {
      final newId = result.data!.list.first.id.toInt();
      await context
          .push(TransactionEditRoute(id: newId).location);
      if (context.mounted) {
        context
            .read<TransactionListCubit>()
            .refreshPreservingScroll();
      }
    }
  }

  void _confirmDelete(
      BuildContext context, TransactionItem tx) {
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Text(al.transactionDeleteMessage),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context
                  .read<TransactionListCubit>()
                  .deleteTransaction(tx.id.toInt());
            },
            child: Text(al.delete,
                style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final amount = (transaction.amount.toInt() / 100);
    final isExpense = transaction.type.value == 1;
    final dateStr = DateFormat('yyyy-MM-dd')
        .format(DateTime.parse(transaction.recordDate));
    final userId = (GetIt.I<LocalStorage>().user?.id ?? 0).toString();
    final isMine = transaction.operatorUserId.isEmpty ||
        transaction.operatorUserId == userId;
    final isShared = transaction.groupId.toInt() != 0;

    return Dismissible(
      key: Key('tx_${transaction.id}'),
      direction:
          isMine ? DismissDirection.endToStart : DismissDirection.none,
      background: Container(
        color: Colors.red,
        alignment: Alignment.centerRight,
        padding: const EdgeInsets.only(right: 16),
        child:
            const Icon(Icons.delete, color: Colors.white),
      ),
      confirmDismiss: (_) async {
        return await showDialog<bool>(
          context: context,
          builder: (ctx) => AlertDialog(
            title: Text(al.transactionDeleteConfirm),
            content: Text(al.transactionDeleteMessage),
            actions: [
              TextButton(
                onPressed: () => Navigator.pop(ctx, false),
                child: Text(al.cancel),
              ),
              TextButton(
                onPressed: () => Navigator.pop(ctx, true),
                child: Text(al.delete),
              ),
            ],
          ),
        );
      },
      onDismissed: (_) {
        context
            .read<TransactionListCubit>()
            .deleteTransaction(transaction.id.toInt());
      },
      child: ListTile(
        leading: _TxLeading(transaction: transaction),
        title: Text(
          transaction.type == TransactionType.TRANSFER
              ? al.transactionTransfer
              : transaction.categoryName.isNotEmpty
                  ? transaction.categoryName
                  : al.transactionUnspecified,
        ),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              transaction.type == TransactionType.TRANSFER
                  ? '${transaction.assetAccountName} → ${transaction.transferAccountName}'
                  : '${transaction.assetAccountName} ${transaction.note}',
            ),
            if (isShared)
              Padding(
                padding: const EdgeInsets.only(top: 2),
                child: Text(
                  '${al.sharedBadge} · ${al.recordedBy}：'
                  '${transaction.operatorName}',
                  style: TextStyle(
                    fontSize: 11,
                    color: Theme.of(context).colorScheme.onSurfaceVariant,
                  ),
                ),
              ),
            if (transaction.location.isNotEmpty)
              Text(
                '📍 ${transaction.location}',
                style: const TextStyle(fontSize: 12, color: Colors.grey),
              ),
            if (transaction.tags.isNotEmpty)
              Wrap(
                spacing: 4,
                children: transaction.tags
                    .map(
                      (t) => Chip(
                        label: Text(t.name,
                            style:
                                const TextStyle(fontSize: 10)),
                        padding: EdgeInsets.zero,
                        materialTapTargetSize:
                            MaterialTapTargetSize.shrinkWrap,
                      ),
                    )
                    .toList(),
              ),
          ],
        ),
        trailing: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Text(
              transaction.type == TransactionType.TRANSFER
                  ? '¥${amount.toStringAsFixed(2)}'
                  : '${isExpense ? '-' : '+'}¥${amount.toStringAsFixed(2)}',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                color: transaction.type ==
                        TransactionType.TRANSFER
                    ? Colors.blue
                    : isExpense
                        ? Colors.red
                        : Colors.green,
              ),
            ),
            Text(
              dateStr,
              style: TextStyle(
                  fontSize: 12, color: Colors.grey[600]),
            ),
          ],
        ),
        onTap: () async {
          await context.push(
            TransactionEditRoute(
                    id: transaction.id.toInt())
                .location,
          );
          if (context.mounted) {
            context
                .read<TransactionListCubit>()
                .refreshPreservingScroll();
          }
        },
        onLongPress: () =>
            _showActionMenu(context, transaction),
      ),
    );
  }
}

class _TxLeading extends StatelessWidget {
  final TransactionItem transaction;

  const _TxLeading({required this.transaction});

  @override
  Widget build(BuildContext context) {
    final isTransfer =
        transaction.type == TransactionType.TRANSFER;
    final isExpense = transaction.type.value == 1;
    final category = context
        .read<TransactionListCubit>()
        .state
        .categoryMap[transaction.categoryId.toInt()];
    final iconData = isTransfer
        ? Icons.swap_horiz
        : category != null && category.icon.isNotEmpty
            ? parseCategoryIcon(category.icon)
            : (isExpense
                ? Icons.arrow_downward
                : Icons.arrow_upward);

    return CircleAvatar(
      backgroundColor: isTransfer
          ? Colors.blue[50]
          : isExpense
              ? Colors.red[50]
              : Colors.green[50],
      child: Icon(
        iconData,
        color: isTransfer
            ? Colors.blue
            : isExpense
                ? Colors.red
                : Colors.green,
      ),
    );
  }
}