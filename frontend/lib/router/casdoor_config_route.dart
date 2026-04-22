import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'casdoor_config_route.g.dart';

@TypedGoRoute<CasdoorConfigRoute>(
  path: '/config',
)
@immutable
class CasdoorConfigRoute extends GoRouteData with $CasdoorConfigRoute {
  const CasdoorConfigRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const CasdoorConfigPage();
  }
}
