# -*- coding: utf-8 -*-
"""Analiza los mapas de fontgen (todos los estilos cv/cm) con unicodedata: plano, ancho EAW, nombres y huecos."""
import sys, unicodedata, os
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import generar_estilos as g
cv, cm = g.leer_mapas(g.JS)
claves = sorted(set(cv) | set(cm))
for k in claves:
    mapa = g.mapa_letras(k, cv, cm)
    vals = [mapa[c] for c in g.MIN + g.MAY]
    faltan = [c for c, v in zip(g.MIN + g.MAY, vals) if v is None]
    cps = [ord(v) for v in vals if v]
    bmp = sum(1 for x in cps if x <= 0xFFFF)
    eaw = {}
    for v in vals:
        if v:
            e = unicodedata.east_asian_width(v)
            eaw[e] = eaw.get(e, 0) + 1
    bloques = {}
    for v in vals:
        if not v: continue
        try:
            n = unicodedata.name(v)
        except ValueError:
            n = "SIN NOMBRE"
        b = n.split(" ")[0] + " " + (n.split(" ")[1] if len(n.split(" "))>1 else "")
        bloques[b] = bloques.get(b, 0) + 1
    top = sorted(bloques.items(), key=lambda x: -x[1])[:3]
    print(k, "| faltan:", "".join(faltan) or "-", "| BMP:", bmp, "/SMP:", len(cps)-bmp, "| EAW:", eaw, "| top:", top)
