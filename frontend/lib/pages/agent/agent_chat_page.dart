import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:image_picker/image_picker.dart';
import 'package:homekeeper/blocs/agent_chat_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/agent_api.pb.dart';
import 'package:homekeeper/widgets/attachment_image.dart';
import 'package:record/record.dart';

class AgentChatPage extends StatelessWidget {
  const AgentChatPage({super.key});

  @override
  Widget build(BuildContext context) {
    // Cubit 挂在应用级（见 App），这里不再随页面 dispose：
    // 切页面/切应用时请求继续跑，回来还能拿到回复。
    return const _AgentChatView();
  }
}

class _AgentChatView extends StatefulWidget {
  const _AgentChatView();

  @override
  State<_AgentChatView> createState() => _AgentChatViewState();
}

class _AgentChatViewState extends State<_AgentChatView> {
  final TextEditingController _input = TextEditingController();
  final ScrollController _scroll = ScrollController();
  final ImagePicker _picker = ImagePicker();

  final List<_PickedImage> _images = [];

  AudioRecorder? _recorder;
  StreamSubscription<Uint8List>? _audioSub;
  final List<int> _audioChunks = [];
  Timer? _timer;
  bool _recording = false;
  int _recordSeconds = 0;

  @override
  void initState() {
    super.initState();
    // 配置只拉一次，历史每次打开刷一遍；上一轮没回话的会自己接着等
    context.read<AgentChatCubit>().ensureLoaded();
  }

  @override
  void dispose() {
    _timer?.cancel();
    _audioSub?.cancel();
    _recorder?.dispose();
    _input.dispose();
    _scroll.dispose();
    super.dispose();
  }

