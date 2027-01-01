import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/group_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';
import 'package:homekeeper/widgets/soft_icon_badge.dart';

/// 群组共享：创建群组、管理成员与读写权限
class GroupPage extends StatelessWidget {
  const GroupPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => GroupCubit(context.read<ServerRepository>())..load(),
      child: const _GroupView(),
    );
  }
}

class _GroupView extends StatelessWidget {
  const _GroupView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocConsumer<GroupCubit, GroupState>(
      listenWhen: (prev, curr) =>
          curr.error != null || curr.notice != null,
      listener: (context, state) {
        final text = state.error ?? state.notice;
        if (text == null) return;
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(text),
            backgroundColor: state.error != null ? Colors.red : null,
          ),
        );
      },
      builder: (context, state) {
        final group = state.group;
        return Scaffold(
          appBar: AppBar(
            title: Text(al.groupTitle),
            actions: [
              if (group != null)
                IconButton(
                  icon: const Icon(Icons.group_add_outlined),
                  tooltip: al.groupCreate,
                  onPressed: () => _promptName(
                    context,
                    title: al.groupCreate,
                    onDone: (name) =>
                        context.read<GroupCubit>().create(name),
                  ),
                ),
              if (state.isOwner && group != null)
                IconButton(
                  icon: const Icon(Icons.edit_outlined),
                  tooltip: al.edit,
                  onPressed: () => _promptName(
                    context,
                    title: al.groupName,
                    initial: group.name,
                    onDone: (name) => context
                        .read<GroupCubit>()
                        .rename(group.id, name),
                  ),
                ),
            ],
          ),
          body: state.isLoading && state.groups.isEmpty
              ? const Center(child: CircularProgressIndicator())
              : state.groups.isEmpty
                  ? _EmptyState(al: al)
                  : Column(
                      children: [
                        _GroupSwitcher(state: state, al: al),
                        Expanded(
                          child: _GroupBody(
                            group: group!,
                            state: state,
                            al: al,
                          ),
                        ),
                      ],
                    ),
          floatingActionButton: state.isOwner && group != null
              ? FloatingActionButton.extended(
                  onPressed: () => _addMember(context, al, group.id),
                  icon: const Icon(Icons.person_add_alt),
                  label: Text(al.groupAddMember),
                )
              : null,
        );
      },
    );
  }

  Future<void> _addMember(
    BuildContext context,
    AppLocalizations al,
    int groupId,
  ) async {
    final usernameCtrl = TextEditingController();
    var permission = GroupPermission.GROUP_PERMISSION_WRITE;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(al.groupAddMember),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                controller: usernameCtrl,
                autofocus: true,
                decoration: InputDecoration(
                  labelText: al.groupUsername,
                  helperText: al.groupAddMemberHint,
                ),
              ),
              const SizedBox(height: 16),
              SegmentedButton<GroupPermission>(
                segments: [
                  ButtonSegment(
                    value: GroupPermission.GROUP_PERMISSION_READ,
                    label: Text(al.groupReadOnly),
                  ),
                  ButtonSegment(
                    value: GroupPermission.GROUP_PERMISSION_WRITE,
                    label: Text(al.groupReadWrite),
                  ),
                ],
                selected: {permission},
                showSelectedIcon: false,
                onSelectionChanged: (v) =>
                    setState(() => permission = v.first),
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
              child: Text(al.confirm),
            ),
          ],
        ),
      ),
    );
    if (ok == true && context.mounted) {
      final name = usernameCtrl.text.trim();
      if (name.isEmpty) return;
      await context.read<GroupCubit>().addMember(groupId, name, permission);
    }
  }
}

/// 群组切换：多个群组时横向排列，点一下切换当前管理的群组
class _GroupSwitcher extends StatelessWidget {
  final GroupState state;
  final AppLocalizations al;

  const _GroupSwitcher({required this.state, required this.al});

  @override
  Widget build(BuildContext context) {
    return SizedBox(
      height: 56,
      child: ListView(
        scrollDirection: Axis.horizontal,
        padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 8),
        children: [
          for (final g in state.groups)
            Padding(
              padding: const EdgeInsets.only(right: 8),
              child: ChoiceChip(
                label: Text(g.name),
                selected: g.id == state.selectedGroup?.id,
                onSelected: (_) => context.read<GroupCubit>().select(g.id),
              ),
            ),
          ActionChip(
            avatar: const Icon(Icons.add, size: 18),
            label: Text(al.groupCreate),
            onPressed: () => _promptName(
              context,
              title: al.groupCreate,
              onDone: (name) => context.read<GroupCubit>().create(name),
            ),
          ),
        ],
      ),
    );
  }
}

class _EmptyState extends StatelessWidget {
  final AppLocalizations al;

  const _EmptyState({required this.al});

  @override
  Widget build(BuildContext context) {
    return Center(
      child: Padding(
        padding: const EdgeInsets.all(32),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(Icons.groups, size: 64, color: Colors.grey),
            const SizedBox(height: 16),
            Text(
              al.groupEmptyTitle,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Text(
              al.groupCreateHint,
              textAlign: TextAlign.center,
              style: TextStyle(color: Theme.of(context).colorScheme.onSurfaceVariant),
            ),
            const SizedBox(height: 24),
            FilledButton.icon(
              onPressed: () => _promptName(
                context,
                title: al.groupName,
                onDone: (name) =>
                    context.read<GroupCubit>().create(name),
              ),
              icon: const Icon(Icons.add),
              label: Text(al.groupCreate),
            ),
          ],
        ),
      ),
    );
  }
}

