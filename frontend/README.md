# 生活管家（homekeeper）- Flutter 前端

家庭生活管家的 Flutter 前端项目，支持 Android、iOS、HarmonyOS NEXT（5.x 及以上 / API 17+）、Windows、macOS、Linux 及 Web（PWA）多端运行。

> 后端与整体说明见 [../README.md](../README.md)，设计见设计说明，
> 排错见排错记录（尤其 Web 构建与图标选择器章节）。

## 核心依赖

| 包名 | 用途 |
|------|------|
| flutter_bloc | 状态管理（Cubit 模式） |
| go_router + go_router_builder | 声明式路由与路由代码生成 |
| dio | HTTP 网络请求 |
| protobuf | Protobuf 序列化，与后端共用数据结构（Proto3Json） |
| hive_ce / hive_ce_flutter | 本地数据持久化 |
| flutter_secure_storage | 加密本地存储（token、AES 密钥）；鸿蒙使用 `flutter_secure_storage_ohos` |
| flutter_iconpicker | 分类/账户图标选择器（图标包需生成，见下） |
| flutter_form_builder + form_builder_validators | 表单与校验 |
| intl | 国际化与日期格式化 |
| flex_color_scheme | 主题管理 |
| get_it | 依赖注入 |
| talker_flutter | 日志管理 |
| equatable | 值对象相等性比较 |
| fixnum | Int64 支持（配合 protobuf） |
| package_info_plus | 读取应用包信息（关于页） |
| geolocator | 前台定位采集与权限处理（Android / iOS / HarmonyOS / Web / 桌面） |
| record / audioplayers | 录音、音频播放；鸿蒙使用对应 OHOS 实现 |
| image_picker / file_selector | 拍照、相册与文件选择；鸿蒙使用对应 OHOS 实现 |
| flutter_map + latlong2 | OSM 地图与轨迹绘制 |

## 功能特性

- **本地账号登录 / 登出**：页面内输入用户名密码，调用自建 `UserService/UserLogin`
- **交易流水**：分页加载、按支出/收入/转账筛选、分类图标展示、行内 more 菜单（复制/编辑/删除）
- **记账页**：支出/收入/转账，选择分类、资产账户、标签、日期、备注与位置描述
- **统计页**：月度/年度/自定义区间收支汇总、分类占比、账户分布、标签统计
- **分类管理**：收支通用分类（创建用户时自动生成常用分类，全部可编辑/删除），支持图标选择
- **标签管理**：自由创建标签，多对多关联交易
- **资产账户管理**：管理资金载体（微信、支付宝、银行卡等），含余额汇总
- **往来管理**：借贷/垫付报销/先用后付，支持多对多核销、利息与减免；往来型账户与流水双向自动镜像
- **周期性记账**：设置固定收支自动记账
- **位置轨迹（前台）**：打开 App 自动取一次，前台位置变化继续记录；本地加密队列、弱网补传；同时保存 WGS-84 / GCJ-02；OSM 轨迹页与可选高德逆地理编码；与随手记解耦
- **主题切换**：通过 FlexColorScheme 提供丰富主题
- **国际化**：中文 / English
- **Web / PWA**：可安装、离线可用，渲染引擎与字体全部本地化

## 目录结构

```
lib/
├── api/                    # ServerRepository —— 所有后端接口调用（ApiResult 包装）
├── blocs/                  # 状态管理（各业务 Cubit）
├── hive/                   # Hive 适配器注册
├── l10n/                   # 国际化资源与生成代码
├── models/                 # 数据模型（user、theme_language）
├── pages/                  # 页面
│   ├── transactions/           # 交易流水
│   ├── stats/                  # 统计
│   ├── assets/                 # 资产页
│   ├── asset_accounts/         # 资产账户管理
│   ├── deal/                   # 往来（借贷/垫付报销/先用后付 + 结算核销）
│   ├── transaction_form/       # 记账表单
│   ├── recurring_tasks/        # 周期性记账
│   ├── notes/                  # 日记本 / 记录 / 搜索 / 回收站 / 日历 / 日程提醒 / 位置轨迹
│   ├── categories/             # 分类管理
│   ├── tags/                   # 标签管理
│   ├── login/                  # 登录
│   ├── home/                   # 首页（遗留页，不在导航中）
│   └── settings/               # 设置（主题、语言、修改密码、关于）
├── proto/                  # 生成的 Protobuf Dart 代码（不入库）
├── router/                 # go_router 路由定义（*.g.dart 不入库）
├── services/               # 服务层（local_storage、app_theme、logger、位置采集 LocationTracker）
├── utils/                  # 工具（platform.dart 平台判定、category_icon 图标序列化、app_config）
├── app.dart                # MaterialApp 配置
└── main.dart               # 应用入口
```

## 开发指南

