import 'package:flutter/widgets.dart';
import 'package:get_it/get_it.dart';
import 'package:web/web.dart' as web;

import '../models/models.dart';
import 'casdoor_auth_service.dart';
import 'local_storage.dart';

/// 重定向回调处理过程中产生的错误，供登录页在启动后提示用户
String? _redirectError;

/// Web 端发起 Casdoor 登录：整页跳转到授权页
///
/// 跳转会重建整个 Dart 上下文，因此这里只负责把 PKCE 参数落盘并跳转，
/// 换取 token 的动作在应用重新启动后由 [handleCasdoorRedirect] 完成。
Future<User?> loginWithCasdoor(BuildContext context) async {
  final localStorage = GetIt.I<LocalStorage>();
  final config = localStorage.casdoorConfig;
  if (config == null) {
    throw StateError('Casdoor is not configured');
  }

  final pkce = CasdoorLoginHelper.generatePkce();
  final redirectUri = _currentPageUri().toString();
  await localStorage.savePendingLogin(
    codeVerifier: pkce.codeVerifier,
    state: pkce.state,
    redirectUri: redirectUri,
  );

  final authUri = CasdoorAuthUrlBuilder(
    serverUrl: config.serverUrl,
    clientId: config.clientId,
    redirectUri: redirectUri,
    codeChallenge: pkce.codeChallenge,
    state: pkce.state,
  ).build();

  // 整页跳转，此后当前页面即被卸载
  web.window.location.assign(authUri.toString());
  return null;
}

/// 处理 Casdoor 授权回调（地址栏上的 `?code=xxx&state=yyy`）
///
/// 成功返回登录用户，失败返回 null 并把错误留给 [takeCasdoorRedirectError]。
/// 该函数不抛异常，避免启动阶段直接白屏。
Future<User?> handleCasdoorRedirect(LocalStorage localStorage) async {
  final params = Uri.base.queryParameters;
  final code = params['code'];
  final state = params['state'];
  if (code == null || state == null) {
    return null;
  }

  // 先清掉地址栏里的 code/state，避免刷新或复制链接时重复使用授权码
  try {
    _cleanCallbackParams();
  } catch (_) {
    // 清理地址栏失败不影响换取 token
  }

  try {
    final pending = localStorage.pendingLogin;
    if (pending == null) {
      throw StateError('pending login not found');
    }
    if (pending['state'] != state) {
      throw StateError('state mismatch');
    }
    final config = localStorage.casdoorConfig;
    if (config == null) {
      throw StateError('Casdoor is not configured');
    }

    final token = await CasdoorTokenExchange(
      serverUrl: config.serverUrl,
      clientId: config.clientId,
    ).exchange(code, pending['codeVerifier']!);

    await localStorage.clearPendingLogin();
    return await CasdoorLoginHelper.saveLoginInfo(token);
  } catch (e) {
    await localStorage.clearPendingLogin();
    _redirectError = '$e';
    return null;
  }
}

/// 取走一次重定向错误（取走后即清空）
String? takeCasdoorRedirectError() {
  final error = _redirectError;
  _redirectError = null;
  return error;
}

/// 当前页面地址（去掉 query / fragment），用作 OAuth 的 redirect_uri
///
/// 由运行地址推导而非硬编码，兼容 `--base-href` 部署在子路径的场景。
Uri _currentPageUri() {
  final location = web.window.location;
  return Uri.parse('${location.origin}${location.pathname}');
}

/// 用 History API 把地址栏还原成干净的页面地址
void _cleanCallbackParams() {
  web.window.history.replaceState(null, '', _currentPageUri().toString());
}
