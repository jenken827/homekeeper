import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/attachment_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';

/// 库存详情状态
class InventoryDetailState {
  final bool isLoading;
  final InventoryItemView? item;
  final List<InventoryLotView> lots;
  final List<InventoryLedgerView> ledger;
  final List<AttachmentView> attachments;
  final List<String> locations;
  final String? error;
  final String? notice;

  InventoryDetailState({
    this.isLoading = false,
    this.item,
    this.lots = const [],
    this.ledger = const [],
    this.attachments = const [],
    this.locations = const [],
    this.error,
    this.notice,
  });

  InventoryDetailState copyWith({
    bool? isLoading,
    InventoryItemView? item,
    List<InventoryLotView>? lots,
    List<InventoryLedgerView>? ledger,
    List<AttachmentView>? attachments,
    List<String>? locations,
    String? error,
    String? notice,
  }) {
    return InventoryDetailState(
      isLoading: isLoading ?? this.isLoading,
      item: item ?? this.item,
      lots: lots ?? this.lots,
      ledger: ledger ?? this.ledger,
      attachments: attachments ?? this.attachments,
      locations: locations ?? this.locations,
      error: error,
      notice: notice,
    );
  }
}

/// 物品详情 Cubit：批次、流水，以及针对这一件物品的操作
class InventoryDetailCubit extends Cubit<InventoryDetailState> {
  final ServerRepository _repo;
  final int itemId;

  InventoryDetailCubit(this._repo, this.itemId) : super(InventoryDetailState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null, notice: null));
    final res = await _repo.inventoryGet(id: itemId);
    if (!res.success || res.data == null) {
      emit(state.copyWith(isLoading: false, error: res.message ?? '加载失败'));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      item: res.data!.item,
      lots: res.data!.lots,
      ledger: res.data!.ledger,
      attachments: res.data!.attachments,
    ));
    _loadVocabulary();
  }

  Future<void> _loadVocabulary() async {
    final res = await _repo.inventoryVocabulary();
    if (res.success && res.data != null) {
      emit(state.copyWith(locations: res.data!.locations));
    }
  }

  Future<void> consume({double? qty, bool all = false}) async {
    final res = await _repo.inventoryConsume(
      itemId: itemId,
      qty: qty,
      all: all,
    );
    await _after(res.success, res.message,
        res.data?.nowZero == true ? '已用完了' : '已扣除');
  }

  Future<void> adjust(double actualQty) async {
    final res =
        await _repo.inventoryAdjust(itemId: itemId, actualQty: actualQty);
    await _after(res.success, res.message, '盘点已更新');
  }

  Future<void> setLotState(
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
    await _after(res.success, res.message, '状态已更新');
  }

  Future<void> move(String location, {int? lotId}) async {
    final res = await _repo.inventoryMove(
      itemId: itemId,
      locationPath: location,
      lotId: lotId,
    );
    await _after(res.success, res.message, '位置已更新');
  }

  Future<void> setExpiry(String expiresAt, {int? lotId}) async {
    final res = await _repo.inventorySetExpiry(
      itemId: itemId,
      expiresAt: expiresAt,
      lotId: lotId,
    );
    await _after(res.success, res.message, '到期日已更新');
  }

  Future<void> updateItem({
    required String name,
    required String baseUnit,
    required String categoryPath,
    required String defaultLocation,
    List<String> aliases = const [],
  }) async {
    final res = await _repo.inventoryUpdate(
      id: itemId,
      name: name,
      baseUnit: baseUnit,
      categoryPath: categoryPath,
      defaultLocation: defaultLocation,
      aliases: aliases,
    );
    await _after(res.success, res.message, '已保存');
  }

  /// 切换共享范围（仅创建者可操作，服务端会再校验）
  /// 改归属：私有 / 共享到哪个群组
  ///
  /// 共享必须带上具体 group_id——用户可能加入了多个群组，只发 scope 服务端只能报「请选择群组」。
  Future<void> updateScope(DataScope scope, {int? groupId}) async {
    if (scope == DataScope.DATA_SCOPE_GROUP && (groupId ?? 0) == 0) {
      emit(state.copyWith(error: '请先选择要共享到哪个群组'));
      return;
    }
    final res = await _repo.inventoryUpdate(
      id: itemId,
      scope: scope,
      groupId: scope == DataScope.DATA_SCOPE_GROUP ? groupId : null,
    );
    await _after(res.success, res.message, '共享范围已更新');
  }

  Future<void> deleteItem() async {
    final res = await _repo.inventoryDelete(itemId);
    await _after(res.success, res.message, null);
  }

  /// 统一处理「成功提示 + 刷新」与「错误提示」
  Future<void> _after(bool success, String? message, String? notice) async {
    if (!success) {
      emit(state.copyWith(error: message ?? '操作失败'));
      return;
    }
    emit(state.copyWith(notice: notice));
    await load();
  }
}
