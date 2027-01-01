import 'dart:async';

import 'package:flutter_test/flutter_test.dart';
import 'package:homekeeper/services/session_manager.dart';

void main() {
  test('runs every cleanup step even if one fails', () async {
    final calls = <String>[];
    final manager = SessionManager(
      deleteSession: () async {
        calls.add('session');
        throw StateError('delete failed');
      },
      stopLocation: () async {
        calls.add('location');
      },
      clearAttachments: () async {
        calls.add('attachments');
      },
      resetChat: () async {
        calls.add('chat');
      },
    );

    await manager.end();

    expect(calls, ['session', 'location', 'attachments', 'chat']);
  });

  test('concurrent end calls share one cleanup', () async {
    final gate = Completer<void>();
    var deletes = 0;
    final manager = SessionManager(
      deleteSession: () async {
        deletes++;
        await gate.future;
      },
      stopLocation: () async {},
      clearAttachments: () async {},
    );

    final first = manager.end();
    final second = manager.end();
    expect(identical(first, second), isTrue);
    expect(deletes, 1);

    gate.complete();
    await Future.wait([first, second]);

    await manager.end();
    expect(deletes, 2);
  });

  test('chat reset can be registered after construction', () async {
    var reset = false;
    final manager = SessionManager(
      deleteSession: () async {},
      stopLocation: () async {},
      clearAttachments: () async {},
    );
    manager.setChatReset(() async {
      reset = true;
    });

    await manager.end();

    expect(reset, isTrue);
  });
}
