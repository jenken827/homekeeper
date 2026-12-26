import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/group_cubit.dart';
import 'package:homekeeper/blocs/stats_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:fixnum/fixnum.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';
import 'package:homekeeper/widgets/scope_selector.dart';
import 'package:intl/intl.dart';

class StatsPage extends StatelessWidget {
  const StatsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider(
          create: (_) => StatsCubit(context.read<ServerRepository>())..load(),
        ),
        BlocProvider(
          create: (_) => GroupCubit(context.read<ServerRepository>())..load(),
        ),
      ],
      child: const _StatsView(),
    );
  }
}

class _StatsView extends StatelessWidget {
  const _StatsView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final group = context.watch<GroupCubit>().state;

    return Scaffold(
      appBar: AppBar(title: Text(al.statsTitle)),
      body: BlocBuilder<StatsCubit, StatsState>(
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
                    onPressed: () => context.read<StatsCubit>().load(),
                    child: Text(al.transactionRetry),
                  ),
                ],
              ),
            );
          }

          return ListView(
            padding: const EdgeInsets.fromLTRB(16, 16, 16, 96),
            children: [
              if (group.hasGroup) ...[
                Center(
                  child: Builder(builder: (context) {
                    final stats = context.watch<StatsCubit>().state;
                    return ScopeSelector(
                      scope: stats.scope,
                      groups: group.groups,
                      groupId: stats.groupId ?? group.selectedGroupId,
                      onChanged: (v, gid) {
                        if (gid != null) {
                          context.read<GroupCubit>().select(gid);
                        }
                        context.read<StatsCubit>().setScope(v, groupId: gid);
                      },
                    );
                  }),
                ),
                const SizedBox(height: 8),
              ],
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
              const _TrendChartCard(),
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
      floatingActionButton: AiFloatingActionButton(
        heroTag: 'ai-fab-stats',
        onReturn: () => context.read<StatsCubit>().load(),
      ),
      bottomNavigationBar: const MainBottomNav(currentIndex: MainTab.finance),
    );
  }
}

