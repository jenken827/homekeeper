import 'dart:async';
import 'dart:math' as math;
import 'dart:ui' as ui;

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:flutter_map/flutter_map.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/location_track_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/location_api.pb.dart';
import 'package:homekeeper/services/location_tracker.dart';
import 'package:homekeeper/utils/platform.dart';
import 'package:intl/intl.dart';
import 'package:latlong2/latlong.dart';

class LocationTrackPage extends StatelessWidget {
  const LocationTrackPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) =>
          LocationTrackCubit(context.read<ServerRepository>())..load(),
      child: const _LocationTrackView(),
    );
  }
}

class _LocationTrackView extends StatefulWidget {
  const _LocationTrackView();

  @override
  State<_LocationTrackView> createState() => _LocationTrackViewState();
}

class _LocationTrackViewState extends State<_LocationTrackView> {
  static const _maxSegmentGap = Duration(minutes: 30);
  static const _devicePalette = <Color>[
    Color(0xFF0D47A1),
    Color(0xFFE65100),
    Color(0xFF6A1B9A),
    Color(0xFF1B5E20),
    Color(0xFFB71C1C),
    Color(0xFF006064),
  ];

  final MapController _mapController = MapController();
  final LayerHitNotifier<LocationPointView> _hitNotifier = ValueNotifier(null);
  late final LocationTracker _tracker;
  Timer? _reloadTimer;
  DateTime? _lastSyncAt;
  bool _mapReady = false;

  @override
  void initState() {
    super.initState();
    _tracker = GetIt.I<LocationTracker>();
    _lastSyncAt = _tracker.lastSyncAt;
    _tracker.addListener(_onTrackerChanged);
    // 若之前因权限等原因未启动，进入轨迹页时再尝试恢复前台采集。
    unawaited(_tracker.start(requestPermission: false));
  }

  @override
  void dispose() {
    _tracker.removeListener(_onTrackerChanged);
    _reloadTimer?.cancel();
    _hitNotifier.dispose();
    _mapController.dispose();
    super.dispose();
  }

  void _onTrackerChanged() {
    final syncedAt = _tracker.lastSyncAt;
    if (syncedAt == _lastSyncAt) return;
    _lastSyncAt = syncedAt;
    _reloadTimer?.cancel();
    _reloadTimer = Timer(const Duration(milliseconds: 400), () {
      if (!mounted) return;
      context.read<LocationTrackCubit>().load();
    });
  }

