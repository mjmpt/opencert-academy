---
id: dva3-l-1.1d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: Patrones dirigidos por eventos con Amazon EventBridge y AWS Step Functions
summary: Buses de eventos, reglas y patrones de eventos, programaciones y colas de mensajes fallidos, y cuándo una máquina de estados de Step Functions es el mejor coordinador.
sources:
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rules.html
  title: Amazon EventBridge rules
  checked: 2026-12-13
  expect:
  - rule
  - event bus
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-event-patterns.html
  title: Amazon EventBridge event patterns
  checked: 2026-12-13
  expect:
  - event pattern
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-rule-dlq.html
  title: Using dead-letter queues in EventBridge
  checked: 2026-12-13
  expect:
  - dead-letter
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
  title: Handling errors in Step Functions workflows
  checked: 2026-12-13
  expect:
  - retry
  - catch
- url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-standard-vs-express.html
  title: Choosing workflow type in Step Functions
  checked: 2026-12-13
  expect:
  - express
  - standard
---

:::brief El despacho requiere bifurcaciones, esperas y compensación
Una empresa de logística quiere reaccionar a tres cosas: un evento de escaneo de paquete de su propia aplicación, un archivo que llega a un bucket de S3 y un trabajo nocturno a las 02:00. Cada una debe iniciar código distinto, y un nuevo equipo quiere añadir un cuarto consumidor sin tocar a los productores. Más adelante, la misma empresa necesita un proceso de varios pasos de "devolución de paquete": crear una etiqueta, esperar a que un cliente la escanee, reembolsar el pago y compensar si el reembolso falla. Usarás Amazon EventBridge para la primera necesidad y AWS Step Functions para la segunda.
:::

## Comparar enrutamiento con Amazon EventBridge y flujos de AWS Step Functions

### Amazon EventBridge: bus, evento, regla, destino

Amazon EventBridge es un enrutador de eventos sin servidor. Sus piezas son:

- **Evento**: un documento JSON que indica que algo ocurrió. Siempre tiene campos como `source`, `detail-type` y `detail`, además de metadatos como `time` y `account`.
- **Bus de eventos**: el canal al que se envían los eventos. Cada cuenta tiene un bus **predeterminado** que recibe eventos de los servicios de AWS. Puede crear buses **personalizados** para sus aplicaciones y recibir eventos de socios SaaS en buses de socios.
- **Regla**: asociada a un bus, coincide con eventos mediante un **patrón de eventos** o se activa según una **programación**. Un evento que coincide se envía a los destinos asociados a la regla.
- **Destino**: adonde va el evento, por ejemplo una función Lambda, una cola SQS, un tema SNS, una máquina de estados de Step Functions, un flujo de Kinesis, un destino de API (un punto de conexión HTTPS) u otro bus.

Las reglas no hacen sondeo. El productor llama a `PutEvents` (o un servicio de AWS emite el evento automáticamente), y el bus evalúa las reglas y empuja los eventos hacia los destinos.

### Patrones de eventos

Un patrón de evento es un JSON que refleja la estructura del evento. Un campo coincide cuando su valor está en la lista que indica. Las listas significan "cualquiera de". También puede coincidir por prefijos, rangos numéricos, existencia de campos y más.

```json
{
  "source": ["logistics.parcels"],
  "detail-type": ["ParcelScanned"],
  "detail": {
    "status": ["DELIVERED", "RETURNED"],
    "weightKg": [{"numeric": [">", 20]}]
  }
}
```

Esto coincide solo con paquetes entregados o devueltos que pesan más de 20 kg. Todo lo demás lo ignora esta regla y no le cuesta nada al consumidor. Filtrar en el bus es más barato y más simple que recibir todo y descartar en el código.

### Programaciones

Una regla puede ejecutarse según una programación: una expresión de **tasa** (`rate(5 minutes)`) o una expresión **cron** (`cron(0 2 * * ? *)`, con seis campos, en UTC para las reglas). EventBridge Scheduler es un servicio más reciente para programaciones de una sola vez y recurrentes, con su propio soporte de zonas horarias, pero los conceptos de la guía del examen son los mismos: un reloj produce un evento que inicia un destino.

