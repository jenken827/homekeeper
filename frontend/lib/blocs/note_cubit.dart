import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/models/note_content.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/note_api.pb.dart';

class NoteNotebookState {
  final bool isLoading;
  final List<NoteNotebookView> notebooks;
  final String? error;

  const NoteNotebookState({
    this.isLoading = false,
    this.notebooks = const [],
    this.error,
  });

  NoteNotebookState copyWith({
    bool? isLoading,
    List<NoteNotebookView>? notebooks,
    String? error,
    bool clearError = false,
  }) {
    return NoteNotebookState(
      isLoading: isLoading ?? this.isLoading,
      notebooks: notebooks ?? this.notebooks,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class NoteNotebookCubit extends Cubit<NoteNotebookState> {
  final ServerRepository _repo;
  NoteNotebookCubit(this._repo) : super(const NoteNotebookState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, clearError: true));
    final res = await _repo.noteNotebookList();
    if (!res.success) {
      emit(state.copyWith(isLoading: false, error: res.message ?? '加载失败'));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      notebooks: res.data?.list ?? const [],
    ));
  }

  Future<bool> create({
    required String name,
    DataScope scope = DataScope.DATA_SCOPE_PRIVATE,
    int groupId = 0,
  }) async {
    final res = await _repo.noteNotebookCreate(
      name: name,
      scope: scope,
      groupId: groupId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '创建失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> update({
    required int id,
    String? name,
    DataScope? scope,
    int? groupId,
  }) async {
    final res = await _repo.noteNotebookUpdate(
      id: id,
      name: name,
      scope: scope,
      groupId: groupId,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '更新失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> delete(int id) async {
    final res = await _repo.noteNotebookDelete(id);
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '删除失败'));
      return false;
    }
    await load();
    return true;
  }
}

class NoteEntryState {
  final bool isLoading;
  final List<NoteEntryView> entries;
  final int total;
  final String? error;

  const NoteEntryState({
    this.isLoading = false,
    this.entries = const [],
    this.total = 0,
    this.error,
  });

  NoteEntryState copyWith({
    bool? isLoading,
    List<NoteEntryView>? entries,
    int? total,
    String? error,
    bool clearError = false,
  }) {
    return NoteEntryState(
      isLoading: isLoading ?? this.isLoading,
      entries: entries ?? this.entries,
      total: total ?? this.total,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class NoteEntryCubit extends Cubit<NoteEntryState> {
  final ServerRepository _repo;
  final int notebookId;
  final bool deleted;

  NoteEntryCubit(
    this._repo, {
    this.notebookId = 0,
    this.deleted = false,
  }) : super(const NoteEntryState());

  Future<void> load({String keyword = ''}) async {
    emit(state.copyWith(isLoading: true, clearError: true));
    final res = await _repo.noteEntryList(
      notebookId: notebookId,
      keyword: keyword,
      scope: DataScope.DATA_SCOPE_ALL,
      deleted: deleted,
    );
    if (!res.success) {
      emit(state.copyWith(isLoading: false, error: res.message ?? '加载失败'));
      return;
    }
    emit(state.copyWith(
      isLoading: false,
      entries: res.data?.list ?? const [],
      total: res.data?.total ?? 0,
    ));
  }

  Future<bool> create({
    required String kind,
    required String payload,
    List<int> attachmentIds = const [],
    DateTime? displayAt,
  }) async {
    final res = await _repo.noteEntryCreate(
      notebookId: notebookId,
      kind: kind,
      payload: payload,
      attachmentIds: attachmentIds,
      displayAt: displayAt,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '保存失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> createImage({
    required List<int> bytes,
    required String mimeType,
  }) async {
    final up = await _repo.attachmentCreate(
      data: bytes,
      mimeType: mimeType,
      allowAny: true,
    );
    if (!up.success) {
      emit(state.copyWith(error: up.message ?? '图片上传失败'));
      return false;
    }
    final id = up.data!.id.toInt();
    final payload = NoteImagePayload(attachmentId: id);
    return create(
      kind: payload.kind,
      payload: payload.encode(),
      attachmentIds: [id],
    );
  }

  Future<bool> createFile({
    required List<int> bytes,
    required String name,
    required String mimeType,
  }) async {
    final up = await _repo.attachmentCreate(
      data: bytes,
      mimeType: mimeType,
      allowAny: true,
    );
    if (!up.success) {
      emit(state.copyWith(error: up.message ?? '文件上传失败'));
      return false;
    }
    final id = up.data!.id.toInt();
    final payload = NoteFilePayload(attachmentId: id, name: name);
    return create(
      kind: payload.kind,
      payload: payload.encode(),
      attachmentIds: [id],
    );
  }

  Future<bool> createAudio({
    required List<int> bytes,
    required int durationMs,
  }) async {
    final up = await _repo.attachmentCreate(
      data: bytes,
      mimeType: 'audio/wav',
      allowAny: true,
    );
    if (!up.success) {
      emit(state.copyWith(error: up.message ?? '语音上传失败'));
      return false;
    }
    final id = up.data!.id.toInt();
    final payload = NoteAudioPayload(
      attachmentId: id,
      durationMs: durationMs,
    );
    return create(
      kind: payload.kind,
      payload: payload.encode(),
      attachmentIds: [id],
    );
  }

  Future<bool> updatePayload(
    NoteEntryView entry,
    NotePayload payload, {
    DateTime? displayAt,
    bool clearDisplayAt = false,
  }) async {
    final res = await _repo.noteEntryUpdate(
      id: entry.id.toInt(),
      payload: payload.encode(),
      kind: payload.kind,
      displayAt: displayAt,
      clearDisplayAt: clearDisplayAt,
      expectedUpdatedAt: entry.hasUpdatedAt() ? entry.updatedAt.toDateTime() : null,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '更新失败'));
      await load();
      return false;
    }
    await load();
    return true;
  }

  Future<bool> setDisplayAt(NoteEntryView entry, DateTime? date) async {
    final res = await _repo.noteEntryUpdate(
      id: entry.id.toInt(),
      displayAt: date,
      clearDisplayAt: date == null,
      expectedUpdatedAt: entry.hasUpdatedAt() ? entry.updatedAt.toDateTime() : null,
    );
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '修改时间失败'));
      await load();
      return false;
    }
    await load();
    return true;
  }

  Future<bool> delete(NoteEntryView entry) async {
    final res = deleted
        ? await _repo.noteEntryPurge(entry.id.toInt())
        : await _repo.noteEntryDelete(entry.id.toInt());
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '删除失败'));
      return false;
    }
    await load();
    return true;
  }

  Future<bool> restore(NoteEntryView entry) async {
    final res = await _repo.noteEntryRestore(entry.id.toInt());
    if (!res.success) {
      emit(state.copyWith(error: res.message ?? '恢复失败'));
      return false;
    }
    await load();
    return true;
  }
}
