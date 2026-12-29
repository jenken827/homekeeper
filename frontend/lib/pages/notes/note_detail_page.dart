import 'dart:async';
import 'dart:typed_data';

import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:image_picker/image_picker.dart';
import 'package:record/record.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/note_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/models/note_content.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';
import 'package:homekeeper/widgets/note_entry_bubble.dart';

class NoteDetailPage extends StatelessWidget {
  const NoteDetailPage({super.key, required this.notebookId});
  final int notebookId;

  @override
  Widget build(BuildContext context) {
    final repo = context.read<ServerRepository>();
    return BlocProvider(
      create: (_) => NoteEntryCubit(repo, notebookId: notebookId)..load(),
      child: _NoteDetailView(notebookId: notebookId),
    );
  }
}

class _NoteDetailView extends StatefulWidget {
  const _NoteDetailView({required this.notebookId});
  final int notebookId;

  @override
  State<_NoteDetailView> createState() => _NoteDetailViewState();
}

class _NoteDetailViewState extends State<_NoteDetailView> {
  final _input = TextEditingController();
  NoteNotebookView? _notebook;
  String _kind = NoteTextPayload.kindName;

  bool get _autoTodo => _notebook?.defaultKind == NoteTodoPayload.kindName;
  String get _notebookName => _notebook?.name ?? '';

  AudioRecorder? _recorder;
  StreamSubscription<Uint8List>? _audioSub;
  final List<int> _audioChunks = [];
  Timer? _timer;
  bool _recording = false;
  int _recordSeconds = 0;

  @override
  void initState() {
    super.initState();
    _loadNotebook();
  }

  Future<void> _loadNotebook() async {
    final res =
        await context.read<ServerRepository>().noteNotebookList(pageSize: 200);
    if (!mounted || !res.success) return;
    for (final nb in res.data?.list ?? const <NoteNotebookView>[]) {
      if (nb.id.toInt() == widget.notebookId) {
        setState(() {
          _notebook = nb;
          if (nb.defaultKind == NoteTodoPayload.kindName) {
            _kind = NoteTodoPayload.kindName;
          }
        });
        break;
      }
    }
  }

