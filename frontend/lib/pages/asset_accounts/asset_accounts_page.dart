import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/asset_account_cubit.dart';
import 'package:homekeeper/proto/native/asset_account_api.pb.dart';
import 'package:homekeeper/utils/utils.dart';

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
    return BlocListener<AssetAccountCubit, AssetAccountState>(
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
      child: Scaffold(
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
                      ? Icon(parseCategoryIcon(acc.icon))
                      : const Icon(Icons.account_balance_wallet),
                  title: Text(acc.name),
                  subtitle: Text(
                    '¥${(acc.currentBalance.toInt() / 100).toStringAsFixed(2)}'
                    '${acc.familyId.toInt() != 0 ? ' · 家庭共享' : ''}',
                  ),
                  trailing: acc.canManage
                      ? IconButton(
                          icon: const Icon(Icons.delete, color: Colors.red),
                          onPressed: () => _confirmDelete(context, acc),
                        )
                      : null,
                );
              },
            );
          },
        ),
      ),
    );
  }

  void _confirmDelete(BuildContext context, AssetAccountView acc) {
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
}