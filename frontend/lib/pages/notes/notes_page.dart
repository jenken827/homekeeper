import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/note_cubit.dart';
import 'package:homekeeper/blocs/note_reminder_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/services/location_tracker.dart';
import 'package:homekeeper/utils/note_reminder.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';
import 'package:homekeeper/widgets/module_settings_button.dart';

class NotesPage extends StatelessWidget {
  const NotesPage({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider(
          create: (_) =>
              NoteNotebookCubit(context.read<ServerRepository>())..load(),
        ),
        BlocProvider(
          create: (_) =>
              NoteReminderCubit(context.read<ServerRepository>())..load(),
        ),
      ],
      child: const _NotesView(),
    );
  }
}

class _NotesView extends StatelessWidget {
  const _NotesView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return BlocConsumer<NoteNotebookCubit, NoteNotebookState>(
      listenWhen: (p, c) => c.error != null && p.error != c.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(state.error!), backgroundColor: Colors.red),
        );
      },
      builder: (context, state) {
        return Scaffold(
          appBar: AppBar(
            title: Text(al.moduleEvents),
            actions: [
              IconButton(
                icon: const Icon(Icons.search),
                tooltip: al.noteSearchTitle,
                onPressed: () => context.push(NoteSearchRoute().location),
              ),
              IconButton(
                icon: const Icon(Icons.calendar_month),
                tooltip: al.noteCalendarTitle(DateTime.now().year, DateTime.now().month),
                onPressed: () => context.push(NoteCalendarRoute().location),
              ),
              IconButton(
                icon: const Icon(Icons.delete_outline),
                tooltip: al.noteTrashTitle,
                onPressed: () => context.push(NoteTrashRoute().location),
              ),
              const ModuleSettingsButton(),
            ],
          ),
          body: state.isLoading && state.notebooks.isEmpty
              ? const Center(child: CircularProgressIndicator())
              : RefreshIndicator(
                  onRefresh: () async {
                    await Future.wait([
                      context.read<NoteNotebookCubit>().load(),
                      context.read<NoteReminderCubit>().load(),
                    ]);
                  },
                  child: ListView(
                    padding: const EdgeInsets.fromLTRB(8, 8, 8, 96),
                    children: [
                      _EventsOverviewCard(notebooks: state.notebooks),
                      const _EventsScheduleCard(),
                      const _EventsLocationCard(),
                      if (state.notebooks.isEmpty)
                        Padding(
                          padding: const EdgeInsets.fromLTRB(16, 24, 16, 24),
                          child: Center(child: Text(al.noteNotebookEmpty)),
                        )
                      else
                        for (final nb in state.notebooks)
                          _NotebookTile(notebook: nb),
                    ],
                  ),
                ),
          floatingActionButton: FloatingActionButton.extended(
            onPressed: () => _promptNotebook(context),
            icon: const Icon(Icons.add),
            label: Text(al.noteNotebookAdd),
          ),
          bottomNavigationBar: const MainBottomNav(currentIndex: MainTab.events),
        );
      },
    );
  }
}

class _EventsOverviewCard extends StatelessWidget {
  final List<NoteNotebookView> notebooks;
  const _EventsOverviewCard({required this.notebooks});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final entries = notebooks.fold<int>(0, (sum, n) => sum + n.entryCount);
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: const CircleAvatar(child: Icon(Icons.event_note_outlined)),
        title: Text(al.noteTitle),
        subtitle: Text(al.eventHubSummary(notebooks.length, entries)),
      ),
    );
  }
}

class _EventsScheduleCard extends StatelessWidget {
  const _EventsScheduleCard();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final state = context.watch<NoteReminderCubit>().state;
    final now = DateTime.now();
    final today = state.reminders
        .where((r) => noteReminderIsToday(r, now))
        .length;
    final String subtitle;
    if (state.error != null && state.reminders.isEmpty) {
      subtitle = al.noteScheduleCardError;
    } else if (state.reminders.isEmpty) {
      subtitle = state.isLoading ? al.loading : al.noteScheduleCardEmpty;
    } else {
      subtitle = al.noteScheduleCardSummary(today, state.reminders.length);
    }
    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: const CircleAvatar(
          child: Icon(Icons.notifications_active_outlined),
        ),
        title: Text(al.noteScheduleTitle),
        subtitle: Text(subtitle),
        trailing: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (today > 0)
              Badge(
                label: Text('$today'),
                backgroundColor: Theme.of(context).colorScheme.primary,
              ),
            const SizedBox(width: 8),
            const Icon(Icons.chevron_right),
          ],
        ),
        onTap: () async {
          await context.push(NoteScheduleRoute().location);
          if (context.mounted) {
            await context.read<NoteReminderCubit>().load();
          }
        },
      ),
    );
  }
}

