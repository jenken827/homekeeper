import 'package:flutter/foundation.dart';

/// Hive 本地数据子目录。
///
/// 目录名沿用改名前的 `money-tracker`，避免旧版本本地数据迁移；
/// 这不是品牌展示面，不要跟着应用改名。
const String hiveSubDir = kReleaseMode ? 'money-tracker' : 'money-tracker-dev';