class _GroupBody extends StatelessWidget {
  final GroupView group;
  final GroupState state;
  final AppLocalizations al;

  const _GroupBody({
    required this.group,
    required this.state,
    required this.al,
  });

  @override
  Widget build(BuildContext context) {
    return ListView(
      padding: const EdgeInsets.fromLTRB(16, 16, 16, 96),
      children: [
        Card(
          child: Padding(
            padding: const EdgeInsets.all(16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  group.name,
                  style: Theme.of(context)
                      .textTheme
                      .titleLarge
                      ?.copyWith(fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 4),
                Text(
                  '${al.groupOwner}：${_ownerName(group)}',
                  style: TextStyle(
                    color: Theme.of(context).colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 16),
        Text(al.groupMemberLabel, style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 8),
        ...group.members.map((m) => _MemberTile(
              member: m,
              groupId: group.id,
              isOwner: state.isOwner,
              al: al,
            )),
        if (group.members.length <= 1)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 16),
            child: Text(
              al.groupNoMembers,
              textAlign: TextAlign.center,
              style: TextStyle(
                color: Theme.of(context).colorScheme.onSurfaceVariant,
              ),
            ),
          ),
        const SizedBox(height: 24),
        if (state.isOwner)
          OutlinedButton.icon(
            onPressed: () => _confirm(
              context,
              title: al.groupDissolve,
              message: al.groupDissolveConfirm,
              onConfirm: () => context.read<GroupCubit>().dissolve(group.id),
              danger: true,
            ),
            icon: const Icon(Icons.link_off),
            label: Text(al.groupDissolve),
            style: OutlinedButton.styleFrom(foregroundColor: Colors.red),
          )
        else
          OutlinedButton.icon(
            onPressed: () => _confirm(
              context,
              title: al.groupLeave,
              message: al.groupLeaveConfirm,
              onConfirm: () => context.read<GroupCubit>().leave(group.id),
              danger: true,
            ),
            icon: const Icon(Icons.logout),
            label: Text(al.groupLeave),
            style: OutlinedButton.styleFrom(foregroundColor: Colors.red),
          ),
      ],
    );
  }

  String _ownerName(GroupView group) {
    for (final m in group.members) {
      if (m.role == GroupRole.GROUP_ROLE_OWNER) {
        return m.nickname.isNotEmpty ? m.nickname : m.username;
      }
    }
    return group.ownerUserId;
  }
}

class _MemberTile extends StatelessWidget {
  final GroupMemberView member;
  final int groupId;
  final bool isOwner;
  final AppLocalizations al;

  const _MemberTile({
    required this.member,
    required this.groupId,
    required this.isOwner,
    required this.al,
  });

  @override
  Widget build(BuildContext context) {
    final isGroupOwner = member.role == GroupRole.GROUP_ROLE_OWNER;
    final name = member.nickname.isNotEmpty ? member.nickname : member.username;

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: SoftIconBadge(
          icon: isGroupOwner ? Icons.shield_outlined : Icons.person,
        ),
        title: Text(name),
        subtitle: Text(
          isGroupOwner
              ? al.groupOwner
              : member.permission == GroupPermission.GROUP_PERMISSION_WRITE
                  ? al.groupReadWrite
                  : al.groupReadOnly,
        ),
        trailing: isOwner && !isGroupOwner
            ? PopupMenuButton<String>(
                onSelected: (value) {
                  final cubit = context.read<GroupCubit>();
                  if (value == 'remove') {
                    _confirm(
                      context,
                      title: al.groupRemove,
                      message: al.groupRemoveConfirm,
                      onConfirm: () => cubit.removeMember(groupId, member.userId),
                      danger: true,
                    );
                  } else {
                    cubit.updateMember(
                      groupId,
                      member.userId,
                      value == 'write'
                          ? GroupPermission.GROUP_PERMISSION_WRITE
                          : GroupPermission.GROUP_PERMISSION_READ,
                    );
                  }
                },
                itemBuilder: (_) => [
                  PopupMenuItem(
                    value: 'read',
                    child: Text(al.groupReadOnly),
                  ),
                  PopupMenuItem(
                    value: 'write',
                    child: Text(al.groupReadWrite),
                  ),
                  PopupMenuItem(
                    value: 'remove',
                    child: Text(al.groupRemove,
                        style: const TextStyle(color: Colors.red)),
                  ),
                ],
              )
            : null,
      ),
    );
  }
}

Future<void> _promptName(
  BuildContext context, {
  required String title,
  String initial = '',
  required Future<bool> Function(String name) onDone,
}) async {
  final al = AppLocalizations.of(context)!;
  final ctrl = TextEditingController(text: initial);
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: TextField(
        controller: ctrl,
        autofocus: true,
        decoration: InputDecoration(
          labelText: al.groupName,
          hintText: al.groupNamePlaceholder,
        ),
      ),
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
  if (ok == true && context.mounted) {
    final name = ctrl.text.trim();
    if (name.isNotEmpty) {
      await onDone(name);
    }
  }
}

Future<void> _confirm(
  BuildContext context, {
  required String title,
  required String message,
  required Future<bool> Function() onConfirm,
  bool danger = false,
}) async {
  final al = AppLocalizations.of(context)!;
  final ok = await showDialog<bool>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: Text(message),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx, false),
          child: Text(al.cancel),
        ),
        TextButton(
          onPressed: () => Navigator.pop(ctx, true),
          child: Text(
            al.confirm,
            style: danger ? const TextStyle(color: Colors.red) : null,
          ),
        ),
      ],
    ),
  );
  if (ok == true && context.mounted) {
    await onConfirm();
  }
}
