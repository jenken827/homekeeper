import 'dart:math';
import 'dart:typed_data';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:get_it/get_it.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/agent_api.pb.dart';
import 'package:money_tracker/services/local_storage.dart';

/// 一条对话消息
class ChatMessage {
  final String role; // user / assistant
  final String text;
  final Uint8List? image;
  final List<AgentStep> steps;
  final AgentChatRoute? route;
  final bool isError;
  // 历史记录不存图片字节，只记「这条消息带过图」，加载后显示占位。
  final bool hasImage;

  const ChatMessage({
    required this.role,
    required this.text,
    this.image,
    this.steps = const [],
    this.route,
    this.isError = false,
    this.hasImage = false,
  });

  Map<String, dynamic> toJson() {
    return {
      'role': role,
      'text': text,
      'is_error': isError,
      'has_image': hasImage || image != null,
      'steps': steps
          .map(
            (step) => {
              'tool': step.tool,
              'title': step.title,
              'summary': step.summary,
              'is_error': step.isError,
              'is_write': step.isWrite,
            },
          )
          .toList(),
      'route': route == null
          ? null
          : {
              'intent': route!.intent,
              'intent_model': route!.intentModel,
              'entity_model': route!.entityModel,
              'executor_model': route!.executorModel,
              'fallback_model': route!.fallbackModel,
              'auto_model': route!.autoModel,
            },
    };
  }

  factory ChatMessage.fromJson(Map<String, dynamic> json) {
    final rawSteps = json['steps'];
    final steps = rawSteps is List
        ? rawSteps
              .whereType<Map>()
              .map(
                (item) => AgentStep(
                  tool: item['tool']?.toString() ?? '',
                  title: item['title']?.toString() ?? '',
                  summary: item['summary']?.toString() ?? '',
                  isError: item['is_error'] == true,
                  isWrite: item['is_write'] == true,
                ),
              )
              .toList()
        : <AgentStep>[];

    AgentChatRoute? route;
    final rawRoute = json['route'];
    if (rawRoute is Map) {
      route = AgentChatRoute(
        intent: rawRoute['intent']?.toString() ?? '',
        intentModel: rawRoute['intent_model']?.toString() ?? '',
        entityModel: rawRoute['entity_model']?.toString() ?? '',
        executorModel: rawRoute['executor_model']?.toString() ?? '',
        fallbackModel: rawRoute['fallback_model']?.toString() ?? '',
        autoModel: rawRoute['auto_model'] == true,
      );
    }

    return ChatMessage(
      role: json['role']?.toString() ?? 'assistant',
      text: json['text']?.toString() ?? '',
      steps: steps,
      route: route,
      isError: json['is_error'] == true,
      hasImage: json['has_image'] == true,
    );
  }
}

class AgentChatState {
  final bool loadingConfig;
  final bool sending;
  final bool transcribing;
  final AgentConfigView? config;
  final List<AgentProvider> providers;
  final List<ChatMessage> messages;
  final String? error;

  const AgentChatState({
    this.loadingConfig = false,
    this.sending = false,
    this.transcribing = false,
    this.config,
    this.providers = const [],
    this.messages = const [],
    this.error,
  });

  bool get configured => config?.enabled ?? false;

  AgentChatState copyWith({
    bool? loadingConfig,
    bool? sending,
    bool? transcribing,
    AgentConfigView? config,
    List<AgentProvider>? providers,
    List<ChatMessage>? messages,
    String? error,
    bool clearError = false,
  }) {
    return AgentChatState(
      loadingConfig: loadingConfig ?? this.loadingConfig,
      sending: sending ?? this.sending,
      transcribing: transcribing ?? this.transcribing,
      config: config ?? this.config,
      providers: providers ?? this.providers,
      messages: messages ?? this.messages,
      error: clearError ? null : (error ?? this.error),
    );
  }

  /// 只保留最近 20 条文本消息作为上下文
  List<AgentChatTurn> get history {
    final turns = messages
        .where((m) => !m.isError && m.text.trim().isNotEmpty)
        .toList();
    final recent = turns.length > 20 ? turns.sublist(turns.length - 20) : turns;
    return recent
        .map((m) => AgentChatTurn(role: m.role, content: m.text))
        .toList();
  }
}

String _newSessionId() {
  final random = Random();
  final suffix = List.generate(
    4,
    (_) => random.nextInt(1 << 16).toRadixString(16).padLeft(4, '0'),
  ).join();
  return 'mt-${DateTime.now().microsecondsSinceEpoch.toRadixString(36)}-$suffix';
}

class AgentChatCubit extends Cubit<AgentChatState> {
  final ServerRepository _repo;
  String _sessionId = _newSessionId();

  AgentChatCubit(this._repo) : super(const AgentChatState());

