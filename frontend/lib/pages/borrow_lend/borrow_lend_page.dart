import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/borrow_lend_cubit.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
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
    // 仅刷新UI，不再重新请求接口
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
    return Scaffold(
      appBar: AppBar(
        title: const Text('借出借入'),
        bottom: TabBar(
          controller: _tabController,
          tabs: const [
            Tab(text: '全部'),
            Tab(text: '未归还'),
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
                _RecordList(onEdit: _showEditDialog, filterUnreturned: false),
                _RecordList(onEdit: _showEditDialog, filterUnreturned: true),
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
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.receipt_long), label: '流水'),
          BottomNavigationBarItem(icon: Icon(Icons.pie_chart), label: '统计'),
          BottomNavigationBarItem(icon: Icon(Icons.account_balance_wallet), label: '资产'),
          BottomNavigationBarItem(icon: Icon(Icons.compare_arrows), label: '借贷'),
          BottomNavigationBarItem(icon: Icon(Icons.settings), label: '设置'),
        ],
      ),
    );
  }

  void _showAddDialog(BuildContext context) {
    _showRecordDialog(context);
  }

  void _showEditDialog(BorrowLendItem item) {
    _showRecordDialog(context, item: item);
  }

  void _showRecordDialog(BuildContext context, {BorrowLendItem? item}) {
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

            final accounts =
                (snapshot.data!.data as AssetAccountListRespData?)?.list ?? [];

            return StatefulBuilder(
              builder: (ctx, setDialogState) {
                return AlertDialog(
                  title: Text(isEdit ? '编辑借贷记录' : '新建借贷记录'),
                  content: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        DropdownButtonFormField<BorrowLendType>(
                          initialValue: selectedType,
                          decoration: const InputDecoration(labelText: '类型'),
                          items: const [
                            DropdownMenuItem(
                              value: BorrowLendType.LEND,
                              child: Text('借出'),
                            ),
                            DropdownMenuItem(
                              value: BorrowLendType.BORROW,
                              child: Text('借入'),
                            ),
                          ],
                          onChanged: (v) {
                            setDialogState(() => selectedType = v!);
                          },
                        ),
                        TextField(
                          controller: counterpartyCtrl,
                          decoration: const InputDecoration(labelText: '对方'),
                        ),
                        TextField(
                          controller: amountCtrl,
                          decoration: const InputDecoration(
                            labelText: '金额',
                            prefixText: '¥ ',
                          ),
                          keyboardType: const TextInputType.numberWithOptions(
                            decimal: true,
                          ),
                        ),
                        DropdownButtonFormField<int>(
                          initialValue: accounts.any(
                                  (a) => a.id.toInt() == selectedAccountId)
                              ? selectedAccountId
                              : null,
                          decoration: const InputDecoration(labelText: '资产账户'),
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
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: const Text('日期'),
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
                        TextField(
                          controller: noteCtrl,
                          decoration: const InputDecoration(labelText: '备注'),
                        ),
                      ],
                    ),
                  ),
                  actions: [
                    TextButton(
                      onPressed: () => Navigator.pop(ctx),
                      child: const Text('取消'),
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
                            id: item!.id.toInt(),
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
                      child: const Text('确定'),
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
                      const Text('别人欠我', style: TextStyle(fontSize: 12, color: Colors.grey)),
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
                Container(width: 1, height: 40, color: Colors.grey[300]),
                Expanded(
                  child: Column(
                    children: [
                      const Text('我欠别人', style: TextStyle(fontSize: 12, color: Colors.grey)),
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
  final bool filterUnreturned;

  const _RecordList({required this.onEdit, this.filterUnreturned = false});

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<BorrowLendCubit, BorrowLendState>(
      builder: (context, state) {
        if (state.isLoading) {
          return const Center(child: CircularProgressIndicator());
        }

        final items = filterUnreturned
            ? state.items.where((i) => !i.isReturned).toList()
            : state.items;

        if (items.isEmpty) {
          return const Center(child: Text('暂无借贷记录'));
        }

        return ListView.builder(
          padding: const EdgeInsets.only(bottom: 80),
          itemCount: items.length,
          itemBuilder: (context, index) {
            final item = items[index];
            final isLend = item.type == BorrowLendType.LEND;
            final amount = item.amount.toInt() / 100;
            final isReturned = item.isReturned;

            return ListTile(
              leading: CircleAvatar(
                backgroundColor: isReturned
                    ? Colors.grey[300]
                    : (isLend ? Colors.green[50] : Colors.red[50]),
                child: Icon(
                  isLend ? Icons.arrow_upward : Icons.arrow_downward,
                  color: isReturned
                      ? Colors.grey
                      : (isLend ? Colors.green : Colors.red),
                ),
              ),
              title: Text(
                item.counterparty,
                style: isReturned
                    ? const TextStyle(decoration: TextDecoration.lineThrough)
                    : null,
              ),
              subtitle: Text(
                '${isLend ? '借出' : '借入'}${isReturned ? ' · 已归还' : ''}'
                '${item.assetAccountName.isNotEmpty ? ' · ${item.assetAccountName}' : ''}'
                '${item.note.isNotEmpty ? ' · ${item.note}' : ''}',
              ),
              trailing: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    '${isLend ? '+' : '-'}¥${amount.toStringAsFixed(2)}',
                    style: TextStyle(
                      fontWeight: FontWeight.bold,
                      color: isReturned
                          ? Colors.grey
                          : (isLend ? Colors.green : Colors.red),
                    ),
                  ),
                  IconButton(
                    icon: Icon(
                      isReturned ? Icons.undo : Icons.check,
                      color: isReturned ? Colors.orange : Colors.green,
                      size: 20,
                    ),
                    tooltip: isReturned ? '撤销归还' : '标记归还',
                    onPressed: () {
                      context
                          .read<BorrowLendCubit>()
                          .setReturned(item.id.toInt(), !isReturned);
                    },
                  ),
                  IconButton(
                    icon: const Icon(Icons.edit, color: Colors.blue, size: 20),
                    tooltip: '编辑',
                    onPressed: () => onEdit(item),
                  ),
                  IconButton(
                    icon: const Icon(Icons.delete, color: Colors.red, size: 20),
                    tooltip: '删除',
                    onPressed: () => _confirmDelete(context, item),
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
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认删除'),
        content: Text('确定要删除与 "${item.counterparty}" 的借贷记录吗？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<BorrowLendCubit>().delete(item.id.toInt());
            },
            child: const Text('删除', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}