  Future<void> _showSelectedPoint() async {
    final cubit = context.read<LocationTrackCubit>();
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (_) => BlocProvider.value(
        value: cubit,
        child: const _SelectedPointSheet(),
      ),
    );
    cubit.clearSelection();
  }

  void _fitPoints(List<LocationPointView> points) {
    if (!_mapReady) return;
    final coordinates = <LatLng>[
      for (final point in points)
        if (point.latWgs84 != 0 || point.lngWgs84 != 0)
          LatLng(point.latWgs84, point.lngWgs84),
    ];
    if (coordinates.isEmpty) return;
    if (coordinates.length == 1) {
      _mapController.move(coordinates.first, 15);
      return;
    }
    _mapController.fitCamera(
      CameraFit.bounds(
        bounds: LatLngBounds.fromPoints(coordinates),
        padding: const EdgeInsets.all(48),
        maxZoom: 17,
      ),
    );
  }

  Future<void> _enableLocation() async {
    switch (_tracker.status) {
      case LocationTrackingStatus.serviceDisabled:
        await _tracker.openSettings();
        return;
      case LocationTrackingStatus.permissionDeniedForever:
        if (isWeb()) {
          await _tracker.start(
            requestPermission: true,
            forcePermission: true,
          );
        } else {
          await _tracker.openSettings();
        }
        return;
      default:
        await _tracker.start(requestPermission: true, forcePermission: true);
    }
  }

  @override
  Widget build(BuildContext context) {
    return BlocConsumer<LocationTrackCubit, LocationTrackState>(
      listenWhen: (previous, current) =>
          previous.dataVersion != current.dataVersion,
      listener: (context, state) {
        WidgetsBinding.instance.addPostFrameCallback((_) {
          if (mounted) _fitPoints(state.points);
        });
      },
      builder: (context, state) {
        final al = AppLocalizations.of(context)!;
        final cubit = context.read<LocationTrackCubit>();
        return Scaffold(
          appBar: AppBar(
            title: Text(al.locationTitle),
            actions: [
              IconButton(
                tooltip: al.locationRefresh,
                icon: const Icon(Icons.refresh),
                onPressed: state.isLoading ? null : cubit.load,
              ),
            ],
          ),
          body: SafeArea(
            top: false,
            child: Column(
              children: [
                _TrackingStatusCard(
                  tracker: _tracker,
                  pointCount: state.total,
                  onEnable: _enableLocation,
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(8, 0, 8, 8),
                  child: Row(
                    children: [
                      Expanded(
                        child: Wrap(
                          spacing: 8,
                          runSpacing: 4,
                          children: [
                            for (final range in LocationTrackRange.values)
                              ChoiceChip(
                                label: Text(_rangeLabel(al, range)),
                                selected: state.range == range,
                                onSelected: (_) => cubit.setRange(range),
                              ),
                          ],
                        ),
                      ),
                      if (state.isLoading)
                        const Padding(
                          padding: EdgeInsets.all(8),
                          child: SizedBox(
                            width: 18,
                            height: 18,
                            child: CircularProgressIndicator(strokeWidth: 2),
                          ),
                        ),
                    ],
                  ),
                ),
                Expanded(
                  child: _LocationMap(
                    state: state,
                    mapController: _mapController,
                    hitNotifier: _hitNotifier,
                    palette: _devicePalette,
                    maxSegmentGap: _maxSegmentGap,
                    onMapReady: () {
                      _mapReady = true;
                      _fitPoints(state.points);
                    },
                    onTap: () {
                      final hit = _hitNotifier.value;
                      if (hit == null || hit.hitValues.isEmpty) {
                        cubit.clearSelection();
                      } else {
                        cubit.select(hit.hitValues.first);
                        unawaited(_showSelectedPoint());
                      }
                    },
                    onRetry: cubit.load,
                  ),
                ),
              ],
            ),
          ),
        );
      },
    );
  }

  String _rangeLabel(AppLocalizations al, LocationTrackRange range) {
    return switch (range) {
      LocationTrackRange.today => al.locationRangeToday,
      LocationTrackRange.week => al.locationRangeWeek,
      LocationTrackRange.month => al.locationRangeMonth,
    };
  }
}

class _TrackSegment {
  const _TrackSegment(this.points, this.color);

  final List<LatLng> points;
  final Color color;
}

/// 在轨迹线上叠加方向箭头：按屏幕距离取点，缩小时稀疏、放大时变密。
/// 用 CustomPainter 直接画，避免每次缩放都重建大量 Marker widget。
class _TrackArrowLayer extends StatefulWidget {
  const _TrackArrowLayer({required this.segments});

  final List<_TrackSegment> segments;

  @override
  State<_TrackArrowLayer> createState() => _TrackArrowLayerState();
}

class _TrackArrowLayerState extends State<_TrackArrowLayer> {
  Crs? _crs;
  List<_ProjectedTrackSegment> _projected = const [];

  @override
  void didUpdateWidget(covariant _TrackArrowLayer oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (!identical(oldWidget.segments, widget.segments)) {
      _crs = null;
      _projected = const [];
    }
  }

  @override
  Widget build(BuildContext context) {
    final camera = MapCamera.of(context);
    if (_crs != camera.crs) {
      final projection = camera.crs.projection;
      _projected = [
        for (final segment in widget.segments)
          _ProjectedTrackSegment(
            [for (final point in segment.points) projection.project(point)],
            segment.color,
          ),
      ];
      _crs = camera.crs;
    }
    return IgnorePointer(
      child: MobileLayerTransformer(
        child: CustomPaint(
          size: camera.size,
          painter: _TrackArrowPainter(camera, _projected),
        ),
      ),
    );
  }
}

