import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'borrow_lend_route.g.dart';

@TypedGoRoute<BorrowLendRoute>(path: '/borrow_lend')
@immutable
class BorrowLendRoute extends GoRouteData with $BorrowLendRoute {
  const BorrowLendRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const BorrowLendPage();
  }
}
