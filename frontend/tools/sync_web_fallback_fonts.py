#!/usr/bin/env python3
"""同步 Flutter Web 引擎的字体回退分片到本地 web/font-fallback/。

背景
    Flutter Web（CanvasKit / skwasm）在遇到应用未内置的字符时，会按需从
    https://fonts.gstatic.com/s/ 下载 Noto 分片（中文、emoji 等），并且启动时
    还会下载引擎默认的拉丁字体 Roboto。gstatic 在国内无法访问，浏览器会一直
    等待这些请求 → 界面卡住。
    引擎支持通过 initializeEngine 的配置改写这个下载前缀
    （见 web/flutter_bootstrap.js 里的 `fontFallbackBaseUrl`），本脚本负责把
    需要的分片镜像到仓库里。

字体清单的两个来源
    1. 引擎内置清单 font_fallback_data.dart 里的 NotoFont 条目（vXX 版本段
       与引擎请求的 URL 严格一致）；
    2. 引擎代码里硬编码的字体 URL，目前只有 canvaskit/fonts.dart 的
       `_robotoUrl`（Roboto，启动时无条件下载，不在上面的清单里）。
    升级 Flutter 后两者都可能变化，重新执行本脚本即可。

用法（Flutter 升级后重新执行一次即可）
    bash dev.sh web-fonts                # 只镜像默认字体族（简体中文 + 拉丁 + emoji + Roboto）
    python3 tools/sync_web_fallback_fonts.py --all    # 额外镜像引擎清单里的全部字体族（约 700+ 分片）
"""

import os
import re
import subprocess
import sys

# 默认需要镜像的字体族：简体中文 + 拉丁 + emoji（日/韩等语言本项目用不到，
# 需要时用 --all，或在这里追加 notosansjp/ 等）
FAMILIES = ("notosanssc/", "notosans/", "notocoloremoji/")
BASE_URL = "https://fonts.gstatic.com/s/"

# 引擎代码里硬编码的字体 URL，例如：
#   String _robotoUrl =
#       '${configuration.fontFallbackBaseUrl}roboto/v32/KFOmCnqEu92Fr1Me4GZLCzYlKw.woff2';
HARDCODED_URL_PATTERN = re.compile(r"_robotoUrl\s*=\s*'[^']*?([\w.-]+/v\d+/[\w.-]+\.woff2)'", re.S)


def engine_web_sdk(flutter_root: str) -> str:
    return os.path.join(flutter_root, "bin/cache/flutter_web_sdk/lib/_engine")


def noto_font_entries(flutter_root: str) -> list[tuple[str, str]]:
    """引擎内置清单里的 (字体名, 相对路径) 列表。"""
    data_file = os.path.join(engine_web_sdk(flutter_root), "engine/font_fallback_data.dart")
    if not os.path.isfile(data_file):
        print(f"错误：未找到引擎字体清单 {data_file}", file=sys.stderr)
        sys.exit(1)
    source = open(data_file, encoding="utf-8").read()
    return re.findall(r"NotoFont\(\s*'([^']+)',\s*'([^']+)'", source)


def hardcoded_font_entries(flutter_root: str) -> list[tuple[str, str]]:
    """引擎代码里硬编码的字体 URL（如 Roboto）对应的 (字体名, 相对路径) 列表。"""
    found: dict[str, str] = {}
    for root, _, files in os.walk(engine_web_sdk(flutter_root)):
        for name in files:
            if not name.endswith(".dart") or name == "font_fallback_data.dart":
                continue
            text = open(os.path.join(root, name), encoding="utf-8").read()
            for path in HARDCODED_URL_PATTERN.findall(text):
                found[path] = path.split("/")[0].capitalize()
    return [(family, path) for path, family in sorted(found.items())]


def main() -> int:
    flutter_root = os.environ.get("FLUTTER_ROOT")
    if not flutter_root:
        print("错误：FLUTTER_ROOT 未设置（请通过 `bash dev.sh web-fonts` 运行）", file=sys.stderr)
        return 1

    mirror_all = "--all" in sys.argv[1:]

    entries = noto_font_entries(flutter_root)
    if not entries:
        print("错误：清单中未匹配到字体条目，可能 Flutter 引擎结构有变", file=sys.stderr)
        return 1

    # 硬编码 URL（Roboto）在任何情况下都要镜像：它在启动时必然被请求
    selected = hardcoded_font_entries(flutter_root)
    if not selected:
        print("警告：未在引擎代码里找到硬编码字体 URL（如 Roboto），引擎结构可能已变", file=sys.stderr)
    for name, path in entries:
        if mirror_all or path.startswith(FAMILIES):
            selected.append((name, path))

    # 去重（同一路径可能被多个字体族引用）
    selected = sorted(set(selected), key=lambda item: item[1])

    web_dir = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "web")
    out_dir = os.path.join(web_dir, "font-fallback")
    scope = "全部字体族" if mirror_all else " + ".join(FAMILIES) + " + Roboto"
    print(f"引擎清单共 {len(entries)} 项，需要镜像 {len(selected)} 项（{scope}）→ {out_dir}")

    ok, fail, total = 0, 0, 0
    for index, (name, path) in enumerate(selected, 1):
        dst = os.path.join(out_dir, path)
        os.makedirs(os.path.dirname(dst), exist_ok=True)
        if os.path.exists(dst) and os.path.getsize(dst) > 0:
            ok += 1
            total += os.path.getsize(dst)
            continue
        result = subprocess.run(
            ["curl", "-sS", "-f", "--retry", "2", "--max-time", "30", "-o", dst, BASE_URL + path],
            capture_output=True,
        )
        if result.returncode == 0 and os.path.getsize(dst) > 0:
            ok += 1
            total += os.path.getsize(dst)
        else:
            fail += 1
            print(f"  下载失败 [{index}/{len(selected)}] {name} {path}: {result.stderr.decode()[:100]}", file=sys.stderr)

    print(f"完成：成功 {ok}，失败 {fail}，合计 {total / 1048576:.2f} MB")
    return 0 if fail == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
