import 'dart:async';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/transaction_api.pb.dart';

class HomeState {
  final bool isLoading;
  final TransactionSummaryRespData? summary;
  final List<TransactionItem> transactions;
  final String? error;

  HomeState({
    this.isLoading = false,
    this.summary,
    this.transactions = const [],
    this.error,
  });

  HomeState copyWith({
    bool? isLoading,
    TransactionSummaryRespData? summary,
    List<TransactionItem>? transactions,
    String? error,
  }) {
    return HomeState(
      isLoading: isLoading ?? this.isLoading,
      summary: summary ?? this.summary,
      transactions: transactions ?? this.transactions,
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

      emit(
        state.copyWith(
          isLoading: false,
          summary: summaryRes.data,
          transactions: listRes.data?.list ?? [],
        ),
      );
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }
}
