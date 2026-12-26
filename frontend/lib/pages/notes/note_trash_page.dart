import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/note_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';
import 'package:homekeeper/widgets/note_entry_bubble.dart';

class NoteTrashPage extends StatelessWidget {
  const NoteTrashPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => NoteEntryCubit(
        context.read<ServerRepository>(),
        deleted: true,
      )..load(),
      child: const _NoteTrashView(),
    );
  }
}

class _NoteTrashView extends StatelessWidget {
  const _NoteTrashView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return BlocConsumer<NoteEntryCubit, NoteEntryState>(
      listenWhen: (p, c) => c.error != null && p.error != c.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(state.error!), backgroundColor: Colors.red),
        );
      },
      builder: (context, state) {
        final cubit = context.read<NoteEntryCubit>();
        return Scaffold(
          appBar: AppBar(title: Text(al.noteTrashTitle)),
          body: state.isLoading && state.entries.isEmpty
              ? const Center(child: CircularProgressIndicator())
              : state.entries.isEmpty
                  ? Center(child: Text(al.noteTrashEmpty))
                  : ListView.builder(
                      padding: const EdgeInsets.symmetric(vertical: 8),
                      itemCount: state.entries.length,
                      itemBuilder: (context, index) {
                        final entry = state.entries[index];
                        return NoteEntryBubble(
                          entry: entry,
                          readOnly: true,
                          onRestore: () => cubit.restore(entry),
                          onPurge: () => _purge(context, cubit, entry),
                        );
                      },
                    ),
        );
      },
    );
  }

  Future<void> _purge(
    BuildContext context,
    NoteEntryCubit cubit,
    NoteEntryView entry,
  ) async {
    final al = AppLocalizations.of(context)!;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.notePurge),
        content: Text(al.notePurgeConfirm),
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
    if (ok == true) await cubit.delete(entry);
  }
}
