---
id: dva3-l-1.2d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: es
title: Procesar datos casi en tiempo real con orígenes de eventos de Lambda
summary: Mapeos de origen de eventos para SQS, Kinesis y DynamoDB Streams, tamaño de lote y ventana, filtrado de eventos, controles de error, y Lambda para eventos de S3 y API.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventsourcemapping.html
  title: How Lambda processes records from stream and queue-based event sources
  checked: 2026-12-13
  expect:
  - event source mapping
  - batch
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-sqs.html
  title: Using Lambda with Amazon SQS
  checked: 2026-12-13
  expect:
  - visibility timeout
  - batch size
  - maximum concurrency
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-kinesis.html
  title: Using Lambda with Amazon Kinesis Data Streams
  checked: 2026-12-13
  expect:
  - shard
  - parallelization factor
- url: https://docs.aws.amazon.com/lambda/latest/dg/with-ddb.html
  title: Using Lambda with Amazon DynamoDB
  checked: 2026-12-13
  expect:
  - trim_horizon
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-eventfiltering.html
  title: Control which events Lambda sends to your function
  checked: 2026-12-13
  expect:
  - filter
---

:::brief Un mensaje SQS defectuoso obliga a reintentar todo el lote de Lambda
El equipo de pagos guarda cada transacción con tarjeta en una tabla de DynamoDB y quiere una comprobación antifraude a los pocos segundos de cada escritura, sin añadir código al servicio de pagos. Un segundo flujo, de un stream de Kinesis, transporta eventos de navegación web que deben resumirse una vez por minuto. Una tercera cola contiene trabajos de imágenes que no deben sobrecargar una API aguas abajo. Los tres casos se pueden resolver con **mapeos de origen de eventos** de Lambda, pero cada origen tiene reglas distintas de lotes, orden y errores.
:::

## Configurar event source mappings para SQS, Kinesis y DynamoDB Streams

### Qué es un mapeo de origen de eventos

Un **mapeo de origen de eventos (ESM, event source mapping)** es un recurso de Lambda que **lee de un origen por usted** e invoca su función con lotes. No escribe un bucle de sondeo. Lambda consulta el origen (SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka y otros), construye un lote, invoca la función de forma sincrónica con ese lote y, si tiene éxito, borra los mensajes o avanza la posición. El rol de ejecución debe tener permiso para leer del origen (por ejemplo `sqs:ReceiveMessage`, `sqs:DeleteMessage`, `sqs:GetQueueAttributes` o las acciones de lectura de Kinesis).

Como el ESM invoca la función de forma sincrónica, el error se devuelve al consultor, y el consultor decide los reintentos. De ahí el comportamiento específico de cada origen que se describe a continuación.

### Ajustes comunes

- **Tamaño del lote (batch size)**: el número máximo de registros enviados en una invocación. Un lote más grande reduce el número de invocaciones y el costo, pero un registro que falla puede afectar a más registros, y la carga debe mantenerse dentro del límite de tamaño de invocación (6 MB para cargas sincrónicas).
- **Ventana de lotes (`MaximumBatchingWindowInSeconds`)**: cuánto tiempo reúne Lambda registros antes de invocar, para formar lotes más grandes a partir de orígenes lentos. Una ventana más larga significa menos invocaciones y más latencia.
- **Criterios de filtrado**: un patrón JSON, parecido a un patrón de EventBridge, que selecciona los registros que invocan la función. Los registros que no coinciden se descartan (en las colas, se borran) sin invocación, lo que ahorra costo.
- **Destino en caso de fallo**, **número máximo de reintentos** y **edad máxima del registro** para los flujos.

### SQS como origen de eventos

Lambda escala el número de consultores según la profundidad de la cola. La función debe poder procesar un lote dentro del tiempo de visibilidad de la cola, así que configure el tiempo de visibilidad por encima del tiempo límite de la función. Si la función falla, todo el lote vuelve a ser visible (use respuestas de lote parcial para limitarlo), y los mensajes que superan `maxReceiveCount` pasan a la DLQ de la cola.

