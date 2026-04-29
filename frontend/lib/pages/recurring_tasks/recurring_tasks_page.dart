import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/recurring_task_cubit.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/category_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/recurring_task_api.pb.dart';
import 'package:money_tracker/proto/native/tag_api.pb.dart';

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
    return Scaffold(
      appBar: AppBar(title: const Text('周期性记账')),
      body: BlocBuilder<RecurringTaskCubit, RecurringTaskState>(
        builder: (context, state) {
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          final tasks = state.tasks;
          if (tasks.isEmpty) {
            return const Center(child: Text('暂无周期性任务'));
          }

          return ListView.builder(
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
      floatingActionButton: FloatingActionButton(
        onPressed: () => showTaskDialog(),
        child: const Icon(Icons.add),
      ),
    );
  }

  void showTaskDialog({RecurringTask? task}) {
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

    // Parse weekly/monthly sub-options and time from cron expression
    int selectedWeekday = 1; // 1=Monday ... 7=Sunday
    int selectedMonthDay = 1; // 1-31
    int selectedHour = 12;
    int selectedMinute = 0;

    // Parse @HH:MM time suffix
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

    // Parse weekly/monthly sub-options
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
      return '${base}@${selectedHour.toString().padLeft(2, '0')}:${selectedMinute.toString().padLeft(2, '0')}';
    }

    const weekdayLabels = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];

    showDialog(
      context: context,
      builder: (ctx) {
        return FutureBuilder(
          future: Future.wait([
            repo.assetAccountList(),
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

            // Default selections if creating
            if (!isEdit) {
              selectedCategoryId ??= categories
                  .where((c) => c.type == selectedType)
                  .firstOrNull
                  ?.id
                  .toInt();
              selectedAccountId ??= accounts.firstOrNull?.id.toInt();
            }

            return StatefulBuilder(
              builder: (ctx, setDialogState) {
                final filteredCategories =
                    categories.where((c) => c.type == selectedType).toList();

                // Ensure selectedCategoryId is valid for current type
                if (selectedCategoryId != null &&
                    !filteredCategories.any(
                        (c) => c.id.toInt() == selectedCategoryId)) {
                  selectedCategoryId =
                      filteredCategories.firstOrNull?.id.toInt();
                }

                final timeLabel =
                    '${selectedHour.toString().padLeft(2, '0')}:${selectedMinute.toString().padLeft(2, '0')}';

                return AlertDialog(
                  title: Text(isEdit ? '编辑周期性任务' : '新建周期性任务'),
                  content: SingleChildScrollView(
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        TextField(
                          controller: nameCtrl,
                          decoration:
                              const InputDecoration(labelText: '任务名称'),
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
                        DropdownButtonFormField<TransactionType>(
                          initialValue: selectedType,
                          decoration: const InputDecoration(labelText: '类型'),
                          items: const [
                            DropdownMenuItem(
                              value: TransactionType.EXPENSE,
                              child: Text('支出'),
                            ),
                            DropdownMenuItem(
                              value: TransactionType.INCOME,
                              child: Text('收入'),
                            ),
                          ],
                          onChanged: (v) {
                            setDialogState(() {
                              selectedType = v!;
                              final newFiltered = categories
                                  .where((c) => c.type == selectedType)
                                  .toList();
                              selectedCategoryId =
                                  newFiltered.firstOrNull?.id.toInt();
                            });
                          },
                        ),
                        DropdownButtonFormField<int>(
                          initialValue: filteredCategories.any(
                                  (c) => c.id.toInt() == selectedCategoryId)
                              ? selectedCategoryId
                              : null,
                          decoration: const InputDecoration(labelText: '分类'),
                          items: filteredCategories
                              .map((c) => DropdownMenuItem<int>(
                                    value: c.id.toInt(),
                                    child: Text(c.name),
                                  ))
                              .toList(),
                          onChanged: (v) {
                            setDialogState(() => selectedCategoryId = v);
                          },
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
                        DropdownButtonFormField<String>(
                          initialValue: selectedCron,
                          decoration: const InputDecoration(labelText: '周期'),
                          items: const [
                            DropdownMenuItem(
                                value: 'daily', child: Text('每天')),
                            DropdownMenuItem(
                                value: 'weekly', child: Text('每周')),
                            DropdownMenuItem(
                                value: 'monthly', child: Text('每月')),
                          ],
                          onChanged: (v) {
                            setDialogState(() => selectedCron = v!);
                          },
                        ),
                        if (selectedCron == 'weekly')
                          DropdownButtonFormField<int>(
                            initialValue: selectedWeekday,
                            decoration:
                                const InputDecoration(labelText: '星期'),
                            items: List.generate(
                              7,
                              (i) => DropdownMenuItem<int>(
                                value: i + 1,
                                child: Text(weekdayLabels[i]),
                              ),
                            ),
                            onChanged: (v) {
                              setDialogState(() => selectedWeekday = v!);
                            },
                          ),
                        if (selectedCron == 'monthly')
                          DropdownButtonFormField<int>(
                            initialValue: selectedMonthDay,
                            decoration:
                                const InputDecoration(labelText: '日期'),
                            items: List.generate(
                              31,
                              (i) => DropdownMenuItem<int>(
                                value: i + 1,
                                child: Text('${i + 1}号'),
                              ),
                            ),
                            onChanged: (v) {
                              setDialogState(() => selectedMonthDay = v!);
                            },
                          ),
                        // 时间选择器
                        ListTile(
                          contentPadding: EdgeInsets.zero,
                          title: const Text('执行时间'),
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
                        TextField(
                          controller: noteCtrl,
                          decoration: const InputDecoration(labelText: '备注'),
                        ),
                        const SizedBox(height: 12),
                        // 标签选择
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
                      child: const Text('取消'),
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
                            id: task!.id.toInt(),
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

class _TaskTile extends StatelessWidget {
  final RecurringTask task;
  final VoidCallback onEdit;

  const _TaskTile({required this.task, required this.onEdit});

  static const _weekdayLabels = ['周一', '周二', '周三', '周四', '周五', '周六', '周日'];

  /// 解析 cron 表达式，返回 (cronPart, hour, minute)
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

  String _cronLabel(String cron) {
    final (cronPart, hour, minute) = _parseCron(cron);
    final timeStr =
        '${hour.toString().padLeft(2, '0')}:${minute.toString().padLeft(2, '0')}';

    String periodLabel;
    switch (cronPart) {
      case 'daily':
        periodLabel = '每天';
      case 'weekly':
        periodLabel = '每周';
      case 'monthly':
        periodLabel = '每月';
      default:
        if (cronPart.startsWith('weekly:')) {
          final n = int.tryParse(cronPart.substring(7)) ?? 1;
          periodLabel = '每周${_weekdayLabels[(n - 1).clamp(0, 6)]}';
        } else if (cronPart.startsWith('monthly:')) {
          final n = int.tryParse(cronPart.substring(8)) ?? 1;
          periodLabel = '每月${n}号';
        } else {
          periodLabel = cronPart;
        }
    }
    return '$periodLabel $timeStr';
  }

  @override
  Widget build(BuildContext context) {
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
                '${_cronLabel(task.cronExpr)} · ${isExpense ? '支出' : '收入'}',
              ),
              if (task.tagIds.isNotEmpty)
                Padding(
                  padding: const EdgeInsets.only(top: 2),
                  child: Text(
                    '标签: ${task.tagIds.length}个',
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
                tooltip: '立即执行一次',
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
                                  ? '任务 "${task.name}" 执行成功'
                                  : '任务执行失败: ${s.error ?? "未知错误"}'),
                              duration: const Duration(seconds: 2),
                            ),
                          );
                          cubit.clearCompletedState();
                        }
                      },
              ),
              IconButton(
                icon: const Icon(Icons.edit, color: Colors.blue),
                tooltip: '编辑',
                onPressed: onEdit,
              ),
              IconButton(
                icon: const Icon(Icons.delete, color: Colors.red),
                tooltip: '删除',
                onPressed: () => _confirmDelete(context),
              ),
            ],
          ),
        );
      },
    );
  }

  void _confirmDelete(BuildContext context) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认删除'),
        content: Text('确定要删除任务 "${task.name}" 吗？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<RecurringTaskCubit>().deleteTask(task.id.toInt());
            },
            child: const Text('删除', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}
