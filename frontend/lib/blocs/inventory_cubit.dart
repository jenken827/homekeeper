import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';

/// 库存列表状态
class InventoryState {
  final bool isLoading;
  final List<InventoryItemView> items;
  final List<InventoryItemView> expiring;
  final String keyword;
  final String? categoryFilter;
  final String? locationFilter;
  final bool onlyAvailable;
  final int expiringDays; // 0 = 不按到期日过滤
  final List<String> locations;
  final List<String> categories;
  final String? error;
  final String? notice;
  final DataScope scope;
  final int? groupId;

  InventoryState({
    this.isLoading = false,
    this.items = const [],
    this.expiring = const [],
    this.keyword = '',
    this.categoryFilter,
    this.locationFilter,
    this.onlyAvailable = true,
    this.expiringDays = 0,
    this.locations = const [],
    this.categories = const [],
    this.error,
    this.notice,
    this.scope = DataScope.DATA_SCOPE_PRIVATE,
    this.groupId,
  });

  InventoryState copyWith({
    bool? isLoading,
    List<InventoryItemView>? items,
    List<InventoryItemView>? expiring,
    String? keyword,
    String? categoryFilter,
    String? locationFilter,
    bool? onlyAvailable,
    int? expiringDays,
    List<String>? locations,
    List<String>? categories,
    String? error,
    String? notice,
    DataScope? scope,
    int? groupId,
    bool clearFilters = false,
    bool clearCategory = false,
    bool clearLocation = false,
  }) {
    return InventoryState(
      isLoading: isLoading ?? this.isLoading,
      items: items ?? this.items,
      expiring: expiring ?? this.expiring,
      keyword: keyword ?? this.keyword,
      categoryFilter: clearFilters || clearCategory
          ? null
          : (categoryFilter ?? this.categoryFilter),
      locationFilter: clearFilters || clearLocation
          ? null
          : (locationFilter ?? this.locationFilter),
      onlyAvailable: onlyAvailable ?? this.onlyAvailable,
      expiringDays: expiringDays ?? this.expiringDays,
      locations: locations ?? this.locations,
      categories: categories ?? this.categories,
      error: error,
      notice: notice,
      scope: scope ?? this.scope,
      groupId: groupId ?? this.groupId,
    );
  }

  /// 是否有筛选条件（用于显示「清除筛选」）
  bool get hasFilters =>
      keyword.isNotEmpty ||
      categoryFilter != null ||
      locationFilter != null ||
      !onlyAvailable ||
      expiringDays > 0;

  /// 是否在显示已用完的物品（默认关闭）
  bool get showEmpty => !onlyAvailable;
}

/// 库存列表 Cubit：查询、筛选、以及列表页能做的写操作
class InventoryCubit extends Cubit<InventoryState> {
  final ServerRepository _repo;

