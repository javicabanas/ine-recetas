# ine-recetas — Consultas INE

Recetario de consultas al INE. Cada consulta es una receta reproducible: qué se pregunta,
dónde está el dato, cómo se obtiene con el [MCP oficial del INE](https://github.com/es-ine/mcp)
y cómo se lee el resultado.

- Fuente de verdad: `consultas/<id>.md` (Markdown con front matter YAML).
- Series completas (opcional): `datos/<id>.json`.
- Generador: `go run ./cmd/build` → `docs/datos.json`.
- Web: `docs/index.html` (estática, GitHub Pages, un solo fichero).

## Flujo para añadir una consulta

1. Obtener el dato con el MCP del INE desde Claude.
2. Escribir `consultas/<id>.md` con el formato de abajo.
3. `go run ./cmd/build` y `go test ./...`.
4. Commit y push: GitHub Actions regenera y publica `docs/`.

## Formato de una consulta

```markdown
---
id: ipv-barcelona                 # slug único; nombre del fichero
title: Precio de la vivienda…     # título visible
tags: [vivienda, barcelona]       # minúsculas, un concepto por etiqueta
operation: IPV                    # código de operación INE
table: "25171"                    # id de tabla (entre comillas)
params:                           # filtros aplicados, libres
  territorio: "08 Barcelona"
period: trimestral                # periodicidad de la fuente
summary:                          # cifra de cabecera (texto, tal cual se muestra)
  value: "+6,2 %"
  period: "2026T3"
  change: "variación anual"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=25171   # obligatorio, https
updatedAt: 2026-12-01             # YYYY-MM-DD
---

## Para qué
## Cómo obtenerlo
## Lectura
## Avisos
## Cambios
```

Campos obligatorios: `id`, `title`, `operation`, `table`, `source_url`, `updatedAt`.
El generador falla con un mensaje claro si falta alguno o si `source_url` no es `https://`.

## Dependencias

Ninguna fuera de la librería estándar de Go. El front matter se parsea con un lector propio
que admite solo el subconjunto documentado (claves planas, listas `[a, b]` y mapas de un nivel);
cualquier otra construcción YAML falla con un error explícito.

## Publicación

`.github/workflows/pages.yml` ejecuta tests y build en cada push a `main` y despliega `docs/`
en GitHub Pages (Settings → Pages → Source: *GitHub Actions*). Los ficheros generados
(`docs/datos.json`, `docs/datos.js`) no se versionan.

## Pruebas de la página

```sh
npm i jsdom          # una vez
node tools/test-page.js
```