La **concurrencia máxima** del mapeo limita cuántas invocaciones concurrentes puede generar un origen SQS. Úsela para proteger un sistema aguas abajo sin bajar la concurrencia reservada de toda la función. Las colas estándar ofrecen entrega de al menos una vez, así que los manejadores deben ser idempotentes. Con colas FIFO, Lambda procesa los mensajes de un mismo grupo de mensajes en orden.

### Kinesis y DynamoDB Streams como orígenes de eventos

Los flujos tienen orden por fragmento. Lambda lee cada fragmento, un lote a la vez, en orden. Por tanto:

- Un lote que falla **bloquea ese fragmento**: Lambda reintenta los mismos registros hasta que tienen éxito o caducan del flujo. Un solo registro envenenado puede retrasar todo lo que va detrás.
- Controles para limitar el daño: **número máximo de reintentos**, **edad máxima del registro**, **dividir el lote en dos ante un error de la función** (divide un lote fallido en dos para aislar el registro malo), **respuesta de lote parcial** (informa del primer número de secuencia fallido) y un **destino en caso de fallo** (una cola SQS o un tema SNS que recibe metadatos del lote fallido para que pueda leer los registros del flujo).
- **Factor de paralelización** (de 1 a 10) procesa más de un lote por fragmento de forma concurrente, manteniendo el orden por clave de partición.
- **Posición de inicio**: `TRIM_HORIZON` (desde el registro más antiguo), `LATEST` (solo registros nuevos) o `AT_TIMESTAMP` (Kinesis).
- Las **ventanas de tumbado (tumbling windows)** permiten que Lambda agregue datos entre invocaciones en una ventana fija (por ejemplo, conteos por minuto) pasando estado entre lotes.

DynamoDB Streams registra los cambios de una tabla (el tipo de vista del flujo elige `KEYS_ONLY`, `NEW_IMAGE`, `OLD_IMAGE` o `NEW_AND_OLD_IMAGES`). Active el flujo en la tabla y luego cree el ESM sobre el ARN del flujo.

### Otros disparadores para trabajo casi en tiempo real

- Las **notificaciones de eventos de Amazon S3** invocan una función de forma asíncrona cuando se crea o se elimina un objeto. Un filtro de prefijo y de sufijo limita qué claves activan la función.
- **API Gateway** y **ALB** llaman a las funciones de forma sincrónica.
- **EventBridge** y **SNS** llaman de forma asíncrona.

### Cómo elegir

| Origen | Orden | Efecto de un registro envenenado | Uso típico |
|---|---|---|---|
| SQS estándar | Ninguno | El lote se devuelve y, tras `maxReceiveCount`, pasa a la DLQ | Colas de trabajo, almacenamiento en búfer |
| SQS FIFO | Por grupo de mensajes | Bloquea el grupo de mensajes | Eventos de negocio ordenados |
| Kinesis | Por fragmento | Bloquea el fragmento hasta corregirlo o caducar | Flujo de clics, telemetría |
| DynamoDB Streams | Por clave de elemento | Bloquea el fragmento | Captura de cambios de datos, auditoría, disparadores |
| S3, SNS, EventBridge | Ninguno | Lambda reintenta y luego usa DLQ o destino | Reacción a eventos |

**Esperar orden de una cola estándar.**

## Habilitar respuesta parcial de lotes para aislar mensajes fallidos

Cree el mapeo para la comprobación antifraude, conservando solo las inserciones y los importes grandes:

```bash
aws lambda create-event-source-mapping \
  --function-name fraud-check \
  --event-source-arn arn:aws:dynamodb:eu-west-1:111122223333:table/Payments/stream/2026-11-01T00:00:00.000 \
  --starting-position LATEST \
  --batch-size 100 \
  --maximum-batching-window-in-seconds 2 \
  --maximum-retry-attempts 3 \
  --maximum-record-age-in-seconds 3600 \
  --bisect-batch-on-function-error \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:fraud-failed"}}' \
  --filter-criteria '{"Filters":[{"Pattern":"{\"eventName\":[\"INSERT\"],\"dynamodb\":{\"NewImage\":{\"amount\":{\"N\":[{\"numeric\":[\">\",1000]}]}}}}"}]}'
```

