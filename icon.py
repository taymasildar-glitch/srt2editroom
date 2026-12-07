#!/usr/bin/env python3
"""Draws build/appicon.png (1024x1024 RGBA) for SRT2Editroom."""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont, ImageFilter

S = 4  # supersample
N = 1024 * S


def px(v):
    return int(round(v * S))


def gradient(size, top, bottom):
    img = Image.new("RGBA", (1, size))
    for y in range(size):
        t = y / (size - 1)
        img.putpixel((0, y), tuple(int(top[i] + (bottom[i] - top[i]) * t) for i in range(3)) + (255,))
    return img.resize((size, size))


img = Image.new("RGBA", (N, N), (0, 0, 0, 0))

# Body: rounded square with a vertical gradient and a faint edge.
body = Image.new("RGBA", (N, N), (0, 0, 0, 0))
mask = Image.new("L", (N, N), 0)
ImageDraw.Draw(mask).rounded_rectangle(
    [px(48), px(48), px(976), px(976)], radius=px(206), fill=255
)
body.paste(gradient(N, (43, 47, 58), (18, 20, 25)), (0, 0), mask)
edge = ImageDraw.Draw(body)
edge.rounded_rectangle(
    [px(48), px(48), px(976), px(976)], radius=px(206),
    outline=(255, 255, 255, 26), width=px(3),
)
img.alpha_composite(body)

draw = ImageDraw.Draw(img)

# Soft glow under the caption bars.
glow = Image.new("RGBA", (N, N), (0, 0, 0, 0))
ImageDraw.Draw(glow).rounded_rectangle(
    [px(150), px(520), px(874), px(850)], radius=px(120), fill=(255, 212, 0, 60)
)
img.alpha_composite(glow.filter(ImageFilter.GaussianBlur(px(70))))
draw = ImageDraw.Draw(img)

# "SRT" in the app's caption font.
font_path = None
for candidate in (
    Path.home() / "Library/Fonts/Stengazeta-Regular_5.ttf",
    "/Library/Fonts/Stengazeta-Regular_5.ttf",
):
    try:
        font = ImageFont.truetype(candidate, px(330))
        font_path = candidate
        break
    except OSError:
        continue
if font_path is None:
    font = ImageFont.truetype("/System/Library/Fonts/Supplemental/Arial Bold.ttf", px(300))

draw.text((px(512), px(392)), "SRT", font=font, fill=(255, 212, 0, 255), anchor="mm")

# Three caption bars, like cues in a subtitle track.
bars = [(600, 612), (470, 700), (330, 788)]
for width, y in bars:
    x = (1024 - width) / 2
    draw.rounded_rectangle(
        [px(x), px(y), px(x + width), px(y + 56)],
        radius=px(28), fill=(255, 212, 0, 255),
    )

# Connection dot, top-left like the app's status light.
draw.ellipse([px(196), px(196), px(264), px(264)], fill=(61, 220, 132, 255))

img = img.resize((1024, 1024), Image.LANCZOS)
img.save("build/appicon.png")
print("wrote build/appicon.png", img.size, img.mode)
