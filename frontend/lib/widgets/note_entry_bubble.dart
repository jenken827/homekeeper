import 'dart:typed_data';

import 'package:audioplayers/audioplayers.dart';
import 'package:file_selector/file_selector.dart';
import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/models/note_content.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';

/// 一条随手记记录的气泡（文本 / 待办 / 表格 / 图片 / 文件 / 语音）
class NoteEntryBubble extends StatelessWidget {
  const NoteEntryBubble({
    super.key,
    required this.entry,
    this.onEdit,
    this.onDelete,
    this.onToggleTodo,
    this.onToggleYearly,
    this.onSetTime,
    this.onRestore,
    this.onPurge,
    this.readOnly = false,
  });

  final NoteEntryView entry;
  final VoidCallback? onEdit;
  final VoidCallback? onDelete;
  final ValueChanged<NotePayload>? onToggleTodo;
  final ValueChanged<NotePayload>? onToggleYearly;
  final VoidCallback? onSetTime;
  final VoidCallback? onRestore;
  final VoidCallback? onPurge;
  final bool readOnly;

  @override
  Widget build(BuildContext context) {
    final payload = decodeNotePayload(entry.kind, entry.payload);
    final when = entry.hasDisplayAt()
        ? entry.displayAt.toDateTime().toLocal()
        : (entry.hasCreatedAt()
            ? entry.createdAt.toDateTime().toLocal()
            : DateTime.now());
    final theme = Theme.of(context);
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 6),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Expanded(
            child: Card(
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.fromLTRB(12, 10, 8, 10),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Row(
                      children: [
                        Text(
                          DateFormat('yyyy-MM-dd HH:mm').format(when),
                          style: theme.textTheme.labelSmall?.copyWith(
                            color: theme.colorScheme.outline,
                          ),
                        ),
                        if (entry.hasOwnerName() &&
                            entry.ownerName.isNotEmpty) ...[
                          const SizedBox(width: 8),
                          Text(
                            entry.ownerName,
                            style: theme.textTheme.labelSmall,
                          ),
                        ],
                        const Spacer(),
                        if (!readOnly)
                          _BubbleMenu(
                            onEdit: onEdit,
                            onDelete: onDelete,
                            onSetTime: onSetTime,
                          ),
                      ],
                    ),
                    const SizedBox(height: 6),
                    _NoteContent(
                      payload: payload,
                      entry: entry,
                      onToggleTodo: onToggleTodo,
                      onToggleYearly: onToggleYearly,
                    ),
                  ],
                ),
              ),
            ),
          ),
          if (onRestore != null || onPurge != null)
            PopupMenuButton<String>(
              onSelected: (v) {
                if (v == 'restore') onRestore?.call();
                if (v == 'purge') onPurge?.call();
              },
              itemBuilder: (_) => [
                if (onRestore != null)
                  const PopupMenuItem(value: 'restore', child: Text('恢复')),
                if (onPurge != null)
                  const PopupMenuItem(value: 'purge', child: Text('彻底删除')),
              ],
            ),
        ],
      ),
    );
  }
}

class _BubbleMenu extends StatelessWidget {
  const _BubbleMenu({this.onEdit, this.onDelete, this.onSetTime});
  final VoidCallback? onEdit;
  final VoidCallback? onDelete;
  final VoidCallback? onSetTime;

  @override
  Widget build(BuildContext context) {
    return PopupMenuButton<String>(
      padding: EdgeInsets.zero,
      iconSize: 18,
      onSelected: (v) {
        if (v == 'edit') onEdit?.call();
        if (v == 'delete') onDelete?.call();
        if (v == 'time') onSetTime?.call();
      },
      itemBuilder: (_) => [
        if (onEdit != null)
          const PopupMenuItem(value: 'edit', child: Text('编辑')),
        if (onSetTime != null)
          const PopupMenuItem(value: 'time', child: Text('改时间')),
        if (onDelete != null)
          const PopupMenuItem(value: 'delete', child: Text('删除')),
      ],
    );
  }
}

class _NoteContent extends StatelessWidget {
  const _NoteContent({
    required this.payload,
    required this.entry,
    this.onToggleTodo,
    this.onToggleYearly,
  });
  final NotePayload payload;
  final NoteEntryView entry;
  final ValueChanged<NotePayload>? onToggleTodo;
  final ValueChanged<NotePayload>? onToggleYearly;

