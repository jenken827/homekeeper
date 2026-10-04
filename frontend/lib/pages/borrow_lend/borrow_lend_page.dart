import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/borrow_lend_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/borrow_lend_api.pb.dart';
import 'package:money_tracker/router/router.dart';
import 'package:go_router/go_router.dart';

class BorrowLendPage extends StatelessWidget {
  const BorrowLendPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) =>
          BorrowLendCubit(context.read<ServerRepository>())..load(),
      child: const _BorrowLendView(),
    );
  }
}

class _BorrowLendView extends StatefulWidget {
  const _BorrowLendView();

  @override
  State<_BorrowLendView> createState() => _BorrowLendViewState();
}

class _BorrowLendViewState extends State<_BorrowLendView>
    with SingleTickerProviderStateMixin {
  late TabController _tabController;

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    _tabController.addListener(_onTabChanged);
  }

  void _onTabChanged() {
    if (!_tabController.indexIsChanging) {
      setState(() {});
    }
  }

  @override
  void dispose() {
    _tabController.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<BorrowLendCubit, BorrowLendState>(
      listenWhen: (prev, curr) =>
          curr.error != null && prev.error != curr.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(state.error!),
            backgroundColor: Colors.red,
          ),
        );
      },
      child: Scaffold(
        appBar: AppBar(
          title: Text(al.borrowLendTitle),
          bottom: TabBar(
            controller: _tabController,
            tabs: [
              Tab(text: al.all),
              Tab(text: al.borrowLendNotReturned),
            ],
          ),
        ),
        body: Column(
          children: [
            const _SummaryCard(),
            Expanded(
              child: TabBarView(
                controller: _tabController,
                children: [
                  _RecordList(
                    onEdit: _showEditDialog,
                    onRepay: _showRepaymentDialog,
                    filterUnreturned: false,
                  ),
                  _RecordList(
                    onEdit: _showEditDialog,
                    onRepay: _showRepaymentDialog,
                    filterUnreturned: true,
                  ),
                ],
              ),
            ),
          ],
        ),
        floatingActionButton: FloatingActionButton(
          onPressed: () => _showAddDialog(context),
          child: const Icon(Icons.add),
        ),
        bottomNavigationBar: BottomNavigationBar(
          currentIndex: 3,
          type: BottomNavigationBarType.fixed,
          onTap: (index) {
            switch (index) {
              case 0:
                context.go(TransactionsRoute().location);
              case 1:
                context.go(StatsRoute().location);
              case 2:
                context.go(AssetsRoute().location);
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
      ),
    );
  }

  void _showAddDialog(BuildContext context) {
    _showRecordDialog(context);
  }

  void _showEditDialog(BorrowLendItem item) {
    _showRecordDialog(context, item: item);
  }

  /// 展示归还记录列表（含添加/删除归还）
  void _showRepaymentDialog(BorrowLendItem item) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<BorrowLendCubit>();
    final borrowLendId = item.id.toInt();
    cubit.loadRepayments(borrowLendId);

    showDialog(
      context: context,
      // dialog 的 context 在 Navigator overlay 下,不在页面 BlocProvider 子树内,
      // 必须用 BlocProvider.value 显式注入,否则 BlocBuilder 查找 cubit 抛异常(灰屏)
      builder: (ctx) => BlocProvider.value(
        value: cubit,
        child: BlocBuilder<BorrowLendCubit, BorrowLendState>(
          builder: (context, state) {
            final isSettled =
                state.repayBorrowLendId == borrowLendId && state.isSettled;
            return AlertDialog(
            title: Text(
              '${al.borrowLendRepaymentTitle} · ${item.counterparty}',
              style: const TextStyle(fontSize: 18),
            ),
            content: SizedBox(
              width: double.maxFinite,
              height: 380,
              child: state.repayLoading
                  ? const Center(child: CircularProgressIndicator())
                  : Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Row(
                          children: [
                            Text(
                              '${al.borrowLendRepaid}: '
                              '¥${(state.repaidAmount / 100).toStringAsFixed(2)}',
                            ),
                            const SizedBox(width: 16),
                            Text(
                              isSettled
                                  ? al.borrowLendSettled
                                  : '${al.borrowLendRemaining}: '
                                      '¥${(state.remainingAmount / 100).toStringAsFixed(2)}',
                              style: TextStyle(
                                color: isSettled
                                    ? Colors.green
                                    : Colors.orange,
                                fontWeight: FontWeight.bold,
                              ),
                            ),
                          ],
                        ),
                        const Divider(),
                        Expanded(
                          child: state.repayments.isEmpty
                              ? Center(child: Text(al.noData))
                              : ListView.builder(
                                  itemCount: state.repayments.length,
                                  itemBuilder: (context, index) {
                                    final r = state.repayments[index];
                                    return ListTile(
                                      dense: true,
                                      leading: const Icon(
                                        Icons.currency_exchange,
                                        size: 20,
                                      ),
                                      title: Text(
                                        '¥${(r.amount.toInt() / 100).toStringAsFixed(2)}',
                                      ),
                                      subtitle: Text(
                                        '${r.recordDate.isNotEmpty ? r.recordDate : ''}'
                                        '${r.assetAccountName.isNotEmpty ? ' · ${r.assetAccountName}' : ''}'
                                        '${r.note.isNotEmpty ? ' · ${r.note}' : ''}',
                                      ),
                                      trailing: IconButton(
                                        icon: const Icon(
                                          Icons.delete_outline,
                                          color: Colors.red,
                                          size: 20,
                                        ),
                                        tooltip: al.delete,
                                        onPressed: () => cubit
                                            .deleteRepayment(
                                          r.id.toInt(),
                                          borrowLendId,
                                        ),
                                      ),
                                    );
                                  },
                                ),
                        ),
                      ],
                    ),
            ),
            actions: [
              if (!isSettled)
                TextButton.icon(
                  icon: const Icon(Icons.add),
                  label: Text(al.borrowLendAddRepayment),
                  onPressed: () {
                    Navigator.pop(ctx);
                    _showAddRepaymentDialog(context, item);
                  },
                ),
              TextButton(
                onPressed: () => Navigator.pop(ctx),
                child: Text(al.cancel),
              ),
            ],
          );
        },
      ),
      ),
    );
  }

  /// 添加归还记录（每次归还可选账户，已还清时入口被禁用）
  void _showAddRepaymentDialog(BuildContext context, BorrowLendItem item) {
    final al = AppLocalizations.of(context)!;
    final repo = context.read<ServerRepository>();
    final cubit = context.read<BorrowLendCubit>();
    final borrowLendId = item.id.toInt();

    final amountCtrl = TextEditingController();
    final noteCtrl = TextEditingController();
    int? selectedAccountId;
    DateTime selectedDate = DateTime.now();

    showDialog(
      context: context,
      builder: (ctx) {
        return FutureBuilder(
          future: repo.assetAccountList(),
          builder: (ctx, snapshot) {
            if (!snapshot.hasData) {
              return const AlertDialog(
                content: SizedBox(
                  height: 80,
                  child: Center(child: CircularProgressIndicator()),
                ),
              );
            }

            final accounts = snapshot.data!.data?.list ?? [];

            return StatefulBuilder(
              builder: (ctx, setDialogState) {
                return AlertDialog(
                  title: Text(al.borrowLendAddRepayment),
                  content: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TextField(
                          controller: amountCtrl,
                          decoration: InputDecoration(
                            labelText: al.borrowLendAmount,
                            prefixText: '¥ ',
                          ),
                          keyboardType: const TextInputType.numberWithOptions(
                            decimal: true,
                          ),
                        ),
                        const SizedBox(height: 12),
                        DropdownButtonFormField<int>(
                          initialValue: selectedAccountId,
                          decoration: InputDecoration(
                            labelText: al.borrowLendAccount,
                          ),
                          items: accounts
                              .map(
                                (a) => DropdownMenuItem<int>(
                                  value: a.id.toInt(),
                                  child: Text(a.name),
                                ),
                              )
                              .toList(),
                          onChanged: (v) {
                            setDialogState(() => selectedAccountId = v);
                          },
                        ),
                        const SizedBox(height: 12),
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(al.borrowLendDate),
                          trailing: Text(
                            DateFormat('yyyy-MM-dd').format(selectedDate),
                          ),
                          onTap: () async {
                            final picked = await showDatePicker(
                              context: ctx,
                              initialDate: selectedDate,
                              firstDate: DateTime(2000),
                              lastDate: DateTime(2100),
                            );
                            if (picked != null) {
                              setDialogState(() => selectedDate = picked);
                            }
                          },
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: noteCtrl,
                          decoration: InputDecoration(
                            labelText: al.borrowLendNote,
                          ),
                        ),
                      ],
                    ),
                  ),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.pop(ctx),
                      child: Text(al.cancel),
                    ),
                    TextButton(
                      onPressed: () {
                        if (amountCtrl.text.isEmpty ||
                            selectedAccountId == null) {
                          return;
                        }
                        final amount =
                            (double.tryParse(amountCtrl.text) ?? 0) * 100;
                        if (amount <= 0) {
                          return;
                        }
                        cubit.addRepayment(
                          borrowLendId: borrowLendId,
                          amount: amount.round(),
                          assetAccountId: selectedAccountId!,
                          note: noteCtrl.text.trim().isEmpty
                              ? null
                              : noteCtrl.text.trim(),
                          recordDate: DateFormat('yyyy-MM-dd')
                              .format(selectedDate),
                        );
                        Navigator.pop(ctx);
                      },
                      child: Text(al.confirm),
                    ),
                  ],
                );
              },
            );
          },
        );
      },
    );
  }

  void _showRecordDialog(BuildContext context, {BorrowLendItem? item}) {
    final al = AppLocalizations.of(context)!;
    final repo = context.read<ServerRepository>();
    final cubit = context.read<BorrowLendCubit>();
    final isEdit = item != null;

    final counterpartyCtrl = TextEditingController(text: item?.counterparty ?? '');
    final amountCtrl = TextEditingController(
      text: item != null ? (item.amount.toInt() / 100).toStringAsFixed(2) : '',
    );
    final noteCtrl = TextEditingController(text: item?.note ?? '');
    BorrowLendType selectedType = item?.type ?? BorrowLendType.LEND;
    int? selectedAccountId = item?.assetAccountId.toInt();
    DateTime selectedDate = DateTime.now();
    if (item != null && item.recordDate.isNotEmpty) {
      selectedDate = DateTime.tryParse(item.recordDate) ?? DateTime.now();
    }

    showDialog(
      context: context,
      builder: (ctx) {
        return FutureBuilder(
          future: repo.assetAccountList(),
          builder: (ctx, snapshot) {
            if (!snapshot.hasData) {
              return const AlertDialog(
                content: SizedBox(
                  height: 80,
                  child: Center(child: CircularProgressIndicator()),
                ),
              );
            }

            final accounts = snapshot.data!.data?.list ?? [];

            return StatefulBuilder(
              builder: (ctx, setDialogState) {
                return AlertDialog(
                  title: Text(isEdit ? al.borrowLendEdit : al.borrowLendAdd),
                  content: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        DropdownButtonFormField<BorrowLendType>(
                          initialValue: selectedType,
                          decoration: InputDecoration(labelText: al.borrowLendType),
                          items: [
                            DropdownMenuItem(
                              value: BorrowLendType.LEND,
                              child: Text(al.borrowLendLend),
                            ),
                            DropdownMenuItem(
                              value: BorrowLendType.BORROW,
                              child: Text(al.borrowLendBorrow),
                            ),
                          ],
                          onChanged: (v) {
                            setDialogState(() => selectedType = v!);
                          },
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: counterpartyCtrl,
                          decoration: InputDecoration(labelText: al.borrowLendCounterparty),
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: amountCtrl,
                          decoration: InputDecoration(
                            labelText: al.borrowLendAmount,
                            prefixText: '¥ ',
                          ),
                          keyboardType: const TextInputType.numberWithOptions(
                            decimal: true,
                          ),
                        ),
                        const SizedBox(height: 12),
                        DropdownButtonFormField<int>(
                          initialValue: accounts.any(
                                  (a) => a.id.toInt() == selectedAccountId)
                              ? selectedAccountId
                              : null,
                          decoration: InputDecoration(labelText: al.borrowLendAccount),
                          items: accounts
                              .map((a) => DropdownMenuItem<int>(
                                    value: a.id.toInt(),
                                    child: Text(a.name),
                                  ))
                              .toList(),
                          onChanged: (v) {
                            setDialogState(() => selectedAccountId = v);
                          },
                        ),
                        const SizedBox(height: 12),
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(al.borrowLendDate),
                          trailing: Text(
                            DateFormat('yyyy-MM-dd').format(selectedDate),
                          ),
                          onTap: () async {
                            final picked = await showDatePicker(
                              context: ctx,
                              initialDate: selectedDate,
                              firstDate: DateTime(2000),
                              lastDate: DateTime(2100),
                            );
                            if (picked != null) {
                              setDialogState(() => selectedDate = picked);
                            }
                          },
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: noteCtrl,
                          decoration: InputDecoration(labelText: al.borrowLendNote),
                        ),
                      ],
                    ),
                  ),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.pop(ctx),
                      child: Text(al.cancel),
                    ),
                    TextButton(
                      onPressed: () {
                        if (counterpartyCtrl.text.trim().isEmpty ||
                            amountCtrl.text.isEmpty) {
                          return;
                        }
                        final amount =
                            (double.tryParse(amountCtrl.text) ?? 0) * 100;

                        if (isEdit) {
                          cubit.update(
                            id: item.id.toInt(),
                            type: selectedType,
                            amount: amount.round(),
                            counterparty: counterpartyCtrl.text.trim(),
                            assetAccountId: selectedAccountId,
                            note: noteCtrl.text.trim().isEmpty
                                ? null
                                : noteCtrl.text.trim(),
                            recordDate: DateFormat('yyyy-MM-dd').format(selectedDate),
                          );
                        } else {
                          cubit.create(
                            type: selectedType,
                            amount: amount.round(),
                            counterparty: counterpartyCtrl.text.trim(),
                            assetAccountId: selectedAccountId,
                            note: noteCtrl.text.trim().isEmpty
                                ? null
                                : noteCtrl.text.trim(),
                            recordDate: DateFormat('yyyy-MM-dd').format(selectedDate),
                          );
                        }
                        Navigator.pop(ctx);
                      },
                      child: Text(al.confirm),
                    ),
                  ],
                );
              },
            );
          },
        );
      },
    );
  }
}

