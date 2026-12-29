#!/usr/bin/env python3
"""从 app_icon.svg 生成各平台需要的图标 PNG。

依赖：cairosvg（SVG 光栅化）、Pillow、numpy。
用法（在 frontend/ 目录下）：bash dev.sh icon

设计源只有两个 SVG：
  app_icon.svg             整图标（圆角底板 + 白色房子 + 对勾）
  app_icon_background.svg  满幅底板（自适应图标背景层，也是反解前景的参考图）

从这里派生：
  resources/logo.png                整图标 1024（Android 传统图标 / 启动页 / Windows .ico 的源）
  resources/logo_pwa.png            PWA maskable 用：满幅底板 + 缩小到 62% 的白色图形
  resources/logo_nbg.png            透明底白色图形（需要"无底板"图标的场合）
  resources/icon/icon_foreground.png  Android 自适应图标前景层（透明底，图形占 62% 安全区）
  resources/icon/icon_background.png  Android 自适应图标背景层（满幅渐变）
  resources/icon/png/icon-<尺寸>.png  常用尺寸合集（48…1024）
  resources/splash_screen.png       启动页居中大图（1152，内容 58%）
  web/icons/*                       由 flutter_launcher_icons 从 logo_pwa.png 生成
  web/favicon.png                   32px 整图标（生成流程最后一步，避免用 maskable 版本）
  ohos/.../media/app_icon.png       鸿蒙应用图标（512，扁平台只有 ohos/ 目录时生成）
  ohos/.../media/icon.png           鸿蒙 Ability 图标（144）
"""

from __future__ import annotations

import io
import sys
from pathlib import Path

import cairosvg
import numpy as np
from PIL import Image

FRONTEND = Path(__file__).resolve().parents[2]
ICON_DIR = FRONTEND / "resources" / "icon"
RESOURCES = FRONTEND / "resources"

ICON_SVG = ICON_DIR / "app_icon.svg"
BACKGROUND_SVG = ICON_DIR / "app_icon_background.svg"

# 自适应图标 / maskable 图标的安全区：图形缩到画布的 62%，圆形裁切也切不到
SAFE_SCALE = 0.62
# 启动页里图标占画布的比例
SPLASH_SCALE = 0.58
# 额外导出的常用尺寸（像素边长）
EXTRA_SIZES = (48, 64, 72, 96, 128, 144, 152, 180, 192, 256, 384, 512, 1024)


def render(svg: Path, size: int) -> Image.Image:
    """把 SVG 光栅化成 RGBA 图片"""
    png = cairosvg.svg2png(url=str(svg), output_width=size, output_height=size)
    return Image.open(io.BytesIO(png)).convert("RGBA")


def glyph_layer(size: int = 1024) -> Image.Image:
    """反解出"白色图形 + 对勾镂空"的前景层。

    整图标 = 渐变底 + 白色图形，逐像素按白/底混合比例反解 alpha：
        p = a*255 + (1-a)*b   =>   a = (p-b)/(255-b)
    对勾本身就是用底色画的，所以反解出来正好是个透明的洞——不用在
    SVG 里写 mask（部分渲染器对 mask 支持不完整）。
    """
    # 用"去掉圆角"的版本反解：圆角边缘是渐变与透明的混合，会把 AA 噪声带进前景
    square_svg = ICON_SVG.read_text().replace('rx="230"', 'rx="0"')
    png = cairosvg.svg2png(bytestring=square_svg.encode(), output_width=size, output_height=size)
    icon = np.asarray(Image.open(io.BytesIO(png)).convert("RGBA")).astype(np.float32)
    base = np.asarray(render(BACKGROUND_SVG, size).convert("RGB")).astype(np.float32)

    alpha = ((icon[..., :3] - base) / np.maximum(255.0 - base, 1.0)).mean(axis=2)
    alpha = np.clip(alpha, 0.0, 1.0) * (icon[..., 3] / 255.0)

    out = np.zeros((size, size, 4), dtype=np.uint8)
    out[..., :3] = 255
    out[..., 3] = (alpha * 255).round().astype(np.uint8)
    return Image.fromarray(out, "RGBA")