> 常规平台的 Flutter 命令统一走 `bash dev.sh <command>`（内部用 puro 管理 Flutter 版本）；
> 鸿蒙构建使用单独安装的 OHOS Flutter（`OHOS_FLUTTER`），入口仍是 `dev.sh`。
> **不要**直接 `flutter build`，构建号注入、commit hash 替换、APK 重命名都由脚本负责。

### 安装依赖

```bash
bash dev.sh get
```

### 生成图标包

`flutter_iconpicker` 发布包内的图标包是空 Map，首次开发前必须生成：

```bash
puro flutter pub run flutter_iconpicker:generate_packs -p material
```

> **只生成 `material`，不要带 `fontAwesomeIcons`**：FontAwesome 图标包依赖
> `font_awesome_flutter` 10.x，而 Flutter 3.44+ 把 `IconData` 标成了 `final class`，
> 带上它整个前端编译不过（界面里也只用 Material 图标）。
> 该命令会先把所有包重置为空 Map 再生成，所以重跑一次 `-p material` 即可清掉历史遗留的
> FontAwesome 包。
>
> 必须用 `puro flutter pub run`，不能用 `dart run`；升级 Flutter 或 iconpicker 后需重新执行
> （图标 codePoint 与生成时的 SDK 版本绑定）。详见排错记录 §1.5。

### 生成代码

路由（`router/*.g.dart`）、Hive 适配器与 l10n 使用代码生成，修改后需重新构建：

```bash
bash dev.sh build_runner
```

### 运行

```bash
bash dev.sh run            # 默认设备
bash dev.sh run chrome     # Chrome（Web）
bash dev.sh run windows    # Windows 桌面
bash dev.sh run web-server # Web Server 模式（浏览器手动访问）
bash dev.sh run-ohos       # HarmonyOS NEXT 真机（需 OHOS_FLUTTER）
```

### 构建

```bash
bash dev.sh build android  # Android APK（arm64，附加 --no-tree-shake-icons）
bash dev.sh build web      # Web / PWA
bash dev.sh build windows  # Windows
OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter bash dev.sh build ohos  # HarmonyOS HAP
```

构建发布版时会附加 `--no-tree-shake-icons`，避免字体树摇优化导致图标字体缺失。
构建结束后 dev.sh 会还原 `pubspec.yaml` 与关于页占位符；**若还原失败会静默残留**，
请用 `git diff --stat` 检查（见排错记录 §2.1）。

### HarmonyOS NEXT 构建

鸿蒙端使用 Flutter OHOS 版（`OHOS_FLUTTER` 指向其 `bin/flutter`），产出 Stage 模型 `.hap`，
仅支持 HarmonyOS NEXT 5.x 及以上（API 17+）；HarmonyOS 4.x 及更早仍使用 Android APK。

```bash
export OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter
export HOS_SDK_HOME=/path/to/command-line-tools/sdk   # 或 DEVECO_SDK_HOME
bash dev.sh build ohos
```

- 还需要 HarmonyOS Command Line Tools（或 DevEco Studio 自带工具链）、JDK 17+，
  并保证 `ohpm`、`hvigorw`、`hdc`、`node` 在 `PATH` 中。
- 第一次构建或升级依赖后，`build_ohos` 会用 OHOS Flutter 自动执行 `pub get`。
- 真机安装必须使用已签名 HAP。没有 DevEco 自动签名时，可用 AppGallery Connect 的证书在
  命令行签名：
  ```bash
  OHOS_CODESIGN=0 bash dev.sh build ohos   # 先产出未签名 HAP
  bash dev.sh sign-ohos                    # 读取 ohos/.sign/manual-sign.json
  ```
  `sign-ohos` 直接调用 SDK 的 `hap-sign-tool.jar`（默认按 `HOS_SDK_HOME` 查找，可用
  `OHOS_SIGN_TOOL` 覆盖），输出 `*-signed.hap`。配置示例（路径相对配置文件所在目录）：
  ```json
  {
    "keystore": "homekeeper.p12",
    "keystorePassword": "***",
    "keyAlias": "homekeeper",
    "keyPassword": "***",
    "certificate": "homekeeper.cer",
    "profile": "homekeeper.p7b"
  }
  ```
  该文件含明文密码，只能放 `ohos/.sign/`（已被 `.gitignore` 忽略），不要提交。
- 也可以使用 DevEco Studio 自动签名：在 DevEco 中打开 `ohos/`，通过
  **File → Project Structure → Signing Configs** 登录华为账号生成签名配置。DevEco 生成的
  `ohos/.sign/sign-config.json5` 中密码字段是加密的，`dev.sh sign-ohos` 不读取这个文件。
