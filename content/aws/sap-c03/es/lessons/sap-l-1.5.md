---
id: sap-l-1.5
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.5
lang: es
title: Elección de servicios de almacenamiento y bases de datos según el patrón de acceso
summary: S3 es objetos, EBS es bloque, EFS y FSx son archivos compartidos. RDS y Aurora sirven cargas relacionales; DynamoDB sirve acceso por
  clave a escala. Existen almacenes específicos para búsqueda, grafos, documentos y warehousing. El retardo de réplica y los puntos calientes
  de partición son restricciones de diseño, no sorpresas. El patrón de acceso en el enunciado decide el servicio, no la familiaridad.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
  title: Understanding and managing Amazon S3 storage classes (AWS)
  checked: 2026-12-10
  expect:
  - storage class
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
- url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Welcome.html
  title: Amazon DynamoDB (AWS)
  checked: 2026-12-10
  expect:
  - dynamodb
- url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
  title: What is Amazon Elastic File System (AWS)
  checked: 2026-12-10
  expect:
  - elastic file system
- url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volumes.html
  title: Amazon EBS volumes (AWS)
  checked: 2026-12-10
  expect:
  - ebs volumes
  - amazon ebs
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
Una plataforma admite un catálogo de productos, sesiones de usuarias, informes nocturnos, un recurso compartido heredado de archivos y una API de cara al cliente con lecturas mixtas. El diseño actual coloca todo en una sola instancia relacional y un servidor de archivos grande. Los informes ralentizan la API, los bloqueos de archivos detienen a personas editoras, y las lecturas de sesión cuestan más de lo debido. Usted necesita elecciones de servicio guiadas por patrones de acceso en lugar de familiaridad.
:::

## Lo que necesita saber

### Servicios de almacenamiento por interfaz y modelo de uso compartido

Amazon S3 guarda objetos con una API HTTP, escala a volúmenes muy grandes y ofrece clases de almacenamiento desde acceso frecuente hasta niveles de archivo con costes y latencias de recuperación distintos. Encaja en copias de seguridad, multimedia, data lakes y contenido estático, y no tiene semántica de archivos POSIX, así que las aplicaciones que necesitan bloqueo de archivos y operaciones de directorio no pertenecen ahí directamente. Amazon EBS ofrece volúmenes en bloques adjuntos a una sola instancia cada vez para volúmenes de arranque y bases de datos que necesitan dispositivos de bloque. Amazon EFS ofrece un sistema de archivos elástico compartido con NFS para que muchas instancias monten un solo sistema de archivos, lo que encaja en uso compartido de archivos de aplicación y gestión de contenido. Amazon FSx ofrece sistemas de archivos administrados para cargas Windows, HPC con Lustre y NetApp ONTAP con sus necesidades concretas de protocolo.

La interfaz y el uso compartido deciden más que la capacidad. Un volumen en bloques no puede compartirse entre muchas instancias solo porque compartir sería conveniente. Un sistema de archivos compartido entre zonas encaja en niveles sin estado que aún necesitan archivos compartidos durante una migración. El almacenamiento de objetos encaja en datos que se escriben y leen como objetos completos por clave. El ciclo de vida y el versionado también difieren: el versionado de S3 y las reglas de ciclo de vida gestionan generaciones de objetos y transiciones de clases, mientras los sistemas de archivos dependen de snapshots y funciones de replicación del servicio concreto. El examen espera que las personas candidatas lean el patrón de acceso en el enunciado, como muchas instancias, bloqueo POSIX o recuperación de objetos completos, y lo asignen a la interfaz que lo admite de forma nativa.

### Servicios de bases de datos por modelo de consulta y consistencia

Amazon RDS ofrece bases de datos relacionales administradas para MySQL, PostgreSQL, MariaDB, Oracle y SQL Server, con despliegues Multi AZ para disponibilidad y réplicas de lectura para escalar lecturas. Amazon Aurora es un servicio relacional compatible con MySQL y PostgreSQL con capa distribuida de almacenamiento, replicación rápida y almacenamiento que crece automáticamente, adecuado para cargas relacionales de alta disponibilidad que necesitan más escala que una sola instancia RDS. Amazon DynamoDB es una base de datos sin servidor de clave valor y documentos para acceso a elementos por clave primaria a cualquier escala, con tablas globales y streams opcionales, adecuada para almacenes de sesiones, búsquedas de productos por identificador y tablas de eventos. Amazon ElastiCache ofrece almacenes en memoria administrados Redis o Memcached para lecturas de submilisegundo y caché de sesiones ante fuentes más lentas.

