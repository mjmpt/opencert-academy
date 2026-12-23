---
id: dva3-l-1.3e
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-1.3
- dva3-2.1
lang: es
title: 'Otros almacenes de datos: objetos en S3, bases de datos relacionales y búsqueda'
summary: Uso de Amazon S3 desde el código (URL prefirmadas, carga multiparte, versionado, ciclo de vida), conexiones a RDS y Aurora, OpenSearch para búsqueda y elección de almacén según el patrón de acceso.
sources:
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/using-presigned-url.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - presigned
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
  title: Amazon S3 multipart upload limits (Amazon S3)
  checked: 2026-12-23
  expect:
  - 48.8 TiB
  - maximum object size
- url: https://docs.aws.amazon.com/AmazonS3/latest/API/API_GetObject.html
  title: GetObject byte ranges (Amazon S3 API Reference)
  checked: 2026-12-23
  expect:
  - specified byte range
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
  title: Querying data in place with Amazon S3 Select (Amazon S3)
  checked: 2026-12-23
  expect:
  - no longer available to new customers
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
  title: Managing the lifecycle of objects (Amazon S3)
  checked: 2026-12-13
  expect:
  - lifecycle
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/versioning-workflows.html
  title: Versioning workflows (Amazon S3)
  checked: 2026-12-13
  expect:
  - versioning
- url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
  title: Amazon RDS Proxy
  checked: 2026-12-13
  expect:
  - connection pool
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service?
  checked: 2026-12-13
  expect:
  - opensearch
---

:::brief Las cargas binarias inflan las copias de seguridad de la base relacional
Un portal de documentos permite a los usuarios subir contratos de hasta 2 GB, compartir un enlace de descarga que funciona durante una hora, conservar versiones antiguas, mover archivos de más de un año a almacenamiento más barato y buscar dentro del texto de los documentos. Los metadatos son relacionales, con uniones (joins) entre clientes, contratos y facturas. Cada necesidad apunta a un almacén de datos distinto. El examen de desarrollador espera que elija el almacén a partir del **patrón de acceso** y escriba el código que lo usa.
:::

## Elegir entre S3, bases relacionales y motores de búsqueda según los datos

### Elegir un almacén a partir del patrón de acceso

| Patrón de acceso | Encaja | Por qué |
|---|---|---|
| Búsquedas clave-valor o de documentos a cualquier escala, milisegundos de un dígito | DynamoDB | Administrado, escala horizontalmente |
| Archivos grandes, imágenes, copias de seguridad, registros, sitios estáticos | S3 | Almacenamiento de objetos, muy duradero |
| Uniones, transacciones entre varias tablas, informes SQL | RDS o Aurora | Motor relacional |
| Búsqueda de texto completo, coincidencia aproximada, análisis de registros | OpenSearch Service | Índice invertido, consultas de búsqueda |
| Lecturas en menos de un milisegundo de datos frecuentes | ElastiCache o DAX | En memoria |
| Sistema de archivos compartido en red para muchas instancias | Amazon EFS | Sistema de archivos POSIX |

### Amazon S3 desde el código

S3 almacena **objetos** (datos más metadatos) en **buckets**, direccionados mediante una **clave**. No existen carpetas reales, solo claves con `/` en ellas. Se aplica consistencia fuerte de lectura tras escritura en todas las operaciones.

