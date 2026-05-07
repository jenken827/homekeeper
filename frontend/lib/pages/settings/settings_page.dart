import 'package:flutter/material.dart';
import 'package:get_it/get_it.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/router/router.dart';
import 'package:money_tracker/services/services.dart';
import 'package:go_router/go_router.dart';

class SettingsPage extends StatelessWidget {
  const SettingsPage({super.key});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final colorScheme = Theme.of(context).colorScheme;

    return Scaffold(
      appBar: AppBar(title: Text(al.settingsTitle)),
      body: ListView(
        children: [
          ListTile(
            leading: Icon(Icons.palette, color: colorScheme.primary),
            title: Text(al.settingsTheme),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(ThemeRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.language, color: colorScheme.primary),
            title: Text(al.settingsLanguage),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(LanguageRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.category, color: colorScheme.primary),
            title: Text(al.settingsCategory),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(CategoriesRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.label, color: colorScheme.primary),
            title: Text(al.settingsTag),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(TagsRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.repeat, color: colorScheme.primary),
            title: Text(al.settingsRecurring),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(RecurringTasksRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.info, color: colorScheme.primary),
            title: Text(al.settingsAbout),
            trailing: Icon(Icons.chevron_right, color: colorScheme.onSurfaceVariant),
            onTap: () => context.push(AboutRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.logout, color: colorScheme.error),
            title: Text(al.settingsLogout, style: TextStyle(color: colorScheme.error)),
            onTap: () => _confirmLogout(context, al),
          ),
        ],
      ),
      bottomNavigationBar: BottomNavigationBar(
        currentIndex: 4,
        type: BottomNavigationBarType.fixed,
        onTap: (index) {
          switch (index) {
            case 0:
              context.go(TransactionsRoute().location);
            case 1:
              context.go(StatsRoute().location);
            case 2:
              context.go(AssetsRoute().location);
            case 3:
              context.go(BorrowLendRoute().location);
          }
        },
        items: [
          BottomNavigationBarItem(icon: Icon(Icons.receipt_long), label: al.bottomNavTransactions),
          BottomNavigationBarItem(icon: Icon(Icons.pie_chart), label: al.bottomNavStats),
          BottomNavigationBarItem(icon: Icon(Icons.account_balance_wallet), label: al.bottomNavAssets),
          BottomNavigationBarItem(icon: Icon(Icons.compare_arrows), label: al.bottomNavBorrowLend),
          BottomNavigationBarItem(icon: Icon(Icons.settings), label: al.bottomNavSettings),
        ],
      ),
    );
  }

  void _confirmLogout(BuildContext context, AppLocalizations al) {
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.settingsLogoutConfirm),
        content: Text(al.settingsLogoutMessage),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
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
            child: Text(al.settingsLogoutSuccess, style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}
