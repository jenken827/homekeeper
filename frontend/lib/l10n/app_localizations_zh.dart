// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for Chinese (`zh`).
class AppLocalizationsZh extends AppLocalizations {
  AppLocalizationsZh([String locale = 'zh']) : super(locale);

  @override
  String get appName => '生活管家';

  @override
  String get all => '全部';

  @override
  String get close => '关闭';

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
  String get bottomNavHome => '首页';

  @override
  String get bottomNavStats => '统计';

  @override
  String get bottomNavAssets => '资产';

  @override
  String get bottomNavDeal => '往来';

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
  String get aboutSubtitle => '家庭记账 · 物品库存 · 日程管理';

  @override
  String get aboutVersion => '版本号';

  @override
  String get aboutDescriptionTitle => '生活管家是什么？';

  @override
  String get aboutDescription =>
      '生活管家（Homekeeper）是一款可自托管的家庭生活管家：以记账为核心，同时管理家里的物品库存、临期食品、随手记与日常事务。数据保存在自己的服务器上，Android、iOS、HarmonyOS NEXT、Windows、macOS、Linux 与 Web 共享同一账号。';

  @override
  String get aboutSourceGithub => 'GitHub 源码';

  @override
  String get aboutSourceGitcode => 'GitCode 源码';

  @override
  String get aboutOpenSourceFailed => '无法打开链接';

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
  String get statsTrendTitle => '收支趋势';

  @override
  String get statsTrendByDay => '按天';

  @override
  String get statsTrendByMonth => '按月';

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
  String get accountType => '账户类型';

  @override
  String get accountTypeNormal => '普通账户';

  @override
  String get accountTypeDeal => '往来账户（先用后付）';

  @override
  String get assetsGroupAssets => '资产';

  @override
  String get assetsGroupLiabilities => '负债';

  @override
  String get assetsNet => '净资产';

  @override
  String get dealTitle => '往来';

  @override
  String get dealAdd => '新增往来';

  @override
  String get dealEdit => '编辑往来';

  @override
  String get dealDirection => '方向';

  @override
  String get dealReceivable => '应收（别人欠我）';

  @override
  String get dealPayable => '应付（我欠别人）';

  @override
  String get dealReceivableShort => '应收';

  @override
  String get dealPayableShort => '应付';

  @override
  String get dealKind => '场景';

  @override
  String get dealKindLoan => '借贷';

  @override
  String get dealKindAdvance => '垫付报销';

  @override
  String get dealKindPayLater => '先用后付';

  @override
  String get dealKindOther => '其他';

  @override
  String get dealCounterparty => '对方';

  @override
  String get dealAmount => '金额';

  @override
  String get dealEntryAccount => '往来账户';

  @override
  String get dealSettledHint => '已被结算核销';

  @override
  String get dealSettledAccountLocked => '该事项已被结算核销，往来账户不可修改；如需调整请删除后重建';

  @override
  String get dealAccount => '账户';

  @override
  String get dealDate => '发生日期';

  @override
  String get dealDueDate => '约定结清日';

  @override
  String get dealNote => '备注';

  @override
  String get dealRemaining => '剩余';

  @override
  String get dealAllocated => '已分配';

  @override
  String get dealUnallocated => '待分配';

  @override
  String get dealStatusOpen => '未结清';

  @override
  String get dealStatusPartial => '部分结清';

  @override
  String get dealStatusSettled => '已结清';

  @override
  String get dealOverdue => '已逾期';

  @override
  String dealAgeDays(int days) {
    return '已挂 $days 天';
  }

  @override
  String get dealMergeSettle => '合并结算';

  @override
  String get dealShowSettled => '显示已结清';

  @override
  String dealGroupCount(int count, int open) {
    return '$count 笔 · $open 笔未结清';
  }

  @override
  String get dealSettlementAmount => '结算金额';

  @override
  String get dealSettlementFee => '其中利息/手续费';

  @override
  String get dealAutoFifo => '自动核销（最早优先）';

  @override
  String get dealAutoFifoHint => '按发生日期从早到晚自动冲抵，无需逐条填写';

  @override
  String get dealManualAllocate => '手动指定';

  @override
  String get dealSettlementDetail => '逐条核销';

  @override
  String get dealAllocateAll => '全部核销';

  @override
  String get dealDetailTitle => '往来详情';

  @override
  String get dealNoSettlementYet => '还没有还款记录';

  @override
  String get dealSettle => '结算';

  @override
  String get dealSettlementTitle => '结算核销';

  @override
  String get dealSettlementCategory => '交易分类';

