import 'package:flutter_test/flutter_test.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/router/routes.dart';

void main() {
  test('PFM settings route is registered', () {
    final routes = approuter.configuration.routes;
    final hasPfmRoute = routes
        .whereType<GoRoute>()
        .any((route) => route.path == '/settings/pfm');
    expect(hasPfmRoute, isTrue);
  });
}
