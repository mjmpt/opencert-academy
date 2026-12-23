---
id: dva3-l-1.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: Mensajería con Amazon SQS y Amazon SNS
summary: 'Colas, temas y fanout: colas estándar frente a FIFO, tiempo de visibilidad, sondeo largo, colas de mensajes fallidos y filtrado de mensajes en SNS.'
sources:
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
  title: Amazon SQS visibility timeout
  checked: 2026-12-13
  expect:
  - visibility timeout
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
  title: Amazon SQS dead-letter queues
  checked: 2026-12-13
  expect:
  - dead-letter queue
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-short-and-long-polling.html
  title: Amazon SQS short and long polling
  checked: 2026-12-13
  expect:
  - long polling
- url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering.html
  title: Amazon SNS message filtering
  checked: 2026-12-13
  expect:
  - filter policy
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/quotas-messages.html
  title: Amazon SQS message quotas
  checked: 2026-12-13
  expect:
  - message retention
  - visibility timeout
---

:::brief Un evento de pedido debe alimentar envío, facturación y analítica
Un sitio de venta de entradas envía un correo de confirmación, actualiza el saldo de puntos de fidelidad y escribe un registro de auditoría cada vez que alguien compra una entrada. Hacer las tres cosas dentro de la solicitud de compra la vuelve lenta y frágil. El mes pasado, el proveedor de correo estuvo caído durante diez minutos y todas las compras fallaron. Va a desacoplar los tres trabajos con Amazon SNS y Amazon SQS para que cada uno pueda fallar, ralentizarse o reintentarse sin afectar a los demás.
:::

## Combinar colas Amazon SQS y temas Amazon SNS de forma deliberada

### Amazon SQS: la cola

Amazon Simple Queue Service (SQS) almacena los mensajes hasta que un consumidor los procesa. Un productor llama a `SendMessage`. Un consumidor llama a `ReceiveMessage`, procesa el mensaje y después llama a `DeleteMessage`. Leer un mensaje no lo elimina: el consumidor debe borrarlo cuando termina el trabajo.

Datos que el examen espera que conozca, según la página de cuotas de SQS:

- Un mensaje puede tener desde 1 byte hasta 1,048,576 bytes (1 MiB). Las cargas más grandes suelen guardarse en S3 y el mensaje contiene un puntero.
- Los mensajes se conservan 4 días por defecto. La retención se puede configurar desde 60 segundos hasta 14 días.
- Un mensaje puede retrasarse en su entrega con **segundos de retraso**, de hasta 15 minutos.
- Las llamadas por lotes incluyen hasta 10 mensajes.

### Colas estándar y colas FIFO

| | Cola estándar | Cola FIFO |
|---|---|---|
| Orden | Del mejor esfuerzo, puede llegar desordenada | Orden estricto dentro de un grupo de mensajes |
| Entrega | Al menos una vez, puede haber duplicados | Procesamiento exactamente una vez dentro de la ventana de deduplicación |
| Rendimiento | Muy alto, casi sin límite | Limitado por partición, mayor en modo de alto rendimiento |
| Nombre | cualquiera | debe terminar en `.fifo` |
| Campos extra | ninguno | `MessageGroupId` (obligatorio), `MessageDeduplicationId` |

Use FIFO cuando importan el orden o la ausencia de duplicados (operaciones bancarias de una misma cuenta, cambios de inventario de un mismo producto). El `MessageGroupId` define el carril de orden: los mensajes con el mismo identificador de grupo se entregan en orden, y los grupos distintos pueden procesarse en paralelo. Use colas estándar para todo lo demás, porque escalan más y el diseño asume que los consumidores gestionan los duplicados.

### Tiempo de visibilidad

Cuando un consumidor recibe un mensaje, SQS no lo elimina. Lo oculta durante el **tiempo de visibilidad** para que otros consumidores no lo procesen al mismo tiempo. El valor por defecto es 30 segundos, el mínimo es 0 y el máximo es 12 horas. Si el consumidor borra el mensaje antes de que termine ese tiempo, el trabajo está hecho. Si no, el mensaje vuelve a ser visible y otro consumidor lo recibe, que es como se producen los reintentos.

Configure el tiempo de visibilidad más largo que el que su consumidor necesita para procesar un mensaje. Si es demasiado corto, un consumidor lento pero sano sigue trabajando cuando el mensaje reaparece y un segundo consumidor duplica el trabajo. En los consumidores de AWS Lambda, configure el tiempo de visibilidad de la cola con holgura por encima del tiempo límite de la función, para que un mensaje no se entregue a otra invocación mientras la primera sigue en marcha. Un consumidor también puede ampliar el tiempo de visibilidad de un mensaje concreto con `ChangeMessageVisibility`.

### Sondeo corto y sondeo largo

