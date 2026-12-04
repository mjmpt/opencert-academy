---
id: saa-l-3.3b
exam: saa-c03
lang: es
title: "Rendimiento de bases de datos: réplicas de lectura, caché, gestión de conexiones y migración"
summary: "Mejore el rendimiento de la base de datos con réplicas de lectura, ElastiCache y DAX, RDS Proxy, almacenamiento bien ajustado y la ruta de migración adecuada con DMS."
---

## Escenario

Un sitio de reservas de viajes ve cómo su base de datos relacional se ralentiza al inicio de cada oferta de vacaciones. La monitorización muestra que el 85 por ciento de las consultas son lecturas de tablas de tarifas que cambian cada pocos minutos, que la aplicación abre una conexión nueva en cada solicitud, y que otro equipo quiere migrar a AWS una base de datos de informes Oracle que está en local, con un tiempo de inactividad mínimo. Debe quitar la presión de lectura, controlar las conexiones y planificar la migración.

## Lo que necesita saber
### Leer los síntomas

Encuentre el cuello de botella antes de elegir una herramienta. CloudWatch y Performance Insights muestran la CPU, la memoria, las IOPS, la latencia, el número de conexiones, los eventos de espera y el SQL más costoso. Si la CPU está alta por lecturas repetidas idénticas, la caché ayuda. Si hay muchas lecturas pero distintas, ayudan las réplicas. Si el problema son las conexiones, ayuda un proxy. Si una sola consulta lenta domina, primero ayuda un índice o reescribir la consulta. Escalar la instancia hacia arriba (una clase mayor) es la respuesta vertical sencilla y tiene un límite superior.

### Réplicas de lectura

Una réplica de lectura atiende consultas de solo lectura desde una copia del principal, replicada de forma asíncrona. En RDS, crea réplicas para MySQL, MariaDB, PostgreSQL, Oracle y SQL Server, en la misma Región o en otra (réplicas entre Regiones). Cada réplica tiene su propio endpoint, y la aplicación elige adónde enviar las consultas, o usa un endpoint de proxy de lectura. Las réplicas pueden promoverse a bases de datos independientes. En Aurora, las réplicas comparten el volumen del clúster, así que el retraso suele ser de milisegundos, y el **endpoint de lectura** reparte la carga entre ellas. El autoescalado de Aurora añade o quita réplicas según la CPU o las conexiones.

Use las réplicas de lectura para cargas con muchas lecturas, para informes y consultas analíticas que ralentizarían el principal, para atender usuarios de otra Región, y como parte de un plan de recuperación ante desastres. No espere que escalen las escrituras, y diseñe la aplicación para el **retraso de replicación**: un usuario que acaba de guardar una reserva no debe leer una copia antigua. Lea sus propias escrituras desde el principal durante unos segundos, o dirija esa sesión al escritor.

### Caché con ElastiCache y DAX

Una caché sirve las lecturas frecuentes desde memoria. **ElastiCache** (Redis OSS o Valkey, Memcached) se coloca junto a RDS o Aurora: la aplicación consulta primero la caché (carga diferida), escribe a través de ella en las actualizaciones y define un TTL. Redis admite replicación, conmutación por error Multi-AZ, persistencia y tipos ricos como conjuntos ordenados y flujos. Memcached es multihilo y sencillo. Las opciones sin servidor escalan automáticamente.

**DynamoDB Accelerator (DAX)** es una caché en memoria de escritura directa diseñada para DynamoDB. Reduce la latencia de lectura de milisegundos a microsegundos y es compatible con la API: la aplicación cambia el cliente de DynamoDB por el cliente de DAX. Encaja con lecturas repetidas de los mismos elementos y muchas lecturas. No ayuda a las lecturas fuertemente consistentes que saltan la caché, ni a las cargas intensivas en escritura.

| Pregunta | Uso |
|---|---|
| Lecturas repetidas de datos relacionales que cambian poco | ElastiCache delante de RDS o Aurora |
| Lecturas repetidas de elementos de DynamoDB | DAX |
| Muchas lecturas distintas, tolerantes a unos segundos de desactualización | Réplicas de lectura |
| Almacén de sesiones, clasificaciones | ElastiCache para Redis o MemoryDB |
| Respuestas HTTP, recursos estáticos | CloudFront |

### Gestión de conexiones con RDS Proxy

Las bases de datos admiten un número limitado de conexiones simultáneas. Las funciones Lambda y las grandes flotas de contenedores pueden abrir miles. **RDS Proxy** agrupa y comparte las conexiones, las mantiene activas, reduce la CPU usada para abrir y cerrar conexiones, y admite la autenticación de IAM y Secrets Manager. También da una conmutación más rápida y suave. Admite MySQL, PostgreSQL, MariaDB y SQL Server en RDS y Aurora. Combínelo con Lambda que se conecta a una base de datos dentro de una VPC.

### Ajuste del almacenamiento y de la instancia

