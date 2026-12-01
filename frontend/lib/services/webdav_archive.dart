import 'dart:convert';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:cryptography/cryptography.dart' as c;
import 'package:dio/dio.dart';
import 'package:image/image.dart' as img;

/// 前端本机保存的 WebDAV 归档配置（密码只在本地加密存储，不上传后端）。
class WebDavConfig {
  final bool enabled;
  final String url;
  final String username;
  final String password;
  final String folder;
  final bool e2eeEnabled;
  final String e2eePassphrase;

  const WebDavConfig({
    required this.enabled,
    required this.url,
    required this.username,
    required this.password,
    required this.folder,
    this.e2eeEnabled = false,
    this.e2eePassphrase = '',
  });

  // 沿用改名前的目录名，否则已有归档会变成另一套目录；要迁移请显式改配置并搬文件。
  static const defaultFolder = 'money-tracker/ai-chat';

  bool get usable =>
      enabled &&
      url.trim().isNotEmpty &&
      folder.trim().isNotEmpty &&
      (!e2eeEnabled || e2eePassphrase.trim().length >= 8);

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'url': url,
    'username': username,
    'password': password,
    'folder': folder,
    'e2ee_enabled': e2eeEnabled,
    'e2ee_passphrase': e2eePassphrase,
  };

  factory WebDavConfig.fromJson(Map<String, dynamic> json) {
    return WebDavConfig(
      enabled: json['enabled'] == true,
      url: json['url']?.toString() ?? '',
      username: json['username']?.toString() ?? '',
      password: json['password']?.toString() ?? '',
      folder: (json['folder']?.toString().trim().isNotEmpty ?? false)
          ? json['folder'].toString().trim()
          : defaultFolder,
      e2eeEnabled: json['e2ee_enabled'] == true,
      e2eePassphrase: json['e2ee_passphrase']?.toString() ?? '',
    );
  }
}

class WebDavImage {
  final Uint8List bytes;
  final String mimeType;

  const WebDavImage({required this.bytes, required this.mimeType});
}

/// 一轮对话（用户消息 + 助手回复/错误）在归档里的内容。
class WebDavTurn {
  final String id;
  final String userText;
  final List<WebDavImage> images;
  final String assistantText;
  final List<Map<String, dynamic>> steps;
  final Map<String, dynamic>? route;
  final bool isError;
  final DateTime at;

  const WebDavTurn({
    required this.id,
    required this.userText,
    required this.images,
    required this.assistantText,
    required this.steps,
    required this.route,
    required this.isError,
    required this.at,
  });
}

class WebDavArchiveResult {
  final String monthFile;
  final String syncFile;
  final int imageCount;

  const WebDavArchiveResult({
    required this.monthFile,
    required this.syncFile,
    required this.imageCount,
  });
}

/// 把一轮对话直接写到 WebDAV：
/// `<folder>/YYYY/MM/chat/YYYY-MM.md`
/// `<folder>/YYYY/MM/images/<turnId>-<n>.jpg`
/// `<folder>/YYYY/MM/_sync.json`
class WebDavArchive {
  WebDavArchive._();

