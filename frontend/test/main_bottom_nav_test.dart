import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';

void main() {
  testWidgets('底部导航包含资金/物品/日程/设置四个入口', (tester) async {
    await tester.pumpWidget(
      MaterialApp(
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        supportedLocales: AppLocalizations.supportedLocales,
        locale: const Locale('zh'),
        home: const Scaffold(
          bottomNavigationBar: MainBottomNav(currentIndex: MainTab.finance),
        ),
      ),
    );

    expect(find.byType(NavigationBar), findsOneWidget);
    expect(find.text('资金'), findsOneWidget);
    expect(find.text('物品'), findsOneWidget);
    expect(find.text('日程'), findsOneWidget);
    expect(find.text('设置'), findsOneWidget);
    expect(find.byType(NavigationDestination), findsNWidgets(4));
  });
}
