---
id: saa-l-2.1
exam: saa-c03
lang: es
title: "Acoplamiento débil: SQS, SNS, EventBridge y diseño dirigido por eventos"
summary: "Desacople los componentes de la aplicación con colas, temas y buses de eventos para que cada parte pueda escalar, fallar y cambiar por sí sola."
---

## Escenario

Una tienda en línea procesa los pedidos en una única aplicación web monolítica. Cuando el proveedor de pagos va lento, el proceso de compra se queda colgado. Cuando el equipo de marketing lanza una oferta, los mismos servidores que generan las páginas también generan las facturas y envían los correos, y se caen. Un cambio en el código de facturación exige desplegar toda la aplicación completa. Le piden reestructurar el flujo de pedidos para que un componente lento o fallido no detenga a los demás y para que cada parte escale por su cuenta.

## Lo que necesita saber
### Acoplamiento fuerte y por qué duele

Dos componentes están **fuertemente acoplados** cuando uno llama directamente al otro y espera la respuesta. Si el receptor va lento, el emisor también va lento. Si el receptor está caído, el emisor falla. Ambos deben escalar juntos. El **acoplamiento débil** coloca un intermediario entre ellos. El emisor entrega un mensaje y continúa. El receptor lo procesa cuando puede. Cada lado puede fallar, escalar, desplegarse y sustituirse de forma independiente. El acoplamiento débil es un principio central de fiabilidad y rendimiento del Well-Architected Framework.

### Colas: Amazon SQS

Amazon SQS es una cola de mensajes totalmente gestionada. Un productor envía mensajes, los consumidores los consultan, los procesan y los eliminan. La cola almacena los mensajes de forma duradera en varias zonas de disponibilidad. Ideas clave:

- Las **colas estándar** ofrecen un rendimiento casi ilimitado, entrega de al menos una vez y un orden de mejor esfuerzo. Los consumidores deben ser idempotentes, porque un mensaje puede llegar dos veces.
- Las **colas FIFO** preservan el orden dentro de un grupo de mensajes y admiten el procesamiento exactamente una vez (con deduplicación), con menor rendimiento que las colas estándar. Sus nombres terminan en `.fifo`.
- El **tiempo de visibilidad** oculta un mensaje a otros consumidores mientras uno lo trabaja. Si el consumidor no lo elimina a tiempo, vuelve a aparecer. Defina un valor mayor que el tiempo de procesamiento.
- El **sondeo largo** (`ReceiveMessageWaitTimeSeconds`, hasta 20 segundos) reduce las respuestas vacías y el coste.
- La **cola de mensajes fallidos (DLQ)** recibe los mensajes que fallaron tras un número de intentos definido (`maxReceiveCount`). Úsela para aislar mensajes problemáticos y generar alarmas por fallos.
- Las **colas de retardo** y los temporizadores de mensaje posponen la entrega. La retención se puede configurar de un minuto a 14 días.

Una cola también es un búfer. Cuando el productor es más rápido que los consumidores, los mensajes se acumulan y sube la métrica de **profundidad de la cola**. Un grupo de Auto Scaling puede escalar los consumidores según el número de mensajes por instancia.

### Temas: Amazon SNS

Amazon SNS es un servicio de publicación y suscripción. Un publicador envía un mensaje a un **tema** y SNS pasa una copia a cada suscriptor: colas de SQS, funciones Lambda, endpoints HTTP, correo electrónico, SMS y notificaciones push móviles. Esto es el **fan-out**. El patrón habitual es SNS hacia varias colas de SQS, de modo que cada sistema posterior tiene su propio búfer duradero y su propio comportamiento de reintentos. El **filtrado de mensajes** permite que un suscriptor reciba solo los mensajes cuyos atributos coincidan con su política de filtro. Los temas FIFO de SNS mantienen el orden y deduplican para las colas FIFO.

### Eventos: Amazon EventBridge

EventBridge es un bus de eventos sin servidor. Los eventos llegan desde servicios de AWS (por ejemplo, un cambio de estado de EC2 o un hallazgo de GuardDuty), desde sus aplicaciones y desde socios SaaS. Las **reglas** comparan eventos con patrones y los envían a destinos (Lambda, SQS, Step Functions, destinos de API y muchos más). EventBridge también ofrece **Scheduler** para trabajos tipo cron o de una sola ejecución, y **Pipes** para integraciones punto a punto con filtrado y enriquecimiento. Elija EventBridge cuando necesite un enrutamiento rico según el contenido del evento, muchos eventos de servicios de AWS, integración SaaS o esquemas, y SNS cuando necesite distribuir un mismo mensaje a muchos destinos con gran volumen.

### Comparación de los servicios

