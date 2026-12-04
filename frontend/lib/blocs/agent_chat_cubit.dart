import 'dart:async';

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
  final DateTime? createdAt;

  const ChatMessage({
    this.id = 0,
    required this.role,
    required this.text,
    this.attachments = const [],
    this.steps = const [],
    this.route,
    this.isError = false,
    this.createdAt,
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
      createdAt: view.hasCreatedAt() ? view.createdAt.toDateTime() : null,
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

  /// 最后一轮用户消息还没等到回复（比如关掉页面后才回话的那一轮）。
  /// 与 [sending] 区分：这是「服务端可能还在跑」，不是本端正在等这个请求。
  final bool waitingReply;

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
    this.waitingReply = false,
  });

  bool get configured => config?.enabled ?? false;

  /// 有请求在跑（本端的，或者服务端还没回话的）——用来锁输入框、显示「思考中」
  bool get busy => sending || waitingReply;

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
    bool? waitingReply,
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
      waitingReply: waitingReply ?? this.waitingReply,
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

  /// 配置/提供方是否已经成功拉过一次（没配置也算成功，别每次打开都重拉）
  bool _configLoaded = false;

  /// 退出登录 / 开新对话会 ++。进行中的请求回来时代数对不上就丢掉，
  /// 免得把上一个账号、上一段对话的消息塞进当前状态。
  int _epoch = 0;

  Timer? _pendingTimer;

  @override
  Future<void> close() async {
    _pendingTimer?.cancel();
    return super.close();
  }

  /// 对话页每次打开都会调：配置只拉一次，历史每次刷新，
  /// 并接住「上一轮还没回话」的回复（详情见 [_pendingReply]）。
  Future<void> ensureLoaded() async {
    if (isClosed || state.busy) return;
    if (state.loadingConfig || state.loadingHistory) return;
    if (!_configLoaded) {
      await load();
      return;
    }
    await loadHistory();
  }

  /// 加载模型配置 + 服务端历史消息
  Future<void> load() async {
    final epoch = _epoch;
    emit(
      state.copyWith(
        loadingConfig: true,
        loadingHistory: true,
        clearError: true,
      ),
    );
    final configFuture = _repo.agentConfigGet();
    final providersFuture = _repo.agentProviderList();
    final config = await configFuture;
    final providers = await providersFuture;
    if (isClosed || epoch != _epoch) return;
    _configLoaded = config.success;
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
    final epoch = _epoch;
    final result = await _repo.agentMessageList(
      conversationId: state.conversationId,
    );
    if (isClosed || epoch != _epoch) return;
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
    _syncPendingPoll();
  }

  /// 历史最后一条还是用户消息 → 那一轮没回话。可能是：
  /// 服务端还在跑（我们切走了页面 / 应用）、回复已落库但本端还没拉过、
  /// 或者那次请求被掐断了（服务端会补一条错误消息）。
  bool get _pendingReply {
    if (state.messages.isEmpty) return false;
    final last = state.messages.last;
    if (last.role != 'user' || last.id == 0) return false;
    final at = last.createdAt;
    if (at == null) return true;
    // 太旧的别再等：那轮多半根本没跑完，也不会再有回话
    return DateTime.now().difference(at) < const Duration(minutes: 10);
  }

  /// 按当前状态决定是否继续轮询等回复（已经等到就停）
  void _syncPendingPoll() {
    if (isClosed || state.sending) return;
    if (state.waitingReply) {
      if (!_pendingReply) _stopPendingPoll();
      return;
    }
    if (_pendingReply) _startPendingPoll();
  }

  void _startPendingPoll() {
    _pendingTimer?.cancel();
    emit(state.copyWith(waitingReply: true));
    final epoch = _epoch;
    var ticks = 0;
    // 3 秒一次、最多 2 分钟：只用来接住「人走开了」的那段时间，
    // 正常在本页等的时候走的是 send() 自己的响应，不用轮询
    _pendingTimer = Timer.periodic(const Duration(seconds: 3), (timer) async {
      if (isClosed || epoch != _epoch) {
        timer.cancel();
        return;
      }
      if (++ticks > 40) {
        _stopPendingPoll();
        return;
      }
      await loadHistory();
    });
  }

  void _stopPendingPoll() {
    _pendingTimer?.cancel();
    _pendingTimer = null;
    if (!isClosed && state.waitingReply) {
      emit(state.copyWith(waitingReply: false));
    }
  }

  Future<void> send(String text, {List<AgentImage> images = const []}) async {
    if (state.busy) return;
    final trimmed = text.trim();
    if (trimmed.isEmpty && images.isEmpty) return;

    _stopPendingPoll();
    final epoch = _epoch;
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
    if (isClosed || epoch != _epoch) return;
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
    // 上一段还没跑完的那轮：结果直接丢掉，别再往清空后的列表里塞
    _epoch++;
    _stopPendingPoll();
    emit(
      state.copyWith(
        messages: const [],
        conversationId: 0,
        sending: false,
        clearError: true,
      ),
    );
  }

  /// 退出登录：清掉上一个账号的对话、配置与「等待回复」状态。
  /// 进行中的请求回来时因代数不符被丢掉，不会串号。
  void reset() {
    _epoch++;
    _configLoaded = false;
    _pendingTimer?.cancel();
    _pendingTimer = null;
    if (!isClosed) emit(const AgentChatState());
  }
}
