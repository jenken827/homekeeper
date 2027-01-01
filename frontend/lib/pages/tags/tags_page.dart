import 'package:flutter/material.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/blocs/tag_cubit.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/tag_api.pb.dart';
import 'package:homekeeper/widgets/ai_fab.dart';

class TagsPage extends StatelessWidget {
  const TagsPage({super.key});

  @override
  Widget build(BuildContext context) {
    return BlocProvider(
      create: (_) => TagCubit(context.read<ServerRepository>())..load(),
      child: const _TagsView(),
    );
  }
}

class _TagsView extends StatelessWidget {
  const _TagsView();

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;

    return BlocListener<TagCubit, TagState>(
      listenWhen: (prev, curr) =>
          curr.error != null && prev.error != curr.error,
      listener: (context, state) {
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(
            content: Text(state.error!),
            backgroundColor: Colors.red,
          ),
        );
      },
      child: Scaffold(
        appBar: AppBar(
          title: Text(al.tagTitle),
          actions: [
            IconButton(
              icon: const Icon(Icons.add),
              tooltip: al.tagAdd,
              onPressed: () => _showAddDialog(context),
            ),
          ],
        ),
        body: BlocBuilder<TagCubit, TagState>(
          builder: (context, state) {
            if (state.isLoading) {
              return const Center(child: CircularProgressIndicator());
            }
  
            final tags = state.tags;
            return ListView.builder(
              padding: const EdgeInsets.only(bottom: 80),
              itemCount: tags.length,
              itemBuilder: (context, index) {
                final tag = tags[index];
                return ListTile(
                  leading: _TagColorDot(
                    color: tag.color.isNotEmpty
                        ? _parseColor(tag.color)
                        : Colors.blue,
                  ),
                  title: Text(tag.name),
                  subtitle: Text('${al.tagUsageCount}: ${tag.usageCount}'),
                  trailing: IconButton(
                    icon: const Icon(Icons.delete, color: Colors.red),
                    onPressed: () => _confirmDelete(context, tag),
                  ),
                );
              },
            );
          },
        ),
        floatingActionButton: AiFloatingActionButton(
          heroTag: 'ai-fab-tags',
          onReturn: () => context.read<TagCubit>().load(),
        ),
      ),
    );
  }

  void _confirmDelete(BuildContext context, Tag tag) {
    final al = AppLocalizations.of(context)!;

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.transactionDeleteConfirm),
        content: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text('${al.delete} "${tag.name}"?'),
            const SizedBox(height: 8),
            Text(al.tagDeleteHint, style: Theme.of(ctx).textTheme.bodySmall),
          ],
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              Navigator.pop(ctx);
              context.read<TagCubit>().deleteTag(tag.id.toInt());
            },
            child: Text(al.delete, style: TextStyle(color: Colors.red)),
          ),
        ],
      ),
    );
  }

  void _showAddDialog(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final nameCtrl = TextEditingController();

    showDialog(
      context: context,
      builder: (ctx) => AlertDialog(
        title: Text(al.tagAdd),
        content: TextField(
          controller: nameCtrl,
          decoration: InputDecoration(labelText: al.tagName),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () {
              if (nameCtrl.text.trim().isNotEmpty) {
                context.read<TagCubit>().createTag(nameCtrl.text.trim());
                Navigator.pop(ctx);
              }
            },
            child: Text(al.confirm),
          ),
        ],
      ),
    );
  }

  Color _parseColor(String hex) {
    try {
      return Color(int.parse(hex.replaceFirst('#', '0xFF')));
    } catch (_) {
      return Colors.blue;
    }
  }
}

/// 标签色点：浅色圆底 + 小色点，保留颜色识别但不铺满实色。
class _TagColorDot extends StatelessWidget {
  const _TagColorDot({required this.color});

  final Color color;

  @override
  Widget build(BuildContext context) {
    final alpha = Theme.of(context).brightness == Brightness.dark
        ? 0.16
        : 0.10;
    return Container(
      width: 24,
      height: 24,
      alignment: Alignment.center,
      decoration: BoxDecoration(
        color: color.withValues(alpha: alpha),
        shape: BoxShape.circle,
      ),
      child: Container(
        width: 8,
        height: 8,
        decoration: BoxDecoration(color: color, shape: BoxShape.circle),
      ),
    );
  }
}
