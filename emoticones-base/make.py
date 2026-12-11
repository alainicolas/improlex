#!/usr/bin/env python3
"""Régénère les PNG de la bibliothèque de base (240 x 240, fond transparent) depuis Noto Emoji.

Usage : python3 emoticones-base/make.py   (Python 3 + Pillow, accès Internet)
Source : https://github.com/googlefonts/noto-emoji (2D/png/512), licence SIL OFL 1.1 (LICENSE-noto-emoji.txt).
Le carré 512 x 512 de Noto est réduit tel quel : les marges du dessin sont conservées (même taille pour tous).
"""
import io, json, os, sys, urllib.request
from PIL import Image

DIR = os.path.dirname(os.path.abspath(__file__))
SRC = "https://raw.githubusercontent.com/googlefonts/noto-emoji/main/2D/png/512/emoji_u{}.png"
SIZE = 240

def codepoints(emoji):
    return "_".join(f"{ord(c):04x}" for c in emoji if ord(c) != 0xFE0F)

def main():
    meta = json.load(open(os.path.join(DIR, "base.json"), encoding="utf-8"))
    ids = [im["id"] for im in meta["images"]]
    if len(ids) != 36 or len(set(ids)) != 36:
        sys.exit("base.json : il faut exactement 36 images aux id uniques")
    for item in meta["bank"]["items"]:
        if item and item not in ids:
            sys.exit(f"banque Base : image inconnue {item}")
    for im in meta["images"]:
        url = SRC.format(codepoints(im["emoji"]))
        src = Image.open(io.BytesIO(urllib.request.urlopen(url).read())).convert("RGBA")
        out = src.resize((SIZE, SIZE), Image.LANCZOS)
        out.save(os.path.join(DIR, im["id"] + ".png"), optimize=True)
        print("ok", im["id"])

if __name__ == "__main__":
    main()
