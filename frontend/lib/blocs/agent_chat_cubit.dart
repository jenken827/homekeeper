import 'package:flutter/foundation.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:homekeeper/api/server_repository.dart';
import 'package:homekeeper/proto/native/agent_api.pb.dart';

/// 消息里的一张图
///
/// `bytes` 只在「刚发出去、服务端还没回消息 id」时用；历史消息按 [id] 取。
class ChatAttachment {
  final int id;
  final String mime;
  final Uint8List? bytes;

  const ChatAttachment({
    required this.id,
    this.mime = 'image/jpeg',
    this.bytes,
  });
}

/// 一条对话消息（服务端存储，图片是附件 id）
class ChatMessage {
  final int id; // 服务端消息 id；本地乐观消息为 0
  final String role; // user / assistant
  final String text;
  final List<ChatAttachment> attachments;
  final List<AgentStep> steps;
  final AgentChatRoute? route;
  final bool isError;

  const ChatMessage({
    this.id = 0,
    required this.role,
    required this.text,
    this.attachments = const [],
    this.steps = const [],
    this.route,
    this.isError = false,
  });

  /// 从服务端历史消息转换
  factory ChatMessage.fromPb(AgentMessageView view) {
    return ChatMessage(
      id: view.id,
      role: view.role,
      text: view.text,
      attachments: view.attachments
          .map((a) => ChatAttachment(id: a.id, mime: a.mime))
          .toList(),
      steps: view.steps,
      route: view.hasRoute() ? view.route : null,
      isError: view.isError,
    );
  }
}

class AgentChatState {
  final bool loadingConfig;
  final bool sending;
  final bool transcribing;
  final bool loadingHistory;
  final AgentConfigView? config;
  final List<AgentProvider> providers;
  final List<ChatMessage> messages;
  final int conversationId;
  final String? error;

  const AgentChatState({
    this.loadingConfig = false,
    this.sending = false,
    this.transcribing = false,
    this.loadingHistory = false,
    this.config,
    this.providers = const [],
    this.messages = const [],
    this.conversationId = 0,
    this.error,
  });

  bool get configured => config?.enabled ?? false;

  AgentChatState copyWith({
    bool? loadingConfig,
    bool? sending,
    bool? transcribing,
    bool? loadingHistory,
    AgentConfigView? config,
    List<AgentProvider>? providers,
    List<ChatMessage>? messages,
    int? conversationId,
    String? error,
    bool clearError = false,
  }) {
    return AgentChatState(
      loadingConfig: loadingConfig ?? this.loadingConfig,
      sending: sending ?? this.sending,
      transcribing: transcribing ?? this.transcribing,
      loadingHistory: loadingHistory ?? this.loadingHistory,
      config: config ?? this.config,
      providers: providers ?? this.providers,
      messages: messages ?? this.messages,
      conversationId: conversationId ?? this.conversationId,
      error: clearError ? null : (error ?? this.error),
    );
  }
}

class AgentChatCubit extends Cubit<AgentChatState> {
  final ServerRepository _repo;
  String _sessionId = _newSessionId();

  AgentChatCubit(this._repo) : super(const AgentChatState());

  static String _newSessionId() {
    final now = DateTime.now().microsecondsSinceEpoch.toRadixString(36);
    return 'app-$now';
  }

  /// 加载模型配置 + 服务端历史消息
  Future<void> load() async {
    emit(state.copyWith(
      loadingConfig: true,
      loadingHistory: true,
      clearError: true,
    ));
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
    await loadHistory();
  }

  /// 从服务端拉历史（最近 50 条）
  Future<void> loadHistory() async {
    final result = await _repo.agentMessageList(
      conversationId: state.conversationId,
    );
    if (result.success && result.data != null) {
      emit(
        state.copyWith(
          loadingHistory: false,
          conversationId: result.data!.conversationId,
          messages: result.data!.list.map(ChatMessage.fromPb).toList(),
        ),
      );
    } else {
      emit(state.copyWith(loadingHistory: false, error: result.message));
    }
  }

  Future<void> send(String text, {List<AgentImage> images = const []}) async {
    if (state.sending) return;
    final trimmed = text.trim();
    if (trimmed.isEmpty && images.isEmpty) return;

    final local = ChatMessage(
      role: 'user',
      text: trimmed,
      attachments: images
          .map(
            (image) => ChatAttachment(
              id: 0,
              mime: image.mimeType.isEmpty ? 'image/jpeg' : image.mimeType,
              bytes: Uint8List.fromList(image.data),
            ),
          )
          .toList(),
    );
    emit(
      state.copyWith(
        sending: true,
        messages: [...state.messages, local],
        clearError: true,
      ),
    );

    final result = await _repo.agentChat(
      message: trimmed,
      images: images,
      sessionId: _sessionId,
      conversationId: state.conversationId,
    );
    if (!result.success || result.data == null) {
      final errorReply = ChatMessage(
        role: 'assistant',
        text: result.message ?? '请求失败',
        isError: true,
      );
      emit(
        state.copyWith(
          sending: false,
          messages: [...state.messages, errorReply],
          error: result.message,
        ),
      );
      return;
    }

    // 服务端已存好这一轮（含图片附件 id），以服务端为准重拉：
    // 本地乐观消息和真实 id 对不上，后面点大图、翻历史都靠 id。
    emit(
      state.copyWith(
        sending: false,
        conversationId: result.data!.conversationId,
      ),
    );
    await loadHistory();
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

  /// 开一段新对话（旧对话仍在服务端，可以在将来做会话列表）
  void startNewConversation() {
    _sessionId = _newSessionId();
    emit(state.copyWith(messages: const [], conversationId: 0, clearError: true));
  }
}
