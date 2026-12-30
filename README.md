# 生活管家（homekeeper）

一款跨平台家庭生活管家：以记账为核心，同时管理家里的物品库存、临期食品与日常事务。
支持 Android、iOS、HarmonyOS NEXT（5.x 及以上 / API 17+）、Windows、macOS、Linux 及 Web（PWA）多端运行，
后端 Go + ConnectRPC + GORM，前端 Flutter，前后端分离、服务端集中存储，多端共享同一账号数据。

## 文档导航

| 文档 | 内容 |
|------|------|
| **README.md**（本文） | 项目概况、功能、快速开始、配置、部署 |
| `开发规范` / `设计说明` / `排错记录` | 开发规范、设计方案、排错手册 —— 在**项目文档**（与本项目同名的那份），不在本仓库 |
| [frontend/README.md](frontend/README.md) | 前端目录与构建细节补充 |

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端语言 | Go 1.25 |
| 通信协议 | ConnectRPC（兼容 gRPC / HTTP / REST，REST 由 Vanguard Transcoder 提供） |
| ORM | GORM |
| 数据库 | SQLite（`db.type: sqlite3`，本地默认）／PostgreSQL（本机生产部署） |
| 接口定义 | Protobuf（`protoc-gen-go` / `protoc-gen-connect-go` / `protoc-gen-sgorm`）；ORM 实体由 proto 生成到 `internal/entity/` |
| 前端框架 | Flutter（常规平台 3.47.6 / Dart 3.13.5，经 puro 管理；鸿蒙用 OHOS Flutter 3.47.9） |
| 前端状态管理 | flutter_bloc / Cubit |
| 前端路由 | go_router（代码生成，hash 模式） |
| 前端网络 | Dio |
| 本地存储 | Hive CE + Flutter Secure Storage |
| 认证 | 自建用户表 + bcrypt 密码哈希 + 自签 JWT（HS256） |
| Web / PWA | Flutter Web + Service Worker（offline-first）+ Web App Manifest |

## 功能模块

| 模块 | 功能 |
|------|------|
| 资金管理 | 三大模块之一：首页汇总本月收支、最近流水，并提供流水/资产/统计/往来/周期记账/分类/标签入口 |
| 物品管理 | 三大模块之一：家里的东西分批记：名称、分类、位置、数量、到期日；支持消耗（先进先出）、盘点纠偏、借出/归还、丢弃/送人/退役、换位置；每件都有批次与流水可追溯 |
| 事件管理 | 三大模块之一：随手记的日记本 + 记录：文字、待办、表格、图片、语音、任意文件；内置待办本发消息即自动成为待办，标题以 `mm.dd` 开头的待办自动进入日程提醒，可设为每年提醒（生日等长驻待办）；支持搜索、回收站、日历、旧记录改展示时间；日记本可私有或共享给群组；新增前台位置轨迹，位置与日记相互独立；数据存服务端，多端一致 |
| 认证 | 本机账号 + 可选 Authentik/OIDC 登录 / 修改密码 / 登出（注册关闭，账号由命令行或 OIDC 首次登录创建） |
| 资产账户 | 资金载体管理，支持自定义图标、颜色和当前余额，可编辑/删除 |
| 群组共享 | 群组创建者可把资金账户 / 库存物品标记为共享，按成员设置只读或可记账；私有与群组数据分列表、分统计 |
| 分类 | 收支通用的分类管理；创建用户时自动生成一份常用分类，之后全部可编辑/删除，支持图标选择 |
| 标签 | 自由标签，用于细化分类，多对多关联交易 |
| 记账 | 新增 / 编辑 / 删除交易，支持支出/收入/转账三种类型，可附位置描述 |
| 流水 | 交易列表，支持按类型（支出/收入/转账）与分类/账户/标签/日期筛选 |
| 统计 | 月度/年度/自定义区间收支汇总、分类占比、账户分布、标签分布 |
| 内部转账 | 账户间转账，事务内同步两端余额 |
| 往来 | 需要前后呼应的挂账：借贷、垫付报销、先用后付（信用卡/白条）。一次发生可被多次结算，一次结算也可冲抵多笔（多对多核销），支持利息与减免 |
| 周期性记账 | 固定收支按 cron 表达式自动记账 |
| 主题 | 浅色/深色/跟随系统，支持多种主题颜色 |
| 语言 | 中文/英文切换 |
| 设置 | 从各模块首页右上角进入：分类/标签/周期性记账/群组共享管理、主题/语言设置、PFM 存储、修改密码、关于、退出登录 |
| Web / PWA | 可安装、离线可用、编译期注入默认 API 地址 |

## AI 助手

应用内置 AI 对话页（`/agent`，各页面右下角的悬浮按钮即 AI 入口，也可从「设置 → AI 助手」进入），用一句话完成记账、转账、建账户、查流水、管分类/标签/定期任务、查库存、处理往来。文字、语音、图片都可以作为输入。

### 服务端配置模型

模型配置只在**服务端 `config.yaml` 的 `agent:` 段**里配，配一次、所有账号共用；App 与网页里只读不写。改完重启服务生效。

```yaml
agent:
  provider: "deepseek"                    # openai / deepseek / dashscope / moonshot / ... / anthropic / gemini / custom
  base_url: ""                            # 留空按 provider 的默认地址；自定义时填到 /v1
  api_key: "sk-..."
  model: "deepseek-chat"                  # 需支持 function calling
  asr_model: ""                           # 可选：语音转写模型
  vision: true                            # 是否允许图片输入
  auto_model: false                       # 自动选模，见下节
  max_rounds: 6
  timeout_seconds: 60
```

