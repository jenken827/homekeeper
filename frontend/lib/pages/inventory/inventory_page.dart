import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:go_router/go_router.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/group_cubit.dart';
import 'package:homekeeper/blocs/inventory_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';
import 'package:homekeeper/router/router.dart';
import 'package:homekeeper/utils/inventory_display.dart';
import 'package:homekeeper/widgets/attachment_image.dart';
import 'package:homekeeper/widgets/ai_fab.dart';
import 'package:homekeeper/widgets/inventory_dialogs.dart';
import 'package:homekeeper/widgets/main_bottom_nav.dart';
import 'package:homekeeper/widgets/module_settings_button.dart';
import 'package:homekeeper/widgets/scope_selector.dart';

/// 库存页：家里有什么、还剩多少、什么时候到期
class InventoryPage extends StatelessWidget {
  const InventoryPage({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiBlocProvider(
      providers: [
        BlocProvider(
          create: (_) => InventoryCubit(context.read<ServerRepository>())
            ..load()
            ..loadVocabulary(),
        ),
        BlocProvider(
          create: (_) => GroupCubit(context.read<ServerRepository>())..load(),
        ),
      ],
      child: const _InventoryView(),
    );
  }
}

class _InventoryView extends StatelessWidget {
  const _InventoryView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final group = context.watch<GroupCubit>().state;
    final inventory = context.watch<InventoryCubit>().state;
    final inGroupScope = inventory.scope == DataScope.DATA_SCOPE_GROUP;
    final canCreate = !inGroupScope || group.canWrite;