class _ProjectedTrackSegment {
  const _ProjectedTrackSegment(this.points, this.color);

  final List<Offset> points;
  final Color color;
}

class _TrackArrowPainter extends CustomPainter {
  const _TrackArrowPainter(this.camera, this.segments);

  final MapCamera camera;
  final List<_ProjectedTrackSegment> segments;

  static const _minSpacing = 90.0;
  static final _arrowPath = ui.Path()
    ..moveTo(0, -8)
    ..lineTo(6, 7)
    ..lineTo(0, 4)
    ..lineTo(-6, 7)
    ..close();

  @override
  void paint(Canvas canvas, Size size) {
    final zoomScale = camera.crs.scale(camera.zoom);
    final origin = camera.pixelOrigin;
    final view = (Offset.zero & size).inflate(12);
    final outline = Paint()
      ..style = PaintingStyle.stroke
      ..color = Colors.white
      ..strokeWidth = 3
      ..strokeJoin = StrokeJoin.round;
    final fill = Paint()..style = PaintingStyle.fill;

    for (final segment in segments) {
      final points = segment.points;
      if (points.length < 2) continue;
      Offset? previous;
      Offset? firstVisibleFrom;
      Offset? firstVisibleTo;
      var drawn = false;
      var pending = _minSpacing / 2;
      for (var i = 1; i < points.length; i++) {
        final current = _toScreen(points[i], zoomScale, origin);
        final from = previous ?? _toScreen(points[0], zoomScale, origin);
        final delta = current - from;
        final edge = delta.distance;
        if (edge <= 0) {
          previous = current;
          continue;
        }
        final visible = Rect.fromPoints(from, current).overlaps(view);
        if (visible && firstVisibleFrom == null) {
          firstVisibleFrom = from;
          firstVisibleTo = current;
        }
        final direction = delta / edge;
        var covered = 0.0;
        while (pending <= edge - covered) {
          covered += pending;
          pending = _minSpacing;
          if (!visible) continue;
          final position = from + direction * covered;
          if (!view.contains(position)) continue;
          _drawArrow(canvas, position, direction, segment.color, outline, fill);
          drawn = true;
        }
        pending -= edge - covered;
        previous = current;
      }
      if (!drawn && firstVisibleFrom != null && firstVisibleTo != null) {
        final position = (firstVisibleFrom + firstVisibleTo) / 2;
        if (view.contains(position)) {
          _drawArrow(
            canvas,
            position,
            firstVisibleTo - firstVisibleFrom,
            segment.color,
            outline,
            fill,
          );
        }
      }
    }
  }

  Offset _toScreen(Offset projected, double zoomScale, Offset origin) {
    final (x, y) = camera.crs.transform(
      projected.dx,
      projected.dy,
      zoomScale,
    );
    return Offset(x, y) - origin;
  }

  void _drawArrow(
    Canvas canvas,
    Offset position,
    Offset direction,
    Color color,
    Paint outline,
    Paint fill,
  ) {
    final angle = math.atan2(direction.dx, -direction.dy);
    canvas.save();
    canvas.translate(position.dx, position.dy);
    canvas.rotate(angle);
    fill.color = color;
    canvas.drawPath(_arrowPath, outline);
    canvas.drawPath(_arrowPath, fill);
    canvas.restore();
  }

  @override
  bool shouldRepaint(covariant _TrackArrowPainter oldDelegate) =>
      oldDelegate.camera != camera ||
      !identical(oldDelegate.segments, segments);
}

class _LocationMap extends StatelessWidget {
  const _LocationMap({
    required this.state,
    required this.mapController,
    required this.hitNotifier,
    required this.palette,
    required this.maxSegmentGap,
    required this.onMapReady,
    required this.onTap,
    required this.onRetry,
  });

