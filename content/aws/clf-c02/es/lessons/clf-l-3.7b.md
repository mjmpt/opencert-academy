---
id: clf-l-3.7b
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: es
title: "Servicios de analítica en AWS: Kinesis, Glue, Athena, Redshift, EMR y AWS Quick"
summary: "La cadena de analítica desde la recogida de datos en streaming hasta el catálogo, las consultas, el almacén de datos y los paneles, y cómo elegir entre Athena, Redshift, EMR y OpenSearch."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon athena, amazon kinesis, aws glue, amazon quick", "Amazon Quick"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SQL", "Amazon S3"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/what-is-glue.html
    title: "What is AWS Glue? (AWS documentation)"
    checked: 2026-12-24
    expect: ["ETL"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams? (AWS documentation)"
    checked: 2026-12-24
    expect: ["real time"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Quick Sight", "business intelligence", "QuickSight APIs"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/athena/get-query-execution.html
    title: "get-query-execution (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["query-execution-id"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lago de datos y canalización de telemetría para la aseguradora
La compañía de seguros almacena seis años de archivos de reclamaciones en CSV y Parquet en Amazon S3 que los gerentes de negocio no pueden consultar sin esperar una semana a los desarrolladores. Al mismo tiempo, 40.000 automóviles asegurados transmiten telemetría de conducción cada pocos segundos y requieren alertas de seguridad en menos de un minuto, y finanzas necesita un panel mensual de costos regionales. Conectar la cadena de analítica de cinco etapas de AWS resuelve tanto el streaming en tiempo real como los informes SQL sin servidor con claridad.
:::

## Cómo fluye la cadena de analítica de AWS desde los eventos sin procesar hasta los paneles

```oca-walkthrough
{
  "id": "clf-l-3-7b-analytics-flow",
  "mode": "flow",
  "platform": "AWS Serverless Analytics & Streaming Pipeline",
  "title": "De la telemetría de vehículos en tiempo real y los lagos de datos S3 a consultas SQL y paneles en AWS Quick Sight",
  "caption": "Kinesis y Data Firehose ingieren flujos en tiempo real hacia S3, AWS Glue cataloga y transforma CSV a Parquet, Amazon Athena ejecuta SQL sin servidor en S3 y AWS Quick Sight presenta paneles ejecutivos.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    { "id": "kin", "role": "Flujo en tiempo real", "label": "Kinesis & Data Firehose" },
    { "id": "s3", "role": "Lago de datos", "label": "Amazon S3" },
    { "id": "glue", "role": "Catálogo y ETL", "label": "AWS Glue" },
    { "id": "ath", "role": "SQL sin servidor", "label": "Amazon Athena" },
    { "id": "qs", "role": "Paneles de BI", "label": "AWS Quick Sight" }
  ],
  "edges": [
    { "from": "kin", "to": "s3", "label": "entregar flujo" },
    { "from": "s3", "to": "glue", "label": "catalogar y convertir Parquet" },
    { "from": "glue", "to": "ath", "label": "tablas de Data Catalog" },
    { "from": "ath", "to": "qs", "label": "informes visuales" }
  ],
  "steps": [
    {
      "label": "1. Recoja y reaccione a flujos en tiempo real (Kinesis + Data Firehose)",
      "note": "Amazon Kinesis Data Streams ingiere lecturas en vivo de 40.000 automóviles para que Lambda detecte frenazos bruscos en segundos, mientras Amazon Data Firehose entrega flujos sin procesar de forma continua en Amazon S3.",
      "activeNodes": ["kin", "s3"],
      "activeEdge": "kin->s3",
      "states": { "kin": "Alertas bajo 1 min", "s3": "Lago bruto guardado" },
      "badge": "Use Kinesis cuando los datos deban procesarse en tiempo real conforme llegan"
    },
    {
      "label": "2. Descubra esquemas y convierta a Parquet (AWS Glue)",
      "note": "Los rastreadores sin servidor de AWS Glue infieren esquemas en Glue Data Catalog, y los trabajos nocturnos de Glue ETL convierten archivos CSV voluminosos en archivos Parquet comprimidos y particionados.",
      "activeNodes": ["s3", "glue"],
      "activeEdge": "s3->glue",
      "states": { "glue": "CSV -> Parquet particionado" },
      "badge": "Parquet y el particionado reducen drásticamente el costo de escaneo SQL posterior"
    },
    {
      "label": "3. Ejecute SQL de pago por consulta directamente en S3 (Amazon Athena)",
      "note": "Amazon Athena ejecuta SQL estándar directamente sobre S3 mediante Glue Data Catalog sin servidores que administrar ni datos que cargar, y factura estrictamente por TB escaneado.",
      "activeNodes": ["glue", "ath"],
      "activeEdge": "glue->ath",
      "states": { "ath": "SQL de pago por consulta" },
      "badge": "Pase a Amazon Redshift cuando el BI concurrente intensivo justifique clústeres"
    },
    {
      "label": "4. Comparta paneles de BI en el navegador (AWS Quick Sight)",
      "note": "AWS Quick Sight se conecta directamente a Athena, Redshift o S3 para que los responsables financieros consulten mapas regionales de costos sin escribir SQL ni acceder a los buckets sin procesar.",
      "activeNodes": ["ath", "qs"],
      "activeEdge": "ath->qs",
      "states": { "qs": "Panel financiero activo" },
      "badge": "Visualice respuestas sin mover datos sin procesar a hojas de cálculo"
    }
  ]
}
```

## Elegir entre los servicios de analítica y consulta de AWS

| Requisito de analítica | Servicio de AWS | Diferenciador clave para el examen |
|---|---|---|
| **Ingesta y procesamiento de flujos en tiempo real** | **Amazon Kinesis Data Streams** / **Amazon Data Firehose** | Alertas en menos de un segundo (Kinesis) y entrega administrada de flujos a S3/Redshift/OpenSearch (Firehose) |
| **ETL sin servidor y catálogo de metadatos Data Catalog** | **AWS Glue** | Los rastreadores infieren esquemas en **Data Catalog**; **ETL** sin servidor transforma CSV -> Parquet |
| **SQL ad hoc sin servidor directamente en S3** | **Amazon Athena** | Cero servidores, cero carga de datos; **pago por consulta (datos escaneados)** |
| **Almacén de datos columnar a escala de petabytes** | **Amazon Redshift** (y Redshift Serverless) | Informes SQL analíticos complejos de alta concurrencia sobre grandes conjuntos estructurados |
| **Big data administrado con Apache Spark / Hadoop** | **Amazon EMR** | Marcos de procesamiento de big data de código abierto (Spark, Hadoop, Hive) |
| **Búsqueda de texto completo y analítica de registros** | **Amazon OpenSearch Service** | Motores de búsqueda y paneles interactivos de registros operativos |
| **Paneles de inteligencia de negocio (BI)** | **AWS Quick Sight** | Paneles sin servidor en navegador y análisis de BI asistido por IA |

```sql
-- Consulta sin servidor en Amazon Athena que lee únicamente la partición Parquet de 2026 en S3
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

:::predict Prevea antes de comprobar: un analista necesita ejecutar diez consultas SQL ad hoc por semana sobre archivos Parquet ya guardados en Amazon S3 sin servidores que administrar, mientras otro equipo ejecuta informes diarios de BI intensivos y concurrentes sobre 50 TB de tablas estructuradas de almacén. Asigne cada equipo al servicio correcto de AWS.
**1. Amazon Athena** para SQL ocasional sin servidor y de pago por consulta directamente sobre S3. **2. Amazon Redshift** para almacenamiento analítico estructurado intensivo y de alta concurrencia.
:::

:::warning Trampas comunes del examen sobre analítica
- **Usar Amazon Athena para alertas de telemetría en menos de un segundo**: Athena consulta objetos guardados en S3; use **Amazon Kinesis Data Streams** para eventos de streaming en tiempo real.
- **Confundir AWS Quick con una base de datos**: **AWS Quick Sight** es un **servicio de visualización y paneles de BI** que se sitúa sobre Athena, Redshift o S3.
- **Omitir Glue ETL y la conversión a Parquet**: escanear archivos CSV sin comprimir en Athena aumenta tanto la latencia como los cargos por TB consultado.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.7 Analítica)
- Asocie los siete servicios con claridad: **Kinesis / Firehose** (streaming en tiempo real), **AWS Glue** (ETL sin servidor y Data Catalog), **Athena** (SQL sin servidor en S3, pago por escaneo), **Redshift** (almacén columnar de petabytes), **EMR** (Spark/Hadoop administrado), **OpenSearch Service** (búsqueda y analítica de registros) y **AWS Quick Sight** (paneles de BI dentro de AWS Quick).
:::


## Inspeccione una ejecución de Athena sin lanzar una consulta

Un analista financiero informa que un informe mensual de Athena escaneó 18 GiB en lugar de los 2 GiB previstos. El operador debe inspeccionar los metadatos de ejecución de la consulta completada antes de modificar una tabla o volver a ejecutar SQL. El ID de ejecución de consulta es un ejemplo ficticio de un registro de entrenamiento. `get-query-execution` lee esa ejecución guardada; no envía ni ejecuta otra consulta, no lee las filas de resultado y no altera la tabla. La cuenta, la Región, los permisos del grupo de trabajo y el ID de consulta siguen importando porque la API solo devuelve ejecuciones visibles para quien llama.

```bash
# Leer metadatos de una consulta de entrenamiento existente y completada. Esto no ejecuta SQL.
aws athena get-query-execution \
  --region us-east-1 \
  --query-execution-id 11111111-2222-3333-4444-555555555555 \
  --query 'QueryExecution.{State:Status.State,ScannedBytes:Statistics.DataScannedInBytes,OutputLocation:ResultConfiguration.OutputLocation,WorkGroup:WorkGroup}' \
  --output json
```

Un fixture de entrenamiento puede devolver `SUCCEEDED`, `19327352832` bytes escaneados (18 GiB) y una ruta de salida bajo un prefijo ficticio `s3://training-results/`. El operador compara los bytes escaneados, no solo el tiempo transcurrido, con la partición y el intervalo de fechas esperados en el ticket. Si el resultado es 2 GiB y la consulta terminó correctamente, registre el resultado del escaneo e investigue si la factura inesperada provino de otra consulta o grupo de trabajo. Si la consulta guardada muestra 18 GiB, revise las particiones de tabla, los filtros y los formatos de archivo antes de aprobar otra ejecución. Este comando es una lectura de metadatos de ejecución. Ni cobra a Athena por volver a escanear la tabla ni demuestra que la consulta original fuera barata cuando se ejecutó. Athena factura las consultas ejecutadas según las tarifas vigentes y la configuración del grupo de trabajo; esta lección no ejecuta ninguna.

## Mantenga diferenciadas las responsabilidades de la cadena de analítica

Kinesis Data Streams acepta registros en streaming que una aplicación puede procesar conforme llegan. Amazon Data Firehose es una ruta de entrega administrada que puede almacenar en búfer y entregar datos en streaming a destinos compatibles. Son opciones complementarias, no nombres intercambiables para una misma operación. En el caso de telemetría de seguros, use una ruta de procesamiento de flujo cuando el requisito sea una reacción rápida de la aplicación, y un servicio de entrega cuando el objetivo principal sea la entrega administrada hacia un destino como un lago de datos en S3. Una consulta nocturna de Athena sobre objetos ya guardados no es una respuesta a eventos en menos de un segundo.

AWS Glue ofrece capacidades de integración de datos y catálogo. Un rastreador puede inferir un esquema y actualizar metadatos del catálogo, mientras que un trabajo ETL puede transformar los datos. Un rastreador no repara automáticamente registros de origen defectuosos ni garantiza que un diseño de particiones sea eficiente. Athena ejecuta SQL sobre fuentes compatibles, habitualmente datos en S3, y factura la ejecución de consultas según los datos escaneados y las reglas de precios. Redshift es un almacén de datos para cargas analíticas repetitivas y necesidades de concurrencia. EMR ejecuta marcos administrados de big data como Spark. OpenSearch Service admite patrones de búsqueda y analítica operativa. El propietario de los datos debe registrar qué sistema es la fuente de verdad, dónde se escriben los resultados de consulta y quién puede leerlos.

El servicio de inteligencia de negocio es **AWS Quick Sight**, que es una función de la plataforma más amplia **AWS Quick**. AWS Quick es el producto marco para capacidades que ahora van más allá de los paneles. Quick Sight sigue siendo la función de analítica y visualización: se conecta a los datos, admite análisis y paneles, y conserva el espacio de nombres establecido `quicksight` en las API e integraciones existentes. Un ticket que pide un panel financiero regional corresponde a AWS Quick Sight. Un ticket que pide la plataforma más amplia AWS Quick no debe responderse como si fuera «solo un servicio de paneles».

Una comprobación de aceptación segura para el piloto del panel consiste en verificar que el informe muestre la cuenta, el mes, la moneda y la dimensión de costo acordados, y que su actualización o fuente de datos coincida con el conjunto de Athena o del almacén previsto. Una comprobación fallida es un panel que carga correctamente pero agrupa todas las regiones juntas o usa un intervalo de fechas obsoleto. El gráfico puede verse correcto mientras sus datos de entrada están equivocados. Conserve el nombre del informe, los filtros, la fuente y la marca de tiempo de actualización para que finanzas pueda reproducir el resultado.

:::predict Un panel mensual es lento y se pide al ingeniero demostrar si una consulta previa de Athena se completó y cuántos datos de origen escaneó. ¿Qué comando es una comprobación de solo lectura y qué operación sí generaría cargos por escaneo de consulta?
Use `aws athena get-query-execution` con el ID de ejecución conocido para inspeccionar el estado guardado y las estadísticas de escaneo. No ejecuta SQL. Enviar o volver a ejecutar una consulta es la operación que procesa datos y puede generar cargos de consulta en Athena. Si los metadatos muestran un escaneo grande, investigue particiones y filtros antes de repetirla.
:::

:::warning No confunda la inspección de metadatos con una prueba de consulta
Una llamada correcta a `get-query-execution` demuestra que quien llama puede inspeccionar ese registro de ejecución. No vuelve a ejecutar SQL, no valida el contenido actual de la tabla ni demuestra que un nuevo informe escaneará el mismo número de bytes. Registre el grupo de trabajo y el ID de ejecución e inspeccione el estado guardado antes de elegir una consulta de prueba independiente.
:::

:::exam-lens Reconocimiento de analítica para el objetivo clf-3.7
Kinesis Data Streams admite ingesta y procesamiento de flujos en tiempo real. Data Firehose entrega registros en streaming a destinos compatibles. Glue cataloga y transforma. Athena es SQL sin servidor habitualmente usado sobre datos en S3. Redshift es un almacén de datos, EMR ejecuta marcos de big data y OpenSearch admite búsqueda y analítica operativa. AWS Quick es la plataforma amplia, mientras que AWS Quick Sight es su función de BI y paneles. Una lectura de metadatos con Athena `GetQueryExecution` inspecciona una ejecución existente y no ejecuta SQL.
:::