def fit(glyph: Image.Image, canvas: int, scale: float) -> Image.Image:
    """把前景层按比例缩放到画布中央，得到透明底的前景图"""
    inner = max(1, round(canvas * scale))
    scaled = glyph.resize((inner, inner), Image.LANCZOS)
    layer = Image.new("RGBA", (canvas, canvas), (0, 0, 0, 0))
    offset = (canvas - inner) // 2
    layer.alpha_composite(scaled, (offset, offset))
    return layer


def compose(bg: Image.Image, layer: Image.Image) -> Image.Image:
    """底板 + 前景合成为一张不透明图片"""
    canvas = bg.convert("RGBA").copy()
    canvas.alpha_composite(layer)
    return canvas


def save(image: Image.Image, path: Path, opaque: bool = False) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    if opaque:
        image = image.convert("RGB")
    image.save(path, optimize=True)
    print(f"  {path.relative_to(FRONTEND)}  {image.width}×{image.height}")


def write_favicon() -> None:
    """浏览器标签页图标。

    单独一步：flutter_launcher_icons 会用 maskable（图形缩到 62%）当 favicon，
    16px 下只剩一个小点，所以铺完各平台后再用整图标覆盖成 32px。
    """
    save(render(ICON_SVG, 32), FRONTEND / "web" / "favicon.png", opaque=True)


def main() -> None:
    if "--favicon" in sys.argv:
        write_favicon()
        return

    print("🎨 生成图标 PNG…")
    glyph = glyph_layer(1024)

    # 1) 整图标：传统启动器图标、Windows .ico、启动页的源
    save(render(ICON_SVG, 1024), RESOURCES / "logo.png")

    # 2) 满幅底板 + 缩小的图形：PWA maskable、Android 自适应图标
    background = render(BACKGROUND_SVG, 1024)
    save(compose(background, fit(glyph, 1024, SAFE_SCALE)), RESOURCES / "logo_pwa.png", opaque=True)
    save(background, ICON_DIR / "icon_background.png", opaque=True)
    save(fit(glyph, 1024, SAFE_SCALE), ICON_DIR / "icon_foreground.png")

    # 3) 透明底白色图形（放在任何底色上的备用素材）
    save(glyph, RESOURCES / "logo_nbg.png")

    # 4) 启动页：白底上居中的整图标
    splash_canvas = 1152
    splash = Image.new("RGBA", (splash_canvas, splash_canvas), (0, 0, 0, 0))
    icon_side = round(splash_canvas * SPLASH_SCALE)
    splash.alpha_composite(
        render(ICON_SVG, icon_side),
        ((splash_canvas - icon_side) // 2, (splash_canvas - icon_side) // 2),
    )
    save(splash, RESOURCES / "splash_screen.png")

    # 5) 常用尺寸合集：给商店/第三方平台/文档直接取用
    print("\n📐 导出常用尺寸…")
    for size in EXTRA_SIZES:
        save(render(ICON_SVG, size), ICON_DIR / "png" / f"icon-{size}.png")

    # 6) 鸿蒙：只有 ohos/ 存在时才生成，Android/iOS/Web 构建不受影响
    ohos = FRONTEND / "ohos"
    if ohos.is_dir():
        print("\n📱 同步鸿蒙图标…")
        save(
            render(ICON_SVG, 512),
            ohos / "AppScope" / "resources" / "base" / "media" / "app_icon.png",
        )
        save(
            render(ICON_SVG, 144),
            ohos / "entry" / "src" / "main" / "resources" / "base" / "media" / "icon.png",
        )

    print("\n✅ 图标 PNG 生成完成；接着执行 flutter_launcher_icons 铺到各平台")


if __name__ == "__main__":
    main()
