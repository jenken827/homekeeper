import 'dart:async';

import 'package:dio/dio.dart';
import 'package:flutter_skeleton/proto/native/common.pb.dart';
import 'package:flutter_skeleton/proto/native/demo_api.pb.dart';
import 'package:get_it/get_it.dart';
import 'package:protobuf/protobuf.dart';
import 'package:talker_flutter/talker_flutter.dart';

import '../proto/native/enum.pbenum.dart';
import '../services/local_storage.dart';
import '../services/logger.dart';

/// API 响应结果
class ApiResult<T> {
  final T? data;
  final String? message;
  final bool success;

  ApiResult({this.data, this.message, required this.success});
}

class ServerRepository {
  late final Dio _dio;
  Talker get _logger => getLogger();

  String? _baseUrl;

  ServerRepository._();

  factory ServerRepository() {
    final inst = ServerRepository._();
    final ls = GetIt.I.get<LocalStorage>();
    //TODO: 从本地存储获取配置
    inst._init(null);
    return inst;
  }

  void _init(String? baseUrl) {
    _baseUrl = baseUrl;
    _dio = Dio(
      BaseOptions(
        connectTimeout: const Duration(seconds: 30),
        receiveTimeout: const Duration(seconds: 30),
        sendTimeout: const Duration(seconds: 30),
        // 默认使用 JSON 格式
        contentType: 'application/json',
      ),
    );

    // 添加拦截器
    _dio.interceptors.add(
      InterceptorsWrapper(
        onRequest: (options, handler) {
          // 动态获取认证 Token，确保登录后能使用最新 token
          final ls = GetIt.I.get<LocalStorage>();
          final token = ls.token;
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

  /// 创建demo
  Future<ApiResult<DemoRespData>> demoCreate({
    required String name,
    required String email,
  }) async {
    try {
      final req = DemoReq(name: name, email: email);

      final response = await _dio.post(
        '$_baseUrl/native.DemoSerivce/DemoCreate',
        data: req.toProto3Json(),
      );

      final data = response.data as Map<String, dynamic>;
      final respData = extractRespData<DemoRespData>(data, DemoRespData());
      return ApiResult(success: true, data: respData);
    } on DioException catch (e) {
      _logger.error('新增demo失败: ${e.message}');
      return ApiResult(success: false, message: e.toString());
    } catch (e) {
      _logger.error('新增demo失败: $e');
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
