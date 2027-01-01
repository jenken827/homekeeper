import 'dart:convert';
import 'dart:math';

import 'package:flex_color_scheme/flex_color_scheme.dart';
import 'package:flutter/material.dart';
import 'package:hive_ce_flutter/adapters.dart';

import '../models/models.dart';
import '../utils/app_config.dart';
import 'account_scope.dart';
import 'hive_box_recovery.dart';
import 'secure_storage.dart';

class LocalStorage {
  LocalStorage._();

  static Future<LocalStorage> instance() async {
    final inst = LocalStorage._();
    await inst._init();
    return inst;
  }

  // 存储加密数据
  static const String _boxname = 'box_dosagjeowjsldifwoe.db';
  // 存储设置数据
  static const String _settingsBoxname = 'settings_JDiosjfawefsdlfaf.db';
  // 位置队列（定位点需要弱网缓存，和日记不同）；仍用同一把本地加密密钥
  static const String _locationBoxname = 'location_JDfwef8sdf9sdf.db';

  // 存储本地加密密钥的键
  static const String _localEncryptionKeyKey = "localencryptkey";
  // 主题语言配置键
  static const String _themeLanguageKey = 'themelanguage';
  // 登录会话键
  static const String _sessionKey = 'session';
  // 后端服务器地址键
  static const String _serverUrlKey = 'server_url';
  // 已同意的隐私政策版本键
  static const String _privacyPolicyVersionKey = 'privacy_policy_version';
  // 当前隐私政策版本；政策变更时递增以重新征求同意
  static const int privacyPolicyVersion = 1;

  // 旧 Casdoor 体系遗留的键，启动时清理一次
  static const String _legacyCasdoorConfigKey = 'casdoorconfig';
  static const String _legacyUserKey = 'user';
  static const String _legacyTokenKey = 'token';
  static const String _legacyPendingLoginKey = 'pending_login';

  late final Box _box;
  late final Box _settingsBox;
  late final Box _locationBox;

  String _currentThemeName = '';

  String get currentThemeName => _currentThemeName;

  Box get settingsBox => _settingsBox;

  /// 位置点本地队列与设备标识；存放未上传的位置点
  Box get locationBox => _locationBox;

  /// 实际生效的后端地址：应用内配置优先，其次编译期注入的默认值
  String? get effectiveServerUrl {
    final url = serverUrl;
    if (url != null && url.isNotEmpty) {
      return url;
    }
    return defaultApiBaseUrl.isEmpty ? null : defaultApiBaseUrl;
  }

  /// 是否有可用的后端地址
  bool get isConfigured => effectiveServerUrl != null;

  /// 用户是否已同意当前版本的隐私政策。
  bool get hasAcceptedPrivacyPolicy {
    final value = _settingsBox.get(_privacyPolicyVersionKey);
    return value is int && value >= privacyPolicyVersion;
  }

  /// 记录用户已同意当前版本的隐私政策。
  Future<void> acceptPrivacyPolicy() async {
    await _settingsBox.put(_privacyPolicyVersionKey, privacyPolicyVersion);
  }

  /// 检查用户是否已登录（token 过期视为未登录）
  bool get isLoggedIn {
    final s = session;
    return s != null && !s.isExpired;
  }

  Future<void> _init() async {
    const secureStorage = AppSecureStorage();
    final localEncryptionKey = await secureStorage.read(
      key: _localEncryptionKeyKey,
    );

    if (localEncryptionKey == null) {
      final key = Hive.generateSecureKey();
      await secureStorage.write(
        key: _localEncryptionKeyKey,
        value: base64UrlEncode(key),
      );
    }
    final key = await secureStorage.read(key: _localEncryptionKeyKey);

    final encryptionKeyUint8List = base64Url.decode(key!);

    _box = await _openLocalBox(
      _boxname,
      cipher: HiveAesCipher(encryptionKeyUint8List),
    );
    _settingsBox = await _openLocalBox(_settingsBoxname);
    _locationBox = await _openLocalBox(
      _locationBoxname,
      cipher: HiveAesCipher(encryptionKeyUint8List),
    );

    await _clearLegacyAuthData();
  }

