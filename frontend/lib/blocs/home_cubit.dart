import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/inventory_api.pb.dart';
import 'package:homekeeper/proto/native/transaction_api.pb.dart';

class HomeState {
  final bool isLoading;
  final TransactionSummaryRespData? summary;
  final List<TransactionItem> transactions;
  final List<InventoryItemView> expiring;
  final List<InventoryItemView> zero;
  final String? error;

  HomeState({
    this.isLoading = false,
    this.summary,
    this.transactions = const [],
    this.expiring = const [],
    this.zero = const [],
    this.error,
  });

  HomeState copyWith({
    bool? isLoading,
    TransactionSummaryRespData? summary,
    List<TransactionItem>? transactions,
    List<InventoryItemView>? expiring,
    List<InventoryItemView>? zero,
    String? error,
  }) {
    return HomeState(
      isLoading: isLoading ?? this.isLoading,
      summary: summary ?? this.summary,
      transactions: transactions ?? this.transactions,
      expiring: expiring ?? this.expiring,
      zero: zero ?? this.zero,
      error: error,
    );
  }
}

class HomeCubit extends Cubit<HomeState> {
  final ServerRepository _repo;

  HomeCubit(this._repo) : super(HomeState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));

    try {
      final now = DateTime.now();
      final summaryRes = await _repo.transactionSummary(
        year: now.year,
        month: now.month,
      );
      if (!summaryRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: summaryRes.message ?? 'Failed to load summary',
        ));
        return;
      }
      final listRes = await _repo.transactionList(pageSize: 5);
      if (!listRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: listRes.message ?? 'Failed to load transactions',
        ));
        return;
      }

      // 生活概览的库存部分：一次取全部，本地分成「临期」与「该补货」两组，
      // 少打两次接口（首页在弱网上要快）
      // 首页要「该补货」这一组，必须带上已用完的物品；列表页那边默认是隐藏的
      final inventoryRes =
          await _repo.inventoryList(pageSize: 500, onlyAvailable: false);
      final items = inventoryRes.success
          ? (inventoryRes.data?.list ?? <InventoryItemView>[])
          : <InventoryItemView>[];
      // 已过期（expiresInDays < 0）也要提醒，而且排最前
      final expiring = items
          .where((item) =>
              item.soonestExpiry.isNotEmpty && item.expiresInDays <= 7)
          .toList()
        ..sort((a, b) => a.expiresInDays.compareTo(b.expiresInDays));
      final zero = items.where((item) => item.zero).toList();

      emit(
        state.copyWith(
          isLoading: false,
          summary: summaryRes.data,
          transactions: listRes.data?.list ?? [],
          expiring: expiring,
          zero: zero,
        ),
      );
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }
}
