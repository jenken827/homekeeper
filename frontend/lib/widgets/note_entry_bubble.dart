import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:homekeeper/api/server_repository.dart';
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
    this.onSetTime,
    this.onRestore,
    this.onPurge,
    this.readOnly = false,
  });

  final NoteEntryView entry;
  final VoidCallback? onEdit;
  final VoidCallback? onDelete;
  final ValueChanged<NotePayload>? onToggleTodo;
  final VoidCallback? onSetTime;
  final VoidCallback? onRestore;
  final VoidCallback? onPurge;
  final bool readOnly;

  @override
  Widget build(BuildContext context) {
    final payload = decodeNotePayload(entry.kind, entry.payload);
    final when = entry.hasDisplayAt()
        ? entry.displayAt.toDateTime()
        : (entry.hasCreatedAt()
            ? entry.createdAt.toDateTime()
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
  });
  final NotePayload payload;
  final NoteEntryView entry;
  final ValueChanged<NotePayload>? onToggleTodo;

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
            for (var i = 0; i < items.length; i++)
              Row(
                children: [
                  Checkbox(
                    value: items[i].done,
                    onChanged: onToggleTodo == null
                        ? null
                        : (_) => onToggleTodo!(todo.toggle(i)),
                    visualDensity: VisualDensity.compact,
                    materialTapTargetSize: MaterialTapTargetSize.shrinkWrap,
                  ),
                  Expanded(
                    child: Text(
                      items[i].title,
                      style: items[i].done
                          ? const TextStyle(
                              decoration: TextDecoration.lineThrough,
                              color: Colors.grey,
                            )
                          : null,
                    ),
                  ),
                ],
              ),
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
      case NoteAudioPayload(:final durationMs, :final caption):
        return Row(
          children: [
            const Icon(Icons.audiotrack),
            const SizedBox(width: 6),
            Text(
              (caption?.isNotEmpty == true ? caption! : '语音') +
                  (durationMs != null
                      ? '  ${(durationMs / 1000).toStringAsFixed(1)}s'
                      : ''),
            ),
          ],
        );
      case NoteFilePayload(:final name, :final caption):
        return Row(
          children: [
            const Icon(Icons.attach_file),
            const SizedBox(width: 6),
            Expanded(
              child: Text(
                caption?.isNotEmpty == true ? '$name · $caption' : name,
              ),
            ),
          ],
        );
      case NoteUnknownPayload(:final kind, :final raw):
        return Text('[$kind] $raw', maxLines: 4, overflow: TextOverflow.ellipsis);
    }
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
