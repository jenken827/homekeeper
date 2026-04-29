import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/asset_account_cubit.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/router/router.dart';
import 'package:money_tracker/utils/utils.dart';
import 'package:go_router/go_router.dart';

class AssetsPage extends StatelessWidget {
  const AssetsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => AssetAccountCubit(context.read<ServerRepository>())..load(),
      child: const _AssetsView(),
    );
  }
}

class _AssetsView extends StatelessWidget {
  const _AssetsView();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('资产')),
      body: BlocBuilder<AssetAccountCubit, AssetAccountState>(
        builder: (context, state) {
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              _SummaryCard(state: state),
              const SizedBox(height: 24),
              const Text('资产账户', style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
              const SizedBox(height: 8),
              ...(state.summary?.accounts ?? [])
                  .map((stat) => _AccountCard(stat: stat)),
            ],
          );
        },
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () => _showAccountDialog(context),
        child: const Icon(Icons.add),
      ),
      bottomNavigationBar: const _BottomNav(currentIndex: 3),
    );
  }

  void _showAccountDialog(BuildContext context, {AssetAccountStatItem? editStat}) async {
    final isEdit = editStat != null;
    final cubit = context.read<AssetAccountCubit>();
    final nameCtrl = TextEditingController(text: isEdit ? editStat.name : '');
    final balanceCtrl = TextEditingController(
      text: isEdit ? (editStat.initialBalance.toInt() / 100).toStringAsFixed(2) : '',
    );
    IconPickerIcon? selectedIcon;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: Text(isEdit ? '编辑资产账户' : '添加资产账户'),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: const InputDecoration(labelText: '账户名称'),
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: balanceCtrl,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: const InputDecoration(
                      labelText: '初始余额',
                      prefixText: '¥ ',
                    ),
                  ),
                  const SizedBox(height: 16),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
                        : (isEdit && editStat.icon.isNotEmpty)
                            ? Icon(parseCategoryIcon(editStat.icon))
                            : const Icon(Icons.image),
                    title: const Text('选择图标'),
                    trailing: const Icon(Icons.chevron_right),
                    contentPadding: EdgeInsets.zero,
                    onTap: () async {
                      final icon = await showIconPicker(
                        ctx,
                        configuration: const SinglePickerConfiguration(
                          iconPackModes: [IconPack.material],
                          showSearchBar: true,
                        ),
                      );
                      if (icon != null) {
                        setDialogState(() => selectedIcon = icon);
                      }
                    },
                  ),
                ],
              ),
            ),
            actions: [
              TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('取消')),
              TextButton(
                onPressed: () {
                  if (nameCtrl.text.trim().isNotEmpty) {
                    final balance = (double.tryParse(balanceCtrl.text) ?? 0) * 100;
                    final iconStr = selectedIcon?.data != null
                        ? serializeCategoryIcon(selectedIcon!.data)
                        : (isEdit ? editStat.icon : null);
                    if (isEdit) {
                      cubit.updateAccount(
                        id: editStat.id.toInt(),
                        name: nameCtrl.text.trim(),
                        icon: iconStr,
                        initialBalance: balance.round(),
                      );
                    } else {
                      cubit.createAccount(
                        name: nameCtrl.text.trim(),
                        icon: iconStr,
                        initialBalance: balance.round(),
                      );
                    }
                    Navigator.pop(ctx);
                  }
                },
                child: const Text('确定'),
              ),
            ],
          );
        },
      ),
    );
  }
}

class _SummaryCard extends StatelessWidget {
  final AssetAccountState state;

  const _SummaryCard({required this.state});

  String _fmt(int amount) {
    final v = amount / 100;
    return v >= 0 ? '+${v.toStringAsFixed(2)}' : v.toStringAsFixed(2);
  }

