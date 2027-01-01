import 'dart:async';
import 'dart:math';

import 'package:flutter/foundation.dart';
import 'package:geolocator/geolocator.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/location_api.pb.dart';
import 'package:homekeeper/services/local_storage.dart';
import 'package:homekeeper/utils/location_math.dart';
import 'package:homekeeper/utils/platform.dart';
import 'package:protobuf/well_known_types/google/protobuf/timestamp.pb.dart';

/// 定位采集状态
enum LocationTrackingStatus {
  idle,
  starting,
  tracking,
  permissionDenied,
  permissionDeniedForever,
  serviceDisabled,
  error,
}

/// 前台定位采集器
///
/// App 打开时在已授权/允许请求的情况下取一次当前位置；之后前台期间监听位置变化，
/// 只在移动超过阈值时追加点。位置点与日记完全无关。点先写本地加密队列，联网后
/// 批量上传；重传以 client_point_id 幂等。
class LocationTracker extends ChangeNotifier {
  LocationTracker(this._ls, this._repo) {
    _loadPending();
  }

  static const _queueKey = 'pending';
  static const _batchSize = 50;
  static const _retryDelay = Duration(seconds: 30);
  static const _foregroundLocationInterval = Duration(seconds: 10);

  final LocalStorage _ls;
  final ServerRepository _repo;

  final List<Map<String, dynamic>> _pending = [];
  StreamSubscription<Position>? _positionSub;
  Timer? _syncRetry;
  Future<void> _writeTail = Future<void>.value();

  LocationTrackingStatus _status = LocationTrackingStatus.idle;
  LocationPermission? _permission;
  String? _lastError;
  String? _lastSyncError;
  DateTime? _lastCapturedAt;
  DateTime? _lastSyncAt;
  bool _starting = false;
  bool _syncing = false;
  bool _foreground = true;
  double? _lastRecordedLat;
  double? _lastRecordedLng;

  LocationTrackingStatus get status => _status;
  LocationPermission? get permission => _permission;
  String? get lastError => _lastError;
  String? get lastSyncError => _lastSyncError;
  DateTime? get lastCapturedAt => _lastCapturedAt;
  DateTime? get lastSyncAt => _lastSyncAt;
  int get pendingCount => _pending.length;
  bool get isTracking => _positionSub != null;

  /// 开始（或恢复）前台采集。
  ///
  /// [requestPermission] 仅在首次打开/登录/用户主动点“开启定位”时为 true；
  /// 从后台恢复时不再反复弹权限框。
  Future<void> start({
    bool requestPermission = true,
    bool forcePermission = false,
  }) async {
    _foreground = true;
    // 先过滤掉其他账号/服务器的待上传点，再做「是否已在采集」的短路判断；
    // 否则旧定位流还在时直接 return，会把上一个账号的队列留到这次会话。
    await _dropForeignPending();
    if (_starting || _positionSub != null) return;
    _starting = true;
    _status = LocationTrackingStatus.starting;
    _lastError = null;
    notifyListeners();
    try {
      if (!_ls.isLoggedIn) {
        _status = LocationTrackingStatus.idle;
        return;
      }
      unawaited(syncNow());
      final serviceEnabled = await Geolocator.isLocationServiceEnabled();
      if (!serviceEnabled) {
        _status = LocationTrackingStatus.serviceDisabled;
        return;
      }
      var permission = await Geolocator.checkPermission();
      if (permission == LocationPermission.denied ||
          permission == LocationPermission.unableToDetermine ||
          (forcePermission && permission == LocationPermission.deniedForever)) {
        if (requestPermission || forcePermission) {
          permission = await Geolocator.requestPermission();
        }
      }
      _permission = permission;
      if (permission == LocationPermission.denied) {
        _status = LocationTrackingStatus.permissionDenied;
        return;
      }
      if (permission == LocationPermission.deniedForever) {
        _status = LocationTrackingStatus.permissionDeniedForever;
        return;
      }
      if (permission != LocationPermission.whileInUse &&
          permission != LocationPermission.always) {
        _status = LocationTrackingStatus.permissionDenied;
        return;
      }
      if (!_foreground) {
        _status = LocationTrackingStatus.idle;
        return;
      }
      // 启动时先取一次；失败不阻塞后续位置流。
      final captured = await _captureCurrent('app_open');
      if (!_foreground) {
        _status = LocationTrackingStatus.idle;
        return;
      }
      _listen();
      _status = LocationTrackingStatus.tracking;
      _permission = permission;
      if (captured) _lastError = null;
      unawaited(syncNow());
    } on LocationServiceDisabledException {
      _status = LocationTrackingStatus.serviceDisabled;
    } on PermissionDeniedException {
      _status = LocationTrackingStatus.permissionDenied;
    } catch (e) {
      _status = LocationTrackingStatus.error;
      _lastError = _describeError(e);
    } finally {
      _starting = false;
      notifyListeners();
    }
  }

