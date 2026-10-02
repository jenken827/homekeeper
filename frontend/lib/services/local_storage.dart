import 'dart:convert';
import 'dart:math';
import 'package:flex_color_scheme/flex_color_scheme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:hive_ce_flutter/adapters.dart';
import '../models/models.dart';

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

  // 存储本地加密密钥的键
  static const String _localEncryptionKeyKey = "localencryptkey";
  // 主题语言配置键
  static const String _themeLanguageKey = 'themelanguage';
  // Casdoor 配置键
  static const String _casdoorConfigKey = 'casdoorconfig';
  // 用户登录信息键
  static const String _userKey = 'user';
  // Casdoor Token 键
  static const String _tokenKey = 'token';
  // 后端服务器地址键
  static const String _serverUrlKey = 'server_url';
  // Web 端待完成的 OAuth 登录（PKCE / state / redirect_uri）键
  static const String _pendingLoginKey = 'pending_login';

  late final Box _box;
  late final Box _settingsBox;

  String _currentThemeName = '';

  String get currentThemeName => _currentThemeName;

  Box get settingsBox => _settingsBox;

  // 检查casdoor服务和文件服务是否配置完成
  bool get isConfigured =>
      casdoorConfig != null &&
      casdoorConfig!.clientId.isNotEmpty &&
      casdoorConfig!.appName.isNotEmpty &&
      casdoorConfig!.serverUrl.isNotEmpty &&
      casdoorConfig!.organizationName.isNotEmpty &&
      serverUrl != null &&
      serverUrl!.isNotEmpty;

  /// 检查用户是否已登录
  bool get isLoggedIn => user != null && token != null;

  Future<void> _init() async {
    const secureStorage = FlutterSecureStorage();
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

    _box = await Hive.openBox(
      _boxname,
      encryptionCipher: HiveAesCipher(encryptionKeyUint8List),
    );
    _settingsBox = await Hive.openBox(_settingsBoxname);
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

  /// 获取 Casdoor 配置
  CasdoorConfig? get casdoorConfig {
    final config = _box.get(_casdoorConfigKey);
    if (config != null) {
      return config;
    }
    return null;
  }

  /// 保存 Casdoor 配置
  Future<void> saveCasdoorConfig(CasdoorConfig config) async {
    await _box.put(_casdoorConfigKey, config);
  }

  /// 获取已登录的用户
  User? get user {
    final userData = _box.get(_userKey);
    if (userData != null) {
      return userData;
    }
    return null;
  }

  /// 保存用户
  Future<void> saveUser(User user) async {
    await _box.put(_userKey, user);
  }

  /// 获取 Casdoor Token
  CasdoorToken? get token {
    final tokenData = _box.get(_tokenKey);
    if (tokenData != null) {
      return tokenData;
    }
    return null;
  }

  /// 保存 Token
  Future<void> saveToken(CasdoorToken token) async {
    await _box.put(_tokenKey, token);
  }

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
    await _box.delete(_userKey);
    await _box.delete(_tokenKey);
  }

  /// 保存 Web 端待完成的 OAuth 登录参数
  ///
  /// Web 登录需要整页跳转到 Casdoor 再跳回，跳转会重建 Dart 上下文，
  /// 因此 PKCE / state / redirect_uri 必须落盘，回到应用后才能换取 token。
  /// 这里存放的是纯 Map，无需注册 Hive 适配器。
  Future<void> savePendingLogin({
    required String codeVerifier,
    required String state,
    required String redirectUri,
  }) async {
    await _settingsBox.put(_pendingLoginKey, <String, String>{
      'codeVerifier': codeVerifier,
      'state': state,
      'redirectUri': redirectUri,
    });
  }

  /// 获取待完成的 OAuth 登录参数，没有则返回 null
  Map<String, String>? get pendingLogin {
    final raw = _settingsBox.get(_pendingLoginKey);
    if (raw is! Map) return null;
    return raw.map((key, value) => MapEntry('$key', '$value'));
  }

  /// 清除待完成的 OAuth 登录参数
  Future<void> clearPendingLogin() async {
    await _settingsBox.delete(_pendingLoginKey);
  }
}
