import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/note_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/widgets/note_entry_bubble.dart';

class NoteSearchPage extends StatelessWidget {
  const NoteSearchPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => NoteEntryCubit(context.read<ServerRepository>()),
      child: const _NoteSearchView(),
    );
  }
}

class _NoteSearchView extends StatefulWidget {
  const _NoteSearchView();

  @override
  State<_NoteSearchView> createState() => _NoteSearchViewState();
}

class _NoteSearchViewState extends State<_NoteSearchView> {
  final _ctrl = TextEditingController();
  bool _searched = false;

  @override
  void dispose() {
    _ctrl.dispose();
    super.dispose();
  }

  Future<void> _search(String keyword) async {
    if (keyword.trim().isEmpty) return;
    setState(() => _searched = true);
    await context.read<NoteEntryCubit>().load(keyword: keyword.trim());
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return Scaffold(
      appBar: AppBar(
        title: Text(al.noteSearchTitle),
        bottom: PreferredSize(
          preferredSize: const Size.fromHeight(56),
          child: Padding(
            padding: const EdgeInsets.fromLTRB(12, 0, 12, 8),
            child: TextField(
              controller: _ctrl,
              autofocus: true,
              textInputAction: TextInputAction.search,
              decoration: InputDecoration(
                hintText: al.noteSearchHint,
                prefixIcon: const Icon(Icons.search),
                border: const OutlineInputBorder(),
                isDense: true,
              ),
              onSubmitted: _search,
              onChanged: (v) {
                if (v.isEmpty && _searched) {
                  setState(() => _searched = false);
                }
              },
            ),
          ),
        ),
      ),
      body: BlocBuilder<NoteEntryCubit, NoteEntryState>(
        builder: (context, state) {
          if (!_searched) {
            return Center(child: Text(al.noteSearchHint));
          }
          if (state.isLoading) {
            return const Center(child: CircularProgressIndicator());
          }
          if (state.entries.isEmpty) {
            return Center(child: Text(al.noteSearchEmpty));
          }
          return ListView.builder(
            padding: const EdgeInsets.symmetric(vertical: 8),
            itemCount: state.entries.length,
            itemBuilder: (context, index) => NoteEntryBubble(
              entry: state.entries[index],
              readOnly: true,
            ),
          );
        },
      ),
    );
  }
}
