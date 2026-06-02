import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/transaction_list_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';
import 'package:money_tracker/router/router.dart';
import 'package:money_tracker/utils/utils.dart';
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
    return BlocProvider(
      create: (_) {
        final cubit = TransactionListCubit(context.read<ServerRepository>());
        cubit.setTypeFilter(widget.initialFilterType);
        return cubit;
      },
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

  @override
  void initState() {
    super.initState();
    _scrollController.addListener(_onScroll);
  }

  @override
  void dispose() {
    _scrollController.removeListener(_onScroll);
    _scrollController.dispose();
    super.dispose();
  }

  void _onScroll() {
    if (_scrollController.hasClients) {
      final cubit = context.read<TransactionListCubit>();
      // 不在刷新期间才保存，避免覆盖已保存的位置
      if (!cubit.state.isLoading && !cubit.state.needsScrollRestore) {
        cubit.saveScrollOffset(_scrollController.offset);
      }
    }
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return Scaffold(
      appBar: AppBar(title: Text(al.transactionTitle)),
      body: Column(
        children: [
          _FilterBar(),
          Expanded(
            child: BlocBuilder<TransactionListCubit, TransactionListState>(
              builder: (context, state) {
                if (state.isLoading && state.transactions.isEmpty) {
                  return const Center(child: CircularProgressIndicator());
                }

                // 显示错误信息
                if (state.error != null && state.transactions.isEmpty) {
                  return Center(
                    child: Column(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: [
                        Icon(Icons.error_outline, size: 48, color: Theme.of(context).colorScheme.error),
                        const SizedBox(height: 16),
                        Text(
                          state.error!,
                          textAlign: TextAlign.center,
                          style: TextStyle(color: Theme.of(context).colorScheme.error),
                        ),
                        const SizedBox(height: 16),
                        ElevatedButton(
                          onPressed: () => context.read<TransactionListCubit>().load(),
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

                return BlocListener<TransactionListCubit, TransactionListState>(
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
                      if (offset > 0 &&
                          offset <=
                              _scrollController.position.maxScrollExtent) {
                        _scrollController.jumpTo(offset);
                      }
                    });
                  },
                  child: ListView.builder(
                    controller: _scrollController,
                    padding: const EdgeInsets.only(bottom: 80),
                    itemCount: transactions.length + (state.hasMore ? 1 : 0),
                    itemBuilder: (context, index) {
                      if (index >= transactions.length) {
                        context.read<TransactionListCubit>().loadMore();
                        return const Center(
                          child: Padding(
                            padding: EdgeInsets.all(16),
                            child: CircularProgressIndicator(),
                          ),
                        );
                      }
                      return _TransactionTile(transaction: transactions[index]);
                    },
                  ),
                );
              },
            ),
          ),
        ],
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () async {
          final currentType = context.read<TransactionListCubit>().state.filterType;
          final typeStr = currentType == TransactionType.INCOME
              ? 'INCOME'
              : currentType == TransactionType.TRANSFER
                  ? 'TRANSFER'
                  : 'EXPENSE';
          final result = await context.push<TransactionType>(
            TransactionAddRoute(initialType: typeStr).location,
          );
          if (context.mounted) {
            final cubit = context.read<TransactionListCubit>();
            if (result != null && result != cubit.state.filterType) {
              cubit.setTypeFilter(result);
            } else {
              cubit.refresh();
            }
          }
        },
        child: const Icon(Icons.add),
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: 0,
        type: BottomNavigationBarType.fixed,
        onTap: (index) {
          switch (index) {
            case 1:
              context.go(StatsRoute().location);
            case 2:
              context.go(AssetsRoute().location);
            case 3:
              context.go(BorrowLendRoute().location);
            case 4:
              context.go(SettingsRoute().location);
          }
        },
        items: [
          BottomNavigationBarItem(icon: Icon(Icons.receipt_long), label: al.bottomNavTransactions),
          BottomNavigationBarItem(icon: Icon(Icons.pie_chart), label: al.bottomNavStats),
          BottomNavigationBarItem(icon: Icon(Icons.account_balance_wallet), label: al.bottomNavAssets),
          BottomNavigationBarItem(icon: Icon(Icons.compare_arrows), label: al.bottomNavBorrowLend),
          BottomNavigationBarItem(icon: Icon(Icons.settings), label: al.bottomNavSettings),
        ],
      ),
    );
  }
}

class _FilterBar extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionListCubit, TransactionListState>(
      builder: (context, state) {
        return Padding(
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 8),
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
            constraints: const BoxConstraints(minHeight: 36, minWidth: 56),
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

class _TransactionTile extends StatelessWidget {
  final TransactionItem transaction;

  const _TransactionTile({required this.transaction});

  void _showActionMenu(BuildContext context, TransactionItem tx) {
    final al = AppLocalizations.of(context)!;

    showModalBottomSheet(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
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
                await context.push(TransactionEditRoute(id: tx.id.toInt()).location);
                if (context.mounted) {
                  context.read<TransactionListCubit>().refreshPreservingScroll();
                }
              },
            ),
            ListTile(
              leading: const Icon(Icons.delete, color: Colors.red),
              title: Text(al.delete, style: TextStyle(color: Colors.red)),
              onTap: () {
                Navigator.pop(ctx);
                _confirmDelete(context, tx);
              },
            ),
          ],
        ),
      ),
    );
  }

  void _copyTransaction(BuildContext context, TransactionItem tx) async {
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
      await context.push(TransactionEditRoute(id: newId).location);
      if (context.mounted) {
        context.read<TransactionListCubit>().refreshPreservingScroll();
      }
    }
  }

  void _confirmDelete(BuildContext context, TransactionItem tx) {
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
              context.read<TransactionListCubit>().deleteTransaction(
                tx.id.toInt(),
              );
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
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
    final dateStr = DateFormat(
      'yyyy-MM-dd',
    ).format(DateTime.parse(transaction.recordDate));

    return Dismissible(
      key: Key('tx_${transaction.id}'),
      direction: DismissDirection.endToStart,
      background: Container(
        color: Colors.red,
        alignment: Alignment.centerRight,
        padding: const EdgeInsets.only(right: 16),
        child: const Icon(Icons.delete, color: Colors.white),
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
        context.read<TransactionListCubit>().deleteTransaction(
          transaction.id.toInt(),
        );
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
            if (transaction.tags.isNotEmpty)
              Wrap(
                spacing: 4,
                children: transaction.tags
                    .map(
                      (t) => Chip(
                        label: Text(
                          t.name,
                          style: const TextStyle(fontSize: 10),
                        ),
                        padding: EdgeInsets.zero,
                        materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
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
                color: transaction.type == TransactionType.TRANSFER
                    ? Colors.blue
                    : isExpense
                        ? Colors.red
                        : Colors.green,
              ),
            ),
            Text(
              dateStr,
              style: TextStyle(fontSize: 12, color: Colors.grey[600]),
            ),
          ],
        ),
        onTap: () async {
          await context.push(
            TransactionEditRoute(id: transaction.id.toInt()).location,
          );
          if (context.mounted) {
            context.read<TransactionListCubit>().refreshPreservingScroll();
          }
        },
        onLongPress: () => _showActionMenu(context, transaction),
      ),
    );
  }
}

class _TxLeading extends StatelessWidget {
  final TransactionItem transaction;

  const _TxLeading({required this.transaction});

  @override
  Widget build(BuildContext context) {
    final isTransfer = transaction.type == TransactionType.TRANSFER;
    final isExpense = transaction.type.value == 1;
    final category = context
        .read<TransactionListCubit>()
        .state
        .categoryMap[transaction.categoryId.toInt()];
    final iconData = isTransfer
        ? Icons.swap_horiz
        : category != null && category.icon.isNotEmpty
            ? parseCategoryIcon(category.icon)
            : (isExpense ? Icons.arrow_downward : Icons.arrow_upward);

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
