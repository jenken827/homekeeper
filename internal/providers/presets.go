package providers

// 协议（决定用哪套 HTTP 适配器）
const (
	ProtocolOpenAI    = "openai"    // OpenAI /chat/completions（含所有兼容实现）
	ProtocolAnthropic = "anthropic" // Anthropic /messages
	ProtocolGemini    = "gemini"    // Google Gemini :generateContent
)

// ProviderPreset 一个可选的模型提供商预置项。
//
// 界面只负责展示，真正的默认地址 / 协议 / 能力判断都在服务端，
// 避免前端换一套值就发不出去请求。
type ProviderPreset struct {
	ID       string
	Name     string
	Protocol string
	BaseURL  string
	// ModelsURL 覆盖模型列表地址（OpenCode 等把模型列表放在另一条路径）
	ModelsURL string
	// Headers 是该提供商所有请求都要带的固定头（如 OpenCode 的 User-Agent）
	Headers        map[string]string
	Models         []string
	ASRModels      []string
	AllowNoKey     bool
	SupportsVision bool
	SupportsAudio  bool
}

// presets 主流提供商。顺序即界面顺序；custom 放最后。
var presets = []ProviderPreset{
	{
		ID: "openai", Name: "OpenAI", Protocol: ProtocolOpenAI,
		BaseURL: "https://api.openai.com/v1",
		Models: []string{
			"gpt-4o-mini", "gpt-4o", "gpt-4.1-mini", "gpt-4.1", "o4-mini",
		},
		ASRModels:      []string{"gpt-4o-mini-transcribe", "whisper-1"},
		SupportsVision: true,
		SupportsAudio:  true,
	},
	{
		ID: "deepseek", Name: "DeepSeek", Protocol: ProtocolOpenAI,
		BaseURL:        "https://api.deepseek.com/v1",
		Models:         []string{"deepseek-chat", "deepseek-reasoner"},
		SupportsVision: false,
		SupportsAudio:  false,
	},
	{
		ID: "dashscope", Name: "阿里云百炼（通义千问）", Protocol: ProtocolOpenAI,
		BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1",
		Models: []string{
			"qwen-plus", "qwen-max", "qwen-turbo", "qwen-vl-max", "qwen-vl-plus",
		},
		ASRModels:      []string{"qwen3-asr-flash"},
		SupportsVision: true,
		SupportsAudio:  true,
	},
	{
		ID: "moonshot", Name: "月之暗面 Kimi", Protocol: ProtocolOpenAI,
		BaseURL: "https://api.moonshot.cn/v1",
		Models: []string{
			"moonshot-v1-8k", "moonshot-v1-32k", "moonshot-v1-128k",
			"kimi-k2-0905-preview",
		},
		SupportsVision: false,
		SupportsAudio:  false,
	},
	{
		ID: "zhipu", Name: "智谱 GLM", Protocol: ProtocolOpenAI,
		BaseURL: "https://open.bigmodel.cn/api/paas/v4",
		Models: []string{
			"glm-4-plus", "glm-4-air", "glm-4-flash", "glm-4v-plus", "glm-4v-flash",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "siliconflow", Name: "硅基流动 SiliconFlow", Protocol: ProtocolOpenAI,
		BaseURL: "https://api.siliconflow.cn/v1",
		Models: []string{
			"Qwen/Qwen2.5-72B-Instruct", "Qwen/Qwen2.5-VL-72B-Instruct",
			"deepseek-ai/DeepSeek-V3", "deepseek-ai/DeepSeek-R1",
		},
		ASRModels:      []string{"FunAudioLLM/SenseVoiceSmall"},
		SupportsVision: true,
		SupportsAudio:  true,
	},
	{
		ID: "ark", Name: "火山方舟（豆包）", Protocol: ProtocolOpenAI,
		BaseURL: "https://ark.cn-beijing.volces.com/api/v3",
		Models: []string{
			"doubao-pro-32k", "doubao-pro-128k", "doubao-lite-32k",
			"doubao-vision-pro-32k",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "qianfan", Name: "百度千帆（文心）", Protocol: ProtocolOpenAI,
		BaseURL: "https://qianfan.baidubce.com/v2",
		Models: []string{
			"ernie-4.0-8k", "ernie-4.0-turbo-8k", "ernie-speed-128k",
			"ernie-4.0-8k-vision-preview",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "hunyuan", Name: "腾讯混元", Protocol: ProtocolOpenAI,
		BaseURL:        "https://api.hunyuan.cloud.tencent.com/v1",
		Models:         []string{"hunyuan-turbo", "hunyuan-pro", "hunyuan-vision"},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "openrouter", Name: "OpenRouter", Protocol: ProtocolOpenAI,
		BaseURL: "https://openrouter.ai/api/v1",
		Models: []string{
			"openai/gpt-4o-mini", "anthropic/claude-3.5-sonnet",
			"google/gemini-2.0-flash-001", "deepseek/deepseek-chat",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "groq", Name: "Groq", Protocol: ProtocolOpenAI,
		BaseURL:        "https://api.groq.com/openai/v1",
		Models:         []string{"llama-3.3-70b-versatile", "llama-3.1-8b-instant"},
		ASRModels:      []string{"whisper-large-v3-turbo", "whisper-large-v3"},
		SupportsVision: false,
		SupportsAudio:  true,
	},
	{
		ID: "opencode-go", Name: "OpenCode Go（套餐）", Protocol: ProtocolOpenAI,
		BaseURL:   "https://opencode.ai/inference/go/openai/v1",
		ModelsURL: "https://opencode.ai/inference/go/v1/models",
		// OpenCode 要求客户端用自身 User-Agent，并用会话头做路由/缓存
		Headers: map[string]string{"User-Agent": "money-tracker/1.0"},
		// 优先列出便宜、支持 tool calling 的模型；Contributor / decision / embedding 不放进默认列表
		Models: []string{
			"deepseek-v4.1-flash", "glm-5.3-flash", "qwen3.8-flash",
			"mimo-v2.6-flash", "minimax-m3.1-flash", "hy4-flash",
			"qwen3.7-plus", "deepseek-v4-pro", "glm-5.3",
			"kimi-k3", "kimi-k3.1-pro", "qwen3.8-max",
			"minimax-m3", "grok-4.7", "step-5",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "ollama", Name: "Ollama（本地）", Protocol: ProtocolOpenAI,
		BaseURL:        "http://localhost:11434/v1",
		Models:         []string{"qwen2.5:7b", "llama3.2:3b", "llava:7b"},
		AllowNoKey:     true,
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "anthropic", Name: "Anthropic Claude", Protocol: ProtocolAnthropic,
		BaseURL: "https://api.anthropic.com/v1",
		Models: []string{
			"claude-sonnet-4-20250514", "claude-opus-4-20250514",
			"claude-3-7-sonnet-20250219", "claude-3-5-haiku-20241022",
		},
		SupportsVision: true,
		SupportsAudio:  false,
	},
	{
		ID: "gemini", Name: "Google Gemini", Protocol: ProtocolGemini,
		BaseURL: "https://generativelanguage.googleapis.com/v1beta",
		Models: []string{
			"gemini-2.5-flash", "gemini-2.5-pro", "gemini-2.0-flash",
		},
		SupportsVision: true,
		SupportsAudio:  true,
	},
	{
		ID: "custom", Name: "自定义（OpenAI 兼容）", Protocol: ProtocolOpenAI,
		BaseURL:        "",
		Models:         []string{},
		SupportsVision: true,
		SupportsAudio:  true,
	},
}

// Presets 返回全部预置提供商（副本，调用方随便改）
func Presets() []ProviderPreset {
	out := make([]ProviderPreset, len(presets))
	copy(out, presets)
	return out
}

// PresetOf 按 ID 查预置项；未知名返回 custom 的协议兜底
func PresetOf(id string) (ProviderPreset, bool) {
	for _, preset := range presets {
		if preset.ID == id {
			return preset, true
		}
	}
	if id == "" {
		return ProviderPreset{ID: "custom", Protocol: ProtocolOpenAI, SupportsVision: true, SupportsAudio: true}, false
	}
	return ProviderPreset{
		ID: id, Name: id, Protocol: ProtocolOpenAI,
		SupportsVision: true, SupportsAudio: true,
	}, false
}

// DefaultBaseURL 提供商的默认接口地址（自定义为空）
func DefaultBaseURL(id string) string {
	preset, _ := PresetOf(id)
	return preset.BaseURL
}
