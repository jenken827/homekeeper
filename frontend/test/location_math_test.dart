import 'package:flutter_test/flutter_test.dart';
import 'package:homekeeper/utils/location_math.dart';

void main() {
  test('distance between nearby points', () {
    final d = locationDistanceMeters(39.9042, 116.4074, 39.9042, 116.4074);
    expect(d, 0);
    final d2 = locationDistanceMeters(39.9042, 116.4074, 39.9052, 116.4074);
    expect(d2, greaterThan(100));
    expect(d2, lessThan(120));
  });

  test('first movement point is recorded', () {
    expect(
      locationShouldRecord(lastLat: null, lastLng: null, lat: 39, lng: 116),
      isTrue,
    );
  });

  test('poor accuracy is ignored', () {
    expect(
      locationShouldRecord(
        lastLat: 39,
        lastLng: 116,
        lat: 39.001,
        lng: 116.001,
        accuracy: 201,
      ),
      isFalse,
    );
  });

  test('small movement is ignored, threshold movement is recorded', () {
    expect(
      locationShouldRecord(
        lastLat: 39.9042,
        lastLng: 116.4074,
        lat: 39.9042,
        lng: 116.4074,
        accuracy: 10,
      ),
      isFalse,
    );
    expect(
      locationShouldRecord(
        lastLat: 39.9042,
        lastLng: 116.4074,
        lat: 39.9045,
        lng: 116.4074,
        accuracy: 10,
      ),
      isTrue,
    );
  });
}
