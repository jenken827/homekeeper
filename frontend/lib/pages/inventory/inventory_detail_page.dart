import 'dart:typed_data';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/group_cubit.dart';
import 'package:homekeeper/blocs/inventory_detail_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:image_picker/image_picker.dart';
import 'package:homekeeper/widgets/attachment_image.dart';
import 'package:homekeeper/proto/native/attachment_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';
import 'package:homekeeper/utils/inventory_display.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/inventory_dialogs.dart';

/// 物品详情：档案、批次（含借出/丢弃状态）、最近流水，以及所有写操作
class InventoryDetailPage extends StatelessWidget {
  final int itemId;

  const InventoryDetailPage({super.key, required this.itemId});

  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider(
          create: (_) => InventoryDetailCubit(
            context.read<ServerRepository>(),
            itemId,
          )..load(),
        ),
        // 共享给哪个群组要现查：详情页是从列表 push 出来的，拿不到列表页的 GroupCubit
        BlocProvider(
          create: (_) => GroupCubit(context.read<ServerRepository>())..load(),
        ),
      ],
      child: const _InventoryDetailView(),
    );
  }
}

class _InventoryDetailView extends StatelessWidget {
  const _InventoryDetailView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<InventoryDetailCubit, InventoryDetailState>(
      listenWhen: (prev, curr) =>
          curr.error != prev.error || curr.notice != prev.notice,
      listener: (context, state) {
        final text = state.error ?? state.notice;
        if (text == null || text.isEmpty) {
          return;
        }
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(text),
            backgroundColor: state.error != null ? Colors.red : null,
          ),
        );
      },
      child: BlocBuilder<InventoryDetailCubit, InventoryDetailState>(
        builder: (context, state) {
          final item = state.item;
          return Scaffold(
            appBar: AppBar(
              title: Text(item?.name ?? al.inventoryTitle),
              actions: [
                if (item != null && item.canManage)
                  IconButton(
                    icon: const Icon(Icons.edit),
                    tooltip: al.inventoryEdit,
                    onPressed: () => _editItem(context, item),
                  ),
                if (item != null && item.canManage)
                  IconButton(
                    icon: const Icon(Icons.delete_outline),
                    tooltip: al.delete,
                    onPressed: () => _confirmDelete(context, item),
                  ),
              ],
            ),
            body: state.isLoading && item == null
                ? const Center(child: CircularProgressIndicator())
                : RefreshIndicator(
                    onRefresh: () => context.read<InventoryDetailCubit>().load(),
                    child: ListView(
                      padding: const EdgeInsets.fromLTRB(16, 16, 16, 96),
                      children: [
                        if (item != null) _HeaderCard(item: item),
                        if (item != null && !item.canWrite)
                          Card(
                            margin: const EdgeInsets.only(top: 12),
                            child: ListTile(
                              leading: const Icon(Icons.lock_outline),
                              title: Text(al.groupReadOnly),
                              subtitle: Text(al.onlyCreatorCanEdit),
                            ),
                          ),
                        if (item != null && item.canManage)
                          _ShareCard(item: item),
                        const SizedBox(height: 12),
                        _AttachmentStrip(
                          attachments: state.attachments,
                          itemId: item?.id.toInt() ?? 0,
                        ),
                        const SizedBox(height: 12),
                        _ActionBar(item: item, state: state),
                        const SizedBox(height: 20),
                        _SectionTitle(text: al.inventoryLots),
                        if (state.lots.isEmpty)
                          Text(al.inventoryNoLots)
                        else
                          ...state.lots.map((lot) => _LotTile(lot: lot)),
                        const SizedBox(height: 20),
                        _SectionTitle(text: al.inventoryLedger),
                        if (state.ledger.isEmpty)
                          Text(al.inventoryNoLedger)
                        else
                          ...state.ledger.take(20).map((e) => _LedgerTile(e: e)),
                      ],
                    ),
                  ),
            floatingActionButton: AiFloatingActionButton(
              heroTag: 'ai-fab-inventory-detail',
              onReturn: () => context.read<InventoryDetailCubit>().load(),
            ),
          );
        },
      ),
    );
  }

  Future<void> _editItem(BuildContext context, InventoryItemView item) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<InventoryDetailCubit>();
    final name = await promptText(
      context,
      title: al.inventoryEdit,
      initial: item.name,
    );
    if (name == null || name.isEmpty) {
      return;
    }
    await cubit.updateItem(
      name: name,
      baseUnit: item.baseUnit,
      categoryPath: item.categoryPath,
      defaultLocation: item.defaultLocation,
      aliases: item.aliases,
    );
  }

  Future<void> _confirmDelete(
    BuildContext context,
    InventoryItemView item,
  ) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<InventoryDetailCubit>();
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.delete),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${al.delete} "${item.name}"?'),
            const SizedBox(height: 8),
            Text(
              al.inventoryDeleteHint,
              style: Theme.of(ctx).textTheme.bodySmall,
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
            child: Text(al.delete, style: const TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      await cubit.deleteItem();
      if (context.mounted) {
        context.pop();
      }
    }
  }
}

