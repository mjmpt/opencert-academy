---
id: cdl-l-2.1
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.1]
lang: es
title: "El papel de los datos: bases de datos, data warehouses, data lakes, tipos de datos, la cadena de suministro de datos y gobernanza"
summary: "Por qué importan los datos, en qué se diferencian las bases de datos, los data warehouses y los data lakes, qué tipos de datos existen, cómo pasan los datos de la creación a la acción y por qué la gobernanza y la apertura evitan los silos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/learn/what-is-a-data-lake
    title: "What is a data lake? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data lake"]
  - url: https://cloud.google.com/learn/what-is-a-data-warehouse
    title: "What is a data warehouse? (Google Cloud)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/knowledge-catalog/docs/metadata-overview
    title: "About metadata in Knowledge Catalog (Google Cloud documentation)"
    checked: 2026-12-23
    expect: ["Knowledge Catalog", "formerly Dataplex Universal Catalog"]
  - url: https://services.google.com/fh/files/misc/cloud_digital_leader_exam_guide_english.pdf
    title: "Cloud Digital Leader certification exam guide (Google Cloud, launched 2026-08-12)"
    checked: 2026-11-24
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Ticket del proyecto de datos: cuatro definiciones opuestas de "ventas totales"
Una cadena de supermercados con 300 tiendas recopila datos valiosos por todas partes: las cajas registradoras guardan transacciones en bases locales, la aplicación de fidelización registra clics por separado, marketing compra datos meteorológicos y demográficos externos, y los camiones de reparto envían telemetría GPS. Sin embargo, cada departamento lleva una hoja de cálculo distinta a la reunión del lunes con cifras opuestas de "ventas totales". El nuevo director de datos abre un ticket fundamental: "Construyan una vista única, confiable y gobernada para pronosticar demanda y reabastecer con IA".
:::

## Cuatro formas en que los datos generan valor empresarial

El almacenamiento en bruto solo genera costos; los datos bien organizados crean ventaja competitiva medible en cuatro frentes:

- **Perspectivas en tiempo real**: detectar faltantes repentinos (por ejemplo, pan agotándose en tiendas urbanas antes del mediodía) mientras los gerentes aún pueden actuar.
- **Identificación de tendencias**: reconocer cambios en preferencias del cliente durante meses (mayor demanda de productos vegetales o promociones estacionales).
- **Decisiones estratégicas informadas**: respaldar aperturas, precios y negociaciones con proveedores usando evidencia verificable en lugar de intuición.
- **Impulso a la IA y el ML**: los modelos predictivos y generativos fundamentan sus respuestas en datos empresariales; conjuntos sucios, aislados o incompletos garantizan resultados poco confiables.

## Bases de datos, data warehouses, data lakes y lakehouses

Elegir el repositorio adecuado evita forzar a una herramienta a rendir mal en tareas opuestas:

| Tipo de repositorio | Qué almacena | Optimización principal | Consumidor típico |
|---|---|---|---|
| **Base de datos operativa** | Registros transaccionales estructurados actuales | Lecturas y escrituras pequeñas rápidas con consistencia | Aplicaciones vivas (POS, ERP, reservas) |
| **Data warehouse** | Datos históricos estructurados, limpios y curados | Consultas analíticas complejas y paneles BI (**BigQuery**) | Analistas, ejecutivos, equipos de BI |
| **Data lake** | Archivos crudos estructurados, semiestructurados y no estructurados | Almacenamiento económico duradero y exploración abierta (**Cloud Storage**) | Ingenieros y científicos de datos, ML |
| **Lakehouse** | Arquitectura unificada sobre lago crudo y warehouse curado | Plano único gobernado sobre formatos de tabla abiertos | Equipos de BI y equipos de IA |

Las bases transaccionales sostienen la operación diaria (`INSERT` de un recibo, `UPDATE` de inventario). Los warehouses analíticos agregan miles de millones de filas históricas (`SUM` de ventas semanales por región en cinco años). Los data lakes guardan registros JSON, imágenes, PDFs y volcados de sensores a bajo costo hasta que los equipos deciden transformarlos.

## Clasificar datos por origen y por estructura

Los líderes de datos clasifican los conjuntos a lo largo de **dos dimensiones independientes** para alinear contratos, privacidad y almacenamiento automáticamente:

**Por origen (fuente):**

- **Datos propios (first-party)**: recopilados directamente por la organización desde sus propios clientes, aplicaciones y sensores (recibos POS, clics en la app de fidelización). Mayor relevancia y claridad de propiedad.
- **Datos de segunda mano (second-party)**: datos first-party de otra organización compartidos directamente mediante acuerdo de asociación (un proveedor de panadería compartiendo horarios de entrega).
- **Datos de terceros (third-party)**: agregados y vendidos ampliamente por intermediarios externos que no generaron la interacción original (bases demográficas o feeds meteorológicos comprados).

**Por estructura (formato):**

- **Datos estructurados**: siguen tablas rígidas con columnas y tipos definidos (libros contables, códigos SKU, ventas).
- **Datos semiestructurados**: usan claves flexibles, etiquetas o jerarquías anidadas sin columnas fijas (telemetría móvil JSON, facturas XML, registros de servidor).
- **Datos no estructurados**: carecen de esquema predefinido (fotos de productos, reseñas en texto libre, audios de centro de llamadas, contratos PDF). La mayoría de los datos empresariales actuales son no estructurados, por lo que la IA resulta esencial para extraerles valor.

## La cadena de suministro de datos de seis etapas y la activación

