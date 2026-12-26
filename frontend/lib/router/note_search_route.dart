import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'note_search_route.g.dart';

@TypedGoRoute<NoteSearchRoute>(path: '/note-search')
@immutable
class NoteSearchRoute extends GoRouteData with $NoteSearchRoute {
  const NoteSearchRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const NoteSearchPage();
  }
}