class _SummaryCard extends StatelessWidget {
  const _SummaryCard();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final colorScheme = Theme.of(context).colorScheme;

    return BlocBuilder<BorrowLendCubit, BorrowLendState>(
      builder: (context, state) {
        final lendOut = state.totalLendOut / 100;
        final borrowed = state.totalBorrowed / 100;
        return Card(
          margin: const EdgeInsets.all(16),
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Row(
              children: [
                Expanded(
                  child: Column(
                    children: [
                      Text(al.borrowLendLend, style: TextStyle(fontSize: 12, color: colorScheme.onSurfaceVariant)),
                      const SizedBox(height: 4),
                      Text(
                        '¥${lendOut.toStringAsFixed(2)}',
                        style: const TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.bold,
                          color: Colors.green,
                        ),
                      ),
                    ],
                  ),
                ),
                Container(width: 1, height: 40, color: colorScheme.outlineVariant),
                Expanded(
                  child: Column(
                    children: [
                      Text(al.borrowLendBorrow, style: TextStyle(fontSize: 12, color: colorScheme.onSurfaceVariant)),
                      const SizedBox(height: 4),
                      Text(
                        '¥${borrowed.toStringAsFixed(2)}',
                        style: const TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.bold,
                          color: Colors.red,
                        ),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }
}

class _RecordList extends StatelessWidget {
  final void Function(BorrowLendItem) onEdit;
  final void Function(BorrowLendItem) onRepay;
  final bool filterUnreturned;

  const _RecordList({
    required this.onEdit,
    required this.onRepay,
    this.filterUnreturned = false,
  });

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<BorrowLendCubit, BorrowLendState>(
      builder: (context, state) {
        if (state.isLoading) {
          return const Center(child: CircularProgressIndicator());
        }

        final items = filterUnreturned
            ? state.items
                .where((i) => !(i.isSettled || i.isReturned))
                .toList()
            : state.items;

        if (items.isEmpty) {
          return Center(child: Text(al.noData));
        }

        return ListView.builder(
          padding: const EdgeInsets.only(bottom: 80),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            final isLend = item.type == BorrowLendType.LEND;
            final amount = item.amount.toInt() / 100;
            final isSettled = item.isSettled || item.isReturned;
            final remaining = item.remainingAmount.toInt() / 100;

            return ListTile(
              onTap: () => onRepay(item),
              leading: CircleAvatar(
                radius: 18,
                backgroundColor: isSettled
                    ? Colors.grey[300]
                    : (isLend ? Colors.green[50] : Colors.red[50]),
                child: Icon(
                  isLend ? Icons.arrow_upward : Icons.arrow_downward,
                  size: 18,
                  color: isSettled
                      ? Colors.grey
                      : (isLend ? Colors.green : Colors.red),
                ),
              ),
              title: Row(
                children: [
                  Expanded(
                    child: Text(
                      item.counterparty,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: isSettled
                          ? const TextStyle(
                              decoration: TextDecoration.lineThrough,
                            )
                          : null,
                    ),
                  ),
                  const SizedBox(width: 8),
                  Text(
                    '${isLend ? '+' : '-'}¥${amount.toStringAsFixed(2)}',
                    style: TextStyle(
                      fontWeight: FontWeight.bold,
                      color: isSettled
                          ? Colors.grey
                          : (isLend ? Colors.green : Colors.red),
                    ),
                  ),
                ],
              ),
              subtitle: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    '${item.recordDate.isNotEmpty ? '${item.recordDate} · ' : ''}'
                    '${isLend ? al.borrowLendLend : al.borrowLendBorrow}',
                    style: TextStyle(
                      fontSize: 12,
                      color: Theme.of(context).colorScheme.onSurfaceVariant,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    isSettled
                        ? al.borrowLendSettled
                        : '${al.borrowLendRemaining} ¥${remaining.toStringAsFixed(2)}',
                    style: TextStyle(
                      fontSize: 12,
                      fontWeight: FontWeight.w500,
                      color: isSettled ? Colors.grey : Colors.orange,
                    ),
                  ),
                  if (item.assetAccountName.isNotEmpty ||
                      item.note.isNotEmpty)
                    Text(
                      '${item.assetAccountName.isNotEmpty ? item.assetAccountName : ''}'
                      '${item.assetAccountName.isNotEmpty && item.note.isNotEmpty ? ' · ' : ''}'
                      '${item.note.isNotEmpty ? item.note : ''}',
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: TextStyle(
                        fontSize: 12,
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                    ),
                ],
              ),
              trailing: PopupMenuButton<String>(
                icon: const Icon(Icons.more_vert),
                tooltip: al.more,
                onSelected: (value) {
                  switch (value) {
                    case 'repay':
                      onRepay(item);
                    case 'edit':
                      onEdit(item);
                    case 'delete':
                      _confirmDelete(context, item);
                  }
                },
                itemBuilder: (context) => [
                  PopupMenuItem(
                    value: 'repay',
                    child: Text(al.borrowLendRepaymentTitle),
                  ),
                  PopupMenuItem(value: 'edit', child: Text(al.edit)),
                  PopupMenuItem(
                    value: 'delete',
                    child: Text(
                      al.delete,
                      style: const TextStyle(color: Colors.red),
                    ),
                  ),
                ],
              ),
            );
          },
        );
      },
    );
  }

  void _confirmDelete(BuildContext context, BorrowLendItem item) {
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Text('${al.delete} "${item.counterparty}"?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<BorrowLendCubit>().delete(item.id.toInt());
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}