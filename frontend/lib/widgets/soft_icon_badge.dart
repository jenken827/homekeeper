import 'package:flutter/material.dart';

/// 列表、卡片与信息项的图标徽标。
///
/// 只使用主题色的极浅底色（深色模式稍深一点），避免实色主色背景过于抢眼；
/// 图标用同色系，保持各页面观感一致。默认圆形，传 [borderRadius] 可改成圆角方形。
class SoftIconBadge extends StatelessWidget {
  const SoftIconBadge({
    super.key,
    required this.icon,
    this.color,
    this.size = 40,
    this.iconSize = 20,
    this.borderRadius,
  });

  final IconData icon;
  final Color? color;
  final double size;
  final double iconSize;
  final BorderRadius? borderRadius;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final tint = color ?? theme.colorScheme.primary;
    final alpha = theme.brightness == Brightness.dark ? 0.16 : 0.10;
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: tint.withValues(alpha: alpha),
        shape: borderRadius == null ? BoxShape.circle : BoxShape.rectangle,
        borderRadius: borderRadius,
      ),
      alignment: Alignment.center,
      child: Icon(icon, size: iconSize, color: tint),
    );
  }
}
