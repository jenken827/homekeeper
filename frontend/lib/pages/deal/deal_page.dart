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
      child: BlocBuilder<DealCubit, DealState>(
        builder: (context, state) {
          return Scaffold(
            appBar: AppBar(
              title: Text(state.activeGroup == null
                  ? al.dealTitle
                  : _groupTitle(al, state.activeGroup!)),
              leading: state.activeGroup == null
                  ? null
                  : IconButton(
                      icon: const Icon(Icons.arrow_back),
                      onPressed: () => context.read<DealCubit>().closeGroup(),
                    ),
              actions: [
                if (state.activeGroup != null)
                  TextButton.icon(
                    icon: const Icon(Icons.done_all, size: 18),
                    label: Text(al.dealMergeSettle),
                    onPressed: () =>
                        _showMergeSettlementDialog(context, state.activeGroup!),
                  ),
              ],
            ),
            body: _body(context, state, al),
            bottomNavigationBar: _bottomNav(context, al),
            floatingActionButton: FloatingActionButton(
              onPressed: () => _showEntryForm(context),
              child: const Icon(Icons.add),
            ),
          );
        },
      ),
    );
  }

  Widget _body(BuildContext context, DealState state, AppLocalizations al) {
    if (state.isLoading && !_hasContent(state)) {
      return const Center(child: CircularProgressIndicator());
    }
    return Column(
      children: [
        _SummaryCard(state: state),
        if (state.activeGroup == null) _FilterBar(state: state),
        Expanded(
          child: RefreshIndicator(
            onRefresh: () => state.activeGroup == null
                ? context.read<DealCubit>().load()
                : context.read<DealCubit>().openGroup(state.activeGroup!),
            child: state.activeGroup == null
                ? _groupList(context, state, al)
                : _entryList(context, state, al),
          ),
        ),
      ],
    );
  }

  bool _hasContent(DealState state) => state.activeGroup == null
      ? state.groups.isNotEmpty
      : state.entries.isNotEmpty;

  Widget _groupList(BuildContext context, DealState state, AppLocalizations al) {
    if (state.groups.isEmpty) {
      return ListView(children: [
        const SizedBox(height: 120),
        Center(child: Text(al.noData)),
      ]);
    }
    return ListView.builder(
      padding: const EdgeInsets.only(bottom: 80),
      itemCount: state.groups.length,
      itemBuilder: (context, index) => _GroupTile(group: state.groups[index]),
    );
  }

  Widget _entryList(BuildContext context, DealState state, AppLocalizations al) {
    if (state.entries.isEmpty) {
      return ListView(children: [
        const SizedBox(height: 120),
        Center(child: Text(al.noData)),
      ]);
    }
    return ListView.builder(
      padding: const EdgeInsets.only(bottom: 80),
      itemCount: state.entries.length,
      itemBuilder: (context, index) => _EntryTile(entry: state.entries[index]),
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
          // 默认只看未结清；已结清的要显式打开才出现
          chip(al.dealShowSettled, state.includeSettled,
              () => cubit.toggleIncludeSettled(!state.includeSettled)),
        ],
      ),
    );
  }
}

// ---------------- 分组（往来账户 + 方向 + 场景）----------------

class _GroupTile extends StatelessWidget {
  final DealEntryGroup group;

  const _GroupTile({required this.group});

  bool get _isReceivable => group.direction == DealDirection.RECEIVABLE;

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<DealCubit>();
    final count = group.count.toInt();
    final openCount = group.openCount.toInt();
    final remaining = group.totalRemaining.toInt();

    // 只有一条的分组直接按明细展示，不用点进去
    if (count == 1 && group.hasSingle()) {
      return _EntryTile(entry: group.single);
    }

    final name = group.hasAssetAccountName() && group.assetAccountName.isNotEmpty
        ? group.assetAccountName
        : _kindLabel(al, group.kind);
    final kindLabel = _groupKindLabel(al, group);
    final range = group.hasEarliestDate() && group.hasLatestDate()
        ? '${group.earliestDate} ~ ${group.latestDate}'
        : '';

