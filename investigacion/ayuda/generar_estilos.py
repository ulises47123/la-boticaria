# -*- coding: utf-8 -*-
"""Genera estilos.json a partir de los mapas de caracteres de fontgenonline.com.

Lee fontgen.es.js (descargado de https://fontgenonline.com/wp-content/plugins/fontgen-tool/lang/es/fontgen.js)
que vive en esta misma carpeta, extrae los mapas de los estilos elegidos por su clave interna
(cv = posicional con dos cadenas a-z / A-Z; cm = diccionario letra -> caracter) y escribe estilos.json.

Uso:  python -I generar_estilos.py

Reglas de conversion (replican al sitio):
  - cv: la letra i (0..25) se reemplaza por el i-esimo punto de codigo de la cadena.
  - cm: si la letra esta en el diccionario se reemplaza; si no, se deja igual.
    Para mayusculas el sitio usa primero la clave en mayuscula y luego la minuscula
    (por eso "sc" convierte A-Z igual que a-z).
  - Caracteres que no son A-Z/a-z/0-9 no se tocan (por eso ¿ ¡ y signos quedan iguales).
Acentos (decision del informe): las letras acentuadas se descomponen (NFD), la letra base
se estiliza y la marca combinante (U+0301 agudo, U+0303 tilde de la n, U+0308 dieresis)
queda pegada detras. Esto NO esta probado en celulares reales.
"""
import json
import os
import re
import sys
import unicodedata

BASE = os.path.dirname(os.path.abspath(__file__))
JS = os.path.join(BASE, "fontgen.es.js")
OUT = os.path.join(BASE, "estilos.json")

MIN = "abcdefghijklmnopqrstuvwxyz"
MAY = MIN.upper()
DIG_PLAIN = "0123456789"
COMBINANTES = {"́", "̃", "̈"}

# Estilos recomendados. clave = nombre del mapa en fontgen.es.js (None = sin estilo).
# digitos: None = el sitio no convierte digitos (se dejan normales) ; o cadena de 10 puntos de codigo.
ESTILOS = [
    dict(id="normal", nombre="Normal (sin estilo)", clave=None,
         uso_sugerido="Cuerpo del texto, comandos y descripciones. Es la base de todo lo demas.",
         riesgo="bajo", bloque="ASCII (sin conversion)", digitos=None),
    dict(id="versalitas", nombre="Versalitas", clave="sc",
         uso_sugerido="Etiquetas y encabezados cortos de seccion (p. ej. CATEGORIA). Sin q ni x.",
         riesgo="medio", bloque="Phonetic Extensions (U+1D00..) y Latin Extended (U+A730..) - BMP",
         digitos=None),
    dict(id="sans_negrita", nombre="Negrita sans", clave="sb",
         uso_sugerido="Titulo principal del mensaje (una o dos veces como mucho).",
         riesgo="medio", bloque="Mathematical Alphanumeric Symbols (U+1D5D4..) - SMP",
         digitos="\U0001D7EC\U0001D7ED\U0001D7EE\U0001D7EF\U0001D7F0\U0001D7F1\U0001D7F2\U0001D7F3\U0001D7F4\U0001D7F5"),
    dict(id="cursiva", nombre="Cursiva matematica", clave="it",
         uso_sugerido="Palabras sueltas de enfasis en descripciones. Preferir la _cursiva_ nativa de WhatsApp.",
         riesgo="medio", bloque="Mathematical Alphanumeric Symbols (U+1D434..) - SMP", digitos=None),
    dict(id="doble_trazo", nombre="Doble trazo", clave="ds",
         uso_sugerido="Nombre del bot o titulo de una sola linea. Tiene huecos que caen en Letterlike Symbols.",
         riesgo="medio", bloque="Mathematical Alphanumeric Symbols (U+1D552..) + Letterlike (U+2102..) - SMP/BMP",
         digitos="\U0001D7D8\U0001D7D9\U0001D7DA\U0001D7DB\U0001D7DC\U0001D7DD\U0001D7DE\U0001D7DF\U0001D7E0\U0001D7E1"),
    dict(id="circulado", nombre="Circulado", clave="bu",
         uso_sugerido="Vinetas o categorias de una palabra. Ocupa mas ancho: no usar en descripciones largas.",
         riesgo="medio", bloque="Enclosed Alphanumerics (U+24B6..U+24E9, U+2460..) - BMP",
         digitos="⓪①②③④⑤⑥⑦⑧⑨"),
    dict(id="script", nombre="Script (manuscrita)", clave="cu",
         uso_sugerido="Solo titulos cortos decorativos (una linea). Nunca en texto de comandos ni en descripciones.",
         riesgo="alto", bloque="Mathematical Alphanumeric Symbols (U+1D49C..) con huecos en Letterlike - SMP",
         digitos=None),
]