  @override
  String get dealSettlementCategoryHint =>
      '给自动生成的本金/利息流水指定分类，方便在流水里辨认（往来本金不计入收支统计）';

  @override
  String get dealSettleAccount => '结算账户';

  @override
  String get dealTransferAccount => '还款账户（先用后付）';

  @override
  String get dealFee => '利息/手续费';

  @override
  String get dealAll => '全部';

  @override
  String get dealSettlementHistory => '结算记录';

  @override
  String get dealDeleteEntrySettledHint =>
      '该事项已被结算核销：删除后会先把它从结算单里解绑，再自动重新核销那张结算单（结算金额不变，核销额度会让给其他未结清事项）。';

  @override
  String get dealDeleteEntryHint => '删除后该往来事项与它的发生交易都会消失；已结算的需先删除结算记录';

  @override
  String get dealDeleteSettlementHint => '删除后会撤销本次结算与关联交易，相关事项重新变为未结清';

  @override
  String get dealSummaryReceivable => '应收合计';

  @override
  String get dealSummaryPayable => '应付合计';

  @override
  String get dealOpenCount => '未结清';

  @override
  String get dealOverdueCount => '逾期';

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
  String get categoryIcon => '图标';

  @override
  String get categoryColor => '颜色';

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
  String get tagDeleteHint => '删除后，使用该标签的流水会失去这个标签（流水本身保留）';

  @override
  String get categoryDeleteHint => '删除后，该分类下的流水与周期性记账会变成「未分类」';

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
  String get recurringWeekday => '星期';

  @override
  String get recurringMonthDay => '每月几号';

  @override
  String get recurringTime => '执行时间';

  @override
  String get recurringEnabled => '启用';

  @override
  String get recurringRunNow => '立即执行';

  @override
  String recurringCronDaily(String time) {
    return '每天 $time';
  }

  @override
  String recurringCronWeekly(String weekday, String time) {
    return '每周$weekday $time';
  }

  @override
  String recurringCronMonthly(int day, String time) {
    return '每月$day日 $time';
  }

  @override
  String get recurringPeriodDaily => '每天';

  @override
  String get recurringPeriodWeekly => '每周';

  @override
  String get recurringPeriodMonthly => '每月';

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
  String get loginServerNotSet => '未设置';

  @override
  String loginServerLabel(String url) {
    return '服务器地址：$url';
  }

  @override
  String get serverConfigTitle => '设置后端 API 服务器';

  @override
  String get serverConfigHint => '请输入 API 服务器地址';

  @override
  String get serverConfigSaved => '服务器地址已保存';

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

  @override
  String get loginUsername => '用户名';

  @override
  String get loginPassword => '密码';

  @override
  String get loginUsernameRequired => '请输入用户名';

  @override
  String get loginPasswordRequired => '请输入密码';

  @override
  String get loginAccountHint => '账号由管理员通过命令行创建，暂不支持自助注册';

  @override
  String get loginServerRequired => '请先设置 API 服务器地址';

  @override
  String get settingsChangePassword => '修改密码';

  @override
  String get changePasswordTitle => '修改密码';

  @override
  String get changePasswordOld => '当前密码';

  @override
  String get changePasswordNew => '新密码';

  @override
  String get changePasswordConfirm => '确认新密码';

  @override
  String get changePasswordOldRequired => '请输入当前密码';

  @override
  String get changePasswordNewRequired => '请输入新密码';

  @override
  String get changePasswordMinLength => '密码至少 6 位';

  @override
  String get changePasswordSameAsOld => '新密码不能与当前密码相同';

  @override
  String get changePasswordMismatch => '两次输入的密码不一致';

  @override
  String get changePasswordSuccess => '密码已修改，其它设备需重新登录';

  @override
  String changePasswordFailed(String error) {
    return '修改失败: $error';
  }

  @override
  String get aiTitle => 'AI 助手';

  @override
  String get aiEmptyTitle => '用一句话记账';

  @override
  String get aiEmptyHint => '支持文字、语音、图片（小票 / 支付截图）；自动识别是记账、转账还是新建账户。';

  @override
  String get aiInputHint => '说一句话，例如：昨天用微信吃饭 58';

  @override
  String get aiSend => '发送';

  @override
  String get aiThinking => 'AI 正在处理…';

  @override
  String get aiNotConfigured => '还没有配置 AI 模型';

  @override
  String get aiNotConfiguredHint =>
      '服务端还没配好模型（config.yaml 的 agent 段），配好后回来即可对话。';

  @override
  String get aiConfigServerManaged =>
      '模型配置由服务端 config.yaml 的 agent 段统一维护（所有账号共用），这里只能看。';

