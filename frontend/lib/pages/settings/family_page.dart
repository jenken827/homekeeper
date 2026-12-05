import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/family_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/family_api.pb.dart';

/// 家庭共享：创建家庭、管理成员与读写权限
class FamilyPage extends StatelessWidget {
  const FamilyPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => FamilyCubit(context.read<ServerRepository>())..load(),
      child: const _FamilyView(),
    );
  }
}

class _FamilyView extends StatelessWidget {
  const _FamilyView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocConsumer<FamilyCubit, FamilyState>(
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
        final family = state.family;
        return Scaffold(
          appBar: AppBar(
            title: Text(al.familyTitle),
            actions: [
              if (state.isOwner && family != null)
                IconButton(
                  icon: const Icon(Icons.edit_outlined),
                  tooltip: al.edit,
                  onPressed: () => _promptName(
                    context,
                    title: al.familyName,
                    initial: family.name,
                    onDone: (name) =>
                        context.read<FamilyCubit>().rename(name),
                  ),
                ),
            ],
          ),
          body: state.isLoading && family == null
              ? const Center(child: CircularProgressIndicator())
              : family == null
                  ? _EmptyState(al: al)
                  : _FamilyBody(family: family, state: state, al: al),
          floatingActionButton: state.isOwner && family != null
              ? FloatingActionButton.extended(
                  onPressed: () => _addMember(context, al),
                  icon: const Icon(Icons.person_add_alt),
                  label: Text(al.familyAddMember),
                )
              : null,
        );
      },
    );
  }

  Future<void> _addMember(
    BuildContext context,
    AppLocalizations al,
  ) async {
    final usernameCtrl = TextEditingController();
    var permission = FamilyPermission.FAMILY_PERMISSION_WRITE;
    final ok = await showDialog<bool>(
      context: context,
      builder: (ctx) => StatefulBuilder(
        builder: (ctx, setState) => AlertDialog(
          title: Text(al.familyAddMember),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              TextField(
                controller: usernameCtrl,
                autofocus: true,
                decoration: InputDecoration(
                  labelText: al.familyUsername,
                  helperText: al.familyAddMemberHint,
                ),
              ),
              const SizedBox(height: 16),
              SegmentedButton<FamilyPermission>(
                segments: [
                  ButtonSegment(
                    value: FamilyPermission.FAMILY_PERMISSION_READ,
                    label: Text(al.familyReadOnly),
                  ),
                  ButtonSegment(
                    value: FamilyPermission.FAMILY_PERMISSION_WRITE,
                    label: Text(al.familyReadWrite),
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
      await context.read<FamilyCubit>().addMember(name, permission);
    }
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
            const Icon(Icons.family_restroom, size: 64, color: Colors.grey),
            const SizedBox(height: 16),
            Text(
              al.familyEmptyTitle,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            Text(
              al.familyCreateHint,
              textAlign: TextAlign.center,
              style: TextStyle(color: Theme.of(context).colorScheme.onSurfaceVariant),
            ),
            const SizedBox(height: 24),
            FilledButton.icon(
              onPressed: () => _promptName(
                context,
                title: al.familyName,
                onDone: (name) =>
                    context.read<FamilyCubit>().create(name),
              ),
              icon: const Icon(Icons.add),
              label: Text(al.familyCreate),
            ),
          ],
        ),
      ),
    );
  }
}

class _FamilyBody extends StatelessWidget {
  final FamilyView family;
  final FamilyState state;
  final AppLocalizations al;

  const _FamilyBody({
    required this.family,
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
                  family.name,
                  style: Theme.of(context)
                      .textTheme
                      .titleLarge
                      ?.copyWith(fontWeight: FontWeight.bold),
                ),
                const SizedBox(height: 4),
                Text(
                  '${al.familyOwner}：${_ownerName(family)}',
                  style: TextStyle(
                    color: Theme.of(context).colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ),
          ),
        ),
        const SizedBox(height: 16),
        Text(al.familyMemberLabel, style: Theme.of(context).textTheme.titleMedium),
        const SizedBox(height: 8),
        ...family.members.map((m) => _MemberTile(
              member: m,
              isOwner: state.isOwner,
              al: al,
            )),
        if (family.members.length <= 1)
          Padding(
            padding: const EdgeInsets.symmetric(vertical: 16),
            child: Text(
              al.familyNoMembers,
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
              title: al.familyDissolve,
              message: al.familyDissolveConfirm,
              onConfirm: () => context.read<FamilyCubit>().dissolve(),
              danger: true,
            ),
            icon: const Icon(Icons.link_off),
            label: Text(al.familyDissolve),
            style: OutlinedButton.styleFrom(foregroundColor: Colors.red),
          )
        else
          OutlinedButton.icon(
            onPressed: () => _confirm(
              context,
              title: al.familyLeave,
              message: al.familyLeaveConfirm,
              onConfirm: () => context.read<FamilyCubit>().leave(),
              danger: true,
            ),
            icon: const Icon(Icons.logout),
            label: Text(al.familyLeave),
            style: OutlinedButton.styleFrom(foregroundColor: Colors.red),
          ),
      ],
    );
  }

  String _ownerName(FamilyView family) {
    for (final m in family.members) {
      if (m.role == FamilyRole.FAMILY_ROLE_OWNER) {
        return m.nickname.isNotEmpty ? m.nickname : m.username;
      }
    }
    return family.ownerUserId;
  }
}

class _MemberTile extends StatelessWidget {
  final FamilyMemberView member;
  final bool isOwner;
  final AppLocalizations al;

  const _MemberTile({
    required this.member,
    required this.isOwner,
    required this.al,
  });

  @override
  Widget build(BuildContext context) {
    final isFamilyOwner = member.role == FamilyRole.FAMILY_ROLE_OWNER;
    final name = member.nickname.isNotEmpty ? member.nickname : member.username;

    return Card(
      margin: const EdgeInsets.only(bottom: 8),
      child: ListTile(
        leading: CircleAvatar(
          child: Icon(isFamilyOwner ? Icons.shield_outlined : Icons.person),
        ),
        title: Text(name),
        subtitle: Text(
          isFamilyOwner
              ? al.familyOwner
              : member.permission == FamilyPermission.FAMILY_PERMISSION_WRITE
                  ? al.familyReadWrite
                  : al.familyReadOnly,
        ),
        trailing: isOwner && !isFamilyOwner
            ? PopupMenuButton<String>(
                onSelected: (value) {
                  final cubit = context.read<FamilyCubit>();
                  if (value == 'remove') {
                    _confirm(
                      context,
                      title: al.familyRemove,
                      message: al.familyRemoveConfirm,
                      onConfirm: () => cubit.removeMember(member.userId),
                      danger: true,
                    );
                  } else {
                    cubit.updateMember(
                      member.userId,
                      value == 'write'
                          ? FamilyPermission.FAMILY_PERMISSION_WRITE
                          : FamilyPermission.FAMILY_PERMISSION_READ,
                    );
                  }
                },
                itemBuilder: (_) => [
                  PopupMenuItem(
                    value: 'read',
                    child: Text(al.familyReadOnly),
                  ),
                  PopupMenuItem(
                    value: 'write',
                    child: Text(al.familyReadWrite),
                  ),
                  PopupMenuItem(
                    value: 'remove',
                    child: Text(al.familyRemove,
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
          labelText: al.familyName,
          hintText: al.familyNamePlaceholder,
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
