import 'package:flutter/material.dart';
import 'package:homekeeper/l10n/l10n.dart';

/// 库存展示的统一口径：到期、状态、分类图标、数量格式。
///
/// 列表页和详情页必须用同一份判断，否则同一个东西在两页显示的颜色/文案会不一样。

/// 数量：整数不显示小数点，其余保留两位（库存是 g/ml 这类小单位，需要小数）
String inventoryQty(num value) {
  if (value == value.roundToDouble()) {
    return value.toInt().toString();
  }
  return value.toStringAsFixed(2);
}

/// 到期文案；hasExpiry=false 表示这东西没有保质期
String expiryLabel(BuildContext context, int days, {required bool hasExpiry}) {
  final al = AppLocalizations.of(context)!;
  if (!hasExpiry) {
    return al.inventoryExpiryNone;
  }
  if (days < 0) {
    return al.inventoryExpired;
  }
  if (days == 0) {
    return al.inventoryExpiresToday;
  }
  return al.inventoryExpiresIn(days);
}

/// 到期颜色：过期红、3 天内橙、14 天内黄，其余灰
Color expiryColor(int days, {required bool hasExpiry}) {
  if (!hasExpiry) {
    return Colors.grey;
  }
  if (days < 0) {
    return Colors.red;
  }
  if (days <= 3) {
    return Colors.deepOrange;
  }
  if (days <= 14) {
    return Colors.amber.shade800;
  }
  return Colors.grey;
}

/// 批次状态 → 中文
String lotStatusLabel(BuildContext context, String status) {
  final al = AppLocalizations.of(context)!;
  switch (status) {
    case 'lent':
      return al.inventoryStatusLent;
    case 'in_use':
      return al.inventoryStatusInUse;
    case 'laundry':
      return al.inventoryStatusLaundry;
    case 'consumed':
      return al.inventoryStatusConsumed;
    case 'expired':
      return al.inventoryStatusExpired;
    case 'discarded':
      return al.inventoryStatusDiscarded;
    case 'donated':
      return al.inventoryStatusDonated;
    case 'lost':
      return al.inventoryStatusLost;
    case 'retired':
      return al.inventoryStatusRetired;
    default:
      return al.inventoryStatusActive;
  }
}

/// 状态颜色（借出/丢弃这类要一眼看出来）
Color lotStatusColor(String status) {
  switch (status) {
    case 'lent':
      return Colors.blue;
    case 'in_use':
    case 'laundry':
      return Colors.teal;
    case 'expired':
    case 'discarded':
    case 'lost':
      return Colors.red;
    case 'donated':
    case 'retired':
      return Colors.grey;
    default:
      return Colors.green;
  }
}

/// 分类路径 → 图标（前缀匹配，没有树也能给出合理的视觉分组）
IconData inventoryIcon(String categoryPath) {
  final path = categoryPath.toLowerCase();
  if (path.startsWith('food')) {
    return Icons.restaurant;
  }
  if (path.startsWith('clothing')) {
    return Icons.checkroom;
  }
  if (path.startsWith('medicine') || path.startsWith('drug')) {
    return Icons.medication;
  }
  if (path.startsWith('tool')) {
    return Icons.handyman;
  }
  if (path.startsWith('household') || path.startsWith('daily')) {
    return Icons.cleaning_services;
  }
  return Icons.inventory_2;
}

/// 流水动作 → 中文（只给详情页的列表用）
String ledgerActionLabel(BuildContext context, String action) {
  final al = AppLocalizations.of(context)!;
  switch (action) {
    case 'purchase':
      return al.inventoryActionPurchase;
    case 'consume':
      return al.inventoryActionConsume;
    case 'adjust':
      return al.inventoryActionAdjust;
    case 'lent':
      return al.inventoryStatusLent;
    case 'discarded':
      return al.inventoryStatusDiscarded;
    case 'donated':
      return al.inventoryStatusDonated;
    case 'expired':
      return al.inventoryStatusExpired;
    case 'lost':
      return al.inventoryStatusLost;
    case 'retired':
      return al.inventoryStatusRetired;
    default:
      return action;
  }
}