| 项 | 说明 |
|---|---|
| 提供商 | 内置 OpenAI、DeepSeek、通义千问、Moonshot、智谱、硅基流动、火山方舟、百度千帆、腾讯混元、OpenRouter、Groq、OpenCode Go、Ollama、Anthropic、Gemini，以及自定义 |
| 接口地址 | `provider` 自带默认地址，`base_url` 可覆盖。OpenAI 兼容填到 `/v1`，Anthropic 填到 `/v1`，Gemini 填到 `/v1beta` |
| 主模型 | 支持 function calling / tool use 的模型 |
| API Key | 只存在配置文件里；接口只返回「是否已设置」。Ollama 等本地服务可免密钥 |
| 语音识别模型 | OpenAI 兼容服务用 `whisper-1` / `gpt-4o-*-transcribe`；Gemini 用原生音频；Anthropic 暂不支持语音 |
| 图片理解 | 开启后允许发小票/支付截图，需要模型支持视觉 |
| 自动选择模型 | 见下节 |

协议由提供商决定：OpenAI 兼容走 `/chat/completions`，Anthropic 走 `/v1/messages`，Gemini 走 `generateContent`。服务端会把工具 schema 转成各家格式，模型只负责选工具和填参数，金额换算、账户/分类匹配、库存扣减仍由服务端完成。

OpenCode Go 套餐用 OpenAI 兼容接口（`https://opencode.ai/inference/go/openai/v1`）。服务端会自动带 `User-Agent: homekeeper/…`，并把同一对话的 `x-opencode-session` 稳定传给每一次模型请求；模型列表走套餐专用的 `/inference/go/v1/models`。用户只需填 API Key 和模型名。

### 自动选择模型

`agent.auto_model: true` 时，服务端会用主模型读取该提供商的模型列表，按任务分层（界面上点「重新分析模型」可重算）：

| 层 | 任务 | 偏好 |
|---|---|---|
| L1 | 意图路由 | 便宜、快的小模型 |
| L2 | 实体对齐（账户/分类/标签/物品） | 擅长分类与语义匹配的模型，或 embedding 模型 |
| L3 | 槽位抽取 / 常规执行 | 支持 tool calling 的通用模型 |
| L4 | 长句、图片、复杂对话兜底与回执 | 能力更强的主模型 |

分析结果按账号缓存在服务端（换设备不用重算），界面上会显示「哪一层用了哪个模型」。主模型返回的分工不可用时，会按模型名规则回退。**不勾选时只用用户指定的主模型**，不做额外分层调用。

语音：客户端录 16kHz 单声道 WAV，上传后由服务端转写；Web 端麦克风需要 HTTPS（`localhost` 除外）。图片最多 4 张，客户端上传原图（单张上限 10MB、合计 12MB）；列表缩略图由服务端生成。

## 应用图标

`frontend/resources/icon/app_icon.svg` 是唯一的设计源（圆角方块 + 房子 + 对勾），
各平台尺寸由 `resources/icon/render_icons.py` 生成：

```bash
bash dev.sh flutter icon     # PG/Maskable/自适应图标/Windows .ico + 48…1024 常用尺寸
bash dev.sh flutter splash   # 启动页
```

只改 SVG，不要去改生成的 `mipmap-*` / `web/icons/*`（会被覆盖）。

图片会生成缩略图（长边 400px）供列表使用，点开看原图。附件存在外部档案存储时，
缩略图也会在本地缓存一份（`data/thumbs/pfm/`），列表不会每次去回源取原图。

**只有票据才识别**：默认发图只存为附件（物品照片没必要花一次视觉推理），要识别就在消息里写
`ocr:n` 指定第几张图，例如「这张小票帮我记一下 ocr:1」、两张里识别第二张写 `ocr:2`。
多张可写 `ocr:1,3`；不写指令却只发了图，会回复一句操作提示。识别出来的小票图会挂到单据，
入库时再跟到物品上（列表缩略图用这张）；给已有物品/流水补图可以直接说「这是蓝牙键盘的照片」。

对话历史与图片都保存在**服务端**（`agent_conversations` / `agent_messages` / `attachments`）：换手机、换浏览器都能接着聊，图片不会再随「聊天归档」散落到别处。

**一轮对话是一个服务端任务**：消息一发出，哪怕 App 退到后台、切页面、断网、甚至进程被杀，服务端那一轮仍会跑完并把回复落库；重新进对话页拉历史就能看到结果。同一段对话同时只允许一轮在跑，重复发送会提示「上一轮还在处理中」。服务重启时没跑完的那一轮，会在启动时补一条错误消息，不会让界面一直转圈。

图片只有拿到附件 id 才能跟着流水和物品走，所以 AI 一轮对话里上传的图会：

- 存成附件（按内容 sha256 去重，落在数据目录的 `attachments/<用户>/` 下）；
- 自动挂到这一轮里新建的**流水**（`log_expense` / `log_purchase` 产生的交易）；
- 自动挂到这一轮里入库的**物品**（`log_purchase` 的采购明细、`inventory_create`），第一张同时设成封面。

界面上：流水详情（编辑页顶部）显示小票缩略图，点开看大图；库存列表用封面当缩略图，物品详情显示全部图片。也可以手动给流水/物品补图（`AttachmentService/AttachmentCreate` 带 `transaction_id` / `inventory_item_id`）。

