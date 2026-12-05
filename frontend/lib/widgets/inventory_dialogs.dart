import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:homekeeper/l10n/l10n.dart';
import 'package:homekeeper/utils/inventory_display.dart';

/// 库存相关的通用输入弹窗。
///
/// 库存的动作都很短（扣两个、挪到冰箱、借给对门），用一个输入框问完就走，
/// 不要跳新页面——录入摩擦一高，库存就不会有人维护了。

/// 文本输入；返回 null 表示取消
Future<String?> promptText(
  BuildContext context, {
  required String title,
  String initial = '',
  String? hint,
  bool multiline = false,
}) async {
  final al = AppLocalizations.of(context)!;
  final controller = TextEditingController(text: initial);
  final result = await showDialog<String>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: TextField(
        controller: controller,
        autofocus: true,
        maxLines: multiline ? 3 : 1,
        decoration: InputDecoration(hintText: hint),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx),
          child: Text(al.cancel),
        ),
        TextButton(
          onPressed: () => Navigator.pop(ctx, controller.text.trim()),
          child: Text(al.confirm),
        ),
      ],
    ),
  );
  controller.dispose();
  return result;
}

/// 非负数字输入；返回 null 表示取消
Future<double?> promptNumber(
  BuildContext context, {
  required String title,
  String initial = '',
}) async {
  final al = AppLocalizations.of(context)!;
  final controller = TextEditingController(text: initial);
  final result = await showDialog<double>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: TextField(
        controller: controller,
        autofocus: true,
        keyboardType: const TextInputType.numberWithOptions(decimal: true),
        inputFormatters: [
          FilteringTextInputFormatter.allow(RegExp(r'^\d*\.?\d*')),
        ],
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx),
          child: Text(al.cancel),
        ),
        TextButton(
          onPressed: () {
            final value = double.tryParse(controller.text.trim());
            if (value != null && value >= 0) {
              Navigator.pop(ctx, value);
            }
          },
          child: Text(al.confirm),
        ),
      ],
    ),
  );
  controller.dispose();
  return result;
}

/// 从已有取值里挑一个，或者自己填一个新的
Future<String?> pickOrInput(
  BuildContext context, {
  required String title,
  required String label,
  List<String> options = const [],
  String initial = '',
}) async {
  final al = AppLocalizations.of(context)!;
  final controller = TextEditingController(text: initial);
  final result = await showDialog<String>(
    context: context,
    builder: (ctx) => AlertDialog(
      title: Text(title),
      content: SizedBox(
        width: double.maxFinite,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            TextField(
              controller: controller,
              autofocus: true,
              decoration: InputDecoration(labelText: label),
            ),
            if (options.isNotEmpty) ...[
              const SizedBox(height: 12),
              Wrap(
                spacing: 8,
                runSpacing: 4,
                children: options.take(20).map((option) {
                  return ActionChip(
                    label: Text(inventoryLocationLabel(ctx, option)),
                    onPressed: () => Navigator.pop(ctx, option),
                  );
                }).toList(),
              ),
            ],
          ],
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.pop(ctx),
          child: Text(al.cancel),
        ),
        TextButton(
          onPressed: () => Navigator.pop(ctx, controller.text.trim()),
          child: Text(al.confirm),
        ),
      ],
    ),
  );
  controller.dispose();
  return result;
}

/// 日期选择（到期日）；返回 YYYY-MM-DD
Future<String?> pickDate(BuildContext context, {String initial = ''}) async {
  final al = AppLocalizations.of(context)!;
  final now = DateTime.now();
  final initialDate = DateTime.tryParse(initial) ?? now;
  final picked = await showDatePicker(
    context: context,
    initialDate: initialDate,
    firstDate: DateTime(now.year - 5),
    lastDate: DateTime(now.year + 20),
    helpText: al.inventoryExpiry,
  );
  if (picked == null) {
    return null;
  }
  final month = picked.month.toString().padLeft(2, '0');
  final day = picked.day.toString().padLeft(2, '0');
  return '${picked.year}-$month-$day';
}

