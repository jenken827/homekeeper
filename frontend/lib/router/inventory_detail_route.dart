import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'inventory_detail_route.g.dart';

@TypedGoRoute<InventoryDetailRoute>(path: '/inventory/:id')
@immutable
class InventoryDetailRoute extends GoRouteData with $InventoryDetailRoute {
  final int id;

  const InventoryDetailRoute({required this.id});

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return InventoryDetailPage(itemId: id);
  }
}
