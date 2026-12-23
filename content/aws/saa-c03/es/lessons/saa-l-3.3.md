---
id: saa-l-3.3
exam: saa-c03
lang: es
title: "Elegir bases de datos de alto rendimiento: motores, relacionales frente a no relacionales y opciones de propósito específico"
summary: "Seleccione el tipo de base de datos, el servicio y el motor que encajan con el modelo de datos y el patrón de acceso."
---

## Escenario

Una empresa de videojuegos para móviles está construyendo tres funciones nuevas: perfiles de jugador e inventario (millones de consultas por ID de jugador con latencia de un solo dígito en milisegundos), una clasificación que se actualiza constantemente y que leen todos, y un trabajo nocturno de informes que cruza miles de millones de eventos para encontrar tendencias de retención. El equipo propone una única base de datos MySQL grande para todo. Debe asociar cada requisito con el almacén de datos y el motor adecuados.

## Lo que necesita saber
### Partir del patrón de acceso

La elección de la base de datos sigue a las preguntas que hace la aplicación. Pregunte por:

- **Modelo de datos**: tablas con relaciones y combinaciones (joins), documentos, clave-valor, grafos, series temporales, columnas anchas.
- **Patrón de acceso**: intensivo en lectura o en escritura, consultas puntuales o consultas complejas, OLTP (muchas transacciones pequeñas) u OLAP (grandes análisis de datos).
- **Consistencia y transacciones**: consistencia fuerte, transacciones ACID entre filas o tablas.
- **Escala y latencia**: tamaño, solicitudes por segundo, distribución global.
- **Modelo operativo**: gestionado, sin servidor, compatibilidad con un motor existente.

### Relacional: Amazon RDS y Aurora

**Amazon RDS** gestiona MySQL, MariaDB, PostgreSQL, Oracle Database, SQL Server y Db2: aprovisionamiento, parches, copias de seguridad, Multi-AZ y réplicas de lectura. Elige una clase de instancia y el almacenamiento (gp3, io2 y similares). **Amazon Aurora** es el motor relacional nativo de la nube de AWS, compatible con MySQL y PostgreSQL. Almacena los datos en un volumen de clúster distribuido que crece automáticamente por segmentos (hasta 256 TiB en versiones compatibles, con otros límites según la versión), y ofrece, según AWS, hasta varias veces el rendimiento de MySQL y PostgreSQL estándar. Aurora añade promoción rápida de réplicas, Aurora Replicas, Global Database, Serverless v2 y Aurora I/O-Optimized para cargas con mucha E/S. Use las bases de datos relacionales para datos estructurados, combinaciones y transacciones.

**Selección del motor**: elegir entre MySQL y PostgreSQL depende sobre todo de las habilidades existentes y de las funciones (PostgreSQL tiene tipos de datos más ricos y extensiones, como PostGIS). Oracle y SQL Server se eligen por compatibilidad de aplicaciones o por licencias. Para las **migraciones homogéneas** (mismo motor, por ejemplo, de Oracle a RDS para Oracle) use herramientas nativas o AWS DMS. Para las **migraciones heterogéneas** (de Oracle a Aurora PostgreSQL) use AWS Schema Conversion Tool o la conversión de esquema de DMS junto con DMS para mover los datos.

### No relacional: DynamoDB

DynamoDB es una base de datos sin servidor de clave-valor y de documentos que ofrece latencia de un solo dígito en milisegundos a cualquier escala, con replicación automática multi-AZ. Los datos se organizan por una **clave de partición** (y una clave de ordenación opcional). Las consultas son eficientes cuando usan la clave. Diseñe la tabla en torno a los patrones de acceso, no en torno a las entidades, y evite las particiones calientes eligiendo claves con alta cardinalidad. Funciones: **modos de capacidad** (bajo demanda, que cobra por solicitud y encaja con tráfico impredecible, y aprovisionada con autoescalado, para tráfico predecible), índices secundarios globales, índices secundarios locales, **transacciones**, TTL, Streams, tablas globales, **DAX** para lecturas de microsegundos y recuperación a un punto en el tiempo. DynamoDB no encaja bien con combinaciones ad hoc ni con analítica compleja.

### Otras bases de datos de propósito específico

| Necesidad | Servicio |
|---|---|
| Caché en memoria, clasificaciones, sesiones, latencia de submilisegundos | Amazon ElastiCache (Redis OSS o Valkey, Memcached), Amazon MemoryDB (base de datos principal duradera compatible con Redis) |
| Analítica, almacén de datos sobre datos estructurados | Amazon Redshift (columnar, procesamiento masivo en paralelo, Redshift Serverless, Spectrum para S3) |
| Documentos con compatibilidad con MongoDB | Amazon DocumentDB |
| Columnas anchas, compatible con Cassandra | Amazon Keyspaces |
| Relaciones de grafos | Amazon Neptune |
| Series temporales (IoT, métricas) | Amazon Timestream for InfluxDB. Timestream for LiveAnalytics está limitado a clientes existentes. |
| Búsqueda y analítica de registros | Amazon OpenSearch Service |