  static Future<WebDavArchiveResult> upload(
    WebDavConfig config,
    WebDavTurn turn, {
    int kdfIterations = E2eeCrypto.defaultIterations,
  }) async {
    if (!config.usable) {
      throw StateError('WebDAV 未启用或地址为空');
    }
    final client = _WebDavClient(config);
    final crypto = config.e2eeEnabled
        ? E2eeCrypto(config.e2eePassphrase, iterations: kdfIterations)
        : null;
    final year = turn.at.year.toString().padLeft(4, '0');
    final month = turn.at.month.toString().padLeft(2, '0');
    final monthName = '$year-$month';
    final monthDir = _join([config.folder, year, month]);
    final chatDir = _join([monthDir, 'chat']);
    final imageDir = _join([monthDir, 'images']);
    final monthFile = _join([chatDir, '$monthName.md']);
    final syncFile = _join([monthDir, '_sync.json']);

    // 先读当月文件：既用于拼接，也用于复用已有加密文件的 salt/key。
    final existingBytes = await client.getBytes(monthFile);
    var existing = '';
    final wasPlaintext =
        existingBytes != null && !E2eeCrypto.isEnvelope(existingBytes);
    Uint8List? salt;
    int? saltIterations;
    c.SecretKey? key;
    if (existingBytes != null) {
      if (!wasPlaintext) {
        if (crypto == null) {
          throw StateError('云端月份文件已加密，请先在设置里启用端到端加密');
        }
        final opened = await crypto.open(existingBytes);
        existing = utf8.decode(opened.plaintext);
        salt = opened.salt;
        saltIterations = opened.iterations;
        key = await crypto.keyFor(opened.salt, opened.iterations);
      } else {
        existing = utf8.decode(existingBytes);
      }
    }
    if (crypto != null) {
      salt ??= E2eeCrypto.randomSalt();
      saltIterations ??= kdfIterations;
      key ??= await crypto.keyFor(salt, saltIterations);
    }

    final links = <String>[];
    for (var i = 0; i < turn.images.length; i++) {
      final packed = _compress(turn.images[i]);
      final content = crypto == null
          ? packed.bytes
          : await crypto.seal(
              packed.bytes,
              salt: salt!,
              key: key!,
              iterations: saltIterations!,
            );
      final name = '${turn.id}-${i + 1}.${packed.ext}';
      await client.putBytes(
        _join([imageDir, name]),
        content,
        crypto == null ? packed.mimeType : 'application/octet-stream',
      );
      links.add('![图片 ${i + 1}](../images/$name)');
    }

    final marker = '<!-- turn:${turn.id} -->';
    var content = existing;
    if (!existing.contains(marker)) {
      final header = existing.trim().isEmpty
          ? '# AI 对话 $year 年 $month 月\n\n> 由生活管家自动归档。\n\n'
          : existing.trimRight();
      final body = _renderTurn(turn, links);
      content = '$header\n\n$body\n';
    }
    // 加密开启时，即使这一轮已存在，也要把历史明文月份文件重写成密文；
    // 已有密文且无新内容则跳过写入。
    final mustRewrite = crypto != null && (wasPlaintext || content != existing);
    if (mustRewrite || (crypto == null && content != existing)) {
      final plain = Uint8List.fromList(utf8.encode(content));
      final output = crypto == null
          ? plain
          : await crypto.seal(
              plain,
              salt: salt!,
              key: key!,
              iterations: saltIterations!,
            );
      await client.putBytes(
        monthFile,
        output,
        crypto == null
            ? 'text/markdown; charset=utf-8'
            : 'application/octet-stream',
      );
    }

    final sync = <String, dynamic>{
      'version': 1,
      'month': monthName,
      'updated_at': DateTime.now().toIso8601String(),
      'last_turn_id': turn.id,
      'last_synced_at': DateTime.now().toIso8601String(),
      'e2ee': crypto != null,
    };
    await client.putText(
      syncFile,
      const JsonEncoder.withIndent('  ').convert(sync),
    );
    return WebDavArchiveResult(
      monthFile: monthFile,
      syncFile: syncFile,
      imageCount: turn.images.length,
    );
  }

  static String _renderTurn(WebDavTurn turn, List<String> links) {
    final b = StringBuffer()
      ..writeln('<!-- turn:${turn.id} -->')
      ..writeln('## 用户 · ${_stamp(turn.at)}')
      ..writeln();
    final text = turn.userText.trim();
    b.writeln(text.isEmpty ? '（仅图片）' : text);
    for (final link in links) {
      b
        ..writeln()
        ..writeln(link);
    }
    b
      ..writeln()
      ..writeln('## 助手 · ${_stamp(turn.at)}')
      ..writeln();
    final reply = turn.assistantText.trim();
    b.writeln(reply.isEmpty ? '（无文字回复）' : reply);

    if (turn.steps.isNotEmpty) {
      b
        ..writeln()
        ..writeln('**工具调用**')
        ..writeln();
      for (final step in turn.steps) {
        final title = (step['title']?.toString().isNotEmpty ?? false)
            ? step['title'].toString()
            : (step['tool']?.toString() ?? '');
        final summary = step['summary']?.toString() ?? '';
        final mark = step['is_error'] == true
            ? '⚠'
            : step['is_write'] == true
            ? '✎'
            : '·';
        b.writeln('- $mark $title${summary.isEmpty ? '' : '：$summary'}');
      }
    }
    final route = turn.route;
    if (route != null && route['auto_model'] == true) {
      b
        ..writeln()
        ..writeln(
          '> 意图：${route['intent'] ?? ''} · 执行模型：`${route['executor_model'] ?? ''}`',
        );
    }
    if (turn.isError) {
      b
        ..writeln()
        ..writeln('> ⚠ 本条为错误回执');
    }
    b
      ..writeln()
      ..writeln('---');
    return b.toString();
  }

  static String _stamp(DateTime time) {
    String two(int value) => value.toString().padLeft(2, '0');
    return '${time.year}-${two(time.month)}-${two(time.day)} '
        '${two(time.hour)}:${two(time.minute)}:${two(time.second)}';
  }

