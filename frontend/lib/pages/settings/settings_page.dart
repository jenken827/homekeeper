import 'package:flutter/material.dart';
import 'package:money_tracker/router/router.dart';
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
            subtitle: const Text('Money Tracker v1.0.0'),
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
}
