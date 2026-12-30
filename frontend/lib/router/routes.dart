import 'package:go_router/go_router.dart';
import 'home_route.dart' as home;
import 'transactions_route.dart' as transactions;
import 'stats_route.dart' as stats;
import 'settings_route.dart' as settings;
import 'about_route.dart' as about;
import 'assets_route.dart' as assets;
import 'transaction_form_route.dart' as transaction_form;
import 'asset_accounts_route.dart' as asset_accounts;
import 'categories_route.dart' as categories;
import 'tags_route.dart' as tags;
import 'recurring_tasks_route.dart' as recurring_tasks;
import 'deal_route.dart' as deal;
import 'agent_route.dart' as agent;
import 'deal_entry_detail_route.dart' as deal_entry_detail;
import 'login_route.dart' as login;
import 'change_password_route.dart' as change_password;
import 'inventory_route.dart' as inventory;
import 'inventory_detail_route.dart' as inventory_detail;
import 'notes_route.dart' as notes;
import 'note_detail_route.dart' as note_detail;
import 'note_search_route.dart' as note_search;
import 'note_trash_route.dart' as note_trash;
import 'note_calendar_route.dart' as note_calendar;
import 'note_schedule_route.dart' as note_schedule;
import 'location_track_route.dart' as location_track;

final GoRouter approuter = GoRouter(
  initialLocation: login.LoginRoute().location,
  routes: <RouteBase>[
    ...login.$appRoutes,
    ...change_password.$appRoutes,
    ...home.$appRoutes,
    ...transactions.$appRoutes,
    ...stats.$appRoutes,
    ...settings.$appRoutes,
    ...settings.settingsExtraRoutes,
    ...about.$appRoutes,
    ...assets.$appRoutes,
    ...transaction_form.$appRoutes,
    ...asset_accounts.$appRoutes,
    ...categories.$appRoutes,
    ...tags.$appRoutes,
    ...recurring_tasks.$appRoutes,
    ...deal.$appRoutes,
    ...agent.$appRoutes,
    ...deal_entry_detail.$appRoutes,
    ...inventory.$appRoutes,
    ...inventory_detail.$appRoutes,
    ...notes.$appRoutes,
    ...note_search.$appRoutes,
    ...note_trash.$appRoutes,
    ...note_calendar.$appRoutes,
    ...note_schedule.$appRoutes,
    ...location_track.$appRoutes,
    ...note_detail.$appRoutes,
  ],
);
