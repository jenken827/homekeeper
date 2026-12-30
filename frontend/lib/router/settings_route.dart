import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../pages/pages.dart';

part 'settings_route.g.dart';

/// 不走路由生成器的设置子页（避免只为新增一个页面重跑 build_runner）。
final List<RouteBase> settingsExtraRoutes = <RouteBase>[
  GoRoute(
    path: '/settings/pfm',
    builder: (context, state) => const PfmConnectPage(),
  ),
];

@TypedGoRoute<SettingsRoute>(
  path: '/settings',
  routes: [
    TypedGoRoute<ThemeRoute>(path: 'theme'),
    TypedGoRoute<LanguageRoute>(path: 'language'),
    TypedGoRoute<GroupRoute>(path: 'group'),
  ],
)
@immutable
class SettingsRoute extends GoRouteData with $SettingsRoute {
  const SettingsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const SettingsPage();
  }
}

@immutable
class ThemeRoute extends GoRouteData with $ThemeRoute {
  const ThemeRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const ThemePage();
  }
}

@immutable
class GroupRoute extends GoRouteData with $GroupRoute {
  const GroupRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const GroupPage();
  }
}

@immutable
class LanguageRoute extends GoRouteData with $LanguageRoute {
  const LanguageRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const LanguagePage();
  }
}
