import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';

/// 「我的 / 家庭」范围切换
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
          value: DataScope.DATA_SCOPE_FAMILY,
          label: Text(al.scopeFamily),
          icon: const Icon(Icons.family_restroom, size: 18),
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
