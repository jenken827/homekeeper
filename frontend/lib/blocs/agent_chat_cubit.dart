import 'dart:math';
import 'dart:typed_data';

import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:money_tracker/api/server_repository.dart';
import 'package:money_tracker/proto/native/agent_api.pb.dart';

/// 一条对话消息
class ChatMessage {
  final String role; // user / assistant
  final String text;
  final Uint8List? image;
  final List<AgentStep> steps;
  final AgentChatRoute? route;
  final bool isError;

  const ChatMessage({
    required this.role,
    required this.text,
    this.image,
    this.steps = const [],
    this.route,
    this.isError = false,
  });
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

  Future<void> load() async {
    emit(state.copyWith(loadingConfig: true, clearError: true));
    final configFuture = _repo.agentConfigGet();
    final providersFuture = _repo.agentProviderList();
    final config = await configFuture;
    final providers = await providersFuture;
    emit(
      state.copyWith(
        loadingConfig: false,
        config: config.data,
        providers: providers.data?.list ?? const [],
        error: config.success ? null : config.message,
      ),
    );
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
    );
    emit(
      state.copyWith(
        sending: true,
        messages: [...state.messages, userMessage],
        clearError: true,
      ),
    );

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

  void clearMessages() {
    _sessionId = _newSessionId();
    emit(state.copyWith(messages: const [], clearError: true));
  }
}
