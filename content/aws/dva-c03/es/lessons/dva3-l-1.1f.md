---
id: dva3-l-1.1f
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: Datos en streaming con Amazon Kinesis Data Streams
summary: Fragmentos, claves de partición, productores y consumidores, limitación de tráfico y fragmentos calientes, y en qué se diferencian los flujos de las colas.
sources:
- url: https://docs.aws.amazon.com/streams/latest/dev/key-concepts.html
  title: Amazon Kinesis Data Streams terminology and concepts
  checked: 2026-12-13
  expect:
  - shard
  - partition key
  - sequence number
- url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
  title: Quotas and limits (Amazon Kinesis Data Streams)
  checked: 2026-12-13
  expect:
  - 1 mb
  - 2 mb
  - 1,000 records
- url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
  title: What is Amazon Kinesis Data Streams?
  checked: 2026-12-13
  expect:
  - kinesis data streams
---

:::brief Un pico de clics satura una sola shard de Kinesis
Una empresa de seguimiento de flotas recibe una posición GPS cada pocos segundos de 20,000 camiones. El panel debe mostrar las posiciones con un retraso de unos segundos, el trabajo de facturación necesita los mismos datos una hora después, y el detector de anomalías quiere volver a procesar los datos de ayer después de corregir un error. Una cola entregaría cada mensaje a un solo consumidor y lo borraría. El equipo necesita un flujo: registros ordenados que varios consumidores puedan leer de forma independiente y reproducir. Usará Amazon Kinesis Data Streams.
:::

## Modelar shards, claves de partición, retención y orden en Kinesis

### Flujo, fragmento y registro

Amazon Kinesis Data Streams es un servicio administrado para ingerir y procesar registros de datos en tiempo real en orden. Los términos básicos:

- **Registro de datos**: la unidad de datos, formada por una **clave de partición**, un **número de secuencia** y un bloque de datos.
- **Flujo**: un conjunto de fragmentos.
- **Fragmento**: una secuencia de registros identificada de forma única y la unidad de capacidad. Un flujo es tan rápido como los fragmentos que tiene.
- **Clave de partición**: una cadena que elige al escribir. Kinesis aplica un hash para decidir qué fragmento recibe el registro. Los registros con la misma clave van al mismo fragmento, lo que preserva su orden.
- **Número de secuencia**: lo asigna Kinesis a cada registro dentro de un fragmento, y crece con el tiempo.

La garantía de orden es por fragmento, y por tanto por clave de partición. No hay orden global entre fragmentos.

### Capacidad y cuotas

En el modo aprovisionado, cada fragmento admite escrituras de hasta 1 MB por segundo y hasta 1,000 registros por segundo, y lecturas de hasta 2 MB por segundo en total entre los consumidores que comparten ese rendimiento. El tamaño de los datos de cada registro está limitado (consulta la página de límites para el valor actual). La retención predeterminada es de 24 horas y puede ampliarse hasta 365 días. Un consumidor que se retrasa aún puede leer, siempre que se ponga al día dentro de la ventana de retención.

Hay dos **modos de capacidad**:

| Modo | Cómo escala | Úselo cuando |
|---|---|---|
| **Aprovisionado** | Elige el número de fragmentos y lo cambia mediante redimensionamiento | Tráfico predecible, control de costos |
| **Bajo demanda** | Kinesis escala la capacidad automáticamente | Tráfico impredecible o con picos, sin planificar capacidad |

### Productores

Un productor escribe registros con `PutRecord` (uno) o `PutRecords` (hasta 500 por llamada). La **Kinesis Producer Library (KPL)** agrupa y reintenta para lograr un alto rendimiento, el **Kinesis Agent** envía archivos de registro, y los servicios de AWS también pueden escribir en un flujo. `PutRecords` puede **fallar parcialmente**: la respuesta tiene un `FailedRecordCount` y errores por registro que debe reintentar.

Si un productor supera los límites de un fragmento, recibe `ProvisionedThroughputExceededException`. Las causas son tener muy pocos fragmentos o, más a menudo, un **fragmento caliente**: muchos registros comparten la misma clave de partición (o unas pocas claves), así que un fragmento recibe casi todo el tráfico mientras los demás están inactivos. Se corrige eligiendo una **clave de partición de alta cardinalidad** (por ejemplo el id del camión en lugar del id de la flota), para que los registros se repartan de manera uniforme, y reintentando con retroceso.

### Consumidores

Formas de leer:

- **Mapeo de origen de eventos de Lambda**: la opción más sencilla. Lambda consulta cada fragmento e invoca su función con un lote de registros (consulte la lección de streams de Lambda).
- **Kinesis Client Library (KCL)**: una biblioteca para aplicaciones personalizadas que reparte los fragmentos entre workers, registra el avance con **puntos de control** en una tabla de DynamoDB y gestiona el redimensionamiento.
- **API directa** con `GetRecords` y un **iterador de fragmento** que indica desde dónde empezar: `TRIM_HORIZON` (el registro más antiguo), `LATEST`, `AT_TIMESTAMP` o `AT_SEQUENCE_NUMBER`.
- **Fan-out mejorado**: cada consumidor registrado recibe su propio rendimiento dedicado de 2 MB por segundo por fragmento, mediante entrega por envío, de modo que varios consumidores no compiten por el rendimiento de lectura compartido.

Leer no borra nada. Cada consumidor conserva su propia posición (punto de control). Esa es la diferencia clave con una cola.

### Kinesis Data Streams frente a SQS

