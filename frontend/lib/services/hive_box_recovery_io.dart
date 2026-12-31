import 'dart:io';

import 'package:path_provider/path_provider.dart';

import '../hive/hive_paths.dart';

/// 把打不开的本地 Hive 箱移到同目录的 `.bak-<时间>`，避免直接丢数据。
Future<String?> backupHiveBox(String boxName) async {
  try {
    final documents = await getApplicationDocumentsDirectory();
    final separator = Platform.pathSeparator;
    final base = '${documents.path}$separator$hiveSubDir$separator$boxName';
    final boxFile = File('$base.hive');
    if (!await boxFile.exists()) return null;

    final now = DateTime.now();
    String two(int value) => value.toString().padLeft(2, '0');
    final stamp = '${now.year}${two(now.month)}${two(now.day)}-'
        '${two(now.hour)}${two(now.minute)}${two(now.second)}';
    final backup = '$base.hive.bak-$stamp';
    await boxFile.rename(backup);
    return backup;
  } catch (_) {
    return null;
  }
}