  @override
  String get aiViewConfig => '查看配置';

  @override
  String get aiConfigure => '去配置';

  @override
  String get aiSettingsTitle => 'AI 模型设置';

  @override
  String get aiProvider => '提供商';

  @override
  String get aiBaseUrl => '接口地址';

  @override
  String get aiBaseUrlHint => '选择提供商后自动填充，可覆盖';

  @override
  String get aiModel => '主模型';

  @override
  String get aiModelHint => '如 deepseek-chat';

  @override
  String get aiApiKey => 'API Key';

  @override
  String get aiApiKeyHint => '只写不读；留空表示不修改';

  @override
  String get aiAsrModel => '语音识别模型';

  @override
  String get aiAsrOff => '不启用语音';

  @override
  String get aiVision => '允许图片理解（小票 / 支付截图）';

  @override
  String get aiAutoModel => '自动选择模型';

  @override
  String get aiAutoModelHint => '用主模型分析模型列表，按任务分层：意图路由、实体对齐、常规执行、兜底';

  @override
  String get aiPlanTitle => '自动分工';

  @override
  String get aiAnalyzeModels => '重新分析模型';

  @override
  String get aiAnalyzing => '正在用主模型分析模型列表…';

  @override
  String get aiMaxRounds => '最多工具轮次';

  @override
  String get aiTimeout => '超时（秒）';

  @override
  String get aiSave => '保存';

  @override
  String get aiSaved => '已保存';

  @override
  String get aiClearKey => '清除已保存的密钥';

  @override
  String get aiRecording => '正在录音';

  @override
  String get aiTapToStop => '点击停止';

  @override
  String get aiTranscribing => '正在识别语音…';

  @override
  String get aiRecordingTooShort => '录音太短，请再说一次';

  @override
  String get aiMicPermission => '无法使用麦克风，请检查系统权限';

  @override
  String get aiAttachImage => '图片';

  @override
  String get aiCamera => '拍照';

  @override
  String get aiGallery => '从相册选择';

  @override
  String get aiRemoveImage => '移除图片';

  @override
  String get aiImageTooLarge => '图片太大，请换一张';

  @override
  String get aiClearChat => '清空对话';

  @override
  String get aiClearChatConfirm => '确定清空当前对话？';

  @override
  String get aiVoiceUnsupported => '当前提供商不支持语音识别，请在设置里换一个模型';

  @override
  String get aiNeedModel => '请先配置 AI 模型';

  @override
  String get aiToolSteps => '本轮调用了';

  @override
  String get aiAutoRoute => '自动选模';

  @override
  String get aiRouteBy => '执行模型';

  @override
  String get aiIntent => '意图';

  @override
  String get aiCancel => '取消';

  @override
  String get aiError => '出错了';

  @override
  String get aiExample1 => '昨天用微信吃饭 58';

  @override
  String get aiExample2 => '从微信转 500 到招行';

  @override
  String get aiExample3 => '新建一个现金账户';

  @override
  String get aiExample4 => '这个月花在哪了';

  @override
  String get aiExample5 => '家里还有没有牛奶';

  @override
  String get aiProvidersFailed => '模型提供商列表加载失败';

  @override
  String get aiRetry => '重试';

  @override
  String get viewAll => '查看全部';

  @override
  String get bottomNavInventory => '库存';

  @override
  String get homeMonthBalance => '本月结余';

  @override
  String get homeIncome => '收入';

  @override
  String get homeExpense => '支出';

  @override
  String get homeExpiringTitle => '临期';

  @override
  String get homeExpiringEmpty => '未来 7 天没有要到期的东西';

  @override
  String get homeZeroTitle => '该补货了';

  @override
  String get homeRecentTransactions => '最近流水';

  @override
  String get inventoryTitle => '库存';

  @override
  String get inventorySearchHint => '搜物品';

  @override
  String get inventoryAdd => '新增物品';

  @override
  String get inventoryEdit => '编辑物品';

  @override
  String get inventoryEmpty => '还没有记录——点右上角 + 添加一个';

  @override
  String get inventoryFilterExpiring => '7 天内到期';

  @override
  String get inventoryFilterAvailable => '只看有货';

  @override
  String get inventoryFilterZero => '已用完';

  @override
  String get inventoryFilterLocation => '位置';

  @override
  String get inventoryFilterCategory => '分类';

  @override
  String get inventoryClearFilters => '清除筛选';

  @override
  String get inventoryFilterTitle => '筛选';

  @override
  String get inventoryFilterStatus => '状态';