Los datos producen retorno de inversión únicamente cuando completan el recorrido hasta la **activación**:

1. **Génesis de datos**: creados cuando se registra una venta, un camión emite coordenadas GPS o un cliente toca una pantalla.
2. **Recolección de datos**: ingresados de forma confiable mediante cargas batch o pipelines en streaming en tiempo real.
3. **Procesamiento de datos**: limpiados, deduplicados, validados, enriquecidos y transformados en esquemas útiles.
4. **Almacenamiento de datos**: persistidos en el repositorio adecuado (lago crudo en Cloud Storage, warehouse curado en BigQuery).
5. **Análisis de datos**: consultados mediante SQL, paneles BI, modelos predictivos o agentes de IA para detectar patrones.
6. **Activación de datos**: convertidos en acción operativa concreta (lanzar órdenes automáticas de reposición o enviar cupones personalizados).

Los datos almacenados y analizados en paneles que nadie usa generan gasto en lugar de valor. La **activación** cierra el ciclo.

:::predict Un equipo minorista construye un data lake moderno en la nube con cinco años de recibos POS y envía gráficas PDF semanales, pero los faltantes en tienda siguen iguales. Qué etapa falta?
**Activación de datos.** Recolectar, almacenar e incluso visualizar perspectivas aporta cero retorno operativo hasta que flujos automatizados o procesos humanos claros **actúan** sobre esos hallazgos (por ejemplo, ajustando cantidades de reposición directamente en el sistema de inventario).
:::

## Gobernanza de datos, Knowledge Catalog y apertura

La **gobernanza de datos** reúne políticas, roles asignados, reglas de calidad y controles de acceso para garantizar que los datos sigan siendo precisos, conformes y confiables. Define **quién es dueño de cada conjunto**, **quién puede leerlo o exportarlo**, **qué controles de calidad se ejecutan**, **cuánto tiempo se conserva** y **cómo se cumplen obligaciones de privacidad**. En Google Cloud, **Knowledge Catalog (antes Dataplex Universal Catalog)** centraliza descubrimiento de metadatos, linaje, calidad y gobernanza unificada entre lakes y warehouses.

Igualmente decisiva es la **apertura e interoperabilidad**. Los **silos de datos** aparecen cuando cada departamento encierra información valiosa en herramientas desconectadas que no comparten esquemas. La **dependencia de proveedor (vendor lock-in)** atrapa datos en formatos binarios propietarios cuya exportación resulta costosa. Adoptar formatos abiertos (como Parquet, Apache Iceberg y SQL estándar) permite mover datos con libertad entre motores analíticos, modelos de IA y nubes distintas.

## Resolver el conflicto de "ventas totales" en la cadena de supermercados

```text
Etapa       Implementación en la cadena de tiendas              Plataforma / herramienta
-----------  ----------------------------------------------  ----------------------
Inicio      Escaneo en caja POS, toque en la app, señal GPS del camión Sistemas de tienda, sensores
Recopilación Ingesta de eventos en tiempo real por tienda       Canalización de streaming
Procesamiento Deduplicar recibos, normalizar impuestos/moneda   Trabajos ETL administrados
Almacenamiento JSON/archivos sin procesar -> lake; seleccionados -> almacén Cloud Storage, BigQuery
Análisis    Un panel ejecutivo + pronóstico de demanda           Looker, BigQuery ML
Activación  Reposición automática de pan + cupón personalizado   APIs de inventario y app
Gobernanza  1 responsable de "ventas totales", SLA de calidad, RBAC Knowledge Catalog
```

Los equipos de gobernanza aplican controles automáticos antes de publicar cifras: cero IDs de tienda faltantes, cero recibos duplicados y retraso máximo de ingestión de 15 minutos. Esos mismos controles protegen a los modelos de IA frente a señales distorsionadas.

## Construir cultura de datos y superar silos organizativos

Las plataformas tecnológicas solas nunca corrigen reportes fragmentados. La mayoría de las empresas descubren que **los silos reflejan fronteras del organigrama**, no límites técnicos: marketing resguarda exportaciones, finanzas recalcula ingresos fuera de línea y tiendas conservan hojas privadas. Nombrar **propietarios claros** por dominio (clientes, pedidos, inventario), publicar métricas canónicas dentro de **Knowledge Catalog** y habilitar autoservicio gobernado elimina conciliaciones duplicadas antes de lanzar pilotos de IA. Combine políticas de catálogo con seguimiento automático de linaje para que finanzas y legal rastreen cada KPI hasta su tabla origen. Calendarios claros de retención y caducidad automática de accesos mantienen el almacenamiento eficiente, protegen la privacidad y evitan que copias obsoletas impulsen decisiones inconsistentes.

:::warning No confunda data lakes con warehouses ni gobernanza con seguridad
Un **data lake** acepta formatos crudos y variados a bajo costo para exploración y ML; un **data warehouse** almacena tablas limpias y estructuradas optimizadas para SQL analítico. Y la **gobernanza de datos** abarca mucho más que seguridad de acceso: incluye propiedad de negocio, definiciones compartidas (como "ventas totales"), linaje, calidad y ciclos de retención.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-2.1
Asocie escenarios de negocio a **base de datos vs. warehouse vs. lake**, clasifique datos como **first-, second- o third-party** y **estructurados, semiestructurados o no estructurados**, ordene las **seis etapas de la cadena de suministro de datos** (en especial **activación**), y explique por qué la **gobernanza** (**Knowledge Catalog**) y los **formatos abiertos** eliminan silos y dependencia de proveedor.
:::