  /// 暂停位置流（切后台/锁屏），保留本地待上传队列。
  Future<void> pause() async {
    _foreground = false;
    _syncRetry?.cancel();
    _syncRetry = null;
    await _positionSub?.cancel();
    _positionSub = null;
    if (_status == LocationTrackingStatus.tracking ||
        _status == LocationTrackingStatus.starting) {
      _status = LocationTrackingStatus.idle;
    }
    notifyListeners();
  }

  /// 退出登录/切换账号时停止并清空本地未上传队列。
  Future<void> stop({bool clearPending = false}) async {
    await pause();
    _lastRecordedLat = null;
    _lastRecordedLng = null;
    _lastError = null;
    _lastSyncError = null;
    _permission = null;
    if (clearPending) {
      _pending.clear();
      await _persistQueue();
    }
    _status = LocationTrackingStatus.idle;
    notifyListeners();
  }

  /// 打开系统设置：权限永久拒绝时进应用设置，定位服务关闭时进定位设置。
  Future<void> openSettings() async {
    if (isWeb()) return;
    if (_status == LocationTrackingStatus.permissionDeniedForever) {
      await Geolocator.openAppSettings();
    } else {
      await Geolocator.openLocationSettings();
    }
  }

  Future<bool> _captureCurrent(String source) async {
    try {
      final position = await Geolocator.getCurrentPosition(
        locationSettings: _currentSettings(),
      );
      if (!_foreground) return false;
      await _record(position, source);
      return true;
    } on LocationServiceDisabledException {
      rethrow;
    } on PermissionDeniedException {
      rethrow;
    } on TimeoutException {
      _lastError = '获取当前位置超时';
      notifyListeners();
      return false;
    } catch (e) {
      _lastError = _describeError(e);
      notifyListeners();
      return false;
    }
  }

  void _listen() {
    if (!_foreground || _positionSub != null) return;
    _positionSub =
        Geolocator.getPositionStream(locationSettings: _streamSettings())
            .listen(
              _onPosition,
              onError: (Object e) {
                if (e is LocationServiceDisabledException) {
                  _status = LocationTrackingStatus.serviceDisabled;
                  _positionSub?.cancel();
                  _positionSub = null;
                } else {
                  _lastError = _describeError(e);
                }
                notifyListeners();
              },
            );
  }

  Future<void> _onPosition(Position position) async {
    if (!_foreground) return;
    if (!_ls.isLoggedIn) {
      await pause();
      return;
    }
    final shouldRecord = locationShouldRecord(
      lastLat: _lastRecordedLat,
      lastLng: _lastRecordedLng,
      lat: position.latitude,
      lng: position.longitude,
      accuracy: position.hasAccuracy ? position.accuracy : null,
    );
    if (!shouldRecord || !_foreground) return;
    await _record(position, 'movement');
  }

