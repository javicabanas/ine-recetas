---
id: ipc-espana
title: IPC en España, variación anual (general y grupos)
tags: [ipc, precios, espana]
operation: IPC
table: "76125"
params:
  territorio: "Nacional"
  grupo: "Índice general (00); alimentos (01), vivienda y suministros (04), transporte (07)"
  dato: "Variación anual"
  periodos: "últimos 12 meses"
period: mensual
summary:
  value: "+4,1 %"
  period: "nov. 2026 (avance)"
  change: "variación anual, índice general"
source_url: https://www.ine.es/jaxiT3/Tabla.htm?t=76125
updatedAt: 2026-12-01
---

## Para qué

Saber cuánto han subido los precios de consumo en el último año y, sobre todo, en qué: alimentación, casa y suministros, transporte. Es el dato que sirve para revisar el presupuesto doméstico y para entender las subidas de alquiler, pensiones o salarios ligadas al IPC.

## Cómo obtenerlo

1. Operación `IPC` (id 25), tabla `76125` «Índices nacionales: general y de grupos ECOICOP ver.2».
2. Filtros: grupo ECOICOP (`762:304092` general, `762:304093` alimentos, `762:304096` vivienda y suministros, `762:304099` transporte) y dato = Variación anual (`3:74`).
3. Últimos 12 periodos (`nult=12`) para el índice general; 2 para los grupos.
4. Tabla oficial: https://www.ine.es/jaxiT3/Tabla.htm?t=76125

## Lectura

- Índice general: +4,1 % en noviembre de 2026 (indicador adelantado), tras +4,9 % en octubre y septiembre. La serie subió desde +2,3 % en enero hasta el máximo de otoño y acaba de girar a la baja.
- Grupos en octubre de 2026 (último mes definitivo): alimentos y bebidas no alcohólicas +2,4 %; vivienda, agua, electricidad, gas y otros combustibles +7,6 %; transporte +10,3 %.
- La inflación de 2026 la empujan energía y transporte, no la cesta de la compra, que va por debajo del general.

## Avisos

> [!WARNING] El dato del mes en curso es el «indicador adelantado» (T3_TipoDato = Avance): solo publica el índice general y puede cambiar una décima al confirmarse a mitad del mes siguiente. Los grupos salen con el dato definitivo.

> [!NOTE] Clasificación ECOICOP ver.2 (vigente desde 2026). Base 2021 = 100. Las series por grupo están reconstruidas hacia atrás hasta 2002, pero el enlace con la clasificación anterior no es exacto.

> [!NOTE] El IPC excluye el alquiler imputado de la vivienda en propiedad; el grupo 04 recoge alquiler real, suministros y combustibles de la vivienda.

## Cambios

- 2026-12-01: creada con datos hasta noviembre de 2026 (avance).
