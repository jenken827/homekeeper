import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'note_detail_route.g.dart';

@TypedGoRoute<NoteDetailRoute>(path: '/notes/:notebookId')
@immutable
class NoteDetailRoute extends GoRouteData with $NoteDetailRoute {
  const NoteDetailRoute({required this.notebookId});
  final int notebookId;

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return NoteDetailPage(notebookId: notebookId);
  }
}
