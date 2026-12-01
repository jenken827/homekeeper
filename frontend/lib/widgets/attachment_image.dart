import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';

/// 附件字节的进程内缓存
///
/// 一张小票会在列表缩略图、详情大图、聊天消息里各出现一次；不去重的话
/// 翻一页库存要把同一张图下载好几遍。
class AttachmentCache {
  static final Map<int, Uint8List> _bytes = {};
  static final Map<int, Future<Uint8List?>> _inflight = {};

  static Uint8List? peek(int id) => _bytes[id];

  static Future<Uint8List?> load(BuildContext context, int id) {
    final cached = _bytes[id];
    if (cached != null) return Future.value(cached);
    return _inflight[id] ??= () async {
      final repo = context.read<ServerRepository>();
      final result = await repo.attachmentGet(id);
      final raw = result.data?.data;
      if (raw != null && raw.isNotEmpty) {
        final data = Uint8List.fromList(raw);
        _bytes[id] = data;
        return data;
      }
      return null;
    }().whenComplete(() => _inflight.remove(id));
  }

  static void clear() {
    _bytes.clear();
    _inflight.clear();
  }
}

/// 显示一张附件图（缩略图或大图）
///
/// [bytes] 用于「刚拍下、还没进服务端」的本地图，优先于 [id]。
class AttachmentImage extends StatelessWidget {
  final int id;
  final Uint8List? bytes;
  final double? width;
  final double? height;
  final BoxFit fit;
  final BorderRadius? borderRadius;
  final bool tappable;

  const AttachmentImage({
    super.key,
    required this.id,
    this.bytes,
    this.width,
    this.height,
    this.fit = BoxFit.cover,
    this.borderRadius,
    this.tappable = true,
  });

  @override
  Widget build(BuildContext context) {
    final radius = borderRadius ?? BorderRadius.circular(8);
    final image = bytes != null
        ? Image.memory(bytes!, width: width, height: height, fit: fit)
        : _RemoteImage(id: id, width: width, height: height, fit: fit);
    final clipped = ClipRRect(borderRadius: radius, child: image);
    if (!tappable) return clipped;
    return GestureDetector(
      onTap: () => showAttachmentViewer(context, id: id, bytes: bytes),
      child: clipped,
    );
  }
}

class _RemoteImage extends StatefulWidget {
  final int id;
  final double? width;
  final double? height;
  final BoxFit fit;

  const _RemoteImage({
    required this.id,
    this.width,
    this.height,
    required this.fit,
  });

  @override
  State<_RemoteImage> createState() => _RemoteImageState();
}

class _RemoteImageState extends State<_RemoteImage> {
  Uint8List? _bytes;
  bool _failed = false;

  @override
  void initState() {
    super.initState();
    _bytes = AttachmentCache.peek(widget.id);
    if (_bytes == null) _fetch();
  }

  Future<void> _fetch() async {
    final data = await AttachmentCache.load(context, widget.id);
    if (!mounted) return;
    setState(() {
      _bytes = data;
      _failed = data == null;
    });
  }

  @override
  Widget build(BuildContext context) {
    final placeholder = Container(
      width: widget.width,
      height: widget.height,
      color: Theme.of(context).colorScheme.surfaceContainerHighest,
      alignment: Alignment.center,
      child: _failed
          ? const Icon(Icons.broken_image_outlined, size: 20)
          : const SizedBox(
              width: 16,
              height: 16,
              child: CircularProgressIndicator(strokeWidth: 2),
            ),
    );
    final bytes = _bytes;
    if (bytes == null) return placeholder;
    return Image.memory(
      bytes,
      width: widget.width,
      height: widget.height,
      fit: widget.fit,
      gaplessPlayback: true,
    );
  }
}

/// 点开看大图
Future<void> showAttachmentViewer(
  BuildContext context, {
  required int id,
  Uint8List? bytes,
}) {
  return showDialog<void>(
    context: context,
    barrierColor: Colors.black87,
    builder: (context) => Dialog.fullscreen(
      backgroundColor: Colors.black,
      child: Stack(
        children: [
          Positioned.fill(
            child: InteractiveViewer(
              maxScale: 5,
              child: Center(
                child: bytes != null
                    ? Image.memory(bytes)
                    : FutureBuilder<Uint8List?>(
                        future: AttachmentCache.load(context, id),
                        builder: (context, snapshot) {
                          final data = snapshot.data;
                          if (data == null) {
                            return const CircularProgressIndicator();
                          }
                          return Image.memory(data);
                        },
                      ),
              ),
            ),
          ),
          Positioned(
            top: 8,
            right: 8,
            child: IconButton(
              icon: const Icon(Icons.close, color: Colors.white),
              onPressed: () => Navigator.of(context).pop(),
            ),
          ),
        ],
      ),
    ),
  );
}
