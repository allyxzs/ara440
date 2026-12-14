#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) a partir da saída real
de `bin/ara440 demo`, desenhados na identidade da interface: mesa de
detetive com tampo de madeira, folha de dossiê envelhecida com margem
vermelha e anel de café, lupa sobre o termo investigado, fichas
datilografadas dos resultados, quadro de cortiça com pistas alfinetadas
ligadas por barbante vermelho e o carimbo CASO Nº 440. Requer Pillow."""
import math
import re
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460
DESK = (51, 34, 15)
PAPER = (239, 227, 194)
PAPER2 = (251, 244, 220)
INK = (46, 33, 20)
FADED = (107, 82, 51)
RULE = (205, 187, 141)
RED = (165, 42, 30)
BRASS = (138, 106, 53)
CORK = (150, 104, 47)
FRAME = (93, 61, 30)

SERIF_B = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"]
SERIF_I = ["/usr/share/fonts/truetype/dejavu/DejaVuSerif-Italic.ttf",
           "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"]
MONO_B = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"]
MONO = ["/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"]


def font(cands, size):
    for p in cands:
        if Path(p).exists():
            return ImageFont.truetype(p, size)
    return ImageFont.load_default()


def demo_facts():
    out = subprocess.run([str(ROOT / "bin" / "ara440"), "demo"],
                         capture_output=True, text=True, check=True, cwd=ROOT).stdout
    stats = re.search(r"arquivos indexados: (\d+) · termos únicos: (\d+) · "
                      r"postagens: (\d+) · ocorrências: (\d+)", out)
    cases = []
    for m in re.finditer(r'CASO: "([^"]+)"\n(.*?)(?=\nCASO:|\nBusca 100%)', out, re.S):
        hits = re.findall(r"\d+\. (\S+)  relevância ([\d.]+)", m.group(2))
        rel = re.search(r"termos relacionados: (.+)", m.group(2))
        cases.append({"query": m.group(1), "hits": hits,
                      "related": [p.strip() for p in rel.group(1).split(",")] if rel else []})
    return {"stats": stats.groups() if stats else ("?",) * 4, "cases": cases}


def stamp(img, cx, cy, text="CASO Nº 440"):
    layer = Image.new("RGBA", (230, 76), (0, 0, 0, 0))
    d = ImageDraw.Draw(layer)
    d.rectangle([5, 12, 225, 64], outline=RED + (235,), width=4)
    d.text((115, 38), text, font=font(MONO_B, 24), fill=RED + (235,), anchor="mm")
    img.alpha_composite(layer.rotate(11, expand=True, resample=Image.BICUBIC),
                        (cx - 115, cy - 38))


def draw(facts, reveal, lupa_x, show_stamp):
    img = Image.new("RGBA", (W, H), DESK + (255,))
    d = ImageDraw.Draw(img)
    for x in range(0, W, 118):  # tábuas da mesa
        d.line([(x, 0), (x, H)], fill=(0, 0, 0, 90), width=2)
    # folha do dossiê
    d.rectangle([34, 26, 548, 434], fill=PAPER, outline=(201, 179, 132), width=2)
    for y in range(128, 430, 32):
        d.line([(52, y), (530, y)], fill=RULE, width=1)
    d.line([(76, 26), (76, 434)], fill=(179, 84, 63), width=2)
    d.ellipse([468, 34, 536, 102], outline=(120, 72, 20, 110), width=5)  # anel de café
    d.text((94, 42), "ARA 440 · Lupa", font=font(SERIF_B, 31), fill=INK)
    d.text((94, 80), "Nenhuma pista escapa da lupa.", font=font(SERIF_I, 16), fill=FADED)

    case = facts["cases"][0]
    # termo sob a lupa
    d.rectangle([92, 104, 372, 134], fill=(255, 244, 190))
    d.text((100, 108), case["query"], font=font(MONO_B, 18), fill=INK)
    lx, ly, r = lupa_x, 116, 38
    lens = Image.new("RGBA", (W, H), (0, 0, 0, 0))
    ld = ImageDraw.Draw(lens)
    ld.ellipse([lx - r, ly - r, lx + r, ly + r], fill=(255, 252, 230, 70))
    ld.ellipse([lx - 18, ly - 24, lx + 2, ly - 8], fill=(255, 255, 255, 110))
    img.alpha_composite(lens)
    d = ImageDraw.Draw(img)
    d.ellipse([lx - r, ly - r, lx + r, ly + r], outline=BRASS, width=9)
    d.line([(lx + 27, ly + 27), (lx + 58, ly + 68)], fill=FRAME, width=15)

    # fichas dos resultados, reveladas uma a uma
    y = 156
    for i, (path, score) in enumerate(case["hits"][:reveal]):
        tilt = -4 if i % 2 == 0 else 5
        d.rectangle([96 + tilt, y, 516 + tilt, y + 58], fill=PAPER2,
                    outline=(203, 179, 126), width=1)
        d.ellipse([300 + tilt, y - 8, 316 + tilt, y + 8], fill=RED, outline=(110, 21, 12), width=2)
        d.text((112 + tilt, y + 8), f"{i + 1}. {path}", font=font(MONO_B, 17), fill=INK)
        d.text((500 + tilt, y + 8), score, font=font(MONO_B, 16), fill=RED, anchor="ra")
        bw = int(float(score) / float(case["hits"][0][1]) * 330)
        d.rectangle([112 + tilt, y + 38, 112 + tilt + bw, y + 49], fill=BRASS)
        y += 72
    if reveal >= len(case["hits"]):
        s = facts["stats"]
        d.text((94, 390), f"{s[0]} arquivos · {s[1]} termos · {s[2]} postagens",
               font=font(MONO, 13), fill=FADED)
        d.text((94, 410), f"{s[3]} ocorrências indexadas",
               font=font(MONO, 13), fill=FADED)

    # quadro de cortiça com pistas e barbante
    d.rectangle([576, 26, 792, 434], fill=CORK, outline=FRAME, width=10)
    for gx in range(592, 786, 13):
        for gy in range(42, 428, 13):
            d.point((gx + (gy % 7), gy), fill=(90, 55, 20))
    d.text((684, 52), "Quadro de pistas", font=font(SERIF_B, 19), fill=PAPER2, anchor="ma")
    pts = [(606, 96), (660, 128), (714, 94), (762, 126)]
    d.line(pts, fill=RED, width=3)
    for px, py in pts:
        d.ellipse([px - 6, py - 6, px + 6, py + 6], fill=RED, outline=(110, 21, 12), width=2)
    py = 152
    for i, rel in enumerate(case["related"][:6]):
        if i >= reveal + 2:
            break
        tilt = -5 if i % 2 == 0 else 6
        d.rectangle([600 + tilt, py, 768 + tilt, py + 30], fill=PAPER2, outline=(203, 179, 126))
        d.ellipse([678 + tilt, py - 6, 690 + tilt, py + 6], fill=(200, 146, 42))
        d.text((684 + tilt, py + 7), rel, font=font(MONO, 14), fill=INK, anchor="ma")
        py += 42
    d.text((684, 416), "100% local · sem rede", font=font(SERIF_I, 14),
           fill=PAPER2, anchor="ma")
    if show_stamp:
        stamp(img, 452, 398)
    return img.convert("RGB")


def main():
    facts = demo_facts()
    frames = [
        draw(facts, 0, 150, False),
        draw(facts, 1, 230, False),
        draw(facts, 2, 310, False),
        draw(facts, 3, 336, False),
        draw(facts, 3, 336, True),
        draw(facts, 3, 336, True),
    ]
    frames[0].save(ROOT / "assets" / "demo.gif", save_all=True,
                   append_images=frames[1:], duration=[650, 650, 650, 650, 900, 1400],
                   loop=0)
    frames[-1].save(ROOT / "assets" / "print.png")
    print("demo.gif e print.png gerados (820x460) a partir da demo real:",
          facts["stats"], [c["hits"][0] for c in facts["cases"]])


if __name__ == "__main__":
    main()