  static ({Uint8List bytes, String ext, String mimeType}) _compress(
    WebDavImage image,
  ) {
    try {
      final decoded = img.decodeImage(image.bytes);
      if (decoded == null) {
        return (
          bytes: image.bytes,
          ext: _extFromMime(image.mimeType),
          mimeType: image.mimeType,
        );
      }
      var out = img.bakeOrientation(decoded);
      const maxEdge = 1280;
      final longest = math.max(out.width, out.height);
      if (longest > maxEdge) {
        final scale = maxEdge / longest;
        out = img.copyResize(
          out,
          width: math.max(1, (out.width * scale).round()),
          height: math.max(1, (out.height * scale).round()),
          interpolation: img.Interpolation.average,
        );
      }
      return (
        bytes: Uint8List.fromList(img.encodeJpg(out, quality: 80)),
        ext: 'jpg',
        mimeType: 'image/jpeg',
      );
    } catch (_) {
      return (
        bytes: image.bytes,
        ext: _extFromMime(image.mimeType),
        mimeType: image.mimeType,
      );
    }
  }

  static String _extFromMime(String mime) {
    final lower = mime.toLowerCase();
    if (lower.contains('png')) return 'png';
    if (lower.contains('webp')) return 'webp';
    if (lower.contains('gif')) return 'gif';
    if (lower.contains('heic')) return 'heic';
    return 'jpg';
  }

  static String _join(List<String> parts) {
    return parts
        .map((part) => part.trim().replaceAll(RegExp(r'^/+|/+$'), ''))
        .where((part) => part.isNotEmpty)
        .join('/');
  }
}

/// 加密信封：JSON 中只放 KDF 参数、salt、nonce 和密文，服务端看不到明文。
class E2eeOpened {
  final Uint8List plaintext;
  final Uint8List salt;
  final int iterations;

  const E2eeOpened({
    required this.plaintext,
    required this.salt,
    required this.iterations,
  });
}

class E2eeCrypto {
  static const defaultIterations = 210000;
  static const _magic = 1;

  final String passphrase;
  final int iterations;
  final Map<String, c.SecretKey> _keys = {};

  E2eeCrypto(this.passphrase, {this.iterations = defaultIterations}) {
    if (passphrase.trim().length < 8) {
      throw StateError('端到端加密口令至少 8 位');
    }
  }

  static Uint8List randomSalt() => _randomBytes(16);

  static bool isEnvelope(Uint8List bytes) {
    try {
      final decoded = jsonDecode(utf8.decode(bytes));
      return decoded is Map &&
          decoded['v'] == _magic &&
          decoded['alg'] == 'AES-256-GCM' &&
          decoded['salt'] is String &&
          decoded['nonce'] is String &&
          decoded['data'] is String;
    } catch (_) {
      return false;
    }
  }

  Future<c.SecretKey> keyFor(Uint8List salt, int iterations) async {
    final cacheKey = '$iterations:${base64Encode(salt)}';
    final cached = _keys[cacheKey];
    if (cached != null) return cached;
    final pbkdf2 = c.Pbkdf2(
      macAlgorithm: c.Hmac.sha256(),
      iterations: iterations,
      bits: 256,
    );
    final key = await pbkdf2.deriveKey(
      secretKey: c.SecretKey(utf8.encode(passphrase)),
      nonce: salt,
    );
    _keys[cacheKey] = key;
    return key;
  }

  Future<Uint8List> seal(
    Uint8List plaintext, {
    required Uint8List salt,
    required c.SecretKey key,
    required int iterations,
  }) async {
    final nonce = _randomBytes(12);
    final box = await c.AesGcm.with256bits().encrypt(
      plaintext,
      secretKey: key,
      nonce: nonce,
    );
    final data = Uint8List.fromList([...box.cipherText, ...box.mac.bytes]);
    final envelope = <String, dynamic>{
      'v': _magic,
      'alg': 'AES-256-GCM',
      'kdf': 'PBKDF2-HMAC-SHA256',
      'iter': iterations,
      'salt': base64Encode(salt),
      'nonce': base64Encode(nonce),
      'data': base64Encode(data),
    };
    return Uint8List.fromList(utf8.encode(jsonEncode(envelope)));
  }

