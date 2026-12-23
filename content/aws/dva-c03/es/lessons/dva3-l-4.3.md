---
id: dva3-l-4.3
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.3
lang: es
title: 'Optimizar aplicaciones: caché, memoria y concurrencia de Lambda, y patrones de mensajería'
summary: 'Haga las aplicaciones más rápidas y baratas: caché de API Gateway y de CloudFront, ajuste de memoria de Lambda y concurrencia aprovisionada, rutas de lectura de DynamoDB y ElastiCache, y procesamiento por lotes y asíncrono con SQS.'
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
- url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/understanding-the-cache-key.html
  title: Understand the cache key (CloudFront)
  checked: 2026-12-13
  expect:
  - cache key
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
  title: Configure Lambda function memory
  checked: 2026-12-13
  expect:
  - memory
  - cpu
- url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-concurrency.html
  title: Configuring reserved concurrency for a function
  checked: 2026-12-13
  expect:
  - provisioned concurrency
- url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/view-lambda-recommendations.html
  title: Viewing Lambda function recommendations (Compute Optimizer)
  checked: 2026-12-13
  expect:
  - lambda
  - memory
- url: https://docs.aws.amazon.com/lambda/latest/dg/services-sqs-errorhandling.html
  title: Handling errors for an SQS event source in Lambda
  checked: 2026-12-13
  expect:
  - partial batch
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to identify optimization opportunities
  - Detect performance bottlenecks by using AWS services
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding
---

:::brief El aumento de tráfico dispara costes de cómputo y latencia de cola
La API del catálogo de productos atiende 2.000 solicitudes por segundo en los picos. La mayoría lee los mismos 500 productos más populares. La factura mensual muestra que el coste de lectura de Lambda y de DynamoDB crece más deprisa que el tráfico, la latencia p99 es de 900 ms tras cada despliegue y una función de importación nocturna agota el tiempo con archivos grandes. El ticket del responsable de ingeniería dice: "Reducir un tercio el coste del catálogo y mantener la p99 por debajo de 300 ms, sin reescribir nada." Esta lección cubre las herramientas de optimización que se espera que conozca un desarrollador y cómo medir su efecto.
:::

## Optimizar con caché, ajuste de memoria Lambda, concurrencia y mensajería

### Medir primero

La optimización parte de datos: métricas de CloudWatch (`Duration`, `ConcurrentExecutions` y `Throttles` de Lambda; `Latency`, `CacheHitCount` y `CacheMissCount` de API Gateway; capacidad consumida de DynamoDB), trazas de X-Ray para ver dónde se va el tiempo y las líneas `REPORT` de Lambda para la memoria usada y la duración de inicialización. AWS Compute Optimizer analiza las funciones de Lambda y recomienda tamaños de memoria a partir de su historial.

### Capas de caché

| Capa | Qué guarda en caché | Ajustes clave | Ideal para |
|---|---|---|---|
| CloudFront | Respuestas HTTP en los puntos de presencia (edge) | Política de caché (TTL, clave de caché: encabezados, cookies, parámetros de consulta) | Respuestas GET públicas y cacheables, activos estáticos |
| Caché de API Gateway (etapa de REST API) | Respuestas de los endpoints por etapa | TTL por defecto 300 s, máximo 3600 s; parámetros de la clave de caché; capacidad | Llamadas repetidas e idénticas a la API |
| ElastiCache (Redis OSS, Valkey, Memcached) | Cualquier dato que su código guarde ahí | TTL, desalojo, tamaño del clúster | Sesiones, resultados calculados, resultados de consultas a bases de datos |
| DynamoDB Accelerator (DAX) | Elementos y resultados de consultas de DynamoDB | TTL de la caché de elementos y de consultas | Tablas de DynamoDB con muchas lecturas, lecturas de microsegundos |
| Caché dentro de la función | Datos en variables globales del entorno de ejecución de Lambda | Su propia caducidad | Configuración, tokens, búsquedas pequeñas reutilizadas entre invocaciones |

La caché de API Gateway se aplica por defecto a los métodos `GET` cuando la activa en una etapa, se factura por hora según el tamaño de la caché y es de mejor esfuerzo (best-effort). Los clientes pueden enviar `Cache-Control: max-age=0` para saltarse la caché solo si lo permite y lo autoriza. La **clave de caché** decide qué hace que dos solicitudes sean "la misma": incluya solo los parámetros que cambian la respuesta, o la tasa de aciertos se desploma.

### Memoria y CPU de Lambda