  @override
  String get inventoryShowEmpty => '含已用完';

  @override
  String get inventoryApplyFilters => '应用筛选';

  @override
  String get inventoryEmptyHiddenHint => '已用完的物品默认不显示，可在右上角筛选里打开「含已用完」。';

  @override
  String get inventoryName => '名称';

  @override
  String get inventoryQty => '数量';

  @override
  String get inventoryUnit => '单位';

  @override
  String get inventoryUnitPiece => '件';

  @override
  String get inventoryCategory => '分类';

  @override
  String get inventoryLocation => '位置';

  @override
  String get inventoryLocationHint => '如 厨房/冰箱、卧室/衣柜';

  @override
  String get inventoryExpiry => '到期日';

  @override
  String get inventoryExpiryNone => '无到期日';

  @override
  String get inventoryExpired => '已过期';

  @override
  String get inventoryExpiresToday => '今天到期';

  @override
  String inventoryExpiresIn(int days) {
    return '$days 天后到期';
  }

  @override
  String get inventoryLotCount => '个批次';

  @override
  String get inventoryLots => '批次';

  @override
  String get inventoryNoLots => '还没有批次';

  @override
  String get inventoryLedger => '最近变动';

  @override
  String get inventoryNoLedger => '还没有变动记录';

  @override
  String get inventoryDeleteHint => '它的批次和变动记录也会一起删掉，且不能恢复。';

  @override
  String get inventoryConsume => '用掉';

  @override
  String get inventoryConsumeAll => '用完了';

  @override
  String get inventoryConsumeAllConfirm => '把这个物品的库存全部清空？';

  @override
  String get inventoryAdjust => '盘点';

  @override
  String get inventoryActualQty => '实际数量';

  @override
  String get inventoryLend => '借出';

  @override
  String get inventoryReturn => '已归还';

  @override
  String get inventoryDiscard => '丢弃';

  @override
  String get inventoryDonate => '送人';

  @override
  String get inventoryMove => '换位置';

  @override
  String get inventorySetExpiry => '设到期日';

  @override
  String get inventoryNote => '备注';

  @override
  String get inventoryNoteLendHint => '借给谁了';

  @override
  String get inventoryStatusActive => '在库';

  @override
  String get inventoryStatusLent => '已借出';

  @override
  String get inventoryStatusInUse => '在用';

  @override
  String get inventoryStatusLaundry => '待洗';

  @override
  String get inventoryStatusConsumed => '已用完';

  @override
  String get inventoryStatusExpired => '已过期';

  @override
  String get inventoryStatusDiscarded => '已丢弃';

  @override
  String get inventoryStatusDonated => '已送人';

  @override
  String get inventoryStatusLost => '已丢失';

  @override
  String get inventoryStatusRetired => '已退役';

  @override
  String get inventoryActionPurchase => '入库';

  @override
  String get inventoryActionConsume => '消耗';

  @override
  String get inventoryActionAdjust => '盘点';

  @override
  String get assetRecalculating => '正在重算余额…';

  @override
  String get assetRecalculateDone => '余额已重算';

  @override
  String assetRecalculateFailed(String error) {
    return '重算失败：$error';
  }

  @override
  String get authExpired => '登录已过期，请重新登录';

  @override
  String get statsStartDate => '开始日期';

  @override
  String get statsEndDate => '结束日期';

  @override
  String get aiOcrHint => '只有票据需要识别：在消息里写 ocr:1（第 1 张图），多张写 ocr:1,3；不写的图只当附件保存';

  @override
  String aiOcrImageIndex(int index) {
    return '第 $index 张';
  }

  @override
  String get invCatFoodNoodle => '面食';

  @override
  String get invCatFoodStaple => '主食';

  @override
  String get invCatFoodSeasoning => '调味';

  @override
  String get invCatFoodDrink => '饮料';

  @override
  String get invCatFoodSnack => '零食';

  @override
  String get invCatFoodEggDairy => '蛋奶';

  @override
  String get invCatFoodMeat => '肉类';

  @override
  String get invCatFoodVegetable => '蔬菜';

  @override
  String get invCatFoodFruit => '水果';

  @override
  String get invCatFoodFrozen => '冷冻';

  @override
  String get invCatHouseholdPaper => '纸品';

  @override
  String get invCatHouseholdCleaning => '清洁';

  @override
  String get invCatHouseholdBath => '洗护';

  @override
  String get invCatHealthMedicine => '药品';

  @override
  String get invCatClothingTop => '上装';

  @override
  String get invCatClothingBottom => '下装';

  @override
  String get invCatClothingUnderwear => '内衣';

