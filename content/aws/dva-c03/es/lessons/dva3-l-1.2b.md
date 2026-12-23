---
id: dva3-l-1.2b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.2
lang: es
title: Tipos de invocación de Lambda, reintentos, destinos y colas de mensajes fallidos
summary: Invocación sincrónica, asíncrona y por sondeo, cómo cada una gestiona los errores, y cómo los destinos y las colas de mensajes fallidos conservan los eventos fallidos.
sources:
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-error-handling.html
  title: Handling errors for an asynchronous Lambda invocation
  checked: 2026-12-13
  expect:
  - 6 hours
  - retries
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-retain-records.html
  title: Capturing records of Lambda asynchronous invocations
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/lambda/latest/dg/invocation-async-configuring.html
  title: Configuring asynchronous invocation
  checked: 2026-12-13
  expect:
  - destination
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - reportbatchitemfailures
---

:::brief Una tarea asíncrona de Lambda descarta eventos tras agotar reintentos
Un portal de soporte sube adjuntos a S3. Un evento de S3 invoca una función Lambda que analiza cada archivo y escribe el veredicto en DynamoDB. El martes pasado, el servicio de análisis estuvo caído durante dos horas. Algunos archivos nunca se analizaron y nadie lo notó hasta que un cliente se quejó. Debe decidir cómo se invoca la función, cómo reintenta Lambda y adónde van a parar los eventos fallidos, para que nada desaparezca en silencio.
:::

## Comparar invocaciones síncronas, asíncronas y event source mappings

### Tres formas en que Lambda ejecuta su código

| Modelo | Quién llama | ¿Espera? | Ejemplos | Quién reintenta si hay error |
|---|---|---|---|---|
| **Sincrónico** | Quien llama invoca y espera la respuesta | Sí | API Gateway, Application Load Balancer, `Invoke` del SDK con `RequestResponse`, disparadores de Cognito | Quien llama |
| **Asíncrono** | Quien llama entrega el evento a la cola interna de Lambda y recibe `202` | No | S3, SNS, EventBridge, `Invoke` del SDK con `Event` | Lambda |
| **Por sondeo** (mapeo de origen de eventos) | Lambda consulta un origen e invoca su función con un lote | No aplica | SQS, Kinesis, DynamoDB Streams, Amazon MQ, Kafka | Depende del origen |

El disparador de S3 del escenario es asíncrono, así que Lambda se encarga de los reintentos.

### Errores sincrónicos

En una llamada sincrónica, el error vuelve en la respuesta. Quien llama (API Gateway, su código) decide qué hacer. Lambda no reintenta por usted. Por eso los clientes y el SDK tienen su propia lógica de reintento con retroceso.

### Errores asíncronos

Cuando falla una invocación asíncrona, Lambda **reintenta**. Por defecto reintenta dos veces (tres intentos en total), con una espera entre intentos, y conserva el evento hasta 6 horas mientras reintenta (las limitaciones y los errores del sistema pueden reintentarse durante toda la ventana). Puede bajar el **número máximo de reintentos** (0 a 2) y la **edad máxima del evento** en la configuración asíncrona de la función. Si el evento sigue sin procesarse, se **descarta**, a menos que haya configurado un lugar para los fallos.

Dos formas de conservar los eventos fallidos:

- **Cola de mensajes fallidos (DLQ)**: una cola SQS o un tema SNS que recibe la carga del evento después de fallar los intentos. Es la función más antigua. Lleva el evento con algunos atributos.
- **Destinos**: una opción más nueva y más completa. Configura un destino **en caso de fallo** y un destino **en caso de éxito**: otra función Lambda, una cola SQS, un tema SNS o un bus de EventBridge. Un destino recibe el **registro de invocación**: el evento original, la respuesta o el error, y contexto como el id de la solicitud y el número aproximado de invocaciones. AWS recomienda los destinos frente a las DLQ para el trabajo nuevo, porque el registro muestra por qué falló. Una DLQ y un destino de fallo pueden coexistir.

El rol de ejecución de la función necesita permiso para enviar al destino (`sqs:SendMessage`, `sns:Publish`, `events:PutEvents`, `lambda:InvokeFunction`).

### Orígenes por sondeo: lote y fallo parcial

