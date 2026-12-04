---
id: saa-l-4.1
exam: saa-c03
lang: es
title: "Almacenamiento optimizado en coste: clases de almacenamiento de S3, políticas de ciclo de vida y EBS dimensionado"
summary: "Cómo reducir el coste de almacenamiento en AWS asociando las clases de S3 a los patrones de acceso, automatizando las transiciones con reglas de ciclo de vida, eligiendo los tipos de volumen EBS y controlando el crecimiento de las copias de seguridad y las instantáneas."
---

## Escenario

La factura de AWS de una empresa de medios muestra que el almacenamiento ya cuesta más que el cómputo. Guarda 900 TB de vídeo en S3 Standard, aunque las analíticas indican que el 80 por ciento de los objetos no se ha leído en más de seis meses. Todas las instancias EC2 usan volúmenes io1 "porque son rápidos", la mayoría con menos del 10 por ciento de sus IOPS aprovisionadas, y las instantáneas nocturnas de EBS se conservan para siempre. El director financiero pide al arquitecto un plan para reducir el gasto en almacenamiento sin perder datos ni romper el flujo de edición.

## Lo que necesita saber
### Clases de almacenamiento de S3

Amazon S3 ofrece clases de almacenamiento con precios distintos para el almacenamiento, la recuperación y la duración mínima. Elegir la clase adecuada para cada patrón de acceso es el mayor ahorro en almacenamiento.

| Clase | Acceso habitual | Notas |
|---|---|---|
| S3 Standard | Frecuente | Baja latencia, sin cargo por recuperación |
| S3 Intelligent-Tiering | Desconocido o cambiante | Mueve los objetos entre niveles de acceso automáticamente por una pequeña tarifa de monitorización; sin cargos por recuperación |
| S3 Standard-IA | Poco frecuente, pero rápido cuando hace falta | Precio de almacenamiento más bajo, cargo por recuperación, duración mínima de almacenamiento y cargos por tamaño de objeto |
| S3 One Zone-IA | Poco frecuente, datos que se pueden volver a generar | Almacenado en una sola zona de disponibilidad; menor coste, menos resiliencia |
| S3 Glacier Instant Retrieval | Raro, pero necesita acceso en milisegundos | Precio de archivo con lecturas instantáneas |
| S3 Glacier Flexible Retrieval | Archivo; de minutos a horas | Menor coste de almacenamiento; opciones de recuperación con velocidades distintas |
| S3 Glacier Deep Archive | Archivo a largo plazo; horas | El coste de almacenamiento más bajo |
| S3 Express One Zone | Latencia muy baja, una sola AZ | Clase de rendimiento, no de ahorro de coste |

Las clases de acceso poco frecuente y de archivo cobran por la recuperación y tienen **duraciones mínimas de almacenamiento**. Pasar objetos pequeños o de vida corta a ellas puede costar más que dejarlos en Standard. Intelligent-Tiering encaja con datos cuyo patrón de acceso no puede predecir.

### Políticas de ciclo de vida

Las reglas de **ciclo de vida de S3** aplican acciones a los objetos automáticamente según su antigüedad, su prefijo o su etiqueta:

- Las **acciones de transición** mueven los objetos a una clase más barata tras un número de días.
- Las **acciones de caducidad** eliminan objetos, versiones antiguas o cargas multiparte incompletas.

Con el versionado activado, las versiones antiguas siguen acumulando coste; añada reglas para caducar las **versiones no actuales** tras un tiempo definido. Elimine también las **cargas multiparte incompletas**, que no aparecen en los listados normales pero se siguen facturando. **S3 Storage Lens** y el **análisis de clase de almacenamiento** muestran los patrones de acceso y ayudan a decidir cuándo hacer la transición.

### Almacenamiento de bloques: tipos de volumen EBS

| Tipo | Uso | Notas de coste |
|---|---|---|
| gp3 (SSD de uso general) | La mayoría de las cargas | Rendimiento base incluido; las IOPS y el rendimiento pueden subirse de forma independiente del tamaño |
| gp2 | Uso general antiguo | Rendimiento ligado al tamaño; gp3 suele ser más barato |
| io2 / io1 (SSD de IOPS aprovisionadas) | Bases de datos que necesitan IOPS altas y constantes | Paga las IOPS aprovisionadas, se usen o no |
| st1 (HDD optimizado para rendimiento) | Cargas secuenciales grandes, como registros | Coste bajo por GB |
| sc1 (HDD frío) | Datos a los que se accede poco | El coste de EBS más bajo |

Dimensionar bien significa elegir el tipo y el tamaño que cubren las necesidades medidas. Las métricas de CloudWatch, como `VolumeReadOps`, `VolumeWriteOps` y el rendimiento, muestran el uso real. Pasar de io1 a gp3 cuando las necesidades de IOPS son moderadas suele reducir mucho el coste. **Elastic Volumes** permite cambiar el tipo y el tamaño sin desconectar el volumen.

### Almacenamiento de archivos

