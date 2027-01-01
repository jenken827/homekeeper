import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_zh.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations? of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations);
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('zh'),
  ];

  /// No description provided for @appName.
  ///
  /// In zh, this message translates to:
  /// **'生活管家'**
  String get appName;

  /// No description provided for @all.
  ///
  /// In zh, this message translates to:
  /// **'全部'**
  String get all;

  /// No description provided for @close.
  ///
  /// In zh, this message translates to:
  /// **'关闭'**
  String get close;

  /// No description provided for @cancel.
  ///
  /// In zh, this message translates to:
  /// **'取消'**
  String get cancel;

  /// No description provided for @save.
  ///
  /// In zh, this message translates to:
  /// **'保存'**
  String get save;

  /// No description provided for @delete.
  ///
  /// In zh, this message translates to:
  /// **'删除'**
  String get delete;

  /// No description provided for @edit.
  ///
  /// In zh, this message translates to:
  /// **'编辑'**
  String get edit;

  /// No description provided for @confirm.
  ///
  /// In zh, this message translates to:
  /// **'确定'**
  String get confirm;

  /// No description provided for @loading.
  ///
  /// In zh, this message translates to:
  /// **'加载中...'**
  String get loading;

  /// No description provided for @noData.
  ///
  /// In zh, this message translates to:
  /// **'暂无数据'**
  String get noData;

  /// No description provided for @error.
  ///
  /// In zh, this message translates to:
  /// **'错误'**
  String get error;

  /// No description provided for @bottomNavTransactions.
  ///
  /// In zh, this message translates to:
  /// **'流水'**
  String get bottomNavTransactions;

  /// No description provided for @bottomNavHome.
  ///
  /// In zh, this message translates to:
  /// **'首页'**
  String get bottomNavHome;

  /// No description provided for @bottomNavStats.
  ///
  /// In zh, this message translates to:
  /// **'统计'**
  String get bottomNavStats;

  /// No description provided for @bottomNavAssets.
  ///
  /// In zh, this message translates to:
  /// **'资产'**
  String get bottomNavAssets;

  /// No description provided for @bottomNavDeal.
  ///
  /// In zh, this message translates to:
  /// **'往来'**
  String get bottomNavDeal;

  /// No description provided for @bottomNavSettings.
  ///
  /// In zh, this message translates to:
  /// **'设置'**
  String get bottomNavSettings;

  /// No description provided for @settingsTitle.
  ///
  /// In zh, this message translates to:
  /// **'设置'**
  String get settingsTitle;

  /// No description provided for @settingsCategory.
  ///
  /// In zh, this message translates to:
  /// **'分类管理'**
  String get settingsCategory;

  /// No description provided for @settingsTag.
  ///
  /// In zh, this message translates to:
  /// **'标签管理'**
  String get settingsTag;

  /// No description provided for @settingsRecurring.
  ///
  /// In zh, this message translates to:
  /// **'周期性记账'**
  String get settingsRecurring;

  /// No description provided for @settingsTheme.
  ///
  /// In zh, this message translates to:
  /// **'主题'**
  String get settingsTheme;

  /// No description provided for @settingsLanguage.
  ///
  /// In zh, this message translates to:
  /// **'语言'**
  String get settingsLanguage;

  /// No description provided for @settingsAbout.
  ///
  /// In zh, this message translates to:
  /// **'关于'**
  String get settingsAbout;

  /// No description provided for @settingsLogout.
  ///
  /// In zh, this message translates to:
  /// **'退出登录'**
  String get settingsLogout;

  /// No description provided for @settingsLogoutConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确认退出'**
  String get settingsLogoutConfirm;

  /// No description provided for @settingsLogoutMessage.
  ///
  /// In zh, this message translates to:
  /// **'确定要退出登录吗？'**
  String get settingsLogoutMessage;

  /// No description provided for @settingsLogoutSuccess.
  ///
  /// In zh, this message translates to:
  /// **'退出'**
  String get settingsLogoutSuccess;

  /// No description provided for @themeTitle.
  ///
  /// In zh, this message translates to:
  /// **'主题'**
  String get themeTitle;

  /// No description provided for @themeMode.
  ///
  /// In zh, this message translates to:
  /// **'主题模式'**
  String get themeMode;

  /// No description provided for @themeModeLight.
  ///
  /// In zh, this message translates to:
  /// **'浅色'**
  String get themeModeLight;

  /// No description provided for @themeModeDark.
  ///
  /// In zh, this message translates to:
  /// **'深色'**
  String get themeModeDark;

  /// No description provided for @themeModeSystem.
  ///
  /// In zh, this message translates to:
  /// **'跟随系统'**
  String get themeModeSystem;

  /// No description provided for @themeColor.
  ///
  /// In zh, this message translates to:
  /// **'主题颜色'**
  String get themeColor;

  /// No description provided for @themeRandom.
  ///
  /// In zh, this message translates to:
  /// **'随机'**
  String get themeRandom;

  /// No description provided for @themeRandomDesc.
  ///
  /// In zh, this message translates to:
  /// **'每次启动将随机选择主题颜色'**
  String get themeRandomDesc;

  /// No description provided for @languageTitle.
  ///
  /// In zh, this message translates to:
  /// **'语言'**
  String get languageTitle;

  /// No description provided for @languageCurrent.
  ///
  /// In zh, this message translates to:
  /// **'当前语言'**
  String get languageCurrent;

  /// No description provided for @languageChinese.
  ///
  /// In zh, this message translates to:
  /// **'中文'**
  String get languageChinese;

  /// No description provided for @languageEnglish.
  ///
  /// In zh, this message translates to:
  /// **'English'**
  String get languageEnglish;

  /// No description provided for @aboutTitle.
  ///
  /// In zh, this message translates to:
  /// **'关于'**
  String get aboutTitle;

  /// No description provided for @aboutSubtitle.
  ///
  /// In zh, this message translates to:
  /// **'家庭记账 · 物品库存 · 日程管理'**
  String get aboutSubtitle;

  /// No description provided for @aboutVersion.
  ///
  /// In zh, this message translates to:
  /// **'版本号'**
  String get aboutVersion;

  /// No description provided for @aboutDescriptionTitle.
  ///
  /// In zh, this message translates to:
  /// **'生活管家是什么？'**
  String get aboutDescriptionTitle;

  /// No description provided for @aboutDescription.
  ///
  /// In zh, this message translates to:
  /// **'生活管家（Homekeeper）是一款可自托管的家庭生活管家：以记账为核心，同时管理家里的物品库存、临期食品、随手记与日常事务。数据保存在自己的服务器上，Android、iOS、HarmonyOS NEXT、Windows、macOS、Linux 与 Web 共享同一账号。'**
  String get aboutDescription;

  /// No description provided for @aboutSourceGithub.
  ///
  /// In zh, this message translates to:
  /// **'GitHub 源码'**
  String get aboutSourceGithub;

  /// No description provided for @aboutSourceGitcode.
  ///
  /// In zh, this message translates to:
  /// **'GitCode 源码'**
  String get aboutSourceGitcode;

  /// No description provided for @aboutOpenSourceFailed.
  ///
  /// In zh, this message translates to:
  /// **'无法打开链接'**
  String get aboutOpenSourceFailed;

  /// No description provided for @transactionTitle.
  ///
  /// In zh, this message translates to:
  /// **'交易流水'**
  String get transactionTitle;

  /// No description provided for @transactionAdd.
  ///
  /// In zh, this message translates to:
  /// **'记一笔'**
  String get transactionAdd;

  /// No description provided for @transactionEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑交易'**
  String get transactionEdit;

  /// No description provided for @transactionTypeExpense.
  ///
  /// In zh, this message translates to:
  /// **'支出'**
  String get transactionTypeExpense;

  /// No description provided for @transactionTypeIncome.
  ///
  /// In zh, this message translates to:
  /// **'收入'**
  String get transactionTypeIncome;

  /// No description provided for @transactionTypeTransfer.
  ///
  /// In zh, this message translates to:
  /// **'转账'**
  String get transactionTypeTransfer;

  /// No description provided for @transactionAmount.
  ///
  /// In zh, this message translates to:
  /// **'金额'**
  String get transactionAmount;

  /// No description provided for @transactionAccount.
  ///
  /// In zh, this message translates to:
  /// **'资产账户'**
  String get transactionAccount;

  /// No description provided for @transactionFromAccount.
  ///
  /// In zh, this message translates to:
  /// **'转出账户'**
  String get transactionFromAccount;

  /// No description provided for @transactionToAccount.
  ///
  /// In zh, this message translates to:
  /// **'转入账户'**
  String get transactionToAccount;

  /// No description provided for @transactionCategory.
  ///
  /// In zh, this message translates to:
  /// **'分类'**
  String get transactionCategory;

  /// No description provided for @transactionTag.
  ///
  /// In zh, this message translates to:
  /// **'标签'**
  String get transactionTag;

  /// No description provided for @transactionDate.
  ///
  /// In zh, this message translates to:
  /// **'日期'**
  String get transactionDate;

  /// No description provided for @transactionNote.
  ///
  /// In zh, this message translates to:
  /// **'备注'**
  String get transactionNote;

  /// No description provided for @transactionNoData.
  ///
  /// In zh, this message translates to:
  /// **'暂无交易记录'**
  String get transactionNoData;

  /// No description provided for @transactionRetry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get transactionRetry;

  /// No description provided for @transactionDeleteConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确认删除'**
  String get transactionDeleteConfirm;

  /// No description provided for @transactionDeleteMessage.
  ///
  /// In zh, this message translates to:
  /// **'确定要删除这条交易记录吗？'**
  String get transactionDeleteMessage;

  /// No description provided for @transactionCopyAndEdit.
  ///
  /// In zh, this message translates to:
  /// **'复制并修改'**
  String get transactionCopyAndEdit;

  /// No description provided for @transactionSelectCategory.
  ///
  /// In zh, this message translates to:
  /// **'请选择分类'**
  String get transactionSelectCategory;

  /// No description provided for @transactionSelectAccount.
  ///
  /// In zh, this message translates to:
  /// **'请选择资产账户'**
  String get transactionSelectAccount;

  /// No description provided for @transactionSelectTransferAccount.
  ///
  /// In zh, this message translates to:
  /// **'请选择转入账户'**
  String get transactionSelectTransferAccount;

  /// No description provided for @transactionSameAccountError.
  ///
  /// In zh, this message translates to:
  /// **'转出和转入账户不能相同'**
  String get transactionSameAccountError;

  /// No description provided for @transactionEnterAmount.
  ///
  /// In zh, this message translates to:
  /// **'请输入金额'**
  String get transactionEnterAmount;

  /// No description provided for @transactionTransfer.
  ///
  /// In zh, this message translates to:
  /// **'转账'**
  String get transactionTransfer;

  /// No description provided for @transactionUnspecified.
  ///
  /// In zh, this message translates to:
  /// **'未分类'**
  String get transactionUnspecified;

  /// No description provided for @statsTitle.
  ///
  /// In zh, this message translates to:
  /// **'统计'**
  String get statsTitle;

  /// No description provided for @statsPeriodMonthly.
  ///
  /// In zh, this message translates to:
  /// **'按月/年'**
  String get statsPeriodMonthly;

  /// No description provided for @statsPeriodCustom.
  ///
  /// In zh, this message translates to:
  /// **'自定义区间'**
  String get statsPeriodCustom;

  /// No description provided for @statsMonth.
  ///
  /// In zh, this message translates to:
  /// **'月'**
  String get statsMonth;

  /// No description provided for @statsYear.
  ///
  /// In zh, this message translates to:
  /// **'年'**
  String get statsYear;

  /// No description provided for @statsTrendTitle.
  ///
  /// In zh, this message translates to:
  /// **'收支趋势'**
  String get statsTrendTitle;

  /// No description provided for @statsTrendByDay.
  ///
  /// In zh, this message translates to:
  /// **'按天'**
  String get statsTrendByDay;

  /// No description provided for @statsTrendByMonth.
  ///
  /// In zh, this message translates to:
  /// **'按月'**
  String get statsTrendByMonth;

  /// No description provided for @statsIncome.
  ///
  /// In zh, this message translates to:
  /// **'收入'**
  String get statsIncome;

  /// No description provided for @statsExpense.
  ///
  /// In zh, this message translates to:
  /// **'支出'**
  String get statsExpense;

  /// No description provided for @statsBalance.
  ///
  /// In zh, this message translates to:
  /// **'结余'**
  String get statsBalance;

  /// No description provided for @statsCategoryStats.
  ///
  /// In zh, this message translates to:
  /// **'分类统计'**
  String get statsCategoryStats;

  /// No description provided for @statsAccountExpense.
  ///
  /// In zh, this message translates to:
  /// **'账户支出分布'**
  String get statsAccountExpense;

  /// No description provided for @statsAccountIncome.
  ///
  /// In zh, this message translates to:
  /// **'账户收入分布'**
  String get statsAccountIncome;

  /// No description provided for @statsTagExpense.
  ///
  /// In zh, this message translates to:
  /// **'标签支出统计'**
  String get statsTagExpense;

  /// No description provided for @statsTagIncome.
  ///
  /// In zh, this message translates to:
  /// **'标签收入统计'**
  String get statsTagIncome;

  /// No description provided for @assetTitle.
  ///
  /// In zh, this message translates to:
  /// **'资产'**
  String get assetTitle;

  /// No description provided for @assetTotalAssets.
  ///
  /// In zh, this message translates to:
  /// **'总资产'**
  String get assetTotalAssets;

  /// No description provided for @assetTotalIncome.
  ///
  /// In zh, this message translates to:
  /// **'总收入'**
  String get assetTotalIncome;

  /// No description provided for @assetTotalExpense.
  ///
  /// In zh, this message translates to:
  /// **'总支出'**
  String get assetTotalExpense;

  /// No description provided for @assetAdd.
  ///
  /// In zh, this message translates to:
  /// **'添加账户'**
  String get assetAdd;

  /// No description provided for @assetEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑账户'**
  String get assetEdit;

  /// No description provided for @assetName.
  ///
  /// In zh, this message translates to:
  /// **'账户名称'**
  String get assetName;

  /// No description provided for @assetBalance.
  ///
  /// In zh, this message translates to:
  /// **'当前余额'**
  String get assetBalance;

  /// No description provided for @assetNote.
  ///
  /// In zh, this message translates to:
  /// **'备注'**
  String get assetNote;

  /// No description provided for @assetIcon.
  ///
  /// In zh, this message translates to:
  /// **'图标'**
  String get assetIcon;

  /// No description provided for @assetColor.
  ///
  /// In zh, this message translates to:
  /// **'颜色'**
  String get assetColor;

  /// No description provided for @accountType.
  ///
  /// In zh, this message translates to:
  /// **'账户类型'**
  String get accountType;

  /// No description provided for @accountTypeNormal.
  ///
  /// In zh, this message translates to:
  /// **'普通账户'**
  String get accountTypeNormal;

  /// No description provided for @accountTypeDeal.
  ///
  /// In zh, this message translates to:
  /// **'往来账户（先用后付）'**
  String get accountTypeDeal;

  /// No description provided for @assetsGroupAssets.
  ///
  /// In zh, this message translates to:
  /// **'资产'**
  String get assetsGroupAssets;

  /// No description provided for @assetsGroupLiabilities.
  ///
  /// In zh, this message translates to:
  /// **'负债'**
  String get assetsGroupLiabilities;

  /// No description provided for @assetsNet.
  ///
  /// In zh, this message translates to:
  /// **'净资产'**
  String get assetsNet;

  /// No description provided for @dealTitle.
  ///
  /// In zh, this message translates to:
  /// **'往来'**
  String get dealTitle;

  /// No description provided for @dealAdd.
  ///
  /// In zh, this message translates to:
  /// **'新增往来'**
  String get dealAdd;

  /// No description provided for @dealEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑往来'**
  String get dealEdit;

  /// No description provided for @dealDirection.
  ///
  /// In zh, this message translates to:
  /// **'方向'**
  String get dealDirection;

  /// No description provided for @dealReceivable.
  ///
  /// In zh, this message translates to:
  /// **'应收（别人欠我）'**
  String get dealReceivable;

  /// No description provided for @dealPayable.
  ///
  /// In zh, this message translates to:
  /// **'应付（我欠别人）'**
  String get dealPayable;

  /// No description provided for @dealReceivableShort.
  ///
  /// In zh, this message translates to:
  /// **'应收'**
  String get dealReceivableShort;

  /// No description provided for @dealPayableShort.
  ///
  /// In zh, this message translates to:
  /// **'应付'**
  String get dealPayableShort;

  /// No description provided for @dealKind.
  ///
  /// In zh, this message translates to:
  /// **'场景'**
  String get dealKind;

  /// No description provided for @dealKindLoan.
  ///
  /// In zh, this message translates to:
  /// **'借贷'**
  String get dealKindLoan;

  /// No description provided for @dealKindAdvance.
  ///
  /// In zh, this message translates to:
  /// **'垫付报销'**
  String get dealKindAdvance;

  /// No description provided for @dealKindPayLater.
  ///
  /// In zh, this message translates to:
  /// **'先用后付'**
  String get dealKindPayLater;

  /// No description provided for @dealKindOther.
  ///
  /// In zh, this message translates to:
  /// **'其他'**
  String get dealKindOther;

  /// No description provided for @dealCounterparty.
  ///
  /// In zh, this message translates to:
  /// **'对方'**
  String get dealCounterparty;

  /// No description provided for @dealAmount.
  ///
  /// In zh, this message translates to:
  /// **'金额'**
  String get dealAmount;

  /// No description provided for @dealEntryAccount.
  ///
  /// In zh, this message translates to:
  /// **'往来账户'**
  String get dealEntryAccount;

  /// No description provided for @dealSettledHint.
  ///
  /// In zh, this message translates to:
  /// **'已被结算核销'**
  String get dealSettledHint;

  /// No description provided for @dealSettledAccountLocked.
  ///
  /// In zh, this message translates to:
  /// **'该事项已被结算核销，往来账户不可修改；如需调整请删除后重建'**
  String get dealSettledAccountLocked;

  /// No description provided for @dealAccount.
  ///
  /// In zh, this message translates to:
  /// **'账户'**
  String get dealAccount;

  /// No description provided for @dealDate.
  ///
  /// In zh, this message translates to:
  /// **'发生日期'**
  String get dealDate;

  /// No description provided for @dealDueDate.
  ///
  /// In zh, this message translates to:
  /// **'约定结清日'**
  String get dealDueDate;

  /// No description provided for @dealNote.
  ///
  /// In zh, this message translates to:
  /// **'备注'**
  String get dealNote;

  /// No description provided for @dealRemaining.
  ///
  /// In zh, this message translates to:
  /// **'剩余'**
  String get dealRemaining;

  /// No description provided for @dealAllocated.
  ///
  /// In zh, this message translates to:
  /// **'已分配'**
  String get dealAllocated;

  /// No description provided for @dealUnallocated.
  ///
  /// In zh, this message translates to:
  /// **'待分配'**
  String get dealUnallocated;

  /// No description provided for @dealStatusOpen.
  ///
  /// In zh, this message translates to:
  /// **'未结清'**
  String get dealStatusOpen;

  /// No description provided for @dealStatusPartial.
  ///
  /// In zh, this message translates to:
  /// **'部分结清'**
  String get dealStatusPartial;

  /// No description provided for @dealStatusSettled.
  ///
  /// In zh, this message translates to:
  /// **'已结清'**
  String get dealStatusSettled;

  /// No description provided for @dealOverdue.
  ///
  /// In zh, this message translates to:
  /// **'已逾期'**
  String get dealOverdue;

  /// No description provided for @dealAgeDays.
  ///
  /// In zh, this message translates to:
  /// **'已挂 {days} 天'**
  String dealAgeDays(int days);

  /// No description provided for @dealMergeSettle.
  ///
  /// In zh, this message translates to:
  /// **'合并结算'**
  String get dealMergeSettle;

  /// No description provided for @dealShowSettled.
  ///
  /// In zh, this message translates to:
  /// **'显示已结清'**
  String get dealShowSettled;

  /// No description provided for @dealGroupCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 笔 · {open} 笔未结清'**
  String dealGroupCount(int count, int open);

  /// No description provided for @dealSettlementAmount.
  ///
  /// In zh, this message translates to:
  /// **'结算金额'**
  String get dealSettlementAmount;

  /// No description provided for @dealSettlementFee.
  ///
  /// In zh, this message translates to:
  /// **'其中利息/手续费'**
  String get dealSettlementFee;

  /// No description provided for @dealAutoFifo.
  ///
  /// In zh, this message translates to:
  /// **'自动核销（最早优先）'**
  String get dealAutoFifo;

  /// No description provided for @dealAutoFifoHint.
  ///
  /// In zh, this message translates to:
  /// **'按发生日期从早到晚自动冲抵，无需逐条填写'**
  String get dealAutoFifoHint;

  /// No description provided for @dealManualAllocate.
  ///
  /// In zh, this message translates to:
  /// **'手动指定'**
  String get dealManualAllocate;

  /// No description provided for @dealSettlementDetail.
  ///
  /// In zh, this message translates to:
  /// **'逐条核销'**
  String get dealSettlementDetail;

  /// No description provided for @dealAllocateAll.
  ///
  /// In zh, this message translates to:
  /// **'全部核销'**
  String get dealAllocateAll;

  /// No description provided for @dealDetailTitle.
  ///
  /// In zh, this message translates to:
  /// **'往来详情'**
  String get dealDetailTitle;

  /// No description provided for @dealNoSettlementYet.
  ///
  /// In zh, this message translates to:
  /// **'还没有还款记录'**
  String get dealNoSettlementYet;

  /// No description provided for @dealSettle.
  ///
  /// In zh, this message translates to:
  /// **'结算'**
  String get dealSettle;

  /// No description provided for @dealSettlementTitle.
  ///
  /// In zh, this message translates to:
  /// **'结算核销'**
  String get dealSettlementTitle;

  /// No description provided for @dealSettlementCategory.
  ///
  /// In zh, this message translates to:
  /// **'交易分类'**
  String get dealSettlementCategory;

  /// No description provided for @dealSettlementCategoryHint.
  ///
  /// In zh, this message translates to:
  /// **'给自动生成的本金/利息流水指定分类，方便在流水里辨认（往来本金不计入收支统计）'**
  String get dealSettlementCategoryHint;

  /// No description provided for @dealSettleAccount.
  ///
  /// In zh, this message translates to:
  /// **'结算账户'**
  String get dealSettleAccount;

  /// No description provided for @dealTransferAccount.
  ///
  /// In zh, this message translates to:
  /// **'还款账户（先用后付）'**
  String get dealTransferAccount;

  /// No description provided for @dealFee.
  ///
  /// In zh, this message translates to:
  /// **'利息/手续费'**
  String get dealFee;

  /// No description provided for @dealAll.
  ///
  /// In zh, this message translates to:
  /// **'全部'**
  String get dealAll;

  /// No description provided for @dealSettlementHistory.
  ///
  /// In zh, this message translates to:
  /// **'结算记录'**
  String get dealSettlementHistory;

  /// No description provided for @dealDeleteEntrySettledHint.
  ///
  /// In zh, this message translates to:
  /// **'该事项已被结算核销：删除后会先把它从结算单里解绑，再自动重新核销那张结算单（结算金额不变，核销额度会让给其他未结清事项）。'**
  String get dealDeleteEntrySettledHint;

  /// No description provided for @dealDeleteEntryHint.
  ///
  /// In zh, this message translates to:
  /// **'删除后该往来事项与它的发生交易都会消失；已结算的需先删除结算记录'**
  String get dealDeleteEntryHint;

  /// No description provided for @dealDeleteSettlementHint.
  ///
  /// In zh, this message translates to:
  /// **'删除后会撤销本次结算与关联交易，相关事项重新变为未结清'**
  String get dealDeleteSettlementHint;

  /// No description provided for @dealSummaryReceivable.
  ///
  /// In zh, this message translates to:
  /// **'应收合计'**
  String get dealSummaryReceivable;

  /// No description provided for @dealSummaryPayable.
  ///
  /// In zh, this message translates to:
  /// **'应付合计'**
  String get dealSummaryPayable;

  /// No description provided for @dealOpenCount.
  ///
  /// In zh, this message translates to:
  /// **'未结清'**
  String get dealOpenCount;

  /// No description provided for @dealOverdueCount.
  ///
  /// In zh, this message translates to:
  /// **'逾期'**
  String get dealOverdueCount;

  /// No description provided for @more.
  ///
  /// In zh, this message translates to:
  /// **'更多'**
  String get more;

  /// No description provided for @categoryTitle.
  ///
  /// In zh, this message translates to:
  /// **'分类管理'**
  String get categoryTitle;

  /// No description provided for @categoryAdd.
  ///
  /// In zh, this message translates to:
  /// **'添加分类'**
  String get categoryAdd;

  /// No description provided for @categoryEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑分类'**
  String get categoryEdit;

  /// No description provided for @categoryName.
  ///
  /// In zh, this message translates to:
  /// **'分类名称'**
  String get categoryName;

  /// No description provided for @categoryIcon.
  ///
  /// In zh, this message translates to:
  /// **'图标'**
  String get categoryIcon;

  /// No description provided for @categoryColor.
  ///
  /// In zh, this message translates to:
  /// **'颜色'**
  String get categoryColor;

  /// No description provided for @tagTitle.
  ///
  /// In zh, this message translates to:
  /// **'标签管理'**
  String get tagTitle;

  /// No description provided for @tagAdd.
  ///
  /// In zh, this message translates to:
  /// **'添加标签'**
  String get tagAdd;

  /// No description provided for @tagEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑标签'**
  String get tagEdit;

  /// No description provided for @tagName.
  ///
  /// In zh, this message translates to:
  /// **'标签名称'**
  String get tagName;

  /// No description provided for @tagColor.
  ///
  /// In zh, this message translates to:
  /// **'颜色'**
  String get tagColor;

  /// No description provided for @tagUsageCount.
  ///
  /// In zh, this message translates to:
  /// **'使用次数'**
  String get tagUsageCount;

  /// No description provided for @tagDeleteHint.
  ///
  /// In zh, this message translates to:
  /// **'删除后，使用该标签的流水会失去这个标签（流水本身保留）'**
  String get tagDeleteHint;

  /// No description provided for @categoryDeleteHint.
  ///
  /// In zh, this message translates to:
  /// **'删除后，该分类下的流水与周期性记账会变成「未分类」'**
  String get categoryDeleteHint;

  /// No description provided for @recurringTitle.
  ///
  /// In zh, this message translates to:
  /// **'周期性记账'**
  String get recurringTitle;

  /// No description provided for @recurringAdd.
  ///
  /// In zh, this message translates to:
  /// **'添加周期性记账'**
  String get recurringAdd;

  /// No description provided for @recurringEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑周期性记账'**
  String get recurringEdit;

  /// No description provided for @recurringName.
  ///
  /// In zh, this message translates to:
  /// **'名称'**
  String get recurringName;

  /// No description provided for @recurringAmount.
  ///
  /// In zh, this message translates to:
  /// **'金额'**
  String get recurringAmount;

  /// No description provided for @recurringType.
  ///
  /// In zh, this message translates to:
  /// **'类型'**
  String get recurringType;

  /// No description provided for @recurringCategory.
  ///
  /// In zh, this message translates to:
  /// **'分类'**
  String get recurringCategory;

  /// No description provided for @recurringAccount.
  ///
  /// In zh, this message translates to:
  /// **'资产账户'**
  String get recurringAccount;

  /// No description provided for @recurringCron.
  ///
  /// In zh, this message translates to:
  /// **'执行周期'**
  String get recurringCron;

  /// No description provided for @recurringWeekday.
  ///
  /// In zh, this message translates to:
  /// **'星期'**
  String get recurringWeekday;

  /// No description provided for @recurringMonthDay.
  ///
  /// In zh, this message translates to:
  /// **'每月几号'**
  String get recurringMonthDay;

  /// No description provided for @recurringTime.
  ///
  /// In zh, this message translates to:
  /// **'执行时间'**
  String get recurringTime;

  /// No description provided for @recurringEnabled.
  ///
  /// In zh, this message translates to:
  /// **'启用'**
  String get recurringEnabled;

  /// No description provided for @recurringRunNow.
  ///
  /// In zh, this message translates to:
  /// **'立即执行'**
  String get recurringRunNow;

  /// No description provided for @recurringCronDaily.
  ///
  /// In zh, this message translates to:
  /// **'每天 {time}'**
  String recurringCronDaily(String time);

  /// No description provided for @recurringCronWeekly.
  ///
  /// In zh, this message translates to:
  /// **'每周{weekday} {time}'**
  String recurringCronWeekly(String weekday, String time);

  /// No description provided for @recurringCronMonthly.
  ///
  /// In zh, this message translates to:
  /// **'每月{day}日 {time}'**
  String recurringCronMonthly(int day, String time);

  /// No description provided for @recurringPeriodDaily.
  ///
  /// In zh, this message translates to:
  /// **'每天'**
  String get recurringPeriodDaily;

  /// No description provided for @recurringPeriodWeekly.
  ///
  /// In zh, this message translates to:
  /// **'每周'**
  String get recurringPeriodWeekly;

  /// No description provided for @recurringPeriodMonthly.
  ///
  /// In zh, this message translates to:
  /// **'每月'**
  String get recurringPeriodMonthly;

  /// No description provided for @loginWelcome.
  ///
  /// In zh, this message translates to:
  /// **'欢迎'**
  String get loginWelcome;

  /// No description provided for @loginSubtitle.
  ///
  /// In zh, this message translates to:
  /// **'登录以继续'**
  String get loginSubtitle;

  /// No description provided for @loginButton.
  ///
  /// In zh, this message translates to:
  /// **'登录'**
  String get loginButton;

  /// No description provided for @loginSigningIn.
  ///
  /// In zh, this message translates to:
  /// **'登录中...'**
  String get loginSigningIn;

  /// No description provided for @loginFailed.
  ///
  /// In zh, this message translates to:
  /// **'登录失败: {error}'**
  String loginFailed(String error);

  /// No description provided for @loginServerNotSet.
  ///
  /// In zh, this message translates to:
  /// **'未设置'**
  String get loginServerNotSet;

  /// No description provided for @loginServerLabel.
  ///
  /// In zh, this message translates to:
  /// **'服务器地址：{url}'**
  String loginServerLabel(String url);

  /// No description provided for @serverConfigTitle.
  ///
  /// In zh, this message translates to:
  /// **'设置后端 API 服务器'**
  String get serverConfigTitle;

  /// No description provided for @serverConfigHint.
  ///
  /// In zh, this message translates to:
  /// **'请输入 API 服务器地址'**
  String get serverConfigHint;

  /// No description provided for @serverConfigSaved.
  ///
  /// In zh, this message translates to:
  /// **'服务器地址已保存'**
  String get serverConfigSaved;

  /// No description provided for @quickAdd.
  ///
  /// In zh, this message translates to:
  /// **'新增'**
  String get quickAdd;

  /// No description provided for @quickAddAccount.
  ///
  /// In zh, this message translates to:
  /// **'快速添加账户'**
  String get quickAddAccount;

  /// No description provided for @quickAddCategory.
  ///
  /// In zh, this message translates to:
  /// **'快速添加分类'**
  String get quickAddCategory;

  /// No description provided for @quickAddTag.
  ///
  /// In zh, this message translates to:
  /// **'快速添加标签'**
  String get quickAddTag;

  /// No description provided for @accountName.
  ///
  /// In zh, this message translates to:
  /// **'账户名称'**
  String get accountName;

  /// No description provided for @accountBalance.
  ///
  /// In zh, this message translates to:
  /// **'当前余额'**
  String get accountBalance;

  /// No description provided for @selectIcon.
  ///
  /// In zh, this message translates to:
  /// **'选择图标'**
  String get selectIcon;

  /// No description provided for @selectColor.
  ///
  /// In zh, this message translates to:
  /// **'选择颜色'**
  String get selectColor;

  /// No description provided for @loginUsername.
  ///
  /// In zh, this message translates to:
  /// **'用户名'**
  String get loginUsername;

  /// No description provided for @loginPassword.
  ///
  /// In zh, this message translates to:
  /// **'密码'**
  String get loginPassword;

  /// No description provided for @loginUsernameRequired.
  ///
  /// In zh, this message translates to:
  /// **'请输入用户名'**
  String get loginUsernameRequired;

  /// No description provided for @loginPasswordRequired.
  ///
  /// In zh, this message translates to:
  /// **'请输入密码'**
  String get loginPasswordRequired;

  /// No description provided for @loginAccountHint.
  ///
  /// In zh, this message translates to:
  /// **'账号由管理员通过命令行创建，暂不支持自助注册'**
  String get loginAccountHint;

  /// No description provided for @loginServerRequired.
  ///
  /// In zh, this message translates to:
  /// **'请先设置 API 服务器地址'**
  String get loginServerRequired;

  /// No description provided for @settingsChangePassword.
  ///
  /// In zh, this message translates to:
  /// **'修改密码'**
  String get settingsChangePassword;

  /// No description provided for @changePasswordTitle.
  ///
  /// In zh, this message translates to:
  /// **'修改密码'**
  String get changePasswordTitle;

  /// No description provided for @changePasswordOld.
  ///
  /// In zh, this message translates to:
  /// **'当前密码'**
  String get changePasswordOld;

  /// No description provided for @changePasswordNew.
  ///
  /// In zh, this message translates to:
  /// **'新密码'**
  String get changePasswordNew;

  /// No description provided for @changePasswordConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确认新密码'**
  String get changePasswordConfirm;

  /// No description provided for @changePasswordOldRequired.
  ///
  /// In zh, this message translates to:
  /// **'请输入当前密码'**
  String get changePasswordOldRequired;

  /// No description provided for @changePasswordNewRequired.
  ///
  /// In zh, this message translates to:
  /// **'请输入新密码'**
  String get changePasswordNewRequired;

  /// No description provided for @changePasswordMinLength.
  ///
  /// In zh, this message translates to:
  /// **'密码至少 6 位'**
  String get changePasswordMinLength;

  /// No description provided for @changePasswordSameAsOld.
  ///
  /// In zh, this message translates to:
  /// **'新密码不能与当前密码相同'**
  String get changePasswordSameAsOld;

  /// No description provided for @changePasswordMismatch.
  ///
  /// In zh, this message translates to:
  /// **'两次输入的密码不一致'**
  String get changePasswordMismatch;

  /// No description provided for @changePasswordSuccess.
  ///
  /// In zh, this message translates to:
  /// **'密码已修改，其它设备需重新登录'**
  String get changePasswordSuccess;

  /// No description provided for @changePasswordFailed.
  ///
  /// In zh, this message translates to:
  /// **'修改失败: {error}'**
  String changePasswordFailed(String error);

  /// No description provided for @aiTitle.
  ///
  /// In zh, this message translates to:
  /// **'AI 助手'**
  String get aiTitle;

  /// No description provided for @aiEmptyTitle.
  ///
  /// In zh, this message translates to:
  /// **'用一句话记账'**
  String get aiEmptyTitle;

  /// No description provided for @aiEmptyHint.
  ///
  /// In zh, this message translates to:
  /// **'支持文字、语音、图片（小票 / 支付截图）；自动识别是记账、转账还是新建账户。'**
  String get aiEmptyHint;

  /// No description provided for @aiInputHint.
  ///
  /// In zh, this message translates to:
  /// **'说一句话，例如：昨天用微信吃饭 58'**
  String get aiInputHint;

  /// No description provided for @aiSend.
  ///
  /// In zh, this message translates to:
  /// **'发送'**
  String get aiSend;

  /// No description provided for @aiThinking.
  ///
  /// In zh, this message translates to:
  /// **'AI 正在处理…'**
  String get aiThinking;

  /// No description provided for @aiNotConfigured.
  ///
  /// In zh, this message translates to:
  /// **'还没有配置 AI 模型'**
  String get aiNotConfigured;

  /// No description provided for @aiNotConfiguredHint.
  ///
  /// In zh, this message translates to:
  /// **'服务端还没配好模型（config.yaml 的 agent 段），配好后回来即可对话。'**
  String get aiNotConfiguredHint;

  /// No description provided for @aiConfigServerManaged.
  ///
  /// In zh, this message translates to:
  /// **'模型配置由服务端 config.yaml 的 agent 段统一维护（所有账号共用），这里只能看。'**
  String get aiConfigServerManaged;

  /// No description provided for @aiViewConfig.
  ///
  /// In zh, this message translates to:
  /// **'查看配置'**
  String get aiViewConfig;

  /// No description provided for @aiConfigure.
  ///
  /// In zh, this message translates to:
  /// **'去配置'**
  String get aiConfigure;

  /// No description provided for @aiSettingsTitle.
  ///
  /// In zh, this message translates to:
  /// **'AI 模型设置'**
  String get aiSettingsTitle;

  /// No description provided for @aiProvider.
  ///
  /// In zh, this message translates to:
  /// **'提供商'**
  String get aiProvider;

  /// No description provided for @aiBaseUrl.
  ///
  /// In zh, this message translates to:
  /// **'接口地址'**
  String get aiBaseUrl;

  /// No description provided for @aiBaseUrlHint.
  ///
  /// In zh, this message translates to:
  /// **'选择提供商后自动填充，可覆盖'**
  String get aiBaseUrlHint;

  /// No description provided for @aiModel.
  ///
  /// In zh, this message translates to:
  /// **'主模型'**
  String get aiModel;

  /// No description provided for @aiModelHint.
  ///
  /// In zh, this message translates to:
  /// **'如 deepseek-chat'**
  String get aiModelHint;

  /// No description provided for @aiApiKey.
  ///
  /// In zh, this message translates to:
  /// **'API Key'**
  String get aiApiKey;

  /// No description provided for @aiApiKeyHint.
  ///
  /// In zh, this message translates to:
  /// **'只写不读；留空表示不修改'**
  String get aiApiKeyHint;

  /// No description provided for @aiAsrModel.
  ///
  /// In zh, this message translates to:
  /// **'语音识别模型'**
  String get aiAsrModel;

  /// No description provided for @aiAsrOff.
  ///
  /// In zh, this message translates to:
  /// **'不启用语音'**
  String get aiAsrOff;

  /// No description provided for @aiVision.
  ///
  /// In zh, this message translates to:
  /// **'允许图片理解（小票 / 支付截图）'**
  String get aiVision;

  /// No description provided for @aiAutoModel.
  ///
  /// In zh, this message translates to:
  /// **'自动选择模型'**
  String get aiAutoModel;

  /// No description provided for @aiAutoModelHint.
  ///
  /// In zh, this message translates to:
  /// **'用主模型分析模型列表，按任务分层：意图路由、实体对齐、常规执行、兜底'**
  String get aiAutoModelHint;

  /// No description provided for @aiPlanTitle.
  ///
  /// In zh, this message translates to:
  /// **'自动分工'**
  String get aiPlanTitle;

  /// No description provided for @aiAnalyzeModels.
  ///
  /// In zh, this message translates to:
  /// **'重新分析模型'**
  String get aiAnalyzeModels;

  /// No description provided for @aiAnalyzing.
  ///
  /// In zh, this message translates to:
  /// **'正在用主模型分析模型列表…'**
  String get aiAnalyzing;

  /// No description provided for @aiMaxRounds.
  ///
  /// In zh, this message translates to:
  /// **'最多工具轮次'**
  String get aiMaxRounds;

  /// No description provided for @aiTimeout.
  ///
  /// In zh, this message translates to:
  /// **'超时（秒）'**
  String get aiTimeout;

  /// No description provided for @aiSave.
  ///
  /// In zh, this message translates to:
  /// **'保存'**
  String get aiSave;

  /// No description provided for @aiSaved.
  ///
  /// In zh, this message translates to:
  /// **'已保存'**
  String get aiSaved;

  /// No description provided for @aiClearKey.
  ///
  /// In zh, this message translates to:
  /// **'清除已保存的密钥'**
  String get aiClearKey;

  /// No description provided for @aiRecording.
  ///
  /// In zh, this message translates to:
  /// **'正在录音'**
  String get aiRecording;

  /// No description provided for @aiTapToStop.
  ///
  /// In zh, this message translates to:
  /// **'点击停止'**
  String get aiTapToStop;

  /// No description provided for @aiTranscribing.
  ///
  /// In zh, this message translates to:
  /// **'正在识别语音…'**
  String get aiTranscribing;

  /// No description provided for @aiRecordingTooShort.
  ///
  /// In zh, this message translates to:
  /// **'录音太短，请再说一次'**
  String get aiRecordingTooShort;

  /// No description provided for @aiMicPermission.
  ///
  /// In zh, this message translates to:
  /// **'无法使用麦克风，请检查系统权限'**
  String get aiMicPermission;

  /// No description provided for @aiAttachImage.
  ///
  /// In zh, this message translates to:
  /// **'图片'**
  String get aiAttachImage;

  /// No description provided for @aiCamera.
  ///
  /// In zh, this message translates to:
  /// **'拍照'**
  String get aiCamera;

  /// No description provided for @aiGallery.
  ///
  /// In zh, this message translates to:
  /// **'从相册选择'**
  String get aiGallery;

  /// No description provided for @aiRemoveImage.
  ///
  /// In zh, this message translates to:
  /// **'移除图片'**
  String get aiRemoveImage;

  /// No description provided for @aiImageTooLarge.
  ///
  /// In zh, this message translates to:
  /// **'图片太大，请换一张'**
  String get aiImageTooLarge;

  /// No description provided for @aiClearChat.
  ///
  /// In zh, this message translates to:
  /// **'清空对话'**
  String get aiClearChat;

  /// No description provided for @aiClearChatConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确定清空当前对话？'**
  String get aiClearChatConfirm;

  /// No description provided for @aiVoiceUnsupported.
  ///
  /// In zh, this message translates to:
  /// **'当前提供商不支持语音识别，请在设置里换一个模型'**
  String get aiVoiceUnsupported;

  /// No description provided for @aiNeedModel.
  ///
  /// In zh, this message translates to:
  /// **'请先配置 AI 模型'**
  String get aiNeedModel;

  /// No description provided for @aiToolSteps.
  ///
  /// In zh, this message translates to:
  /// **'本轮调用了'**
  String get aiToolSteps;

  /// No description provided for @aiAutoRoute.
  ///
  /// In zh, this message translates to:
  /// **'自动选模'**
  String get aiAutoRoute;

  /// No description provided for @aiRouteBy.
  ///
  /// In zh, this message translates to:
  /// **'执行模型'**
  String get aiRouteBy;

  /// No description provided for @aiIntent.
  ///
  /// In zh, this message translates to:
  /// **'意图'**
  String get aiIntent;

  /// No description provided for @aiCancel.
  ///
  /// In zh, this message translates to:
  /// **'取消'**
  String get aiCancel;

  /// No description provided for @aiError.
  ///
  /// In zh, this message translates to:
  /// **'出错了'**
  String get aiError;

  /// No description provided for @aiExample1.
  ///
  /// In zh, this message translates to:
  /// **'昨天用微信吃饭 58'**
  String get aiExample1;

  /// No description provided for @aiExample2.
  ///
  /// In zh, this message translates to:
  /// **'从微信转 500 到招行'**
  String get aiExample2;

  /// No description provided for @aiExample3.
  ///
  /// In zh, this message translates to:
  /// **'新建一个现金账户'**
  String get aiExample3;

  /// No description provided for @aiExample4.
  ///
  /// In zh, this message translates to:
  /// **'这个月花在哪了'**
  String get aiExample4;

  /// No description provided for @aiExample5.
  ///
  /// In zh, this message translates to:
  /// **'家里还有没有牛奶'**
  String get aiExample5;

  /// No description provided for @aiProvidersFailed.
  ///
  /// In zh, this message translates to:
  /// **'模型提供商列表加载失败'**
  String get aiProvidersFailed;

  /// No description provided for @aiRetry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get aiRetry;

  /// No description provided for @viewAll.
  ///
  /// In zh, this message translates to:
  /// **'查看全部'**
  String get viewAll;

  /// No description provided for @bottomNavInventory.
  ///
  /// In zh, this message translates to:
  /// **'库存'**
  String get bottomNavInventory;

  /// No description provided for @homeMonthBalance.
  ///
  /// In zh, this message translates to:
  /// **'本月结余'**
  String get homeMonthBalance;

  /// No description provided for @homeIncome.
  ///
  /// In zh, this message translates to:
  /// **'收入'**
  String get homeIncome;

  /// No description provided for @homeExpense.
  ///
  /// In zh, this message translates to:
  /// **'支出'**
  String get homeExpense;

  /// No description provided for @homeExpiringTitle.
  ///
  /// In zh, this message translates to:
  /// **'临期'**
  String get homeExpiringTitle;

  /// No description provided for @homeExpiringEmpty.
  ///
  /// In zh, this message translates to:
  /// **'未来 7 天没有要到期的东西'**
  String get homeExpiringEmpty;

  /// No description provided for @homeZeroTitle.
  ///
  /// In zh, this message translates to:
  /// **'该补货了'**
  String get homeZeroTitle;

  /// No description provided for @homeRecentTransactions.
  ///
  /// In zh, this message translates to:
  /// **'最近流水'**
  String get homeRecentTransactions;

  /// No description provided for @inventoryTitle.
  ///
  /// In zh, this message translates to:
  /// **'库存'**
  String get inventoryTitle;

  /// No description provided for @inventorySearchHint.
  ///
  /// In zh, this message translates to:
  /// **'搜物品'**
  String get inventorySearchHint;

  /// No description provided for @inventoryAdd.
  ///
  /// In zh, this message translates to:
  /// **'新增物品'**
  String get inventoryAdd;

  /// No description provided for @inventoryEdit.
  ///
  /// In zh, this message translates to:
  /// **'编辑物品'**
  String get inventoryEdit;

  /// No description provided for @inventoryEmpty.
  ///
  /// In zh, this message translates to:
  /// **'还没有记录——点右上角 + 添加一个'**
  String get inventoryEmpty;

  /// No description provided for @inventoryFilterExpiring.
  ///
  /// In zh, this message translates to:
  /// **'7 天内到期'**
  String get inventoryFilterExpiring;

  /// No description provided for @inventoryFilterAvailable.
  ///
  /// In zh, this message translates to:
  /// **'只看有货'**
  String get inventoryFilterAvailable;

  /// No description provided for @inventoryFilterZero.
  ///
  /// In zh, this message translates to:
  /// **'已用完'**
  String get inventoryFilterZero;

  /// No description provided for @inventoryFilterLocation.
  ///
  /// In zh, this message translates to:
  /// **'位置'**
  String get inventoryFilterLocation;

  /// No description provided for @inventoryFilterCategory.
  ///
  /// In zh, this message translates to:
  /// **'分类'**
  String get inventoryFilterCategory;

  /// No description provided for @inventoryClearFilters.
  ///
  /// In zh, this message translates to:
  /// **'清除筛选'**
  String get inventoryClearFilters;

  /// No description provided for @inventoryFilterTitle.
  ///
  /// In zh, this message translates to:
  /// **'筛选'**
  String get inventoryFilterTitle;

  /// No description provided for @inventoryFilterStatus.
  ///
  /// In zh, this message translates to:
  /// **'状态'**
  String get inventoryFilterStatus;

  /// No description provided for @inventoryShowEmpty.
  ///
  /// In zh, this message translates to:
  /// **'含已用完'**
  String get inventoryShowEmpty;

  /// No description provided for @inventoryApplyFilters.
  ///
  /// In zh, this message translates to:
  /// **'应用筛选'**
  String get inventoryApplyFilters;

  /// No description provided for @inventoryEmptyHiddenHint.
  ///
  /// In zh, this message translates to:
  /// **'已用完的物品默认不显示，可在右上角筛选里打开「含已用完」。'**
  String get inventoryEmptyHiddenHint;

  /// No description provided for @inventoryName.
  ///
  /// In zh, this message translates to:
  /// **'名称'**
  String get inventoryName;

  /// No description provided for @inventoryQty.
  ///
  /// In zh, this message translates to:
  /// **'数量'**
  String get inventoryQty;

  /// No description provided for @inventoryUnit.
  ///
  /// In zh, this message translates to:
  /// **'单位'**
  String get inventoryUnit;

  /// No description provided for @inventoryUnitPiece.
  ///
  /// In zh, this message translates to:
  /// **'件'**
  String get inventoryUnitPiece;

  /// No description provided for @inventoryCategory.
  ///
  /// In zh, this message translates to:
  /// **'分类'**
  String get inventoryCategory;

  /// No description provided for @inventoryLocation.
  ///
  /// In zh, this message translates to:
  /// **'位置'**
  String get inventoryLocation;

  /// No description provided for @inventoryLocationHint.
  ///
  /// In zh, this message translates to:
  /// **'如 厨房/冰箱、卧室/衣柜'**
  String get inventoryLocationHint;

  /// No description provided for @inventoryExpiry.
  ///
  /// In zh, this message translates to:
  /// **'到期日'**
  String get inventoryExpiry;

  /// No description provided for @inventoryExpiryNone.
  ///
  /// In zh, this message translates to:
  /// **'无到期日'**
  String get inventoryExpiryNone;

  /// No description provided for @inventoryExpired.
  ///
  /// In zh, this message translates to:
  /// **'已过期'**
  String get inventoryExpired;

  /// No description provided for @inventoryExpiresToday.
  ///
  /// In zh, this message translates to:
  /// **'今天到期'**
  String get inventoryExpiresToday;

  /// No description provided for @inventoryExpiresIn.
  ///
  /// In zh, this message translates to:
  /// **'{days} 天后到期'**
  String inventoryExpiresIn(int days);

  /// No description provided for @inventoryLotCount.
  ///
  /// In zh, this message translates to:
  /// **'个批次'**
  String get inventoryLotCount;

  /// No description provided for @inventoryLots.
  ///
  /// In zh, this message translates to:
  /// **'批次'**
  String get inventoryLots;

  /// No description provided for @inventoryNoLots.
  ///
  /// In zh, this message translates to:
  /// **'还没有批次'**
  String get inventoryNoLots;

  /// No description provided for @inventoryLedger.
  ///
  /// In zh, this message translates to:
  /// **'最近变动'**
  String get inventoryLedger;

  /// No description provided for @inventoryNoLedger.
  ///
  /// In zh, this message translates to:
  /// **'还没有变动记录'**
  String get inventoryNoLedger;

  /// No description provided for @inventoryDeleteHint.
  ///
  /// In zh, this message translates to:
  /// **'它的批次和变动记录也会一起删掉，且不能恢复。'**
  String get inventoryDeleteHint;

  /// No description provided for @inventoryConsume.
  ///
  /// In zh, this message translates to:
  /// **'用掉'**
  String get inventoryConsume;

  /// No description provided for @inventoryConsumeAll.
  ///
  /// In zh, this message translates to:
  /// **'用完了'**
  String get inventoryConsumeAll;

  /// No description provided for @inventoryConsumeAllConfirm.
  ///
  /// In zh, this message translates to:
  /// **'把这个物品的库存全部清空？'**
  String get inventoryConsumeAllConfirm;

  /// No description provided for @inventoryAdjust.
  ///
  /// In zh, this message translates to:
  /// **'盘点'**
  String get inventoryAdjust;

  /// No description provided for @inventoryActualQty.
  ///
  /// In zh, this message translates to:
  /// **'实际数量'**
  String get inventoryActualQty;

  /// No description provided for @inventoryLend.
  ///
  /// In zh, this message translates to:
  /// **'借出'**
  String get inventoryLend;

  /// No description provided for @inventoryReturn.
  ///
  /// In zh, this message translates to:
  /// **'已归还'**
  String get inventoryReturn;

  /// No description provided for @inventoryDiscard.
  ///
  /// In zh, this message translates to:
  /// **'丢弃'**
  String get inventoryDiscard;

  /// No description provided for @inventoryDonate.
  ///
  /// In zh, this message translates to:
  /// **'送人'**
  String get inventoryDonate;

  /// No description provided for @inventoryMove.
  ///
  /// In zh, this message translates to:
  /// **'换位置'**
  String get inventoryMove;

  /// No description provided for @inventorySetExpiry.
  ///
  /// In zh, this message translates to:
  /// **'设到期日'**
  String get inventorySetExpiry;

  /// No description provided for @inventoryNote.
  ///
  /// In zh, this message translates to:
  /// **'备注'**
  String get inventoryNote;

  /// No description provided for @inventoryNoteLendHint.
  ///
  /// In zh, this message translates to:
  /// **'借给谁了'**
  String get inventoryNoteLendHint;

  /// No description provided for @inventoryStatusActive.
  ///
  /// In zh, this message translates to:
  /// **'在库'**
  String get inventoryStatusActive;

  /// No description provided for @inventoryStatusLent.
  ///
  /// In zh, this message translates to:
  /// **'已借出'**
  String get inventoryStatusLent;

  /// No description provided for @inventoryStatusInUse.
  ///
  /// In zh, this message translates to:
  /// **'在用'**
  String get inventoryStatusInUse;

  /// No description provided for @inventoryStatusLaundry.
  ///
  /// In zh, this message translates to:
  /// **'待洗'**
  String get inventoryStatusLaundry;

  /// No description provided for @inventoryStatusConsumed.
  ///
  /// In zh, this message translates to:
  /// **'已用完'**
  String get inventoryStatusConsumed;

  /// No description provided for @inventoryStatusExpired.
  ///
  /// In zh, this message translates to:
  /// **'已过期'**
  String get inventoryStatusExpired;

  /// No description provided for @inventoryStatusDiscarded.
  ///
  /// In zh, this message translates to:
  /// **'已丢弃'**
  String get inventoryStatusDiscarded;

  /// No description provided for @inventoryStatusDonated.
  ///
  /// In zh, this message translates to:
  /// **'已送人'**
  String get inventoryStatusDonated;

  /// No description provided for @inventoryStatusLost.
  ///
  /// In zh, this message translates to:
  /// **'已丢失'**
  String get inventoryStatusLost;

  /// No description provided for @inventoryStatusRetired.
  ///
  /// In zh, this message translates to:
  /// **'已退役'**
  String get inventoryStatusRetired;

  /// No description provided for @inventoryActionPurchase.
  ///
  /// In zh, this message translates to:
  /// **'入库'**
  String get inventoryActionPurchase;

  /// No description provided for @inventoryActionConsume.
  ///
  /// In zh, this message translates to:
  /// **'消耗'**
  String get inventoryActionConsume;

  /// No description provided for @inventoryActionAdjust.
  ///
  /// In zh, this message translates to:
  /// **'盘点'**
  String get inventoryActionAdjust;

  /// No description provided for @assetRecalculating.
  ///
  /// In zh, this message translates to:
  /// **'正在重算余额…'**
  String get assetRecalculating;

  /// No description provided for @assetRecalculateDone.
  ///
  /// In zh, this message translates to:
  /// **'余额已重算'**
  String get assetRecalculateDone;

  /// No description provided for @assetRecalculateFailed.
  ///
  /// In zh, this message translates to:
  /// **'重算失败：{error}'**
  String assetRecalculateFailed(String error);

  /// No description provided for @authExpired.
  ///
  /// In zh, this message translates to:
  /// **'登录已过期，请重新登录'**
  String get authExpired;

  /// No description provided for @statsStartDate.
  ///
  /// In zh, this message translates to:
  /// **'开始日期'**
  String get statsStartDate;

  /// No description provided for @statsEndDate.
  ///
  /// In zh, this message translates to:
  /// **'结束日期'**
  String get statsEndDate;

  /// No description provided for @aiOcrHint.
  ///
  /// In zh, this message translates to:
  /// **'只有票据需要识别：在消息里写 ocr:1（第 1 张图），多张写 ocr:1,3；不写的图只当附件保存'**
  String get aiOcrHint;

  /// No description provided for @aiOcrImageIndex.
  ///
  /// In zh, this message translates to:
  /// **'第 {index} 张'**
  String aiOcrImageIndex(int index);

  /// No description provided for @invCatFoodNoodle.
  ///
  /// In zh, this message translates to:
  /// **'面食'**
  String get invCatFoodNoodle;

  /// No description provided for @invCatFoodStaple.
  ///
  /// In zh, this message translates to:
  /// **'主食'**
  String get invCatFoodStaple;

  /// No description provided for @invCatFoodSeasoning.
  ///
  /// In zh, this message translates to:
  /// **'调味'**
  String get invCatFoodSeasoning;

  /// No description provided for @invCatFoodDrink.
  ///
  /// In zh, this message translates to:
  /// **'饮料'**
  String get invCatFoodDrink;

  /// No description provided for @invCatFoodSnack.
  ///
  /// In zh, this message translates to:
  /// **'零食'**
  String get invCatFoodSnack;

  /// No description provided for @invCatFoodEggDairy.
  ///
  /// In zh, this message translates to:
  /// **'蛋奶'**
  String get invCatFoodEggDairy;

  /// No description provided for @invCatFoodMeat.
  ///
  /// In zh, this message translates to:
  /// **'肉类'**
  String get invCatFoodMeat;

  /// No description provided for @invCatFoodVegetable.
  ///
  /// In zh, this message translates to:
  /// **'蔬菜'**
  String get invCatFoodVegetable;

  /// No description provided for @invCatFoodFruit.
  ///
  /// In zh, this message translates to:
  /// **'水果'**
  String get invCatFoodFruit;

  /// No description provided for @invCatFoodFrozen.
  ///
  /// In zh, this message translates to:
  /// **'冷冻'**
  String get invCatFoodFrozen;

  /// No description provided for @invCatHouseholdPaper.
  ///
  /// In zh, this message translates to:
  /// **'纸品'**
  String get invCatHouseholdPaper;

  /// No description provided for @invCatHouseholdCleaning.
  ///
  /// In zh, this message translates to:
  /// **'清洁'**
  String get invCatHouseholdCleaning;

  /// No description provided for @invCatHouseholdBath.
  ///
  /// In zh, this message translates to:
  /// **'洗护'**
  String get invCatHouseholdBath;

  /// No description provided for @invCatHealthMedicine.
  ///
  /// In zh, this message translates to:
  /// **'药品'**
  String get invCatHealthMedicine;

  /// No description provided for @invCatClothingTop.
  ///
  /// In zh, this message translates to:
  /// **'上装'**
  String get invCatClothingTop;

  /// No description provided for @invCatClothingBottom.
  ///
  /// In zh, this message translates to:
  /// **'下装'**
  String get invCatClothingBottom;

  /// No description provided for @invCatClothingUnderwear.
  ///
  /// In zh, this message translates to:
  /// **'内衣'**
  String get invCatClothingUnderwear;

  /// No description provided for @invCatClothingShoes.
  ///
  /// In zh, this message translates to:
  /// **'鞋'**
  String get invCatClothingShoes;

  /// No description provided for @invCatElectronicsComputer.
  ///
  /// In zh, this message translates to:
  /// **'电脑外设'**
  String get invCatElectronicsComputer;

  /// No description provided for @invCatElectronicsPhone.
  ///
  /// In zh, this message translates to:
  /// **'手机数码'**
  String get invCatElectronicsPhone;

  /// No description provided for @invCatElectronicsHome.
  ///
  /// In zh, this message translates to:
  /// **'家电'**
  String get invCatElectronicsHome;

  /// No description provided for @invCatKitchenUtensil.
  ///
  /// In zh, this message translates to:
  /// **'厨具'**
  String get invCatKitchenUtensil;

  /// No description provided for @invCatStationery.
  ///
  /// In zh, this message translates to:
  /// **'文具'**
  String get invCatStationery;

  /// No description provided for @invCatPetFood.
  ///
  /// In zh, this message translates to:
  /// **'宠物'**
  String get invCatPetFood;

  /// No description provided for @invCatUnset.
  ///
  /// In zh, this message translates to:
  /// **'未分类'**
  String get invCatUnset;

  /// No description provided for @attachmentRetry.
  ///
  /// In zh, this message translates to:
  /// **'重新加载'**
  String get attachmentRetry;

  /// No description provided for @inventoryAddPhoto.
  ///
  /// In zh, this message translates to:
  /// **'加图'**
  String get inventoryAddPhoto;

  /// No description provided for @invCatHouseholdFurniture.
  ///
  /// In zh, this message translates to:
  /// **'家具'**
  String get invCatHouseholdFurniture;

  /// No description provided for @invCatHouseholdStorage.
  ///
  /// In zh, this message translates to:
  /// **'收纳'**
  String get invCatHouseholdStorage;

  /// No description provided for @invCatHouseholdDecor.
  ///
  /// In zh, this message translates to:
  /// **'装饰'**
  String get invCatHouseholdDecor;

  /// No description provided for @invCatTools.
  ///
  /// In zh, this message translates to:
  /// **'工具'**
  String get invCatTools;

  /// No description provided for @invCatBooks.
  ///
  /// In zh, this message translates to:
  /// **'书籍'**
  String get invCatBooks;

  /// No description provided for @invCatSports.
  ///
  /// In zh, this message translates to:
  /// **'运动'**
  String get invCatSports;

  /// No description provided for @invCatToys.
  ///
  /// In zh, this message translates to:
  /// **'玩具'**
  String get invCatToys;

  /// No description provided for @invCatBaby.
  ///
  /// In zh, this message translates to:
  /// **'母婴'**
  String get invCatBaby;

  /// No description provided for @invCatHousehold.
  ///
  /// In zh, this message translates to:
  /// **'家居'**
  String get invCatHousehold;

  /// No description provided for @invCatElectronics.
  ///
  /// In zh, this message translates to:
  /// **'数码'**
  String get invCatElectronics;

  /// No description provided for @invCatClothing.
  ///
  /// In zh, this message translates to:
  /// **'衣物'**
  String get invCatClothing;

  /// No description provided for @invCatHealth.
  ///
  /// In zh, this message translates to:
  /// **'健康'**
  String get invCatHealth;

  /// No description provided for @invCatKitchen.
  ///
  /// In zh, this message translates to:
  /// **'厨房'**
  String get invCatKitchen;

  /// No description provided for @invLocEntryway.
  ///
  /// In zh, this message translates to:
  /// **'玄关'**
  String get invLocEntryway;

  /// No description provided for @invLocShoeCabinet.
  ///
  /// In zh, this message translates to:
  /// **'鞋柜'**
  String get invLocShoeCabinet;

  /// No description provided for @invLocShoeCabinetLeft.
  ///
  /// In zh, this message translates to:
  /// **'左鞋柜'**
  String get invLocShoeCabinetLeft;

  /// No description provided for @invLocShoeCabinetRight.
  ///
  /// In zh, this message translates to:
  /// **'右鞋柜'**
  String get invLocShoeCabinetRight;

  /// No description provided for @invLocLayerBottom.
  ///
  /// In zh, this message translates to:
  /// **'最下层'**
  String get invLocLayerBottom;

  /// No description provided for @invLocBox.
  ///
  /// In zh, this message translates to:
  /// **'收纳盒'**
  String get invLocBox;

  /// No description provided for @invLocMyBigCompartment.
  ///
  /// In zh, this message translates to:
  /// **'我的大格子'**
  String get invLocMyBigCompartment;

  /// No description provided for @invLocPegboardBasket.
  ///
  /// In zh, this message translates to:
  /// **'洞洞板收纳篮'**
  String get invLocPegboardBasket;

  /// No description provided for @invLocPegboard.
  ///
  /// In zh, this message translates to:
  /// **'洞洞板'**
  String get invLocPegboard;

  /// No description provided for @invLocBasket.
  ///
  /// In zh, this message translates to:
  /// **'收纳篮'**
  String get invLocBasket;

  /// No description provided for @invLocLeft.
  ///
  /// In zh, this message translates to:
  /// **'左侧'**
  String get invLocLeft;

  /// No description provided for @invLocRight.
  ///
  /// In zh, this message translates to:
  /// **'右侧'**
  String get invLocRight;

  /// No description provided for @invLocPenHolder.
  ///
  /// In zh, this message translates to:
  /// **'笔筒'**
  String get invLocPenHolder;

  /// No description provided for @invLocKitchen.
  ///
  /// In zh, this message translates to:
  /// **'厨房'**
  String get invLocKitchen;

  /// No description provided for @invLocFridge.
  ///
  /// In zh, this message translates to:
  /// **'冰箱'**
  String get invLocFridge;

  /// No description provided for @invLocFreezer.
  ///
  /// In zh, this message translates to:
  /// **'冷冻室'**
  String get invLocFreezer;

  /// No description provided for @invLocCabinet.
  ///
  /// In zh, this message translates to:
  /// **'橱柜'**
  String get invLocCabinet;

  /// No description provided for @invLocPantry.
  ///
  /// In zh, this message translates to:
  /// **'食品柜'**
  String get invLocPantry;

  /// No description provided for @invLocCounter.
  ///
  /// In zh, this message translates to:
  /// **'台面'**
  String get invLocCounter;

  /// No description provided for @invLocBedroom.
  ///
  /// In zh, this message translates to:
  /// **'卧室'**
  String get invLocBedroom;

  /// No description provided for @invLocWardrobe.
  ///
  /// In zh, this message translates to:
  /// **'衣柜'**
  String get invLocWardrobe;

  /// No description provided for @invLocCloset.
  ///
  /// In zh, this message translates to:
  /// **'衣帽间'**
  String get invLocCloset;

  /// No description provided for @invLocLivingRoom.
  ///
  /// In zh, this message translates to:
  /// **'客厅'**
  String get invLocLivingRoom;

  /// No description provided for @invLocBathroom.
  ///
  /// In zh, this message translates to:
  /// **'卫生间'**
  String get invLocBathroom;

  /// No description provided for @invLocBalcony.
  ///
  /// In zh, this message translates to:
  /// **'阳台'**
  String get invLocBalcony;

  /// No description provided for @invLocStorage.
  ///
  /// In zh, this message translates to:
  /// **'储物间'**
  String get invLocStorage;

  /// No description provided for @invLocGarage.
  ///
  /// In zh, this message translates to:
  /// **'车库'**
  String get invLocGarage;

  /// No description provided for @invLocStudy.
  ///
  /// In zh, this message translates to:
  /// **'书房'**
  String get invLocStudy;

  /// No description provided for @invLocDiningRoom.
  ///
  /// In zh, this message translates to:
  /// **'餐厅'**
  String get invLocDiningRoom;

  /// No description provided for @invLocHallway.
  ///
  /// In zh, this message translates to:
  /// **'走廊'**
  String get invLocHallway;

  /// No description provided for @invLocLaundry.
  ///
  /// In zh, this message translates to:
  /// **'洗衣房'**
  String get invLocLaundry;

  /// No description provided for @invLocShed.
  ///
  /// In zh, this message translates to:
  /// **'工具房'**
  String get invLocShed;

  /// No description provided for @invLocDesk.
  ///
  /// In zh, this message translates to:
  /// **'书桌'**
  String get invLocDesk;

  /// No description provided for @invLocDrawer.
  ///
  /// In zh, this message translates to:
  /// **'抽屉'**
  String get invLocDrawer;

  /// No description provided for @invLocShelf.
  ///
  /// In zh, this message translates to:
  /// **'架子'**
  String get invLocShelf;

  /// No description provided for @invLocTop.
  ///
  /// In zh, this message translates to:
  /// **'顶层'**
  String get invLocTop;

  /// No description provided for @invLocBottom.
  ///
  /// In zh, this message translates to:
  /// **'底层'**
  String get invLocBottom;

  /// No description provided for @invLocMiddle.
  ///
  /// In zh, this message translates to:
  /// **'中间'**
  String get invLocMiddle;

  /// No description provided for @invLocCompartment.
  ///
  /// In zh, this message translates to:
  /// **'格子'**
  String get invLocCompartment;

  /// No description provided for @invLocLayer.
  ///
  /// In zh, this message translates to:
  /// **'第 {n} 层'**
  String invLocLayer(int n);

  /// No description provided for @groupTitle.
  ///
  /// In zh, this message translates to:
  /// **'群组共享'**
  String get groupTitle;

  /// No description provided for @groupCreateHint.
  ///
  /// In zh, this message translates to:
  /// **'创建群组后，可以把资金账户和库存物品标记为「群组共享」，与群组成员一起查看和记账。'**
  String get groupCreateHint;

  /// No description provided for @groupCreate.
  ///
  /// In zh, this message translates to:
  /// **'创建群组'**
  String get groupCreate;

  /// No description provided for @groupName.
  ///
  /// In zh, this message translates to:
  /// **'群组名称'**
  String get groupName;

  /// No description provided for @groupNamePlaceholder.
  ///
  /// In zh, this message translates to:
  /// **'例如：家庭账本、旅行小组'**
  String get groupNamePlaceholder;

  /// No description provided for @groupEmptyTitle.
  ///
  /// In zh, this message translates to:
  /// **'还没有群组'**
  String get groupEmptyTitle;

  /// No description provided for @groupOwner.
  ///
  /// In zh, this message translates to:
  /// **'创建者'**
  String get groupOwner;

  /// No description provided for @groupMemberLabel.
  ///
  /// In zh, this message translates to:
  /// **'成员'**
  String get groupMemberLabel;

  /// No description provided for @groupReadOnly.
  ///
  /// In zh, this message translates to:
  /// **'只读'**
  String get groupReadOnly;

  /// No description provided for @groupReadWrite.
  ///
  /// In zh, this message translates to:
  /// **'可记账'**
  String get groupReadWrite;

  /// No description provided for @groupAddMember.
  ///
  /// In zh, this message translates to:
  /// **'添加成员'**
  String get groupAddMember;

  /// No description provided for @groupAddMemberHint.
  ///
  /// In zh, this message translates to:
  /// **'输入群组成员的登录用户名，对方需要已经有账号。'**
  String get groupAddMemberHint;

  /// No description provided for @groupUsername.
  ///
  /// In zh, this message translates to:
  /// **'用户名'**
  String get groupUsername;

  /// No description provided for @groupRemove.
  ///
  /// In zh, this message translates to:
  /// **'移出群组'**
  String get groupRemove;

  /// No description provided for @groupRemoveConfirm.
  ///
  /// In zh, this message translates to:
  /// **'确定把 TA 移出群组吗？移除后将看不到共享数据。'**
  String get groupRemoveConfirm;

  /// No description provided for @groupLeave.
  ///
  /// In zh, this message translates to:
  /// **'退出群组'**
  String get groupLeave;

  /// No description provided for @groupLeaveConfirm.
  ///
  /// In zh, this message translates to:
  /// **'退出后你将看不到群组共享数据，确定吗？'**
  String get groupLeaveConfirm;

  /// No description provided for @groupDissolve.
  ///
  /// In zh, this message translates to:
  /// **'解散群组'**
  String get groupDissolve;

  /// No description provided for @groupDissolveConfirm.
  ///
  /// In zh, this message translates to:
  /// **'解散后，共享账户和物品会回到各自创建者名下，共享流水也会归属到账户创建者。确定解散？'**
  String get groupDissolveConfirm;

  /// No description provided for @groupNoMembers.
  ///
  /// In zh, this message translates to:
  /// **'还没有其他成员，添加群组成员开始共享'**
  String get groupNoMembers;

  /// No description provided for @groupPermission.
  ///
  /// In zh, this message translates to:
  /// **'权限'**
  String get groupPermission;

  /// No description provided for @groupManage.
  ///
  /// In zh, this message translates to:
  /// **'管理群组'**
  String get groupManage;

  /// No description provided for @groupSaved.
  ///
  /// In zh, this message translates to:
  /// **'已保存'**
  String get groupSaved;

  /// No description provided for @groupMemberAdded.
  ///
  /// In zh, this message translates to:
  /// **'已添加成员'**
  String get groupMemberAdded;

  /// No description provided for @scopeMine.
  ///
  /// In zh, this message translates to:
  /// **'我的'**
  String get scopeMine;

  /// No description provided for @scopeGroup.
  ///
  /// In zh, this message translates to:
  /// **'群组'**
  String get scopeGroup;

  /// No description provided for @scopePrivate.
  ///
  /// In zh, this message translates to:
  /// **'私有'**
  String get scopePrivate;

  /// No description provided for @scopeGroupShared.
  ///
  /// In zh, this message translates to:
  /// **'群组共享'**
  String get scopeGroupShared;

  /// No description provided for @sharedBadge.
  ///
  /// In zh, this message translates to:
  /// **'群组'**
  String get sharedBadge;

  /// No description provided for @sharedAccount.
  ///
  /// In zh, this message translates to:
  /// **'群组共享账户'**
  String get sharedAccount;

  /// No description provided for @sharedItem.
  ///
  /// In zh, this message translates to:
  /// **'群组共享物品'**
  String get sharedItem;

  /// No description provided for @shareWithGroup.
  ///
  /// In zh, this message translates to:
  /// **'共享给群组'**
  String get shareWithGroup;

  /// No description provided for @shareWithGroupHint.
  ///
  /// In zh, this message translates to:
  /// **'开启后群组成员可查看；有可记账权限的成员还能记账或操作库存。'**
  String get shareWithGroupHint;

  /// No description provided for @shareToGroup.
  ///
  /// In zh, this message translates to:
  /// **'共享到群组'**
  String get shareToGroup;

  /// No description provided for @sharePrivateOnly.
  ///
  /// In zh, this message translates to:
  /// **'只有自己能看'**
  String get sharePrivateOnly;

  /// No description provided for @shareWithGroupShared.
  ///
  /// In zh, this message translates to:
  /// **'已共享，群组成员都能看到；有写权限的成员还能记账和操作库存。'**
  String get shareWithGroupShared;

  /// No description provided for @groupNoneYet.
  ///
  /// In zh, this message translates to:
  /// **'还没有群组。先在「设置 → 群组」里建一个，再回来共享。'**
  String get groupNoneYet;

  /// No description provided for @onlyCreatorCanEdit.
  ///
  /// In zh, this message translates to:
  /// **'只有创建者可以修改、删除或改变共享范围'**
  String get onlyCreatorCanEdit;

  /// No description provided for @recordedBy.
  ///
  /// In zh, this message translates to:
  /// **'记账人'**
  String get recordedBy;

  /// No description provided for @groupStatsHint.
  ///
  /// In zh, this message translates to:
  /// **'统计范围：群组共享账户上的全部流水'**
  String get groupStatsHint;

  /// No description provided for @bottomNavNotes.
  ///
  /// In zh, this message translates to:
  /// **'记录'**
  String get bottomNavNotes;

  /// No description provided for @noteTitle.
  ///
  /// In zh, this message translates to:
  /// **'随手记'**
  String get noteTitle;

  /// No description provided for @noteNotebookAdd.
  ///
  /// In zh, this message translates to:
  /// **'新建日记本'**
  String get noteNotebookAdd;

  /// No description provided for @noteNotebookName.
  ///
  /// In zh, this message translates to:
  /// **'日记本名称'**
  String get noteNotebookName;

  /// No description provided for @noteNotebookRename.
  ///
  /// In zh, this message translates to:
  /// **'重命名'**
  String get noteNotebookRename;

  /// No description provided for @noteNotebookDelete.
  ///
  /// In zh, this message translates to:
  /// **'删除日记本'**
  String get noteNotebookDelete;

  /// No description provided for @noteNotebookDeleteConfirm.
  ///
  /// In zh, this message translates to:
  /// **'删除「{name}」？里面的记录会一起隐藏（不再出现在记录列表和搜索里）。'**
  String noteNotebookDeleteConfirm(Object name);

  /// No description provided for @noteNotebookEmpty.
  ///
  /// In zh, this message translates to:
  /// **'还没有日记本，点右下角新建一个'**
  String get noteNotebookEmpty;

  /// No description provided for @noteNotebookShared.
  ///
  /// In zh, this message translates to:
  /// **'群组共享'**
  String get noteNotebookShared;

  /// No description provided for @noteEntryCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 条记录'**
  String noteEntryCount(Object count);

  /// No description provided for @noteShareTitle.
  ///
  /// In zh, this message translates to:
  /// **'共享范围'**
  String get noteShareTitle;

  /// No description provided for @noteSharePrivate.
  ///
  /// In zh, this message translates to:
  /// **'仅自己可见'**
  String get noteSharePrivate;

  /// No description provided for @noteShareNoGroup.
  ///
  /// In zh, this message translates to:
  /// **'还没有可写的群组，先在「设置 → 群组」里创建。'**
  String get noteShareNoGroup;

  /// No description provided for @noteEntriesEmpty.
  ///
  /// In zh, this message translates to:
  /// **'还没有记录，写一条吧'**
  String get noteEntriesEmpty;

  /// No description provided for @noteComposerHint.
  ///
  /// In zh, this message translates to:
  /// **'写点什么……'**
  String get noteComposerHint;

  /// No description provided for @noteComposerTodoHint.
  ///
  /// In zh, this message translates to:
  /// **'每行一条待办'**
  String get noteComposerTodoHint;

  /// No description provided for @noteComposerTableHint.
  ///
  /// In zh, this message translates to:
  /// **'第一行表头，用 | 分隔；后续每行一条数据'**
  String get noteComposerTableHint;

  /// No description provided for @noteSend.
  ///
  /// In zh, this message translates to:
  /// **'发送'**
  String get noteSend;

  /// No description provided for @noteKindText.
  ///
  /// In zh, this message translates to:
  /// **'文字'**
  String get noteKindText;

  /// No description provided for @noteKindTodo.
  ///
  /// In zh, this message translates to:
  /// **'待办'**
  String get noteKindTodo;

  /// No description provided for @noteKindTable.
  ///
  /// In zh, this message translates to:
  /// **'表格'**
  String get noteKindTable;

  /// No description provided for @noteKindImage.
  ///
  /// In zh, this message translates to:
  /// **'图片'**
  String get noteKindImage;

  /// No description provided for @noteDeleteConfirm.
  ///
  /// In zh, this message translates to:
  /// **'把这条记录移入回收站？'**
  String get noteDeleteConfirm;

  /// No description provided for @notePurge.
  ///
  /// In zh, this message translates to:
  /// **'彻底删除'**
  String get notePurge;

  /// No description provided for @notePurgeConfirm.
  ///
  /// In zh, this message translates to:
  /// **'彻底删除后不能恢复，确定吗？'**
  String get notePurgeConfirm;

  /// No description provided for @noteRestore.
  ///
  /// In zh, this message translates to:
  /// **'恢复'**
  String get noteRestore;

  /// No description provided for @noteTrashTitle.
  ///
  /// In zh, this message translates to:
  /// **'回收站'**
  String get noteTrashTitle;

  /// No description provided for @noteTrashEmpty.
  ///
  /// In zh, this message translates to:
  /// **'回收站是空的'**
  String get noteTrashEmpty;

  /// No description provided for @noteSearchTitle.
  ///
  /// In zh, this message translates to:
  /// **'搜索记录'**
  String get noteSearchTitle;

  /// No description provided for @noteSearchHint.
  ///
  /// In zh, this message translates to:
  /// **'输入关键词，搜索全部日记本'**
  String get noteSearchHint;

  /// No description provided for @noteSearchEmpty.
  ///
  /// In zh, this message translates to:
  /// **'没有找到相关记录'**
  String get noteSearchEmpty;

  /// No description provided for @noteEditText.
  ///
  /// In zh, this message translates to:
  /// **'编辑文字'**
  String get noteEditText;

  /// No description provided for @noteEditTodo.
  ///
  /// In zh, this message translates to:
  /// **'编辑待办（每行一条）'**
  String get noteEditTodo;

  /// No description provided for @noteEditTable.
  ///
  /// In zh, this message translates to:
  /// **'编辑表格'**
  String get noteEditTable;

  /// No description provided for @noteEditCaption.
  ///
  /// In zh, this message translates to:
  /// **'编辑图片说明'**
  String get noteEditCaption;

  /// No description provided for @noteImagePickFailed.
  ///
  /// In zh, this message translates to:
  /// **'图片处理失败'**
  String get noteImagePickFailed;

  /// No description provided for @noteKindFile.
  ///
  /// In zh, this message translates to:
  /// **'文件'**
  String get noteKindFile;

  /// No description provided for @noteKindAudio.
  ///
  /// In zh, this message translates to:
  /// **'语音'**
  String get noteKindAudio;

  /// No description provided for @noteAttach.
  ///
  /// In zh, this message translates to:
  /// **'添加附件'**
  String get noteAttach;

  /// No description provided for @noteFileTooLarge.
  ///
  /// In zh, this message translates to:
  /// **'文件太大（上限 25 MB）'**
  String get noteFileTooLarge;

  /// No description provided for @noteFilePickFailed.
  ///
  /// In zh, this message translates to:
  /// **'文件读取或上传失败'**
  String get noteFilePickFailed;

  /// No description provided for @noteFileLoadFailed.
  ///
  /// In zh, this message translates to:
  /// **'文件加载失败'**
  String get noteFileLoadFailed;

  /// No description provided for @noteAudioLoadFailed.
  ///
  /// In zh, this message translates to:
  /// **'语音加载失败'**
  String get noteAudioLoadFailed;

  /// No description provided for @noteAudioPlayFailed.
  ///
  /// In zh, this message translates to:
  /// **'语音播放失败'**
  String get noteAudioPlayFailed;

  /// No description provided for @noteSaveFileFailed.
  ///
  /// In zh, this message translates to:
  /// **'保存文件失败'**
  String get noteSaveFileFailed;

  /// No description provided for @noteSaved.
  ///
  /// In zh, this message translates to:
  /// **'已保存'**
  String get noteSaved;

  /// No description provided for @noteCalendarTitle.
  ///
  /// In zh, this message translates to:
  /// **'{year}年{month}月'**
  String noteCalendarTitle(Object month, Object year);

  /// No description provided for @noteCalendarPickDay.
  ///
  /// In zh, this message translates to:
  /// **'选一天查看当天的记录'**
  String get noteCalendarPickDay;

  /// No description provided for @moduleFinance.
  ///
  /// In zh, this message translates to:
  /// **'资金管理'**
  String get moduleFinance;

  /// No description provided for @moduleItems.
  ///
  /// In zh, this message translates to:
  /// **'物品管理'**
  String get moduleItems;

  /// No description provided for @moduleEvents.
  ///
  /// In zh, this message translates to:
  /// **'日程管理'**
  String get moduleEvents;

  /// No description provided for @bottomNavFinance.
  ///
  /// In zh, this message translates to:
  /// **'资金'**
  String get bottomNavFinance;

  /// No description provided for @bottomNavItems.
  ///
  /// In zh, this message translates to:
  /// **'物品'**
  String get bottomNavItems;

  /// No description provided for @bottomNavEvents.
  ///
  /// In zh, this message translates to:
  /// **'日程'**
  String get bottomNavEvents;

  /// No description provided for @quickActions.
  ///
  /// In zh, this message translates to:
  /// **'常用功能'**
  String get quickActions;

  /// No description provided for @quickRecurring.
  ///
  /// In zh, this message translates to:
  /// **'周期记账'**
  String get quickRecurring;

  /// No description provided for @quickCategories.
  ///
  /// In zh, this message translates to:
  /// **'分类'**
  String get quickCategories;

  /// No description provided for @quickTags.
  ///
  /// In zh, this message translates to:
  /// **'标签'**
  String get quickTags;

  /// No description provided for @eventHubSummary.
  ///
  /// In zh, this message translates to:
  /// **'{notebooks} 本日记本 · {entries} 条记录'**
  String eventHubSummary(int notebooks, int entries);

  /// No description provided for @refresh.
  ///
  /// In zh, this message translates to:
  /// **'刷新'**
  String get refresh;

  /// No description provided for @retry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get retry;

  /// No description provided for @noteAutoTodoHint.
  ///
  /// In zh, this message translates to:
  /// **'内置待办本：消息会自动变成待办；标题以 08.12 开头会加入日程，点右侧循环图标设为每年提醒'**
  String get noteAutoTodoHint;

  /// No description provided for @noteTodoYearlyOn.
  ///
  /// In zh, this message translates to:
  /// **'已设为每年提醒，点击取消'**
  String get noteTodoYearlyOn;

  /// No description provided for @noteTodoYearlyOff.
  ///
  /// In zh, this message translates to:
  /// **'设为每年提醒（长驻待办）'**
  String get noteTodoYearlyOff;

  /// No description provided for @noteBuiltinTodo.
  ///
  /// In zh, this message translates to:
  /// **'自动待办'**
  String get noteBuiltinTodo;

  /// No description provided for @noteScheduleTitle.
  ///
  /// In zh, this message translates to:
  /// **'日程提醒'**
  String get noteScheduleTitle;

  /// No description provided for @noteScheduleCardSummary.
  ///
  /// In zh, this message translates to:
  /// **'今天 {today} 条 · 共 {total} 条'**
  String noteScheduleCardSummary(int today, int total);

  /// No description provided for @noteScheduleCardEmpty.
  ///
  /// In zh, this message translates to:
  /// **'在待办标题开头写 08.12 会自动加入日程'**
  String get noteScheduleCardEmpty;

  /// No description provided for @noteScheduleCardError.
  ///
  /// In zh, this message translates to:
  /// **'日程加载失败，点此重试'**
  String get noteScheduleCardError;

  /// No description provided for @noteScheduleOverdue.
  ///
  /// In zh, this message translates to:
  /// **'已逾期'**
  String get noteScheduleOverdue;

  /// No description provided for @noteScheduleToday.
  ///
  /// In zh, this message translates to:
  /// **'今天'**
  String get noteScheduleToday;

  /// No description provided for @noteScheduleUpcoming.
  ///
  /// In zh, this message translates to:
  /// **'即将到来'**
  String get noteScheduleUpcoming;

  /// No description provided for @noteScheduleYearly.
  ///
  /// In zh, this message translates to:
  /// **'每年'**
  String get noteScheduleYearly;

  /// No description provided for @noteScheduleEmpty.
  ///
  /// In zh, this message translates to:
  /// **'还没有日程提醒'**
  String get noteScheduleEmpty;

  /// No description provided for @noteScheduleEmptyHint.
  ///
  /// In zh, this message translates to:
  /// **'在待办标题开头写 mm.dd（如 08.12 妈妈生日）会自动加入；点待办右侧的循环图标可设为每年提醒，适合作生日等长驻待办。'**
  String get noteScheduleEmptyHint;

  /// No description provided for @locationCardTitle.
  ///
  /// In zh, this message translates to:
  /// **'位置轨迹'**
  String get locationCardTitle;

  /// No description provided for @locationCardSubtitle.
  ///
  /// In zh, this message translates to:
  /// **'打开 App 自动记录，位置变化时继续记录'**
  String get locationCardSubtitle;

  /// No description provided for @locationTitle.
  ///
  /// In zh, this message translates to:
  /// **'位置轨迹'**
  String get locationTitle;

  /// No description provided for @locationStatusRecording.
  ///
  /// In zh, this message translates to:
  /// **'正在记录'**
  String get locationStatusRecording;

  /// No description provided for @locationStatusStarting.
  ///
  /// In zh, this message translates to:
  /// **'正在获取定位...'**
  String get locationStatusStarting;

  /// No description provided for @locationStatusIdle.
  ///
  /// In zh, this message translates to:
  /// **'未在记录'**
  String get locationStatusIdle;

  /// No description provided for @locationStatusPermissionDenied.
  ///
  /// In zh, this message translates to:
  /// **'未授权定位'**
  String get locationStatusPermissionDenied;

  /// No description provided for @locationStatusPermissionDeniedForever.
  ///
  /// In zh, this message translates to:
  /// **'定位权限已被拒绝'**
  String get locationStatusPermissionDeniedForever;

  /// No description provided for @locationStatusServiceDisabled.
  ///
  /// In zh, this message translates to:
  /// **'系统定位服务未开启'**
  String get locationStatusServiceDisabled;

  /// No description provided for @locationStatusError.
  ///
  /// In zh, this message translates to:
  /// **'定位失败'**
  String get locationStatusError;

  /// No description provided for @locationPermissionTitle.
  ///
  /// In zh, this message translates to:
  /// **'需要定位权限'**
  String get locationPermissionTitle;

  /// No description provided for @locationPermissionMessage.
  ///
  /// In zh, this message translates to:
  /// **'用于记录位置轨迹；位置和日记相互独立，不记日记也会记录位置变化。'**
  String get locationPermissionMessage;

  /// No description provided for @locationPermissionWebHint.
  ///
  /// In zh, this message translates to:
  /// **'请在浏览器站点设置中允许定位'**
  String get locationPermissionWebHint;

  /// No description provided for @locationEnable.
  ///
  /// In zh, this message translates to:
  /// **'开启定位'**
  String get locationEnable;

  /// No description provided for @locationOpenSettings.
  ///
  /// In zh, this message translates to:
  /// **'打开系统设置'**
  String get locationOpenSettings;

  /// No description provided for @locationRefresh.
  ///
  /// In zh, this message translates to:
  /// **'刷新'**
  String get locationRefresh;

  /// No description provided for @locationEmpty.
  ///
  /// In zh, this message translates to:
  /// **'还没有位置记录'**
  String get locationEmpty;

  /// No description provided for @locationEmptyHint.
  ///
  /// In zh, this message translates to:
  /// **'打开 App 后会自动记录一次；位置变化时会继续记录'**
  String get locationEmptyHint;

  /// No description provided for @locationRangeToday.
  ///
  /// In zh, this message translates to:
  /// **'今天'**
  String get locationRangeToday;

  /// No description provided for @locationRangeWeek.
  ///
  /// In zh, this message translates to:
  /// **'近 7 天'**
  String get locationRangeWeek;

  /// No description provided for @locationRangeMonth.
  ///
  /// In zh, this message translates to:
  /// **'近 30 天'**
  String get locationRangeMonth;

  /// No description provided for @locationPointCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 个位置点'**
  String locationPointCount(int count);

  /// No description provided for @locationPendingCount.
  ///
  /// In zh, this message translates to:
  /// **'{count} 条待上传'**
  String locationPendingCount(int count);

  /// No description provided for @locationLastCaptured.
  ///
  /// In zh, this message translates to:
  /// **'最近记录 {time}'**
  String locationLastCaptured(String time);

  /// No description provided for @locationLastSync.
  ///
  /// In zh, this message translates to:
  /// **'最近上传 {time}'**
  String locationLastSync(String time);

  /// No description provided for @locationGeocode.
  ///
  /// In zh, this message translates to:
  /// **'解析地址'**
  String get locationGeocode;

  /// No description provided for @locationGeocoding.
  ///
  /// In zh, this message translates to:
  /// **'正在解析...'**
  String get locationGeocoding;

  /// No description provided for @locationNoAddress.
  ///
  /// In zh, this message translates to:
  /// **'暂无地址'**
  String get locationNoAddress;

  /// No description provided for @locationAddressSourceAmap.
  ///
  /// In zh, this message translates to:
  /// **'高德'**
  String get locationAddressSourceAmap;

  /// No description provided for @locationSelectHint.
  ///
  /// In zh, this message translates to:
  /// **'点地图上的点查看时间与地址'**
  String get locationSelectHint;

  /// No description provided for @locationTime.
  ///
  /// In zh, this message translates to:
  /// **'时间'**
  String get locationTime;

  /// No description provided for @locationCoordinates.
  ///
  /// In zh, this message translates to:
  /// **'经纬度'**
  String get locationCoordinates;

  /// No description provided for @locationAccuracy.
  ///
  /// In zh, this message translates to:
  /// **'精度'**
  String get locationAccuracy;

  /// No description provided for @locationDevice.
  ///
  /// In zh, this message translates to:
  /// **'设备'**
  String get locationDevice;

  /// No description provided for @locationSource.
  ///
  /// In zh, this message translates to:
  /// **'来源'**
  String get locationSource;

  /// No description provided for @locationSourceAppOpen.
  ///
  /// In zh, this message translates to:
  /// **'打开 App'**
  String get locationSourceAppOpen;

  /// No description provided for @locationSourceMovement.
  ///
  /// In zh, this message translates to:
  /// **'位置变化'**
  String get locationSourceMovement;

  /// No description provided for @locationSourceUnknown.
  ///
  /// In zh, this message translates to:
  /// **'其他'**
  String get locationSourceUnknown;

  /// No description provided for @locationClose.
  ///
  /// In zh, this message translates to:
  /// **'关闭'**
  String get locationClose;

  /// No description provided for @locationMapAttribution.
  ///
  /// In zh, this message translates to:
  /// **'OpenStreetMap 贡献者'**
  String get locationMapAttribution;

  /// No description provided for @locationMapSourceOsm.
  ///
  /// In zh, this message translates to:
  /// **'OSM 底图'**
  String get locationMapSourceOsm;

  /// No description provided for @locationTruncated.
  ///
  /// In zh, this message translates to:
  /// **'只显示最新 {shown} 个，共 {total} 个'**
  String locationTruncated(int shown, int total);

  /// No description provided for @locationRetry.
  ///
  /// In zh, this message translates to:
  /// **'重试'**
  String get locationRetry;

  /// No description provided for @locationCoordinatesWgs84.
  ///
  /// In zh, this message translates to:
  /// **'WGS-84 坐标'**
  String get locationCoordinatesWgs84;

  /// No description provided for @locationCoordinatesGcj02.
  ///
  /// In zh, this message translates to:
  /// **'GCJ-02 坐标'**
  String get locationCoordinatesGcj02;

  /// No description provided for @loginOidcButton.
  ///
  /// In zh, this message translates to:
  /// **'使用 Authentik 登录'**
  String get loginOidcButton;

  /// No description provided for @loginOidcWaiting.
  ///
  /// In zh, this message translates to:
  /// **'请在浏览器中完成登录…'**
  String get loginOidcWaiting;

  /// No description provided for @loginOidcOpenBrowserFailed.
  ///
  /// In zh, this message translates to:
  /// **'无法打开浏览器，请检查系统默认浏览器设置'**
  String get loginOidcOpenBrowserFailed;

  /// No description provided for @loginOidcTimeout.
  ///
  /// In zh, this message translates to:
  /// **'等待登录超时，请重试'**
  String get loginOidcTimeout;

  /// No description provided for @loginOr.
  ///
  /// In zh, this message translates to:
  /// **'或'**
  String get loginOr;

  /// No description provided for @loginLocalDisabled.
  ///
  /// In zh, this message translates to:
  /// **'本地密码登录已关闭，请使用 Authentik 登录'**
  String get loginLocalDisabled;

  /// No description provided for @settingsPfm.
  ///
  /// In zh, this message translates to:
  /// **'PFM 存储'**
  String get settingsPfm;

  /// No description provided for @settingsPfmHint.
  ///
  /// In zh, this message translates to:
  /// **'连接 PFM，把附件存到你的 PFM 空间'**
  String get settingsPfmHint;

  /// No description provided for @pfmConnectTitle.
  ///
  /// In zh, this message translates to:
  /// **'PFM 存储'**
  String get pfmConnectTitle;

  /// No description provided for @pfmConnectSubtitle.
  ///
  /// In zh, this message translates to:
  /// **'把附件存到你的 PFM 空间；未连接时继续使用本地存储。'**
  String get pfmConnectSubtitle;

  /// No description provided for @pfmBaseUrl.
  ///
  /// In zh, this message translates to:
  /// **'PFM 地址'**
  String get pfmBaseUrl;

  /// No description provided for @pfmBaseUrlHint.
  ///
  /// In zh, this message translates to:
  /// **'例如 https://pfm.example.com'**
  String get pfmBaseUrlHint;

  /// No description provided for @pfmPrefix.
  ///
  /// In zh, this message translates to:
  /// **'目录前缀'**
  String get pfmPrefix;

  /// No description provided for @pfmPrefixHint.
  ///
  /// In zh, this message translates to:
  /// **'例如 homekeeper（留空表示 PFM 根目录）'**
  String get pfmPrefixHint;

  /// No description provided for @pfmConnectButton.
  ///
  /// In zh, this message translates to:
  /// **'连接 PFM'**
  String get pfmConnectButton;

  /// No description provided for @pfmReconnectButton.
  ///
  /// In zh, this message translates to:
  /// **'重新连接'**
  String get pfmReconnectButton;

  /// No description provided for @pfmDisconnectButton.
  ///
  /// In zh, this message translates to:
  /// **'断开当前绑定'**
  String get pfmDisconnectButton;

  /// No description provided for @pfmOpeningBrowser.
  ///
  /// In zh, this message translates to:
  /// **'正在打开 PFM 授权页…'**
  String get pfmOpeningBrowser;

  /// No description provided for @pfmPending.
  ///
  /// In zh, this message translates to:
  /// **'等待你在 PFM 中确认授权…'**
  String get pfmPending;

  /// No description provided for @pfmConnected.
  ///
  /// In zh, this message translates to:
  /// **'已连接'**
  String get pfmConnected;

  /// No description provided for @pfmNotConnected.
  ///
  /// In zh, this message translates to:
  /// **'未连接'**
  String get pfmNotConnected;

  /// No description provided for @pfmSameAuthentikHint.
  ///
  /// In zh, this message translates to:
  /// **'PFM 与 Homekeeper 账号需要位于同一个 Authentik 系统中；有疑问请联系管理员。'**
  String get pfmSameAuthentikHint;

  /// No description provided for @pfmConnectFailed.
  ///
  /// In zh, this message translates to:
  /// **'连接 PFM 失败'**
  String get pfmConnectFailed;

  /// No description provided for @pfmOpenAuthPage.
  ///
  /// In zh, this message translates to:
  /// **'打开 PFM 授权页'**
  String get pfmOpenAuthPage;

  /// No description provided for @pfmCredentialsNote.
  ///
  /// In zh, this message translates to:
  /// **'断开后本机不再保存 PFM 凭据；如要彻底收回权限，请到 PFM 的应用凭据页撤销名为 homekeeper 的凭据。'**
  String get pfmCredentialsNote;

  /// No description provided for @pfmDisconnectTitle.
  ///
  /// In zh, this message translates to:
  /// **'断开 PFM 绑定'**
  String get pfmDisconnectTitle;

  /// No description provided for @pfmDisconnectMessage.
  ///
  /// In zh, this message translates to:
  /// **'断开后，已存到 PFM 的旧附件将无法读取，直到重新连接。确定断开吗？'**
  String get pfmDisconnectMessage;

  /// No description provided for @privacyDialogTitle.
  ///
  /// In zh, this message translates to:
  /// **'隐私政策与用户协议'**
  String get privacyDialogTitle;

  /// No description provided for @privacyDialogIntro.
  ///
  /// In zh, this message translates to:
  /// **'请仔细阅读并同意以下文件，以继续使用本应用：'**
  String get privacyDialogIntro;

  /// No description provided for @privacyUserAgreement.
  ///
  /// In zh, this message translates to:
  /// **'《用户协议》'**
  String get privacyUserAgreement;

  /// No description provided for @privacyPolicy.
  ///
  /// In zh, this message translates to:
  /// **'《隐私政策》'**
  String get privacyPolicy;

  /// No description provided for @privacyDialogHint.
  ///
  /// In zh, this message translates to:
  /// **'我们仅在您同意后处理必要的个人信息。您可以随时在“关于”页面查看相关文件。'**
  String get privacyDialogHint;

  /// No description provided for @privacyAgree.
  ///
  /// In zh, this message translates to:
  /// **'同意并继续'**
  String get privacyAgree;

  /// No description provided for @privacyDecline.
  ///
  /// In zh, this message translates to:
  /// **'暂不同意'**
  String get privacyDecline;

  /// No description provided for @privacyNoticePrefix.
  ///
  /// In zh, this message translates to:
  /// **'登录即表示您已阅读并同意'**
  String get privacyNoticePrefix;

  /// No description provided for @privacyAnd.
  ///
  /// In zh, this message translates to:
  /// **'和'**
  String get privacyAnd;

  /// No description provided for @privacyRequiredHint.
  ///
  /// In zh, this message translates to:
  /// **'您尚未同意隐私政策，暂时无法登录。请先阅读并同意。'**
  String get privacyRequiredHint;

  /// No description provided for @privacyReviewAction.
  ///
  /// In zh, this message translates to:
  /// **'查看并同意'**
  String get privacyReviewAction;

  /// No description provided for @privacyOpenFailed.
  ///
  /// In zh, this message translates to:
  /// **'无法打开法律文档，请检查网络或系统浏览器'**
  String get privacyOpenFailed;

  /// No description provided for @privacySaveFailed.
  ///
  /// In zh, this message translates to:
  /// **'无法保存隐私政策同意状态，请重试'**
  String get privacySaveFailed;

  /// No description provided for @privacyViewDocument.
  ///
  /// In zh, this message translates to:
  /// **'点按查看'**
  String get privacyViewDocument;

  /// No description provided for @privacyLoadFailed.
  ///
  /// In zh, this message translates to:
  /// **'无法加载法律文档'**
  String get privacyLoadFailed;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'zh'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
    case 'zh':
      return AppLocalizationsZh();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
