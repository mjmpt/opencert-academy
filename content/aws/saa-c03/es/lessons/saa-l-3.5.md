---
id: saa-l-3.5
exam: saa-c03
lang: es
title: "Ingesta y streaming de datos: Kinesis, Firehose, MSK y patrones de ingesta"
summary: "Seleccione los servicios de streaming e ingesta según la frecuencia, el volumen, el orden y los consumidores, y asegure los puntos de ingesta."
---

## Escenario

Una empresa de contadores inteligentes recoge lecturas de dos millones de dispositivos cada minuto. El equipo de analítica quiere paneles en pocos segundos, una copia de cada registro en S3 para análisis posteriores, y una alerta cuando una lectura esté fuera de rango. El diseño actual escribe cada lectura directamente en una base de datos relacional, que sufre con la carga máxima. Le piden diseñar la capa de ingesta.

## Lo que necesita saber
### Patrones de ingesta

Elija el patrón según la frecuencia y el volumen de los datos, y la rapidez con la que se necesitan:

| Patrón | Frecuencia | Ejemplos | Servicios |
|---|---|---|---|
| Por lotes | Periódica (cada hora, cada día) | Exportaciones de bases de datos, registros, entregas de archivos | DataSync, Transfer Family, subidas a S3, Glue, DMS |
| Microlotes o casi en tiempo real | De segundos a minutos | Flujo de clics hacia un data lake | Data Firehose |
| Streaming (tiempo real) | Continuo, en submilisegundos | Telemetría de IoT, detección de fraude, registros | Kinesis Data Streams, MSK |
| Captura de cambios de datos (CDC) | Continuo | Replicación de bases de datos | DMS, DynamoDB Streams |

Seguridad de la ingesta: autentica a los productores (IAM, Cognito, X.509 para IoT), cifra en tránsito y en reposo con KMS, restringe los endpoints con endpoints de VPC y políticas de recursos, y aplica el mínimo privilegio a productores y consumidores.

### Amazon Kinesis Data Streams

Kinesis Data Streams ingiere y almacena registros ordenados para poder reproducirlos. Un flujo se compone de **shards** (en modo aprovisionado); cada shard acepta hasta 1 MB por segundo o 1.000 registros por segundo para escritura, y admite hasta 2 MB por segundo para lectura. El modo bajo demanda escala los shards automáticamente. La **clave de partición** decide el shard, y los registros con la misma clave se mantienen en orden. La retención es de 24 horas por defecto y puede ampliarse hasta 365 días. Los consumidores leen con la Kinesis Client Library, con asignaciones de origen de eventos de Lambda, o con el **fan-out mejorado**, que da a cada consumidor un rendimiento de lectura dedicado. Úselo cuando necesite procesamiento en tiempo real, reproducción, varios consumidores independientes y lógica personalizada.

### Amazon Data Firehose

Firehose (antes Kinesis Data Firehose) es un servicio de entrega totalmente gestionado. Almacena en búfer los datos entrantes por tamaño o por tiempo, opcionalmente los transforma con Lambda, convierte formatos (de JSON a Parquet u ORC), los comprime y los entrega a S3, Redshift, OpenSearch Service, Splunk, tablas de Apache Iceberg y endpoints HTTP. No hay shards que gestionar, y la entrega es casi en tiempo real con un búfer de segundos a minutos. Úselo para llevar los datos de streaming a un data lake. No ofrece reproducción ni consumidores personalizados.

### Amazon Managed Streaming for Apache Kafka

Amazon MSK ejecuta clústeres de Apache Kafka (aprovisionados o sin servidor). Elíjalo cuando ya use las API, los conectores y las herramientas de Kafka, o cuando necesite un número muy alto de temas y grupos de consumidores con la semántica de Kafka. MSK Connect ejecuta conectores de Kafka Connect. Kinesis es más sencillo de operar, MSK aporta compatibilidad.

### Amazon Managed Service for Apache Flink

Flink procesa flujos con SQL, o con Java y Python, para calcular agregaciones por ventanas, combinaciones y detección de anomalías. Lee de Kinesis o de MSK y escribe en S3, Kinesis, OpenSearch o bases de datos.

### Comparación de los servicios

| Requisito | Elección |
|---|---|
| Procesamiento personalizado en tiempo real, reproducción, varios consumidores | Kinesis Data Streams |
| Cargar datos de streaming en S3 o Redshift sin código | Data Firehose |
| Aplicaciones Kafka existentes | Amazon MSK |
| Analítica por ventanas sobre flujos | Managed Service for Apache Flink |
| Cola de trabajo desacoplada, sin orden entre consumidores | SQS |
| Dispositivos IoT con soporte de protocolos y reglas | AWS IoT Core |

