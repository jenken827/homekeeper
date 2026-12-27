import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../pages/pages.dart';

part 'location_track_route.g.dart';

@TypedGoRoute<LocationTrackRoute>(path: '/location-track')
@immutable
class LocationTrackRoute extends GoRouteData with $LocationTrackRoute {
  const LocationTrackRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const LocationTrackPage();
  }
}