- **URL prefirmadas (presigned URLs)**: una URL que lleva una firma hecha con las credenciales del firmante, de modo que alguien sin credenciales de AWS pueda hacer `GET` o `PUT` de un objeto durante un tiempo limitado. La URL es válida por el menor tiempo entre su caducidad configurada y la vigencia de las credenciales que la firmaron. Si firma con las credenciales temporales de un rol, la URL deja de funcionar cuando caducan esas credenciales. Una URL prefirmada es la forma estándar de permitir que un navegador **suba archivos directamente a S3**, para que los archivos grandes no pasen por su API o función Lambda (que tienen límites de carga útil).
- **Carga multiparte (multipart upload)**: divide un objeto grande en partes que se suben en paralelo y se reintentan de forma independiente, y luego se completan. Úsela para archivos grandes (recomendada desde unos 100 MB, obligatoria por encima de 5 GB para un solo `PUT`). Los gestores de transferencia del SDK lo hacen automáticamente (`upload_file` en boto3, `aws s3 cp` en la CLI). Las cargas incompletas siguen generando costos de almacenamiento hasta que se abortan, así que añada una regla de ciclo de vida para **abortar cargas multiparte incompletas**. El tamaño máximo de un objeto con carga multiparte es de 48,8 TiB.
- **Versionado**: cuando se habilita en un bucket, cada sobrescritura o eliminación conserva la versión anterior. Una eliminación añade un **marcador de eliminación** y la versión previa puede restaurarse. El versionado protege frente a eliminaciones y sobrescrituras accidentales, y es obligatorio para la replicación.
- **Reglas de ciclo de vida**: **transicionan** automáticamente objetos hacia clases de almacenamiento más económicas (por ejemplo S3 Standard-IA, clases Glacier) tras N días, los **caducan**, caducan versiones anteriores no actuales y abortan cargas incompletas.
- **Notificaciones de eventos**: S3 puede enviar eventos (objeto creado, eliminado) a Lambda, SQS, SNS o EventBridge, lo que inicia el procesamiento cuando llega un archivo.
- **Cifrado** activado de forma predeterminada (SSE-S3). SSE-KMS ofrece control de claves y una pista de auditoría (consulta las lecciones de seguridad).
- **Seleccionar lo que lee**: el encabezado `Range` lee parte de un objeto. GetObject lee un solo intervalo de bytes por solicitud. S3 Select filtra registros dentro de un objeto compatible y sigue disponible para clientes que ya lo usan.

### Bases de datos relacionales: RDS y Aurora

Amazon RDS ejecuta motores relacionales administrados (PostgreSQL, MySQL, MariaDB, Oracle, SQL Server, Db2). **Amazon Aurora** es el motor compatible con MySQL y PostgreSQL creado por AWS con almacenamiento compartido en tres Zonas de Disponibilidad, hasta 15 réplicas de lectura y conmutación por error rápida. Ambos ofrecen copias de seguridad, parches y alta disponibilidad **Multi-AZ**. Las **réplicas de lectura** escalan lecturas (con replicación asíncrona, por lo que las lecturas pueden ir algo atrasadas). Los desarrolladores gestionan:

- **Conexiones**: un cliente usa un endpoint DNS, usuario y contraseña (o autenticación de base de datos con IAM, o un secreto de Secrets Manager). Mantenga la contraseña fuera del código.
- **Agrupación de conexiones (connection pooling)**: cada entorno de Lambda abre su propia conexión, y cientos de entornos concurrentes pueden agotar el límite de conexiones de la base de datos. **Amazon RDS Proxy** mantiene un grupo de conexiones y multiplexa sus clientes sobre él. También puede exigir autenticación IAM y reducir el tiempo de conmutación por error.
- **Los cambios de esquema y migraciones** pertenecen a su pipeline de despliegue, no al código de inicio de la aplicación.
- **Aurora Serverless** y la **RDS Data API** le permiten ejecutar SQL sobre HTTPS sin gestionar conexiones, útil desde Lambda.

### Amazon OpenSearch Service

Amazon OpenSearch Service es un motor de búsqueda y análisis administrado (del proyecto de código abierto OpenSearch). Envía documentos JSON a un **índice** y los consulta mediante texto completo, coincidencia aproximada, filtros y agregaciones. Sirve para cuadros de búsqueda, análisis de registros y métricas, y observabilidad. **No** es una base de datos primaria: úselo como un almacén derivado, sincronizado desde el sistema de registro, por ejemplo mediante una función Lambda que lee DynamoDB Streams e indexa cada cambio. El acceso se restringe con solicitudes firmadas con IAM, control de acceso detallado y ubicación en VPC.

### Ciclo de vida de los datos

Planifique el ciclo de vida de los datos en cada almacén: **TTL** en DynamoDB para caducar elementos, reglas de **ciclo de vida** en S3 para transicionar y caducar objetos, **copias de seguridad automatizadas** con periodo de retención e instantáneas en RDS, y rotación de índices o **gestión de estado de índices** en OpenSearch para borrar índices antiguos.

**Leer de una réplica justo después de escribir.** El retraso de replicación puede mostrar datos desactualizados. Lea del escritor cuando necesite su propia escritura.

## Guardar objetos grandes en S3 y metadatos en la base de datos

El flujo del portal:

1. El navegador pide a la API una URL de carga. La API devuelve un `PUT` prefirmado.
2. El navegador sube el archivo de 2 GB directamente a S3.
3. S3 emite un evento `ObjectCreated` que inicia una función Lambda para extraer texto e indexarlo en OpenSearch, y escribe los metadatos en Aurora.
4. Un enlace para compartir es otra URL prefirmada, esta vez un `GET` válido durante una hora.

