[English](README.en.md) | 简体中文

# 生活管家（Homekeeper）

<p align="center">
  <img src="frontend/resources/icon/png/icon-512.png" width="120" alt="Homekeeper 应用图标" />
</p>

<p align="center">
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL--3.0-blue.svg" alt="License: AGPL-3.0"></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white" alt="Go 1.26+">
  <img src="https://img.shields.io/badge/Flutter-3.47-02569B?logo=flutter&logoColor=white" alt="Flutter 3.47">
</p>

Homekeeper（生活管家）是一款可自托管的家庭生活管家：以记账为核心，同时管理家里的物品库存、临期食品、随手记与日常事务。后端使用 Go + ConnectRPC，前端使用 Flutter；数据集中在自己的服务器上，Android、iOS、HarmonyOS NEXT、Windows、macOS、Linux 与 Web（PWA）共享同一账号。

_A self-hosted family life manager for expense tracking, home inventory, notes, and everyday chores — with multi-device sync and an AI assistant._

## 功能特性

### 资金管理

- **记账**：支出 / 收入 / 转账，支持资产账户、分类、标签、日期、备注与位置描述。
- **流水**：按类型（支出 / 收入 / 转账）及分类 / 账户 / 标签 / 日期筛选。
- **统计**：月度 / 年度 / 自定义区间收支汇总，分类占比、账户分布、标签分布。
- **资产账户**：自定义图标、颜色与当前余额；支持「普通」与「往来（先用后付）」两类账户，资产页展示资产 / 负债 / 净资产。
- **分类与标签**：分类收支通用；新账号自动生成 16 个常用分类，之后均可编辑 / 删除；标签多对多关联交易。
- **周期性记账**：固定收支按 cron 表达式自动记账。
- **往来（挂账）**：借贷、垫付报销、信用卡 / 白条等先用后付。一次发生可多次结算，一次结算也可冲抵多笔（多对多核销），支持利息与减免；往来型账户与流水双向自动镜像，结算按发生日期 FIFO 核销。统计上本金与结算不计入收支，利息 / 手续费计入。

### 物品管理

- **物品与批次**：记录名称、分类、位置、数量、到期日；同一物品可有多批次，余量按批次汇总。
- **动作可追溯**：消耗（先进先出）、盘点纠偏、借出 / 归还、丢弃 / 送人 / 退役、换位置；每次变动都有只追加的流水记录。
- **临期与查重**：临期列表、买前查重、缺货筛选。
- **图片**：物品可挂多张图片并设置封面；小票图片可随采购入库自动挂到物品。
- **分类推断**：新建物品或 AI 入库时按名称推断分类，猜不出则留空。

### 日程管理（随手记）

- **日记本与记录**：文字、待办、表格、图片、语音、任意文件；日记本可私有或共享给群组。
- **内置待办本**：发消息即自动成为待办；标题以 `mm.dd` 开头的待办自动进入日程提醒，可设为每年提醒（生日等长驻待办）。
- **内置随手记本**：每个账号自带一个「随手记」日记本，可直接写文字、待办、表格、图片、语音与文件。
- **整理**：关键词搜索、回收站、日历视图，旧记录可改展示时间。
- **位置轨迹（前台）**：打开 App 时记录当前位置，前台移动达到阈值后追加轨迹点；本地加密队列、弱网补传、按客户端点 id 幂等。位置是独立数据，不需要先写日记。

### 家庭共享

- 群组创建者可把资金账户 / 库存物品共享给成员，并按成员设置只读（READ）或可记账（WRITE）。
- 私有与群组数据在列表、统计中分开；流水只有记账人本人能改 / 删。
- 附件可见性跟随其挂载的数据：共享物品 / 账户的图片对群组成员可见。

### AI 助手

