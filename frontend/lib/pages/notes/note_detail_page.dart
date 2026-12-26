import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:image_picker/image_picker.dart';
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
  String _notebookName = '';
  String _kind = NoteTextPayload.kindName;

  @override
  void initState() {
    super.initState();
    _loadNotebookName();
  }

  Future<void> _loadNotebookName() async {
    final res = await context.read<ServerRepository>().noteNotebookList();
    if (!mounted || !res.success) return;
    for (final nb in res.data?.list ?? const <NoteNotebookView>[]) {
      if (nb.id.toInt() == widget.notebookId) {
        setState(() => _notebookName = nb.name);
        break;
      }
    }
  }

  @override
  void dispose() {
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
                                  onSetTime: entry.canWrite
                                      ? () => _setDisplayTime(entry)
                                      : null,
                                );
                              },
                            ),
                          ),
              ),
              SafeArea(
                top: false,
                child: Padding(
                  padding: const EdgeInsets.fromLTRB(8, 4, 8, 8),
                  child: Row(
                    crossAxisAlignment: CrossAxisAlignment.end,
                    children: [
                      IconButton(
                        tooltip: al.noteKindImage,
                        icon: const Icon(Icons.image_outlined),
                        onPressed: _pickImage,
                      ),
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
    if (_kind == NoteTodoPayload.kindName) {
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
              title: const Text('拍照'),
              onTap: () => Navigator.pop(ctx, ImageSource.camera),
            ),
            ListTile(
              leading: const Icon(Icons.photo_library_outlined),
              title: const Text('相册'),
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
          if (old[item.title]?.done == true)
            NoteTodoItem(
              id: old[item.title]!.id,
              title: item.title,
              done: true,
              dueAt: old[item.title]!.dueAt,
              doneAt: old[item.title]!.doneAt,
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
        ? entry.displayAt.toDateTime()
        : (entry.hasCreatedAt() ? entry.createdAt.toDateTime() : DateTime.now());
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