El manejador de un lote de flujo:

```python
def handler(event, context):
    for rec in event["Records"]:
        if rec["eventName"] != "INSERT":
            continue
        image = rec["dynamodb"]["NewImage"]          # DynamoDB JSON, values typed
        amount = int(image["amount"]["N"])
        check(image["paymentId"]["S"], amount)
    return {"batchItemFailures": []}
```

Si `check` lanza una excepción para un registro, la función falla, Lambda reintenta hasta 3 veces, divide el lote en dos para aislar el registro envenenado y, si sigue fallando, envía los metadatos a la cola de fallos. Después de eso, el fragmento avanza, así que un pago malo no detiene la detección de fraude para siempre.

Para los trabajos de imágenes de SQS, limite la presión sobre la API aguas abajo:

```bash
aws lambda create-event-source-mapping --function-name image-job \
  --event-source-arn arn:aws:sqs:eu-west-1:111122223333:image-jobs \
  --batch-size 10 \
  --scaling-config MaximumConcurrency=5 \
  --function-response-types ReportBatchItemFailures
```

Para el resumen de clics por minuto, use un mapeo de Kinesis con una ventana de tumbado de 60 segundos. La invocación recibe el `state` acumulado del lote anterior, lo suma y, en la última invocación de la ventana, devuelve los totales. Mantenga el estado pequeño, porque tiene un límite de tamaño.

:::predict ¿Cómo evitar que un mensaje SQS mal formado obligue a reprocesar otros nueve mensajes sanos del mismo lote?
Active ReportBatchItemFailures en el event source mapping y devuelva solo los identificadores fallidos en batchItemFailures.
:::

:::warning Evitar lanzar un error no controlado por un solo mensaje inválido
- **Tiempo de visibilidad menor que el tiempo límite de la función** en SQS: los mensajes se procesan dos veces.
- **No usar la respuesta de lote parcial**, de modo que un registro malo repite todo el lote.
- **Dejar que un registro envenenado bloquee un fragmento de flujo** con reintentos infinitos. Configure el número máximo de reintentos, la edad máxima del registro y un destino en caso de fallo.
- **Un tamaño de lote enorme con una función lenta**: un tiempo límite pierde todo el lote y lo reintenta. Ajuste el tamaño del lote al tiempo de procesamiento.
- **Olvidar la retención del flujo.** Si la función está caída más tiempo que la retención (24 horas por defecto en Kinesis), los registros se pierden antes de que pueda leerlos.
- **Leer el JSON de DynamoDB como JSON normal.** Los registros de stream usan valores tipados como `{"N": "5"}`. Use el deserializador del SDK.
:::

:::exam-lens Ajustar tamaño de lote, ventana y manejo de errores por fuente
- Explique un mapeo de origen de eventos: Lambda consulta, agrupa, invoca de forma sincrónica y gestiona el borrado o el punto de control.
- Ajuste el tamaño del lote y la ventana de lotes, y use los criterios de filtrado para evitar invocaciones innecesarias.
- Elija los controles de error adecuados para colas (tiempo de visibilidad, DLQ, lote parcial) y para flujos (límite de reintentos, edad del registro, división en dos, destino en caso de fallo).
- Limite la presión aguas abajo con la concurrencia máxima o la concurrencia reservada.
- Elija el tipo de disparador para escenarios de S3, API, flujos y colas.

Puntos clave:

- Un mapeo de origen de eventos permite que Lambda lea de SQS, Kinesis, DynamoDB Streams y otros, y llame a su función con lotes.
- El tamaño del lote, la ventana de lotes y los filtros equilibran latencia frente a costo y número de invocaciones.
- Las colas reintentan mediante el tiempo de visibilidad y una DLQ. Los flujos reintentan en orden y pueden bloquear un fragmento, así que define límites de reintentos, división en dos y un destino en caso de fallo.
- Las respuestas de lote parcial evitan repetir los registros que tuvieron éxito.
- La concurrencia máxima y la concurrencia reservada protegen los sistemas aguas abajo.
:::
