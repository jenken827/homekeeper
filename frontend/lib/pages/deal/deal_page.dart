import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:fixnum/fixnum.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/blocs/deal_cubit.dart';
import 'package:money_tracker/l10n/l10n.dart';
import 'package:money_tracker/proto/native/asset_account_api.pb.dart';
import 'package:money_tracker/proto/native/category_api.pb.dart';
import 'package:money_tracker/proto/native/deal_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/router/router.dart';

/// 往来页：借贷 / 垫付报销 / 先用后付 —— 需要前后呼应、必须单独跟踪的挂账
class DealPage extends StatelessWidget {
  const DealPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => DealCubit(context.read<ServerRepository>())..load(),
      child: const _DealView(),
    );
  }
}

String _fmt(int cents) => (cents / 100).toStringAsFixed(2);

int? _parseAmount(String s) {
  final v = double.tryParse(s.trim());
  if (v == null) return null;
  return (v * 100).round();
}

class _DealView extends StatelessWidget {
  const _DealView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<DealCubit, DealState>(
      listenWhen: (prev, curr) => curr.error != null && prev.error != curr.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(state.error!), backgroundColor: Colors.red),
        );
      },
      child: Scaffold(
        appBar: AppBar(title: Text(al.dealTitle)),
        body: BlocBuilder<DealCubit, DealState>(
          builder: (context, state) {
            if (state.isLoading && state.entries.isEmpty) {
              return const Center(child: CircularProgressIndicator());
            }
            return Column(
              children: [
                _SummaryCard(state: state),
                _FilterBar(state: state),
                Expanded(
                  child: state.entries.isEmpty
                      ? Center(child: Text(al.noData))
                      : RefreshIndicator(
                          onRefresh: () => context.read<DealCubit>().load(),
                          child: ListView.builder(
                            padding: const EdgeInsets.only(bottom: 80),
                            itemCount: state.entries.length,
                            itemBuilder: (context, index) =>
                                _EntryTile(entry: state.entries[index]),
                          ),
                        ),
                ),
              ],
            );
          },
        ),
        bottomNavigationBar: _bottomNav(context, al),
        floatingActionButton: FloatingActionButton(
          onPressed: () => _showEntryForm(context),
          child: const Icon(Icons.add),
        ),
      ),
    );
  }

  Widget _bottomNav(BuildContext context, AppLocalizations al) {
    return BottomNavigationBar(
      currentIndex: 3,
      type: BottomNavigationBarType.fixed,
      onTap: (index) {
        switch (index) {
          case 0:
            context.go(TransactionsRoute().location);
          case 1:
            context.go(StatsRoute().location);
          case 2:
            context.go(AssetsRoute().location);
          case 4:
            context.go(SettingsRoute().location);
        }
      },
      items: [
        BottomNavigationBarItem(
            icon: const Icon(Icons.receipt_long),
            label: al.bottomNavTransactions),
        BottomNavigationBarItem(
            icon: const Icon(Icons.pie_chart), label: al.bottomNavStats),
        BottomNavigationBarItem(
            icon: const Icon(Icons.account_balance_wallet),
            label: al.bottomNavAssets),
        BottomNavigationBarItem(
            icon: const Icon(Icons.compare_arrows), label: al.bottomNavDeal),
        BottomNavigationBarItem(
            icon: const Icon(Icons.settings), label: al.bottomNavSettings),
      ],
    );
  }
}

// ---------------- 汇总 ----------------

class _SummaryCard extends StatelessWidget {
  final DealState state;