  final LocationTrackState state;
  final MapController mapController;
  final LayerHitNotifier<LocationPointView> hitNotifier;
  final List<Color> palette;
  final Duration maxSegmentGap;
  final VoidCallback onMapReady;
  final VoidCallback onTap;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final al = AppLocalizations.of(context)!;
    final deviceColors = <String, Color>{};
    final groups = <String, List<LocationPointView>>{};
    for (final point in state.points) {
      if (point.latWgs84 == 0 && point.lngWgs84 == 0) continue;
      deviceColors.putIfAbsent(
        point.deviceId,
        () => palette[deviceColors.length % palette.length],
      );
      groups.putIfAbsent(point.deviceId, () => []).add(point);
    }

    final polylines = <Polyline<Object>>[];
    final arrowSegments = <_TrackSegment>[];
    for (final entry in groups.entries) {
      final points = [...entry.value]..sort(
          (a, b) => a.capturedAt.toDateTime().compareTo(
                b.capturedAt.toDateTime(),
              ),
        );
      final color = deviceColors[entry.key]!;
      var segment = <LatLng>[];
      DateTime? previousAt;
      for (final point in points) {
        final capturedAt = point.capturedAt.toDateTime();
        if (previousAt != null &&
            capturedAt.difference(previousAt).abs() > maxSegmentGap) {
          if (segment.length > 1) {
            polylines.add(
              Polyline<Object>(
                points: List<LatLng>.of(segment),
                color: color,
                strokeWidth: 4,
                borderColor: const Color(0x99000000),
                borderStrokeWidth: 2,
              ),
            );
            arrowSegments.add(_TrackSegment(List<LatLng>.of(segment), color));
          }
          segment.clear();
        }
        segment.add(LatLng(point.latWgs84, point.lngWgs84));
        previousAt = capturedAt;
      }
      if (segment.length > 1) {
        polylines.add(
          Polyline<Object>(
            points: segment,
            color: color,
            strokeWidth: 4,
            borderColor: const Color(0x99000000),
            borderStrokeWidth: 2,
          ),
        );
        arrowSegments.add(_TrackSegment(List<LatLng>.of(segment), color));
      }
    }

    final circles = <CircleMarker<LocationPointView>>[
      for (final point in state.points)
        if (point.latWgs84 != 0 || point.lngWgs84 != 0)
          CircleMarker<LocationPointView>(
            point: LatLng(point.latWgs84, point.lngWgs84),
            radius: state.selected?.id == point.id ? 10 : 6,
            color: deviceColors[point.deviceId] ?? Colors.blue,
            borderColor: Colors.white,
            borderStrokeWidth: state.selected?.id == point.id ? 3 : 2,
            hitValue: point,
          ),
    ];

