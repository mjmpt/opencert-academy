---
id: sap-l-1.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.1
lang: es
title: 'Arquitecturas escalables y débilmente acopladas: elasticidad, desacoplamiento y diseño sin estado'
summary: Las instancias sin estado pueden sustituirse y añadirse sin perder el trabajo de las personas usuarias. Las colas convierten las ráfagas
  en trabajo pendiente que los consumidores despejan a su ritmo. La entrega al menos una vez exige que cada consumidor trate los duplicados con
  seguridad. Las dead letter queues impiden que los mensajes problemáticos detengan el flujo. La antigüedad y la profundidad de la cola son señales
  de escalado, no solo la CPU.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
- url: https://docs.aws.amazon.com/AWSSimpleQueueService/latest/SQSDeveloperGuide/welcome.html
  title: What is Amazon Simple Queue Service (AWS)
  checked: 2026-12-10
  expect:
  - simple queue service
- url: https://docs.aws.amazon.com/sns/latest/dg/welcome.html
  title: What is Amazon Simple Notification Service (AWS)
  checked: 2026-12-10
  expect:
  - simple notification service
- url: https://docs.aws.amazon.com/step-functions/latest/dg/welcome.html
  title: What is Step Functions (AWS)
  checked: 2026-12-10
  expect:
  - step functions
- url: https://docs.aws.amazon.com/wellarchitected/latest/framework/welcome.html
  title: AWS Well-Architected Framework (AWS)
  checked: 2026-12-10
  expect:
  - well-architected framework
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una plataforma de procesamiento de pedidos consulta una base de datos cada minuto para buscar pedidos nuevos. A fin de mes el consultor se retrasa, aparecen pedidos duplicados cuando dos trabajadores leen la misma fila, y un proveedor de pagos lento bloquea todo el flujo porque cada paso espera en una sola cadena síncrona. El equipo quiere que la plataforma absorba ráfagas, procese cada pedido una vez y permita que un fallo posterior en un paso reintente sin detener pedidos ajenos. Usted necesita un diseño que escale horizontalmente y desacople los pasos.
:::

## Lo que necesita saber

### Los niveles sin estado escalan horizontalmente

El escalado horizontal funciona cuando las instancias son intercambiables. Un servidor de aplicación sin estado no guarda sesión en disco local, ni una cola en memoria que solo él ve, ni un archivo subido que existe solo en su volumen. Las solicitudes llevan su estado, las sesiones viven en un almacén compartido como ElastiCache o DynamoDB, y los archivos viven en almacenamiento de objetos. Cualquier instancia sana tras un balanceador de carga puede atender entonces cualquier solicitud, el grupo de Auto Scaling añade instancias cuando crece la demanda, y una instancia fallida puede terminarse y sustituirse sin perder trabajo de las personas usuarias. La comprobación de estado del balanceador forma parte del contrato: debe probar la condición que importa, como la capacidad de llegar a la dependencia de la aplicación, no solo si un puerto está abierto.

La elasticidad también necesita límites sensatos. La capacidad mínima cubre la base y mantiene instancias listas para ráfagas súbitas. La capacidad máxima protege el coste y las conexiones posteriores. El seguimiento de objetivo sobre solicitudes por objetivo o sobre CPU mantiene la utilización cerca de un nivel elegido, mientras el escalado programado cubre picos previsibles diarios o de fin de mes. Las políticas de escalado reaccionan con retardo, así que un diseño que debe absorber un pico brusco necesita margen o una cola ante el nivel. El examen contrasta escalar horizontalmente, que añade instancias, con escalar verticalmente, que sustituye una instancia por una mayor. Escalar horizontalmente es la respuesta por defecto en la nube cuando la aplicación no tiene estado, porque además elimina un único punto de fallo.

### Desacoplamiento con colas, temas y flujos de trabajo

