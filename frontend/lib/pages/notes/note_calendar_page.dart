import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';
import 'package:homekeeper/widgets/note_entry_bubble.dart';

class NoteCalendarPage extends StatefulWidget {
  const NoteCalendarPage({super.key});

  @override
  State<NoteCalendarPage> createState() => _NoteCalendarPageState();
}

class _NoteCalendarPageState extends State<NoteCalendarPage> {
  late DateTime _month;
  DateTime? _selectedDay;
  bool _loading = false;
  String? _error;
  List<NoteEntryView> _entries = const [];

  @override
  void initState() {
    super.initState();
    final now = DateTime.now();
    _month = DateTime(now.year, now.month);
    _load();
  }

  Future<void> _load() async {
    final repo = context.read<ServerRepository>();
    final start = _month;
    final end = DateTime(_month.year, _month.month + 1);
    setState(() {
      _loading = true;
      _error = null;
      _selectedDay = null;
    });
    final res = await repo.noteEntryList(
      scope: DataScope.DATA_SCOPE_ALL,
      pageSize: 200,
      rangeStart: start,
      rangeEnd: end,
    );
    if (!mounted) return;
    setState(() {
      _loading = false;
      if (!res.success) {
        _error = res.message ?? '加载失败';
        _entries = const [];
      } else {
        _entries = res.data?.list ?? const [];
      }
    });
  }

  void _shiftMonth(int delta) {
    setState(() {
      _month = DateTime(_month.year, _month.month + delta);
    });
    _load();
  }

  DateTime _timeOf(NoteEntryView entry) {
    if (entry.hasDisplayAt()) return entry.displayAt.toDateTime().toLocal();
    if (entry.hasCreatedAt()) return entry.createdAt.toDateTime().toLocal();
    return DateTime.now();
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final byDay = <int, List<NoteEntryView>>{};
    for (final entry in _entries) {
      byDay.putIfAbsent(_timeOf(entry).day, () => []).add(entry);
    }
    final daysInMonth = DateTime(_month.year, _month.month + 1, 0).day;
    final leadingBlanks = DateTime(_month.year, _month.month).weekday % 7;

    return Scaffold(
      appBar: AppBar(title: Text(al.noteCalendarTitle(_month.year, _month.month))),
      body: Column(
        children: [
          Row(
            children: [
              IconButton(
                onPressed: () => _shiftMonth(-1),
                icon: const Icon(Icons.chevron_left),
              ),
              const Spacer(),
              IconButton(
                onPressed: () => _shiftMonth(1),
                icon: const Icon(Icons.chevron_right),
              ),
            ],
          ),
          if (_loading)
            const Padding(
              padding: EdgeInsets.all(8),
              child: LinearProgressIndicator(),
            ),
          if (_error != null)
            Padding(
              padding: const EdgeInsets.all(8),
              child: Text(_error!, style: const TextStyle(color: Colors.red)),
            ),
          GridView.builder(
            shrinkWrap: true,
            physics: const NeverScrollableScrollPhysics(),
            gridDelegate: const SliverGridDelegateWithFixedCrossAxisCount(
              crossAxisCount: 7,
              childAspectRatio: 1.1,
            ),
            itemCount: leadingBlanks + daysInMonth,
            itemBuilder: (context, index) {
              if (index < leadingBlanks) return const SizedBox.shrink();
              final day = index - leadingBlanks + 1;
              final dayEntries = byDay[day] ?? const <NoteEntryView>[];
              final selected = _selectedDay?.day == day &&
                  _selectedDay?.month == _month.month;
              return InkWell(
                onTap: dayEntries.isEmpty
                    ? null
                    : () => setState(() => _selectedDay = DateTime(
                          _month.year,
                          _month.month,
                          day,
                        )),
                child: Container(
                  margin: const EdgeInsets.all(2),
                  decoration: BoxDecoration(
                    color: selected
                        ? Theme.of(context).colorScheme.primaryContainer
                        : null,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Text('$day'),
                      if (dayEntries.isNotEmpty)
                        Text(
                          '${dayEntries.length}',
                          style: Theme.of(context).textTheme.labelSmall?.copyWith(
                                color: Theme.of(context).colorScheme.primary,
                              ),
                        ),
                    ],
                  ),
                ),
              );
            },
          ),
          const Divider(height: 1),
          Expanded(
            child: _selectedDay == null
                ? Center(child: Text(al.noteCalendarPickDay))
                : ListView(
                    children: [
                      for (final entry in byDay[_selectedDay!.day] ??
                          const <NoteEntryView>[])
                        NoteEntryBubble(entry: entry, readOnly: true),
                    ],
                  ),
          ),
        ],
      ),
    );
  }
}