聊天记录的写入顺序是「先落用户消息（含附件 id）→ 调模型和工具 → 再落助手消息」，所以模型跑到一半失败也留得下记录，用户下次能看见当时为什么没成。模型上下文由服务端按会话取最近若干条，客户端不再回放整段历史。

### 网页版 `/web`

服务内置一页轻量 Web 界面：`http://<host>:<port>/web`。用应用账号登录（HttpOnly Cookie），可以看库存、和 AI 对话、查看当前的模型配置（只读，配置在服务端）。**不再需要 MCP 令牌。**

### MCP 端点（给第三方客户端）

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

| 工具 | 读/写 | 说明 |
| --- | --- | --- |
| `list_accounts` | 读 | 账户列表、余额、近 30 天使用次数 |
| `query_spending` | 读 | 按区间查收支聚合值 |
| `list_transactions` | 读 | 查逐笔流水（可按账户/分类/类型/日期过滤） |
| `list_categories` / `list_tags` | 读 | 分类、标签 |
| `list_recurring_tasks` | 读 | 定期记账任务 |
| `deal_summary` / `list_deals` | 读 | 往来汇总与列表 |
| `inventory_search` / `inventory_detail` | 读 | 库存列表、单物品的批次与流水 |
| `check_before_buy` / `expiring_soon` | 读 | 买前查重、临期列表 |
| `list_receipts` | 读 | 待确认单据 |
| `log_expense` | 写 | 记一笔支出/收入，支持 `account_hint`、标签、自动选账户 |
| `transfer_money` | 写 | 账户间转账 |
| `create_account` / `update_account` | 写 | 新建/修改账户 |
| `create_category` / `create_tag` | 写 | 新建分类/标签 |
| `update_category` | 写 | 改分类名/颜色/图标 |
| `delete_category` / `delete_tag` | 写 | 删除分类/标签（流水置空 / 关联清理） |
| `update_transaction` / `delete_transaction` | 写 | 改/删流水 |
| `create_recurring_task` / `delete_recurring_task` | 写 | 定期记账 |
| `create_deal` / `settle_deal` | 写 | 往来发生与结算 |
| `log_purchase` | 写 | 采购/小票，可带多行明细，默认落草稿 |
| `confirm_receipt` | 写 | 草稿确认成交易（幂等） |
| `delete_receipt` | 写 | 删除未入账的草稿单据 |
| `log_consume` / `log_adjust` | 写 | 库存消耗（FIFO）、盘点纠偏 |
| `set_lot_state` | 写 | 借出/归还/丢弃/送人/退役等批次状态 |
| `set_expiry` / `move_item` | 写 | 到期日、存放位置 |
| `note_search` | 读 | 按关键词搜索随手记（可按日记本过滤） |
| `note_create` | 写 | 新建随手记（文字 / 待办）；未指定日记本时待办优先用内置待办本 |

`log_purchase` 把「一次采购」当单据处理：整单金额与行明细分开存，行金额与整单金额都齐时会校验合计。草稿不产生交易，确认后才入账。`stock=true` 时行项目落成库存批次，记账和库存共用同一张单据。

库存侧的口径与记账一致：工具只做参数校验和调用 service，FIFO 扣减、盘点差额、过期判定都在服务端算好。`log_consume` 的 `all=true` 表示「没了/吃完了」，不要让模型自己估数量；`log_adjust` 传的是**实际数量**而不是增减量；`set_lot_state` 进入丢弃/送人/过期/丢失/退役时会清零批次余量并记负流水，借出只改状态不动数量，归还后还能继续消耗。

设计取向：金额单位是**元**（不是分）；分类与账户按**名字**匹配，匹配不到或多个命中时返回候选让模型反问用户，而不是猜。用户没说账户时，`log_expense` 会依次尝试原话线索、近 30 天最常用账户，最后才让用户选。

### 安全默认值

- 外部 MCP 只读令牌看不到写工具，也调用不了。
- 应用内 AI 使用登录 JWT，对话按账号隔离；模型密钥只存在服务端配置文件里，接口只返回「是否已设置」。
- 审计日志只记工具名、时间、分类/账户名等定位信息，**不记金额与备注**。
- 建议只在内网或 tailnet 内暴露端点，不要直接开到公网。

## 项目结构

