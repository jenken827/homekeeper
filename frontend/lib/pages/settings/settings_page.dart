import 'package:flutter/material.dart';
import 'package:get_it/get_it.dart';
import 'package:money_tracker/router/router.dart';
import 'package:money_tracker/services/services.dart';
import 'package:go_router/go_router.dart';

class SettingsPage extends StatelessWidget {
  const SettingsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      appBar: AppBar(title: const Text('设置')),
      body: ListView(
        children: [
          ListTile(
            leading: const Icon(Icons.account_balance_wallet),
            title: const Text('资产账户管理'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(AssetAccountsRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.category),
            title: const Text('分类管理'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(CategoriesRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.label),
            title: const Text('标签管理'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(TagsRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.repeat),
            title: const Text('周期性记账'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(RecurringTasksRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.info),
            title: const Text('关于'),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(AboutRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: const Icon(Icons.logout, color: Colors.red),
            title: const Text('退出登录', style: TextStyle(color: Colors.red)),
            onTap: () => _confirmLogout(context),
          ),
        ],
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: 3,
        type: BottomNavigationBarType.fixed,
        onTap: (index) {
          switch (index) {
            case 0:
              context.go(HomeRoute().location);
            case 1:
              context.go(TransactionsRoute().location);
            case 2:
              context.go(StatsRoute().location);
          }
        },
        items: const [
          BottomNavigationBarItem(icon: Icon(Icons.home), label: '首页'),
          BottomNavigationBarItem(icon: Icon(Icons.receipt_long), label: '流水'),
          BottomNavigationBarItem(icon: Icon(Icons.pie_chart), label: '统计'),
          BottomNavigationBarItem(icon: Icon(Icons.settings), label: '设置'),
        ],
      ),
    );
  }

  void _confirmLogout(BuildContext context) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: const Text('确认退出'),
        content: const Text('确定要退出登录吗？'),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: const Text('取消'),
          ),
          TextButton(
            onPressed: () async {
              Navigator.pop(ctx);
              final ls = GetIt.I<LocalStorage>();
              await ls.clearLoginInfo();
              if (context.mounted) {
                context.go(LoginRoute().location);
              }
            },
            child: const Text('退出', style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}
