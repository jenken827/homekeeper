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
    final ls = GetIt.I<LocalStorage>();

    return Scaffold(
      appBar: AppBar(title: Text(al.settingsTitle)),
      body: ListView(
        children: [
          // 配置信息区域
          _buildConfigSection(context, al, colorScheme, ls),
          const Divider(height: 32),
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

  Widget _buildConfigSection(BuildContext context, AppLocalizations al, ColorScheme colorScheme, LocalStorage ls) {
    final casdoorConfig = ls.casdoorConfig;
    final serverUrl = ls.serverUrl;
    final user = ls.user;

    return Card(
      margin: const EdgeInsets.all(16),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            // 用户信息
            if (user != null) ...[
              Row(
                children: [
                  CircleAvatar(
                    backgroundColor: colorScheme.primaryContainer,
                    child: Icon(Icons.person, color: colorScheme.onPrimaryContainer),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          user.name,
                          style: Theme.of(context).textTheme.titleMedium?.copyWith(
                            fontWeight: FontWeight.bold,
                          ),
                        ),
                        if (user.email != null && user.email!.isNotEmpty)
                          Text(
                            user.email!,
                            style: Theme.of(context).textTheme.bodySmall?.copyWith(
                              color: colorScheme.onSurfaceVariant,
                            ),
                          ),
                      ],
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 16),
              const Divider(),
              const SizedBox(height: 8),
            ],
            // API Server 配置
            _buildConfigItem(
              context,
              icon: Icons.dns,
              label: 'API Server',
              value: serverUrl ?? 'Not configured',
              colorScheme: colorScheme,
            ),
            const SizedBox(height: 12),
            // Casdoor 配置
            if (casdoorConfig != null) ...[
              _buildConfigItem(
                context,
                icon: Icons.security,
                label: 'Casdoor Server',
                value: casdoorConfig.serverUrl,
                colorScheme: colorScheme,
              ),
              const SizedBox(height: 8),
              _buildConfigItem(
                context,
                icon: Icons.business,
                label: 'Organization',
                value: casdoorConfig.organizationName,
                colorScheme: colorScheme,
              ),
              const SizedBox(height: 8),
              _buildConfigItem(
                context,
                icon: Icons.apps,
                label: 'Application',
                value: casdoorConfig.appName,
                colorScheme: colorScheme,
              ),
            ] else ...[
              _buildConfigItem(
                context,
                icon: Icons.security,
                label: 'Casdoor',
                value: 'Not configured',
                colorScheme: colorScheme,
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildConfigItem(
    BuildContext context, {
    required IconData icon,
    required String label,
    required String value,
    required ColorScheme colorScheme,
  }) {
    return Row(
      children: [
        Icon(icon, size: 16, color: colorScheme.onSurfaceVariant),
        const SizedBox(width: 8),
        Text(
          '$label: ',
          style: Theme.of(context).textTheme.bodySmall?.copyWith(
            color: colorScheme.onSurfaceVariant,
          ),
        ),
        Expanded(
          child: Text(
            value,
            style: Theme.of(context).textTheme.bodySmall?.copyWith(
              fontWeight: FontWeight.w500,
            ),
            overflow: TextOverflow.ellipsis,
          ),
        ),
      ],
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
