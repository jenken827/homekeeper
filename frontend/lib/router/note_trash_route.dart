import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'note_trash_route.g.dart';

@TypedGoRoute<NoteTrashRoute>(path: '/note-trash')
@immutable
class NoteTrashRoute extends GoRouteData with $NoteTrashRoute {
  const NoteTrashRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const NoteTrashPage();
  }
}