- 应用内 AI 对话页（右下角悬浮按钮，或「设置 → AI 助手」），用一句话完成记账、转账、建账户、查流水、管理分类 / 标签 / 定期任务、查库存与往来。
- 支持文字、语音、图片输入；物品照片默认只存为附件，小票识图需在消息里写 `ocr:n` 指定第几张。
- 对话与图片保存在服务端，换设备可继续；一轮对话是服务端任务，客户端断开、切后台或断网也会跑完并落库。
- 模型统一在服务端配置，所有账号共用；外部客户端也可通过 MCP 端点调用同一套工具。

### 多端与外观

- Android、iOS、HarmonyOS NEXT（5.x 及以上 / API 17+）、Windows、macOS、Linux、Web（PWA）。
- 浅色 / 深色 / 跟随系统，多种主题色；中文 / 英文。
- Web 端可安装、离线可用；渲染引擎与字体本地化，不依赖 gstatic。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端语言 | Go 1.26 |
| 通信协议 | ConnectRPC（兼容 gRPC / HTTP / REST，REST 由 Vanguard Transcoder 提供） |
| ORM | GORM |
| 数据库 | SQLite（默认）／PostgreSQL |
| 接口定义 | Protobuf（`protoc-gen-go` / `protoc-gen-connect-go` / `protoc-gen-sgorm`），ORM 实体由 proto 生成 |
| 前端框架 | Flutter 3.47 / Dart 3.13（常规平台）；OHOS Flutter 3.47.9（HarmonyOS） |
| 前端状态管理 | flutter_bloc / Cubit |
| 前端路由 | go_router（代码生成，hash 模式） |
| 前端网络 | Dio |
| 本地存储 | Hive CE + Flutter Secure Storage |
| 认证 | 自建用户表 + bcrypt 密码哈希 + 自签 JWT（HS256）；可选 Authentik / OIDC |
| Web / PWA | Flutter Web + Service Worker（offline-first）+ Web App Manifest |

## 项目结构

```text
homekeeper/
├── api/                 # ConnectRPC 适配层
├── bootstrap/           # 配置、日志、数据库与路由装配
├── cmd/                 # 命令行入口（server / user / mcp / pfm / version）
├── config.example.yaml  # 配置文件示例
├── dev.sh               # 后端开发与构建入口
├── internal/
│   ├── agent/           # 模型客户端与工具循环
│   ├── ai/              # AI 编排
│   ├── auth/            # 本地认证与 OIDC
│   ├── db/              # GORM 数据访问层
│   ├── mcp/             # MCP 工具
│   ├── pfm/             # PFM 附件后端
│   ├── providers/       # 模型提供商预设
│   └── services/        # 业务逻辑
├── proto/wsp/native/    # Protobuf 接口定义（唯一来源）
├── server/              # 路由、中间件与响应封装
├── frontend/            # Flutter 客户端
│   ├── lib/             # api / blocs / pages / router / services / widgets 等
│   ├── resources/       # 图标与启动图源文件
│   ├── web/             # PWA 配置、图标与字体回退分片
│   └── dev.sh           # 前端开发与构建入口
└── main.go              # 后端入口
```

`proto/gen/`、`frontend/lib/proto/` 等生成物不入库，克隆后需要执行一次 `bash dev.sh proto`。

## 快速开始

### 环境要求

