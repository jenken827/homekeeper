/// 编译期注入的应用配置（flutter build --dart-define=KEY=VALUE）
library;

/// 默认 API 地址
///
/// 构建时通过 `--dart-define=API_BASE_URL=https://...` 注入（dev.sh build web 支持
/// `WEB_API_BASE_URL` 环境变量）。应用内配置过 serverUrl 时以应用内配置为准，
/// 因此它只是一个"开箱即用"的默认值，仍可在登录页覆盖。
const String defaultApiBaseUrl = String.fromEnvironment('API_BASE_URL');
