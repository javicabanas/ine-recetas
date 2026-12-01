---
id: paro-cataluna
title: Tasa de paro en Cataluña (EPA), frente a España
tags: [paro, empleo, cataluna, espana, ccaa]
operation: EPA
table: "65335"
params:
  territorio: "Cataluña (09)"
  edad: "16 y más años"
  sexo: "Ambos sexos"
  periodos: "últimos 8 trimestres"
period: trimestral
summary:
  value: "8,3 %"
  period: "2026T3"
  change: "tasa de paro"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=65335
updatedAt: 2026-12-01
---

## Para qué

Seguir el mercado laboral catalán con la medida oficial y comparable internacionalmente (la EPA, no el paro registrado del SEPE), y saber si Cataluña va mejor o peor que la media española.

## Cómo obtenerlo

1. Operación `EPA` (id 293), tabla `65335` «Tasas de paro de la población de 16 y más años y de la población de 16 a 64 años por sexo y comunidad autónoma».
2. Filtros: edad = Total 16 y más (`357:10559`), sexo = Ambos sexos (`18:454`), territorio = Cataluña (`70:9005`); para España, `349:16473`.
3. Últimos 8 periodos (`nult=8`).
4. Tabla oficial: https://www.ine.es/jaxiT3/Tabla.htm?t=65335

## Lectura

- Cataluña 8,3 % en 2026T3; España 10,18 %. Cataluña lleva dos puntos por debajo de la media de forma estable.
- El primer trimestre siempre sube (fin de la campaña de Navidad, antes del verano): 10,12 % en 2026T1 frente a 7,9 % en 2026T2. Compara cada trimestre con el mismo del año anterior, no con el anterior.
- 2026T3 (8,3 %) queda ligeramente por encima de 2025T3 (8,18 %).

## Avisos

> [!NOTE] Tasa de paro = parados / activos. No cuenta a quien no busca empleo. El paro registrado del SEPE es otra cosa y da cifras distintas.

> [!NOTE] Es una encuesta: los datos por comunidad tienen error muestral; variaciones de dos o tres décimas entre trimestres no son significativas.

> [!NOTE] Los valores recientes vienen con dos decimales y los antiguos con uno según cómo los sirve la API; aquí se redondea a un decimal.

## Cambios

- 2026-12-01: creada con datos hasta 2026T3.
