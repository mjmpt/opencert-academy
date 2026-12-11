---
id: sap-l-1.1b
exam: sap-c03
lang: es
title: "Arquitecturas escalables y débilmente acopladas: elasticidad, desacoplamiento y diseño sin estado"
summary: "['Las instancias sin estado pueden sustituirse y añadirse sin perder el trabajo de las personas usuarias.', 'Las colas convierten las ráfagas en trabajo pendiente que los consumidores despejan a su ritmo.', 'La entrega al menos una vez exige que cada consumidor trate los duplicados con seguridad.', 'Las dead letter queues impiden que los mensajes problemáticos detengan el flujo.', 'La antigüedad y la profundidad de la cola son señales de escalado, no solo la CPU.']"
---

## Escenario

Una plataforma de procesamiento de pedidos consulta una base de datos cada minuto para buscar pedidos nuevos. A fin de mes el consultor se retrasa, aparecen pedidos duplicados cuando dos trabajadores leen la misma fila, y un proveedor de pagos lento bloquea todo el flujo porque cada paso espera en una sola cadena síncrona. El equipo quiere que la plataforma absorba ráfagas, procese cada pedido una vez y permita que un fallo posterior en un paso reintente sin detener pedidos ajenos. Usted necesita un diseño que escale horizontalmente y desacople los pasos.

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

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Mantener la sesión o archivos subidos en disco local, lo que bloquea el escalado horizontal y pierde datos al sustituir una instancia.
- Suponer que una cola estándar entrega exactamente una vez. No es así, así que consumidores no idempotentes crean pedidos duplicados.
- Ajustar un tiempo de visibilidad menor que el tiempo de procesamiento, lo que reentrega un mensaje mientras aún se trabaja en él.
- Escalar solo por CPU y perder la señal real, que es la profundidad y antigüedad de la cola.
- Permitir que un paso posterior lento bloquee la admisión, en lugar de aislarlo tras su propia cola con reintentos.

## Enfoque del examen

- Haga sin estado los niveles de aplicación para poder añadir, retirar y sustituir instancias libremente.
- Use colas para absorber ráfagas y temas o buses de eventos para distribuir sin acoplar editores a consumidores.
- Diseñe consumidores idempotentes, dead letter queues y tiempos de visibilidad para sistemas de mensajes.
- Escale consumidores desde señales de cola y niveles web desde carga de solicitudes, con máximos que protejan el coste.
- Reserve las llamadas síncronas para interacciones donde quien llama realmente necesita la respuesta.

## Resumen

- Las instancias sin estado pueden sustituirse y añadirse sin perder el trabajo de las personas usuarias.
- Las colas convierten las ráfagas en trabajo pendiente que los consumidores despejan a su ritmo.
- La entrega al menos una vez exige que cada consumidor trate los duplicados con seguridad.
- Las dead letter queues impiden que los mensajes problemáticos detengan el flujo.
- La antigüedad y la profundidad de la cola son señales de escalado, no solo la CPU.