El acoplamiento débil significa que quien produce trabajo no necesita que el consumidor esté disponible en el mismo momento. Amazon SQS retiene mensajes hasta que un trabajador está listo, suaviza ráfagas y aísla a un consumidor lento de quien llama. Amazon SNS distribuye un evento a muchos suscriptores, como una cola, una función Lambda y un endpoint de correo, sin que el editor conozca la lista. Amazon EventBridge enruta eventos de servicios de AWS y aplicaciones por patrón hacia destinos elegidos. AWS Step Functions coordina una secuencia de pasos con reintentos, tiempos de espera e historial de ejecución visible, lo que encaja en flujos de pedidos de varios pasos mucho mejor que un bucle de consulta escrito a mano.

El desacoplamiento por sí solo no garantiza corrección. Una cola estándar entrega al menos una vez, así que los consumidores deben tratar duplicados de forma idempotente, por ejemplo registrando un identificador de pedido procesado antes de ejecutar efectos secundarios. Una cola FIFO conserva el orden para un ámbito definido y deduplica dentro de su ventana, con menor rendimiento. El tiempo de visibilidad debe cubrir el tiempo de procesamiento, y una dead letter queue captura los mensajes que fallan repetidamente para que el flujo principal siga avanzando y una persona operadora pueda inspeccionar el mensaje problemático. Step Functions añade sus propios ajustes de reintento y captura por estado. El punto de diseño para el escenario es que cada pedido se convierte en un mensaje con identificador, cada paso reintenta de forma independiente y una interrupción de pagos solo retrasa los pedidos que esperan pago.

### API y patrones de integración que permanecen débilmente acoplados

El estilo de integración debe coincidir con la interacción. La solicitud y respuesta síncrona sobre una API encaja cuando una persona usuaria espera una respuesta, siempre que se diseñen tiempos de espera, reintentos con retroceso y comportamiento de corte de circuito. La mensajería asíncrona encaja en trabajo que puede completarse después de confirmar a quien llama, como generar facturas o procesar imágenes. La integración orientada a eventos encaja en reacciones a hechos ya ocurridos, como un evento de pedido creado guardado en EventBridge o una notificación de evento de S3 que inicia procesamiento. Consultar una base de datos para buscar filas nuevas es el patrón más débil de esta lista: acopla el consumidor a un esquema, desperdicia consultas y crea el problema de lecturas duplicadas del escenario.

Los contratos protegen el acoplamiento débil con el tiempo. Versione eventos y mensajes, mantenga identificadores estables y haga consumidores tolerantes a campos opcionales añadidos. Los registros de esquemas y los contratos de consumidor ayudan cuando muchos equipos producen y consumen los mismos flujos. La contrapresión necesita una respuesta deliberada: las alarmas de profundidad de cola activan el escalado de consumidores, y si la profundidad sigue creciendo, el diseño descarta o retrasa trabajo de menor prioridad en lugar de fallar cada solicitud. La observabilidad cierra el bucle. La antigüedad de cola, el retraso del consumidor, los recuentos de reintentos y las llegadas a la dead letter queue son las métricas que indican si el desacoplamiento funciona o solo oculta una sobrecarga hasta llenar la cola.

## Cómo funciona en la práctica

Rehaga el flujo de pedidos como una canalización asíncrona. El bloque de comandos crea primero las primitivas de escalado y luego la cola que absorbe la ráfaga.

```bash
aws autoscaling create-auto-scaling-group \
  --auto-scaling-group-name orders-web \
  --min-size 2 --max-size 20 --desired-capacity 4 \
  --vpc-zone-identifier subnet-111aaa,subnet-222bbb \
  --target-group-arns arn:aws:elasticloadbalancing:us-east-1:111122223333:targetgroup/orders/abc123
aws sqs create-queue --queue-name orders.fifo --attributes FifoQueue=true,ContentBasedDeduplication=false
```

Paso 1: haga sin estado el nivel web. Mueva sesiones a un almacén compartido y subidas a S3, y dé al balanceador de carga una comprobación de estado que verifique que la aplicación puede leer su configuración. El grupo de Auto Scaling abarca ahora dos subredes en Availability Zones distintas con un mínimo de dos instancias.

Paso 2: sustituya la consulta a base de datos por una cola. El servicio de admisión escribe el pedido una vez, publica un mensaje con un identificador de pedido estable y devuelve de inmediato una respuesta de aceptación. Los trabajadores reclaman mensajes, procesan de forma idempotente comprobando el identificador y borran el mensaje solo después de que el efecto secundario tenga éxito.