| Necesidad | Servicio | Por qué |
|---|---|---|
| Almacenar trabajo en búfer para que los consumidores escalen y reintenten | SQS | Modelo de extracción, duradero, métrica de backlog |
| Difundir un mensaje a muchos suscriptores | SNS | Modelo de envío, fan-out, filtrado |
| Enrutar eventos según su contenido, reaccionar a eventos de AWS o SaaS | EventBridge | Reglas, destinos, registro de esquemas |
| Orden estricto y deduplicación | SQS FIFO o SNS FIFO | IDs de grupo de mensajes |
| Flujo con reproducción y varios lectores | Kinesis Data Streams | Se trata en las lecciones de ingesta de datos |

### Arquitectura dirigida por eventos

En un diseño dirigido por eventos, los componentes emiten eventos que describen algo que ha ocurrido ("OrderPlaced") y otros reaccionan. Los productores no saben quién consume el evento. Se pueden añadir consumidores nuevos sin cambiar el productor. Las contrapartidas son la consistencia eventual, un rastreo más difícil (usa X-Ray e identificadores de correlación) y la necesidad de manejadores idempotentes.

## Cómo funciona en la práctica

Reestructuración de la tienda:

1. La capa web valida el pedido, lo escribe en DynamoDB y publica un evento `OrderPlaced` en un tema de SNS, y después devuelve una página de confirmación.
2. El tema reparte a tres colas de SQS: `payments`, `invoices` y `emails`. Cada una tiene una DLQ con `maxReceiveCount` de 5.
3. Un grupo de consumidores de instancias EC2 (o de funciones Lambda) lee cada cola. Los trabajadores de facturación escalan según el backlog por instancia. Las facturas lentas ya no ralentizan la compra.
4. Una alarma de CloudWatch vigila `ApproximateAgeOfOldestMessage` de cada cola y la profundidad de la DLQ.
5. EventBridge enruta el evento `OrderShipped` del sistema del almacén hacia la cola de correo y hacia una función Lambda de analítica.

Crear una cola con una DLQ desde la CLI:

```bash
aws sqs create-queue --queue-name invoices-dlq
aws sqs create-queue --queue-name invoices \
  --attributes '{"VisibilityTimeout":"120","ReceiveMessageWaitTimeSeconds":"20","RedrivePolicy":"{\"deadLetterTargetArn\":\"arn:aws:sqs:eu-west-1:111122223333:invoices-dlq\",\"maxReceiveCount\":\"5\"}"}'
```

Suscribir una cola a un tema con un filtro por importe del pedido:

```bash
aws sns subscribe --topic-arn arn:aws:sns:eu-west-1:111122223333:orders \
  --protocol sqs --notification-endpoint arn:aws:sqs:eu-west-1:111122223333:invoices \
  --attributes '{"FilterPolicy":"{\"total\":[{\"numeric\":[\">=\",100]}]}"}'
```

La cola también necesita una política de cola que permita al tema enviarle mensajes.

## Errores comunes

- **Un tiempo de visibilidad menor que el tiempo de procesamiento.** El mensaje vuelve a aparecer y se procesa dos veces. Aun así, haga los manejadores idempotentes.
- **Usar SQS estándar cuando el orden importa.** Usa FIFO con un ID de grupo de mensajes, y acepta un menor rendimiento.
- **No tener una cola de mensajes fallidos.** Un mensaje problemático entra en bucle para siempre y oculta los problemas reales.
- **Usar sondeo corto en todas partes.** Devuelve respuestas vacías y cuesta más. Use sondeo largo.
- **Llamar a servicios posteriores de forma síncrona "solo esta vez".** Una sola llamada síncrona devuelve el acoplamiento.
- **Olvidar la política de cola para SNS.** La suscripción existe, pero la entrega falla en silencio.

## Enfoque del examen

- Identifique el servicio de desacoplamiento según el requisito: búfer (SQS), fan-out (SNS), enrutamiento de eventos (EventBridge).
- Elija colas estándar o FIFO, y configure correctamente el tiempo de visibilidad, la DLQ y el sondeo largo.
- Combine SNS y SQS para el fan-out con reintentos independientes.
- Escale los consumidores usando la profundidad de la cola, no solo la CPU.
- Explique los beneficios de la arquitectura dirigida por eventos y la necesidad de idempotencia.

## Resumen

- El acoplamiento débil permite que los componentes fallen, escalen y se desplieguen de forma independiente.
- SQS almacena trabajo en búfer (extracción). SNS distribuye mensajes (envío). EventBridge enruta eventos según su contenido.
- Las colas estándar son de al menos una vez y sin orden. Las colas FIFO tienen orden y deduplicación.
- Las colas de mensajes fallidos y las alarmas hacen visibles los fallos.
- La profundidad de la cola determina el escalado de los consumidores.
- Los sistemas dirigidos por eventos necesitan manejadores idempotentes y un buen rastreo.
