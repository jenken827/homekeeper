import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'categories_route.g.dart';

@TypedGoRoute<CategoriesRoute>(path: '/categories')
@immutable
class CategoriesRoute extends GoRouteData with $CategoriesRoute {
  const CategoriesRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const CategoriesPage();
  }
}
