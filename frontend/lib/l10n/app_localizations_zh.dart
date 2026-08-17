// ignore: unused_import
import 'package:intl/intl.dart' as intl;
import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Chinese (`zh`).
class AppLocalizationsZh extends AppLocalizations {
  AppLocalizationsZh([String locale = 'zh']) : super(locale);

  @override
  String get appName => '记账本';

  @override
  String get all => '全部';

  @override
  String get cancel => '取消';

  @override
  String get save => '保存';

  @override
  String get delete => '删除';

  @override
  String get edit => '编辑';

  @override
  String get confirm => '确定';

  @override
  String get loading => '加载中...';

  @override
  String get noData => '暂无数据';

  @override
  String get error => '错误';

  @override
  String get bottomNavTransactions => '流水';

  @override
  String get bottomNavStats => '统计';

  @override
  String get bottomNavAssets => '资产';

  @override
  String get bottomNavBorrowLend => '借还';

  @override
  String get bottomNavSettings => '设置';

  @override
  String get settingsTitle => '设置';

  @override
  String get settingsCategory => '分类管理';

  @override
  String get settingsTag => '标签管理';

  @override
  String get settingsRecurring => '周期性记账';

  @override
  String get settingsTheme => '主题';

  @override
  String get settingsLanguage => '语言';

  @override
  String get settingsAbout => '关于';

  @override
  String get settingsLogout => '退出登录';

  @override
  String get settingsLogoutConfirm => '确认退出';

  @override
  String get settingsLogoutMessage => '确定要退出登录吗？';

  @override
  String get settingsLogoutSuccess => '退出';

  @override
  String get themeTitle => '主题';

  @override
  String get themeMode => '主题模式';

  @override
  String get themeModeLight => '浅色';

  @override
  String get themeModeDark => '深色';

  @override
  String get themeModeSystem => '跟随系统';

  @override
  String get themeColor => '主题颜色';

  @override
  String get themeRandom => '随机';

  @override
  String get themeRandomDesc => '每次启动将随机选择主题颜色';

  @override
  String get languageTitle => '语言';

  @override
  String get languageCurrent => '当前语言';

  @override
  String get languageChinese => '中文';

  @override
  String get languageEnglish => 'English';

  @override
  String get aboutTitle => '关于';

  @override
  String get aboutVersionInfo => '版本信息';

  @override
  String get aboutVersion => '版本号';

  @override
  String get aboutBuildNumber => '构建号';

  @override
  String get aboutAppInfo => '应用信息';

  @override
  String get aboutAppName => '应用名称';

  @override
  String get aboutPackageName => '包名';

  @override
  String get aboutTechStack => '技术栈';

  @override
  String get aboutFrontend => '前端框架';

  @override
  String get aboutBackend => '后端框架';

  @override
  String get aboutDatabase => '数据库';

  @override
  String get transactionTitle => '交易流水';

  @override
  String get transactionAdd => '记一笔';

  @override
  String get transactionEdit => '编辑交易';

  @override
  String get transactionTypeExpense => '支出';

  @override
  String get transactionTypeIncome => '收入';

  @override
  String get transactionTypeTransfer => '转账';

  @override
  String get transactionAmount => '金额';

  @override
  String get transactionAccount => '资产账户';

  @override
  String get transactionFromAccount => '转出账户';

  @override
  String get transactionToAccount => '转入账户';

  @override
  String get transactionCategory => '分类';

  @override
  String get transactionTag => '标签';

  @override
  String get transactionDate => '日期';

  @override
  String get transactionNote => '备注';

  @override
  String get transactionNoData => '暂无交易记录';

  @override
  String get transactionRetry => '重试';

  @override
  String get transactionDeleteConfirm => '确认删除';

  @override
  String get transactionDeleteMessage => '确定要删除这条交易记录吗？';

  @override
  String get transactionCopyAndEdit => '复制并修改';

  @override
  String get transactionSelectCategory => '请选择分类';

  @override
  String get transactionSelectAccount => '请选择资产账户';

  @override
  String get transactionSelectTransferAccount => '请选择转入账户';

  @override
  String get transactionSameAccountError => '转出和转入账户不能相同';

  @override
  String get transactionEnterAmount => '请输入金额';

  @override
  String get transactionTransfer => '转账';

  @override
  String get transactionUnspecified => '未分类';

  @override
  String get statsTitle => '统计';

  @override
  String get statsPeriodMonthly => '按月/年';

  @override
  String get statsPeriodCustom => '自定义区间';

  @override
  String get statsMonth => '月';

  @override
  String get statsYear => '年';

  @override
  String get statsIncome => '收入';

  @override
  String get statsExpense => '支出';

  @override
  String get statsBalance => '结余';

  @override
  String get statsCategoryStats => '分类统计';

  @override
  String get statsAccountExpense => '账户支出分布';

  @override
  String get statsAccountIncome => '账户收入分布';

  @override
  String get statsTagExpense => '标签支出统计';

  @override
  String get statsTagIncome => '标签收入统计';

  @override
  String get assetTitle => '资产';

  @override
  String get assetTotalAssets => '总资产';

  @override
  String get assetTotalIncome => '总收入';

  @override
  String get assetTotalExpense => '总支出';

  @override
  String get assetAdd => '添加账户';

  @override
  String get assetEdit => '编辑账户';

  @override
  String get assetName => '账户名称';