| | Kinesis Data Streams | SQS |
|---|---|---|
| Modelo | Registro ordenado que los consumidores leen | Cola de mensajes que los consumidores borran |
| Consumidores | Muchos consumidores independientes leen los mismos datos | Un solo consumidor gestiona cada mensaje |
| Repetición | Sí, dentro de la retención | No, se borran al procesarse |
| Orden | Por fragmento (clave de partición) | Colas FIFO por grupo de mensajes |
| Unidad de escalado | Fragmento (o bajo demanda) | Automático |

Servicios relacionados: **Amazon Data Firehose** entrega datos en streaming a S3, Redshift, OpenSearch y otros con poco código, y **Amazon Managed Service for Apache Flink** ejecuta analítica sobre flujos.

**Suponer exactamente una vez.** Los reintentos del productor pueden escribir duplicados, y los consumidores pueden releer después de un fallo. Haga el procesamiento idempotente.

## Escalar el rendimiento de shards y evitar claves calientes

Cree un flujo con dos fragmentos y escriba un registro con AWS CLI v2:

```bash
aws kinesis create-stream --stream-name truck-gps --shard-count 2

aws kinesis put-record --stream-name truck-gps \
  --partition-key truck-0417 \
  --data "$(echo '{"lat":59.33,"lon":18.06}' | base64)"
```

O usa el modo bajo demanda:

```bash
aws kinesis create-stream --stream-name truck-gps \
  --stream-mode-details StreamMode=ON_DEMAND
```

Un productor en Python que agrupa y gestiona el fallo parcial:

```python
import json, time, boto3

kinesis = boto3.client("kinesis")

def send(positions):
    records = [{"Data": json.dumps(p).encode(), "PartitionKey": p["truckId"]}
               for p in positions]
    delay = 0.1
    while records:
        resp = kinesis.put_records(StreamName="truck-gps", Records=records)
        if resp["FailedRecordCount"] == 0:
            return
        # keep only the failed records, in the same order
        records = [r for r, res in zip(records, resp["Records"]) if "ErrorCode" in res]
        time.sleep(delay)
        delay = min(delay * 2, 3)
```

La clave de partición es `truckId`: 20,000 claves distintas se reparten entre todos los fragmentos, y los puntos de cada camión se mantienen en orden. Si el equipo hubiera usado `"fleet-1"` como clave, un solo fragmento absorbería todo y se limitaría el tráfico.

El consumidor del panel es una función Lambda con un mapeo de origen de eventos. El trabajo de facturación usa un segundo consumidor. El detector de anomalías lee desde `TRIM_HORIZON` o `AT_TIMESTAMP` para volver a procesar los datos de ayer. Ninguno afecta a los demás. Si el consumidor del panel va lento, el fan-out mejorado le da su propio rendimiento de lectura para que no ralentice a los demás.

Cuando un lote contiene un registro envenenado que hace fallar a un consumidor, este puede quedar **bloqueado en ese fragmento**, porque reintenta el mismo lote, en orden, hasta que tiene éxito o el registro caduca. Lambda permite limitar este comportamiento con una edad máxima del registro, un número de reintentos, la división del lote en caso de error y un destino de fallo (se explica en las lecciones de Lambda).

:::predict Varias aplicaciones de analítica deben reproducir las últimas 24 horas de eventos ordenados. ¿Encaja mejor SQS o Kinesis Data Streams?
Amazon Kinesis Data Streams encaja mejor porque conserva el orden por clave de partición y permite a múltiples consumidores reproducir registros retenidos.
:::

:::warning Evitar claves estáticas que concentren escrituras en una sola shard
- **Clave de partición de baja cardinalidad.** Un fragmento caliente, limitación de tráfico y capacidad inactiva en los demás. Elija una clave con muchos valores usados de manera uniforme.
- **Esperar orden global.** El orden solo existe por fragmento. Si el orden importa entre entidades, usa una clave por cada dominio de orden.
- **Ignorar `FailedRecordCount`.** `PutRecords` devuelve éxito en la llamada mientras algunos registros fallaron. Reintente solo esos.
- **Usar Kinesis donde encaja SQS.** Si solo necesita entregar cada mensaje a un trabajador y borrarlo, una cola es más simple y barata.
- **Dejar que los consumidores se retrasen más allá de la retención.** Los registros caducan a las 24 horas por defecto. Aumente la retención o corrija el consumidor.
- **Varios consumidores sobre el rendimiento compartido.** Se reparten 2 MB por segundo por fragmento. Use fan-out mejorado cuando tenga más de un par.
:::

:::exam-lens Comparar Kinesis Data Streams frente a SQS para flujos reproducibles
- Elija un flujo en lugar de una cola cuando necesite registros ordenados, varios consumidores independientes o repetición.
- Diagnostique `ProvisionedThroughputExceededException` como un fragmento caliente o un número insuficiente de fragmentos, y corríjalo con una mejor clave de partición, más fragmentos o el modo bajo demanda.
- Use los tipos de iterador de fragmento para empezar desde el punto correcto, y el fan-out mejorado para obtener rendimiento dedicado.
- Gestione los fallos parciales de `PutRecords`.
- Relacione los servicios: Firehose para la entrega a almacenes, Flink para la analítica de flujos, Lambda para el procesamiento sencillo.

Puntos clave:

- Un flujo es un conjunto de fragmentos. Los registros con la misma clave de partición van al mismo fragmento, en orden.
- En el modo aprovisionado, un fragmento recibe 1 MB y 1,000 registros por segundo, y entrega 2 MB por segundo. La retención es de 24 horas por defecto y puede llegar a 365 días.
- El modo aprovisionado requiere planificar fragmentos; el modo bajo demanda escala por usted.
- Los consumidores conservan su propia posición y pueden repetir. El fan-out mejorado da a cada uno su propio rendimiento.
- Use claves de partición de alta cardinalidad y reintente solo los registros fallidos de `PutRecords`.
:::
