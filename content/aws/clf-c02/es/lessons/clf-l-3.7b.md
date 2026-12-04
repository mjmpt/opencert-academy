---
id: clf-l-3.7b
exam: clf-c02
lang: es
title: "Servicios de analítica en AWS: Kinesis, Glue, Athena, Redshift, EMR y Amazon Quick"
summary: "La cadena de analítica desde la recogida de datos en streaming hasta el catálogo, las consultas, el almacén de datos y los paneles, y cómo elegir entre Athena, Redshift, EMR y OpenSearch."
---

## Escenario

La misma compañía de seguros tiene años de datos de siniestros almacenados como archivos CSV y Parquet en Amazon S3. Nadie fuera del equipo de desarrollo puede consultarlos, así que los gerentes esperan una semana por cada informe. El equipo de telemática también recoge datos de conducción de los dispositivos de 40.000 coches asegurados, aproximadamente una lectura por coche cada pocos segundos, y quiere detectar una conducción peligrosa en menos de un minuto. El equipo financiero quiere un panel mensual del costo de los siniestros por región. El responsable de analítica recibe un ticket: "Haga que los datos de S3 se puedan consultar con SQL, procese los datos de los coches en tiempo real y dé a finanzas un panel, sin comprar un centro de datos".

## Lo que necesita saber
### La cadena de analítica

La mayoría de los diseños de analítica siguen los mismos pasos. Cada servicio de AWS cubre uno o dos de ellos.

| Paso | Pregunta | Servicios |
|---|---|---|
| **Recoger** | ¿Cómo llegan los datos, por lotes o como flujo continuo? | Amazon Kinesis, Amazon Data Firehose, AWS DataSync |
| **Almacenar** | ¿Dónde viven? | Amazon S3 (lago de datos), Amazon Redshift |
| **Catalogar y transformar** | ¿Qué hay en los datos y cómo los limpiamos? | AWS Glue |
| **Consultar y procesar** | ¿Cómo les hacemos preguntas? | Amazon Athena, Amazon Redshift, Amazon EMR, Amazon OpenSearch Service |
| **Visualizar** | ¿Cómo ve la gente las respuestas? | Amazon Quick |

### Amazon Kinesis

**Amazon Kinesis Data Streams** recoge y procesa en tiempo real grandes flujos de registros de datos. Los productores, como los dispositivos de los coches, escriben registros en un flujo. Los consumidores, como una función de Lambda o una aplicación de analítica, los leen y actúan sobre ellos en segundos. **Amazon Data Firehose** (antes Kinesis Data Firehose) carga datos en streaming en destinos como S3, Redshift u OpenSearch con poca configuración. Use Kinesis cuando los datos deben tratarse al llegar, no horas después.

### AWS Glue

**AWS Glue** es un servicio de integración de datos sin servidor. Sus partes:

- Los **rastreadores (crawlers)** analizan los datos de S3 y de otros almacenes, e infieren el esquema.
- El **AWS Glue Data Catalog** guarda las definiciones de tablas para que otros servicios, como Athena y Redshift, sepan qué contienen los archivos.
- Los **trabajos ETL** extraen, transforman y cargan datos, por ejemplo convirtiendo CSV a Parquet o uniendo dos fuentes.

Glue suele ser el primer paso que hace utilizable un lago de datos.

### Amazon Athena

**Amazon Athena** es un servicio de consultas interactivas sin servidor que ejecuta SQL estándar directamente sobre los datos de Amazon S3. No hay nada que cargar ni servidores que administrar. Paga por los datos que escanea cada consulta, así que los formatos columnares comprimidos, como Parquet, y los datos particionados reducen el costo. Athena encaja con preguntas ad hoc sobre un lago de datos.

### Amazon Redshift

**Amazon Redshift** es un almacén de datos administrado a escala de petabytes. Almacena los datos en formato columnar optimizado para consultas analíticas complejas sobre grandes conjuntos de datos, y muchos usuarios pueden ejecutar informes a la vez. **Redshift Serverless** elimina la necesidad de dimensionar clústeres. Elija Redshift para informes frecuentes y complejos sobre datos estructurados donde el rendimiento importa.

### Amazon EMR y Amazon OpenSearch Service

- **Amazon EMR** ejecuta frameworks de big data como Apache Spark y Apache Hadoop como servicio administrado, para procesamiento a gran escala y preparación de datos para aprendizaje automático.
- **Amazon OpenSearch Service** ofrece búsqueda y analítica de registros, y se usa a menudo para registros de aplicaciones y búsqueda de texto completo.

### Amazon Quick