/// 顶部卡片：余量 + 位置 + 到期
class _HeaderCard extends StatelessWidget {
  final InventoryItemView item;

  const _HeaderCard({required this.item});

  @override
  Widget build(BuildContext context) {
    final hasExpiry = item.soonestExpiry.isNotEmpty;
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              crossAxisAlignment: CrossAxisAlignment.end,
              children: [
                Text(
                  inventoryQty(item.qty),
                  style: const TextStyle(
                    fontSize: 34,
                    fontWeight: FontWeight.bold,
                  ),
                ),
                const SizedBox(width: 6),
                Padding(
                  padding: const EdgeInsets.only(bottom: 6),
                  child: Text(item.baseUnit),
                ),
                if (item.groupId.toInt() != 0) ...[
                  const SizedBox(width: 6),
                  Chip(
                    label: Text(AppLocalizations.of(context)!.sharedBadge),
                    visualDensity: VisualDensity.compact,
                  ),
                ],
                const Spacer(),
                if (item.zero)
                  Chip(
                    label: Text(AppLocalizations.of(context)!.inventoryFilterZero),
                    visualDensity: VisualDensity.compact,
                  ),
              ],
            ),
            const SizedBox(height: 8),
            // 没有分类也要显示「未分类」：空着会让人以为界面坏了
            _MetaRow(
              icon: Icons.category_outlined,
              text: inventoryCategoryLabel(context, item.categoryPath),
            ),
            if (item.defaultLocation.isNotEmpty)
              _MetaRow(
                icon: Icons.place_outlined,
                text: inventoryLocationLabel(context, item.defaultLocation),
              ),
            if (hasExpiry)
              _MetaRow(
                icon: Icons.event_outlined,
                text:
                    '${item.soonestExpiry}（${expiryLabel(context, item.expiresInDays, hasExpiry: true)}）',
                color: expiryColor(item.expiresInDays, hasExpiry: true),
              ),
            _MetaRow(
              icon: Icons.inventory_2_outlined,
              text: '${item.lotCount} ${AppLocalizations.of(context)!.inventoryLotCount}',
            ),
            if (item.groupId.toInt() != 0 && item.ownerName.isNotEmpty)
              _MetaRow(
                icon: Icons.groups,
                text:
                    '${AppLocalizations.of(context)!.groupOwner}：${item.ownerName}',
              ),
          ],
        ),
      ),
    );
  }
}

class _MetaRow extends StatelessWidget {
  final IconData icon;
  final String text;
  final Color? color;

  const _MetaRow({required this.icon, required this.text, this.color});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Row(
        children: [
          Icon(icon, size: 16, color: color ?? Colors.grey),
          const SizedBox(width: 8),
          Expanded(
            child: Text(text, style: TextStyle(fontSize: 13, color: color)),
          ),
        ],
      ),
    );
  }
}

