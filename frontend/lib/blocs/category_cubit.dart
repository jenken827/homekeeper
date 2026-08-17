import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/category_api.pb.dart';
import 'package:money_tracker/proto/native/enum.pbenum.dart';

class CategoryState {
  final bool isLoading;
  final List<Category> categories;
  final String? error;

  CategoryState({
    this.isLoading = false,
    this.categories = const [],
    this.error,
  });

  CategoryState copyWith({
    bool? isLoading,
    List<Category>? categories,
    String? error,
  }) {
    return CategoryState(
      isLoading: isLoading ?? this.isLoading,
      categories: categories ?? this.categories,
      error: error,
    );
  }
}

class CategoryCubit extends Cubit<CategoryState> {
  final ServerRepository _repo;

  CategoryCubit(this._repo) : super(CategoryState());

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final res = await _repo.categoryList();
      if (!res.success) {
        emit(state.copyWith(
          isLoading: false,
          error: res.message ?? 'Failed to load categories',
        ));
        return;
      }
      emit(state.copyWith(isLoading: false, categories: res.data?.list ?? []));
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  Future<void> createCategory({
    required String name,
    required TransactionType type,
    String? icon,
  }) async {
    try {
      final res = await _repo.categoryCreate(name: name, type: type, icon: icon);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建分类失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> updateCategory({
    required int id,
    String? name,
    String? icon,
  }) async {
    try {
      final res = await _repo.categoryUpdate(id: id, name: name, icon: icon);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '更新分类失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> deleteCategory(int id) async {
    try {
      final res = await _repo.categoryDelete(id);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '删除分类失败'));
        return;
      }
      load();
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }
}
