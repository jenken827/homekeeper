# Money Tracker - 个人记账应用

一款跨平台个人记账应用，支持 Android、iOS、Windows、macOS、Linux 及 Web 多端运行。

## 技术栈

| 层级 | 技术 |
|------|------|
| 后端语言 | Go 1.25 |
| 通信协议 | ConnectRPC（兼容 gRPC / HTTP / REST） |
| ORM | GORM |
| 数据库 | SQLite |
| 接口定义 | Protobuf + protoc-gen-gorm |
| 前端框架 | Flutter 3.10+ |
| 前端状态管理 | flutter_bloc / Cubit |
| 前端路由 | go_router |
| 前端网络 | Dio |
| 本地存储 | Hive CE + Flutter Secure Storage |
| 认证 | 自建用户表 + bcrypt 密码哈希 + 自签 JWT（HS256） |
| Web / PWA | Flutter Web + Service Worker（offline-first）+ Web App Manifest |

## 功能模块

| 模块 | 功能 |
|------|------|
| 认证 | 本地账号登录 / 修改密码 / 登出（注册接口关闭，账号由命令行创建） |
| 资产账户 | 资金载体管理，支持自定义图标和当前余额，可编辑/删除 |
| 分类 | 支出/收入分类管理（系统预设 + 用户自定义），支持图标选择 |
| 标签 | 自由标签，用于细化分类 |
| 记账 | 新增 / 编辑 / 删除交易记录，支持支出/收入/转账三种类型 |
| 流水 | 交易列表，支持按类型（支出/收入/转账）筛选 |
| 统计 | 月度/年度收支汇总、分类占比、账户分布、标签分布，支持按类型切换 |
| 内部转账 | 账户间转账，自动更新余额 |
| 借贷 | 借入/借出管理，支持标记归还 |
| 周期性记账 | 固定收支自动记账 |
| 主题 | 浅色/深色/跟随系统，支持多种主题颜色 |
| 语言 | 中文/英文切换 |
| 设置 | 分类/标签/周期性记账管理、主题/语言设置、修改密码、关于、退出登录 |

## 项目结构

```
money-tracker/
├── api/                    # 后端接口实现
│   ├── asset_account.go
│   ├── category.go
│   ├── common.go
│   ├── recurring_task.go
│   ├── tag.go
│   └── transaction.go
├── bootstrap/              # 应用初始化
├── cmd/                    # 命令行入口（server / user / version）
├── config.example.yaml     # 配置文件示例
├── globals/                # 全局变量
├── internal/               # 内部包（config、db、models 等）
│   ├── db/                 # 数据访问层
│   │   ├── asset_account.go
│   │   ├── category.go
│   │   ├── db.go
│   │   ├── recurring_task.go
│   │   ├── stats_cache.go  # 统计缓存
│   │   ├── tag.go
│   │   └── transaction.go
│   ├── auth/               # 本地认证（bcrypt 哈希 + 自签 JWT）
│   ├── models/
│   └── services/           # 业务逻辑层
│       ├── asset_account.go
│       ├── category.go
│       ├── recurring_task.go
│       ├── tag.go
│       ├── transaction.go
│       └── user.go
├── proto/wsp/native/       # Protobuf 接口定义
│   ├── enum.proto          # 枚举定义
│   ├── transaction_api.proto
│   └── ...
├── server/                 # HTTP 服务器与路由注册
├── utils/                  # 工具函数
├── frontend/               # Flutter 前端项目
│   ├── lib/
│   │   ├── api/            # 网络请求仓库
│   │   ├── blocs/          # 状态管理（Cubit）
│   │   ├── l10n/           # 国际化（中文/英文）
│   │   ├── models/         # 数据模型（用户/会话、主题语言）
│   │   ├── pages/          # 页面
│   │   │   ├── assets/     # 资产页
│   │   │   ├── borrow_lend/ # 借贷页
│   │   │   ├── categories/ # 分类管理页
│   │   │   ├── login/      # 登录页
│   │   │   ├── recurring_tasks/ # 周期性记账页
│   │   │   ├── settings/   # 设置页（含主题、语言、修改密码、关于）
│   │   │   ├── stats/      # 统计页
│   │   │   ├── tags/       # 标签管理页
│   │   │   ├── transaction_form/ # 交易表单页
│   │   │   └── transactions/ # 交易流水页
│   │   ├── proto/          # 生成的 Protobuf Dart 代码
│   │   ├── router/         # 路由定义
│   │   ├── services/       # 服务层（本地存储、主题、日志）
│   │   └── utils/          # 工具函数
│   ├── resources/          # 图标/启动图源文件（只供 dev.sh icon/splash 生成用，不打包进应用）
│   ├── tools/              # 辅助脚本（如同步 Web 字体回退分片）
│   ├── web/                # Web 入口：PWA manifest、index.html、图标、启动图、字体回退镜像
│   └── pubspec.yaml
└── main.go                 # 后端入口
```