  const _SummaryCard({required this.state});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return Card(
      margin: const EdgeInsets.fromLTRB(12, 12, 12, 4),
      child: Padding(
        padding: const EdgeInsets.all(12),
        child: Row(
          children: [
            _summaryItem(al.dealSummaryReceivable, state.totalReceivable,
                Colors.green),
            _summaryItem(al.dealSummaryPayable, state.totalPayable,
                Colors.deepOrange),
            _summaryCount(al.dealOpenCount, state.openCount),
            _summaryCount(al.dealOverdueCount, state.overdueCount,
                highlight: state.overdueCount > 0),
          ],
        ),
      ),
    );
  }

  Widget _summaryItem(String label, int cents, Color color) {
    return Expanded(
      child: Column(
        children: [
          Text(label, style: const TextStyle(fontSize: 12, color: Colors.grey)),
          const SizedBox(height: 4),
          Text('¥${_fmt(cents)}',
              style: TextStyle(
                  fontSize: 15, fontWeight: FontWeight.bold, color: color)),
        ],
      ),
    );
  }

  Widget _summaryCount(String label, int count, {bool highlight = false}) {
    return Expanded(
      child: Column(
        children: [
          Text(label, style: const TextStyle(fontSize: 12, color: Colors.grey)),
          const SizedBox(height: 4),
          Text('$count',
              style: TextStyle(
                fontSize: 15,
                fontWeight: FontWeight.bold,
                color: highlight ? Colors.red : null,
              )),
        ],
      ),
    );
  }
}

// ---------------- 筛选 ----------------

class _FilterBar extends StatelessWidget {
  final DealState state;

  const _FilterBar({required this.state});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<DealCubit>();

    Widget chip(String label, bool selected, VoidCallback onTap) {
      return Padding(
        padding: const EdgeInsets.only(right: 8),
        child: ChoiceChip(
          label: Text(label, style: const TextStyle(fontSize: 12)),
          selected: selected,
          onSelected: (_) => onTap(),
        ),
      );
    }

    return SingleChildScrollView(
      scrollDirection: Axis.horizontal,
      padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 4),
      child: Row(
        children: [
          chip(al.dealAll, state.filterDirection == null,
              () => cubit.filterByDirection(null)),
          chip(al.dealReceivableShort,
              state.filterDirection == DealDirection.RECEIVABLE,
              () => cubit.filterByDirection(DealDirection.RECEIVABLE)),
          chip(al.dealPayableShort,
              state.filterDirection == DealDirection.PAYABLE,
              () => cubit.filterByDirection(DealDirection.PAYABLE)),
          const SizedBox(width: 8),
          Container(width: 1, height: 20, color: Colors.grey.shade300),
          const SizedBox(width: 8),
          chip(al.dealAll, state.filterStatus == null,
              () => cubit.filterByStatus(null)),
          chip(al.dealStatusOpen, state.filterStatus == DealStatus.OPEN,
              () => cubit.filterByStatus(DealStatus.OPEN)),
          chip(al.dealStatusPartial, state.filterStatus == DealStatus.PARTIAL,
              () => cubit.filterByStatus(DealStatus.PARTIAL)),
          chip(al.dealStatusSettled, state.filterStatus == DealStatus.SETTLED,
              () => cubit.filterByStatus(DealStatus.SETTLED)),
        ],
      ),
    );
  }
}

// ---------------- 列表项 ----------------

class _EntryTile extends StatelessWidget {
  final DealEntryItem entry;

  const _EntryTile({required this.entry});

  bool get _isReceivable => entry.direction == DealDirection.RECEIVABLE;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final remaining = entry.remaining.toInt();
    final settled = remaining <= 0;
    final overdue = !settled &&
        entry.hasDueDate() &&
        entry.dueDate.compareTo(_today()) < 0;

    final parts = <String>[
      _kindLabel(al, entry.kind),
      entry.recordDate,
      al.dealAgeDays(entry.daysOpen.toInt()),
    ];
    if (entry.hasDueDate()) {
      parts.add('${al.dealDueDate} ${entry.dueDate}');
    }