    return BlocListener<InventoryCubit, InventoryState>(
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
      child: Scaffold(
        appBar: AppBar(
          title: Text(al.moduleItems),
          actions: [
            IconButton(
              icon: Badge(
                isLabelVisible: inventory.hasFilters,
                child: const Icon(Icons.filter_list),
              ),
              tooltip: al.inventoryFilterTitle,
              onPressed: () => _showFilterSheet(context),
            ),
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: al.inventoryAdd,
              onPressed: canCreate ? () => _addItem(context) : null,
            ),
            const ModuleSettingsButton(),
          ],
        ),
        body: Column(
          children: [
            if (group.hasGroup)
              Padding(
                padding: const EdgeInsets.fromLTRB(16, 8, 16, 0),
                child: ScopeSelector(
                  scope: inventory.scope,
                  groups: group.groups,
                  groupId: inventory.groupId ?? group.selectedGroupId,
                  onChanged: (v, gid) {
                    if (gid != null) {
                      context.read<GroupCubit>().select(gid);
                    }
                    context.read<InventoryCubit>().setScope(v, groupId: gid);
                  },
                ),
              ),
            const _InventorySearchBar(),
            const _InventoryActiveFilters(),
            const Expanded(child: _InventoryList()),
          ],
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-inventory',
          onReturn: () => context.read<InventoryCubit>().load(),
        ),
        bottomNavigationBar:
            const MainBottomNav(currentIndex: MainTab.items),
      ),
    );
  }

  /// 筛选面板：状态 / 位置 / 分类，选完一次提交（和流水页同一套交互）
  Future<void> _showFilterSheet(BuildContext context) async {
    final al = AppLocalizations.of(context)!;
    final cubit = context.read<InventoryCubit>();
    final state = cubit.state;

    var tempExpiring = state.expiringDays;
    var tempShowEmpty = state.showEmpty;
    String? tempCategory = state.categoryFilter;
    String? tempLocation = state.locationFilter;

    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      showDragHandle: true,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setSheetState) {
          return DraggableScrollableSheet(
            initialChildSize: 0.6,
            minChildSize: 0.35,
            maxChildSize: 0.9,
            expand: false,
            builder: (ctx, scrollController) => Column(
              children: [
                Padding(
                  padding: const EdgeInsets.fromLTRB(16, 0, 16, 8),
                  child: Row(
                    children: [
                      Text(al.inventoryFilterTitle,
                          style: Theme.of(ctx).textTheme.titleLarge),
                      const Spacer(),
                      TextButton(
                        onPressed: () => setSheetState(() {
                          tempExpiring = 0;
                          tempShowEmpty = false;
                          tempCategory = null;
                          tempLocation = null;
                        }),
                        child: Text(al.inventoryClearFilters),
                      ),
                    ],
                  ),
                ),
                Expanded(
                  child: ListView(
                    controller: scrollController,
                    padding: const EdgeInsets.symmetric(horizontal: 16),
                    children: [
                      _sectionTitle(al.inventoryFilterStatus),
                      Wrap(
                        spacing: 8,
                        runSpacing: 4,
                        children: [
                          FilterChip(
                            label: Text(al.inventoryFilterExpiring),
                            selected: tempExpiring > 0,
                            onSelected: (v) => setSheetState(
                                () => tempExpiring = v ? 7 : 0),
                          ),
                          FilterChip(
                            label: Text(al.inventoryShowEmpty),
                            selected: tempShowEmpty,
                            onSelected: (v) =>
                                setSheetState(() => tempShowEmpty = v),
                          ),
                        ],
                      ),
                      const SizedBox(height: 16),
                      _sectionTitle(al.inventoryFilterLocation),
                      _optionChips(
                        ctx,
                        options: state.locations,
                        selected: tempLocation,
                        labelOf: inventoryLocationLabel,
                        onSelected: (value) =>
                            setSheetState(() => tempLocation = value),
                      ),
                      const SizedBox(height: 16),
                      _sectionTitle(al.inventoryFilterCategory),
                      _optionChips(
                        ctx,
                        options: state.categories,
                        selected: tempCategory,
                        labelOf: inventoryCategoryLabel,
                        onSelected: (value) =>
                            setSheetState(() => tempCategory = value),
                      ),
                      const SizedBox(height: 24),
                    ],
                  ),
                ),
                SafeArea(
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: SizedBox(
                      width: double.infinity,
                      child: ElevatedButton(
                        onPressed: () {
                          cubit.applyFilters(
                            category: tempCategory,
                            location: tempLocation,
                            expiringDays: tempExpiring,
                            showEmpty: tempShowEmpty,
                          );
                          Navigator.pop(ctx);
                        },
                        child: Text(al.inventoryApplyFilters),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          );
        },
      ),
    );
  }

  Widget _sectionTitle(String title) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(title,
          style: const TextStyle(fontWeight: FontWeight.bold, fontSize: 14)),
    );
  }

  Widget _optionChips(
    BuildContext ctx, {
    required List<String> options,
    required String? selected,
    required String Function(BuildContext, String) labelOf,
    required void Function(String?) onSelected,
  }) {
    final al = AppLocalizations.of(ctx)!;
    return Wrap(
      spacing: 8,
      runSpacing: 4,
      children: [
        FilterChip(
          label: Text(al.all),
          selected: selected == null,
          onSelected: (_) => onSelected(null),
        ),
        ...options.map((option) => FilterChip(
              label: Text(labelOf(ctx, option)),
              selected: selected == option,
              onSelected: (_) =>
                  onSelected(selected == option ? null : option),
            )),
      ],
    );
  }

  Future<void> _addItem(BuildContext context) async {
    final cubit = context.read<InventoryCubit>();
    await showAddItemDialog(
      context,
      locations: cubit.state.locations,
      categories: cubit.state.categories,
      onCreate: ({
        required String name,
        String? baseUnit,
        String? categoryPath,
        String? locationPath,
        double? qty,
        String? expiresAt,
      }) async {
        await cubit.create(
          name: name,
          baseUnit: baseUnit,
          categoryPath: categoryPath,
          locationPath: locationPath,
          qty: qty,
          expiresAt: expiresAt,
        );
      },
    );
  }
}

/// 搜索框（300ms 防抖，避免每敲一个字都打一次接口）
class _InventorySearchBar extends StatefulWidget {
  const _InventorySearchBar();

  @override
  State<_InventorySearchBar> createState() => _InventorySearchBarState();
}

class _InventorySearchBarState extends State<_InventorySearchBar> {
  final _controller = TextEditingController();
  Timer? _debounce;

  @override
  void dispose() {
    _debounce?.cancel();
    _controller.dispose();
    super.dispose();
  }

