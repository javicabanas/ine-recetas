---
id: compraventas-barcelona
title: Compraventas de vivienda en la provincia de Barcelona (ETDP)
tags: [vivienda, barcelona, provincias]
operation: ETDP
table: "6150"
params:
  territorio: "Barcelona, provincia (08)"
  regimen: "General (total); desglose nueva / segunda mano"
  dato: "Número de compraventas"
  periodos: "últimos 13 meses"
period: mensual
summary:
  value: "5.812 viviendas"
  period: "sep. 2026 (provisional)"
  change: "-4,5 % frente a sep. 2025"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=6150
updatedAt: 2026-12-01
---

## Para qué

Saber cuánto se mueve el mercado de compraventa en la provincia, no solo a qué precio. Un mercado con precios al alza y operaciones a la baja se comporta distinto que uno donde suben las dos cosas. Es el complemento provincial del IPV, que solo llega a comunidad autónoma.

## Cómo obtenerlo

1. Operación `ETDP` (id 7), tabla `6150` «Compraventa de viviendas según régimen y estado».
2. Filtros: territorio = Barcelona provincia (`115:9`), régimen y estado = General (`345:16463`); para el desglose, Vivienda nueva (`345:16464`) y Vivienda segunda mano (`345:16465`).
3. Últimos 13 periodos (`nult=13`) para comparar con el mismo mes del año anterior.
4. Tabla oficial: https://www.ine.es/jaxiT3/Tabla.htm?t=6150

## Lectura

- Septiembre de 2026: 5.812 compraventas, de las que 1.193 son de vivienda nueva y 4.619 de segunda mano (cuatro de cada cinco).
- Mismo mes de 2025: 6.089. La comparación interanual es la que vale; la mensual está dominada por la estacionalidad (agosto y diciembre siempre bajan).
- Entre octubre de 2025 y septiembre de 2026 la provincia se mueve entre 5.300 y 6.900 operaciones al mes.

## Avisos

> [!WARNING] Los nueve últimos meses figuran como «Provisional»: el INE los revisa durante meses al incorporar inscripciones tardías en el Registro. El dato definitivo suele ser algo mayor.

> [!NOTE] Cuenta compraventas inscritas en los Registros de la Propiedad en el mes, no escrituras firmadas: hay un desfase de uno o dos meses respecto a la firma.

> [!NOTE] «General» incluye vivienda libre y protegida; la misma tabla permite separar ambas (`503:284449` libre, `503:284450` protegida).

## Cambios

- 2026-12-01: creada con datos hasta septiembre de 2026.