Con el **sondeo corto**, `ReceiveMessage` responde de inmediato, incluso con una lista vacía, y puede consultar solo algunos servidores. Con el **sondeo largo** configura `WaitTimeSeconds` (hasta 20) para que la llamada espere a que llegue un mensaje y consulte todos los servidores. El sondeo largo reduce las respuestas vacías, baja el costo y disminuye la latencia. Es la configuración recomendada.

### Colas de mensajes fallidos

Un mensaje que sigue fallando no debe repetirse para siempre. Una **cola de mensajes fallidos (DLQ, dead-letter queue)** es una segunda cola que recibe los mensajes después de haber sido recibidos `maxReceiveCount` veces sin borrarse. Se configura en la **política de redireccionamiento** de la cola de origen. La DLQ de una cola FIFO también debe ser FIFO, y la DLQ de una cola estándar debe ser estándar. Ponga una alarma sobre la profundidad de la DLQ, investigue los mensajes, corrija el error y luego use la función de redireccionamiento de la consola para devolver los mensajes a la cola de origen.

### Amazon SNS: el tema

Amazon Simple Notification Service (SNS) es publicación/suscripción. Un publicador envía un mensaje a un **tema**. SNS envía una copia a cada **suscripción**: colas SQS, funciones Lambda, puntos de conexión HTTP, correo electrónico, SMS, notificaciones móviles y otros. Comparado con SQS, SNS empuja los mensajes y no los guarda para un sondeo posterior, así que un consumidor que está caído pierde el mensaje, salvo que sea una cola SQS o que la entrega se reintente.

### El patrón fanout

Suscriba varias colas SQS a un mismo tema SNS. El publicador envía una sola vez. Cada cola recibe su propia copia y cada consumidor procesa a su ritmo, con sus propios reintentos y su propia DLQ. Esto es **fanout**, y es la forma estándar de enviar un evento a varios trabajos independientes.

### Filtrado de mensajes en SNS

Por defecto, cada suscriptor recibe todos los mensajes. Una suscripción puede tener una **política de filtrado**, un documento JSON que coincide con los atributos del mensaje (o con el cuerpo, si elige el filtrado basado en la carga). SNS entrega solo los mensajes que coinciden a ese suscriptor. El filtrado saca la lógica de "¿quién necesita esto?" del código del consumidor, lo que ahorra invocaciones y costo.

```json
{
  "eventType": ["purchase"],
  "amount": [{"numeric": [">=", 100]}]
}
```

**Sondeo corto en un bucle.** Devuelve respuestas vacías constantemente y cuesta dinero. Use sondeo largo.

```oca-walkthrough
{
  "id": "dva3-l-1-1c-sns-sqs-fanout",
  "mode": "flow",
  "platform": "Amazon SNS and Amazon SQS",
  "title": "Fan-out de tema SNS hacia colas SQS independientes",
  "caption": "Un evento publicado se distribuye a colas aisladas para que un consumidor lento no bloquee a los demás.",
  "trademark": "Diagrama ilustrativo basado en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "pub",
      "label": "Order API",
      "sub": "Publica una vez"
    },
    {
      "id": "sns",
      "label": "SNS Topic",
      "sub": "Enrutador fan-out"
    },
    {
      "id": "q1",
      "label": "SQS Billing",
      "sub": "Reintentos aislados"
    },
    {
      "id": "q2",
      "label": "SQS Shipping",
      "sub": "Ritmo propio"
    },
    {
      "id": "dlq",
      "label": "SQS DLQ",
      "sub": "Mensajes problemáticos"
    }
  ],
  "steps": [
    {
      "label": "1. Publicar evento de pedido",
      "note": "El productor envía un solo evento sin conocer cada consumidor posterior.",
      "activeNodes": [
        "pub"
      ]
    },
    {
      "label": "2. Fan-out mediante SNS",
      "note": "El tema SNS copia el mensaje a cada cola SQS suscrita.",
      "activeNodes": [
        "sns"
      ]
    },
    {
      "label": "3. Aislar el trabajo de consumidores",
      "note": "Billing y Shipping consumen sus propias colas a ritmos independientes.",
      "activeNodes": [
        "q1",
        "q2"
      ]
    },
    {
      "label": "4. Capturar fallos en DLQ",
      "note": "Los mensajes que superan maxReceiveCount pasan a la cola de mensajes fallidos.",
      "activeNodes": [
        "dlq"
      ]
    }
  ]
}
```

## Ajustar visibility timeout, long polling y colas de mensajes fallidos

Cree el tema, las tres colas y suscríbalas. Los comandos de AWS CLI v2 tienen este aspecto:

