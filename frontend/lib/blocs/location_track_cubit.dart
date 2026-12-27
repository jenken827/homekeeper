import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/location_api.pb.dart';

enum LocationTrackRange { today, week, month }

class LocationTrackState {
  final bool isLoading;
  final bool isGeocoding;
  final LocationTrackRange range;
  final List<LocationPointView> points;
  final int total;
  final int dataVersion;
  final LocationPointView? selected;
  final String? error;
  final String? actionError;

  const LocationTrackState({
    this.isLoading = false,
    this.isGeocoding = false,
    this.range = LocationTrackRange.week,
    this.points = const [],
    this.total = 0,
    this.dataVersion = 0,
    this.selected,
    this.error,
    this.actionError,
  });

  LocationTrackState copyWith({
    bool? isLoading,
    bool? isGeocoding,
    LocationTrackRange? range,
    List<LocationPointView>? points,
    int? total,
    int? dataVersion,
    LocationPointView? selected,
    bool clearSelected = false,
    String? error,
    bool clearError = false,
    String? actionError,
    bool clearActionError = false,
  }) {
    return LocationTrackState(
      isLoading: isLoading ?? this.isLoading,
      isGeocoding: isGeocoding ?? this.isGeocoding,
      range: range ?? this.range,
      points: points ?? this.points,
      total: total ?? this.total,
      dataVersion: dataVersion ?? this.dataVersion,
      selected: clearSelected ? null : (selected ?? this.selected),
      error: clearError ? null : (error ?? this.error),
      actionError: clearActionError ? null : (actionError ?? this.actionError),
    );
  }
}

class LocationTrackCubit extends Cubit<LocationTrackState> {
  final ServerRepository _repo;
  int _loadSeq = 0;

  LocationTrackCubit(this._repo) : super(const LocationTrackState());

  Future<void> load() async {
    if (isClosed) return;
    final seq = ++_loadSeq;
    emit(state.copyWith(isLoading: true, clearError: true));
    final now = DateTime.now();
    final start = switch (state.range) {
      LocationTrackRange.today => DateTime(now.year, now.month, now.day),
      LocationTrackRange.week => now.subtract(const Duration(days: 7)),
      LocationTrackRange.month => now.subtract(const Duration(days: 30)),
    };
    final res = await _repo.locationPointList(
      rangeStart: start,
      rangeEnd: now,
      pageSize: 5000,
    );
    if (isClosed || seq != _loadSeq) return;
    if (!res.success) {
      emit(state.copyWith(
        isLoading: false,
        error: res.message ?? '加载位置轨迹失败',
      ));
      return;
    }
    final points = res.data?.list ?? const <LocationPointView>[];
    final selectedId = state.selected?.id;
    LocationPointView? selected;
    if (selectedId != null) {
      for (final p in points) {
        if (p.id == selectedId) {
          selected = p;
          break;
        }
      }
    }
    emit(state.copyWith(
      isLoading: false,
      points: points,
      total: res.data?.total ?? points.length,
      dataVersion: state.dataVersion + 1,
      selected: selected,
      clearSelected: selected == null,
    ));
  }

  Future<void> setRange(LocationTrackRange range) async {
    if (range == state.range) return;
    if (isClosed) return;
    emit(state.copyWith(
      range: range,
      clearSelected: true,
      clearActionError: true,
    ));
    await load();
  }

  void select(LocationPointView point) {
    if (isClosed) return;
    emit(state.copyWith(
      selected: point,
      clearActionError: true,
    ));
  }

  void clearSelection() {
    if (isClosed) return;
    emit(state.copyWith(clearSelected: true, clearActionError: true));
  }

  Future<void> geocodeSelected() async {
    final selected = state.selected;
    if (selected == null || state.isGeocoding || isClosed) return;
    if (selected.hasAddress() && selected.address.isNotEmpty) return;
    final targetId = selected.id;
    emit(state.copyWith(isGeocoding: true, clearActionError: true));
    final res = await _repo.locationPointGeocode(targetId.toInt());
    if (isClosed) return;
    if (!res.success) {
      emit(state.copyWith(
        isGeocoding: false,
        actionError: res.message ?? '地址解析失败',
      ));
      return;
    }
    final address = res.data?.address ?? '';
    final source = res.data?.addressSource ?? '';
    final updated = selected.copyWith((m) {
      m.address = address;
      m.addressSource = source;
      if (res.data?.geocodedAt != null) {
        m.geocodedAt = res.data!.geocodedAt;
      }
    });
    final points = [
      for (final p in state.points) p.id == updated.id ? updated : p,
    ];
    final stillSelected = state.selected?.id == targetId;
    emit(state.copyWith(
      isGeocoding: false,
      points: points,
      selected: stillSelected ? updated : null,
    ));
  }
}
