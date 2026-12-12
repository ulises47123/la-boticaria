# respaldo

Exporta, analiza e importa la configuración completa de La boticaria en un zip (contrato `CONTRATO-1.3.md`).
No conoce HTTP: las rutas están en `api/respaldo.go`.

- `respaldo.go`: `Servicio`, `Exportar` (zip con `manifiesto.json` y las partes), `ExportarTemporal`,
  `GuardarSubida` y `Descartar`. Los módulos entran por interfaces chicas (`Bot`, `IA`, `Ayuda`, `Juegos`,
  `Propios`); un módulo nil no se exporta y pedirlo al importar da 409.
- `leer.go`: revisa el zip antes de tocar nada. Lista cerrada de nombres (sin `..`, rutas absolutas ni
  enlaces), manifiesto (formato 2; el formato 1 es el zip viejo de comandos propios) y partes con sus archivos.
- `partes.go`: valida cada parte con las reglas de su módulo y prepara cómo aplicarla y deshacerla.
- `analisis.go`: `Analizar`, que describe el zip sin cambiar nada.
- `importar.go`: `Importar` en dos fases. Primero revisa todo; después aplica en el orden fijo
  (bot, ia, ayuda, juegos, economia, propios). Si una falla, deshace lo ya aplicado y devuelve 500.

Errores: `*Error` con el código HTTP (400, 409 o 500). Una sola importación a la vez.
