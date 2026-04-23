import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'transaction_form_route.g.dart';

@TypedGoRoute<TransactionAddRoute>(path: '/transaction/add')
@immutable
class TransactionAddRoute extends GoRouteData with $TransactionAddRoute {
  const TransactionAddRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const TransactionFormPage();
  }
}

@TypedGoRoute<TransactionEditRoute>(path: '/transaction/edit/:id')
@immutable
class TransactionEditRoute extends GoRouteData with $TransactionEditRoute {
  final int id;
  const TransactionEditRoute({required this.id});

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return TransactionFormPage(transactionId: id);
  }
}
