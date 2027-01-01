import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/router/router.dart';

/// 主界面底部导航的模块序号
///
/// 底部固定四个入口：资金 / 物品 / 日程 / 设置。各模块内部的子页面（流水、资产、
/// 库存、随手记等）仍复用这里，只是高亮所属模块，不再各自占一个底部入口。
class MainTab {
  static const int finance = 0;
  static const int items = 1;
  static const int events = 2;
  static const int settings = 3;
}

/// 全应用统一的底部导航
class MainBottomNav extends StatelessWidget {
  final int currentIndex;

  const MainBottomNav({super.key, required this.currentIndex});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return NavigationBar(
      selectedIndex: currentIndex,
      labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
      onDestinationSelected: (index) => _go(context, index),
      destinations: [
        NavigationDestination(
          icon: const Icon(Icons.account_balance_wallet_outlined),
          selectedIcon: const Icon(Icons.account_balance_wallet),
          label: al.bottomNavFinance,
        ),
        NavigationDestination(
          icon: const Icon(Icons.inventory_2_outlined),
          selectedIcon: const Icon(Icons.inventory_2),
          label: al.bottomNavItems,
        ),
        NavigationDestination(
          icon: const Icon(Icons.event_note_outlined),
          selectedIcon: const Icon(Icons.event_note),
          label: al.bottomNavEvents,
        ),
        NavigationDestination(
          icon: const Icon(Icons.settings_outlined),
          selectedIcon: const Icon(Icons.settings),
          label: al.bottomNavSettings,
        ),
      ],
    );
  }

  void _go(BuildContext context, int index) {
    switch (index) {
      case MainTab.finance:
        context.go(HomeRoute().location);
      case MainTab.items:
        context.go(InventoryRoute().location);
      case MainTab.events:
        context.go(NotesRoute().location);
      case MainTab.settings:
        context.go(SettingsRoute().location);
    }
  }
}