Lambda asigna a una función CPU en proporción a su ajuste de memoria (de 128 MB a 10.240 MB). Una función limitada por CPU que tarda 1.000 ms con 512 MB puede tardar 300 ms con 1.536 MB, lo que puede costar lo mismo o menos, porque paga memoria multiplicada por duración. Ajuste con pruebas reales o con Compute Optimizer. La arquitectura `arm64` (AWS Graviton) suele dar mejor relación precio-rendimiento para el mismo código.

### Arranques en frío y concurrencia

Un **arranque en frío** ocurre cuando Lambda crea un nuevo entorno de ejecución: descarga el código, arranca el runtime y ejecuta su código de inicialización. Formas de reducir su efecto:

- Mantenga el paquete pequeño y haga la configuración costosa (clientes del SDK, conexiones) una sola vez, fuera del manejador.
- La **concurrencia aprovisionada** (provisioned concurrency) mantiene un número fijo de entornos inicializados en una versión o alias. Elimina los arranques en frío para esa capacidad y se factura mientras esté configurada. Application Auto Scaling puede programarla para las horas punta.
- **SnapStart** (para runtimes compatibles como Java, Python y .NET) crea una instantánea de un entorno inicializado cuando publica una versión y restaura desde ella.

La **concurrencia reservada** (reserved concurrency) es distinta: aparta capacidad para una sola función y, además, la limita, lo que protege una base de datos posterior de demasiadas llamadas en paralelo. Fijar la concurrencia reservada en 0 detiene todas las invocaciones de una función.

### Procesamiento asíncrono y por lotes

No todas las solicitudes deben terminar dentro de la ruta de la solicitud del usuario. Ponga el trabajo lento (procesamiento de imágenes, correos, importaciones) en una **cola de SQS** o en EventBridge y devuelva la respuesta enseguida. Con SQS como origen de eventos de Lambda:

- El **tamaño del lote** (batch size) y la **ventana de lote** (batching window) permiten que una sola invocación procese muchos mensajes, lo que reduce invocaciones y coste.
- Las **respuestas de lote parcial** (`ReportBatchItemFailures`) devuelven solo los ID de los mensajes fallidos, así que los mensajes correctos no se reintentan.
- El **tiempo de visibilidad** de la cola debe ser al menos seis veces el tiempo de espera de la función más la ventana máxima de procesamiento por lotes, según la guía de Lambda para orígenes SQS.
- La **concurrencia máxima** del mapeo del origen de eventos limita la velocidad con la que se vacía la cola.

Los trabajos grandes pueden dividirse con Step Functions (Distributed Map para muchos elementos) en lugar de una sola invocación larga de Lambda.

### Optimización del acceso a datos

- DynamoDB: use `Query` con claves, no `Scan`; pida solo los atributos necesarios (`ProjectionExpression`); use `BatchGetItem`; diseñe las claves para repartir la carga; use lecturas eventualmente consistentes cuando sea aceptable (la mitad de coste que las lecturas fuertemente consistentes).
- S3: use lecturas por rango de bytes y la carga multiparte para objetos grandes; CloudFront delante del contenido estático.
- Reutilice las conexiones HTTP (keep-alive) en los clientes del SDK.

### Asistencia de IA para decisiones de optimización

DVA-C03 incluye herramientas de IA de AWS para encontrar oportunidades de optimización. Un asistente de programación puede revisar una ruta lenta del código y sugerir una refactorización, mientras que una recomendación de un servicio de AWS puede señalar un ajuste de recursos que conviene medir. Trate cada resultado como una hipótesis. Confirme la ruta de solicitud afectada, establezca una línea base de latencia, errores, rendimiento y coste, y cambie un factor cada vez. Repita la carga con datos representativos y compare el resultado. Una función más corta no es automáticamente más barata si aumenta los reintentos, la memoria o las llamadas a dependencias.

En Lambda, compare la duración y la duración facturable con los ajustes de memoria y arquitectura. En servicios de contenedores, revise el uso de CPU y memoria, los reinicios de tareas y el tiempo de respuesta del balanceador. En colas, examine la antigüedad del mensaje más antiguo y los recuentos de recepción antes de cambiar el tamaño de lote o la concurrencia. Una recomendación resulta útil cuando produce una mejora medida que conserva la corrección y el nivel de servicio requerido.

AWS Quick puede pedir a Kiro que refactorice un módulo. Revise el cambio propuesto, ejecute la misma carga y compare las mediciones con la línea base antes de aceptarlo.

## Medir latencia p95/p99 y coste antes y después de cada cambio

El equipo mide y, después, cambia una cosa cada vez.

