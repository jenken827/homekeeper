// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appName => 'HomeKeeper';

  @override
  String get all => 'All';

  @override
  String get close => 'Close';

  @override
  String get cancel => 'Cancel';

  @override
  String get save => 'Save';

  @override
  String get delete => 'Delete';

  @override
  String get edit => 'Edit';

  @override
  String get confirm => 'Confirm';

  @override
  String get loading => 'Loading...';

  @override
  String get noData => 'No data';

  @override
  String get error => 'Error';

  @override
  String get bottomNavTransactions => 'Transactions';

  @override
  String get bottomNavHome => 'Home';

  @override
  String get bottomNavStats => 'Stats';

  @override
  String get bottomNavAssets => 'Assets';

  @override
  String get bottomNavDeal => 'Deals';

  @override
  String get bottomNavSettings => 'Settings';

  @override
  String get settingsTitle => 'Settings';

  @override
  String get settingsCategory => 'Category Management';

  @override
  String get settingsTag => 'Tag Management';

  @override
  String get settingsRecurring => 'Recurring Transactions';

  @override
  String get settingsTheme => 'Theme';

  @override
  String get settingsLanguage => 'Language';

  @override
  String get settingsAbout => 'About';

  @override
  String get settingsLogout => 'Logout';

  @override
  String get settingsLogoutConfirm => 'Confirm Logout';

  @override
  String get settingsLogoutMessage => 'Are you sure you want to logout?';

  @override
  String get settingsLogoutSuccess => 'Logout';

  @override
  String get themeTitle => 'Theme';

  @override
  String get themeMode => 'Theme Mode';

  @override
  String get themeModeLight => 'Light';

  @override
  String get themeModeDark => 'Dark';

  @override
  String get themeModeSystem => 'System';

  @override
  String get themeColor => 'Theme Color';

  @override
  String get themeRandom => 'Random';

  @override
  String get themeRandomDesc =>
      'A random theme color will be selected on each launch';

  @override
  String get languageTitle => 'Language';

  @override
  String get languageCurrent => 'Current Language';

  @override
  String get languageChinese => '中文';

  @override
  String get languageEnglish => 'English';

  @override
  String get aboutTitle => 'About';

  @override
  String get aboutSubtitle => 'Money · Inventory · Schedule';

  @override
  String get aboutVersion => 'Version';

  @override
  String get aboutDescriptionTitle => 'What is Homekeeper?';

  @override
  String get aboutDescription =>
      'Homekeeper is a self-hosted family life manager: expense tracking at its core, plus home inventory, expiring food, notes, and everyday chores. Data lives on your own server, and Android, iOS, HarmonyOS NEXT, Windows, macOS, Linux, and Web share the same account.';

  @override
  String get aboutSourceGithub => 'GitHub Source';

  @override
  String get aboutSourceGitcode => 'GitCode Source';

  @override
  String get aboutOpenSourceFailed => 'Unable to open link';

  @override
  String get transactionTitle => 'Transactions';

  @override
  String get transactionAdd => 'Add Transaction';

  @override
  String get transactionEdit => 'Edit Transaction';

  @override
  String get transactionTypeExpense => 'Expense';

  @override
  String get transactionTypeIncome => 'Income';

  @override
  String get transactionTypeTransfer => 'Transfer';

  @override
  String get transactionAmount => 'Amount';

  @override
  String get transactionAccount => 'Account';

  @override
  String get transactionFromAccount => 'From Account';

  @override
  String get transactionToAccount => 'To Account';

  @override
  String get transactionCategory => 'Category';

  @override
  String get transactionTag => 'Tag';

  @override
  String get transactionDate => 'Date';

  @override
  String get transactionNote => 'Note';

  @override
  String get transactionNoData => 'No transactions';

  @override
  String get transactionRetry => 'Retry';

  @override
  String get transactionDeleteConfirm => 'Confirm Delete';

  @override
  String get transactionDeleteMessage =>
      'Are you sure you want to delete this transaction?';

  @override
  String get transactionCopyAndEdit => 'Copy and Edit';

  @override
  String get transactionSelectCategory => 'Please select a category';

  @override
  String get transactionSelectAccount => 'Please select an account';

  @override
  String get transactionSelectTransferAccount =>
      'Please select a transfer account';

  @override
  String get transactionSameAccountError =>
      'From and To accounts cannot be the same';

  @override
  String get transactionEnterAmount => 'Please enter amount';

  @override
  String get transactionTransfer => 'Transfer';

  @override
  String get transactionUnspecified => 'Uncategorized';

  @override
  String get statsTitle => 'Statistics';

  @override
  String get statsPeriodMonthly => 'Month/Year';

  @override
  String get statsPeriodCustom => 'Custom Range';

  @override
  String get statsMonth => 'Month';

  @override
  String get statsYear => 'Year';

  @override
  String get statsTrendTitle => 'Trend';

  @override
  String get statsTrendByDay => 'daily';

  @override
  String get statsTrendByMonth => 'monthly';

  @override
  String get statsIncome => 'Income';

  @override
  String get statsExpense => 'Expense';

  @override
  String get statsBalance => 'Balance';

  @override
  String get statsCategoryStats => 'Category Statistics';

  @override
  String get statsAccountExpense => 'Account Expense Distribution';

  @override
  String get statsAccountIncome => 'Account Income Distribution';

  @override
  String get statsTagExpense => 'Tag Expense Statistics';

  @override
  String get statsTagIncome => 'Tag Income Statistics';

  @override
  String get assetTitle => 'Assets';

  @override
  String get assetTotalAssets => 'Total Assets';

  @override
  String get assetTotalIncome => 'Total Income';

  @override
  String get assetTotalExpense => 'Total Expense';

  @override
  String get assetAdd => 'Add Account';

  @override
  String get assetEdit => 'Edit Account';

  @override
  String get assetName => 'Account Name';

  @override
  String get assetBalance => 'Current Balance';

  @override
  String get assetNote => 'Note';

  @override
  String get assetIcon => 'Icon';

  @override
  String get assetColor => 'Color';

  @override
  String get accountType => 'Account Type';

  @override
  String get accountTypeNormal => 'Normal';

  @override
  String get accountTypeDeal => 'Pay-later (credit card, BNPL)';

  @override
  String get assetsGroupAssets => 'Assets';

  @override
  String get assetsGroupLiabilities => 'Liabilities';

  @override
  String get assetsNet => 'Net Worth';

  @override
  String get dealTitle => 'Deals';

  @override
  String get dealAdd => 'Add Deal';

  @override
  String get dealEdit => 'Edit Deal';

  @override
  String get dealDirection => 'Direction';

  @override
  String get dealReceivable => 'Receivable (owed to me)';

  @override
  String get dealPayable => 'Payable (I owe)';

  @override
  String get dealReceivableShort => 'Receivable';

  @override
  String get dealPayableShort => 'Payable';

  @override
  String get dealKind => 'Kind';

  @override
  String get dealKindLoan => 'Loan';

  @override
  String get dealKindAdvance => 'Advance/Reimburse';

  @override
  String get dealKindPayLater => 'Pay Later';

  @override
  String get dealKindOther => 'Other';

  @override
  String get dealCounterparty => 'Counterparty';

  @override
  String get dealAmount => 'Amount';

  @override
  String get dealEntryAccount => 'Deal account';

  @override
  String get dealSettledHint => 'Settled';

  @override
  String get dealSettledAccountLocked =>
      'This item is settled; its deal account cannot be changed. Delete and recreate it instead.';

  @override
  String get dealAccount => 'Account';

  @override
  String get dealDate => 'Date';

  @override
  String get dealDueDate => 'Due Date';

  @override
  String get dealNote => 'Note';

  @override
  String get dealRemaining => 'Remaining';

  @override
  String get dealAllocated => 'Allocated';

  @override
  String get dealUnallocated => 'Unallocated';

  @override
  String get dealStatusOpen => 'Open';

  @override
  String get dealStatusPartial => 'Partial';

  @override
  String get dealStatusSettled => 'Settled';

  @override
  String get dealOverdue => 'Overdue';

  @override
  String dealAgeDays(int days) {
    return '$days days open';
  }

  @override
  String get dealMergeSettle => 'Settle multiple';

  @override
  String get dealShowSettled => 'Show settled';

  @override
  String dealGroupCount(int count, int open) {
    return '$count items · $open open';
  }

  @override
  String get dealSettlementAmount => 'Settlement amount';

  @override
  String get dealSettlementFee => 'Of which interest/fee';

  @override
  String get dealAutoFifo => 'Auto allocate (oldest first)';

  @override
  String get dealAutoFifoHint =>
      'Write off from the earliest record automatically';

  @override
  String get dealManualAllocate => 'Allocate manually';

  @override
  String get dealSettlementDetail => 'Per-item allocation';

  @override
  String get dealAllocateAll => 'Allocate all';

  @override
  String get dealDetailTitle => 'Deal detail';

  @override
  String get dealNoSettlementYet => 'No repayments yet';

  @override
  String get dealSettle => 'Settle';

  @override
  String get dealSettlementTitle => 'Settle / Allocate';

  @override
  String get dealSettlementCategory => 'Category';

  @override
  String get dealSettlementCategoryHint =>
      'Category for the auto-generated transaction (deal principal is excluded from income/expense stats)';

  @override
  String get dealSettleAccount => 'Settlement Account';

  @override
  String get dealTransferAccount => 'Repay To (pay-later account)';

  @override
  String get dealFee => 'Interest / Fee';

  @override
  String get dealAll => 'All';

  @override
  String get dealSettlementHistory => 'Settlements';

  @override
  String get dealDeleteEntrySettledHint =>
      'This item has been settled. Deleting it will unbind it from the settlement and re-run the allocation for that settlement (the settlement amount stays the same; the credit goes to other open items).';

  @override
  String get dealDeleteEntryHint =>
      'Deleting removes this deal and its originating transaction. Settled deals require deleting the settlement first.';

  @override
  String get dealDeleteSettlementHint =>
      'Deleting reverses this settlement and its transactions; the related deals become open again.';

  @override
  String get dealSummaryReceivable => 'Total Receivable';

  @override
  String get dealSummaryPayable => 'Total Payable';

  @override
  String get dealOpenCount => 'Open';

  @override
  String get dealOverdueCount => 'Overdue';

  @override
  String get more => 'More';

  @override
  String get categoryTitle => 'Category Management';

  @override
  String get categoryAdd => 'Add Category';

  @override
  String get categoryEdit => 'Edit Category';

  @override
  String get categoryName => 'Category Name';

  @override
  String get categoryIcon => 'Icon';

  @override
  String get categoryColor => 'Color';

  @override
  String get tagTitle => 'Tag Management';

  @override
  String get tagAdd => 'Add Tag';

  @override
  String get tagEdit => 'Edit Tag';

  @override
  String get tagName => 'Tag Name';

  @override
  String get tagColor => 'Color';

  @override
  String get tagUsageCount => 'Usage Count';

  @override
  String get tagDeleteHint =>
      'Transactions using this tag will lose it. The transactions themselves are kept.';

  @override
  String get categoryDeleteHint =>
      'Transactions and recurring entries in this category will become \"Uncategorized\".';

  @override
  String get recurringTitle => 'Recurring Transactions';

  @override
  String get recurringAdd => 'Add Recurring';

  @override
  String get recurringEdit => 'Edit Recurring';

  @override
  String get recurringName => 'Name';

  @override
  String get recurringAmount => 'Amount';

  @override
  String get recurringType => 'Type';

  @override
  String get recurringCategory => 'Category';

  @override
  String get recurringAccount => 'Account';

  @override
  String get recurringCron => 'Schedule';

  @override
  String get recurringWeekday => 'Weekday';

  @override
  String get recurringMonthDay => 'Day of Month';

  @override
  String get recurringTime => 'Run Time';

  @override
  String get recurringEnabled => 'Enabled';

  @override
  String get recurringRunNow => 'Run Now';

  @override
  String recurringCronDaily(String time) {
    return 'Daily at $time';
  }

  @override
  String recurringCronWeekly(String weekday, String time) {
    return 'Weekly on $weekday at $time';
  }

  @override
  String recurringCronMonthly(int day, String time) {
    return 'Monthly on day $day at $time';
  }

  @override
  String get recurringPeriodDaily => 'Daily';

  @override
  String get recurringPeriodWeekly => 'Weekly';

  @override
  String get recurringPeriodMonthly => 'Monthly';

  @override
  String get loginWelcome => 'Welcome';

  @override
  String get loginSubtitle => 'Sign in to continue';

  @override
  String get loginButton => 'Login';

  @override
  String get loginSigningIn => 'Signing in...';

  @override
  String loginFailed(String error) {
    return 'Login failed: $error';
  }

  @override
  String get loginServerNotSet => 'Not set';

  @override
  String loginServerLabel(String url) {
    return 'API Server: $url';
  }

  @override
  String get serverConfigTitle => 'Set API Server';

  @override
  String get serverConfigHint => 'Enter API server URL';

  @override
  String get serverConfigSaved => 'Server URL saved';

  @override
  String get quickAdd => 'Add';

  @override
  String get quickAddAccount => 'Quick Add Account';

  @override
  String get quickAddCategory => 'Quick Add Category';

  @override
  String get quickAddTag => 'Quick Add Tag';

  @override
  String get accountName => 'Account Name';

  @override
  String get accountBalance => 'Current Balance';

  @override
  String get selectIcon => 'Select Icon';

  @override
  String get selectColor => 'Select Color';

  @override
  String get loginUsername => 'Username';

  @override
  String get loginPassword => 'Password';

  @override
  String get loginUsernameRequired => 'Please enter your username';

  @override
  String get loginPasswordRequired => 'Please enter your password';

  @override
  String get loginAccountHint =>
      'Accounts are created by the administrator via CLI; self-registration is disabled';

  @override
  String get loginServerRequired => 'Please set the API server address first';

  @override
  String get settingsChangePassword => 'Change password';

  @override
  String get changePasswordTitle => 'Change password';

  @override
  String get changePasswordOld => 'Current password';

  @override
  String get changePasswordNew => 'New password';

  @override
  String get changePasswordConfirm => 'Confirm new password';

  @override
  String get changePasswordOldRequired => 'Please enter your current password';

  @override
  String get changePasswordNewRequired => 'Please enter a new password';

  @override
  String get changePasswordMinLength =>
      'Password must be at least 6 characters';

  @override
  String get changePasswordSameAsOld =>
      'New password must differ from the current one';

  @override
  String get changePasswordMismatch => 'The two passwords do not match';

  @override
  String get changePasswordSuccess =>
      'Password changed; other devices must sign in again';

  @override
  String changePasswordFailed(String error) {
    return 'Change failed: $error';
  }

  @override
  String get aiTitle => 'AI Assistant';

  @override
  String get aiEmptyTitle => 'Book it with one sentence';

  @override
  String get aiEmptyHint =>
      'Text, voice or a photo (receipt / payment screenshot). It figures out whether to log a transaction, transfer money or create an account.';

  @override
  String get aiInputHint =>
      'Say something, e.g. lunch with WeChat yesterday 58';

  @override
  String get aiSend => 'Send';

  @override
  String get aiThinking => 'AI is working…';

  @override
  String get aiNotConfigured => 'No AI model configured';

  @override
  String get aiNotConfiguredHint =>
      'No model is configured on the server yet (agent section of config.yaml).';

  @override
  String get aiConfigServerManaged =>
      'Model settings live in the server\'s config.yaml (agent section) and are shared by all accounts; this page is read-only.';

  @override
  String get aiViewConfig => 'View settings';

  @override
  String get aiConfigure => 'Configure';

  @override
  String get aiSettingsTitle => 'AI model settings';

  @override
  String get aiProvider => 'Provider';

  @override
  String get aiBaseUrl => 'Base URL';

  @override
  String get aiBaseUrlHint => 'Filled from the provider; you can override it';

  @override
  String get aiModel => 'Primary model';

  @override
  String get aiModelHint => 'e.g. deepseek-chat';

  @override
  String get aiApiKey => 'API Key';

  @override
  String get aiApiKeyHint => 'Write-only; leave blank to keep the existing key';

  @override
  String get aiAsrModel => 'Speech model';

  @override
  String get aiAsrOff => 'Voice off';

  @override
  String get aiVision =>
      'Allow image understanding (receipts / payment screenshots)';

  @override
  String get aiAutoModel => 'Automatically pick models';

  @override
  String get aiAutoModelHint =>
      'The primary model analyzes the model list and assigns intent routing, entity alignment, routine execution and fallback.';

  @override
  String get aiPlanTitle => 'Model assignment';

  @override
  String get aiAnalyzeModels => 'Re-analyze models';

  @override
  String get aiAnalyzing => 'The primary model is analyzing the model list…';

  @override
  String get aiMaxRounds => 'Max tool rounds';

  @override
  String get aiTimeout => 'Timeout (seconds)';

  @override
  String get aiSave => 'Save';

  @override
  String get aiSaved => 'Saved';

  @override
  String get aiClearKey => 'Clear saved key';

  @override
  String get aiRecording => 'Recording';

  @override
  String get aiTapToStop => 'Tap to stop';

  @override
  String get aiTranscribing => 'Transcribing…';

  @override
  String get aiRecordingTooShort => 'Recording too short, please try again';

  @override
  String get aiMicPermission =>
      'Microphone unavailable, check system permissions';

  @override
  String get aiAttachImage => 'Image';

  @override
  String get aiCamera => 'Camera';

  @override
  String get aiGallery => 'Choose from gallery';

  @override
  String get aiRemoveImage => 'Remove image';

  @override
  String get aiImageTooLarge => 'Image is too large, pick another one';

  @override
  String get aiClearChat => 'Clear chat';

  @override
  String get aiClearChatConfirm => 'Clear the current conversation?';

  @override
  String get aiVoiceUnsupported =>
      'This provider does not support speech recognition; pick another model in settings';

  @override
  String get aiNeedModel => 'Configure an AI model first';

  @override
  String get aiToolSteps => 'Tools used';

  @override
  String get aiAutoRoute => 'Auto models';

  @override
  String get aiRouteBy => 'Executor';

  @override
  String get aiIntent => 'Intent';

  @override
  String get aiCancel => 'Cancel';

  @override
  String get aiError => 'Error';

  @override
  String get aiExample1 => 'Lunch with WeChat yesterday 58';

  @override
  String get aiExample2 => 'Transfer 500 from WeChat to the bank';

  @override
  String get aiExample3 => 'Create a cash account';

  @override
  String get aiExample4 => 'Where did this month\'s money go';

  @override
  String get aiExample5 => 'Do we still have milk at home';

  @override
  String get aiProvidersFailed => 'Failed to load the provider list';

  @override
  String get aiRetry => 'Retry';

  @override
  String get viewAll => 'View all';

  @override
  String get bottomNavInventory => 'Items';

  @override
  String get homeMonthBalance => 'Balance this month';

  @override
  String get homeIncome => 'Income';

  @override
  String get homeExpense => 'Expense';

  @override
  String get homeExpiringTitle => 'Expiring soon';

  @override
  String get homeExpiringEmpty => 'Nothing expires in the next 7 days';

  @override
  String get homeZeroTitle => 'Time to restock';

  @override
  String get homeRecentTransactions => 'Recent transactions';

  @override
  String get inventoryTitle => 'Inventory';

  @override
  String get inventorySearchHint => 'Search items';

  @override
  String get inventoryAdd => 'Add item';

  @override
  String get inventoryEdit => 'Edit item';

  @override
  String get inventoryEmpty => 'Nothing tracked yet — tap + to add one';

  @override
  String get inventoryFilterExpiring => 'Expiring in 7 days';

  @override
  String get inventoryFilterAvailable => 'In stock only';

  @override
  String get inventoryFilterZero => 'Out of stock';

  @override
  String get inventoryFilterLocation => 'Location';

  @override
  String get inventoryFilterCategory => 'Category';

  @override
  String get inventoryClearFilters => 'Clear filters';

  @override
  String get inventoryFilterTitle => 'Filter';

  @override
  String get inventoryFilterStatus => 'Status';

  @override
  String get inventoryShowEmpty => 'Include used-up';

  @override
  String get inventoryApplyFilters => 'Apply filters';

  @override
  String get inventoryEmptyHiddenHint =>
      'Used-up items are hidden by default. Turn on “Include used-up” in the filter.';

  @override
  String get inventoryName => 'Name';

  @override
  String get inventoryQty => 'Quantity';

  @override
  String get inventoryUnit => 'Unit';

  @override
  String get inventoryUnitPiece => 'pcs';

  @override
  String get inventoryCategory => 'Category';

  @override
  String get inventoryLocation => 'Location';

  @override
  String get inventoryLocationHint => 'e.g. kitchen/fridge, bedroom/wardrobe';

  @override
  String get inventoryExpiry => 'Expires';

  @override
  String get inventoryExpiryNone => 'No expiry';

  @override
  String get inventoryExpired => 'Expired';

  @override
  String get inventoryExpiresToday => 'Expires today';

  @override
  String inventoryExpiresIn(int days) {
    return 'Expires in $days days';
  }

  @override
  String get inventoryLotCount => 'batches';

  @override
  String get inventoryLots => 'Batches';

  @override
  String get inventoryNoLots => 'No batches yet';

  @override
  String get inventoryLedger => 'Recent activity';

  @override
  String get inventoryNoLedger => 'No activity yet';

  @override
  String get inventoryDeleteHint =>
      'Its batches and activity will be deleted as well. This cannot be undone.';

  @override
  String get inventoryConsume => 'Consume';

  @override
  String get inventoryConsumeAll => 'Used up';

  @override
  String get inventoryConsumeAllConfirm => 'Clear all stock of this item?';

  @override
  String get inventoryAdjust => 'Stocktake';

  @override
  String get inventoryActualQty => 'Actual quantity';

  @override
  String get inventoryLend => 'Lend out';

  @override
  String get inventoryReturn => 'Returned';

  @override
  String get inventoryDiscard => 'Discard';

  @override
  String get inventoryDonate => 'Give away';

  @override
  String get inventoryMove => 'Move';

  @override
  String get inventorySetExpiry => 'Set expiry';

  @override
  String get inventoryNote => 'Note';

  @override
  String get inventoryNoteLendHint => 'Who borrowed it';

  @override
  String get inventoryStatusActive => 'In stock';

  @override
  String get inventoryStatusLent => 'Lent';

  @override
  String get inventoryStatusInUse => 'In use';

  @override
  String get inventoryStatusLaundry => 'To wash';

  @override
  String get inventoryStatusConsumed => 'Used up';

  @override
  String get inventoryStatusExpired => 'Expired';

  @override
  String get inventoryStatusDiscarded => 'Discarded';

  @override
  String get inventoryStatusDonated => 'Given away';

  @override
  String get inventoryStatusLost => 'Lost';

  @override
  String get inventoryStatusRetired => 'Retired';

  @override
  String get inventoryActionPurchase => 'Stock in';

  @override
  String get inventoryActionConsume => 'Consumed';

  @override
  String get inventoryActionAdjust => 'Stocktake';

  @override
  String get assetRecalculating => 'Recalculating…';

  @override
  String get assetRecalculateDone => 'Balances recalculated';

  @override
  String assetRecalculateFailed(String error) {
    return 'Recalculate failed: $error';
  }

  @override
  String get authExpired => 'Session expired, please sign in again';

  @override
  String get statsStartDate => 'Start date';

  @override
  String get statsEndDate => 'End date';

  @override
  String get aiOcrHint =>
      'Only receipts need OCR: add ocr:1 for the 1st image (ocr:1,3 for several). Images without it are stored as attachments';

  @override
  String aiOcrImageIndex(int index) {
    return 'Image $index';
  }

  @override
  String get invCatFoodNoodle => 'Noodles & pasta';

  @override
  String get invCatFoodStaple => 'Staples';

  @override
  String get invCatFoodSeasoning => 'Seasoning';

  @override
  String get invCatFoodDrink => 'Drinks';

  @override
  String get invCatFoodSnack => 'Snacks';

  @override
  String get invCatFoodEggDairy => 'Eggs & dairy';

  @override
  String get invCatFoodMeat => 'Meat';

  @override
  String get invCatFoodVegetable => 'Vegetables';

  @override
  String get invCatFoodFruit => 'Fruit';

  @override
  String get invCatFoodFrozen => 'Frozen';

  @override
  String get invCatHouseholdPaper => 'Paper goods';

  @override
  String get invCatHouseholdCleaning => 'Cleaning';

  @override
  String get invCatHouseholdBath => 'Bath & care';

  @override
  String get invCatHealthMedicine => 'Medicine';

  @override
  String get invCatClothingTop => 'Tops';

  @override
  String get invCatClothingBottom => 'Bottoms';

  @override
  String get invCatClothingUnderwear => 'Underwear';

  @override
  String get invCatClothingShoes => 'Shoes';

  @override
  String get invCatElectronicsComputer => 'Computer gear';

  @override
  String get invCatElectronicsPhone => 'Phones & gadgets';

  @override
  String get invCatElectronicsHome => 'Appliances';

  @override
  String get invCatKitchenUtensil => 'Kitchenware';

  @override
  String get invCatStationery => 'Stationery';

  @override
  String get invCatPetFood => 'Pet food';

  @override
  String get invCatUnset => 'Uncategorized';

  @override
  String get attachmentRetry => 'Reload';

  @override
  String get inventoryAddPhoto => 'Add photo';

  @override
  String get invCatHouseholdFurniture => 'Furniture';

  @override
  String get invCatHouseholdStorage => 'Storage';

  @override
  String get invCatHouseholdDecor => 'Decor';

  @override
  String get invCatTools => 'Tools';

  @override
  String get invCatBooks => 'Books';

  @override
  String get invCatSports => 'Sports';

  @override
  String get invCatToys => 'Toys';

  @override
  String get invCatBaby => 'Baby';

  @override
  String get invCatHousehold => 'Household';

  @override
  String get invCatElectronics => 'Electronics';

  @override
  String get invCatClothing => 'Clothing';

  @override
  String get invCatHealth => 'Health';

  @override
  String get invCatKitchen => 'Kitchen';

  @override
  String get invLocEntryway => 'Entryway';

  @override
  String get invLocShoeCabinet => 'Shoe cabinet';

  @override
  String get invLocShoeCabinetLeft => 'Left shoe cabinet';

  @override
  String get invLocShoeCabinetRight => 'Right shoe cabinet';

  @override
  String get invLocLayerBottom => 'Bottom layer';

  @override
  String get invLocBox => 'Box';

  @override
  String get invLocMyBigCompartment => 'My large compartment';

  @override
  String get invLocPegboardBasket => 'Pegboard basket';

  @override
  String get invLocPegboard => 'Pegboard';

  @override
  String get invLocBasket => 'Basket';

  @override
  String get invLocLeft => 'Left side';

  @override
  String get invLocRight => 'Right side';

  @override
  String get invLocPenHolder => 'Pen holder';

  @override
  String get invLocKitchen => 'Kitchen';

  @override
  String get invLocFridge => 'Fridge';

  @override
  String get invLocFreezer => 'Freezer';

  @override
  String get invLocCabinet => 'Cabinet';

  @override
  String get invLocPantry => 'Pantry';

  @override
  String get invLocCounter => 'Counter';

  @override
  String get invLocBedroom => 'Bedroom';

  @override
  String get invLocWardrobe => 'Wardrobe';

  @override
  String get invLocCloset => 'Closet';

  @override
  String get invLocLivingRoom => 'Living room';

  @override
  String get invLocBathroom => 'Bathroom';

  @override
  String get invLocBalcony => 'Balcony';

  @override
  String get invLocStorage => 'Storage room';

  @override
  String get invLocGarage => 'Garage';

  @override
  String get invLocStudy => 'Study';

  @override
  String get invLocDiningRoom => 'Dining room';

  @override
  String get invLocHallway => 'Hallway';

  @override
  String get invLocLaundry => 'Laundry';

  @override
  String get invLocShed => 'Shed';

  @override
  String get invLocDesk => 'Desk';

  @override
  String get invLocDrawer => 'Drawer';

  @override
  String get invLocShelf => 'Shelf';

  @override
  String get invLocTop => 'Top';

  @override
  String get invLocBottom => 'Bottom';

  @override
  String get invLocMiddle => 'Middle';

  @override
  String get invLocCompartment => 'Compartment';

  @override
  String invLocLayer(int n) {
    return 'Layer $n';
  }

  @override
  String get groupTitle => 'Group sharing';

  @override
  String get groupCreateHint =>
      'Create a group to mark accounts and inventory items as shared, so group members can view and record together.';

  @override
  String get groupCreate => 'Create group';

  @override
  String get groupName => 'Group name';

  @override
  String get groupNamePlaceholder => 'e.g. Household, Trip group';

  @override
  String get groupEmptyTitle => 'No group yet';

  @override
  String get groupOwner => 'Owner';

  @override
  String get groupMemberLabel => 'Member';

  @override
  String get groupReadOnly => 'Read only';

  @override
  String get groupReadWrite => 'Can edit';

  @override
  String get groupAddMember => 'Add member';

  @override
  String get groupAddMemberHint =>
      'Enter the group member\'s login username. They must already have an account.';

  @override
  String get groupUsername => 'Username';

  @override
  String get groupRemove => 'Remove from group';

  @override
  String get groupRemoveConfirm =>
      'Remove this member? They will lose access to shared data.';

  @override
  String get groupLeave => 'Leave group';

  @override
  String get groupLeaveConfirm =>
      'Leave this group? You will no longer see shared data.';

  @override
  String get groupDissolve => 'Dissolve group';

  @override
  String get groupDissolveConfirm =>
      'Shared accounts and items will return to their creators, and shared transactions will be assigned to the account creator. Dissolve?';

  @override
  String get groupNoMembers =>
      'No other members yet. Add members to start sharing.';

  @override
  String get groupPermission => 'Permission';

  @override
  String get groupManage => 'Manage group';

  @override
  String get groupSaved => 'Saved';

  @override
  String get groupMemberAdded => 'Member added';

  @override
  String get scopeMine => 'Mine';

  @override
  String get scopeGroup => 'Group';

  @override
  String get scopePrivate => 'Private';

  @override
  String get scopeGroupShared => 'Group shared';

  @override
  String get sharedBadge => 'Group';

  @override
  String get sharedAccount => 'Group account';

  @override
  String get sharedItem => 'Group item';

  @override
  String get shareWithGroup => 'Share with group';

  @override
  String get shareWithGroupHint =>
      'Group members can view it; members with edit permission can also record transactions or manage inventory.';

  @override
  String get shareToGroup => 'Share with group';

  @override
  String get sharePrivateOnly => 'Only you can see it';

  @override
  String get shareWithGroupShared =>
      'Shared: every member can see it, and members with write access can record transactions and manage stock.';

  @override
  String get groupNoneYet =>
      'No group yet. Create one under Settings → Groups, then come back to share.';

  @override
  String get onlyCreatorCanEdit =>
      'Only the creator can edit, delete, or change sharing';

  @override
  String get recordedBy => 'Recorded by';

  @override
  String get groupStatsHint =>
      'Scope: all transactions on group-shared accounts';

  @override
  String get bottomNavNotes => 'Notes';

  @override
  String get noteTitle => 'Notes';

  @override
  String get noteNotebookAdd => 'New notebook';

  @override
  String get noteNotebookName => 'Notebook name';

  @override
  String get noteNotebookRename => 'Rename';

  @override
  String get noteNotebookDelete => 'Delete notebook';

  @override
  String noteNotebookDeleteConfirm(Object name) {
    return 'Delete \"$name\"? Its entries will be hidden from lists and search.';
  }

  @override
  String get noteNotebookEmpty =>
      'No notebooks yet. Tap the button to create one';

  @override
  String get noteNotebookShared => 'Shared with group';

  @override
  String noteEntryCount(Object count) {
    return '$count entries';
  }

  @override
  String get noteShareTitle => 'Sharing';

  @override
  String get noteSharePrivate => 'Only me';

  @override
  String get noteShareNoGroup =>
      'No writable group yet. Create one in Settings → Group first.';

  @override
  String get noteEntriesEmpty => 'No entries yet. Write something';

  @override
  String get noteComposerHint => 'Write something…';

  @override
  String get noteComposerTodoHint => 'One todo per line';

  @override
  String get noteComposerTableHint =>
      'First line is the header; separate cells with |';

  @override
  String get noteSend => 'Send';

  @override
  String get noteKindText => 'Text';

  @override
  String get noteKindTodo => 'Todo';

  @override
  String get noteKindTable => 'Table';

  @override
  String get noteKindImage => 'Image';

  @override
  String get noteDeleteConfirm => 'Move this entry to trash?';

  @override
  String get notePurge => 'Delete forever';

  @override
  String get notePurgeConfirm => 'This cannot be undone. Continue?';

  @override
  String get noteRestore => 'Restore';

  @override
  String get noteTrashTitle => 'Trash';

  @override
  String get noteTrashEmpty => 'Trash is empty';

  @override
  String get noteSearchTitle => 'Search notes';

  @override
  String get noteSearchHint => 'Search all notebooks';

  @override
  String get noteSearchEmpty => 'No matching entries';

  @override
  String get noteEditText => 'Edit text';

  @override
  String get noteEditTodo => 'Edit todos (one per line)';

  @override
  String get noteEditTable => 'Edit table';

  @override
  String get noteEditCaption => 'Edit image caption';

  @override
  String get noteImagePickFailed => 'Image processing failed';

  @override
  String get noteKindFile => 'File';

  @override
  String get noteKindAudio => 'Audio';

  @override
  String get noteAttach => 'Attach';

  @override
  String get noteFileTooLarge => 'File is too large (max 25 MB)';

  @override
  String get noteFilePickFailed => 'Failed to read or upload file';

  @override
  String get noteFileLoadFailed => 'Failed to load file';

  @override
  String get noteAudioLoadFailed => 'Failed to load audio';

  @override
  String get noteAudioPlayFailed => 'Failed to play audio';

  @override
  String get noteSaveFileFailed => 'Failed to save file';

  @override
  String get noteSaved => 'Saved';

  @override
  String noteCalendarTitle(Object month, Object year) {
    return '$year-$month';
  }

  @override
  String get noteCalendarPickDay => 'Pick a day to see its entries';

  @override
  String get moduleFinance => 'Money';

  @override
  String get moduleItems => 'Items';

  @override
  String get moduleEvents => 'Schedule';

  @override
  String get bottomNavFinance => 'Money';

  @override
  String get bottomNavItems => 'Items';

  @override
  String get bottomNavEvents => 'Schedule';

  @override
  String get quickActions => 'Quick actions';

  @override
  String get quickRecurring => 'Recurring';

  @override
  String get quickCategories => 'Categories';

  @override
  String get quickTags => 'Tags';

  @override
  String eventHubSummary(int notebooks, int entries) {
    return '$notebooks notebooks · $entries entries';
  }

  @override
  String get refresh => 'Refresh';

  @override
  String get retry => 'Retry';

  @override
  String get noteAutoTodoHint =>
      'Built-in todo notebook: messages become todos automatically. A title starting with 08.12 joins the schedule; tap the repeat icon to remind every year.';

  @override
  String get noteTodoYearlyOn => 'Yearly reminder on. Tap to turn off';

  @override
  String get noteTodoYearlyOff => 'Remind every year (long-lived todo)';

  @override
  String get noteBuiltinTodo => 'Auto todo';

  @override
  String get noteScheduleTitle => 'Schedule';

  @override
  String noteScheduleCardSummary(int today, int total) {
    return '$today today · $total total';
  }

  @override
  String get noteScheduleCardEmpty =>
      'Start a todo title with 08.12 to add it to the schedule';

  @override
  String get noteScheduleCardError => 'Failed to load schedule. Tap to retry';

  @override
  String get noteScheduleOverdue => 'Overdue';

  @override
  String get noteScheduleToday => 'Today';

  @override
  String get noteScheduleUpcoming => 'Upcoming';

  @override
  String get noteScheduleYearly => 'Yearly';

  @override
  String get noteScheduleEmpty => 'No schedule reminders yet';

  @override
  String get noteScheduleEmptyHint =>
      'Start a todo title with mm.dd (e.g. 08.12 Mom\'s birthday) to add it automatically. Tap the repeat icon on a todo to remind every year, ideal for birthdays and other long-lived todos.';

  @override
  String get locationCardTitle => 'Location';

  @override
  String get locationCardSubtitle =>
      'Records on app open and when location changes';

  @override
  String get locationTitle => 'Location history';

  @override
  String get locationStatusRecording => 'Recording';

  @override
  String get locationStatusStarting => 'Getting location...';

  @override
  String get locationStatusIdle => 'Not recording';

  @override
  String get locationStatusPermissionDenied =>
      'Location permission not granted';

  @override
  String get locationStatusPermissionDeniedForever =>
      'Location permission denied';

  @override
  String get locationStatusServiceDisabled => 'Location services are off';

  @override
  String get locationStatusError => 'Location failed';

  @override
  String get locationPermissionTitle => 'Location permission required';

  @override
  String get locationPermissionMessage =>
      'Used to record location history. Location and notes are independent; location changes are recorded even without a note.';

  @override
  String get locationPermissionWebHint =>
      'Allow location in the browser site settings';

  @override
  String get locationEnable => 'Enable location';

  @override
  String get locationOpenSettings => 'Open system settings';

  @override
  String get locationRefresh => 'Refresh';

  @override
  String get locationEmpty => 'No location points yet';

  @override
  String get locationEmptyHint =>
      'Open the app to record once; movement keeps recording';

  @override
  String get locationRangeToday => 'Today';

  @override
  String get locationRangeWeek => 'Last 7 days';

  @override
  String get locationRangeMonth => 'Last 30 days';

  @override
  String locationPointCount(int count) {
    return '$count points';
  }

  @override
  String locationPendingCount(int count) {
    return '$count pending uploads';
  }

  @override
  String locationLastCaptured(String time) {
    return 'Last captured $time';
  }

  @override
  String locationLastSync(String time) {
    return 'Last uploaded $time';
  }

  @override
  String get locationGeocode => 'Look up address';

  @override
  String get locationGeocoding => 'Looking up...';

  @override
  String get locationNoAddress => 'No address';

  @override
  String get locationAddressSourceAmap => 'AMap';

  @override
  String get locationSelectHint =>
      'Tap a point on the map to see time and address';

  @override
  String get locationTime => 'Time';

  @override
  String get locationCoordinates => 'Coordinates';

  @override
  String get locationAccuracy => 'Accuracy';

  @override
  String get locationDevice => 'Device';

  @override
  String get locationSource => 'Source';

  @override
  String get locationSourceAppOpen => 'App open';

  @override
  String get locationSourceMovement => 'Location change';

  @override
  String get locationSourceUnknown => 'Other';

  @override
  String get locationClose => 'Close';

  @override
  String get locationMapAttribution => 'OpenStreetMap contributors';

  @override
  String get locationMapSourceOsm => 'OSM base map';

  @override
  String locationTruncated(int shown, int total) {
    return 'Showing latest $shown of $total points';
  }

  @override
  String get locationRetry => 'Retry';

  @override
  String get locationCoordinatesWgs84 => 'WGS-84 coordinates';

  @override
  String get locationCoordinatesGcj02 => 'GCJ-02 coordinates';

  @override
  String get loginOidcButton => 'Sign in with Authentik';

  @override
  String get loginOidcWaiting => 'Complete sign-in in your browser…';

  @override
  String get loginOidcOpenBrowserFailed =>
      'Could not open the browser. Check your system default browser.';

  @override
  String get loginOidcTimeout =>
      'Timed out waiting for sign-in. Please try again.';

  @override
  String get loginOr => 'or';

  @override
  String get loginLocalDisabled =>
      'Password sign-in is disabled. Use Authentik to sign in.';

  @override
  String get settingsPfm => 'PFM storage';

  @override
  String get settingsPfmHint =>
      'Connect PFM to store attachments in your PFM space';

  @override
  String get pfmConnectTitle => 'PFM storage';

  @override
  String get pfmConnectSubtitle =>
      'Store attachments in your PFM space. Local storage is used until connected.';

  @override
  String get pfmBaseUrl => 'PFM URL';

  @override
  String get pfmBaseUrlHint => 'e.g. https://pfm.example.com';

  @override
  String get pfmPrefix => 'Folder prefix';

  @override
  String get pfmPrefixHint => 'e.g. homekeeper (empty means PFM root)';

  @override
  String get pfmConnectButton => 'Connect PFM';

  @override
  String get pfmReconnectButton => 'Reconnect';

  @override
  String get pfmDisconnectButton => 'Disconnect';

  @override
  String get pfmOpeningBrowser => 'Opening the PFM authorization page…';

  @override
  String get pfmPending => 'Waiting for you to confirm in PFM…';

  @override
  String get pfmConnected => 'Connected';

  @override
  String get pfmNotConnected => 'Not connected';

  @override
  String get pfmSameAuthentikHint =>
      'PFM and Homekeeper accounts must be in the same Authentik system. Contact your administrator if you are unsure.';

  @override
  String get pfmConnectFailed => 'Failed to connect PFM';

  @override
  String get pfmOpenAuthPage => 'Open PFM authorization page';

  @override
  String get pfmCredentialsNote =>
      'After disconnecting, no PFM credential is stored on this device. To fully revoke access, revoke the credential named homekeeper in PFM.';

  @override
  String get pfmDisconnectTitle => 'Disconnect PFM';

  @override
  String get pfmDisconnectMessage =>
      'After disconnecting, existing attachments stored in PFM cannot be read until you reconnect. Disconnect anyway?';

  @override
  String get privacyDialogTitle => 'Privacy Policy and User Agreement';

  @override
  String get privacyDialogIntro =>
      'Please read and agree to the following documents before continuing:';

  @override
  String get privacyUserAgreement => 'User Agreement';

  @override
  String get privacyPolicy => 'Privacy Policy';

  @override
  String get privacyDialogHint =>
      'We process necessary personal information only after you consent. You can review these documents on the About page at any time.';

  @override
  String get privacyAgree => 'Agree and continue';

  @override
  String get privacyDecline => 'Not now';

  @override
  String get privacyNoticePrefix =>
      'By signing in, you acknowledge that you have read and agree to';

  @override
  String get privacyAnd => 'and';

  @override
  String get privacyRequiredHint =>
      'You have not agreed to the privacy policy yet, so sign-in is unavailable. Please read and agree first.';

  @override
  String get privacyReviewAction => 'Review and agree';

  @override
  String get privacyOpenFailed =>
      'Unable to open the legal document. Check your network or system browser.';

  @override
  String get privacySaveFailed =>
      'Could not save your privacy consent. Please try again.';

  @override
  String get privacyViewDocument => 'Tap to view';

  @override
  String get privacyLoadFailed => 'Could not load the legal document';
}
