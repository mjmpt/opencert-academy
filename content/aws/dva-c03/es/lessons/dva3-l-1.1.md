---
id: dva3-l-1.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.1
lang: es
title: 'Patrones de aplicación en AWS: acoplamiento, estado y sincrónico frente a asíncrono'
summary: Cómo elegir entre monolito, microservicios, dirigido por eventos, coreografía y orquestación, y por qué los diseños sin estado, poco acoplados y asíncronos resisten mejor los fallos.
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain1.html
  title: DVA-C03 exam guide, Domain 1 (AWS)
  checked: 2026-12-13
  expect:
  - tightly coupled
  - loosely coupled
  - AI-assisted development tools
- url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-invocation.html
  title: Invoking Lambda functions (AWS Lambda)
  checked: 2026-12-13
  expect:
  - synchronous
  - asynchronous
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge?
  checked: 2026-12-13
  expect:
  - event bus
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is Step Functions?
  checked: 2026-12-13
  expect:
  - state machine
---

:::brief El proceso de compra se bloquea por acoplamiento síncrono
Una pequeña tienda en línea ejecuta su tienda como una sola aplicación grande en un único servidor. El código de los pedidos, el generador de facturas en PDF y el envío de correos viven en el mismo proceso. En el Black Friday, el generador de PDF se vuelve lento, los hilos de la web esperan por él y los clientes ven errores de tiempo de espera al pagar, aunque el pago ya se había procesado. Su responsable le pide proponer un diseño en el que un paso lento de factura no pueda bloquear un pedido. Para eso necesita el vocabulario del primer dominio del examen para desarrolladores: patrones de arquitectura, estado, acoplamiento y llamadas sincrónicas frente a asíncronas.
:::

## Elegir acoplamiento, estado y límites síncronos frente a asíncronos

### Monolito y microservicios

Una aplicación **monolítica** se entrega como una sola unidad. Un solo despliegue contiene todo. Al principio es simple de construir y probar, pero un cambio en una función obliga a volver a desplegar todo, y un componente lento puede dejar sin recursos al resto.

Un diseño de **microservicios** divide la aplicación en servicios pequeños, cada uno con una sola tarea y sus propios datos, que se comunican entre sí mediante APIs o mensajes. Los equipos despliegan cada servicio según su propio calendario. El precio es tener más piezas en movimiento: las llamadas de red fallan, las versiones deben seguir siendo compatibles y se necesita trazado para seguir una solicitud a lo largo de varios servicios. En AWS, los servicios suelen construirse con funciones de AWS Lambda, contenedores en Amazon ECS o Amazon EKS, o una combinación de ambos.

### Con estado y sin estado

Un componente **con estado** guarda información sobre un cliente entre solicitudes dentro de su propia memoria o disco, por ejemplo una sesión de inicio de sesión guardada en la RAM del servidor web. Si ese servidor se cae o el balanceador de carga envía la siguiente solicitud a otro servidor, el estado desaparece.

Un componente **sin estado** no guarda nada entre solicitudes. Cualquier instancia puede atender cualquier solicitud, porque todo lo que necesita llega con la solicitud o está en un almacén compartido. Los componentes sin estado escalan horizontalmente añadiendo copias y se recuperan reemplazando una copia. AWS Lambda se basa en esta idea: cada invocación puede ejecutarse en un entorno de ejecución distinto, así que no debe depender de la memoria local ni de que el directorio `/tmp` se conserve. Ponga el estado compartido en un servicio diseñado para ello: Amazon DynamoDB para registros, Amazon ElastiCache para datos de sesión de acceso rápido y Amazon S3 para archivos.

### Acoplamiento fuerte y débil

Dos componentes están **fuertemente acoplados** cuando uno necesita que el otro esté activo, en una dirección conocida, hablando un formato exacto y respondiendo rápido. Si el código de los pedidos llama directamente al generador de facturas, el código de los pedidos está fuertemente acoplado a él.

Dos componentes están **débilmente acoplados** cuando algo se interpone entre ellos, como una cola, un tema o un bus de eventos. El emisor entrega un mensaje y continúa con su trabajo. El receptor puede ser lento, estar fuera de línea durante unos minutos, ser reemplazado o escalado sin que el emisor lo sepa. El acoplamiento débil es la herramienta principal para la tolerancia a fallos en AWS.