  @override
  String get invCatClothingShoes => '鞋';

  @override
  String get invCatElectronicsComputer => '电脑外设';

  @override
  String get invCatElectronicsPhone => '手机数码';

  @override
  String get invCatElectronicsHome => '家电';

  @override
  String get invCatKitchenUtensil => '厨具';

  @override
  String get invCatStationery => '文具';

  @override
  String get invCatPetFood => '宠物';

  @override
  String get invCatUnset => '未分类';

  @override
  String get attachmentRetry => '重新加载';

  @override
  String get inventoryAddPhoto => '加图';

  @override
  String get invCatHouseholdFurniture => '家具';

  @override
  String get invCatHouseholdStorage => '收纳';

  @override
  String get invCatHouseholdDecor => '装饰';

  @override
  String get invCatTools => '工具';

  @override
  String get invCatBooks => '书籍';

  @override
  String get invCatSports => '运动';

  @override
  String get invCatToys => '玩具';

  @override
  String get invCatBaby => '母婴';

  @override
  String get invCatHousehold => '家居';

  @override
  String get invCatElectronics => '数码';

  @override
  String get invCatClothing => '衣物';

  @override
  String get invCatHealth => '健康';

  @override
  String get invCatKitchen => '厨房';

  @override
  String get invLocEntryway => '玄关';

  @override
  String get invLocShoeCabinet => '鞋柜';

  @override
  String get invLocShoeCabinetLeft => '左鞋柜';

  @override
  String get invLocShoeCabinetRight => '右鞋柜';

  @override
  String get invLocLayerBottom => '最下层';

  @override
  String get invLocBox => '收纳盒';

  @override
  String get invLocMyBigCompartment => '我的大格子';

  @override
  String get invLocPegboardBasket => '洞洞板收纳篮';

  @override
  String get invLocPegboard => '洞洞板';

  @override
  String get invLocBasket => '收纳篮';

  @override
  String get invLocLeft => '左侧';

  @override
  String get invLocRight => '右侧';

  @override
  String get invLocPenHolder => '笔筒';

  @override
  String get invLocKitchen => '厨房';

  @override
  String get invLocFridge => '冰箱';

  @override
  String get invLocFreezer => '冷冻室';

  @override
  String get invLocCabinet => '橱柜';

  @override
  String get invLocPantry => '食品柜';

  @override
  String get invLocCounter => '台面';

  @override
  String get invLocBedroom => '卧室';

  @override
  String get invLocWardrobe => '衣柜';

  @override
  String get invLocCloset => '衣帽间';

  @override
  String get invLocLivingRoom => '客厅';

  @override
  String get invLocBathroom => '卫生间';

  @override
  String get invLocBalcony => '阳台';

  @override
  String get invLocStorage => '储物间';

  @override
  String get invLocGarage => '车库';

  @override
  String get invLocStudy => '书房';

  @override
  String get invLocDiningRoom => '餐厅';

  @override
  String get invLocHallway => '走廊';

  @override
  String get invLocLaundry => '洗衣房';

  @override
  String get invLocShed => '工具房';

  @override
  String get invLocDesk => '书桌';

  @override
  String get invLocDrawer => '抽屉';

  @override
  String get invLocShelf => '架子';

  @override
  String get invLocTop => '顶层';

  @override
  String get invLocBottom => '底层';

  @override
  String get invLocMiddle => '中间';

  @override
  String get invLocCompartment => '格子';

  @override
  String invLocLayer(int n) {
    return '第 $n 层';
  }

  @override
  String get groupTitle => '群组共享';

  @override
  String get groupCreateHint => '创建群组后，可以把资金账户和库存物品标记为「群组共享」，与群组成员一起查看和记账。';

  @override
  String get groupCreate => '创建群组';

  @override
  String get groupName => '群组名称';

  @override
  String get groupNamePlaceholder => '例如：家庭账本、旅行小组';

  @override
  String get groupEmptyTitle => '还没有群组';

  @override
  String get groupOwner => '创建者';

  @override
  String get groupMemberLabel => '成员';

  @override
  String get groupReadOnly => '只读';

  @override
  String get groupReadWrite => '可记账';

  @override
  String get groupAddMember => '添加成员';

  @override
  String get groupAddMemberHint => '输入群组成员的登录用户名，对方需要已经有账号。';

  @override
  String get groupUsername => '用户名';

  @override
  String get groupRemove => '移出群组';

  @override
  String get groupRemoveConfirm => '确定把 TA 移出群组吗？移除后将看不到共享数据。';

  @override
  String get groupLeave => '退出群组';

