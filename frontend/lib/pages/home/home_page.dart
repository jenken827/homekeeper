import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:fixnum/fixnum.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/home_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/utils/inventory_display.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';

/// 生活概览：这个月花了多少 + 家里什么快过期/该补货 + 最近流水
///
/// 首页不再只是「财务看板」：生活管家要回答的是「今天要处理什么」，
/// 所以临期和缺货排在流水前面。
class HomePage extends StatelessWidget {
  const HomePage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => HomeCubit(context.read<ServerRepository>())..load(),
      child: const _HomeView(),
    );
  }
}

class _HomeView extends StatelessWidget {
  const _HomeView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<HomeCubit, HomeState>(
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
          title: Text(al.appName),
          actions: [
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: al.transactionAdd,
              onPressed: () async {
                await context.push(TransactionAddRoute().location);
                if (context.mounted) {
                  context.read<HomeCubit>().load();
                }
              },
            ),
          ],
        ),
        body: BlocBuilder<HomeCubit, HomeState>(
          builder: (context, state) {
            if (state.isLoading) {
              return const Center(child: CircularProgressIndicator());
            }

            final summary = state.summary;
            return RefreshIndicator(
              onRefresh: () => context.read<HomeCubit>().load(),
              child: ListView(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 96),
                children: [
                  _SummaryCard(
                    income: (summary?.totalIncome ?? Int64(0)).toInt(),
                    expense: (summary?.totalExpense ?? Int64(0)).toInt(),
                  ),
                  const SizedBox(height: 20),
                  _SectionHeader(
                    title: al.homeExpiringTitle,
                    actionLabel: al.inventoryTitle,
                    onAction: () => context.go(InventoryRoute().location),
                  ),
                  const SizedBox(height: 8),
                  if (state.expiring.isEmpty)
                    _EmptyHint(text: al.homeExpiringEmpty)
                  else
                    ...state.expiring.take(5).map(
                          (item) => _InventoryRow(
                            item: item,
                            trailing: expiryLabel(
                              context,
                              item.expiresInDays,
                              hasExpiry: true,
                            ),
                            trailingColor: expiryColor(
                              item.expiresInDays,
                              hasExpiry: true,
                            ),
                          ),
                        ),
                  if (state.zero.isNotEmpty) ...[
                    const SizedBox(height: 16),
                    _SectionHeader(
                      title: al.homeZeroTitle,
                      actionLabel: al.inventoryTitle,
                      onAction: () => context.go(InventoryRoute().location),
                    ),
                    const SizedBox(height: 8),
                    Wrap(
                      spacing: 8,
                      runSpacing: 8,
                      children: state.zero.take(12).map((item) {
                        return ActionChip(
                          avatar: Icon(
                            inventoryIcon(item.categoryPath),
                            size: 16,
                          ),
                          label: Text(item.name),
                          onPressed: () => context.push(
                            InventoryDetailRoute(id: item.id.toInt()).location,
                          ),
                        );
                      }).toList(),
                    ),
                  ],
                  const SizedBox(height: 20),
                  _SectionHeader(
                    title: al.homeRecentTransactions,
                    actionLabel: al.viewAll,
                    onAction: () => context.go(TransactionsRoute().location),
                  ),
                  const SizedBox(height: 8),
                  if (state.transactions.isEmpty)
                    _EmptyHint(text: al.noData)
                  else
                    ...state.transactions
                        .map((t) => _TransactionItemTile(transaction: t)),
                ],
              ),
            );
          },
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-home',
          onReturn: () => context.read<HomeCubit>().load(),
        ),
        // 首页挂在「流水」这个入口下：它有流水列表，选址不当会让用户以为首页不存在
        bottomNavigationBar:
            const MainBottomNav(currentIndex: MainTab.home),
      ),
    );
  }
}

class _SectionHeader extends StatelessWidget {
  final String title;
  final String actionLabel;
  final VoidCallback onAction;

  const _SectionHeader({
    required this.title,
    required this.actionLabel,
    required this.onAction,
  });

  @override
  Widget build(BuildContext context) {
    return Row(
      mainAxisAlignment: MainAxisAlignment.spaceBetween,
      children: [
        Text(
          title,
          style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
        ),
        TextButton(onPressed: onAction, child: Text(actionLabel)),
      ],
    );
  }
}

