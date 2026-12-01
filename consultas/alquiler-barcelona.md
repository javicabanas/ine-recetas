---
id: alquiler-barcelona
title: Precio del alquiler en Barcelona ciudad (IPVA), variación anual
tags: [vivienda, alquiler, precios, barcelona, municipios]
operation: IPVA
table: "59060"
params:
  municipio: "Barcelona (08019)"
  dato: "Variación anual"
  periodos: "últimos 6 años"
period: anual
summary:
  value: "+3,3 %"
  period: "2024"
  change: "variación anual"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=59060
updatedAt: 2026-12-01
---

## Para qué

Conocer cuánto sube el alquiler de vivienda en el municipio de Barcelona según el índice oficial, que se construye con los alquileres declarados en el IRPF, no con precios de anuncios. Sirve para contrastar las cifras de portales y para la decisión alquiler frente a compra.

## Cómo obtenerlo

1. Operación `IPVA` (id 432), tabla `59060` «Índices por municipio (municipios mayores de 10.000 habitantes)».
2. Filtros: Municipio = Barcelona (`19:563`), tipo de dato = Variación anual (`3:74`).
3. Últimos 6 periodos (`nult=6`).
4. Tabla oficial: https://www.ine.es/jaxiT3/Tabla.htm?t=59060

## Lectura

- Mide la variación del alquiler del parque completo (contratos nuevos y vigentes), por eso sube menos que los precios de oferta de los portales, que solo recogen contratos nuevos.
- Sabadell, en la misma tabla (`19:5363`): +3,0 % en 2024, +2,5 % en 2023.

## Avisos

> [!WARNING] Periodicidad anual y publicación con mucho retraso: el último dato disponible es 2024 (publicado en mayo de 2026). No sirve para seguir el mercado a corto plazo.

> [!NOTE] Base 2015 = 100. La fuente son las declaraciones del IRPF (arrendadores), así que excluye alquileres no declarados y el País Vasco y Navarra, que tienen hacienda propia.

## Cambios

- 2026-12-01: creada con datos hasta 2024.
