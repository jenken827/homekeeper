import 'package:go_router/go_router.dart';
import 'home_route.dart' as home;
import 'login_route.dart' as login;
import 'casdoor_config_route.dart' as casdoorconfig;

final GoRouter approuter = GoRouter(
  initialLocation: login.LoginRoute().location,
  routes: <RouteBase>[
    ...login.$appRoutes,
    ...casdoorconfig.$appRoutes,
    ...home.$appRoutes,
  ],
);
