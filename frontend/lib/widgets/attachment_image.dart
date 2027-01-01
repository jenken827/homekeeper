import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/services/attachment_store.dart';
import 'package:homekeeper/services/local_storage.dart';

/// 附件字节缓存（内存 + 磁盘）
///
/// 不再让每个图片组件自己拿着 `setState` 等结果：缓存本身是 ChangeNotifier，
/// 字节一到就通知所有在等这张图的组件重建。这样「图下载完了但界面还转圈」的
/// 情况不会再出现——不管是晚到、还是切页面回来。
class AttachmentCache extends ChangeNotifier {
  AttachmentCache._();

  static final AttachmentCache instance = AttachmentCache._();

  /// 内存里最多留这么多字节。
  ///
  /// 一张手机照片 2MB，不设上限的话翻几十张就是几百 MB，系统会先杀别的 App 再杀我们。
  static const int _maxMemoryBytes = 48 << 20;

  final Map<String, Uint8List> _bytes = {};
  final Map<String, Future<Uint8List?>> _inflight = {};
  // 记录失败的键，供组件显示「点一下重试」而不是一直转圈
  final Set<String> _failed = {};

  /// 缓存键按「服务器 + 用户 + 附件 id + 缩略图」隔离。
  static String keyFor({
    required String scope,
    required int id,
    required bool thumb,
  }) => '${AttachmentStore.keyPrefix}$scope:$id:${thumb ? 't' : 'o'}';

  String _key(int id, bool thumb) {
    return keyFor(
      scope: GetIt.I<LocalStorage>().accountScope,
      id: id,
      thumb: thumb,
    );
  }

  /// 已有的字节（同步，命中就能直接渲染）
  Uint8List? peek(int id, {bool thumb = true}) => _bytes[_key(id, thumb)];

  /// 把本地已有的字节直接放进缓存。
  ///
  /// 用在「刚拍完 / 刚上传成功」：字节本来就在手上，没必要再向服务端要一遍
  /// （服务端那张图可能还要回源 PFM，一圈下来好几秒）。
  void seed(int id, Uint8List bytes) {
    if (id <= 0 || bytes.isEmpty) return;
    _put(_key(id, true), bytes);
    _put(_key(id, false), bytes);
  }

  /// 这张图是不是已经确定加载失败
  bool failed(int id, {bool thumb = true}) => _failed.contains(_key(id, thumb));

  /// 取图：内存 → 磁盘 → 网络（失败重试一次）
  Future<Uint8List?> load(BuildContext context, int id, {bool thumb = true}) {
    final key = _key(id, thumb);
    final cached = _bytes[key];
    if (cached != null) return Future.value(cached);

    final pending = _inflight[key];
    if (pending != null) return pending;

    final repo = context.read<ServerRepository>();
    final future = _load(
      repo,
      key,
      id,
      thumb,
    ).whenComplete(() => _inflight.remove(key));
    _inflight[key] = future;
    return future;
  }

  Future<Uint8List?> _load(
    ServerRepository repo,
    String key,
    int id,
    bool thumb,
  ) async {
    // 1) 磁盘：重启 App / 换页面都不用再下载
    final stored = await AttachmentStore.instance.read(key);
    if (stored != null && stored.isNotEmpty) {
      _put(key, stored);
      return stored;
    }

    // 2) 网络：偶发的冷连接/超时重试一次，别让一张图卡住整个列表
    for (var attempt = 0; attempt < 2; attempt++) {
      final result = await repo.attachmentGet(id, thumb: thumb);
      final raw = result.data?.data;
      if (raw != null && raw.isNotEmpty) {
        final data = Uint8List.fromList(raw);
        _put(key, data);
        unawaited(AttachmentStore.instance.write(key, data));
        return data;
      }
      if (attempt == 0) {
        await Future<void>.delayed(const Duration(milliseconds: 400));
      }
    }

    _failed.add(key);
    notifyListeners();
    return null;
  }

  void _put(String key, Uint8List data) {
    // 先删再插：Map 保持插入顺序，末尾就是「最近用过」，淘汰时从头部删
    _bytes.remove(key);
    _bytes[key] = data;
    _failed.remove(key);
    _evict();
    notifyListeners();
  }

  /// 超出 [\_maxMemoryBytes] 时淘汰最久没用的（至少留一条，别刚塞进来就删掉）
  void _evict() {
    if (_bytes.isEmpty) return;
    var total = _bytes.values.fold<int>(0, (sum, bytes) => sum + bytes.length);
    while (total > _maxMemoryBytes && _bytes.length > 1) {
      final oldest = _bytes.keys.first;
      total -= _bytes.remove(oldest)?.length ?? 0;
    }
  }

