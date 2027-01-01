import 'package:flutter/foundation.dart';
import 'package:flutter/material.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/hive/hive.dart';
import 'package:homekeeper/hive/hive_paths.dart';
import 'package:get_it/get_it.dart';
import 'package:hive_ce_flutter/hive_ce_flutter.dart';
import 'package:talker_flutter/talker_flutter.dart';

import 'services/attachment_store.dart';
import 'services/services.dart';
import 'widgets/attachment_image.dart';
import 'router/router.dart';
import 'app.dart';

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  _initTalkerLogger();

  // 本地存储子目录沿用改名前的名字，见 hive/hive_paths.dart。
  await Hive.initFlutter(hiveSubDir);

  Hive.registerAdapters();

  final ls = await LocalStorage.instance();
  GetIt.I.registerSingleton<LocalStorage>(ls);

  final sr = ServerRepository();
  GetIt.I.registerSingleton<ServerRepository>(sr);
  final tracker = LocationTracker(ls, sr);
  GetIt.I.registerSingleton<LocationTracker>(tracker);

  final session = SessionManager(
    deleteSession: ls.clearLoginInfo,
    stopLocation: () => tracker.stop(clearPending: true),
    clearAttachments: () async {
      AttachmentCache.instance.clear();
      await AttachmentStore.instance.clear();
    },
  );
  GetIt.I.registerSingleton<SessionManager>(session);

  // 登录信息已过期或不存在时，连同上一会话留下的本地缓存一起清掉。
  if (!ls.isLoggedIn) {
    await session.end();
  }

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