  @override
  Widget build(BuildContext context) {
    switch (payload) {
      case NoteTextPayload(:final text):
        return Text(text.isEmpty ? ' ' : text);
      case NoteTodoPayload(:final title, :final items):
        final todo = payload as NoteTodoPayload;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (title != null && title.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text(title, style: const TextStyle(fontWeight: FontWeight.w600)),
              ),
            for (var i = 0; i < items.length; i++) _todoRow(context, todo, i, items[i]),
          ],
        );
      case NoteTablePayload(:final title, :final columns, :final rows):
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            if (title != null && title.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(bottom: 4),
                child: Text(title, style: const TextStyle(fontWeight: FontWeight.w600)),
              ),
            SingleChildScrollView(
              scrollDirection: Axis.horizontal,
              child: DataTable(
                columnSpacing: 16,
                horizontalMargin: 0,
                headingRowHeight: 32,
                dataRowMinHeight: 28,
                dataRowMaxHeight: 36,
                columns: [
                  for (final c in columns)
                    DataColumn(
                      label: Text(
                        c.title,
                        style: const TextStyle(fontWeight: FontWeight.w600),
                      ),
                    ),
                ],
                rows: [
                  for (final r in rows)
                    DataRow(
                      cells: [
                        for (final c in columns) DataCell(Text(r.cells[c.id] ?? '')),
                      ],
                    ),
                ],
              ),
            ),
          ],
        );
      case NoteImagePayload(:final attachmentId, :final caption):
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            _AttachmentImage(attachmentId: attachmentId),
            if (caption != null && caption.isNotEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 4),
                child: Text(caption),
              ),
          ],
        );
      case NoteAudioPayload(:final attachmentId, :final durationMs, :final caption):
        return _AudioBubble(
          attachmentId: attachmentId,
          durationMs: durationMs,
          caption: caption,
          mime: _attachmentMime(entry, attachmentId),
        );
      case NoteFilePayload(:final attachmentId, :final name, :final caption):
        return _FileBubble(
          attachmentId: attachmentId,
          name: name,
          caption: caption,
          mime: _attachmentMime(entry, attachmentId),
        );
      case NoteUnknownPayload(:final kind, :final raw):
        return Text('[$kind] $raw', maxLines: 4, overflow: TextOverflow.ellipsis);
    }
  }

  Widget _todoRow(
    BuildContext context,
    NoteTodoPayload todo,
    int index,
    NoteTodoItem item,
  ) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final prefix = noteTodoDatePrefix(item.title);
    final rest = prefix == null ? item.title : item.title.substring(prefix.length);
    final textStyle = item.done
        ? const TextStyle(
            decoration: TextDecoration.lineThrough,
            color: Colors.grey,
          )
        : null;
    final showYearly = onToggleYearly != null && prefix != null;
    return Row(
      children: [
        Checkbox(
          value: item.done,
          onChanged: onToggleTodo == null
              ? null
              : (_) => onToggleTodo!(todo.toggle(index)),
          visualDensity: VisualDensity.compact,
          materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
        ),
        Expanded(
          child: Text.rich(
            TextSpan(
              children: [
                if (prefix != null)
                  TextSpan(
                    text: prefix,
                    style: TextStyle(
                      color: item.done
                          ? theme.colorScheme.outline
                          : theme.colorScheme.primary,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                TextSpan(text: rest),
              ],
            ),
            style: textStyle,
          ),
        ),
        if (showYearly)
          IconButton(
            tooltip: item.yearly ? al.noteTodoYearlyOn : al.noteTodoYearlyOff,
            icon: Icon(
              Icons.repeat,
              size: 18,
              color: item.yearly
                  ? theme.colorScheme.primary
                  : theme.colorScheme.outline,
            ),
            visualDensity: VisualDensity.compact,
            padding: EdgeInsets.zero,
            constraints: const BoxConstraints(minWidth: 32, minHeight: 32),
            onPressed: () => onToggleYearly!(todo.toggleYearly(index)),
          ),
      ],
    );
  }
}

String _attachmentMime(NoteEntryView entry, int attachmentId) {
  for (final a in entry.attachments) {
    if (a.id.toInt() == attachmentId) return a.mime;
  }
  return 'application/octet-stream';
}

class _AudioBubble extends StatefulWidget {
  const _AudioBubble({
    required this.attachmentId,
    required this.mime,
    this.durationMs,
    this.caption,
  });
  final int attachmentId;
  final String mime;
  final int? durationMs;
  final String? caption;

  @override
  State<_AudioBubble> createState() => _AudioBubbleState();
}

class _AudioBubbleState extends State<_AudioBubble> {
  final AudioPlayer _player = AudioPlayer();
  List<int>? _bytes;
  bool _loading = false;

  @override
  void dispose() {
    _player.dispose();
    super.dispose();
  }