```bash
TOPIC=$(aws sns create-topic --name ticket-purchased --query TopicArn --output text)

aws sqs create-queue --queue-name email-jobs-dlq
aws sqs create-queue --queue-name email-jobs \
  --attributes '{"VisibilityTimeout":"60","ReceiveMessageWaitTimeSeconds":"20"}'

QARN=$(aws sqs get-queue-attributes \
  --queue-url "$(aws sqs get-queue-url --queue-name email-jobs --query QueueUrl --output text)" \
  --attribute-names QueueArn --query Attributes.QueueArn --output text)

aws sns subscribe --topic-arn "$TOPIC" --protocol sqs --notification-endpoint "$QARN" \
  --attributes '{"RawMessageDelivery":"true"}'
```

La cola también necesita una política de recursos que permita al tema enviarle mensajes (un permiso `sqs:SendMessage` con `aws:SourceArn` igual al ARN del tema). Sin ella, la suscripción se crea pero no llega nada. Esa política que falta es la causa más común de que el fanout "no haga nada".

La política de redireccionamiento que envía los mensajes fallidos a la DLQ después de cinco intentos:

```json
{"deadLetterTargetArn":"arn:aws:sqs:eu-west-1:111122223333:email-jobs-dlq","maxReceiveCount":"5"}
```

El bucle del consumidor, con sondeo largo y borrado tras el éxito:

```python
import boto3

sqs = boto3.client("sqs")
url = sqs.get_queue_url(QueueName="email-jobs")["QueueUrl"]

while True:
    resp = sqs.receive_message(
        QueueUrl=url, MaxNumberOfMessages=10, WaitTimeSeconds=20
    )
    for m in resp.get("Messages", []):
        send_email(m["Body"])                      # must be idempotent
        sqs.delete_message(QueueUrl=url, ReceiptHandle=m["ReceiptHandle"])
```

Ahora el manejador de la compra publica una vez en el tema y responde. Si el proveedor de correo está caído, solo se acumula `email-jobs`. Las colas de puntos de fidelidad y de auditoría siguen funcionando, y los mensajes de correo se reintentan gracias al tiempo de visibilidad hasta que el proveedor vuelve, o acaban en la DLQ tras cinco intentos.

:::predict Tres servicios independientes deben recibir cada pedido nuevo y procesarlo a su propio ritmo. ¿Qué patrón encaja mejor?
Publicar los pedidos en un tema Amazon SNS y suscribir una cola Amazon SQS dedicada por cada consumidor (fan-out con SNS).
:::

:::warning Evitar que consumidores independientes compitan por la misma cola
- **Tiempo de visibilidad menor que el tiempo de procesamiento.** El mensaje reaparece mientras el primer consumidor sigue trabajando, y el trabajo se hace dos veces. Mida el tiempo y configure el tiempo de visibilidad por encima de él.
- **Olvidar `DeleteMessage`.** El mensaje reaparece y entra en un bucle hasta llegar a la DLQ. Bórrelo solo después de que el trabajo haya tenido éxito.
- **Suponer que las colas estándar mantienen el orden.** No lo hacen. Use FIFO con un `MessageGroupId`, o haga que el consumidor no dependa del orden.
- **Fanout sin política de cola.** SNS no puede escribir en la cola hasta que la política de la cola permita el tema.
- **Una cola compartida para trabajos distintos.** Entonces cada consumidor compite por mensajes destinados a otro trabajo. Use una cola por consumidor detrás del tema.
- **Mezclar tipos de colas en la DLQ.** Una cola FIFO necesita una DLQ FIFO. Una discrepancia se rechaza.
:::

:::exam-lens Elegir SQS estándar, FIFO, fan-out con SNS y configuración de DLQ
- Elija SQS (extracción, búfer, reintentos) frente a SNS (envío, fanout) y combínelos para hacer fanout.
- Elija FIFO para orden y deduplicación, y estándar para rendimiento, y conozca el papel de `MessageGroupId`.
- Ajuste el tiempo de visibilidad, el sondeo largo, la retención y el retraso según un síntoma descrito (procesamiento duplicado, recepciones vacías, mensajes perdidos).
- Configure una DLQ con `maxReceiveCount` y sepa que necesita monitoreo y redireccionamiento.
- Use las políticas de filtrado de SNS para reducir entregas innecesarias.

Puntos clave:

- SQS guarda los mensajes hasta que un consumidor los borra. El tiempo de visibilidad oculta un mensaje recibido, y cuando expira se produce un reintento.
- Las colas estándar son de al menos una vez y sin orden; las colas FIFO conservan el orden por grupo de mensajes y deduplican.
- El sondeo largo (hasta 20 segundos) es la forma eficiente de recibir.
- Una DLQ recoge los mensajes que superan `maxReceiveCount`. Monitoréela y redireccione después de corregir la causa.
- SNS publica a muchos suscriptores. El fanout de SNS a SQS da a cada consumidor su propio búfer. Las políticas de filtrado limitan lo que recibe cada uno.
:::
