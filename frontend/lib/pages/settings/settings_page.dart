import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/blocs/agent_chat_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/services/services.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/services/attachment_store.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/attachment_image.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';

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
        padding: const EdgeInsets.only(bottom: 96),
        children: [
          // 配置信息区域
          _buildConfigSection(context, al, colorScheme, ls),
          const Divider(height: 32),
          ListTile(
            leading: Icon(Icons.auto_awesome, color: colorScheme.primary),
            title: Text(al.aiTitle),
            subtitle: Text(al.aiEmptyHint),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(AgentRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.palette, color: colorScheme.primary),
            title: Text(al.settingsTheme),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(ThemeRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.language, color: colorScheme.primary),
            title: Text(al.settingsLanguage),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(LanguageRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.category, color: colorScheme.primary),
            title: Text(al.settingsCategory),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(CategoriesRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.label, color: colorScheme.primary),
            title: Text(al.settingsTag),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(TagsRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.repeat, color: colorScheme.primary),
            title: Text(al.settingsRecurring),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(RecurringTasksRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.groups, color: colorScheme.primary),
            title: Text(al.groupTitle),
            subtitle: Text(al.groupCreateHint),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(GroupRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.cloud_outlined, color: colorScheme.primary),
            title: Text(al.settingsPfm),
            subtitle: Text(al.settingsPfmHint),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push('/settings/pfm'),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.lock_reset, color: colorScheme.primary),
            title: Text(al.settingsChangePassword),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(ChangePasswordRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.info, color: colorScheme.primary),
            title: Text(al.settingsAbout),
            trailing: Icon(
              Icons.chevron_right,
              color: colorScheme.onSurfaceVariant,
            ),
            onTap: () => context.push(AboutRoute().location),
          ),
          const Divider(),
          ListTile(
            leading: Icon(Icons.logout, color: colorScheme.error),
            title: Text(
              al.settingsLogout,
              style: TextStyle(color: colorScheme.error),
            ),
            onTap: () => _confirmLogout(context, al),
          ),
        ],
      ),
      bottomNavigationBar: const MainBottomNav(currentIndex: MainTab.settings),
      floatingActionButton: const AiFloatingActionButton(
        heroTag: 'ai-fab-settings',
      ),
    );
  }

  Widget _buildConfigSection(
    BuildContext context,
    AppLocalizations al,
    ColorScheme colorScheme,
    LocalStorage ls,
  ) {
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
                    child: Icon(
                      Icons.person,
                      color: colorScheme.onPrimaryContainer,
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          user.displayName,
                          style: Theme.of(context).textTheme.titleMedium
                              ?.copyWith(fontWeight: FontWeight.bold),
                        ),
                        Text(
                          user.username,
                          style: Theme.of(context).textTheme.bodySmall
                              ?.copyWith(color: colorScheme.onSurfaceVariant),
                        ),
                        if (user.email != null && user.email!.isNotEmpty)
                          Text(
                            user.email!,
                            style: Theme.of(context).textTheme.bodySmall
                                ?.copyWith(color: colorScheme.onSurfaceVariant),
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
          style: Theme.of(context).textTheme.bodySmall
              ?.copyWith(color: colorScheme.onSurfaceVariant),
        ),
        Expanded(
          child: Text(
            value,
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(fontWeight: FontWeight.w500),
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
              // 对话状态挂在应用级（见 App），换账号前必须清掉，否则会串号
              context.read<AgentChatCubit>().reset();
              unawaited(GetIt.I<LocationTracker>().stop(clearPending: true));
              // 图片缓存里有上一个账号的东西，换账号前必须清掉
              AttachmentCache.instance.clear();
              await AttachmentStore.instance.clear();
              await ls.clearLoginInfo();
              if (context.mounted) {
                context.go(LoginRoute().location);
              }
            },
            child: Text(
              al.settingsLogoutSuccess,
              style: TextStyle(color: Colors.red),
            ),
          ),
        ],
      ),
    );
  }
}
