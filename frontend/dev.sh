#!/usr/bin/bash

set -e

# ============================================================
# 构建目标配置
# ============================================================

# Android APK 只发 arm64-v8a。
#
# 这里用 flutter 的 --target-platform 取值（android-arm / android-arm64 / android-x64），
# 逗号分隔可放开多 ABI；产物名里的 ABI 后缀由 Flutter 自己决定（arm64-v8a 等）。
# 只保留 arm64：armeabi-v7a / x86_64 用不上，编译它们纯属浪费构建时间和产物空间。
TARGET_ABIS="android-arm64"

# 鸿蒙构建用的 OHOS Flutter。普通 Flutter 不包含 ohos 目标，必须单独指定。
# 不设默认值：SDK 路径属于本机环境信息，调用方通过 OHOS_FLUTTER 传入。
OHOS_FLUTTER="${OHOS_FLUTTER:-}"
OHOS_TARGET_ABI="ohos-arm64"
# 设为 0 时加 --no-codesign，仅用于没有签名材料的编译验证，产物不能装到真机。
OHOS_CODESIGN="${OHOS_CODESIGN:-1}"
# 手动签名配置（明文密码，只放 .sign/，不入库）；与 DevEco 生成的 sign-config.json5 无关。
OHOS_SIGN_CONFIG="${OHOS_SIGN_CONFIG:-ohos/.sign/manual-sign.json}"
# 鸿蒙构建会用 pubspec 版本重写 app.json5；临时备份路径（构建后恢复格式和版本）。
OHOS_APP_JSON_BACKUP=""