### Fiabilidad: reintentos y colas de mensajes fallidos

EventBridge reintenta la entrega a un destino cuando falla con un error reintentable. Puede configurar una **política de reintentos** por destino (edad máxima del evento y número máximo de intentos) y asociar una **cola de mensajes fallidos**, una cola SQS que recibe los eventos que no se pudieron entregar. Sin una DLQ, un evento que no se puede entregar tras los reintentos se descarta. Recuerde esta diferencia: la DLQ de EventBridge captura los fallos de **entrega** al destino. Los fallos que ocurren dentro del código del destino son responsabilidad del destino (una función Lambda tiene su propia DLQ o su propio destino de fallo).

EventBridge también ofrece un **archivo** para almacenar eventos y una **repetición** para volver a enviar los eventos archivados a un bus, lo que resulta útil cuando un nuevo consumidor necesita el historial o después de corregir un error.

### Esquemas y pruebas

El registro de esquemas guarda las estructuras de los eventos y puede generar enlaces de código, de modo que los equipos se pongan de acuerdo en la forma de un evento. Durante el desarrollo puede probar un patrón contra un evento de muestra en la consola o con `aws events test-event-pattern`.

### AWS Step Functions: orquestación

Una **máquina de estados** de Step Functions se define en **Amazon States Language (ASL)**, un documento JSON. Los estados incluyen `Task` (hacer trabajo, por ejemplo invocar Lambda o llamar directamente a una API de AWS), `Choice` (bifurcar), `Parallel`, `Map` (iterar), `Wait`, `Pass`, `Succeed` y `Fail`. Las **integraciones** integradas permiten que un estado llame a las APIs de muchos servicios de AWS sin escribir funciones Lambda de unión.

El manejo de errores se declara, no se programa: un bloque `Retry` define los nombres de error, el intervalo, la tasa de retroceso y el número máximo de intentos. Un bloque `Catch` dirige a un estado de recuperación cuando se agotan los reintentos, que es como se implementa la **compensación** (deshacer los pasos anteriores).

Dos tipos de flujo de trabajo:

| | Estándar | Express |
|---|---|---|
| Duración | Larga (hasta un año) | Corta (hasta cinco minutos) |
| Modelo de ejecución | Exactamente una vez, historial completo conservado | Al menos una vez, los resultados van a CloudWatch Logs |
| Precio | Por transición de estado | Por número de ejecuciones y duración |
| Úselo para | Procesamiento de pedidos, aprobaciones, espera humana | Procesamiento de eventos de alto volumen, ETL en streaming |

Los flujos estándar también pueden esperar un token de tarea, de modo que un estado se pausa hasta que un sistema externo (o una persona) responde con `SendTaskSuccess` o `SendTaskFailure`.

### Cuándo usar cada uno

Use EventBridge para **enrutar** eventos hacia consumidores independientes (coreografía). Use Step Functions cuando necesite un proceso ordenado con bifurcaciones, esperas, reintentos y reversión en una sola definición visible (orquestación). Combinan bien: una regla de EventBridge inicia una máquina de estados.

**Coreografiar un proceso que necesita reversión.** Muchas reglas que reaccionan entre sí no pueden deshacer pasos con facilidad. Use Step Functions con una ruta `Catch`.

## Modelar reglas de eventos, reintentos y rutas Catch de forma explícita

Cree un bus personalizado y dos reglas con AWS CLI v2:

```bash
aws events create-event-bus --name logistics

aws events put-rule --event-bus-name logistics --name delivered-parcels \
  --event-pattern file://pattern.json

aws events put-targets --event-bus-name logistics --rule delivered-parcels \
  --targets 'Id=notify,Arn=arn:aws:lambda:eu-west-1:111122223333:function:notify-customer,DeadLetterConfig={Arn=arn:aws:sqs:eu-west-1:111122223333:eb-dlq},RetryPolicy={MaximumRetryAttempts=5,MaximumEventAgeInSeconds=3600}'

aws events put-rule --name nightly-cleanup --schedule-expression 'cron(0 2 * * ? *)'
```

