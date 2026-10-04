import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'deal_route.g.dart';

@TypedGoRoute<DealRoute>(path: '/deal')
@immutable
class DealRoute extends GoRouteData with $DealRoute {
  const DealRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const DealPage();
  }
}
