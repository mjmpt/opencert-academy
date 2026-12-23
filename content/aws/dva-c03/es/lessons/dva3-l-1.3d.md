---
id: dva3-l-1.3d
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
lang: es
title: Estrategias de almacenamiento en caché con Amazon ElastiCache y DynamoDB Accelerator
summary: Carga diferida, estrategias de escritura simultánea y TTL, motores de ElastiCache, DAX para DynamoDB y otros lugares donde encaja la caché en AWS.
sources:
- url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
  title: Caching strategies (Amazon ElastiCache)
  checked: 2026-12-13
  expect:
  - lazy loading
  - write-through
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.html
  title: In-memory acceleration with DynamoDB Accelerator (DAX)
  checked: 2026-12-13
  expect:
  - dax
  - microsecond
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-caching.html
  title: Cache settings for REST APIs in API Gateway
  checked: 2026-12-13
  expect:
  - cache
  - ttl
---

:::brief Las lecturas de catálogo disparan la CPU de la base de datos
Un sitio de noticias lee los mismos 2,000 artículos populares de una base de datos miles de veces por minuto. La CPU de la base de datos está al 80 por ciento y los tiempos de carga de página se han duplicado. Los editores también se quejan de que después de corregir una errata el texto antiguo sigue apareciendo durante una hora. Una caché resolverá la carga, pero la estrategia equivocada trae datos obsoletos, un arranque en frío tras un reinicio o una caché que se llena de artículos que nadie lee. Elegirá una estrategia de caché y un servicio.
:::

## Comparar Amazon ElastiCache y DynamoDB Accelerator (DAX)

### Por qué usar caché

Una **caché** mantiene datos leídos con frecuencia en memoria rápida cerca de la aplicación. Reduce la carga de lectura sobre la base de datos, recorta la latencia de milisegundos a microsegundos o menos de un milisegundo, y reduce costos. El precio es la **obsolescencia** (la caché puede discrepar de la base de datos) y piezas móviles adicionales. La caché funciona mejor para datos que se leen a menudo, cambian poco y toleran quedar brevemente desactualizados.

### Amazon ElastiCache

Amazon ElastiCache es un almacén de datos en memoria administrado. Admite motores compatibles con **Valkey** y **Redis OSS**, además de **Memcached**. En el contexto del examen:

| | Redis OSS / Valkey | Memcached |
|---|---|---|
| Estructuras de datos | Cadenas, hashes, listas, conjuntos, conjuntos ordenados, flujos | Clave-valor simple |
| Persistencia y replicación | Sí (réplicas, conmutación por error Multi-AZ, instantáneas) | No |
| Multihilo | No es el punto principal | Sí, escala entre núcleos |
| Uso típico | Sesiones, tablas de clasificación, pub/sub, caché enriquecida | Caché de objetos simple a gran escala |

Si necesita replicación, conmutación por error automática, copias de seguridad o estructuras de datos como conjuntos ordenados, elija el motor compatible con Redis. Si solo necesita una caché de objetos simple y particionada horizontalmente, Memcached funciona. ElastiCache vive dentro de su VPC. Los clientes se conectan a través del endpoint del clúster y el grupo de seguridad debe permitir a la aplicación.

### Estrategias de almacenamiento en caché

La documentación de ElastiCache describe estas estrategias:

1. **Carga diferida (lazy loading)** (también llamada cache-aside): la aplicación revisa primero la caché. Si hay un **acierto (hit)**, devuelve el valor. Si hay un **fallo (miss)**, lee la base de datos, escribe el valor en la caché y lo devuelve. Solo los datos solicitados terminan en la caché, y una caída de la caché es superable porque la aplicación recurre a la base de datos. Desventajas: la primera solicitud es más lenta (un fallo cuesta tres viajes), y los datos pueden quedar obsoletos porque nada actualiza la caché cuando la base de datos cambia.
2. **Escritura simultánea (write-through)**: cada vez que la aplicación escribe en la base de datos también escribe en la caché. Esto puede mantener ambos almacenes alineados si las dos escrituras tienen éxito. Un fallo entre la escritura de la base de datos y la caché todavía puede dejar datos obsoletos o ausentes. Invalide o repare la clave si falla alguna escritura. Desventajas: una penalización en escritura, muchos datos que quizá nunca se lean, y un nodo de caché nuevo o reiniciado queda vacío hasta que se escribe en él, por lo que suele combinarse con carga diferida.
3. **Añadir un TTL** (tiempo de vida): cada elemento en caché caduca tras un tiempo definido. Combinado con carga diferida, acota la obsolescencia: incluso si la caché no se invalida, el elemento se refresca tras el TTL. Elija el TTL según cuánto tiempo sea aceptable tener datos obsoletos (segundos para precios, horas para el texto de un artículo).

Una mezcla habitual es carga diferida más TTL, con **invalidación** explícita (eliminar la clave) cuando la aplicación actualiza los datos. Use TTL con variación aleatoria (jitter) para que miles de claves no caduquen en el mismo instante y creen una **estampida (thundering herd)** sobre la base de datos.

### DynamoDB Accelerator (DAX)

**DAX** es una caché en memoria totalmente administrada **diseñada para DynamoDB**. Se sitúa entre su aplicación y DynamoDB y sirve lecturas eventualmente consistentes en **microsegundos**, incluso a millones de solicitudes por segundo. Es compatible a nivel de API: reemplaza el cliente de DynamoDB por el cliente de DAX y mantiene las mismas llamadas. Tiene una **caché de elementos** (para `GetItem` y `BatchGetItem`) y una **caché de consultas** (para resultados de `Query` y `Scan`). Las escrituras pasan por DAX hacia DynamoDB (comportamiento write-through). Las lecturas fuertemente consistentes y las lecturas transaccionales omiten la caché y van directo a DynamoDB. DAX no ayuda en cargas intensivas en escritura ni en aplicaciones que requieren consistencia fuerte. Para almacenar en caché una base de datos relacional o resultados calculados arbitrarios, use ElastiCache en su lugar.

### Otras cachés en AWS

- **Caché de API Gateway** (API REST): una caché por etapa con un TTL, indexada por la solicitud, que evita llamar al backend.
- **Amazon CloudFront**: almacena contenido en caché en ubicaciones de borde cercanas a los usuarios, según una clave de caché y un TTL (consulta las lecciones de optimización).
- **Caché a nivel de aplicación**: un mapa local en proceso para datos pequeños que cambian poco, como configuración, con la limitación de que cada instancia tiene su propia copia. En Lambda, una variable fuera del controlador funciona como caché por entorno.
- **Amazon S3 más CloudFront** para activos estáticos.

**Guardar datos por usuario bajo una clave compartida.** Un usuario ve los datos de otro. Incluya al usuario o al inquilino en la clave.

## Aplicar cache-aside, write-through e invalidación por TTL

Implemente carga diferida con un TTL e invalidación. El ejemplo usa el cliente `redis` para Python contra un endpoint de ElastiCache:

```python
import json, random
import redis                      # works with Valkey and Redis OSS engines

cache = redis.Redis(host="articles.abc123.use1.cache.amazonaws.com",
                    port=6379, ssl=True, decode_responses=True)

BASE_TTL = 3600

def get_article(article_id: str) -> dict:
    key = f"article:{article_id}"
    cached = cache.get(key)
    if cached:                                   # hit
        return json.loads(cached)
    article = load_from_database(article_id)     # miss: read the source of truth
    ttl = BASE_TTL + random.randint(0, 300)      # jitter avoids synchronized expiry
    cache.setex(key, ttl, json.dumps(article))
    return article

def update_article(article_id: str, data: dict) -> None:
    save_to_database(article_id, data)
    cache.delete(f"article:{article_id}")        # invalidate so editors see fixes at once
```

