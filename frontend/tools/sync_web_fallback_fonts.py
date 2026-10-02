#!/usr/bin/env python3
"""同步 Flutter Web 引擎的字体回退分片到本地 web/font-fallback/。

背景
    Flutter Web（CanvasKit）在遇到应用未内置的字符时，会按需从
    https://fonts.gstatic.com/s/ 下载 Noto 分片（中文、emoji 等）。
    gstatic 在国内无法访问，浏览器会一直等待这些请求 → 界面卡死。
    引擎支持通过 window.flutterConfiguration.fontFallbackBaseUrl 改写下载前缀
    （见 web/index.html），本脚本负责把需要的分片镜像到仓库里。

用法（Flutter 升级后重新执行一次即可）
    bash dev.sh web-fonts

说明
    字体清单来自当前 Flutter SDK 引擎内置的 font_fallback_data.dart，
    路径（含 vXX 版本段）与引擎请求的 URL 严格一致，因此升级 Flutter 后
    若引擎里的版本号变化，需要重新执行本脚本。
"""

import os
import re
import subprocess
import sys

# 需要镜像的字体族：简体中文 + 拉丁 + emoji（日/韩等语言本项目用不到）
FAMILIES = ("notosanssc/", "notosans/", "notocoloremoji/")
BASE_URL = "https://fonts.gstatic.com/s/"


def main() -> int:
    flutter_root = os.environ.get("FLUTTER_ROOT")
    if not flutter_root:
        print("错误：FLUTTER_ROOT 未设置（请通过 `bash dev.sh web-fonts` 运行）", file=sys.stderr)
        return 1

    data_file = os.path.join(
        flutter_root,
        "bin/cache/flutter_web_sdk/lib/_engine/engine/font_fallback_data.dart",
    )
    if not os.path.isfile(data_file):
        print(f"错误：未找到引擎字体清单 {data_file}", file=sys.stderr)
        return 1

    web_dir = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "web")
    out_dir = os.path.join(web_dir, "font-fallback")

    source = open(data_file, encoding="utf-8").read()
    entries = re.findall(r"NotoFont\(\s*'([^']+)',\s*'([^']+)'", source)
    selected = [(name, path) for name, path in entries if path.startswith(FAMILIES)]
    if not selected:
        print("错误：清单中未匹配到目标字体族，可能 Flutter 引擎结构有变", file=sys.stderr)
        return 1

    print(f"引擎回退字体共 {len(entries)} 项，需要镜像 {len(selected)} 项 → {out_dir}")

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
            print(f"  下载失败 [{index}/{len(selected)}] {path}: {result.stderr.decode()[:100]}", file=sys.stderr)

    print(f"完成：成功 {ok}，失败 {fail}，合计 {total / 1048576:.2f} MB")
    return 0 if fail == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
