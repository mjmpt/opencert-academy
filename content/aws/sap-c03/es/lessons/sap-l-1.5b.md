---
id: sap-l-1.5b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: es
title: 'Patrones de arquitectura de datos: replicación, particionado y recuperación de almacenes'
summary: Multi AZ protege la zona; las réplicas escalan las lecturas. La replicación asíncrona siempre trae una ventana de pérdida de datos. El
  diseño de claves decide si un almacén distribuido escala de forma uniforme. Las copias responden a errores lógicos que la replicación copia
  fielmente. Los objetivos de recuperación solo son reales cuando una restauración se ha cronometrado.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Welcome.html
  title: What is Amazon Relational Database Service (AWS)
  checked: 2026-12-10
  expect:
  - relational database service
  - amazon rds
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Welcome.html
  title: Amazon Aurora (AWS)
  checked: 2026-12-10
  expect:
  - amazon aurora
  - aurora
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/HowItWorks.html
  title: 'Amazon DynamoDB: How it works (AWS)'
  checked: 2026-12-10
  expect:
  - amazon dynamodb
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/replication.html
  title: Replicating objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - replication
- url: https://docs.aws.amazon.com/aws-backup/latest/devguide/what-is-backup.html
  title: What is AWS Backup (AWS)
  checked: 2026-12-10
  expect:
  - aws backup
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-10
  expect:
  - lifecycle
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
Un servicio en crecimiento guarda pedidos en una base de datos relacional. Los informes de fin de mes ralentizan el pago, una campaña comercial satura el primario, y la prueba de recuperación ante desastres muestra que existen copias de seguridad pero nadie ha cronometrado una restauración completa a una cuenta limpia. La dirección quiere escalado de lectura, protección ante el fallo de una zona y un relato de recuperación probado con límites claros de pérdida de datos y tiempo de inactividad. Usted necesita patrones de replicación y recuperación con sus garantías exactas.
:::

## Lo que necesita saber

### La replicación de disponibilidad no es escalado de lectura

Un despliegue Multi AZ mantiene un standby síncrono en otra Availability Zone y conmuta automáticamente a él, protegiendo la disponibilidad dentro de la Region mientras el primario acepta escrituras. Los datos se replican con sincronía suficiente para que el standby tome el control con pérdida mínima, a costa de cierta latencia de escritura. Una réplica de lectura es una copia replicada asincrónicamente optimizada para lecturas. Escala el rendimiento de lectura y descarga informes, pero el retardo significa que las lecturas pueden ser obsoletas, y una réplica en la misma Region no ofrece la misma semántica de conmutación automática a menos que se promueva deliberadamente con cambios en la aplicación. Las réplicas de lectura entre Regions extienden el mismo patrón asíncrono entre Regions para recuperación ante desastres y para lecturas regionales, con un retardo que debe medirse.

Confundir estos tres mecanismos produce respuestas de examen erróneas e incidentes de producción erróneos. La tolerancia a tiempo de inactividad sin tolerancia a pérdida de datos dentro de una Region apunta a Multi AZ. El rendimiento de lectura para informes apunta a réplicas. La recuperación en otra Region apunta a replicación entre Regions o copias de seguridad con un proceso de restauración, cada una con implicaciones de tiempo de inactividad y pérdida de datos. Aurora replica el almacenamiento entre zonas y puede añadir Aurora Replicas y una base de datos global con replicación entre Regions, cada una con su propio retardo y comportamiento de conmutación. Las tablas globales de DynamoDB replican cambios de elementos entre Regions de forma asíncrona para diseños activos Multi Region. El diseño indica, por mecanismo, qué falla, qué se pierde y cómo se mueve el tráfico.

### Particionado y escalado dentro de un almacén de datos

DynamoDB distribuye elementos entre particiones mediante hash de la clave primaria. Una clave bien distribuida reparte la carga, mientras una clave basada en una marca de tiempo o un conjunto pequeño de valores concentra el tráfico en pocas particiones y crea puntos calientes que la limitación expone. Las claves compuestas y el comportamiento de ordenación determinan qué consultas son operaciones eficientes de un elemento o de rango y cuáles obligan a escaneos. Los índices secundarios admiten patrones alternativos de consulta a costa de escritura. Cuando una sola forma de tabla no puede servir patrones en conflicto con limpieza, tablas separadas por patrón de consulta son a menudo la respuesta profesional, un patrón a veces llamado diseño de tabla única a la inversa. El punto es que el diseño de claves es diseño de consultas.

El escalado relacional sigue otra ruta. El escalado vertical y la optimización de almacenamiento sirven a muchas cargas, las réplicas de lectura escalan lecturas, y el particionado o sharding por inquilino sirve casos extremos al precio de joins entre shards. La separación de almacenamiento de Aurora permite escalar cómputo en gran medida con independencia del crecimiento del almacenamiento. El modo clúster de ElastiCache fragmenta claves entre nodos para que memoria y rendimiento escalen con el número de nodos. En cada caso el diseño debe nombrar la unidad de distribución, el enrutamiento de una solicitud a esa unidad, y el comportamiento cuando una unidad está caliente o fallida. Las afirmaciones genéricas sobre escala infinita sin una unidad de distribución no superan un escrutinio profesional.

### Copia, restauración y retención como diseño de recuperación

Las copias de seguridad protegen contra pérdida lógica como eliminaciones accidentales y corrupción, que la replicación copia fielmente. Los servicios administrados de copia como AWS Backup centralizan planes entre servicios y cuentas, con bóvedas, reglas de retención y acciones de copia a otra bóveda o Region. Las opciones de restauración a un punto en el tiempo para RDS, Aurora y DynamoDB permiten recuperarse hasta un momento anterior al evento dañino, dentro de la ventana de retención del servicio. El versionado de S3 conserva versiones anteriores de objetos, Object Lock admite requisitos de inmutabilidad, y las reglas de ciclo de vida mueven datos antiguos a clases más baratas o los caducan según política.