  @override
  void dispose() {
    _timer?.cancel();
    _audioSub?.cancel();
    _recorder?.dispose();
    _input.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<NoteEntryCubit>();
    return BlocConsumer<NoteEntryCubit, NoteEntryState>(
      listenWhen: (p, c) => c.error != null && p.error != c.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(state.error!), backgroundColor: Colors.red),
        );
      },
      builder: (context, state) {
        final entries = state.entries;
        return Scaffold(
          appBar: AppBar(
            title: Text(_notebookName.isEmpty ? al.noteTitle : _notebookName),
          ),
          body: Column(
            children: [
              Expanded(
                child: state.isLoading && entries.isEmpty
                    ? const Center(child: CircularProgressIndicator())
                    : entries.isEmpty
                        ? Center(child: Text(al.noteEntriesEmpty))
                        : RefreshIndicator(
                            onRefresh: () => cubit.load(),
                            child: ListView.builder(
                              reverse: true,
                              padding: const EdgeInsets.symmetric(vertical: 8),
                              itemCount: entries.length,
                              itemBuilder: (context, index) {
                                final entry = entries[index];
                                return NoteEntryBubble(
                                  entry: entry,
                                  onEdit: entry.canWrite
                                      ? () => _editEntry(entry)
                                      : null,
                                  onDelete: entry.canWrite
                                      ? () => _deleteEntry(entry)
                                      : null,
                                  onToggleTodo: entry.canWrite
                                      ? (payload) => cubit.updatePayload(entry, payload)
                                      : null,
                                  onToggleYearly: entry.canWrite
                                      ? (payload) => cubit.updatePayload(entry, payload)
                                      : null,
                                  onSetTime: entry.canWrite
                                      ? () => _setDisplayTime(entry)
                                      : null,
                                );
                              },
                            ),
                          ),
              ),
              if (_autoTodo)
                Container(
                  width: double.infinity,
                  color: Theme.of(context)
                      .colorScheme
                      .primaryContainer
                      .withValues(alpha: 0.55),
                  padding: const EdgeInsets.fromLTRB(12, 6, 12, 6),
                  child: Row(
                    children: [
                      Icon(
                        Icons.checklist,
                        size: 16,
                        color: Theme.of(context).colorScheme.primary,
                      ),
                      const SizedBox(width: 6),
                      Expanded(
                        child: Text(
                          al.noteAutoTodoHint,
                          style: Theme.of(context).textTheme.labelSmall,
                        ),
                      ),
                    ],
                  ),
                ),
              SafeArea(
                top: false,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(8, 4, 8, 8),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [
                      if (!_autoTodo) ...[
                        if (_recording)
                          IconButton(
                            tooltip: al.noteKindAudio,
                            icon: const Icon(Icons.stop_circle, color: Colors.red),
                            onPressed: _stopRecord,
                          )
                        else
                          PopupMenuButton<String>(
                            tooltip: al.noteAttach,
                            icon: const Icon(Icons.add_circle_outline),
                            onSelected: (v) {
                              if (v == 'image') _pickImage();
                              if (v == 'file') _pickFile();
                              if (v == 'audio') _toggleRecord();
                            },
                            itemBuilder: (_) => [
                              PopupMenuItem(
                                value: 'image',
                                child: Text(al.noteKindImage),
                              ),
                              PopupMenuItem(
                                value: 'file',
                                child: Text(al.noteKindFile),
                              ),
                              PopupMenuItem(
                                value: 'audio',
                                child: Text(al.noteKindAudio),
                              ),
                            ],
                          ),
                      ],
                      if (_recording)
                        Padding(
                          padding: const EdgeInsets.only(right: 4),
                          child: Text(
                            '${_recordSeconds}s',
                            style: const TextStyle(color: Colors.red),
                          ),
                        ),
                      if (!_autoTodo)
                        PopupMenuButton<String>(
                          tooltip: al.noteKindText,
                          icon: Icon(_kindIcon),
                          initialValue: _kind,
                          onSelected: (v) => setState(() => _kind = v),
                          itemBuilder: (_) => [
                            PopupMenuItem(
                              value: NoteTextPayload.kindName,
                              child: Text(al.noteKindText),
                            ),
                            PopupMenuItem(
                              value: NoteTodoPayload.kindName,
                              child: Text(al.noteKindTodo),
                            ),
                            PopupMenuItem(
                              value: NoteTablePayload.kindName,
                              child: Text(al.noteKindTable),
                            ),
                          ],
                        ),
                      Expanded(
                        child: TextField(
                          controller: _input,
                          minLines: 1,
                          maxLines: 6,
                          decoration: InputDecoration(
                            hintText: _hintText(al),
                            border: const OutlineInputBorder(),
                          ),
                        ),
                      ),
                      const SizedBox(width: 4),
                      IconButton(
                        tooltip: al.noteSend,
                        icon: const Icon(Icons.send),
                        onPressed: _send,
                      ),
                    ],
                  ),
                ),
              ),
            ],
          ),
        );
      },
    );
  }

  IconData get _kindIcon => switch (_kind) {
        NoteTodoPayload.kindName => Icons.checklist,
        NoteTablePayload.kindName => Icons.table_chart_outlined,
        _ => Icons.text_fields,
      };

  String _hintText(AppLocalizations al) => switch (_kind) {
        NoteTodoPayload.kindName => al.noteComposerTodoHint,
        NoteTablePayload.kindName => al.noteComposerTableHint,
        _ => al.noteComposerHint,
      };

  Future<void> _send() async {
    final text = _input.text.trim();
    if (text.isEmpty) return;
    final cubit = context.read<NoteEntryCubit>();
    bool ok;
    if (_autoTodo || _kind == NoteTodoPayload.kindName) {
      final payload = NoteTodoPayload(items: parseTodoLines(text));
      ok = await cubit.create(kind: payload.kind, payload: payload.encode());
    } else if (_kind == NoteTablePayload.kindName) {
      final payload = parseTableText(text);
      ok = await cubit.create(kind: payload.kind, payload: payload.encode());
    } else {
      final payload = NoteTextPayload(text);
      ok = await cubit.create(kind: payload.kind, payload: payload.encode());
    }
    if (ok && mounted) _input.clear();
  }

  Future<void> _pickImage() async {
    final al = AppLocalizations.of(context)!;
    final source = await showModalBottomSheet<ImageSource>(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.photo_camera_outlined),
              title: Text(al.aiCamera),
              onTap: () => Navigator.pop(ctx, ImageSource.camera),
            ),
            ListTile(
              leading: const Icon(Icons.photo_library_outlined),
              title: Text(al.aiGallery),
              onTap: () => Navigator.pop(ctx, ImageSource.gallery),
            ),
          ],
        ),
      ),
    );
    if (source == null) return;
    final picked = await ImagePicker().pickImage(source: source);
    if (picked == null) return;
    final bytes = await picked.readAsBytes();
    final name = picked.name.toLowerCase();
    final mime = name.endsWith('.png')
        ? 'image/png'
        : name.endsWith('.webp')
            ? 'image/webp'
            : name.endsWith('.gif')
                ? 'image/gif'
                : 'image/jpeg';
    if (!mounted) return;
    final ok = await context.read<NoteEntryCubit>().createImage(
          bytes: bytes,
          mimeType: mime,
        );
    if (!ok && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(al.noteImagePickFailed)),
      );
    }
  }

  Future<void> _pickFile() async {
    final al = AppLocalizations.of(context)!;
    final picked = await openFile();
    if (picked == null) return;
    final bytes = await picked.readAsBytes();
    if (!mounted) return;
    if (bytes.length > 25 * 1024 * 1024) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(al.noteFileTooLarge)),
      );
      return;
    }
    final name = picked.name;
    final mime = picked.mimeType ??
        _mimeFromName(name) ??
        'application/octet-stream';
    final ok = await context.read<NoteEntryCubit>().createFile(
          bytes: bytes,
          name: name,
          mimeType: mime,
        );
    if (!ok && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(al.noteFilePickFailed)),
      );
    }
  }

  String? _mimeFromName(String name) {
    final lower = name.toLowerCase();
    if (lower.endsWith('.txt')) return 'text/plain';
    if (lower.endsWith('.pdf')) return 'application/pdf';
    if (lower.endsWith('.json')) return 'application/json';
    if (lower.endsWith('.zip')) return 'application/zip';
    if (lower.endsWith('.mp3')) return 'audio/mpeg';
    if (lower.endsWith('.wav')) return 'audio/wav';
    if (lower.endsWith('.m4a')) return 'audio/mp4';
    if (lower.endsWith('.mp4')) return 'video/mp4';
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.jpg') || lower.endsWith('.jpeg')) return 'image/jpeg';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    return null;
  }

  Future<void> _toggleRecord() async {
    if (_recording) {
      await _stopRecord();
      return;
    }
    final al = AppLocalizations.of(context)!;
    final recorder = AudioRecorder();
    final allowed = await recorder.hasPermission();
    if (!allowed) {
      await recorder.dispose();
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(al.aiMicPermission)),
        );
      }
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
        if (_recordSeconds >= 120) _stopRecord();
      });
      setState(() {
        _recording = true;
        _recordSeconds = 0;
      });
    } catch (e) {
      await recorder.dispose();
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text('$e')),
        );
      }
    }
  }

  Future<void> _stopRecord() async {
    if (!_recording || !mounted) return;
    final al = AppLocalizations.of(context)!;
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
    final seconds = _recordSeconds;
    if (pcm.length < 4000) {
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(al.aiRecordingTooShort)),
        );
      }
      return;
    }
    if (!mounted) return;
    final ok = await context.read<NoteEntryCubit>().createAudio(
          bytes: _pcmToWav(pcm),
          durationMs: seconds * 1000,
        );
    if (!ok && mounted) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(al.noteFilePickFailed)),
      );
    }
  }

  /// PCM16 单声道 16kHz → WAV（服务端只存字节，播放器按 audio/wav 识别）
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
    header.setUint16(20, 1, Endian.little);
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

  Future<void> _deleteEntry(NoteEntryView entry) async {
    final al = AppLocalizations.of(context)!;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.noteDeleteConfirm),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(al.delete),
          ),
        ],
      ),
    );
    if (ok == true && mounted) {
      await context.read<NoteEntryCubit>().delete(entry);
    }
  }

  Future<void> _editEntry(NoteEntryView entry) async {
    final al = AppLocalizations.of(context)!;
    final payload = decodeNotePayload(entry.kind, entry.payload);
    final ctrl = TextEditingController();
    var title = al.noteEditText;
    if (payload is NoteTextPayload) {
      ctrl.text = payload.text;
      title = al.noteEditText;
    } else if (payload is NoteTodoPayload) {
      ctrl.text = todoToText(payload);
      title = al.noteEditTodo;
    } else if (payload is NoteTablePayload) {
      ctrl.text = tableToText(payload);
      title = al.noteEditTable;
    } else if (payload is NoteImagePayload) {
      ctrl.text = payload.caption ?? '';
      title = al.noteEditCaption;
    } else {
      return;
    }
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: TextField(
          controller: ctrl,
          maxLines: 10,
          decoration: InputDecoration(
            hintText: payload is NoteTablePayload
                ? al.noteComposerTableHint
                : payload is NoteTodoPayload
                    ? al.noteComposerTodoHint
                    : null,
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(al.save),
          ),
        ],
      ),
    );
    final text = ctrl.text.trim();
    ctrl.dispose();
    if (ok != true || !mounted) return;
    final cubit = context.read<NoteEntryCubit>();
    NotePayload next;
    if (payload is NoteTextPayload) {
      next = NoteTextPayload(text);
    } else if (payload is NoteTodoPayload) {
      final old = {for (final item in payload.items) item.title: item};
      final items = [
        for (final item in parseTodoLines(text))
          if (old[item.title] != null)
            NoteTodoItem(
              id: old[item.title]!.id,
              title: item.title,
              done: old[item.title]!.done,
              dueAt: old[item.title]!.dueAt,
              doneAt: old[item.title]!.doneAt,
              yearly: old[item.title]!.yearly,
            )
          else
            item,
      ];
      next = NoteTodoPayload(title: payload.title, items: items);
    } else if (payload is NoteTablePayload) {
      next = parseTableText(text, title: payload.title);
    } else if (payload is NoteImagePayload) {
      next = NoteImagePayload(
        attachmentId: payload.attachmentId,
        caption: text.isEmpty ? null : text,
      );
    } else {
      return;
    }
    await cubit.updatePayload(entry, next);
  }

  Future<void> _setDisplayTime(NoteEntryView entry) async {
    final current = entry.hasDisplayAt()
        ? entry.displayAt.toDateTime().toLocal()
        : (entry.hasCreatedAt()
            ? entry.createdAt.toDateTime().toLocal()
            : DateTime.now());
    final date = await showDatePicker(
      context: context,
      initialDate: current,
      firstDate: DateTime(2000),
      lastDate: DateTime(2100),
    );
    if (date == null || !mounted) return;
    final time = await showTimePicker(
      context: context,
      initialTime: TimeOfDay.fromDateTime(current),
    );
    if (!mounted) return;
    final when = DateTime(
      date.year,
      date.month,
      date.day,
      time?.hour ?? current.hour,
      time?.minute ?? current.minute,
    );
    await context.read<NoteEntryCubit>().setDisplayAt(entry, when);
  }
}
