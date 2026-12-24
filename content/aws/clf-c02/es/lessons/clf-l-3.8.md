---
id: clf-l-3.8
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.8]
lang: es
title: "Otros servicios en el alcance: mensajería, aplicaciones de negocio, herramientas para desarrolladores, computación para el usuario final e IoT"
summary: "SQS, SNS y EventBridge para desacoplar, Amazon Connect y Amazon SES para necesidades de negocio, CodeBuild, CodePipeline y X-Ray para desarrolladores, WorkSpaces, Amplify y AWS IoT Core."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon workspaces secure browser", "aws codebuild, aws codepipeline, and aws x-ray", "Amazon Simple Queue Service", "Amazon Simple Notification Service", "Amazon EventBridge"]
  - url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
    title: "X-Ray SDK and Daemon Support timeline (AWS documentation)"
    checked: 2026-12-24
    expect: ["Maintenance mode", "security issues only", "OpenTelemetry"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
    title: "What is Amazon Simple Queue Service? (AWS documentation)"
    checked: 2026-12-24
    expect: ["queue"]
  - url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
    title: "What is Amazon SNS? (AWS documentation)"
    checked: 2026-12-24
    expect: ["publish"]
  - url: https://docs.aws.amazon.com/connect/latest/adminguide/what-is-amazon-connect.html
    title: "What is Amazon Connect? (AWS documentation)"
    checked: 2026-12-24
    expect: ["contact center"]
  - url: https://docs.aws.amazon.com/ses/latest/dg/Welcome.html
    title: "What is Amazon SES? (AWS documentation)"
    checked: 2026-12-24
    expect: ["email"]
  - url: https://docs.aws.amazon.com/workspaces/latest/adminguide/amazon-workspaces.html
    title: "What is WorkSpaces? (AWS documentation)"
    checked: 2026-12-24
    expect: ["virtual"]
  - url: https://docs.aws.amazon.com/amplify/latest/userguide/welcome.html
    title: "What is AWS Amplify Hosting? (AWS documentation)"
    checked: 2026-12-24
    expect: ["builds, hosts, and scales your web app"]
  - url: https://docs.aws.amazon.com/iot/latest/developerguide/what-is-aws-iot.html
    title: "What is AWS IoT? (AWS documentation)"
    checked: 2026-12-24
    expect: ["devices"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-resources-required-process-messages.html
    title: "Resources required to process Amazon SQS messages (AWS documentation)"
    checked: 2026-12-24
    expect: ["ApproximateNumberOfMessagesVisible", "approximate"]
  - url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
    title: "What is Amazon EventBridge? (AWS documentation)"
    checked: 2026-12-24
    expect: ["event bus", "events"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/FIFO-queues-exactly-once-processing.html
    title: "Amazon SQS FIFO send deduplication (AWS documentation)"
    checked: 2026-12-24
    expect: ["5-minute deduplication interval"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html
    title: "Amazon SQS visibility timeout (AWS documentation)"
    checked: 2026-12-24
    expect: ["message becomes visible again"]
  - url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/APIReference/API_GetQueueAttributes.html
    title: "Amazon SQS GetQueueAttributes (AWS documentation)"
    checked: 2026-12-24
    expect: ["at least 1 minute after the producers stop sending messages"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Paquete de sprint para plataforma de comercio electrónico
Una empresa de comercio electrónico reúne cinco requisitos prácticos en un mismo sprint: desacoplar su API de pago que se bloquea respecto de un backend de almacén lento, sustituir una centralita antigua por un centro de contacto en la nube, enviar grandes volúmenes de correos de confirmación de pedido, ofrecer escritorios virtuales Windows seguros a contratistas en el extranjero sin enviar portátiles y automatizar lanzamientos CI/CD mientras rastrea llamadas lentas de pago. Cada requisito se asigna a un servicio administrado específico de AWS.
:::

## Desacoplar aplicaciones distribuidas con SQS, SNS y EventBridge

Las API fuertemente acopladas fallan juntas: cuando el backend del almacén se ralentiza, la interfaz de pago agota el tiempo de espera y pierde pedidos. Desacoplar con búferes administrados de mensajería rompe esa cadena de fallos:

```oca-walkthrough
{
  "id": "clf-l-3-8-decoupling-flow",
  "mode": "flow",
  "platform": "AWS Application Integration (SQS & SNS)",
  "title": "Desacoplar pedidos de pago con Amazon SQS y difundir alertas de envío mediante Amazon SNS",
  "caption": "Amazon SQS almacena en búfer los mensajes de pedido para que un almacén lento nunca bloquee el pago, mientras Amazon SNS envía un evento de envío simultáneamente a varios suscriptores.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    { "id": "ord", "role": "Productor", "label": "API de pedidos de pago" },
    { "id": "sqs", "role": "Cola de extracción", "label": "Amazon SQS" },
    { "id": "wh", "role": "Consumidor", "label": "Trabajador de almacén" },
    { "id": "sns", "role": "Difusión pub/sub", "label": "Tema de Amazon SNS" },
    { "id": "sub", "role": "Suscriptores", "label": "SES cliente + Analítica" }
  ],
  "edges": [
    { "from": "ord", "to": "sqs", "label": "send-message" },
    { "from": "sqs", "to": "wh", "label": "consultar a su ritmo" },
    { "from": "wh", "to": "sns", "label": "publicar enviado" },
    { "from": "sns", "to": "sub", "label": "difusión push" }
  ],
  "steps": [
    {
      "label": "1. Almacene pedidos en búfer de forma asíncrona (Amazon SQS)",
      "note": "El sistema de pago coloca cada pedido en Amazon SQS y confirma la recepción. FIFO ordena los mensajes dentro de un grupo y deduplica envíos en el intervalo configurado. Los consumidores siguen debiendo hacer idempotentes los efectos del pedido.",
      "activeNodes": ["ord", "sqs"],
      "activeEdge": "ord->sqs",
      "states": { "sqs": "Pedidos en búfer seguro" },
      "badge": "Si el almacén se detiene, los pedidos esperan en SQS sin bloquear el pago"
    },
    {
      "label": "2. Extraiga y procese a un ritmo sostenible (trabajador de almacén)",
      "note": "Los trabajadores del almacén consultan SQS, procesan pedidos a su propio ritmo y eliminan cada mensaje completado. Ningún pedido se pierde incluso durante picos de ventas relámpago.",
      "activeNodes": ["sqs", "wh"],
      "activeEdge": "sqs->wh",
      "states": { "wh": "Extrae y elimina msj" },
      "badge": "SQS = cola por extracción (pull); SNS = pub/sub por envío (push)"
    },
    {
      "label": "3. Difunda eventos de envío a varios consumidores (Amazon SNS)",
      "note": "Al enviar un pedido, el almacén publica una vez en un tema de Amazon SNS, que empuja el aviso simultáneamente a un flujo de correo de Amazon SES y a una cola de analítica sin cambiar el código del almacén.",
      "activeNodes": ["wh", "sns", "sub"],
      "activeEdge": "sns->sub",
      "states": { "sns": "1 publicación -> N destinos" },
      "badge": "Use Amazon EventBridge al enrutar eventos estructurados por reglas entre AWS y SaaS"
    }
  ]
}
```

## Referencia completa de servicios para la tarea 3.8 del CLF-C02

| Categoría | Servicio de AWS | Función principal y palabras clave del examen |
|---|---|---|
| **Mensajería e integración** | **Amazon SQS** | **Cola** administrada (desacoplamiento por extracción; colas **Standard** frente a **FIFO**) |
| **Mensajería e integración** | **Amazon SNS** | Difusión **publicación/suscripción** por envío hacia temas (SMS, correo, HTTP, Lambda, SQS) |
| **Mensajería e integración** | **Amazon EventBridge** | **Bus de eventos** sin servidor que empareja eventos de AWS, propios y de **socios SaaS** mediante reglas |
| **Aplicaciones de negocio** | **Amazon Connect** | **Centro de contacto** en la nube de pago por uso (voz y chat; se integra con Amazon Lex) |
| **Aplicaciones de negocio** | **Amazon SES** | Envío y recepción de **correo electrónico** transaccional y de marketing a gran volumen |
| **CI/CD y rastreo para desarrollo** | **AWS CodeBuild** | Ejecutor sin servidor de compilación y pruebas (compila código y ejecuta pruebas unitarias) |
| **CI/CD y rastreo para desarrollo** | **AWS CodePipeline** | Orquesta las etapas de lanzamiento de extremo a extremo (origen -> compilación -> prueba -> despliegue) |
| **CI/CD y rastreo para desarrollo** | **AWS CodeDeploy** | Automatiza el despliegue de aplicaciones en EC2, servidores locales, Lambda y ECS |
| **CI/CD y rastreo para desarrollo** | **AWS X-Ray** | **Rastreo distribuido de solicitudes** para detectar llamadas lentas o fallidas entre microservicios |
| **Computación para usuario final** | **Amazon WorkSpaces** | Escritorios virtuales Windows o Linux administrados. La transferencia de datos depende de los controles y ubicaciones configurados. |
| **Computación para usuario final** | **Amazon WorkSpaces Secure Browser** | Navegador seguro administrado para acceder a aplicaciones web/SaaS internas desde dispositivos no administrados |
| **Web, móvil e IoT** | **AWS Amplify** | Herramientas para crear aplicaciones web de pila completa y alojar sus interfaces web |
| **Web, móvil e IoT** | **AWS AppSync** | API **GraphQL** administradas y sin servidor |
| **Web, móvil e IoT** | **AWS IoT Core** | Conecta de forma segura millones de **dispositivos IoT** a los servicios de AWS |

Para el pedido A-1042, el productor de pago puede usar `SendMessage` de SQS para encolar un elemento de trabajo pequeño. El consumidor del almacén lo procesa aparte. La inspección de cola de solo lectura siguiente ofrece al operador una señal de acumulación sin enviar ni recibir ningún mensaje.

:::predict Prevea antes de comprobar: los desarrolladores necesitan rastrear **qué paso de microservicio** causa el 80 % de la latencia de pago, Y necesitan enrutar eventos de fallo de pago desde un proveedor SaaS externo hacia una función de AWS Lambda mediante reglas de coincidencia de patrones. Nombre los dos servicios exactos de AWS.
**1. AWS X-Ray** (rastreo distribuido y mapas de servicio para diagnosticar solicitudes lentas). **2. Amazon EventBridge** (bus de eventos sin servidor que enruta eventos de AWS, propios y de socios SaaS mediante reglas).
:::

:::warning Confusiones comunes sobre integración y herramientas de desarrollo
- **Usar SNS cuando un consumidor lento necesita almacenamiento en búfer por extracción**: SNS envía de inmediato; **SQS** guarda los mensajes de forma segura hasta que el consumidor los extrae.
- **Confundir CodeBuild, CodePipeline y X-Ray**: **CodeBuild** compila y prueba; **CodePipeline** orquesta las etapas de lanzamiento; **X-Ray** rastrea solicitudes distribuidas en vivo.
- **Elegir WorkSpaces completo cuando los contratistas solo necesitan apps web internas**: **Amazon WorkSpaces Secure Browser** ofrece un navegador administrado sin máquinas virtuales de escritorio completas.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.8)
- Separe **SQS** (cola por extracción, Standard/FIFO), **SNS** (difusión pub/sub por envío) y **EventBridge** (bus de eventos basado en reglas, incluidos eventos SaaS).
- Asocie rápido: **Connect** (centro de contacto en la nube), **SES** (correo), **CodeBuild** (compilación/pruebas), **CodePipeline** (orquestador CI/CD), **CodeDeploy** (despliegue), **X-Ray** (rastreo distribuido), **WorkSpaces / WorkSpaces Secure Browser** (escritorios virtuales / navegador seguro), **Amplify** (alojamiento web), **AppSync** (GraphQL) e **IoT Core** (dispositivos conectados).
:::


## Lea la salud de la cola sin extraer un mensaje

Un equipo de pago observa retrasos en las actualizaciones de almacén y quiere saber si la cola se está acumulando. El operador puede inspeccionar los atributos de la cola SQS sin llamar a `ReceiveMessage`, de modo que ningún mensaje se vuelve temporalmente invisible y ningún consumidor altera la cola. La URL y los valores siguientes son datos ficticios de entrenamiento.

```bash
# Inspeccionar solo recuentos aproximados. Esto no recibe ni elimina mensajes.
aws sqs get-queue-attributes \
  --region us-east-1 \
  --queue-url https://sqs.us-east-1.amazonaws.com/111122223333/orders-training \
  --attribute-names ApproximateNumberOfMessages ApproximateNumberOfMessagesNotVisible ApproximateNumberOfMessagesDelayed
```

```json
{
  "Attributes": {
    "ApproximateNumberOfMessages": "42",
    "ApproximateNumberOfMessagesNotVisible": "8",
    "ApproximateNumberOfMessagesDelayed": "3"
  }
}
```

La deduplicación de envíos en FIFO cubre envíos repetidos elegibles dentro de un intervalo de cinco minutos. Si un trabajador recibe un pedido y no elimina el mensaje antes de que expire su tiempo de espera de visibilidad, puede volver a recibir el pedido. Use el ID de pedido para mantener idempotente la operación de negocio. AWS también indica que estos contadores aproximados pueden necesitar al menos un minuto después de que los productores dejen de enviar para alcanzar consistencia.

El recuento visible indica mensajes disponibles para recuperación; el no visible aproxima los mensajes actualmente en curso; y el retrasado indica mensajes aún no disponibles por el retraso de cola o mensaje. Estos valores son explícitamente aproximados porque SQS es distribuido. Sirven para observar tendencias de acumulación, no como un libro contable exacto ni como prueba de que queden exactamente 42 pedidos únicos. Una comprobación positiva de aceptación es que el operador ve los valores de atributo y deja todos los mensajes disponibles para sus consumidores. El camino negativo es usar `receive-message` solo para «mirar la cola». Esa lectura cambia la visibilidad del mensaje durante el tiempo de espera de visibilidad y puede interferir con un trabajador en producción, aunque quien llama no elimine el mensaje. No realice esa acción como paso de inspección.

Si el recuento sigue alto en observaciones repetidas, inspeccione el estado y la tasa de procesamiento de los consumidores, y luego compruebe si la configuración de cola de mensajes fallidos y la política de reenvío coinciden con el diseño del servicio. Una cola de mensajes fallidos vacía no demuestra que todos los pedidos hayan terminado; un mensaje puede seguir visible, en curso o esperando en un servicio posterior. Tenga presente el tipo de cola y la semántica de entrega. Las colas Standard priorizan alto rendimiento y pueden entregar duplicados o desorden. Las colas FIFO admiten ordenación dentro de grupos de mensajes y deduplicación, pero la lógica de la aplicación sigue necesitando manejo idempotente. No prometa resultados de negocio exactamente una vez basándose solo en el tipo de cola.

## Seleccione el servicio de integración según el patrón de comunicación

| Requisito | Servicio | Evidencia de ejemplo y límite |
|---|---|---|
| Almacenar trabajo en búfer hasta que un consumidor pueda procesarlo | **Amazon SQS** | Un productor envía un mensaje a una cola; un trabajador consulta y procesa. La cola desacopla el ritmo de productor y consumidor. |
| Enviar una notificación a muchos suscriptores | **Amazon SNS** | Un publicador envía a un tema y SNS difunde a los puntos de conexión suscritos. No es una cola duradera por extracción para trabajo acumulado. |
| Enrutar eventos de servicios AWS y aplicaciones por patrón de evento | **Amazon EventBridge** | Un bus de eventos evalúa atributos de evento y enruta coincidencias hacia destinos. No es igual que una cola de pedidos FIFO. |
| Atender interacciones entrantes y salientes de centro de contacto | **Amazon Connect** | Flujos administrados de centro de contacto, agentes y canales de comunicación. No es infraestructura de entrega de correo. |
| Enviar correo electrónico de aplicación | **Amazon SES** | Servicio para enviar y recibir correo electrónico. Deben cumplirse los requisitos de identidad y envío antes de producción. |
| Crear, alojar y desplegar una app web o móvil | **AWS Amplify** | Herramientas administradas de front end y aplicación. No es un intermediario de mensajería de uso general. |
| Automatizar pasos de compilación y lanzamiento | **AWS CodeBuild / AWS CodePipeline** | CodeBuild ejecuta comandos de compilación y prueba; CodePipeline orquesta el flujo de lanzamiento. |
| Rastrear solicitudes en una aplicación distribuida | **AWS X-Ray** | El servicio de rastreo recibe y muestra trazas. Para instrumentación nueva, siga la recomendación de OpenTelemetry de AWS en lugar de empezar con los SDK heredados o el daemon de X-Ray. |
| Ofrecer escritorios virtuales administrados | **Amazon WorkSpaces** | Entrega escritorios alojados en la nube a usuarios. Siguen aplicando los requisitos de cuenta, identidad, red y ciclo de vida. |
| Conectar y administrar dispositivos IoT | **AWS IoT Core** | Conectividad y mensajería de dispositivos para cargas IoT. No es un centro de contacto ni herramienta de correo. |

Para la ruta de pago, la API puede colocar un mensaje de pedido en SQS y responder sin esperar de forma síncrona a un trabajador del almacén. El trabajador procesa la cola a su ritmo y puede enviar un evento de finalización a SNS si varios suscriptores independientes necesitan la actualización. EventBridge resulta útil cuando los eventos de servicios o aplicaciones deben emparejarse y enrutarse hacia distintos destinos. Estos patrones pueden coexistir: un evento de negocio puede enrutarse, difundirse y encolarse para consumidores independientes. La selección depende de si el requisito es almacenamiento en búfer, difusión o enrutamiento por patrón de evento.

La prueba de aceptación de la ruta de pedidos usa un ID de pedido ficticio. Confirma el acuse del productor y luego verifica el registro de finalización del consumidor y el resultado posterior. Un caso negativo deja al trabajador fuera de servicio y confirma que el pedido sigue en la cola en lugar de desaparecer con la solicitud fallida. Un segundo caso negativo publica un evento que no debe coincidir con la regla de EventBridge y confirma que el destino no relacionado no se ejecuta. Son pruebas de diseño en un entorno controlado, no comandos para ejecutar en una cuenta de producción.

:::predict Elija la familia de servicios
Un servicio de pago necesita almacenar pedidos en búfer para un trabajador que puede estar temporalmente desconectado, publicar un aviso de pedido completado a tres suscriptores independientes y enrutar eventos de servicios AWS por patrón de evento. ¿Qué tres servicios encajan con esas necesidades separadas?
Use Amazon SQS para la cola duradera de trabajo y consulta del consumidor, Amazon SNS para la difusión basada en temas y Amazon EventBridge para la coincidencia y el enrutamiento de eventos por patrón. Una sola cola no es un tema de difusión, y EventBridge no es la cola transaccional ordenada del trabajador.
:::

:::warning Los atributos de la cola no demuestran el estado exacto de entrega
Los recuentos de la cola SQS son aproximados. Son señales operativas de tendencia, no conteos autoritativos de transacciones de negocio completadas. No consuma mensajes para inspeccionar la acumulación, no deduzca finalización a partir de una cola vacía y no suponga que la semántica de la cola sustituye a la idempotencia en el consumidor.
:::

:::exam-lens Objetivo clf-3.8 del CLF-C02: identificar familias de servicios
SQS almacena trabajo en búfer, SNS publica hacia varios suscriptores y EventBridge empareja y enruta eventos. Connect atiende centros de contacto; SES gestiona correo electrónico. CodeBuild y CodePipeline respaldan compilación y entrega; X-Ray ayuda a rastrear solicitudes. WorkSpaces ofrece escritorios virtuales, Amplify respalda desarrollo y alojamiento de aplicaciones y AWS IoT Core conecta dispositivos IoT. Elija según la necesidad de comunicación o aplicación y verifique los resultados positivos y negativos sin exponer mensajes ni datos de producción.
:::


### Compruebe la ruta actual de instrumentación de X-Ray

AWS X-Ray sigue siendo el servicio de rastreo, pero sus SDK heredados y el daemon de X-Ray entraron en modo de mantenimiento el 25 de febrero de 2026. El cronograma actual de AWS indica que esos componentes heredados reciben únicamente correcciones de seguridad y no incorporan nuevas mejoras funcionales; no indica fecha de finalización. AWS recomienda soluciones OpenTelemetry para instrumentar aplicaciones y enviar trazas a X-Ray. Mantenga separados esos datos: elegir X-Ray como el servicio que recibe y muestra trazas no significa que una aplicación nueva deba empezar con el SDK heredado y el daemon. Un ticket de cambio para un servicio nuevo debe indicar la ruta de instrumentación OpenTelemetry, el destino de las trazas y el responsable que valida los mapas de servicio. Una aplicación heredada existente debe registrar su dependencia actual de paquete y daemon y planificar una migración compatible, sin tratar un aviso histórico de retirada como una fecha de fin vigente anunciada.
