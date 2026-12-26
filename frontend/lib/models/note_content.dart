import 'dart:convert';

/// 随手记的 payload 模型（与服务端 note_entries.kind + payload 对应）
///
/// payload 是一段 JSON 文本；未知 kind 原样保留并只读展示，避免新版本写入的
/// 格式被旧客户端改写后丢内容。
sealed class NotePayload {
  const NotePayload();

  String get kind;
  String encode();
  String summarize();
}

final class NoteTextPayload extends NotePayload {
  const NoteTextPayload(this.text);
  static const kindName = 'text';
  final String text;

  @override
  String get kind => kindName;
  @override
  String encode() => jsonEncode({'text': text});
  @override
  String summarize() => text;
}

final class NoteTodoItem {
  const NoteTodoItem({
    required this.id,
    required this.title,
    this.done = false,
    this.dueAt,
    this.doneAt,
  });
  final String id;
  final String title;
  final bool done;
  final int? dueAt;
  final int? doneAt;

  Map<String, Object?> toJson() => {
        'id': id,
        'title': title,
        'done': done,
        if (dueAt != null) 'dueAt': dueAt,
        if (doneAt != null) 'doneAt': doneAt,
      };

  static NoteTodoItem? fromJson(Object? raw) {
    if (raw is! Map) return null;
    final id = raw['id'];
    final title = raw['title'];
    if (id is! String || title is! String) return null;
    return NoteTodoItem(
      id: id,
      title: title,
      done: raw['done'] == true,
      dueAt: raw['dueAt'] is int ? raw['dueAt'] as int : null,
      doneAt: raw['doneAt'] is int ? raw['doneAt'] as int : null,
    );
  }
}

final class NoteTodoPayload extends NotePayload {
  const NoteTodoPayload({required this.items, this.title});
  static const kindName = 'todo';
  final String? title;
  final List<NoteTodoItem> items;

  @override
  String get kind => kindName;
  int get openCount => items.where((i) => !i.done).length;

  NoteTodoPayload copyWith({String? title, List<NoteTodoItem>? items}) =>
      NoteTodoPayload(title: title ?? this.title, items: items ?? this.items);

  NoteTodoPayload toggle(int index, {int? nowMs}) {
    if (index < 0 || index >= items.length) return this;
    final next = [...items];
    final item = next[index];
    next[index] = item.done
        ? NoteTodoItem(id: item.id, title: item.title, dueAt: item.dueAt)
        : NoteTodoItem(
            id: item.id,
            title: item.title,
            done: true,
            dueAt: item.dueAt,
            doneAt: nowMs ?? DateTime.now().millisecondsSinceEpoch,
          );
    return copyWith(items: next);
  }

  @override
  String encode() => jsonEncode({
        if (title != null) 'title': title,
        'items': [for (final item in items) item.toJson()],
      });

  @override
  String summarize() {
    final head = (title ?? '').trim();
    final preview = items.map((e) => e.title).take(2).join('、');
    if (head.isNotEmpty && preview.isNotEmpty) return '$head：$preview';
    if (head.isNotEmpty) return head;
    return preview.isEmpty ? '待办' : preview;
  }
}

final class NoteTableColumn {
  const NoteTableColumn({required this.id, required this.title});
  final String id;
  final String title;
}

final class NoteTableRow {
  const NoteTableRow({required this.id, required this.cells});
  final String id;
  final Map<String, String> cells;
}

final class NoteTablePayload extends NotePayload {
  const NoteTablePayload({required this.columns, required this.rows, this.title});
  static const kindName = 'table';
  final String? title;
  final List<NoteTableColumn> columns;
  final List<NoteTableRow> rows;

  @override
  String get kind => kindName;

  @override
  String encode() => jsonEncode({
        if (title != null) 'title': title,
        'columns': [for (final c in columns) {'id': c.id, 'title': c.title}],
        'rows': [
          for (final r in rows)
            {'id': r.id, 'cells': r.cells},
        ],
      });

  @override
  String summarize() {
    final head = (title ?? '').trim();
    if (head.isNotEmpty) return head;
    return '表格（${rows.length} 行）';
  }
}

final class NoteImagePayload extends NotePayload {
  const NoteImagePayload({required this.attachmentId, this.caption});
  static const kindName = 'image';
  final int attachmentId;
  final String? caption;

  @override
  String get kind => kindName;
  @override
  String encode() => jsonEncode({
        'attachmentId': '$attachmentId',
        if (caption != null && caption!.isNotEmpty) 'caption': caption,
      });
  @override
  String summarize() => caption?.isNotEmpty == true ? caption! : '[图片]';
}

final class NoteAudioPayload extends NotePayload {
  const NoteAudioPayload({
    required this.attachmentId,
    this.durationMs,
    this.caption,
  });
  static const kindName = 'audio';
  final int attachmentId;
  final int? durationMs;
  final String? caption;

  @override
  String get kind => kindName;
  @override
  String encode() => jsonEncode({
        'attachmentId': '$attachmentId',
        if (durationMs != null) 'durationMs': durationMs,
        if (caption != null && caption!.isNotEmpty) 'caption': caption,
      });
  @override
  String summarize() => caption?.isNotEmpty == true ? caption! : '[语音]';
}

final class NoteFilePayload extends NotePayload {
  const NoteFilePayload({required this.attachmentId, required this.name, this.caption});
  static const kindName = 'file';
  final int attachmentId;
  final String name;
  final String? caption;