  /// 回到最新一条。列表是 reverse 的，最新一条在 offset = minScrollExtent（0）处。
  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scroll.hasClients) return;
      final target = _scroll.position.minScrollExtent;
      if ((_scroll.offset - target).abs() < 1) return;
      _scroll.animateTo(
        target,
        duration: const Duration(milliseconds: 200),
        curve: Curves.easeOut,
      );
    });
  }

  Future<void> _send() async {
    final text = _input.text;
    if (text.trim().isEmpty && _images.isEmpty) return;
    final images = List<_PickedImage>.of(_images);
    _input.clear();
    setState(() => _images.clear());
    // send 在第一个 await 之前就已经把本地消息入列了，先滚到最新，
    // 免得用户正翻着旧消息时只看到自己的气泡被追加在屏幕外。
    final sending = context.read<AgentChatCubit>().send(
      text,
      images: images
          .map((item) => AgentImage(data: item.bytes, mimeType: item.mimeType))
          .toList(),
    );
    _scrollToBottom();
    await sending;
  }

  Future<void> _pickImage(ImageSource source) async {
    try {
      // 不传 maxWidth/imageQuality：保留原始字节，PFM 才能和相册备份按
      // BLAKE3 命中同一份内容；缩略图由服务端生成。
      final List<XFile> files;
      if (source == ImageSource.gallery) {
        files = await _picker.pickMultiImage(limit: 4);
      } else {
        final one = await _picker.pickImage(source: source);
        files = one == null ? const [] : [one];
      }
      if (files.isEmpty) return;
      final picked = <_PickedImage>[];
      var total = _images.fold<int>(0, (sum, item) => sum + item.bytes.length);
      for (final file in files) {
        final bytes = await file.readAsBytes();
        if (bytes.length > 10 * 1024 * 1024) {
          if (!mounted) return;
          _snack(AppLocalizations.of(context)!.aiImageTooLarge);
          continue;
        }
        if (total + bytes.length > 12 * 1024 * 1024) {
          if (!mounted) return;
          _snack(AppLocalizations.of(context)!.aiImageTooLarge);
          break;
        }
        total += bytes.length;
        picked.add(
          _PickedImage(
            bytes: bytes,
            mimeType: file.mimeType ?? _guessMime(file.path),
          ),
        );
        if (_images.length + picked.length >= 4) break;
      }
      if (!mounted || picked.isEmpty) return;
      setState(() => _images.addAll(picked));
    } catch (e) {
      if (!mounted) return;
      _snack('$e');
    }
  }

  String _guessMime(String path) {
    final lower = path.toLowerCase();
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    if (lower.endsWith('.heic')) return 'image/heic';
    return 'image/jpeg';
  }

  Future<void> _showImageSheet() async {
    final al = AppLocalizations.of(context)!;
    final source = await showModalBottomSheet<ImageSource>(
      context: context,
      builder: (context) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.photo_camera_outlined),
              title: Text(al.aiCamera),
              onTap: () => Navigator.pop(context, ImageSource.camera),
            ),
            ListTile(
              leading: const Icon(Icons.photo_library_outlined),
              title: Text(al.aiGallery),
              onTap: () => Navigator.pop(context, ImageSource.gallery),
            ),
          ],
        ),
      ),
    );
    if (source != null) await _pickImage(source);
  }

  Future<void> _toggleRecord() async {
    if (_recording) {
      await _stopRecord();
      return;
    }
    final al = AppLocalizations.of(context)!;
    final config = context.read<AgentChatCubit>().state.config;
    if (config == null || !config.enabled) {
      _snack(al.aiNeedModel);
      return;
    }
    if (!config.asrEnabled) {
      _snack(al.aiVoiceUnsupported);
      return;
    }

    final recorder = AudioRecorder();
    final allowed = await recorder.hasPermission();
    if (!allowed) {
      await recorder.dispose();
      if (mounted) _snack(al.aiMicPermission);
      return;
    }

    try {
      final stream = await recorder.startStream(
        const RecordConfig(
          // startStream 各端都不支持带容器头的 WAV，这里只录裸 PCM16，
          // WAV 头由客户端自己补。
          encoder: AudioEncoder.pcm16bits,
          sampleRate: 16000,
          numChannels: 1,
          echoCancel: true,
          noiseSuppress: true,
        ),
      );
      if (!mounted) {
        await recorder.dispose();
        return;
      }
      _audioChunks.clear();
      _recorder = recorder;
      _audioSub = stream.listen(_audioChunks.addAll);
      _timer = Timer.periodic(const Duration(seconds: 1), (_) {
        if (!mounted) return;
        setState(() => _recordSeconds++);
        if (_recordSeconds >= 60) _stopRecord();
      });
      setState(() {
        _recording = true;
        _recordSeconds = 0;
      });
    } catch (e) {
      await recorder.dispose();
      if (mounted) _snack('$e');
    }
  }

  Future<void> _stopRecord() async {
    if (!_recording || !mounted) return;
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<AgentChatCubit>();
    setState(() => _recording = false);
    _timer?.cancel();
    _timer = null;
    final recorder = _recorder;
    _recorder = null;
    final done = Completer<void>();
    final sub = _audioSub;
    _audioSub = null;
    if (sub != null) {
      sub.onDone(done.complete);
    } else {
      done.complete();
    }
    await recorder?.stop();
    await done.future.timeout(const Duration(seconds: 2), onTimeout: () {});
    await sub?.cancel();
    await recorder?.dispose();

    final pcm = Uint8List.fromList(_audioChunks);
    _audioChunks.clear();
    if (pcm.length < 8000) {
      _snack(al.aiRecordingTooShort);
      return;
    }
    final text = await cubit.transcribe(_pcmToWav(pcm));
    if (text != null && text.trim().isNotEmpty && mounted) {
      _input.text = text.trim();
      _input.selection = TextSelection.collapsed(offset: _input.text.length);
    }
  }

  /// PCM16 单声道 16kHz → 44 字节 WAV 头 + 数据
  Uint8List _pcmToWav(Uint8List pcm) {
    const sampleRate = 16000;
    const channels = 1;
    const bits = 16;
    final byteRate = sampleRate * channels * bits ~/ 8;
    final blockAlign = channels * bits ~/ 8;
    final header = ByteData(44);
    void tag(int offset, String value) {
      for (var i = 0; i < value.length; i++) {
        header.setUint8(offset + i, value.codeUnitAt(i));
      }
    }

    tag(0, 'RIFF');
    header.setUint32(4, 36 + pcm.length, Endian.little);
    tag(8, 'WAVE');
    tag(12, 'fmt ');
    header.setUint32(16, 16, Endian.little);
    header.setUint16(20, 1, Endian.little); // PCM
    header.setUint16(22, channels, Endian.little);
    header.setUint32(24, sampleRate, Endian.little);
    header.setUint32(28, byteRate, Endian.little);
    header.setUint16(32, blockAlign, Endian.little);
    header.setUint16(34, bits, Endian.little);
    tag(36, 'data');
    header.setUint32(40, pcm.length, Endian.little);

    final out = Uint8List(44 + pcm.length);
    out.setAll(0, header.buffer.asUint8List());
    out.setAll(44, pcm);
    return out;
  }

  void _snack(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  void _openSettings() {
    final cubit = context.read<AgentChatCubit>();
    showDialog<void>(
      context: context,
      builder: (_) => _AgentSettingsDialog(
        cubit: cubit,
        initialConfig: cubit.state.config,
        providers: cubit.state.providers,
      ),
    );
  }

  Future<void> _confirmClear(AppLocalizations al) async {
    final ok = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        content: Text(al.aiClearChatConfirm),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(context, false),
            child: Text(al.aiCancel),
          ),
          FilledButton(
            onPressed: () => Navigator.pop(context, true),
            child: Text(al.aiClearChat),
          ),
        ],
      ),
    );
    if (ok == true && mounted) {
      context.read<AgentChatCubit>().startNewConversation();
    }
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return Scaffold(
      appBar: AppBar(
        title: Text(al.aiTitle),
        actions: [
          BlocBuilder<AgentChatCubit, AgentChatState>(
            buildWhen: (prev, curr) =>
                prev.messages.length != curr.messages.length,
            builder: (context, state) {
              if (state.messages.isEmpty) return const SizedBox.shrink();
              return IconButton(
                tooltip: al.aiClearChat,
                icon: const Icon(Icons.delete_sweep_outlined),
                onPressed: () => _confirmClear(al),
              );
            },
          ),
          IconButton(
            tooltip: al.aiSettingsTitle,
            icon: const Icon(Icons.tune),
            onPressed: _openSettings,
          ),
        ],
      ),
      body: BlocListener<AgentChatCubit, AgentChatState>(
        listenWhen: (prev, curr) =>
            curr.error != null && prev.error != curr.error,
        listener: (context, state) {
          if (state.error != null) {
            _snack(state.error!);
          }
        },
        child: BlocBuilder<AgentChatCubit, AgentChatState>(
          builder: (context, state) {
            if (state.loadingConfig && state.config == null) {
              return const Center(child: CircularProgressIndicator());
            }
            return Column(
              children: [
                if (!state.configured) _SetupBanner(onTap: _openSettings),
                Expanded(child: _buildMessages(al, state)),
                if (state.transcribing)
                  _TranscribingBar(text: al.aiTranscribing),
                if (_recording)
                  _RecordingBar(seconds: _recordSeconds, text: al),
                _buildComposer(al, state),
              ],
            );
          },
        ),
      ),
    );
  }

  Widget _buildMessages(AppLocalizations al, AgentChatState state) {
    if (state.messages.isEmpty) {
      // 历史还在路上：别先闪一下「示例问题」，再跳成一段长对话
      if (state.loadingHistory) {
        return const Center(child: CircularProgressIndicator());
      }
      return _EmptyState(
        al: al,
        onPick: (text) {
          _input.text = text;
          _input.selection = TextSelection.collapsed(offset: text.length);
        },
      );
    }
    // 列表用 reverse：offset 0 就是最新一条，所以一打开页面就停在底部，
    // 新消息也始终在视野内侧（正序 + 打开后 jumpTo(maxScrollExtent) 不可靠：
    // 懒加载只量到已构建的 item，图片异步撑高后 maxScrollExtent 还会继续变大）。
    final messages = state.messages;
    final busy = state.busy;
    return ListView.builder(
      controller: _scroll,
      reverse: true,
      padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
      itemCount: messages.length + (busy ? 1 : 0),
      itemBuilder: (context, index) {
        if (busy && index == 0) {
          return Padding(
            padding: const EdgeInsets.symmetric(vertical: 10),
            child: Row(
              children: [
                const SizedBox(
                  width: 16,
                  height: 16,
                  child: CircularProgressIndicator(strokeWidth: 2),
                ),
                const SizedBox(width: 10),
                Text(al.aiThinking),
              ],
            ),
          );
        }
        final offset = busy ? index - 1 : index;
        final message = messages[messages.length - 1 - offset];
        return _MessageBubble(message: message, al: al);
      },
    );
  }

  Widget _buildComposer(AppLocalizations al, AgentChatState state) {
    if (state.transcribing) return const SizedBox.shrink();
    return SafeArea(
      top: false,
      child: Container(
        padding: const EdgeInsets.fromLTRB(8, 6, 8, 8),
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.surface,
          border: Border(
            top: BorderSide(color: Theme.of(context).dividerColor),
          ),
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (_images.isNotEmpty)
              SizedBox(
                height: 76,
                child: ListView.separated(
                  scrollDirection: Axis.horizontal,
                  padding: const EdgeInsets.fromLTRB(8, 4, 8, 8),
                  itemCount: _images.length,
                  separatorBuilder: (_, _) => const SizedBox(width: 8),
                  itemBuilder: (context, index) => _ImagePreview(
                    bytes: _images[index].bytes,
                    indexLabel: al.aiOcrImageIndex(index + 1),
                    removeLabel: al.aiRemoveImage,
                    onRemove: () => setState(() => _images.removeAt(index)),
                  ),
                ),
              ),
            if (_images.isNotEmpty)
              Padding(
                padding: const EdgeInsets.fromLTRB(10, 0, 10, 4),
                child: Align(
                  alignment: Alignment.centerLeft,
                  child: Text(
                    al.aiOcrHint,
                    style: Theme.of(context).textTheme.bodySmall,
                  ),
                ),
              ),
            Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                IconButton(
                  tooltip: al.aiAttachImage,
                  icon: Icon(
                    Icons.image_outlined,
                    color: state.config?.vision == false
                        ? Theme.of(context).disabledColor
                        : null,
                  ),
                  onPressed: state.config?.vision == false
                      ? () => _snack(al.aiVision)
                      : _showImageSheet,
                ),
                Expanded(
                  child: TextField(
                    controller: _input,
                    minLines: 1,
                    maxLines: 5,
                    textInputAction: TextInputAction.newline,
                    decoration: InputDecoration(
                      hintText: al.aiInputHint,
                      isDense: true,
                      border: OutlineInputBorder(
                        borderRadius: BorderRadius.circular(22),
                      ),
                      contentPadding: const EdgeInsets.symmetric(
                        horizontal: 14,
                        vertical: 10,
                      ),
                    ),
                  ),
                ),
                IconButton(
                  tooltip: al.aiRecording,
                  icon: Icon(
                    _recording ? Icons.stop_circle : Icons.mic_none,
                    color: _recording
                        ? Theme.of(context).colorScheme.error
                        : null,
                  ),
                  onPressed: state.busy ? null : _toggleRecord,
                ),
                IconButton.filled(
                  tooltip: al.aiSend,
                  icon: const Icon(Icons.arrow_upward),
                  onPressed: state.busy ? null : _send,
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class _SetupBanner extends StatelessWidget {
  final VoidCallback onTap;

  const _SetupBanner({required this.onTap});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final scheme = Theme.of(context).colorScheme;
    return Card(
      margin: const EdgeInsets.all(12),
      color: scheme.primaryContainer,
      child: Padding(
        padding: const EdgeInsets.all(14),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              al.aiNotConfigured,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 6),
            Text(
              al.aiNotConfiguredHint,
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 10),
            Align(
              alignment: Alignment.centerRight,
              child: FilledButton.icon(
                onPressed: onTap,
                icon: const Icon(Icons.settings),
                label: Text(al.aiViewConfig),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _TranscribingBar extends StatelessWidget {
  final String text;

  const _TranscribingBar({required this.text});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
      child: Row(
        children: [
          const SizedBox(
            width: 16,
            height: 16,
            child: CircularProgressIndicator(strokeWidth: 2),
          ),
          const SizedBox(width: 10),
          Text(text),
        ],
      ),
    );
  }
}

class _RecordingBar extends StatelessWidget {
  final int seconds;
  final AppLocalizations text;

  const _RecordingBar({required this.seconds, required this.text});

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    return Container(
      margin: const EdgeInsets.fromLTRB(12, 0, 12, 8),
      padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
      decoration: BoxDecoration(
        color: scheme.errorContainer,
        borderRadius: BorderRadius.circular(12),
      ),
      child: Row(
        children: [
          Icon(Icons.fiber_manual_record, color: scheme.error, size: 18),
          const SizedBox(width: 8),
          Text('${text.aiRecording} ${seconds}s'),
          const Spacer(),
          Text(text.aiTapToStop, style: Theme.of(context).textTheme.bodySmall),
        ],
      ),
    );
  }
}

class _PickedImage {
  final Uint8List bytes;
  final String mimeType;

  const _PickedImage({required this.bytes, required this.mimeType});
}

class _ImagePreview extends StatelessWidget {
  final Uint8List bytes;
  final String indexLabel;
  final String removeLabel;
  final VoidCallback onRemove;

  const _ImagePreview({
    required this.bytes,
    required this.indexLabel,
    required this.removeLabel,
    required this.onRemove,
  });

  @override
  Widget build(BuildContext context) {
    return Stack(
      children: [
        ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: Image.memory(bytes, width: 64, height: 64, fit: BoxFit.cover),
        ),
        // 序号：用户要写 ocr:2 时得知道哪张是第 2 张
        Positioned(
          left: 4,
          bottom: 4,
          child: Container(
            padding: const EdgeInsets.symmetric(horizontal: 5, vertical: 1),
            decoration: BoxDecoration(
              color: Colors.black54,
              borderRadius: BorderRadius.circular(6),
            ),
            child: Text(
              indexLabel,
              style: const TextStyle(color: Colors.white, fontSize: 10),
            ),
          ),
        ),
        Positioned(
          top: -6,
          right: -6,
          child: IconButton(
            tooltip: removeLabel,
            visualDensity: VisualDensity.compact,
            icon: const Icon(Icons.cancel, size: 20),
            onPressed: onRemove,
          ),
        ),
      ],
    );
  }
}

class _EmptyState extends StatelessWidget {
  final AppLocalizations al;
  final ValueChanged<String> onPick;

  const _EmptyState({required this.al, required this.onPick});

  @override
  Widget build(BuildContext context) {
    final suggestions = <String>[
      al.aiExample1,
      al.aiExample2,
      al.aiExample3,
      al.aiExample4,
      al.aiExample5,
    ];
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const SizedBox(height: 20),
          Icon(
            Icons.auto_awesome,
            size: 40,
            color: Theme.of(context).colorScheme.primary,
          ),
          const SizedBox(height: 14),
          Text(
            al.aiEmptyTitle,
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 8),
          Text(
            al.aiEmptyHint,
            style: Theme.of(context).textTheme.bodyMedium?.copyWith(
              color: Theme.of(context).colorScheme.onSurfaceVariant,
            ),
          ),
          const SizedBox(height: 20),
          Wrap(
            spacing: 8,
            runSpacing: 8,
            children: suggestions
                .map(
                  (text) => ActionChip(
                    label: Text(text),
                    onPressed: () => onPick(text),
                  ),
                )
                .toList(),
          ),
        ],
      ),
    );
  }
}

class _MessageBubble extends StatelessWidget {
  final ChatMessage message;
  final AppLocalizations al;

  const _MessageBubble({required this.message, required this.al});

  @override
  Widget build(BuildContext context) {
    final scheme = Theme.of(context).colorScheme;
    final isUser = message.role == 'user';
    final background = message.isError
        ? scheme.errorContainer
        : isUser
        ? scheme.primary
        : scheme.surfaceContainerHighest;
    final foreground = message.isError
        ? scheme.onErrorContainer
        : isUser
        ? scheme.onPrimary
        : scheme.onSurface;

    return Align(
      alignment: isUser ? Alignment.centerRight : Alignment.centerLeft,
      child: Container(
        constraints: BoxConstraints(
          maxWidth: MediaQuery.sizeOf(context).width * 0.86,
        ),
        margin: const EdgeInsets.symmetric(vertical: 4),
        padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 9),
        decoration: BoxDecoration(
          color: background,
          borderRadius: BorderRadius.circular(14),
        ),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (message.attachments.isNotEmpty) ...[
              Wrap(
                spacing: 6,
                runSpacing: 6,
                children: message.attachments
                    .map(
                      (item) => ConstrainedBox(
                        constraints: const BoxConstraints(maxHeight: 220),
                        child: AttachmentImage(
                          id: item.id,
                          bytes: item.bytes,
                          fit: BoxFit.contain,
                        ),
                      ),
                    )
                    .toList(),
              ),
              if (message.text.isNotEmpty) const SizedBox(height: 8),
            ],
            if (message.text.isNotEmpty)
              SelectableText(message.text, style: TextStyle(color: foreground)),
            if (message.steps.isNotEmpty) ...[
              const SizedBox(height: 8),
              Divider(height: 1, color: foreground.withValues(alpha: 0.2)),
              const SizedBox(height: 6),
              Text(
                '${al.aiToolSteps} ${message.steps.length}',
                style: TextStyle(
                  fontSize: 11,
                  color: foreground.withValues(alpha: 0.7),
                ),
              ),
              const SizedBox(height: 4),
              Wrap(
                spacing: 6,
                runSpacing: 4,
                children: message.steps
                    .map(
                      (step) => _StepChip(step: step, foreground: foreground),
                    )
                    .toList(),
              ),
            ],
            if (message.route != null && message.route!.autoModel) ...[
              const SizedBox(height: 6),
              Text(
                '${al.aiIntent}：${message.route!.intent} · '
                '${al.aiRouteBy}：${message.route!.executorModel}',
                style: TextStyle(
                  fontSize: 11,
                  color: foreground.withValues(alpha: 0.65),
                ),
              ),
            ],
          ],
        ),
      ),
    );
  }
}