Adapte el almacenamiento a la E/S: gp3 para uso general con IOPS ajustables, io2 para IOPS altas sostenidas. El almacenamiento de Aurora escala automáticamente, y su configuración I/O-Optimized elimina los cargos por operación de E/S en cargas intensivas. Use clases de instancia con memoria suficiente para que el conjunto de trabajo quepa en el búfer. Active **Performance Insights** y la monitorización mejorada para tener visibilidad. Los grupos de parámetros guardan la configuración del motor. En DynamoDB, el rendimiento depende de un buen diseño de claves, de capacidad suficiente (o modo bajo demanda), de evitar las particiones calientes y de usar índices.

### Migración con AWS DMS y SCT

**AWS Database Migration Service (DMS)** mueve datos de un origen a un destino con una instancia de replicación (o DMS Serverless). Hace una **carga completa** y después una **captura de cambios de datos (CDC)** continua, de modo que el origen sigue en línea hasta el corte con un tiempo de inactividad mínimo. Para las migraciones **homogéneas**, DMS puede mover los datos directamente, y las herramientas nativas (como `pg_dump` u Oracle Data Pump) pueden ayudar. Para las migraciones **heterogéneas**, el **AWS Schema Conversion Tool (SCT)** o la conversión de esquema de DMS convierte esquemas, código y procedimientos almacenados, e informa de lo que necesita revisión manual. DMS también carga datos en S3, Redshift, DynamoDB y flujos.

## Cómo funciona en la práctica

Corrección del sitio de reservas:

1. Active Performance Insights y confirme que la consulta de búsqueda de tarifas supone el 70 por ciento de la carga.
2. Añada un clúster de ElastiCache para Redis con Multi-AZ. Almacene en caché los resultados de tarifas durante 120 segundos con carga diferida.
3. Cree dos réplicas de Aurora y envíe el tráfico de búsqueda e informes al endpoint de lectura. Mantenga las lecturas de confirmación de reservas en el escritor.
4. Ponga un RDS Proxy delante del clúster. La aplicación y la función Lambda de alertas de precio se conectan al endpoint del proxy.
5. Para la base de datos de informes Oracle: ejecute SCT para evaluar la conversión a Aurora PostgreSQL, convierta el esquema, ejecute una carga completa de DMS con CDC y haga el corte en una ventana corta.

```bash
aws rds create-db-instance --db-instance-identifier fares-r1 --db-cluster-identifier fares-cluster \
  --db-instance-class db.r6g.xlarge --engine aurora-postgresql
aws rds create-db-proxy --db-proxy-name fares-proxy --engine-family POSTGRESQL \
  --auth '[{"AuthScheme":"SECRETS","SecretArn":"arn:aws:secretsmanager:eu-west-1:111122223333:secret:fares-db","IAMAuth":"DISABLED"}]' \
  --role-arn arn:aws:iam::111122223333:role/proxy-secrets --vpc-subnet-ids subnet-0a subnet-0b
```

Comprobación de caché en el código de la aplicación, con alternativa:

```python
fare = cache.get(key)
if fare is None:
    fare = reader_db.fetch_fare(route)
    cache.setex(key, 120, fare)
```

## Errores comunes

- **Añadir réplicas para un problema de escritura.** Las réplicas solo absorben lecturas.
- **Leer desde una réplica datos recién escritos.** El retraso muestra datos antiguos. Lea del escritor cuando haga falta.
- **Usar caché sin TTL ni invalidación.** Las tarifas y el stock quedan desactualizados.
- **Abrir una conexión por cada invocación de Lambda.** Usa RDS Proxy.
- **Usar DMS sin convertir el esquema entre motores.** DMS mueve datos, SCT convierte la estructura.
- **Optimizar la infraestructura antes que la consulta.** Un índice que falta vale más que una instancia mayor.

## Enfoque del examen

- Elija réplicas de lectura, caché o proxy a partir del síntoma (lecturas, lecturas repetidas, conexiones).
- Elija DAX para DynamoDB y ElastiCache para cachés relacionales.
- Configure los lectores de Aurora y el endpoint de lectura, y entienda el retraso de replicación.
- Planifique migraciones homogéneas y heterogéneas con DMS y SCT, con CDC para un tiempo de inactividad mínimo.
- Ajuste el almacenamiento y la instancia al patrón de E/S.

## Resumen

- Diagnostique primero: Performance Insights y CloudWatch muestran dónde se va el tiempo.
- Las réplicas de lectura escalan las lecturas de forma asíncrona. Las réplicas de Aurora comparten almacenamiento y tienen poco retraso.
- ElastiCache y DAX sirven las lecturas repetidas desde memoria.
- RDS Proxy agrupa conexiones para Lambda y para grandes flotas.
- DMS con CDC migra con poco tiempo de inactividad. SCT convierte esquemas entre motores.
- Ajuste las consultas y los índices antes de escalar el hardware.
