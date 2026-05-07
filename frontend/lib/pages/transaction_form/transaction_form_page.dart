import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/transaction_form_cubit.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/utils/utils.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';

class TransactionFormPage extends StatelessWidget {
  final int? transactionId;
  final TransactionType? initialType;

  const TransactionFormPage({super.key, this.transactionId, this.initialType});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => TransactionFormCubit(
        context.read<ServerRepository>(),
        transactionId: transactionId,
        initialType: initialType,
      )..load(),
      child: const _TransactionFormView(),
    );
  }
}

class _TransactionFormView extends StatelessWidget {
  const _TransactionFormView();

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<TransactionFormCubit, TransactionFormState>(
      listenWhen: (prev, curr) => curr.isSaved || curr.error != null,
      listener: (context, state) {
        if (state.isSaved) {
          // 返回时携带交易类型，让流水页可以同步切换
          context.pop(state.type);
        } else if (state.error != null) {
          ScaffoldMessenger.of(context).showSnackBar(
            SnackBar(content: Text(state.error!), backgroundColor: Colors.red),
          );
        }
      },
      builder: (context, state) {
        return Scaffold(
          appBar: AppBar(
            title: Text(state.transactionId == null ? '记一笔' : '编辑交易'),
          ),
          body: state.isLoading
              ? const Center(child: CircularProgressIndicator())
              : SingleChildScrollView(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      _TypeSelector(),
                      const SizedBox(height: 16),
                      _AmountInput(),
                      const SizedBox(height: 16),
                      _AccountSelector(),
                      const SizedBox(height: 16),
                      if (state.type == TransactionType.TRANSFER) ...[
                        _TransferAccountSelector(),
                        const SizedBox(height: 16),
                      ] else ...[
                        _CategorySelector(),
                        const SizedBox(height: 16),
                      ],
                      _TagInput(),
                      const SizedBox(height: 16),
                      _DatePicker(),
                      const SizedBox(height: 16),
                      _NoteInput(),
                      const SizedBox(height: 32),
                      ElevatedButton(
                        onPressed: state.isSaving
                            ? null
                            : () => context.read<TransactionFormCubit>().save(),
                        style: ElevatedButton.styleFrom(
                          padding: const EdgeInsets.symmetric(vertical: 16),
                        ),
                        child: state.isSaving
                            ? const SizedBox(
                                height: 20,
                                width: 20,
                                child: CircularProgressIndicator(
                                  strokeWidth: 2,
                                ),
                              )
                            : const Text('保存', style: TextStyle(fontSize: 16)),
                      ),
                    ],
                  ),
                ),
        );
      },
    );
  }
}

class _TypeSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return SegmentedButton<TransactionType>(
          segments: const [
            ButtonSegment(value: TransactionType.EXPENSE, label: Text('支出')),
            ButtonSegment(value: TransactionType.INCOME, label: Text('收入')),
            ButtonSegment(value: TransactionType.TRANSFER, label: Text('转账')),
          ],
          selected: {state.type},
          onSelectionChanged: (set) {
            if (set.isNotEmpty) {
              context.read<TransactionFormCubit>().setType(set.first);
            }
          },
        );
      },
    );
  }
}

class _AmountInput extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return TextFormField(
          initialValue: state.amount > 0
              ? (state.amount / 100).toStringAsFixed(2)
              : '',
          keyboardType: const TextInputType.numberWithOptions(decimal: true),
          inputFormatters: [
            FilteringTextInputFormatter.allow(RegExp(r'^\d*\.?\d{0,2}')),
          ],
          decoration: const InputDecoration(
            labelText: '金额',
            prefixText: '¥ ',
            border: OutlineInputBorder(),
          ),
          style: const TextStyle(fontSize: 24, fontWeight: FontWeight.bold),
          onChanged: (v) {
            final val = double.tryParse(v) ?? 0;
            context.read<TransactionFormCubit>().setAmount((val * 100).round());
          },
        );
      },
    );
  }
}

