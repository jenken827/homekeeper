import 'dart:math' as math;

/// 两点间大圆距离（米）。
double locationDistanceMeters(
  double lat1,
  double lng1,
  double lat2,
  double lng2,
) {
  const earthRadius = 6371000.0;
  final dLat = _rad(lat2 - lat1);
  final dLng = _rad(lng2 - lng1);
  final a =
      math.sin(dLat / 2) * math.sin(dLat / 2) +
      math.cos(_rad(lat1)) *
          math.cos(_rad(lat2)) *
          math.sin(dLng / 2) *
          math.sin(dLng / 2);
  return 2 * earthRadius * math.atan2(math.sqrt(a), math.sqrt(1 - a));
}

double _rad(double deg) => deg * math.pi / 180.0;

/// 前台位置流是否应追加一个轨迹点。
///
/// 定位精度差于 [maxAccuracyMeters] 时不记；第一次移动没有上一个点时直接记；
/// 之后只有距离上一个已记录点达到 [minDistanceMeters] 才记。
bool locationShouldRecord({
  required double? lastLat,
  required double? lastLng,
  required double lat,
  required double lng,
  double? accuracy,
  double minDistanceMeters = 30,
  double maxAccuracyMeters = 200,
}) {
  if (accuracy != null && accuracy > maxAccuracyMeters) return false;
  if (lastLat == null || lastLng == null) return true;
  return locationDistanceMeters(lastLat, lastLng, lat, lng) >=
      minDistanceMeters;
}