- HarmonyOS NEXT 真机不接受 OpenHarmony 社区默认调试证书，必须使用华为 AGC 签发的材料。
  通过 `hdc` 本地安装必须使用**调试证书 + 调试 Profile**，并在 AGC 把设备 UDID 加入 Profile；
  Profile 的 `bundle-name` 还必须与 `AppScope/app.json5` 的 `bundleName` 一致。
  发布证书 + 发布 Profile 用于 AGC 分发，签出的 HAP 不能 `hdc` 直装（错误 9568322）。
- 没有签名材料时可 `OHOS_CODESIGN=0 bash dev.sh build ohos` 做编译验证；产物不能安装。
- 构建产物在 `build/ohos/hap/`，同时按交付命名复制到仓库根的 `release/`。
- `entry/src/main/module.json5` 声明了 `INTERNET`、`LOCATION`、`APPROXIMATELY_LOCATION`、
  `MICROPHONE`、`KEEP_BACKGROUND_RUNNING`；`EntryAbility` 的 `backgroundModes` 为
  `audioRecording` / `audioPlayback`，供录音和语音播放使用；
  `resources/base/profile/network_config.json` 允许明文 HTTP，便于连接自建服务，
  若只使用 HTTPS 可将其关闭。
- 鸿蒙专用依赖：`flutter_secure_storage_ohos`、`image_picker_harmonyos`、`file_selector_harmonyos`、
  `audioplayers_ohos`，以及 CPF-Flutter 适配的 `record`、`geolocator`、`package_info_plus`、`path_provider`；
  `audioplayers` 的 Dart 层保持上游 6.5.1。git 依赖均固定到具体提交。
- 少数依赖做了鸿蒙兼容固定/修补：`hive_ce_flutter` 固定 2.3.4（更新版本会引入未覆盖 ohos 的
  `material_ui`/`cupertino_ui`）；`third_party/flex_color_scheme` 给 `TargetPlatform` switch 补默认分支；
  `third_party/file_selector_harmonyos` 修正 Linux 下大小写不一致的 `.ets` 文件名。
  升级这些依赖前先确认 Android/Web 与 HAP 都能构建。
- 共享 Dart 代码用 `isOhos()` 判断平台，不直接引用 `TargetPlatform.ohos`，
  以保证普通 Flutter 仍可编译 Android/Web。

### Web 构建与「零 gstatic」依赖

Web 构建请走脚本（内部已带 `--no-web-resources-cdn` 等参数）：

```bash
bash dev.sh build web
WEB_WASM=1 bash dev.sh build web     # WebAssembly 构建
```

Flutter Web 引擎有两处会去 `gstatic.com` 拉资源，国内网络下会导致启动页卡住，本项目都改成了本地：

1. **CanvasKit**：由 `--no-web-resources-cdn` 让引擎使用站点自带的 `canvaskit/` 目录；
2. **字体**（启动时的 Roboto + 中文/emoji 的 Noto 分片）：镜像在 `web/font-fallback/`，
   通过 `web/flutter_bootstrap.js` 里 `fontFallbackBaseUrl: "font-fallback/"` 生效。

镜像文件由 `tools/sync_web_fallback_fonts.py` 生成，**升级 Flutter 后需重新同步一次**
（引擎里的字体版本号会变，不同步会出现 404）：

```bash
bash dev.sh web-fonts                            # 默认：简体中文 + 拉丁 + emoji + Roboto
python3 tools/sync_web_fallback_fonts.py --all   # 需要日/韩/繁体等时：镜像引擎清单里的全部字体
```

### 可选环境变量（Web 构建）

| 变量 | 作用 |
|------|------|
| `WEB_BASE_HREF` | 子路径部署时的 base href，如 `/homekeeper/` |
| `WEB_API_BASE_URL` | 编译期注入默认 API 地址（`--dart-define=API_BASE_URL`） |
| `WEB_WASM` | 设为 `1` 改用 WebAssembly 构建（自动保留 JS 回退路径） |

## 错误处理契约（改前端写操作前必读）

`lib/api/server_repository.dart` 的 `_post` / `_postVoid` **不抛异常**，把一切错误
（业务 `code != SUCCESS`、`DioException`、解析异常）都转成 `ApiResult(success:false)` 返回。
调用方必须检查 `.success`，页面用 `BlocListener` + `listenWhen` 统一弹错误提示。

**漏检会导致「操作失败但界面照常关闭」的假成功。** 详细模式与示例见
排错记录 §1.1 / §1.2。

## 图标序列化说明

分类/账户图标通过 `flutter_iconpicker` 选取后，序列化为 JSON 字符串（包含 `codePoint` 和
`fontFamily`）存储到后端。显示时通过 `parseCategoryIcon()` 反序列化恢复为 `IconData`，
同时兼容旧版纯名称格式（如 `'restaurant'`）。

详见 `lib/utils/category_icon.dart`。
