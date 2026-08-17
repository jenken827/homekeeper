import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/tag_api.pb.dart';

class TagState {
  final bool isLoading;
  final List<Tag> tags;
  final String? error;

  TagState({this.isLoading = false, this.tags = const [], this.error});

  TagState copyWith({bool? isLoading, List<Tag>? tags, String? error}) {
    return TagState(
      isLoading: isLoading ?? this.isLoading,
      tags: tags ?? this.tags,
      error: error,
    );
  }
}

class TagCubit extends Cubit<TagState> {
  final ServerRepository _repo;

  TagCubit(this._repo) : super(TagState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final res = await _repo.tagList();
      if (!res.success) {
        emit(state.copyWith(
          isLoading: false,
          error: res.message ?? 'Failed to load tags',
        ));
        return;
      }
      emit(state.copyWith(isLoading: false, tags: res.data?.list ?? []));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  Future<void> createTag(String name) async {
    try {
      final res = await _repo.tagCreate(name: name);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建标签失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> deleteTag(int id) async {
    try {
      final res = await _repo.tagDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除标签失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