**Amazon EFS** ofrece las clases de almacenamiento Standard y de Acceso Poco Frecuente (y Archivo), con gestión del ciclo de vida que mueve los archivos no accedidos durante un periodo definido. **Amazon FSx** ofrece sistemas de archivos gestionados (Windows File Server, Lustre, NetApp ONTAP, OpenZFS) con sus propias opciones de coste, como la deduplicación de datos y los pools de capacidad.

### Coste de copias de seguridad e instantáneas

Las instantáneas de EBS son incrementales, pero conservar todas las instantáneas diarias para siempre suma mucho. Use **Amazon Data Lifecycle Manager** o los planes de **AWS Backup** para definir la retención, y pase las instantáneas a largo plazo al nivel **EBS Snapshots Archive** cuando el tiempo de restauración lo permita. Elimine las instantáneas de volúmenes borrados y las AMI que ya no use.

## Cómo funciona en la práctica

El plan de la empresa de medios:

```text
1. Analizar: activar Storage Class Analysis y Storage Lens en los buckets de vídeo
   -> 80% de los objetos sin lecturas en 180 días; la edición trabaja con los 60 días más recientes
2. Regla de ciclo de vida en el prefijo raw/:
   - Día 60: transición a S3 Standard-IA
   - Día 180: transición a S3 Glacier Flexible Retrieval
   - Versiones no actuales: caducar tras 30 días
   - Cargas multiparte incompletas: abortar tras 7 días
3. Buckets con patrón desconocido (recursos de marketing): S3 Intelligent-Tiering
4. EBS: revisar las IOPS de CloudWatch; convertir los volúmenes io1 de menos de 3.000 IOPS a gp3
5. Instantáneas: plan de AWS Backup con retención diaria de 35 días, y copias mensuales archivadas
6. Medir: comparar el gasto en almacenamiento de Cost Explorer al cabo de uno y de tres meses
```

Fragmento de la configuración del ciclo de vida:

```text
{
  "Rules": [{
    "ID": "raw-video-tiering",
    "Filter": { "Prefix": "raw/" },
    "Status": "Enabled",
    "Transitions": [
      { "Days": 60,  "StorageClass": "STANDARD_IA" },
      { "Days": 180, "StorageClass": "GLACIER" }
    ],
    "NoncurrentVersionExpiration": { "NoncurrentDays": 30 },
    "AbortIncompleteMultipartUpload": { "DaysAfterInitiation": 7 }
  }]
}
```

Cambiar el tipo de un volumen con la CLI de AWS:

```text
aws ec2 modify-volume --volume-id vol-0abc123 --volume-type gp3 --iops 3000 --throughput 125
```

Antes de archivar, confirma con los editores con qué rapidez necesitan recuperar el material antiguo. Las restauraciones de Glacier Flexible Retrieval tardan de minutos a horas; si los editores necesitan acceso inmediato de vez en cuando, Glacier Instant Retrieval es la opción mejor, aunque su precio de almacenamiento sea más alto.

### Pensar en el coste total

La clase de almacenamiento más barata no siempre es la elección más barata. Sume el precio de almacenamiento, los cargos por recuperación, los costes de las solicitudes, las duraciones mínimas y las tarifas por borrado anticipado, y compárelo con el patrón de acceso previsto. Una clase poco usada que se lee mucho durante una auditoría anual puede costar más que Standard-IA. Modele algunos escenarios en la calculadora de precios de AWS antes de cambiar conjuntos de datos grandes.

## Errores comunes

- **Pasar objetos pequeños a las clases IA o Glacier.** El tamaño mínimo de objeto y los cargos por objeto pueden superar el ahorro.
- **Olvidar las versiones no actuales** en buckets con versionado; hacen crecer la factura en silencio.
- **Ignorar las cargas multiparte incompletas.**
- **Pagar IOPS aprovisionadas que no se usan.** Mida y después dimensione a gp3.
- **Conservar instantáneas para siempre** sin una política de retención.
- **Archivar datos que se necesitan con rapidez** y pagar después recuperaciones urgentes.

## Enfoque del examen

- Elija la clase de almacenamiento de S3 para un patrón de acceso y una necesidad de durabilidad.
- Diseñe reglas de ciclo de vida para transiciones, caducidad, versiones no actuales y cargas multiparte.
- Elija los tipos de volumen EBS y dimensiónelos con métricas.
- Controle el coste de copias de seguridad e instantáneas con políticas de retención y niveles de archivo.

## Resumen

- Asocie las clases de S3 a los patrones de acceso; use Intelligent-Tiering cuando no esté seguro.
- Las reglas de ciclo de vida automatizan las transiciones y los borrados, incluidas las versiones antiguas.
- gp3 es el tipo de EBS por defecto y más rentable; paga IOPS aprovisionadas solo cuando sea necesario.
- Defina retención para instantáneas y copias de seguridad, y archive las copias a largo plazo.
- Compare el coste total, incluidos los cargos por recuperación y por duración mínima.
