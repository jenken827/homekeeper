import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/deal_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/router/router.dart';

/// 往来事项详情：事项本身 + 它的还款（核销）记录
///
/// 之前点事项直接弹编辑表单，已结清的事项看不到「谁在什么时候还了多少」。
/// 现在改成列表 → 详情 → 编辑，还款记录一眼可见。
class DealEntryDetailPage extends StatelessWidget {
  final int entryId;

  const DealEntryDetailPage({super.key, required this.entryId});

  @override
  Widget build(BuildContext context) {
    final repo = context.read<ServerRepository>();
    return Scaffold(
      appBar: AppBar(title: Text(AppLocalizations.of(context)!.dealDetailTitle)),
      body: FutureBuilder<_DetailData>(
        future: _load(repo, entryId),
        builder: (ctx, snapshot) {
          if (!snapshot.hasData) {
            return const Center(child: CircularProgressIndicator());
          }
          final data = snapshot.data!;
          if (data.entry == null) {
            return Center(child: Text(AppLocalizations.of(context)!.noData));
          }
          return _DetailBody(
            entry: data.entry!,
            settlements: data.settlements,
            repo: repo,
          );
        },
      ),
    );
  }
}

/// 详情页需要的数据（事项本身 + 它的还款记录）
class _DetailData {
  final DealEntryItem? entry;
  final List<DealSettlementItem> settlements;

  _DetailData(this.entry, this.settlements);
}

Future<_DetailData> _load(ServerRepository repo, int entryId) async {
  final entryRes = await repo.dealEntryList(entryId: entryId);
  final settlementsRes =
      await repo.dealSettlementList(entryId: entryId, pageSize: 200);
  final entries = entryRes.data?.list ?? const <DealEntryItem>[];
  return _DetailData(
    entries.isEmpty ? null : entries.first,
    settlementsRes.data?.list ?? const <DealSettlementItem>[],
  );
}

class _DetailBody extends StatelessWidget {
  final DealEntryItem entry;
  final List<DealSettlementItem> settlements;
  final ServerRepository repo;

  const _DetailBody({
    required this.entry,
    required this.settlements,
    required this.repo,
  });

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final remaining = entry.remaining.toInt();
    final amount = entry.amount.toInt();
    final settled = remaining <= 0;

    return ListView(
      padding: const EdgeInsets.all(12),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(14),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Row(
                  children: [
                    Expanded(
                      child: Text(
                        entry.counterparty.isNotEmpty
                            ? entry.counterparty
                            : _kindLabel(al, entry.kind),
                        style: const TextStyle(
                            fontSize: 18, fontWeight: FontWeight.bold),
                      ),
                    ),
                    _StatusChip(entry: entry, settled: settled),
                  ],
                ),
                const SizedBox(height: 10),
                Text('¥${_fmt(amount)}',
                    style: const TextStyle(
                        fontSize: 22, fontWeight: FontWeight.bold)),
                if (!settled)
                  Text('${al.dealRemaining} ¥${_fmt(remaining)}',
                      style: const TextStyle(
                          fontSize: 13, color: Colors.deepOrange)),
                const Divider(height: 22),
                _row(al.dealDirection,
                    entry.direction == DealDirection.RECEIVABLE
                        ? al.dealReceivable
                        : al.dealPayable),
                _row(al.dealKind, _kindLabel(al, entry.kind)),
                _row(
                    al.dealEntryAccount,
                    entry.hasAssetAccountName()
                        ? entry.assetAccountName
                        : '—'),
                _row(al.dealDate, entry.recordDate),
                if (entry.hasDueDate())
                  _row(al.dealDueDate, entry.dueDate),
                _row(al.dealAgeDays(entry.daysOpen.toInt()), ''),
                if (entry.note.isNotEmpty) _row(al.dealNote, entry.note),
              ],
            ),
          ),
        ),
        const SizedBox(height: 8),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 6),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  '${al.dealSettlementHistory}（${settlements.length}）',
                  style: const TextStyle(
                      fontSize: 15, fontWeight: FontWeight.bold),
                ),
              ),
              Text('${al.dealAllocated} ¥${_fmt(entry.allocated.toInt())}',
                  style: const TextStyle(fontSize: 12, color: Colors.grey)),
            ],
          ),
        ),
        if (settlements.isEmpty)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 24),
            child: Center(
              child: Text(al.dealNoSettlementYet,
                  style: const TextStyle(color: Colors.grey)),
            ),
          )
        else
          ...settlements.map((s) => _SettlementCard(
                settlement: s,
                onDelete: () => _confirmDelete(context, s),
              )),
        const SizedBox(height: 24),
      ],
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 3),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 92,
            child: Text(label,
                style: const TextStyle(fontSize: 12, color: Colors.grey)),
          ),
          Expanded(
            child: Text(value.isEmpty ? '—' : value,
                style: const TextStyle(fontSize: 13)),
          ),
        ],
      ),
    );
  }

  void _confirmDelete(BuildContext context, DealSettlementItem s) {
    final al = AppLocalizations.of(context)!;
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.delete),
        content: Text(al.dealDeleteSettlementHint),
        actions: [
          TextButton(
              onPressed: () => Navigator.pop(ctx), child: Text(al.cancel)),
          TextButton(
            onPressed: () async {
              Navigator.pop(ctx);
              final res = await repo.dealSettlementDelete(s.id.toInt());
              if (!context.mounted) return;
              if (!res.success) {
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(
                      content: Text(res.message ?? al.delete),
                      backgroundColor: Colors.red),
                );
                return;
              }
              // 重新载入详情
              context.pushReplacement(
                  DealEntryDetailRoute(id: entry.id.toInt()).location);
            },
            child: Text(al.delete, style: const TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}

class _StatusChip extends StatelessWidget {
  final DealEntryItem entry;
  final bool settled;

  const _StatusChip({required this.entry, required this.settled});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final partial = !settled && entry.allocated.toInt() > 0;
    final label = settled
        ? al.dealStatusSettled
        : partial
            ? al.dealStatusPartial
            : al.dealStatusOpen;
    final color = settled
        ? Colors.grey
        : partial
            ? Colors.orange
            : Colors.deepOrange;
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 3),
      decoration: BoxDecoration(
        color: color.withValues(alpha: 0.12),
        borderRadius: BorderRadius.circular(10),
      ),
      child: Text(label,
          style: TextStyle(fontSize: 12, color: color, fontWeight: FontWeight.bold)),
    );
  }
}

