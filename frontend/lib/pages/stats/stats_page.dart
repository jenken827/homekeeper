import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/stats_cubit.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:fixnum/fixnum.dart';
import 'package:money_tracker/router/router.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

class StatsPage extends StatelessWidget {
  const StatsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => StatsCubit(context.read<ServerRepository>())..load(),
      child: const _StatsView(),
    );
  }
}

class _StatsView extends StatelessWidget {
  const _StatsView();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('统计')),
      body: BlocBuilder<StatsCubit, StatsState>(
        builder: (context, state) {
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          return ListView(
            padding: const EdgeInsets.all(16),
            children: [
              _PeriodToggle(),
              const SizedBox(height: 8),
              if (state.periodMode == StatsPeriodMode.monthly)
                _MonthSelector()
              else
                _CustomDateRangeSelector(),
              const SizedBox(height: 16),
              _SummaryCard(
                income: (state.summary?.totalIncome ?? Int64(0)).toInt(),
                expense: (state.summary?.totalExpense ?? Int64(0)).toInt(),
              ),
              const SizedBox(height: 16),
              _TransactionTypeToggle(),
              const SizedBox(height: 24),
              _CategoryStatsSection(),
              const SizedBox(height: 24),
              _AccountStatsSection(),
              const SizedBox(height: 24),
              _TagStatsSection(),
            ],
          );
        },
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: 1,
        type: BottomNavigationBarType.fixed,
        onTap: (index) {
          switch (index) {
            case 0:
              context.go(TransactionsRoute().location);
            case 2:
              context.go(AssetsRoute().location);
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
      ),
    );
  }
}

class _PeriodToggle extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            ToggleButtons(
              isSelected: [
                state.periodMode == StatsPeriodMode.monthly,
                state.periodMode == StatsPeriodMode.custom,
              ],
              onPressed: (index) {
                context.read<StatsCubit>().setPeriodMode(
                      index == 0 ? StatsPeriodMode.monthly : StatsPeriodMode.custom,
                    );
              },
              borderRadius: BorderRadius.circular(8),
              constraints: const BoxConstraints(minHeight: 32, minWidth: 56),
              children: const [Text('按月/年'), Text('自定义区间')],
            ),
          ],
        );
      },
    );
  }
}

class _MonthSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            IconButton(
              icon: const Icon(Icons.chevron_left),
              onPressed: () => context.read<StatsCubit>().previousMonth(),
            ),
            TextButton(
              onPressed: () async {
                if (state.isYearly) {
                  final picked = await showDialog<int>(
                    context: context,
                    builder: (ctx) => SimpleDialog(
                      title: const Text('选择年份'),
                      children: List.generate(DateTime.now().year - 2019, (i) {
                        final year = DateTime.now().year - i;
                        return SimpleDialogOption(
                          onPressed: () => Navigator.pop(ctx, year),
                          child: Text('$year年'),
                        );
                      }),
                    ),
                  );
                  if (picked != null && context.mounted) {
                    context.read<StatsCubit>().setMonth(DateTime(picked, 1));
                  }
                } else {
                  final picked = await showDatePicker(
                    context: context,
                    initialDate: state.currentMonth,
                    firstDate: DateTime(2020),
                    lastDate: DateTime.now(),
                    initialDatePickerMode: DatePickerMode.year,
                  );
                  if (picked != null && context.mounted) {
                    context.read<StatsCubit>().setMonth(picked);
                  }
                }
              },
              child: Text(
                state.isYearly
                    ? '${state.currentMonth.year}年'
                    : DateFormat('yyyy年MM月').format(state.currentMonth),
                style: const TextStyle(
                  fontSize: 18,
                  fontWeight: FontWeight.bold,
                ),
              ),
            ),
            IconButton(
              icon: const Icon(Icons.chevron_right),
              onPressed: () => context.read<StatsCubit>().nextMonth(),
            ),
            const SizedBox(width: 8),
            ToggleButtons(
              isSelected: [!state.isYearly, state.isYearly],
              onPressed: (index) {
                context.read<StatsCubit>().setYear(index == 1);
              },
              borderRadius: BorderRadius.circular(8),
              constraints: const BoxConstraints(minHeight: 28, minWidth: 40),
              children: const [Text('月', style: TextStyle(fontSize: 13)), Text('年', style: TextStyle(fontSize: 13))],
            ),
          ],
        );
      },
    );
  }
}

