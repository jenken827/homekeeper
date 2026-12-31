import 'hive_box_recovery_stub.dart'
    if (dart.library.io) 'hive_box_recovery_io.dart' as impl;

/// 尝试把打不开的本地 Hive 箱移到备份文件，返回备份路径（不支持的平台返回 null）。
Future<String?> backupHiveBox(String boxName) => impl.backupHiveBox(boxName);
