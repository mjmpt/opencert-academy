---
id: saa-l-3.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: es
title: "Rendimiento de S3, almacenamiento híbrido y movimiento de datos: Storage Gateway, DataSync y Transfer Family"
summary: "Separe el acceso híbrido continuo, las transferencias de socios y la migración masiva, y valide el rendimiento de Amazon S3 y de las transferencias."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/optimizing-performance.html
    title: "Best practices for optimizing Amazon S3 performance"
    checked: 2026-12-23
    expect: ["partitioned prefix", "503"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/upload-objects.html
    title: "Uploading S3 objects"
    checked: 2026-12-23
    expect: ["50 tb", "5 gb"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/qfacts.html
    title: "Amazon S3 multipart upload limits"
    checked: 2026-12-23
    expect: ["48.8 tib", "10,000"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html
    title: "Enabling and using S3 Transfer Acceleration"
    checked: 2026-12-23
    expect: ["use_accelerate_endpoint", "s3-accelerate.amazonaws.com"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/selecting-content-from-objects.html
    title: "Querying data in place with Amazon S3 Select"
    checked: 2026-12-23
    expect: ["no longer available to new customers"]
  - url: https://docs.aws.amazon.com/storagegateway/latest/userguide/WhatIsStorageGateway.html
    title: "What is AWS Storage Gateway?"
    checked: 2026-12-23
    expect: ["storage gateway", "file gateway"]
  - url: https://docs.aws.amazon.com/datasync/latest/userguide/choosing-task-mode.html
    title: "Choosing an AWS DataSync task mode"
    checked: 2026-12-23
    expect: ["enhanced mode", "basic mode"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/what-is-aws-transfer-family.html
    title: "What is AWS Transfer Family?"
    checked: 2026-12-23
    expect: ["sftp", "as2"]
  - url: https://docs.aws.amazon.com/transfer/latest/userguide/create-as2-transfer-server.html
    title: "Create a Transfer Family AS2 server"
    checked: 2026-12-23
    expect: ["vpc hosted", "amazon s3"]
  - url: https://docs.aws.amazon.com/snowball/latest/developer-guide/snowball-edge-availability-change.html
    title: "AWS Snowball Edge availability change"
    checked: 2026-12-23
    expect: ["new customers", "data transfer terminal"]
  - url: https://docs.aws.amazon.com/datatransferterminal/latest/userguide/what-is-dtt.html
    title: "What is AWS Data Transfer Terminal?"
    checked: 2026-12-23
    expect: ["reservation", "enterprise support"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un estudio tiene cuatro problemas de movimiento de datos
Un estudio de cine sigue editando metraje desde un recurso compartido de archivos local. Equipos remotos suben clips desde otros continentes, un socio envía un paquete SFTP diario y el equipo de archivo debe transferir diez petabytes. El ticket de operaciones pide evidencia de finalización en cada ruta. El metraje más reciente debe estar disponible para los trabajos de renderizado antes de que termine de copiarse todo el archivo histórico.
:::

## Identifique qué intenta hacer cada cliente

| Carga de trabajo | Candidato | Qué debe verificar el estudio |
|---|---|---|
| Los editores siguen usando un recurso local respaldado en la nube | S3 File Gateway | Comportamiento de caché, finalización de carga y acceso local |
| Equipos remotos suben objetos grandes a un bucket de propósito general compatible | S3 Transfer Acceleration y multipart upload | Tiempo transcurrido, tasa de éxito y costo frente a la ruta estándar |
| Un socio envía un paquete SFTP con su cliente existente | AWS Transfer Family | Alcance del endpoint, mapeo de identidad y llegada a la ubicación asignada |
| Copiar un archivo grande por la red disponible | AWS DataSync | Rendimiento efectivo, recuento de archivos, permisos y verificación |
| La capacidad de red no basta para el plazo previsto | Mayor conectividad o una opción física elegible | Disponibilidad, tasa de ingesta medida, manejo y verificación |

S3 File Gateway expone un recurso compartido mediante NFS o SMB y usa almacenamiento de objetos S3 con caché local. Planifique quién cambia los archivos en esa ruta y cuándo los consumidores en la nube deben esperar un objeto completo. Un recurso compartido de Gateway no hace que las escrituras directas en S3 sean idénticas a ediciones concurrentes en un servidor de archivos local. Para otras interfaces, Volume Gateway presenta volúmenes de bloques iSCSI y Tape Gateway presenta una biblioteca de cintas virtual. Elija la interfaz que usa el sistema existente y ensaye el acceso a una muestra restaurada.

AWS Transfer Family gestiona la conexión SFTP del socio. Confirme qué protocolo, tipo de endpoint, proveedor de identidad y servicio de almacenamiento son compatibles. Por ejemplo, un servidor AS2 usa almacenamiento S3 y un endpoint alojado en VPC. El servidor SFTP del estudio puede usar un destino S3 con identidad y directorio mapeado para el socio. Compruebe que el socio pueda subir a su ruta asignada y que el equipo de ingesta encuentre los archivos completos esperados. Pruebe una ruta de destino rechazada con una identidad desechable antes de incorporar usuarios de producción.

## Ajuste el rendimiento de S3 al patrón de solicitudes

Use prefijos de clave que permitan a los trabajadores leer distintos grupos de objetos en paralelo. S3 aprovisiona rendimiento conforme crece la demanda. La documentación del servicio indica tasas de referencia por prefijo particionado, incluidos al menos 3,500 solicitudes de escritura por segundo o 11,000 solicitudes GET o HEAD por segundo. El tráfico nuevo puede superar el escalado inicial y devolver respuestas HTTP 503 Slow Down. Aumente la concurrencia gradualmente en un ejercicio representativo y supervise volumen de datos, tiempos de respuesta y reintentos. Use reintentos con retroceso y jitter para evitar que varios clientes vuelvan a golpear juntos.

Multipart upload permite subir partes distintas de un objeto grande de forma independiente y en paralelo. Reintente la parte fallida si una carga se interrumpe. La documentación actual de AWS indica un límite de 5 GB para un solo PUT y un tamaño máximo de objeto multiparte de 48.8 TiB en su tabla de límites. Compruebe el tamaño de parte y el número total de partes admitidos por el cliente, y reserve suficiente disco o memoria para las partes concurrentes. Considere una regla de ciclo de vida del bucket para cancelar cargas multiparte incompletas tras un periodo adecuado.

Las solicitudes GET de rango de bytes obtienen solo los bytes que necesita el lector. Si los datos están estructurados para analítica, evalúe un motor de consulta como Athena. Amazon S3 Select sigue disponible para clientes que ya lo usan. AWS ya no ofrece la función a nuevos clientes. Cuando los consumidores necesiten un sistema de archivos compartido POSIX o SMB, pruebe un servicio compatible con esa semántica.

## Compare las rutas de carga estándar y acelerada

La [guía de S3 Transfer Acceleration de AWS](https://docs.aws.amazon.com/AmazonS3/latest/userguide/transfer-acceleration-examples.html) muestra cómo el ajuste `use_accelerate_endpoint` de AWS CLI selecciona el endpoint acelerado. Adapte el enfoque de perfiles separados en un entorno aislado donde Transfer Acceleration ya esté habilitado. Sustituya el bucket ilustrativo y aporte una muestra desechable. Ambos perfiles deben usar credenciales del entorno aislado y la misma Región del bucket. Los comandos de configuración solo cambian los dos perfiles locales nombrados. Los comandos de copia escriben dos objetos de formación.

```bash
aws configure set s3.use_accelerate_endpoint false --profile studio-standard
aws configure set s3.use_accelerate_endpoint true --profile studio-accelerated

time aws --profile studio-standard s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/standard.mov
time aws --profile studio-accelerated s3 cp sample-clip.mov \
  s3://studio-uploads-training/benchmarks/accelerated.mov
```

Ejecute la prueba desde la ubicación remota donde los equipos reportan lentitud. Mantenga constantes el archivo origen, bucket, cliente, enlace y demás ajustes de CLI. Alterne el orden durante varias ejecuciones porque el tráfico de fondo altera la velocidad observada. Verifique que ambos objetos tengan el tamaño e integridad esperados. Transfer Acceleration tiene costo y su beneficio varía por ruta. Conserve los tiempos medidos y la estimación de cargo antes de adoptarlo.

## Dimensione la migración del archivo según el rendimiento efectivo

DataSync puede mover datos de forma programada entre ubicaciones compatibles. Verifique si la tarea requiere un agente y elija un modo compatible. Enhanced mode puede solapar listado, preparación, transferencia y verificación. Basic mode ejecuta las etapas en secuencia y tiene cuotas de elementos. Los orígenes locales NFS, SMB o HDFS necesitan el agente adecuado para Enhanced mode. Comience con una muestra representativa que incluya rutas anidadas y muchos archivos pequeños. Registre resultados de transferencia y verificación, estime el número de objetos y reserve tiempo para la ejecución incremental final.

Suponga que el archivo contiene diez petabytes decimales y el enlace entrega 800 megabits por segundo efectivos. Divida los bytes totales multiplicados por ocho entre bits por segundo: la transferencia tardaría unos cien millones de segundos, o 3.17 años de uso continuo. A 25 gigabits por segundo efectivos, solo la carga útil tardaría unos 37 días. Añada margen para listados, archivos pequeños, lecturas en origen, trabajos fallidos, verificación y cambios generados mientras continúa la producción. Priorice el metraje sin renderizar para que la próxima entrega no espere archivos antiguos.

AWS Snowball Edge está limitado a clientes existentes según el cambio de disponibilidad de AWS. Un cliente nuevo puede evaluar una conexión de mayor capacidad, una oferta de migración de socio o una instalación AWS Data Transfer Terminal disponible. Una terminal es un sitio reservable donde el cliente lleva sus propios dispositivos y usa acceso de alta velocidad a AWS. Compruebe los requisitos de acceso actuales: la documentación de AWS limita la disponibilidad directa a clientes de AWS Enterprise Support y dirige al resto a AWS Support. Incluya tiempo de transporte y preparación además del tiempo de carga.

:::exam-lens Ajuste la interfaz, el patrón de transferencia y el plazo
Storage Gateway cubre acceso híbrido continuo. DataSync transfiere un conjunto de datos entre ubicaciones compatibles. Transfer Family atiende el protocolo de transferencia de un socio. Multipart upload y Transfer Acceleration abordan el rendimiento de carga individual. Use la tasa efectiva de transferencia y la disponibilidad actual del producto para elegir una ruta de migración.
:::
