import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'note_schedule_route.g.dart';

@TypedGoRoute<NoteScheduleRoute>(path: '/note-schedule')
@immutable
class NoteScheduleRoute extends GoRouteData with $NoteScheduleRoute {
  const NoteScheduleRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const NoteSchedulePage();
  }
}