Paso 3: coordine el flujo de varios pasos o mantenga los pasos como consumidores de cola independientes con reintentos por paso. Configure una dead letter queue por cada cola de procesamiento, alarme por antigüedad del mensaje más antiguo y escale consumidores desde la profundidad de cola, no solo desde la CPU.

Paso 4: pruebe los casos de fallo que motivaron el rediseño. Detenga el paso de pago y confirme que los pedidos nuevos siguen entrando en la cola. Envíe dos veces el mismo mensaje de pedido y confirme que el segundo procesamiento es una no operación. Termine una instancia en mitad de una ráfaga y confirme que el grupo la sustituye mientras la cola absorbe el hueco.

### Comparación

| Patrón | Úselo cuando | Vigile |
| --- | --- | --- |
| Llamada a API síncrona | Quien llama necesita el resultado ahora para continuar | Tiempos de espera, reintentos sin retroceso, fallo en cascada |
| Trabajo basado en cola | El trabajo puede terminar tras la confirmación, hay ráfagas | Entrega duplicada, así que los consumidores deben ser idempotentes |
| Publicar y suscribir | Un hecho debe llegar a muchos consumidores independientes | Retraso de suscriptores y endpoints lentos |
| Flujo orquestado | Muchos pasos con reintentos e historial visible | Límites de tamaño de estado y diseño de pasos largos |
| Consulta a base de datos | Una restricción heredada no deja alternativa | Consultas desperdiciadas y lecturas duplicadas |

### Revisión resuelta: verificar el límite de responsabilidad del pedido en cada traspaso

El duplicado informado demuestra que la consulta actual de la base de datos no define un límite seguro de responsabilidad. Una cola puede absorber un aumento repentino y permitir que los pagos se reintenten por separado, pero la entrega de mensajes por sí sola no garantiza que el efecto comercial ocurra una sola vez. Asigna a cada pedido un identificador estable, haz que el consumidor registre o consulte ese identificador antes de aplicar el efecto y que, ante una entrega repetida, devuelva el resultado ya conocido. En un ensayo de preparación, pausa la dependencia de pagos mientras se siguen aceptando pedidos nuevos. La profundidad de la cola y la antigüedad del mensaje más antiguo deben aumentar de forma visible, mientras se siguen aceptando los pedidos no relacionados. Restablece la dependencia y verifica que los procesos vacíen el atraso sin generar cobros duplicados. Inspecciona también la ruta de mensajes fallidos con un mensaje deliberadamente inválido y confirma que un operador pueda identificarlo, corregirlo y volver a procesarlo según el procedimiento documentado. Estas comprobaciones vinculan el escalado horizontal y el desacoplamiento con un comportamiento observable. Evitan tratar una cola, una configuración de reintentos o un diagrama de flujo como prueba de que el procesamiento comercial ocurre exactamente una vez.

:::predict Al cierre de mes crece la cola de pedidos mientras vencen por tiempo de espera las llamadas de pago, y al volver a procesar un mensaje se crea un segundo registro del pedido. ¿Qué debe cambiar y medir el equipo antes de la implementación?
Asigna a cada pedido una clave de idempotencia estable y haz que el consumidor detecte un efecto ya completado antes de volver a escribir o cobrar. Mantén los reintentos de pago aislados de la recepción de pedidos, supervisa la antigüedad del mensaje más antiguo y la profundidad de la cola, y ensaya una interrupción de la dependencia seguida de la recuperación del atraso. Confirma que los pedidos no relacionados continúen y que no vuelvan a producirse duplicados.
:::

