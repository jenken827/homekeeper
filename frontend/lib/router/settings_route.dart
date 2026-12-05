import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'settings_route.g.dart';

@TypedGoRoute<SettingsRoute>(
  path: '/settings',
  routes: [
    TypedGoRoute<ThemeRoute>(path: 'theme'),
    TypedGoRoute<LanguageRoute>(path: 'language'),
    TypedGoRoute<FamilyRoute>(path: 'family'),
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
class FamilyRoute extends GoRouteData with $FamilyRoute {
  const FamilyRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const FamilyPage();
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
