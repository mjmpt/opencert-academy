---
id: cdl-l-2.3
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.3]
lang: es
title: "Analítica inteligente y streaming: Looker, BigQuery, Pub/Sub, Dataflow y Managed Service for Apache Spark"
summary: "Cómo Looker lleva datos gobernados a todos los equipos, por qué importa la analítica de streaming en tiempo real y qué productos de Google Cloud construyen pipelines de datos modernos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/looker/docs/intro
    title: "Looker documentation introduction (Google Cloud)"
    checked: 2026-11-24
    expect: ["Looker", "LookML"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "What is Pub/Sub? (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Pub/Sub", "asynchronous"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Apache Beam", "streaming"]
  - url: https://cloud.google.com/dataproc/docs/concepts/overview
    title: "Managed Service for Apache Spark on clusters overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["managed service for apache spark"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retraso en precios dinámicos y tres semanas de cola en BI
Una empresa de transporte compartido enfrenta reclamos los viernes por la noche: los conductores persiguen zonas de tarifa dinámica que ya desaparecieron porque los paneles de demanda se reconstruyen una sola vez durante la madrugada con datos del día anterior. Mientras tanto, los gerentes de ciudad saturan al equipo de datos con pedidos manuales de hojas de cálculo, acumulando tres semanas de retraso. El director de operaciones exige resolver ambos problemas: "Entreguen inteligencia de demanda en vivo en minutos y permitan que los gerentes respondan sus propias preguntas sin romper la coherencia métrica".
:::

## Looker y analítica de autoservicio gobernada

**Looker** es la plataforma moderna de inteligencia de negocios (BI) de Google Cloud. Su base diferenciadora es una **capa semántica** centralizada definida en **LookML**. Los ingenieros de datos declaran las definiciones canónicas de negocio una sola vez (por ejemplo, fórmulas exactas de "pasajero activo", "viaje completado" o "ingreso neto"), y Looker genera SQL consistente de manera dinámica sobre datos vivos.

Esto **democratiza los datos** con seguridad: los gerentes no técnicos exploran dimensiones, filtran ciudades y programan alertas sin escribir SQL ni enviar correos a analistas, viendo siempre cifras idénticas porque cada gráfico consulta el mismo modelo LookML gobernado. Conectado directamente a **BigQuery**, Looker consulta tablas frescas en su lugar en vez de dispersar extractos CSV obsoletos, habilitando paneles en tiempo real, autoservicio gobernado e integración en flujos de trabajo (alertas, reportes programados y analítica embebida).

## Analítica en streaming frente a procesamiento por lotes

El **procesamiento por lotes (batch)** acumula transacciones y las transforma periódicamente (por hora o por noche), ideal para cierres contables mensuales, nóminas y reentrenamientos programados de ML. La **analítica en streaming** procesa eventos de manera continua en el instante en que ocurren, esencial cuando el valor de una decisión caduca rápido: precios dinámicos, detección de fraude con tarjetas antes de liquidar, mantenimiento predictivo con sensores y personalización dentro de la app mientras el cliente navega.

| Producto del pipeline | Responsabilidad central | Cuándo elegirlo |
|---|---|---|
| **Pub/Sub** | Ingestión y mensajería asíncrona escalable de eventos | Desacoplar muchos productores de consumidores posteriores |
| **Dataflow** | Procesamiento administrado y autoescalable **Apache Beam** (stream y batch) | Transformaciones unificadas sin operar clústeres |
| **Managed Service for Apache Spark** | Ecosistema administrado Apache Spark y Hadoop (antes Dataproc) | Migrar código Spark existente o conservar habilidades Spark |
| **BigQuery** | Data warehouse empresarial serverless | Almacenar y consultar datos frescos masivos con SQL |
| **Looker** | Capa semántica BI gobernada, paneles y alertas | Autoservicio con definiciones compartidas consistentes |

```oca-walkthrough
{
  "id": "cdl-2-3-streaming-pipeline-flow",
  "mode": "flow",
  "title": "Pipeline de analítica en tiempo real para transporte compartido",
  "caption": "Siga los eventos de viaje desde las apps móviles por la ingestión asíncrona, transformación streaming, warehouse serverless y BI gobernado.",
  "trademark": "Pipeline ilustrativo de analítica inteligente en Google Cloud. Google Cloud, Pub/Sub, Dataflow, BigQuery y Looker son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "nodes": [
    { "id": "pubsub", "label": "Pub/Sub (Ingesta)" },
    { "id": "dataflow", "label": "Dataflow (Transforma)" },
    { "id": "bq", "label": "BigQuery (Analiza)" },
    { "id": "looker", "label": "Looker (Activa BI)" }
  ],
  "steps": [
    {
      "label": "1. Captura asíncrona de eventos",
      "note": "Las apps de pasajeros y conductores publican eventos trip_requested y GPS en un tema de Pub/Sub. Nunca se bloquean esperando analítica.",
      "activeNodes": ["pubsub"],
      "badge": "Decoupled"
    },
    {
      "label": "2. Procesamiento streaming por ventanas",
      "note": "Dataflow (Apache Beam) filtra eventos inválidos, mapea coordenadas a distritos y agrega ventanas de oferta y demanda de 1 minuto automáticamente.",
      "activeNodes": ["pubsub", "dataflow"],
      "activeEdge": "pubsub->dataflow",
      "badge": "Autoscaling"
    },
    {
      "label": "3. Carga continua al warehouse",
      "note": "Los agregados limpios de 1 minuto fluyen directo a tablas de BigQuery listos para consulta SQL junto con el histórico de viajes.",
      "activeNodes": ["dataflow", "bq"],
      "activeEdge": "dataflow->bq",
      "badge": "Fresh data"
    },
    {
      "label": "4. BI de autoservicio y alertas",
      "note": "Looker consulta BigQuery directamente con métricas LookML. Los paneles de ciudad se refrescan en vivo y alertan cuando la razón de demanda supera 2.0.",
      "activeNodes": ["bq", "looker"],
      "activeEdge": "bq->looker",
      "badge": "LookML"
    }
  ]
}
```

## Conservar inversiones Spark, portabilidad Apache Beam y control de costos

No todo trabajo de analítica requiere reescribirse sobre Apache Beam. Cuando la empresa hereda además un job semanal maduro de Apache Spark para calificar conductores, migrarlo directamente a **Managed Service for Apache Spark** conserva habilidades del equipo y librerías open source mientras delega aprovisionamiento, escalado y mantenimiento del clúster a Google Cloud.

Al mismo tiempo, elegir **Dataflow** construido sobre **Apache Beam** open source aporta una ventaja clave de portabilidad: los equipos aprenden un solo modelo de programación que resuelve **tanto procesamiento por lotes como streaming** con el mismo código, evitando pipelines duplicados que discrepan en redondeos o zonas horarias. El manejo automático de **ventanas** agrupa eventos entrantes en intervalos de uno, cinco o sesenta minutos incluso cuando los teléfonos pierden señal temporalmente y entregan **datos tardíos** minutos después.

## Quién opera cada capa en un equipo moderno de analítica

La propiedad clara mantiene productivas las plataformas en tiempo real mucho después del lanzamiento:

- **Ingenieros de datos**: operan temas de Pub/Sub, trabajos Dataflow y cargas Spark administradas.
- **Ingenieros de analítica**: redactan y versionan en Git las definiciones canónicas de **LookML**.
- **Analistas y gerentes de ciudad**: exploran paneles gobernados, filtran dimensiones y configuran alertas operativas.
- **Ejecutivos**: revisan los mismos KPIs curados durante sus comités semanales sin conciliaciones manuales.

## Monitorear costos, frescura y conectar con flujos operativos

Como los pipelines en tiempo real corren de forma continua las veinticuatro horas, configure alertas en **Cloud Monitoring** sobre antigüedad de cola en Pub/Sub, topes de autoescalado en Dataflow y consumo de slots o bytes en BigQuery para que una tormenta de reintentos no dispare la factura en silencio. Ajuste la frescura al valor real de negocio: subsegundos para fraude; microlotes horarios para resúmenes ejecutivos. Documente **contratos de datos** (campos JSON, tipos, valores nulos) entre apps productoras y pipelines antes de publicar cambios móviles.

El verdadero retorno surge cuando **Looker** conecta directamente tablas vivas de **BigQuery** con flujos operativos: alertas en chat, webhooks de ajuste de precios y reportes móviles programados cada lunes. Combine **dead-letter topics** en Pub/Sub con reintentos en Dataflow para aislar mensajes malformados sin detener jamás el flujo saludable de viajes. Defina además **SLAs de pipeline** claros (por ejemplo, 1 minuto para tarifas dinámicas y 24 horas para cierres mensuales) y pruebe recuperaciones trimestralmente para mantener la analítica confiable durante campañas pico.

:::predict Un líder de producto pregunta si conviene guardar coordenadas crudas solo en BigQuery o pasarlas primero por Pub/Sub y Dataflow. Por qué es mejor Pub/Sub más Dataflow?
**Pub/Sub desacopla a los productores frente a picos repentinos** para que las apps móviles no pierdan solicitudes durante eventos masivos, y **Dataflow** valida, enriquece y agrega los eventos en vuelo antes de escribir resúmenes limpios de un minuto en **BigQuery**.
:::

:::warning Evite extractos duplicados o confundir Pub/Sub con procesamiento
**Pub/Sub** transporta y almacena temporalmente mensajes de forma confiable; **no** une, agrupa ni limpia esquemas (esa función pertenece a **Dataflow**). Exportar BigQuery a decenas de hojas locales reintroduce cifras contradictorias entre áreas.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-2.3
Explique cómo **Looker** y **LookML** democratizan datos gobernados sin divergencia métrica. Contraste **batch vs. streaming**, y asocie **Pub/Sub** (mensajería/ingesta), **Dataflow** (Apache Beam streaming y batch), **Managed Service for Apache Spark** (cargas Spark/Hadoop existentes), **BigQuery** (warehouse) y **Looker** (BI) a sus funciones exactas.
:::
