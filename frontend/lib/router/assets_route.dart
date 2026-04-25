import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/assets/assets_page.dart';

part 'assets_route.g.dart';

@TypedGoRoute<AssetsRoute>(path: '/assets')
@immutable
class AssetsRoute extends GoRouteData with $AssetsRoute {
  const AssetsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const AssetsPage();
  }
}