    return Stack(
      children: [
        FlutterMap(
          mapController: mapController,
          options: MapOptions(
            initialCenter: const LatLng(35.0, 105.0),
            initialZoom: 4,
            minZoom: 2,
            maxZoom: 19,
            backgroundColor: theme.colorScheme.surfaceContainerHighest,
            onMapReady: onMapReady,
          ),
          children: [
            TileLayer(
              urlTemplate: 'https://tile.openstreetmap.de/{z}/{x}/{y}.png',
              userAgentPackageName: 'com.shifangyuan.money_tracker',
            ),
            PolylineLayer<Object>(polylines: polylines),
            _TrackArrowLayer(segments: arrowSegments),
            GestureDetector(
              behavior: HitTestBehavior.translucent,
              onTap: onTap,
              child: CircleLayer<LocationPointView>(
                hitNotifier: hitNotifier,
                circles: circles,
              ),
            ),
            SimpleAttributionLayer.singleLink(
              text: al.locationMapAttribution,
              showFlutterMapPrefix: true,
              alignment: Alignment.bottomLeft,
            ),
          ],
        ),
        if (state.isLoading && state.points.isEmpty)
          Positioned.fill(
            child: ColoredBox(
              color: theme.colorScheme.surface.withValues(alpha: 0.75),
              child: const Center(child: CircularProgressIndicator()),
            ),
          )
        else if (state.error != null && state.points.isEmpty)
          Positioned.fill(
            child: ColoredBox(
              color: theme.colorScheme.surface.withValues(alpha: 0.75),
              child: Center(
                child: Padding(
                  padding: const EdgeInsets.all(24),
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    children: [
                      Text(state.error!, textAlign: TextAlign.center),
                      const SizedBox(height: 12),
                      FilledButton.tonal(
                        onPressed: onRetry,
                        child: Text(al.locationRetry),
                      ),
                    ],
                  ),
                ),
              ),
            ),
          )
        else if (!state.isLoading && state.points.isEmpty)
          Positioned.fill(
            child: IgnorePointer(
              child: ColoredBox(
                color: theme.colorScheme.surface.withValues(alpha: 0.55),
                child: Center(
                  child: Padding(
                    padding: const EdgeInsets.all(24),
                    child: Column(
                      mainAxisSize: MainAxisSize.min,
                      children: [
                        Icon(
                          Icons.location_searching,
                          size: 44,
                          color: theme.colorScheme.primary,
                        ),
                        const SizedBox(height: 12),
                        Text(
                          al.locationEmpty,
                          style: theme.textTheme.titleMedium,
                          textAlign: TextAlign.center,
                        ),
                        const SizedBox(height: 6),
                        Text(
                          al.locationEmptyHint,
                          textAlign: TextAlign.center,
                        ),
                      ],
                    ),
                  ),
                ),
              ),
            ),
          ),
        if (state.error != null && state.points.isNotEmpty)
          Positioned(
            left: 8,
            right: 8,
            top: 8,
            child: Card(
              child: Padding(
                padding: const EdgeInsets.fromLTRB(12, 8, 8, 8),
                child: Row(
                  children: [
                    Expanded(child: Text(state.error!)),
                    TextButton(
                      onPressed: onRetry,
                      child: Text(al.locationRetry),
                    ),
                  ],
                ),
              ),
            ),
          ),
        if (state.total > state.points.length)
          Positioned(
            left: 8,
            right: 8,
            top: state.error != null && state.points.isNotEmpty ? 72 : 8,
            child: IgnorePointer(
              child: Center(
                child: Card(
                  child: Padding(
                    padding: const EdgeInsets.symmetric(
                      horizontal: 10,
                      vertical: 6,
                    ),
                    child: Text(
                      al.locationTruncated(state.points.length, state.total),
                    ),
                  ),
                ),
              ),
            ),
          ),
      ],
    );
  }
}

class _TrackingStatusCard extends StatelessWidget {
  const _TrackingStatusCard({
    required this.tracker,
    required this.pointCount,
    required this.onEnable,
  });