class _PeriodToggle extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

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
              children: [
                Text(al.statsPeriodMonthly),
                Text(al.statsPeriodCustom),
              ],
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
    final al = AppLocalizations.of(context)!;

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
                      title: Text(al.statsYear),
                      children: List.generate(DateTime.now().year - 2019, (i) {
                        final year = DateTime.now().year - i;
                        return SimpleDialogOption(
                          onPressed: () => Navigator.pop(ctx, year),
                          child: Text('$year'),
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
                    ? '${state.currentMonth.year}'
                    : DateFormat('yyyy-MM').format(state.currentMonth),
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
              children: [
                Text(al.statsMonth, style: TextStyle(fontSize: 13)),
                Text(al.statsYear, style: TextStyle(fontSize: 13)),
              ],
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
    final al = AppLocalizations.of(context)!;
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
                    : al.statsStartDate,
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
                    : al.statsEndDate,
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
    final al = AppLocalizations.of(context)!;
    final balance = income - expense;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Row(
          mainAxisAlignment: MainAxisAlignment.spaceAround,
          children: [
            _SummaryItem(
              label: al.statsIncome,
              value: '¥${(income / 100).toStringAsFixed(2)}',
              color: Colors.green,
            ),
            _SummaryItem(
              label: al.statsExpense,
              value: '¥${(expense / 100).toStringAsFixed(2)}',
              color: Colors.red,
            ),
            _SummaryItem(
              label: al.statsBalance,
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Row(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            SegmentedButton<TransactionType>(
              segments: [
                ButtonSegment(
                  value: TransactionType.EXPENSE,
                  label: Text(al.transactionTypeExpense),
                ),
                ButtonSegment(
                  value: TransactionType.INCOME,
                  label: Text(al.transactionTypeIncome),
                ),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              al.statsCategoryStats,
              style: TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.bold,
                color: Theme.of(context).colorScheme.onSurface,
              ),
            ),
            const SizedBox(height: 8),
            if (state.categoryStats.isEmpty)
              Center(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text(al.noData),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        final isExpense = state.categoryStatsType == TransactionType.EXPENSE;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              isExpense ? al.statsAccountExpense : al.statsAccountIncome,
              style: TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.bold,
                color: Theme.of(context).colorScheme.onSurface,
              ),
            ),
            const SizedBox(height: 8),
            if (state.accountStats.isEmpty)
              Center(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text(al.noData),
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
    final al = AppLocalizations.of(context)!;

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
              isExpense ? al.statsTagExpense : al.statsTagIncome,
              style: TextStyle(
                fontSize: 18,
                fontWeight: FontWeight.bold,
                color: Theme.of(context).colorScheme.onSurface,
              ),
            ),
            const SizedBox(height: 8),
            if (state.tagStats.isEmpty)
              Center(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Text(al.noData),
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

// ---------------- 收支趋势折线图 ----------------

/// 折线图卡片：月度按天、年度按月，自定义区间 >60 天按月
class _TrendChartCard extends StatelessWidget {
  const _TrendChartCard();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return BlocBuilder<StatsCubit, StatsState>(
      builder: (context, state) {
        if (state.trend.isEmpty) {
          return const SizedBox.shrink();
        }
        final income = state.trend
            .map((p) => p.income.toInt().toDouble())
            .toList();
        final expense = state.trend
            .map((p) => p.expense.toInt().toDouble())
            .toList();
        final labels = state.trend.map((p) => p.label).toList();
        final byMonth = state.trendGranularity == TrendGranularity.TREND_MONTH;
        final incomeColor = Colors.green.shade600;
        final expenseColor = Colors.red.shade400;

        return Card(
          margin: EdgeInsets.zero,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        '${al.statsTrendTitle}'
                        '${byMonth ? ' · ${al.statsTrendByMonth}' : ' · ${al.statsTrendByDay}'}',
                        style: const TextStyle(
                            fontSize: 15, fontWeight: FontWeight.bold),
                      ),
                    ),
                    _legendDot(incomeColor, al.statsIncome),
                    const SizedBox(width: 10),
                    _legendDot(expenseColor, al.statsExpense),
                  ],
                ),
                const SizedBox(height: 10),
                SizedBox(
                  height: 190,
                  child: CustomPaint(
                    size: Size.infinite,
                    painter: _TrendPainter(
                      income: income,
                      expense: expense,
                      labels: labels,
                      incomeColor: incomeColor,
                      expenseColor: expenseColor,
                      gridColor: Theme.of(context)
                          .colorScheme
                          .outlineVariant
                          .withValues(alpha: 0.7),
                      textStyle: TextStyle(
                        fontSize: 10,
                        color: Theme.of(context).colorScheme.onSurfaceVariant,
                      ),
                      showDots: state.trend.length <= 31,
                    ),
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  Widget _legendDot(Color color, String label) {
    return Row(
      mainAxisSize: MainAxisSize.min,
      children: [
        Container(
          width: 8,
          height: 8,
          decoration: BoxDecoration(color: color, shape: BoxShape.circle),
        ),
        const SizedBox(width: 4),
        Text(label, style: const TextStyle(fontSize: 11)),
      ],
    );
  }
}

class _TrendPainter extends CustomPainter {
  final List<double> income;
  final List<double> expense;
  final List<String> labels;
  final Color incomeColor;
  final Color expenseColor;
  final Color gridColor;
  final TextStyle textStyle;
  final bool showDots;

  _TrendPainter({
    required this.income,
    required this.expense,
    required this.labels,
    required this.incomeColor,
    required this.expenseColor,
    required this.gridColor,
    required this.textStyle,
    required this.showDots,
  });

  @override
  void paint(Canvas canvas, Size size) {
    const left = 44.0;
    const right = 8.0;
    const top = 8.0;
    const bottom = 20.0;
    final w = size.width - left - right;
    final h = size.height - top - bottom;
    if (w <= 0 || h <= 0) return;

    final n = income.length;
    if (n == 0) return;

    // 纵轴上限取整到「好看」的刻度
    var maxV = 0.0;
    for (final v in [...income, ...expense]) {
      if (v > maxV) maxV = v;
    }
    if (maxV <= 0) maxV = 100; // 全是 0 时给个占位刻度，避免除零
    final step = _niceStep(maxV / 4);
    final axisTop = (maxV / step).ceil() * step;

    double yOf(double v) => top + h - (v / axisTop) * h;
    double xOf(int i) => n == 1 ? left + w / 2 : left + (i / (n - 1)) * w;

    // 网格线 + 纵轴刻度
    final gridPaint = Paint()
      ..color = gridColor
      ..strokeWidth = 1;
    for (var v = 0.0; v <= axisTop + 1e-9; v += step) {
      final y = yOf(v);
      canvas.drawLine(Offset(left, y), Offset(left + w, y), gridPaint);
      final tp = TextPainter(
        text: TextSpan(text: _axisLabel(v), style: textStyle),
        textDirection: ui.TextDirection.ltr,
      )..layout();
      tp.paint(canvas, Offset(left - 6 - tp.width, y - tp.height / 2));
    }

    // 折线
    void drawLine(List<double> values, Color color) {
      final path = Path();
      for (var i = 0; i < n; i++) {
        final p = Offset(xOf(i), yOf(values[i]));
        if (i == 0) {
          path.moveTo(p.dx, p.dy);
        } else {
          path.lineTo(p.dx, p.dy);
        }
      }
      canvas.drawPath(
        path,
        Paint()
          ..color = color
          ..style = PaintingStyle.stroke
          ..strokeWidth = 2
          ..strokeJoin = StrokeJoin.round
          ..strokeCap = StrokeCap.round,
      );
      if (showDots) {
        final dot = Paint()..color = color;
        for (var i = 0; i < n; i++) {
          canvas.drawCircle(Offset(xOf(i), yOf(values[i])), 2.4, dot);
        }
      }
    }

    drawLine(income, incomeColor);
    drawLine(expense, expenseColor);

    // 横轴标签：最多 5 个，均匀取
    final maxLabels = 5;
    final stride = n <= maxLabels ? 1 : ((n - 1) / (maxLabels - 1)).ceil();
    for (var i = 0; i < n; i += stride) {
      final tp = TextPainter(
        text: TextSpan(text: _shortLabel(labels[i]), style: textStyle),
        textDirection: ui.TextDirection.ltr,
      )..layout();
      var dx = xOf(i) - tp.width / 2;
      if (dx < left - 20) dx = left - 20;
      if (dx + tp.width > size.width) dx = size.width - tp.width;
      tp.paint(canvas, Offset(dx, top + h + 5));
    }
  }

  /// 把刻度值取整成 1/2/5 × 10^n
  double _niceStep(double raw) {
    if (raw <= 0) return 1;
    final mag = math.pow(10, (math.log(raw) / math.ln10).floor()).toDouble();
    final norm = raw / mag;
    double nice;
    if (norm <= 1) {
      nice = 1;
    } else if (norm <= 2) {
      nice = 2;
    } else if (norm <= 5) {
      nice = 5;
    } else {
      nice = 10;
    }
    return nice * mag;
  }

  /// 纵轴刻度文案（分 → 元，大数缩写）
  String _axisLabel(double cents) {
    final yuan = cents / 100;
    if (yuan >= 10000) return '${(yuan / 10000).toStringAsFixed(1)}万';
    if (yuan >= 1000) return '${(yuan / 1000).toStringAsFixed(1)}k';
    return yuan.toStringAsFixed(0);
  }

  /// 横轴标签：按天只显示 MM-DD，按月显示 YY-MM
  String _shortLabel(String label) {
    if (label.length == 10) return label.substring(5); // yyyy-MM-dd -> MM-dd
    if (label.length == 7) return label.substring(2); // yyyy-MM -> yy-MM
    return label;
  }

  @override
  bool shouldRepaint(covariant _TrendPainter old) {
    return old.income != income ||
        old.expense != expense ||
        old.labels != labels ||
        old.showDots != showDots;
  }
}
