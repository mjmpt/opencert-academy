---
id: clf-l-3.8
exam: clf-c02
lang: es
title: "Otros servicios en el alcance: mensajería, aplicaciones de negocio, herramientas para desarrolladores, computación para el usuario final e IoT"
summary: "SQS, SNS y EventBridge para desacoplar, Amazon Connect y Amazon SES para necesidades de negocio, CodeBuild, CodePipeline y X-Ray para desarrolladores, WorkSpaces, Amplify y AWS IoT Core."
---

## Escenario

El servicio de pedidos de una empresa de comercio electrónico se cae cada vez que el sistema del almacén va lento, porque cada pedido espera la respuesta del almacén antes de confirmarle algo al cliente. El servicio de atención al cliente quiere un centro de llamadas en la nube en lugar de su antiguo sistema telefónico. Marketing necesita enviar correos de confirmación de pedidos a gran escala. Unos contratistas de otro país necesitan un escritorio de Windows con las herramientas de la empresa, sin que se les envíen portátiles. Los desarrolladores quieren compilaciones automatizadas y una forma de ver qué parte del proceso de pago es lenta. El equipo de plataforma recibe las cinco peticiones en una misma reunión de planificación de sprint.

## Lo que necesita saber
### Integración de aplicaciones

Desacoplar significa que los componentes se comunican a través de un búfer o un intermediario (broker) en lugar de llamarse directamente. Si una parte se ralentiza o falla, las demás siguen funcionando.

| Servicio | Patrón | Cómo funciona | Ejemplo |
|---|---|---|---|
| **Amazon SQS** | **Cola** | Un productor envía mensajes a una cola; un consumidor los extrae cuando está listo y los borra después de procesarlos | Los pedidos esperan en una cola hasta que el almacén los toma |
| **Amazon SNS** | **Publicación y suscripción** | Un editor envía un mensaje a un tema; SNS entrega copias a cada suscriptor (correo, SMS, HTTP, SQS, Lambda) | "Pedido enviado" llega al cliente y a analítica a la vez |
| **Amazon EventBridge** | **Bus de eventos** | Los eventos de servicios de AWS, de sus aplicaciones y de socios SaaS se comparan con reglas y se enrutan a destinos | Cuando falla un pago, se inicia una función de Lambda |

SQS ofrece **colas estándar** con un rendimiento muy alto y **colas FIFO** que mantienen el orden y procesan cada mensaje una vez. Una cola conserva los mensajes durante un periodo de retención que usted fija, así que un consumidor lento se pone al día más tarde en lugar de perder trabajo.

### Aplicaciones de negocio

- **Amazon Connect** es un centro de contacto en la nube para voz y chat. Paga por lo que usa, sin hardware telefónico. Puede usar bots de Amazon Lex para el autoservicio.
- **Amazon Simple Email Service (Amazon SES)** envía correos transaccionales y de marketing a gran escala, y también puede recibir correos.

### Herramientas para desarrolladores

| Servicio | Función |
|---|---|
| **AWS CodeBuild** | Compila el código fuente, ejecuta pruebas y genera artefactos de compilación, sin servidores de compilación que administrar |
| **AWS CodePipeline** | Automatiza el flujo de publicación desde el código fuente hasta la compilación, la prueba y el despliegue |
| **AWS CodeDeploy** | Automatiza los despliegues en EC2, servidores locales, Lambda y ECS |
| **AWS X-Ray** | Traza las peticiones a través de una aplicación distribuida para encontrar componentes lentos o con fallos |

### Computación para el usuario final

- **Amazon WorkSpaces** ofrece escritorios virtuales, de Windows o Linux, a los que los usuarios se conectan desde casi cualquier dispositivo. Los datos se quedan en AWS, no en el dispositivo.
- La familia WorkSpaces también incluye la transmisión de aplicaciones, que envía aplicaciones de escritorio individuales a un navegador, y **Amazon WorkSpaces Secure Browser**, un navegador administrado para acceder a sitios web internos y aplicaciones SaaS desde dispositivos no administrados.

### Front end, móvil e IoT

- **AWS Amplify** construye, aloja y escala aplicaciones web, con una base de datos Postgres administrada e inicio de sesión de usuarios conectado a servicios de AWS.
- **AWS AppSync** ofrece APIs GraphQL administradas para aplicaciones.
- **AWS IoT Core** conecta dispositivos a la nube, les permite enviar y recibir mensajes de forma segura, y enruta sus datos a otros servicios de AWS.

### Habilitación de clientes

La lista de tareas también incluye la habilitación de clientes, es decir, AWS Support. Se trata en la lección de soporte.

### Por qué importa desacoplar para la fiabilidad