  void _onChanged(String value) {
    // 清空按钮的显隐跟着输入走
    setState(() {});
    _debounce?.cancel();
    _debounce = Timer(const Duration(milliseconds: 300), () {
      if (mounted) {
        context.read<InventoryCubit>().setKeyword(value.trim());
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return Padding(
      padding: const EdgeInsets.fromLTRB(16, 12, 16, 0),
      child: TextField(
        controller: _controller,
        textInputAction: TextInputAction.search,
        onChanged: _onChanged,
        decoration: InputDecoration(
          hintText: al.inventorySearchHint,
          prefixIcon: const Icon(Icons.search),
          isDense: true,
          suffixIcon: _controller.text.isEmpty
              ? null
              : IconButton(
                  icon: const Icon(Icons.clear),
                  onPressed: () {
                    _controller.clear();
                    context.read<InventoryCubit>().setKeyword('');
                    setState(() {});
                  },
                ),
          border: OutlineInputBorder(borderRadius: BorderRadius.circular(12)),
        ),
      ),
    );
  }
}

/// 筛选条：临期 / 只看有货 / 位置 / 分类
/// 已选筛选条件（可单独删除），和流水页的 chips 一致
class _InventoryActiveFilters extends StatelessWidget {
  const _InventoryActiveFilters();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return BlocBuilder<InventoryCubit, InventoryState>(
      buildWhen: (prev, curr) =>
          prev.keyword != curr.keyword ||
          prev.categoryFilter != curr.categoryFilter ||
          prev.locationFilter != curr.locationFilter ||
          prev.onlyAvailable != curr.onlyAvailable ||
          prev.expiringDays != curr.expiringDays,
      builder: (context, state) {
        if (!state.hasFilters) return const SizedBox.shrink();
        final cubit = context.read<InventoryCubit>();
        final chips = <Widget>[];

        if (state.keyword.isNotEmpty) {
          chips.add(_chip(
            context,
            '${al.inventorySearchHint}：${state.keyword}',
            () => cubit.setKeyword(''),
          ));
        }
        if (state.expiringDays > 0) {
          chips.add(_chip(
            context,
            '${al.inventoryFilterExpiring}（${state.expiringDays}）',
            () => cubit.setExpiringDays(0),
          ));
        }
        if (state.showEmpty) {
          chips.add(_chip(
            context,
            al.inventoryShowEmpty,
            () => cubit.setShowEmpty(false),
          ));
        }
        if (state.locationFilter != null) {
          chips.add(_chip(
            context,
            '${al.inventoryFilterLocation}: '
            '${inventoryLocationLabel(context, state.locationFilter!)}',
            () => cubit.setLocation(null),
          ));
        }
        if (state.categoryFilter != null) {
          chips.add(_chip(
            context,
            '${al.inventoryFilterCategory}: '
            '${inventoryCategoryLabel(context, state.categoryFilter!)}',
            () => cubit.setCategory(null),
          ));
        }
        if (chips.isEmpty) return const SizedBox.shrink();

        return Container(
          width: double.infinity,
          padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
          child: Wrap(
            spacing: 6,
            runSpacing: 4,
            children: [
              ...chips,
              if (chips.length > 1)
                ActionChip(
                  label: Text(al.inventoryClearFilters,
                      style: const TextStyle(fontSize: 12)),
                  onPressed: cubit.clearFilters,
                  visualDensity: VisualDensity.compact,
                ),
            ],
          ),
        );
      },
    );
  }

  Widget _chip(BuildContext context, String label, VoidCallback onDeleted) {
    return Chip(
      label: Text(label, style: const TextStyle(fontSize: 12)),
      onDeleted: onDeleted,
      visualDensity: VisualDensity.compact,
    );
  }
}

/// 库存列表
class _InventoryList extends StatelessWidget {
  const _InventoryList();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocBuilder<InventoryCubit, InventoryState>(
      builder: (context, state) {
        if (state.isLoading && state.items.isEmpty) {
          return const Center(child: CircularProgressIndicator());
        }
        if (state.items.isEmpty) {
          return RefreshIndicator(
            onRefresh: () => context.read<InventoryCubit>().load(),
            child: ListView(
              children: [
                const SizedBox(height: 120),
                const Icon(Icons.inventory_2_outlined,
                    size: 48, color: Colors.grey),
                const SizedBox(height: 12),
                Center(child: Text(al.inventoryEmpty)),
                // 空列表最常见的原因是「已用完的都被藏起来了」，直接告诉用户怎么找回来
                if (state.onlyAvailable && !state.hasFilters) ...[
                  const SizedBox(height: 8),
                  Padding(
                    padding: const EdgeInsets.symmetric(horizontal: 32),
                    child: Text(
                      al.inventoryEmptyHiddenHint,
                      textAlign: TextAlign.center,
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                  ),
                ],
              ],
            ),
          );
        }
        return RefreshIndicator(
          onRefresh: () => context.read<InventoryCubit>().load(),
          child: ListView.builder(
            padding: const EdgeInsets.fromLTRB(16, 4, 16, 96),
            itemCount: state.items.length,
            itemBuilder: (context, index) =>
                _InventoryTile(item: state.items[index]),
          ),
        );
      },
    );
  }
}

/// 一行库存
class _InventoryTile extends StatelessWidget {
  final InventoryItemView item;

  const _InventoryTile({required this.item});

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final hasExpiry = item.soonestExpiry.isNotEmpty;
    final days = item.expiresInDays;
    final isShared = item.groupId.toInt() != 0;

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: item.coverAttachmentId != 0
            ? AttachmentImage(
                id: item.coverAttachmentId,
                width: 40,
                height: 40,
                borderRadius: BorderRadius.circular(10),
              )
            : CircleAvatar(
                child: Icon(inventoryIcon(item.categoryPath), size: 20),
              ),
        title: Row(
          children: [
            Expanded(
              child: Row(
                children: [
                  Flexible(
                    child: Text(
                      item.name,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: item.zero
                          ? const TextStyle(color: Colors.grey)
                          : null,
                    ),
                  ),
                  if (isShared) ...[
                    const SizedBox(width: 6),
                    Container(
                      padding: const EdgeInsets.symmetric(
                        horizontal: 6,
                        vertical: 2,
                      ),
                      decoration: BoxDecoration(
                        color: Theme.of(context).colorScheme.secondaryContainer,
                        borderRadius: BorderRadius.circular(4),
                      ),
                      child: Text(
                        al.sharedBadge,
                        style: TextStyle(
                          fontSize: 10,
                          color: Theme.of(context)
                              .colorScheme
                              .onSecondaryContainer,
                        ),
                      ),
                    ),
                  ],
                ],
              ),
            ),
            Text(
              '${inventoryQty(item.qty)} ${item.baseUnit}',
              style: TextStyle(
                fontWeight: FontWeight.bold,
                color: item.zero ? Colors.grey : null,
              ),
            ),
          ],
        ),
        subtitle: Row(
          children: [
            if (isShared && item.ownerName.isNotEmpty) ...[
              Text(
                '${al.groupOwner}：${item.ownerName}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              const Text(' · '),
            ],
            if (item.defaultLocation.isNotEmpty)
              Flexible(
                child: Text(
                  inventoryLocationLabel(context, item.defaultLocation),
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.bodySmall,
                ),
              ),
            if (item.defaultLocation.isNotEmpty && hasExpiry)
              const Text(' · '),
            if (hasExpiry)
              Text(
                expiryLabel(context, days, hasExpiry: true),
                style: TextStyle(
                  fontSize: 12,
                  color: expiryColor(days, hasExpiry: true),
                ),
              ),
            if (item.zero) ...[
              const SizedBox(width: 8),
              Text(
                AppLocalizations.of(context)!.inventoryFilterZero,
                style: const TextStyle(fontSize: 12, color: Colors.red),
              ),
            ],
          ],
        ),
        trailing: const Icon(Icons.chevron_right),
        onTap: () async {
          await context.push(
            InventoryDetailRoute(id: item.id.toInt()).location,
          );
          if (context.mounted) {
            context.read<InventoryCubit>().load();
            context.read<InventoryCubit>().loadVocabulary();
          }
        },
      ),
    );
  }
}