/// 归属：私有 / 共享到哪个群组
///
/// 点一下弹出选择面板（我的 / 各个群组），选完才发请求——用户可能加入了多个群组，
/// 必须让他明确挑一个；只有恰好一个群组时也要把名字显示出来，别让人猜。
class _ShareCard extends StatelessWidget {
  final InventoryItemView item;

  const _ShareCard({required this.item});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final groupState = context.watch<GroupCubit>().state;
    final currentId = item.groupId.toInt();
    final currentName = _groupNameOf(groupState.groups, currentId);
    final subtitle = currentId == 0
        ? al.sharePrivateOnly
        : '${al.shareToGroup}：$currentName';
    return Card(
      margin: const EdgeInsets.only(top: 12),
      child: ListTile(
        leading: const Icon(Icons.groups_outlined),
        title: Text(al.shareWithGroup),
        subtitle: Text(subtitle),
        trailing: const Icon(Icons.chevron_right),
        onTap: () => _pickScope(context),
      ),
    );
  }

  String _groupNameOf(List<GroupView> groups, int id) {
    for (final g in groups) {
      if (g.id == id) return g.name;
    }
    return '群组 #$id';
  }

  Future<void> _pickScope(BuildContext context) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<InventoryDetailCubit>();
    final groups = context.read<GroupCubit>().state.groups;
    final current = item.groupId.toInt();

    final choice = await showModalBottomSheet<int>(
      context: context,
      showDragHandle: true,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: [
            Padding(
              padding: const EdgeInsets.fromLTRB(20, 0, 20, 8),
              child: Text(
                al.shareToGroup,
                style: Theme.of(ctx).textTheme.titleMedium,
              ),
            ),
            ListTile(
              leading: const Icon(Icons.person_outline),
              title: Text(al.scopePrivate),
              subtitle: Text(al.sharePrivateOnly),
              trailing: current == 0 ? const Icon(Icons.check) : null,
              onTap: () => Navigator.pop(ctx, 0),
            ),
            for (final g in groups)
              _groupTile(ctx, g, current),
            if (groups.isEmpty)
              Padding(
                padding: const EdgeInsets.fromLTRB(20, 8, 20, 20),
                child: Text(al.groupNoneYet),
              ),
          ],
        ),
      ),
    );
    if (choice == null || choice == current) return;
    await cubit.updateScope(
      choice == 0 ? DataScope.DATA_SCOPE_PRIVATE : DataScope.DATA_SCOPE_GROUP,
      groupId: choice == 0 ? null : choice,
    );
  }

  Widget _groupTile(BuildContext ctx, GroupView g, int current) {
    final al = AppLocalizations.of(ctx)!;
    final canWrite = g.myRole == GroupRole.GROUP_ROLE_OWNER ||
        g.myPermission == GroupPermission.GROUP_PERMISSION_WRITE;
    final subtitle = canWrite ? al.groupReadWrite : al.groupReadOnly;
    return ListTile(
      leading: const Icon(Icons.groups),
      title: Text(g.name, overflow: TextOverflow.ellipsis),
      subtitle: Text(subtitle),
      trailing: current == g.id ? const Icon(Icons.check) : null,
      enabled: canWrite,
      onTap: canWrite ? () => Navigator.pop(ctx, g.id) : null,
    );
  }
}

/// 常用动作：消耗 / 用完 / 盘点 / 借出 / 归还 / 丢弃 / 换位置 / 设到期日
class _ActionBar extends StatelessWidget {
  final InventoryItemView? item;
  final InventoryDetailState state;

  const _ActionBar({required this.item, required this.state});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final current = item;
    if (current == null) {
      return const SizedBox.shrink();
    }
    final cubit = context.read<InventoryDetailCubit>();
    if (!current.canWrite) {
      return const SizedBox.shrink();
    }

