import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'stats_route.g.dart';

@TypedGoRoute<StatsRoute>(path: '/stats')
@immutable
class StatsRoute extends GoRouteData with $StatsRoute {
  const StatsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const StatsPage();
  }
}