```
homekeeper/
├── api/                      # ConnectRPC 适配层（各服务的 RPC 实现）
├── bootstrap/                # 应用装配（配置 → 日志 → DB → 路由 → HTTP）
├── cmd/                      # cobra 命令行入口（server / user / version）
├── config.example.yaml       # 配置文件示例
├── globals/                  # 全局变量、配置校验
├── internal/
│   ├── auth/                 # 本地认证（bcrypt + 自签 JWT）
│   ├── config/               # viper 配置加载
│   ├── llog/                 # 日志封装（logrus）
│   ├── models/               # 配置结构与业务错误
│   ├── db/                   # 数据访问层（autoMigrate、索引、统计缓存、余额重算）
│   └── services/             # 业务逻辑层（记账/往来/库存/附件与对话存储）
├── proto/wsp/native/         # Protobuf 接口定义（唯一真理源；含表结构与 sgorm 注解）
├── proto/gen/                # 生成的 Go/Dart 代码（不入库，部署端需重跑 buf）
├── server/
│   ├── middleware/           # 鉴权、限流、日志、权限
│   └── response/             # 统一响应包装
├── utils/                    # 日期解析、指针辅助
├── dev.sh                    # 后端命令入口
├── frontend/                 # Flutter 前端项目
│   ├── dev.sh                # 前端命令入口（构建号、图标、字体、代码生成）
│   ├── lib/
│   │   ├── api/              # ServerRepository（所有后端调用，ApiResult 包装）
│   │   ├── blocs/            # 状态管理（Cubit，含随手记）
│   │   ├── l10n/             # 国际化（中文/英文）
│   │   ├── models/           # 数据模型（用户/会话、主题语言、随手记 payload）
│   │   ├── pages/            # 页面
│   │   │   ├── transactions/      # 流水页
│   │   │   ├── stats/             # 统计页
│   │   │   ├── assets/            # 资产页
│   │   │   ├── asset_accounts/    # 资产账户管理页
│   │   │   ├── inventory/         # 库存列表页、物品详情页
│   │   │   ├── notes/             # 随手记：日记本、记录、搜索、回收站、日程提醒
│   │   │   ├── deal/              # 往来页（含结算核销）
│   │   │   ├── transaction_form/  # 记账表单页
│   │   │   ├── recurring_tasks/   # 周期性记账页
│   │   │   ├── categories/        # 分类管理页
│   │   │   ├── tags/              # 标签管理页
│   │   │   ├── login/             # 登录页
│   │   │   ├── home/              # 资金管理首页
│   │   │   └── settings/          # 设置页（含主题、语言、修改密码、关于）
│   │   ├── proto/            # 生成的 Protobuf Dart 代码（不入库）
│   │   ├── router/           # go_router 路由定义（*.g.dart 不入库）
│   │   ├── widgets/          # 公共组件（底部导航、AI 悬浮入口、库存弹窗、附件图）
│   │   ├── services/         # 本地存储（登录态/服务地址）、主题、日志
│   │   └── utils/            # 工具函数（平台判定等）
│   ├── resources/            # 图标/启动图源文件（只供 dev.sh icon/splash 用，不打包）
│   ├── tools/                # 辅助脚本（如同步 Web 字体回退分片）
│   ├── web/                  # Web 入口：PWA manifest、index.html、图标、启动图、字体镜像
│   └── pubspec.yaml
└── main.go                   # 后端入口
```

> 完整目录职责与数据模型见设计说明。

## 快速开始

### 后端

1. 复制配置文件并修改：

```bash
cp config.example.yaml data/config.yaml
# 编辑 data/config.yaml：数据库、auth.jwt_secret 等
```

2. 编译并运行服务：

```bash
bash dev.sh build            # 编译（自动注入 git 版本号，产物 ./homekeeper）
./homekeeper -d ./data    # 启动（等价于 ./homekeeper server -d ./data）
```

服务默认监听 `127.0.0.1:10998`。

> **数据库**：示例配置用 SQLite（`db.type: sqlite3`，零配置）；
> 本机生产部署用 PostgreSQL（`db.type: postgres` + addr/port/name/user/password）。
> 建表列由 `internal/db/db.go` 的 `autoMigrate()` 启动时自动完成。

> 账号不通过配置文件创建（避免密码明文落盘）：空库先执行
> `./homekeeper user add <用户名>` 建号，首个账号会自动接管旧 Casdoor 体系遗留的历史数据。

### 用户管理（命令行）

注册接口已关闭，账号只能通过命令行创建/维护：

```bash
./homekeeper user add <用户名>             # 交互输入密码（终端不回显）
./homekeeper user reset-password <用户名>  # 重置密码（会使该用户已签发的 token 全部失效）
./homekeeper user delete <用户名>          # 删除用户并清理其全部业务数据（--force 允许删除最后一个）
./homekeeper version                       # 查看编译时注入的版本号
```

> 非交互场景（脚本/CI）可用管道输入密码：
> `printf 'pass123\npass123\n' | ./homekeeper user add alice -d ./data`

### 接入 Authentik / OIDC（可选）

在 `config.yaml` 的 `auth.oidc` 里配置 Authentik（或任意标准 OIDC Provider）：

```yaml
auth:
  local_login_enabled: false        # 不填时：启用 OIDC 默认关闭本地密码登录
  oidc:
    enabled: true
    issuer: "https://auth.example.com/application/o/homekeeper/"
    client_id: "homekeeper"
    client_secret: "replace-with-oidc-client-secret"
    redirect_url: "https://homekeeper.example.com/auth/oidc/callback"
    allowed_groups: ["homekeeper-users"]
```

- Authentik 中为 Homekeeper 单独建 Provider/Application，回调地址填上面的 `redirect_url`；
  需要限制访问时把 Application 绑定到对应组，或配置 `allowed_groups`（ID token 需要包含组声明）。
- 首次 OIDC 登录按 `(issuer, subject)` 关联本地用户；本地已有同名且未绑定的用户默认自动关联
  （`link_existing_by_username`），没有则自动建号（`auto_create_users`）。
- 客户端使用 Homekeeper 自己签发的 JWT，不直接使用 Authentik token；本地密码登录关闭后，
  账号密码仍可通过上面的命令行命令应急管理；需要临时恢复本地面板登录时可显式设置
  `auth.local_login_enabled: true`（Authentik 故障时的应急开关）。
- 如果还要连接 PFM，PFM 与 Homekeeper 的账号需要在**同一个 Authentik 系统**中，各自配置
  独立的 Provider/Application。有疑问联系管理员。

