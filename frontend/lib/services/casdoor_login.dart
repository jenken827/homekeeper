/// Casdoor 登录的平台分发入口
///
/// - 原生端（桌面 / 移动）：[casdoor_login_io.dart]
///   - 桌面：系统浏览器 + 本地回环端口接收回调
///   - 移动：内置 WebView 完成授权
/// - Web 端：[casdoor_login_web.dart]
///   - 整页重定向到 Casdoor 授权页，回到应用后由 [handleCasdoorRedirect] 换取 token
///
/// 通过条件导出隔离平台实现，保证 Web 构建不会编译 `dart:io` 与 `webview_flutter`。
library;

export 'casdoor_login_io.dart'
    if (dart.library.js_interop) 'casdoor_login_web.dart';
