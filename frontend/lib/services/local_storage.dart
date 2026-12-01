import 'dart:convert';
import 'dart:math';

import 'package:flex_color_scheme/flex_color_scheme.dart';
import 'package:flutter/material.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:hive_ce_flutter/adapters.dart';

import '../models/models.dart';
import '../utils/app_config.dart';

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
  // 登录会话键
  static const String _sessionKey = 'session';
  // 后端服务器地址键
  static const String _serverUrlKey = 'server_url';

  // 旧 Casdoor 体系遗留的键，启动时清理一次
  static const String _legacyCasdoorConfigKey = 'casdoorconfig';
  static const String _legacyUserKey = 'user';
  static const String _legacyTokenKey = 'token';
  static const String _legacyPendingLoginKey = 'pending_login';

  late final Box _box;
  late final Box _settingsBox;

  String _currentThemeName = '';

  String get currentThemeName => _currentThemeName;

  Box get settingsBox => _settingsBox;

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

  /// 检查用户是否已登录（token 过期视为未登录）
  bool get isLoggedIn {
    final s = session;
    return s != null && !s.isExpired;
  }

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

    await _clearLegacyAuthData();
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

  /// 获取服务器 URL
  String? get serverUrl {
    final url = _box.get(_serverUrlKey);
    return url;
  }

  /// 保存服务器 URL
  Future<void> saveServerUrl(String url) async {
    await _box.put(_serverUrlKey, url);
  }

  // AI 对话历史按用户保存在加密 Box 里；只存文本/工具步骤，不存图片原图。
  static const String _agentHistoryPrefix = 'agent_chat_history_';

  String _agentHistoryKey(int userId) => '$_agentHistoryPrefix$userId';

  List<Map<String, dynamic>> agentHistory(int userId) {
    final raw = _box.get(_agentHistoryKey(userId));
    if (raw is! String || raw.isEmpty) return const [];
    try {
      final decoded = jsonDecode(raw);
      if (decoded is! List) return const [];
      return decoded
          .whereType<Map>()
          .map((item) => Map<String, dynamic>.from(item))
          .toList();
    } catch (_) {
      // 旧版本/损坏数据直接当没有，避免 AI 页打不开。
      return const [];
    }
  }

  Future<void> saveAgentHistory(
    int userId,
    List<Map<String, dynamic>> messages,
  ) async {
    // 只保留最近 200 条，避免本地存储无限增长。
    final keep = messages.length > 200
        ? messages.sublist(messages.length - 200)
        : messages;
    await _box.put(_agentHistoryKey(userId), jsonEncode(keep));
  }

  Future<void> clearAgentHistory(int userId) async {
    await _box.delete(_agentHistoryKey(userId));
  }

  String _webDavConfigKey(int userId) => 'webdav_config_$userId';

  String _webDavSyncKey(int userId) => 'webdav_sync_$userId';

  Map<String, dynamic>? webDavConfig(int userId) {
    final raw = _box.get(_webDavConfigKey(userId));
    if (raw is! String || raw.isEmpty) return null;
    try {
      final decoded = jsonDecode(raw);
      return decoded is Map ? Map<String, dynamic>.from(decoded) : null;
    } catch (_) {
      return null;
    }
  }

  Future<void> saveWebDavConfig(int userId, Map<String, dynamic> config) async {
    await _box.put(_webDavConfigKey(userId), jsonEncode(config));
  }

  Future<void> saveWebDavSync(int userId, Map<String, dynamic> progress) async {
    await _box.put(_webDavSyncKey(userId), jsonEncode(progress));
  }

  Map<String, dynamic>? webDavSync(int userId) {
    final raw = _box.get(_webDavSyncKey(userId));
    if (raw is! String || raw.isEmpty) return null;
    try {
      final decoded = jsonDecode(raw);
      return decoded is Map ? Map<String, dynamic>.from(decoded) : null;
    } catch (_) {
      return null;
    }
  }

  /// 清除登录信息（退出登录）
  Future<void> clearLoginInfo() async {
    await _box.delete(_sessionKey);
  }
}