/// 新建物品弹窗
Future<void> showAddItemDialog(
  BuildContext context, {
  required Future<void> Function({
    required String name,
    String? baseUnit,
    String? categoryPath,
    String? locationPath,
    double? qty,
    String? expiresAt,
  }) onCreate,
  List<String> locations = const [],
  List<String> categories = const [],
}) async {
  final al = AppLocalizations.of(context)!;
  final nameCtrl = TextEditingController();
  final unitCtrl = TextEditingController(text: al.inventoryUnitPiece);
  final qtyCtrl = TextEditingController();
  String? selectedCategory;
  final locationCtrl = TextEditingController();
  final expiryCtrl = TextEditingController();

  await showDialog<void>(
    context: context,
    builder: (ctx) => StatefulBuilder(
      builder: (ctx, setState) => AlertDialog(
        title: Text(al.inventoryAdd),
        content: SingleChildScrollView(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              TextField(
                controller: nameCtrl,
                autofocus: true,
                decoration: InputDecoration(labelText: al.inventoryName),
              ),
              const SizedBox(height: 12),
              Row(
                children: [
                  Expanded(
                    child: TextField(
                      controller: qtyCtrl,
                      keyboardType:
                          const TextInputType.numberWithOptions(decimal: true),
                      decoration: InputDecoration(labelText: al.inventoryQty),
                    ),
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: TextField(
                      controller: unitCtrl,
                      decoration: InputDecoration(labelText: al.inventoryUnit),
                    ),
                  ),
                ],
              ),
              const SizedBox(height: 12),
              // 分类用下拉：库里存英文路径，界面显示中文；手输路径只会让人困惑
              DropdownButtonFormField<String>(
                initialValue: selectedCategory,
                isExpanded: true,
                decoration: InputDecoration(labelText: al.inventoryCategory),
                items: [
                  DropdownMenuItem(value: '', child: Text(al.invCatUnset)),
                  ...inventoryCategoryPaths.map(
                    (path) => DropdownMenuItem(
                      value: path,
                      child: Text(inventoryCategoryLabel(ctx, path)),
                    ),
                  ),
                  // 服务端已有、但不在内置列表里的分类原样保留
                  ...categories
                      .where((path) => !inventoryCategoryPaths.contains(path))
                      .map(
                        (path) => DropdownMenuItem(
                          value: path,
                          child: Text(path),
                        ),
                      ),
                ],
                onChanged: (value) => setState(() => selectedCategory = value),
              ),
              const SizedBox(height: 12),
              TextField(
                controller: locationCtrl,
                decoration: InputDecoration(
                  labelText: al.inventoryLocation,
                  hintText: al.inventoryLocationHint,
                ),
              ),
              if (locations.isNotEmpty) ...[
                const SizedBox(height: 8),
                Wrap(
                  spacing: 8,
                  children: locations.take(8).map((location) {
                    return ActionChip(
                      label: Text(inventoryLocationLabel(ctx, location)),
                      onPressed: () => setState(() => locationCtrl.text = location),
                    );
                  }).toList(),
                ),
              ],
              const SizedBox(height: 12),
              InkWell(
                onTap: () async {
                  final date = await pickDate(ctx, initial: expiryCtrl.text);
                  if (date != null) {
                    setState(() => expiryCtrl.text = date);
                  }
                },
                child: InputDecorator(
                  decoration: InputDecoration(
                    labelText: al.inventoryExpiry,
                    suffixIcon: const Icon(Icons.calendar_today, size: 18),
                  ),
                  child: Text(
                    expiryCtrl.text.isEmpty
                        ? al.inventoryExpiryNone
                        : expiryCtrl.text,
                  ),
                ),
              ),
            ],
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.pop(ctx),
            child: Text(al.cancel),
          ),
          TextButton(
            onPressed: () async {
              final name = nameCtrl.text.trim();
              if (name.isEmpty) {
                return;
              }
              Navigator.pop(ctx);
              await onCreate(
                name: name,
                baseUnit: unitCtrl.text.trim().isEmpty
                    ? null
                    : unitCtrl.text.trim(),
                categoryPath:
                    (selectedCategory == null || selectedCategory!.isEmpty)
                        ? null
                        : selectedCategory,
                locationPath: locationCtrl.text.trim().isEmpty
                    ? null
                    : locationCtrl.text.trim(),
                qty: double.tryParse(qtyCtrl.text.trim()),
                expiresAt:
                    expiryCtrl.text.trim().isEmpty ? null : expiryCtrl.text.trim(),
              );
            },
            child: Text(al.confirm),
          ),
        ],
      ),
    ),
  );

  nameCtrl.dispose();
  unitCtrl.dispose();
  qtyCtrl.dispose();
  locationCtrl.dispose();
  expiryCtrl.dispose();
}