El diseño de recuperación se cuantifica con el objetivo de punto de recuperación, la máxima pérdida de datos medida en tiempo, y el objetivo de tiempo de recuperación, el máximo tiempo de inactividad de restauración. Una programación de copias fija el suelo del punto de recuperación. La replicación puede reducir ambos números con mayor coste y complejidad. El procedimiento de restauración, probado en una cuenta aislada con sus propios interesados y cronometraje, convierte esos números de afirmaciones en mediciones. Los requisitos de residencia de datos y eliminación también moldean las copias: una copia entre Regions puede violar reglas de residencia, y la retención debe satisfacer una obligación legal de conservación mientras caduca aún los datos que la política manda eliminar. El examen espera que las personas candidatas emparejen cada mecanismo de protección con el fallo que realmente cubre.

## Cómo funciona en la práctica

Configure la base de datos de pedidos para disponibilidad Multi AZ, añada una réplica de informes, e inicie una rutina de copias probada. El bloque de comandos cambia una instancia RDS a Multi AZ y crea una réplica de lectura para informes.

```bash
aws rds modify-db-instance --db-instance-identifier orders-primary --multi-az true --region us-east-1
aws rds create-db-instance-read-replica --db-instance-identifier orders-reporting --source-db-instance-identifier orders-primary --region us-east-1
```

Paso 1: active Multi AZ en el primario para protección ante fallo de zona, y confirme que el tratamiento de conexiones de la aplicación sobrevive al cambio DNS del endpoint durante una prueba controlada de conmutación.

Paso 2: cree una réplica de lectura para informes de fin de mes y apunte los trabajos de informes a ella. Mida el retardo de réplica durante la campaña comercial y fije la expectativa de frescura de informes desde esa medición.

Paso 3: coloque las copias automáticas de RDS y la restauración a un punto en el tiempo de DynamoDB bajo un plan de AWS Backup en la cuenta de la bóveda, con reglas de copia que respeten la residencia de datos. Registre periodos de retención por clase de datos.

Paso 4: ensaye la recuperación. Restaure la base de datos y una tabla de DynamoDB en una cuenta aislada hasta un punto anterior a una eliminación simulada, cronometre la operación, y registre el punto y el tiempo de recuperación logrados frente a los objetivos fijados por la dirección.

### Comparación

| Mecanismo | Cubre | No cubre |
| --- | --- | --- |
| Despliegue Multi AZ | Pérdida de una Availability Zone | Eliminación accidental de datos replicada al standby |
| Réplica de lectura | Rendimiento de lectura y descarga de informes | Consistencia fuerte para flujos de leer lo escrito |
| Réplica entre Regions o tabla global | Pérdida de Region con replicación continua | Cero pérdida de datos, porque la replicación es asíncrona |
| Restauración a un punto en el tiempo | Corrupción lógica antes de un momento elegido | Recuperación instantánea, la restauración tarda en completarse |
| Versionado de S3 y Object Lock | Sobrescritura de objetos y resistencia a manipulación | Disponibilidad del propio nivel de aplicación |

:::predict La réplica de informes presenta un retraso de 14 minutos durante el pico de actividad de marketing, mientras la dirección pregunta si la copia de seguridad de anoche demuestra que estamos preparados para recuperarnos. ¿Qué evidencia responde a cada inquietud?
La medición del retraso responde a la actualidad de los datos de informes. El equipo debe confirmar si los informes toleran esa demora y, si no, ajustar la ruta de lectura o la capacidad. Esto no demuestra que haya preparación para la recuperación. Una restauración cronometrada en una cuenta aislada, medida frente a los objetivos de punto de recuperación y tiempo de recuperación, aporta esa evidencia. La replicación puede copiar un borrado accidental, por lo que la prueba de restauración debe incluir un punto anterior al error simulado. Registra el retraso observado, la duración de la restauración, la marca de tiempo recuperada y cualquier cambio en la aplicación necesario para volver a conectarla. Esas mediciones revelan límites que el estado de una tarea de copia de seguridad por sí solo no muestra.
:::

:::warning Errores comunes
- Llamar a una réplica de lectura solución de alta disponibilidad para escrituras, cuando el primario sigue aceptando solo todas las escrituras.
- Esperar cero pérdida de datos desde una réplica asíncrona entre Regions durante un fallo súbito de Region.
- Diseñar claves de DynamoDB desde una marca de tiempo que concentra todas las escrituras en particiones calientes.
- Mantener copias solo en la misma cuenta y Region que los datos de producción sin una prueba de restauración aislada.
- Replicar datos eliminados lógicamente y sorprenderse de que la replicación no protege contra errores.
:::

:::exam-lens Enfoque del examen
- Distinga disponibilidad Multi AZ, réplicas de lectura para rendimiento y copias entre Regions para recuperación ante desastres.
- Indique el comportamiento de pérdida de datos y retardo de cada mecanismo asíncrono.
- Diseñe claves de distribución desde el patrón de consulta para evitar particiones calientes.
- Use copias y restauración a un punto en el tiempo para pérdida lógica, probadas con restauraciones cronometradas.
- Cuantifique punto y tiempo de recuperación para cada almacén de datos.
:::

## Resumen

- Multi AZ protege la zona; las réplicas escalan las lecturas.
- La replicación asíncrona siempre trae una ventana de pérdida de datos.
- El diseño de claves decide si un almacén distribuido escala de forma uniforme.
- Las copias responden a errores lógicos que la replicación copia fielmente.
- Los objetivos de recuperación solo son reales cuando una restauración se ha cronometrado.
