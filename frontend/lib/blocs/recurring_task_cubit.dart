import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';
import 'package:money_tracker/proto/native/recurring_task_api.pb.dart';

class RecurringTaskState {
  final bool isLoading;
  final List<RecurringTask> tasks;
  final String? error;
  final Set<int> runningTaskIds;
  final int? lastCompletedTaskId;
  final bool lastRunSuccess;

  RecurringTaskState({
    this.isLoading = false,
    this.tasks = const [],
    this.error,
    this.runningTaskIds = const {},
    this.lastCompletedTaskId,
    this.lastRunSuccess = true,
  });

  RecurringTaskState copyWith({
    bool? isLoading,
    List<RecurringTask>? tasks,
    String? error,
    Set<int>? runningTaskIds,
    int? lastCompletedTaskId,
    bool? lastRunSuccess,
  }) {
    return RecurringTaskState(
      isLoading: isLoading ?? this.isLoading,
      tasks: tasks ?? this.tasks,
      error: error,
      runningTaskIds: runningTaskIds ?? this.runningTaskIds,
      lastCompletedTaskId: lastCompletedTaskId,
      lastRunSuccess: lastRunSuccess ?? this.lastRunSuccess,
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
    required int categoryId,
    required int assetAccountId,
    String? note,
    String cronExpr = 'daily',
    List<int>? tagIds,
  }) async {
    try {
      await _repo.recurringTaskCreate(
        name: name,
        amount: amount,
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        note: note,
        cronExpr: cronExpr,
        tagIds: tagIds,
      );
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> updateTask({
    required int id,
    String? name,
    int? amount,
    TransactionType? type,
    int? categoryId,
    int? assetAccountId,
    String? note,
    String? cronExpr,
    List<int>? tagIds,
  }) async {
    try {
      await _repo.recurringTaskUpdate(
        id: id,
        name: name,
        amount: amount,
        type: type,
        categoryId: categoryId,
        assetAccountId: assetAccountId,
        note: note,
        cronExpr: cronExpr,
        tagIds: tagIds,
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
    final running = {...state.runningTaskIds}..add(id);
    emit(state.copyWith(runningTaskIds: running, lastCompletedTaskId: null));
    try {
      await _repo.recurringTaskRunNow(id);
      final runningAfter = {...state.runningTaskIds}..remove(id);
      emit(state.copyWith(
        runningTaskIds: runningAfter,
        lastCompletedTaskId: id,
        lastRunSuccess: true,
        error: null,
      ));
    } catch (e) {
      final runningAfter = {...state.runningTaskIds}..remove(id);
      emit(state.copyWith(
        runningTaskIds: runningAfter,
        lastCompletedTaskId: id,
        lastRunSuccess: false,
        error: e.toString(),
      ));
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

  void clearCompletedState() {
    emit(state.copyWith(lastCompletedTaskId: null));
  }
}
