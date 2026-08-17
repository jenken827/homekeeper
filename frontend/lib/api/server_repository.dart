import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter/material.dart';
import 'package:money_tracker/proto/native/common.pb.dart';
import 'package:get_it/get_it.dart';
import 'package:go_router/go_router.dart';
import 'package:protobuf/protobuf.dart';
import 'package:talker_flutter/talker_flutter.dart';

import 'package:fixnum/fixnum.dart';
import '../proto/native/recurring_task_api.pb.dart';

import '../proto/native/asset_account_api.pb.dart';
import '../proto/native/borrow_lend_api.pb.dart';
import '../proto/native/category_api.pb.dart';
import '../proto/native/enum.pbenum.dart';
import '../proto/native/tag_api.pb.dart';
import '../proto/native/transaction_api.pb.dart';
import '../services/local_storage.dart';
import '../services/logger.dart';

/// API 响应结果
class ApiResult<T> {
  final T? data;
  final String? message;
  final bool success;

  ApiResult({this.data, this.message, required this.success});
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
    _baseUrl = _ls.serverUrl;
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
          final token = _ls.token;
          if (token?.accessToken != null) {
            options.headers['Authorization'] = 'Bearer ${token!.accessToken}';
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

  // ========== AssetAccount API ==========

  Future<ApiResult<AssetAccountListRespData>> assetAccountList({
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.AssetAccountService/AssetAccountList',
      AssetAccountListReq(page: page, pageSize: pageSize),
      AssetAccountListRespData(),
    );
  }

  Future<ApiResult<AssetAccountListRespData>> assetAccountCreate({
    required String name,
    String? icon,
    String? color,
    int? currentBalance,
    String? note,
  }) async {
    return _post(
      'native.AssetAccountService/AssetAccountCreate',
      AssetAccountCreateReq(
        name: name,
        icon: icon,
        color: color,
        currentBalance: currentBalance != null ? Int64(currentBalance) : null,
        note: note,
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
      ),
    );
  }

  Future<ApiResult<void>> assetAccountDelete(int id) async {
    return _postVoid(
      'native.AssetAccountService/AssetAccountDelete',
      AssetAccountDeleteReq(id: id),
    );
  }

  Future<ApiResult<AssetAccountSummaryRespData>> assetAccountSummary() async {
    return _post(
      'native.AssetAccountService/AssetAccountSummary',
      AssetAccountListReq(),
      AssetAccountSummaryRespData(),
    );
  }

  Future<ApiResult<void>> assetAccountRecalculateBalance() async {
    return _postVoid(
      'native.AssetAccountService/AssetAccountRecalculateBalance',
      AssetAccountListReq(),
    );
  }

  // ========== Category API ==========

  Future<ApiResult<CategoryListRespData>> categoryList({
    TransactionType? type,
    int page = 1,
    int pageSize = 100,
  }) async {
    return _post(
      'native.CategoryService/CategoryList',
      CategoryListReq(type: type, page: page, pageSize: pageSize),
      CategoryListRespData(),
    );
  }

  Future<ApiResult<CategoryListRespData>> categoryCreate({
    required String name,
    required TransactionType type,
    String? icon,
    String? color,
  }) async {
    return _post(
      'native.CategoryService/CategoryCreate',
      CategoryCreateReq(name: name, type: type, icon: icon, color: color),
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
  }) async {
    final req = TransactionStatsBatchReq(
      categoryStatsType: categoryStatsType,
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

  // ========== Generic HTTP Helper ==========

  /// 处理 token 失效
  Future<void> _handleTokenInvalid() async {
    _logger.info('Token invalid, clearing login info');
    await _ls.clearLoginInfo();
    if (navigatorKey.currentContext != null) {
      navigatorKey.currentContext!.go('/login');
    }
  }

  Future<ApiResult<T>> _post<T extends GeneratedMessage>(
    String path,
    GeneratedMessage req,
    T respMessage,
  ) async {
    try {
      final response = await _dio.post(
        '$_baseUrl/$path',
        data: req.toProto3Json(),
      );

      final data = response.data as Map<String, dynamic>;
      
      // 先从 JSON 直接检查 code 字段，判断是否 token 失效
      // RespCode.TOKEN_INVALID = 2
      final code = data['code'];
      if (code is int && code == 2) {
        await _handleTokenInvalid();
        return ApiResult(success: false, message: 'Token expired');
      }
      
      final respData = extractRespData<T>(data, respMessage);
      return ApiResult(success: true, data: respData);
    } on DioException catch (e) {
      _logger.error('API Error: ${e.message}');
      return ApiResult(success: false, message: e.toString());
    } catch (e) {
      _logger.error('API Error: $e');
      return ApiResult(success: false, message: e.toString());
    }
  }

  // ========== BorrowLend API ==========

  Future<ApiResult<BorrowLendListRespData>> borrowLendList({
    BorrowLendType? type,
    bool? isReturned,
    int page = 1,
    int pageSize = 50,
  }) async {
    return _post(
      'native.BorrowLendService/BorrowLendList',
      BorrowLendListReq(
        type: type,
        isReturned: isReturned,
        page: page,
        pageSize: pageSize,
      ),
      BorrowLendListRespData(),
    );
  }

  Future<ApiResult<BorrowLendListRespData>> borrowLendCreate({
    required BorrowLendType type,
    required int amount,
    required String counterparty,
    int? assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    return _post(
      'native.BorrowLendService/BorrowLendCreate',
      BorrowLendCreateReq(
        type: type,
        amount: Int64(amount),
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      ),
      BorrowLendListRespData(),
    );
  }

  Future<ApiResult<void>> borrowLendUpdate({
    required int id,
    BorrowLendType? type,
    int? amount,
    String? counterparty,
    int? assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    return _postVoid(
      'native.BorrowLendService/BorrowLendUpdate',
      BorrowLendUpdateReq(
        id: id,
        type: type,
        amount: amount != null ? Int64(amount) : null,
        counterparty: counterparty,
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      ),
    );
  }

  Future<ApiResult<void>> borrowLendDelete(int id) async {
    return _postVoid(
      'native.BorrowLendService/BorrowLendDelete',
      BorrowLendDeleteReq(id: id),
    );
  }

  Future<ApiResult<void>> borrowLendReturn(int id, bool isReturned) async {
    return _postVoid(
      'native.BorrowLendService/BorrowLendReturn',
      BorrowLendReturnReq(id: id, isReturned: isReturned),
    );
  }

  Future<ApiResult<BorrowLendRepaymentListRespData>> borrowLendRepaymentList(
    int borrowLendId,
  ) async {
    return _post(
      'native.BorrowLendService/BorrowLendRepaymentList',
      BorrowLendRepaymentListReq(borrowLendId: borrowLendId),
      BorrowLendRepaymentListRespData(),
    );
  }

  Future<ApiResult<void>> borrowLendRepaymentCreate({
    required int borrowLendId,
    required int amount,
    required int assetAccountId,
    String? note,
    String? recordDate,
  }) async {
    return _postVoid(
      'native.BorrowLendService/BorrowLendRepaymentCreate',
      BorrowLendRepaymentCreateReq(
        borrowLendId: borrowLendId,
        amount: Int64(amount),
        assetAccountId: assetAccountId,
        note: note,
        recordDate: recordDate,
      ),
    );
  }

  Future<ApiResult<void>> borrowLendRepaymentDelete(int id) async {
    return _postVoid(
      'native.BorrowLendService/BorrowLendRepaymentDelete',
      BorrowLendRepaymentDeleteReq(id: id),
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
      // RespCode.TOKEN_INVALID = 2
      final code = data['code'];
      if (code is int && code == 2) {
        await _handleTokenInvalid();
        return ApiResult(success: false, message: 'Token expired');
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