class _StepChip extends StatelessWidget {
  final AgentStep step;
  final Color foreground;

  const _StepChip({required this.step, required this.foreground});

  @override
  Widget build(BuildContext context) {
    final icon = step.isError
        ? Icons.error_outline
        : step.isWrite
        ? Icons.edit_note
        : Icons.search;
    final color = step.isError
        ? Theme.of(context).colorScheme.error
        : foreground.withValues(alpha: 0.8);
    return Tooltip(
      message: step.summary,
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
        decoration: BoxDecoration(
          border: Border.all(color: color.withValues(alpha: 0.35)),
          borderRadius: BorderRadius.circular(20),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(icon, size: 13, color: color),
            const SizedBox(width: 4),
            Text(
              step.title.isNotEmpty ? step.title : step.tool,
              style: TextStyle(fontSize: 11, color: color),
            ),
          ],
        ),
      ),
    );
  }
}

/// 模型设置对话框
class _AgentSettingsDialog extends StatefulWidget {
  final AgentChatCubit cubit;
  final AgentConfigView? initialConfig;
  final List<AgentProvider> providers;

  const _AgentSettingsDialog({
    required this.cubit,
    required this.initialConfig,
    required this.providers,
  });

  @override
  State<_AgentSettingsDialog> createState() => _AgentSettingsDialogState();
}