class _AccountSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final isTransfer = state.type == TransactionType.TRANSFER;
        return InputDecorator(
          decoration: InputDecoration(
            labelText: isTransfer ? '转出账户' : '资产账户',
            border: const OutlineInputBorder(),
          ),
          child: Wrap(
            spacing: 8,
            children: [
              ...state.accounts.map((acc) {
                final isSelected = state.selectedAccountId == acc.id.toInt();
                return ChoiceChip(
                  avatar: acc.icon.isNotEmpty
                      ? Icon(parseCategoryIcon(acc.icon), size: 18)
                      : null,
                  label: Text(acc.name),
                  selected: isSelected,
                  onSelected: (_) => context
                      .read<TransactionFormCubit>()
                      .selectAccount(acc.id.toInt()),
                );
              }),
              ActionChip(
                avatar: const Icon(Icons.add, size: 18),
                label: const Text('新增'),
                onPressed: () => _showQuickAddAccount(context),
              ),
            ],
          ),
        );
      },
    );
  }

  void _showQuickAddAccount(BuildContext context) async {
    final cubit = context.read<TransactionFormCubit>();
    final nameCtrl = TextEditingController();
    final balanceCtrl = TextEditingController();
    IconPickerIcon? selectedIcon;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: const Text('快速添加资产账户'),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: const InputDecoration(labelText: '账户名称'),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: balanceCtrl,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: const InputDecoration(
                      labelText: '初始余额',
                      prefixText: '¥ ',
                    ),
                  ),
                  const SizedBox(height: 12),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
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
              TextButton(
                onPressed: () => Navigator.pop(ctx),
                child: const Text('取消'),
              ),
              TextButton(
                onPressed: () {
                  if (nameCtrl.text.trim().isNotEmpty) {
                    final balance = (double.tryParse(balanceCtrl.text) ?? 0) * 100;
                    final iconStr = selectedIcon?.data != null
                        ? serializeCategoryIcon(selectedIcon!.data)
                        : null;
                    cubit.quickAddAccount(
                      name: nameCtrl.text.trim(),
                      currentBalance: balance.round(),
                      icon: iconStr,
                    );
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

class _TransferAccountSelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        // 过滤掉已选择的转出账户
        final availableAccounts = state.accounts
            .where((acc) => acc.id.toInt() != state.selectedAccountId)
            .toList();
        return InputDecorator(
          decoration: const InputDecoration(
            labelText: '转入账户',
            border: OutlineInputBorder(),
          ),
          child: Wrap(
            spacing: 8,
            children: availableAccounts.map((acc) {
              final isSelected = state.selectedTransferAccountId == acc.id.toInt();
              return ChoiceChip(
                avatar: acc.icon.isNotEmpty
                    ? Icon(parseCategoryIcon(acc.icon), size: 18)
                    : null,
                label: Text(acc.name),
                selected: isSelected,
                onSelected: (_) => context
                    .read<TransactionFormCubit>()
                    .selectTransferAccount(acc.id.toInt()),
              );
            }).toList(),
          ),
        );
      },
    );
  }
}