  Future<Box> _openLocalBox(String name, {HiveAesCipher? cipher}) async {
    try {
      return await Hive.openBox(name, encryptionCipher: cipher);
    } catch (error, stackTrace) {
      final backup = await backupHiveBox(name);
      debugPrint(
        'Hive box "$name" could not be opened; moving it to $backup '
        'and starting fresh. $error\n$stackTrace',
      );
      try {
        await Hive.deleteBoxFromDisk(name);
      } catch (_) {
        // 旧箱已经移到备份；没有可删的文件也没关系。
      }
      return Hive.openBox(name, encryptionCipher: cipher);
    }
  }

  /// 清理 Casdoor 时代的本地登录数据
  ///
  /// 相关 Hive 适配器已移除，这里只按键删除（删除不需要反序列化，不会触发类型未注册错误）。
  Future<void> _clearLegacyAuthData() async {
    for (final key in [
      _legacyCasdoorConfigKey,
      _legacyUserKey,
      _legacyTokenKey,
    ]) {
      if (_box.containsKey(key)) {
        await _box.delete(key);
      }
    }
    if (_settingsBox.containsKey(_legacyPendingLoginKey)) {
      await _settingsBox.delete(_legacyPendingLoginKey);
    }
  }

  ThemeLanguage get themeLanguage {
    final tl = _settingsBox.get(_themeLanguageKey);
    if (tl != null) {
      if (_currentThemeName.isNotEmpty) {
        return tl;
      }
      if (tl.themeName == 'random') {
        _currentThemeName =
            FlexScheme.values[Random().nextInt(FlexScheme.values.length)].name;
      } else {
        _currentThemeName = tl.themeName;
      }

      return tl;
    }
    //没有记录配置，初始化
    if (_currentThemeName.isEmpty) {
      _currentThemeName = FlexScheme.values[0].name;
    }
    return ThemeLanguage(
      themeMode: ThemeMode.light,
      themeName: _currentThemeName,
      locale: 'zh',
    );
  }

  Future<void> saveThemeLanguage(ThemeLanguage tl) async {
    if (tl.themeName != 'random') {
      _currentThemeName = tl.themeName;
    }
    await _settingsBox.put(_themeLanguageKey, tl);
  }

  /// 获取登录会话
  Session? get session {
    final data = _box.get(_sessionKey);
    if (data is Session) {
      return data;
    }
    return null;
  }

  /// 保存登录会话
  Future<void> saveSession(Session session) async {
    await _box.put(_sessionKey, session);
  }

  /// 获取已登录的用户
  User? get user => session?.user;

  /// 获取 access token
  String? get accessToken => session?.accessToken;

  /// 当前本地数据作用域：服务器 + 用户；定位队列与附件缓存都按它隔离。
  String get accountScope =>
      accountScopeId(serverUrl: effectiveServerUrl, userId: user?.id);

  /// 获取服务器 URL
  String? get serverUrl {
    final url = _box.get(_serverUrlKey);
    return url;
  }

  /// 保存服务器 URL
  Future<void> saveServerUrl(String url) async {
    await _box.put(_serverUrlKey, url);
  }

  /// 清除登录信息（退出登录）
  Future<void> clearLoginInfo() async {
    await _box.delete(_sessionKey);
  }

  /// 本机定位设备 ID；首次使用时生成，后续复用
  Future<String> ensureLocationDeviceId() async {
    final existing = _locationBox.get('device_id');
    if (existing is String && existing.isNotEmpty) {
      return existing;
    }
    final rnd = Random.secure();
    final id = List<int>.generate(
      16,
      (_) => rnd.nextInt(256),
    ).map((b) => b.toRadixString(16).padLeft(2, '0')).join();
    await _locationBox.put('device_id', id);
    return id;
  }
}