  /// 丢掉失败标记，让组件重新请求
  void retry(int id, {bool thumb = true}) {
    final key = _key(id, thumb);
    _failed.remove(key);
    notifyListeners();
  }

  /// 清空内存缓存（退出登录时配合 [AttachmentStore.clear]）
  void clear() {
    _bytes.clear();
    _inflight.clear();
    _failed.clear();
    notifyListeners();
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
        ? Image.memory(
            bytes!,
            width: width,
            height: height,
            fit: fit,
            cacheWidth: decodePixelsFor(context, width, height),
          )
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

/// 解码尺寸：按「显示逻辑像素 × 设备像素比」算，最多 2048。
///
/// 不设这个，一张 4000px 宽的手机照片会按原尺寸解码成约 48MB 位图；
/// Flutter 的图片缓存默认只有 100MB，翻两三张就开始淘汰，上下滑动时
/// 每滑回来一次都要重新解码（看着就是「已经加载过又要重新加载」）。
int? decodePixelsFor(BuildContext context, double? width, double? height) {
  double? longest;
  if (width != null && width > 0) longest = width;
  if (height != null && height > 0 && (longest == null || height > longest)) {
    longest = height;
  }
  if (longest == null) return null;
  final ratio = MediaQuery.maybeOf(context)?.devicePixelRatio ?? 1.0;
  return (longest * ratio).round().clamp(64, 2048);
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
  @override
  void initState() {
    super.initState();
    _ensureLoaded();
  }

  @override
  void didUpdateWidget(covariant _RemoteImage oldWidget) {
    super.didUpdateWidget(oldWidget);
    // 列表刷新后同一个位置可能换成了另一件物品，id 变了要重新取
    if (oldWidget.id != widget.id || oldWidget.thumb != widget.thumb) {
      _ensureLoaded();
    }
  }

  void _ensureLoaded() {
    final cache = AttachmentCache.instance;
    if (cache.peek(widget.id, thumb: widget.thumb) == null) {
      unawaited(cache.load(context, widget.id, thumb: widget.thumb));
    }
  }

  void _retry() {
    AttachmentCache.instance.retry(widget.id, thumb: widget.thumb);
    setState(() {});
    _ensureLoaded();
  }

  @override
  Widget build(BuildContext context) {
    return AnimatedBuilder(
      animation: AttachmentCache.instance,
      builder: (context, _) {
        final cache = AttachmentCache.instance;
        final bytes = cache.peek(widget.id, thumb: widget.thumb);

        if (bytes != null) {
          return Image.memory(
            bytes,
            width: widget.width,
            height: widget.height,
            fit: widget.fit,
            gaplessPlayback: true,
            cacheWidth: decodePixelsFor(context, widget.width, widget.height),
          );
        }

        final failed = cache.failed(widget.id, thumb: widget.thumb);
        return GestureDetector(
          onTap: failed ? _retry : null,
          child: Container(
            width: widget.width,
            height: widget.height,
            color: Theme.of(context).colorScheme.surfaceContainerHighest,
            alignment: Alignment.center,
            child: failed
                ? Icon(
                    Icons.refresh,
                    size: 20,
                    color: Theme.of(context).colorScheme.primary,
                    semanticLabel: AppLocalizations.of(context)!
                        .attachmentRetry,
                  )
                : const SizedBox(
                    width: 16,
                    height: 16,
                    child: CircularProgressIndicator(strokeWidth: 2),
                  ),
          ),
        );
      },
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
                        future: AttachmentCache.instance.load(
                          context,
                          id,
                          thumb: false,
                        ),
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
          // 关闭按钮要压一层半透明底：图常常是大片白色（小票、白底商品图），
          // 纯白图标在这种背景上等于看不见；SafeArea 再避开状态栏 / 刘海。
          Positioned(
            top: 0,
            right: 0,
            child: SafeArea(
              minimum: const EdgeInsets.all(8),
              child: IconButton(
                tooltip: AppLocalizations.of(context)!.close,
                style: IconButton.styleFrom(
                  backgroundColor: Colors.black54,
                  foregroundColor: Colors.white,
                ),
                icon: const Icon(Icons.close),
                onPressed: () => Navigator.of(context).pop(),
              ),
            ),
          ),
        ],
      ),
    ),
  );
}
