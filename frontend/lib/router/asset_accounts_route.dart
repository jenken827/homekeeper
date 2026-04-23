import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';
import '../pages/pages.dart';

part 'asset_accounts_route.g.dart';

@TypedGoRoute<AssetAccountsRoute>(path: '/asset_accounts')
@immutable
class AssetAccountsRoute extends GoRouteData with $AssetAccountsRoute {
  const AssetAccountsRoute();

  @override
  Widget build(BuildContext context, GoRouterState state) {
    return const AssetAccountsPage();
  }
}