Con un mapeo de origen de eventos de SQS, Lambda lee un lote de mensajes e invoca la función una vez por lote. Si la función **lanza una excepción**, el **lote completo** vuelve a la cola (tras el tiempo de visibilidad) y se reintenta cada mensaje, incluidos los que tuvieron éxito. Para evitar volver a procesarlos, active la **respuesta de lote parcial** (`ReportBatchItemFailures`) y devuelva los ids de los mensajes que fallaron:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            process(record["body"])
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

Solo los mensajes listados vuelven a la cola. Los mensajes que siguen fallando pasan a la **cola de mensajes fallidos de la cola** después de `maxReceiveCount` recepciones. En SQS, la DLQ pertenece a la cola, no a la función. Los orígenes de flujo (Kinesis, DynamoDB Streams) se comportan de otra manera, porque los registros deben procesarse en orden por fragmento: un lote que falla bloquea el fragmento hasta que tiene éxito o caduca. La lección de flujos muestra los controles.

### Idempotencia

Como los reintentos y la entrega de al menos una vez existen en todas partes, su función puede recibir el mismo evento más de una vez. Diséñela para ello: use un id de solicitud único como clave, escriba con una **expresión condicional** (`attribute_not_exists`) para que una segunda escritura falle sin consecuencias, o use una biblioteca como la utilidad de idempotencia de Powertools for AWS Lambda, que guarda las claves en DynamoDB.

### Invocar desde el código

La llamada `Invoke` del SDK recibe un `InvocationType`: `RequestResponse` (predeterminado, sincrónico), `Event` (asíncrono) o `DryRun` (solo valida permisos). `LogType=Tail` devuelve en la respuesta los últimos 4 KB del registro, lo cual es útil en las pruebas.

**Falta de permiso hacia el destino.** Los fallos desaparecen y solo ve una métrica de error.

```oca-walkthrough
{
  "id": "dva3-l-1-2b-lambda-async-flow",
  "mode": "flow",
  "platform": "AWS Lambda",
  "title": "Invocación asíncrona de Lambda, reintentos y Destinations",
  "caption": "AWS Lambda encola eventos asíncronos internamente y reintenta dos veces antes de derivar fallos.",
  "trademark": "Diagrama ilustrativo basado en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "caller",
      "label": "Invoker",
      "sub": "Llamada Event asíncrona"
    },
    {
      "id": "queue",
      "label": "Internal Queue",
      "sub": "Gestionada por Lambda"
    },
    {
      "id": "fn",
      "label": "Lambda Function",
      "sub": "Hasta 2 reintentos"
    },
    {
      "id": "dest",
      "label": "Destination / DLQ",
      "sub": "OnFailure u OnSuccess"
    }
  ],
  "steps": [
    {
      "label": "1. El cliente envía el evento",
      "note": "Lambda devuelve 202 Accepted tras colocar el evento en su cola interna.",
      "activeNodes": [
        "caller",
        "queue"
      ]
    },
    {
      "label": "2. La función se ejecuta y reintenta",
      "note": "Ante un error, Lambda reintenta la invocación hasta dos veces adicionales con espera.",
      "activeNodes": [
        "fn"
      ]
    },
    {
      "label": "3. Enrutar el resultado final",
      "note": "Los fallos agotados pasan a un Destination OnFailure o DLQ para revisión y reintento.",
      "activeNodes": [
        "dest"
      ]
    }
  ]
}
```

## Enviar fallos asíncronos a Destinations o colas DLQ

Configure la función de análisis para que los fallos se conserven. Con AWS CLI v2:

```bash
aws lambda put-function-event-invoke-config \
  --function-name file-scanner \
  --maximum-retry-attempts 2 \
  --maximum-event-age-in-seconds 3600 \
  --destination-config '{"OnFailure":{"Destination":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}}'
```

Permita que el rol escriba en la cola:

```json
{"Effect":"Allow","Action":"sqs:SendMessage",
 "Resource":"arn:aws:sqs:eu-west-1:111122223333:scan-failures"}
```

Añada una alarma de CloudWatch sobre `ApproximateNumberOfMessagesVisible` de la cola para que una persona reciba un aviso. Cuando el servicio de análisis se recupera, una función pequeña o un script lee la cola de fallos y vuelve a enviar los eventos. El registro entregado tiene esta forma (abreviada):

