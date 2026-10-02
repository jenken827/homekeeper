import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/hive/hive.dart';
import 'package:get_it/get_it.dart';
import 'package:hive_ce_flutter/hive_ce_flutter.dart';
import 'package:talker_flutter/talker_flutter.dart';
import 'services/services.dart';
import 'router/router.dart';
import 'app.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  _initTalkerLogger();

  if (kReleaseMode) {
    await Hive.initFlutter('money-tracker');
  } else {
    await Hive.initFlutter('money-tracker-dev');
  }

  Hive.registerAdapters();

  final ls = await LocalStorage.instance();
  GetIt.I.registerSingleton<LocalStorage>(ls);

  // Web 端：处理 Casdoor 整页跳转登录的回调（地址栏上的 code/state），
  // 原生端为空实现，登录状态在各自的登录流程里就已落盘。
  await handleCasdoorRedirect(ls);

  final sr = ServerRepository();
  GetIt.I.registerSingleton<ServerRepository>(sr);

  // 根据登录状态设置初始路由
  if (ls.isLoggedIn) {
    approuter.go(const TransactionsRoute().location);
  } else {
    approuter.go(const LoginRoute().location);
  }

  runApp(App(serverRepository: sr));
}

void _initTalkerLogger() {
  final talker = TalkerFlutter.init(
    logger: TalkerLogger(
      settings: TalkerLoggerSettings(
        level: kDebugMode ? LogLevel.debug : LogLevel.info,
      ),
      formatter: CustomLoggerFormatter(),
    ),
    settings: TalkerSettings(
      colors: <String, AnsiPen>{TalkerKey.debug: AnsiPen()..magenta()},
    ),
  );
  GetIt.I.registerSingleton<Talker>(talker);
  talker.info('talker init complete');
}
