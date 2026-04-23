import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/recurring_task_cubit.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/recurring_task_api.pb.dart';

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

class _RecurringTasksView extends StatelessWidget {
  const _RecurringTasksView();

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
              return _TaskTile(task: task);
            },
          );
        },
      ),
      floatingActionButton: FloatingActionButton(
        onPressed: () => _showAddDialog(context),
        child: const Icon(Icons.add),
      ),
    );
  }

  void _showAddDialog(BuildContext context) {
    final nameCtrl = TextEditingController();
    final amountCtrl = TextEditingController();
    TransactionType selectedType = TransactionType.EXPENSE;
    String selectedCron = 'daily';

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('新建周期性任务'),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                decoration: const InputDecoration(labelText: '任务名称'),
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
                onChanged: (v) => selectedType = v!,
              ),
              DropdownButtonFormField<String>(
                initialValue: selectedCron,
                decoration: const InputDecoration(labelText: '周期'),
                items: const [
                  DropdownMenuItem(value: 'daily', child: Text('每天')),
                  DropdownMenuItem(value: 'weekly', child: Text('每周')),
                  DropdownMenuItem(value: 'monthly', child: Text('每月')),
                ],
                onChanged: (v) => selectedCron = v!,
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
              if (nameCtrl.text.trim().isNotEmpty &&
                  amountCtrl.text.isNotEmpty) {
                final amount = (double.tryParse(amountCtrl.text) ?? 0) * 100;
                context.read<RecurringTaskCubit>().createTask(
                  name: nameCtrl.text.trim(),
                  amount: amount.round(),
                  type: selectedType,
                  cronExpr: selectedCron,
                );
                Navigator.pop(ctx);
              }
            },
            child: const Text('确定'),
          ),
        ],
      ),
    );
  }
}

class _TaskTile extends StatelessWidget {
  final RecurringTask task;

  const _TaskTile({required this.task});

  String _cronLabel(String cron) {
    switch (cron) {
      case 'daily':
        return '每天';
      case 'weekly':
        return '每周';
      case 'monthly':
        return '每月';
      default:
        return cron;
    }
  }

  @override
  Widget build(BuildContext context) {
    final amount = (task.amount.toInt() / 100);
    final isExpense = task.type == TransactionType.EXPENSE;

    return ListTile(
      leading: Switch(
        value: task.enabled,
        onChanged: (v) =>
            context.read<RecurringTaskCubit>().toggleTask(task.id.toInt(), v),
      ),
      title: Text(task.name),
      subtitle: Text(
        '${_cronLabel(task.cronExpr)} · ${isExpense ? '支出' : '收入'}',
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
            icon: const Icon(Icons.play_arrow, color: Colors.blue),
            onPressed: () =>
                context.read<RecurringTaskCubit>().runNow(task.id.toInt()),
          ),
          IconButton(
            icon: const Icon(Icons.delete, color: Colors.red),
            onPressed: () => _confirmDelete(context, task),
          ),
        ],
      ),
    );
  }

  void _confirmDelete(BuildContext context, RecurringTask task) {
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