### Sincrónico y asíncrono

En una llamada **sincrónica**, quien llama espera la respuesta. Un navegador que llama a una API y espera la respuesta JSON es sincrónico. Es simple de razonar, pero quien llama hereda la latencia y los fallos de quien recibe la llamada.

En una llamada **asíncrona**, quien llama envía la solicitud y no espera el resultado. El trabajo se pone en una cola o se entrega a un servicio que lo procesa más tarde. AWS Lambda admite ambos: con el tipo de invocación `RequestResponse`, quien llama espera; con `Event`, el servicio acepta la solicitud, responde de inmediato y ejecuta la función en segundo plano, reintentando si falla.

### Diseño dirigido por eventos, coreografía y orquestación

En una arquitectura **dirigida por eventos**, los componentes reaccionan a eventos, que son registros de que algo ocurrió ("pedido creado", "archivo subido"). Los productores no saben quién consume sus eventos. Amazon EventBridge enruta eventos desde un **bus de eventos** hacia los destinos mediante reglas, Amazon S3 puede emitir eventos cuando cambian los objetos y Amazon DynamoDB Streams emite los cambios de los elementos.

Cuando varios servicios participan en un mismo proceso de negocio, existen dos estilos de coordinación:

- **Coreografía**: no hay un controlador central. Cada servicio reacciona a eventos y emite otros nuevos. Está muy desacoplada, pero el flujo general solo se ve leyendo todas las reglas, lo que dificulta la depuración.
- **Orquestación**: un coordinador central llama a cada paso en orden, gestiona los errores y mantiene el estado del proceso. AWS Step Functions es el orquestador: defina una **máquina de estados** y ella ejecuta, reintenta y bifurca. El flujo se ve en un solo lugar, pero el coordinador es una pieza más que diseñar.

**Fanout** significa que un mensaje llega a muchos consumidores. Amazon SNS publica un mensaje en cada cola, función o punto de conexión suscrito. Amazon EventBridge puede enviar un evento a varios destinos a través de reglas que coinciden.

### Comparación

| Opción | Úsela cuando | Tenga cuidado con |
|---|---|---|
| Monolito | Equipo pequeño, producto en fase inicial, despliegues simples | Una parte lenta afecta a todo |
| Microservicios | Equipos independientes, necesidades de escalado distintas | Fallos de red, versionado, trazado |
| Llamada sincrónica | Quien llama necesita la respuesta ya (inicio de sesión, consulta de precio) | La latencia y los fallos llegan a quien llama |
| Llamada asíncrona | El trabajo puede terminar después (correo, PDF, miniaturas) | Debe gestionar reintentos, duplicados y estado |
| Coreografía | Pocos servicios, reacciones simples | Flujo oculto, difícil de seguir |
| Orquestación | Proceso de varios pasos con errores y compensación | Definición central que mantener |

## Desacoplar tareas lentas sin perder visibilidad de las solicitudes

Volvamos a la tienda. El objetivo: el pedido debe guardarse y confirmarse rápido, y la factura debe generarse después sin bloquear nada.

1. El servicio de pedidos escribe el pedido en DynamoDB y publica un evento `OrderCreated`. Devuelve `201` al cliente de inmediato.
2. Una regla de EventBridge coincide con ese evento y lo envía a una cola de Amazon SQS llamada `invoice-jobs`.
3. Una función Lambda lee de la cola, genera el PDF y lo guarda en S3.
4. Si la función falla, el mensaje vuelve a la cola y se reintenta. Tras un número determinado de fallos, pasa a una cola de mensajes fallidos para que una persona la revise.

Una regla de EventBridge que hace el paso 2 se puede crear con AWS CLI v2:

```bash
aws events put-rule \
  --name order-created-to-invoice \
  --event-pattern '{"source":["shop.orders"],"detail-type":["OrderCreated"]}'

aws events put-targets \
  --rule order-created-to-invoice \
  --targets 'Id=invoice-queue,Arn=arn:aws:sqs:eu-west-1:111122223333:invoice-jobs'
```

El código del productor publica el evento con el SDK. Este ejemplo en Python (boto3) muestra la entrega asíncrona:

```python
import json
import boto3

events = boto3.client("events")

def publish_order_created(order_id: str, total: str) -> None:
    events.put_events(
        Entries=[{
            "Source": "shop.orders",
            "DetailType": "OrderCreated",
            "Detail": json.dumps({"orderId": order_id, "total": total}),
            "EventBusName": "default",
        }]
    )
```

Ahora el pico del Black Friday no es un problema: la cola crece, los consumidores de facturas escalan o se ponen al día más tarde, y la latencia del pago ya no depende del paso del PDF. El diseño también se volvió sin estado: cualquier copia del servicio de pedidos puede atender cualquier solicitud, porque el pedido vive en DynamoDB y no en la memoria.

Si el proceso crece con más pasos (reservar stock, cobrar la tarjeta, enviar la factura, y deshacer los pasos anteriores cuando uno falla), un orquestador como Step Functions encaja mejor que una cadena de eventos, porque la ruta de fallo ("reembolsar y liberar el stock") queda escrita en una sola máquina de estados.

:::predict Una API de pagos espera a generar el PDF de la factura antes de responder al navegador. ¿Qué mejora la respuesta sin perder trabajos?
Encole la solicitud de factura de forma asíncrona (por ejemplo con SQS) y devuelva de inmediato una referencia de pedido aceptado.
:::

:::warning Evitar encadenar llamadas síncronas entre servicios inestables
- **Guardar el estado de sesión en la instancia.** Un usuario inicia sesión en un servidor, la siguiente solicitud llega a otro y la sesión se pierde. Guarde las sesiones en ElastiCache o DynamoDB, o use tokens firmados que lleve el cliente.
- **Llamar a todas las dependencias de forma sincrónica.** Un servicio aguas abajo lento ocupa todos sus hilos o toda la concurrencia de Lambda. Use una cola o un evento para todo lo que el usuario no necesita de inmediato.
- **Suponer entrega exactamente una vez.** Las colas y los buses de eventos pueden entregar un mensaje más de una vez. Los consumidores deben ser idempotentes, es decir, procesar el mismo mensaje dos veces debe tener el mismo efecto que procesarlo una sola vez.
- **Coreografía sin observabilidad.** Con muchos servicios reaccionando a los eventos de los demás, nadie ve el flujo completo. Añada trazado e identificadores de correlación, o pase el proceso a un orquestador.
- **Tratar `/tmp` o las variables globales de Lambda como duraderas.** Pueden sobrevivir entre invocaciones en un entorno ya activo, pero no hay garantía. Nunca dependa de ellas para la corrección.
- **Mezclar los dos términos.** El acoplamiento débil trata de las dependencias entre componentes. Lo asíncrono trata de la espera. Una llamada sincrónica a través de una API puede seguir estando débilmente acoplada, y una llamada asíncrona a un punto de conexión fijo en el código puede seguir estando fuertemente acoplada.
:::

:::exam-lens Elegir integración síncrona o asíncrona según los requisitos
- Elija el patrón que elimina el problema de fallo o de escalado en un escenario corto: una cola entre productor y consumidor, o una orquestación para flujos de varios pasos con compensación.
- Reconoce el diseño sin estado e indica dónde debe vivir el estado compartido al escalar horizontalmente.
- Distinga el fanout (SNS, reglas de EventBridge) de las colas punto a punto (SQS).
- Decida entre invocación sincrónica y asíncrona según si quien llama necesita el resultado.
- Sabe que Step Functions orquesta y EventBridge enruta eventos, y que los diseños asíncronos necesitan consumidores idempotentes.

Puntos clave:

- Los monolitos son simples; los microservicios escalan y se despliegan de forma independiente, pero añaden modos de fallo de red.
- Los componentes sin estado no guardan nada entre solicitudes, así que cualquier copia puede atender cualquier solicitud.
- El acoplamiento débil mediante colas, temas y buses de eventos aísla los fallos y absorbe los picos.
- Las llamadas sincrónicas esperan la respuesta; las asíncronas entregan el trabajo y continúan.
- La coreografía reacciona a eventos; la orquestación (Step Functions) controla un flujo de trabajo visible.
- Asume entrega al menos una vez y escribe consumidores idempotentes.
:::