  LocalStorage get _storage => GetIt.I<LocalStorage>();

  int? get _userId => _storage.user?.id;

  Future<void> load() async {
    emit(state.copyWith(loadingConfig: true, clearError: true));
    final configFuture = _repo.agentConfigGet();
    final providersFuture = _repo.agentProviderList();
    final config = await configFuture;
    final providers = await providersFuture;
    final saved = _loadHistory();
    emit(
      state.copyWith(
        loadingConfig: false,
        config: config.data,
        providers: providers.data?.list ?? const [],
        messages: state.messages.isEmpty ? saved : state.messages,
        error: config.success ? null : config.message,
      ),
    );
  }

  List<ChatMessage> _loadHistory() {
    final userId = _userId;
    if (userId == null) return const [];
    final raw = _storage.agentHistory(userId);
    if (raw.isEmpty) return const [];
    return raw
        .map(ChatMessage.fromJson)
        .where((message) => message.text.isNotEmpty || message.hasImage)
        .toList();
  }

  Future<void> _saveHistory() async {
    final userId = _userId;
    if (userId == null) return;
    try {
      await _storage.saveAgentHistory(
        userId,
        state.messages.map((message) => message.toJson()).toList(),
      );
    } catch (_) {
      // 本地历史写失败不影响本次对话。
    }
  }

  Future<void> send(String text, {List<AgentImage> images = const []}) async {
    if (state.sending) return;
    final trimmed = text.trim();
    if (trimmed.isEmpty && images.isEmpty) return;

    final history = state.history;
    final userMessage = ChatMessage(
      role: 'user',
      text: trimmed,
      image: images.isEmpty ? null : Uint8List.fromList(images.first.data),
      hasImage: images.isNotEmpty,
    );
    emit(
      state.copyWith(
        sending: true,
        messages: [...state.messages, userMessage],
        clearError: true,
      ),
    );
    await _saveHistory();

    final result = await _repo.agentChat(
      message: trimmed,
      images: images,
      history: history,
      sessionId: _sessionId,
    );
    if (result.success && result.data != null) {
      final reply = ChatMessage(
        role: 'assistant',
        text: result.data!.reply,
        steps: result.data!.steps,
        route: result.data!.hasRoute() ? result.data!.route : null,
      );
      emit(
        state.copyWith(sending: false, messages: [...state.messages, reply]),
      );
      await _saveHistory();
      return;
    }

    emit(
      state.copyWith(
        sending: false,
        messages: [
          ...state.messages,
          ChatMessage(
            role: 'assistant',
            text: result.message ?? '请求失败',
            isError: true,
          ),
        ],
      ),
    );
    await _saveHistory();
  }

  /// 语音转文字；成功返回文本，失败返回 null 并记录错误
  Future<String?> transcribe(Uint8List audio) async {
    if (state.transcribing) return null;
    emit(state.copyWith(transcribing: true, clearError: true));
    final result = await _repo.agentTranscribe(
      audio: audio,
      mimeType: 'audio/wav',
    );
    emit(
      state.copyWith(
        transcribing: false,
        error: result.success ? null : result.message,
        clearError: result.success,
      ),
    );
    return result.data?.text;
  }

  Future<void> saveConfig({
    required String provider,
    required String model,
    String? baseUrl,
    String? apiKey,
    String? asrModel,
    bool? vision,
    bool removeApiKey = false,
    required bool autoModel,
    int? maxRounds,
    int? timeoutSeconds,
  }) async {
    emit(state.copyWith(loadingConfig: true, clearError: true));
    final result = await _repo.agentConfigSave(
      provider: provider,
      model: model,
      baseUrl: baseUrl,
      apiKey: apiKey,
      asrModel: asrModel,
      vision: vision,
      clearApiKey: removeApiKey,
      autoModel: autoModel,
      maxRounds: maxRounds,
      timeoutSeconds: timeoutSeconds,
    );
    emit(
      state.copyWith(
        loadingConfig: false,
        config: result.data ?? state.config,
        error: result.success ? null : result.message,
        clearError: result.success,
      ),
    );
  }

  Future<void> refreshPlan() async {
    emit(state.copyWith(loadingConfig: true, clearError: true));
    final result = await _repo.agentModelPlanRefresh();
    emit(
      state.copyWith(
        loadingConfig: false,
        config: result.data ?? state.config,
        error: result.success ? null : result.message,
        clearError: result.success,
      ),
    );
  }

  Future<void> clearMessages() async {
    _sessionId = _newSessionId();
    final userId = _userId;
    if (userId != null) {
      try {
        await _storage.clearAgentHistory(userId);
      } catch (_) {
        // 清理失败也让界面先清空。
      }
    }
    emit(state.copyWith(messages: const [], clearError: true));
  }
}
