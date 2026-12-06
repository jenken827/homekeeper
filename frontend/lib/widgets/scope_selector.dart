import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/group_api.pb.dart';

/// 「我的 / 群组」范围切换
///
/// 加入多个群组时，右侧再给一个群组下拉框；只有一个群组就不显示下拉框，
/// 避免增加操作负担。
class ScopeSelector extends StatelessWidget {
  final DataScope scope;
  final List<GroupView> groups;
  final int? groupId;
  final void Function(DataScope scope, int? groupId) onChanged;
  final bool dense;

  const ScopeSelector({
    super.key,
    required this.scope,
    required this.onChanged,
    this.groups = const [],
    this.groupId,
    this.dense = false,
  });

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    final currentId = groups.any((g) => g.id == groupId)
        ? groupId
        : (groups.isEmpty ? null : groups.first.id);
    final canGroup = groups.isNotEmpty;
    return Wrap(
      spacing: 8,
      runSpacing: 8,
      crossAxisAlignment: WrapCrossAlignment.center,
      children: [
        SegmentedButton<DataScope>(
          segments: [
            ButtonSegment(
              value: DataScope.DATA_SCOPE_PRIVATE,
              label: Text(al.scopeMine),
              icon: const Icon(Icons.person_outline, size: 18),
            ),
            ButtonSegment(
              value: DataScope.DATA_SCOPE_GROUP,
              label: Text(al.scopeGroup),
              icon: const Icon(Icons.groups, size: 18),
              enabled: canGroup,
            ),
          ],
          selected: {scope},
          showSelectedIcon: false,
          style: dense
              ? const ButtonStyle(visualDensity: VisualDensity.compact)
              : null,
          onSelectionChanged: (values) {
            final next = values.first;
            onChanged(
              next,
              next == DataScope.DATA_SCOPE_GROUP ? currentId : null,
            );
          },
        ),
        if (scope == DataScope.DATA_SCOPE_GROUP && groups.length > 1)
          DropdownButtonHideUnderline(
            child: DropdownButton<int>(
              value: currentId,
              isDense: true,
              borderRadius: BorderRadius.circular(8),
              items: [
                for (final g in groups)
                  DropdownMenuItem(
                    value: g.id,
                    child: Text(g.name, overflow: TextOverflow.ellipsis),
                  ),
              ],
              onChanged: (id) {
                if (id != null) {
                  onChanged(DataScope.DATA_SCOPE_GROUP, id);
                }
              },
            ),
          ),
      ],
    );
  }
}