/// 一条还款（核销）记录：资金账户 → 被冲抵账户、金额、日期
class _SettlementCard extends StatelessWidget {
  final DealSettlementItem settlement;
  final VoidCallback onDelete;

  const _SettlementCard({required this.settlement, required this.onDelete});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final s = settlement;
    var matched = 0;
    for (final a in s.allocations) {
      matched += a.amount.toInt() + a.writeOff.toInt();
    }
    final unmatched = s.amount.toInt() - s.fee.toInt() - matched;

    return Card(
      margin: const EdgeInsets.symmetric(vertical: 4),
      child: Padding(
        padding: const EdgeInsets.fromLTRB(14, 12, 6, 12),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      Text('¥${_fmt(s.amount.toInt())}',
                          style: const TextStyle(
                              fontSize: 16, fontWeight: FontWeight.bold)),
                      const SizedBox(width: 10),
                      Text(s.recordDate,
                          style: const TextStyle(
                              fontSize: 12, color: Colors.grey)),
                    ],
                  ),
                  const SizedBox(height: 4),
                  Text(
                    '${s.hasAssetAccountName() ? s.assetAccountName : '—'}'
                    '${s.hasDealAccountName() ? ' → ${s.dealAccountName}' : ''}',
                    style: const TextStyle(fontSize: 13),
                  ),
                  if (s.fee.toInt() > 0)
                    Text('${al.dealFee} ¥${_fmt(s.fee.toInt())}',
                        style: const TextStyle(
                            fontSize: 11, color: Colors.grey)),
                  if (unmatched != 0)
                    Text(
                      '${al.dealAllocated} ¥${_fmt(matched)} · '
                      '${al.dealUnallocated} ¥${_fmt(unmatched)}',
                      style: const TextStyle(fontSize: 11, color: Colors.red),
                    ),
                ],
              ),
            ),
            IconButton(
              icon: const Icon(Icons.delete_outline, color: Colors.red, size: 20),
              onPressed: onDelete,
            ),
          ],
        ),
      ),
    );
  }
}

String _fmt(int cents) => (cents / 100).toStringAsFixed(2);

String _kindLabel(AppLocalizations al, DealKind kind) {
  switch (kind) {
    case DealKind.LOAN:
      return al.dealKindLoan;
    case DealKind.ADVANCE:
      return al.dealKindAdvance;
    case DealKind.PAY_LATER:
      return al.dealKindPayLater;
    default:
      return al.dealKindOther;
  }
}