### 附件存到 PFM（可选）

默认附件落本地数据目录。每个用户在客户端「设置 → PFM 存储」中填写自己的 PFM 地址
和目录前缀，点击连接后按提示在浏览器中完成 PFM 授权：

- Homekeeper 只在收到 PFM 授权结果后保存该用户自己的应用凭据；凭据用实例级 AES-GCM 密钥
  加密存进数据库，不再有全局 `pfm` 配置段。
- 未连接 PFM 的用户继续使用本地附件目录；已连接后新附件优先存 PFM，上传失败回退本地并
  标记待同步，下次读取时自动补传（不再提供“必须成功”的强制模式）。
- PFM 侧授权会以**当前登录的 PFM 用户**身份，在指定前缀目录下创建应用凭据，只能访问
  该目录子树；授权页要求用户已登录 PFM，授权结果 10 分钟内有效。
- 断开绑定只删除本机保存的凭据；要彻底收回权限，请到 PFM 的「设置 → 应用凭据」撤销
  `homekeeper` 凭据。断开后此前已存到 PFM 的旧附件在重新连接前无法读取。
- 存量附件迁移（可分批、可重跑；需要用户先完成连接）：

```bash
./homekeeper pfm migrate --user alice --dry-run      # 先看要搬多少
./homekeeper pfm migrate --user alice                # 搬 + 回填指针（保留本地副本）
./homekeeper pfm migrate --user alice --purge-local  # 搬完删本地副本
./homekeeper pfm prune-local --user alice            # 迁移时没删，事后清本地副本（--dry-run 只统计）
```

### 位置轨迹（前台）

打开 App 并登录后，允许定位权限时会自动取一次当前位置；App 在前台期间持续监听位置变化，
移动达到阈值后追加轨迹点。切到后台/锁屏会暂停采集，回到前台再补取一次。Web 端只在页面
打开时记录；当前不申请后台定位权限，也不做系统级后台常驻。

- 位置是独立数据，不和随手记绑定：记不记日记都不影响位置记录。
- 轨迹点先写入本地加密队列，弱网时保留，联网后批量上传；服务端按
  `(user_id, client_point_id)` 幂等，重传不会重复。
- 服务端同时保存系统定位的 **WGS-84** 与换算后的 **GCJ-02**；OSM 底图用 WGS-84，
  高德逆地理编码用 GCJ-02。中国境外不偏移。
- 地图默认使用 OpenStreetMap，需保留其署名；高德 Web 服务 Key 只用于**用户点开某个点时**
  的逆地理编码，结果缓存到该点，不随轨迹上传批量调用。
- Android / iOS 只声明「使用期间」定位权限；macOS 走系统定位授权；Web 定位要求 HTTPS
  （`localhost` 除外）。
- 未配置高德 Key 时，定位采集、两种坐标与 OSM 底图照常工作，只是不解析地址。

在 `config.yaml` 的 `amap:` 段配置高德开放平台的 **Web 服务** Key（服务端使用，不放进
前端，不需要数字签名）：

```yaml
amap:
  web_service_key: ""
  base_url: "https://restapi.amap.com"
```

> 高德 Web 服务 Key 与 JS API / Android / iOS Key 不通用；当前 OSM 是唯一交互式底图，
> 高德只做逆地理编码。若以后要换成高德底图，需要另配对应平台的 Key。

### 前端

> 前端构建统一走 `frontend/dev.sh`（常规平台由 puro 管理 Flutter 版本，鸿蒙单独使用 OHOS Flutter），
> **不要**直接执行 `flutter build`。

1. 进入前端目录并安装依赖：

```bash
cd frontend
bash dev.sh get
```

2. 生成图标包（flutter_iconpicker 依赖，发布包内图标包是空的）：

```bash
puro flutter pub run flutter_iconpicker:generate_packs -p material
```

> **只生成 `material`**：FontAwesome 图标包在 Flutter 3.44+ 上编译不过（见排错记录 §1.5），
> 而界面里本来就只用 Material 图标（各调用点都是 `iconPackModes: [IconPack.material]`）。

3. 生成代码（Hive 适配器、go_router 路由的 `*.g.dart` 未入库，新克隆必须先执行）：

```bash
bash dev.sh build_runner
```

> Web 端还需要 `web/font-fallback/` 里的字体分片（引擎默认从 fonts.gstatic.com 按需下载，
> 国内不可达会卡住界面）。仓库里已带一份，**升级 Flutter 后**需重新同步：`bash dev.sh web-fonts`。

4. 运行应用（默认设备 / 指定设备）：

```bash
bash dev.sh run            # 默认设备
bash dev.sh run chrome     # Chrome 浏览器（Web）
bash dev.sh run windows    # Windows 桌面
bash dev.sh run-ohos       # HarmonyOS NEXT 真机（需先配置 OHOS 工具链）
```

5. 构建发布版：

```bash
bash dev.sh build android  # Android APK
bash dev.sh build web      # Web（PWA）
OHOS_FLUTTER=/path/to/ohos-flutter/bin/flutter bash dev.sh build ohos  # HarmonyOS HAP
```

> 构建发布版时脚本会附加 `--no-tree-shake-icons`，避免字体树摇优化导致图标缺失。

### Web / PWA

前端已支持 Flutter Web，并以 PWA 方式提供安装能力（Android / iOS / 桌面 Chrome / Edge）。

**构建与预览**