    return ListTile(
      leading: Icon(
        _isReceivable ? Icons.call_received : Icons.call_made,
        color: _isReceivable ? Colors.green : Colors.deepOrange,
      ),
      title: Row(
        children: [
          Expanded(
            child: Text(name, overflow: TextOverflow.ellipsis),
          ),
          Text('¥${_fmt(remaining)}',
              style: const TextStyle(fontWeight: FontWeight.bold)),
        ],
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            [
              if (kindLabel.isNotEmpty) kindLabel,
              _isReceivable ? al.dealReceivable : al.dealPayable,
              al.dealGroupCount(count, openCount),
            ].join(' · '),
            style: const TextStyle(fontSize: 12),
          ),
          if (range.isNotEmpty)
            Text(range, style: const TextStyle(fontSize: 11, color: Colors.grey)),
        ],
      ),
      trailing: TextButton(
        style: TextButton.styleFrom(
          padding: EdgeInsets.zero,
          minimumSize: const Size(0, 28),
        ),
        onPressed: () => _showMergeSettlementDialog(context, group),
        child: Text(al.dealMergeSettle),
      ),
      onTap: () => cubit.openGroup(group),
    );
  }
}

String _groupTitle(AppLocalizations al, DealEntryGroup group) {
  final name = group.hasAssetAccountName() && group.assetAccountName.isNotEmpty
      ? group.assetAccountName
      : _kindLabel(al, group.kind);
  final kindLabel = _groupKindLabel(al, group);
  return kindLabel.isEmpty ? name : '$name · $kindLabel';
}

/// 组内只有一种场景时显示场景名；混合场景（服务端 kind 未回填）返回空串
String _groupKindLabel(AppLocalizations al, DealEntryGroup group) {
  if (!group.hasKind() || group.kind == DealKind.DEAL_KIND_UNSPECIFIED) {
    return '';
  }
  return _kindLabel(al, group.kind);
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
              onPressed: () => _showEntrySettlementDialog(context, entry),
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
        // 已核销的事项：删除会先解绑核销，再自动重跑受影响结算单的 FIFO
        content: Text(entry.allocated.toInt() > 0
            ? '${al.dealDeleteEntryHint}\n\n${al.dealDeleteEntrySettledHint}'
            : al.dealDeleteEntryHint),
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

/// 已核销事项的只读提示：显示钱从哪个账户来、冲抵了哪个往来账户
///
/// 事项表单里的「往来账户」是这本账挂在哪，不是核销的资金账户，
/// 两者很容易混淆（曾出现「信用卡自己核销自己」的误判）。
class _SettledInfo extends StatelessWidget {
  final int entryId;

  const _SettledInfo({required this.entryId});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final repo = context.read<ServerRepository>();
    return FutureBuilder(
      future: repo.dealSettlementList(entryId: entryId),
      builder: (ctx, snapshot) {
        final list = snapshot.data?.data?.list ?? const [];
        if (list.isEmpty) {
          return const SizedBox.shrink();
        }
        return Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            for (final s in list)
              Padding(
                padding: const EdgeInsets.only(bottom: 2),
                child: Text(
                  '${al.dealSettledHint}：'
                  '${s.hasAssetAccountName() ? s.assetAccountName : ''}'
                  '${s.hasTransferAccountName() ? ' → ${s.transferAccountName}' : ''}'
                  ' · ¥${_fmt(s.amount.toInt())} · ${s.recordDate}',
                  style: const TextStyle(fontSize: 11, color: Colors.grey),
                ),
              ),
          ],
        );
      },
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
  // 已被结算核销（有核销明细）的事项：往来账户锁定
  final settled = entry != null && entry.allocated.toInt() > 0;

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
                    decoration: InputDecoration(labelText: al.dealEntryAccount),
                    items: accounts
                        .map((a) => DropdownMenuItem<int>(
                              value: a.id.toInt(),
                              child: Text(a.name),
                            ))
                        .toList(),
                    // 已核销的事项不能换往来账户：结算单记的是「冲抵哪个往来账户」，
                    // 换了会让核销关系挂到另一本账上
                    onChanged: settled
                        ? null
                        : (v) => setDialogState(() => accountId = v),
                  ),
                  if (settled) ...[
                    const SizedBox(height: 4),
                    Text(
                      al.dealSettledAccountLocked,
                      style: const TextStyle(fontSize: 11, color: Colors.grey),
                    ),
                    const SizedBox(height: 8),
                    _SettledInfo(entryId: entry.id.toInt()),
                  ],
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

/// 单笔结算：只核销这一条事项
///
/// 以前这里打开的是「合并结算」弹窗（列出同方向所有未结清事项并按 FIFO 预填），
/// 于是「点某笔结算」经常把钱填到了别的（更早的）账上——入口语义丢失。
void _showEntrySettlementDialog(BuildContext context, DealEntryItem entry) {
  _showSettlementDialog(context,
      direction: entry.direction,
      scopeEntry: entry,
      defaultAmount: entry.remaining.toInt(),
      scopeAccountId: entry.hasAssetAccountId() ? entry.assetAccountId.toInt() : null,
      title: AppLocalizations.of(context)!.dealSettlementTitle);
}