class _EmptyHint extends StatelessWidget {
  final String text;

  const _EmptyHint({required this.text});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 12),
      child: Text(text, style: const TextStyle(color: Colors.grey)),
    );
  }
}

/// 首页上的库存一行
class _InventoryRow extends StatelessWidget {
  final InventoryItemView item;
  final String trailing;
  final Color trailingColor;

  const _InventoryRow({
    required this.item,
    required this.trailing,
    required this.trailingColor,
  });

  @override
  Widget build(BuildContext context) {
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        dense: true,
        leading: CircleAvatar(
          radius: 16,
          child: Icon(inventoryIcon(item.categoryPath), size: 16),
        ),
        title: Text(item.name),
        subtitle: Text(
          '${inventoryQty(item.qty)} ${item.baseUnit}'
          '${item.defaultLocation.isEmpty ? '' : ' · ${inventoryLocationLabel(context, item.defaultLocation)}'}',
        ),
        trailing: Text(
          trailing,
          style: TextStyle(fontSize: 12, color: trailingColor),
        ),
        onTap: () => context.push(
          InventoryDetailRoute(id: item.id.toInt()).location,
        ),
      ),
    );
  }
}

class _SummaryCard extends StatelessWidget {
  final int income;
  final int expense;

  const _SummaryCard({required this.income, required this.expense});

  String _fmt(int amount) {
    final v = amount / 100;
    return v >= 0 ? '+${v.toStringAsFixed(2)}' : v.toStringAsFixed(2);
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final balance = income - expense;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Text(
              al.homeMonthBalance,
              style: TextStyle(fontSize: 14, color: Colors.grey[600]),
            ),
            const SizedBox(height: 8),
            Text(
              '¥${(balance / 100).toStringAsFixed(2)}',
              style: TextStyle(
                fontSize: 32,
                fontWeight: FontWeight.bold,
                color: balance >= 0 ? Colors.green : Colors.red,
              ),
            ),
            const SizedBox(height: 16),
            Row(
              mainAxisAlignment: MainAxisAlignment.spaceAround,
              children: [
                _SummaryItem(
                  label: al.homeIncome,
                  value: _fmt(income),
                  color: Colors.green,
                ),
                _SummaryItem(
                  label: al.homeExpense,
                  value: _fmt(expense),
                  color: Colors.red,
                ),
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

  const _SummaryItem({
    required this.label,
    required this.value,
    required this.color,
  });

  @override
  Widget build(BuildContext context) {
    return Column(
      children: [
        Text(label, style: TextStyle(fontSize: 12, color: Colors.grey[600])),
        const SizedBox(height: 4),
        Text(
          '¥$value',
          style: TextStyle(
            fontSize: 16,
            fontWeight: FontWeight.w500,
            color: color,
          ),
        ),
      ],
    );
  }
}

class _TransactionItemTile extends StatelessWidget {
  final TransactionItem transaction;

  const _TransactionItemTile({required this.transaction});

  @override
  Widget build(BuildContext context) {
    final amount = transaction.amount.toInt() / 100;
    final isExpense = transaction.type == TransactionType.EXPENSE;
    final dateStr = transaction.recordDate;

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: CircleAvatar(
          child: Icon(
            isExpense ? Icons.arrow_upward : Icons.arrow_downward,
            color: isExpense ? Colors.red : Colors.green,
          ),
        ),
        title: Text(transaction.categoryName),
        subtitle: Text('${transaction.assetAccountName} ${transaction.note}'),
        trailing: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          crossAxisAlignment: CrossAxisAlignment.end,
          children: [
            Text(
              '${isExpense ? '-' : '+'}¥${amount.toStringAsFixed(2)}',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                color: isExpense ? Colors.red : Colors.green,
              ),
            ),
            Text(
              dateStr,
              style: TextStyle(fontSize: 12, color: Colors.grey[600]),
            ),
          ],
        ),
        onTap: () => context.push(
          TransactionEditRoute(id: transaction.id.toInt()).location,
        ),
      ),
    );
  }
}