### Aplicarlo al escenario

- Perfiles de jugador por ID: **DynamoDB** (clave-valor, escala, baja latencia), posiblemente con DAX.
- Clasificación: un **conjunto ordenado** (*sorted set*) de Redis en ElastiCache o MemoryDB, que ordena y actualiza en memoria.
- Informes de retención: **Redshift** o Athena sobre los datos de S3. Las consultas analíticas pesadas no pertenecen a la base de datos transaccional.
- Facturación y compras que necesitan transacciones e integridad relacional: **Aurora** o RDS.

### Planificación de la capacidad de las bases de datos

En RDS y Aurora, elige la clase de instancia (vCPU y memoria), el tipo de almacenamiento y las IOPS. Las IOPS aprovisionadas (io2 o io1) encajan con E/S pesada y sostenida. Aurora Serverless v2 mide la capacidad en Aurora Capacity Units (ACU) que escalan en pasos pequeños. En DynamoDB, la capacidad se mide en **unidades de capacidad** de lectura y de escritura (aprovisionada) o por solicitud (bajo demanda). Una RCU da una lectura fuertemente consistente por segundo para elementos de hasta 4 KB, y una WCU da una escritura por segundo para elementos de hasta 1 KB. Las lecturas eventualmente consistentes cuestan la mitad. Planifique para el pico más el crecimiento, y use autoescalado.

## Cómo funciona en la práctica

Diseño para la empresa de videojuegos:

1. Cree una tabla de DynamoDB `Players` con clave de partición `playerId`, modo bajo demanda para el lanzamiento, recuperación a un punto en el tiempo activada y TTL para los elementos temporales.
2. Ponga DAX delante si dominan las lecturas de perfil y la latencia de microsegundos importa.
3. Cree un clúster de MemoryDB o de ElastiCache para Redis para la clasificación. Use `ZADD` y `ZREVRANGE`.
4. Envía los eventos del juego a S3 mediante Amazon Data Firehose y consulta con Redshift o Athena para la analítica de retención.
5. Mantenga los pagos en Aurora PostgreSQL con Multi-AZ y un endpoint de lectura para los informes que deben ser coherentes con las transacciones.

```bash
aws dynamodb create-table --table-name Players \
  --attribute-definitions AttributeName=playerId,AttributeType=S \
  --key-schema AttributeName=playerId,KeyType=HASH --billing-mode PAY_PER_REQUEST
```

```text
ZADD leaderboard 4200 player:991
ZREVRANGE leaderboard 0 9 WITHSCORES
```

Ejemplo de capacidad: un elemento de 6 KB leído con consistencia fuerte necesita 2 RCU por lectura (6 dividido entre 4, redondeado hacia arriba). A 500 lecturas por segundo son 1.000 RCU, o 500 RCU con lecturas eventualmente consistentes.

## Errores comunes

- **Una base de datos para todas las cargas.** Las necesidades transaccionales, analíticas y de caché son distintas.
- **Modelar DynamoDB como un esquema relacional.** Parte de los patrones de acceso.
- **Claves de partición calientes.** Una clave como la fecha concentra las escrituras. Añada sufijos o elija una clave bien repartida.
- **Ejecutar analítica sobre la base de datos OLTP.** Ralentiza la aplicación. Use Redshift, Athena o una réplica.
- **Elegir una herramienta de migración sin revisar el cambio de motor.** Motores distintos necesitan conversión de esquema.
- **Ignorar el tamaño del elemento en el cálculo de capacidad.** Los elementos grandes multiplican las unidades de capacidad.

## Enfoque del examen

- Elija entre RDS, Aurora, DynamoDB, ElastiCache, Redshift y otras bases de datos de propósito específico.
- Decida el motor de base de datos, incluidas las migraciones entre MySQL y PostgreSQL, y las homogéneas frente a las heterogéneas.
- Planifique la capacidad: clases de instancia, IOPS aprovisionadas, modos y unidades de capacidad de DynamoDB.
- Reconoce los patrones de acceso: intensivo en lectura, en escritura, clave-valor, analítico.
- Seleccione opciones de base de datos sin servidor para cargas variables.

## Resumen

- Elija la base de datos según el modelo de datos y el patrón de acceso, no por costumbre.
- RDS y Aurora atienden cargas relacionales. Aurora añade escala y disponibilidad nativas de la nube.
- DynamoDB es el almacén sin servidor de clave-valor y de documentos, con latencia de un solo dígito en milisegundos a gran escala.
- ElastiCache y MemoryDB cubren las necesidades en memoria. Redshift cubre la analítica.
- Las migraciones homogéneas usan herramientas nativas o DMS. Las heterogéneas añaden conversión de esquema.
- Planifique la capacidad con clases de instancia, IOPS y unidades de capacidad.
