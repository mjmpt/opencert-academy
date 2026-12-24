---
id: clf-l-3.6
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.6]
lang: es
title: "Almacenamiento en AWS: clases de almacenamiento de S3, EBS, EFS, FSx y copias de seguridad"
summary: "Almacenamiento de objetos, de bloques y de archivos, cómo las clases de almacenamiento de S3 y las reglas de ciclo de vida cambian costo por velocidad de acceso, y las opciones de almacenamiento híbrido y de copias de seguridad."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/storage-class-intro.html
    title: "Understanding and managing Amazon S3 storage classes (AWS documentation)"
    checked: 2026-11-24
    expect: ["S3 Standard", "S3 Intelligent-Tiering", "S3 Glacier Deep Archive", "S3 One Zone-IA"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lifecycle-mgmt.html
    title: "Managing the lifecycle of objects (AWS documentation)"
    checked: 2026-11-24
    expect: ["lifecycle"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/what-is-ebs.html
    title: "What is Amazon EBS? (AWS documentation)"
    checked: 2026-11-24
    expect: ["block storage"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes (AWS documentation)"
    checked: 2026-12-23
    expect: ["synchronously replicates", "standby replica"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/whatisefs.html
    title: "What is Amazon Elastic File System? (AWS documentation)"
    checked: 2026-11-24
    expect: ["file system"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Windows File Server"]
  - url: https://docs.aws.amazon.com/aws-backup/latest/devguide/whatisbackup.html
    title: "What is AWS Backup? (AWS documentation)"
    checked: 2026-11-24
    expect: ["centralize"]
  - url: https://docs.aws.amazon.com/filegateway/latest/files3/what-is-file-s3.html
    title: "What is Amazon S3 File Gateway? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Storage Gateway"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-versioning.html
    title: "get-bucket-versioning (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the versioning state of a bucket"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/s3api/get-bucket-lifecycle-configuration.html
    title: "get-bucket-lifecycle-configuration (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Returns the lifecycle configuration information set on the bucket"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Salida de la sala de servidores y plan de retención de 10 años para un despacho jurídico
Un despacho de abogados que cierra su sala de servidores necesita cuatro patrones de almacenamiento más copias de seguridad centralizadas: (1) contratos legales escaneados que se abren con frecuencia durante 30 días, rara vez entre los meses 2 y 12, y se archivan durante 10 años; (2) almacenamiento en disco persistente y de baja latencia para una base de datos documental en EC2; (3) unidades compartidas de Windows que conserven permisos SMB de Active Directory; y (4) caché local de sucursales sobre enlaces WAN lentos. Asignar servicios de objetos, bloques, archivos, híbridos y de copias de seguridad mantiene el almacenamiento duradero y económico.
:::

## Almacenamiento de objetos, bloques y archivos en AWS

| Categoría de almacenamiento | Servicio de AWS | Protocolo / conexión | Persistencia y alcance Multi-AZ | Encaje en el despacho jurídico |
|---|---|---|---|---|
| **Objetos** | **Amazon S3** | API HTTPS (buckets planos + claves de objeto) | Durabilidad altísima en varias AZ (excepto clases One Zone) | Contratos escaneados, copias de seguridad, lagos de datos, sitios estáticos |
| **Bloques (persistente)** | **Amazon EBS** | Un volumen de una sola AZ se conecta a EC2 en esa AZ | Persiste al detener o iniciar EC2. Las instantáneas de un momento dado pueden copiarse a otra Región. | Disco de la base de datos documental en EC2 (`gp3` SSD) |
| **Bloques (efímero)** | **EC2 Instance Store** | NVMe/SSD conectado físicamente al host | **Temporal**: los datos se pierden al detener o terminar la instancia | Solo espacio temporal y cachés desechables |
| **Archivos (Linux NFS)** | **Amazon EFS** | Sistema de archivos **NFS** elástico sin servidor | Montado simultáneamente por muchas instancias Linux en varias AZ | Contenido web o de aplicaciones Linux compartido |
| **Archivos (Windows / especializado)** | **Amazon FSx** | **FSx for Windows File Server (SMB + AD)**, FSx for Lustre (HPC), NetApp ONTAP, OpenZFS | Sistemas de archivos administrados Multi-AZ | Unidades compartidas de Windows conservando permisos NTFS nativos de AD |
| **Caché híbrida** | **AWS Storage Gateway** | **Amazon S3 File Gateway** expone buckets S3 como recursos SMB/NFS locales con caché de archivos frecuentes | Conecta oficinas locales con S3 | Sucursales sobre enlaces lentos |
| **Copia de seguridad central** | **AWS Backup** | **Planes de copia** y bóvedas unificados por etiquetas en EBS, EFS, FSx, RDS, DynamoDB y S3 | Puntos de recuperación automatizados entre Regiones y cuentas | Política diaria de copia para la etiqueta `backup=daily` |

Al evaluar la conmutación por error, distinga EBS de una sola AZ de los [volúmenes Multi-AZ de EBS](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html). Los volúmenes Multi-AZ `gp3` e `io2` compatibles se replican de forma síncrona hacia un respaldo en una segunda zona de disponibilidad de la misma Región. El respaldo no puede atender lecturas ni escrituras hasta que ocurre la conmutación. Para una aplicación que necesite que muchos clientes Linux en varias zonas usen los mismos archivos al mismo tiempo, evalúe Amazon EFS regional como sistema de archivos compartido.

## Elegir la clase de almacenamiento adecuada de Amazon S3

| Clase de almacenamiento S3 | Patrón de acceso | Velocidad de recuperación | Distinción clave para el examen |
|---|---|---|---|
| **S3 Standard** | Datos activos de acceso frecuente | Milisegundos (sin cargo por recuperación) | Valor por defecto para escaneos recientes (días 0 a 30) |
| **S3 Intelligent-Tiering** | Patrones de acceso **desconocidos o cambiantes** | Milisegundos (cambia niveles automáticamente) | Pequeña cuota de monitoreo; cero cargo por recuperación; optimiza el costo automáticamente |
| **S3 Standard-IA** | Acceso poco frecuente con necesidad inmediata | Milisegundos (cargo por GB recuperado) | Datos poco frecuentes Multi-AZ (días 30 a 365) |
| **S3 One Zone-IA** | Datos poco frecuentes y **recreables** | Milisegundos | Almacenado en **una sola AZ** (menor costo, se pierde si falla la AZ) |
| **S3 Express One Zone** | Datos frecuentes de latencia ultrabaja en una AZ | Milisegundos de un solo dígito | Clase S3 de mayor rendimiento |
| **S3 Glacier Instant Retrieval** | Archivo leído cerca de una vez por trimestre con necesidad **inmediata** | Milisegundos | Costo de archivo con recuperación inmediata |
| **S3 Glacier Flexible Retrieval** | Archivos leídos rara vez | **De minutos a horas** | Archivo equilibrado de bajo costo |
| **S3 Glacier Deep Archive** | Cumplimiento a largo plazo de 7 a 10 años | **Horas** (normalmente 12 horas en estándar) | **Clase de almacenamiento S3 de menor costo** |

## Automatizar el envejecimiento de contratos con reglas de S3 Lifecycle

Las reglas de **S3 Lifecycle** cambian la clase de almacenamiento o hacen que los objetos sean elegibles para expiración según el filtro y la antigüedad configurados. Este ejemplo de entrenamiento define el calendario de transición para el prefijo `scans/`. Acuerde el evento de inicio de retención y los requisitos de liberación con el propietario de los registros antes de añadir la expiración. Si necesita protección frente a eliminaciones, evalúe la retención a nivel de versión o la retención legal con [S3 Object Lock](https://docs.aws.amazon.com/AmazonS3/latest/userguide/object-lock.html).

```json
{
  "Rules": [
    {
      "ID": "contracts-storage-tiers",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ]
    }
  ]
}
```

```bash
aws s3api get-bucket-versioning \
  --bucket oca-training-archive-example \
  --query '{Status:Status}' \
  --region eu-west-1 \
  --output json
```

## Leer controles de almacenamiento sin modificar el bucket

El ticket de registros legales necesita evidencia de que el control de versiones y las reglas de ciclo de vida están configurados, pero una revisión debe empezar con solicitudes de solo lectura. El siguiente ejercicio local de dos pasos usa comandos de AWS CLI v2 que recuperan estado. El nombre del bucket y la salida son fixtures simulados de entrenamiento, no un bucket real de cliente. La primera lectura pregunta si el control de versiones está habilitado. La segunda lee solo el ID, estado, prefijo y detalles de transición de la regla de ciclo de vida para que el equipo pueda compararla con el ticket de retención.

```oca-lab
{
  "id": "clf-l-3-6-s3-retention-readonly-terminal",
  "type": "terminal",
  "title": "Inspeccionar evidencia de control de versiones y ciclo de vida",
  "prompt": "Compruebe el estado de control de versiones del bucket de archivo de entrenamiento y luego inspeccione su transición de ciclo de vida. No escriba, elimine ni cambie la configuración del bucket.",
  "trademark": "Fixture local ilustrativo de AWS CLI basado en la documentación de AWS CLI. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "promptText": "aws-cloudshell$",
  "hostTitle": "Comprobación de almacenamiento de solo lectura en AWS CloudShell",
  "envBadge": "Fixture local simulado",
  "welcome": "Fixture de archivo de entrenamiento. Bucket: oca-training-archive-example. Esta simulación no envía solicitudes a AWS y no cambia el estado del bucket.",
  "helpText": "El hito 1 lee el control de versiones. El hito 2 lee las reglas de ciclo de vida. Una regla de transición no demuestra que exista una copia de seguridad o restauración probada.",
  "tasks": [
    {
      "id": "read-versioning-state",
      "prompt": "Hito 1: recupere el Status del control de versiones para el bucket de entrenamiento exacto.",
      "hint": "aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '{Status:Status}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-versioning --bucket oca-training-archive-example --query '\\{Status:Status\\}' --region eu-west-1 --output json$"
      ],
      "output": "{\n  \"Status\": \"Enabled\"\n}",
      "success": "El control de versiones está habilitado en la respuesta simulada. Eso puede conservar versiones anteriores de los objetos tras una sobrescritura, pero no demuestra que se haya probado una restauración ni que exista una copia de seguridad aparte.",
      "diagnostics": [
        {
          "match": "^aws s3api put-bucket-versioning",
          "why": "Este ticket pide evidencia de solo lectura. No modifique la configuración de control de versiones del bucket."
        },
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "Mantenga el bucket de entrenamiento exacto, la proyección de estado y la Región de la pista."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "El control de versiones es el primer hito activo. Lea su estado antes de inspeccionar la regla de ciclo de vida."
        }
      ]
    },
    {
      "id": "read-lifecycle-rule",
      "prompt": "Hito 2: tras comprobar el control de versiones, enumere el ID, el estado, el prefijo y la transición de la regla de ciclo de vida configurada para el mismo bucket.",
      "hint": "aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules[].{Id:ID,State:Status,Prefix:Filter.Prefix,Transitions:Transitions}' --region eu-west-1 --output json",
      "accept": [
        "^aws s3api get-bucket-lifecycle-configuration --bucket oca-training-archive-example --query 'Rules\\[\\]\\.\\{Id:ID,State:Status,Prefix:Filter\\.Prefix,Transitions:Transitions\\}' --region eu-west-1 --output json$"
      ],
      "output": "[\n  {\n    \"Id\": \"archive-compliance-logs\",\n    \"State\": \"Enabled\",\n    \"Prefix\": \"logs/\",\n    \"Transitions\": [\n      {\n        \"Days\": 90,\n        \"StorageClass\": \"GLACIER\"\n      }\n    ]\n  }\n]",
      "success": "La regla simulada se aplica al prefijo logs/ y transiciona los objetos coincidentes tras 90 días. Confirme que el prefijo y el plazo coinciden con la política de retención aprobada antes de realizar cualquier cambio.",
      "diagnostics": [
        {
          "match": "^aws s3api get-bucket-versioning",
          "why": "La lectura del control de versiones ya se completó. Continúe con la lectura de ciclo de vida del mismo bucket de entrenamiento."
        },
        {
          "match": "^aws s3api put-bucket-lifecycle-configuration",
          "why": "Este ejercicio es una inspección, no un cambio de configuración. Use la operación get para leer la regla actual."
        },
        {
          "match": "^aws s3api get-bucket-lifecycle-configuration",
          "why": "Mantenga el bucket exacto, la proyección de prefijo y el formato de salida para poder comprobar la regla frente al ticket."
        }
      ]
    }
  ]
}
```

Una transición habilitada hacia `GLACIER` no equivale a un trabajo de copia de seguridad completado. Lifecycle administra transiciones de clase de almacenamiento y acciones de expiración de objetos. AWS Backup administra planes de copia de seguridad y puntos de recuperación para los recursos admitidos. El control de versiones puede conservar versiones anteriores cuando se sobrescribe una clave, pero los administradores deben seguir entendiendo la retención de versiones, los permisos y las acciones de ciclo de vida. Un ejercicio de restauración debe elegir un punto de recuperación aprobado, restaurarlo en una ubicación aislada, verificar el objeto esperado y sus controles de acceso, y registrar cuánto tardó. El ejercicio no debe sobrescribir el bucket activo de contratos como prueba.

Para el despacho, relacione el requisito legal original con una clase y una expectativa de recuperación antes de optimizar el precio. Los escaneos que se abren con frecuencia pueden empezar en S3 Standard. Si el acceso se vuelve incierto, puede evaluarse S3 Intelligent-Tiering, con sus propias opciones de monitoreo y niveles de archivo. Un documento que se necesita en segundos no debe colocarse en una clase cuya restauración tarda minutos u horas. Una tarifa de almacenamiento más baja puede ser la respuesta incorrecta cuando una solicitud legal tiene un plazo corto de recuperación. One Zone-IA solo es adecuada cuando los datos son recreables y el riesgo de una sola AZ es aceptable, no para la única copia conservada de un contrato firmado.

El ejemplo de ciclo de vida también necesita una revisión de política. El fixture transiciona objetos bajo `logs/` tras 90 días; no expresa una regla de retención de contratos de diez años. Una regla de transición en producción debe apuntar al prefijo o a las etiquetas correctas y usar el calendario exacto aprobado. Antes de habilitar la expiración, confirme las retenciones legales y los requisitos de conservación con el propietario de los registros. En un bucket con control de versiones, revise cómo interactúan la expiración de la versión actual y la retención de versiones no actuales para que una versión antigua no permanezca indefinidamente ni desaparezca antes de lo previsto. Documente quién aprobó la regla, cuándo debe producirse cada transición y cómo verificará el equipo una muestra restaurada tras el cambio.

Por último, ajuste la interfaz de almacenamiento a cómo usan los datos los clientes. EBS es almacenamiento de bloques conectado a cómputo para el volumen de una base de datos; no es una unidad compartida de Windows. EFS proporciona NFS compartido para clientes Linux. FSx for Windows File Server ofrece SMB e integración con Active Directory donde importan las ACL de Windows y los recursos compartidos conocidos. S3 es una API de objetos, no un disco POSIX montado por defecto. Storage Gateway puede almacenar en caché archivos respaldados por S3 para una sucursal, pero el equipo debe probar el comportamiento ante interrupciones WAN y la capacidad de la caché. AWS Backup centraliza los planes de copia compatibles, aunque el soporte por servicio, la retención, los controles de bóveda y los permisos de restauración siguen requiriendo revisión.

:::predict Prevé antes de comprobar: un equipo necesita un sistema de archivos compartido montado simultáneamente por 15 instancias EC2 con **Windows** mediante **SMB** y **permisos de Active Directory**, Y necesita una clase de almacenamiento de S3 para datos con patrones de acceso **totalmente impredecibles**. Nombre ambos servicios exactos de AWS.
**1. Amazon FSx for Windows File Server** (recursos compartidos de archivos SMB administrados con integración nativa con Active Directory; **Amazon EFS** es solo NFS para Linux). **2. Amazon S3 Intelligent-Tiering** (mueve objetos automáticamente entre niveles de acceso a medida que cambian los patrones de acceso).
:::

:::warning Trampas comunes del examen sobre almacenamiento en AWS
- **Guardar datos persistentes en EC2 Instance Store**: Instance Store es efímero y desaparece cuando la instancia se detiene o termina; use **Amazon EBS** para discos de bloques persistentes.
- **Elegir EFS para recursos compartidos SMB de Windows**: EFS usa NFS para Linux; use **Amazon FSx for Windows File Server** para recursos compartidos SMB/AD de Windows.
- **Guardar datos irremplazables en S3 One Zone-IA**: One Zone-IA reside en una sola zona de disponibilidad; úsela solo para datos fáciles de volver a crear (como miniaturas).
- **Esperar lecturas en milisegundos desde Glacier Deep Archive**: Deep Archive tarda horas en restaurar; elija **S3 Glacier Instant Retrieval** cuando los objetos archivados deban leerse de inmediato.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.6)
- Distinga el almacenamiento de objetos S3, el almacenamiento de bloques persistente EBS, el almacenamiento temporal EC2 Instance Store y los sistemas de archivos compartidos como Amazon EFS y Amazon FSx for Windows File Server.
- Domine las **clases de almacenamiento de S3**: **Intelligent-Tiering** (acceso desconocido o cambiante), **One Zone-IA** (recreable), **Glacier Instant** (archivo en ms), **Glacier Flexible** (min a horas) y **Glacier Deep Archive** (menor costo, horas).
- Conozca **S3 Lifecycle** (transiciones y expiración), **AWS Storage Gateway / S3 File Gateway** (caché híbrida local hacia S3) y **AWS Backup** (planes centralizados de copias de seguridad entre servicios).
:::
