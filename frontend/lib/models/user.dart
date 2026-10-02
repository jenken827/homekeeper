/// 本地账号用户信息（对应后端 UserInfo）
class User {
  final int id;
  final String username;
  final String? nickname;
  final String? email;
  final String? avatar;

  const User({
    required this.id,
    required this.username,
    this.nickname,
    this.email,
    this.avatar,
  });

  /// 展示名：优先昵称，其次用户名
  String get displayName =>
      (nickname != null && nickname!.isNotEmpty) ? nickname! : username;
}

/// 登录会话（token + 用户信息），整体存入本地加密 Box
class Session {
  final String accessToken;

  /// 过期时间（Unix 秒），为空表示不校验
  final int? expiresAt;

  final User user;

  const Session({required this.accessToken, this.expiresAt, required this.user});

  /// token 是否已过期
  bool get isExpired {
    final at = expiresAt;
    if (at == null) return false;
    return DateTime.now().millisecondsSinceEpoch ~/ 1000 >= at;
  }
}
