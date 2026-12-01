import 'dart:convert';
import 'dart:io';
import 'dart:typed_data';

import 'package:image/image.dart' as img;

import 'package:flutter_test/flutter_test.dart';
import 'package:money_tracker/services/webdav_archive.dart';

void main() {
  test(
    'archives a turn into a monthly markdown file and is idempotent',
    () async {
      final files = <String, String>{};
      final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
      addTearDown(server.close);
      server.listen((request) async {
        final path = request.uri.path;
        switch (request.method) {
          case 'MKCOL':
            request.response.statusCode = 201;
            break;
          case 'PUT':
            final body = await utf8.decoder.bind(request).join();
            files[path] = body;
            request.response.statusCode = 201;
            break;
          case 'GET':
            final body = files[path];
            if (body == null) {
              request.response.statusCode = 404;
            } else {
              request.response.statusCode = 200;
              request.response.write(body);
            }
            break;
          default:
            request.response.statusCode = 405;
        }
        await request.response.close();
      });

      final config = WebDavConfig(
        enabled: true,
        url: 'http://127.0.0.1:${server.port}/dav',
        username: 'u',
        password: 'p',
        folder: 'chat',
      );
      final turn = WebDavTurn(
        id: 'turn-1',
        userText: '午饭 30',
        images: const [],
        assistantText: '已记账',
        steps: const [
          {'tool': 'log_expense', 'title': '记一笔', 'summary': '30 元'},
        ],
        route: const {
          'intent': 'expense',
          'executor_model': 'test-model',
          'auto_model': true,
        },
        isError: false,
        at: DateTime(2026, 12, 1, 12, 30),
      );

      final first = await WebDavArchive.upload(config, turn);
      expect(first.monthFile, 'chat/2026/12/chat/2026-12.md');
      final body = files['/dav/chat/2026/12/chat/2026-12.md']!;
      expect(body, contains('<!-- turn:turn-1 -->'));
      expect(body, contains('午饭 30'));
      expect(body, contains('已记账'));
      expect(body, contains('记一笔'));
      expect(body, contains('2026 年 12 月'));
      expect(files['/dav/chat/2026/12/_sync.json'], contains('turn-1'));

      await WebDavArchive.upload(config, turn);
      final again = files['/dav/chat/2026/12/chat/2026-12.md']!;
      expect('<!-- turn:turn-1 -->'.allMatches(again).length, 1);
    },
  );

  test('compresses images into the monthly images directory', () async {
    final files = <String, List<int>>{};
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(server.close);
    server.listen((request) async {
      final path = request.uri.path;
      switch (request.method) {
        case 'MKCOL':
          request.response.statusCode = 201;
          break;
        case 'PUT':
          final bytes = <int>[];
          await for (final chunk in request) {
            bytes.addAll(chunk);
          }
          files[path] = bytes;
          request.response.statusCode = 201;
          break;
        case 'GET':
          request.response.statusCode = 404;
          break;
        default:
          request.response.statusCode = 405;
      }
      await request.response.close();
    });

    final source = img.Image(width: 2000, height: 1000);
    img.fill(source, color: img.ColorRgb8(20, 100, 180));
    final png = Uint8List.fromList(img.encodePng(source));
    final config = WebDavConfig(
      enabled: true,
      url: 'http://127.0.0.1:${server.port}/dav',
      username: 'u',
      password: 'p',
      folder: 'chat',
    );
    final turn = WebDavTurn(
      id: 'turn-img',
      userText: '看图',
      images: [WebDavImage(bytes: png, mimeType: 'image/png')],
      assistantText: '收到',
      steps: const [],
      route: null,
      isError: false,
      at: DateTime(2026, 12, 2),
    );

    await WebDavArchive.upload(config, turn);
    final image = files['/dav/chat/2026/12/images/turn-img-1.jpg'];
    expect(image, isNotNull);
    final bytes = image!;
    expect(bytes[0], 0xFF);
    expect(bytes[1], 0xD8);
    final decoded = img.decodeJpg(Uint8List.fromList(bytes));
    expect(decoded, isNotNull);
    expect(decoded!.width, 1280);
    expect(decoded.height, 640);
    final markdown = utf8.decode(files['/dav/chat/2026/12/chat/2026-12.md']!);
    expect(markdown, contains('../images/turn-img-1.jpg'));
  });

  test('encrypts month files and images end-to-end', () async {
    final files = <String, List<int>>{};
    final server = await HttpServer.bind(InternetAddress.loopbackIPv4, 0);
    addTearDown(server.close);
    server.listen((request) async {
      final path = request.uri.path;
      switch (request.method) {
        case 'MKCOL':
          request.response.statusCode = 201;
          break;
        case 'PUT':
          final bytes = <int>[];
          await for (final chunk in request) {
            bytes.addAll(chunk);
          }
          files[path] = bytes;
          request.response.statusCode = 201;
          break;
        case 'GET':
          final bytes = files[path];
          if (bytes == null) {
            request.response.statusCode = 404;
          } else {
            request.response.statusCode = 200;
            request.response.add(bytes);
          }
          break;
        default:
          request.response.statusCode = 405;
      }
      await request.response.close();
    });

    final source = img.Image(width: 300, height: 200);
    img.fill(source, color: img.ColorRgb8(30, 80, 120));
    final png = Uint8List.fromList(img.encodePng(source));
    final config = WebDavConfig(
      enabled: true,
      url: 'http://127.0.0.1:${server.port}/dav',
      username: 'u',
      password: 'p',
      folder: 'chat',
      e2eeEnabled: true,
      e2eePassphrase: 'correct horse battery',
    );
    final turn = WebDavTurn(
      id: 'turn-secret',
      userText: '私密午饭 30',
      images: [WebDavImage(bytes: png, mimeType: 'image/png')],
      assistantText: '已记账',
      steps: const [],
      route: null,
      isError: false,
      at: DateTime(2026, 12, 3),
    );

    await WebDavArchive.upload(config, turn, kdfIterations: 1000);
    final monthBytes = files['/dav/chat/2026/12/chat/2026-12.md']!;
    final imageBytes = files['/dav/chat/2026/12/images/turn-secret-1.jpg']!;
    expect(utf8.decode(monthBytes), isNot(contains('私密午饭')));
    expect(utf8.decode(imageBytes), isNot(contains('PNG')));

    final crypto = E2eeCrypto('correct horse battery', iterations: 1000);
    final opened = await crypto.open(Uint8List.fromList(monthBytes));
    final markdown = utf8.decode(opened.plaintext);
    expect(markdown, contains('私密午饭 30'));
    expect(markdown, contains('turn-secret'));
    final openedImage = await crypto.open(Uint8List.fromList(imageBytes));
    expect(openedImage.plaintext[0], 0xFF);
    expect(openedImage.plaintext[1], 0xD8);

    final wrong = WebDavConfig(
      enabled: true,
      url: config.url,
      username: config.username,
      password: config.password,
      folder: config.folder,
      e2eeEnabled: true,
      e2eePassphrase: 'wrong passphrase',
    );
    await expectLater(
      WebDavArchive.upload(wrong, turn, kdfIterations: 1000),
      throwsA(isA<StateError>()),
    );
  });
}
