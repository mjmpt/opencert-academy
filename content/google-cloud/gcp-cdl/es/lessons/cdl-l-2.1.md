---
id: cdl-l-2.1
exam: gcp-cdl
lang: es
title: "El papel de los datos: bases de datos, data warehouses, data lakes, tipos de datos, la cadena de suministro de datos y gobernanza"
summary: "Por qué importan los datos, en qué se diferencian las bases de datos, los data warehouses y los data lakes, qué tipos de datos existen, cómo pasan los datos de la creación a la acción y por qué la gobernanza y la apertura evitan los silos."
---

## Escenario

Una cadena de supermercados con 300 tiendas tiene datos por todas partes. Los sistemas de punto de venta guardan las ventas en una base de datos. La app de fidelización guarda los perfiles de clientes en otra. Marketing compra datos del clima y datos demográficos a proveedores externos. Los camiones de reparto envían señales de GPS. Cada equipo tiene su propia hoja de cálculo de "ventas totales", y los números no coinciden. El nuevo director de datos abre un ticket de proyecto: "Construir una vista única y confiable del negocio para pronosticar la demanda y entrenar modelos de IA."

Este objetivo trata de por qué los datos tienen valor y de cómo una organización los organiza, mueve y gobierna.

## Lo que necesita saber
### Por qué los datos tienen valor

La guía del examen da cuatro razones. Los datos permiten:

- **Generar información de negocio en tiempo real**, como ver qué tiendas se están quedando sin pan en este momento.
- **Identificar tendencias**, como el aumento de la demanda de productos de origen vegetal.
- **Orientar decisiones estratégicas**, como dónde abrir la próxima tienda.
- **Alimentar la IA**, porque los modelos de machine learning aprenden de los datos. Datos malos o dispersos significan modelos malos.

### Bases de datos, data warehouses y data lakes

Estos tres almacenes tienen propósitos distintos.

- Una **base de datos** (operativa o transaccional) guarda datos actuales de una aplicación y maneja muchas lecturas y escrituras pequeñas. El sistema de punto de venta registra cada venta en una base de datos.
- Un **data warehouse** guarda datos limpios y estructurados de muchas fuentes, organizados para análisis e informes. Responde preguntas como "ventas por región por semana durante tres años". BigQuery es el data warehouse de Google Cloud.
- Un **data lake** guarda grandes cantidades de datos sin procesar en su formato nativo, estructurados o no, a bajo costo. Los científicos de datos los exploran y eligen qué refinar. En Google Cloud, los data lakes suelen estar en Cloud Storage.

| Almacén | Guarda | Optimizado para | Usuario típico |
|---|---|---|---|
| Base de datos | Registros actuales y estructurados | Transacciones rápidas para una app | Aplicación |
| Data warehouse | Historial limpio y estructurado | Análisis, informes, paneles | Analista, usuario de BI |
| Data lake | Datos sin procesar de cualquier tipo | Almacenamiento barato, exploración, ML | Ingeniero de datos, científico de datos |

Muchas organizaciones combinan hoy las ideas de lake y warehouse en un "lakehouse", donde una plataforma consulta tanto datos sin procesar como curados.

### Tipos de datos

**Por origen:**

- **Datos de primera parte (first-party)**: recopilados directamente por la organización de sus propios clientes y sistemas. Actividad en la app de fidelización y registros de ventas.
- **Datos de segunda parte (second-party)**: datos de primera parte de otra organización, compartidos directamente con usted mediante un acuerdo. Un proveedor que comparte sus datos de entregas.
- **Datos de terceros (third-party)**: recopilados por una parte externa que no es la recolectora original, y vendidos o compartidos ampliamente. Datos demográficos comprados.

**Por estructura:**

- **Estructurados**: caben en filas y columnas con un esquema fijo. Transacciones de venta.
- **Semiestructurados**: tienen cierta organización, como etiquetas o claves, pero no un esquema de tabla fijo. JSON de la app de fidelización, archivos de registro.
- **No estructurados**: sin modelo predefinido. Imágenes, audio, video, texto libre como las reseñas de clientes.

La mayor parte de los datos de una organización típica es no estructurada, y es la IA la que los vuelve útiles a escala.

### La cadena de suministro de datos

La guía describe los datos pasando por etapas:

1. **Génesis de los datos**: el dato se crea, por una venta, un sensor o una acción del cliente.
2. **Recopilación**: se captura y se trae, por ejemplo transmitido desde las tiendas.
3. **Procesamiento**: se limpia, se transforma y se combina.
4. **Almacenamiento**: se guarda en el almacén adecuado, como un lake o un warehouse.
5. **Análisis**: personas y modelos lo consultan para obtener información.
6. **Activación**: la información impulsa una acción, como un pedido automático de reposición o una oferta personalizada en la app.

La activación es donde aparece el valor. Los datos que se guardan y analizan pero nunca generan una acción son un costo, no un activo.

### Gobernanza de datos

La **gobernanza de datos** es el conjunto de políticas, roles y procesos que hacen que los datos sean confiables, seguros y se usen correctamente. Cubre quién es dueño de cada conjunto de datos, quién puede acceder a él, cómo se mide la calidad, cuánto tiempo se conservan los datos y cómo se cumplen las reglas de privacidad. Una buena gobernanza es lo que permite a la cadena tener por fin una sola definición de "ventas totales". En Google Cloud, Dataplex Universal Catalog ayuda a descubrir, catalogar y gobernar datos entre lakes y warehouses.

### Apertura e interoperabilidad

Los **silos** de datos se forman cuando cada equipo guarda datos en su propia herramienta, que no se comunica con las demás. La **dependencia de un proveedor (vendor lock-in)** ocurre cuando los datos quedan en un formato propietario costoso de mover. Los formatos abiertos y las plataformas interoperables, como los formatos de tabla abiertos y el SQL estándar, permiten que los datos fluyan entre herramientas y nubes. Eso elimina los silos y mantiene abiertas las opciones futuras.

## Cómo funciona en la práctica

El director de datos ubica los datos de la cadena en la cadena de suministro.

```text
Stage        Grocery example                       Store / tool
Genesis      sale at till, app tap, truck GPS ping  POS, app, sensors
Collection   events streamed every few seconds      streaming ingestion
Processing   remove duplicates, convert currencies  pipeline jobs
Storage      raw events -> data lake (Cloud Storage)
             curated sales -> data warehouse (BigQuery)
Analysis     dashboards, demand forecast model      BI tool, ML
Activation   auto reorder bread; app coupon         store systems, app
Governance   owner per dataset, access by role, quality checks, retention
```

### Resolver el problema de las "ventas totales"

El equipo acuerda un único dueño para el conjunto de datos de ventas y una única definición. Las ventas curadas llegan al warehouse. El panel de cada equipo lee esa única tabla. Las hojas de cálculo dejan de ser la fuente de verdad.

### Medir la calidad

El grupo de gobernanza publica controles de calidad: ningún ID de tienda faltante, ningún recibo duplicado, datos con no más de quince minutos de antigüedad. Estos controles importan aún más cuando los modelos de IA se entrenan con los datos, porque los modelos repiten los errores de los que aprenden.

## Errores comunes

- **Llamar warehouse a un data lake.** Un lake guarda datos sin procesar de cualquier tipo; un warehouse guarda datos estructurados y limpios para análisis.
- **Confundir datos de segunda parte con datos de terceros.** Los de segunda parte los comparte directamente la organización que los recopiló; los de terceros vienen de un agregador externo.
- **Detenerse antes de la activación.** La información sobre la que nadie actúa no aporta valor.
- **Tratar la gobernanza solo como seguridad.** También cubre propiedad, calidad, definiciones y retención.
- **Elegir formatos cerrados por comodidad.** Crea silos y dependencia que cuestan más después.

## Enfoque del examen

- Explicar por qué los datos tienen valor: información, tendencias, decisiones e IA.
- Diferenciar bases de datos, data warehouses y data lakes por propósito y usuario.
- Clasificar los datos como de primera parte, segunda parte o terceros, y como estructurados, semiestructurados o no estructurados.
- Ordenar las etapas de la cadena de suministro de datos y explicar la activación.
- Explicar por qué la gobernanza y la apertura evitan silos y dependencia.

## Resumen

- Los datos impulsan información, detección de tendencias, estrategia e IA.
- Base de datos: datos actuales de la app. Warehouse: analítica curada. Lake: datos sin procesar de cualquier tipo.
- Los datos provienen de primera, segunda o tercera parte y pueden ser estructurados, semiestructurados o no estructurados.
- La cadena de suministro va de la génesis a la activación.
- La gobernanza hace confiables los datos; la apertura evita silos y dependencia.
