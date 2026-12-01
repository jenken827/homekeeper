import 'dart:async';
import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:image_picker/image_picker.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/agent_chat_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/agent_api.pb.dart';
import 'package:money_tracker/services/webdav_archive.dart';
import 'package:record/record.dart';

class AgentChatPage extends StatelessWidget {
  const AgentChatPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => AgentChatCubit(context.read<ServerRepository>())..load(),
      child: const _AgentChatView(),
    );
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
  void dispose() {
    _timer?.cancel();
    _audioSub?.cancel();
    _recorder?.dispose();
    _input.dispose();
    _scroll.dispose();
    super.dispose();
  }

  void _scrollToBottom() {
    if (!_scroll.hasClients) return;
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (!_scroll.hasClients) return;
      _scroll.animateTo(
        _scroll.position.maxScrollExtent,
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
    await context.read<AgentChatCubit>().send(
      text,
      images: images
          .map((item) => AgentImage(data: item.bytes, mimeType: item.mimeType))
          .toList(),
    );
    _scrollToBottom();
  }

  Future<void> _pickImage(ImageSource source) async {
    try {
      final List<XFile> files;
      if (source == ImageSource.gallery) {
        files = await _picker.pickMultiImage(
          maxWidth: 1600,
          imageQuality: 82,
          limit: 4,
        );
      } else {
        final one = await _picker.pickImage(
          source: source,
          maxWidth: 1600,
          imageQuality: 82,
        );
        files = one == null ? const [] : [one];
      }
      if (files.isEmpty) return;
      final picked = <_PickedImage>[];
      var total = _images.fold<int>(0, (sum, item) => sum + item.bytes.length);
      for (final file in files) {
        final bytes = await file.readAsBytes();
        if (bytes.length > 6 * 1024 * 1024) {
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
          encoder: AudioEncoder.wav,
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
      context.read<AgentChatCubit>().clearMessages();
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
            (curr.error != null && prev.error != curr.error) ||
            (curr.archiveError != null &&
                prev.archiveError != curr.archiveError),
        listener: (context, state) {
          if (state.archiveError != null) {
            _snack(al.aiWebDavSyncFailed);
          } else if (state.error != null) {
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
      return _EmptyState(
        al: al,
        onPick: (text) {
          _input.text = text;
          _input.selection = TextSelection.collapsed(offset: text.length);
        },
      );
    }
    return ListView.builder(
      controller: _scroll,
      padding: const EdgeInsets.fromLTRB(12, 12, 12, 8),
      itemCount: state.messages.length + (state.sending ? 1 : 0),
      itemBuilder: (context, index) {
        if (index >= state.messages.length) {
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
        return _MessageBubble(message: state.messages[index], al: al);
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
                    removeLabel: al.aiRemoveImage,
                    onRemove: () => setState(() => _images.removeAt(index)),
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
                  onPressed: state.sending ? null : _toggleRecord,
                ),
                IconButton.filled(
                  tooltip: al.aiSend,
                  icon: const Icon(Icons.arrow_upward),
                  onPressed: state.sending ? null : _send,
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
                label: Text(al.aiConfigure),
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
  final String removeLabel;
  final VoidCallback onRemove;

  const _ImagePreview({
    required this.bytes,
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
            if (message.image != null) ...[
              ClipRRect(
                borderRadius: BorderRadius.circular(8),
                child: ConstrainedBox(
                  constraints: const BoxConstraints(maxHeight: 220),
                  child: Image.memory(message.image!, fit: BoxFit.contain),
                ),
              ),
              if (message.text.isNotEmpty) const SizedBox(height: 8),
            ] else if (message.hasImage) ...[
              Icon(
                Icons.image_outlined,
                size: 32,
                color: foreground.withValues(alpha: 0.7),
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

class _AgentSettingsDialogState extends State<_AgentSettingsDialog> {
  late String _provider;
  late TextEditingController _baseUrl;
  late TextEditingController _model;
  late TextEditingController _apiKey;
  late TextEditingController _rounds;
  late TextEditingController _timeout;
  late TextEditingController _webdavUrl;
  late TextEditingController _webdavUser;
  late TextEditingController _webdavPassword;
  late TextEditingController _webdavFolder;
  late TextEditingController _e2eePassphrase;
  bool _webdavEnabled = false;
  bool _e2eeEnabled = false;
  String? _asrModel;
  bool _vision = true;
  bool _autoModel = false;
  bool _clearKey = false;

  AgentConfigView? get _config =>
      widget.cubit.state.config ?? widget.initialConfig;

  @override
  void initState() {
    super.initState();
    final config = widget.initialConfig;
    _provider = config?.provider.isNotEmpty == true
        ? config!.provider
        : 'openai';
    _baseUrl = TextEditingController(text: config?.baseUrl ?? '');
    _model = TextEditingController(text: config?.model ?? '');
    _apiKey = TextEditingController();
    _rounds = TextEditingController(text: '${config?.maxRounds ?? 6}');
    _timeout = TextEditingController(text: '${config?.timeoutSeconds ?? 60}');
    _asrModel = config?.asrModel.isNotEmpty == true ? config!.asrModel : null;
    _vision = config?.vision ?? true;
    _autoModel = config?.autoModel ?? false;
    final webdav = widget.cubit.state.webdav;
    _webdavEnabled = webdav?.enabled ?? false;
    _webdavUrl = TextEditingController(text: webdav?.url ?? '');
    _webdavUser = TextEditingController(text: webdav?.username ?? '');
    _webdavPassword = TextEditingController(text: webdav?.password ?? '');
    _webdavFolder = TextEditingController(
      text: webdav?.folder ?? WebDavConfig.defaultFolder,
    );
    _e2eeEnabled = webdav?.e2eeEnabled ?? false;
    _e2eePassphrase = TextEditingController(text: webdav?.e2eePassphrase ?? '');
  }

  @override
  void dispose() {
    _baseUrl.dispose();
    _model.dispose();
    _apiKey.dispose();
    _rounds.dispose();
    _timeout.dispose();
    _webdavUrl.dispose();
    _webdavUser.dispose();
    _webdavPassword.dispose();
    _webdavFolder.dispose();
    _e2eePassphrase.dispose();
    super.dispose();
  }

  AgentProvider? get _preset {
    for (final item in widget.providers) {
      if (item.id == _provider) return item;
    }
    return widget.providers.isEmpty ? null : widget.providers.first;
  }

  void _selectProvider(String? id) {
    if (id == null) return;
    setState(() {
      _provider = id;
      _baseUrl.text = _preset?.baseUrl ?? '';
      _model.clear();
      _asrModel = null;
    });
  }

  Future<void> _save(AppLocalizations al) async {
    final webdavUrl = _webdavUrl.text.trim();
    final webdavUri = Uri.tryParse(webdavUrl);
    if (_webdavEnabled &&
        (webdavUrl.isEmpty ||
            webdavUri == null ||
            webdavUri.host.isEmpty ||
            (webdavUri.scheme != 'http' && webdavUri.scheme != 'https'))) {
      _snack(al.aiWebDavUrlRequired);
      return;
    }
    if (_e2eeEnabled && _e2eePassphrase.text.trim().length < 8) {
      _snack(al.aiE2eePassphraseRequired);
      return;
    }
    final navigator = Navigator.of(context);
    final messenger = ScaffoldMessenger.of(context);
    await widget.cubit.saveWebDavConfig(
      WebDavConfig(
        enabled: _webdavEnabled,
        url: webdavUrl,
        username: _webdavUser.text.trim(),
        password: _webdavPassword.text,
        folder: _webdavFolder.text.trim().isEmpty
            ? WebDavConfig.defaultFolder
            : _webdavFolder.text.trim(),
        e2eeEnabled: _e2eeEnabled,
        e2eePassphrase: _e2eePassphrase.text,
      ),
    );
    if (_model.text.trim().isEmpty) {
      _snack(al.aiModelHint);
      return;
    }
    await widget.cubit.saveConfig(
      provider: _provider,
      model: _model.text.trim(),
      baseUrl: _baseUrl.text.trim(),
      apiKey: _apiKey.text.trim(),
      asrModel: _asrModel,
      vision: _vision,
      removeApiKey: _clearKey,
      autoModel: _autoModel,
      maxRounds: int.tryParse(_rounds.text),
      timeoutSeconds: int.tryParse(_timeout.text),
    );
    _apiKey.clear();
    _clearKey = false;
    if (!mounted) return;
    final state = widget.cubit.state;
    if (state.error != null) {
      _snack(state.error!);
      return;
    }

    // 保存成功立即关闭设置弹窗；自动选模的分析在后台继续，不阻塞界面。
    navigator.pop();
    messenger.showSnackBar(SnackBar(content: Text(al.aiSaved)));
    if (state.config?.enabled == true &&
        state.config?.autoModel == true &&
        (state.config?.modelPlan.isEmpty ?? true)) {
      await widget.cubit.refreshPlan();
      if (!messenger.mounted) return;
      messenger.showSnackBar(
        SnackBar(content: Text(widget.cubit.state.error ?? al.aiSaved)),
      );
    }
  }

  Future<void> _refreshPlan(AppLocalizations al) async {
    _snack(al.aiAnalyzing);
    await widget.cubit.refreshPlan();
    if (!mounted) return;
    _snack(widget.cubit.state.error ?? al.aiSaved);
    setState(() {});
  }

  void _snack(String text) {
    if (!mounted) return;
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    if (widget.providers.isEmpty) {
      return AlertDialog(
        title: Text(al.aiSettingsTitle),
        content: Text(al.aiProvidersFailed),
        actions: [
          TextButton(
            onPressed: () async {
              await widget.cubit.load();
              if (context.mounted) Navigator.of(context).pop();
            },
            child: Text(al.aiRetry),
          ),
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(al.close),
          ),
        ],
      );
    }
    final config = _config;
    final preset = _preset;
    final models = preset?.models ?? const <String>[];
    final asrModels = preset?.asrModels ?? const <String>[];
    final plan = config?.modelPlan ?? const <AgentTaskModel>[];

    return Dialog(
      insetPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 24),
      child: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 560, maxHeight: 720),
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                al.aiSettingsTitle,
                style: Theme.of(context).textTheme.titleLarge,
              ),
              const SizedBox(height: 4),
              Text(
                config?.enabled == true
                    ? (config?.source == 'user' ? al.aiSaved : al.aiConfigure)
                    : al.aiNotConfiguredHint,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const SizedBox(height: 16),
              DropdownButtonFormField<String>(
                initialValue: _provider,
                decoration: InputDecoration(labelText: al.aiProvider),
                items: widget.providers
                    .map(
                      (item) => DropdownMenuItem(
                        value: item.id,
                        child: Text(item.name),
                      ),
                    )
                    .toList(),
                onChanged: _selectProvider,
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _baseUrl,
                decoration: InputDecoration(
                  labelText: al.aiBaseUrl,
                  hintText: al.aiBaseUrlHint,
                ),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: _model,
                decoration: InputDecoration(
                  labelText: al.aiModel,
                  hintText: al.aiModelHint,
                ),
              ),
              if (models.isNotEmpty) ...[
                const SizedBox(height: 8),
                Wrap(
                  spacing: 6,
                  runSpacing: 4,
                  children: models
                      .take(8)
                      .map(
                        (model) => ActionChip(
                          label: Text(model),
                          onPressed: () => setState(() => _model.text = model),
                        ),
                      )
                      .toList(),
                ),
              ],
              const SizedBox(height: 12),
              TextField(
                controller: _apiKey,
                obscureText: true,
                decoration: InputDecoration(
                  labelText: al.aiApiKey,
                  hintText: al.aiApiKeyHint,
                ),
              ),
              if (config?.apiKeySet == true)
                SwitchListTile(
                  contentPadding: EdgeInsets.zero,
                  title: Text(al.aiClearKey),
                  value: _clearKey,
                  onChanged: (value) => setState(() => _clearKey = value),
                ),
              const SizedBox(height: 4),
              DropdownButtonFormField<String>(
                initialValue: _asrModel ?? '',
                decoration: InputDecoration(labelText: al.aiAsrModel),
                items: [
                  DropdownMenuItem<String>(value: '', child: Text(al.aiAsrOff)),
                  ...asrModels.map(
                    (model) => DropdownMenuItem<String>(
                      value: model,
                      child: Text(model),
                    ),
                  ),
                  if (_asrModel != null && !asrModels.contains(_asrModel))
                    DropdownMenuItem<String>(
                      value: _asrModel!,
                      child: Text(_asrModel!),
                    ),
                ],
                onChanged: (value) => setState(
                  () => _asrModel = (value == null || value.isEmpty)
                      ? null
                      : value,
                ),
              ),
              const SizedBox(height: 4),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(al.aiVision),
                value: _vision,
                onChanged: (value) => setState(() => _vision = value),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(al.aiAutoModel),
                subtitle: Text(al.aiAutoModelHint),
                value: _autoModel,
                onChanged: (value) => setState(() => _autoModel = value),
              ),
              if (_autoModel) ...[
                if (plan.isNotEmpty) ...[
                  Text(
                    al.aiPlanTitle,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  const SizedBox(height: 6),
                  ...plan.map(
                    (item) => Padding(
                      padding: const EdgeInsets.only(bottom: 4),
                      child: Text(
                        '${item.title}  →  ${item.model}',
                        style: Theme.of(context).textTheme.bodySmall,
                      ),
                    ),
                  ),
                  if (config?.modelPlanReason.isNotEmpty == true)
                    Text(
                      config!.modelPlanReason,
                      style: Theme.of(context).textTheme.bodySmall,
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
              const SizedBox(height: 10),
              const Divider(),
              Text(
                al.aiWebDavTitle,
                style: Theme.of(context).textTheme.titleSmall,
              ),
              const SizedBox(height: 2),
              Text(
                al.aiWebDavHint,
                style: Theme.of(context).textTheme.bodySmall,
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(al.aiWebDavEnabled),
                value: _webdavEnabled,
                onChanged: (value) => setState(() => _webdavEnabled = value),
              ),
              TextField(
                controller: _webdavUrl,
                decoration: InputDecoration(
                  labelText: al.aiWebDavUrl,
                  hintText: 'https://example.com/dav',
                ),
              ),
              const SizedBox(height: 8),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: _webdavUser,
                      decoration: InputDecoration(labelText: al.aiWebDavUser),
                    ),
                  ),
                  const SizedBox(width: 8),
                  Expanded(
                    child: TextField(
                      controller: _webdavPassword,
                      obscureText: true,
                      decoration: InputDecoration(
                        labelText: al.aiWebDavPassword,
                      ),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              TextField(
                controller: _webdavFolder,
                decoration: InputDecoration(
                  labelText: al.aiWebDavFolder,
                  hintText: WebDavConfig.defaultFolder,
                ),
              ),
              SwitchListTile(
                contentPadding: EdgeInsets.zero,
                title: Text(al.aiE2eeEnabled),
                subtitle: Text(al.aiE2eeHint),
                value: _e2eeEnabled,
                onChanged: (value) => setState(() => _e2eeEnabled = value),
              ),
              if (_e2eeEnabled)
                TextField(
                  controller: _e2eePassphrase,
                  obscureText: true,
                  decoration: InputDecoration(
                    labelText: al.aiE2eePassphrase,
                    hintText: al.aiE2eePassphraseHint,
                  ),
                ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: _rounds,
                      keyboardType: TextInputType.number,
                      decoration: InputDecoration(labelText: al.aiMaxRounds),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: TextField(
                      controller: _timeout,
                      keyboardType: TextInputType.number,
                      decoration: InputDecoration(labelText: al.aiTimeout),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 20),
              Row(
                mainAxisAlignment: MainAxisAlignment.end,
                children: [
                  TextButton(
                    onPressed: () => Navigator.pop(context),
                    child: Text(al.aiCancel),
                  ),
                  const SizedBox(width: 8),
                  FilledButton(
                    onPressed: () => _save(al),
                    child: Text(al.aiSave),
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
