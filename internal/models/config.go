package models

// Config system config
type Config struct {
	Schema Schema `json:"scheme" yaml:"scheme"`
	// Redis   Redis   `json:"redis" yaml:"redis"`
	Cors  Cors  `json:"cors" yaml:"cors"`
	Log   Log   `json:"log" yaml:"log"`
	DB    DB    `json:"db" yaml:"db"`
	Auth  Auth  `json:"auth" yaml:"auth"`
	Mcp   Mcp   `json:"mcp" yaml:"mcp"`
	Agent Agent `json:"agent" yaml:"agent"`
	Pfm   Pfm   `json:"pfm" yaml:"pfm"`
	Amap  Amap  `json:"amap" yaml:"amap"`
}

// Amap 高德 Web 服务 API（可选）
//
// Key 只放服务端配置，接口不回显。当前只用于逆地理编码；禁用 Key 不影响轨迹采集与 OSM 底图。
type Amap struct {
	// WebServiceKey 高德开放平台「Web服务」Key
	WebServiceKey string `json:"web_service_key" yaml:"web_service_key"`
	// BaseURL 默认 https://restapi.amap.com，测试/代理时可覆盖
	BaseURL string `json:"base_url" yaml:"base_url"`
}

// Pfm PFM 文件后端（可选）
//
// 开启后附件字节存到 PFM，本服务只留元数据（file_id + BLAKE3），于是「记账小票」与
// 「相册自动备份」里的同一张图在物理上只占一份（PFM 按内容去重）。
//
// 一人一凭据：每个用户配自己的 PFM 应用凭据，属主 / 配额 / 回收站都落在该用户名下；
// 没配凭据的用户继续用本地目录（这台服务上的附件仍可正常用）。
type Pfm struct {
	// Enabled 总开关；关掉时行为与旧版完全一致（只落本地）
	Enabled bool `json:"enabled" yaml:"enabled"`
	// BaseURL PFM 地址（如 http://127.0.0.1:10999），不带尾斜杠
	BaseURL string `json:"base_url" yaml:"base_url"`
	// Mode off | auto | require
	//   auto    = 优先存 PFM，失败回退本地并标记 pending（默认）
	//   require = 必须存 PFM，失败即上传失败（不静默降级）
	//   off     = 只用本地
	Mode string `json:"mode" yaml:"mode"`
	// PathPrefix PFM 命名空间根下的相对目录前缀（再按年月分一级）
	PathPrefix string `json:"path_prefix" yaml:"path_prefix"`
	// Users 用户名 → PFM 应用凭据（pfm_app_…）
	//
	// 凭据由 PFM 的 `pfm app-credential create` 签发，只能操作它绑定的那棵子树。
	// 轮换 = 改这里 + 重启；没列出的用户走本地存储。
	Users map[string]string `json:"users" yaml:"users"`
	// TimeoutSeconds 单次 PFM 请求超时（秒），默认 60
	TimeoutSeconds int `json:"timeout_seconds" yaml:"timeout_seconds"`
}

// Schema http server config
type Schema struct {
	Addr string `json:"addr" yaml:"addr"`
	Port uint32 `json:"port" yaml:"port"`
}

// DB 数据库配置
// 当前支持 postgres / sqlite3（mysql 分支未启用）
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
	// AutoModel 是否启用自动选模（L1 意图 / L2 实体 / 执行模型分工）；不填默认关闭
	AutoModel *bool `json:"auto_model" yaml:"auto_model"`
	// MaxRounds 最多几轮工具调用，默认 6
	MaxRounds int `json:"max_rounds" yaml:"max_rounds"`
	// TimeoutSeconds 单轮超时，默认 60
	TimeoutSeconds int `json:"timeout_seconds" yaml:"timeout_seconds"`
}
