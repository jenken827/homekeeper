import 'package:flutter/material.dart';

import '../models/models.dart';
import '../utils/utils.dart';
import 'casdoor_webview_login.dart';
import 'desktop_oauth_service.dart';
import 'local_storage.dart';

export 'casdoor_webview_login.dart'
    show CasdoorWebViewLogin, showCasdoorWebViewLogin;
export 'desktop_oauth_service.dart' show DesktopOAuthService;

/// 原生端发起 Casdoor 登录：桌面走系统浏览器，移动端走 WebView
Future<User?> loginWithCasdoor(BuildContext context) async {
  if (isDesktop()) {
    final service = DesktopOAuthService();
    try {
      return await service.login();
    } finally {
      service.dispose();
    }
  }
  return showCasdoorWebViewLogin(context);
}

/// 原生端登录回调由各自实现内部完成，无需在应用启动时处理 URL
Future<User?> handleCasdoorRedirect(LocalStorage localStorage) async => null;

/// 原生端没有待展示的重定向错误
String? takeCasdoorRedirectError() => null;