  @override
  Widget build(BuildContext context) {
    final summary = state.summary;
    final totalAssets = summary != null ? summary.totalAssets.toInt() : 0;
    final totalIncome = summary != null ? summary.totalIncome.toInt() : 0;
    final totalExpense = summary != null ? summary.totalExpense.toInt() : 0;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Text('总资产', style: TextStyle(fontSize: 14, color: Colors.grey[600])),
            const SizedBox(height: 8),
            Text(
              '¥${(totalAssets / 100).toStringAsFixed(2)}',
              style: TextStyle(
                fontSize: 32,
                fontWeight: FontWeight.bold,
                color: totalAssets >= 0 ? Colors.green : Colors.red,
              ),
            ),
            const SizedBox(height: 16),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceAround,
              children: [
                _SummaryItem(label: '总收入', value: _fmt(totalIncome), color: Colors.green),
                _SummaryItem(label: '总支出', value: _fmt(totalExpense), color: Colors.red),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _SummaryItem extends StatelessWidget {
  final String label;
  final String value;
  final Color color;

  const _SummaryItem({required this.label, required this.value, required this.color});

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Text(label, style: TextStyle(fontSize: 12, color: Colors.grey[600])),
        const SizedBox(height: 4),
        Text(value, style: TextStyle(fontSize: 16, fontWeight: FontWeight.bold, color: color)),
      ],
    );
  }
}

class _AccountCard extends StatelessWidget {
  final AssetAccountStatItem stat;

  const _AccountCard({required this.stat});

  @override
  Widget build(BuildContext context) {
    final balance = stat.currentBalance.toInt() / 100;
    final income = stat.income.toInt() / 100;
    final expense = stat.expense.toInt() / 100;

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: InkWell(
        onTap: () => _showAccountActions(context),
        borderRadius: BorderRadius.circular(12),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            children: [
              Row(
                children: [
                  stat.icon.isNotEmpty
                      ? Icon(parseCategoryIcon(stat.icon))
                      : const Icon(Icons.account_balance_wallet),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(stat.name, style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w500)),
                  ),
                  Text(
                    '¥${balance.toStringAsFixed(2)}',
                    style: TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.bold,
                      color: balance >= 0 ? Colors.green : Colors.red,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Row(
                mainAxisAlignment: MainAxisAlignment.spaceBetween,
                children: [
                  Text('初始: ¥${(stat.initialBalance.toInt() / 100).toStringAsFixed(2)}',
                      style: TextStyle(fontSize: 12, color: Colors.grey[600])),
                  Row(
                    children: [
                      Text('收入 ', style: TextStyle(fontSize: 12, color: Colors.grey[600])),
                      Text('+¥${income.toStringAsFixed(2)}',
                          style: const TextStyle(fontSize: 12, color: Colors.green)),
                      const SizedBox(width: 12),
                      Text('支出 ', style: TextStyle(fontSize: 12, color: Colors.grey[600])),
                      Text('-¥${expense.toStringAsFixed(2)}',
                          style: const TextStyle(fontSize: 12, color: Colors.red)),
                    ],
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  void _showAccountActions(BuildContext context) {
    showModalBottomSheet(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.edit),
              title: const Text('编辑'),
              onTap: () {
                Navigator.pop(ctx);
                _AssetsView()._showAccountDialog(context, editStat: stat);
              },
            ),
            ListTile(
              leading: const Icon(Icons.delete, color: Colors.red),
              title: const Text('删除', style: TextStyle(color: Colors.red)),
              onTap: () {
                Navigator.pop(ctx);
                _confirmDelete(context, stat);
              },
            ),
          ],
        ),
      ),
    );
  }

  void _confirmDelete(BuildContext context, AssetAccountStatItem stat) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认删除'),
        content: Text('确定要删除账户 "${stat.name}" 吗？'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: const Text('取消')),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<AssetAccountCubit>().deleteAccount(stat.id.toInt());
            },
            child: const Text('删除', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}

class _BottomNav extends StatelessWidget {
  final int currentIndex;

  const _BottomNav({required this.currentIndex});

  @override
  Widget build(BuildContext context) {
    return BottomNavigationBar(
      currentIndex: currentIndex,
      type: BottomNavigationBarType.fixed,
      onTap: (index) {
        switch (index) {
          case 0:
            context.go(TransactionsRoute().location);
          case 1:
            context.go(StatsRoute().location);
          case 3:
            context.go(BorrowLendRoute().location);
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
    );
  }
}
