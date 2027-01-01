import 'dart:convert';

/// 客户端本地数据的作用域：服务器 + 用户。
///
/// 同一用户 ID 可以出现在不同服务器上，同一服务器也会切换账号，
/// 因此定位队列、附件缓存这类本地数据都必须带上这个作用域。
String accountScopeId({String? serverUrl, int? userId}) {
  if (userId == null) return 'signed_out';
  var server = (serverUrl ?? '').trim();
  while (server.endsWith('/')) {
    server = server.substring(0, server.length - 1);
  }
  final raw = '$server\u0000$userId';
  return base64Url.encode(utf8.encode(raw)).replaceAll('=', '');
}