class _CustomDateRangeSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        final fmt = DateFormat('yyyy-MM-dd');
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            TextButton.icon(
              icon: const Icon(Icons.calendar_today, size: 16),
              label: Text(
                state.customStartDate != null
                    ? fmt.format(state.customStartDate!)
                    : '开始日期',
                style: TextStyle(
                  fontSize: 14,
                  color: state.customStartDate != null ? null : Colors.grey,
                ),
              ),
              onPressed: () async {
                final picked = await showDatePicker(
                  context: context,
                  initialDate: state.customStartDate ?? DateTime.now(),
                  firstDate: DateTime(2020),
                  lastDate: DateTime.now(),
                );
                if (picked != null && context.mounted) {
                  context.read<StatsCubit>().setCustomStartDate(picked);
                }
              },
            ),
            const Text(' — ', style: TextStyle(fontSize: 16)),
            TextButton.icon(
              icon: const Icon(Icons.calendar_today, size: 16),
              label: Text(
                state.customEndDate != null
                    ? fmt.format(state.customEndDate!)
                    : '结束日期',
                style: TextStyle(
                  fontSize: 14,
                  color: state.customEndDate != null ? null : Colors.grey,
                ),
              ),
              onPressed: () async {
                final picked = await showDatePicker(
                  context: context,
                  initialDate: state.customEndDate ?? DateTime.now(),
                  firstDate: DateTime(2020),
                  lastDate: DateTime.now(),
                );
                if (picked != null && context.mounted) {
                  context.read<StatsCubit>().setCustomEndDate(picked);
                }
              },
            ),
          ],
        );
      },
    );
  }
}

class _SummaryCard extends StatelessWidget {
  final int income;
  final int expense;

  const _SummaryCard({required this.income, required this.expense});

  @override
  Widget build(BuildContext context) {
    final balance = income - expense;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceAround,
          children: [
            _SummaryItem(
              label: '收入',
              value: '¥${(income / 100).toStringAsFixed(2)}',
              color: Colors.green,
            ),
            _SummaryItem(
              label: '支出',
              value: '¥${(expense / 100).toStringAsFixed(2)}',
              color: Colors.red,
            ),
            _SummaryItem(
              label: '结余',
              value: '¥${(balance / 100).toStringAsFixed(2)}',
              color: balance >= 0 ? Colors.green : Colors.red,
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

class _TransactionTypeToggle extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            SegmentedButton<TransactionType>(
              segments: const [
                ButtonSegment(
                  value: TransactionType.EXPENSE,
                  label: Text('支出'),
                ),
                ButtonSegment(value: TransactionType.INCOME, label: Text('收入')),
              ],
              selected: {state.categoryStatsType},
              onSelectionChanged: (set) {
                if (set.isNotEmpty) {
                  context.read<StatsCubit>().setCategoryStatsType(set.first);
                }
              },
            ),
          ],
        );
      },
    );
  }
}

class _CategoryStatsSection extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              '分类统计',
              style: TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 8),
            if (state.categoryStats.isEmpty)
              const Center(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('暂无数据'),
                ),
              )
            else
              ...state.categoryStats.map(
                (s) => _StatBar(
                  label: s.categoryName,
                  amount: s.totalAmount.toInt(),
                  percentage: s.percentage,
                ),
              ),
          ],
        );
      },
    );
  }
}

class _AccountStatsSection extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        final isExpense = state.categoryStatsType == TransactionType.EXPENSE;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              isExpense ? '账户支出分布' : '账户收入分布',
              style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 8),
            if (state.accountStats.isEmpty)
              const Center(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('暂无数据'),
                ),
              )
            else
              ...state.accountStats.map(
                (s) => _StatBar(
                  label: s.assetAccountName,
                  amount: s.totalAmount.toInt(),
                  percentage: s.percentage,
                ),
              ),
          ],
        );
      },
    );
  }
}

class _TagStatsSection extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        final total = state.tagStats.fold<int>(
          0,
          (sum, s) => sum + s.totalAmount.toInt(),
        );
        final isExpense = state.categoryStatsType == TransactionType.EXPENSE;

        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              isExpense ? '标签支出统计' : '标签收入统计',
              style: const TextStyle(fontSize: 18, fontWeight: FontWeight.bold),
            ),
            const SizedBox(height: 8),
            if (state.tagStats.isEmpty)
              const Center(
                child: Padding(
                  padding: EdgeInsets.all(16),
                  child: Text('暂无数据'),
                ),
              )
            else
              ...state.tagStats.map(
                (s) => _StatBar(
                  label: s.tagName,
                  amount: s.totalAmount.toInt(),
                  percentage: total > 0
                      ? s.totalAmount.toInt() / total * 100
                      : 0,
                ),
              ),
          ],
        );
      },
    );
  }
}

class _StatBar extends StatelessWidget {
  final String label;
  final int amount;
  final double percentage;

  const _StatBar({
    required this.label,
    required this.amount,
    required this.percentage,
  });

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            mainAxisAlignment: MainAxisAlignment.spaceBetween,
            children: [
              Text(label),
              Text(
                '¥${(amount / 100).toStringAsFixed(2)} (${percentage.toStringAsFixed(1)}%)',
              ),
            ],
          ),
          const SizedBox(height: 4),
          LinearProgressIndicator(
            value: percentage / 100,
            backgroundColor: Colors.grey[200],
          ),
        ],
      ),
    );
  }
}
