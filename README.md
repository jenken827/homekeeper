# Money Tracker - 个人记账应用

一款跨平台个人记账应用，支持 Android、iOS、Windows、macOS、Linux 及 Web（PWA）多端运行。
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
| 前端框架 | Flutter（本机 3.38.10 / Dart 3.10.9，经 puro 管理） |
| 前端状态管理 | flutter_bloc / Cubit |
| 前端路由 | go_router（代码生成，hash 模式） |
| 前端网络 | Dio |
| 本地存储 | Hive CE + Flutter Secure Storage |
| 认证 | 自建用户表 + bcrypt 密码哈希 + 自签 JWT（HS256） |
| Web / PWA | Flutter Web + Service Worker（offline-first）+ Web App Manifest |

## 功能模块

| 模块 | 功能 |
|------|------|
| 认证 | 本地账号登录 / 修改密码 / 登出（注册关闭，账号由命令行创建） |
| 资产账户 | 资金载体管理，支持自定义图标、颜色和当前余额，可编辑/删除 |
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
| 设置 | 分类/标签/周期性记账管理、主题/语言设置、修改密码、关于、退出登录 |
| Web / PWA | 可安装、离线可用、编译期注入默认 API 地址 |

## AI 接入（MCP）

服务端内置一个 MCP 端点，AI 客户端（Claude Desktop、自研语音助手等）可以用自然语言记账、查账。

### 开关与配置

```yaml
mcp:
  path: /mcp
  allow_write: false        # 默认只读；确认工具行为后再打开
  call_timeout_seconds: 30
  token_rate_per_minute: 120
  # allow_origins: ["http://localhost:3000"]   # 浏览器客户端才需要
```

写操作要**两层开关**同时打开：`mcp.allow_write` 与令牌自身的 `--write`。

### 签发令牌

```bash
./money-tracker -d ./data mcp token add --user 1 --name voice --write
./money-tracker -d ./data mcp token list
./money-tracker -d ./data mcp token revoke 3
```

明文只在创建时输出一次；库里只存 SHA-256。令牌可单独撤销，撤销立即生效。

### 客户端配置

```json
{
  "mcpServers": {
    "money-tracker": {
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
| `list_accounts` | 读 | 账户列表与余额 |
| `query_spending` | 读 | 按区间查收支，只返回聚合值（不返回逐笔明细） |
| `log_expense` | 写 | 一句话记一笔：金额（元）/分类/账户/日期 |
| `log_purchase` | 写 | 一次采购/一张小票，可带多行明细；默认落**草稿**；`stock=true` 时同时入库 |
| `list_receipts` | 读 | 列单据，默认只看待确认的草稿 |
| `confirm_receipt` | 写 | 把草稿确认成一笔交易（幂等） |
| `inventory_search` | 读 | 查家里还有没有、剩多少、在哪、何时到期 |
| `log_consume` | 写 | 消耗/清空库存，按先进先出扣批次 |
| `expiring_soon` | 读 | N 天内到期的物品 |
| `set_expiry` | 写 | 给某样东西设到期日 |
| `move_item` | 写 | 记录/更改存放位置（同时更新默认位置） |

`log_purchase` 把「一次采购」当单据处理：整单金额与行明细分开存，行金额与整单金额都齐时会校验合计（小票的折扣、抹零最容易在这里出错）。草稿不产生交易，确认后才入账。

确认的闭环在 AI 侧：`list_receipts` 看待确认 → `confirm_receipt` 补分类/账户并入账。同样的能力也通过 ConnectRPC 暴露（`native.ReceiptService` 的 List/Get/Confirm/Delete），供前端调用。

`stock=true` 时行项目会落成库存批次（`inventory_items` / `inventory_lots` / `inventory_ledger`）——记账和库存共用同一张单据，买完不用再录一次。库存的到期判定不依赖定时任务：`expires_at < 今天` 由查询侧判定，任务停了数据也不会错。

设计取向：金额单位是**元**（不是分），分类与账户按**名字**匹配；匹配不到或匹配到多个时返回候选让模型反问用户，而不是猜。

### 命令行查看库存

App 还没有库存页，先在终端里看：

```bash
./money-tracker -d ./data inventory list --user 1
./money-tracker -d ./data inventory list --user 1 --all     # 含已用完
./money-tracker -d ./data inventory expiring --user 1 --days 7
```

### 网页看库存（只读）

服务内置一页只读库存页：`http://<host>:<port>/web`（单文件 HTML，`//go:embed` 进二进制）。

页面本身不含数据，打开后填一个 MCP 令牌即可；它调 `/web/api/inventory`，该接口要求 `Authorization: Bearer <令牌>`，没有令牌返回 401。

### 内置对话框（可选）

页面右上角 **⚙ 模型** 里填一个 OpenAI 兼容服务的地址、模型名和密钥，保存即生效（不用重启，配置存在数据库表 `app_settings`，密钥用 AES-GCM 加密后落库）。也可以写在 `config.yaml` 的 `agent:` 段里作为兜底，页面配置优先。

| 项 | 说明 |
|---|---|
| `base_url` | 形如 `https://api.example.com/v1`，不带 `/chat/completions` |
| `model` | 模型名；建议用支持 function calling 的 |
| `api_key` | 只写不读：接口永远不回显，只告诉你「是否已设置」 |
| `max_rounds` | 最多几轮工具调用，默认 4，防死循环 |

