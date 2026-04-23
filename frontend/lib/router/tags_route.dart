import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'tags_route.g.dart';

@TypedGoRoute<TagsRoute>(path: '/tags')
@immutable
class TagsRoute extends GoRouteData with $TagsRoute {
  const TagsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const TagsPage();
  }
}
