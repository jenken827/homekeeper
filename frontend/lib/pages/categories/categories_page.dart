import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/category_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/category_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/utils/utils.dart';

class CategoriesPage extends StatelessWidget {
  const CategoriesPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => CategoryCubit(context.read<ServerRepository>())..load(),
      child: const _CategoriesView(),
    );
  }
}

class _CategoriesView extends StatelessWidget {
  const _CategoriesView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<CategoryCubit, CategoryState>(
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
      child: DefaultTabController(
        length: 2,
        child: Scaffold(
          appBar: AppBar(
            title: Text(al.categoryTitle),
            bottom: TabBar(
              tabs: [
                Tab(text: al.transactionTypeExpense),
                Tab(text: al.transactionTypeIncome),
              ],
            ),
          ),
          body: BlocBuilder<CategoryCubit, CategoryState>(
            builder: (context, state) {
              if (state.isLoading) {
                return const Center(child: CircularProgressIndicator());
              }
  
              final expenseCats = state.categories
                  .where((c) => c.type == TransactionType.EXPENSE)
                  .toList();
              final incomeCats = state.categories
                  .where((c) => c.type == TransactionType.INCOME)
                  .toList();
  
              return TabBarView(
                children: [
                  _CategoryList(categories: expenseCats),
                  _CategoryList(categories: incomeCats),
                ],
              );
            },
          ),
          floatingActionButton: FloatingActionButton(
            onPressed: () => _showAddDialog(context),
            child: const Icon(Icons.add),
          ),
        ),
      ),
    );
  }

  void _showAddDialog(BuildContext context) => _showFormDialog(context);

  void _showFormDialog(BuildContext context, {Category? category}) {
    final al = AppLocalizations.of(context)!;
    final isEdit = category != null;
    final nameCtrl = TextEditingController(text: category?.name ?? '');
    final selectedType = category?.type ?? TransactionType.EXPENSE;
    IconPickerIcon? selectedIcon;

    showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(isEdit ? al.categoryEdit : al.categoryAdd),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                decoration: InputDecoration(labelText: al.categoryName),
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<TransactionType>(
                initialValue: selectedType,
                decoration: InputDecoration(labelText: al.categoryType),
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
                onChanged: isEdit ? null : (v) {},
              ),
              const SizedBox(height: 16),
              ListTile(
                leading: selectedIcon?.data != null
                    ? Icon(selectedIcon!.data)
                    : category != null && category.icon.isNotEmpty
                        ? Icon(parseCategoryIcon(category.icon))
                        : const Icon(Icons.image),
                title: Text(al.selectIcon),
                trailing: const Icon(Icons.chevron_right),
                onTap: () async {
                  final icon = await showIconPicker(
                    ctx,
                    configuration: const SinglePickerConfiguration(
                      iconPackModes: [IconPack.material],
                      showSearchBar: true,
                    ),
                  );
                  if (icon != null) {
                    setState(() => selectedIcon = icon);
                  }
                },
              ),
            ],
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
                  if (isEdit) {
                    context.read<CategoryCubit>().updateCategory(
                      id: category.id.toInt(),
                      name: nameCtrl.text.trim(),
                      icon: iconStr,
                    );
                  } else {
                    context.read<CategoryCubit>().createCategory(
                      name: nameCtrl.text.trim(),
                      type: selectedType,
                      icon: iconStr,
                    );
                  }
                  Navigator.pop(ctx);
                }
              },
              child: Text(al.confirm),
            ),
          ],
        ),
      ),
    );
  }
}

class _CategoryList extends StatelessWidget {
  final List<Category> categories;

  const _CategoryList({required this.categories});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return ListView.builder(
      padding: const EdgeInsets.only(bottom: 80),
      itemCount: categories.length,
      itemBuilder: (context, index) {
        final cat = categories[index];
        return ListTile(
          leading: cat.icon.isNotEmpty
              ? Icon(parseCategoryIcon(cat.icon))
              : const Icon(Icons.label),
          title: Text(cat.name),
          trailing: cat.isSystem
              ? Chip(
                  label: Text(al.categorySystem),
                  labelStyle: TextStyle(fontSize: 10),
                )
              : Row(
                  mainAxisSize: MainAxisSize.min,
                  children: [
                    IconButton(
                      icon: const Icon(Icons.edit, color: Colors.blue),
                      onPressed: () => _showEditDialog(context, cat),
                    ),
                    IconButton(
                      icon: const Icon(Icons.delete, color: Colors.red),
                      onPressed: () => _confirmDelete(context, cat),
                    ),
                  ],
                ),
          onTap: () => _showEditDialog(context, cat),
        );
      },
    );
  }

  void _showEditDialog(BuildContext context, Category category) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<CategoryCubit>();
    final nameCtrl = TextEditingController(text: category.name);
    IconPickerIcon? selectedIcon;

    showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(al.categoryEdit),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                decoration: InputDecoration(labelText: al.categoryName),
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<TransactionType>(
                initialValue: category.type,
                decoration: InputDecoration(labelText: al.categoryType),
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
                onChanged: null,
              ),
              const SizedBox(height: 16),
              ListTile(
                leading: selectedIcon?.data != null
                    ? Icon(selectedIcon!.data)
                    : category.icon.isNotEmpty
                        ? Icon(parseCategoryIcon(category.icon))
                        : const Icon(Icons.image),
                title: Text(al.selectIcon),
                trailing: const Icon(Icons.chevron_right),
                onTap: () async {
                  final icon = await showIconPicker(
                    ctx,
                    configuration: const SinglePickerConfiguration(
                      iconPackModes: [IconPack.material],
                      showSearchBar: true,
                    ),
                  );
                  if (icon != null) {
                    setState(() => selectedIcon = icon);
                  }
                },
              ),
            ],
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
                  cubit.updateCategory(
                    id: category.id.toInt(),
                    name: nameCtrl.text.trim(),
                    icon: iconStr,
                  );
                  Navigator.pop(ctx);
                }
              },
              child: Text(al.confirm),
            ),
          ],
        ),
      ),
    );
  }

  void _confirmDelete(BuildContext context, Category cat) {
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${al.delete} "${cat.name}"?'),
            const SizedBox(height: 8),
            Text(
              al.categoryDeleteHint,
              style: Theme.of(ctx).textTheme.bodySmall,
            ),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<CategoryCubit>().deleteCategory(cat.id.toInt());
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}