  Future<void> _record(Position position, String source) async {
    if (!_foreground || !_ls.isLoggedIn) return;
    final userId = _ls.user?.id.toString();
    if (userId == null) return;
    final deviceId = await _ls.ensureLocationDeviceId();
    final point = <String, dynamic>{
      'client_point_id': _newPointId(),
      'scope': _ls.accountScope,
      'user_id': userId,
      'device_id': deviceId,
      'captured_at': position.timestamp.toUtc().toIso8601String(),
      'lat_wgs84': position.latitude,
      'lng_wgs84': position.longitude,
      'accuracy_m': position.hasAccuracy ? position.accuracy : null,
      'altitude_m': position.hasAltitude ? position.altitude : null,
      'speed_mps': position.hasSpeed ? position.speed : null,
      'heading_deg': position.hasHeading ? position.heading : null,
      'source': source,
    };
    _pending.add(point);
    _lastRecordedLat = position.latitude;
    _lastRecordedLng = position.longitude;
    _lastCapturedAt = DateTime.now();
    await _persistQueue();
    notifyListeners();
    unawaited(syncNow());
  }

  /// 把本地队列分批上传；成功的点从本地删除，失败保留并稍后重试。
  Future<void> syncNow() async {
    final scope = _ls.accountScope;
    if (_syncing || _pending.isEmpty || !_ls.isLoggedIn) return;
    _syncing = true;
    _syncRetry?.cancel();
    _syncRetry = null;
    try {
      while (_pending.isNotEmpty) {
        if (!_ls.isLoggedIn || _ls.accountScope != scope) break;
        _pending.removeWhere((p) => p['scope'] != scope);
        if (_pending.isEmpty) break;
        final batch = _pending.take(_batchSize).toList(growable: false);
        final inputs = batch
            .map(_toInput)
            .whereType<LocationPointInput>()
            .toList();
        if (inputs.isEmpty) {
          _pending.removeWhere((p) => p['captured_at'] is! String);
          await _persistQueue();
          continue;
        }
        final res = await _repo.locationPointUpload(points: inputs);
        if (!res.success) {
          _lastSyncError = res.message ?? '上传位置失败';
          _scheduleRetry();
          break;
        }
        final ids = batch
            .map((p) => p['client_point_id'])
            .whereType<String>()
            .toSet();
        _pending.removeWhere((p) => ids.contains(p['client_point_id']));
        await _persistQueue();
        _lastSyncAt = DateTime.now();
        _lastSyncError = null;
        notifyListeners();
      }
      if (!_ls.isLoggedIn) {
        await pause();
      }
    } finally {
      _syncing = false;
      notifyListeners();
    }
  }

  void _scheduleRetry() {
    _syncRetry?.cancel();
    _syncRetry = Timer(_retryDelay, () {
      _syncRetry = null;
      if (_pending.isNotEmpty && _positionSub != null) {
        unawaited(syncNow());
      }
    });
  }

  Future<void> _dropForeignPending() async {
    final scope = _ls.accountScope;
    final before = _pending.length;
    _pending.removeWhere((p) => p['scope'] != scope);
    if (_pending.length != before) {
      await _persistQueue();
    }
  }

  void _loadPending() {
    final raw = _ls.locationBox.get(_queueKey);
    if (raw is! List) return;
    final scope = _ls.accountScope;
    for (final item in raw) {
      if (item is! Map) continue;
      final point = <String, dynamic>{};
      item.forEach((key, value) {
        if (key is String) point[key] = value;
      });
      if (point['scope'] == scope &&
          point['client_point_id'] is String &&
          point['captured_at'] is String) {
        _pending.add(point);
      }
    }
  }

  Future<void> _persistQueue() async {
    final snapshot = _pending
        .map((p) => Map<String, dynamic>.from(p))
        .toList(growable: false);
    final next = _writeTail.then<void>((_) async {
      try {
        await _ls.locationBox.put(_queueKey, snapshot);
      } catch (_) {
        // 本地写失败时保留内存中的点，下一次写入会带上完整队列。
      }
    });
    _writeTail = next;
    await next;
  }