  @override
  String get kind => kindName;
  @override
  String encode() => jsonEncode({
        'attachmentId': '$attachmentId',
        'name': name,
        if (caption != null && caption!.isNotEmpty) 'caption': caption,
      });
  @override
  String summarize() => name;
}

final class NoteUnknownPayload extends NotePayload {
  const NoteUnknownPayload(this.kind, this.raw);
  @override
  final String kind;
  final String raw;
  @override
  String encode() => raw;
  @override
  String summarize() => '[$kind]';
}

int? _parseAttachmentId(Object? raw) {
  if (raw is int) return raw;
  if (raw is String) return int.tryParse(raw);
  return null;
}

NotePayload decodeNotePayload(String kind, String payload) {
  Map<String, dynamic> map = const {};
  try {
    final decoded = jsonDecode(payload);
    if (decoded is Map) map = Map<String, dynamic>.from(decoded);
  } catch (_) {
    // 未知/损坏的 payload 按未知格式原样保留
  }
  switch (kind) {
    case NoteTextPayload.kindName:
      return NoteTextPayload((map['text'] as String?) ?? '');
    case NoteTodoPayload.kindName:
      final rawItems = map['items'];
      final items = <NoteTodoItem>[];
      if (rawItems is List) {
        for (final raw in rawItems) {
          final item = NoteTodoItem.fromJson(raw);
          if (item != null) items.add(item);
        }
      }
      return NoteTodoPayload(title: map['title'] as String?, items: items);
    case NoteTablePayload.kindName:
      final columns = <NoteTableColumn>[];
      final rawCols = map['columns'];
      if (rawCols is List) {
        for (final raw in rawCols) {
          if (raw is Map) {
            columns.add(NoteTableColumn(
              id: '${raw['id']}',
              title: '${raw['title'] ?? ''}',
            ));
          }
        }
      }
      final rows = <NoteTableRow>[];
      final rawRows = map['rows'];
      if (rawRows is List) {
        for (final raw in rawRows) {
          if (raw is Map) {
            final cells = <String, String>{};
            final rawCells = raw['cells'];
            if (rawCells is Map) {
              rawCells.forEach((k, v) => cells['$k'] = '$v');
            }
            rows.add(NoteTableRow(id: '${raw['id']}', cells: cells));
          }
        }
      }
      return NoteTablePayload(
        title: map['title'] as String?,
        columns: columns,
        rows: rows,
      );
    case NoteImagePayload.kindName:
      final id = _parseAttachmentId(map['attachmentId']);
      if (id == null) return NoteUnknownPayload(kind, payload);
      return NoteImagePayload(
        attachmentId: id,
        caption: map['caption'] as String?,
      );
    case NoteAudioPayload.kindName:
      final id = _parseAttachmentId(map['attachmentId']);
      if (id == null) return NoteUnknownPayload(kind, payload);
      return NoteAudioPayload(
        attachmentId: id,
        durationMs: map['durationMs'] is int ? map['durationMs'] as int : null,
        caption: map['caption'] as String?,
      );
    case NoteFilePayload.kindName:
      final id = _parseAttachmentId(map['attachmentId']);
      if (id == null) return NoteUnknownPayload(kind, payload);
      return NoteFilePayload(
        attachmentId: id,
        name: (map['name'] as String?) ?? '文件',
        caption: map['caption'] as String?,
      );
    default:
      return NoteUnknownPayload(kind, payload);
  }
}

/// 把「每行一条」的文本解析成待办项
List<NoteTodoItem> parseTodoLines(String text) {
  final stamp = DateTime.now().microsecondsSinceEpoch;
  var i = 0;
  return [
    for (final line in text.split('\n'))
      if (line.trim().isNotEmpty)
        NoteTodoItem(
          id: 'i_${stamp.toRadixString(36)}_${i++}',
          title: line.trim(),
        ),
  ];
}

/// 把「第一行是表头、每行用 | 分隔」的文本解析成表格
NoteTablePayload parseTableText(String text, {String? title}) {
  final lines = text
      .split('\n')
      .map((line) => line.trim())
      .where((line) => line.isNotEmpty)
      .toList();
  if (lines.isEmpty) {
    return NoteTablePayload(title: title, columns: const [], rows: const []);
  }
  final stamp = DateTime.now().microsecondsSinceEpoch.toRadixString(36);
  final header = lines.first.split('|').map((e) => e.trim()).toList();
  final columns = <NoteTableColumn>[];
  for (var i = 0; i < header.length; i++) {
    columns.add(NoteTableColumn(id: 'c_$i', title: header[i]));
  }
  final rows = <NoteTableRow>[];
  for (var r = 1; r < lines.length; r++) {
    final cells = lines[r].split('|').map((e) => e.trim()).toList();
    final map = <String, String>{};
    for (var c = 0; c < columns.length; c++) {
      if (c < cells.length && cells[c].isNotEmpty) {
        map[columns[c].id] = cells[c];
      }
    }
    rows.add(NoteTableRow(id: 'r_${stamp}_$r', cells: map));
  }
  return NoteTablePayload(title: title, columns: columns, rows: rows);
}

/// 表格转回可编辑文本
String tableToText(NoteTablePayload table) {
  final buffer = StringBuffer();
  buffer.writeln(table.columns.map((c) => c.title).join('|'));
  for (final row in table.rows) {
    buffer.writeln(
      table.columns.map((c) => row.cells[c.id] ?? '').join('|'),
    );
  }
  return buffer.toString().trimRight();
}

/// 待办转回可编辑文本
String todoToText(NoteTodoPayload todo) {
  return todo.items.map((item) => item.title).join('\n');
}
