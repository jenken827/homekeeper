import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';

class NoteReminderState {
  final bool isLoading;
  final List<NoteReminder> reminders;
  final String? error;

  const NoteReminderState({
    this.isLoading = false,
    this.reminders = const [],
    this.error,
  });

  NoteReminderState copyWith({
    bool? isLoading,
    List<NoteReminder>? reminders,
    String? error,
    bool clearError = false,
  }) {
    return NoteReminderState(
      isLoading: isLoading ?? this.isLoading,
      reminders: reminders ?? this.reminders,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class NoteReminderCubit extends Cubit<NoteReminderState> {
  final ServerRepository _repo;
  NoteReminderCubit(this._repo) : super(const NoteReminderState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, clearError: true));
    final res = await _repo.noteReminderList(
      scope: DataScope.DATA_SCOPE_ALL,
    );
    if (!res.success) {
      emit(state.copyWith(
        isLoading: false,
        error: res.message ?? '加载日程失败',
      ));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      reminders: res.data?.list ?? const [],
    ));
  }
}
