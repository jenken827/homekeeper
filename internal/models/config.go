package models

// Config system config
type Config struct {
	Schema Schema `json:"scheme" yaml:"scheme"`
	// Redis   Redis   `json:"redis" yaml:"redis"`
	Cors        Cors        `json:"cors" yaml:"cors"`
	Log         Log         `json:"log" yaml:"log"`
	DB          DB          `json:"db" yaml:"db"`
	Auth        Auth        `json:"auth" yaml:"auth"`
	Mcp         Mcp         `json:"mcp" yaml:"mcp"`
	Agent       Agent       `json:"agent" yaml:"agent"`
	ChatArchive ChatArchive `json:"chat_archive" yaml:"chat_archive"`
}

// Schema http server config
type Schema struct {
	Addr string `json:"addr" yaml:"addr"`
	Port uint32 `json:"port" yaml:"port"`
}

// DB 数据库配置
// 支持mysql,pgsql,sqlite
type DB struct {
	Type        string `json:"type" yaml:"type"`
	Addr        string `json:"addr" yaml:"addr"`
	Port        int    `json:"port" yaml:"port"`
	User        string `json:"user" yaml:"user"`
	Password    string `json:"password" yaml:"password"`
	Name        string `json:"name" yaml:"name"`
	TablePrefix string `json:"table_prefix" yaml:"table_prefix"`
}

// Log 日志配置
type Log struct {
	Filename   string `json:"filename" yaml:"filename"`       // 文件完整路径
	MaxSize    int    `json:"max_size" yaml:"max_size"`       // 日志文件大小，单位M
	MaxAge     int    `json:"max_age" yaml:"max_age"`         // 保留天数
	MaxBackups int    `json:"max_backups" yaml:"max_backups"` // 保留文件个数
	LocalTime  bool   `json:"local_time" yaml:"local_time"`   // 是否使用本地时间
	Compress   bool   `json:"compress" yaml:"compress"`       // 是否压缩
	Level      string `json:"level" yaml:"level"`             //支持四个等级 debug,info,warn,error
}

// Redis redis config
type Redis struct {
	Addr     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Password string `json:"password" yaml:"password"`
	DB       int    `json:"db" yaml:"db"`
}

// Cors cors
type Cors struct {
	AllowOrigins []string `json:"allow_origins" yaml:"allow_origins"`
	AllowMethods []string `json:"allow_methods" yaml:"allow_methods"`
	AllowHeaders []string `json:"allow_headers" yaml:"allow_headers"`
}

// Auth 本地账号认证配置
type Auth struct {
	// JWTSecret 签发 token 的密钥；留空则每次启动随机生成（重启后旧 token 失效）
	JWTSecret string `json:"jwt_secret" yaml:"jwt_secret"`
	// JWTExpireHours token 有效期（小时），默认 720
	JWTExpireHours int `json:"jwt_expire_hours" yaml:"jwt_expire_hours"`
}

// Mcp MCP 服务配置
//
// MCP 默认关闭写权限：先只读跑一段时间，确认工具返回符合预期再打开。
type Mcp struct {
	// Path 端点路径，默认 /mcp
	Path string `json:"path" yaml:"path"`
	// AllowWrite 是否允许写工具（还需令牌自身的 allow_write）
	AllowWrite bool `json:"allow_write" yaml:"allow_write"`
	// AllowOrigins 允许的浏览器 Origin（防 DNS rebinding）；空 = 不校验
	AllowOrigins []string `json:"allow_origins" yaml:"allow_origins"`
	// CallTimeoutSeconds 单次工具调用超时（秒），默认 30
	CallTimeoutSeconds int `json:"call_timeout_seconds" yaml:"call_timeout_seconds"`
	// TokenRatePerMinute 每个令牌每分钟调用上限，默认 120
	TokenRatePerMinute int `json:"token_rate_per_minute" yaml:"token_rate_per_minute"`
}

// ChatArchive 把 AI 对话落库并同步为 Markdown 到 WebDAV（PFM 等）。
//
// 关闭时仍会落库（本地 200 条之外的记录也能保留），只是不传网盘。
type ChatArchive struct {
	Enabled bool `json:"enabled" yaml:"enabled"`
	// WebDAVURL 到 /dav 为止，例如 https://example.com/dav
	WebDAVURL string `json:"webdav_url" yaml:"webdav_url"`
	Username  string `json:"username" yaml:"username"`
	Password  string `json:"password" yaml:"password"`
	// Folder 网盘里的根目录，实际会再按用户分目录
	Folder string `json:"folder" yaml:"folder"`
	// ChunkMessages 每个 Markdown 文件最多包含多少条消息
	ChunkMessages int `json:"chunk_messages" yaml:"chunk_messages"`
}

// Agent 内置对话框的模型接入（OpenAI 兼容 /chat/completions）
//
// 留空即关闭对话框：没有 key 时不显示输入框，页面退回只读。
type Agent struct {
	// Enabled 保留字段；运行时以「地址+模型+密钥（或免密钥）」是否齐全为准
	Enabled bool `json:"enabled" yaml:"enabled"`
	// Provider 提供商 ID（openai/deepseek/dashscope/.../anthropic/gemini/custom）
	Provider string `json:"provider" yaml:"provider"`
	// BaseURL 形如 https://api.example.com/v1；留空按 Provider 的默认地址
	BaseURL string `json:"base_url" yaml:"base_url"`
	// APIKey 模型服务密钥
	APIKey string `json:"api_key" yaml:"api_key"`
	// Model 模型名
	Model string `json:"model" yaml:"model"`
	// ASRModel 语音识别模型；留空表示不启用语音输入
	ASRModel string `json:"asr_model" yaml:"asr_model"`
	// Vision 是否允许把图片交给模型；不填默认 true
	Vision *bool `json:"vision" yaml:"vision"`
	// MaxRounds 最多几轮工具调用，默认 6
	MaxRounds int `json:"max_rounds" yaml:"max_rounds"`
	// TimeoutSeconds 单轮超时，默认 60
	TimeoutSeconds int `json:"timeout_seconds" yaml:"timeout_seconds"`
}