**1. Almacenar en caché las lecturas más frecuentes.** El endpoint de detalle de producto `GET /products/{id}` cambia poco. Activan la caché de la etapa de API Gateway con un TTL de 300 segundos y la clave de caché solo en el parámetro de ruta `id`:

```bash
aws apigateway update-stage --rest-api-id a1b2c3d4e5 --stage-name prod \
  --patch-operations \
    op=replace,path=/cacheClusterEnabled,value=true \
    op=replace,path=/cacheClusterSize,value=0.5 \
    op=replace,path=/*/*/caching/ttlInSeconds,value=300
```

`CacheHitCount` muestra un 85 por ciento de aciertos tras una hora, y las invocaciones de Lambda para esa ruta bajan en la misma proporción.

**2. Ajustar la memoria.** Una prueba con el mismo evento a distintos tamaños:

| Memoria | Duración media | Coste relativo por invocación |
|---|---|---|
| 512 MB | 820 ms | 1,00 |
| 1.024 MB | 390 ms | 0,95 |
| 1.769 MB | 240 ms | 1,01 |

Eligen 1.024 MB en `arm64`: más rápido y algo más barato.

**3. Eliminar los arranques en frío en los picos tras cada despliegue.** Concurrencia aprovisionada de 50 en el alias `live`, programada con Application Auto Scaling de 08:00 a 20:00:

```bash
aws lambda put-provisioned-concurrency-config --function-name catalog \
  --qualifier live --provisioned-concurrent-executions 50
```

**4. Arreglar la importación nocturna.** Ahora la importación escribe las filas de cada archivo en SQS por lotes; una función consumidora lee lotes de 100 con una ventana de lote de 10 segundos e informa de los fallos parciales:

```python
def handler(event, context):
    failures = []
    for record in event["Records"]:
        try:
            upsert_product(json.loads(record["body"]))
        except Exception:
            failures.append({"itemIdentifier": record["messageId"]})
    return {"batchItemFailures": failures}
```

Resultado tras dos semanas: p99 de 210 ms, y coste de lectura de Lambda y DynamoDB un 38 por ciento menor.

:::predict ¿Por qué aumentar la memoria de Lambda puede reducir el coste total facturado por invocación?
Más memoria otorga más CPU proporcional, lo que puede acortar la duración lo suficiente como para reducir los GB-segundo facturados.
:::

:::warning Evitar modificar varias variables a la vez sin línea base
- **Optimizar sin medir.** Use métricas, trazas y Compute Optimizer antes y después de cada cambio.
- **Suponer que menos memoria es más barato.** Más memoria puede terminar antes y costar menos. Pruébelo.
- **Una clave de caché con todos los encabezados y parámetros de consulta.** La tasa de aciertos cae casi a cero. Incluya solo lo que cambia la respuesta.
- **Confundir concurrencia reservada y aprovisionada.** La reservada limita y garantiza capacidad; la aprovisionada inicializa entornos por adelantado para eliminar los arranques en frío.
- **Reintentos de lote completo.** Sin respuestas de lote parcial, un mensaje defectuoso hace reprocesar todo el lote.
- **Almacenar en caché datos que deben estar actualizados o que son personales sin el usuario en la clave.** Un usuario puede ver los datos de otro. No almacenes en caché respuestas personalizadas sin la clave adecuada, ni las almacenes en absoluto.
:::

:::exam-lens Asociar cada cuello de botella con caché, lotes o dimensionamiento
- Elija la capa de caché (CloudFront, caché de API Gateway, ElastiCache, DAX, dentro de la función) para un escenario, y defina los TTL y las claves de caché.
- Ajuste la memoria, la arquitectura y el código de inicialización de Lambda para reducir duración y coste.
- Distingue concurrencia reservada, concurrencia aprovisionada y SnapStart.
- Traslade el trabajo lento a procesamiento asíncrono con SQS y use lotes y respuestas de lote parcial.
- Optimice el acceso a datos en DynamoDB y S3.

Puntos clave:

- Mida con métricas, trazas y Compute Optimizer antes de cambiar nada.
- Almacene en caché en el borde, en la API, en almacenes en memoria o en la propia función, con claves de caché cuidadosas.
- La memoria de Lambda determina la CPU; el ajuste más barato no siempre es el más pequeño.
- La concurrencia aprovisionada y SnapStart reducen los arranques en frío; la concurrencia reservada limita y protege.
- Las colas asíncronas, el procesamiento por lotes y las respuestas de lote parcial hacen más rápido y barato el trabajo en segundo plano.
:::