    return ListTile(
      leading: Icon(
        _isReceivable ? Icons.call_received : Icons.call_made,
        color: _isReceivable ? Colors.green : Colors.deepOrange,
      ),
      title: Row(
        children: [
          Expanded(
            child: Text(
              entry.hasCounterparty() && entry.counterparty.isNotEmpty
                  ? entry.counterparty
                  : _kindLabel(al, entry.kind),
              overflow: TextOverflow.ellipsis,
            ),
          ),
          Text('¥${_fmt(entry.amount.toInt())}',
              style: const TextStyle(fontWeight: FontWeight.bold)),
        ],
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(parts.join(' · '), style: const TextStyle(fontSize: 12)),
          if (overdue)
            Text(al.dealOverdue,
                style: const TextStyle(fontSize: 12, color: Colors.red)),
        ],
      ),
      trailing: Column(
        mainAxisAlignment: MainAxisAlignment.center,
        crossAxisAlignment: CrossAxisAlignment.end,
        children: [
          Text(
            settled ? al.dealStatusSettled : '${al.dealRemaining} ¥${_fmt(remaining)}',
            style: TextStyle(
              fontSize: 12,
              color: settled ? Colors.grey : Colors.deepOrange,
              fontWeight: FontWeight.bold,
            ),
          ),
          if (!settled)
            TextButton(
              style: TextButton.styleFrom(
                padding: EdgeInsets.zero,
                minimumSize: const Size(0, 28),
              ),
              onPressed: () => _showSettlementDialog(context, entry),
              child: Text(al.dealSettle),
            ),
        ],
      ),
      onTap: () => _showEntryForm(context, entry: entry),
      onLongPress: () => _showActions(context, entry),
    );
  }

  String _today() {
    final now = DateTime.now();
    return '${now.year.toString().padLeft(4, '0')}-'
        '${now.month.toString().padLeft(2, '0')}-'
        '${now.day.toString().padLeft(2, '0')}';
  }

  void _showActions(BuildContext context, DealEntryItem entry) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<DealCubit>();
    showModalBottomSheet(
      context: context,
      builder: (sheetCtx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.edit),
              title: Text(al.dealEdit),
              onTap: () {
                Navigator.pop(sheetCtx);
                _showEntryForm(context, entry: entry);
              },
            ),
            ListTile(
              leading: const Icon(Icons.receipt_long),
              title: Text(al.dealSettlementHistory),
              onTap: () {
                Navigator.pop(sheetCtx);
                _showSettlementHistory(context, entry);
              },
            ),
            ListTile(
              leading: const Icon(Icons.delete, color: Colors.red),
              title: Text(al.delete, style: const TextStyle(color: Colors.red)),
              onTap: () {
                Navigator.pop(sheetCtx);
                _confirmDeleteEntry(context, cubit, entry);
              },
            ),
          ],
        ),
      ),
    );
  }

  void _confirmDeleteEntry(
      BuildContext context, DealCubit cubit, DealEntryItem entry) {
    final al = AppLocalizations.of(context)!;
    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.delete),
        content: Text(al.dealDeleteEntryHint),
        actions: [
          TextButton(
              onPressed: () => Navigator.pop(ctx), child: Text(al.cancel)),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              cubit.deleteEntry(entry.id.toInt());
            },
            child: Text(al.delete, style: const TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }
}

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

/// 方向归一：缺省/未设置时按应收处理
DealDirection _normalizeDirection(DealDirection? d) {
  if (d == null || d == DealDirection.DEAL_DIRECTION_UNSPECIFIED) {
    return DealDirection.RECEIVABLE;
  }
  return d;
}

/// 场景归一：缺省/未设置时按「其他」处理（与服务端默认值一致）
DealKind _normalizeKind(DealKind? k) {
  if (k == null || k == DealKind.DEAL_KIND_UNSPECIFIED) {
    return DealKind.OTHER;
  }
  return k;
}

// ---------------- 事项表单 ----------------