/// 合并结算：一次资金流动冲抵某个往来账户在指定周期内的多笔事项
///
/// 信用卡还款就靠它：输入账单金额即可，自动按发生日期从早到晚核销，
/// 不需要逐条勾选（一个月上百笔根本点不过来）。
void _showMergeSettlementDialog(BuildContext context, DealEntryGroup group) {
  _showSettlementDialog(context,
      direction: group.direction,
      scopeAccountId: group.assetAccountId.toInt(),
      defaultAmount: group.totalRemaining.toInt(),
      dateFrom: group.hasEarliestDate() ? group.earliestDate : null,
      dateTo: group.hasLatestDate() ? group.latestDate : null,
      title: '${_groupTitle(AppLocalizations.of(context)!, group)} · '
          '${AppLocalizations.of(context)!.dealMergeSettle}');
}

/// 结算弹窗（单笔 / 合并共用）
///
/// [scopeEntry] 非空 = 单笔结算；否则按 [scopeAccountId] + [dateFrom]~[dateTo] 圈定范围。
void _showSettlementDialog(
  BuildContext context, {
  required DealDirection direction,
  required int defaultAmount,
  required String title,
  DealEntryItem? scopeEntry,
  int? scopeAccountId,
  String? dateFrom,
  String? dateTo,
}) {
  final al = AppLocalizations.of(context)!;
  final cubit = context.read<DealCubit>();
  final repo = context.read<ServerRepository>();
  final isReceivable = direction == DealDirection.RECEIVABLE;
  final single = scopeEntry != null;

  showDialog(
    context: context,
    builder: (ctx) => FutureBuilder<_SettleDialogData>(
      future: _loadSettleData(
        repo,
        single: single,
        direction: direction,
        accountId: scopeAccountId,
        dateFrom: dateFrom,
        dateTo: dateTo,
      ),
      builder: (ctx, snapshot) {
        if (!snapshot.hasData) {
          return const AlertDialog(
            content: SizedBox(
                height: 80,
                child: Center(child: CircularProgressIndicator())),
          );
        }
        final accounts = snapshot.data!.accounts;
        final categories = snapshot.data!.categories;
        final open = snapshot.data!.open;

        final amountCtrl =
            TextEditingController(text: _fmt(defaultAmount));
        final feeCtrl = TextEditingController(text: '0');
        var recordDate = _todayStr();
        var autoFifo = true;
        // 自动生成的本金/利息交易挂哪个分类；不选就是「未指定」
        int? categoryId;
        final allocated = <int, int>{for (final e in open) e.id.toInt(): 0};

        // 先用后付账户的还款走转账式结算
        int? transferAccountId;
        if (scopeAccountId != null) {
          final acc = accounts
              .where((a) => a.id.toInt() == scopeAccountId)
              .firstOrNull;
          if (acc != null && acc.accountType == AccountType.DEAL) {
            transferAccountId = acc.id.toInt();
          }
        }

        // 资金账户不能就是被冲抵的那个往来账户（「自己核销自己」没有意义），
        // 所以从候选里排掉它，默认值也从中取。
        final settleOptions = accounts
            .where((a) => a.id.toInt() != transferAccountId)
            .toList();
        var settleAccountId =
            settleOptions.isNotEmpty ? settleOptions.first.id.toInt() : null;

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

        return StatefulBuilder(
          builder: (ctx, setDialogState) {
            final total = _parseAmount(amountCtrl.text) ?? 0;
            final fee = _parseAmount(feeCtrl.text) ?? 0;
            final allocSum = allocated.values.fold<int>(0, (a, b) => a + b);
            final canSubmit = total > 0 &&
                settleAccountId != null &&
                (autoFifo || allocSum + fee == total);

            return AlertDialog(
              title: Text(title),
              content: SizedBox(
                width: 420,
                child: SingleChildScrollView(
                  child: Column(
                    mainAxisSize: MainAxisSize.min,
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${isReceivable ? al.dealReceivable : al.dealPayable} · '
                        '${single ? (scopeEntry.counterparty.isNotEmpty ? scopeEntry.counterparty : _kindLabel(al, scopeEntry.kind)) : al.dealMergeSettle}',
                        style: const TextStyle(fontWeight: FontWeight.bold),
                      ),
                      if (single)
                        Padding(
                          padding: const EdgeInsets.only(top: 4),
                          child: Text(
                            '${scopeEntry.recordDate} · ${al.dealRemaining} ¥${_fmt(scopeEntry.remaining.toInt())}',
                            style: const TextStyle(
                                fontSize: 12, color: Colors.grey),
                          ),
                        ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: amountCtrl,
                        keyboardType: const TextInputType.numberWithOptions(
                            decimal: true),
                        decoration: InputDecoration(
                          labelText: al.dealSettlementAmount,
                          prefixText: '¥ ',
                        ),
                        onChanged: (_) => setDialogState(() {
                          if (!single && !autoFifo) {
                            fifoPrefill(_parseAmount(amountCtrl.text) ?? 0);
                          }
                        }),
                      ),
                      const SizedBox(height: 12),
                      TextField(
                        controller: feeCtrl,
                        keyboardType: const TextInputType.numberWithOptions(
                            decimal: true),
                        decoration: InputDecoration(
                          labelText: al.dealSettlementFee,
                          prefixText: '¥ ',
                        ),
                        onChanged: (_) => setDialogState(() {}),
                      ),
                      const SizedBox(height: 12),
                      DropdownButtonFormField<int?>(
                        initialValue: categoryId,
                        decoration: InputDecoration(
                          labelText: al.dealSettlementCategory,
                          helperText: al.dealSettlementCategoryHint,
                          helperMaxLines: 2,
                        ),
                        items: [
                          DropdownMenuItem<int?>(
                              value: null, child: Text(al.transactionUnspecified)),
                          ...categories.map((c) => DropdownMenuItem<int?>(
                                value: c.id.toInt(),
                                child: Text(c.name),
                              )),
                        ],
                        onChanged: (v) =>
                            setDialogState(() => categoryId = v),
                      ),
                      const SizedBox(height: 12),
                      DropdownButtonFormField<int>(
                        initialValue: settleAccountId,
                        decoration:
                            InputDecoration(labelText: al.dealSettleAccount),
                        items: settleOptions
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
                        trailing:
                            const Icon(Icons.calendar_today, size: 18),
                        onTap: () async {
                          final picked = await _pickDate(ctx, recordDate);
                          if (picked != null) {
                            setDialogState(() => recordDate = picked);
                          }
                        },
                      ),
                      if (!single) ...[
                        const Divider(),
                        SegmentedButton<bool>(
                          segments: [
                            ButtonSegment(
                                value: true,
                                label: Text(al.dealAutoFifo,
                                    style: const TextStyle(fontSize: 12))),
                            ButtonSegment(
                                value: false,
                                label: Text(al.dealManualAllocate,
                                    style: const TextStyle(fontSize: 12))),
                          ],
                          selected: {autoFifo},
                          onSelectionChanged: (sel) => setDialogState(() {
                            autoFifo = sel.first;
                            if (autoFifo) {
                              for (final k in allocated.keys) {
                                allocated[k] = 0;
                              }
                            } else {
                              fifoPrefill(_parseAmount(amountCtrl.text) ?? 0);
                            }
                          }),
                        ),
                        const SizedBox(height: 6),
                        Text(
                          autoFifo ? al.dealAutoFifoHint : al.dealManualAllocate,
                          style: const TextStyle(
                              fontSize: 11, color: Colors.grey),
                        ),
                      ],
                      if (!single && !autoFifo) ...[
                        const Divider(),
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          children: [
                            Text('${al.dealSettlementDetail} (${open.length})',
                                style: const TextStyle(
                                    fontSize: 12, color: Colors.grey)),
                            TextButton(
                              onPressed: () => setDialogState(() {
                                for (final e in open) {
                                  allocated[e.id.toInt()] = e.remaining.toInt();
                                }
                                final sum = allocated.values
                                    .fold<int>(0, (a, b) => a + b);
                                amountCtrl.text = _fmt(sum + fee);
                              }),
                              child: Text(al.dealAllocateAll),
                            ),
                          ],
                        ),
                        ...open.map((e) {
                          final id = e.id.toInt();
                          return Padding(
                            padding: const EdgeInsets.symmetric(vertical: 4),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Column(
                                    crossAxisAlignment:
                                        CrossAxisAlignment.start,
                                    children: [
                                      Text(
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
                                    initialValue: allocated[id] == 0
                                        ? ''
                                        : _fmt(allocated[id]!),
                                    keyboardType:
                                        const TextInputType.numberWithOptions(
                                            decimal: true),
                                    decoration: const InputDecoration(
                                        isDense: true, prefixText: '¥ '),
                                    onChanged: (v) => setDialogState(() {
                                      allocated[id] = _parseAmount(v) ?? 0;
                                    }),
                                  ),
                                ),
                              ],
                            ),
                          );
                        }),
                      ],
                      const SizedBox(height: 8),
                      if (!autoFifo || single)
                        Row(
                          mainAxisAlignment: MainAxisAlignment.spaceBetween,
                          children: [
                            Text('${al.dealAllocated} ¥${_fmt(allocSum)}',
                                style: const TextStyle(fontSize: 12)),
                            Text(
                              '${al.dealUnallocated} ¥${_fmt(total - allocSum - fee)}',
                              style: TextStyle(
                                fontSize: 12,
                                color: total - allocSum - fee == 0
                                    ? Colors.green
                                    : Colors.red,
                              ),
                            ),
                          ],
                        )
                      else
                        Text(al.dealAutoFifoHint,
                            style: const TextStyle(
                                fontSize: 12, color: Colors.grey)),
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
                          final allocations = autoFifo
                              ? <DealAllocationInput>[]
                              : allocated.entries
                                  .where((e) => e.value > 0)
                                  .map((e) => DealAllocationInput(
                                        entryId: e.key,
                                        amount: Int64(e.value),
                                      ))
                                  .toList();
                          final scope = DealSettleScope(
                            entryId: single ? scopeEntry.id.toInt() : null,
                            assetAccountId: single ? null : scopeAccountId,
                            dateFrom: single ? null : dateFrom,
                            dateTo: single ? null : dateTo,
                          );
                          cubit.createSettlement(
                            direction: direction,
                            amount: total,
                            assetAccountId: settleAccountId!,
                            allocations: allocations,
                            fee: fee,
                            transferAccountId: transferAccountId,
                            recordDate: recordDate,
                            autoFifo: autoFifo,
                            scope: scope,
                            categoryId: categoryId,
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
                      // 已核销合计 = Σ冲抵本金 + Σ减免；与「结算金额 − 利息」不符说明有未匹配
                      final matched = s.allocations.fold<int>(
                        0,
                        (sum, a) =>
                            sum + a.amount.toInt() + a.writeOff.toInt(),
                      );
                      final unmatched =
                          s.amount.toInt() - s.fee.toInt() - matched;
                      return ListTile(
                        dense: true,
                        title: Text(
                            '¥${_fmt(s.amount.toInt())} · ${s.recordDate}'),
                        subtitle: Column(
                          crossAxisAlignment: CrossAxisAlignment.start,
                          children: [
                            Text(
                              '${s.hasAssetAccountName() ? s.assetAccountName : ''}'
                              '${s.hasDealAccountName() ? ' → ${s.dealAccountName}' : ''}'
                              '${s.fee.toInt() > 0 ? ' · ${al.dealFee} ¥${_fmt(s.fee.toInt())}' : ''}',
                            ),
                            if (unmatched != 0)
                              Text(
                                '${al.dealAllocated} ¥${_fmt(matched)} · '
                                '${al.dealUnallocated} ¥${_fmt(unmatched)}',
                                style: const TextStyle(
                                    fontSize: 11, color: Colors.red),
                              ),
                          ],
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

// ---------------- 结算弹窗的数据加载 ----------------

/// 结算弹窗需要的数据（账户列表 + 分类 + 可选的手动核销明细）
class _SettleDialogData {
  final List<AssetAccount> accounts;
  final List<Category> categories;
  final List<DealEntryItem> open;

  _SettleDialogData(this.accounts, this.categories, this.open);
}

/// 单笔结算不拉明细列表（省一次请求）；合并结算才拉，按发生日期升序
Future<_SettleDialogData> _loadSettleData(
  ServerRepository repo, {
  required bool single,
  DealDirection? direction,
  int? accountId,
  String? dateFrom,
  String? dateTo,
}) async {
  final accRes = await repo.assetAccountList();
  final accounts = accRes.data?.list ?? const <AssetAccount>[];
  final catRes = await repo.categoryList();
  final categories = catRes.data?.list ?? const <Category>[];
  if (single) {
    return _SettleDialogData(accounts, categories, const []);
  }
  final res = await repo.dealEntryList(
    direction: direction,
    assetAccountId: accountId,
    dateFrom: dateFrom,
    dateTo: dateTo,
    pageSize: 200,
  );
  final open = (res.data?.list ?? const <DealEntryItem>[])
      .where((e) => e.remaining.toInt() > 0)
      .toList()
    ..sort((a, b) => a.recordDate.compareTo(b.recordDate));
  return _SettleDialogData(accounts, categories, open);
}
