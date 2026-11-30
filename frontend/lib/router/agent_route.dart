import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'agent_route.g.dart';

@TypedGoRoute<AgentRoute>(path: '/agent')
@immutable
class AgentRoute extends GoRouteData with $AgentRoute {
  const AgentRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const AgentChatPage();
  }
}
