import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:intl/intl.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/asset_account_api.pb.dart';
import 'package:homekeeper/proto/native/attachment_api.pb.dart';
import 'package:homekeeper/proto/native/category_api.pb.dart';
import 'package:homekeeper/proto/native/enum.pbenum.dart';
import 'package:homekeeper/proto/native/tag_api.pb.dart';

class TransactionFormState {
  final bool isLoading;
  final bool isSaving;
  final bool isSaved;
  final int? transactionId;
  final TransactionType type;
  final int amount;
  final int? selectedAccountId;
  final int? selectedTransferAccountId;  // 新增：转账对方账户
  final int? selectedCategoryId;
  final List<Tag> selectedTags;
  final DateTime recordDate;
  final String note;
  final String location;
  final List<AssetAccountView> accounts;
  final List<Category> categories;
  final List<Tag> allTags;
  final List<AttachmentView> attachments;
  final String? error;

  TransactionFormState({
    this.isLoading = false,
    this.isSaving = false,
    this.isSaved = false,
    this.transactionId,
    this.type = TransactionType.EXPENSE,
    this.amount = 0,
    this.selectedAccountId,
    this.selectedTransferAccountId,
    this.selectedCategoryId,
    this.selectedTags = const [],
    DateTime? recordDate,
    this.note = '',
    this.location = '',
    this.accounts = const [],
    this.categories = const [],
    this.allTags = const [],
    this.attachments = const [],
    this.error,
  }) : recordDate = recordDate ?? DateTime.now();

  TransactionFormState copyWith({
    bool? isLoading,
    bool? isSaving,
    bool? isSaved,
    TransactionType? type,
    int? amount,
    int? selectedAccountId,
    int? selectedTransferAccountId,
    int? selectedCategoryId,
    List<Tag>? selectedTags,
    DateTime? recordDate,
    String? note,
    String? location,
    List<AssetAccountView>? accounts,
    List<Category>? categories,
    List<Tag>? allTags,
    List<AttachmentView>? attachments,
    String? error,
  }) {
    return TransactionFormState(
      isLoading: isLoading ?? this.isLoading,
      isSaving: isSaving ?? this.isSaving,
      isSaved: isSaved ?? this.isSaved,
      transactionId: transactionId,
      type: type ?? this.type,
      amount: amount ?? this.amount,
      selectedAccountId: selectedAccountId ?? this.selectedAccountId,
      selectedTransferAccountId: selectedTransferAccountId ?? this.selectedTransferAccountId,
      selectedCategoryId: selectedCategoryId ?? this.selectedCategoryId,
      selectedTags: selectedTags ?? this.selectedTags,
      recordDate: recordDate ?? this.recordDate,
      note: note ?? this.note,
      location: location ?? this.location,
      accounts: accounts ?? this.accounts,
      categories: categories ?? this.categories,
      allTags: allTags ?? this.allTags,
      attachments: attachments ?? this.attachments,
      error: error,
    );
  }
}

class TransactionFormCubit extends Cubit<TransactionFormState> {
  final ServerRepository _repo;
  final int? transactionId;

  TransactionFormCubit(this._repo, {this.transactionId, TransactionType? initialType})
    : super(TransactionFormState(transactionId: transactionId, type: initialType ?? TransactionType.EXPENSE));