/// 只读的模型配置弹窗。
///
/// 配置只在服务端 config.yaml 的 agent 段（运维配一次、所有账号共用），
/// App 里不再填密钥/改模型——这里只把「当前用的是哪个模型」摊开给人看。
class _AgentSettingsDialogState extends State<_AgentSettingsDialog> {
  AgentConfigView? get _config =>
      widget.cubit.state.config ?? widget.initialConfig;

  String _providerName(String id) {
    for (final item in widget.providers) {
      if (item.id == id) return item.name;
    }
    return id;
  }

  Future<void> _refreshPlan(AppLocalizations al) async {
    _snack(al.aiAnalyzing);
    await widget.cubit.refreshPlan();
    if (!mounted) return;
    setState(() {});
    _snack(widget.cubit.state.error ?? al.aiSaved);
  }

  void _snack(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  Widget _row(BuildContext context, String label, String value) {
    final theme = Theme.of(context);
    return Padding(
      padding: const EdgeInsets.only(top: 10),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 104,
            child: Text(
              label,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),
          ),
          Expanded(
            child: SelectableText(
              value.trim().isEmpty ? '—' : value,
              style: theme.textTheme.bodyMedium,
            ),
          ),
        ],
      ),
    );
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final config = _config;
    final plan = config?.modelPlan ?? const <AgentTaskModel>[];

    return Dialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 24),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 520, maxHeight: 640),
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(al.aiSettingsTitle, style: theme.textTheme.titleLarge),
              const SizedBox(height: 6),
              Text(
                al.aiConfigServerManaged,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
              if (config == null)
                Padding(
                  padding: const EdgeInsets.only(top: 16),
                  child: Text(al.aiNotConfiguredHint),
                )
              else ...[
                if (!config.enabled)
                  Padding(
                    padding: const EdgeInsets.only(top: 10),
                    child: Text(
                      al.aiNotConfiguredHint,
                      style: theme.textTheme.bodySmall?.copyWith(
                        color: theme.colorScheme.error,
                      ),
                    ),
                  ),
                _row(context, al.aiProvider, _providerName(config.provider)),
                _row(context, al.aiBaseUrl, config.baseUrl),
                _row(context, al.aiModel, config.model),
                _row(context, al.aiApiKey, config.apiKeySet ? '✓' : '—'),
                _row(
                  context,
                  al.aiAsrModel,
                  config.asrModel.isEmpty ? al.aiAsrOff : config.asrModel,
                ),
                _row(context, al.aiMaxRounds, '${config.maxRounds}'),
                _row(context, al.aiTimeout, '${config.timeoutSeconds}'),
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(al.aiVision),
                  value: config.vision,
                  onChanged: null,
                ),
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(al.aiAutoModel),
                  subtitle: Text(al.aiAutoModelHint),
                  value: config.autoModel,
                  onChanged: null,
                ),
                if (config.autoModel) ...[
                  if (plan.isNotEmpty) ...[
                    Text(al.aiPlanTitle, style: theme.textTheme.titleSmall),
                    const SizedBox(height: 6),
                    ...plan.map(
                      (item) => Padding(
                        padding: const EdgeInsets.only(bottom: 4),
                        child: Text(
                          '${item.title}  →  ${item.model}',
                          style: theme.textTheme.bodySmall,
                        ),
                      ),
                    ),
                    if (config.modelPlanReason.isNotEmpty)
                      Text(
                        config.modelPlanReason,
                        style: theme.textTheme.bodySmall,
                      ),
                    const SizedBox(height: 6),
                  ],
                  Align(
                    alignment: Alignment.centerRight,
                    child: OutlinedButton.icon(
                      onPressed: () => _refreshPlan(al),
                      icon: const Icon(Icons.auto_awesome, size: 18),
                      label: Text(al.aiAnalyzeModels),
                    ),
                  ),
                ],
              ],
              const SizedBox(height: 20),
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  TextButton(
                    onPressed: () => Navigator.pop(context),
                    child: Text(al.close),
                  ),
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }
}
