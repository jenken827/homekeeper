import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/recurring_task_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/asset_account_api.pb.dart';
import 'package:homekeeper/proto/native/category_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/recurring_task_api.pb.dart';
import 'package:homekeeper/proto/native/tag_api.pb.dart';
import 'package:homekeeper/widgets/ai_fab.dart';

class RecurringTasksPage extends StatelessWidget {
  const RecurringTasksPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) =>
          RecurringTaskCubit(context.read<ServerRepository>())..load(),
      child: const _RecurringTasksView(),
    );
  }
}

class _RecurringTasksView extends StatefulWidget {
  const _RecurringTasksView();

  @override
  State<_RecurringTasksView> createState() => _RecurringTasksViewState();
}

class _RecurringTasksViewState extends State<_RecurringTasksView> {
  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<RecurringTaskCubit, RecurringTaskState>(
      listenWhen: (prev, curr) =>
          curr.error != null &&
          prev.error != curr.error &&
          curr.lastCompletedTaskId == null,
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
          title: Text(al.recurringTitle),
          actions: [
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: al.recurringAdd,
              onPressed: () => showTaskDialog(),
            ),
          ],
        ),
        body: BlocBuilder<RecurringTaskCubit, RecurringTaskState>(
          builder: (context, state) {
            if (state.isLoading) {
              return const Center(child: CircularProgressIndicator());
            }
  
            final tasks = state.tasks;
            if (tasks.isEmpty) {
              return Center(child: Text(al.noData));
            }
  
            return ListView.builder(
              padding: const EdgeInsets.only(bottom: 80),
              itemCount: tasks.length,
              itemBuilder: (context, index) {
                final task = tasks[index];
                return _TaskTile(
                  task: task,
                  onEdit: () => showTaskDialog(task: task),
                );
              },
            );
          },
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-recurring',
          onReturn: () => context.read<RecurringTaskCubit>().load(),
        ),
      ),
    );
  }

  void showTaskDialog({RecurringTask? task}) {
    final al = AppLocalizations.of(context)!;
    final repo = context.read<ServerRepository>();
    final cubit = context.read<RecurringTaskCubit>();
    final isEdit = task != null;

    final nameCtrl = TextEditingController(text: task?.name ?? '');
    final amountCtrl = TextEditingController(
      text: task != null ? (task.amount.toInt() / 100).toStringAsFixed(2) : '',
    );
    final noteCtrl = TextEditingController(text: task?.note ?? '');
    TransactionType selectedType = task?.type ?? TransactionType.EXPENSE;
    String selectedCron = task?.cronExpr ?? 'daily';
    int? selectedCategoryId = task?.categoryId.toInt();
    int? selectedAccountId = task?.assetAccountId.toInt();
    List<int> selectedTagIds = task?.tagIds.toList() ?? [];

    int selectedWeekday = 1;
    int selectedMonthDay = 1;
    int selectedHour = 12;
    int selectedMinute = 0;

    final atIndex = selectedCron.indexOf('@');
    if (atIndex != -1) {
      final timeStr = selectedCron.substring(atIndex + 1);
      final timeParts = timeStr.split(':');
      if (timeParts.isNotEmpty) {
        selectedHour = int.tryParse(timeParts[0]) ?? 12;
      }
      if (timeParts.length > 1) {
        selectedMinute = int.tryParse(timeParts[1]) ?? 0;
      }
      selectedCron = selectedCron.substring(0, atIndex);
    }

    if (selectedCron.startsWith('weekly:')) {
      selectedWeekday = int.tryParse(selectedCron.substring(7)) ?? 1;
      selectedCron = 'weekly';
    } else if (selectedCron.startsWith('monthly:')) {
      selectedMonthDay = int.tryParse(selectedCron.substring(8)) ?? 1;
      selectedCron = 'monthly';
    }

    String buildCronExpr() {
      String base;
      switch (selectedCron) {
        case 'weekly':
          base = 'weekly:$selectedWeekday';
        case 'monthly':
          base = 'monthly:$selectedMonthDay';
        default:
          base = selectedCron;
      }
      return '$base@${selectedHour.toString().padLeft(2, '0')}:${selectedMinute.toString().padLeft(2, '0')}';
    }

    showDialog(
      context: context,
      builder: (ctx) {
        return FutureBuilder(
          future: Future.wait([
            repo.assetAccountList(scope: DataScope.DATA_SCOPE_PRIVATE),
            repo.categoryList(),
            repo.tagList(),
          ]),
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
                (snapshot.data![0].data as AssetAccountListRespData?)?.list ??
                    [];
            final categories =
                (snapshot.data![1].data as CategoryListRespData?)?.list ?? [];
            final allTags = (snapshot.data![2].data as TagListRespData?)?.list ?? <Tag>[];

            if (!isEdit) {
              selectedCategoryId ??= categories.firstOrNull?.id.toInt();
              selectedAccountId ??= accounts.firstOrNull?.id.toInt();
            }

            return StatefulBuilder(
              builder: (ctx, setDialogState) {
                // 分类不分收支，全部可选
                if (selectedCategoryId != null &&
                    !categories.any(
                        (c) => c.id.toInt() == selectedCategoryId)) {
                  selectedCategoryId = categories.firstOrNull?.id.toInt();
                }

                final timeLabel =
                    '${selectedHour.toString().padLeft(2, '0')}:${selectedMinute.toString().padLeft(2, '0')}';

                // weekly:N 的 N 是 ISO 星期（1=周一 … 7=周日）；
                // MaterialLocalizations.narrowWeekdays 下标 0 是周日，故取 (N % 7)
                final narrowWeekdays =
                    MaterialLocalizations.of(ctx).narrowWeekdays;

                return AlertDialog(
                  title: Text(isEdit ? al.recurringEdit : al.recurringAdd),
                  content: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TextField(
                          controller: nameCtrl,
                          decoration: InputDecoration(labelText: al.recurringName),
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: amountCtrl,
                          decoration: InputDecoration(
                            labelText: al.recurringAmount,
                            prefixText: '¥ ',
                          ),
                          keyboardType: const TextInputType.numberWithOptions(
                            decimal: true,
                          ),
                        ),
                        const SizedBox(height: 12),
                        DropdownButtonFormField<TransactionType>(
                          initialValue: selectedType,
                          decoration: InputDecoration(labelText: al.recurringType),
                          items: [
                            DropdownMenuItem(
                              value: TransactionType.EXPENSE,
                              child: Text(al.transactionTypeExpense),
                            ),
                            DropdownMenuItem(
                              value: TransactionType.INCOME,
                              child: Text(al.transactionTypeIncome),
                            ),
                          ],
                          onChanged: (v) {
                            setDialogState(() => selectedType = v!);
                          },
                        ),
                        const SizedBox(height: 12),
                        DropdownButtonFormField<int>(
                          initialValue: categories.any(
                                  (c) => c.id.toInt() == selectedCategoryId)
                              ? selectedCategoryId
                              : null,
                          decoration: InputDecoration(labelText: al.recurringCategory),
                          items: categories
                              .map((c) => DropdownMenuItem<int>(
                                    value: c.id.toInt(),
                                    child: Text(c.name),
                                  ))
                              .toList(),
                          onChanged: (v) {
                            setDialogState(() => selectedCategoryId = v);
                          },
                        ),
                        const SizedBox(height: 12),
                        DropdownButtonFormField<int>(
                          initialValue: accounts.any(
                                  (a) => a.id.toInt() == selectedAccountId)
                              ? selectedAccountId
                              : null,
                          decoration: InputDecoration(labelText: al.recurringAccount),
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
                        DropdownButtonFormField<String>(
                          initialValue: selectedCron,
                          decoration: InputDecoration(labelText: al.recurringCron),
                          items: [
                            DropdownMenuItem(
                                value: 'daily',
                                child: Text(al.recurringPeriodDaily)),
                            DropdownMenuItem(
                                value: 'weekly',
                                child: Text(al.recurringPeriodWeekly)),
                            DropdownMenuItem(
                                value: 'monthly',
                                child: Text(al.recurringPeriodMonthly)),
                          ],
                          onChanged: (v) {
                            setDialogState(() => selectedCron = v!);
                          },
                        ),
                        if (selectedCron == 'weekly') ...[
                          const SizedBox(height: 12),
                          DropdownButtonFormField<int>(
                            initialValue: selectedWeekday,
                            decoration: InputDecoration(labelText: al.recurringWeekday),
                            items: List.generate(
                              7,
                              (i) => DropdownMenuItem<int>(
                                value: i + 1,
                                child: Text(narrowWeekdays[(i + 1) % 7]),
                              ),
                            ),
                            onChanged: (v) {
                              setDialogState(() => selectedWeekday = v!);
                            },
                          ),
                        ],
                        if (selectedCron == 'monthly') ...[
                          const SizedBox(height: 12),
                          DropdownButtonFormField<int>(
                            initialValue: selectedMonthDay,
                            decoration: InputDecoration(labelText: al.recurringMonthDay),
                            items: List.generate(
                              31,
                              (i) => DropdownMenuItem<int>(
                                value: i + 1,
                                child: Text('${i + 1}'),
                              ),
                            ),
                            onChanged: (v) {
                              setDialogState(() => selectedMonthDay = v!);
                            },
                          ),
                        ],
                        const SizedBox(height: 12),
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: Text(al.recurringTime),
                          trailing: Text(
                            timeLabel,
                            style: Theme.of(ctx).textTheme.titleMedium,
                          ),
                          onTap: () async {
                            final picked = await showTimePicker(
                              context: ctx,
                              initialTime:
                                  TimeOfDay(hour: selectedHour, minute: selectedMinute),
                            );
                            if (picked != null) {
                              setDialogState(() {
                                selectedHour = picked.hour;
                                selectedMinute = picked.minute;
                              });
                            }
                          },
                        ),
                        const SizedBox(height: 12),
                        TextField(
                          controller: noteCtrl,
                          decoration: InputDecoration(labelText: al.transactionNote),
                        ),
                        const SizedBox(height: 12),
                        Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          children: [
                            ...allTags.where((t) => selectedTagIds.contains(t.id.toInt())).map(
                              (tag) => Chip(
                                label: Text(tag.name),
                                onDeleted: () {
                                  setDialogState(() => selectedTagIds.remove(tag.id.toInt()));
                                },
                              ),
                            ),
                            ...allTags.where((t) => !selectedTagIds.contains(t.id.toInt())).map(
                              (tag) => ActionChip(
                                label: Text(tag.name),
                                onPressed: () {
                                  if (selectedTagIds.length < 5) {
                                    setDialogState(() => selectedTagIds.add(tag.id.toInt()));
                                  }
                                },
                              ),
                            ),
                          ],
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
                        if (nameCtrl.text.trim().isEmpty ||
                            amountCtrl.text.isEmpty ||
                            selectedCategoryId == null ||
                            selectedAccountId == null) {
                          return;
                        }
                        final amount =
                            (double.tryParse(amountCtrl.text) ?? 0) * 100;

                        if (isEdit) {
                          cubit.updateTask(
                            id: task.id.toInt(),
                            name: nameCtrl.text.trim(),
                            amount: amount.round(),
                            type: selectedType,
                            categoryId: selectedCategoryId,
                            assetAccountId: selectedAccountId,
                            note: noteCtrl.text.trim().isEmpty
                                ? null
                                : noteCtrl.text.trim(),
                            cronExpr: buildCronExpr(),
                            tagIds: selectedTagIds,
                          );
                        } else {
                          cubit.createTask(
                            name: nameCtrl.text.trim(),
                            amount: amount.round(),
                            type: selectedType,
                            categoryId: selectedCategoryId!,
                            assetAccountId: selectedAccountId!,
                            note: noteCtrl.text.trim().isEmpty
                                ? null
                                : noteCtrl.text.trim(),
                            cronExpr: buildCronExpr(),
                            tagIds: selectedTagIds,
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

class _TaskTile extends StatelessWidget {
  final RecurringTask task;
  final VoidCallback onEdit;

  const _TaskTile({required this.task, required this.onEdit});

  /// 把 cron 表达式渲染成可读文案。
  ///
  /// `weekly:N` 的 N 是 ISO 星期（1=周一 … 7=周日），而
  /// `MaterialLocalizations.narrowWeekdays` 下标 0 是周日，故取 `N % 7`。
  String _cronLabel(BuildContext context, String cron) {
    final al = AppLocalizations.of(context)!;
    final (cronPart, hour, minute) = _parseCron(cron);
    final timeStr =
        '${hour.toString().padLeft(2, '0')}:${minute.toString().padLeft(2, '0')}';

    if (cronPart.startsWith('weekly:')) {
      final n = int.tryParse(cronPart.substring(7)) ?? 1;
      final narrow = MaterialLocalizations.of(context).narrowWeekdays;
      return al.recurringCronWeekly(narrow[n % 7], timeStr);
    }
    if (cronPart.startsWith('monthly:')) {
      final n = int.tryParse(cronPart.substring(8)) ?? 1;
      return al.recurringCronMonthly(n, timeStr);
    }
    switch (cronPart) {
      case 'weekly':
        // 不带 N 时后端默认周一（calcNextRun 里 weekday := time.Monday）
        final narrow = MaterialLocalizations.of(context).narrowWeekdays;
        return al.recurringCronWeekly(narrow[1], timeStr);
      case 'monthly':
        return al.recurringCronMonthly(1, timeStr);
      default:
        return al.recurringCronDaily(timeStr);
    }
  }

  static (String, int, int) _parseCron(String cron) {
    var hour = 12, minute = 0;
    var cronPart = cron;
    final atIndex = cron.indexOf('@');
    if (atIndex != -1) {
      final timeStr = cron.substring(atIndex + 1);
      final parts = timeStr.split(':');
      if (parts.isNotEmpty) hour = int.tryParse(parts[0]) ?? 12;
      if (parts.length > 1) minute = int.tryParse(parts[1]) ?? 0;
      cronPart = cron.substring(0, atIndex);
    }
    return (cronPart, hour, minute);
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final amount = (task.amount.toInt() / 100);
    final isExpense = task.type == TransactionType.EXPENSE;

    return BlocBuilder<RecurringTaskCubit, RecurringTaskState>(
      builder: (context, state) {
        final isRunning = state.runningTaskIds.contains(task.id.toInt());
        final justCompleted = state.lastCompletedTaskId == task.id.toInt();

        Widget playButton;
        if (isRunning) {
          playButton = const SizedBox(
            width: 24,
            height: 24,
            child: CircularProgressIndicator(strokeWidth: 2),
          );
        } else if (justCompleted && state.lastRunSuccess) {
          playButton = const Icon(Icons.check_circle, color: Colors.green);
        } else if (justCompleted && !state.lastRunSuccess) {
          playButton = const Icon(Icons.error, color: Colors.red);
        } else {
          playButton = const Icon(Icons.play_arrow, color: Colors.blue);
        }

        return ListTile(
          leading: Switch(
            value: task.enabled,
            onChanged: (v) => context
                .read<RecurringTaskCubit>()
                .toggleTask(task.id.toInt(), v),
          ),
          title: Text(task.name),
          subtitle: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${_cronLabel(context, task.cronExpr)} · ${isExpense ? al.transactionTypeExpense : al.transactionTypeIncome}',
              ),
              if (task.tagIds.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 2),
                  child: Text(
                    '${al.transactionTag}: ${task.tagIds.length}',
                    style: TextStyle(fontSize: 12, color: Colors.grey[600]),
                  ),
                ),
            ],
          ),
          trailing: Row(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                '${isExpense ? '-' : '+'}¥${amount.toStringAsFixed(2)}',
                style: TextStyle(
                  fontWeight: FontWeight.bold,
                  color: isExpense ? Colors.red : Colors.green,
                ),
              ),
              IconButton(
                icon: playButton,
                tooltip: al.recurringRunNow,
                onPressed: isRunning
                    ? null
                    : () async {
                        await context
                            .read<RecurringTaskCubit>()
                            .runNow(task.id.toInt());
                        if (context.mounted) {
                          final cubit = context.read<RecurringTaskCubit>();
                          final s = cubit.state;
                          ScaffoldMessenger.of(context).showSnackBar(
                            SnackBar(
                              content: Text(s.lastRunSuccess
                                  ? '${task.name} success'
                                  : '${task.name} failed: ${s.error ?? ""}'),
                              duration: const Duration(seconds: 2),
                            ),
                          );
                          cubit.clearCompletedState();
                        }
                      },
              ),
              IconButton(
                icon: const Icon(Icons.edit, color: Colors.blue),
                tooltip: al.edit,
                onPressed: onEdit,
              ),
              IconButton(
                icon: const Icon(Icons.delete, color: Colors.red),
                tooltip: al.delete,
                onPressed: () => _confirmDelete(context),
              ),
            ],
          ),
        );
      },
    );
  }

  void _confirmDelete(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Text('${al.delete} "${task.name}"?'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<RecurringTaskCubit>().deleteTask(task.id.toInt());
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}