```bash
cd frontend

bash dev.sh build web                                   # 产物在 build/web，并打包成 zip
WEB_BASE_HREF=/homekeeper/ bash dev.sh build web     # 部署在子路径时指定 base href
WEB_API_BASE_URL=https://api.example.com bash dev.sh build web   # 注入默认 API 地址
WEB_WASM=1 bash dev.sh build web                        # WebAssembly 构建（首屏更小、启动更快）
bash dev.sh run web-server                              # 本地起 Web Server 预览
```

**部署要求**

| 要求 | 说明 |
|------|------|
| HTTPS | PWA 安装与 `flutter_secure_storage`（WebCrypto）都要求安全上下文，`localhost` 除外 |
| 静态托管 | `build/web` 是纯静态站点，交给 nginx / 任意静态服务器即可，无需 SPA 回退（路由为 hash 模式） |
| 压缩 | **静态服务必须开启压缩**（本机 Caddy 的 `encode`），否则首屏要传约 11.6MB |
| CORS | 前后端分离部署时，后端 `cors.allow_origins` 需包含 Web 站点地址（默认 `*`） |

**PWA 能力**

- `web/manifest.json`：应用名、`display: standalone`、`scope`/`start_url`、品牌色主题、192/512 及 maskable 图标
- `web/index.html`：`theme-color`（浅色/深色）、iOS 添加到主屏 meta 与 `apple-touch-icon`
- 图标由 `bash dev.sh icon` 依据 `resources/logo_pwa.png` 生成（不透明底色 + 安全区，适配 maskable 裁切）
- Service Worker 使用 `offline-first` 策略，首次访问后资源全量预缓存，可离线打开
- 安装入口由浏览器提供（地址栏安装按钮 / 菜单「安装应用」）

**Web 端登录**

登录方式在所有平台一致：配置了 Authentik/OIDC 时显示「使用 Authentik 登录」，在系统浏览器
完成后由服务端回调签发本地 JWT，客户端轮询领取；未配置 OIDC 或显式允许本地登录时，仍可
页面内输入用户名/密码。内置 `/web` 页面使用 HttpOnly Cookie 保存同一套本地会话。

**API 地址**：优先用应用内配置（登录页「API Server」按钮，按 origin 存在本地存储）；
未配置时回退到编译期注入的 `WEB_API_BASE_URL`。部署到独立域名时建议构建时注入，
这样新浏览器/设备打开即用，无需逐个手动配置（应用内仍可覆盖）。

**零 gstatic 依赖（国内网络必读）**

Flutter 默认会从 `www.gstatic.com` 加载渲染引擎与字体，国内不可达会**卡死在启动页**。项目已全部本地化：

- `dev.sh build web` 固定加 `--no-web-resources-cdn`，并在 `web/flutter_bootstrap.js` 里设置
  `canvasKitBaseUrl: "canvaskit/"`；
- 字体分片镜像在 `web/font-fallback/`，通过 `fontFallbackBaseUrl` 加载。

校验方法：

```bash
grep -c gstatic build/web/main.dart.js                       # 应为 0
grep -o '"useLocalCanvasKit":true' build/web/flutter_bootstrap.js
```

### HarmonyOS NEXT（5.x 及以上 / API 17+）

鸿蒙端使用 Flutter OHOS 版构建 Stage 模型 `.hap`。**HAP 只运行在 HarmonyOS NEXT（5.x 及以上 / API 17+）**；
HarmonyOS 4.x 及更早版本仍使用 Android APK。项目内 `frontend/ohos/` 是鸿蒙工程，
各端应用包名统一为 `com.shifangyuan.homekeeper`。

**前置环境**

- 单独准备 Flutter OHOS SDK（3.47.9+ohos 或兼容版本），不要覆盖 puro 管理的普通 Flutter。
- HarmonyOS Command Line Tools（或 DevEco Studio 自带的工具链），以及 JDK 17+；
  `ohpm`、`hvigorw`、`hdc`、`node` 需在 `PATH` 中。
- 签名材料（华为开发者证书、Profile 等）不入库；真机安装必须使用已签名 HAP。

```bash
export OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter
export HOS_SDK_HOME=/path/to/command-line-tools/sdk   # 或 DEVECO_SDK_HOME
export JAVA_HOME=/path/to/jdk17
export PATH=/path/to/command-line-tools/bin:/path/to/command-line-tools/tool/node/bin:/path/to/command-line-tools/sdk/default/openharmony/toolchains:$PATH
```

**构建与运行**

```bash
cd frontend

bash dev.sh build ohos           # 默认 Release + DevEco 自动签名
bash dev.sh run-ohos             # 安装并运行到已连接真机

# 命令行手动签名（使用 AGC 签发的证书与 Profile）
OHOS_CODESIGN=0 bash dev.sh build ohos
bash dev.sh sign-ohos

# 仅验证能否编译（无签名材料时；产物不可安装）
OHOS_CODESIGN=0 bash dev.sh build ohos
```

- 产物：`frontend/build/ohos/hap/homekeeper_<版本>_<日期>-<commit>_ohos-arm64.hap`，
  脚本同时复制到仓库根 `release/`。`OHOS_CODESIGN=0` 时文件名带 `-unsigned`。
