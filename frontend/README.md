# Money Tracker - Flutter 前端

个人记账应用的 Flutter 前端项目，支持 Android、iOS、Windows、macOS、Linux 及 Web 多端运行。

## 核心依赖

| 包名 | 用途 |
|------|------|
| flutter_bloc | 状态管理（Cubit 模式） |
| go_router | 声明式路由管理 |
| dio | HTTP 网络请求 |
| protobuf | Protobuf 序列化，与后端共用数据结构 |
| hive_ce_flutter | 本地数据持久化 |
| flutter_secure_storage | 加密本地存储（密钥、Token） |
| flutter_iconpicker | 分类图标选择器 |
| intl | 国际化与日期格式化 |
| flex_color_scheme | 主题管理 |
| get_it | 全局实例注册与依赖注入 |
| talker_flutter | 日志管理 |
| equatable | 值对象相等性比较 |
| jwt_decoder | JWT Token 解析 |
| webview_flutter | Casdoor 内嵌登录页 |
| url_launcher | 打开外部链接 |
| crypto | PKCE 加密（Casdoor 登录流程） |

## 功能特性

- **Casdoor SSO 登录 / 登出**：支持桌面端 WebView 和移动端浏览器授权
- **首页仪表盘**：本月收支概览 + 最近交易
- **交易流水**：分页加载、按支出/收入筛选、分类图标展示、左滑删除
- **记账页**：支持选择分类、资产账户、标签、日期、备注
- **统计页**：月度/年度收支汇总、分类占比、账户支出分布
- **分类管理**：系统预设 + 自定义分类，支持图标选择（Material Icons）
- **标签管理**：自由创建标签，多对多关联交易
- **资产账户管理**：管理资金载体（微信、支付宝、银行卡等）
- **周期性记账**：设置固定收支自动记账
- **主题切换**：通过 FlexColorScheme 提供丰富主题
- **国际化**：支持多语言

## 目录结构

```
lib/
├── api/                    # ServerRepository - 所有后端接口调用
├── blocs/                  # 状态管理
│   ├── asset_account_cubit.dart
│   ├── category_cubit.dart
│   ├── home_cubit.dart
│   ├── recurring_task_cubit.dart
│   ├── stats_cubit.dart
│   ├── tag_cubit.dart
│   ├── transaction_form_cubit.dart
│   └── transaction_list_cubit.dart
├── hive/                   # Hive 适配器注册
├── l10n/                   # 国际化资源
├── models/                 # 数据模型（Casdoor、User 等）
├── pages/                  # 页面
│   ├── home/               # 首页
│   ├── transactions/       # 交易流水
│   ├── stats/              # 统计
│   ├── settings/           # 设置
│   ├── transaction_form/   # 记账表单
│   ├── asset_accounts/     # 资产账户管理
│   ├── categories/         # 分类管理
│   ├── tags/               # 标签管理
│   ├── recurring_tasks/    # 周期性记账
│   └── login/              # 登录
├── proto/                  # 生成的 Protobuf Dart 代码
├── router/                 # go_router 路由定义
├── services/               # 服务层
│   ├── local_storage.dart  # 本地存储（Token、设置、缓存）
│   ├── casdoor_auth_service.dart
│   ├── casdoor_webview_login.dart
│   └── desktop_oauth_service.dart
├── utils/                  # 工具函数
│   ├── category_icon.dart  # 分类图标序列化/反序列化
│   └── platform.dart
├── app.dart                # MaterialApp 配置
└── main.dart               # 应用入口
```

## 开发指南

### 安装依赖

```bash
flutter pub get
```

### 生成图标包

项目使用 `flutter_iconpicker` 提供分类图标选择功能，首次开发前需生成图标包：

```bash
dart run flutter_iconpicker:generate_packs --packs material
```

> 如修改了图标包配置，需重新运行此命令。

### 运行

```bash
flutter run
```

### 构建

构建发布版时需附加 `--no-tree-shake-icons` 标志，避免字体树摇优化导致图标字体缺失：

```bash
flutter build apk --no-tree-shake-icons        # Android
flutter build windows --no-tree-shake-icons     # Windows
flutter build macos --no-tree-shake-icons       # macOS
flutter build ios --no-tree-shake-icons         # iOS
```

### Web 构建与「零 gstatic」依赖

Web 构建请走脚本（内部已带 `--no-web-resources-cdn` 等参数）：

```bash
bash dev.sh build web
```

Flutter Web 引擎有两处会去 `gstatic.com` 拉资源，国内网络下会导致启动页卡住，本项目都改成了本地：

1. **CanvasKit**：由 `--no-web-resources-cdn` 让引擎使用站点自带的 `canvaskit/` 目录；
2. **字体**（启动时的 Roboto + 中文/emoji 的 Noto 分片）：镜像在 `web/font-fallback/`，
   通过 `web/flutter_bootstrap.js` 里 `_flutter.loader.load({ config: { fontFallbackBaseUrl: "font-fallback/" } })` 生效。

> `index.html` 中的 `window.flutterConfiguration` 在当前 Flutter 版本已废弃，会被
> `initializeEngine` 的配置覆盖而失效，不要再使用。

镜像文件由 `tools/sync_web_fallback_fonts.py` 生成，**升级 Flutter 后需重新同步一次**
（引擎里的字体版本号会变，不同步会出现 404）：

```bash
bash dev.sh web-fonts                            # 默认：简体中文 + 拉丁 + emoji + Roboto
python3 tools/sync_web_fallback_fonts.py --all   # 需要日/韩/繁体等时：镜像引擎清单里的全部字体
```

### 代码生成

路由和 Hive 适配器使用代码生成，修改后需重新构建：

```bash
dart run build_runner build --delete-conflicting-outputs
```

## 图标序列化说明

分类图标通过 `flutter_iconpicker` 选取后，序列化为 JSON 字符串（包含 `codePoint` 和 `fontFamily`）存储到后端。显示时通过 `parseCategoryIcon()` 反序列化恢复为 `IconData`，同时兼容旧版纯名称格式（如 `'restaurant'`）。

详见 `lib/utils/category_icon.dart`。
