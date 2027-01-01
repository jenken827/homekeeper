import 'dart:typed_data';

import 'package:hive_ce_flutter/hive_flutter.dart';

/// 附件图片的本地磁盘缓存
///
/// 网络不慢，但每次打开列表都重新下载几十 KB 也难受，而且断网时列表会一直转圈。
/// 这里把图片字节按「服务器 + 用户 + 附件 id + 是否缩略图」存进 Hive，重启 App 后直接命中。
///
/// 淘汰策略：超过 [maxEntries] 条就删最旧的；缩略图几十 KB 一条，300 条大约几 MB。
class AttachmentStore {
  AttachmentStore._();

  static final AttachmentStore instance = AttachmentStore._();

  static const String _boxName = 'attachment_cache.db';
  static const int maxEntries = 300;

  /// 键前缀：换前缀等于让旧缓存整体失效。
  ///
  /// v1 存的是「缩略图还没生成时 PFM 回退给的**原图**」——一张手机照片 2MB，
  /// 300 条就是几百 MB。v2 起服务端会自己缩图，顺手在首次打开时清掉 v1；
  /// v3 起键里带服务器 + 用户作用域，避免换账号或换服务器命中旧图。
  static const String keyPrefix = 'v3:';

  Box? _box;

  Future<Box> _open() async {
    final cached = _box;
    if (cached != null && cached.isOpen) return cached;
    final box = await Hive.openBox(_boxName);
    // 清掉旧前缀的条目（只跑一次：清完就没有了）
    final legacy = box.keys
        .where((key) => !'$key'.startsWith(keyPrefix))
        .toList(growable: false);
    if (legacy.isNotEmpty) {
      await box.deleteAll(legacy);
    }
    _box = box;
    return box;
  }

  /// 读缓存；没有就返回 null
  Future<Uint8List?> read(String key) async {
    final box = await _open();
    final value = box.get(key);
    if (value is Uint8List) return value;
    if (value is List<int>) return Uint8List.fromList(value);
    return null;
  }

  /// 写缓存（失败不影响显示，静默忽略）
  Future<void> write(String key, Uint8List bytes) async {
    final box = await _open();
    await box.put(key, bytes);
    if (box.length > maxEntries) {
      final keys = box.keys.take(box.length - maxEntries).toList();
      await box.deleteAll(keys);
    }
  }

  /// 清空（退出登录时调用，避免下一个账号看到上一个账号的图）
  Future<void> clear() async {
    final box = await _open();
    await box.clear();
  }
}
