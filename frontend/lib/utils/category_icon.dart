import 'dart:convert';
import 'package:flutter/material.dart';

/// 将图标序列化为 JSON 字符串（存储 codePoint + fontFamily）
String serializeCategoryIcon(IconData icon) {
  return jsonEncode({'c': icon.codePoint, 'f': icon.fontFamily});
}

/// 从存储字符串反序列化为 IconData
/// 格式: {"c": codePoint, "f": fontFamily}
IconData parseCategoryIcon(String iconStr) {
  if (iconStr.isEmpty) return Icons.label;
  if (iconStr.startsWith('{')) {
    try {
      final m = jsonDecode(iconStr) as Map<String, dynamic>;
      // ignore: non_const_argument_for_const_parameter
      return IconData(m['c'] as int, fontFamily: m['f'] as String);
    } catch (_) {
      return Icons.label;
    }
  }
  return Icons.label;
}
