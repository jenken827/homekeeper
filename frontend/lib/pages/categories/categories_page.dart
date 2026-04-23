import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_iconpicker/flutter_iconpicker.dart';
import 'package:flutter_iconpicker/Models/configuration.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/category_cubit.dart';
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
    return DefaultTabController(
      length: 2,
      child: Scaffold(
        appBar: AppBar(
          title: const Text('分类管理'),
          bottom: const TabBar(
            tabs: [
              Tab(text: '支出'),
              Tab(text: '收入'),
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
    );
  }

  void _showAddDialog(BuildContext context) => _showFormDialog(context);

  void _showFormDialog(BuildContext context, {Category? category}) {
    final isEdit = category != null;
    final nameCtrl = TextEditingController(text: category?.name ?? '');
    final selectedType = category?.type ?? TransactionType.EXPENSE;
    IconPickerIcon? selectedIcon;

    showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(isEdit ? '编辑分类' : '新增分类'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                decoration: const InputDecoration(labelText: '分类名称'),
              ),
              const SizedBox(height: 16),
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
                onChanged: isEdit ? null : (v) {},
              ),
              const SizedBox(height: 16),
              ListTile(
                leading: selectedIcon?.data != null
                    ? Icon(selectedIcon!.data)
                    : category != null && category.icon.isNotEmpty
                        ? Icon(parseCategoryIcon(category.icon))
                        : const Icon(Icons.image),
                title: const Text('选择图标'),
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
              child: const Text('取消'),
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
              child: const Text('确定'),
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
    return ListView.builder(
      itemCount: categories.length,
      itemBuilder: (context, index) {
        final cat = categories[index];
        return ListTile(
          leading: cat.icon.isNotEmpty
              ? Icon(parseCategoryIcon(cat.icon))
              : const Icon(Icons.label),
          title: Text(cat.name),
          trailing: cat.isSystem
              ? const Chip(
                  label: Text('系统'),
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
    // 通过 _CategoriesView 的 context 查找 cubit
    final cubit = context.read<CategoryCubit>();
    final nameCtrl = TextEditingController(text: category.name);
    IconPickerIcon? selectedIcon;

    showDialog(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: const Text('编辑分类'),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                decoration: const InputDecoration(labelText: '分类名称'),
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<TransactionType>(
                initialValue: category.type,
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
                onChanged: null,
              ),
              const SizedBox(height: 16),
              ListTile(
                leading: selectedIcon?.data != null
                    ? Icon(selectedIcon!.data)
                    : category.icon.isNotEmpty
                        ? Icon(parseCategoryIcon(category.icon))
                        : const Icon(Icons.image),
                title: const Text('选择图标'),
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
              child: const Text('取消'),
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
              child: const Text('确定'),
            ),
          ],
        ),
      ),
    );
  }

  void _confirmDelete(BuildContext context, Category cat) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认删除'),
        content: Text('确定要删除分类 "${cat.name}" 吗？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<CategoryCubit>().deleteCategory(cat.id.toInt());
            },
            child: const Text('删除', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}


