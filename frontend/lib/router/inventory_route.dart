import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'inventory_route.g.dart';

@TypedGoRoute<InventoryRoute>(path: '/inventory')
@immutable
class InventoryRoute extends GoRouteData with $InventoryRoute {
  const InventoryRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const InventoryPage();
  }
}
