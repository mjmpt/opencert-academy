---
id: ace-l-2.2c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: es
title: "Pub/Sub y Dataflow: mover y procesar datos"
summary: "Planifique la mensajería con temas y suscripciones de Pub/Sub, y el procesamiento por lotes o en streaming con Dataflow y BigQuery."
origin: ai-draft
sources:
  - url: https://cloud.google.com/pubsub/docs/overview
    title: "Pub/Sub overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["pub/sub", "subscription"]
  - url: https://cloud.google.com/dataflow/docs/overview
    title: "Dataflow overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["dataflow", "apache beam"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El minorista quiere que los eventos de pedidos lleguen a tres consumidores a la vez: el sistema del almacén, un servicio de correo y una canalización de análisis. Los picos de pedidos durante las rebajas no deben perder eventos, y el equipo de análisis quiere los eventos en BigQuery en menos de un minuto. Un trabajo nocturno aparte debe limpiar un archivo grande de Cloud Storage y cargarlo en BigQuery. Tiene que diseñar el flujo con servicios gestionados.
:::

## Mensajería Pub/Sub y canalizaciones Dataflow
### Pub/Sub

**Pub/Sub** es un servicio de mensajería global y gestionado. Los publicadores envían **mensajes** a un **tema**. Cada **suscripción** conectada al tema recibe su propia copia de cada mensaje, así que añadir un consumidor no afecta a los demás. Pub/Sub desacopla a los emisores de los receptores y absorbe las ráfagas.

Tipos de suscripción:

| Tipo | Entrega | Uso |
|---|---|---|
| Pull | El suscriptor pide los mensajes | Workers que controlan su propio ritmo |
| Push | Pub/Sub envía a un endpoint HTTPS | Servicios y funciones de Cloud Run |
| Suscripción de BigQuery | Escribe directamente en una tabla | Enviar datos a analítica en streaming sin código |
| Suscripción de Cloud Storage | Escribe lotes de mensajes en archivos | Archivado |

Comportamientos clave:

- La entrega es **al menos una vez** por defecto. Un mensaje puede llegar más de una vez, así que los consumidores deben ser idempotentes. La entrega exactamente una vez está disponible como opción para las suscripciones pull.
- Un suscriptor debe **confirmar** un mensaje dentro del **plazo de confirmación**, o Pub/Sub lo vuelve a entregar.
- Un **tema de mensajes fallidos** (dead-letter) recoge los mensajes que fallan tras un número de intentos definido, para que un mensaje envenenado no bloquee el flujo.
- El orden es opcional: defina una **clave de orden** si los mensajes de una misma clave deben llegar en orden.
- Los mensajes se retienen en suscripciones sin entregar durante un periodo configurable (por defecto siete días para la retención de suscripciones).

### Dataflow

**Dataflow** es un servicio gestionado que ejecuta canalizaciones de **Apache Beam** para datos por lotes y en streaming. Escribe la canalización una vez y Dataflow aprovisiona los workers, los escala automáticamente y gestiona los reintentos. Lee de fuentes como Pub/Sub, Cloud Storage y BigQuery, transforma los datos (analizar, filtrar, agrupar en ventanas, agregar) y escribe en destinos. Las **plantillas proporcionadas por Google** cubren trabajos habituales, por ejemplo de Pub/Sub a BigQuery o de texto de Cloud Storage a BigQuery, así que puede ejecutarlas sin escribir código.

### Servicios de procesamiento relacionados

| Servicio | Cuándo elegirlo |
|---|---|
| Dataflow | Canalizaciones de streaming o por lotes personalizadas o con plantilla, sin servidor |
| Dataproc | Trabajos existentes de Spark y Hadoop, clústeres gestionados |
| Consultas SQL de BigQuery y consultas programadas | Transformaciones que puede expresar SQL |
| Cloud Composer | Orquestar muchas tareas con Apache Airflow |
| Funciones de Cloud Run | Procesamiento ligero por mensaje |

## Conectar una ingestión basada en eventos

Cree el tema y tres suscripciones, una por consumidor. La suscripción de análisis escribe directamente en BigQuery:

```bash
gcloud pubsub topics create orders

gcloud pubsub subscriptions create orders-warehouse --topic=orders \
  --ack-deadline=60 --dead-letter-topic=orders-dlq --max-delivery-attempts=5

gcloud pubsub subscriptions create orders-email --topic=orders \
  --push-endpoint=https://email-svc-abc123-ez.a.run.app/events \
  --push-auth-service-account=pubsub-push-sa@ecom-web-dev-4822.iam.gserviceaccount.com

gcloud pubsub subscriptions create orders-analytics --topic=orders \
  --bigquery-table=ecom-data-dev-4823:clickstream.orders --use-topic-schema
```

El tema de mensajes fallidos debe existir primero, y el agente de servicio de Pub/Sub necesita permiso para publicar en él y para confirmar desde la suscripción de origen. Una suscripción de BigQuery necesita que el agente de servicio tenga BigQuery Data Editor sobre el conjunto de datos.

Publique un mensaje de prueba y recójalo de la suscripción del almacén:

```bash
gcloud pubsub topics publish orders --message='{"order_id":"A1001","total":59.90}' --attribute=region=eu
gcloud pubsub subscriptions pull orders-warehouse --auto-ack --limit=1
```

Para la limpieza nocturna de archivos, use una plantilla de Dataflow proporcionada por Google. Este ejemplo carga texto de Cloud Storage en BigQuery usando una función de JavaScript para limpiarlo:

```bash
gcloud dataflow jobs run nightly-clean \
  --gcs-location=gs://dataflow-templates-europe-west4/latest/GCS_Text_to_BigQuery \
  --region=europe-west4 \
  --parameters=inputFilePattern=gs://retail-landing/nightly/*.csv,\
JSONPath=gs://retail-landing/schema.json,\
outputTable=ecom-data-dev-4823:clickstream.clean,\
bigQueryLoadingTemporaryDirectory=gs://retail-landing/tmp,\
javascriptTextTransformGcsPath=gs://retail-landing/clean.js,\
javascriptTextTransformFunctionName=transform
```

El trabajo se ejecuta como una cuenta de servicio de worker. Dé a esa cuenta acceso de lectura al bucket y acceso de escritura al conjunto de datos, y evite usar la cuenta predeterminada de Compute Engine.

Para comprobar el estado del streaming, vigile la métrica **antigüedad del mensaje más antiguo sin confirmar** de cada suscripción en Cloud Monitoring. Si crece, los consumidores van más lentos que los publicadores.

### Juntando todo

```
Order service --publish--> Pub/Sub topic "orders"
                               |-- pull sub --> warehouse workers
                               |-- push sub --> email Cloud Run service
                               |-- BigQuery sub --> clickstream.orders
```

Los temas de mensajes fallidos y la monitorización completan el diseño. Este patrón es una integración basada en eventos, que escala sin cambiar el servicio de pedidos cuando se añade un cuarto consumidor.

### Diseñar la canalización de pedidos de extremo a extremo

Recorre lo que pasa durante una venta. Llegan diez mil pedidos en un minuto. El servicio de pedidos publica cada evento y responde deprisa, porque publicar es barato y no espera a los consumidores. Los workers del almacén leen a su propio ritmo. Si se retrasan, los mensajes esperan en el acumulado de la suscripción, hasta el periodo de retención, y no se pierde nada. El servicio de correo es un endpoint push en Cloud Run, que escala instancias según la tasa de envío, y Pub/Sub frena la entrega cuando el endpoint devuelve errores. La suscripción de análisis escribe filas en BigQuery sin ningún código que mantener.

Ahora considera los fallos. Un mensaje de pedido malformado hace que el worker del almacén falle en cada intento. Tras cinco intentos, el mensaje pasa al tema de mensajes fallidos, donde salta una alerta y un ingeniero lo revisa más tarde. Si cambia el esquema de la tabla de BigQuery, la suscripción de BigQuery empieza a fallar, y los mensajes se quedan en la suscripción hasta que se corrija o hasta que caduquen. Es posible repetir: Pub/Sub puede hacer **seek** de una suscripción a una marca de tiempo o a una instantánea para volver a entregar mensajes tras corregir un error, siempre que los mensajes estén dentro de la retención.

Compárelo con las alternativas. Una llamada directa del servicio de pedidos a cada consumidor los acopla y falla cuando cualquier consumidor va lento. Una cola de Cloud Tasks es mejor cuando necesita controlar la tasa y los reintentos para un único destino. Workflows orquesta una secuencia de pasos con estado. Elija Pub/Sub cuando muchos consumidores independientes necesitan el mismo evento.

El coste y la ubicación también importan. Pub/Sub se factura por el volumen de datos publicados y entregados, y los mensajes permanecen en la red de Google, lo que lo hace consciente de la región por defecto mediante las políticas de almacenamiento de mensajes. Puede restringir dónde se guardan los mensajes para cumplir las reglas de residencia. Dataflow factura los recursos de worker usados por segundo, así que las tareas de streaming que funcionan todo el día necesitan workers bien dimensionados y límites de autoescalado.

## Puntos críticos operativos

- **Suponer exactamente una vez por defecto.** Prevé los duplicados con manejadores idempotentes o identificadores de mensaje.
- **No definir un tema de mensajes fallidos.** Un solo mensaje malformado puede reintentarse para siempre.
- **Plazo de confirmación demasiado corto.** Los mensajes se vuelven a entregar mientras todavía se procesan. Amplía el plazo o confirma solo cuando termine.
- **Usar push hacia un endpoint que devuelve errores durante un despliegue.** Pub/Sub reintenta con espera creciente, así que haga el endpoint resistente.
- **Escribir una canalización personalizada cuando existe una plantilla.** Use primero las plantillas.
- **Ignorar el acumulado de la suscripción.** Configure una alerta sobre la antigüedad del mensaje más antiguo sin confirmar.

:::warning Pub/Sub garantiza una entrega al menos una vez
Durante los reintentos o el reinicio de un trabajador, los suscriptores posteriores pueden recibir el mismo mensaje de Pub/Sub más de una vez. Diseñe los manejadores de Cloud Run y los pipelines de **Dataflow** para que sean **idempotentes**. Por ejemplo, use un ID de evento único o una clave de actualización para que una entrega duplicada nunca cobre dos veces ni inserte filas repetidas.
:::

:::predict Un servicio de informes espera que cada evento publicado active, de forma independiente, tanto un pipeline de archivo en BigQuery como un servicio de alertas de Slack en tiempo real. ¿Cómo debe estructurar Pub/Sub?
Asocie **dos suscripciones independientes** al mismo **tema de Pub/Sub**: una para el pipeline de archivo y otra para el manejador de alertas. Cada suscripción recibe su propia copia independiente de todos los mensajes publicados en ese tema.
:::

:::exam-lens Qué evalúa el examen
- Elija Pub/Sub para mensajería desacoplada, asíncrona y de difusión a varios destinos.
- Elija pull o push según quién controla el ritmo.
- Reconoce Dataflow como el servicio gestionado de Beam para lotes y streaming.
- Elija una suscripción de BigQuery o una plantilla de Dataflow para llevar streams a BigQuery.
- Lea las métricas de acumulado y de antigüedad para diagnosticar consumidores lentos.
:::
