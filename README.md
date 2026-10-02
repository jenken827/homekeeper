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
| 认证 | Casdoor SSO |
| Web / PWA | Flutter Web + Service Worker（offline-first）+ Web App Manifest |

## 功能模块

| 模块 | 功能 |
|------|------|
| 认证 | Casdoor 登录 / 登出 |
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
| 设置 | 分类/标签/周期性记账管理、主题/语言设置、关于、退出登录 |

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
│   ├── models/
│   └── services/           # 业务逻辑层
│       ├── asset_account.go
│       ├── category.go
│       ├── recurring_task.go
│       ├── tag.go
│       └── transaction.go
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
│   │   ├── models/         # 数据模型
│   │   ├── pages/          # 页面
│   │   │   ├── assets/     # 资产页
│   │   │   ├── borrow_lend/ # 借贷页
│   │   │   ├── categories/ # 分类管理页
│   │   │   ├── login/      # 登录页
│   │   │   ├── recurring_tasks/ # 周期性记账页
│   │   │   ├── settings/   # 设置页（含主题、语言、关于）
│   │   │   ├── stats/      # 统计页
│   │   │   ├── tags/       # 标签管理页
│   │   │   ├── transaction_form/ # 交易表单页
│   │   │   └── transactions/ # 交易流水页
│   │   ├── proto/          # 生成的 Protobuf Dart 代码
│   │   ├── router/         # 路由定义
│   │   ├── services/       # 服务层（存储、认证、主题等）
│   │   │   ├── casdoor_login.dart      # 登录平台分发（条件导入）
│   │   │   ├── casdoor_login_io.dart   # 原生：WebView / 本地回环 OAuth
│   │   │   └── casdoor_login_web.dart  # Web：整页重定向 + 回调换 token
│   │   └── utils/          # 工具函数
│   ├── web/                # Web 入口：PWA manifest、index.html、图标、启动图
│   └── pubspec.yaml
└── main.go                 # 后端入口
```

## 快速开始

### 后端

1. 复制配置文件并修改：

```bash
cp config.example.yaml data/config.yaml
# 编辑 data/config.yaml，填入 Casdoor 配置等
```

2. 运行服务：

```bash
go run main.go
```

服务默认监听 `127.0.0.1:10980`。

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

3. 运行应用（默认设备 / 指定设备）：

```bash
bash dev.sh run            # 默认设备
bash dev.sh run chrome     # Chrome 浏览器（Web）
bash dev.sh run windows    # Windows 桌面
```

4. 构建发布版：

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
bash dev.sh run web-server                              # 本地起 Web Server 预览
```

**部署要求**

| 要求 | 说明 |
|------|------|
| HTTPS | PWA 安装与 `flutter_secure_storage`（WebCrypto）都要求安全上下文，`localhost` 除外 |
| 静态托管 | `build/web` 是纯静态站点，交给 nginx / 任意静态服务器即可，无需 SPA 回退（路由为 hash 模式） |
| Casdoor 回调 | 必须把站点地址登记为 Casdoor 应用的 redirect URI，例如 `https://your.domain/`（子路径部署则为 `https://your.domain/money-tracker/`） |
| CORS | 前后端分离部署时，后端 `cors.allow_origins` 需包含 Web 站点地址（默认 `*`）；Casdoor 侧也需允许该站点跨域调用 token 接口 |

**PWA 能力**

- `web/manifest.json`：应用名、`display: standalone`、`scope`/`start_url`、品牌色主题、192/512 及 maskable 图标
- `web/index.html`：`theme-color`（浅色/深色）、iOS 添加到主屏 meta 与 `apple-touch-icon`
- 图标由 `bash dev.sh icon` 依据 `assets/images/logo_pwa.png` 生成（不透明底色 + 安全区，适配 maskable 裁切）
- Service Worker 使用 `offline-first` 策略，首次访问后资源全量预缓存，可离线打开
- 安装入口由浏览器提供（地址栏安装按钮 / 菜单“安装应用”）

**Web 端登录流程**

Web 无法使用 `dart:io` 与 `webview_flutter`，登录实现按平台条件导入（`lib/services/casdoor_login.dart`）：

1. 点击登录 → 生成 PKCE 参数并写入本地存储，整页跳转到 Casdoor 授权页
2. Casdoor 带 `?code=...&state=...` 跳回站点
3. 应用启动时 `handleCasdoorRedirect()` 校验 state、换取 token 并写入本地存储，随后清理地址栏参数

> 桌面端仍使用系统浏览器 + 本地回环端口，移动端仍使用内置 WebView，行为不变。

**已知限制**

- Web 端沿用移动端布局（底部导航），暂未做宽屏 `NavigationRail` 响应式改造
- 登录跳转期间会离开应用页面，属于 Web 端 OAuth 的正常行为

## 配置说明

配置文件参考 `config.example.yaml`，主要配置项：

| 配置 | 说明 |
|------|------|
| `scheme.addr` | 服务监听地址 |
| `scheme.port` | 服务监听端口 |
| `db.type` | 数据库类型（sqlite3） |
| `db.name` | 数据库文件名 |
| `casdoors.endpoint` | Casdoor 服务地址 |
| `casdoors.client_id` | Casdoor Client ID |
| `casdoors.client_secret` | Casdoor Client Secret |
| `casdoors.organization_name` | Casdoor 组织名 |
| `casdoors.application_name` | Casdoor 应用名 |

## 许可证

私有项目，不对外发布。