- 命令行签名：准备 AppGallery Connect 的调试证书 `.cer`、调试 Profile `.p7b` 和密钥库
  `.p12`（Profile 必须已加入目标设备 UDID，且其 `bundle-name` 必须与工程
  `AppScope/app.json5` 的 `bundleName` 一致），放入 `frontend/ohos/.sign/`（整个目录被
  `.gitignore` 忽略），并按 `frontend/README.md` 配置 `manual-sign.json`。
  `bash dev.sh sign-ohos` 直接调用 SDK 的 `hap-sign-tool.jar`，输出 `*-signed.hap`。
  该配置含明文密码，不得提交；它不同于 DevEco 生成的加密 `sign-config.json5`。
- 也可在 DevEco Studio 中打开 `frontend/ohos/`，通过
  **File → Project Structure → Signing Configs** 登录华为开发者账号并开启自动签名。
  生成的 `signingConfigs` 和证书路径属于本机配置，不要提交。
- HarmonyOS NEXT 真机不接受 OpenHarmony 社区默认调试证书。`hdc` 本地安装必须使用调试证书 +
  调试 Profile（Profile 绑定设备 UDID）；发布证书 + 发布 Profile 只能用于 AGC 分发，
  签出的 HAP 会被 `hdc` 以 9568322 拒绝。
- 真机：开启开发者模式与 HDC 调试授权，`hdc list targets` 能看到设备后即可安装；
  也可用 `hdc install -r <hap>` 手动安装。第一次安装后，后续升级需保持签名一致。
- 本机未安装 HarmonyOS SDK 时，`flutter` 会提示 `No Hmos SDK found`，HAP 构建会中止。

**工程配置**

- `frontend/ohos/entry/src/main/module.json5` 声明 `INTERNET`、`LOCATION`、
  `APPROXIMATELY_LOCATION`、`MICROPHONE`（使用期间）与 `KEEP_BACKGROUND_RUNNING`
  （系统授权）；`EntryAbility` 的 `backgroundModes` 为 `audioRecording` / `audioPlayback`，
  供录音和语音消息播放使用。定位不申请后台权限。
- `frontend/ohos/entry/src/main/resources/base/profile/network_config.json` 允许明文 HTTP，
  用于连接自建服务；若服务已全量 HTTPS，可改为 `false`。
- 图标由 `bash dev.sh icon` 从 `resources/icon/app_icon.svg` 一并生成到
  `frontend/ohos/AppScope/.../app_icon.png` 与 `frontend/ohos/entry/.../icon.png`。
- 鸿蒙适配插件：安全存储、图片选择、文件选择、录音、定位、包信息、路径管理等使用
  OHOS 实现；`audioplayers` 的 Dart 层保持上游 6.5.1，鸿蒙原生实现使用
  `frontend/third_party/audioplayers_ohos` 本地补丁副本。
  `audioplayers_ohos` 之外的 git 依赖均固定到具体提交，升级时需同步验证 Android/Web 构建。
- 部分依赖为鸿蒙兼容做了固定或本地修补，见 `frontend/pubspec.yaml` 注释和
  `frontend/third_party/`（`flex_color_scheme`、`file_selector_harmonyos`、
  `audioplayers_ohos`）；升级这些包前先确认 Android/Web 与 HAP 都能构建。

**与 Android 的关系**

- 同一套 `lib/` 代码，不新增鸿蒙专用 Dart 入口。
- 平台判定统一走 `isOhos()`（内部按 `defaultTargetPlatform.name` 判断），
  不直接引用只存在于 OHOS Flutter 的 `TargetPlatform.ohos`。
- Android APK、Web 构建方式不变；鸿蒙产物单独走 `build ohos`。

## 配置说明

配置文件参考 `config.example.yaml`，主要配置项：

| 配置 | 说明 |
|------|------|
| `scheme.addr` | 服务监听地址 |
| `scheme.port` | 服务监听端口（默认 10998） |
| `db.type` | 数据库类型（`sqlite3` / `postgres`） |
| `db.name` | 数据库名/文件名 |
| `db.addr` / `db.port` / `db.user` / `db.password` | PostgreSQL 连接信息（SQLite 不需要） |
| `log.logger.filename` / `log.level` | 日志文件与级别 |
| `cors.allow_origins` / `allow_methods` / `allow_headers` | CORS 配置 |
| `auth.jwt_secret` | JWT 签名密钥（务必改为长随机串；留空则每次启动随机生成，重启后旧 token 失效） |
| `auth.jwt_expire_hours` | token 有效期（小时），默认 720（30 天） |
| `amap.web_service_key` | 可选：高德 Web 服务 Key，只用于位置点逆地理编码；留空则关闭地址解析 |
| `amap.base_url` | 高德接口地址，默认 `https://restapi.amap.com` |

> 账号只能通过 `./homekeeper user add` 创建（注册接口已关闭，也不从配置文件播种），
> 避免用户密码明文落在 `config.yaml` 里。

## 认证与数据迁移

- **账号体系**：`users` 表（自增 id、用户名唯一索引、bcrypt 密码哈希、昵称/邮箱/头像、禁用标记），
  JWT 由后端 HS256 自签，`AuthInterceptor` 校验后把 `auth.Claims` 写入 context；
  业务表的 `user_id` 存用户 id 的十进制字符串。
- **注册已关闭**：账号只能通过 `homekeeper user add` 创建。
- **常用分类**：创建用户时会在同一事务内为该用户生成 16 个常用分类（餐饮/交通/购物/娱乐/医疗/教育/
  住房/通讯/其他/工资/奖金/投资/兼职/红包/出借/借入）。分类**不分收入/支出**，也没有「系统预设」概念，
  全部属于该用户且可自由编辑/删除。
