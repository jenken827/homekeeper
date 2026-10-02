# 项目开发手册 (Agent 指令版)

## 1. 核心铁律 (Strict Rules)
- **命令代理**：**禁止**直接执行 `go`, `flutter`, `buf`, `mockgen` 等原生命令。必须且只能使用 `bash dev.sh <command>`。
- **协议先行**：任何涉及接口、字段、枚举的变更，**必须先修改** `proto/` 目录下的文件，并立即执行 `bash dev.sh proto` 同步生成的 Go 和 Dart 代码。
- **判空规范**：使用 GORM 时，禁止通过 `if record == nil` 判断记录是否存在。**必须**检查 `errors.Is(err, gorm.ErrRecordNotFound)`。
- **代码限长**：单方法逻辑严禁超过 80 行。若逻辑复杂，必须按职责拆分为私有方法。
- **文档同步**：代码变更后，必须同步更新 `README.md`（接口/配置）、`设计方案.md`（模型/架构）及本手册（方法索引）。**此项为强制要求，不可遗漏，每次任务完成后必须检查。**
- **性能优先**：本项目为前后端分离架构，服务器部署在云端。开发时必须时刻考虑性能优化，避免出现非网络原因导致的前端超长时间等待问题。具体要求：
  - 数据库查询必须添加合理索引，高频查询字段不可遗漏。
  - 多个可并行的请求必须合并或并行发起，禁止不必要的串行等待。
  - 聚合统计类接口必须实现缓存层，数据变更时及时失效缓存。
  - 前端页面加载时避免重复请求相同数据，合理使用状态管理缓存。
  - 涉及数据库操作时，必须检查是否有 N+1 查询问题。

## 2. 目录职责与架构
- `proto/`: 唯一真理源。定义服务契约与生成配置。
- `cmd/`: cobra 命令行入口（`server` / `user` / `version`），业务逻辑不写在这里。
- `bootstrap/`: 基础设施初始化（配置、日志、认证、DB）。
- `internal/db/`: 数据访问层 (DAO)。只负责 CRUD，严禁业务逻辑。
- `internal/service/`: 核心业务逻辑层。负责调度 DB 层并处理复杂逻辑。
- `api/`: ConnectRPC 适配层。负责参数校验、调用 service 并包装响应。
- `server/`: 路由、全局中间件、服务启动。
- `frontend/`: Flutter 客户端。

## 3. 开发标准操作程序 (SOP)
### 3.1 任务启动
1. 执行 `git status --short` 了解当前变更背景。
2. 确认任务影响链路：`Proto -> DB -> Service -> API -> Frontend`。

### 3.2 接口/字段变更流程
1. 修改 `.proto` 文件。
2. 运行 `bash dev.sh proto`。
3. 后端：更新 `db` -> `service` -> `api`。
4. 前端：更新 `ServerRepository` -> `Bloc` -> `UI`。

### 3.3 提交前自检
- 是否使用了 `dev.sh` 进行编译和测试？
- 所有的 `toProto3Json` 和 `mergeFromProto3Json` 是否已正确处理？
- 是否有新增的公共方法未记录到“方法索引”？

## 4. 关键技术细节
- **前端 JSON**: 严禁手写 `toJson/fromJson`，必须使用 Protobuf 提供的 Proto3Json 系列方法。
- **鉴权**: RPC 默认走 `AuthInterceptor`（校验自签 JWT）；新增**公开**接口必须登记到
  `server/middleware/auth.go` 的 `publicProcedures` 白名单，否则会被鉴权拦截。
- **用户标识**: `api.getUserId(ctx)` 返回用户 id 的十进制字符串，业务表 `user_id` 列存同一形式。
- **REST 兼容**: 仅在 `.proto` 中声明 `google.api.http` 的方法支持 REST 路径。
- **构建脚本**: 后端编译使用 `bash dev.sh build`（注入 Git 版本，输出 `./pfm`），
  运行使用 `bash dev.sh run`；前端构建统一使用 `bash dev.sh build <platform>`，Web/PWA 为 `bash dev.sh build web`。
- **后端命令行（cobra）**: `./money-tracker server -d ./data` 启动；`./money-tracker version` 查看版本；
  `./money-tracker user add|reset-password|delete <用户名>` 管理账号（`delete` 会连同该用户的业务数据一起硬删除，不可恢复）。
  不带子命令时等同 `server`。
  版本号由 `dev.sh build` 通过 `-ldflags -X jenken827.com/jenken827/money-tracker/globals.Version=` 注入。
- **平台隔离（Web）**: Web 端不可用 `dart:io` 与 `webview_flutter`，因此
  - 平台判定必须走 `kIsWeb` / `defaultTargetPlatform`（见 `lib/utils/platform.dart`），禁止 import `dart:io`；
  - 平台相关实现用条件导入分发（如 `export 'x_io.dart' if (dart.library.js_interop) 'x_web.dart';`），Web 实现单独成文件；
  - 新增依赖前先确认是否支持 Web，避免 Web 构建直接失败。
- **本地认证**: 密码 bcrypt 存 `users.password_hash`；JWT HS256 由 `auth.jwt_secret` 签发，
  并带 `ver`（`users.token_version`），`AuthInterceptor` 每请求比对一次主键读取的版本号，
  改密码/重置密码即让旧 token 全部失效。注册接口关闭，账号只能用 `money-tracker user add` 创建
  （不从配置文件播种，避免密码明文落盘）。
  **首个用户创建时会自动接管旧 Casdoor 遗留的历史数据**（按 user_id 改挂 7 张业务表）。
- **Web/PWA**: PWA 安装与 `flutter_secure_storage`（WebCrypto）需要 HTTPS（localhost 除外）；
  Web 端登录与原生完全一致（普通 HTTP 请求），不再有 OAuth 跳转。

## 5. 方法索引与维护
**此索引为强制维护项，每次任务完成后必须检查是否需要更新。**

后端公共方法索引统一维护在项目根目录的 `method_index.md` 文件中。新增或修改后端公共方法时，直接更新该文件。

## 6. 文档维护规则
每次改动代码后，**必须**检查以下文档是否需要同步更新：

1. **`README.md`**：API 路由、存储驱动、配置项变更。
2. **`agent.md`**：方法索引更新、开发规范微调。
3. **`设计方案.md`**：数据模型、架构设计、接口变更。
4. **`method_index.md`**（项目根目录）：新增或修改后端公共方法、修改方法签名时必须更新。

**文档维护不可遗漏，它是代码可维护性的基础。忽视文档更新等同于未完成开发任务。**
