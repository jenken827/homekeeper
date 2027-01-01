import 'package:flutter_test/flutter_test.dart';
import 'package:homekeeper/services/account_scope.dart';
import 'package:homekeeper/services/attachment_store.dart';
import 'package:homekeeper/widgets/attachment_image.dart';

void main() {
  group('accountScopeId', () {
    test('isolates different users on the same server', () {
      expect(
        accountScopeId(serverUrl: 'https://home.example', userId: 1),
        isNot(accountScopeId(serverUrl: 'https://home.example', userId: 2)),
      );
    });

    test('isolates the same user id on different servers', () {
      expect(
        accountScopeId(serverUrl: 'https://a.example', userId: 1),
        isNot(accountScopeId(serverUrl: 'https://b.example', userId: 1)),
      );
    });

    test('ignores a trailing slash on the server url', () {
      expect(
        accountScopeId(serverUrl: 'https://home.example/', userId: 1),
        accountScopeId(serverUrl: 'https://home.example', userId: 1),
      );
    });

    test('uses a stable signed-out scope without a user', () {
      expect(accountScopeId(userId: null), 'signed_out');
      expect(
        accountScopeId(serverUrl: 'https://home.example', userId: null),
        'signed_out',
      );
    });
  });

  group('AttachmentCache.keyFor', () {
    test('includes the account scope, attachment id and thumbnail kind', () {
      final first = AttachmentCache.keyFor(
        scope: 'server-a-user-1',
        id: 7,
        thumb: true,
      );
      final otherScope = AttachmentCache.keyFor(
        scope: 'server-b-user-1',
        id: 7,
        thumb: true,
      );
      final otherThumb = AttachmentCache.keyFor(
        scope: 'server-a-user-1',
        id: 7,
        thumb: false,
      );

      expect(first, startsWith(AttachmentStore.keyPrefix));
      expect(first, isNot(otherScope));
      expect(first, isNot(otherThumb));
    });
  });
}
