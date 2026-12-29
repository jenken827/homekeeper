import 'secure_storage_impl_stub.dart'
    if (dart.library.io) 'secure_storage_impl_io.dart'
    if (dart.library.js_interop) 'secure_storage_impl_web.dart';

/// 应用内安全存储入口。
///
/// 官方的 `flutter_secure_storage` Dart 层不认识鸿蒙平台的
/// `TargetPlatform`，鸿蒙构建需要换用 OHOS 适配包的 Dart 实现；同时 Web
/// 构建不能编译 `dart:io` 分支。平台差异全部收在这组条件导入里。
class AppSecureStorage {
  const AppSecureStorage();

  Future<String?> read({required String key}) => platformSecureRead(key);

  Future<void> write({required String key, required String value}) =>
      platformSecureWrite(key, value);
}
