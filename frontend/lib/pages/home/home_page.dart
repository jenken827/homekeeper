import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/home_cubit.dart';
import 'package:fixnum/fixnum.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';
import 'package:money_tracker/router/router.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:money_tracker/utils/category_icon.dart';
import 'package:money_tracker/widgets/ai_fab.dart';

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
          title: const Text('Money Tracker'),
          actions: [
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: '记一笔',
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
            final transactions = state.transactions;
  
            return RefreshIndicator(
              onRefresh: () => context.read<HomeCubit>().load(),
              child: ListView(
                padding: const EdgeInsets.fromLTRB(16, 16, 16, 80),
                children: [
                  _SummaryCard(
                    income: (summary?.totalIncome ?? Int64(0)).toInt(),
                    expense: (summary?.totalExpense ?? Int64(0)).toInt(),
                  ),
                  const SizedBox(height: 16),
                  Row(
                    mainAxisAlignment: MainAxisAlignment.spaceBetween,
                    children: [
                      const Text(
                        '最近交易',
                        style: TextStyle(
                          fontSize: 18,
                          fontWeight: FontWeight.bold,
                        ),
                      ),
                      TextButton(
                        onPressed: () => context.go(TransactionsRoute().location),
                        child: const Text('查看全部'),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),
                  if (transactions.isEmpty)
                    const Center(
                      child: Padding(
                        padding: EdgeInsets.all(32),
                        child: Text(
                          '暂无交易记录',
                          style: TextStyle(color: Colors.grey),
                        ),
                      ),
                    )
                  else
                    ...transactions.map(
                      (t) => _TransactionItemTile(transaction: t),
                    ),
                ],
              ),
            );
          },
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-home',
          onReturn: () => context.read<HomeCubit>().load(),
        ),
        bottomNavigationBar: const _BottomNav(currentIndex: 0),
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
    final balance = income - expense;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          children: [
            Text(
              '本月结余',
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
                  label: '收入',
                  value: _fmt(income),
                  color: Colors.green,
                ),
                _SummaryItem(
                  label: '支出',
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
          value,
          style: TextStyle(
            fontSize: 16,
            fontWeight: FontWeight.bold,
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
    final amount = (transaction.amount.toInt() / 100);
    final isExpense = transaction.type.value == 1;
    final dateStr = DateFormat(
      'MM-dd',
    ).format(DateTime.parse(transaction.recordDate));

    return ListTile(
      leading: CircleAvatar(
        backgroundColor: Colors.grey[200],
        child: Icon(
          transaction.categoryIcon.isNotEmpty
              ? parseCategoryIcon(transaction.categoryIcon)
              : (isExpense ? Icons.arrow_downward : Icons.arrow_upward),
          color: isExpense ? Colors.red : Colors.green,
          size: transaction.categoryIcon.isNotEmpty ? 22 : 24,
        ),
      ),
      title: Text(
        transaction.categoryName.isNotEmpty ? transaction.categoryName : '未分类',
      ),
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
          case 2:
            context.go(AssetsRoute().location);
          case 3:
            context.go(DealRoute().location);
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