Más allá de los tres principales, el examen profesional espera conocimiento de almacenes específicos: DocumentDB para cargas documentales compatibles con MongoDB, Neptune para relaciones de grafos, Amazon OpenSearch Service para búsqueda de texto completo y analítica de logs, y Amazon Redshift para warehousing columnar de consultas analíticas. La pregunta de selección es siempre el patrón de acceso dominante indicado en el enunciado: búsqueda por clave, joins relacionales con transacciones, búsqueda de texto completo, recorrido de grafos, escaneos columnares o consultas a caché. Un diseño que fuerza cada patrón sobre una sola instancia relacional reproduce el fallo del escenario, donde los escaneos de informes compiten con lecturas transaccionales en el mismo cómputo. Separar almacenes operativos y analíticos, y cachear lecturas calientes, es un primer movimiento de diseño.

### Comportamiento de rendimiento que sigue a la elección

Cada servicio trae un comportamiento característico de rendimiento que el diseño debe respetar. El rendimiento de DynamoDB depende de la distribución de claves de partición, de evitar particiones calientes, y de capacidad aprovisionada o bajo demanda ajustada a la forma del tráfico. El escalado de lecturas con réplicas en RDS y Aurora mejora el rendimiento de lectura, pero las réplicas se actualizan de forma asíncrona, así que los patrones de leer lo que se escribió pertenecen al primario. ElastiCache ayuda solo cuando el conjunto de trabajo cabe en memoria y la aplicación gestiona bien los fallos de caché. Las tasas de solicitudes de S3 y el comportamiento de prefijos importan con conteos muy altos de operaciones, y el caché de CloudFront ante S3 elimina por completo las lecturas repetidas del origen para contenido adecuado.

Los presupuestos de latencia deciden la ubicación tanto como el tipo de servicio. Una caché junto al nivel de aplicación en la misma zona responde más rápido que una llamada a base de datos entre zonas. Una réplica de lectura en la misma Region sirve informes sin mover datos entre Regions. Las lecturas entre Regions para una API global pueden argumentar a favor de una tabla global o un almacén replicado regionalmente con aceptación explícita de consistencia. El coste sigue a las mismas elecciones: la capacidad aprovisionada desperdicia dinero en rendimiento inactivo, la capacidad bajo demanda cobra por solicitud con tasas altas constantes, y los almacenes en memoria cuestan por hora de nodo sean consultados o no. La respuesta profesional cuantifica el patrón de acceso, nombra el cuello de botella que crea en el servicio actual, y elige el servicio cuyo comportamiento elimina ese cuello de botella.

## Cómo funciona en la práctica

Divida el entorno por patrón: documentos del catálogo y sesiones a DynamoDB, informes a una réplica o warehouse, archivos a EFS, archivos a S3. El bloque de comandos crea la tabla de DynamoDB que guardará sesiones y búsquedas del catálogo por clave.

```bash
aws dynamodb create-table --table-name sessions --attribute-definitions AttributeName=sessionId,AttributeType=S --key-schema AttributeName=sessionId,KeyType=HASH --billing-mode PAY_PER_REQUEST --region us-east-1
```

Paso 1: registre el patrón de acceso dominante por conjunto de datos: búsquedas por clave primaria, transacciones relacionales, uso compartido de archivos, búsqueda de texto completo, escaneos analíticos o lecturas de caché de submilisegundo. Esta lista, no la preferencia por un proveedor, guía la asignación de servicios.

Paso 2: mueva sesiones y búsquedas del catálogo por clave a tablas de DynamoDB con claves diseñadas para el patrón de consulta, y active streams donde el procesamiento posterior deba reaccionar a cambios sin consultar.

Paso 3: mueva la carga compartida de archivos a EFS montado por el nivel de aplicación, y sitúe artefactos fríos en clases de almacenamiento de S3 con reglas de ciclo de vida. Mantenga volúmenes en bloques de arranque y de base de datos en EBS donde se requiere semántica de bloque.

Paso 4: mueva las lecturas de informes fuera del primario transaccional hacia una réplica de lectura o una copia de warehouse, y coloque ElastiCache ante las lecturas relacionales calientes restantes con una ruta de fallo probada de vuelta a la base de datos.

### Comparación

