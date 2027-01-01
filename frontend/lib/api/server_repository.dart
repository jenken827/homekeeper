import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:homekeeper/proto/native/common.pb.dart';
import 'package:get_it/get_it.dart';
import 'package:go_router/go_router.dart';
import 'package:protobuf/protobuf.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';
import 'package:talker_flutter/talker_flutter.dart';

import 'package:fixnum/fixnum.dart';

import '../proto/native/recurring_task_api.pb.dart';

import '../proto/native/agent_api.pb.dart';
import '../proto/native/attachment_api.pb.dart';
import '../proto/native/asset_account_api.pb.dart';
import '../proto/native/category_api.pb.dart';
import '../proto/native/deal_api.pb.dart';
import '../proto/native/enum.pbenum.dart';
import '../proto/native/group_api.pb.dart';
import '../proto/native/inventory_api.pb.dart';
import '../proto/native/location_api.pb.dart';
import '../proto/native/note_api.pb.dart';
import '../proto/native/tag_api.pb.dart';
import '../proto/native/transaction_api.pb.dart';
// PB 的 User 消息与本地模型同名，这里只引入需要的符号避免歧义
import '../proto/native/user_api.pb.dart'
    show
        UserChangePasswordReq,
        UserChangePasswordRespData,
        UserInfo,
        UserLoginReq,
        UserLoginRespData,
        UserProfileReq,
        UserProfileRespData;
import '../models/models.dart' show Session, User;
import '../services/local_storage.dart';
import '../services/logger.dart';
import '../services/session_manager.dart';

/// API 响应结果
class ApiResult<T> {
  final T? data;
  final String? message;
  final bool success;

  /// 没拿到响应（断网 / 超时 / 连接被掐）。请求可能仍在服务端跑，别当成失败。
  final bool disconnected;

  ApiResult({
    this.data,
    this.message,
    required this.success,
    this.disconnected = false,
  });
}

/// 全局 Navigator Key 用于在拦截器中导航
final GlobalKey<NavigatorState> navigatorKey = GlobalKey<NavigatorState>();

class ServerRepository {
  late final Dio _dio;
  final Talker _logger = getLogger();
  final _ls = GetIt.I.get<LocalStorage>();

  String? _baseUrl;

  ServerRepository._();

  factory ServerRepository() {
    final inst = ServerRepository._();
    inst._init();
    return inst;
  }

