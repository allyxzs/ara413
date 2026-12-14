#!/usr/bin/env python3
"""Gera assets/demo.gif e assets/print.png (820x460) do ARA 413 Eco.

Desenha com PIL a mesma central da interface web — painel de baquelite,
placa de latão, luzes piloto que piscam por severidade, cabos e a fita
de teletipo — usando os valores reais da demo embutida (43 linhas,
10 assinaturas, pico às 09h com 19). Rode a partir da raiz do projeto:

    python3 tools/make_gifs.py
"""
from pathlib import Path

from PIL import Image, ImageDraw, ImageFont

ROOT = Path(__file__).resolve().parent.parent
W, H = 820, 460

MONO = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
MONO_B = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono-Bold.ttf"


def font(size, bold=False):
    return ImageFont.truetype(MONO_B if bold else MONO, size)


# Valores reais da demo (confira com: bin/ara413 demo).
LUZES = [
    ("FATAL", 2, (229, 72, 77)),
    ("ERROR", 18, (247, 107, 21)),
    ("WARN", 10, (255, 178, 36)),
    ("INFO", 7, (70, 167, 88)),
    ("DEBUG", 4, (62, 155, 220)),
    ("DESCONH.", 2, (167, 155, 138)),
]
ECOS = [
    ("9× [ERROR] conexão recusada para <ip>:<n> após <n> ms", 9, (247, 107, 21)),
    ("7× [WARN] fila de e-mails lenta: <n> itens aguardando", 7, (255, 178, 36)),
    ("6× [INFO] pedido <n> confirmado em <n> ms", 6, (70, 167, 88)),
    ("5× [ERROR] timeout ao gravar pedido <n> no banco", 5, (247, 107, 21)),
]


def frame(idx, total):
    img = Image.new("RGB", (W, H), (58, 44, 30))  # parede de madeira
    d = ImageDraw.Draw(img, "RGBA")
    for x in range(0, W, 120):
        d.line([(x, 0), (x, H)], fill=(48, 36, 24), width=3)
    # Painel de baquelite.
    d.rounded_rectangle([22, 18, 798, 442], 20, fill=(23, 19, 16), outline=(74, 58, 42), width=3)
    d.rounded_rectangle([34, 30, 786, 430], 14, outline=(51, 41, 30), width=1)
    for cx, cy in [(50, 46), (770, 46), (50, 414), (770, 414)]:
        d.ellipse([cx - 7, cy - 7, cx + 7, cy + 7], fill=(107, 90, 68), outline=(46, 36, 24))
        d.line([(cx - 5, cy + 3), (cx + 5, cy - 3)], fill=(46, 36, 24), width=2)
    # Placa de latão.
    d.rounded_rectangle([66, 44, 396, 108], 7, fill=(138, 109, 59), outline=(92, 70, 48), width=2)
    d.text((84, 54), "ECO · 413", font=font(30, True), fill=(36, 26, 14))
    d.text((84, 88), "O erro que volta, contado pelo eco", font=font(12), fill=(58, 44, 22))
    d.text((754, 56), "43 linhas · 10 assinaturas", font=font(14), fill=(203, 189, 151), anchor="ra")
    d.text((754, 80), "pico 2026-12-14 09 = 19", font=font(14, True), fill=(255, 178, 36), anchor="ra")

    # Luzes piloto: FATAL/ERROR piscam, WARN respira, as outras ficam acesas.
    x = 96
    for nome, conta, cor in LUZES:
        if nome in ("FATAL", "ERROR"):
            acesa = (idx // 3) % 2 == 0
        elif nome == "WARN":
            acesa = (idx // 6) % 2 == 0
        else:
            acesa = True
        if acesa:
            d.ellipse([x - 26, 126, x + 26, 178], fill=cor + (70,))
        d.ellipse([x - 19, 133, x + 19, 171], fill=(36, 28, 20), outline=(92, 70, 48), width=3)
        brilho = cor if acesa else tuple(c // 4 for c in cor)
        d.ellipse([x - 12, 140, x + 12, 164], fill=brilho)
        d.ellipse([x - 7, 143, x - 1, 149], fill=(255, 255, 255, 150))
        d.rectangle([x - 44, 180, x + 44, 208], fill=(232, 220, 192))
        d.text((x, 183), nome, font=font(10), fill=(58, 47, 34), anchor="ma")
        d.text((x, 195), str(conta), font=font(12, True), fill=(58, 47, 34), anchor="ma")
        x += 112

    # Conectores e cabos pendurados.
    cabos = [(120, (229, 72, 77)), (250, (247, 107, 21)), (380, (255, 178, 36)),
             (510, (70, 167, 88)), (640, (62, 155, 220)), (730, (167, 155, 138))]
    for cx, cor in cabos:
        balanco = 4 if (idx // 4) % 2 == 0 else -4
        pts = [(cx + 72 * t + balanco * (1 - abs(t - 0.5) * 2),
                222 + 30 * (1 - (2 * t - 1) ** 2))
               for t in [i / 24 for i in range(25)]]
        d.line(pts, fill=cor, width=4)
        d.ellipse([cx - 11, 211, cx + 11, 233], fill=(14, 11, 8), outline=(138, 109, 59), width=3)
        d.ellipse([cx - 3, 219, cx + 3, 225], fill=(203, 189, 151))

    # Fita de papel do teletipo: as linhas são impressas uma a uma.
    d.rectangle([66, 262, 754, 410], fill=(242, 232, 207))
    for px in range(82, 748, 18):
        d.ellipse([px - 3, 269, px + 3, 275], fill=(203, 189, 151))
        d.ellipse([px - 3, 399, px + 3, 405], fill=(203, 189, 151))
    d.text((86, 282), "*** FITA DO TELETIPO — ECOS MAIS OUVIDOS ***",
           font=font(12), fill=(107, 90, 68))
    visiveis = min(len(ECOS), 1 + idx * len(ECOS) // max(1, total - 6))
    y = 300
    for texto, conta, cor in ECOS[:visiveis]:
        d.text((86, y), texto, font=font(13), fill=(51, 48, 42))
        d.rectangle([86, y + 17, 86 + conta * 24, y + 23], fill=cor)
        y += 24
    if visiveis < len(ECOS):
        d.rectangle([86, y + 2, 96, y + 15], fill=(51, 48, 42))  # cursor do teletipo
    d.text((410, 420), "central local · 127.0.0.1:4130 · nenhum log sai desta máquina",
           font=font(11), fill=(138, 122, 95), anchor="ma")
    return img


def main():
    total = 30
    frames = [frame(i, total) for i in range(total)]
    assets = ROOT / "assets"
    assets.mkdir(exist_ok=True)
    frames[0].save(
        assets / "demo.gif", save_all=True, append_images=frames[1:],
        duration=120, loop=0, optimize=True,
    )
    frame(24, total).save(assets / "print.png")  # tudo impresso, luzes acesas
    print("demo.gif e print.png gerados em", assets)


if __name__ == "__main__":
    main()