  @override
  String get groupLeaveConfirm => '退出后你将看不到群组共享数据，确定吗？';

  @override
  String get groupDissolve => '解散群组';

  @override
  String get groupDissolveConfirm =>
      '解散后，共享账户和物品会回到各自创建者名下，共享流水也会归属到账户创建者。确定解散？';

  @override
  String get groupNoMembers => '还没有其他成员，添加群组成员开始共享';

  @override
  String get groupPermission => '权限';

  @override
  String get groupManage => '管理群组';

  @override
  String get groupSaved => '已保存';

  @override
  String get groupMemberAdded => '已添加成员';

  @override
  String get scopeMine => '我的';

  @override
  String get scopeGroup => '群组';

  @override
  String get scopePrivate => '私有';

  @override
  String get scopeGroupShared => '群组共享';

  @override
  String get sharedBadge => '群组';

  @override
  String get sharedAccount => '群组共享账户';

  @override
  String get sharedItem => '群组共享物品';

  @override
  String get shareWithGroup => '共享给群组';

  @override
  String get shareWithGroupHint => '开启后群组成员可查看；有可记账权限的成员还能记账或操作库存。';

  @override
  String get shareToGroup => '共享到群组';

  @override
  String get sharePrivateOnly => '只有自己能看';

  @override
  String get shareWithGroupShared => '已共享，群组成员都能看到；有写权限的成员还能记账和操作库存。';

  @override
  String get groupNoneYet => '还没有群组。先在「设置 → 群组」里建一个，再回来共享。';

  @override
  String get onlyCreatorCanEdit => '只有创建者可以修改、删除或改变共享范围';

  @override
  String get recordedBy => '记账人';

  @override
  String get groupStatsHint => '统计范围：群组共享账户上的全部流水';

  @override
  String get bottomNavNotes => '记录';

  @override
  String get noteTitle => '随手记';

  @override
  String get noteNotebookAdd => '新建日记本';

  @override
  String get noteNotebookName => '日记本名称';

  @override
  String get noteNotebookRename => '重命名';

  @override
  String get noteNotebookDelete => '删除日记本';

  @override
  String noteNotebookDeleteConfirm(Object name) {
    return '删除「$name」？里面的记录会一起隐藏（不再出现在记录列表和搜索里）。';
  }

  @override
  String get noteNotebookEmpty => '还没有日记本，点右下角新建一个';

  @override
  String get noteNotebookShared => '群组共享';

  @override
  String noteEntryCount(Object count) {
    return '$count 条记录';
  }

  @override
  String get noteShareTitle => '共享范围';

  @override
  String get noteSharePrivate => '仅自己可见';

  @override
  String get noteShareNoGroup => '还没有可写的群组，先在「设置 → 群组」里创建。';

  @override
  String get noteEntriesEmpty => '还没有记录，写一条吧';

  @override
  String get noteComposerHint => '写点什么……';

  @override
  String get noteComposerTodoHint => '每行一条待办';

  @override
  String get noteComposerTableHint => '第一行表头，用 | 分隔；后续每行一条数据';

  @override
  String get noteSend => '发送';

  @override
  String get noteKindText => '文字';

  @override
  String get noteKindTodo => '待办';

  @override
  String get noteKindTable => '表格';

  @override
  String get noteKindImage => '图片';

  @override
  String get noteDeleteConfirm => '把这条记录移入回收站？';

  @override
  String get notePurge => '彻底删除';

  @override
  String get notePurgeConfirm => '彻底删除后不能恢复，确定吗？';

  @override
  String get noteRestore => '恢复';

  @override
  String get noteTrashTitle => '回收站';

  @override
  String get noteTrashEmpty => '回收站是空的';

  @override
  String get noteSearchTitle => '搜索记录';

  @override
  String get noteSearchHint => '输入关键词，搜索全部日记本';

  @override
  String get noteSearchEmpty => '没有找到相关记录';

  @override
  String get noteEditText => '编辑文字';

  @override
  String get noteEditTodo => '编辑待办（每行一条）';

  @override
  String get noteEditTable => '编辑表格';

  @override
  String get noteEditCaption => '编辑图片说明';

  @override
  String get noteImagePickFailed => '图片处理失败';

  @override
  String get noteKindFile => '文件';

  @override
  String get noteKindAudio => '语音';

  @override
  String get noteAttach => '添加附件';

  @override
  String get noteFileTooLarge => '文件太大（上限 25 MB）';

  @override
  String get noteFilePickFailed => '文件读取或上传失败';

  @override
  String get noteFileLoadFailed => '文件加载失败';

