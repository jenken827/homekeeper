import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';

/// 库存展示的统一口径：到期、状态、分类图标、数量格式。
///
/// 列表页和详情页必须用同一份判断，否则同一个东西在两页显示的颜色/文案会不一样。

/// 数量：整数不显示小数点，其余保留两位（库存是 g/ml 这类小单位，需要小数）
String inventoryQty(num value) {
  if (value == value.roundToDouble()) {
    return value.toInt().toString();
  }
  return value.toStringAsFixed(2);
}

/// 到期文案；hasExpiry=false 表示这东西没有保质期
String expiryLabel(BuildContext context, int days, {required bool hasExpiry}) {
  final al = AppLocalizations.of(context)!;
  if (!hasExpiry) {
    return al.inventoryExpiryNone;
  }
  if (days < 0) {
    return al.inventoryExpired;
  }
  if (days == 0) {
    return al.inventoryExpiresToday;
  }
  return al.inventoryExpiresIn(days);
}

/// 到期颜色：过期红、3 天内橙、14 天内黄，其余灰
Color expiryColor(int days, {required bool hasExpiry}) {
  if (!hasExpiry) {
    return Colors.grey;
  }
  if (days < 0) {
    return Colors.red;
  }
  if (days <= 3) {
    return Colors.deepOrange;
  }
  if (days <= 14) {
    return Colors.amber.shade800;
  }
  return Colors.grey;
}

/// 批次状态 → 中文
String lotStatusLabel(BuildContext context, String status) {
  final al = AppLocalizations.of(context)!;
  switch (status) {
    case 'lent':
      return al.inventoryStatusLent;
    case 'in_use':
      return al.inventoryStatusInUse;
    case 'laundry':
      return al.inventoryStatusLaundry;
    case 'consumed':
      return al.inventoryStatusConsumed;
    case 'expired':
      return al.inventoryStatusExpired;
    case 'discarded':
      return al.inventoryStatusDiscarded;
    case 'donated':
      return al.inventoryStatusDonated;
    case 'lost':
      return al.inventoryStatusLost;
    case 'retired':
      return al.inventoryStatusRetired;
    default:
      return al.inventoryStatusActive;
  }
}

/// 状态颜色（借出/丢弃这类要一眼看出来）
Color lotStatusColor(String status) {
  switch (status) {
    case 'lent':
      return Colors.blue;
    case 'in_use':
    case 'laundry':
      return Colors.teal;
    case 'expired':
    case 'discarded':
    case 'lost':
      return Colors.red;
    case 'donated':
    case 'retired':
      return Colors.grey;
    default:
      return Colors.green;
  }
}

/// 分类路径 → 图标（前缀匹配，没有树也能给出合理的视觉分组）
IconData inventoryIcon(String categoryPath) {
  final path = categoryPath.toLowerCase();
  if (path.startsWith('food')) {
    return Icons.restaurant;
  }
  if (path.startsWith('clothing')) {
    return Icons.checkroom;
  }
  if (path.startsWith('medicine') || path.startsWith('drug')) {
    return Icons.medication;
  }
  if (path.startsWith('tool')) {
    return Icons.handyman;
  }
  if (path.startsWith('household') || path.startsWith('daily')) {
    return Icons.cleaning_services;
  }
  return Icons.inventory_2;
}

/// 流水动作 → 中文（只给详情页的列表用）
String ledgerActionLabel(BuildContext context, String action) {
  final al = AppLocalizations.of(context)!;
  switch (action) {
    case 'purchase':
      return al.inventoryActionPurchase;
    case 'consume':
      return al.inventoryActionConsume;
    case 'adjust':
      return al.inventoryActionAdjust;
    case 'lent':
      return al.inventoryStatusLent;
    case 'discarded':
      return al.inventoryStatusDiscarded;
    case 'donated':
      return al.inventoryStatusDonated;
    case 'expired':
      return al.inventoryStatusExpired;
    case 'lost':
      return al.inventoryStatusLost;
    case 'retired':
      return al.inventoryStatusRetired;
    default:
      return action;
  }
}
