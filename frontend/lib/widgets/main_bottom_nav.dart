import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/router/router.dart';

/// 主界面底部导航的标签序号
///
/// 新增/调整底部入口只改这里和 [MainBottomNav]，各页面只传自己的序号——
/// 以前每个页面各自复制一份 `_BottomNav`，加一个 tab 要改五六处，漏一处就不一致。
class MainTab {
  static const int transactions = 0;
  static const int inventory = 1;
  static const int stats = 2;
  static const int assets = 3;
  static const int deal = 4;
  static const int settings = 5;
}

/// 全应用统一的底部导航
class MainBottomNav extends StatelessWidget {
  final int currentIndex;

  const MainBottomNav({super.key, required this.currentIndex});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return BottomNavigationBar(
      currentIndex: currentIndex,
      type: BottomNavigationBarType.fixed,
      selectedFontSize: 11,
      unselectedFontSize: 11,
      onTap: (index) => _go(context, index),
      items: [
        BottomNavigationBarItem(
          icon: const Icon(Icons.receipt_long),
          label: al.bottomNavTransactions,
        ),
        BottomNavigationBarItem(
          icon: const Icon(Icons.inventory_2_outlined),
          label: al.bottomNavInventory,
        ),
        BottomNavigationBarItem(
          icon: const Icon(Icons.pie_chart),
          label: al.bottomNavStats,
        ),
        BottomNavigationBarItem(
          icon: const Icon(Icons.account_balance_wallet),
          label: al.bottomNavAssets,
        ),
        BottomNavigationBarItem(
          icon: const Icon(Icons.compare_arrows),
          label: al.bottomNavDeal,
        ),
        BottomNavigationBarItem(
          icon: const Icon(Icons.settings),
          label: al.bottomNavSettings,
        ),
      ],
    );
  }

  void _go(BuildContext context, int index) {
    switch (index) {
      case MainTab.transactions:
        context.go(TransactionsRoute().location);
      case MainTab.inventory:
        context.go(InventoryRoute().location);
      case MainTab.stats:
        context.go(StatsRoute().location);
      case MainTab.assets:
        context.go(AssetsRoute().location);
      case MainTab.deal:
        context.go(DealRoute().location);
      case MainTab.settings:
        context.go(SettingsRoute().location);
    }
  }
}
