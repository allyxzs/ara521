#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460): prontuário de papel
com abas, pauta e carimbo, com os dados reais da demo. O GIF anima o
carimbo descendo e as barras de adesão crescendo."""
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
W, H = 820, 460
SERIF = "/usr/share/fonts/truetype/dejavu/DejaVuSerif.ttf"
SERIF_B = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"


def fonte(tam, bold=False):
    try:
        return ImageFont.truetype(SERIF_B if bold else SERIF, tam)
    except OSError:
        return ImageFont.load_default()


EXAMES = [
    ("Glicemia em jejum", "98 mg/dL", "dentro", (46, 125, 91)),
    ("Colesterol LDL", "145 mg/dL", "acima (+15)", (176, 58, 46)),
    ("Vitamina D", "18 ng/mL", "abaixo (-12)", (176, 58, 46)),
    ("Hemoglobina", "14,2 g/dL", "dentro", (46, 125, 91)),
]
HABITOS = [("Caminhada", 71.4), ("Sono 23h", 85.7), ("Água 2 L", 71.4)]


def cena(t):
    """t em 0..1: progresso da animação (carimbo + barras)."""
    img = Image.new("RGB", (W, H), (143, 163, 173))
    d = ImageDraw.Draw(img)
    # folha do prontuário
    d.rounded_rectangle([60, 26, 698, 434], 12, fill=(253, 250, 240))
    for y in range(96, 420, 30):
        d.line([130, y, 674, y], fill=(207, 224, 234), width=1)
    d.line([122, 26, 122, 434], fill=(232, 167, 167), width=2)
    for cy in (90, 230, 370):
        d.ellipse([86, cy - 11, 108, cy + 11], fill=(143, 163, 173), outline=(120, 140, 150))
    # abas laterais
    for i, (rotulo, cor) in enumerate([("EXAMES", (46, 125, 91)), ("HÁBITOS", (56, 97, 140)), ("CONSULTAS", (176, 125, 43))]):
        y0 = 70 + i * 92
        d.rounded_rectangle([690, y0, 772, y0 + 80], 8, fill=cor)
        d.text((731, y0 + 40), rotulo, font=fonte(10, True), fill=(255, 255, 255), anchor="mm")
    d.text((140, 44), "Prontuário pessoal", font=fonte(30, True), fill=(39, 65, 86))
    d.text((140, 82), "ARA 521 · Saúde Pessoal · IMC 24,5", font=fonte(15), fill=(90, 107, 122))
    y = 118
    for nome, valor, situacao, cor in EXAMES:
        d.text((140, y), nome, font=fonte(17), fill=(39, 65, 86))
        d.text((400, y), valor, font=fonte(17), fill=(39, 65, 86))
        d.text((540, y), situacao, font=fonte(17, True), fill=cor)
        y += 34
    d.text((140, y + 2), "Fora da faixa: 2 de 4 · próxima consulta em 5 dias.", font=fonte(15), fill=(176, 58, 46))
    y += 42
    for nome, adesao in HABITOS:
        d.text((140, y), nome, font=fonte(15), fill=(39, 65, 86))
        d.rounded_rectangle([300, y + 2, 600, y + 16], 6, fill=(231, 221, 196))
        largura = int(300 * adesao / 100 * t)
        if largura > 4:
            d.rounded_rectangle([300, y + 2, 300 + largura, y + 16], 6, fill=(56, 97, 140))
        d.text((612, y), f"{adesao:.1f}%".replace(".", ","), font=fonte(15), fill=(39, 65, 86))
        y += 28
    # carimbo descendo
    escala = 1.6 - 0.6 * t
    carimbo = Image.new("RGBA", (220, 92), (0, 0, 0, 0))
    cd = ImageDraw.Draw(carimbo)
    cd.rounded_rectangle([4, 4, 216, 88], 10, outline=(176, 58, 46, 230), width=5)
    cd.rounded_rectangle([13, 13, 207, 79], 8, outline=(176, 58, 46, 230), width=2)
    cd.text((110, 32), "REGISTRADO", font=fonte(21, True), fill=(176, 58, 46, 230), anchor="mm")
    cd.text((110, 60), "LOCAL · 521", font=fonte(17, True), fill=(176, 58, 46, 230), anchor="mm")
    carimbo = carimbo.resize((int(220 * escala), int(92 * escala)))
    carimbo = carimbo.rotate(9, expand=True, resample=Image.BICUBIC)
    img.paste(carimbo, (458, 10), carimbo)
    d = ImageDraw.Draw(img)
    d.text((140, 414), "Não substitui médico · dados fictícios da demo · 127.0.0.1:5210", font=fonte(13), fill=(138, 122, 92))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    cena(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    quadros = [cena(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=140, loop=0)
    print("assets gerados: print.png, demo.gif (12 quadros)")


if __name__ == "__main__":
    main()
