import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:fixnum/fixnum.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/home_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';
import 'package:homekeeper/widgets/module_settings_button.dart';

/// 资金管理首页：本月收支、常用入口、最近流水
///
/// 首页只回答「钱」的问题；临期与补货归物品管理，随手记归事件管理。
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
          title: Text(al.moduleFinance),
          actions: [
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: al.transactionAdd,
              onPressed: () => _openAddTransaction(context),
            ),
            const ModuleSettingsButton(),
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
                  const SizedBox(height: 24),
                  Text(
                    al.quickActions,
                    style: const TextStyle(
                      fontSize: 18,
                      fontWeight: FontWeight.bold,
                    ),
                  ),
                  const SizedBox(height: 12),
                  _QuickActionsGrid(
                    actions: [
                      _QuickAction(
                        icon: Icons.add_circle_outline,
                        label: al.transactionAdd,
                        onTap: () => _openAddTransaction(context),
                      ),
                      _QuickAction(
                        icon: Icons.receipt_long,
                        label: al.bottomNavTransactions,
                        onTap: () => context.push(TransactionsRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.account_balance_wallet_outlined,
                        label: al.bottomNavAssets,
                        onTap: () => context.push(AssetsRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.pie_chart_outline,
                        label: al.bottomNavStats,
                        onTap: () => context.push(StatsRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.swap_horiz,
                        label: al.bottomNavDeal,
                        onTap: () => context.push(DealRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.repeat,
                        label: al.quickRecurring,
                        onTap: () =>
                            context.push(RecurringTasksRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.category_outlined,
                        label: al.quickCategories,
                        onTap: () => context.push(CategoriesRoute().location),
                      ),
                      _QuickAction(
                        icon: Icons.label_outline,
                        label: al.quickTags,
                        onTap: () => context.push(TagsRoute().location),
                      ),
                    ],
                  ),
                  const SizedBox(height: 24),
                  _SectionHeader(
                    title: al.homeRecentTransactions,
                    actionLabel: al.viewAll,
                    onAction: () =>
                        context.push(TransactionsRoute().location),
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
        bottomNavigationBar:
            const MainBottomNav(currentIndex: MainTab.finance),
      ),
    );
  }

  Future<void> _openAddTransaction(BuildContext context) async {
    await context.push(TransactionAddRoute().location);
    if (context.mounted) {
      await context.read<HomeCubit>().load();
    }
  }
}

class _QuickActionsGrid extends StatelessWidget {
  final List<_QuickAction> actions;

  const _QuickActionsGrid({required this.actions});

  @override
  Widget build(BuildContext context) {
    return GridView.builder(
      shrinkWrap: true,
      physics: const NeverScrollableScrollPhysics(),
      itemCount: actions.length,
      gridDelegate: const SliverGridDelegateWithMaxCrossAxisExtent(
        maxCrossAxisExtent: 90,
        mainAxisExtent: 86,
        mainAxisSpacing: 12,
        crossAxisSpacing: 12,
      ),
      itemBuilder: (_, index) => actions[index],
    );
  }
}

class _QuickAction extends StatelessWidget {
  final IconData icon;
  final String label;
  final VoidCallback onTap;

  const _QuickAction({
    required this.icon,
    required this.label,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Card(
      margin: EdgeInsets.zero,
      clipBehavior: Clip.antiAlias,
      child: InkWell(
        onTap: onTap,
        child: Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 8),
          child: Column(
            mainAxisAlignment: MainAxisAlignment.center,
            children: [
              Icon(icon, size: 26, color: scheme.primary),
              const SizedBox(height: 6),
              Text(
                label,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelMedium,
              ),
            ],
          ),
        ),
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
    final scheme = Theme.of(context).colorScheme;

    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Text(
              al.homeMonthBalance,
              style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                    color: scheme.onSurfaceVariant,
                  ),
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
    final scheme = Theme.of(context).colorScheme;
    return Column(
      children: [
        Text(
          label,
          style: Theme.of(context).textTheme.bodySmall?.copyWith(
                color: scheme.onSurfaceVariant,
              ),
        ),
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
              style: const TextStyle(fontSize: 12, color: Colors.grey),
            ),
          ],
        ),
      ),
    );
  }
}
