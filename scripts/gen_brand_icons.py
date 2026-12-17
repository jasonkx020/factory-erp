#!/usr/bin/env python3
"""从仓库根目录 logo.png 生成 Web / Android / iOS 各尺寸图标。"""
from __future__ import annotations

from pathlib import Path

from PIL import Image

ROOT = Path(__file__).resolve().parents[1]
SRC = ROOT / "logo.png"


def fit_square(img: Image.Image, size: int, pad_ratio: float = 0.06) -> Image.Image:
    """等比缩放到正方形画布，留少量内边距，白底（适配圆角裁切）。"""
    canvas = Image.new("RGBA", (size, size), (255, 255, 255, 255))
    if img.mode != "RGBA":
        img = img.convert("RGBA")
    inner = max(1, int(size * (1.0 - pad_ratio * 2)))
    # 等比放入 inner
    w, h = img.size
    scale = min(inner / w, inner / h)
    nw, nh = max(1, int(w * scale)), max(1, int(h * scale))
    resized = img.resize((nw, nh), Image.Resampling.LANCZOS)
    x = (size - nw) // 2
    y = (size - nh) // 2
    canvas.paste(resized, (x, y), resized)
    return canvas


def save_png(img: Image.Image, path: Path, size: int, pad_ratio: float = 0.06) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    out = fit_square(img, size, pad_ratio=pad_ratio)
    # 多数平台图标用 RGB；保留透明无妨，统一写 RGB 白底更稳
    out.convert("RGB").save(path, format="PNG", optimize=True)
    print(f"  {path.relative_to(ROOT)} ({size}x{size})")


def save_ico(img: Image.Image, path: Path, sizes: list[int]) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    # Pillow 从大图按 sizes 列表生成多尺寸 ICO
    base = fit_square(img, max(sizes), pad_ratio=0.04).convert("RGBA")
    base.save(path, format="ICO", sizes=[(s, s) for s in sizes])
    print(f"  {path.relative_to(ROOT)} ico{sizes} ({path.stat().st_size} bytes)")


def main() -> None:
    if not SRC.exists():
        raise SystemExit(f"missing {SRC}")
    src = Image.open(SRC)
    print(f"source: {SRC} {src.size}")

    # —— Web Admin / Portal ——
    for app in ("admin", "portal"):
        pub = ROOT / "web" / "apps" / app / "public"
        save_png(src, pub / "logo.png", 512, pad_ratio=0.0)
        save_png(src, pub / "favicon-16.png", 16, pad_ratio=0.04)
        save_png(src, pub / "favicon-32.png", 32, pad_ratio=0.04)
        save_png(src, pub / "apple-touch-icon.png", 180, pad_ratio=0.06)
        save_ico(src, pub / "favicon.ico", [16, 32, 48])

    # —— Flutter 内嵌品牌图 ——
    save_png(src, ROOT / "mobile" / "assets" / "brand" / "logo.png", 512, pad_ratio=0.0)

    # —— Android mipmap ——
    android_res = ROOT / "mobile" / "android" / "app" / "src" / "main" / "res"
    android_sizes = {
        "mipmap-mdpi": 48,
        "mipmap-hdpi": 72,
        "mipmap-xhdpi": 96,
        "mipmap-xxhdpi": 144,
        "mipmap-xxxhdpi": 192,
    }
    for folder, size in android_sizes.items():
        save_png(src, android_res / folder / "ic_launcher.png", size, pad_ratio=0.08)

    # —— iOS AppIcon ——
    ios_dir = ROOT / "mobile" / "ios" / "Runner" / "Assets.xcassets" / "AppIcon.appiconset"
    ios_files = {
        "Icon-App-20x20@1x.png": 20,
        "Icon-App-20x20@2x.png": 40,
        "Icon-App-20x20@3x.png": 60,
        "Icon-App-29x29@1x.png": 29,
        "Icon-App-29x29@2x.png": 58,
        "Icon-App-29x29@3x.png": 87,
        "Icon-App-40x40@1x.png": 40,
        "Icon-App-40x40@2x.png": 80,
        "Icon-App-40x40@3x.png": 120,
        "Icon-App-60x60@2x.png": 120,
        "Icon-App-60x60@3x.png": 180,
        "Icon-App-76x76@1x.png": 76,
        "Icon-App-76x76@2x.png": 152,
        "Icon-App-83.5x83.5@2x.png": 167,
        "Icon-App-1024x1024@1x.png": 1024,
    }
    for name, size in ios_files.items():
        # 营销图 1024 少留白；小图标略多内边距
        pad = 0.04 if size >= 512 else 0.08
        save_png(src, ios_dir / name, size, pad_ratio=pad)

    print("done.")


if __name__ == "__main__":
    main()
