import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/note_reminder_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/utils/note_reminder.dart';

class NoteSchedulePage extends StatelessWidget {
  const NoteSchedulePage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => NoteReminderCubit(context.read<ServerRepository>())..load(),
      child: const _NoteScheduleView(),
    );
  }
}

class _NoteScheduleView extends StatelessWidget {
  const _NoteScheduleView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final state = context.watch<NoteReminderCubit>().state;
    final cubit = context.read<NoteReminderCubit>();
    final now = DateTime.now();
    final overdue = state.reminders
        .where((r) => noteReminderIsOverdue(r, now))
        .toList();
    final today = state.reminders
        .where((r) => noteReminderIsToday(r, now))
        .toList();
    final upcoming = state.reminders
        .where((r) =>
            !noteReminderIsOverdue(r, now) && !noteReminderIsToday(r, now))
        .toList();

    return Scaffold(
      appBar: AppBar(
        title: Text(al.noteScheduleTitle),
        actions: [
          IconButton(
            tooltip: al.refresh,
            icon: const Icon(Icons.refresh),
            onPressed: state.isLoading ? null : cubit.load,
          ),
        ],
      ),
      body: state.isLoading && state.reminders.isEmpty
          ? const Center(child: CircularProgressIndicator())
          : state.error != null && state.reminders.isEmpty
              ? _ScheduleError(message: state.error!, onRetry: cubit.load)
              : RefreshIndicator(
                  onRefresh: cubit.load,
                  child: ListView(
                    physics: const AlwaysScrollableScrollPhysics(),
                    padding: const EdgeInsets.fromLTRB(8, 8, 8, 24),
                    children: [
                      if (state.error != null)
                        Padding(
                          padding: const EdgeInsets.only(bottom: 8),
                          child: Text(
                            state.error!,
                            style: const TextStyle(color: Colors.red),
                          ),
                        ),
                      if (state.reminders.isEmpty)
                        _ScheduleEmpty(al: al)
                      else ...[
                        if (overdue.isNotEmpty)
                          _ReminderSection(
                            title: al.noteScheduleOverdue,
                            reminders: overdue,
                            onTap: (r) => _open(context, r),
                          ),
                        if (today.isNotEmpty)
                          _ReminderSection(
                            title: al.noteScheduleToday,
                            reminders: today,
                            onTap: (r) => _open(context, r),
                          ),
                        if (upcoming.isNotEmpty)
                          _ReminderSection(
                            title: al.noteScheduleUpcoming,
                            reminders: upcoming,
                            onTap: (r) => _open(context, r),
                          ),
                      ],
                    ],
                  ),
                ),
    );
  }

  Future<void> _open(BuildContext context, NoteReminder reminder) async {
    await context.push(
      NoteDetailRoute(notebookId: reminder.notebookId.toInt()).location,
    );
    if (context.mounted) {
      await context.read<NoteReminderCubit>().load();
    }
  }
}

class _ScheduleError extends StatelessWidget {
  const _ScheduleError({required this.message, required this.onRetry});
  final String message;
  final VoidCallback onRetry;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(24),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            Text(message),
            const SizedBox(height: 12),
            FilledButton(onPressed: onRetry, child: Text(al.retry)),
          ],
        ),
      ),
    );
  }
}

class _ScheduleEmpty extends StatelessWidget {
  const _ScheduleEmpty({required this.al});
  final AppLocalizations al;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          children: [
            Icon(
              Icons.notifications_none,
              size: 48,
              color: Theme.of(context).colorScheme.outline,
            ),
            const SizedBox(height: 12),
            Text(
              al.noteScheduleEmpty,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Text(
              al.noteScheduleEmptyHint,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodySmall,
            ),
          ],
        ),
      ),
    );
  }
}

class _ReminderSection extends StatelessWidget {
  const _ReminderSection({
    required this.title,
    required this.reminders,
    required this.onTap,
  });
  final String title;
  final List<NoteReminder> reminders;
  final ValueChanged<NoteReminder> onTap;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Padding(
          padding: const EdgeInsets.fromLTRB(8, 8, 8, 4),
          child: Text(
            '$title · ${reminders.length}',
            style: Theme.of(context).textTheme.labelLarge,
          ),
        ),
        for (final reminder in reminders)
          _ReminderTile(reminder: reminder, onTap: () => onTap(reminder)),
      ],
    );
  }
}

class _ReminderTile extends StatelessWidget {
  const _ReminderTile({required this.reminder, required this.onTap});
  final NoteReminder reminder;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final theme = Theme.of(context);
    final date = noteReminderDate(reminder);
    final now = DateTime.now();
    final overdue = noteReminderIsOverdue(reminder, now);
    final today = noteReminderIsToday(reminder, now);
    final showYear = date != null && date.year != now.year;
    final color = overdue
        ? theme.colorScheme.error
        : today
            ? theme.colorScheme.primary
            : theme.colorScheme.onSurfaceVariant;
    final title = noteReminderTitle(reminder);
    final subtitle = [
      if (reminder.notebookName.isNotEmpty) reminder.notebookName,
      if (reminder.yearly) al.noteScheduleYearly,
    ].join(' · ');
    return Card(
      child: ListTile(
        onTap: onTap,
        leading: Container(
          width: 52,
          padding: const EdgeInsets.symmetric(vertical: 6),
          decoration: BoxDecoration(
            color: color.withValues(alpha: 0.12),
            borderRadius: BorderRadius.circular(8),
          ),
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              Text(
                date == null ? '--' : DateFormat('MM.dd').format(date),
                style: theme.textTheme.labelLarge?.copyWith(
                  color: color,
                  fontWeight: FontWeight.w600,
                ),
              ),
              if (showYear)
                Text(
                  '${date.year}',
                  style: theme.textTheme.labelSmall?.copyWith(color: color),
                ),
              if (reminder.yearly)
                Icon(Icons.repeat, size: 14, color: color),
            ],
          ),
        ),
        title: Text(title),
        subtitle: subtitle.isEmpty ? null : Text(subtitle),
        trailing: const Icon(Icons.chevron_right),
      ),
    );
  }
}