- **token 失效**：`users.token_version` 参与 JWT 校验；改密码 / 重置密码会把它 +1，
  使该用户已签发的所有 token 立即失效（当前设备会收到后端换发的新 token，不会被踢下线）。
- **历史数据接管**：首个用户创建时（`users` 表为空），会把 7 张业务表中 `user_id` 不属于任何现存用户的数据
  一次性改挂到该用户，并在日志中记录接管行数。
- **删除即清理**：所有业务表都是**硬删除**（无软删除、无回收站）。`user delete` 会在一个事务里硬删除
  该用户的全部业务数据（交易/账户/分类/标签/周期任务/往来事项/结算/核销 + 标签关联表），并清空其统计缓存，
  **不可恢复**；只按该用户的 `user_id` 匹配。
- **一次性结构迁移**：从旧版本升级时启动会自动完成迁移（幂等），细节见设计说明 §6.12：
  丢弃 `deleted_at` 非空的历史软删行、把共享系统分类改为每个用户各持一份并改挂引用、
  DROP 掉 `type` / `is_system` / `deleted_at` 列；旧 `borrow_lends` / `borrow_lend_repayments`
  会迁移到往来三表并 DROP 旧表。

## 往来（挂账）

需要「前后呼应」的账（借出借入、垫付报销、信用卡/白条先用后付）单独放在「往来」里跟踪，
不会被当成普通流水扔进统计就忘了：

- **账户类型**：资产账户分「普通」和「往来（先用后付）」。往来型账户余额可为负，负数即欠款；
  资产页把账户拆成「资产 / 负债 / 净资产」三块展示。
- **双向自动镜像**：在流水页给往来型账户记一笔消费，会自动生成一条应付往来事项；
  在往来页新建一笔先用后付事项，也会自动生成对应的流水。两边始终一致，不用记「该在哪边添加」。
  把某个账户**改成**往来型之后，它已有的历史交易会在下次启动时自动补建事项（幂等）。
- **按账户折叠**：往来页默认按「往来账户 + 方向」聚合成一行（显示条数、累计金额、未结清余额、
  日期区间），点进去才看明细；只有一条的直接显示。信用卡一个月上百笔消费不会把借贷淹没。
  默认**不展示已结清**，需要时打开「显示已结清」。
- **两种结算入口**：明细里点某条的「结算」= 只结算这一条；分组上的「合并结算」= 该账户该方向
  一次还清。合并结算默认**自动核销（最早优先）**，信用卡还款只要输入账单金额即可，
  不需要逐条填写；也可以按账单周期圈定范围，或切「手动指定」逐条调整。
  金额超过范围内未结清余额会直接报错并提示最多可核销多少。
- **多对多核销**：一次发生（事项）可被多次结算冲抵，一次结算也可同时冲抵多笔事项；
  转账还款到往来型账户时会按发生日期自动 FIFO 核销，之后可在往来页手工调整。
  用信用卡还先用后付这类「往来账户之间」的结算**两侧都会记账**（信用卡欠款增加、先用后付欠款减少）。
- **利息与减免**：结算金额可以大于核销本金（差额即利息/手续费，单独一笔且计入统计），
  也可以用「减免」把少还的部分核销掉从而结清。
- **统计口径**：先用后付消费是真实消费 → 计入收支；借贷/垫付的本金与所有结算交易 → 不计入；
  利息/手续费 → 计入。

## 部署

后端是一个二进制（数据目录用 `-d` 指定），前端是纯静态站点（`frontend/build/web`）。
**具体部署在哪台机器、域名与端口是什么、入口怎么串 —— 见项目文档**
（与本项目同名的那份）；这里只留与机器无关的流程与坑。

发布前端（`<站点目录>` 由项目文档给出）：

```bash
cd frontend
WEB_API_BASE_URL=<公网 API 地址> WEB_WASM=1 bash dev.sh build web
rsync -a --delete build/web/ <站点目录>/
```

**两个易踩的坑**（详见排错记录 §3）：

1. Caddy 站点地址按 **Host** 匹配，`127.0.0.1:<端口>` 只匹配 Host 恰为该值的请求，
   而 frp 转发时带的是域名，必须写成 `http://:<端口>` + `bind 127.0.0.1`（否则得到「空 200」）；
2. 穿透服务未开 admin API，改其配置后需重启（会短暂中断所有隧道）；
   **服务名与配置文件位置见项目文档**。改前先校验语法、并保留 `.bak` 以便回滚。

## 已知限制

- Web 端沿用移动端布局（底部导航），暂未做宽屏 `NavigationRail` 响应式改造
- 未实现预算、多币种、数据导出/备份（见设计说明 §1.4）
- 底部导航为三大模块：资金 / 物品 / 事件；模块内的二级页面复用同一底部导航，设置从各模块首页右上角进入
- 随手记不支持离线写入（打开和保存都需要连接服务端）；日程提醒是应用内列表，没有系统到期推送/本地通知，也没有 dailyJottings 的导入/导出、身份切换和命令系统
- 随手记的语音是 16kHz 单声道 WAV；文件是“下载后保存”，不是交给系统应用直接打开
- 库存的分类仍是 `food/noodle` 这样的路径字符串，靠候选值（`known_categories`）防写散；位置是自由文本，按用户语言保存，历史英文路径会映射显示
- 没有到期推送与购物清单；临期/缺货在物品管理里通过筛选和列表查看

## 许可证

私有项目，不对外发布。
