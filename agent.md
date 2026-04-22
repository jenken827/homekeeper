# 项目开发手册 (Agent 指令版)

## 1. 核心铁律 (Strict Rules)
- **命令代理**：**禁止**直接执行 `go`, `flutter`, `buf`, `mockgen` 等原生命令。必须且只能使用 `bash build.sh <command>`。
- **协议先行**：任何涉及接口、字段、枚举的变更，**必须先修改** `proto/` 目录下的文件，并立即执行 `bash build.sh proto` 同步生成的 Go 和 Dart 代码。
- **判空规范**：使用 GORM 时，禁止通过 `if record == nil` 判断记录是否存在。**必须**检查 `errors.Is(err, gorm.ErrRecordNotFound)`。
- **代码限长**：单方法逻辑严禁超过 80 行。若逻辑复杂，必须按职责拆分为私有方法。
- **文档同步**：代码变更后，必须同步更新 `README.md`（接口/配置）、`设计方案.md`（模型/架构）及本手册（方法索引）。

## 2. 目录职责与架构
- `proto/`: 唯一真理源。定义服务契约与生成配置。
- `bootstrap/`: 基础设施初始化（配置、日志、DB、鉴权中心）。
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
2. 运行 `bash build.sh proto`。
3. 后端：更新 `db` -> `service` -> `api`。
4. 前端：更新 `ServerRepository` -> `Bloc` -> `UI`。

### 3.3 提交前自检
- 是否使用了 `build.sh` 进行编译和测试？
- 所有的 `toProto3Json` 和 `mergeFromProto3Json` 是否已正确处理？
- 是否有新增的公共方法未记录到“方法索引”？

## 4. 关键技术细节
- **前端 JSON**: 严禁手写 `toJson/fromJson`，必须使用 Protobuf 提供的 Proto3Json 系列方法。
- **鉴权**: RPC 默认走 `AuthInterceptor`，敏感接口需确保鉴权开启。
- **REST 兼容**: 仅在 `.proto` 中声明 `google.api.http` 的方法支持 REST 路径。
- **构建脚本**: 后端编译使用 `bash build.sh build` (注入 Git 版本)，运行使用 `bash build.sh run`。

## 5. 方法索引与维护
*(新增公共方法时请在此记录，方便复用)*
- [ ] 示例方法: `db.GetUserByID` - 根据ID获取用户

## 6. 文档维护规则
每次改动代码后，必须检查以下文档是否需要同步更新：
1. **`README.md`**: API 路由、存储驱动、配置项变更。
2. **`agent.md`**: 方法索引更新、开发规范微调。
