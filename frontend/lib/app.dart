import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/agent_chat_cubit.dart';
import 'package:get_it/get_it.dart';
import 'services/services.dart';
import 'l10n/l10n.dart';
import 'router/router.dart';

class App extends StatelessWidget {
  const App({super.key, required this.serverRepository});
  final ServerRepository serverRepository;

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
          value: serverRepository,
          // AI 对话的状态挂在应用级：切到别的页面时请求照旧在跑，
          // 回来后还能看到「思考中」和刚回来的回复（以前挂在对话页上，
          // 一离开页面 cubit 就被 dispose，回复回来无处可落）。
          child: BlocProvider<AgentChatCubit>(
            create: (_) => AgentChatCubit(serverRepository),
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
