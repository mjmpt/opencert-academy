---
id: saa-l-3.1
exam: saa-c03
lang: es
title: "Almacenamiento de bloques y de archivos de alto rendimiento: EBS, almacenamiento de instancia, EFS y FSx"
summary: "Asocie el almacenamiento de bloques y de archivos a las necesidades de rendimiento: tipos de volumen EBS, almacenamiento de instancia, modos de rendimiento de EFS y la familia FSx."
---

## Escenario

Una empresa de analítica de trading ejecuta una base de datos PostgreSQL en EC2 que necesita una E/S de disco constante y de latencia muy baja. Sus trabajos por lotes escriben archivos de registro grandes de forma secuencial. Veinte servidores de aplicación en tres zonas de disponibilidad necesitan un directorio compartido para informes, y un equipo de Windows necesita un recurso compartido de archivos SMB con permisos de Active Directory. Una única respuesta de "disco rápido" no cubre las cuatro necesidades, y debe elegir un tipo de almacenamiento para cada una.

## Lo que necesita saber
### Características que determinan la elección

El rendimiento del almacenamiento tiene varias dimensiones: **IOPS** (operaciones por segundo, importantes para lecturas y escrituras aleatorias pequeñas, como en las bases de datos), **rendimiento** (MB/s, importante para transferencias secuenciales grandes, como registros y analítica), **latencia** (tiempo por operación) y **escalabilidad** (cuán grande y cuántos clientes). El tipo de acceso también importa: bloques (un host, volumen en bruto), archivos (compartido, con semántica POSIX o SMB) y objetos (HTTP, tratado en la lección siguiente).

### Amazon EBS

EBS proporciona almacenamiento en bloques para EC2. Los volúmenes de una sola AZ replican los datos dentro de esa AZ. Los volúmenes gp3 e io2 Multi-AZ compatibles replican de forma síncrona a una AZ de espera. La réplica en espera admite lecturas y escrituras después de la conmutación por error. Las instantáneas ofrecen puntos de recuperación.

| Tipo | Soporte | Punto fuerte | Uso |
|---|---|---|---|
| gp3 | SSD | Base de 3.000 IOPS y 125 MiB/s. Hasta 80.000 IOPS y 2.000 MiB/s con el tamaño y aprovisionamiento requeridos en las Regiones de AWS. Outposts tiene límites propios. | Opción por defecto para la mayoría de cargas, volúmenes de arranque |
| gp2 | SSD | IOPS ligadas al tamaño (créditos de ráfaga), más antiguo | Heredado, migrar a gp3 |
| io2 Block Express | SSD | Todos los volúmenes io2 usan Block Express. En instancias Nitro compatibles alcanzan hasta 256.000 IOPS y 4.000 MiB/s según la configuración. | Bases de datos críticas con IOPS sostenidas |
| io1 | SSD | IOPS aprovisionadas, más antiguo | Heredado |
| st1 | HDD | Bajo coste, optimizado para rendimiento | Big data, procesamiento de registros, secuencial |
| sc1 | HDD | HDD en frío de menor coste | Acceso poco frecuente, secuencial de gran tamaño |

Reglas prácticas: elija gp3 salvo que pueda demostrar la necesidad de más IOPS que el máximo de gp3 o de Multi-Attach, en cuyo caso io2. Elija st1 para cargas secuenciales de flujo, y sc1 solo para datos fríos. Los volúmenes HDD no pueden ser volúmenes de arranque. El rendimiento también está limitado por la **instancia**: una instancia EC2 tiene sus propios límites de ancho de banda y de IOPS de EBS, así que un volumen rápido en una instancia pequeña se desperdicia. Las instancias **optimizadas para EBS** ofrecen ancho de banda dedicado. Puede modificar el tipo, el tamaño y las IOPS de un volumen en uso (Elastic Volumes). **Multi-Attach** en io1 e io2 permite que varias instancias Nitro de la misma AZ conecten un mismo volumen para aplicaciones en clúster. Las instantáneas son incrementales, y **Fast Snapshot Restore** elimina la latencia del primer acceso al crear volúmenes desde instantáneas.

### Almacenamiento de instancia de EC2

El almacenamiento de instancia es disco conectado físicamente al host. Ofrece IOPS y rendimiento muy altos sin coste adicional (NVMe SSD en instancias optimizadas para almacenamiento), pero los datos son **efímeros**: se pierden si la instancia se detiene, entra en hibernación o falla el hardware. Úselo para cachés, búferes, espacio temporal y almacenes de datos replicados como Cassandra o Kafka, donde la aplicación tolera la pérdida de un nodo. Nunca lo use como única copia de datos importantes.

### Amazon EFS

Amazon EFS es un sistema de archivos NFS gestionado y elástico para Linux, compartido por miles de clientes entre AZ. Crece y se reduce automáticamente. Decisiones clave:

- **Modos de rendimiento**: **Elastic** (escala el rendimiento automáticamente según la carga, la opción recomendada por defecto para patrones irregulares o impredecibles), **Provisioned** (defina el rendimiento independientemente del tamaño) y **Bursting** (el rendimiento escala con el tamaño de los datos almacenados).
- **Modo de rendimiento de E/S**: General Purpose (la latencia más baja, recomendado) y Max I/O para cargas muy paralelas, en configuraciones antiguas.
- **Clases de almacenamiento**: Standard, Standard-IA, Archive y variantes One Zone, con gestión del ciclo de vida para mover los archivos fríos.
- Monte con el asistente de montaje `efs` sobre TLS, con destinos de montaje en cada AZ y grupos de seguridad.

