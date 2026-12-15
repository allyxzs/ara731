#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): a peneira de garimpo
do ARA 731 com os dados reais da demo (exemplo/clientes.csv)."""
import math
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460

# Valores reais da demo (./bin/ara731 demo)
COLUNAS = [("id", 100.0), ("nome", 100.0), ("email", 95.2), ("idade", 93.2),
           ("valor_compra", 95.2), ("data_cadastro", 97.2), ("estado", 100.0)]
NOTA_GERAL = 95.3
ANOMALIAS = 11


def fonte(tamanho, negrito=False):
    nomes = ["DejaVuSerif-Bold.ttf" if negrito else "DejaVuSerif.ttf",
             "DejaVuSans-Bold.ttf" if negrito else "DejaVuSans.ttf"]
    for base in ("/usr/share/fonts/truetype/dejavu/", "/usr/share/fonts/"):
        for nome in nomes:
            caminho = base + nome
            if os.path.exists(caminho):
                return ImageFont.truetype(caminho, tamanho)
    return ImageFont.load_default()


def cena(quadro=0):
    img = Image.new("RGB", (W, H), (191, 224, 232))
    d = ImageDraw.Draw(img, "RGBA")
    # rio e margem de areia
    d.rectangle([0, 150, W, 300], fill=(93, 147, 165))
    for i in range(9):
        y = 168 + i * 15
        d.arc([-40 + (i % 3) * 60, y, 860, y + 60], 0, 180, fill=(255, 255, 255, 70), width=3)
    d.rectangle([0, 300, W, H], fill=(201, 177, 131))
    for i in range(40):
        x = (i * 173) % W
        y = 312 + (i * 37) % 140
        d.ellipse([x, y, x + 14, y + 7], fill=(169, 138, 88))

    d.text((28, 18), "ARA 731 — Qualidade de Dados", font=fonte(30, True), fill=(45, 32, 12))
    d.text((28, 56), "peneira de garimpo: pepitas × cascalho (anomalias)",
           font=fonte(17), fill=(35, 66, 78))

    # peneira (sacode nos quadros do GIF)
    dx = int(math.sin(quadro * 1.7) * 10) if quadro else 0
    dy = int(abs(math.cos(quadro * 1.7)) * -5) if quadro else 0
    cx, cy, r = 235 + dx, 268 + dy, 148
    d.ellipse([cx - r - 16, cy - r - 16, cx + r + 16, cy + r + 16], fill=(122, 74, 33))
    d.ellipse([cx - r, cy - r, cx + r, cy + r], fill=(226, 210, 172))
    # malha
    for off in range(-r, r + 1, 18):
        meia = int(math.sqrt(max(0, r * r - off * off)))
        d.line([cx + off, cy - meia, cx + off, cy + meia], fill=(156, 124, 70), width=2)
        d.line([cx - meia, cy + off, cx + meia, cy + off], fill=(156, 124, 70), width=2)
    d.ellipse([cx - r - 16, cy - r - 16, cx + r + 16, cy + r + 16], outline=(93, 55, 21), width=6)

    # cascalho (anomalias)
    for i in range(ANOMALIAS + 8):
        ang = i * 2.39996
        raio = 26 + (i % 5) * 22
        x = cx + math.cos(ang) * raio
        y = cy + math.sin(ang) * raio * 0.92
        d.ellipse([x - 11, y - 8, x + 11, y + 8], fill=(125, 118, 104), outline=(85, 80, 74), width=2)

    # pepitas (colunas, tamanho ~ nota)
    for i, (nome, nota) in enumerate(COLUNAS):
        ang = i / len(COLUNAS) * math.pi * 2 - math.pi / 2
        x = cx + math.cos(ang) * 92
        y = cy + math.sin(ang) * 92 + (int(math.sin(quadro * 1.7 + i) * 4) if quadro else 0)
        tam = 19 + nota * 0.23
        cor = (231, 182, 44) if nota >= 95 else (196, 123, 42)
        d.ellipse([x - tam, y - tam * 0.82, x + tam, y + tam * 0.82],
                  fill=cor, outline=(122, 86, 6), width=3)
        d.ellipse([x - tam * 0.45, y - tam * 0.55, x - tam * 0.05, y - tam * 0.2],
                  fill=(255, 232, 154))
        rotulo = nome if len(nome) <= 7 else nome[:6] + "…"
        d.text((x, y - 8), rotulo, font=fonte(13, True), fill=(74, 50, 0), anchor="mm")
        d.text((x, y + 10), f"{nota:.1f}", font=fonte(13, True), fill=(74, 50, 0), anchor="mm")

    # caderno do garimpeiro
    x0, y0, x1, y1 = 470, 104, 792, 432
    d.rounded_rectangle([x0 + 6, y0 + 8, x1 + 6, y1 + 8], 12, fill=(0, 0, 0, 60))
    d.rounded_rectangle([x0, y0, x1, y1], 12, fill=(253, 246, 223), outline=(179, 155, 98), width=2)
    for y in range(y0 + 34, y1 - 8, 28):
        d.line([x0 + 10, y, x1 - 10, y], fill=(232, 220, 187), width=1)
    d.text((x0 + 18, y0 + 12), "Caderno do garimpeiro", font=fonte(20, True), fill=(61, 36, 16))
    d.text((x0 + 18, y0 + 44), f"nota geral {NOTA_GERAL:.1f}/100", font=fonte(27, True), fill=(138, 98, 8))
    d.text((x0 + 18, y0 + 82), "25 linhas × 7 colunas · 1 duplicata", font=fonte(15), fill=(61, 36, 16))
    d.text((x0 + 18, y0 + 104), f"{ANOMALIAS} anomalias separadas:", font=fonte(15), fill=(61, 36, 16))
    linhas = ["idade 999 · outlier IQR/z", "valor 98750 · outlier IQR/z",
              "e-mail sem @ · formato", "idade “trinta” · formato",
              "valor “abc” · formato", "2026-02-30 · data inválida",
              "2 nulos · 1 linha duplicada"]
    for i, linha in enumerate(linhas):
        d.text((x0 + 30, y0 + 130 + i * 26), "• " + linha, font=fonte(15), fill=(90, 60, 30))
    d.text((28, H - 30), "demo: exemplo/clientes.csv · 127.0.0.1:7310 · tudo local",
           font=fonte(14), fill=(23, 51, 61))
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    cena(0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [cena(i) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
