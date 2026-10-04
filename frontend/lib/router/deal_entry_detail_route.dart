import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'deal_entry_detail_route.g.dart';

@TypedGoRoute<DealEntryDetailRoute>(path: '/deal/entry/:id')
@immutable
class DealEntryDetailRoute extends GoRouteData with $DealEntryDetailRoute {
  final int id;

  const DealEntryDetailRoute({required this.id});

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return DealEntryDetailPage(entryId: id);
  }
}
