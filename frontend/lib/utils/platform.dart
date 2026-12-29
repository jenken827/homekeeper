import 'package:flutter/foundation.dart';

/// 是否运行在 Web 平台
///
/// Web 端不使用 `dart:io`，平台判定统一走 `defaultTargetPlatform`，
/// 否则 Web 构建会因 `dart:io` 不可用而编译失败。
bool isWeb() => kIsWeb;

/// 是否运行在桌面平台
///
/// 注意：浏览器跑在桌面系统上时 [kIsWeb] 为 true，此处必须返回 false，
/// 桌面专属能力（本地回环 OAuth 回调等）在 Web 上不可用。
bool isDesktop() {
  if (kIsWeb) return false;
  return defaultTargetPlatform == TargetPlatform.windows ||
      defaultTargetPlatform == TargetPlatform.linux ||
      defaultTargetPlatform == TargetPlatform.macOS;
}

/// 是否运行在 HarmonyOS（OpenHarmony Flutter 分支）
///
/// 用 `defaultTargetPlatform.name` 而不是 `TargetPlatform.ohos`：后者只存在于
/// 鸿蒙版 Flutter SDK，用普通 Flutter 编 Android / Web 时会编译不过。
bool isOhos() {
  if (kIsWeb) return false;
  return defaultTargetPlatform.name == 'ohos';
}

/// 是否运行在移动平台
bool isMobile() {
  if (kIsWeb) return false;
  return defaultTargetPlatform == TargetPlatform.android ||
      defaultTargetPlatform == TargetPlatform.iOS ||
      isOhos();
}