  void _init() {
    _baseUrl = _ls.effectiveServerUrl;
    _dio = Dio(
      BaseOptions(
        connectTimeout: const Duration(seconds: 30),
        receiveTimeout: const Duration(seconds: 30),
        sendTimeout: const Duration(seconds: 30),
        contentType: 'application/json',
      ),
    );

    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          final token = _ls.accessToken;
          if (token != null && token.isNotEmpty) {
            options.headers['Authorization'] = 'Bearer $token';
          }
          _logger.info('API Request: ${options.method} ${options.path}');
          return handler.next(options);
        },
        onResponse: (response, handler) {
          _logger.info(
            'API Response: ${response.statusCode} ${response.requestOptions.path}',
          );
          return handler.next(response);
        },
        onError: (error, handler) {
          _logger.error(
            'API Error: ${error.message} ${error.requestOptions.path}',
          );
          return handler.next(error);
        },
      ),
    );
  }

  void setBaseUrl(String baseUrl) {
    _baseUrl = baseUrl;
  }

  // ========== AssetAccountView API ==========

  Future<ApiResult<AssetAccountListRespData>> assetAccountList({
    int page = 1,
    int pageSize = 100,
    DataScope scope = DataScope.DATA_SCOPE_ALL,
    int? groupId,
  }) async {
    return _post(
      'native.AssetAccountService/AssetAccountList',
      AssetAccountListReq(
        page: page,
        pageSize: pageSize,
        scope: scope,
        groupId: groupId,
      ),
      AssetAccountListRespData(),
    );
  }

  Future<ApiResult<AssetAccountListRespData>> assetAccountCreate({
    required String name,
    String? icon,
    String? color,
    int? currentBalance,
    String? note,
    AccountType? accountType,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.AssetAccountService/AssetAccountCreate',
      AssetAccountCreateReq(
        name: name,
        icon: icon,
        color: color,
        currentBalance: currentBalance != null ? Int64(currentBalance) : null,
        note: note,
        accountType: accountType,
        scope: scope,
        groupId: groupId,
      ),
      AssetAccountListRespData(),
    );
  }

  Future<ApiResult<void>> assetAccountUpdate({
    required int id,
    String? name,
    String? icon,
    String? color,
    int? currentBalance,
    String? note,
    AccountType? accountType,
    DataScope? scope,
    int? groupId,
  }) async {
    return _postVoid(
      'native.AssetAccountService/AssetAccountUpdate',
      AssetAccountUpdateReq(
        id: id,
        name: name,
        icon: icon,
        color: color,
        currentBalance: currentBalance != null ? Int64(currentBalance) : null,
        note: note,
        accountType: accountType,
        scope: scope,
        groupId: groupId,
      ),
    );
  }

  Future<ApiResult<void>> assetAccountDelete(int id) async {
    return _postVoid(
      'native.AssetAccountService/AssetAccountDelete',
      AssetAccountDeleteReq(id: id),
    );
  }

  Future<ApiResult<AssetAccountSummaryRespData>> assetAccountSummary({
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.AssetAccountService/AssetAccountSummary',
      AssetAccountListReq(scope: scope, groupId: groupId),
      AssetAccountSummaryRespData(),
    );
  }

  Future<ApiResult<void>> assetAccountRecalculateBalance({
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _postVoid(
      'native.AssetAccountService/AssetAccountRecalculateBalance',
      AssetAccountListReq(scope: scope, groupId: groupId),
    );
  }

  // ========== Group（群组共享）API ==========

  Future<ApiResult<GroupGetRespData>> groupGet() async {
    return _post(
      'native.GroupService/GroupGet',
      GroupGetReq(),
      GroupGetRespData(),
    );
  }

  Future<ApiResult<GroupGetRespData>> groupCreate(String name) async {
    return _post(
      'native.GroupService/GroupCreate',
      GroupCreateReq(name: name),
      GroupGetRespData(),
    );
  }

  Future<ApiResult<void>> groupUpdate(int groupId, String name) async {
    return _postVoid(
      'native.GroupService/GroupUpdate',
      GroupUpdateReq(groupId: groupId, name: name),
    );
  }

  Future<ApiResult<GroupGetRespData>> groupAddMember({
    required int groupId,
    required String username,
    GroupPermission permission = GroupPermission.GROUP_PERMISSION_READ,
  }) async {
    return _post(
      'native.GroupService/GroupAddMember',
      GroupAddMemberReq(
        groupId: groupId,
        username: username,
        permission: permission,
      ),
      GroupGetRespData(),
    );
  }

  Future<ApiResult<GroupGetRespData>> groupUpdateMember({
    required int groupId,
    required String userId,
    required GroupPermission permission,
  }) async {
    return _post(
      'native.GroupService/GroupUpdateMember',
      GroupUpdateMemberReq(
        groupId: groupId,
        userId: userId,
        permission: permission,
      ),
      GroupGetRespData(),
    );
  }

  Future<ApiResult<GroupGetRespData>> groupRemoveMember(
    int groupId,
    String userId,
  ) async {
    return _post(
      'native.GroupService/GroupRemoveMember',
      GroupRemoveMemberReq(groupId: groupId, userId: userId),
      GroupGetRespData(),
    );
  }

  Future<ApiResult<void>> groupLeave(int groupId) async {
    return _postVoid(
      'native.GroupService/GroupLeave',
      GroupLeaveReq(groupId: groupId),
    );
  }

  Future<ApiResult<void>> groupDissolve(int groupId) async {
    return _postVoid(
      'native.GroupService/GroupDissolve',
      GroupDissolveReq(groupId: groupId),
    );
  }

  // ========== Category API ==========

  Future<ApiResult<CategoryListRespData>> categoryList({
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.CategoryService/CategoryList',
      CategoryListReq(page: page, pageSize: pageSize),
      CategoryListRespData(),
    );
  }

  Future<ApiResult<CategoryListRespData>> categoryCreate({
    required String name,
    String? icon,
    String? color,
  }) async {
    return _post(
      'native.CategoryService/CategoryCreate',
      CategoryCreateReq(name: name, icon: icon, color: color),
      CategoryListRespData(),
    );
  }

  Future<ApiResult<void>> categoryUpdate({
    required int id,
    String? name,
    String? icon,
    String? color,
  }) async {
    return _postVoid(
      'native.CategoryService/CategoryUpdate',
      CategoryUpdateReq(id: id, name: name, icon: icon, color: color),
    );
  }

  Future<ApiResult<void>> categoryDelete(int id) async {
    return _postVoid(
      'native.CategoryService/CategoryDelete',
      CategoryDeleteReq(id: id),
    );
  }

  // ========== Inventory（生活管家：库存）API ==========

  Future<ApiResult<InventoryListRespData>> inventoryList({
    String? keyword,
    String? categoryPath,
    String? locationPath,
    bool onlyAvailable = false,
    int? expiringDays,
    int page = 1,
    int pageSize = 200,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.InventoryService/InventoryList',
      InventoryListReq(
        keyword: keyword,
        categoryPath: categoryPath,
        locationPath: locationPath,
        onlyAvailable: onlyAvailable,
        expiringDays: expiringDays,
        page: page,
        pageSize: pageSize,
        scope: scope,
        groupId: groupId,
      ),
      InventoryListRespData(),
    );
  }

  Future<ApiResult<InventoryGetRespData>> inventoryGet({
    int? id,
    String? name,
  }) async {
    return _post(
      'native.InventoryService/InventoryGet',
      InventoryGetReq(id: id, name: name),
      InventoryGetRespData(),
    );
  }

  Future<ApiResult<InventoryCreateRespData>> inventoryCreate({
    required String name,
    String? baseUnit,
    String? categoryPath,
    String? locationPath,
    double? qty,
    String? unit,
    String? expiresAt,
    String? acquiredAt,
    String? note,
    List<String> aliases = const [],
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.InventoryService/InventoryCreate',
      InventoryCreateReq(
        name: name,
        baseUnit: baseUnit,
        categoryPath: categoryPath,
        locationPath: locationPath,
        qty: qty,
        unit: unit,
        expiresAt: expiresAt,
        acquiredAt: acquiredAt,
        note: note,
        aliases: aliases,
        scope: scope,
        groupId: groupId,
      ),
      InventoryCreateRespData(),
    );
  }

  Future<ApiResult<void>> inventoryUpdate({
    required int id,
    String? name,
    String? baseUnit,
    String? categoryPath,
    String? defaultLocation,
    int? sensitivity,
    List<String> aliases = const [],
    DataScope? scope,
    int? groupId,
  }) async {
    return _postVoid(
      'native.InventoryService/InventoryUpdate',
      InventoryUpdateReq(
        id: id,
        name: name,
        baseUnit: baseUnit,
        categoryPath: categoryPath,
        defaultLocation: defaultLocation,
        sensitivity: sensitivity,
        aliases: aliases,
        scope: scope,
        groupId: groupId,
      ),
    );
  }

  Future<ApiResult<void>> inventoryDelete(int id) async {
    return _postVoid(
      'native.InventoryService/InventoryDelete',
      InventoryDeleteReq(id: id),
    );
  }

  Future<ApiResult<InventoryConsumeRespData>> inventoryConsume({
    required int itemId,
    double? qty,
    bool all = false,
    String? note,
  }) async {
    return _post(
      'native.InventoryService/InventoryConsume',
      InventoryConsumeReq(itemId: itemId, qty: qty, all: all, note: note),
      InventoryConsumeRespData(),
    );
  }

  Future<ApiResult<InventoryAdjustRespData>> inventoryAdjust({
    required int itemId,
    required double actualQty,
    String? reason,
  }) async {
    return _post(
      'native.InventoryService/InventoryAdjust',
      InventoryAdjustReq(itemId: itemId, actualQty: actualQty, reason: reason),
      InventoryAdjustRespData(),
    );
  }

  Future<ApiResult<InventoryLotStateRespData>> inventorySetLotState({
    required int itemId,
    required String state,
    int? lotId,
    String? note,
  }) async {
    return _post(
      'native.InventoryService/InventorySetLotState',
      InventoryLotStateReq(
        itemId: itemId,
        state: state,
        lotId: lotId,
        note: note,
      ),
      InventoryLotStateRespData(),
    );
  }

  Future<ApiResult<InventoryMoveRespData>> inventoryMove({
    required int itemId,
    required String locationPath,
    int? lotId,
  }) async {
    return _post(
      'native.InventoryService/InventoryMove',
      InventoryMoveReq(
        itemId: itemId,
        locationPath: locationPath,
        lotId: lotId,
      ),
      InventoryMoveRespData(),
    );
  }

  Future<ApiResult<InventorySetExpiryRespData>> inventorySetExpiry({
    required int itemId,
    required String expiresAt,
    int? lotId,
  }) async {
    return _post(
      'native.InventoryService/InventorySetExpiry',
      InventorySetExpiryReq(itemId: itemId, expiresAt: expiresAt, lotId: lotId),
      InventorySetExpiryRespData(),
    );
  }

  Future<ApiResult<InventoryExpiringRespData>> inventoryExpiring({
    int days = 7,
    DataScope scope = DataScope.DATA_SCOPE_ALL,
    int? groupId,
  }) async {
    return _post(
      'native.InventoryService/InventoryExpiring',
      InventoryExpiringReq(days: days, scope: scope, groupId: groupId),
      InventoryExpiringRespData(),
    );
  }

  Future<ApiResult<InventoryVocabularyRespData>> inventoryVocabulary({
    DataScope scope = DataScope.DATA_SCOPE_ALL,
    int? groupId,
  }) async {
    return _post(
      'native.InventoryService/InventoryVocabulary',
      InventoryVocabularyReq(scope: scope, groupId: groupId),
      InventoryVocabularyRespData(),
    );
  }

  // ========== Tag API ==========

  Future<ApiResult<TagListRespData>> tagList({
    String? keyword,
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.TagService/TagList',
      TagListReq(keyword: keyword, page: page, pageSize: pageSize),
      TagListRespData(),
    );
  }

  Future<ApiResult<Tag>> tagCreate({
    required String name,
    String? color,
  }) async {
    return _post(
      'native.TagService/TagCreate',
      TagCreateReq(name: name, color: color),
      Tag(),
    );
  }

  Future<ApiResult<void>> tagDelete(int id) async {
    return _postVoid('native.TagService/TagDelete', TagDeleteReq(id: id));
  }

  // ========== Transaction API ==========

  Future<ApiResult<TransactionListRespData>> transactionCreate({
    required int amount,
    required TransactionType type,
    int? categoryId,
    required int assetAccountId,
    int? transferAccountId,
    String? recordDate,
    String? note,
    String? location,
    List<int> tagIds = const [],
  }) async {
    return _post(
      'native.TransactionService/TransactionCreate',
      TransactionCreateReq(
        amount: Int64(amount),
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        transferAccountId: transferAccountId,
        recordDate: recordDate,
        note: note,
        location: location,
        tagIds: tagIds,
      ),
      TransactionListRespData(),
    );
  }

  Future<ApiResult<void>> transactionUpdate({
    required int id,
    int? amount,
    TransactionType? type,
    int? categoryId,
    int? assetAccountId,
    int? transferAccountId,
    String? recordDate,
    String? note,
    String? location,
    List<int> tagIds = const [],
  }) async {
    return _postVoid(
      'native.TransactionService/TransactionUpdate',
      TransactionUpdateReq(
        id: id,
        amount: amount != null ? Int64(amount) : null,
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        transferAccountId: transferAccountId,
        recordDate: recordDate,
        note: note,
        location: location,
        tagIds: tagIds,
      ),
    );
  }

  Future<ApiResult<void>> transactionDelete(int id) async {
    return _postVoid(
      'native.TransactionService/TransactionDelete',
      TransactionDeleteReq(id: id),
    );
  }

  Future<ApiResult<TransactionItem>> transactionGet(int id) async {
    return _post(
      'native.TransactionService/TransactionGet',
      TransactionGetReq(id: id),
      TransactionItem(),
    );
  }

  Future<ApiResult<TransactionListRespData>> transactionList({
    int page = 1,
    int pageSize = 20,
    String? startDate,
    String? endDate,
    TransactionType? type,
    int? categoryId,
    int? assetAccountId,
    List<int> tagIds = const [],
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.TransactionService/TransactionList',
      TransactionListReq(
        page: page,
        pageSize: pageSize,
        startDate: startDate,
        endDate: endDate,
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        tagIds: tagIds,
        scope: scope,
        groupId: groupId,
      ),
      TransactionListRespData(),
    );
  }

  Future<ApiResult<TransactionSummaryRespData>> transactionSummary({
    required int year,
    int? month,
  }) async {
    final req = TransactionSummaryReq(year: year);
    if (month != null && month > 0) {
      req.month = month;
    }
    return _post(
      'native.TransactionService/TransactionSummary',
      req,
      TransactionSummaryRespData(),
    );
  }

  Future<ApiResult<TransactionCategoryStatsRespData>> transactionCategoryStats({
    required int year,
    int? month,
    required TransactionType type,
  }) async {
    final req = TransactionCategoryStatsReq(year: year, type: type);
    if (month != null && month > 0) {
      req.month = month;
    }
    return _post(
      'native.TransactionService/TransactionCategoryStats',
      req,
      TransactionCategoryStatsRespData(),
    );
  }

  Future<ApiResult<TransactionAssetAccountStatsRespData>>
  transactionAssetAccountStats({required int year, int? month}) async {
    final req = TransactionAssetAccountStatsReq(year: year);
    if (month != null && month > 0) {
      req.month = month;
    }
    return _post(
      'native.TransactionService/TransactionAssetAccountStats',
      req,
      TransactionAssetAccountStatsRespData(),
    );
  }

  Future<ApiResult<TransactionTagStatsRespData>> transactionTagStats({
    required int year,
    required int month,
    TransactionType? type,
  }) async {
    return _post(
      'native.TransactionService/TransactionTagStats',
      TransactionTagStatsReq(year: year, month: month, type: type),
      TransactionTagStatsRespData(),
    );
  }

  Future<ApiResult<TransactionStatsBatchRespData>> transactionStatsBatch({
    int? year,
    int? month,
    TransactionType categoryStatsType = TransactionType.EXPENSE,
    String? startDate,
    String? endDate,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    final req = TransactionStatsBatchReq(
      categoryStatsType: categoryStatsType,
      scope: scope,
      groupId: groupId,
    );
    if (year != null) req.year = year;
    if (month != null && month > 0) req.month = month;
    if (startDate != null) req.startDate = startDate;
    if (endDate != null) req.endDate = endDate;
    return _post(
      'native.TransactionService/TransactionStatsBatch',
      req,
      TransactionStatsBatchRespData(),
    );
  }

  /// 收支趋势（折线图数据）
  ///
  /// [granularity] 由前端按展示规则决定：月度视图/≤60 天按天，年度/＞60 天按月。
  Future<ApiResult<TransactionTrendRespData>> transactionTrend({
    required String startDate,
    required String endDate,
    TrendGranularity granularity = TrendGranularity.TREND_DAY,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int? groupId,
  }) async {
    return _post(
      'native.TransactionService/TransactionTrend',
      TransactionTrendReq(
        startDate: startDate,
        endDate: endDate,
        granularity: granularity,
        scope: scope,
        groupId: groupId,
      ),
      TransactionTrendRespData(),
    );
  }

  // ========== RecurringTask API ==========

  Future<ApiResult<RecurringTaskListRespData>> recurringTaskList({
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.RecurringTaskService/RecurringTaskList',
      RecurringTaskListReq(page: page, pageSize: pageSize),
      RecurringTaskListRespData(),
    );
  }

  Future<ApiResult<RecurringTaskListRespData>> recurringTaskCreate({
    required String name,
    required int amount,
    required TransactionType type,
    required int categoryId,
    required int assetAccountId,
    String? note,
    String cronExpr = 'daily',
    List<int>? tagIds,
  }) async {
    return _post(
      'native.RecurringTaskService/RecurringTaskCreate',
      RecurringTaskCreateReq(
        name: name,
        amount: Int64(amount),
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        note: note,
        cronExpr: cronExpr,
        tagIds: tagIds ?? [],
      ),
      RecurringTaskListRespData(),
    );
  }

  Future<ApiResult<void>> recurringTaskUpdate({
    required int id,
    String? name,
    int? amount,
    TransactionType? type,
    int? categoryId,
    int? assetAccountId,
    String? note,
    String? cronExpr,
    bool? enabled,
    List<int>? tagIds,
  }) async {
    return _postVoid(
      'native.RecurringTaskService/RecurringTaskUpdate',
      RecurringTaskUpdateReq(
        id: id,
        name: name,
        amount: amount != null ? Int64(amount) : null,
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        note: note,
        cronExpr: cronExpr,
        enabled: enabled,
        tagIds: tagIds ?? [],
      ),
    );
  }

  Future<ApiResult<void>> recurringTaskDelete(int id) async {
    return _postVoid(
      'native.RecurringTaskService/RecurringTaskDelete',
      RecurringTaskDeleteReq(id: id),
    );
  }

  Future<ApiResult<void>> recurringTaskToggle(int id, bool enabled) async {
    return _postVoid(
      'native.RecurringTaskService/RecurringTaskToggle',
      RecurringTaskToggleReq(id: id, enabled: enabled),
    );
  }

  Future<ApiResult<void>> recurringTaskRunNow(int id) async {
    return _postVoid(
      'native.RecurringTaskService/RecurringTaskRunNow',
      RecurringTaskDeleteReq(id: id),
    );
  }

  // ========== User API ==========

  /// 读取服务端登录能力（是否启用 Authentik/OIDC、是否允许本地密码登录）
  Future<ApiResult<Map<String, dynamic>>> authConfig() {
    return _getRaw('/api/auth/config');
  }

  /// 发起 OIDC 登录，返回 login_id 与 Authentik 授权地址
  Future<ApiResult<Map<String, dynamic>>> oidcStart() {
    return _postRaw('/api/auth/oidc/start', const {});
  }

  /// 轮询 OIDC 登录结果：pending / ok / error / not_found
  Future<ApiResult<Map<String, dynamic>>> oidcPoll(String loginId) {
    return _getRaw('/api/auth/oidc/poll', {'login_id': loginId});
  }

  /// 写入 OIDC 登录拿到的本地会话；随后再调 userProfile 刷新昵称/邮箱
  Future<void> saveOidcSession({
    required String token,
    required int expiresAt,
    required int userId,
    required String username,
  }) async {
    await _startSession(
      Session(
        accessToken: token,
        expiresAt: expiresAt,
        user: User(id: userId, username: username, nickname: username),
      ),
    );
  }

  /// 开始一个新会话前，先结束旧会话并清掉上一个账号的客户端状态。
  Future<void> _startSession(Session session) async {
    await GetIt.I<SessionManager>().end();
    await _ls.saveSession(session);
  }

  /// 读取当前用户的 PFM 绑定状态
  Future<ApiResult<Map<String, dynamic>>> pfmBindingStatus() {
    return _getRaw('/api/pfm/binding/status');
  }

  /// 发起 PFM 连接授权：返回 connect_url，需用户在浏览器里确认
  Future<ApiResult<Map<String, dynamic>>> pfmConnect({
    required String baseUrl,
    required String prefix,
  }) {
    return _postRaw('/api/pfm/binding/connect', {
      'base_url': baseUrl,
      'prefix': prefix,
    });
  }

  /// 断开本地 PFM 绑定（PFM 侧凭据需在 PFM 应用凭据页撤销）
  Future<ApiResult<Map<String, dynamic>>> pfmDisconnect() {
    return _postRaw('/api/pfm/binding/disconnect', const {});
  }

  Future<ApiResult<Map<String, dynamic>>> _getRaw(
    String path, [
    Map<String, dynamic>? query,
  ]) async {
    try {
      final response = await _dio.get('$_baseUrl$path', queryParameters: query);
      return _rawResponse(response);
    } on DioException catch (e) {
      return _rawDioError(e);
    } catch (e) {
      return ApiResult(success: false, message: e.toString());
    }
  }

  Future<ApiResult<Map<String, dynamic>>> _postRaw(
    String path,
    Map<String, dynamic> body,
  ) async {
    try {
      final response = await _dio.post('$_baseUrl$path', data: body);
      return _rawResponse(response);
    } on DioException catch (e) {
      return _rawDioError(e);
    } catch (e) {
      return ApiResult(success: false, message: e.toString());
    }
  }

  ApiResult<Map<String, dynamic>> _rawResponse(Response<dynamic> response) {
    final data = response.data;
    if (data is Map) {
      final map = Map<String, dynamic>.from(data);
      if (map['status'] == 'error' || map['error'] != null) {
        return ApiResult(
          success: false,
          message: (map['error'] ?? '请求失败').toString(),
          data: map,
        );
      }
      return ApiResult(success: true, data: map);
    }
    return ApiResult(success: false, message: '服务器返回了无法识别的数据');
  }

  ApiResult<Map<String, dynamic>> _rawDioError(DioException e) {
    final response = e.response;
    if (response != null) {
      if (response.statusCode == 401) {
        unawaited(_handleTokenInvalid());
      }
      final data = response.data;
      String? msg;
      if (data is Map) {
        msg = (data['error'] ?? data['message'])?.toString();
      }
      if (msg != null && msg.isNotEmpty) {
        return ApiResult(success: false, message: msg);
      }
      return ApiResult(success: false, message: 'HTTP ${response.statusCode}');
    }
    final lost = switch (e.type) {
      DioExceptionType.connectionTimeout ||
      DioExceptionType.receiveTimeout ||
      DioExceptionType.sendTimeout ||
      DioExceptionType.connectionError ||
      DioExceptionType.unknown => true,
      _ => false,
    };
    return ApiResult(success: false, message: e.toString(), disconnected: lost);
  }

  /// 登录：成功后把会话（token + 用户信息）写入本地存储
  Future<ApiResult<UserLoginRespData>> userLogin({
    required String username,
    required String password,
  }) async {
    final res = await _post(
      'native.UserService/UserLogin',
      UserLoginReq(username: username, password: password),
      UserLoginRespData(),
    );
    if (!res.success) {
      return res;
    }

    final data = res.data!;
    await _startSession(
      Session(
        accessToken: data.accessToken,
        expiresAt: data.expiresAt.toInt(),
        user: _toUser(data.user),
      ),
    );
    return res;
  }

  /// 当前用户资料
  Future<ApiResult<UserProfileRespData>> userProfile() async {
    final res = await _post(
      'native.UserService/UserProfile',
      UserProfileReq(),
      UserProfileRespData(),
    );
    if (res.success) {
      // 顺带刷新本地缓存的用户信息
      final session = _ls.session;
      if (session != null && res.data!.hasUser()) {
        await _ls.saveSession(
          Session(
            accessToken: session.accessToken,
            expiresAt: session.expiresAt,
            user: _toUser(res.data!.user),
          ),
        );
      }
    }
    return res;
  }

  /// 修改密码
  ///
  /// 后端会递增 token_version（其它设备的旧 token 立即失效），
  /// 并给当前设备换发新 token，这里直接覆盖本地会话。
  Future<ApiResult<UserChangePasswordRespData>> userChangePassword({
    required String oldPassword,
    required String newPassword,
  }) async {
    final res = await _post(
      'native.UserService/UserChangePassword',
      UserChangePasswordReq(oldPassword: oldPassword, newPassword: newPassword),
      UserChangePasswordRespData(),
    );
    if (!res.success) {
      return res;
    }

    final session = _ls.session;
    if (session != null) {
      await _ls.saveSession(
        Session(
          accessToken: res.data!.accessToken,
          expiresAt: res.data!.expiresAt.toInt(),
          user: session.user,
        ),
      );
    }
    return res;
  }

  User _toUser(UserInfo info) {
    return User(
      id: info.id,
      username: info.username,
      nickname: info.nickname,
      email: info.email,
      avatar: info.avatar,
    );
  }

  // ========== Generic HTTP Helper ==========

  /// 处理 token 失效
  Future<void> _handleTokenInvalid() async {
    // 登录请求失败时本来就没有会话，不应触发登出；但只要本地还留着会话
    // （包括 expiresAt 已过、isLoggedIn 已为 false 的情况），就要清理并回登录页。
    if (_ls.session == null) return;
    _logger.info('Token invalid, ending current session');
    final ctx = navigatorKey.currentContext;
    await GetIt.I<SessionManager>().end();
    if (ctx != null && ctx.mounted) {
      ctx.go('/login');
    }
  }

  /// 判断响应是否表示 token 失效
  ///
  /// connect-go 用 protojson 序列化枚举，`code` 是枚举名字符串（如 "TOKEN_INVALID"），
  /// 兼容部分实现返回数字枚举值的情况。
  bool _isTokenInvalid(Map<String, dynamic> data) {
    final code = data['code'];
    return code == 'TOKEN_INVALID' || code == 2;
  }

  Future<ApiResult<T>> _post<T extends GeneratedMessage>(
    String path,
    GeneratedMessage req,
    T respMessage, {
    Duration? receiveTimeout,
  }) async {
    try {
      final response = await _dio.post(
        '$_baseUrl/$path',
        data: req.toProto3Json(),
        options: receiveTimeout == null
            ? null
            : Options(
                receiveTimeout: receiveTimeout,
                sendTimeout: receiveTimeout,
              ),
      );

      final data = response.data as Map<String, dynamic>;

      // 先从 JSON 直接检查 code 字段，判断是否 token 失效
      if (_isTokenInvalid(data)) {
        await _handleTokenInvalid();
        return ApiResult(success: false, message: '登录已过期，请重新登录');
      }

      final respData = extractRespData<T>(data, respMessage);
      return ApiResult(success: true, data: respData);
    } on DioException catch (e) {
      _logger.error('API Error: ${e.message}');
      final lost = switch (e.type) {
        DioExceptionType.connectionTimeout ||
        DioExceptionType.receiveTimeout ||
        DioExceptionType.sendTimeout ||
        DioExceptionType.connectionError ||
        DioExceptionType.unknown => true,
        _ => false,
      };
      return ApiResult(
        success: false,
        message: e.toString(),
        disconnected: lost,
      );
    } catch (e) {
      _logger.error('API Error: $e');
      return ApiResult(success: false, message: e.toString());
    }
  }

  // ========== Agent（AI 助手）API ==========

  Future<ApiResult<AgentConfigView>> agentConfigGet() async {
    return _post(
      'native.AgentService/AgentConfigGet',
      AgentConfigGetReq(),
      AgentConfigView(),
    );
  }

  Future<ApiResult<AgentProviderListRespData>> agentProviderList() async {
    return _post(
      'native.AgentService/AgentProviderList',
      AgentConfigGetReq(),
      AgentProviderListRespData(),
    );
  }

  /// 用主模型分析模型列表并分配任务模型（可能耗时几十秒）
  Future<ApiResult<AgentConfigView>> agentModelPlanRefresh() async {
    return _post(
      'native.AgentService/AgentModelPlanRefresh',
      AgentModelPlanRefreshReq(),
      AgentConfigView(),
      receiveTimeout: const Duration(seconds: 120),
    );
  }

  /// 一轮 AI 对话（text / images / history）
  Future<ApiResult<AgentChatRespData>> agentChat({
    required String message,
    List<AgentImage> images = const [],
    List<AgentChatTurn> history = const [],
    String? sessionId,
    int conversationId = 0,
  }) async {
    return _post(
      'native.AgentService/AgentChat',
      AgentChatReq(
        message: message,
        images: images,
        history: history,
        sessionId: sessionId,
        conversationId: conversationId,
      ),
      AgentChatRespData(),
      receiveTimeout: const Duration(minutes: 6),
    );
  }

  /// 对话列表（服务端存储）
  Future<ApiResult<AgentConversationListRespData>> agentConversationList({
    int limit = 20,
  }) async {
    return _post(
      'native.AgentService/AgentConversationList',
      AgentConversationListReq(limit: limit),
      AgentConversationListRespData(),
    );
  }

  /// 历史消息（含图片附件元信息）
  Future<ApiResult<AgentMessageListRespData>> agentMessageList({
    int conversationId = 0,
    int beforeId = 0,
    int limit = 50,
  }) async {
    return _post(
      'native.AgentService/AgentMessageList',
      AgentMessageListReq(
        conversationId: conversationId,
        beforeId: beforeId,
        limit: limit,
      ),
      AgentMessageListRespData(),
    );
  }

  /// 取图片字节（App 用 Image.memory 渲染）
  /// 取图片字节；[thumb] 为 true 时取服务端缩略图（列表/封面用，长边 400px）
  Future<ApiResult<AttachmentGetRespData>> attachmentGet(
    int id, {
    bool thumb = false,
  }) async {
    return _post(
      'native.AttachmentService/AttachmentGet',
      AttachmentGetReq(id: id, thumb: thumb),
      AttachmentGetRespData(),
      // 图片走「下载」语义：给个上限，别让网络卡住时列表一直转圈
      receiveTimeout: const Duration(seconds: 20),
    );
  }

  /// 手动上传图片（可同时挂到流水 / 物品）
  Future<ApiResult<AttachmentCreateRespData>> attachmentCreate({
    required List<int> data,
    required String mimeType,
    int transactionId = 0,
    int inventoryItemId = 0,
    bool allowAny = false,
  }) async {
    return _post(
      'native.AttachmentService/AttachmentCreate',
      AttachmentCreateReq(
        data: data,
        mimeType: mimeType,
        transactionId: transactionId,
        inventoryItemId: inventoryItemId,
        allowAny: allowAny,
      ),
      AttachmentCreateRespData(),
      receiveTimeout: const Duration(minutes: 2),
    );
  }

  /// 语音转文字
  Future<ApiResult<AgentTranscribeRespData>> agentTranscribe({
    required List<int> audio,
    required String mimeType,
    String language = 'zh',
  }) async {
    return _post(
      'native.AgentService/AgentTranscribe',
      AgentTranscribeReq(audio: audio, mimeType: mimeType, language: language),
      AgentTranscribeRespData(),
      receiveTimeout: const Duration(minutes: 3),
    );
  }

  // ========== Note（随手记）API ==========

  Future<ApiResult<NoteNotebookListRespData>> noteNotebookList({
    DataScope scope = DataScope.DATA_SCOPE_ALL,
    int groupId = 0,
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.NoteService/NoteNotebookList',
      NoteNotebookListReq(
        scope: scope,
        groupId: groupId,
        page: page,
        pageSize: pageSize,
      ),
      NoteNotebookListRespData(),
    );
  }

  Future<ApiResult<NoteReminderListRespData>> noteReminderList({
    DataScope scope = DataScope.DATA_SCOPE_ALL,
    int groupId = 0,
  }) async {
    return _post(
      'native.NoteService/NoteReminderList',
      NoteReminderListReq(scope: scope, groupId: groupId),
      NoteReminderListRespData(),
    );
  }

  Future<ApiResult<NoteNotebookCreateRespData>> noteNotebookCreate({
    required String name,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int groupId = 0,
    int? sortOrder,
    int avatarAttachmentId = 0,
  }) async {
    return _post(
      'native.NoteService/NoteNotebookCreate',
      NoteNotebookCreateReq(
        name: name,
        scope: scope,
        groupId: groupId,
        sortOrder: sortOrder,
        avatarAttachmentId: avatarAttachmentId,
      ),
      NoteNotebookCreateRespData(),
    );
  }

  Future<ApiResult<void>> noteNotebookUpdate({
    required int id,
    String? name,
    int? sortOrder,
    int? avatarAttachmentId,
    DataScope? scope,
    int? groupId,
  }) async {
    return _postVoid(
      'native.NoteService/NoteNotebookUpdate',
      NoteNotebookUpdateReq(
        id: id,
        name: name,
        sortOrder: sortOrder,
        avatarAttachmentId: avatarAttachmentId,
        scope: scope,
        groupId: groupId,
      ),
    );
  }

  Future<ApiResult<void>> noteNotebookDelete(int id) async {
    return _postVoid(
      'native.NoteService/NoteNotebookDelete',
      NoteNotebookDeleteReq(id: id),
    );
  }

  Future<ApiResult<NoteEntryListRespData>> noteEntryList({
    int notebookId = 0,
    String keyword = '',
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int groupId = 0,
    int page = 1,
    int pageSize = 50,
    bool deleted = false,
    DateTime? rangeStart,
    DateTime? rangeEnd,
  }) async {
    return _post(
      'native.NoteService/NoteEntryList',
      NoteEntryListReq(
        notebookId: notebookId,
        keyword: keyword,
        scope: scope,
        groupId: groupId,
        page: page,
        pageSize: pageSize,
        deleted: deleted,
        rangeStart: rangeStart == null
            ? null
            : Timestamp.fromDateTime(rangeStart),
        rangeEnd: rangeEnd == null ? null : Timestamp.fromDateTime(rangeEnd),
      ),
      NoteEntryListRespData(),
    );
  }

  Future<ApiResult<NoteEntryCreateRespData>> noteEntryCreate({
    required int notebookId,
    required String kind,
    required String payload,
    int replyToEntryId = 0,
    DateTime? displayAt,
    List<int> attachmentIds = const [],
    String? externalSource,
    String? externalId,
  }) async {
    return _post(
      'native.NoteService/NoteEntryCreate',
      NoteEntryCreateReq(
        notebookId: notebookId,
        kind: kind,
        payload: payload,
        replyToEntryId: replyToEntryId,
        displayAt: displayAt == null ? null : Timestamp.fromDateTime(displayAt),
        attachmentIds: attachmentIds,
        externalSource: externalSource,
        externalId: externalId,
      ),
      NoteEntryCreateRespData(),
    );
  }

  Future<ApiResult<void>> noteEntryUpdate({
    required int id,
    int? notebookId,
    String? kind,
    String? payload,
    int? replyToEntryId,
    DateTime? displayAt,
    bool clearDisplayAt = false,
    List<int>? attachmentIds,
    DateTime? expectedUpdatedAt,
  }) async {
    return _postVoid(
      'native.NoteService/NoteEntryUpdate',
      NoteEntryUpdateReq(
        id: id,
        notebookId: notebookId,
        kind: kind,
        payload: payload,
        replyToEntryId: replyToEntryId,
        displayAt: displayAt == null ? null : Timestamp.fromDateTime(displayAt),
        resetDisplayAt: clearDisplayAt,
        attachmentIds: attachmentIds ?? const [],
        expectedUpdatedAt: expectedUpdatedAt == null
            ? null
            : Timestamp.fromDateTime(expectedUpdatedAt),
      ),
    );
  }

  Future<ApiResult<void>> noteEntryDelete(int id) async {
    return _postVoid(
      'native.NoteService/NoteEntryDelete',
      NoteEntryDeleteReq(id: id),
    );
  }

  Future<ApiResult<void>> noteEntryRestore(int id) async {
    return _postVoid(
      'native.NoteService/NoteEntryRestore',
      NoteEntryRestoreReq(id: id),
    );
  }

  Future<ApiResult<void>> noteEntryPurge(int id) async {
    return _postVoid(
      'native.NoteService/NoteEntryPurge',
      NoteEntryPurgeReq(id: id),
    );
  }

  // ========== Deal（往来）API ==========

  // ========== Location API ==========

  Future<ApiResult<LocationPointUploadRespData>> locationPointUpload({
    required List<LocationPointInput> points,
  }) async {
    return _post(
      'native.LocationService/LocationPointUpload',
      LocationPointUploadReq(points: points),
      LocationPointUploadRespData(),
    );
  }

  Future<ApiResult<LocationPointListRespData>> locationPointList({
    DateTime? rangeStart,
    DateTime? rangeEnd,
    String? deviceId,
    int page = 1,
    int pageSize = 500,
  }) async {
    return _post(
      'native.LocationService/LocationPointList',
      LocationPointListReq(
        rangeStart: rangeStart == null
            ? null
            : Timestamp.fromDateTime(rangeStart),
        rangeEnd: rangeEnd == null ? null : Timestamp.fromDateTime(rangeEnd),
        deviceId: deviceId,
        page: page,
        pageSize: pageSize,
      ),
      LocationPointListRespData(),
    );
  }

  Future<ApiResult<LocationPointGeocodeRespData>> locationPointGeocode(
    int id,
  ) async {
    return _post(
      'native.LocationService/LocationPointGeocode',
      LocationPointGeocodeReq(id: id),
      LocationPointGeocodeRespData(),
    );
  }

  Future<ApiResult<DealEntryListRespData>> dealEntryList({
    int? entryId,
    DealDirection? direction,
    DealStatus? status,
    DealKind? kind,
    int? assetAccountId,
    String? dateFrom,
    String? dateTo,
    bool? includeSettled,
    int page = 1,
    int pageSize = 50,
  }) async {
    return _post(
      'native.DealService/DealEntryList',
      DealEntryListReq(
        entryId: entryId,
        direction: direction,
        status: status,
        kind: kind,
        assetAccountId: assetAccountId,
        dateFrom: dateFrom,
        dateTo: dateTo,
        includeSettled: includeSettled,
        page: page,
        pageSize: pageSize,
      ),
      DealEntryListRespData(),
    );
  }

  /// 往来页折叠视图：按「往来账户 + 方向 + 场景」聚合
  Future<ApiResult<DealEntryGroupListRespData>> dealEntryGroupList({
    DealDirection? direction,
    int? assetAccountId,
    String? dateFrom,
    String? dateTo,
    bool? includeSettled,
  }) async {
    return _post(
      'native.DealService/DealEntryGroupList',
      DealEntryGroupListReq(
        direction: direction,
        assetAccountId: assetAccountId,
        dateFrom: dateFrom,
        dateTo: dateTo,
        includeSettled: includeSettled,
      ),
      DealEntryGroupListRespData(),
    );
  }

  Future<ApiResult<DealEntryListRespData>> dealEntryCreate({
    required DealDirection direction,
    required int amount,
    required int assetAccountId,
    DealKind? kind,
    String? counterparty,
    int? categoryId,
    String? recordDate,
    String? dueDate,
    String? note,
  }) async {
    return _post(
      'native.DealService/DealEntryCreate',
      DealEntryCreateReq(
        direction: direction,
        kind: kind,
        counterparty: counterparty,
        amount: Int64(amount),
        assetAccountId: assetAccountId,
        categoryId: categoryId,
        recordDate: recordDate,
        dueDate: dueDate,
        note: note,
      ),
      DealEntryListRespData(),
    );
  }

  Future<ApiResult<void>> dealEntryUpdate({
    required int id,
    DealKind? kind,
    String? counterparty,
    int? amount,
    int? assetAccountId,
    int? categoryId,
    String? recordDate,
    String? dueDate,
    String? note,
  }) async {
    return _postVoid(
      'native.DealService/DealEntryUpdate',
      DealEntryUpdateReq(
        id: id,
        kind: kind,
        counterparty: counterparty,
        amount: amount != null ? Int64(amount) : null,
        assetAccountId: assetAccountId,
        categoryId: categoryId,
        recordDate: recordDate,
        dueDate: dueDate,
        note: note,
      ),
    );
  }

  Future<ApiResult<void>> dealEntryDelete(int id) async {
    return _postVoid(
      'native.DealService/DealEntryDelete',
      DealEntryDeleteReq(id: id),
    );
  }

  /// 创建结算单
  ///
  /// 两种模式二选一：
  ///  - [autoFifo] = true：按 [scope] 圈定范围后自动核销，[allocations] 会被忽略；
  ///  - [autoFifo] = false：必须传 [allocations]，且「核销本金 + fee」必须等于 [amount]。
  Future<ApiResult<void>> dealSettlementCreate({
    required DealDirection direction,
    required int amount,
    required int assetAccountId,
    List<DealAllocationInput> allocations = const [],
    int fee = 0,
    int? transferAccountId,
    String? recordDate,
    String? note,
    bool autoFifo = false,
    DealSettleScope? scope,
    int? categoryId,
  }) async {
    return _postVoid(
      'native.DealService/DealSettlementCreate',
      DealSettlementCreateReq(
        direction: direction,
        amount: Int64(amount),
        fee: Int64(fee),
        assetAccountId: assetAccountId,
        transferAccountId: transferAccountId,
        recordDate: recordDate,
        note: note,
        allocations: allocations,
        autoFifo: autoFifo,
        scope: scope,
        categoryId: categoryId,
      ),
    );
  }

  Future<ApiResult<DealSettlementListRespData>> dealSettlementList({
    int? entryId,
    DealDirection? direction,
    int page = 1,
    int pageSize = 50,
  }) async {
    return _post(
      'native.DealService/DealSettlementList',
      DealSettlementListReq(
        entryId: entryId,
        direction: direction,
        page: page,
        pageSize: pageSize,
      ),
      DealSettlementListRespData(),
    );
  }

  Future<ApiResult<void>> dealSettlementDelete(int id) async {
    return _postVoid(
      'native.DealService/DealSettlementDelete',
      DealSettlementDeleteReq(id: id),
    );
  }

  Future<ApiResult<DealSummaryRespData>> dealSummary() async {
    return _post(
      'native.DealService/DealSummary',
      DealSummaryReq(),
      DealSummaryRespData(),
    );
  }

  Future<ApiResult<void>> _postVoid(String path, GeneratedMessage req) async {
    try {
      final response = await _dio.post(
        '$_baseUrl/$path',
        data: req.toProto3Json(),
      );

      final data = response.data as Map<String, dynamic>;

      // 先从 JSON 直接检查 code 字段，判断是否 token 失效
      if (_isTokenInvalid(data)) {
        await _handleTokenInvalid();
        return ApiResult(success: false, message: '登录已过期，请重新登录');
      }

      final br = BaseResp();
      br.mergeFromProto3Json(data);
      if (br.code != RespCode.SUCCESS) {
        return ApiResult(success: false, message: br.message);
      }
      return ApiResult(success: true, data: null);
    } on DioException catch (e) {
      _logger.error('API Error: ${e.message}');
      return ApiResult(success: false, message: e.toString());
    } catch (e) {
      _logger.error('API Error: $e');
      return ApiResult(success: false, message: e.toString());
    }
  }
}

T extractRespData<T extends GeneratedMessage>(
  Map<String, dynamic> jsonData,
  T message,
) {
  final br = BaseResp();
  getLogger().debug('extractRespData: $jsonData');
  br.mergeFromProto3Json(jsonData, typeRegistry: TypeRegistry([message]));

  if (br.code != RespCode.SUCCESS) {
    throw Exception('API Error: ${br.code.value} - ${br.message}');
  }

  if (!br.hasData()) {
    return message;
  }

  final result = message;
  br.data.unpackInto(result);
  return result;
}
