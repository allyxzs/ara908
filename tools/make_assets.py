#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif (820x460) — fichário do ARA 908."""
import os

from PIL import Image, ImageDraw, ImageFont

RAIZ = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
F = "/usr/share/fonts/truetype/dejavu/DejaVuSerif-Bold.ttf"
FM = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
VIZINHOS = [("cachorro", 0.577), ("quintal", 0.471), ("dorme", 0.408),
            ("casa", 0.400), ("agua", 0.333)]


def fonte(tam, mono=False):
    return ImageFont.truetype(FM if mono else F, tam)


def quadro(fase):
    img = Image.new("RGB", (820, 460), (36, 26, 16))
    d = ImageDraw.Draw(img)
    d.rounded_rectangle([26, 18, 794, 442], 12, fill=(85, 60, 31), outline=(51, 36, 22), width=5)
    d.rectangle([230, 34, 590, 88], fill=(23, 19, 15), outline=(201, 151, 63), width=2)
    d.text((410, 54), "ARA 908 · SEMÂNTICA", font=fonte(25), fill=(240, 197, 105), anchor="mm")
    d.text((410, 76), "modelo de brinquedo — sem LLM", font=fonte(13, True),
           fill=(201, 176, 120), anchor="mm")
    # fileira de gavetas do fichário
    for i, rotulo in enumerate(["A–C", "D–G", "H–L", "M–P", "Q–S", "T–Z"]):
        x = 48 + i * 122
        d.rounded_rectangle([x, 102, x + 112, 152], 5, fill=(125, 90, 48), outline=(51, 36, 22), width=2)
        d.rectangle([x + 34, 110, x + 78, 128], fill=(247, 239, 219), outline=(138, 122, 85))
        d.text((x + 56, 119), rotulo, font=fonte(12, True), fill=(61, 44, 23), anchor="mm")
        d.rounded_rectangle([x + 38, 136, x + 74, 146], 5, outline=(201, 151, 63), width=3)
    # cartão de verbete: vizinhos de "gato" com barras crescendo
    d.rounded_rectangle([48, 168, 452, 424], 5, fill=(255, 250, 240))
    for y in range(216, 424, 28):
        d.line([60, y, 440, y], fill=(229, 217, 184))
    d.text((70, 188), "gato", font=fonte(27), fill=(61, 44, 23))
    d.line([70, 208, 430, 208], fill=(179, 84, 30), width=3)
    for i, (nome, score) in enumerate(VIZINHOS):
        y = 226 + i * 38
        d.text((70, y + 8), nome, font=fonte(17), fill=(61, 44, 23))
        d.rounded_rectangle([185, y, 385, y + 16], 8, fill=(239, 227, 194))
        largura = int(200 * score * fase)
        if largura > 4:
            d.rounded_rectangle([185, y, 185 + largura, y + 16], 8, fill=(138, 90, 43))
        d.text((392, y + 8), f"{score:.3f}", font=fonte(13, True), fill=(61, 44, 23), anchor="lm")
    # cartão da desambiguação: destaque alterna entre os sentidos
    d.rounded_rectangle([470, 168, 772, 424], 5, fill=(255, 250, 240))
    d.text((492, 188), "banco", font=fonte(27), fill=(61, 44, 23))
    d.line([492, 208, 750, 208], fill=(179, 84, 30), width=3)
    escolhido = 0 if fase < 0.5 else 1
    sentidos = [("sentido 1 · 5 ocorr.", "juros · emprestimo ·\nexplicou · economias"),
                ("sentido 2 · 5 ocorr.", "praca · arvore ·\nestava · fica")]
    for i, (titulo, rotulo) in enumerate(sentidos):
        y = 224 + i * 86
        destaque = i == escolhido
        d.rounded_rectangle([492, y, 750, y + 74], 6,
                            fill=(253, 240, 216) if destaque else (255, 250, 240),
                            outline=(179, 84, 30) if destaque else (201, 176, 120),
                            width=3 if destaque else 2)
        d.text((508, y + 16), titulo + ("  ←" if destaque else ""), font=fonte(16),
               fill=(61, 44, 23))
        d.multiline_text((508, y + 36), rotulo, font=fonte(14, True), fill=(107, 83, 34))
    contexto = "“depositou dinheiro e juros”" if escolhido == 0 else "“sentou na praça”"
    d.text((621, 408), contexto, font=fonte(15), fill=(61, 44, 23), anchor="mm")
    return img


def main():
    os.makedirs(os.path.join(RAIZ, "assets"), exist_ok=True)
    quadro(1.0).save(os.path.join(RAIZ, "assets", "print.png"))
    quadros = [quadro(i / 11) for i in range(12)]
    quadros[0].save(os.path.join(RAIZ, "assets", "demo.gif"), save_all=True,
                    append_images=quadros[1:], duration=220, loop=0)
    print("assets/print.png e assets/demo.gif gerados (820x460, 12 quadros)")


if __name__ == "__main__":
    main()