class _CategorySelector extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final categories = state.categories
            .where((c) => c.type == state.type)
            .toList();
        return InputDecorator(
          decoration: const InputDecoration(
            labelText: '分类',
            border: OutlineInputBorder(),
          ),
          child: Wrap(
            spacing: 8,
            runSpacing: 8,
            children: [
              ...categories.map((cat) {
                final isSelected = state.selectedCategoryId == cat.id.toInt();
                return FilterChip(
                  avatar: cat.icon.isNotEmpty
                      ? Icon(parseCategoryIcon(cat.icon), size: 18)
                      : null,
                  label: Text(cat.name),
                  selected: isSelected,
                  onSelected: (_) => context
                      .read<TransactionFormCubit>()
                      .selectCategory(cat.id.toInt()),
                );
              }),
              ActionChip(
                avatar: const Icon(Icons.add, size: 18),
                label: const Text('新增'),
                onPressed: () => _showQuickAddCategory(context, state.type),
              ),
            ],
          ),
        );
      },
    );
  }

  void _showQuickAddCategory(BuildContext context, TransactionType type) async {
    final cubit = context.read<TransactionFormCubit>();
    final nameCtrl = TextEditingController();
    IconPickerIcon? selectedIcon;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: const Text('快速添加分类'),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: const InputDecoration(labelText: '分类名称'),
                  ),
                  const SizedBox(height: 12),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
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
              TextButton(
                onPressed: () => Navigator.pop(ctx),
                child: const Text('取消'),
              ),
              TextButton(
                onPressed: () {
                  if (nameCtrl.text.trim().isNotEmpty) {
                    final iconStr = selectedIcon?.data != null
                        ? serializeCategoryIcon(selectedIcon!.data)
                        : null;
                    cubit.quickAddCategory(
                      name: nameCtrl.text.trim(),
                      type: type,
                      icon: iconStr,
                    );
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

class _TagInput extends StatefulWidget {
  @override
  State<_TagInput> createState() => _TagInputState();
}

class _TagInputState extends State<_TagInput> {
  final _controller = TextEditingController();
  final _focusNode = FocusNode();

  @override
  void dispose() {
    _controller.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  void _submit(String value) {
    if (value.trim().isNotEmpty) {
      context.read<TransactionFormCubit>().createAndAddTags(value.trim());
      _controller.clear();
      // 保持焦点
      _focusNode.requestFocus();
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        // 常用标签：使用次数最多的前 10 个未选中标签
        final frequentTags =
            state.allTags
                .where((t) => !state.selectedTags.any((st) => st.id == t.id))
                .toList()
              ..sort((a, b) => b.usageCount.compareTo(a.usageCount));
        final topTags = frequentTags.take(10).toList();

        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const Text(
              '标签',
              style: TextStyle(fontSize: 12, color: Colors.grey),
            ),
            const SizedBox(height: 4),
            // 已选标签
            Wrap(
              spacing: 8,
              children: state.selectedTags
                  .map(
                    (tag) => Chip(
                      label: Text(tag.name),
                      onDeleted: () =>
                          context.read<TransactionFormCubit>().removeTag(tag),
                    ),
                  )
                  .toList(),
            ),
            const SizedBox(height: 8),
            // 标签输入框
            TextField(
              controller: _controller,
              focusNode: _focusNode,
              decoration: const InputDecoration(
                hintText: '输入标签，空格或逗号分隔，回车添加',
                border: OutlineInputBorder(),
              ),
              onSubmitted: _submit,
            ),
            // 常用标签
            if (topTags.isNotEmpty) ...[
              const SizedBox(height: 8),
              const Text(
                '常用标签',
                style: TextStyle(fontSize: 12, color: Colors.grey),
              ),
              const SizedBox(height: 4),
              Wrap(
                spacing: 8,
                children: topTags
                    .map(
                      (tag) => ActionChip(
                        label: Text(tag.name),
                        onPressed: () =>
                            context.read<TransactionFormCubit>().addTag(tag),
                      ),
                    )
                    .toList(),
              ),
            ],
          ],
        );
      },
    );
  }
}

class _DatePicker extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return ListTile(
          leading: const Icon(Icons.calendar_today),
          title: Text(DateFormat('yyyy-MM-dd').format(state.recordDate)),
          trailing: const Icon(Icons.chevron_right),
          shape: RoundedRectangleBorder(
            side: BorderSide(color: Colors.grey[400]!),
            borderRadius: BorderRadius.circular(4),
          ),
          onTap: () async {
            final picked = await showDatePicker(
              context: context,
              initialDate: state.recordDate,
              firstDate: DateTime(2020),
              lastDate: DateTime.now().add(const Duration(days: 1)),
            );
            if (picked != null && context.mounted) {
              context.read<TransactionFormCubit>().setDate(picked);
            }
          },
        );
      },
    );
  }
}

class _NoteInput extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return TextFormField(
          initialValue: state.note,
          decoration: const InputDecoration(
            labelText: '备注',
            border: OutlineInputBorder(),
          ),
          onChanged: (v) => context.read<TransactionFormCubit>().setNote(v),
        );
      },
    );
  }
}
