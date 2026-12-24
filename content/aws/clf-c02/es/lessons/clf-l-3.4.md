---
id: clf-l-3.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.4]
lang: es
title: "Bases de datos en AWS: RDS, Aurora, DynamoDB y motores de propósito específico"
summary: "Bases de datos autoadministradas frente a administradas, relacionales frente a NoSQL, qué motor de propósito específico encaja con la caché, los grafos o los documentos, y cómo AWS DMS mueve una base de datos con poco tiempo fuera de servicio."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
    title: "What is Amazon RDS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["relational database", "Db2"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_AuroraOverview.html
    title: "What is Amazon Aurora? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["serverless", "NoSQL"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/WhatIs.html
    title: "What is Amazon ElastiCache? (AWS documentation)"
    checked: 2026-11-24
    expect: ["cache", "Valkey"]
  - url: https://docs.aws.amazon.com/neptune/latest/userguide/intro.html
    title: "What Is Amazon Neptune? (AWS documentation)"
    checked: 2026-11-24
    expect: ["graph"]
  - url: https://docs.aws.amazon.com/documentdb/latest/developerguide/what-is.html
    title: "What is Amazon DocumentDB? (AWS documentation)"
    checked: 2026-11-24
    expect: ["MongoDB"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/Welcome.html
    title: "What is AWS Database Migration Service? (AWS documentation)"
    checked: 2026-11-24
    expect: ["migrate"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZSingleStandby.html
    title: "Multi-AZ DB instance deployments for Amazon RDS (AWS documentation)"
    checked: 2026-12-24
    expect: ["standby DB instance", "can't use a standby replica to serve read traffic"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-instances.html
    title: "describe-db-instances (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes provisioned RDS instances", "DBInstanceIdentifier"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Modernización de bases de datos para reservas de viajes
Una plataforma de reservas de viajes ejecuta Oracle en dos servidores en instalaciones propias, donde los DBA pierden dos días cada trimestre parcheando y probando copias de seguridad, y un disco averiado causó una caída de seis horas el año pasado. Al mismo tiempo, el equipo móvil necesita un carrito de compras para ventas relámpago que responda en milisegundos de un solo dígito a cualquier escala, y los analistas antifraude necesitan consultar redes conectadas de tarjetas y dispositivos compartidos. Asignar cada patrón de acceso a las **bases de datos administradas de propósito específico** de AWS y a **AWS DMS** elimina los fines de semana trimestrales de parcheo y reduce el corte final de migración a menos de una hora.
:::

## Bases de datos autoadministradas en EC2 frente a servicios administrados de AWS

Ejecutar una base de datos directamente en **Amazon EC2** solo tiene sentido cuando usted necesita acceso al sistema operativo o un motor heredado no admitido, porque sigue siendo responsable de los parches del SO y del motor, las copias de seguridad, la replicación y la conmutación por error. Pasar a una **base de datos administrada por AWS** delega el aprovisionamiento, el hardware, los parches, las copias de seguridad automatizadas y la conmutación Multi-AZ en AWS mientras usted se centra en los esquemas, las consultas, el cifrado y la seguridad.

## Matriz de decisión de bases de datos de propósito específico en AWS

| Carga de trabajo o patrón de acceso | Servicio de base de datos AWS | Datos clave para el examen |
|---|---|---|
| **SQL relacional administrada (6 motores)** | **Amazon RDS** | Admite **MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server e IBM Db2**; **Multi-AZ** = alta disponibilidad y conmutación automática; **Read Replicas** = escalar rendimiento de lectura |
| **MySQL / PostgreSQL nativa de la nube a escala** | **Amazon Aurora** | Creada para la nube; compatible con **MySQL** y **PostgreSQL**; almacenamiento distribuido en varias AZ con crecimiento automático; **Aurora Serverless** escala el cómputo automáticamente |
| **Clave-valor / NoSQL sin servidor a cualquier escala** | **Amazon DynamoDB** | **NoSQL sin servidor** con latencia de **un solo dígito en milisegundos** a cualquier escala; facturación bajo demanda por solicitud; **Global Tables** para replicación entre Regiones |
| **Caché en memoria de microsegundos** | **Amazon ElastiCache** | Capa de caché administrada con **Valkey**, Redis OSS o Memcached delante de bases de datos (no es el sistema de registro) |
| **Base de datos en memoria duradera Redis/Valkey** | **Amazon MemoryDB** | Base de datos en memoria compatible con Valkey / Redis OSS con **durabilidad** completa Multi-AZ |
| **Consultas de grafos muy conectados** | **Amazon Neptune** | Base de datos de **grafos** administrada para redes de fraude, redes sociales y grafos de conocimiento |
| **Documentos JSON compatibles con MongoDB** | **Amazon DocumentDB** | Base de datos administrada de documentos JSON compatible con controladores **MongoDB** |
| **Almacén analítico a escala de petabytes** | **Amazon Redshift** | Almacén de datos OLAP columnar para informes intensivos de BI |

## Minimizar el tiempo de inactividad con AWS Database Migration Service (AWS DMS)

**AWS DMS** replica datos desde una base de datos local o en la nube hacia AWS **mientras el origen permanece en línea y aceptando tráfico** (carga completa más captura continua de cambios de datos / CDC). DMS admite migraciones **homogéneas** (Oracle -> RDS Oracle) y **heterogéneas** (Oracle -> Aurora PostgreSQL, junto con **AWS Schema Conversion Tool / DMS Schema Conversion** para convertir esquemas y procedimientos almacenados).

```bash
# Leer la configuración verificada de una instancia de base de datos de entrenamiento. Esta es una solicitud de solo lectura.
aws rds describe-db-instances \
  --db-instance-identifier ledger-train \
  --query 'DBInstances[0].{Status:DBInstanceStatus,MultiAZ:MultiAZ,Endpoint:Endpoint.Address,Public:PubliclyAccessible}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Status": "available",
  "MultiAZ": true,
  "Endpoint": "ledger-train.abcexample.eu-west-1.rds.amazonaws.com",
  "Public": false
}
```

## Separe la protección de conmutación de la capacidad de lectura

Las dos funciones de RDS de la predicción resuelven problemas distintos. Un despliegue estándar de instancia Multi-AZ mantiene un respaldo síncrono en otra zona de disponibilidad para disponibilidad y conmutación administrada. Ese respaldo no es un punto de conexión de lectura para tráfico de informes. Una réplica de lectura usa replicación asíncrona para atender consultas de solo lectura elegibles, por lo que sus datos pueden ir ligeramente retrasados respecto al escritor. Un clúster RDS Multi-AZ es un tipo de despliegue distinto con un escritor y dos instancias lectoras que pueden atender lecturas y también actuar como destinos de conmutación. Compruebe el tipo de despliegue en lugar de suponer que toda etiqueta que contenga Multi-AZ tiene el mismo comportamiento de lectura.

Para la plataforma de viajes, el escritor de reservas necesita consistencia transaccional y un plan de recuperación, por lo que un despliegue Multi-AZ compatible puede cubrir el fallo de una zona de disponibilidad. El carrito de ventas relámpago tiene un patrón de acceso por clave y una demanda muy cambiante; DynamoDB puede encajar mejor que forzar las operaciones del carrito en un diseño relacional. El pico de cinco veces en informes analíticos es otra cuestión. Si los informes toleran el retraso de réplica y usan consultas de solo lectura, una réplica de lectura puede reducir la carga del escritor. Si necesitan los valores confirmados más recientes, inspeccione primero los planes de consulta, los índices, los límites de conexión y la ventana temporal. Una réplica no es una garantía gratuita de consistencia, y añadirla no corrige una consulta deficiente que recorre toda la tabla.

Use la respuesta de la CLI de solo lectura anterior como evidencia de configuración. En este fixture simulado, la salida informa de `Status: available`, `MultiAZ: true` y `Public: false`. Esos valores muestran que la instancia está disponible actualmente, que el ajuste Multi-AZ está habilitado y que RDS no la marca como accesible públicamente. No demuestran que se haya producido una conmutación real, ni su tiempo de recuperación, ni que un cliente alcance el punto de conexión, ni que los informes cumplan su objetivo de latencia. El identificador `ledger-train` y el punto de conexión `abcexample` son valores sintéticos de fixture. No use el ejemplo como un punto de conexión real.

Defina un plan de aceptación medible antes de elegir un servicio. Por ejemplo, el equipo puede cargar una consulta de informes representativa con cinco veces su concurrencia habitual, seguir la latencia p95 y la CPU del escritor, y comparar el resultado antes y después de dirigir el tráfico de solo lectura a una réplica aprobada. También puede probar la conmutación por separado en un entorno no productivo, registrar el tiempo hasta que el cliente se reconecta y verificar una reserva conocida tras la recuperación. Estos son criterios de prueba del cliente, no valores predeterminados de AWS ni una garantía de disponibilidad. Conserve un plan de reversión para los cambios de conexión de la aplicación, como restaurar el punto de conexión anterior del escritor si el retraso de la réplica o la tasa de errores superan el umbral acordado.

## Planifique la migración de motor como un cambio, no como una copia

AWS DMS puede ejecutar una carga completa y capturar cambios continuos del origen, pero una tarea de replicación activa por sí sola no demuestra que el esquema de destino o la aplicación estén listos. Un traslado homogéneo de Oracle a RDS Oracle conserva más comportamiento del motor. Un traslado heterogéneo de Oracle a Aurora PostgreSQL requiere conversión de esquema y pruebas de aplicación; DMS mueve datos, mientras que AWS Schema Conversion Tool o DMS Schema Conversion ayudan a identificar y convertir objetos de esquema. Los procedimientos almacenados, los tipos de datos, las secuencias, las funciones SQL y la sintaxis específica del proveedor merecen una revisión explícita porque la salida de la conversión puede requerir ediciones.

Para una primera migración de bajo riesgo, inventaríe tablas, volumen aproximado de datos, dependencias y responsable de recuperación antes de empezar. Durante la carga completa, verifique el estado de la tarea y las estadísticas de tablas. Cuando CDC se ponga al día, compare los recuentos de filas de tablas representativas, ejecute lecturas desde la aplicación y compruebe que las escrituras realizadas durante la prueba aparezcan en el destino. Una suma de comprobación o un agregado de negocio aportan confianza, pero no sustituyen comprobar las relaciones clave ni las rutas reales de transacción de la aplicación. Acuerde un retraso máximo de replicación y una ventana final de congelación de escrituras con el propietario del servicio antes del corte.

Si el destino no supera la aceptación, detenga el corte y mantenga el escritor original como autoridad. No apunte algunos clientes al destino mientras otros siguen escribiendo en el origen. Si las escrituras de producción ya llegaron a ambas bases de datos, devolver el DNS al origen puede perder o bifurcar datos. El plan de cambios debe indicar cómo pausar escrituras, conservar registros, decidir qué base de datos es la autoritativa y conciliar cualquier cambio exclusivo del destino. Tras un corte aceptado, mantenga la base de datos antigua en solo lectura solo si el plan aprobado lo permite, y retírela cuando se confirmen las copias de seguridad, el monitoreo y el visto bueno del propietario. AWS DMS reduce el tiempo de inactividad en los casos adecuados; no convierte la reversión en segura de forma automática.

```text
Asignación de bases de datos para reservas de viajes:
- Reservas principales (Oracle) -> Amazon RDS for Oracle Multi-AZ (migración en vivo vía AWS DMS)
- Carrito de ventas relámpago   -> Amazon DynamoDB (NoSQL sin servidor bajo demanda)
- Caché de sesiones y búsqueda  -> Amazon ElastiCache (Valkey)
- Detección de redes de fraude  -> Amazon Neptune (base de datos de grafos)
```

:::predict Prevé antes de comprobar: una aplicación con **Amazon RDS** necesita (1) conmutación automática si falla una zona de disponibilidad y (2) capacidad adicional para asumir un pico de 5x en consultas de informes de solo lectura sin sobrecargar la base de datos principal. ¿Qué dos funciones distintas de RDS resuelven esos dos requisitos?
**1. RDS Multi-AZ** proporciona un respaldo síncrono en otra zona de disponibilidad para **alta disponibilidad y conmutación automática**. **2. RDS Read Replicas** descargan y escalan el **tráfico intensivo de lectura** de forma asíncrona.
:::

:::warning Trampas comunes del examen sobre bases de datos
- **Confundir RDS Multi-AZ con Read Replicas**: Multi-AZ = disponibilidad y conmutación; Read Replicas = escalado de lecturas.
- **Elegir DynamoDB para combinaciones SQL ad hoc**: las combinaciones complejas entre varias tablas pertenecen a **RDS** o **Aurora** relacionales; **DynamoDB** destaca en patrones de acceso por clave a gran escala.
- **Tratar ElastiCache como base de datos principal duradera**: ElastiCache es una caché volátil; elija **MemoryDB** si necesita almacenamiento duradero compatible con Valkey/Redis.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.4)
- Asocie rápido todos los motores: **RDS** (MySQL, PostgreSQL, MariaDB, Oracle, SQL Server, **Db2**), **Aurora** (MySQL/PostgreSQL nativa de la nube), **DynamoDB** (NoSQL sin servidor, milisegundos de un solo dígito), **ElastiCache** (caché Valkey/Redis/Memcached), **MemoryDB** (en memoria duradera), **Neptune** (grafos) y **DocumentDB** (JSON compatible con MongoDB).
- Distinga **Multi-AZ** (conmutación automática) de **Read Replicas** (escalado de lecturas).
- Elija **AWS DMS** para migraciones homogéneas o heterogéneas de bases de datos con tiempo de inactividad mínimo (con **Schema Conversion Tool** al cambiar de motor).
:::