    return Wrap(
      spacing: 8,
      runSpacing: 8,
      children: [
        _action(Icons.remove_circle_outline, al.inventoryConsume, () async {
          final qty = await promptNumber(
            context,
            title: al.inventoryConsume,
            initial: '1',
          );
          if (qty != null && qty > 0) {
            await cubit.consume(qty: qty);
          }
        }),
        _action(Icons.delete_sweep_outlined, al.inventoryConsumeAll, () async {
          final ok = await _confirm(context, al.inventoryConsumeAll);
          if (ok) {
            await cubit.consume(all: true);
          }
        }),
        _action(Icons.fact_check_outlined, al.inventoryAdjust, () async {
          final qty = await promptNumber(
            context,
            title: al.inventoryActualQty,
            initial: inventoryQty(item!.qty),
          );
          if (qty != null) {
            await cubit.adjust(qty);
          }
        }),
        _action(Icons.handshake_outlined, al.inventoryLend, () async {
          final note = await promptText(
            context,
            title: al.inventoryLend,
            hint: al.inventoryNoteLendHint,
          );
          if (note != null) {
            await cubit.setLotState('lent', note: note);
          }
        }),
        _action(Icons.assignment_return_outlined, al.inventoryReturn, () async {
          await cubit.setLotState('active');
        }),
        _action(Icons.delete_outline, al.inventoryDiscard, () async {
          final note = await promptText(
            context,
            title: al.inventoryDiscard,
            hint: al.inventoryNote,
          );
          if (note != null) {
            await cubit.setLotState('discarded', note: note);
          }
        }),
        _action(Icons.moving_outlined, al.inventoryMove, () async {
          final location = await pickOrInput(
            context,
            title: al.inventoryMove,
            label: al.inventoryLocation,
            options: state.locations,
            initial: item!.defaultLocation,
          );
          if (location != null && location.isNotEmpty) {
            await cubit.move(location);
          }
        }),
        _action(Icons.event_outlined, al.inventorySetExpiry, () async {
          final date = await pickDate(
            context,
            initial: item!.soonestExpiry,
          );
          if (date != null) {
            await cubit.setExpiry(date);
          }
        }),
      ],
    );
  }

  Widget _action(IconData icon, String label, VoidCallback onPressed) {
    return OutlinedButton.icon(
      onPressed: onPressed,
      icon: Icon(icon, size: 18),
      label: Text(label),
    );
  }

  Future<bool> _confirm(BuildContext context, String title) async {
    final al = AppLocalizations.of(context)!;
    final result = await showDialog<bool>(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(title),
        content: Text(al.inventoryConsumeAllConfirm),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx, false),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () => Navigator.pop(ctx, true),
            child: Text(al.confirm),
          ),
        ],
      ),
    );
    return result == true;
  }
}

/// 一个批次
class _LotTile extends StatelessWidget {
  final InventoryLotView lot;

  const _LotTile({required this.lot});

  @override
  Widget build(BuildContext context) {
    final hasExpiry = lot.expiresAt.isNotEmpty;
    final status = lot.status.isEmpty ? 'active' : lot.status;

    return Card(
      margin: const EdgeInsets.only(top: 8),
      child: ListTile(
        dense: true,
        title: Row(
          children: [
            Text('${inventoryQty(lot.qty)} ${lot.unit}'),
            const SizedBox(width: 8),
            Container(
              padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
              decoration: BoxDecoration(
                color: lotStatusColor(status).withValues(alpha: 0.12),
                borderRadius: BorderRadius.circular(6),
              ),
              child: Text(
                lotStatusLabel(context, status),
                style: TextStyle(fontSize: 11, color: lotStatusColor(status)),
              ),
            ),
          ],
        ),
        subtitle: Text(
          [
            if (lot.locationPath.isNotEmpty)
              inventoryLocationLabel(context, lot.locationPath),
            if (hasExpiry)
              expiryLabel(context, lot.expiresInDays, hasExpiry: true),
            if (lot.acquiredAt.isNotEmpty) lot.acquiredAt,
            if (lot.note.isNotEmpty) lot.note,
          ].join(' · '),
          maxLines: 2,
          overflow: TextOverflow.ellipsis,
        ),
        trailing: PopupMenuButton<String>(
          tooltip: AppLocalizations.of(context)!.edit,
          onSelected: (value) => _onLotAction(context, value),
          itemBuilder: (ctx) {
            final al = AppLocalizations.of(ctx)!;
            return [
              PopupMenuItem(value: 'lent', child: Text(al.inventoryLend)),
              PopupMenuItem(value: 'active', child: Text(al.inventoryReturn)),
              PopupMenuItem(value: 'discarded', child: Text(al.inventoryDiscard)),
              PopupMenuItem(value: 'donated', child: Text(al.inventoryDonate)),
              PopupMenuItem(value: 'expiry', child: Text(al.inventorySetExpiry)),
              PopupMenuItem(value: 'move', child: Text(al.inventoryMove)),
            ];
          },
        ),
      ),
    );
  }

