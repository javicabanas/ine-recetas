---
id: ipv-cataluna
title: Precio de la vivienda en Cataluña (IPV), variación anual
tags: [vivienda, precios, cataluna]
operation: IPV
table: "80270"
params:
  territorio: "Cataluña (09)"
  indice: "General"
  dato: "Variación anual"
  periodos: "últimos 8 trimestres"
period: trimestral
summary:
  value: "+10,1 %"
  period: "2026T2"
  change: "variación anual"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=80270
updatedAt: 2026-12-01
---

## Para qué

Saber si el precio de compraventa de la vivienda libre en Cataluña sube o baja respecto al mismo trimestre del año anterior, antes de valorar una compra. Es el índice oficial (IPV), construido a partir de precios escriturados ante notario, no de precios de oferta de portales inmobiliarios.

## Cómo obtenerlo

1. Operación `IPV` (id 15), tabla `80270` «Índices por CCAA: general, vivienda nueva y de segunda mano. Trimestrales».
2. Filtros: Comunidades y Ciudades Autónomas = Cataluña (`70:9005`), tipo = General (`345:16463`), dato = Variación anual (`3:74`).
3. Últimos 8 periodos (`nult=8`).
4. Tabla oficial: https://www.ine.es/jaxiT3/Tabla.htm?t=80270

## Lectura

- Un valor positivo significa que el trimestre es más caro que el mismo trimestre del año anterior.
- El dato nacional de la misma tabla (filtro `349:16473`) fue +12,2 % en 2026T2 y +12,9 % en 2026T1: Cataluña sube algo menos que el conjunto de España.
- La serie muestra un máximo en 2025T1 (+11,7 %) y una desaceleración suave desde entonces, sin llegar a bajar.

## Avisos

> [!WARNING] El IPV no se publica por provincia ni por municipio: la mayor desagregación es la comunidad autónoma. Para Barcelona o Sabadell hay que usar el dato de Cataluña como aproximación.

> [!NOTE] Base 2015 = 100. La serie empieza en 2007. El último trimestre publicado figura como «Definitivo» en la API, pero el INE puede revisar el dato al publicar el siguiente trimestre.

> [!NOTE] Mide vivienda libre adquirida por hogares (residentes y no residentes); excluye vivienda protegida.

## Cambios

- 2026-12-01: creada con datos hasta 2026T2.
