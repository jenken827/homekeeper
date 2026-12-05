import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/transaction_form_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/widgets/attachment_image.dart';
import 'package:homekeeper/proto/native/attachment_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/utils/utils.dart';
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
    final al = AppLocalizations.of(context)!;

    return BlocConsumer<TransactionFormCubit, TransactionFormState>(
      listenWhen: (prev, curr) => curr.isSaved || curr.error != null,
      listener: (context, state) {
        if (state.isSaved) {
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
            title: Text(state.transactionId == null ? al.transactionAdd : al.transactionEdit),
          ),
          body: state.isLoading
              ? const Center(child: CircularProgressIndicator())
              : SingleChildScrollView(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: [
                      if (state.attachments.isNotEmpty) ...[
                        _AttachmentStrip(attachments: state.attachments),
                        const SizedBox(height: 16),
                      ],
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
                      const SizedBox(height: 16),
                      _LocationInput(),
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
                            : Text(al.save, style: TextStyle(fontSize: 16)),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return SegmentedButton<TransactionType>(
          segments: [
            ButtonSegment(value: TransactionType.EXPENSE, label: Text(al.transactionTypeExpense)),
            ButtonSegment(value: TransactionType.INCOME, label: Text(al.transactionTypeIncome)),
            ButtonSegment(value: TransactionType.TRANSFER, label: Text(al.transactionTypeTransfer)),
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
    final al = AppLocalizations.of(context)!;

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
          decoration: InputDecoration(
            labelText: al.transactionAmount,
            prefixText: '¥ ',
            border: const OutlineInputBorder(),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final isTransfer = state.type == TransactionType.TRANSFER;
        return InputDecorator(
          decoration: InputDecoration(
            labelText: isTransfer ? al.transactionFromAccount : al.transactionAccount,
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
                  label: Text(
                    acc.familyId.toInt() != 0
                        ? '${acc.name} · ${al.sharedBadge}'
                        : acc.name,
                  ),
                  selected: isSelected,
                  onSelected: (_) => context
                      .read<TransactionFormCubit>()
                      .selectAccount(acc.id.toInt()),
                );
              }),
              ActionChip(
                avatar: const Icon(Icons.add, size: 18),
                label: Text(al.quickAdd),
                onPressed: () => _showQuickAddAccount(context),
              ),
            ],
          ),
        );
      },
    );
  }

  void _showQuickAddAccount(BuildContext context) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<TransactionFormCubit>();
    final nameCtrl = TextEditingController();
    final balanceCtrl = TextEditingController();
    IconPickerIcon? selectedIcon;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: Text(al.quickAddAccount),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: InputDecoration(labelText: al.accountName),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: balanceCtrl,
                    keyboardType: const TextInputType.numberWithOptions(decimal: true),
                    decoration: InputDecoration(
                      labelText: al.accountBalance,
                      prefixText: '¥ ',
                    ),
                  ),
                  const SizedBox(height: 12),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
                        : const Icon(Icons.image),
                    title: Text(al.selectIcon),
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
                child: Text(al.cancel),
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
                child: Text(al.confirm),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final availableAccounts = state.accounts
            .where((acc) => acc.id.toInt() != state.selectedAccountId)
            .toList();
        return InputDecorator(
          decoration: InputDecoration(
            labelText: al.transactionToAccount,
            border: const OutlineInputBorder(),
          ),
          child: Wrap(
            spacing: 8,
            children: availableAccounts.map((acc) {
              final isSelected = state.selectedTransferAccountId == acc.id.toInt();
              return ChoiceChip(
                avatar: acc.icon.isNotEmpty
                    ? Icon(parseCategoryIcon(acc.icon), size: 18)
                    : null,
                label: Text(
                    acc.familyId.toInt() != 0
                        ? '${acc.name} · ${al.sharedBadge}'
                        : acc.name,
                  ),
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final categories = state.categories;
        return InputDecorator(
          decoration: InputDecoration(
            labelText: al.transactionCategory,
            border: const OutlineInputBorder(),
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
                label: Text(al.quickAdd),
                onPressed: () => _showQuickAddCategory(context),
              ),
            ],
          ),
        );
      },
    );
  }

  void _showQuickAddCategory(BuildContext context) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<TransactionFormCubit>();
    final nameCtrl = TextEditingController();
    IconPickerIcon? selectedIcon;

    await showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setDialogState) {
          return AlertDialog(
            title: Text(al.quickAddCategory),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  TextField(
                    controller: nameCtrl,
                    decoration: InputDecoration(labelText: al.categoryName),
                  ),
                  const SizedBox(height: 12),
                  ListTile(
                    leading: selectedIcon?.data != null
                        ? Icon(selectedIcon!.data)
                        : const Icon(Icons.image),
                    title: Text(al.selectIcon),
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
                child: Text(al.cancel),
              ),
              TextButton(
                onPressed: () {
                  if (nameCtrl.text.trim().isNotEmpty) {
                    final iconStr = selectedIcon?.data != null
                        ? serializeCategoryIcon(selectedIcon!.data)
                        : null;
                    cubit.quickAddCategory(
                      name: nameCtrl.text.trim(),
                      icon: iconStr,
                    );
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

class _TagInput extends StatefulWidget {
  @override
  State<_TagInput> createState() => _TagInputState();
}

class _TagInputState extends State<_TagInput> {
  final _controller = TextEditingController();
  final _focusNode = FocusNode();
  String _searchQuery = '';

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
      setState(() => _searchQuery = '');
      _focusNode.requestFocus();
    }
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        final unselectedTags = state.allTags
            .where((t) => !state.selectedTags.any((st) => st.id == t.id))
            .toList();

        // 搜索匹配的标签
        final searchResults = _searchQuery.isNotEmpty
            ? unselectedTags
                .where((t) =>
                    t.name.toLowerCase().contains(_searchQuery.toLowerCase()))
                .toList()
            : <dynamic>[];

        // 常用标签（未搜索时显示）
        final frequentTags = _searchQuery.isEmpty
            ? (unselectedTags.toList()
              ..sort((a, b) => b.usageCount.compareTo(a.usageCount)))
                .take(10)
                .toList()
            : <dynamic>[];

        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              al.transactionTag,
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
            // 搜索输入框
            TextField(
              controller: _controller,
              focusNode: _focusNode,
              decoration: InputDecoration(
                hintText: al.transactionTag,
                border: const OutlineInputBorder(),
                prefixIcon: const Icon(Icons.search, size: 20),
                suffixIcon: _searchQuery.isNotEmpty
                    ? IconButton(
                        icon: const Icon(Icons.clear, size: 20),
                        onPressed: () {
                          _controller.clear();
                          setState(() => _searchQuery = '');
                        },
                      )
                    : null,
              ),
              onChanged: (v) => setState(() => _searchQuery = v),
              onSubmitted: _submit,
            ),
            // 搜索结果
            if (_searchQuery.isNotEmpty && searchResults.isNotEmpty) ...[
              const SizedBox(height: 8),
              Container(
                constraints: const BoxConstraints(maxHeight: 200),
                decoration: BoxDecoration(
                  border: Border.all(color: Colors.grey[300]!),
                  borderRadius: BorderRadius.circular(8),
                ),
                child: ListView.builder(
                  shrinkWrap: true,
                  itemCount: searchResults.length,
                  itemBuilder: (context, index) {
                    final tag = searchResults[index];
                    return ListTile(
                      dense: true,
                      leading: Icon(Icons.label, size: 18, color: Colors.grey[600]),
                      title: Text(tag.name),
                      trailing: Text(
                        '${tag.usageCount}',
                        style: TextStyle(fontSize: 12, color: Colors.grey),
                      ),
                      onTap: () {
                        context.read<TransactionFormCubit>().addTag(tag);
                        _controller.clear();
                        setState(() => _searchQuery = '');
                        _focusNode.requestFocus();
                      },
                    );
                  },
                ),
              ),
            ],
            // 无搜索结果时提示创建新标签
            if (_searchQuery.isNotEmpty && searchResults.isEmpty) ...[
              const SizedBox(height: 8),
              ListTile(
                dense: true,
                leading: const Icon(Icons.add, size: 18),
                title: Text('${al.quickAdd} "$_searchQuery"'),
                onTap: () {
                  context
                      .read<TransactionFormCubit>()
                      .createAndAddTags(_searchQuery.trim());
                  _controller.clear();
                  setState(() => _searchQuery = '');
                  _focusNode.requestFocus();
                },
              ),
            ],
            // 常用标签（未搜索时显示）
            if (_searchQuery.isEmpty && frequentTags.isNotEmpty) ...[
              const SizedBox(height: 8),
              Text(
                al.transactionTag,
                style: TextStyle(fontSize: 12, color: Colors.grey),
              ),
              const SizedBox(height: 4),
              Wrap(
                spacing: 8,
                children: frequentTags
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
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return TextFormField(
          initialValue: state.note,
          decoration: InputDecoration(
            labelText: al.transactionNote,
            border: const OutlineInputBorder(),
          ),
          onChanged: (v) => context.read<TransactionFormCubit>().setNote(v),
        );
      },
    );
  }
}

class _LocationInput extends StatelessWidget {
  @override
  Widget build(BuildContext context) {
    return BlocBuilder<TransactionFormCubit, TransactionFormState>(
      builder: (context, state) {
        return TextFormField(
          initialValue: state.location,
          decoration: const InputDecoration(
            labelText: '位置',
            prefixIcon: Icon(Icons.place_outlined),
            border: OutlineInputBorder(),
          ),
          onChanged: (v) =>
              context.read<TransactionFormCubit>().setLocation(v),
        );
      },
    );
  }
}

/// 流水上的小票 / 截图（AI 记账时自动挂上来的）
class _AttachmentStrip extends StatelessWidget {
  final List<AttachmentView> attachments;

  const _AttachmentStrip({required this.attachments});

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        SizedBox(
          height: 96,
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemCount: attachments.length,
            separatorBuilder: (_, _) => const SizedBox(width: 8),
            itemBuilder: (context, index) {
              final item = attachments[index];
              return AttachmentImage(
                id: item.id,
                width: 96,
                height: 96,
              );
            },
          ),
        ),
      ],
    );
  }
}