  Future<E2eeOpened> open(Uint8List envelopeBytes) async {
    final decoded = jsonDecode(utf8.decode(envelopeBytes));
    if (decoded is! Map ||
        decoded['v'] != _magic ||
        decoded['alg'] != 'AES-256-GCM' ||
        decoded['salt'] is! String ||
        decoded['nonce'] is! String ||
        decoded['data'] is! String) {
      throw StateError('不是有效的端到端加密文件');
    }
    final salt = base64Decode(decoded['salt'] as String);
    final nonce = base64Decode(decoded['nonce'] as String);
    final data = base64Decode(decoded['data'] as String);
    final iterations = (decoded['iter'] as num?)?.toInt() ?? this.iterations;
    if (iterations < 1000 || iterations > 2000000) {
      throw StateError('加密文件参数异常');
    }
    if (salt.length != 16 || nonce.length != 12) {
      throw StateError('加密文件参数异常');
    }
    final key = await keyFor(salt, iterations);
    if (data.length <= 16) {
      throw StateError('加密文件内容不完整');
    }
    final cipherText = data.sublist(0, data.length - 16);
    final mac = data.sublist(data.length - 16);
    try {
      final clear = await c.AesGcm.with256bits().decrypt(
        c.SecretBox(cipherText, nonce: nonce, mac: c.Mac(mac)),
        secretKey: key,
      );
      return E2eeOpened(
        plaintext: Uint8List.fromList(clear),
        salt: salt,
        iterations: iterations,
      );
    } on c.SecretBoxAuthenticationError {
      throw StateError('端到端加密口令错误，或文件被改动');
    }
  }

  static Uint8List _randomBytes(int length) {
    final random = math.Random.secure();
    return Uint8List.fromList(
      List<int>.generate(length, (_) => random.nextInt(256)),
    );
  }
}

class _WebDavClient {
  final WebDavConfig config;
  final Dio dio;

  _WebDavClient(this.config)
    : dio = Dio(
        BaseOptions(
          connectTimeout: const Duration(seconds: 20),
          receiveTimeout: const Duration(seconds: 30),
          sendTimeout: const Duration(seconds: 60),
        ),
      );

  Map<String, String> get _headers {
    final token = base64Encode(
      utf8.encode('${config.username}:${config.password}'),
    );
    return {'Authorization': 'Basic $token'};
  }

  String _url(String relative) {
    final base = config.url.trim().replaceFirst(RegExp(r'/+$'), '');
    final path = relative
        .split('/')
        .where((segment) => segment.trim().isNotEmpty)
        .map((segment) => Uri.encodeComponent(segment.trim()))
        .join('/');
    return '$base/$path';
  }

  /// WebDAV 没有 mkdir -p；逐级 MKCOL，已存在（405）忽略。
  Future<void> _ensureDirs(String filePath) async {
    final segments = filePath
        .split('/')
        .where((segment) => segment.trim().isNotEmpty)
        .toList();
    if (segments.length <= 1) return;
    for (var i = 1; i < segments.length; i++) {
      final dir = segments.take(i).join('/');
      final response = await dio.request(
        _url(dir),
        options: Options(
          method: 'MKCOL',
          headers: _headers,
          responseType: ResponseType.plain,
          validateStatus: (status) =>
              status == 200 || status == 201 || status == 405,
        ),
      );
      if (response.statusCode != 200 &&
          response.statusCode != 201 &&
          response.statusCode != 405) {
        throw StateError('WebDAV 创建目录失败：${response.statusCode}');
      }
    }
  }

  Future<String?> getText(String path) async {
    final response = await dio.get<String>(
      _url(path),
      options: Options(
        headers: _headers,
        responseType: ResponseType.plain,
        validateStatus: (status) => status == 200 || status == 404,
      ),
    );
    if (response.statusCode == 404) return null;
    return response.data ?? '';
  }

  Future<Uint8List?> getBytes(String path) async {
    final response = await dio.get<List<int>>(
      _url(path),
      options: Options(
        headers: _headers,
        responseType: ResponseType.bytes,
        validateStatus: (status) => status == 200 || status == 404,
      ),
    );
    if (response.statusCode == 404) return null;
    return Uint8List.fromList(response.data ?? const []);
  }

  Future<void> putText(String path, String text) async {
    await _ensureDirs(path);
    await dio.put<void>(
      _url(path),
      data: text,
      options: Options(
        headers: {..._headers, 'Content-Type': 'text/markdown; charset=utf-8'},
        responseType: ResponseType.plain,
        validateStatus: (status) =>
            status != null && status >= 200 && status < 300,
      ),
    );
  }

  Future<void> putBytes(
    String path,
    Uint8List bytes,
    String contentType,
  ) async {
    await _ensureDirs(path);
    await dio.put<void>(
      _url(path),
      data: bytes,
      options: Options(
        headers: {..._headers, 'Content-Type': contentType},
        responseType: ResponseType.plain,
        validateStatus: (status) =>
            status != null && status >= 200 && status < 300,
      ),
    );
  }
}