class _EventsLocationCard extends StatelessWidget {
  const _EventsLocationCard();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final tracker = GetIt.I<LocationTracker>();
    return ListenableBuilder(
      listenable: tracker,
      builder: (context, _) {
        final pending = tracker.pendingCount;
        return Card(
          margin: const EdgeInsets.only(bottom: 8),
          child: ListTile(
            leading: const CircleAvatar(
              child: Icon(Icons.location_on_outlined),
            ),
            title: Text(al.locationCardTitle),
            subtitle: Text(
              pending > 0
                  ? '${al.locationCardSubtitle} · ${al.locationPendingCount(pending)}'
                  : al.locationCardSubtitle,
            ),
            trailing: const Icon(Icons.chevron_right),
            onTap: () => context.push(LocationTrackRoute().location),
          ),
        );
      },
    );
  }
}

class _NotebookTile extends StatelessWidget {
  const _NotebookTile({required this.notebook});
  final NoteNotebookView notebook;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final shared = notebook.groupId > 0;
    return Card(
      child: ListTile(
        leading: CircleAvatar(
          child: Icon(
            notebook.builtin
                ? Icons.checklist
                : (shared ? Icons.group : Icons.menu_book_outlined),
          ),
        ),
        title: Text(notebook.name),
        subtitle: Text(
          [
            al.noteEntryCount(notebook.entryCount),
            if (notebook.builtin) al.noteBuiltinTodo,
            if (shared)
              notebook.hasOwnerName() ? notebook.ownerName : al.noteNotebookShared,
          ].join(' · '),
        ),
        onTap: () => context.push(
          NoteDetailRoute(notebookId: notebook.id.toInt()).location,
        ),
        trailing: notebook.canManage || notebook.canWrite
            ? PopupMenuButton<String>(
                onSelected: (value) async {
                  if (value == 'rename') {
                    await _promptNotebook(context, notebook: notebook);
                  } else if (value == 'share') {
                    await _showShareDialog(context, notebook);
                  } else if (value == 'delete') {
                    final ok = await showDialog<bool>(
                      context: context,
                      builder: (ctx) => AlertDialog(
                        title: Text(al.noteNotebookDelete),
                        content: Text(al.noteNotebookDeleteConfirm(notebook.name)),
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
                    if (ok == true && context.mounted) {
                      context.read<NoteNotebookCubit>().delete(notebook.id.toInt());
                    }
                  }
                },
                itemBuilder: (_) => [
                  if (notebook.canWrite)
                    PopupMenuItem(value: 'rename', child: Text(al.noteNotebookRename)),
                  if (notebook.canManage && !notebook.builtin)
                    PopupMenuItem(value: 'share', child: Text(al.noteShareTitle)),
                  if (notebook.canManage && !notebook.builtin)
                    PopupMenuItem(value: 'delete', child: Text(al.noteNotebookDelete)),
                ],
              )
            : null,
      ),
    );
  }
}

Future<void> _promptNotebook(BuildContext context, {NoteNotebookView? notebook}) async {
  final al = AppLocalizations.of(context)!;
  final ctrl = TextEditingController(text: notebook?.name ?? '');
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(notebook == null ? al.noteNotebookAdd : al.noteNotebookRename),
      content: TextField(
        controller: ctrl,
        autofocus: true,
        decoration: InputDecoration(labelText: al.noteNotebookName),
        onSubmitted: (_) => Navigator.pop(ctx, true),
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
  final name = ctrl.text.trim();
  ctrl.dispose();
  if (ok != true || !context.mounted) return;
  if (name.isEmpty) return;
  if (notebook == null) {
    await context.read<NoteNotebookCubit>().create(name: name);
  } else {
    await context.read<NoteNotebookCubit>().update(id: notebook.id.toInt(), name: name);
  }
}

Future<void> _showShareDialog(BuildContext context, NoteNotebookView notebook) async {
  final al = AppLocalizations.of(context)!;
  final repo = context.read<ServerRepository>();
  final cubit = context.read<NoteNotebookCubit>();
  final res = await repo.groupGet();
  if (!context.mounted) return;
  final groups = (res.data?.groups ?? const <GroupView>[])
      .where((g) => g.myPermission == GroupPermission.GROUP_PERMISSION_WRITE)
      .toList();
  var selectedGroup = notebook.groupId;
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: Text(al.noteShareTitle),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: Icon(
                selectedGroup == 0
                    ? Icons.radio_button_checked
                    : Icons.radio_button_unchecked,
              ),
              title: Text(al.noteSharePrivate),
              onTap: () => setState(() => selectedGroup = 0),
            ),
            for (final g in groups)
              ListTile(
                leading: Icon(
                  selectedGroup == g.id.toInt()
                      ? Icons.radio_button_checked
                      : Icons.radio_button_unchecked,
                ),
                title: Text(g.name),
                onTap: () => setState(() => selectedGroup = g.id.toInt()),
              ),
            if (groups.isEmpty)
              Padding(
                padding: const EdgeInsets.only(top: 8),
                child: Text(al.noteShareNoGroup),
              ),
          ],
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
    ),
  );
  if (ok != true || !context.mounted) return;
  if (selectedGroup == 0) {
    await cubit.update(
      id: notebook.id.toInt(),
      scope: DataScope.DATA_SCOPE_PRIVATE,
      groupId: 0,
    );
  } else {
    await cubit.update(
      id: notebook.id.toInt(),
      scope: DataScope.DATA_SCOPE_GROUP,
      groupId: selectedGroup,
    );
  }
}
