---
id: saa-l-2.1e
exam: saa-c03
lang: es
title: "Arquitectura multinivel, caché, aceleración en el borde y réplicas de lectura"
summary: "Cómo diseñar arquitecturas multinivel y aplicar caché, distribución de contenido, réplicas de lectura y el tipo de almacenamiento adecuado para cada capa."
---

## Escenario

Un sitio de noticias atiende a millones de lectores. La página principal se arma en cada solicitud a partir de una base de datos relacional que funciona al 90 por ciento de CPU. Las imágenes están en los discos locales de los servidores web, así que un servidor nuevo tiene que copiarlas antes de poder atender. Los lectores de Asia se quejan de páginas lentas, mientras los servidores están en Irlanda. Se le pide aplicar caché en varias capas, trasladar el contenido estático al almacenamiento adecuado y quitar carga de lectura a la base de datos.

## Lo que necesita saber

### Arquitectura multinivel

Un diseño multinivel separa las responsabilidades en capas: presentación (web), aplicación (lógica de negocio) y datos. Cada nivel puede escalar, protegerse y cambiarse por separado. La correspondencia típica en AWS es CloudFront y ALB en el borde y la entrada, EC2, contenedores o Lambda en el nivel de aplicación, y RDS, Aurora o DynamoDB en el nivel de datos, con cachés entre ellos. Cada nivel va en sus propias subredes, y solo el nivel superior puede conectarse con él, mediante referencias a grupos de seguridad.

### Estrategias de caché

La caché guarda una copia de los datos más cerca del consumidor o en un medio más rápido. Puede estar en varias capas:

| Capa | Servicio | Qué guarda en caché |
|---|---|---|
| Navegador y borde | CloudFront | Contenido web estático y dinámico en ubicaciones de borde de todo el mundo |
| API | Caché de API Gateway | Respuestas de métodos de API REST, con TTL |
| Aplicación | ElastiCache for Redis OSS o Valkey, ElastiCache for Memcached | Resultados de consultas, datos de sesión, fragmentos calculados |
| DynamoDB | DynamoDB Accelerator (DAX) | Lecturas de microsegundos para DynamoDB sin cambiar el modelo de datos |
| Base de datos | Réplicas de lectura, réplicas de Aurora | No es caché, pero descarga las lecturas |

Estrategias que conviene conocer:

- **Carga diferida (cache-aside)**: la aplicación consulta la caché y, si no está, lee la base de datos y llena la caché. Solo se guardan los datos solicitados, pero un fallo cuesta tres viajes y los datos pueden quedar desactualizados.
- **Escritura directa (write-through)**: cada escritura va a la caché y a la base de datos, así que la caché se mantiene al día, pero guarda datos que quizá nunca se lean.
- **TTL (tiempo de vida)**: hace caducar las entradas para acotar la desactualización.

ElastiCache ofrece Redis OSS/Valkey (tipos de datos ricos, persistencia, replicación, conmutación por error Multi-AZ, pub/sub) y Memcached (simple, multihilo, sin replicación). Para la mayoría de los diseños conviene un motor compatible con Redis, y Memcached sirve para cachés simples con partición horizontal.

### Aceleración en el borde con CloudFront

Amazon CloudFront es una red de distribución de contenido. Las solicitudes se dirigen a la ubicación de borde más cercana. Guarda el contenido en caché según la clave de caché, controlada por políticas de caché, TTL e invalidaciones. Admite HTTPS, WAF, URL firmadas, Lambda@Edge y CloudFront Functions para lógica ligera de solicitudes, y conmutación por error de origen entre dos orígenes. También acelera el contenido dinámico, porque las conexiones al origen viajan por la red de AWS. AWS Global Accelerator (tratado en las lecciones de red) es la alternativa para necesidades que no son HTTP o que requieren IP estática.

### Réplicas de lectura

Una **réplica de lectura** es una copia de una base de datos que atiende tráfico de lectura. RDS admite réplicas de lectura para MySQL, MariaDB, PostgreSQL, Oracle y SQL Server, incluidas las réplicas entre Regiones. La replicación es asíncrona, así que las réplicas pueden retrasarse, y una aplicación debe tolerar lecturas ligeramente desactualizadas. Las réplicas de lectura escalan las lecturas, no las escrituras, y pueden promoverse a bases de datos independientes (un posible paso de recuperación ante desastres). Aurora tiene Aurora Replicas que comparten el mismo volumen de almacenamiento, lo que da menor retraso de replicación, y actúan como destinos de conmutación por error. La aplicación necesita endpoints separados: el endpoint de escritura para las escrituras y un endpoint de lectura que reparte las lecturas. Una **réplica en espera Multi-AZ** es distinta: sirve para disponibilidad y no atiende lecturas en un despliegue estándar de RDS Multi-AZ.

