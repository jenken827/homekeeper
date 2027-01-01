import 'dart:async';

import 'package:flutter/foundation.dart';

/// 结束当前登录会话时，清理所有账号相关的客户端状态。
///
/// 手动退出、服务端返回 token 失效、启动时发现会话已过期都必须走同一条路径；
/// 否则应用级的 AI 对话、附件缓存或定位队列会串到下一个账号。
class SessionManager {
  SessionManager({
    required this.deleteSession,
    required this.stopLocation,
    required this.clearAttachments,
    this.resetChat,
  });

  final Future<void> Function() deleteSession;
  final Future<void> Function() stopLocation;
  final Future<void> Function() clearAttachments;
  Future<void> Function()? resetChat;

  Future<void>? _ending;

  /// AI 对话状态由 App 创建，创建后再把重置动作接进来。
  void setChatReset(Future<void> Function() reset) {
    resetChat = reset;
  }

  /// 并发调用只会真正执行一次清理。
  Future<void> end() {
    return _ending ??= _end().whenComplete(() => _ending = null);
  }

  Future<void> _end() async {
    await _run(deleteSession);
    await _run(stopLocation);
    await _run(clearAttachments);
    await _run(resetChat);
  }

  Future<void> _run(Future<void> Function()? action) async {
    if (action == null) return;
    try {
      await action();
    } catch (error, stackTrace) {
      debugPrint('session cleanup failed: $error\n$stackTrace');
    }
  }
}
