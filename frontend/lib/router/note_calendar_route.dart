import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'note_calendar_route.g.dart';

@TypedGoRoute<NoteCalendarRoute>(path: '/note-calendar')
@immutable
class NoteCalendarRoute extends GoRouteData with $NoteCalendarRoute {
  const NoteCalendarRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const NoteCalendarPage();
  }
}