# 显示帮助信息
show_help() {
    cat << EOF
用法: $0 [选项] [平台]

选项:
  get          获取 Flutter 依赖包
  add          添加 Flutter 依赖包（puro flutter pub add）
  run          运行 Flutter 应用（puro flutter run），可指定设备
  run-ohos     用鸿蒙版 Flutter 运行应用（可指定设备）
  icon         执行 flutter_launcher_icons 图标生成
  splash       执行 flutter_native_splash 启动页生成
  build_runner 执行 build_runner 代码生成
  web-fonts    同步 Web 字体回退分片（Flutter 升级后需要执行一次）
  build        执行 Flutter 构建（会自动更新构建号）
  sign-ohos    给未签名 HAP 手动签名（读取 ohos/.sign/manual-sign.json）
  bump         递增版本号（patch +1），提交前先跑这个
  l10n         由 ARB 生成多语言代码（改完 lib/l10n/*.arb 后执行）
  all          执行所有任务（默认行为）
  help         显示此帮助信息

平台 (仅用于 build 和 all 命令):
  android      构建 Android APK（只出 arm64-v8a，见 TARGET_ABIS）
  ios          构建 iOS
  windows      构建 Windows 应用
  macos        构建 macOS 应用
  linux        构建 Linux 应用
  web          构建 Web 应用（PWA，产物为 build/web 静态站点）
  ohos         构建 HarmonyOS HAP（需设置 OHOS_FLUTTER）
  apk          Android APK 的别名
  appbundle    构建 Android App Bundle

示例:
  $0 get                     # 获取依赖包
  $0 add <package_name>      # 添加依赖包
  $0 run                     # 运行应用（默认设备）
  $0 run windows             # 运行应用（Windows设备）
  $0 run chrome              # 运行应用（Chrome浏览器）
  $0 run web-server          # 以 Web Server 模式运行（浏览器手动访问）
  $0 icon                    # 只生成应用图标
  $0 splash                  # 只生成启动页
  $0 build_runner            # 只运行代码生成
  $0 build android           # 只构建 Android APK
  $0 build windows           # 只构建 Windows 应用
  $0 build web               # 只构建 Web（PWA）
  $0 build ohos              # 构建 HarmonyOS HAP（OHOS_FLUTTER 指向鸿蒙版 flutter）
  $0 sign-ohos               # 给 build/ohos/hap 下最新的未签名 HAP 手动签名
  $0 run-ohos                # 用鸿蒙版 flutter 运行（可再加设备 id）
  $0 build apk               # 构建Android APK（apk是android的别名）
  $0 all android             # 执行所有任务并构建 Android APK
  $0 all                     # 执行所有任务（默认构建 Android APK）
  $0                         # 默认执行所有任务

环境变量:
  WEB_BASE_HREF     部署在子路径时指定 base href，例如 WEB_BASE_HREF=/homekeeper/
  WEB_API_BASE_URL  注入前端默认 API 地址（--dart-define=API_BASE_URL），
                    例如 WEB_API_BASE_URL=https://homekeeper.example.com
                    应用内仍可在登录页覆盖该地址
  WEB_WASM          设为 1 时改用 WebAssembly 构建（--wasm）：首屏更小、启动更快
                    （wasm 编译快于 JS 解析），会自动保留 JS 回退路径
  OHOS_FLUTTER      鸿蒙版 Flutter 的可执行文件路径（…/flutter_flutter/bin/flutter），
                    构建 / 运行 ohos 时必填；该 SDK 与本机 puro 管理的普通 Flutter 分开
  OHOS_CODESIGN     设为 0 时跳过签名（仅编译验证，产物不能安装）
  OHOS_SIGN_CONFIG  手动签名配置，默认 ohos/.sign/manual-sign.json
  OHOS_SIGN_TOOL    hap-sign-tool.jar 路径；默认取 HOS_SDK_HOME 下的 SDK
  HOS_SDK_HOME      HarmonyOS SDK 根目录（默认据此查找 hap-sign-tool.jar）

注意:
  - 只有在执行 'build' 或 'all' 命令时才会自动更新构建号
  - 如果不指定平台，默认构建 Android APK
  - Android APK 只编译并发布 arm64-v8a（TARGET_ABIS，位于脚本开头），
    不会产出 armeabi-v7a / x86_64；构建前会清掉上次残留的 APK，避免旧包被贴上新的版本号
  - 'add' 命令支持添加多个包，如: $0 add dio hive
  - Web 端登录与原生一致（普通 HTTP 请求），无 OAuth 跳转/redirect_uri；
    PWA 安装与 flutter_secure_storage 都要求 HTTPS（localhost 除外）
  - 鸿蒙构建还需要 HarmonyOS SDK / ohpm / hvigor / hdc（见 README）；
    本脚本只负责调用 OHOS_FLUTTER 并整理产物，不替调用方安装 SDK
  - sign-ohos 直接调用 hap-sign-tool，使用 .sign/manual-sign.json 里的明文密码；
    它与 DevEco 生成的 .sign/sign-config.json5 是两套配置，后者密码必须由 DevEco 加密
EOF
}

# 关于页面路径
ABOUT_FILE="lib/pages/settings/about_page.dart"


# 检查必要的命令是否存在
check_command() {
    if ! command -v "$1" &> /dev/null; then
        echo "❌ 错误: 命令 '$1' 未找到，请安装后重试"
        exit 1
    fi
}

# 检查Flutter和Dart命令
check_flutter_commands() {
    if ! command -v puro &> /dev/null; then
        echo "❌ 错误: puro命令未找到，请确保Puro已正确安装并配置PATH"
        exit 1
    fi

    # 验证 puro flutter 和 puro dart 是否可用
    if ! puro flutter --version &> /dev/null; then
        echo "❌ 错误: puro flutter 不可用，请确保Puro已正确配置Flutter"
        exit 1
    fi

    if ! puro dart --version &> /dev/null; then
        echo "❌ 错误: puro dart 不可用，请确保Puro已正确配置Dart"
        exit 1
    fi
}

# 检查鸿蒙版 Flutter
#
# 普通 Flutter 没有 ohos 目标；这里只认调用方给的 OHOS_FLUTTER，
# 不猜机器路径，也不替调用方安装 HarmonyOS SDK。
check_ohos_flutter() {
    if [[ -z "$OHOS_FLUTTER" ]]; then
        echo "❌ 错误: 未设置 OHOS_FLUTTER，请指向鸿蒙版 Flutter 的 bin/flutter"
        echo "   例如: OHOS_FLUTTER=/path/to/flutter_flutter/bin/flutter bash dev.sh build ohos"
        exit 1
    fi
    if [[ ! -x "$OHOS_FLUTTER" ]]; then
        echo "❌ 错误: OHOS_FLUTTER 不可执行: $OHOS_FLUTTER"
        exit 1
    fi
    if ! "$OHOS_FLUTTER" --version &> /dev/null; then
        echo "❌ 错误: OHOS_FLUTTER 无法运行: $OHOS_FLUTTER"
        exit 1
    fi
}

# 更新版本构建号
# 递增版本号：patch +1，构建号保持 +1
#
# 版本规则（frontend/pubspec.yaml 的 version: X.Y.Z+N）：
#   - 只递增 patch：1.0.N → 1.0.(N+1)，minor/major 由人决定
#   - 构建号 N 固定写 1；dev.sh build 会临时换成 +YYYYMMDD
#     （Android versionCode 需要单调递增的整数），构建后还原
#   - APK 文件名 = homekeeper_<X.Y.Z>_<YYYYMMDD>-<commit>_<abi>.apk
bump_version() {
    if [[ ! -f "pubspec.yaml" ]]; then
        echo "❌ 错误: pubspec.yaml文件未找到"
        exit 1
    fi

    # 一次 sed 同时取出 semver 与构建号
    local CUR SEMVER BUILD MAJOR REST MINOR PATCH NEW_VERSION
    CUR=$(sed -n -E 's/^version: ([0-9]+\.[0-9]+\.[0-9]+)(\+[0-9a-zA-Z_.+-]+)?$/\1 \2/p' pubspec.yaml | head -1)
    if [[ -z "$CUR" ]]; then
        echo "❌ 错误: 无法从 pubspec.yaml 读取版本号（应形如 1.0.3+1）"
        exit 1
    fi
    SEMVER="${CUR%% *}"
    BUILD="${CUR##* }"
    BUILD="${BUILD#+}"
    [[ -z "$BUILD" ]] && BUILD=1

    MAJOR="${SEMVER%%.*}"
    REST="${SEMVER#*.}"
    MINOR="${REST%%.*}"
    PATCH="${REST##*.}"
    NEW_VERSION="${MAJOR}.${MINOR}.$((PATCH + 1))+${BUILD}"

    # 用 -E (ERE) 标准量词：BRE 的 \( 后跟 \+ 是 POSIX 未定义行为（见 排错记录 §2.3）
    sed -i -E "s/^version: [0-9]+\.[0-9]+\.[0-9]+(\+[0-9a-zA-Z_.+-]+)?$/version: ${NEW_VERSION}/" pubspec.yaml

    if grep -q "^version: ${NEW_VERSION}$" pubspec.yaml; then
        echo "✅ 版本号: ${SEMVER}+${BUILD} → ${NEW_VERSION}"
    else
        echo "❌ 版本号更新失败"
        exit 1
    fi
}

update_build_number() {
    echo "🔧 开始更新构建号..."

    # 检查sed命令
    if [[ "$OSTYPE" == "darwin"* ]]; then
        if command -v gsed &> /dev/null; then
            SED_CMD="gsed"
        else
            SED_CMD="sed"
            check_command "sed"
        fi
    else
        SED_CMD="sed"
        check_command "sed"
    fi

    # 检查其他必要命令
    check_command "date"
    check_command "grep"
    check_command "cp"
    check_command "rm"
    # 检查git命令
    check_command "git"

    # 检查pubspec.yaml文件是否存在
    if [[ ! -f "pubspec.yaml" ]]; then
        echo "❌ 错误: pubspec.yaml文件未找到"
        exit 1
    fi

    # 获取当前版本信息
    if ! CURRENT_VERSION_LINE=$(grep -E '^version: [0-9]+\.[0-9]+\.[0-9]+(\+[0-9a-zA-Z_.+-]+)?$' pubspec.yaml); then
        echo "❌ 错误: 无法从pubspec.yaml中读取版本号"
        exit 1
    fi

    # 提取主版本号和构建号
    CURRENT_VERSION=$(echo "$CURRENT_VERSION_LINE" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+')
    CURRENT_BUILD=$(echo "$CURRENT_VERSION_LINE" | grep -oE '\+[0-9a-zA-Z_.+-]+' | sed 's/\+//' || echo "")

    # 获取当前日期，格式为YYYYMMDD
    CURRENT_DATE=$(date +%Y%m%d)
    # 获取当前commit hash的前8位
    COMMIT_HASH=$(git rev-parse --short=8 HEAD)
    # 构建新的构建号：日期 + commit hash（用于versionName）
    NEW_BUILD_NUMBER="${CURRENT_DATE}-${COMMIT_HASH}"
    echo "当前版本: $CURRENT_VERSION, 当前构建号: $CURRENT_BUILD, 新构建号: $NEW_BUILD_NUMBER"

    # 备份原始pubspec.yaml文件
    cp pubspec.yaml pubspec.yaml.backup
    echo "✅ 已备份pubspec.yaml文件"

    # 构建新的版本字符串 - 使用 only the date as the version code part (for Android compatibility)
    # The version format will be: MAJOR.MINOR.PATCH+VERSION_CODE (where VERSION_CODE is just the date)
    # But we'll store the full build info in a way that Flutter can handle
    NEW_VERSION="$CURRENT_VERSION+$CURRENT_DATE"

    # 使用适当的sed命令进行替换
    # 用 -E (ERE) 标准量词,避免 BRE 的 \( 后跟 \+ 在部分 sed 实现上行为未定义
    if [[ "$OSTYPE" == "darwin"* ]]; then
        if [[ "$SED_CMD" == "gsed" ]]; then
            $SED_CMD -i -E "s/^version: [0-9]+\.[0-9]+\.[0-9]+(\+[0-9a-zA-Z_.+-]+)?$/version: $NEW_VERSION/" pubspec.yaml
        else
            $SED_CMD -i '' -E "s/^version: [0-9]+\.[0-9]+\.[0-9]+(\+[0-9a-zA-Z_.+-]+)?$/version: $NEW_VERSION/" pubspec.yaml
        fi
    else
        $SED_CMD -i -E "s/^version: [0-9]+\.[0-9]+\.[0-9]+(\+[0-9a-zA-Z_.+-]+)?$/version: $NEW_VERSION/" pubspec.yaml
    fi

    # 验证更新是否成功
    if grep -q "version: $NEW_VERSION" pubspec.yaml; then
        echo "✅ 版本构建号已成功更新为: $NEW_VERSION"
        echo "ℹ️  注意: Android versionCode使用日期 $CURRENT_DATE，完整构建信息为 $NEW_BUILD_NUMBER"
    else
        echo "❌ 版本构建号更新失败，恢复备份文件"
        cp pubspec.yaml.backup pubspec.yaml
        rm pubspec.yaml.backup
        exit 1
    fi
}

# 恢复构建号（在构建完成后）
restore_build_number() {
    if [[ -f "pubspec.yaml.backup" ]]; then
        echo "🔄 恢复原始构建号..."
        cp pubspec.yaml.backup pubspec.yaml
        rm pubspec.yaml.backup
        echo "✅ 构建号已恢复"
    fi
}

# 备份鸿蒙 app.json5：
# flutter build hap 会把 pubspec 的版本写进 AppScope/app.json5（并重排成严格 JSON），
# 构建后必须还原，否则每次构建都会把日期构建号留在仓库里。
backup_ohos_app_json() {
    if [[ ! -f "ohos/AppScope/app.json5" ]]; then
        return 0
    fi
    OHOS_APP_JSON_BACKUP="$(mktemp "${TMPDIR:-/tmp}/homekeeper-app-json.XXXXXX")"
    cp -p "ohos/AppScope/app.json5" "$OHOS_APP_JSON_BACKUP"
}

restore_ohos_app_json() {
    if [[ -n "$OHOS_APP_JSON_BACKUP" && -f "$OHOS_APP_JSON_BACKUP" ]]; then
        cp -p "$OHOS_APP_JSON_BACKUP" "ohos/AppScope/app.json5"
        rm -f "$OHOS_APP_JSON_BACKUP"
        OHOS_APP_JSON_BACKUP=""
    fi
}

# 替换about页面中的commit hash占位符
replace_commit_hash_in_about() {
    if [[ ! -f "$ABOUT_FILE" ]]; then
        echo "⚠️  警告: about页面文件未找到: $ABOUT_FILE"
        return 0
    fi

    # 获取当前commit hash的前8位
    COMMIT_HASH=$(git rev-parse --short=8 HEAD)
    # 获取构建日期(YYYYMMDD),注入 about 页面构建号
    BUILD_DATE=$(date +%Y%m%d)

    # 备份about页面文件
    cp "$ABOUT_FILE" "$ABOUT_FILE.backup"
    echo "✅ 已备份about页面文件"

    # 替换{{commit-hash}}和{{build-number}}占位符
    # 注:不直接用 PackageInfo.buildNumber --split-per-abi 会把它 override 为
    # abiIndex*1000+base(如 20262817),日期语义丢失,故构建时注入真实日期
    if [[ "$OSTYPE" == "darwin"* ]]; then
        if command -v gsed &> /dev/null; then
            gsed -i -e "s/{{commit-hash}}/$COMMIT_HASH/g" -e "s/{{build-number}}/$BUILD_DATE/g" "$ABOUT_FILE"
        else
            sed -i '' -e "s/{{commit-hash}}/$COMMIT_HASH/g" -e "s/{{build-number}}/$BUILD_DATE/g" "$ABOUT_FILE"
        fi
    else
        sed -i -e "s/{{commit-hash}}/$COMMIT_HASH/g" -e "s/{{build-number}}/$BUILD_DATE/g" "$ABOUT_FILE"
    fi

    echo "✅ About页面中的commit hash已替换为: $COMMIT_HASH, 构建日期: $BUILD_DATE"
}

# 恢复about页面中的commit hash占位符
restore_commit_hash_in_about() {
    if [[ -f "$ABOUT_FILE.backup" ]]; then
        echo "🔄 恢复about页面中的commit hash占位符..."
        cp "$ABOUT_FILE.backup" "$ABOUT_FILE"
        rm "$ABOUT_FILE.backup"
        echo "✅ About页面已恢复"
    fi
}

# 生成应用图标
#
# 两步：先把 resources/icon/app_icon.svg 渲染成各尺寸 PNG（需要 python3 + cairosvg + Pillow），
# 再交给 flutter_launcher_icons 铺到 Android / Web / Windows。
generate_icons() {
    echo "🎨 生成应用图标..."
    python3 resources/icon/render_icons.py
    puro flutter pub run flutter_launcher_icons
    # favicon 放在最后：launcher_icons 会用 maskable 版本覆盖它，16px 下看不清
    python3 resources/icon/render_icons.py --favicon
    echo "✅ 应用图标生成完成"
}

# 生成启动页
generate_splash() {
    echo "🌅 生成启动页..."
    puro flutter pub run flutter_native_splash:create
    normalize_web_index
    echo "✅ 启动页生成完成"
}

# flutter_native_splash 每次重写 web/index.html 都会追加空白行（只含空格的行与空行），
# 这里把连续空白行折叠成一行，保证反复执行 splash / all 后 index.html 内容保持幂等
normalize_web_index() {
    local index="web/index.html"
    [[ -f "$index" ]] || return 0
    awk '
        /^[[:space:]]*$/ { blank++; if (blank > 1) next; }
        !/^[[:space:]]*$/ { blank = 0 }
        { print }
    ' "$index" > "$index.tmp"
    mv "$index.tmp" "$index"
}

# 同步 Web 字体回退分片（引擎默认从 fonts.gstatic.com 按需下载，国内不可达）
sync_web_fallback_fonts() {
    echo "🔤 同步 Web 字体回退分片..."
    local FLUTTER_ROOT
    FLUTTER_ROOT="$(dirname "$(dirname "$(command -v flutter)")")"
    FLUTTER_ROOT="$FLUTTER_ROOT" python3 tools/sync_web_fallback_fonts.py
}

# 运行代码生成
# 生成多语言代码
cmd_l10n() {
    check_flutter_commands
    echo "🌐 生成多语言代码..."
    puro flutter gen-l10n
    echo "✅ 多语言代码生成完成！"
}

run_build_runner() {
    echo "🔨 运行代码生成..."
    # --force-jit：依赖树里存在带 build hook 的包（objective_c）时，
    # build_runner 默认的 AOT 编译会报 "'dart compile' does not support build hooks"，
    # 强制走 JIT 可绕过该限制
    puro flutter pub run build_runner build --delete-conflicting-outputs --force-jit
    echo "✅ 代码生成完成"
}

# 执行Flutter构建
run_flutter_build() {
    local PLATFORM="${1:-android}"  # 默认构建 android

    echo "🏗️  执行Flutter构建..."
    echo "🎯 目标平台: $PLATFORM"

    # 获取应用名称、版本号和构建号
    APP_NAME=$(grep -E '^name: ' pubspec.yaml | sed 's/name: //' | tr -d ' ')
    VERSION_INFO=$(grep -E '^version: ' pubspec.yaml | sed 's/version: //' | tr -d '\r')
    VERSION=$(echo "$VERSION_INFO" | cut -d'+' -f1)
    BUILD_NUMBER_DATE=$(echo "$VERSION_INFO" | cut -d'+' -f2)

    # 获取当前commit hash的前8位 for filename
    COMMIT_HASH=$(git rev-parse --short=8 HEAD)
    BUILD_NUMBER="${BUILD_NUMBER_DATE}-${COMMIT_HASH}"

    echo "应用名称: $APP_NAME"
    echo "版本号: $VERSION"
    echo "构建号: $BUILD_NUMBER"

    # 根据平台执行不同的构建命令
    case "$PLATFORM" in
        android|apk)
            build_android_apk "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        appbundle)
            build_android_appbundle "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        ios)
            build_ios "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        windows)
            build_windows "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        macos)
            build_macos "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        linux)
            build_linux "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        web)
            build_web "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        ohos)
            build_ohos "$APP_NAME" "$VERSION" "$BUILD_NUMBER"
            ;;
        *)
            echo "❌ 错误: 不支持的平台 '$PLATFORM'"
            echo "支持的平台: android, apk, appbundle, ios, windows, macos, linux, web, ohos"
            exit 1
            ;;
    esac
}

# 构建 Android APK
build_android_apk() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    echo "📦 构建 Android APK..."
    echo "版本信息: ${VERSION}_${BUILD_NUMBER}"
    echo "目标 ABI: ${TARGET_ABIS}"

    local APK_DIR="build/app/outputs/flutter-apk"

    # 先清掉上一次的产物。
    #
    # Flutter 不会删除本次未构建的 ABI 留下的旧 APK，而下面的重命名循环是按目录 glob 的，
    # 会把陈年旧包贴上今天的版本号+commit 一起发出去（实测 armeabi-v7a / x86_64 的包
    # 从 7 月起一直是同一份字节，却被标成每次新构建的产物）。清干净后循环只会看到本次产物。
    rm -f "$APK_DIR"/app-*-release.apk "$APK_DIR"/app-*-release.apk.sha1

    # 执行构建（使用 ABI 拆分减小体积；目标 ABI 见 TARGET_ABIS）
    puro flutter build apk --release --split-per-abi --no-tree-shake-icons --target-platform "$TARGET_ABIS"

    # 查找本次生成的APK文件（split-per-abi 每个 ABI 一个）
    local found=0

    for apk in "$APK_DIR"/app-*-release.apk; do
        [ -f "$apk" ] || continue
        found=1

        # 提取 ABI 后缀，如 arm64-v8a, armeabi-v7a, x86_64
        local basename=$(basename "$apk")
        local abi=$(echo "$basename" | sed -E 's/app-(.+)-release\.apk/\1/')

        # 构建新文件名
        local new_name="${APP_NAME}_${VERSION}_${BUILD_NUMBER}_${abi}.apk"
        local new_path="$APK_DIR/$new_name"

        cp "$apk" "$new_path"

        if [[ -f "$new_path" ]]; then
            echo "✅ $new_name ($(du -h "$new_path" | cut -f1))"
        fi
    done

    if [[ $found -eq 0 ]]; then
        echo "❌ Flutter构建失败，未找到输出文件"
        echo "🔍 搜索其他可能的输出位置..."
        find build/ -name "*.apk" 2>/dev/null | head -5
        exit 1
    fi

    echo "📁 文件位置: $APK_DIR"
}

# 构建 Android App Bundle
build_android_appbundle() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    # 构建输出文件名
    local OUTPUT_NAME="${APP_NAME}_${VERSION}_${BUILD_NUMBER}.aab"

    echo "📦 构建 Android App Bundle..."
    echo "目标输出文件名: $OUTPUT_NAME"

    # 执行构建
    puro flutter build appbundle --release --no-tree-shake-icons

    # 查找生成的AAB文件
    local DEFAULT_AAB="build/app/outputs/bundle/release/app-release.aab"

    if [[ -f "$DEFAULT_AAB" ]]; then
        echo "✅ Flutter构建完成，找到默认输出文件: $(basename "$DEFAULT_AAB")"

        # 重命名文件
        local OUTPUT_PATH="build/app/outputs/bundle/release/$OUTPUT_NAME"
        cp "$DEFAULT_AAB" "$OUTPUT_PATH"

        if [[ -f "$OUTPUT_PATH" ]]; then
            echo "✅ 文件已重命名为: $OUTPUT_NAME"
            echo "📁 文件位置: $OUTPUT_PATH"
            echo "📊 文件大小: $(du -h "$OUTPUT_PATH" | cut -f1)"
        else
            echo "❌ 文件重命名失败"
            echo "📁 原始文件位置: $DEFAULT_AAB"
        fi
    else
        echo "❌ Flutter构建失败，未找到输出文件"
        find build/ -name "*.aab" 2>/dev/null | head -5
        exit 1
    fi
}

# 构建 iOS
build_ios() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    echo "📱 构建 iOS..."

    # 执行构建
    puro flutter build ios --release --no-tree-shake-icons

    if [[ -d "build/ios/iphoneos" ]]; then
        echo "✅ iOS构建完成"
        echo "📁 输出目录: build/ios/iphoneos"
    else
        echo "❌ iOS构建失败"
        exit 1
    fi
}

# 构建 Windows
build_windows() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    # 构建输出文件名
    local OUTPUT_NAME="${APP_NAME}_${VERSION}_${BUILD_NUMBER}"

    echo "🪟 构建 Windows..."
    echo "目标输出目录: $OUTPUT_NAME"

    # 执行构建
    puro flutter build windows --release --no-tree-shake-icons

    if [[ -d "build/windows/x64/runner/Release" ]]; then
        echo "✅ Windows构建完成"
        echo "📁 输出目录: build/windows/x64/runner/Release"

        # 可以选择打包成zip
        local ZIP_NAME="${OUTPUT_NAME}.zip"
        if command -v zip &> /dev/null; then
            echo "📦 打包成zip..."
            (cd build/windows/x64/runner && zip -r "../../../$ZIP_NAME" Release)
            echo "✅ 压缩包: $ZIP_NAME"
            echo "📊 文件大小: $(du -h "$ZIP_NAME" 2>/dev/null | cut -f1 || echo "N/A")"
        fi
    else
        echo "❌ Windows构建失败"
        exit 1
    fi
}

# 构建 macOS
build_macos() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    echo "🍎 构建 macOS..."

    # 执行构建
    puro flutter build macos --release --no-tree-shake-icons

    if [[ -d "build/macos/Build/Products/Release" ]]; then
        echo "✅ macOS构建完成"
        echo "📁 输出目录: build/macos/Build/Products/Release"
    else
        echo "❌ macOS构建失败"
        exit 1
    fi
}

# 构建 Linux
build_linux() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    echo "🐧 构建 Linux..."

    # 执行构建
    puro flutter build linux --release --no-tree-shake-icons

    if [[ -d "build/linux/x64/release/bundle" ]]; then
        echo "✅ Linux构建完成"
        echo "📁 输出目录: build/linux/x64/release/bundle"
    else
        echo "❌ Linux构建失败"
        exit 1
    fi
}

# 构建 Web
build_web() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    # 构建输出文件名
    local OUTPUT_NAME="${APP_NAME}_${VERSION}_${BUILD_NUMBER}_web"

    echo "🌐 构建 Web（PWA）..."

    # 子路径部署时通过 WEB_BASE_HREF 指定 base href，例如 /homekeeper/
    local BASE_HREF_ARGS=()
    if [[ -n "$WEB_BASE_HREF" ]]; then
        echo "🔗 base href: $WEB_BASE_HREF"
        BASE_HREF_ARGS=(--base-href "$WEB_BASE_HREF")
    fi

    # 编译期注入默认 API 地址，避免每个浏览器/设备都要在应用内手动配置
    local API_URL_ARGS=()
    if [[ -n "$WEB_API_BASE_URL" ]]; then
        echo "🔌 默认 API 地址: $WEB_API_BASE_URL"
        API_URL_ARGS=(--dart-define=API_BASE_URL="$WEB_API_BASE_URL")
    fi

    # 可选 WebAssembly 构建：main.dart.wasm + skwasm 渲染器（JS 回退路径仍在）
    local WASM_ARGS=()
    if [[ -n "$WEB_WASM" ]]; then
        echo "⚡ WebAssembly 构建（--wasm）"
        WASM_ARGS=(--wasm)
    fi

    # --no-web-resources-cdn：让 CanvasKit 走站点自带的 canvaskit/ 目录。
    # Flutter 默认从 www.gstatic.com 加载引擎，国内网络无法访问会卡死在启动页。
    # offline-first：Service Worker 预缓存全部资源，离线可用（PWA 必需）
    puro flutter build web \
        --release \
        --no-tree-shake-icons \
        --no-web-resources-cdn \
        --pwa-strategy offline-first \
        "${BASE_HREF_ARGS[@]}" \
        "${API_URL_ARGS[@]}" \
        "${WASM_ARGS[@]}"

    if [[ -d "build/web" ]]; then
        echo "✅ Web构建完成"
        echo "📁 输出目录: build/web"
        echo "ℹ️  PWA 需要 HTTPS（localhost 除外）才能安装"
        echo "ℹ️  登录后端需可跨域访问：后端 cors.allow_origins 应包含站点地址"

        # 可以选择打包成zip
        local ZIP_NAME="${OUTPUT_NAME}.zip"
        if command -v zip &> /dev/null; then
            echo "📦 打包成zip..."
            (cd build && zip -r "$ZIP_NAME" web)
            echo "✅ 压缩包: $ZIP_NAME"
            echo "📊 文件大小: $(du -h "build/$ZIP_NAME" 2>/dev/null | cut -f1 || echo "N/A")"
        fi
    else
        echo "❌ Web构建失败"
        exit 1
    fi
}

# 构建鸿蒙 HAP
build_ohos() {
    local APP_NAME="$1"
    local VERSION="$2"
    local BUILD_NUMBER="$3"

    local ABI_SUFFIX="$OHOS_TARGET_ABI"
    local CODESIGN_ARGS=()
    if [[ "$OHOS_CODESIGN" == "0" ]]; then
        ABI_SUFFIX="${ABI_SUFFIX}-unsigned"
        CODESIGN_ARGS=(--no-codesign)
    fi

    local OUTPUT_NAME="${APP_NAME}_${VERSION}_${BUILD_NUMBER}_${ABI_SUFFIX}.hap"

    echo "📦 构建 HarmonyOS HAP..."
    echo "版本信息: ${VERSION}_${BUILD_NUMBER}"
    echo "目标 ABI: ${OHOS_TARGET_ABI}"
    echo "OHOS Flutter: ${OHOS_FLUTTER}"

    # 清掉上一轮产物，避免构建未更新时误打包旧 HAP
    rm -f build/ohos/hap/*.hap
    rm -f ohos/entry/build/default/outputs/default/entry-default-*.hap

    # 一次显式解析依赖，失败时能在这里看清是哪个包的问题
    "$OHOS_FLUTTER" pub get
    "$OHOS_FLUTTER" build hap \
        --release \
        --no-tree-shake-icons \
        --no-pub \
        --target-platform "$OHOS_TARGET_ABI" \
        "${CODESIGN_ARGS[@]}"

    local HAP=""
    if compgen -G "build/ohos/hap/*.hap" > /dev/null; then
        HAP="$(ls -t build/ohos/hap/*.hap | head -n 1)"
    elif compgen -G "ohos/entry/build/default/outputs/default/*.hap" > /dev/null; then
        HAP="$(ls -t ohos/entry/build/default/outputs/default/*.hap | head -n 1)"
    fi

    if [[ -z "$HAP" || ! -f "$HAP" ]]; then
        echo "❌ HAP 构建失败，未找到输出文件"
        find build/ohos ohos -type f -name '*.hap' 2>/dev/null | head -5
        exit 1
    fi

    # 同一份产物放两处：build/ 便于回看，release/ 是交付目录
    local BUILD_PATH="build/ohos/hap/$OUTPUT_NAME"
    mkdir -p build/ohos/hap ../release
    cp "$HAP" "$BUILD_PATH"
    cp "$HAP" "../release/$OUTPUT_NAME"

    echo "✅ $OUTPUT_NAME ($(du -h "$BUILD_PATH" | cut -f1))"
    echo "📁 构建产物: $BUILD_PATH"
    echo "📦 交付包: ../release/$OUTPUT_NAME"
    if [[ "$OHOS_CODESIGN" == "0" ]]; then
        echo "⚠️  未签名产物，不能安装到真机；请用 $0 sign-ohos 手动签名，或配置 DevEco 签名后重新构建"
    fi
}

# 用 AGC 证书 / Profile 给未签名 HAP 手动签名。
# 密码只从 .sign/manual-sign.json 读取；不依赖 DevEco 的加密 sign-config.json5。
sign_ohos() {
    local HAP="${1:-}"
    if [[ -z "$HAP" ]]; then
        HAP="$(ls -t build/ohos/hap/*-unsigned.hap 2>/dev/null | head -n 1 || true)"
    fi
    if [[ -z "$HAP" || ! -f "$HAP" ]]; then
        echo "❌ 错误: 未找到未签名 HAP，请先执行 OHOS_CODESIGN=0 bash dev.sh build ohos"
        exit 1
    fi
    if [[ ! -f "$OHOS_SIGN_CONFIG" ]]; then
        echo "❌ 错误: 找不到签名配置: $OHOS_SIGN_CONFIG"
        echo "   请按 README 的鸿蒙签名说明准备 certificate/profile 和 manual-sign.json"
        exit 1
    fi
    check_command python3

    local SIGN_ARGS=(--config "$OHOS_SIGN_CONFIG" --hap "$HAP")
    if [[ -n "${2:-}" ]]; then
        SIGN_ARGS+=(--out "$2")
    fi
    python3 tools/sign_ohos.py "${SIGN_ARGS[@]}"
}

# 获取参数
ACTION="${1:-all}"
PLATFORM="${2:-android}"  # 默认平台为 android

case "$ACTION" in
    get)
        check_flutter_commands
        puro flutter pub get
        ;;

    add)
        check_flutter_commands
        if [[ -z "$2" ]]; then
            echo "❌ 错误: 请指定要添加的包名"
            echo "用法: $0 add <package_name>"
            exit 1
        fi
        echo "📦 添加依赖包: $2"
        puro flutter pub add "$2"
        ;;

    run)
        check_flutter_commands
        if [[ -n "$2" ]]; then
            echo "🚀 运行 Flutter 应用（设备: $2）..."
            puro flutter run -d "$2"
        else
            echo "🚀 运行 Flutter 应用..."
            puro flutter run
        fi
        ;;

    run-ohos)
        check_ohos_flutter
        if [[ -n "${2:-}" ]]; then
            echo "🚀 运行鸿蒙 Flutter 应用（设备: $2）..."
            "$OHOS_FLUTTER" run -d "$2"
        else
            echo "🚀 运行鸿蒙 Flutter 应用..."
            "$OHOS_FLUTTER" run
        fi
        ;;

    clean)
        check_flutter_commands
        echo "🧹 清理 Flutter 构建缓存..."
        puro flutter clean
        echo "✅ Flutter 缓存清理完成"
        ;;

    icon)
        check_flutter_commands
        puro flutter pub get
        generate_icons
        ;;

    splash)
        check_flutter_commands
        puro flutter pub get
        generate_splash
        ;;

    build_runner)
        check_flutter_commands
        puro flutter pub get
        run_build_runner
        ;;

    web-fonts)
        check_flutter_commands
        sync_web_fallback_fonts
        ;;

    bump)
        bump_version
        ;;

    sign-ohos)
        sign_ohos "${2:-}" "${3:-}"
        ;;

    l10n)
        cmd_l10n
        ;;

    build)
        if [[ "$PLATFORM" == "ohos" ]]; then
            check_ohos_flutter
        else
            check_flutter_commands
        fi
        # 在第一次修改文件之前就设置 trap，确保任何阶段失败都能恢复
        trap 'restore_build_number; restore_commit_hash_in_about; restore_ohos_app_json' EXIT
        backup_ohos_app_json
        update_build_number
        replace_commit_hash_in_about
        # 鸿蒙构建由 build_ohos 内部用 OHOS Flutter 解析依赖
        if [[ "$PLATFORM" != "ohos" ]]; then
            puro flutter pub get
        fi
        run_flutter_build "$PLATFORM"
        restore_build_number
        restore_commit_hash_in_about
        restore_ohos_app_json
        trap - EXIT
        ;;

    all|"")
        check_flutter_commands
        if [[ "$PLATFORM" == "ohos" ]]; then
            check_ohos_flutter
        fi
        # 在第一次修改文件之前就设置 trap，确保任何阶段失败都能恢复
        trap 'restore_build_number; restore_commit_hash_in_about; restore_ohos_app_json' EXIT
        backup_ohos_app_json
        update_build_number
        replace_commit_hash_in_about
        puro flutter pub get
        generate_icons
        generate_splash
        run_build_runner
        run_flutter_build "$PLATFORM"
        restore_build_number
        restore_commit_hash_in_about
        restore_ohos_app_json
        trap - EXIT
        echo "✅ 所有构建任务已完成！"
        ;;

    help|--help|-h)
        show_help
        ;;

    *)
        echo "❌ 错误: 未知参数 '$ACTION'"
        echo ""
        show_help
        exit 1
        ;;
esac