## 快速开始

### 后端

1. 复制配置文件并修改：

```bash
cp config.example.yaml data/config.yaml
# 编辑 data/config.yaml：数据库、auth.jwt_secret、首个管理员账号等
```

2. 编译并运行服务：

```bash
bash dev.sh build            # 编译（自动注入 git 版本号）
./money-tracker -d ./data    # 启动（等价于 ./money-tracker server -d ./data）
```

服务默认监听 `127.0.0.1:10998`。

> 账号不通过配置文件创建（避免密码明文落盘）：空库先执行 `./money-tracker user add <用户名>` 建号，
> 首个账号会自动接管旧 Casdoor 体系遗留的历史数据。

### 用户管理（命令行）

注册接口已关闭，账号只能通过命令行创建/维护：

```bash
./money-tracker user add <用户名>             # 交互输入密码（终端不回显）
./money-tracker user reset-password <用户名>  # 重置密码（会使该用户已签发的 token 全部失效）
./money-tracker user delete <用户名>          # 删除用户并清理其全部业务数据（--force 允许删除最后一个）
./money-tracker version                       # 查看编译时注入的版本号
```

> 非交互场景（脚本/CI）可用管道输入密码：`printf 'pass123\npass123\n' | ./money-tracker user add alice -d ./data`

### 前端

> 前端构建统一走 `frontend/dev.sh`（内部使用 puro 管理 Flutter 版本），不要直接执行 `flutter build`。

1. 进入前端目录并安装依赖：

```bash
cd frontend
bash dev.sh get
```

2. 生成图标包（flutter_iconpicker 依赖）：

```bash
puro flutter pub run flutter_iconpicker:generate_packs -p material,fontAwesomeIcons
```

3. 生成代码（Hive 适配器、go_router 路由的 `*.g.dart` 未入库，新克隆必须先执行）：

```bash
bash dev.sh build_runner
```

> Web 端还需要 `web/font-fallback/` 里的字体分片（引擎默认从 fonts.gstatic.com 按需下载，
> 国内不可达会卡住界面）。仓库里已带一份，**升级 Flutter 后**需重新同步：
> `bash dev.sh web-fonts`。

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

> 构建发布版时脚本会附加 `--no-tree-shake-icons` 标志，避免字体树摇优化导致图标缺失。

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
| CORS | 前后端分离部署时，后端 `cors.allow_origins` 需包含 Web 站点地址（默认 `*`） |

**部署示例（本机实际拓扑）**

前端产物 `build/web` 用 `rsync -a --delete` 同步到 `<服务目录: money-tracker-web>`，由两个入口对外提供：

| 入口 | 链路 | 备注 |
|------|------|------|
| 内网（Tailscale） | `<域名>` → Caddy(`<静态服务配置>`) → 静态目录 | Caddy 以 `caddy` 用户运行，需 `setfacl -m u:caddy:x ~/servers` |
| 公网 | `<域名>` → frps(<服务器 IP>:443) → frpc → 本地 `caddy run`(:8099) → 静态目录 | `<frpc 配置>` 的 `money-tracker-web` 代理 + supervisor 程序 `money-tracker-web` |

构建与发布（公网入口用 frp 已暴露的 API 域名）：

```bash
cd frontend
WEB_API_BASE_URL=https://<域名> WEB_WASM=1 bash dev.sh build web
rsync -a --delete build/web/ <服务目录: money-tracker-web>/
```

> **必须使用站点自带的 CanvasKit**：Flutter 默认从 `www.gstatic.com` 加载渲染引擎
> （构建参数 `--web-resources-cdn`），国内网络无法访问会**卡死在启动页**（表现为分钟级等待）。
> `dev.sh build web` 已固定加 `--no-web-resources-cdn`，并在 `web/index.html` 里设置
> `window.flutterConfiguration = { canvasKitBaseUrl: "canvaskit/" }` 双保险。
> 校验方法：`grep -c gstatic build/web/main.dart.js` 应为 0，且 `flutter_bootstrap.js` 里
> `"useLocalCanvasKit":true`。
>
> **静态服务必须开启压缩**（本机为 Caddy 的 `encode`），否则首屏要传 ~11.6MB：
> 开启后 JS 4.5MB→1.3MB、wasm 5.4MB→2.1MB、字体 1.6MB→0.6MB，首屏降到约 3.5MB。
> 注意 Caddy 默认会跳过 `font/*` 等类型，且 `.otf` 会被 Go 的 mime 表认成 OpenDocument 类型而漏压，
> 需显式声明压缩范围（`encode zstd gzip { match { header Content-Type text/*; header Content-Type application/*; header Content-Type font/* } }`）。