  Future<void> _onLotAction(BuildContext context, String action) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<InventoryDetailCubit>();
    final lotId = lot.id.toInt();

    if (action == 'expiry') {
      final date = await pickDate(context, initial: lot.expiresAt);
      if (date != null) {
        await cubit.setExpiry(date, lotId: lotId);
      }
      return;
    }
    if (action == 'move') {
      final location = await pickOrInput(
        context,
        title: al.inventoryMove,
        label: al.inventoryLocation,
        options: cubit.state.locations,
        initial: lot.locationPath,
      );
      if (location != null && location.isNotEmpty) {
        await cubit.move(location, lotId: lotId);
      }
      return;
    }
    String? note;
    if (action == 'lent' || action == 'discarded') {
      note = await promptText(
        context,
        title: action == 'lent' ? al.inventoryLend : al.inventoryDiscard,
        hint: action == 'lent' ? al.inventoryNoteLendHint : al.inventoryNote,
      );
      if (note == null) {
        return;
      }
    }
    await cubit.setLotState(action, lotId: lotId, note: note);
  }
}

class _LedgerTile extends StatelessWidget {
  final InventoryLedgerView e;

  const _LedgerTile({required this.e});

  @override
  Widget build(BuildContext context) {
    final positive = e.delta > 0;
    return ListTile(
      dense: true,
      leading: Icon(
        positive ? Icons.add_circle_outline : Icons.remove_circle_outline,
        color: positive ? Colors.green : Colors.red,
        size: 20,
      ),
      title: Text(ledgerActionLabel(context, e.action)),
      subtitle: Text(e.occurredAt),
      trailing: Text(
        '${positive ? '+' : ''}${inventoryQty(e.delta)} ${e.unit}',
        style: TextStyle(color: positive ? Colors.green : Colors.red),
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  final String text;

  const _SectionTitle({required this.text});

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 4),
      child: Text(
        text,
        style: const TextStyle(fontSize: 16, fontWeight: FontWeight.bold),
      ),
    );
  }
}

/// 物品图片（小票 / 实物照）
class _AttachmentStrip extends StatelessWidget {
  final List<AttachmentView> attachments;
  final int itemId;

  const _AttachmentStrip({required this.attachments, required this.itemId});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    // 没有图时也占一行：否则用户没地方点「加图」
    return SizedBox(
      height: 112,
      child: ListView(
        scrollDirection: Axis.horizontal,
        children: [
          for (final attachment in attachments) ...[
            AttachmentImage(
              id: attachment.id,
              width: 112,
              height: 112,
            ),
            const SizedBox(width: 8),
          ],
          _AddPhotoTile(itemId: itemId, label: al.inventoryAddPhoto),
        ],
      ),
    );
  }
}

/// 「加图」按钮：给已有物品补一张照片（AI 没挂上时的兜底）
class _AddPhotoTile extends StatefulWidget {
  final int itemId;
  final String label;

  const _AddPhotoTile({required this.itemId, required this.label});

  @override
  State<_AddPhotoTile> createState() => _AddPhotoTileState();
}

