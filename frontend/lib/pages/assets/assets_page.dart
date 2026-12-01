import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/asset_account_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/router/router.dart';
import 'package:money_tracker/utils/utils.dart';
import 'package:money_tracker/widgets/ai_fab.dart';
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
    final al = AppLocalizations.of(context)!;

    return Scaffold(
      appBar: AppBar(
        title: Text(al.assetTitle),
        actions: [
          IconButton(
            icon: const Icon(Icons.refresh),
            tooltip: 'Recalculate',
            onPressed: () => _recalculateBalance(context),
          ),
          IconButton(
            icon: const Icon(Icons.add),
            tooltip: al.assetAdd,
            onPressed: () => _showAccountDialog(context),
          ),
        ],
      ),
      body: BlocBuilder<AssetAccountCubit, AssetAccountState>(
        builder: (context, state) {
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          // 显示错误信息
          if (state.error != null) {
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
                    onPressed: () => context.read<AssetAccountCubit>().load(),
                    child: Text(al.transactionRetry),
                  ),
                ],
              ),
            );
          }

          return ListView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 80),
            children: [
              _SummaryCard(state: state),
              const SizedBox(height: 24),
              Text(al.assetTitle, style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold)),
              const SizedBox(height: 8),
              ...(state.summary?.accounts ?? []).map((stat) {
                final acc = state.accounts
                    .where((a) => a.id.toInt() == stat.id.toInt())
                    .firstOrNull;
                return _AccountCard(
                  stat: stat,
                  accountType: _normalizeAccountType(acc),
                );
              }),
            ],
          );
        },
      ),
      floatingActionButton: AiFloatingActionButton(
        heroTag: 'ai-fab-assets',
        onReturn: () => context.read<AssetAccountCubit>().load(),
      ),
      bottomNavigationBar: const _BottomNav(currentIndex: 2),
    );
  }

  void _recalculateBalance(BuildContext context) async {
    final repo = context.read<ServerRepository>();
    
    showDialog(
      context: context,
      barrierDismissible: false,
      builder: (ctx) => const AlertDialog(
        content: Row(
          children: [
            CircularProgressIndicator(),
            SizedBox(width: 16),
            Text('Recalculating...'),
          ],
        ),
      ),
    );

    final result = await repo.assetAccountRecalculateBalance();
    if (context.mounted) {
      Navigator.pop(context); // Close loading dialog
      if (result.success) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Recalculated successfully')),
        );
        context.read<AssetAccountCubit>().load();
      } else {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('Error: ${result.message}'), backgroundColor: Colors.red),
        );
      }
    }
  }

  void _showAccountDialog(BuildContext context, {AssetAccountStatItem? editStat}) async {
    final al = AppLocalizations.of(context)!;
    final isEdit = editStat != null;
    final cubit = context.read<AssetAccountCubit>();
    final nameCtrl = TextEditingController(text: isEdit ? editStat.name : '');
    final balanceCtrl = TextEditingController(
      text: isEdit ? (editStat.currentBalance.toInt() / 100).toStringAsFixed(2) : '',
    );
    IconPickerIcon? selectedIcon;
    // 账户类型不在汇总项里，从账户列表回查
    var accountType = AccountType.NORMAL;
    if (isEdit) {
      final acc = cubit.state.accounts
          .where((a) => a.id.toInt() == editStat.id.toInt())
          .firstOrNull;
      accountType = _normalizeAccountType(acc);
    }

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: Text(isEdit ? al.assetEdit : al.assetAdd),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: InputDecoration(labelText: al.assetName),
                  ),
                  const SizedBox(height: 16),
                  TextField(
                    controller: balanceCtrl,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: InputDecoration(
                      labelText: al.assetBalance,
                      prefixText: '¥ ',
                    ),
                  ),
                  const SizedBox(height: 16),
                  DropdownButtonFormField<AccountType>(
                    initialValue: accountType,
                    decoration: InputDecoration(labelText: al.accountType),
                    items: [
                      DropdownMenuItem(
                        value: AccountType.NORMAL,
                        child: Text(al.accountTypeNormal),
                      ),
                      DropdownMenuItem(
                        value: AccountType.DEAL,
                        child: Text(al.accountTypeDeal),
                      ),
                    ],
                    onChanged: (v) => setDialogState(() => accountType = v!),
                  ),
                  const SizedBox(height: 16),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
                        : (isEdit && editStat.icon.isNotEmpty)
                            ? Icon(parseCategoryIcon(editStat.icon))
                            : const Icon(Icons.image),
                    title: Text(al.assetIcon),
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
              TextButton(onPressed: () => Navigator.pop(ctx), child: Text(al.cancel)),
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
                        currentBalance: balance.round(),
                        accountType: accountType,
                      );
                    } else {
                      cubit.createAccount(
                        name: nameCtrl.text.trim(),
                        icon: iconStr,
                        currentBalance: balance.round(),
                        accountType: accountType,
                      );
                    }
                    Navigator.pop(ctx);
                  }
                },
                child: Text(al.confirm),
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

  String _fmtIncome(int amount) {
    final v = amount / 100;
    return '+${v.toStringAsFixed(2)}';
  }

  String _fmtExpense(int amount) {
    final v = amount / 100;
    return '-${v.toStringAsFixed(2)}';
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final summary = state.summary;
    final totalIncome = summary != null ? summary.totalIncome.toInt() : 0;
    final totalExpense = summary != null ? summary.totalExpense.toInt() : 0;
    final colorScheme = Theme.of(context).colorScheme;

    // 普通账户计入资产；往来型账户（先用后付）余额为负表示欠款，计入负债
    var assets = 0;
    var liabilities = 0;
    for (final a in state.accounts) {
      final balance = a.currentBalance.toInt();
      if (a.accountType == AccountType.DEAL) {
        liabilities += -balance;
      } else {
        assets += balance;
      }
    }
    final net = assets - liabilities;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Text(
              al.assetsNet,
              style: TextStyle(fontSize: 14, color: colorScheme.onSurfaceVariant),
            ),
            const SizedBox(height: 8),
            Text(
              '¥${(net / 100).toStringAsFixed(2)}',
              style: TextStyle(
                fontSize: 32,
                fontWeight: FontWeight.bold,
                color: net >= 0 ? colorScheme.primary : colorScheme.error,
              ),
            ),
            const SizedBox(height: 16),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceAround,
              children: [
                _SummaryItem(
                    label: al.assetsGroupAssets,
                    value: (assets / 100).toStringAsFixed(2),
                    color: colorScheme.primary),
                _SummaryItem(
                    label: al.assetsGroupLiabilities,
                    value: (liabilities / 100).toStringAsFixed(2),
                    color: Colors.deepOrange),
              ],
            ),
            const Divider(height: 24),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceAround,
              children: [
                _SummaryItem(label: al.assetTotalIncome, value: _fmtIncome(totalIncome), color: Colors.green),
                _SummaryItem(label: al.assetTotalExpense, value: _fmtExpense(totalExpense), color: Colors.red),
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
  final AccountType accountType;

  const _AccountCard({required this.stat, this.accountType = AccountType.NORMAL});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final balance = stat.currentBalance.toInt() / 100;
    final income = stat.income.toInt() / 100;
    final expense = stat.expense.toInt() / 100;
    final colorScheme = Theme.of(context).colorScheme;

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
                  if (accountType == AccountType.DEAL)
                    Container(
                      margin: const EdgeInsets.only(right: 6),
                      padding: const EdgeInsets.symmetric(
                          horizontal: 6, vertical: 2),
                      decoration: BoxDecoration(
                        color: Colors.deepOrange.withValues(alpha: 0.15),
                        borderRadius: BorderRadius.circular(4),
                      ),
                      child: Text(
                        al.assetsGroupLiabilities,
                        style: const TextStyle(
                            fontSize: 10, color: Colors.deepOrange),
                      ),
                    ),
                  Container(
                    padding: const EdgeInsets.all(8),
                    decoration: BoxDecoration(
                      color: colorScheme.primaryContainer,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: stat.icon.isNotEmpty
                        ? Icon(parseCategoryIcon(stat.icon), color: colorScheme.onPrimaryContainer)
                        : Icon(Icons.account_balance_wallet, color: colorScheme.onPrimaryContainer),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Text(stat.name, style: const TextStyle(fontSize: 16, fontWeight: FontWeight.w500)),
                  ),
                  Text(
                    '¥${balance.toStringAsFixed(2)}',
                    style: TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.bold,
                      color: balance >= 0 ? colorScheme.primary : colorScheme.error,
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  Text('${al.statsIncome} ', style: TextStyle(fontSize: 12, color: colorScheme.onSurfaceVariant)),
                  Text('+¥${income.toStringAsFixed(2)}',
                      style: const TextStyle(fontSize: 12, color: Colors.green)),
                  const SizedBox(width: 12),
                  Text('${al.statsExpense} ', style: TextStyle(fontSize: 12, color: colorScheme.onSurfaceVariant)),
                  Text('-¥${expense.toStringAsFixed(2)}',
                      style: const TextStyle(fontSize: 12, color: Colors.red)),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  void _showAccountActions(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    showModalBottomSheet(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.edit),
              title: Text(al.edit),
              onTap: () {
                Navigator.pop(ctx);
                _AssetsView()._showAccountDialog(context, editStat: stat);
              },
            ),
            ListTile(
              leading: const Icon(Icons.delete, color: Colors.red),
              title: Text(al.delete, style: TextStyle(color: Colors.red)),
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
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Text('${al.delete} "${stat.name}"?'),
        actions: [
          TextButton(onPressed: () => Navigator.pop(ctx), child: Text(al.cancel)),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<AssetAccountCubit>().deleteAccount(stat.id.toInt());
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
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
    final al = AppLocalizations.of(context)!;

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
            context.go(DealRoute().location);
          case 4:
            context.go(SettingsRoute().location);
        }
      },
      items: [
        BottomNavigationBarItem(icon: Icon(Icons.receipt_long), label: al.bottomNavTransactions),
        BottomNavigationBarItem(icon: Icon(Icons.pie_chart), label: al.bottomNavStats),
        BottomNavigationBarItem(icon: Icon(Icons.account_balance_wallet), label: al.bottomNavAssets),
        BottomNavigationBarItem(icon: Icon(Icons.compare_arrows), label: al.bottomNavDeal),
        BottomNavigationBarItem(icon: Icon(Icons.settings), label: al.bottomNavSettings),
      ],
    );
  }
}

/// 把账户类型归一成 NORMAL / DEAL 两者之一
///
/// `account_type` 是 proto3 optional 字段：历史行（以及未显式传该字段的创建请求）
/// 读出来是 `ACCOUNT_TYPE_UNSPECIFIED(0)`。下拉框只列了 NORMAL/DEAL，
/// 若把 0 直接塞进 `DropdownButtonFormField.initialValue` 会触发
/// 「There should be exactly one item with [DropdownButton]'s value」断言崩溃。
AccountType _normalizeAccountType(AssetAccount? acc) {
  if (acc == null ||
      !acc.hasAccountType() ||
      acc.accountType == AccountType.ACCOUNT_TYPE_UNSPECIFIED) {
    return AccountType.NORMAL;
  }
  return acc.accountType;
}
