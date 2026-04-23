import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'transactions_route.g.dart';

@TypedGoRoute<TransactionsRoute>(path: '/transactions')
@immutable
class TransactionsRoute extends GoRouteData with $TransactionsRoute {
  const TransactionsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const TransactionsPage();
  }
}
