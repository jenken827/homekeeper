import 'dart:convert';
import 'dart:math' as math;
import 'dart:typed_data';

import 'package:dio/dio.dart';
import 'package:image/image.dart' as img;

/// 前端本机保存的 WebDAV 归档配置（密码只在本地加密存储，不上传后端）。
class WebDavConfig {
  final bool enabled;
  final String url;
  final String username;
  final String password;
  final String folder;

  const WebDavConfig({
    required this.enabled,
    required this.url,
    required this.username,
    required this.password,
    required this.folder,
  });

  static const defaultFolder = 'money-tracker/ai-chat';

  bool get usable =>
      enabled && url.trim().isNotEmpty && folder.trim().isNotEmpty;

  Map<String, dynamic> toJson() => {
    'enabled': enabled,
    'url': url,
    'username': username,
    'password': password,
    'folder': folder,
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
    WebDavTurn turn,
  ) async {
    if (!config.usable) {
      throw StateError('WebDAV 未启用或地址为空');
    }
    final client = _WebDavClient(config);
    final year = turn.at.year.toString().padLeft(4, '0');
    final month = turn.at.month.toString().padLeft(2, '0');
    final monthName = '$year-$month';
    final monthDir = _join([config.folder, year, month]);
    final chatDir = _join([monthDir, 'chat']);
    final imageDir = _join([monthDir, 'images']);
    final monthFile = _join([chatDir, '$monthName.md']);
    final syncFile = _join([monthDir, '_sync.json']);

    final links = <String>[];
    for (var i = 0; i < turn.images.length; i++) {
      final packed = _compress(turn.images[i]);
      final name = '${turn.id}-${i + 1}.${packed.ext}';
      await client.putBytes(
        _join([imageDir, name]),
        packed.bytes,
        packed.mimeType,
      );
      links.add('![图片 ${i + 1}](../images/$name)');
    }

    final marker = '<!-- turn:${turn.id} -->';
    final existing = await client.getText(monthFile) ?? '';
    if (!existing.contains(marker)) {
      final header = existing.trim().isEmpty
          ? '# AI 对话 $year 年 $month 月\n\n> 由 money-tracker 自动归档。\n\n'
          : existing.trimRight();
      final body = _renderTurn(turn, links);
      await client.putText(monthFile, '$header\n\n$body\n');
    }

    final sync = <String, dynamic>{
      'version': 1,
      'month': monthName,
      'updated_at': DateTime.now().toIso8601String(),
      'last_turn_id': turn.id,
      'last_synced_at': DateTime.now().toIso8601String(),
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
