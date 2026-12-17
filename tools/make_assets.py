#!/usr/bin/env python3
"""Generate print.png and demo.gif (lavender clouds, dark premium UI)."""
from PIL import Image, ImageDraw, ImageFont
import os

ROOT = os.path.join(os.path.dirname(__file__), "..", "assets")
os.makedirs(ROOT, exist_ok=True)
W, H = 1200, 750
BG = (21, 15, 38)
LAV = (196, 181, 253)
WHITE = (237, 233, 254)
CARD = (42, 31, 77)
ACCENT = (124, 58, 237)
PINK = (240, 171, 252)


def font(size, bold=False):
    names = [
        "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold
        else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
    ]
    for n in names:
        if os.path.exists(n):
            return ImageFont.truetype(n, size)
    return ImageFont.load_default()


def cloud(d, cx, cy, s, color):
    box = lambda x0, y0, x1, y1: [int(x0), int(y0), int(x1), int(y1)]
    d.ellipse(box(cx - 90 * s, cy - 30 * s, cx + 10 * s, cy + 40 * s), fill=color)
    d.ellipse(box(cx - 40 * s, cy - 62 * s, cx + 70 * s, cy + 42 * s), fill=color)
    d.ellipse(box(cx + 30 * s, cy - 28 * s, cx + 110 * s, cy + 40 * s), fill=color)
    d.rounded_rectangle(box(cx - 88 * s, cy, cx + 108 * s, cy + 42 * s),
                        radius=max(1, int(20 * s)), fill=color)


def frame(score=56, drift=0, bar=0.72):
    img = Image.new("RGB", (W, H), BG)
    d = ImageDraw.Draw(img, "RGBA")
    # ambient glows + drifting cloud layers
    d.ellipse([760, -260, 1380, 300], fill=(76, 29, 149, 120))
    d.ellipse([-260, 380, 320, 860], fill=(49, 46, 129, 110))
    cloud(d, 170 + drift, 110, 0.9, (58, 42, 102, 200))
    cloud(d, 1010 - drift, 640, 1.2, (52, 38, 94, 190))
    cloud(d, 930 + drift // 2, 90, 0.6, (66, 48, 115, 180))
    # header
    cloud(d, 92, 66, 0.42, LAV)
    d.text((190, 38), "ARA 1168 — Caregiver Support", font=font(38, True), fill=WHITE)
    d.text((192, 88), "Map the load · share the sky · protect your pauses",
           font=font(21), fill=LAV)
    for i, lang in enumerate(["EN", "PT", "ES"]):
        x = 930 + i * 78
        d.rounded_rectangle([x, 42, x + 64, 84], radius=21,
                            fill=LAV if i == 0 else CARD)
        d.text((x + 16, 52), lang, font=font(20, True),
               fill=(46, 16, 101) if i == 0 else WHITE)
    # hero cloud card
    d.rounded_rectangle([70, 160, 1130, 420], radius=110, fill=(58, 42, 102, 215),
                        outline=(221, 214, 254, 160), width=2)
    cloud(d, 300, 168, 1.0, (74, 54, 128, 160))
    d.text((130, 205), "Caregiver load score", font=font(24), fill=LAV)
    d.text((126, 238), str(score), font=font(130, True), fill=(255, 255, 255))
    d.text((330, 322), "/100", font=font(34), fill=LAV)
    d.rounded_rectangle([132, 374, 300, 406], radius=16, fill=ACCENT)
    d.text((172, 380), "Heavy", font=font(21, True), fill=(255, 255, 255))
    d.text((560, 230), "Like layers of cloud, care gets", font=font(27), fill=WHITE)
    d.text((560, 268), "lighter when it is spread out:", font=font(27), fill=WHITE)
    d.text((560, 318), "delegate · daily pause · network", font=font(24, True), fill=PINK)
    # coverage bar
    d.rounded_rectangle([560, 362, 1040, 390], radius=14, fill=(30, 20, 58))
    d.rounded_rectangle([560, 362, 560 + int(480 * bar), 390], radius=14, fill=LAV)
    d.text((560, 396 - 4), "72.2% of delegable hours covered", font=font(18), fill=LAV)
    # stat cards
    stats = [("33/100", "Projected"), ("18h", "Delegable"),
             ("13h", "Relief"), ("13h", "Network"), ("4", "Missing breaks")]
    for i, (v, label) in enumerate(stats):
        x = 70 + i * 216
        y = 470 + (14 if i % 2 else 0)
        d.rounded_rectangle([x, y, x + 196, y + 130], radius=34, fill=CARD,
                            outline=(196, 181, 253, 110), width=1)
        d.text((x + 22, y + 18), v, font=font(40, True), fill=(255, 255, 255))
        d.text((x + 22, y + 78), label, font=font(19), fill=LAV)
    d.text((70, 672), "Planning aid only — does not replace health or psychosocial professionals.",
           font=font(20), fill=(253, 164, 175))
    d.text((70, 704), "127.0.0.1:11680 · local & private · EN / PT / ES",
           font=font(18), fill=(167, 139, 250))
    return img


def main():
    frame().save(os.path.join(ROOT, "print.png"))
    frames = []
    for i in range(18):
        # score eases 56 -> 33 as relief "arrives", clouds drift, bar fills
        t = i / 17
        score = round(56 - 23 * t)
        frames.append(frame(score=score, drift=int(46 * t), bar=0.15 + 0.57 * t))
    frames += [frames[-1]] * 4
    frames[0].save(os.path.join(ROOT, "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=110, loop=0)
    print("wrote print.png and demo.gif")


if __name__ == "__main__":
    main()