En un diseño fuertemente acoplado, cada llamada espera a que responda el siguiente componente. Un almacén lento hace que el servicio de pedidos vaya lento, y un almacén caído hace que el servicio de pedidos se caiga. Una cola rompe esa cadena. El servicio de pedidos solo necesita que la cola acepte el mensaje, y SQS es un servicio administrado y de alta disponibilidad, así que el servicio de pedidos sigue funcionando durante la caída del almacén. Este es el principio de diseño de desacoplar componentes del Well-Architected Framework, aplicado con un servicio administrado en lugar de código a medida.

### Cómo encajan las herramientas para desarrolladores

Un flujo de publicación típico empieza cuando un desarrollador fusiona su código. CodePipeline detecta el cambio en el repositorio de código fuente e inicia la canalización. CodeBuild compila el código y ejecuta las pruebas unitarias. Si las pruebas pasan, CodeDeploy u otra acción de despliegue distribuye la nueva versión, a menudo primero a una fase de prueba y después a producción tras una aprobación. X-Ray muestra después cómo se comporta la nueva versión con tráfico real. Cada herramienta hace un trabajo, y juntas sustituyen una lista manual de publicación.

## Cómo funciona en la práctica

El equipo de plataforma responde a las cinco peticiones.

```text
Petición                       Servicio                  Notas
El servicio de pedidos falla   Cola de Amazon SQS        El servicio de pedidos envía, el almacén consulta
Notificaciones de pedidos      Tema de Amazon SNS        Correo al cliente más cola de analítica
Centro de llamadas en la nube  Amazon Connect            Bot de Lex para "dónde está mi pedido"
Correos de confirmación        Amazon SES                Dominio de envío verificado
Escritorios de contratistas    Amazon WorkSpaces         Paquete de Windows, imagen con herramientas de la empresa
Compilaciones y pago lento     CodePipeline, CodeBuild,  Canalización en cada fusión;
                               AWS X-Ray                 trazas de las peticiones de pago
```

### Desacoplar el servicio de pedidos

Antes, el servicio de pedidos llamaba a la API del almacén y esperaba. Ahora escribe un mensaje en una cola y confirma el pedido al cliente de inmediato.

```text
aws sqs send-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --message-body '{"order":"A-1042","items":3}'
```

El trabajador del almacén consulta la cola, procesa cada pedido y borra el mensaje:

```text
aws sqs receive-message --queue-url https://sqs.eu-west-1.amazonaws.com/111122223333/orders --wait-time-seconds 20
```

Si el almacén va lento, los mensajes esperan en la cola. El servicio de pedidos ya no se cae, y no se pierde ningún pedido.

### Difusión con SNS

Cuando un pedido se envía, el almacén publica un mensaje en un tema de SNS. El tema tiene dos suscriptores: un punto de correo para el cliente y una cola de SQS para analítica. Una publicación, dos entregas, y añadir un tercer suscriptor más adelante no requiere cambios de código en el almacén.

### Encontrar el paso lento del proceso de pago

Los desarrolladores activan el trazado de X-Ray para la API de pago y sus funciones de Lambda. El mapa de servicios de X-Ray muestra que el 80 por ciento del tiempo del pago se gasta esperando una llamada de cálculo de impuestos, que el equipo guarda en caché.

## Errores comunes

- **Usar SNS cuando un consumidor debe procesar cada mensaje a su propio ritmo.** SNS empuja; SQS almacena hasta que el consumidor extrae.
- **Usar SQS para enviar un mensaje a muchos receptores.** Use la difusión de SNS a varias colas o puntos de conexión.
- **Confundir EventBridge con SQS.** EventBridge enruta eventos por reglas hacia destinos; SQS almacena mensajes para un consumidor.
- **Elegir WorkSpaces cuando los usuarios solo necesitan una aplicación o un navegador.** La transmisión de aplicaciones o WorkSpaces Secure Browser pueden encajar mejor.
- **Pensar que X-Ray compila código.** X-Ray traza peticiones; CodeBuild compila y CodePipeline orquesta las publicaciones.

## Enfoque del examen

- Elegir SQS, SNS o EventBridge para desacoplar, difundir o enrutar eventos.
- Reconocer Amazon Connect para centros de contacto y Amazon SES para correo electrónico.
- Relacionar CodeBuild, CodePipeline, CodeDeploy y X-Ray con sus funciones.
- Identificar WorkSpaces y WorkSpaces Secure Browser para la computación del usuario final.
- Conocer AWS Amplify para alojar y escalar aplicaciones web con base de datos e inicio de sesión administrados, y AWS IoT Core para conectar dispositivos.

## Resumen

- SQS pone en cola los mensajes para que los componentes trabajen a su ritmo; SNS entrega un mensaje a muchos suscriptores.
- EventBridge enruta eventos de AWS, de sus aplicaciones y de socios SaaS mediante reglas.
- Amazon Connect es un centro de contacto en la nube; Amazon SES envía correos a gran escala.
- CodeBuild compila, CodePipeline automatiza las publicaciones y X-Ray traza las peticiones.
- WorkSpaces ofrece escritorios virtuales; Amplify construye y aloja aplicaciones web; IoT Core conecta dispositivos.
