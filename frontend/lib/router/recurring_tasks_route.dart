import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'recurring_tasks_route.g.dart';

@TypedGoRoute<RecurringTasksRoute>(path: '/recurring_tasks')
@immutable
class RecurringTasksRoute extends GoRouteData with $RecurringTasksRoute {
  const RecurringTasksRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const RecurringTasksPage();
  }
}