  @override
  String get assetBalance => '当前余额';

  @override
  String get assetNote => '备注';

  @override
  String get assetIcon => '图标';

  @override
  String get assetColor => '颜色';

  @override
  String get borrowLendTitle => '借还';

  @override
  String get borrowLendBorrow => '借入';

  @override
  String get borrowLendLend => '借出';

  @override
  String get borrowLendAdd => '添加借还';

  @override
  String get borrowLendEdit => '编辑借还';

  @override
  String get borrowLendAmount => '金额';

  @override
  String get borrowLendCounterparty => '对方';

  @override
  String get borrowLendAccount => '资产账户';

  @override
  String get borrowLendDate => '日期';

  @override
  String get borrowLendNote => '备注';

  @override
  String get borrowLendReturned => '已还清';

  @override
  String get borrowLendNotReturned => '未还清';

  @override
  String get borrowLendRepaymentTitle => '归还记录';

  @override
  String get borrowLendAddRepayment => '添加归还';

  @override
  String get borrowLendRepaid => '已还';

  @override
  String get borrowLendRemaining => '剩余';

  @override
  String get borrowLendSettled => '已还清';

  @override
  String get borrowLendNotSettled => '未还清';

  @override
  String get more => '更多';

  @override
  String get categoryTitle => '分类管理';

  @override
  String get categoryAdd => '添加分类';

  @override
  String get categoryEdit => '编辑分类';

  @override
  String get categoryName => '分类名称';

  @override
  String get categoryType => '分类类型';

  @override
  String get categoryIcon => '图标';

  @override
  String get categoryColor => '颜色';

  @override
  String get categorySystem => '系统预设';

  @override
  String get categoryCustom => '自定义';

  @override
  String get tagTitle => '标签管理';

  @override
  String get tagAdd => '添加标签';

  @override
  String get tagEdit => '编辑标签';

  @override
  String get tagName => '标签名称';

  @override
  String get tagColor => '颜色';

  @override
  String get tagUsageCount => '使用次数';

  @override
  String get recurringTitle => '周期性记账';

  @override
  String get recurringAdd => '添加周期性记账';

  @override
  String get recurringEdit => '编辑周期性记账';

  @override
  String get recurringName => '名称';

  @override
  String get recurringAmount => '金额';

  @override
  String get recurringType => '类型';

  @override
  String get recurringCategory => '分类';

  @override
  String get recurringAccount => '资产账户';

  @override
  String get recurringCron => '执行周期';

  @override
  String get recurringEnabled => '启用';

  @override
  String get recurringRunNow => '立即执行';

  @override
  String get loginTitle => '登录';

  @override
  String get loginWelcome => '欢迎';

  @override
  String get loginSubtitle => '登录以继续';

  @override
  String get loginButton => '登录';

  @override
  String get loginSigningIn => '登录中...';

  @override
  String loginFailed(String error) {
    return '登录失败: $error';
  }

  @override
  String get loginConfigCasdoor => '配置 Casdoor 认证服务';

  @override
  String get loginServerNotSet => '未设置';

  @override
  String loginServerLabel(String url) {
    return 'API Server: $url';
  }

  @override
  String get loginConfigHint => '请先配置 Casdoor 认证服务和 API 服务器';

  @override
  String loginSuccess(String name) {
    return '登录成功: $name';
  }

  @override
  String loginError(String error) {
    return '登录错误: $error';
  }

  @override
  String get serverConfigTitle => '设置后端 API 服务器';

  @override
  String get serverConfigHint => '请输入 API 服务器地址';

  @override
  String get serverConfigSaved => '服务器地址已保存';

  @override
  String get casdoorConfigTitle => 'Casdoor 配置';

  @override
  String get casdoorConfigHeader => '配置 Casdoor 服务';

  @override
  String get casdoorConfigSubtitle => '请输入 Casdoor 服务器信息';

  @override
  String get casdoorServerUrl => '服务器地址';

  @override
  String get casdoorServerUrlHint => '例如 casdoor.example.com';

  @override
  String get casdoorServerUrlEmpty => '请输入服务器地址';

  @override
  String get casdoorClientId => '客户端 ID';

  @override
  String get casdoorClientIdHint => '例如 74c38b3900f2a528b7c2';

  @override
  String get casdoorClientIdEmpty => '请输入客户端 ID';

  @override
  String get casdoorOrgName => '组织名称';

  @override
  String get casdoorOrgNameHint => '例如 org_jk';

  @override
  String get casdoorOrgNameEmpty => '请输入组织名称';

  @override
  String get casdoorAppName => '应用名称';

  @override
  String get casdoorAppNameHint => '例如 app_fs';

  @override
  String get casdoorAppNameEmpty => '请输入应用名称';

  @override
  String get casdoorSaving => '保存中...';

  @override
  String get casdoorSaved => '配置已保存';

  @override
  String casdoorSaveFailed(String error) {
    return '保存失败: $error';
  }

  @override
  String get quickAdd => '新增';

  @override
  String get quickAddAccount => '快速添加账户';

  @override
  String get quickAddCategory => '快速添加分类';

  @override
  String get quickAddTag => '快速添加标签';

  @override
  String get accountName => '账户名称';

  @override
  String get accountBalance => '当前余额';

  @override
  String get selectIcon => '选择图标';

  @override
  String get selectColor => '选择颜色';
}