Cree las URL prefirmadas con boto3:

```python
import boto3
from botocore.config import Config

s3 = boto3.client("s3", config=Config(signature_version="s3v4"))

upload_url = s3.generate_presigned_url(
    "put_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf",
            "ContentType": "application/pdf"},
    ExpiresIn=900,                      # 15 minutes
)

share_url = s3.generate_presigned_url(
    "get_object",
    Params={"Bucket": "contracts-prod", "Key": "u42/contract-7.pdf"},
    ExpiresIn=3600,                     # one hour
)
```

Con la CLI v2, un enlace rápido de descarga prefirmado:

```bash
aws s3 presign s3://contracts-prod/u42/contract-7.pdf --expires-in 3600
```

Active el versionado y una política de ciclo de vida que mueva archivos antiguos y limpie:

```bash
aws s3api put-bucket-versioning --bucket contracts-prod \
  --versioning-configuration Status=Enabled

aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod \
  --lifecycle-configuration '{
    "Rules": [{
      "ID": "age-out",
      "Status": "Enabled",
      "Filter": {"Prefix": ""},
      "Transitions": [{"Days": 365, "StorageClass": "GLACIER"}],
      "NoncurrentVersionExpiration": {"NoncurrentDays": 90},
      "AbortIncompleteMultipartUpload": {"DaysAfterInitiation": 7}
    }]
  }'
```

Conéctese a Aurora desde Lambda mediante RDS Proxy, usando un secreto en lugar de una contraseña escrita en el código (consulte la lección sobre secretos). Cree la conexión fuera del controlador para reutilizarla y deje que el proxy absorba la cantidad de conexiones.

Por último, mantenga sincronizado el índice de búsqueda: una función conectada al stream de la tabla o al evento de S3 llama a la API `_bulk` o de indexación de OpenSearch con una solicitud firmada con SigV4. Si se pierde el índice, reconstrúyalo desde el sistema de registro.

:::predict ¿Por qué usar una URL prefirmada de S3 para subir archivos en lugar de pasar archivos grandes por API Gateway y Lambda?
Las URL prefirmadas permiten subir directamente a S3 con permisos temporales acotados, evitando límites de tamaño y coste extra de cómputo.
:::

:::warning Evitar almacenar archivos multimedia grandes en tablas transaccionales
- **Transmitir cargas grandes a través de API Gateway o Lambda.** Los límites de carga útil y el costo hacen que falle. Use URL prefirmadas o carga multiparte desde el cliente.
- **URL prefirmada firmada por credenciales de corta duración.** El enlace muere cuando termina la sesión del rol, antes de `ExpiresIn`.
- **Bucket público para compartir.** Use URL prefirmadas o URL firmadas de CloudFront. Mantenga activado Bloquear el acceso público.
- **No abortar nunca cargas multiparte.** Las partes huérfanas cuestan dinero. Añada la regla de ciclo de vida.
- **Una flota de Lambda conectándose directamente a RDS.** Agotamiento de conexiones al escalar. Use RDS Proxy.
- **Usar OpenSearch como almacén primario.** Son datos derivados. Mantenga la fuente de verdad en otro lado.
:::

:::exam-lens Seleccionar el almacén AWS adecuado para cada patrón de acceso
- Empareje el patrón de acceso con el almacén, incluido OpenSearch para búsquedas y Aurora o RDS para necesidades relacionales.
- Use correctamente URL prefirmadas, carga multiparte, versionado y reglas de ciclo de vida en escenarios de S3.
- Reconoce a RDS Proxy como la respuesta al agotamiento de conexiones desde Lambda.
- Tenga claro que las réplicas de lectura sirven para escalar lecturas y Multi-AZ para disponibilidad.
- Planifique el ciclo de vida de datos: TTL, reglas de ciclo de vida, retención de copias de seguridad.

Puntos clave:

- Elija el almacén según el patrón de acceso: DynamoDB, S3, RDS o Aurora, OpenSearch, cachés en memoria.
- Funciones de S3 para desarrolladores: URL prefirmadas, carga multiparte, versionado, ciclo de vida, eventos.
- RDS Proxy agrupa conexiones para clientes sin servidor. Las réplicas escalan lecturas y Multi-AZ da conmutación por error.
- OpenSearch es un motor de búsqueda alimentado desde la fuente de verdad.
- Todo almacén necesita un plan de retención y ciclo de vida.
:::
