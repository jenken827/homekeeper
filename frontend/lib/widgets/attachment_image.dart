import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';

/// 附件字节的进程内缓存
///
/// 一张小票会在列表缩略图、详情大图、聊天消息里各出现一次；不去重的话
/// 翻一页库存要把同一张图下载好几遍。
class AttachmentCache {
  static final Map<String, Uint8List> _bytes = {};
  static final Map<String, Future<Uint8List?>> _inflight = {};

  /// 缩略图和原图分开缓存：一张小票列表要缩略图、点开要大图，不能互相顶掉
  static String _key(int id, bool thumb) => '$id:${thumb ? 't' : 'o'}';

  static Uint8List? peek(int id, {bool thumb = true}) =>
      _bytes[_key(id, thumb)];

  static Future<Uint8List?> load(
    BuildContext context,
    int id, {
    bool thumb = true,
  }) {
    final key = _key(id, thumb);
    final cached = _bytes[key];
    if (cached != null) return Future.value(cached);
    return _inflight[key] ??= () async {
      final repo = context.read<ServerRepository>();
      final result = await repo.attachmentGet(id, thumb: thumb);
      final raw = result.data?.data;
      if (raw != null && raw.isNotEmpty) {
        final data = Uint8List.fromList(raw);
        _bytes[key] = data;
        return data;
      }
      return null;
    }().whenComplete(() => _inflight.remove(key));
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

  /// 取缩略图（列表、封面、聊天气泡都够用）；大图查看器另有原图请求
  final bool useThumb;

  const AttachmentImage({
    super.key,
    required this.id,
    this.bytes,
    this.width,
    this.height,
    this.fit = BoxFit.cover,
    this.borderRadius,
    this.tappable = true,
    this.useThumb = true,
  });

  @override
  Widget build(BuildContext context) {
    final radius = borderRadius ?? BorderRadius.circular(8);
    final image = bytes != null
        ? Image.memory(bytes!, width: width, height: height, fit: fit)
        : _RemoteImage(
            id: id,
            thumb: useThumb,
            width: width,
            height: height,
            fit: fit,
          );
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
  final bool thumb;
  final double? width;
  final double? height;
  final BoxFit fit;

  const _RemoteImage({
    required this.id,
    required this.thumb,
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
    _bytes = AttachmentCache.peek(widget.id, thumb: widget.thumb);
    if (_bytes == null) _fetch();
  }

  Future<void> _fetch() async {
    final data =
        await AttachmentCache.load(context, widget.id, thumb: widget.thumb);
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
                        future: AttachmentCache.load(context, id, thumb: false),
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