### Dimensionado y capacidad

Estime el rendimiento: registros por segundo por el tamaño del registro. Para la flota de contadores, 2 millones de dispositivos que envían una lectura de 500 bytes cada minuto son unos 33.333 registros por segundo y unos 16,7 MB por segundo. Con shards aprovisionados de 1 MB por segundo cada uno, necesite al menos 17 shards, con margen para los picos y para claves de partición desiguales. El modo bajo demanda lo gestiona sin planificación, a un precio unitario mayor. Use los identificadores de dispositivo como claves de partición (alta cardinalidad) para evitar shards calientes. Vigile `WriteProvisionedThroughputExceeded` y `GetRecords.IteratorAgeMilliseconds` para detectar retrasos.

## Cómo funciona en la práctica

Diseño para la empresa de contadores:

1. Los dispositivos publican a través de AWS IoT Core. Una regla de IoT escribe cada lectura en un flujo de datos de Kinesis (modo bajo demanda), con la clave de partición en el ID del dispositivo.
2. Un consumidor Lambda (o una aplicación Flink) evalúa los umbrales y publica alertas en SNS.
3. Data Firehose lee del mismo flujo (como consumidor) y entrega archivos Parquet en S3, particionados por fecha, con un búfer de 5 minutos.
4. Un panel lee los agregados que Flink escribe en OpenSearch Service o en DynamoDB.
5. Todos los productores y consumidores usan roles de IAM con el mínimo privilegio. El flujo se cifra con una clave KMS administrada por el cliente. Los endpoints de interfaz de VPC mantienen privado el tráfico de los consumidores.

```bash
aws kinesis create-stream --stream-name meter-readings --stream-mode-details StreamMode=ON_DEMAND
aws kinesis put-record --stream-name meter-readings --partition-key device-4417 --data "$(echo -n '{"kwh":1.82}' | base64)"
```

Resumen de la configuración del flujo de entrega de Firehose: origen el flujo de Kinesis, conversión del formato del registro a Parquet usando el esquema de una tabla de Glue, prefijo de destino en S3 `readings/year=!{timestamp:yyyy}/month=!{timestamp:MM}/`, búfer de 128 MB o 300 segundos, compresión Snappy.

Al elegir un servicio de ingesta, estime también el coste con el volumen previsto: Kinesis Data Streams cobra por shard o por rendimiento bajo demanda, Firehose por datos ingeridos y procesados, y MSK por instancia de broker y almacenamiento. Una pequeña prueba de concepto con datos realistas da cifras mejores que las suposiciones.

## Errores comunes

- **Escribir cada evento directamente en una base de datos.** Usa un flujo o una cola para absorber los picos.
- **Claves de partición pobres.** Las claves de baja cardinalidad crean shards calientes y limitaciones.
- **Usar Firehose cuando necesita reproducción o consumidores personalizados.** Use Data Streams.
- **Dimensionar por debajo los shards aprovisionados.** Tenga en cuenta los picos y las claves desiguales, o use el modo bajo demanda.
- **Ignorar el retraso de los consumidores.** Vigila la antigüedad del iterador. Un consumidor lento pierde datos cuando caduca la retención.
- **Dejar abiertos los endpoints de ingesta.** Exige autenticación y cifrado.

## Enfoque del examen

- Elija Kinesis Data Streams, Firehose, MSK o SQS para la ingesta según la latencia, la reproducción y los consumidores.
- Dimensione los flujos a partir del rendimiento y elija una buena clave de partición.
- Elija el patrón de ingesta: por lotes, microlotes o streaming.
- Asegure la ingesta con IAM, KMS y endpoints de VPC.
- Diseñe una arquitectura de streaming que lleve los datos a un data lake y permita alertas en tiempo real.

## Resumen

- Elija el patrón de ingesta según la frecuencia y el volumen.
- Kinesis Data Streams almacena registros ordenados para reproducirlos con varios consumidores.
- Firehose entrega datos de streaming a S3, Redshift y otros destinos con transformación y conversión de formato.
- MSK ofrece Kafka gestionado. Flink procesa flujos.
- Dimensione los shards según los registros por segundo y el tamaño del registro, y use claves de alta cardinalidad.
- Asegure los productores, los consumidores y los endpoints.