  InventoryCubit(this._repo) : super(InventoryState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null, notice: null));
    final res = await _repo.inventoryList(
      keyword: state.keyword.isEmpty ? null : state.keyword,
      categoryPath: state.categoryFilter,
      locationPath: state.locationFilter,
      onlyAvailable: state.onlyAvailable,
      expiringDays: state.expiringDays > 0 ? state.expiringDays : null,
      scope: state.scope,
      groupId: state.groupId,
    );
    if (!res.success) {
      emit(state.copyWith(isLoading: false, error: res.message));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      items: res.data?.list ?? [],
    ));
  }

  /// 首页用的临期概览（不进入筛选状态）
  Future<void> loadExpiring({int days = 7}) async {
    final res = await _repo.inventoryExpiring(days: days, groupId: state.groupId);
    if (!res.success) {
      return;
    }
    emit(state.copyWith(expiring: res.data?.list ?? []));
  }

  Future<void> loadVocabulary() async {
    // 分类/位置建议不分范围：私有和群组里用过的都列出来，避免切到「家庭」后筛选为空
    final res = await _repo.inventoryVocabulary(scope: DataScope.DATA_SCOPE_ALL, groupId: state.groupId);
    if (!res.success || res.data == null) {
      return;
    }
    emit(state.copyWith(
      locations: res.data!.locations,
      categories: res.data!.categories,
    ));
  }

  /// 切换「我的 / 群组」视图
  void setScope(DataScope scope, {int? groupId}) {
    if (scope == state.scope && groupId == state.groupId) return;
    emit(state.copyWith(
      scope: scope,
      groupId: groupId ?? state.groupId,
      items: const [],
    ));
    load();
    loadVocabulary();
  }

  void setKeyword(String keyword) {
    emit(state.copyWith(keyword: keyword));
    load();
  }

  void setCategory(String? category) {
    if (category == state.categoryFilter) {
      return;
    }
    emit(state.copyWith(categoryFilter: category));
    load();
  }

  void setLocation(String? location) {
    if (location == state.locationFilter) {
      return;
    }
    emit(state.copyWith(locationFilter: location));
    load();
  }

  void setOnlyAvailable(bool onlyAvailable) {
    emit(state.copyWith(onlyAvailable: onlyAvailable));
    load();
  }

  void setExpiringDays(int days) {
    emit(state.copyWith(expiringDays: days));
    load();
  }

  void clearFilters() {
    emit(state.copyWith(
      keyword: '',
      clearFilters: true,
      onlyAvailable: true,
      expiringDays: 0,
    ));
    load();
  }

  /// 是否显示已用完的物品（默认不显示）
  void setShowEmpty(bool show) {
    if (state.showEmpty == show) return;
    emit(state.copyWith(onlyAvailable: !show));
    load();
  }

  /// 筛选面板一次提交多个条件，只打一次接口
  void applyFilters({
    String? category,
    String? location,
    int expiringDays = 0,
    bool showEmpty = false,
  }) {
    emit(state.copyWith(
      categoryFilter: category,
      locationFilter: location,
      expiringDays: expiringDays,
      onlyAvailable: !showEmpty,
      clearCategory: category == null,
      clearLocation: location == null,
    ));
    load();
  }

  /// 消耗：qty 为空表示「用完了」
  Future<bool> consume(int itemId, {double? qty, bool all = false}) async {
    final res =
        await _repo.inventoryConsume(itemId: itemId, qty: qty, all: all);
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(
      notice: res.data?.nowZero == true
          ? '已用完了'
          : '已扣除 ${_fmt(res.data?.consumed ?? 0)} ${res.data?.unit ?? ''}',
    ));
    await load();
    return true;
  }

  Future<bool> adjust(int itemId, double actualQty) async {
    final res =
        await _repo.inventoryAdjust(itemId: itemId, actualQty: actualQty);
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(
      notice: '盘点已更新：${_fmt(res.data?.before ?? 0)} → '
          '${_fmt(res.data?.after ?? 0)} ${res.data?.unit ?? ''}',
    ));
    await load();
    return true;
  }

  Future<bool> setLotState(
    int itemId,
    String lotState, {
    int? lotId,
    String? note,
  }) async {
    final res = await _repo.inventorySetLotState(
      itemId: itemId,
      state: lotState,
      lotId: lotId,
      note: note,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '已标记为「$lotState」'));
    await load();
    return true;
  }

  Future<bool> move(int itemId, String location, {int? lotId}) async {
    final res = await _repo.inventoryMove(
      itemId: itemId,
      locationPath: location,
      lotId: lotId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '位置已更新：$location'));
    await load();
    return true;
  }

  Future<bool> setExpiry(int itemId, String expiresAt, {int? lotId}) async {
    final res = await _repo.inventorySetExpiry(
      itemId: itemId,
      expiresAt: expiresAt,
      lotId: lotId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '到期日已设为 $expiresAt'));
    await load();
    return true;
  }

  Future<bool> create({
    required String name,
    String? baseUnit,
    String? categoryPath,
    String? locationPath,
    double? qty,
    String? expiresAt,
  }) async {
    final res = await _repo.inventoryCreate(
      name: name,
      baseUnit: baseUnit,
      categoryPath: categoryPath,
      locationPath: locationPath,
      qty: qty,
      expiresAt: expiresAt,
      scope: state.scope,
      groupId: state.groupId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '已加入库存：$name'));
    await load();
    await loadVocabulary();
    return true;
  }

  Future<bool> updateItem({
    required int id,
    String? name,
    String? baseUnit,
    String? categoryPath,
    String? defaultLocation,
    List<String> aliases = const [],
    DataScope? scope,
  }) async {
    final res = await _repo.inventoryUpdate(
      id: id,
      name: name,
      baseUnit: baseUnit,
      categoryPath: categoryPath,
      defaultLocation: defaultLocation,
      aliases: aliases,
      scope: scope,
      groupId: state.groupId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '已保存'));
    await load();
    await loadVocabulary();
    return true;
  }

  Future<bool> deleteItem(int id) async {
    final res = await _repo.inventoryDelete(id);
    if (!res.success) {
      emit(state.copyWith(error: res.message));
      return false;
    }
    emit(state.copyWith(notice: '已删除'));
    await load();
    return true;
  }

  String _fmt(num value) {
    if (value == value.roundToDouble()) {
      return value.toInt().toString();
    }
    return value.toStringAsFixed(2);
  }
}
