#!/usr/bin/env python3
"""Gera assets/print.png e assets/demo.gif do ARA 112 com PIL.
Reflete a UI real: escuro avermelhado, vidro, neon vermelho,
cartão de erro herói e método guiado passo a passo."""
from pathlib import Path
from PIL import Image, ImageDraw, ImageFont

RAIZ = Path(__file__).resolve().parent.parent
ASSETS = RAIZ / "assets"
FONTE = "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
FONTE_B = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf"
FONTE_M = "/usr/share/fonts/truetype/dejavu/DejaVuSansMono.ttf"
VERMELHO = (248, 113, 113)

def f(tam, bold=False, mono=False):
    return ImageFont.truetype(FONTE_M if mono else (FONTE_B if bold else FONTE), tam)

def fundo(d, w, h):
    for y in range(h):
        t = y / h
        d.line([(0, y), (w, y)], fill=(int(22 + 12 * t), int(8 + 3 * t), int(8 + 3 * t)))
    d.ellipse([w - 420, -280, w + 180, 320], fill=(110, 22, 22))
    d.ellipse([-240, h - 300, 300, h + 220], fill=(80, 16, 16))

def vidro(d, caixa, raio=26):
    d.rounded_rectangle(caixa, radius=raio, fill=(44, 20, 20), outline=(150, 70, 70), width=2)

def pilula(d, x, y, texto):
    larg = 18 + int(d.textlength(texto, font=f(17)))
    d.rounded_rectangle([x, y, x + larg, y + 36], radius=18, fill=(70, 24, 24), outline=VERMELHO)
    d.text((x + 14, y + 7), texto, font=f(17), fill=(254, 226, 226))
    return x + larg + 10

def print_png():
    w, h = 1280, 800
    img = Image.new("RGB", (w, h)); d = ImageDraw.Draw(img)
    fundo(d, w, h)
    x = pilula(d, 56, 44, "ARA 112 · 127.0.0.1:1120")
    pilula(d, x, 44, "Fundamentos & Aprendizado")
    d.text((56, 104), "Depuração Sem Medo", font=f(60, True), fill=(254, 242, 242))
    d.text((58, 182), "Ler erros, isolar causas e corrigir com método.", font=f(24), fill=(254, 202, 202))
    # cartão de erro herói
    d.rounded_rectangle([56, 238, 1224, 392], radius=26, fill=(62, 14, 14), outline=(239, 68, 68), width=3)
    pilula(d, 92, 262, "o erro da demo")
    d.text((92, 318), "TypeError: Cannot read properties of", font=f(27, mono=True), fill=(252, 165, 165))
    d.text((92, 354), "undefined (reading 'nome') · perfil.js:42", font=f(27, mono=True), fill=(252, 165, 165))
    # números
    for i, (num, rot) in enumerate([("3/5", "SEVERIDADE MÉDIO"), ("1", "PADRÃO QUE CASOU"), ("50%", "DO MÉTODO GUIADO")]):
        cx = 56 + i * 396
        vidro(d, [cx, 416, cx + 372, 536])
        d.text((cx + 28, 436), num, font=f(54, True), fill=VERMELHO)
        d.text((cx + 30, 500), rot, font=f(15), fill=(252, 165, 165))
    # método guiado
    vidro(d, [56, 560, 1224, 748], 28)
    passos = [("1", "Reproduzir", True), ("2", "Ler a mensagem", True), ("3", "Isolar", True),
              ("4", "Hipótese", False), ("5", "Corrigir", False), ("6", "Teste", False)]
    for i, (num, rot, feito) in enumerate(passos):
        cx = 92 + i * 188
        cor = (185, 28, 28) if feito else (60, 32, 32)
        d.ellipse([cx, 596, cx + 56, 652], fill=cor, outline=VERMELHO, width=2)
        d.text((cx + 28 - d.textlength(num, font=f(26, True)) / 2, 608), num,
               font=f(26, True), fill=(255, 255, 255))
        if i < 5:
            d.line([(cx + 60, 624), (cx + 184, 624)], fill=(150, 70, 70), width=4)
        d.text((cx - 6, 666), rot, font=f(17), fill=(254, 226, 226))
        if feito:
            d.text((cx + 14, 694), "✓ feito", font=f(15), fill=(167, 243, 208))
    img.save(ASSETS / "print.png")

def demo_gif():
    w, h = 880, 540
    passos = ["Reproduzir sem medo", "Ler a mensagem inteira", "Isolar a causa",
              "Uma hipótese por vez", "Corrigir a causa", "Travar com um teste"]
    quadros = []
    for feitos in range(8):
        img = Image.new("RGB", (w, h)); d = ImageDraw.Draw(img)
        fundo(d, w, h)
        d.text((44, 32), "Depuração Sem Medo — método guiado", font=f(31, True), fill=(254, 242, 242))
        d.rounded_rectangle([44, 92, 836, 168], radius=20, fill=(62, 14, 14), outline=(239, 68, 68), width=2)
        d.text((68, 108), "TypeError: Cannot read properties of", font=f(21, mono=True), fill=(252, 165, 165))
        d.text((68, 136), "undefined (reading 'nome') · perfil.js:42", font=f(21, mono=True), fill=(252, 165, 165))
        vidro(d, [44, 192, 836, 500], 24)
        for i, rot in enumerate(passos):
            y = 216 + i * 46
            feito = i < feitos
            d.rounded_rectangle([72, y, 100, y + 28], radius=8,
                                fill=(185, 28, 28) if feito else (40, 24, 24), outline=VERMELHO, width=2)
            if feito:
                d.text((78, y + 2), "✓", font=f(20, True), fill=(255, 255, 255))
            d.text((120, y + 2), f"{i + 1}. {rot}", font=f(22, feito),
                   fill=(167, 243, 208) if feito else (254, 226, 226))
        quadros.append(img)
    quadros += [quadros[-1]] * 4
    quadros[0].save(ASSETS / "demo.gif", save_all=True, append_images=quadros[1:],
                    duration=560, loop=0)

if __name__ == "__main__":
    ASSETS.mkdir(exist_ok=True)
    print_png(); demo_gif()
    print("assets gerados: print.png, demo.gif")