La corrección de erratas de los editores ahora se muestra de inmediato porque `update_article` elimina la clave. Si prefiere write-through, reemplace la eliminación por `cache.setex(f"article:{article_id}", BASE_TTL, json.dumps(data))` después de escribir en la base de datos.

Cree el clúster (grupo de replicación compatible con Redis con una réplica para conmutación por error):

```bash
aws elasticache create-replication-group \
  --replication-group-id articles \
  --replication-group-description "article cache" \
  --engine valkey --cache-node-type cache.t4g.small \
  --num-cache-clusters 2 --automatic-failover-enabled \
  --transit-encryption-enabled --at-rest-encryption-enabled
```

Para un catálogo de productos respaldado por DynamoDB, en cambio crearía un clúster de DAX y cambiaría solo la construcción del cliente. Por ejemplo, con el paquete `amazondax` en Python:

```python
import amazondax
dax = amazondax.AmazonDaxClient.resource(endpoint_url="daxs://catalog.abc123.dax-clusters.eu-west-1.amazonaws.com")
table = dax.Table("Products")
item = table.get_item(Key={"sku": "A-100"})["Item"]   # served from the item cache when present
```

Mida después: vigile la tasa de aciertos de caché, las expulsiones (evictions) y la carga de lectura de la base de datos. Una tasa de aciertos baja significa que el TTL es demasiado corto, que las claves son demasiado específicas o que el conjunto activo no cabe en memoria.

:::predict Un catálogo respaldado por DynamoDB requiere latencia de microsegundos con cambios mínimos de código. ¿Qué caché encaja mejor?
DynamoDB Accelerator (DAX) ofrece una caché en memoria compatible con la API diseñada específicamente para DynamoDB.
:::

:::warning Evitar almacenar en caché datos cambiantes con consistencia fuerte sin estrategia
- **No tener un plan de invalidación.** Los usuarios ven datos obsoletos hasta que vence el TTL. Elimine o actualice claves al escribir y elija un TTL acorde con la tolerancia del negocio.
- **Almacenar en caché sin TTL.** La caché se llena de datos obsoletos sin uso y expulsa claves útiles.
- **TTL idénticos para muchas claves.** Una caducidad masiva envía un pico de carga a la base de datos. Añada jitter.
- **Usar DAX para lecturas fuertemente consistentes.** Esas lecturas omiten la caché y no ganan nada.
- **Usar una caché como única copia.** Las cachés son desechables. La base de datos sigue siendo la fuente de verdad.
- **Poner ElastiCache fuera de la ruta de red de la aplicación.** Solo existe dentro de la VPC. Una función Lambda necesita estar en la VPC (con una ruta hacia él) para alcanzarlo.
:::

:::exam-lens Elegir DAX para lecturas de microsegundos en DynamoDB frente a ElastiCache
- Elija carga diferida, escritura simultánea o un TTL según las necesidades descritas (frescura, costo de escritura, resiliencia ante caídas de caché).
- Elija DAX para acceso a DynamoDB intensivo en lecturas y eventualmente consistente, y ElastiCache para otras bases de datos o estructuras más ricas.
- Elija entre motor compatible con Redis y Memcached según la necesidad de replicación, persistencia y tipos de datos.
- Reconoce dónde la caché de API Gateway o CloudFront elimina carga del backend.
- Detecte problemas de obsolescencia, caché en frío y estampida (thundering herd).

Puntos clave:

- Las cachés intercambian frescura por velocidad y alivio de la base de datos.
- La carga diferida llena la caché bajo demanda. La escritura simultánea la mantiene al día con un costo en escritura. Un TTL acota la obsolescencia.
- ElastiCache ofrece motores compatibles con Valkey y Redis OSS, y Memcached. DAX es la caché específica y compatible en API para DynamoDB.
- Las lecturas fuertemente consistentes omiten DAX.
- Invalide al escribir, añada jitter a los TTL y construya correctamente las claves de caché.
:::