```json
{
  "version": "1.0",
  "timestamp": "2026-11-17T09:12:44.012Z",
  "requestContext": {
    "requestId": "9c3d...", "functionArn": "arn:aws:lambda:eu-west-1:111122223333:function:file-scanner:$LATEST",
    "condition": "RetriesExhausted", "approximateInvokeCount": 3
  },
  "requestPayload": { "Records": [ { "s3": { "object": { "key": "uploads/invoice.pdf" } } } ] },
  "responseContext": { "statusCode": 200, "functionError": "Unhandled" },
  "responsePayload": { "errorMessage": "scanner unreachable" }
}
```

El campo `condition` muestra `RetriesExhausted`, y la carga contiene el evento original. Ahora las caídas generan una cola pendiente visible en lugar de archivos perdidos.

Para los llamadores sincrónicos, gestione los errores en el llamador. Llamar a la función desde un servicio con el SDK se ve así:

```python
import json, boto3
lam = boto3.client("lambda")
resp = lam.invoke(FunctionName="price-quote", Payload=json.dumps({"sku": "A1"}).encode())
if resp.get("FunctionError"):             # function ran but raised an error
    raise RuntimeError(resp["Payload"].read().decode())
result = json.loads(resp["Payload"].read())
```

Tenga en cuenta que una excepción no controlada en la función devuelve el estado HTTP `200` para la propia API `Invoke`, con `FunctionError` definido. Un llamador que solo revisa el código de estado lo pasa por alto.

:::predict ¿Qué ventaja ofrecen Lambda Destinations frente a una DLQ simple en invocaciones asíncronas?
Destinations enruta tanto éxitos como fallos con metadatos más ricos hacia destinos como SQS, SNS, Lambda o EventBridge.
:::

:::warning Evitar ignorar fallos tras agotarse los reintentos asíncronos
- **Suponer que Lambda reintenta los errores sincrónicos.** No lo hace. API Gateway simplemente devuelve un `502` o un `500`.
- **Ningún destino de fallo en una función asíncrona.** Después de los reintentos el evento desaparece. Añada un destino o una DLQ y ponga una alarma sobre ella.
- **Poner una DLQ en la función Lambda para un origen SQS.** Esa configuración se aplica a la invocación asíncrona. Para SQS configure la **política de redireccionamiento** de la **cola**.
- **Lanzar una excepción por un mensaje malo de un lote de SQS.** Todos los mensajes se reintentan y los efectos secundarios se repiten. Use la respuesta de lote parcial.
- **No ser idempotente.** Los reintentos, los duplicados y las repeticiones cobrarán dos veces o enviarán dos correos.
- **Tiempo de visibilidad menor que el tiempo límite de la función.** Un mensaje puede entregarse a una segunda invocación mientras la primera sigue en marcha.
:::

:::exam-lens Verificar reintentos, backoff y diferencias entre Destination y DLQ
- Clasifique un origen de eventos como sincrónico, asíncrono o por sondeo, e indique quién reintenta y cuántas veces.
- Elija destinos (con el registro de invocación) o una DLQ para capturar eventos asíncronos fallidos, y conozca el permiso de IAM necesario.
- Corrija el síntoma de "lote completo reprocesado" con la respuesta de lote parcial, y el síntoma de "un mensaje envenenado bloquea el fragmento" con los controles de flujo.
- Elija un diseño idempotente para sobrevivir a los duplicados.
- Conoce los tipos de `Invoke`: `RequestResponse`, `Event` y `DryRun`.

Puntos clave:

- Quien llama de forma sincrónica gestiona los errores y los reintentos. Lambda reintenta los eventos asíncronos (dos veces por defecto, hasta 6 horas) y conserva los fallos solo si configura un destino o una DLQ.
- Los destinos llevan el registro de invocación completo y cubren tanto el éxito como el fallo.
- SQS, Kinesis y DynamoDB Streams son consultados por Lambda. Use la respuesta de lote parcial para que un registro malo no repita todo el lote.
- Cada cola tiene su propia DLQ. Ponga una alarma sobre ella.
- Escriba manejadores idempotentes.
:::