  LocationPointInput? _toInput(Map<String, dynamic> p) {
    final id = p['client_point_id'];
    final deviceId = p['device_id'];
    final captured = p['captured_at'];
    final lat = p['lat_wgs84'];
    final lng = p['lng_wgs84'];
    if (id is! String ||
        deviceId is! String ||
        captured is! String ||
        lat is! num ||
        lng is! num) {
      return null;
    }
    final at = DateTime.tryParse(captured);
    if (at == null) return null;
    return LocationPointInput(
      clientPointId: id,
      deviceId: deviceId,
      capturedAt: Timestamp.fromDateTime(at.toUtc()),
      latWgs84: lat.toDouble(),
      lngWgs84: lng.toDouble(),
      accuracyM: _asDouble(p['accuracy_m']),
      altitudeM: _asDouble(p['altitude_m']),
      speedMps: _asDouble(p['speed_mps']),
      headingDeg: _asDouble(p['heading_deg']),
      source: p['source'] is String ? p['source'] as String : null,
    );
  }

  LocationSettings _currentSettings() {
    const timeout = Duration(seconds: 20);
    if (isWeb()) {
      return WebSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        maximumAge: Duration.zero,
        timeLimit: timeout,
      );
    }
    if (defaultTargetPlatform == TargetPlatform.iOS) {
      return AppleSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        timeLimit: timeout,
        pauseLocationUpdatesAutomatically: false,
        allowBackgroundLocationUpdates: false,
      );
    }
    if (defaultTargetPlatform == TargetPlatform.android) {
      return AndroidSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        intervalDuration: _foregroundLocationInterval,
        timeLimit: timeout,
      );
    }
    if (isOhos()) {
      return _OhosLocationSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        intervalDuration: _foregroundLocationInterval,
        timeLimit: timeout,
      );
    }
    return const LocationSettings(
      accuracy: LocationAccuracy.high,
      distanceFilter: 0,
      timeLimit: timeout,
    );
  }

  LocationSettings _streamSettings() {
    if (isWeb()) {
      return WebSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        maximumAge: Duration.zero,
      );
    }
    if (defaultTargetPlatform == TargetPlatform.iOS) {
      return AppleSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        pauseLocationUpdatesAutomatically: false,
        allowBackgroundLocationUpdates: false,
      );
    }
    if (defaultTargetPlatform == TargetPlatform.android) {
      return AndroidSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        intervalDuration: _foregroundLocationInterval,
      );
    }
    if (isOhos()) {
      return _OhosLocationSettings(
        accuracy: LocationAccuracy.high,
        distanceFilter: 0,
        intervalDuration: _foregroundLocationInterval,
      );
    }
    return const LocationSettings(
      accuracy: LocationAccuracy.high,
      distanceFilter: 0,
    );
  }

  String _describeError(Object e) {
    if (e is LocationServiceDisabledException) return '系统定位服务未开启';
    if (e is PermissionDeniedException) return '定位权限被拒绝';
    if (e is TimeoutException) return '获取当前位置超时';
    if (e is PermissionDefinitionsNotFoundException) {
      return '应用缺少定位权限声明';
    }
    return '定位失败：$e';
  }

  String _newPointId() {
    final rnd = Random.secure();
    return List<int>.generate(
      16,
      (_) => rnd.nextInt(256),
    ).map((b) => b.toRadixString(16).padLeft(2, '0')).join();
  }

  double? _asDouble(dynamic value) {
    return value is num ? value.toDouble() : null;
  }
}

/// 鸿蒙定位设置。
///
/// `geolocator_ohos` 用 `timeInterval` 接收更新间隔；不能直接使用
/// `OhosSettings`，否则普通 Flutter 构建会编译不到该类型。
class _OhosLocationSettings extends LocationSettings {
  const _OhosLocationSettings({
    super.accuracy,
    super.distanceFilter,
    super.timeLimit,
    this.intervalDuration,
  });

  final Duration? intervalDuration;

  @override
  Map<String, dynamic> toJson() => <String, dynamic>{
    ...super.toJson(),
    'timeInterval': intervalDuration?.inMilliseconds,
  };
}