  final LocationTracker tracker;
  final int pointCount;
  final Future<void> Function() onEnable;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    return ListenableBuilder(
      listenable: tracker,
      builder: (context, _) {
        final status = tracker.status;
        final isProblem = status == LocationTrackingStatus.permissionDenied ||
            status == LocationTrackingStatus.permissionDeniedForever ||
            status == LocationTrackingStatus.serviceDisabled ||
            status == LocationTrackingStatus.error;
        final icon = switch (status) {
          LocationTrackingStatus.tracking => Icons.location_on,
          LocationTrackingStatus.starting => Icons.my_location,
          LocationTrackingStatus.permissionDenied ||
          LocationTrackingStatus.permissionDeniedForever =>
            Icons.location_off,
          LocationTrackingStatus.serviceDisabled => Icons.location_disabled,
          LocationTrackingStatus.error => Icons.location_off,
          LocationTrackingStatus.idle => Icons.location_searching,
        };
        final statusText = switch (status) {
          LocationTrackingStatus.tracking => al.locationStatusRecording,
          LocationTrackingStatus.starting => al.locationStatusStarting,
          LocationTrackingStatus.permissionDenied =>
            al.locationStatusPermissionDenied,
          LocationTrackingStatus.permissionDeniedForever =>
            al.locationStatusPermissionDeniedForever,
          LocationTrackingStatus.serviceDisabled =>
            al.locationStatusServiceDisabled,
          LocationTrackingStatus.error => al.locationStatusError,
          LocationTrackingStatus.idle => al.locationStatusIdle,
        };
        final details = <String>[
          if (pointCount > 0) al.locationPointCount(pointCount),
          if (tracker.pendingCount > 0)
            al.locationPendingCount(tracker.pendingCount),
          if (tracker.lastCapturedAt != null)
            al.locationLastCaptured(
              DateFormat('MM-dd HH:mm').format(tracker.lastCapturedAt!),
            ),
          if (tracker.lastSyncAt != null)
            al.locationLastSync(
              DateFormat('MM-dd HH:mm').format(tracker.lastSyncAt!),
            ),
        ];
        final messages = <String>[
          if (status == LocationTrackingStatus.permissionDenied ||
              status == LocationTrackingStatus.permissionDeniedForever)
            al.locationPermissionMessage,
          if (isWeb() &&
              (status == LocationTrackingStatus.permissionDenied ||
                  status == LocationTrackingStatus.permissionDeniedForever))
            al.locationPermissionWebHint,
          if (tracker.lastError != null && status != LocationTrackingStatus.error)
            tracker.lastError!,
          if (tracker.lastSyncError != null) tracker.lastSyncError!,
        ];
        final action = switch (status) {
          LocationTrackingStatus.idle ||
          LocationTrackingStatus.permissionDenied ||
          LocationTrackingStatus.error =>
            FilledButton.tonal(
              onPressed: onEnable,
              child: Text(al.locationEnable),
            ),
          LocationTrackingStatus.permissionDeniedForever when isWeb() =>
            FilledButton.tonal(
              onPressed: onEnable,
              child: Text(al.locationEnable),
            ),
          LocationTrackingStatus.permissionDeniedForever ||
          LocationTrackingStatus.serviceDisabled =>
            OutlinedButton(
              onPressed: tracker.openSettings,
              child: Text(al.locationOpenSettings),
            ),
          LocationTrackingStatus.starting || LocationTrackingStatus.tracking =>
            null,
        };

        return Card(
          margin: const EdgeInsets.fromLTRB(8, 8, 8, 8),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Icon(
                  icon,
                  color: isProblem
                      ? theme.colorScheme.error
                      : theme.colorScheme.primary,
                ),
                const SizedBox(width: 10),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(statusText, style: theme.textTheme.titleSmall),
                      if (details.isNotEmpty) ...[
                        const SizedBox(height: 3),
                        Text(
                          details.join(' · '),
                          style: theme.textTheme.bodySmall,
                        ),
                      ],
                      for (final message in messages) ...[
                        const SizedBox(height: 4),
                        Text(
                          message,
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: message == tracker.lastSyncError ||
                                    message == tracker.lastError ||
                                    status == LocationTrackingStatus.error
                                ? theme.colorScheme.error
                                : theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                      ],
                    ],
                  ),
                ),
                if (action != null) ...[
                  const SizedBox(width: 8),
                  action,
                ],
              ],
            ),
          ),
        );
      },
    );
  }
}

class _SelectedPointSheet extends StatelessWidget {
  const _SelectedPointSheet();

  @override
  Widget build(BuildContext context) {
    return BlocBuilder<LocationTrackCubit, LocationTrackState>(
      builder: (context, state) {
        final point = state.selected;
        if (point == null) return const SizedBox.shrink();
        final cubit = context.read<LocationTrackCubit>();
        return SafeArea(
          top: false,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(16, 0, 16, 16),
            child: _SelectedPointCard(
              point: point,
              isGeocoding: state.isGeocoding,
              actionError: state.actionError,
              onClose: () => Navigator.of(context).pop(),
              onGeocode: cubit.geocodeSelected,
            ),
          ),
        );
      },
    );
  }
}