**Amazon Quick** (antes Amazon QuickSight) ofrece paneles de inteligencia de negocio y análisis con IA. Los usuarios se conectan a fuentes como Athena, Redshift o S3, crean gráficos y comparten los paneles en el navegador. Es la forma en que finanzas ve el costo de los siniestros sin escribir SQL.

### Elegir un servicio de consulta

| Necesidad | Elige | Por qué |
|---|---|---|
| SQL ocasional sobre archivos de S3 | Athena | Sin servidor, pago por consulta, sin cargar datos |
| Informes frecuentes y complejos sobre grandes datos estructurados | Redshift | Almacén de datos diseñado para rendimiento analítico |
| Procesamiento personalizado con Spark o Hadoop | EMR | Frameworks de código abierto administrados |
| Búsqueda y analítica de registros | OpenSearch Service | Búsqueda de texto completo y paneles de registros |
| Reaccionar a los datos en segundos | Kinesis Data Streams | Streaming en tiempo real |

## Cómo funciona en la práctica

El responsable de analítica dibuja el diseño.

```text
Ruta por lotes (archivos de siniestros)
  Bucket de S3 claims-lake/raw/     CSV y Parquet, 6 años
  Rastreador de Glue                crea tablas en el Data Catalog
  Trabajo ETL de Glue (nocturno)    CSV a Parquet, particionado por año/mes
  Athena                            SQL para analistas y gerentes
  Amazon Quick                      panel de finanzas, actualizado a diario

Ruta de streaming (telemática de coches)
  Dispositivos                      escriben lecturas en Kinesis Data Streams
  Consumidor Lambda                 marca frenadas bruscas en segundos
  Amazon Data Firehose              entrega todas las lecturas a S3 para el historial
```

### Primera consulta en Athena

Después de que se ejecute el rastreador, la tabla `claims` aparece en el Data Catalog. Un analista abre la consola de Athena y ejecuta:

```text
SELECT region, count(*) AS claims, sum(amount) AS total_cost
FROM claims
WHERE year = 2026
GROUP BY region
ORDER BY total_cost DESC;
```

Athena lee solo la partición de 2026, así que la consulta escanea una pequeña parte de los datos y cuesta poco. Los gerentes ahora obtienen respuestas el mismo día.

### Por qué no Redshift desde el primer día

Redshift serviría bien los informes diarios pesados de muchos usuarios. Hoy la compañía ejecuta unas pocas docenas de consultas al día, así que el modelo de pago por consulta de Athena es más barato y no requiere planificar capacidad. El responsable anota un disparador para revisarlo: si el volumen o la complejidad de las consultas crecen lo suficiente como para que el rendimiento sufra, se cargan los datos curados en Redshift Serverless.

### El panel de finanzas

En Amazon Quick, el analista financiero se conecta a Athena como fuente de datos, elige la tabla curada de siniestros y construye un mapa del costo por región y una línea de tendencia mensual. El panel se comparte con los gerentes de finanzas, que lo ven en el navegador sin acceso a los datos sin procesar.

## Errores comunes

- **Usar Redshift para unas pocas consultas ad hoc sobre archivos de S3.** Athena es más sencillo y más barato para eso.
- **Usar Athena para alertas en tiempo real.** Athena consulta datos almacenados; Kinesis procesa los flujos a medida que llegan.
- **Olvidar el Data Catalog.** Athena necesita definiciones de tablas, que crean los rastreadores de Glue.
- **Escanear CSV sin procesar cada vez.** Convierta a Parquet y particione para reducir el costo y el tiempo de las consultas.
- **Confundir Amazon Quick con una base de datos.** Visualiza datos de sus fuentes; no reemplaza al almacén de datos.

## Enfoque del examen

- Relacionar una necesidad con Kinesis, Glue, Athena, Redshift, EMR, OpenSearch Service o Amazon Quick.
- Saber que Athena ejecuta SQL directamente sobre datos de S3 y cobra por consulta.
- Reconocer Glue como el servicio sin servidor de ETL y de catálogo de datos.
- Distinguir el streaming en tiempo real (Kinesis) de la analítica por lotes (Athena, Redshift).
- Identificar Amazon Quick, antes QuickSight, como el servicio de inteligencia de negocio y paneles.

## Resumen

- La analítica en AWS sigue los pasos de recoger, almacenar, catalogar, consultar y visualizar.
- Kinesis recoge y procesa datos en streaming en tiempo real; Firehose entrega los flujos al almacenamiento.
- Glue rastrea, cataloga y transforma datos; Athena consulta S3 con SQL sin cargar datos.
- Redshift es el almacén de datos para informes analíticos pesados; EMR ejecuta Spark y Hadoop.
- Amazon Quick convierte los resultados de las consultas en paneles compartidos.
