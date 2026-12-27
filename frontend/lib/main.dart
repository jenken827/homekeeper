import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/hive/hive.dart';
import 'package:get_it/get_it.dart';
import 'package:hive_ce_flutter/hive_ce_flutter.dart';
import 'package:talker_flutter/talker_flutter.dart';
import 'services/services.dart';
import 'router/router.dart';
import 'app.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  _initTalkerLogger();

  // 本地存储目录沿用改名前的名字：换掉等于让所有已安装用户丢登录态与本地对话历史，
  // 目录名不是品牌展示面，不要跟着改名。
  if (kReleaseMode) {
    await Hive.initFlutter('money-tracker');
  } else {
    await Hive.initFlutter('money-tracker-dev');
  }

  Hive.registerAdapters();

  final ls = await LocalStorage.instance();
  GetIt.I.registerSingleton<LocalStorage>(ls);

  final sr = ServerRepository();
  GetIt.I.registerSingleton<ServerRepository>(sr);
  GetIt.I.registerSingleton<LocationTracker>(LocationTracker(ls, sr));

  // 根据登录状态设置初始路由
  if (ls.isLoggedIn) {
    approuter.go(const HomeRoute().location);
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