  Future<void> load() async {
    emit(state.copyWith(isLoading: true, error: null));
    try {
      final accountsRes = await _repo.assetAccountList();
      if (!accountsRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: accountsRes.message ?? 'Failed to load accounts',
        ));
        return;
      }
      final categoriesRes = await _repo.categoryList();
      if (!categoriesRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: categoriesRes.message ?? 'Failed to load categories',
        ));
        return;
      }
      final tagsRes = await _repo.tagList();
      if (!tagsRes.success) {
        emit(state.copyWith(
          isLoading: false,
          error: tagsRes.message ?? 'Failed to load tags',
        ));
        return;
      }

      final accounts = accountsRes.data?.list ?? [];
      final categories = categoriesRes.data?.list ?? [];
      final allTags = tagsRes.data?.list ?? [];

      int? selectedAccountId = state.selectedAccountId;
      int? selectedTransferAccountId = state.selectedTransferAccountId;
      int? selectedCategoryId = state.selectedCategoryId;
      int amount = state.amount;
      TransactionType type = state.type;
      DateTime recordDate = state.recordDate;
      String note = state.note;
      String location = state.location;
      List<Tag> selectedTags = [];
      List<AttachmentView> attachments = const [];

      if (transactionId != null) {
        final txRes = await _repo.transactionGet(transactionId!);
        if (!txRes.success) {
          emit(state.copyWith(
            isLoading: false,
            error: txRes.message ?? 'Failed to load transaction',
          ));
          return;
        }
        final tx = txRes.data;
        if (tx != null) {
          selectedAccountId = tx.assetAccountId.toInt();
          selectedTransferAccountId = tx.hasTransferAccountId() ? tx.transferAccountId.toInt() : null;
          selectedCategoryId = tx.hasCategoryId() ? tx.categoryId.toInt() : null;
          amount = tx.amount.toInt();
          type = tx.type;
          recordDate = DateTime.parse(tx.recordDate);

          note = tx.note;
          location = tx.location;
          selectedTags = tx.tags;
          attachments = tx.attachments;
        }
      }

      emit(
        state.copyWith(
          isLoading: false,
          accounts: List<AssetAccountView>.from(accounts),
          categories: List<Category>.from(categories),
          allTags: List<Tag>.from(allTags),
          selectedAccountId:
              selectedAccountId ??
              (accounts.isNotEmpty ? accounts.first.id.toInt() : null),
          selectedTransferAccountId: selectedTransferAccountId,
          selectedCategoryId:
              selectedCategoryId ??
              (categories.isNotEmpty ? categories.first.id.toInt() : null),
          amount: amount,
          type: type,
          recordDate: recordDate,
          note: note,
          location: location,
          selectedTags: List<Tag>.from(selectedTags),
          attachments: attachments,
        ),
      );
    } catch (e) {
      emit(state.copyWith(isLoading: false, error: e.toString()));
    }
  }

  void setType(TransactionType type) {
    emit(state.copyWith(type: type));
  }

  void setAmount(int amount) {
    emit(state.copyWith(amount: amount));
  }

  void selectAccount(int id) {
    emit(state.copyWith(selectedAccountId: id));
  }

  void selectTransferAccount(int id) {
    emit(state.copyWith(selectedTransferAccountId: id));
  }

  void selectCategory(int id) {
    emit(state.copyWith(selectedCategoryId: id));
  }

  void addTag(Tag tag) {
    if (state.selectedTags.any((t) => t.id == tag.id)) return;
    if (state.selectedTags.length >= 5) return;
    // 用新的列表实例触发状态更新
    final updated = List<Tag>.from(state.selectedTags)..add(tag);
    emit(state.copyWith(selectedTags: updated));
  }

  void removeTag(Tag tag) {
    emit(
      state.copyWith(
        selectedTags: state.selectedTags.where((t) => t.id != tag.id).toList(),
      ),
    );
  }

  Future<void> createAndAddTags(String input) async {
    final names = input
        .split(RegExp(r'[\s,，]+'))
        .where((s) => s.trim().isNotEmpty)
        .toList();
    if (names.isEmpty) return;

    for (final name in names) {
      final trimmed = name.trim();
      if (trimmed.isEmpty) continue;

      // 检查是否已存在于 allTags 中
      final existing = state.allTags
          .where((t) => t.name == trimmed)
          .firstOrNull;
      if (existing != null) {
        addTag(existing);
        continue;
      }

      // 检查是否已选中
      if (state.selectedTags.any((t) => t.name == trimmed)) continue;

      try {
        final res = await _repo.tagCreate(name: trimmed);
        if (!res.success) {
          emit(state.copyWith(error: res.message ?? '创建标签失败'));
          return;
        }
        if (res.data != null) {
          addTag(res.data!);
          // 更新 allTags 缓存
          emit(state.copyWith(allTags: [...state.allTags, res.data!]));
        }
      } catch (e) {
        emit(state.copyWith(error: e.toString()));
      }
    }
  }

  void setDate(DateTime date) {
    emit(state.copyWith(recordDate: date));
  }

  void setNote(String note) {
    emit(state.copyWith(note: note));
  }

  void setLocation(String location) {
    emit(state.copyWith(location: location));
  }

  Future<void> quickAddAccount({
    required String name,
    int? currentBalance,
    String? icon,
  }) async {
    try {
      final res = await _repo.assetAccountCreate(
        name: name,
        currentBalance: currentBalance,
        icon: icon,
      );
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建账户失败'));
        return;
      }
      final newId = res.data?.list.firstOrNull?.id.toInt();
      if (newId != null) {
        // 重新加载账户列表
        final accountsRes = await _repo.assetAccountList();
        final accounts = accountsRes.data?.list ?? [];
        emit(state.copyWith(
          accounts: List<AssetAccountView>.from(accounts),
          selectedAccountId: newId,
        ));
      }
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> quickAddCategory({
    required String name,
    String? icon,
  }) async {
    try {
      final res = await _repo.categoryCreate(name: name, icon: icon);
      if (!res.success) {
        emit(state.copyWith(error: res.message ?? '创建分类失败'));
        return;
      }
      final newId = res.data?.list.firstOrNull?.id.toInt();
      if (newId != null) {
        // 重新加载分类列表
        final categoriesRes = await _repo.categoryList();
        final categories = categoriesRes.data?.list ?? [];
        emit(state.copyWith(
          categories: List<Category>.from(categories),
          selectedCategoryId: newId,
        ));
      }
    } catch (e) {
      emit(state.copyWith(error: e.toString()));
    }
  }

  Future<void> save() async {
    if (state.amount <= 0) {
      emit(state.copyWith(error: '请输入金额'));
      return;
    }
    if (state.selectedAccountId == null) {
      emit(state.copyWith(error: '请选择资产账户'));
      return;
    }
    // 转账需要选择转入账户
    if (state.type == TransactionType.TRANSFER) {
      if (state.selectedTransferAccountId == null) {
        emit(state.copyWith(error: '请选择转入账户'));
        return;
      }
      if (state.selectedAccountId == state.selectedTransferAccountId) {
        emit(state.copyWith(error: '转出和转入账户不能相同'));
        return;
      }
    } else {
      // 收支需要选择分类
      if (state.selectedCategoryId == null) {
        emit(state.copyWith(error: '请选择分类'));
        return;
      }
    }

    emit(state.copyWith(isSaving: true, error: null));

    try {
      final tagIds = state.selectedTags.map((t) => t.id.toInt()).toList();
      final dateStr = DateFormat('yyyy-MM-dd').format(state.recordDate);

      final res = transactionId != null
          ? await _repo.transactionUpdate(
              id: transactionId!,
              amount: state.amount,
              type: state.type,
              categoryId: state.type == TransactionType.TRANSFER ? null : state.selectedCategoryId,
              assetAccountId: state.selectedAccountId!,
              transferAccountId: state.type == TransactionType.TRANSFER ? state.selectedTransferAccountId : null,
              recordDate: dateStr,
              note: state.note,
              location: state.location.isEmpty ? null : state.location,
              tagIds: tagIds,
            )
          : await _repo.transactionCreate(
              amount: state.amount,
              type: state.type,
              categoryId: state.type == TransactionType.TRANSFER ? null : state.selectedCategoryId,
              assetAccountId: state.selectedAccountId!,
              transferAccountId: state.type == TransactionType.TRANSFER ? state.selectedTransferAccountId : null,
              recordDate: dateStr,
              note: state.note,
              location: state.location.isEmpty ? null : state.location,
              tagIds: tagIds,
            );
      if (!res.success) {
        emit(state.copyWith(isSaving: false, error: res.message ?? '保存失败'));
        return;
      }

      emit(state.copyWith(isSaving: false, isSaved: true));
    } catch (e) {
      emit(state.copyWith(isSaving: false, error: e.toString()));
    }
  }
}