  @override
  String get noteAudioLoadFailed => '语音加载失败';

  @override
  String get noteAudioPlayFailed => '语音播放失败';

  @override
  String get noteSaveFileFailed => '保存文件失败';

  @override
  String get noteSaved => '已保存';

  @override
  String noteCalendarTitle(Object month, Object year) {
    return '$year年$month月';
  }

  @override
  String get noteCalendarPickDay => '选一天查看当天的记录';

  @override
  String get moduleFinance => '资金管理';

  @override
  String get moduleItems => '物品管理';

  @override
  String get moduleEvents => '日程管理';

  @override
  String get bottomNavFinance => '资金';

  @override
  String get bottomNavItems => '物品';

  @override
  String get bottomNavEvents => '日程';

  @override
  String get quickActions => '常用功能';

  @override
  String get quickRecurring => '周期记账';

  @override
  String get quickCategories => '分类';

  @override
  String get quickTags => '标签';

  @override
  String eventHubSummary(int notebooks, int entries) {
    return '$notebooks 本日记本 · $entries 条记录';
  }

  @override
  String get refresh => '刷新';

  @override
  String get retry => '重试';

  @override
  String get noteAutoTodoHint =>
      '内置待办本：消息会自动变成待办；标题以 08.12 开头会加入日程，点右侧循环图标设为每年提醒';

  @override
  String get noteTodoYearlyOn => '已设为每年提醒，点击取消';

  @override
  String get noteTodoYearlyOff => '设为每年提醒（长驻待办）';

  @override
  String get noteBuiltinTodo => '自动待办';

  @override
  String get noteScheduleTitle => '日程提醒';

  @override
  String noteScheduleCardSummary(int today, int total) {
    return '今天 $today 条 · 共 $total 条';
  }

  @override
  String get noteScheduleCardEmpty => '在待办标题开头写 08.12 会自动加入日程';

  @override
  String get noteScheduleCardError => '日程加载失败，点此重试';

  @override
  String get noteScheduleOverdue => '已逾期';

  @override
  String get noteScheduleToday => '今天';

  @override
  String get noteScheduleUpcoming => '即将到来';

  @override
  String get noteScheduleYearly => '每年';

  @override
  String get noteScheduleEmpty => '还没有日程提醒';

  @override
  String get noteScheduleEmptyHint =>
      '在待办标题开头写 mm.dd（如 08.12 妈妈生日）会自动加入；点待办右侧的循环图标可设为每年提醒，适合作生日等长驻待办。';

  @override
  String get locationCardTitle => '位置轨迹';

  @override
  String get locationCardSubtitle => '打开 App 自动记录，位置变化时继续记录';

  @override
  String get locationTitle => '位置轨迹';

  @override
  String get locationStatusRecording => '正在记录';

  @override
  String get locationStatusStarting => '正在获取定位...';

  @override
  String get locationStatusIdle => '未在记录';

  @override
  String get locationStatusPermissionDenied => '未授权定位';

  @override
  String get locationStatusPermissionDeniedForever => '定位权限已被拒绝';

  @override
  String get locationStatusServiceDisabled => '系统定位服务未开启';

  @override
  String get locationStatusError => '定位失败';

  @override
  String get locationPermissionTitle => '需要定位权限';

  @override
  String get locationPermissionMessage => '用于记录位置轨迹；位置和日记相互独立，不记日记也会记录位置变化。';

  @override
  String get locationPermissionWebHint => '请在浏览器站点设置中允许定位';

  @override
  String get locationEnable => '开启定位';

  @override
  String get locationOpenSettings => '打开系统设置';

  @override
  String get locationRefresh => '刷新';

  @override
  String get locationEmpty => '还没有位置记录';

  @override
  String get locationEmptyHint => '打开 App 后会自动记录一次；位置变化时会继续记录';

  @override
  String get locationRangeToday => '今天';

  @override
  String get locationRangeWeek => '近 7 天';

  @override
  String get locationRangeMonth => '近 30 天';

  @override
  String locationPointCount(int count) {
    return '$count 个位置点';
  }

  @override
  String locationPendingCount(int count) {
    return '$count 条待上传';
  }

  @override
  String locationLastCaptured(String time) {
    return '最近记录 $time';
  }

  @override
  String locationLastSync(String time) {
    return '最近上传 $time';
  }

  @override
  String get locationGeocode => '解析地址';

  @override
  String get locationGeocoding => '正在解析...';

  @override
  String get locationNoAddress => '暂无地址';

  @override
  String get locationAddressSourceAmap => '高德';

  @override
  String get locationSelectHint => '点地图上的点查看时间与地址';