### Tipos de almacenamiento y características

| Tipo | Servicio | Acceso | Uso típico |
|---|---|---|---|
| Objeto | Amazon S3 | API HTTP, escala ilimitada, por objeto | Imágenes, medios, copias de seguridad, data lakes, sitios web estáticos |
| Bloque | Amazon EBS, almacenamiento de instancia | Conectado a una sola instancia (EBS Multi-Attach en casos limitados) | Volúmenes de arranque, bases de datos, E/S aleatoria de baja latencia |
| Archivo | Amazon EFS, Amazon FSx | Compartido por muchos clientes mediante NFS o SMB | Contenido compartido, directorios personales, aplicaciones migradas tal cual (lift-and-shift) |

Mover las imágenes de usuario de los discos de las instancias a S3 (y servirlas mediante CloudFront) quita el estado del nivel web y permite escalar con libertad.

### Servicios diseñados para un propósito

Conviene elegir el servicio de datos que coincida con el patrón de acceso: DynamoDB para clave-valor a escala, ElastiCache para memoria, OpenSearch Service para búsqueda, Redshift para análisis, Neptune para grafos y Timestream para series temporales. Conviene evitar forzar todo dentro de una sola base de datos relacional.

## Cómo funciona en la práctica

Mejore el sitio de noticias:

1. Ponga CloudFront delante del ALB, con una política de caché que guarde la página principal durante 60 segundos y las imágenes durante un día. Origen: S3 para las imágenes (con OAC) y ALB para las páginas.
2. Mueva las imágenes a S3 y actualice la aplicación para que escriba allí. Elimine la dependencia del disco local.
3. Agregue un clúster de ElastiCache para Redis. La aplicación guarda en caché el resultado de la consulta de la página principal con un TTL de 30 segundos, mediante carga diferida.
4. Agregue dos réplicas de lectura de RDS en distintas zonas de disponibilidad. Envíe las consultas de informes y de búsqueda a los endpoints de las réplicas.
5. Guarde las sesiones en ElastiCache, para que cualquier servidor web pueda atender a cualquier lector.
6. Supervise `CacheHitRate` en CloudFront, `CacheHits` y `Evictions` en ElastiCache, y `ReplicaLag` en RDS.

Un fragmento de carga diferida:

```python
def get_article(article_id):
    key = f"article:{article_id}"
    cached = redis.get(key)
    if cached:
        return json.loads(cached)
    row = db.query_one("SELECT * FROM articles WHERE id = %s", article_id)
    redis.setex(key, 300, json.dumps(row))
    return row
```

Cree una réplica de lectura desde la CLI:

```bash
aws rds create-db-instance-read-replica --db-instance-identifier news-db-r1 --source-db-instance-identifier news-db
```

## Errores comunes

- **Usar caché sin un plan de invalidación.** Los usuarios ven contenido desactualizado. Use TTL e invalidaciones específicas.
- **Usar réplicas de lectura para alta disponibilidad.** Multi-AZ sirve para la conmutación por error. Las réplicas sirven para escalar lecturas, aunque también se pueden promover.
- **Suponer que las réplicas siempre están al día.** La replicación asíncrona puede retrasarse.
- **Guardar en caché en el borde páginas personalizadas por error.** Incluya las cabeceras o cookies correctas en la clave de caché, o evite la caché.
- **Mantener las sesiones en memoria local.** Una instancia que se reduce pierde sus sesiones.
- **Elegir EFS para lo que S3 hace mejor.** El almacenamiento de objetos es más barato y escala más para contenido estático.

## Enfoque del examen

- Elegir la capa de caché: CloudFront, caché de API Gateway, ElastiCache o DAX.
- Diferenciar carga diferida y escritura directa, y Redis frente a Memcached.
- Decidir cuándo ayudan las réplicas de lectura, y cuándo la respuesta es Multi-AZ o la caché.
- Relacionar los tipos de almacenamiento (objeto, bloque, archivo) con las necesidades de la carga de trabajo.
- Diseñar arquitecturas multinivel en las que los niveles sean sin estado y escalables por separado.

## Resumen

- Los diseños multinivel separan las capas web, de aplicación y de datos para escalar y proteger cada una por separado.
- Hay caché en el borde (CloudFront), en la aplicación (ElastiCache), para DynamoDB (DAX) y en la API.
- La carga diferida llena la caché bajo demanda. La escritura directa la mantiene al día. El TTL acota la desactualización.
- Las réplicas de lectura escalan las lecturas de forma asíncrona. Multi-AZ proporciona conmutación por error.
- El almacenamiento de objetos, de bloque y de archivo sirve a patrones de acceso distintos.
- Conviene preferir servicios de datos diseñados para cada patrón de acceso.