```oca-lab
{
  "id": "sap-c03-order-decoupling-recovery",
  "type": "branch",
  "title": "Mantener disponible la recepción de pedidos durante una interrupción de pagos",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La importación mensual aumenta el volumen de pedidos, vencen por tiempo de espera las solicitudes de pago y las consultas periódicas a la base de datos empiezan a retrasarse. ¿Cuál es la primera medida de diseño?",
      "choices": [
        {
          "label": "Coloca los pedidos aceptados en una cola con identificadores de pedido estables y luego permite que los procesos de pago reintenten por separado.",
          "verdict": "best",
          "outcome": "La recepción puede confirmar que el trabajo quedó guardado de forma duradera mientras la demora de pagos queda aislada en el atraso de su consumidor.",
          "explain": "Una cola absorbe aumentos repentinos y separa al solicitante de una dependencia posterior. Se necesitan identificadores estables porque aún puede haber reintentos o entregas duplicadas.",
          "next": "second"
        },
        {
          "label": "Aumenta la frecuencia de consulta y extiende el tiempo de espera de la solicitud síncrona para que cada pedido espere el pago.",
          "verdict": "avoid",
          "outcome": "Más lecturas de la base de datos agregan carga, mientras los solicitantes siguen acoplados al proveedor que ya está agotando el tiempo de espera.",
          "explain": "Consultar más rápido no resuelve la contención entre procesos y esperar más no aísla la falla de pagos. El trabajo desacoplado y los reintentos controlados responden a la evidencia."
        }
      ]
    },
    "second": {
      "prompt": "Después de poner los pedidos en cola, el mismo mensaje se entrega otra vez durante la recuperación. ¿Qué debe verificarse en el consumidor?",
      "choices": [
        {
          "label": "Da por hecho que la cola garantiza una sola entrega y cierra el incidente si se confirma el mensaje.",
          "verdict": "avoid",
          "outcome": "El consumidor aún puede recibir un duplicado, y confirmar el mensaje no demuestra que el pedido se haya procesado una sola vez.",
          "explain": "La aplicación debe tolerar entregas duplicadas en vez de inferir un resultado comercial exactamente una vez a partir de la confirmación de la cola. Verifica el efecto y su registro de idempotencia."
        },
        {
          "label": "Consulta un registro de idempotencia estable antes de aplicar el efecto al pedido o al pago, y revisa la antigüedad del atraso mientras vuelves a procesar los mensajes.",
          "verdict": "best",
          "outcome": "La entrega repetida no repite el efecto comercial, y los operadores pueden ver si la recuperación está vaciando la cola.",
          "explain": "La entrega de la cola y los reintentos pueden repetir un mensaje. El consumidor debe hacer seguro el procesamiento repetido, mientras la antigüedad y la profundidad muestran el estado de la recuperación."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Mantener la sesión o archivos subidos en disco local, lo que bloquea el escalado horizontal y pierde datos al sustituir una instancia.
- Suponer que una cola estándar entrega exactamente una vez. No es así, así que consumidores no idempotentes crean pedidos duplicados.
- Ajustar un tiempo de visibilidad menor que el tiempo de procesamiento, lo que reentrega un mensaje mientras aún se trabaja en él.
- Escalar solo por CPU y perder la señal real, que es la profundidad y antigüedad de la cola.
- Permitir que un paso posterior lento bloquee la admisión, en lugar de aislarlo tras su propia cola con reintentos.
:::

:::exam-lens Enfoque del examen
- Haga sin estado los niveles de aplicación para poder añadir, retirar y sustituir instancias libremente.
- Use colas para absorber ráfagas y temas o buses de eventos para distribuir sin acoplar editores a consumidores.
- Diseñe consumidores idempotentes, dead letter queues y tiempos de visibilidad para sistemas de mensajes.
- Escale consumidores desde señales de cola y niveles web desde carga de solicitudes, con máximos que protejan el coste.
- Reserve las llamadas síncronas para interacciones donde quien llama realmente necesita la respuesta.
:::

## Resumen

- Las instancias sin estado pueden sustituirse y añadirse sin perder el trabajo de las personas usuarias.
- Las colas convierten las ráfagas en trabajo pendiente que los consumidores despejan a su ritmo.
- La entrega al menos una vez exige que cada consumidor trate los duplicados con seguridad.
- Las dead letter queues impiden que los mensajes problemáticos detengan el flujo.
- La antigüedad y la profundidad de la cola son señales de escalado, no solo la CPU.