class _SelectedPointCard extends StatelessWidget {
  const _SelectedPointCard({
    required this.point,
    required this.isGeocoding,
    required this.actionError,
    required this.onClose,
    required this.onGeocode,
  });

  final LocationPointView point;
  final bool isGeocoding;
  final String? actionError;
  final VoidCallback onClose;
  final Future<void> Function() onGeocode;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final capturedAt =
        DateFormat('yyyy-MM-dd HH:mm:ss').format(point.capturedAt.toDateTime().toLocal());
    final hasAddress = point.hasAddress() && point.address.isNotEmpty;
    final source = switch (point.source) {
      'app_open' => al.locationSourceAppOpen,
      'movement' => al.locationSourceMovement,
      _ => al.locationSourceUnknown,
    };
    return Card(
      margin: EdgeInsets.zero,
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxHeight: 260),
        child: SingleChildScrollView(
          padding: const EdgeInsets.fromLTRB(12, 6, 8, 10),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Icon(Icons.place_outlined, size: 20, color: theme.colorScheme.primary),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(capturedAt, style: theme.textTheme.titleSmall),
                  ),
                  IconButton(
                    tooltip: al.locationClose,
                    visualDensity: VisualDensity.compact,
                    icon: const Icon(Icons.close),
                    onPressed: onClose,
                  ),
                ],
              ),
              _detailRow(
                al.locationCoordinatesWgs84,
                '${point.latWgs84.toStringAsFixed(6)}, ${point.lngWgs84.toStringAsFixed(6)}',
              ),
              _detailRow(
                al.locationCoordinatesGcj02,
                '${point.latGcj02.toStringAsFixed(6)}, ${point.lngGcj02.toStringAsFixed(6)}',
              ),
              if (point.hasAccuracyM())
                _detailRow(
                  al.locationAccuracy,
                  '${point.accuracyM.toStringAsFixed(0)} m',
                ),
              _detailRow(al.locationDevice, point.deviceId),
              _detailRow(al.locationSource, source),
              const SizedBox(height: 6),
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Icon(Icons.home_outlined, size: 18),
                  const SizedBox(width: 8),
                  Expanded(
                    child: Text(
                      hasAddress ? point.address : al.locationNoAddress,
                      style: theme.textTheme.bodyMedium,
                    ),
                  ),
                  if (!hasAddress)
                    TextButton(
                      onPressed: isGeocoding ? null : onGeocode,
                      child: isGeocoding
                          ? const SizedBox(
                              width: 16,
                              height: 16,
                              child: CircularProgressIndicator(strokeWidth: 2),
                            )
                          : Text(al.locationGeocode),
                    ),
                ],
              ),
              if (hasAddress && point.addressSource == 'amap')
                Padding(
                  padding: const EdgeInsets.only(left: 26, top: 2),
                  child: Text(
                    al.locationAddressSourceAmap,
                    style: theme.textTheme.labelSmall?.copyWith(
                      color: theme.colorScheme.onSurfaceVariant,
                    ),
                  ),
                ),
              if (actionError != null)
                Padding(
                  padding: const EdgeInsets.only(left: 26, top: 6),
                  child: Text(
                    actionError!,
                    style: theme.textTheme.bodySmall?.copyWith(
                      color: theme.colorScheme.error,
                    ),
                  ),
                ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _detailRow(String label, String value) {
    return Padding(
      padding: const EdgeInsets.only(top: 3),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 96,
            child: Text(label, style: const TextStyle(fontSize: 12)),
          ),
          Expanded(
            child: SelectableText(value, style: const TextStyle(fontSize: 12)),
          ),
        ],
      ),
    );
  }
}
