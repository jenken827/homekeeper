import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'notes_route.g.dart';

@TypedGoRoute<NotesRoute>(path: '/notes')
@immutable
class NotesRoute extends GoRouteData with $NotesRoute {
  const NotesRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const NotesPage();
  }
}
