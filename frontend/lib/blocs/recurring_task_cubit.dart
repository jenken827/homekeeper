import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/recurring_task_api.pb.dart';

class RecurringTaskState {
  final bool isLoading;
  final List<RecurringTask> tasks;
  final String? error;

  RecurringTaskState({
    this.isLoading = false,
    this.tasks = const [],
    this.error,
  });

  RecurringTaskState copyWith({
    bool? isLoading,
    List<RecurringTask>? tasks,
    String? error,
  }) {
    return RecurringTaskState(
      isLoading: isLoading ?? this.isLoading,
      tasks: tasks ?? this.tasks,
      error: error,
    );
  }
}

class RecurringTaskCubit extends Cubit<RecurringTaskState> {
  final ServerRepository _repo;

  RecurringTaskCubit(this._repo) : super(RecurringTaskState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final res = await _repo.recurringTaskList();
      emit(state.copyWith(isLoading: false, tasks: res.data?.list ?? []));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  Future<void> createTask({
    required String name,
    required int amount,
    required TransactionType type,
    String? note,
    String cronExpr = 'daily',
  }) async {
    try {
      // 简化：使用第一个账户和分类
      final accountsRes = await _repo.assetAccountList();
      final categoriesRes = await _repo.categoryList();
      final accounts = accountsRes.data?.list ?? [];
      final categories = categoriesRes.data?.list ?? [];

      if (accounts.isEmpty || categories.isEmpty) {
        emit(state.copyWith(error: '请先创建账户和分类'));
        return;
      }

      final category =
          categories.where((c) => c.type == type).firstOrNull ??
          categories.first;

      await _repo.recurringTaskCreate(
        name: name,
        amount: amount,
        type: type,
        categoryId: category.id.toInt(),
        assetAccountId: accounts.first.id.toInt(),
        note: note,
        cronExpr: cronExpr,
      );
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> toggleTask(int id, bool enabled) async {
    try {
      await _repo.recurringTaskToggle(id, enabled);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> runNow(int id) async {
    try {
      await _repo.recurringTaskRunNow(id);
      emit(state.copyWith(error: null));
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> deleteTask(int id) async {
    try {
      await _repo.recurringTaskDelete(id);
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