Para un destino Lambda, la función necesita una política de recursos que permita a EventBridge invocarla (`aws lambda add-permission` con la entidad `events.amazonaws.com` y el ARN de la regla como origen). Un permiso que falta es la causa habitual de que una regla coincida pero nada se ejecute. SQS, SNS y otros destinos también necesitan permiso, ya sea una política de recursos en el destino o un rol de IAM que EventBridge asume para el destino.

El código del productor publica con el nombre de un bus personalizado:

```python
import json, boto3
eb = boto3.client("events")
resp = eb.put_events(Entries=[{
    "EventBusName": "logistics",
    "Source": "logistics.parcels",
    "DetailType": "ParcelScanned",
    "Detail": json.dumps({"parcelId": "P-1042", "status": "DELIVERED", "weightKg": 22}),
}])
assert resp["FailedEntryCount"] == 0   # PutEvents can partially fail
```

Revise `FailedEntryCount`: `PutEvents` devuelve éxito en la llamada incluso cuando algunas entradas fallaron.

Para el proceso de "devolución de paquete", el ASL siguiente reintenta el reembolso dos veces con retroceso y, si sigue fallando, ejecuta un paso de compensación:

```json
{
  "StartAt": "CreateLabel",
  "States": {
    "CreateLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "create-label", "Payload.$": "$"}, "Next": "Refund"},
    "Refund": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "refund-payment", "Payload.$": "$"},
      "Retry": [{"ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2,
                 "MaxAttempts": 2, "BackoffRate": 2.0}],
      "Catch": [{"ErrorEquals": ["States.ALL"], "Next": "CancelLabel"}],
      "End": true},
    "CancelLabel": {"Type": "Task", "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {"FunctionName": "cancel-label", "Payload.$": "$"}, "End": true}
  }
}
```

:::predict ¿Cuándo conviene elegir AWS Step Functions sobre reglas directas de EventBridge?
Cuando el flujo exige transiciones de estado explícitas, ramas paralelas, esperas, reintentos o compensación rastreados en una sola ejecución.
:::

:::warning Evitar ocultar el estado de flujos complejos dentro de Lambdas encadenadas
- **La regla coincide pero el destino nunca se ejecuta.** Revisa el permiso del destino (política de recursos de Lambda, política de la cola SQS, rol de IAM). EventBridge informa del fallo en la métrica `FailedInvocations`.
- **Creer que `PutEvents` es todo o nada.** Inspecciona `FailedEntryCount` y reintenta las entradas fallidas.
- **Ningún DLQ en un destino de regla.** Los eventos que no se pueden entregar se pierden después de la ventana de reintentos.
- **Patrón demasiado amplio o mal escrito.** Un patrón que nunca coincide produce silencio. Pruebe con `test-event-pattern` y con un evento de muestra real.
- **Usar flujos Estándar para trabajos cortos de muy alto volumen.** El precio por transición se acumula. Los flujos Express encajan en ese caso.
- **Escribir reintentos dentro de cada Lambda de un flujo de trabajo.** Declara `Retry` y `Catch` en la máquina de estados, para que el comportamiento sea visible en un solo lugar.
:::

:::exam-lens Distinguir coreografía con EventBridge de orquestación con Step Functions
- Elija EventBridge para enrutar y filtrar eventos hacia varios destinos, y Step Functions para flujos de trabajo coordinados de varios pasos.
- Escriba o lea un patrón de evento y decida si un evento coincide.
- Conoce las reglas de programación (tasa y cron), los archivos y repeticiones, y las DLQ para la entrega fallida a un destino.
- Elija entre flujos Estándar y Express según la duración, el volumen y la necesidad de exactamente una vez.
- Aplique `Retry` y `Catch` en una máquina de estados para el manejo de errores y la compensación.

Puntos clave:

- EventBridge enruta eventos desde un bus hacia destinos mediante reglas, con patrones de eventos o programaciones.
- Añada una política de reintentos y una DLQ a los destinos. Revise `FailedEntryCount` después de `PutEvents`.
- Los archivos y las repeticiones ayudan a los nuevos consumidores y a la recuperación.
- Las máquinas de estados de Step Functions (ASL) orquestan pasos con Retry, Catch, Choice, Parallel y Map declarados.
- Los flujos Estándar son de larga duración y exactamente una vez; los flujos Express son cortos y de alto volumen.
:::