| Patrón de carga | Servicio adecuado | Por qué importa el encaje |
| --- | --- | --- |
| Objetos completos, multimedia, copias, archivos | Amazon S3 con clases de almacenamiento | API de objetos, escala y niveles de coste por ciclo de vida |
| Archivos compartidos para muchas instancias | Amazon EFS o FSx según protocolo | Montaje concurrente y semántica de archivos |
| Transacciones relacionales y joins | RDS o Aurora | Comportamiento ACID con opciones administradas de disponibilidad |
| Búsquedas clave valor a cualquier escala | DynamoDB | Acceso sin servidor a elementos por clave primaria |
| Búsqueda de texto completo y analítica de logs | OpenSearch Service | Búsqueda por índice invertido que los escaneos relacionales no igualan |

### Revisión guiada: separa la ruta de las transacciones de cada patrón complementario

Los síntomas de la plataforma indican que sus servicios se eligieron por conveniencia de infraestructura y no según el comportamiento de acceso. Empieza con un inventario breve: las lecturas de sesiones necesitan una ruta de baja latencia basada en claves; la API del catálogo necesita un sistema transaccional de registro; los editores necesitan semántica de archivos compartidos; los informes necesitan lecturas analíticas; y el recurso compartido de archivos heredado necesita una decisión de migración o compatibilidad. Traslada los datos de sesión solo después de definir el diseño de claves, la caducidad y el comportamiento cuando no existe una sesión. Mantén las transacciones en RDS o Aurora cuando se necesiten coherencia relacional y combinaciones, y evita enviar lecturas analíticas al mismo nodo principal durante las horas punta de la API. Una réplica de lectura o una copia en un almacén de datos puede atender los informes; registra las expectativas empresariales sobre la actualidad de los datos. EFS o una opción adecuada de FSx resuelve el acceso concurrente a archivos de forma distinta al almacenamiento de objetos de S3; los niveles de ciclo de vida pueden reducir el costo de los artefactos terminados, pero el plan debe incluir cómo se recuperan. Añade ElastiCache solo para lecturas frecuentes medidas y prueba la ruta de fallo de caché de vuelta a la base de datos. Tras la migración, revisa la latencia de la API, la contención de bloqueos, el retraso de la réplica, la tasa de aciertos de caché y el costo según el patrón de acceso.

:::predict Una lectura analítica ralentiza la API de clientes, los bloqueos de archivos paralizan a los editores y las consultas de sesiones cargan el nodo principal relacional. ¿Qué mapa de servicios debería proponer la revisión de arquitectura?
Separa los patrones: mantén las transacciones relacionales en RDS o Aurora, atiende los informes mediante una réplica o una copia en un almacén de datos, usa EFS o un servicio FSx adecuado para archivos compartidos y traslada las sesiones basadas en claves a un patrón de DynamoDB diseñado para ese fin. Considera ElastiCache solo para lecturas frecuentes medidas y verifica el comportamiento cuando no hay aciertos.
:::

:::warning Errores comunes
- Forzar cada patrón de acceso sobre una sola instancia relacional porque el equipo conoce SQL.
- Guardar archivos que necesitan bloqueo y semántica de directorio directo como objetos S3.
- Montar un volumen EBS en muchas instancias esperando comportamiento de archivo compartido.
- Leer desde una réplica asíncrona para flujos de leer lo que se escribió que necesitan el primario.
- Diseñar claves de DynamoDB sin considerar particiones calientes bajo la forma real del tráfico.
:::

:::exam-lens Enfoque del examen
- Asigne almacenamiento según interfaz, modelo de uso compartido y comportamiento de ciclo de vida.
- Asigne bases de datos según el patrón dominante de consulta: claves, relaciones, búsqueda, grafos o escaneos.
- Separe lecturas analíticas de primarios transaccionales.
- Respete el comportamiento de rendimiento de servicios como retardo de réplica y distribución de particiones.
- Cachee lecturas calientes cerca de la aplicación y pruebe la ruta de fallo de caché.
:::

## Resumen

- S3 es objetos, EBS es bloque, EFS y FSx son archivos compartidos.
- RDS y Aurora sirven cargas relacionales; DynamoDB sirve acceso por clave a escala.
- Existen almacenes específicos para búsqueda, grafos, documentos y warehousing.
- El retardo de réplica y los puntos calientes de partición son restricciones de diseño, no sorpresas.
- El patrón de acceso en el enunciado decide el servicio, no la familiaridad.
