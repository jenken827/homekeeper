import 'dart:convert';
import 'package:flutter/material.dart';

/// 将图标序列化为 JSON 字符串（存储 codePoint + fontFamily）
String serializeCategoryIcon(IconData icon) {
  return jsonEncode({'c': icon.codePoint, 'f': icon.fontFamily});
}

/// 从存储字符串反序列化为 IconData
/// 兼容旧版纯名称格式（如 'restaurant'）和新版 JSON 格式
IconData parseCategoryIcon(String iconStr) {
  if (iconStr.isEmpty) return Icons.label;
  if (iconStr.startsWith('{')) {
    try {
      final m = jsonDecode(iconStr) as Map<String, dynamic>;
      return IconData(m['c'] as int, fontFamily: m['f'] as String);
    } catch (_) {
      return Icons.label;
    }
  }
  return _legacyIconData(iconStr);
}

IconData _legacyIconData(String name) {
  final map = <String, IconData>{
    'restaurant': Icons.restaurant,
    'directions_car': Icons.directions_car,
    'shopping_cart': Icons.shopping_cart,
    'movie': Icons.movie,
    'local_hospital': Icons.local_hospital,
    'school': Icons.school,
    'home': Icons.home,
    'phone': Icons.phone,
    'more_horiz': Icons.more_horiz,
    'account_balance_wallet': Icons.account_balance_wallet,
    'card_giftcard': Icons.card_giftcard,
    'trending_up': Icons.trending_up,
    'work': Icons.work,
    'redeem': Icons.redeem,
  };
  return map[name] ?? Icons.label;
}