- **Go 1.26+**
- **buf** 与 Protobuf 插件（生成 Go / Dart 代码）
- **Flutter 3.47.x / Dart 3.13.x**，通过 [puro](https://pub.dev/packages/puro) 管理；`frontend/dev.sh` 内部调用 `puro flutter`
- 可选：HarmonyOS NEXT 工具链（构建 HAP）

代码生成插件（确保在 `PATH` 中）：

```bash
# buf：https://buf.build/docs/installation
go install github.com/bufbuild/buf/cmd/buf@latest

# Go 代码生成插件（版本与 go.mod 对应）
go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.11
go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.19.1
go install github.com/jenken827/protoc-gen-sgorm/cmd/protoc-gen-sgorm@v0.1.1

# Dart 代码生成插件（与 protobuf 运行时配对）
dart pub global activate protoc_plugin 25.1.0
```

### 1. 获取代码并生成协议代码

```bash
# 二选一
git clone https://github.com/jenken827/homekeeper.git
git clone https://gitcode.com/jenken827/homekeeper.git
cd homekeeper
bash dev.sh proto
```

### 2. 启动后端

```bash
cp config.example.yaml data/config.yaml
# 编辑 data/config.yaml，至少把 auth.jwt_secret 改为随机长字符串

bash dev.sh build
./homekeeper -d ./data user add alice   # 交互输入密码，创建账号
./homekeeper -d ./data                  # 启动服务，默认监听 127.0.0.1:10998
```

注册接口默认关闭，账号通过命令行或 OIDC 首次登录创建。常用命令：

```bash
./homekeeper -d ./data user reset-password alice
./homekeeper -d ./data user delete alice   # 同时硬删除该用户的全部业务数据，不可恢复
./homekeeper version
```

非交互场景（脚本 / CI）可以通过管道输入密码：

```bash
printf 'pass123\npass123\n' | ./homekeeper -d ./data user add bob
```

### 3. 运行前端

```bash
cd frontend
bash dev.sh get                                             # 安装依赖
puro flutter pub run flutter_iconpicker:generate_packs -p material   # 生成图标包
bash dev.sh build_runner                                    # 生成路由、Hive 适配器等
bash dev.sh run                                             # 运行到默认设备
bash dev.sh run chrome                                      # 运行 Web 版
```

> 图标包只生成 `material`；其他图标包在当前 Flutter 版本下无法编译。
> 前端构建统一走 `frontend/dev.sh`，不要直接执行 `flutter build`，构建号与产物命名由脚本处理。

### 4. 构建发布包

```bash
bash dev.sh build android   # Android APK（arm64-v8a）
bash dev.sh build ios       # iOS
bash dev.sh build windows   # Windows
bash dev.sh build macos     # macOS
bash dev.sh build linux     # Linux
bash dev.sh build web       # Web / PWA，产物在 frontend/build/web
```

`HOMEKEEPER_VERSION=1.0.58 bash dev.sh build` 可覆盖后端二进制注入的版本号；不设置时使用「日期-commit」的默认版本，CI 发布时会传入 tag 版本。

推送 `v<版本>` tag（如 `v1.0.58`，须与 `frontend/pubspec.yaml` 的版本一致）会触发 GitHub Actions：从上一个 tag 到当前 tag 的 diff 判断改动范围，只构建改动的一侧（首个 tag 会两端都构建；只改文档或 CI 配置时不会构建或发布），然后发布到 GitHub Releases。Android 构建 arm64-v8a APK，Windows 构建 x64 zip，后端构建 Linux amd64 服务端包（二进制、示例配置和 LICENSE）；`proto/` 与根目录 `dev.sh` 的变化同时触发两端。Actions 页面手动触发且不填 tag 时只构建、不发布。

发布资产文件名里的 `_client_` / `_server_` 标明客户端还是服务端；Linux 同平台同时提供客户端和服务端时可自动区分。

### Web / PWA

```bash
cd frontend
WEB_API_BASE_URL=https://api.example.com bash dev.sh build web
WEB_BASE_HREF=/homekeeper/ bash dev.sh build web     # 部署在子路径
WEB_WASM=1 bash dev.sh build web                     # WebAssembly 构建
```

| 环境变量 | 作用 |
|----------|------|
| `WEB_BASE_HREF` | 部署在子路径时的 base href |
| `WEB_API_BASE_URL` | 编译期注入默认 API 地址，应用内仍可覆盖 |
| `WEB_WASM` | 设为 `1` 改用 WebAssembly 构建（保留 JS 回退路径） |

部署要求：

- **HTTPS**：PWA 安装与 `flutter_secure_storage`（WebCrypto）都要求安全上下文，`localhost` 除外。
- **静态托管**：`build/web` 是纯静态站点，路由为 hash 模式，无需 SPA 回退。
- **压缩**：静态服务应开启 gzip / brotli。
- **CORS**：前后端分离部署时，后端 `cors.allow_origins` 需包含 Web 站点地址（默认 `*`）。

### HarmonyOS NEXT

HAP 只运行在 HarmonyOS NEXT（5.x 及以上 / API 17+）；HarmonyOS 4.x 及更早版本使用 Android APK。

- 准备独立的 OHOS Flutter（3.47.9+ohos 或兼容版本），不要覆盖 puro 管理的普通 Flutter。
- 准备 HarmonyOS Command Line Tools（或 DevEco Studio 自带工具链）与 JDK 17+，并确保 `ohpm`、`hvigorw`、`hdc`、`node` 在 `PATH` 中。
- 真机安装必须使用已签名的 HAP；签名材料放在 `frontend/ohos/.sign/`（已忽略，不入库）。

```bash
export OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter
export HOS_SDK_HOME=/path/to/command-line-tools/sdk   # 或 DEVECO_SDK_HOME
cd frontend
bash dev.sh build ohos                               # 默认 Release + DevEco 自动签名
bash dev.sh run-ohos                                 # 安装并运行到已连接真机
OHOS_CODESIGN=0 bash dev.sh build ohos               # 仅编译验证（产物未签名，不可安装）
```

更多细节（手动签名、走 `hdc` 安装所需的调试证书 / Profile、依赖补丁等）见 [frontend/README.md](frontend/README.md)。

## 配置说明

配置文件默认位于 `<数据目录>/config.yaml`，示例见 [config.example.yaml](config.example.yaml)。

| 配置 | 说明 |
|------|------|
| `scheme.addr` | 服务监听地址，默认 `127.0.0.1` |
| `scheme.port` | 服务监听端口，默认 `10998` |
| `db.type` | 数据库类型：`sqlite3`（默认）/ `postgres` |
| `db.name` | SQLite 文件名或 PostgreSQL 数据库名 |
| `db.addr` / `db.port` / `db.user` / `db.password` | PostgreSQL 连接信息（SQLite 不需要） |
| `log.logger.filename` / `log.level` | 日志文件与级别 |
| `cors.allow_origins` / `allow_methods` / `allow_headers` | CORS 配置 |
| `auth.jwt_secret` | JWT 签名密钥；务必改为随机长字符串。留空则每次启动随机生成，重启后旧 token 失效 |
| `auth.jwt_expire_hours` | token 有效期（小时），默认 720（30 天） |
| `auth.local_login_enabled` | 本地密码登录开关；启用 OIDC 时未显式配置则默认关闭 |
| `auth.oidc.*` | 可选 OIDC 登录配置 |
| `mcp.*` | MCP 端点开关、写权限、超时与限流 |
| `agent.*` | AI 助手模型配置（服务端统一配置） |
| `amap.*` | 可选高德 Web 服务 Key，用于位置点逆地理编码 |

- 示例配置默认使用 SQLite，零配置可用；需要时切换为 PostgreSQL。
- 表结构由服务启动时自动迁移，无需手写 SQL。
- 账号不通过配置文件创建，密码不会以明文写入 `config.yaml`。

## 认证与账号

- 账号由 `users` 表管理：bcrypt 密码哈希、自签 HS256 JWT。
- 注册接口关闭；账号通过 `./homekeeper -d ./data user add` 或 OIDC 首次登录创建。
- 修改 / 重置密码会使该用户已签发的所有 token 失效（当前设备会拿到新签发的 token）。
- `user delete` 会在一个事务内硬删除该用户的全部业务数据，**不可恢复**。

### 接入 Authentik / OIDC

`auth.oidc.enabled: true` 后可使用任意标准 OIDC Provider 登录。以 Authentik 为例：

```yaml
auth:
  local_login_enabled: false
  oidc:
    enabled: true
    issuer: "https://auth.example.com/application/o/homekeeper/"
    client_id: "homekeeper"
    client_secret: "replace-with-oidc-client-secret"
    redirect_url: "https://homekeeper.example.com/auth/oidc/callback"
    scopes: ["openid", "profile", "email"]
    allowed_groups: ["homekeeper-users"]
    auto_create_users: true
    link_existing_by_username: true
```

- 在 Authentik 中为 Homekeeper 单独创建 Provider / Application，回调地址填 `redirect_url`；需要限制访问时把 Application 绑定到对应组，或配置 `allowed_groups`（ID token 需包含组声明）。
- 首次 OIDC 登录按 `(issuer, subject)` 关联本地用户；本地已有同名且未绑定的用户默认自动关联，没有则自动建号。
- 客户端使用 Homekeeper 自己签发的 JWT，不直接持有 OIDC Provider 的 token。
- 启用 OIDC 且未显式配置 `local_login_enabled` 时，普通用户的本地密码登录默认关闭；命令行仍可管理账号。需要临时恢复本地密码登录时可显式设为 `true`。

## AI 助手与 MCP

### 模型配置

模型配置只在服务端 `config.yaml` 的 `agent:` 段，配一次所有账号共用；应用与 `/web` 只读不写，改完重启服务生效。

```yaml
agent:
  provider: "deepseek"       # openai / deepseek / dashscope / moonshot / ... / anthropic / gemini / custom
  base_url: ""               # 留空使用提供商默认地址；自定义时 OpenAI 兼容填到 /v1
  api_key: "sk-..."
  model: "deepseek-chat"     # 需支持 function calling
  asr_model: ""              # 可选：语音转写模型
  vision: true               # 是否允许图片输入
  auto_model: false
  max_rounds: 6
  timeout_seconds: 60
```

| 项 | 说明 |
|----|------|
| 提供商 | 内置 OpenAI、DeepSeek、通义千问、Moonshot、智谱、硅基流动、火山方舟、百度千帆、腾讯混元、OpenRouter、Groq、OpenCode Go、Ollama、Anthropic、Gemini，以及自定义 |
| 接口地址 | `provider` 自带默认地址，`base_url` 可覆盖。OpenAI 兼容填到 `/v1`，Anthropic 填到 `/v1`，Gemini 填到 `/v1beta` |
| 主模型 | 需要支持 function calling / tool use |
| API Key | 只存在配置文件里；接口只返回「是否已设置」 |
| 语音识别模型 | OpenAI 兼容服务用 `whisper-1` / `gpt-4o-*-transcribe`；Gemini 用原生音频；Anthropic 暂不支持语音 |
| 图片理解 | 开启后允许发送小票 / 支付截图，需要模型支持视觉 |
| 自动选择模型 | 见下节 |

协议由提供商决定：OpenAI 兼容走 `/chat/completions`，Anthropic 走 `/v1/messages`，Gemini 走 `generateContent`。服务端会把工具 schema 转成各家格式，模型只负责选工具和填参数；金额换算、账户 / 分类匹配、库存扣减仍由服务端完成。

语音：客户端录 16kHz 单声道 WAV，上传后由服务端转写；Web 端麦克风需要 HTTPS（`localhost` 除外）。图片最多 4 张，客户端上传原图（单张上限 10MB、合计 12MB）；列表缩略图由服务端生成。

只有票据才识别：默认发图只存为附件，要识别就在消息里写 `ocr:n` 指定第几张图，例如「这张小票帮我记一下 ocr:1」。多张可写 `ocr:1,3`。

AI 一轮对话里上传的图片会自动挂到该轮新建的流水与物品上（物品的首张图片作为封面）；也可以在流水 / 物品详情里手动补图。

### 自动选择模型

`agent.auto_model: true` 时，服务端会用主模型读取该提供商的模型列表，按任务分层（界面上可点「重新分析模型」重算）：

| 层 | 任务 | 偏好 |
|----|------|------|
| L1 | 意图路由 | 便宜、快的小模型 |
| L2 | 实体对齐（账户 / 分类 / 标签 / 物品） | 擅长分类与语义匹配的模型，或 embedding 模型 |
| L3 | 槽位抽取 / 常规执行 | 支持 tool calling 的通用模型 |
| L4 | 长句、图片、复杂对话兜底与回执 | 能力更强的主模型 |

分析结果按账号缓存在服务端（换设备不用重算），界面上会显示「哪一层用了哪个模型」。主模型返回的分工不可用时，会按模型名规则回退。不勾选时只用指定的主模型，不做额外分层调用。

### 网页版 `/web`

服务内置一页轻量 Web 界面：`http://<host>:<port>/web`。用应用账号登录（HttpOnly Cookie），可以看库存、和 AI 对话、查看当前的模型配置（只读，配置在服务端）。

### MCP 端点

同一套工具也通过 MCP 暴露给 Claude Desktop、自研语音助手等外部客户端；应用内的 AI 对话不走这个端点，也不需要用户配置地址或令牌。

```yaml
mcp:
  path: /mcp
  allow_write: false        # 外部客户端默认只读
  call_timeout_seconds: 30
  token_rate_per_minute: 120
  # allow_origins: ["http://localhost:3000"]   # 浏览器客户端才需要
```

外部客户端的写操作要**两层开关**同时打开：`mcp.allow_write` 与令牌自身的 `--write`。应用内 AI 使用登录态，不受这两个开关限制。

```bash
./homekeeper -d ./data mcp token add --user 1 --name voice --write
./homekeeper -d ./data mcp token list
./homekeeper -d ./data mcp token revoke 3
```

明文只在创建时输出一次；库里只存 SHA-256。令牌可单独撤销，撤销立即生效。

```json
{
  "mcpServers": {
    "homekeeper": {
      "type": "http",
      "url": "http://<host>:<port>/mcp",
      "headers": { "Authorization": "Bearer mt_xxx" }
    }
  }
}
```

协议同时支持 modern（无状态，`2026-07-28`）与 legacy（`initialize` 握手，`2025-11-25` / `2025-06-18`）。

### 内置工具

<details>
<summary>展开查看 AI / MCP 工具列表</summary>

| 工具 | 读 / 写 | 说明 |
|------|---------|------|
| `list_accounts` | 读 | 账户列表、余额、近 30 天使用次数 |
| `query_spending` | 读 | 按区间查收支聚合值 |
| `list_transactions` | 读 | 查逐笔流水（可按账户 / 分类 / 类型 / 日期过滤） |
| `list_categories` / `list_tags` | 读 | 分类、标签 |
| `list_recurring_tasks` | 读 | 定期记账任务 |
| `deal_summary` / `list_deals` | 读 | 往来汇总与列表 |
| `inventory_search` / `inventory_detail` | 读 | 库存列表、单物品的批次与流水 |
| `check_before_buy` / `expiring_soon` | 读 | 买前查重、临期列表 |
| `list_receipts` | 读 | 待确认单据 |
| `log_expense` | 写 | 记一笔支出 / 收入，支持 `account_hint`、标签、自动选账户 |
| `transfer_money` | 写 | 账户间转账 |
| `create_account` / `update_account` | 写 | 新建 / 修改账户 |
| `create_category` / `create_tag` | 写 | 新建分类 / 标签 |
| `update_category` | 写 | 改分类名 / 颜色 / 图标 |
| `delete_category` / `delete_tag` | 写 | 删除分类 / 标签（流水置空 / 关联清理） |
| `update_transaction` / `delete_transaction` | 写 | 改 / 删流水 |
| `create_recurring_task` / `delete_recurring_task` | 写 | 定期记账 |
| `create_deal` / `settle_deal` | 写 | 往来发生与结算 |
| `log_purchase` | 写 | 采购 / 小票，可带多行明细，默认落草稿 |
| `confirm_receipt` | 写 | 草稿确认成交易（幂等） |
| `delete_receipt` | 写 | 删除未入账的草稿单据 |
| `log_consume` / `log_adjust` | 写 | 库存消耗（FIFO）、盘点纠偏 |
| `set_lot_state` | 写 | 借出 / 归还 / 丢弃 / 送人 / 退役等批次状态 |
| `set_expiry` / `move_item` | 写 | 到期日、存放位置 |
| `note_search` | 读 | 按关键词搜索随手记（可按日记本过滤） |
| `note_create` | 写 | 新建随手记（文字 / 待办）；未指定日记本时待办优先用内置待办本 |

</details>

`log_purchase` 把「一次采购」当单据处理：整单金额与行明细分开存，行金额与整单金额都齐时会校验合计。草稿不产生交易，确认后才入账。`stock=true` 时行项目落成库存批次，记账和库存共用同一张单据。

库存侧的口径与记账一致：工具只做参数校验和调用 service，FIFO 扣减、盘点差额、过期判定都在服务端算好。`log_consume` 的 `all=true` 表示「没了 / 吃完了」，不要让模型自己估数量；`log_adjust` 传的是**实际数量**而不是增减量；`set_lot_state` 进入丢弃 / 送人 / 过期 / 丢失 / 退役时会清零批次余量并记负流水，借出只改状态不动数量，归还后还能继续消耗。

设计取向：金额单位是**元**（不是分）；分类与账户按**名字**匹配，匹配不到或多个命中时返回候选让模型反问用户，而不是猜。用户没说账户时，`log_expense` 会依次尝试原话线索、近 30 天最常用账户，最后才让用户选。

### 安全默认值

- 外部 MCP 只读令牌看不到写工具，也调用不了。
- 应用内 AI 使用登录 JWT，对话按账号隔离；模型密钥只存在服务端配置文件里，接口只返回「是否已设置」。
- 审计日志只记工具名、时间、分类 / 账户名等定位信息，**不记金额与备注**。
- 建议只在内网或受保护的网关之后暴露 MCP 端点，不要直接开到公网。

## 可选集成

### 附件存储到 PFM

默认附件落本地数据目录。每个用户可在客户端「设置 → PFM 存储」中填写自己的 [PFM](https://github.com/jenken827/pfm)（Personal File Manager；[GitCode 镜像](https://gitcode.com/jenken827/pfm)）地址和目录前缀，并在浏览器中完成授权：

- Homekeeper 只在收到授权结果后保存该用户自己的应用凭据；凭据用实例级 AES-GCM 密钥加密存进数据库。
- 未连接 PFM 的用户继续使用本地附件目录；已连接后新附件优先存 PFM，上传失败回退本地并标记待同步，下次读取时自动补传。
- PFM 侧授权以当前登录的 PFM 用户身份，在指定前缀目录下创建应用凭据，只能访问该目录子树。
- 断开绑定只删除本地保存的凭据；要彻底收回权限，请到 PFM 的「设置 → 应用凭据」撤销 `homekeeper` 凭据。断开后此前已存到 PFM 的旧附件在重新连接前无法读取。
- 存量附件迁移（可分批、可重跑，需要用户先完成连接）：

```bash
./homekeeper -d ./data pfm migrate --user alice --dry-run      # 先看要搬多少
./homekeeper -d ./data pfm migrate --user alice                # 搬迁并回填指针（保留本地副本）
./homekeeper -d ./data pfm migrate --user alice --purge-local  # 搬完删本地副本
./homekeeper -d ./data pfm prune-local --user alice            # 清理已迁移的本地副本（--dry-run 只统计）
```

### 位置轨迹与高德逆地理编码

位置轨迹只做前台采集：打开 App 时取一次当前位置，前台移动达到阈值后追加轨迹点；切到后台 / 锁屏暂停，回到前台再补取一次。Web 端只在页面打开时记录。

- 客户端只上传 WGS-84，服务端同时保存 WGS-84 与换算后的 GCJ-02；OSM 底图用 WGS-84，高德逆地理编码用 GCJ-02。
- 轨迹点先写入本地加密队列，弱网时保留，联网后批量上传；服务端按 `(user_id, client_point_id)` 幂等。
- 地图默认使用 OpenStreetMap，需保留其署名。高德 Web 服务 Key 只用于用户点开某个点时的逆地理编码，结果缓存到该点。
- Android / iOS 只声明「使用期间」定位权限；macOS 走系统定位授权；Web 定位要求 HTTPS（`localhost` 除外）。
- 未配置高德 Key 时，定位采集、两种坐标与 OSM 底图照常工作，只是不解析地址。

在 `config.yaml` 的 `amap:` 段配置高德开放平台的 **Web 服务** Key（服务端使用，不放进前端，不需要数字签名）：

```yaml
amap:
  web_service_key: ""
  base_url: "https://restapi.amap.com"
```

> 高德 Web 服务 Key 与 JS API / Android / iOS Key 不通用；当前 OSM 是唯一交互式底图，高德只做逆地理编码。

## 部署

服务端是一个二进制加一个数据目录，前端是纯静态站点。

### 后端

1. 执行 `bash dev.sh build` 生成 `./homekeeper`（自动注入 Git 版本号）。
2. 把二进制、`config.yaml` 与数据目录部署到目标主机，用 `-d` 指定数据目录。
3. 用 systemd / supervisor / 容器等方式托管进程。数据目录包含数据库、附件与日志，需要持久化并定期备份。
4. 默认监听 `127.0.0.1:10998`；需要直接对外时修改 `scheme.addr`，更推荐放在反向代理之后。

### 前端（Web）

1. 构建时注入 API 地址：`WEB_API_BASE_URL=https://api.example.com bash dev.sh build web`。
2. 把 `frontend/build/web` 作为静态站点发布，开启 HTTPS 与压缩（gzip / brotli）。
3. 路由为 hash 模式，无需 SPA 回退。
4. 前后端不同源时，后端 `cors.allow_origins` 需包含前端站点地址。
5. 反向代理需要转发原始 `Host` 与 `X-Forwarded-Proto`。

### 数据库与安全

- 默认 SQLite（`db.type: sqlite3`），零配置；可切换 PostgreSQL（`db.type: postgres`）。
- 表结构由服务启动时自动迁移。
- 将 `auth.jwt_secret` 设为随机长字符串。
- 不要将 MCP 端点直接暴露到公网；放在内网或受保护的网关之后。
- 定期备份数据目录与数据库。

## 已知限制

- Web 端沿用移动端布局（底部导航），暂未做宽屏 `NavigationRail` 响应式改造。
- 未实现预算、多币种、数据导入 / 导出 / 备份界面。
- 随手记不支持离线写入（打开和保存都需要连接服务端）。
- 日程提醒是应用内列表，没有系统到期推送 / 本地通知。
- 随手记的语音是 16kHz 单声道 WAV；文件是「下载后保存」，不直接交给系统应用打开。
- 库存分类使用类似 `food/noodle` 的路径值，位置是自由文本。
- 没有到期推送与购物清单；临期 / 缺货在物品管理里通过筛选和列表查看。
- HarmonyOS 端仅支持 HarmonyOS NEXT（5.x 及以上 / API 17+）。

## 参与贡献

欢迎通过 Issue 反馈问题或建议。提交 PR 前建议先开 Issue 讨论；请保持改动聚焦，并同步更新相关文档。

## 许可证

本项目基于 [GNU Affero General Public License v3.0](LICENSE)（AGPL-3.0）开源。

如果你修改了本项目并通过网络向用户提供服务，AGPL-3.0 要求向这些用户提供对应的源代码。
