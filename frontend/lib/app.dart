import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/agent_chat_cubit.dart';
import 'package:homekeeper/services/services.dart';

import 'l10n/l10n.dart';
import 'router/router.dart';

class App extends StatefulWidget {
  const App({super.key, required this.serverRepository});
  final ServerRepository serverRepository;

  @override
  State<App> createState() => _AppState();
}

class _AppState extends State<App> with WidgetsBindingObserver {
  late final LocationTracker _tracker;
  late final AgentChatCubit _agentChat;

  @override
  void initState() {
    super.initState();
    _tracker = GetIt.I<LocationTracker>();
    _agentChat = AgentChatCubit(widget.serverRepository);
    GetIt.I<SessionManager>().setChatReset(() async {
      _agentChat.reset();
    });
    WidgetsBinding.instance.addObserver(this);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final ls = GetIt.I<LocalStorage>();
      if (ls.isLoggedIn) {
        unawaited(_tracker.start());
      }
    });
  }

  @override
  void dispose() {
    WidgetsBinding.instance.removeObserver(this);
    unawaited(_agentChat.close());
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    final ls = GetIt.I<LocalStorage>();
    if (state == AppLifecycleState.resumed) {
      if (ls.isLoggedIn) {
        // 回到前台补取一次当前位置；权限框只在首次打开/登录时主动弹。
        unawaited(_tracker.start(requestPermission: false));
      } else {
        unawaited(_tracker.pause());
      }
    } else if (state == AppLifecycleState.paused ||
        state == AppLifecycleState.hidden) {
      unawaited(_tracker.pause());
    }
  }

  @override
  Widget build(BuildContext context) {
    final ls = GetIt.I<LocalStorage>();

    return StreamBuilder(
      stream: ls.settingsBox.watch(),
      builder: (context, snapshot) {
        final tl = ls.themeLanguage;
        final appTheme = AppTheme(themeName: tl.themeName);
        getLogger().info(
          'current theme: ${tl.themeName},current locale: ${tl.locale}',
        );

        return RepositoryProvider.value(
          value: widget.serverRepository,
          // AI 对话的状态挂在应用级：切到别的页面时请求照旧在跑，
          // 回来后还能看到「思考中」和刚回来的回复（以前挂在对话页上，
          // 一离开页面 cubit 就被 dispose，回复回来无处可落）。
          child: BlocProvider<AgentChatCubit>.value(
            value: _agentChat,
            child: MaterialApp.router(
              key: navigatorKey,
              debugShowCheckedModeBanner: false,
              theme: appTheme.light(),
              darkTheme: appTheme.dark(),
              themeMode: tl.themeMode,
              localizationsDelegates: AppLocalizations.localizationsDelegates,
              supportedLocales: AppLocalizations.supportedLocales,
              locale: Locale(tl.locale),
              routerConfig: approuter,
            ),
          ),
        );
      },
    );
  }
}
