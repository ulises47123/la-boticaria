# -*- coding: utf-8 -*-
"""Recorta las capturas de referencia en tramos legibles (solo lectura de los originales)."""
import os, sys
from PIL import Image
Image.MAX_IMAGE_PIXELS = None
ORIG = r"C:\Users\Usuario\Downloads\Nueva carpeta (2)"
DEST = os.path.join(os.path.dirname(os.path.abspath(__file__)), "recortes")
ALTO = 1800
for nombre in sorted(os.listdir(ORIG)):
    if not nombre.lower().endswith(".jpg"):
        continue
    ruta = os.path.join(ORIG, nombre)
    with Image.open(ruta) as im:
        im = im.convert("RGB")
        w, h = im.size
        corto = "cap1" if "19-36" in nombre else "cap2"
        print(nombre, w, h, "->", corto)
        n = 0
        for y in range(0, h, ALTO):
            n += 1
            tramo = im.crop((0, y, w, min(h, y + ALTO)))
            tramo.save(os.path.join(DEST, "%s_tramo%02d.jpg" % (corto, n)), quality=88)
        print("  tramos:", n)