  Future<void> _toggle() async {
    if (_loading) return;
    if (_player.state == PlayerState.playing) {
      await _player.stop();
      return;
    }
    setState(() => _loading = true);
    try {
      if (_bytes == null) {
        final res = await context
            .read<ServerRepository>()
            .attachmentGet(widget.attachmentId);
        if (!mounted) return;
        if (!res.success || res.data == null) {
          final al = AppLocalizations.of(context)!;
          _snack(al.noteAudioLoadFailed);
          return;
        }
        _bytes = res.data!.data;
      }
      if (!mounted) return;
      await _player.play(
        BytesSource(Uint8List.fromList(_bytes!), mimeType: widget.mime),
      );
    } catch (_) {
      if (mounted) {
        final al = AppLocalizations.of(context)!;
        _snack(al.noteAudioPlayFailed);
      }
    } finally {
      if (mounted) setState(() => _loading = false);
    }
  }

  void _snack(String text) {
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  @override
  Widget build(BuildContext context) {
    final duration = widget.durationMs == null
        ? ''
        : '  ${(widget.durationMs! / 1000).toStringAsFixed(1)}s';
    return Row(
      children: [
        StreamBuilder<PlayerState>(
          stream: _player.onPlayerStateChanged,
          builder: (context, snapshot) {
            final playing = snapshot.data == PlayerState.playing;
            return IconButton(
              icon: _loading
                  ? const SizedBox(
                      width: 18,
                      height: 18,
                      child: CircularProgressIndicator(strokeWidth: 2),
                    )
                  : Icon(playing ? Icons.stop_circle : Icons.play_circle),
              onPressed: _toggle,
              visualDensity: VisualDensity.compact,
            );
          },
        ),
        Expanded(
          child: Text(
            (widget.caption?.isNotEmpty == true ? widget.caption! : '语音') +
                duration,
          ),
        ),
      ],
    );
  }
}

class _FileBubble extends StatefulWidget {
  const _FileBubble({
    required this.attachmentId,
    required this.name,
    required this.mime,
    this.caption,
  });
  final int attachmentId;
  final String name;
  final String mime;
  final String? caption;

  @override
  State<_FileBubble> createState() => _FileBubbleState();
}

class _FileBubbleState extends State<_FileBubble> {
  bool _saving = false;

  Future<void> _save() async {
    if (_saving) return;
    setState(() => _saving = true);
    try {
      final res = await context
          .read<ServerRepository>()
          .attachmentGet(widget.attachmentId);
      if (!mounted) return;
      if (!res.success || res.data == null) {
        final al = AppLocalizations.of(context)!;
        _snack(al.noteFileLoadFailed);
        return;
      }
      final location = await getSaveLocation(suggestedName: widget.name);
      if (location == null || !mounted) return;
      final file = XFile.fromData(
        Uint8List.fromList(res.data!.data),
        name: widget.name,
        mimeType: widget.mime,
      );
      await file.saveTo(location.path);
      if (mounted) {
        final al = AppLocalizations.of(context)!;
        _snack(al.noteSaved);
      }
    } catch (_) {
      if (mounted) {
        final al = AppLocalizations.of(context)!;
        _snack(al.noteSaveFileFailed);
      }
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  void _snack(String text) {
    ScaffoldMessenger.of(context).showSnackBar(SnackBar(content: Text(text)));
  }

  @override
  Widget build(BuildContext context) {
    return Row(
      children: [
        IconButton(
          icon: _saving
              ? const SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              : const Icon(Icons.download_outlined),
          onPressed: _save,
          visualDensity: VisualDensity.compact,
        ),
        Expanded(
          child: Text(
            widget.caption?.isNotEmpty == true
                ? '${widget.name} · ${widget.caption}'
                : widget.name,
          ),
        ),
      ],
    );
  }
}

class _AttachmentImage extends StatefulWidget {
  const _AttachmentImage({required this.attachmentId});
  final int attachmentId;

  @override
  State<_AttachmentImage> createState() => _AttachmentImageState();
}

class _AttachmentImageState extends State<_AttachmentImage> {
  Future<ApiResult<dynamic>>? _future;

  @override
  void initState() {
    super.initState();
    _load();
  }

  void _load() {
    final repo = context.read<ServerRepository>();
    _future = repo.attachmentGet(widget.attachmentId, thumb: true);
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<dynamic>(
      future: _future,
      builder: (context, snapshot) {
        if (!snapshot.hasData) {
          return const SizedBox(
            width: 180,
            height: 120,
            child: Center(child: CircularProgressIndicator(strokeWidth: 2)),
          );
        }
        final res = snapshot.data;
        if (res == null || !res.success) {
          return TextButton(
            onPressed: () => setState(_load),
            child: const Text('图片加载失败，点击重试'),
          );
        }
        final bytes = res.data?.data as List<int>?;
        if (bytes == null || bytes.isEmpty) {
          return const Text('[图片]');
        }
        return ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: Image.memory(
            Uint8List.fromList(bytes),
            width: 200,
            fit: BoxFit.cover,
          ),
        );
      },
    );
  }
}