void _showEntryForm(BuildContext context, {DealEntryItem? entry}) {
  final al = AppLocalizations.of(context)!;
  final cubit = context.read<DealCubit>();
  final repo = context.read<ServerRepository>();
  final isEdit = entry != null;

  final nameCtrl = TextEditingController(text: entry?.counterparty ?? '');
  final amountCtrl = TextEditingController(
      text: entry != null ? _fmt(entry.amount.toInt()) : '');
  final noteCtrl = TextEditingController(text: entry?.note ?? '');
  // proto3 optional 枚举缺省时读出来是 *_UNSPECIFIED(0)，下拉框只列了有效值，
  // 直接当 initialValue 会触发 DropdownButton 断言，统一兜底（同 assets_page 的账户类型）
  var direction = _normalizeDirection(entry?.direction);
  var kind = _normalizeKind(entry?.kind);
  int? accountId =
      entry != null && entry.hasAssetAccountId() ? entry.assetAccountId.toInt() : null;
  int? categoryId;
  var recordDate = entry?.recordDate ?? _todayStr();
  String? dueDate = entry != null && entry.hasDueDate() ? entry.dueDate : null;

  showDialog(
    context: context,
    builder: (ctx) => FutureBuilder(
      future: Future.wait([repo.assetAccountList(), repo.categoryList()]),
      builder: (ctx, snapshot) {
        if (!snapshot.hasData) {
          return const AlertDialog(
            content: SizedBox(
                height: 80,
                child: Center(child: CircularProgressIndicator())),
          );
        }
        final accounts =
            (snapshot.data![0].data as AssetAccountListRespData?)?.list ?? [];
        final categories =
            (snapshot.data![1].data as CategoryListRespData?)?.list ?? [];
        if (accountId == null && accounts.isNotEmpty) {
          accountId = accounts.first.id.toInt();
        }

        return StatefulBuilder(
          builder: (ctx, setDialogState) => AlertDialog(
            title: Text(isEdit ? al.dealEdit : al.dealAdd),
            content: SingleChildScrollView(
              child: Column(
                mainAxisSize: MainAxisSize.min,
                children: [
                  DropdownButtonFormField<DealDirection>(
                    initialValue: direction,
                    decoration: InputDecoration(labelText: al.dealDirection),
                    items: [
                      DropdownMenuItem(
                          value: DealDirection.RECEIVABLE,
                          child: Text(al.dealReceivable)),
                      DropdownMenuItem(
                          value: DealDirection.PAYABLE,
                          child: Text(al.dealPayable)),
                    ],
                    // 方向不可改：翻转方向等于换一笔账
                    onChanged: isEdit
                        ? null
                        : (v) => setDialogState(() => direction = v!),
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<DealKind>(
                    initialValue: kind,
                    decoration: InputDecoration(labelText: al.dealKind),
                    items: [
                      DropdownMenuItem(
                          value: DealKind.LOAN, child: Text(al.dealKindLoan)),
                      DropdownMenuItem(
                          value: DealKind.ADVANCE,
                          child: Text(al.dealKindAdvance)),
                      DropdownMenuItem(
                          value: DealKind.PAY_LATER,
                          child: Text(al.dealKindPayLater)),
                      DropdownMenuItem(
                          value: DealKind.OTHER, child: Text(al.dealKindOther)),
                    ],
                    onChanged: (v) => setDialogState(() => kind = v!),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: nameCtrl,
                    decoration: InputDecoration(labelText: al.dealCounterparty),
                  ),
                  const SizedBox(height: 12),
                  TextField(
                    controller: amountCtrl,
                    keyboardType:
                        const TextInputType.numberWithOptions(decimal: true),
                    decoration: InputDecoration(
                        labelText: al.dealAmount, prefixText: '¥ '),
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<int>(
                    initialValue: accountId,
                    decoration: InputDecoration(labelText: al.dealAccount),
                    items: accounts
                        .map((a) => DropdownMenuItem<int>(
                              value: a.id.toInt(),
                              child: Text(a.name),
                            ))
                        .toList(),
                    onChanged: (v) => setDialogState(() => accountId = v),
                  ),
                  const SizedBox(height: 12),
                  DropdownButtonFormField<int?>(
                    initialValue: categoryId,
                    decoration: InputDecoration(labelText: al.categoryName),
                    items: [
                      DropdownMenuItem<int?>(
                          value: null, child: Text(al.dealAll)),
                      ...categories.map((c) => DropdownMenuItem<int?>(
                            value: c.id.toInt(),
                            child: Text(c.name),
                          )),
                    ],
                    onChanged: (v) => setDialogState(() => categoryId = v),
                  ),
                  const SizedBox(height: 12),
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    title: Text(al.dealDate),
                    subtitle: Text(recordDate),
                    trailing: const Icon(Icons.calendar_today, size: 18),
                    onTap: () async {
                      final picked = await _pickDate(ctx, recordDate);
                      if (picked != null) {
                        setDialogState(() => recordDate = picked);
                      }
                    },
                  ),
                  ListTile(
                    contentPadding: EdgeInsets.zero,
                    title: Text(al.dealDueDate),
                    subtitle: Text(dueDate ?? al.dealAll),
                    trailing: const Icon(Icons.event, size: 18),
                    onTap: () async {
                      final picked = await _pickDate(ctx, dueDate);
                      if (picked != null) {
                        setDialogState(() => dueDate = picked);
                      }
                    },
                  ),
                  TextField(
                    controller: noteCtrl,
                    decoration: InputDecoration(labelText: al.dealNote),
                  ),
                ],
              ),
            ),
            actions: [
              TextButton(
                  onPressed: () => Navigator.pop(ctx), child: Text(al.cancel)),
              TextButton(
                onPressed: () {
                  final amount = _parseAmount(amountCtrl.text);
                  if (amount == null || amount <= 0 || accountId == null) {
                    return;
                  }
                  if (isEdit) {
                    cubit.updateEntry(
                      id: entry.id.toInt(),
                      kind: kind,
                      counterparty: nameCtrl.text.trim(),
                      amount: amount,
                      assetAccountId: accountId,
                      categoryId: categoryId,
                      recordDate: recordDate,
                      dueDate: dueDate,
                      note: noteCtrl.text.trim(),
                    );
                  } else {
                    cubit.createEntry(
                      direction: direction,
                      amount: amount,
                      assetAccountId: accountId!,
                      kind: kind,
                      counterparty: nameCtrl.text.trim(),
                      categoryId: categoryId,
                      recordDate: recordDate,
                      dueDate: dueDate,
                      note: noteCtrl.text.trim(),
                    );
                  }
                  Navigator.pop(ctx);
                },
                child: Text(al.confirm),
              ),
            ],
          ),
        );
      },
    ),
  );
}

String _todayStr() {
  final now = DateTime.now();
  return '${now.year.toString().padLeft(4, '0')}-'
      '${now.month.toString().padLeft(2, '0')}-'
      '${now.day.toString().padLeft(2, '0')}';
}

Future<String?> _pickDate(BuildContext context, String? current) async {
  final now = DateTime.now();
  final initial = current != null ? DateTime.tryParse(current) ?? now : now;
  final picked = await showDatePicker(
    context: context,
    initialDate: initial,
    firstDate: DateTime(now.year - 10),
    lastDate: DateTime(now.year + 10),
  );
  if (picked == null) return null;
  return '${picked.year.toString().padLeft(4, '0')}-'
      '${picked.month.toString().padLeft(2, '0')}-'
      '${picked.day.toString().padLeft(2, '0')}';
}

// ---------------- 结算核销 ----------------

/// 结算核销弹窗：一次资金流动冲抵一条或多条往来事项
void _showSettlementDialog(BuildContext context, DealEntryItem entry) {
  final al = AppLocalizations.of(context)!;
  final cubit = context.read<DealCubit>();
  final repo = context.read<ServerRepository>();
  final direction = entry.direction;
  final isReceivable = direction == DealDirection.RECEIVABLE;

  showDialog(
    context: context,
    builder: (ctx) => FutureBuilder(
      future: Future.wait([
        repo.assetAccountList(),
        repo.dealEntryList(direction: direction, pageSize: 200),
      ]),
      builder: (ctx, snapshot) {
        if (!snapshot.hasData) {
          return const AlertDialog(
            content: SizedBox(
                height: 80,
                child: Center(child: CircularProgressIndicator())),
          );
        }
        final accounts =
            (snapshot.data![0].data as AssetAccountListRespData?)?.list ?? [];
        final allEntries =
            (snapshot.data![1].data as DealEntryListRespData?)?.list ?? [];
        // 只保留未结清的事项，按发生日期 FIFO
        final open = allEntries
            .where((e) => e.remaining.toInt() > 0)
            .toList()
          ..sort((a, b) => a.recordDate.compareTo(b.recordDate));

        final amountCtrl = TextEditingController(
            text: _fmt(entry.remaining.toInt()));
        final feeCtrl = TextEditingController(text: '0');
        var settleAccountId =
            accounts.isNotEmpty ? accounts.first.id.toInt() : null;
        var recordDate = _todayStr();
        // 先用后付账户的还款走转账式结算
        int? transferAccountId;
        if (entry.hasAssetAccountId()) {
          final acc = accounts
              .where((a) => a.id.toInt() == entry.assetAccountId.toInt())
              .firstOrNull;
          if (acc != null && acc.accountType == AccountType.DEAL) {
            transferAccountId = acc.id.toInt();
          }
        }

        final allocated = <int, int>{
          for (final e in open) e.id.toInt(): 0,
        };

        void fifoPrefill(int total) {
          int left = total;
          for (final e in open) {
            if (left <= 0) {
              allocated[e.id.toInt()] = 0;
              continue;
            }
            final rem = e.remaining.toInt();
            final int use = rem < left ? rem : left;
            allocated[e.id.toInt()] = use;
            left -= use;
          }
        }

        fifoPrefill(_parseAmount(amountCtrl.text) ?? 0);

        return StatefulBuilder(
          builder: (ctx, setDialogState) {
            final total = _parseAmount(amountCtrl.text) ?? 0;
            final fee = _parseAmount(feeCtrl.text) ?? 0;
            final allocSum =
                allocated.values.fold<int>(0, (a, b) => a + b);
            final unallocated = total - allocSum - fee;
            final canSubmit = total > 0 &&
                settleAccountId != null &&
                allocSum + fee == total;

            return AlertDialog(
              title: Text(al.dealSettlementTitle),
              content: SizedBox(
                width: 400,
                child: SingleChildScrollView(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${isReceivable ? al.dealReceivable : al.dealPayable} · ¥${_fmt(total)}',
                        style: const TextStyle(fontWeight: FontWeight.bold),
                      ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: amountCtrl,
                        keyboardType: const TextInputType.numberWithOptions(
                            decimal: true),
                        decoration: InputDecoration(
                            labelText: al.dealAmount, prefixText: '¥ '),
                        onChanged: (v) => setDialogState(() {
                          fifoPrefill(_parseAmount(v) ?? 0);
                        }),
                      ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: feeCtrl,
                        keyboardType: const TextInputType.numberWithOptions(
                            decimal: true),
                        decoration: InputDecoration(
                            labelText: al.dealFee, prefixText: '¥ '),
                        onChanged: (_) => setDialogState(() {}),
                      ),
                      const SizedBox(height: 12),
                      DropdownButtonFormField<int>(
                        initialValue: settleAccountId,
                        decoration:
                            InputDecoration(labelText: al.dealSettleAccount),
                        items: accounts
                            .map((a) => DropdownMenuItem<int>(
                                  value: a.id.toInt(),
                                  child: Text(a.name),
                                ))
                            .toList(),
                        onChanged: (v) =>
                            setDialogState(() => settleAccountId = v),
                      ),
                      const SizedBox(height: 12),
                      ListTile(
                        contentPadding: EdgeInsets.zero,
                        title: Text(al.dealDate),
                        subtitle: Text(recordDate),
                        trailing: const Icon(Icons.calendar_today, size: 18),
                        onTap: () async {
                          final picked = await _pickDate(ctx, recordDate);
                          if (picked != null) {
                            setDialogState(() => recordDate = picked);
                          }
                        },
                      ),
                      const Divider(),
                      Text(al.dealSettlementHistory,
                          style: const TextStyle(
                              fontSize: 12, color: Colors.grey)),
                      const SizedBox(height: 4),
                      ...open.map((e) {
                        final id = e.id.toInt();
                        return Padding(
                          padding: const EdgeInsets.symmetric(vertical: 4),
                          child: Row(
                            children: [
                              Expanded(
                                child: Column(
                                  crossAxisAlignment: CrossAxisAlignment.start,
                                  children: [
                                    Text(
                                      e.hasCounterparty() &&
                                              e.counterparty.isNotEmpty
                                          ? e.counterparty
                                          : _kindLabel(al, e.kind),
                                      style: const TextStyle(fontSize: 13),
                                    ),
                                    Text(
                                      '${e.recordDate} · ${al.dealRemaining} ¥${_fmt(e.remaining.toInt())}',
                                      style: const TextStyle(
                                          fontSize: 11, color: Colors.grey),
                                    ),
                                  ],
                                ),
                              ),
                              SizedBox(
                                width: 110,
                                child: TextFormField(
                                  initialValue:
                                      allocated[id] == 0 ? '' : _fmt(allocated[id]!),
                                  keyboardType:
                                      const TextInputType.numberWithOptions(
                                          decimal: true),
                                  decoration: const InputDecoration(
                                      isDense: true,
                                      prefixText: '¥ '),
                                  onChanged: (v) => setDialogState(() {
                                    allocated[id] = _parseAmount(v) ?? 0;
                                  }),
                                ),
                              ),
                            ],
                          ),
                        );
                      }),
                      const SizedBox(height: 8),
                      Row(
                        mainAxisAlignment: MainAxisAlignment.spaceBetween,
                        children: [
                          Text('${al.dealAllocated} ¥${_fmt(allocSum)}',
                              style: const TextStyle(fontSize: 12)),
                          Text(
                            '${al.dealUnallocated} ¥${_fmt(unallocated)}',
                            style: TextStyle(
                              fontSize: 12,
                              color:
                                  unallocated == 0 ? Colors.green : Colors.red,
                            ),
                          ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
              actions: [
                TextButton(
                    onPressed: () => Navigator.pop(ctx),
                    child: Text(al.cancel)),
                TextButton(
                  onPressed: canSubmit
                      ? () {
                          final allocations = allocated.entries
                              .where((e) => e.value > 0)
                              .map((e) => DealAllocationInput(
                                    entryId: e.key,
                                    amount: Int64(e.value),
                                  ))
                              .toList();
                          cubit.createSettlement(
                            direction: direction,
                            amount: total,
                            assetAccountId: settleAccountId!,
                            allocations: allocations,
                            fee: fee,
                            transferAccountId: transferAccountId,
                            recordDate: recordDate,
                          );
                          Navigator.pop(ctx);
                        }
                      : null,
                  child: Text(al.confirm),
                ),
              ],
            );
          },
        );
      },
    ),
  );
}

/// 结算记录（查看/删除）
void _showSettlementHistory(BuildContext context, DealEntryItem entry) {
  final al = AppLocalizations.of(context)!;
  final cubit = context.read<DealCubit>();
  final repo = context.read<ServerRepository>();

  showDialog(
    context: context,
    builder: (ctx) => FutureBuilder(
      future: repo.dealSettlementList(entryId: entry.id.toInt()),
      builder: (ctx, snapshot) {
        if (!snapshot.hasData) {
          return const AlertDialog(
            content: SizedBox(
                height: 80,
                child: Center(child: CircularProgressIndicator())),
          );
        }
        final list = snapshot.data!.data?.list ?? [];
        return AlertDialog(
          title: Text(al.dealSettlementHistory),
          content: SizedBox(
            width: 400,
            child: list.isEmpty
                ? Text(al.noData)
                : ListView.builder(
                    shrinkWrap: true,
                    itemCount: list.length,
                    itemBuilder: (ctx, i) {
                      final s = list[i];
                      return ListTile(
                        dense: true,
                        title: Text(
                            '¥${_fmt(s.amount.toInt())} · ${s.recordDate}'),
                        subtitle: Text(
                          '${s.hasAssetAccountName() ? s.assetAccountName : ''}'
                          '${s.hasTransferAccountName() ? ' → ${s.transferAccountName}' : ''}'
                          '${s.fee.toInt() > 0 ? ' · ${al.dealFee} ¥${_fmt(s.fee.toInt())}' : ''}',
                        ),
                        trailing: IconButton(
                          icon: const Icon(Icons.delete, color: Colors.red),
                          onPressed: () {
                            Navigator.pop(ctx);
                            _confirmDeleteSettlement(
                                context, cubit, s.id.toInt());
                          },
                        ),
                      );
                    },
                  ),
          ),
          actions: [
            TextButton(
                onPressed: () => Navigator.pop(ctx), child: Text(al.close)),
          ],
        );
      },
    ),
  );
}

void _confirmDeleteSettlement(
    BuildContext context, DealCubit cubit, int id) {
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
          onPressed: () {
            Navigator.pop(ctx);
            cubit.deleteSettlement(id);
          },
          child: Text(al.delete, style: const TextStyle(color: Colors.red)),
        ),
      ],
    ),
  );
}