def leer_mapas(path):
    """Extrae los mapas cv y cm de fontgen.es.js."""
    with open(path, encoding="utf-8") as f:
        src = f.read()
    cv, cm = {}, {}
    for m in re.finditer(r"(\w+):function\(t\)\{return cv\(t,'([^']*)','([^']*)'\);\}", src):
        cv[m.group(1)] = (m.group(2), m.group(3))
    for m in re.finditer(r"(\w+):function\(t\)\{return cm\(t,\{(.*?)\}\);\}", src):
        cm[m.group(1)] = dict(re.findall(r"(\w):'([^']*)'", m.group(2)))
    return cv, cm


def mapa_letras(clave, cv, cm):
    """Devuelve {letra: caracter} para A-Z y a-z, como lo hace el sitio. None = sin glifo."""
    if clave in cv:
        lo, up = (list(s) for s in cv[clave])
        if len(lo) != 26 or len(up) != 26:
            raise SystemExit("cadena cv de %s no tiene 26 letras (%d/%d)" % (clave, len(lo), len(up)))
        mapa = {MIN[i]: lo[i] for i in range(26)}
        mapa.update({MAY[i]: up[i] for i in range(26)})
        return mapa
    if clave in cm:
        m = cm[clave]
        mapa = {}
        for c in MIN + MAY:
            if c in m:
                mapa[c] = m[c]
            elif c.lower() in m:
                mapa[c] = m[c.lower()]
            else:
                mapa[c] = None
        return mapa
    raise SystemExit("clave no encontrada en fontgen.es.js: %s" % clave)


def construir(est, cv, cm):
    if est["clave"] is None:
        mapa = {c: c for c in MIN + MAY}
    else:
        mapa = mapa_letras(est["clave"], cv, cm)
    excep = {}
    for c in MIN + MAY:
        if mapa[c] is None:
            mapa[c] = c
            excep[c] = c  # sin glifo en el sitio: se deja la letra normal
    mayus = "".join(mapa[c] for c in MAY)
    minus = "".join(mapa[c] for c in MIN)
    digitos = est["digitos"] if est["digitos"] is not None else ""
    return {
        "id": est["id"],
        "nombre": est["nombre"],
        "uso_sugerido": est["uso_sugerido"],
        "riesgo": est["riesgo"],
        "mayus": mayus,
        "minus": minus,
        "digitos": digitos,
        "excepciones": excep,
        "clave_fontgen": est["clave"],
        "bloque_unicode": est["bloque"],
        "_mapa": mapa,  # solo para convertir(); se quita al guardar
    }


def convertir(texto, estilo):
    """Aplica el estilo a un texto. Acentos: NFD + letra base + marca combinante detras."""
    mapa = {}
    for i, c in enumerate(MAY):
        mapa[c] = estilo["mayus"][i]
    for i, c in enumerate(MIN):
        mapa[c] = estilo["minus"][i]
    digs = estilo["digitos"]
    salida = []
    for ch in unicodedata.normalize("NFD", texto):
        if ch in COMBINANTES:
            salida.append(ch)  # marca combinante: va detras de la letra ya convertida
        elif ch in mapa:
            salida.append(mapa[ch])
        elif ch.isdigit() and ch in DIG_PLAIN and digs:
            salida.append(digs[int(ch)])
        else:
            salida.append(ch)
    return "".join(salida)


def verificar(estilos):
    errores = []
    for e in estilos:
        for campo, n in (("mayus", 26), ("minus", 26)):
            if len(e[campo]) != n:
                errores.append("%s.%s tiene %d puntos de codigo (esperado %d)" % (e["id"], campo, len(e[campo]), n))
        if e["digitos"] and len(e["digitos"]) != 10:
            errores.append("%s.digitos tiene %d (esperado 10)" % (e["id"], len(e["digitos"])))
        for campo in ("mayus", "minus", "digitos"):
            for ch in e[campo]:
                try:
                    unicodedata.name(ch)
                except ValueError:
                    errores.append("%s.%s: punto de codigo sin nombre U+%04X" % (e["id"], campo, ord(ch)))
    return errores


def main():
    cv, cm = leer_mapas(JS)
    estilos = [construir(e, cv, cm) for e in ESTILOS]
    errores = verificar(estilos)
    if errores:
        print("ERRORES:")
        for x in errores:
            print("  -", x)
        sys.exit(1)
    for e in estilos:
        print("%-14s mayus=%d minus=%d digitos=%d excep=%s" % (
            e["id"], len(e["mayus"]), len(e["minus"]), len(e["digitos"]), sorted(e["excepciones"])))
        print("    ejemplo:", convertir("Hola Ñandú ¿Qué tal? 2026", e))
    salida = []
    for e in estilos:
        d = {k: v for k, v in e.items() if not k.startswith("_")}
        salida.append(d)
    with open(OUT, "w", encoding="utf-8") as f:
        json.dump(salida, f, ensure_ascii=False, indent=2)
    print("OK ->", OUT)


if __name__ == "__main__":
    main()
