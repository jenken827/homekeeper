import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/asset_account_cubit.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

class AssetAccountsPage extends StatelessWidget {
  const AssetAccountsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) =>
          AssetAccountCubit(context.read<ServerRepository>())..load(),
      child: const _AssetAccountsView(),
    );
  }
}

class _AssetAccountsView extends StatelessWidget {
  const _AssetAccountsView();

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('资产账户')),
      body: BlocBuilder<AssetAccountCubit, AssetAccountState>(
        builder: (context, state) {
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }

          final accounts = state.accounts;
          return ListView.builder(
            itemCount: accounts.length,
            itemBuilder: (context, index) {
              final acc = accounts[index];
              return ListTile(
                leading: acc.icon.isNotEmpty
                    ? Icon(_iconData(acc.icon))
                    : const Icon(Icons.account_balance_wallet),
                title: Text(acc.name),
                subtitle: Text(_typeLabel(acc.type)),
                trailing: acc.isSystem
                    ? const Chip(
                        label: Text('系统'),
                        labelStyle: TextStyle(fontSize: 10),
                      )
                    : IconButton(
                        icon: const Icon(Icons.delete, color: Colors.red),
                        onPressed: () => _confirmDelete(context, acc),
                      ),
              );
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

  void _confirmDelete(BuildContext context, AssetAccount acc) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认删除'),
        content: Text('确定要删除账户 "${acc.name}" 吗？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<AssetAccountCubit>().deleteAccount(acc.id.toInt());
            },
            child: const Text('删除', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }

  void _showAddDialog(BuildContext context) {
    final nameCtrl = TextEditingController();
    AssetAccountType selectedType = AssetAccountType.DIGITAL_WALLET;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('新增账户'),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            TextField(
              controller: nameCtrl,
              decoration: const InputDecoration(labelText: '账户名称'),
            ),
            const SizedBox(height: 16),
            DropdownButtonFormField<AssetAccountType>(
              initialValue: selectedType,
              decoration: const InputDecoration(labelText: '账户类型'),
              items: const [
                DropdownMenuItem(
                  value: AssetAccountType.DIGITAL_WALLET,
                  child: Text('数字钱包'),
                ),
                DropdownMenuItem(
                  value: AssetAccountType.BANK_CARD,
                  child: Text('银行卡'),
                ),
                DropdownMenuItem(
                  value: AssetAccountType.CASH,
                  child: Text('现金'),
                ),
                DropdownMenuItem(
                  value: AssetAccountType.OTHER,
                  child: Text('其他'),
                ),
              ],
              onChanged: (v) => selectedType = v!,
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
                context.read<AssetAccountCubit>().createAccount(
                  name: nameCtrl.text.trim(),
                  type: selectedType,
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

String _typeLabel(AssetAccountType type) {
  switch (type) {
    case AssetAccountType.DIGITAL_WALLET:
      return '数字钱包';
    case AssetAccountType.BANK_CARD:
      return '银行卡';
    case AssetAccountType.CASH:
      return '现金';
    case AssetAccountType.OTHER:
      return '其他';
    default:
      return '未知';
  }
}

IconData _iconData(String name) {
  final map = <String, IconData>{
    'wechat': Icons.chat,
    'alipay': Icons.account_balance_wallet,
    'money': Icons.money,
    'more': Icons.more_horiz,
  };
  return map[name] ?? Icons.account_balance_wallet;
}