EFS funciona con EC2, con contenedores en ECS y EKS, y con Lambda. Tiene mayor latencia por operación que EBS, así que un motor de base de datos sobre EFS suele ser la elección equivocada.

### Amazon FSx

FSx proporciona sistemas de archivos totalmente gestionados basados en tecnologías conocidas:

| Servicio | Protocolo y función | Elija cuando |
|---|---|---|
| FSx para Windows File Server | SMB, Active Directory, DFS, ACL de Windows, Multi-AZ | Aplicaciones Windows, recursos compartidos de usuarios, almacenamiento compartido de SQL Server |
| FSx para Lustre | Sistema de archivos paralelo, latencia de submilisegundos, rendimiento de cientos de GB/s, enlace con S3 | HPC, aprendizaje automático, renderizado de medios |
| FSx para NetApp ONTAP | NFS, SMB, iSCSI, instantáneas, clonación, almacenamiento por niveles | Migrar cargas de NetApp, multiprotocolo |
| FSx para OpenZFS | NFS, instantáneas, clonación, latencia baja | Migrar servidores de archivos ZFS o Linux |

### Cómo elegir

| Requisito | Elija |
|---|---|
| Volumen de arranque, base de datos general | EBS gp3 |
| IOPS sostenidas más altas, base de datos crítica | EBS io2 |
| Rendimiento secuencial grande a bajo coste | EBS st1 |
| Espacio temporal muy rápido | Almacenamiento de instancia |
| Sistema de archivos Linux compartido entre AZ | EFS |
| SMB de Windows con AD | FSx para Windows File Server |
| Espacio temporal de HPC ligado a S3 | FSx para Lustre |
| NFS, SMB e iSCSI mezclados desde NetApp | FSx para ONTAP |

## Cómo funciona en la práctica

Para la empresa de analítica:

1. Ponga los datos de PostgreSQL en un volumen io2 dimensionado para el conjunto de trabajo, con 20.000 IOPS aprovisionadas, en una instancia optimizada para EBS cuyos límites de EBS estén por encima de ese número. Ponga el WAL en un volumen gp3 independiente.
2. Ponga los registros por lotes en un volumen st1 conectado a la instancia de lotes, ya que las escrituras son grandes y secuenciales.
3. Cree un sistema de archivos EFS con rendimiento Elastic y destinos de montaje en tres AZ. Móntelo en los 20 servidores para los informes compartidos.
4. Cree un FSx para Windows File Server Multi-AZ unido al Active Directory de la empresa para el recurso compartido SMB.
5. Use almacenamiento de instancia en los nodos de caché para resultados temporales de consultas, y reconstrúyalo desde la base de datos si falla.

```bash
aws ec2 create-volume --availability-zone eu-west-1a --volume-type io2 --size 500 --iops 20000 --encrypted
aws ec2 modify-volume --volume-id vol-0abc1234 --volume-type gp3 --iops 6000 --throughput 250
sudo mount -t efs -o tls fs-0123456789abcdef0:/ /mnt/reports
```

Compare el rendimiento con una herramienta como `fio` que coincida con el tamaño de bloque y la profundidad de cola de la aplicación, y vigile las métricas de CloudWatch `VolumeQueueLength` y `BurstBalance` (gp2 y HDD) para detectar la saturación.

## Errores comunes

- **Comprar IOPS que la instancia no puede entregar.** Revisa los límites de EBS de la instancia.
- **Usar EFS para una base de datos transaccional.** La latencia por operación es demasiado alta.
- **Guardar datos importantes en almacenamiento de instancia.** Desaparecen con la instancia.
- **Usar HDD para E/S aleatoria.** st1 y sc1 están diseñados para rendimiento secuencial.
- **Seguir en gp2 por costumbre.** gp3 suele ser más barato y más predecible.
- **Planificar la conmutación de la aplicación.** Con un volumen EBS Multi-AZ, verifique la instancia, el sistema de archivos y el arranque en la segunda AZ. Para compartir archivos simultáneamente entre AZ, evalúe EFS o FSx.

## Enfoque del examen

- Elija el tipo de volumen EBS a partir de las necesidades de IOPS, rendimiento, latencia y coste.
- Identifique cuándo encajan el almacenamiento de instancia, EFS, FSx para Windows o FSx para Lustre.
- Conoce los límites de EBS conectado a una sola AZ y los topes de rendimiento de la instancia.
- Elija el modo de rendimiento de EFS para cargas irregulares (Elastic).
- Reconoce el almacenamiento que puede escalar para necesidades futuras.

## Resumen

- gp3 es el SSD por defecto, io2 sirve para IOPS altas sostenidas, st1 y sc1 para datos secuenciales y fríos.
- El almacenamiento de instancia es rápido pero efímero.
- EFS es un sistema NFS compartido y elástico. FSx cubre las necesidades de Windows, Lustre, ONTAP y OpenZFS.
- Los límites de la instancia limitan el rendimiento de EBS.
- Use EFS o FSx para el acceso simultáneo a archivos entre varias AZ.
- Asocie el almacenamiento al patrón de acceso y, después, mida.