  @override
  String get locationTime => '时间';

  @override
  String get locationCoordinates => '经纬度';

  @override
  String get locationAccuracy => '精度';

  @override
  String get locationDevice => '设备';

  @override
  String get locationSource => '来源';

  @override
  String get locationSourceAppOpen => '打开 App';

  @override
  String get locationSourceMovement => '位置变化';

  @override
  String get locationSourceUnknown => '其他';

  @override
  String get locationClose => '关闭';

  @override
  String get locationMapAttribution => 'OpenStreetMap 贡献者';

  @override
  String get locationMapSourceOsm => 'OSM 底图';

  @override
  String locationTruncated(int shown, int total) {
    return '只显示最新 $shown 个，共 $total 个';
  }

  @override
  String get locationRetry => '重试';

  @override
  String get locationCoordinatesWgs84 => 'WGS-84 坐标';

  @override
  String get locationCoordinatesGcj02 => 'GCJ-02 坐标';

  @override
  String get loginOidcButton => '使用 Authentik 登录';

  @override
  String get loginOidcWaiting => '请在浏览器中完成登录…';

  @override
  String get loginOidcOpenBrowserFailed => '无法打开浏览器，请检查系统默认浏览器设置';

  @override
  String get loginOidcTimeout => '等待登录超时，请重试';

  @override
  String get loginOr => '或';

  @override
  String get loginLocalDisabled => '本地密码登录已关闭，请使用 Authentik 登录';

  @override
  String get settingsPfm => 'PFM 存储';

  @override
  String get settingsPfmHint => '连接 PFM，把附件存到你的 PFM 空间';

  @override
  String get pfmConnectTitle => 'PFM 存储';

  @override
  String get pfmConnectSubtitle => '把附件存到你的 PFM 空间；未连接时继续使用本地存储。';

  @override
  String get pfmBaseUrl => 'PFM 地址';

  @override
  String get pfmBaseUrlHint => '例如 https://pfm.example.com';

  @override
  String get pfmPrefix => '目录前缀';

  @override
  String get pfmPrefixHint => '例如 homekeeper（留空表示 PFM 根目录）';

  @override
  String get pfmConnectButton => '连接 PFM';

  @override
  String get pfmReconnectButton => '重新连接';

  @override
  String get pfmDisconnectButton => '断开当前绑定';

  @override
  String get pfmOpeningBrowser => '正在打开 PFM 授权页…';

  @override
  String get pfmPending => '等待你在 PFM 中确认授权…';

  @override
  String get pfmConnected => '已连接';

  @override
  String get pfmNotConnected => '未连接';

  @override
  String get pfmSameAuthentikHint =>
      'PFM 与 Homekeeper 账号需要位于同一个 Authentik 系统中；有疑问请联系管理员。';

  @override
  String get pfmConnectFailed => '连接 PFM 失败';

  @override
  String get pfmOpenAuthPage => '打开 PFM 授权页';

  @override
  String get pfmCredentialsNote =>
      '断开后本机不再保存 PFM 凭据；如要彻底收回权限，请到 PFM 的应用凭据页撤销名为 homekeeper 的凭据。';

  @override
  String get pfmDisconnectTitle => '断开 PFM 绑定';

  @override
  String get pfmDisconnectMessage => '断开后，已存到 PFM 的旧附件将无法读取，直到重新连接。确定断开吗？';

  @override
  String get privacyDialogTitle => '隐私政策与用户协议';

  @override
  String get privacyDialogIntro => '请仔细阅读并同意以下文件，以继续使用本应用：';

  @override
  String get privacyUserAgreement => '《用户协议》';

  @override
  String get privacyPolicy => '《隐私政策》';

  @override
  String get privacyDialogHint => '我们仅在您同意后处理必要的个人信息。您可以随时在“关于”页面查看相关文件。';

  @override
  String get privacyAgree => '同意并继续';

  @override
  String get privacyDecline => '暂不同意';

  @override
  String get privacyNoticePrefix => '登录即表示您已阅读并同意';

  @override
  String get privacyAnd => '和';

  @override
  String get privacyRequiredHint => '您尚未同意隐私政策，暂时无法登录。请先阅读并同意。';

  @override
  String get privacyReviewAction => '查看并同意';

  @override
  String get privacyOpenFailed => '无法打开法律文档，请检查网络或系统浏览器';

  @override
  String get privacySaveFailed => '无法保存隐私政策同意状态，请重试';

  @override
  String get privacyViewDocument => '点按查看';

  @override
  String get privacyLoadFailed => '无法加载法律文档';
}