只有**用户 #1** 的令牌能改模型配置（其它令牌返回 403）。

模型拿到的是**同一套 MCP 工具**（名字、描述、参数 schema、权限过滤都一致），只负责把一句话变成工具调用；匹配物品、扣批次、算金额仍由服务端完成。页面会把它实际调过的工具列在回复下方。

未配置时输入框自动隐藏，`/web` 退回只读。

### 安全默认值

- 只读令牌看不到写工具，也调用不了（工具列表按权限过滤）。
- 审计日志只记工具名、时间、分类/账户名等定位信息，**不记金额与备注**。
- 建议只在内网或 tailnet 内暴露端点，不要直接开到公网。

## 项目结构

```
money-tracker/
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
│   └── services/             # 业务逻辑层
├── proto/wsp/native/         # Protobuf 接口定义（唯一真理源）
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
│   │   ├── blocs/            # 状态管理（Cubit）
│   │   ├── l10n/             # 国际化（中文/英文）
│   │   ├── models/           # 数据模型（用户/会话、主题语言）
│   │   ├── pages/            # 页面
│   │   │   ├── transactions/      # 流水页
│   │   │   ├── stats/             # 统计页
│   │   │   ├── assets/            # 资产页
│   │   │   ├── asset_accounts/    # 资产账户管理页
│   │   │   ├── deal/              # 往来页（含结算核销）
│   │   │   ├── transaction_form/  # 记账表单页
│   │   │   ├── recurring_tasks/   # 周期性记账页
│   │   │   ├── categories/        # 分类管理页
│   │   │   ├── tags/              # 标签管理页
│   │   │   ├── login/             # 登录页
│   │   │   ├── home/              # 首页（遗留页，不在导航中）
│   │   │   └── settings/          # 设置页（含主题、语言、修改密码、关于）
│   │   ├── proto/            # 生成的 Protobuf Dart 代码（不入库）
│   │   ├── router/           # go_router 路由定义（*.g.dart 不入库）
│   │   ├── services/         # 本地存储、主题、日志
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
bash dev.sh build            # 编译（自动注入 git 版本号，产物 ./money-tracker）
./money-tracker -d ./data    # 启动（等价于 ./money-tracker server -d ./data）
```

服务默认监听 `127.0.0.1:10998`。

> **数据库**：示例配置用 SQLite（`db.type: sqlite3`，零配置）；
> 本机生产部署用 PostgreSQL（`db.type: postgres` + addr/port/name/user/password）。
> 建表列由 `internal/db/db.go` 的 `autoMigrate()` 启动时自动完成。

> 账号不通过配置文件创建（避免密码明文落盘）：空库先执行
> `./money-tracker user add <用户名>` 建号，首个账号会自动接管旧 Casdoor 体系遗留的历史数据。

### 用户管理（命令行）

注册接口已关闭，账号只能通过命令行创建/维护：

```bash
./money-tracker user add <用户名>             # 交互输入密码（终端不回显）
./money-tracker user reset-password <用户名>  # 重置密码（会使该用户已签发的 token 全部失效）
./money-tracker user delete <用户名>          # 删除用户并清理其全部业务数据（--force 允许删除最后一个）
./money-tracker version                       # 查看编译时注入的版本号
```

> 非交互场景（脚本/CI）可用管道输入密码：
> `printf 'pass123\npass123\n' | ./money-tracker user add alice -d ./data`

### 前端

> 前端构建统一走 `frontend/dev.sh`（内部使用 puro 管理 Flutter 版本），**不要**直接执行 `flutter build`。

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
```

5. 构建发布版：

```bash
bash dev.sh build android  # Android APK
bash dev.sh build web      # Web（PWA）
```

> 构建发布版时脚本会附加 `--no-tree-shake-icons`，避免字体树摇优化导致图标缺失。

### Web / PWA

前端已支持 Flutter Web，并以 PWA 方式提供安装能力（Android / iOS / 桌面 Chrome / Edge）。

**构建与预览**

```bash
cd frontend

bash dev.sh build web                                   # 产物在 build/web，并打包成 zip
WEB_BASE_HREF=/money-tracker/ bash dev.sh build web     # 部署在子路径时指定 base href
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

自建账号认证后，登录方式在所有平台完全一致：页面内输入用户名/密码 → 调用
`native.UserService/UserLogin` → 把返回的 JWT 与用户信息写入本地加密存储。
Web 端不再需要 OAuth 跳转、redirect URI 或 CORS 特例。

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

> 账号只能通过 `./money-tracker user add` 创建（注册接口已关闭，也不从配置文件播种），
> 避免用户密码明文落在 `config.yaml` 里。

## 认证与数据迁移

- **账号体系**：`users` 表（自增 id、用户名唯一索引、bcrypt 密码哈希、昵称/邮箱/头像、禁用标记），
  JWT 由后端 HS256 自签，`AuthInterceptor` 校验后把 `auth.Claims` 写入 context；
  业务表的 `user_id` 存用户 id 的十进制字符串。
- **注册已关闭**：账号只能通过 `money-tracker user add` 创建。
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
- 未实现预算、多币种、数据导出/备份、图片附件（见设计说明 §1.4）
- 首页 `/home` 为遗留页面，已注册路由但不在导航中

## 许可证

私有项目，不对外发布。
