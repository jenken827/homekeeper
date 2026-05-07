import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';
import '../proto/native/enum.pbenum.dart';

part 'transaction_form_route.g.dart';

@TypedGoRoute<TransactionAddRoute>(path: '/transaction/add')
@immutable
class TransactionAddRoute extends GoRouteData with $TransactionAddRoute {
  final String? initialType;

  const TransactionAddRoute({this.initialType});

  @override
  Widget build(BuildContext context, GoRouterState state) {
    TransactionType? type;
    if (initialType == 'INCOME') {
      type = TransactionType.INCOME;
    } else if (initialType == 'EXPENSE') {
      type = TransactionType.EXPENSE;
    } else if (initialType == 'TRANSFER') {
      type = TransactionType.TRANSFER;
    }
    return TransactionFormPage(initialType: type);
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