> 两个易踩的坑：
> ① Caddy 站点地址按 **Host** 匹配，`127.0.0.1:8099` 只匹配 Host 恰为该值的请求，
> 而 frp 转发时带的是域名，必须写成 `http://:8099` + `bind 127.0.0.1`（否则得到"空 200"）；
> ② frpc 未开 admin API（7400），改 `frpc.toml` 后需 `supervisorctl restart frpc`
> （会短暂中断所有隧道），改前先 `frpc verify -c frpc.toml` 校验、并保留 `.bak` 以便回滚。

**PWA 能力**

- `web/manifest.json`：应用名、`display: standalone`、`scope`/`start_url`、品牌色主题、192/512 及 maskable 图标
- `web/index.html`：`theme-color`（浅色/深色）、iOS 添加到主屏 meta 与 `apple-touch-icon`
- 图标由 `bash dev.sh icon` 依据 `resources/logo_pwa.png` 生成（不透明底色 + 安全区，适配 maskable 裁切）
- Service Worker 使用 `offline-first` 策略，首次访问后资源全量预缓存，可离线打开
- 安装入口由浏览器提供（地址栏安装按钮 / 菜单“安装应用”）

**Web 端登录**

自建账号认证后，登录方式在所有平台完全一致：页面内输入用户名/密码 → 调用 `native.UserService/UserLogin`
→ 把返回的 JWT 与用户信息写入本地加密存储。Web 端不再需要 OAuth 跳转、redirect URI 或 CORS 特例。

**API 地址**：优先用应用内配置（登录页「API Server」按钮，按 origin 存在本地存储）；
未配置时回退到编译期注入的 `WEB_API_BASE_URL`。部署到独立域名时建议构建时注入，
这样新浏览器/设备打开即用，无需逐个手动配置（应用内仍可覆盖）。

**已知限制**

- Web 端沿用移动端布局（底部导航），暂未做宽屏 `NavigationRail` 响应式改造

## 配置说明

配置文件参考 `config.example.yaml`，主要配置项：

| 配置 | 说明 |
|------|------|
| `scheme.addr` | 服务监听地址 |
| `scheme.port` | 服务监听端口 |
| `db.type` | 数据库类型（sqlite3 / postgres） |
| `db.name` | 数据库名/文件名 |
| `auth.jwt_secret` | JWT 签名密钥（务必改为长随机串；留空则每次启动随机生成） |
| `auth.jwt_expire_hours` | token 有效期（小时），默认 720 |

> 账号只能通过 `./money-tracker user add` 创建（注册接口已关闭，也不从配置文件播种），
> 避免用户密码明文落在 `config.yaml` 里。

## 认证与数据迁移

- **账号体系**：`users` 表（自增 id、用户名唯一索引、bcrypt 密码哈希、昵称/邮箱/头像、禁用标记），
  JWT 由后端 HS256 自签，`AuthInterceptor` 校验后把 `auth.Claims` 写入 context；
  业务表的 `user_id` 存用户 id 的十进制字符串。
- **注册已关闭**：账号只能通过 `money-tracker user add` 创建。
- **token 失效**：`users.token_version` 参与 JWT 校验；改密码 / 重置密码会把它 +1，
  使该用户已签发的所有 token 立即失效（当前设备会收到后端换发的新 token，不会被踢下线）。
- **历史数据接管**：首个用户创建时（`users` 表为空），会把 7 张业务表中 `user_id` 不属于任何现存用户的数据
  一次性改挂到该用户（含软删除行，系统预设分类的空 `user_id` 不受影响），并在日志中记录接管行数。
- **删除即清理**：`user delete` 会在一个事务里硬删除该用户的全部业务数据
  （交易/账户/分类/标签/周期任务/借贷/归还 + 标签关联表），并清空其统计缓存，**不可恢复**；
  只按该用户的 `user_id` 匹配，孤儿数据（如尚未被接管的旧 Casdoor 数据）不受影响。
  因此「已有用户但仍有旧数据未接管」时，可以 `user delete` 该用户后再 `user add` 重建，
  新建的首个用户会接管剩余的孤儿数据。

## 许可证

私有项目，不对外发布。