/// 分类路径 → 本地化名称
///
/// 库里存的是稳定的英文路径（`food/drink`），界面必须显示中文。
/// 认不出的路径原样返回：用户自建的分类（或以后新增的规则）不该被吞成「未分类」。
String inventoryCategoryLabel(BuildContext context, String categoryPath) {
  final al = AppLocalizations.of(context)!;
  switch (categoryPath) {
    case 'food/noodle':
      return al.invCatFoodNoodle;
    case 'food/staple':
      return al.invCatFoodStaple;
    case 'food/seasoning':
      return al.invCatFoodSeasoning;
    case 'food/drink':
      return al.invCatFoodDrink;
    case 'food/snack':
      return al.invCatFoodSnack;
    case 'food/egg_dairy':
      return al.invCatFoodEggDairy;
    case 'food/meat':
      return al.invCatFoodMeat;
    case 'food/vegetable':
      return al.invCatFoodVegetable;
    case 'food/fruit':
      return al.invCatFoodFruit;
    case 'food/frozen':
      return al.invCatFoodFrozen;
    case 'household/furniture':
      return al.invCatHouseholdFurniture;
    case 'household/storage':
      return al.invCatHouseholdStorage;
    case 'household/decor':
      return al.invCatHouseholdDecor;
    case 'household':
      return al.invCatHousehold;
    case 'tools':
      return al.invCatTools;
    case 'books':
      return al.invCatBooks;
    case 'sports':
      return al.invCatSports;
    case 'toys':
      return al.invCatToys;
    case 'baby':
      return al.invCatBaby;
    case 'electronics':
      return al.invCatElectronics;
    case 'clothing':
      return al.invCatClothing;
    case 'health':
      return al.invCatHealth;
    case 'kitchen':
      return al.invCatKitchen;
    case 'household/paper':
      return al.invCatHouseholdPaper;
    case 'household/cleaning':
      return al.invCatHouseholdCleaning;
    case 'household/bath':
      return al.invCatHouseholdBath;
    case 'health/medicine':
      return al.invCatHealthMedicine;
    case 'clothing/top':
      return al.invCatClothingTop;
    case 'clothing/bottom':
      return al.invCatClothingBottom;
    case 'clothing/underwear':
      return al.invCatClothingUnderwear;
    case 'clothing/shoes':
      return al.invCatClothingShoes;
    case 'electronics/computer':
      return al.invCatElectronicsComputer;
    case 'electronics/phone':
      return al.invCatElectronicsPhone;
    case 'electronics/home':
      return al.invCatElectronicsHome;
    case 'kitchen/utensil':
      return al.invCatKitchenUtensil;
    case 'stationery':
      return al.invCatStationery;
    case 'pet/food':
      return al.invCatPetFood;
  }
  if (categoryPath.isEmpty) return al.invCatUnset;
  return categoryPath;
}

/// 可选分类（顺序即下拉/筛选里的顺序），与后端推断规则保持一致
const inventoryCategoryPaths = <String>[
  'food/noodle',
  'food/staple',
  'food/seasoning',
  'food/drink',
  'food/snack',
  'food/egg_dairy',
  'food/meat',
  'food/vegetable',
  'food/fruit',
  'food/frozen',
  'household/furniture',
  'household/storage',
  'household/decor',
  'household/paper',
  'household/cleaning',
  'household/bath',
  'health/medicine',
  'clothing/top',
  'clothing/bottom',
  'clothing/underwear',
  'clothing/shoes',
  'electronics/computer',
  'electronics/phone',
  'electronics/home',
  'kitchen/utensil',
  'tools',
  'stationery',
  'books',
  'sports',
  'toys',
  'baby',
  'pet/food',
];
