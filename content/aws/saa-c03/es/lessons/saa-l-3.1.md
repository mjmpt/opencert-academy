---
id: saa-l-3.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.1]
lang: es
title: "Almacenamiento de bloques y archivos de alto rendimiento: EBS, instance store, EFS y FSx"
summary: "Separe los requisitos de IOPS, rendimiento, latencia, uso compartido y fallos antes de elegir almacenamiento de bloques o de archivos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html
    title: "Amazon EBS volume types"
    checked: 2026-12-23
    expect: ["80,000", "256,000", "st1", "sc1"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html
    title: "Amazon EBS General Purpose SSD volumes"
    checked: 2026-12-23
    expect: ["125 mib/s", "500 iops per gib"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/provisioned-iops.html
    title: "Amazon EBS Provisioned IOPS SSD volumes"
    checked: 2026-12-23
    expect: ["block express", "april 30, 2025"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html
    title: "AWS CLI reference: ec2 describe-volumes"
    checked: 2026-12-23
    expect: ["volume-id", "throughput"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/InstanceStorage.html
    title: "Amazon EC2 instance store"
    checked: 2026-12-23
    expect: ["instance store", "temporary"]
  - url: https://docs.aws.amazon.com/efs/latest/ug/performance.html
    title: "Amazon EFS performance"
    checked: 2026-12-23
    expect: ["elastic", "provisioned", "bursting"]
  - url: https://docs.aws.amazon.com/fsx/latest/WindowsGuide/what-is.html
    title: "What is Amazon FSx for Windows File Server?"
    checked: 2026-12-23
    expect: ["smb", "active directory"]
  - url: https://docs.aws.amazon.com/fsx/latest/LustreGuide/what-is.html
    title: "What is Amazon FSx for Lustre?"
    checked: 2026-12-23
    expect: ["lustre", "amazon s3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El equipo tiene cuatro solicitudes de almacenamiento distintas
Una empresa de analítica ejecuta una base de datos PostgreSQL en EC2. Sus pequeñas escrituras aleatorias exigen latencia estable en horas pico. Los procesos por lotes necesitan rendimiento sostenido para grandes archivos secuenciales. Los servidores de aplicación Linux en varias AZ deben montar simultáneamente un directorio de informes. Un equipo de Windows requiere acceso SMB controlado por Active Directory. La solicitud de compra llama a las cuatro cargas almacenamiento rápido. El ticket de cambio necesita un objetivo distinto de rendimiento y acceso para cada una.
:::

## Defina la unidad de rendimiento y el modelo de uso compartido

IOPS cuenta operaciones por segundo. El rendimiento (throughput) mide bytes por segundo. La latencia mide cuánto tarda una operación. Si una aplicación emite 18,000 operaciones por segundo con un tamaño promedio de 16 KiB, el ancho de banda ronda los 281 MiB/s en esa carga simplificada. Compruebe ambas cifras porque alcanzar un límite puede reducir las operaciones completadas respecto a lo esperado. Con otro tamaño de solicitud, el mismo número de operaciones mueve más o menos datos. Mida la mezcla de lectura y escritura, la profundidad de cola y la latencia por percentil.

Un dispositivo de bloques presenta un volumen al sistema operativo. Un servicio de archivos expone un conjunto compartido de rutas mediante un protocolo como NFS o SMB. Decida si los procesos en distintas máquinas necesitan acceso concurrente de lectura y escritura a un mismo directorio. Conectar un volumen de bloques es otra operación y no crea semántica de archivos compartidos. Incluso un sistema en clúster que admite un dispositivo de bloques compartido exige coordinación adecuada para su sistema de archivos y carga.

| Carga de trabajo | Candidato | Qué debe probar el equipo |
|---|---|---|
| Disco de arranque EC2 o bloques general | EBS gp3 | Límites de IOPS y rendimiento del volumen y la instancia |
| E/S transaccional sostenida con latencia estricta | EBS io2 Block Express en instancia compatible | Latencia de escritura y rendimiento con la profundidad de cola probada |
| Grandes archivos secuenciales en EBS | EBS st1 si el perfil de rendimiento encaja | Rendimiento en toda la ejecución, incluido el saldo de ráfagas |
| Datos temporales regenerables | EC2 instance store | Tiempo de reconstrucción y comportamiento si desaparece el nodo |
| Acceso concurrente a directorio Linux entre AZ | Regional Amazon EFS | Montaje NFS, latencia de operación y modo de rendimiento |
| Usuarios Windows compartiendo archivos con identidades de directorio | Amazon FSx for Windows File Server | Ruta SMB, permisos de Active Directory y disponibilidad requerida |
| Archivos de cómputo distribuido con interfaz Lustre e integración S3 | Amazon FSx for Lustre | Rendimiento en procesamiento paralelo y persistencia de salida |

## Compare las configuraciones de EBS con los límites reales de la instancia

La [referencia de EBS gp3](https://docs.aws.amazon.com/ebs/latest/userguide/general-purpose.html) indica una línea base de 3,000 IOPS y 125 MiB/s de rendimiento. Los máximos actuales de Región de AWS pueden alcanzar 80,000 IOPS y 2,000 MiB/s con tamaño de volumen suficiente y las proporciones de aprovisionamiento requeridas. AWS Outposts tiene límites distintos. Elevar el rendimiento aprovisionado es independiente de agrandar el disco lógico, sujeto a esos límites. Por ejemplo, a 500 IOPS por GiB, el techo completo de 80,000 IOPS requiere al menos 160 GiB de capacidad. La regla ayuda a detectar cuándo un volumen de prueba muy pequeño no puede alcanzar el valor pedido.

AWS documenta que todos los volúmenes io2, incluidos los anteriores, usan la arquitectura Block Express. En instancias Nitro compatibles, io2 puede admitir hasta 256,000 IOPS y 4,000 MiB/s bajo las condiciones documentadas. La [tabla de tipos de volumen EBS](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-volume-types.html) también distingue los límites más antiguos de gp2 e io1. Use en el diseño los techos de ancho de banda e IOPS de la instancia. Añadir más rendimiento aprovisionado no permite que una instancia pequeña supere sus límites de EBS. Pruebe la base de datos y los volúmenes adyacentes juntos si comparten el ancho de banda EBS de la instancia.

Un volumen de una sola AZ almacena sus datos de forma redundante dentro de su AZ. Donde es compatible, los volúmenes Multi-AZ gp3 e io2 replican de forma síncrona hacia una AZ en espera separada. La réplica en espera no puede usarse para lecturas ni escrituras hasta la conmutación por error. Aprovisione y ensaye la ruta de recuperación de aplicación e instancia en la AZ en espera. Mida la latencia de escritura por la copia entre AZ y use snapshots u otros puntos de recuperación para pérdida lógica. Un par de volúmenes activo y en espera cumple un propósito distinto al de un sistema EFS montado concurrentemente por clientes EC2 en ambas AZ.

## Inspeccione la configuración de EBS usada en la prueba

Los [ejemplos describe-volumes de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-volumes.html#examples) muestran cómo seleccionar volúmenes y proyectar campos. Esta versión de solo lectura usa el ID de volumen directamente para inspeccionar IOPS aprovisionados, rendimiento y zona de conexión. Sustituya el ID ilustrativo y la Región por un recurso de entorno aislado.

```bash
aws ec2 describe-volumes --region eu-west-1 \
  --volume-ids vol-0123456789abcdef0 \
  --query 'Volumes[0].{Type:VolumeType,SizeGiB:Size,IOPS:Iops,ThroughputMiBs:Throughput,AZ:AvailabilityZone}' \
  --output json
```

Esta configuración simulada gp3 ilustra un aprovisionamiento intencionalmente insuficiente para la tasa de E/S indicada. Si la aplicación necesita 18,000 IOPS y unos 281 MiB/s, la carga observada supera ambos valores aprovisionados.

```json
{"Type": "gp3", "SizeGiB": 256, "IOPS": 12000, "ThroughputMiBs": 250, "AZ": "eu-west-1a"}
```

Antes de pagar por io2, compare una configuración gp3 bien dimensionada con io2 usando la misma prueba representativa. Compruebe si cada una cumple tanto la latencia como la tasa de operaciones. Ejecute la prueba en un volumen desechable de formación con la mezcla de lectura y escritura relevante. Guarde la latencia por percentil, recuento de operaciones, ancho de banda y tipo de instancia EC2. Añada una comprobación con otros volúmenes activos para observar contención a nivel de instancia.

Para un proceso por lotes que lee grandes bloques, registre el rendimiento de toda la entrada en lugar del mejor minuto. Compare la tasa sostenida con el tiempo necesario para terminar. Suponga que el equipo lee 1,024 GiB y reserva una hora para esa transferencia. La ruta de disco necesita un promedio cercano a 291 MiB/s solo para leer la entrada. Si lectura y escritura comparten la ruta, sume lo escrito y deje margen para el trabajo de aplicación. Compare el resultado tras calentar la caché de archivos y con datos suficientemente grandes para exponer almacenamiento más lento.

## Verifique la ruta de archivos y el comportamiento ante fallos

Para el directorio de informes Linux, coloque un destino de montaje de Regional Amazon EFS en cada AZ con clientes. Elija rendimiento Elastic cuando la actividad varía y el equipo desea que el rendimiento siga la demanda, o evalúe rendimiento aprovisionado o bursting cuando encaje con su modelo operativo. Monte el directorio desde dos subredes distintas y compruebe si ambas pueden leer y escribir un informe esperado. Verifique propiedad y permisos usando la identidad de la aplicación. Si los clientes son Windows y la autenticación usa Active Directory, pruebe el acceso SMB previsto con FSx for Windows File Server.

Registre el tiempo para abrir un informe y el tiempo para leer su contenido. Una transferencia grande mide rendimiento, mientras que listar y abrir muchos informes pequeños ejercita también operaciones de metadatos.

Instance store es un dispositivo de bloques temporal conectado al host. Un área temporal puede usarlo cuando la aplicación puede reconstruir salidas desde entradas duraderas. Una copia programada al final de una ejecución no basta si el nodo desaparece antes y el negocio requiere el estado intermedio. Use un punto de control a nivel de aplicación en almacenamiento duradero y ensaye el reinicio. Para un trabajo distribuido que necesite un sistema de archivos paralelo de alto rendimiento asociado con datos en S3, evalúe FSx for Lustre con el número previsto de clientes y pruebe cómo guardar los datos resultantes.

:::exam-lens Ajuste los requisitos de E/S y acceso al tipo de almacenamiento
Compruebe IOPS, rendimiento y latencia de forma independiente en el volumen y en la instancia. Use almacenamiento de bloques para un dispositivo de bloques y EFS o un servicio FSx adecuado cuando los clientes necesiten acceso concurrente a archivos compartidos. Verifique la resiliencia entre AZ por separado del acceso concurrente y la recuperación a un punto en el tiempo.
:::
