import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/router/router.dart';

/// 全局 AI 入口：右下角悬浮按钮。
///
/// 各页面不再用悬浮按钮做「新增」，新增统一放到 AppBar 右上角。
class AiFloatingActionButton extends StatelessWidget {
  /// 每个页面传不同的 heroTag，避免底部导航切换时 Hero 冲突。
  final Object heroTag;

  /// 从 AI 页面返回后刷新当前页数据（AI 可能已经改了账/账户/往来）。
  final VoidCallback? onReturn;

  const AiFloatingActionButton({
    super.key,
    required this.heroTag,
    this.onReturn,
  });

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return FloatingActionButton(
      heroTag: heroTag,
      tooltip: al.aiTitle,
      onPressed: () async {
        await context.push(AgentRoute().location);
        if (!context.mounted) return;
        onReturn?.call();
      },
      child: const Icon(Icons.auto_awesome),
    );
  }
}