class _AddPhotoTileState extends State<_AddPhotoTile> {
  /// 刚拍/刚选到的字节：上传还没回来就先显示本地这张，
  /// 否则要等「上传 → PFM 同步 → 再下载回来」一整圈，用户对着空白等好几秒。
  Uint8List? _pending;

  @override
  Widget build(BuildContext context) {
    final pending = _pending;
    if (pending != null) {
      return Stack(
        children: [
          AttachmentImage(
            id: 0,
            bytes: pending,
            width: 112,
            height: 112,
            tappable: false,
          ),
          const Positioned.fill(
            child: ColoredBox(
              color: Colors.black26,
              child: Center(
                child: SizedBox(
                  width: 20,
                  height: 20,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    valueColor: AlwaysStoppedAnimation(Colors.white),
                  ),
                ),
              ),
            ),
          ),
        ],
      );
    }

    return InkWell(
      borderRadius: BorderRadius.circular(8),
      onTap: widget.itemId == 0 ? null : _addPhoto,
      child: Container(
        width: 112,
        height: 112,
        decoration: BoxDecoration(
          borderRadius: BorderRadius.circular(8),
          border: Border.all(color: Theme.of(context).dividerColor),
        ),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: [
            const Icon(Icons.add_a_photo_outlined, size: 24),
            const SizedBox(height: 6),
            Text(widget.label, style: Theme.of(context).textTheme.bodySmall),
          ],
        ),
      ),
    );
  }

  Future<void> _addPhoto() async {
    final al = AppLocalizations.of(context)!;
    final messenger = ScaffoldMessenger.of(context);
    final cubit = context.read<InventoryDetailCubit>();
    final repo = context.read<ServerRepository>();

    final source = await showModalBottomSheet<ImageSource>(
      context: context,
      builder: (ctx) => SafeArea(
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            ListTile(
              leading: const Icon(Icons.photo_camera_outlined),
              title: Text(al.aiCamera),
              onTap: () => Navigator.pop(ctx, ImageSource.camera),
            ),
            ListTile(
              leading: const Icon(Icons.photo_library_outlined),
              title: Text(al.aiGallery),
              onTap: () => Navigator.pop(ctx, ImageSource.gallery),
            ),
          ],
        ),
      ),
    );
    if (source == null) return;

    try {
      // 上传原图：客户端不再压缩，PFM 侧按内容 hash 与相册备份去重。
      final picked = await ImagePicker().pickImage(source: source);
      if (picked == null) return;
      final bytes = await picked.readAsBytes();
      if (!mounted) return;
      setState(() => _pending = bytes);

      final mime = picked.mimeType ?? _guessMime(picked.path);
      final result = await repo.attachmentCreate(
        data: bytes,
        mimeType: mime,
        inventoryItemId: widget.itemId,
      );
      if (!result.success) {
        messenger.showSnackBar(SnackBar(content: Text(result.message ?? al.error)));
        if (mounted) setState(() => _pending = null);
        return;
      }
      // 字节本来就在手上：直接塞进缓存，列表里这张图不用再从服务端下一遍。
      // 注意别 clear()——那会把别的图也清掉，等于每加一张图全列表重下一遍。
      final id = result.data?.id.toInt() ?? 0;
      if (id > 0) AttachmentCache.instance.seed(id, bytes);
      await cubit.load();
      if (mounted) setState(() => _pending = null);
      messenger.showSnackBar(SnackBar(content: Text(al.inventoryAddPhoto)));
    } catch (e) {
      if (mounted) setState(() => _pending = null);
      messenger.showSnackBar(SnackBar(content: Text('$e')));
    }
  }

  static String _guessMime(String path) {
    final lower = path.toLowerCase();
    if (lower.endsWith('.png')) return 'image/png';
    if (lower.endsWith('.webp')) return 'image/webp';
    if (lower.endsWith('.gif')) return 'image/gif';
    return 'image/jpeg';
  }
}
