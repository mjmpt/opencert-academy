---
id: saa-l-2.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: es
title: "Acoplamiento débil: SQS, SNS, EventBridge y diseño dirigido por eventos"
summary: "Desacople los componentes de la aplicación con colas, temas y buses de eventos para que cada parte pueda escalar, fallar y cambiar por sí sola."

sources:
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon SQS?"
    checked: 2026-12-23
    expect: ["amazon sqs", "queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-dead-letter-queues.html
    title: "Using dead-letter queues in Amazon SQS"
    checked: 2026-12-23
    expect: ["dead-letter queue"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-fifo-queues.html
    title: "Amazon SQS FIFO queues"
    checked: 2026-12-23
    expect: ["first-in-first-out", "exactly-once"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS?"
    checked: 2026-12-23
    expect: ["amazon sns", "publish"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge?"
    checked: 2026-12-23
    expect: ["eventbridge", "event bus"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html
    title: "Amazon SQS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["send-message", "receive-message", "delete-message"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sqs/delete-message.html
    title: "AWS CLI command reference: delete-message"
    checked: 2026-12-23
    expect: ["receipthandle", "most recent"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout"
    checked: 2026-12-23
    expect: ["visibility timeout", "delete"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Exactly-once processing in Amazon SQS"
    checked: 2026-12-23
    expect: ["deduplication interval", "message deduplication id"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/sns-message-filtering-scope.html
    title: "Amazon SNS subscription filter policy scope"
    checked: 2026-12-23
    expect: ["messageattributes", "messagebody"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/subscribe-sqs-queue-to-sns-topic.html
    title: "Subscribing an Amazon SQS queue to an Amazon SNS topic"
    checked: 2026-12-23
    expect: ["sqs:sendmessage", "access policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidente en la compra: se bloqueó el proceso que emite facturas
Una tienda en línea acepta pedidos, genera sus facturas y envía la confirmación antes de responder al navegador. Durante una promoción, el servicio de facturación se queda sin procesos disponibles. Las solicitudes agotan su tiempo de espera y los clientes vuelven a intentarlo. El equipo de pagos encuentra dos intentos para algunos pedidos. El ticket pide confirmar que el pedido se ha guardado mientras los procesos posteriores se ponen al día. La confirmación debe indicar si el pago sigue pendiente o ya se realizó.
:::

## Separe la aceptación del pedido del trabajo en segundo plano

Valide el pedido y decida si puede aceptarlo en la ruta de la solicitud. Todo pedido aceptado necesita un registro duradero. Si la autorización se realiza de forma asíncrona, muestre el estado de pago pendiente. Una vez aprobado el pago, la factura y el correo pueden seguir procesos independientes. Emitir una confirmación de pago antes de obtener el resultado es un error de la aplicación aunque la cola funcione según lo configurado.

Publicar un evento y guardar un pedido son dos operaciones. Si el pedido se guarda pero la publicación falla, los sistemas posteriores no reciben el pedido hasta que el productor vuelva a publicar. Una opción es escribir un registro outbox junto con el pedido en una misma transacción. Un publicador separado copia el evento al servicio de mensajería y registra el envío. Un nuevo intento después del envío y antes de registrar su éxito puede generar otra entrega. Conserve un identificador estable de pedido o evento para que los consumidores reconozcan los duplicados. El registro duradero también permite a soporte consultar el estado del pedido independientemente de la cola.

## Elija el traspaso adecuado para el consumidor

| Requisito | Servicio | Qué verificar |
|---|---|---|
| Guardar trabajos de facturación hasta que haya capacidad | Amazon SQS | El consumidor procesa un elemento y lo elimina de forma explícita tras completarlo |
| Entregar el mismo evento a facturación y a notificaciones de forma independiente | Amazon SNS con suscripciones SQS separadas | Cada equipo recibe una copia en su propia cola y gestiona sus nuevos intentos |
| Enviar eventos de almacén a varios destinos según sus campos | Amazon EventBridge | El evento coincide con el patrón de la regla y llega al destino previsto |

Una cola estándar de SQS es una buena opción si las facturas se pueden generar en cualquier orden y el consumidor puede procesar el mismo identificador de pedido varias veces sin duplicar el resultado. Dos consumidores que leen de la misma cola compiten por el trabajo. Si expedición y correo requieren una copia cada uno, suscriba una cola por sistema al tema de SNS. Un proceso de correo lento entonces acumula trabajo en su propia cola sin detener la expedición. EventBridge encaja cuando el encaminamiento depende de varios campos. Por ejemplo, una regla puede dirigir eventos de pedidos de una aplicación a un destino de auditoría mientras otra regla trata los del almacén.

Un filtro de suscripción de SNS evalúa los atributos del mensaje a menos que la suscripción configure `FilterPolicyScope` como `MessageBody`. Si la aplicación escribe `total` en el cuerpo JSON, configure el filtro para consultar el cuerpo o publique `total` como atributo y aplique allí el filtro. Enviar el evento directamente a SQS sirve para comprobar el consumidor de la cola. Para comprobar la suscripción completa, publique en SNS y verifique que la política de la cola autoriza al ARN del tema indicado a llamar a `sqs:SendMessage`.

## Siga un mensaje por la cola de facturación

La guía de AWS CLI muestra [ejemplos de comandos para Amazon SQS](https://docs.aws.amazon.com/cli/latest/userguide/cli_sqs_code_examples.html) para enviar, recibir y eliminar mensajes. Esta simulación adapta las tres operaciones a una tarea de facturación. Los nombres de los recursos y las salidas son ilustrativos. Puede seguirla sin una cuenta de AWS ni una instalación de AWS CLI.

```oca-walkthrough
{
  "id": "saa-l-2-1-sqs-receipt",
  "mode": "flow",
  "platform": "Amazon SQS",
  "title": "Envíe, reciba y confirme un trabajo de facturación",
  "caption": "Secuencia ilustrada derivada de los ejemplos de Amazon SQS para AWS CLI v2.",
  "trademark": "Amazon SQS y AWS son marcas comerciales de Amazon.com, Inc. o de sus filiales. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "send",
      "label": "Enviar",
      "sub": "send-message"
    },
    {
      "id": "receive",
      "label": "Recibir",
      "sub": "receive-message"
    },
    {
      "id": "commit",
      "label": "Guardar la factura",
      "sub": "Pedido ORD-1042"
    },
    {
      "id": "delete",
      "label": "Confirmar",
      "sub": "delete-message"
    }
  ],
  "steps": [
    {
      "label": "Envíe el trabajo",
      "note": "El productor envía el identificador de un pedido. SQS asigna un MessageId.",
      "activeNodes": [
        "send"
      ]
    },
    {
      "label": "Lea el trabajo",
      "note": "La respuesta contiene el cuerpo, el MessageId y el identificador de recepción de esta entrega. Comienza el período de visibilidad.",
      "activeNodes": [
        "receive"
      ]
    },
    {
      "label": "Guarde la factura",
      "note": "El proceso guarda la factura con el identificador estable del pedido. Si vence el tiempo de recepción, el proceso de la próxima entrega puede buscar la factura guardada.",
      "activeNodes": [
        "commit"
      ]
    },
    {
      "label": "Elimine esta entrega",
      "note": "Cuando la factura esté guardada de forma duradera, pase el identificador de recepción más reciente a delete-message. El MessageId identifica el mensaje y el identificador de recepción permite confirmar la entrega.",
      "activeNodes": [
        "delete"
      ]
    }
  ]
}
```

En un entorno de pruebas de AWS, use una cola estándar existente. Sustituya `queue_url` por la URL de la cola y use su Región. La identidad que utilice en la prueba necesita permiso para las tres operaciones sobre esa cola. Envíe un mensaje de prueba porque el último comando lo elimina. El número de pedido representa el identificador que usa el sistema de ventas.

```bash
queue_url='https://sqs.eu-west-1.amazonaws.com/111122223333/invoices-training'
aws sqs send-message --queue-url "$queue_url" --message-body 'ORD-1042'
aws sqs receive-message --queue-url "$queue_url" \
  --max-number-of-messages 1 --wait-time-seconds 10 --visibility-timeout 60
```

El primer comando devuelve un `MessageId`. El segundo devuelve como máximo un mensaje disponible con su `Body` y su `ReceiptHandle`. Si otro consumidor recoge antes el trabajo, la respuesta puede estar vacía aunque el envío se haya completado. Repita la prueba sin otro consumidor si necesita observar una sola entrega. La espera de diez segundos corresponde a la solicitud de recepción. El período de visibilidad de sesenta segundos se aplica al mensaje recibido. Configure el tiempo de espera HTTP del cliente por encima del tiempo de sondeo.

Tras guardar la factura, confirme esa entrega con el `ReceiptHandle` copiado de la respuesta de recepción. Si el trabajo se entrega de nuevo, utilice el identificador de esa entrega más reciente. El comando no devuelve salida si tiene éxito. Un identificador anterior puede devolver éxito sin eliminar el mensaje.

```bash
receipt_handle='<ReceiptHandle from the most recent receive response>'
aws sqs delete-message --queue-url "$queue_url" --receipt-handle "$receipt_handle"
```

## Diseñe para entregas repetidas e investigue desde la cola

Suponga que un proceso recibe el pedido a las 10:00:00 y guarda la factura a las 10:00:16. El proceso falla antes de pedir la eliminación. En torno a las 10:01:00, cuando termina el período de visibilidad, otro proceso puede recibir el mismo trabajo. Este proceso usa el identificador del pedido para localizar la factura guardada y confirmar su propia entrega. Una clave única en la base de datos impide crear dos filas de la misma factura si los procesos se superponen. Cada efecto externo, como enviar la factura por correo, también debe admitir repeticiones.

Las colas FIFO entregan mensajes en orden dentro de cada grupo. Todos los cambios de un pedido pueden compartir un identificador de grupo, mientras otros pedidos usan otros grupos. La cola deduplica envíos repetidos durante cinco minutos. Eso cubre los reintentos de envío durante el intervalo. Un consumidor que pierde el identificador de recepción o falla después de guardar los datos puede recibir de nuevo el mensaje. La facturación aún debe admitir nuevas entregas.

Configure una dead-letter queue si el equipo necesita revisar tareas recibidas varias veces sin completarse. Por ejemplo, fije `maxReceiveCount` en cinco e investigue un identificador de cliente no válido antes de devolver el trabajo a la cola. Cree primero la dead-letter queue. Elija un límite de recepciones que permita recuperarse de fallos transitorios. En las colas estándar, mantenga la retención de la dead-letter queue por encima de la de la cola de origen, ya que el plazo se calcula desde la fecha de entrada original.

Durante un incidente, compare la antigüedad del trabajo más antiguo de la cola con el plazo de facturación y revise la duración y los errores de los consumidores. Si el volumen de trabajo pendiente aumenta durante una promoción, quizá necesite más capacidad de procesamiento. Un único trabajo no válido puede requerir corregir los datos. El sondeo largo reduce las recepciones vacías. Esperar más no corrige un proceso que deja vencer el plazo reiteradamente antes de guardar su trabajo.

:::predict La factura ya existe, pero el consumidor falló antes de ejecutar `delete-message`. ¿Qué ocurre al terminar el período de visibilidad?
El trabajo vuelve a estar disponible para recepción. El siguiente consumidor consulta el identificador estable del pedido, localiza la factura guardada y elimina el mensaje con el identificador de su propia entrega.
:::

:::exam-lens Identifique qué límite de integración debe cambiar
Use una cola para almacenar trabajo pendiente, un tema para entregar copias a suscriptores independientes y un bus de eventos cuando las reglas seleccionan destinos según el evento. Si una opción asegura que el ajuste de visibilidad elimina todos los efectos duplicados, compruebe cómo garantiza la idempotencia el consumidor. Si necesita mantener un orden, determine qué mensajes deben permanecer juntos antes de elegir el grupo.
:::
