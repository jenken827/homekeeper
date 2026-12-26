import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/router/router.dart';

/// 三大模块页右上角的设置入口。
///
/// 设置不再占底部 Tab，而是作为全局能力放在每个模块首页的 AppBar 上。
class ModuleSettingsButton extends StatelessWidget {
  const ModuleSettingsButton({super.key});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return IconButton(
      icon: const Icon(Icons.settings_outlined),
      tooltip: al.settingsTitle,
      onPressed: () => context.push(SettingsRoute().location),
    );
  }
}
