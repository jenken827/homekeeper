import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';

/// 「我的 / 群组」范围切换
class ScopeSelector extends StatelessWidget {
  final DataScope scope;
  final ValueChanged<DataScope> onChanged;
  final bool dense;

  const ScopeSelector({
    super.key,
    required this.scope,
    required this.onChanged,
    this.dense = false,
  });

  @override
  Widget build(BuildContext context) {
    final al = AppLocalizations.of(context)!;
    return SegmentedButton<DataScope>(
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
        ),
      ],
      selected: {scope},
      showSelectedIcon: false,
      style: dense
          ? const ButtonStyle(visualDensity: VisualDensity.compact)
          : null,
      onSelectionChanged: (values) => onChanged(values.first),
    );
  }
}
