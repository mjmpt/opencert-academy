---
id: clf-l-3.6
exam: clf-c02
lang: es
title: "Almacenamiento en AWS: clases de almacenamiento de S3, EBS, EFS, FSx y copias de seguridad"
summary: "Almacenamiento de objetos, de bloques y de archivos, cómo las clases de almacenamiento de S3 y las reglas de ciclo de vida cambian costo por velocidad de acceso, y las opciones de almacenamiento híbrido y de copias de seguridad."
---

## Escenario

Un despacho de abogados está cerrando su sala de servidores. Almacena contratos escaneados que los abogados abren con frecuencia durante el primer mes, rara vez después, y casi nunca después de un año, pero el despacho debe conservarlos durante diez años. Su aplicación de gestión documental se ejecutará en EC2 y necesita un disco rápido para su base de datos. Los usuarios de Windows quieren una unidad compartida con los mismos permisos de carpeta que tienen hoy. Dos oficinas sucursales con enlaces lentos quieren acceso local a los archivos recientes. El responsable de TI recibe un ticket: "Un servicio de almacenamiento por necesidad, un plan de costos para los contratos y un plan de copias de seguridad que cubra todo".

## Lo que necesita saber
### Tres tipos de almacenamiento

| Tipo | Cómo se guardan los datos | Servicios de AWS | Acceso |
|---|---|---|---|
| **De objetos** | Objetos completos con metadatos en un bucket plano | **Amazon S3** | API HTTP, desde cualquier lugar con permiso |
| **De bloques** | Bloques de tamaño fijo en un volumen, como un disco duro | **Amazon EBS**, almacenamiento de instancia | Conectado a una instancia EC2 |
| **De archivos** | Archivos y carpetas en un sistema de archivos compartido | **Amazon EFS**, **Amazon FSx** | Montado por muchos servidores mediante NFS o SMB |

### Amazon S3

**Amazon Simple Storage Service (Amazon S3)** guarda objetos en **buckets**. Cada objeto tiene una clave (su nombre), los datos y los metadatos. S3 escala sin límites que tenga que planificar, y está diseñado para una durabilidad muy alta al almacenar los datos de forma redundante. Se usa para copias de seguridad, lagos de datos, sitios web estáticos, medios y archivos de aplicaciones. El acceso se controla con políticas de IAM, políticas de bucket y la configuración de Block Public Access.

### Clases de almacenamiento de S3

| Clase | Ideal para | Nota |
|---|---|---|
| **S3 Standard** | Datos de acceso frecuente | Sin cargo por recuperación |
| **S3 Intelligent-Tiering** | Patrones de acceso desconocidos o cambiantes | Mueve los objetos entre niveles de acceso automáticamente |
| **S3 Standard-IA** | Datos de acceso poco frecuente que deben leerse rápido | Precio de almacenamiento más bajo, cargo por recuperación |
| **S3 One Zone-IA** | Datos poco frecuentes que se pueden volver a crear | Se guardan en una sola zona de disponibilidad |
| **S3 Express One Zone** | Latencia muy baja para datos de uso frecuente en una AZ | Clase de alto rendimiento |
| **S3 Glacier Instant Retrieval** | Datos de archivo que se leen una vez por trimestre, necesarios en milisegundos | Precio de archivo, acceso inmediato |
| **S3 Glacier Flexible Retrieval** | Archivos que se leen pocas veces, aceptable esperar minutos u horas | Costo bajo |
| **S3 Glacier Deep Archive** | Conservación a largo plazo leída una o dos veces al año, aceptable esperar horas | Costo más bajo |

### Ciclo de vida de S3

Las reglas de **S3 Lifecycle** mueven los objetos a clases más baratas a medida que envejecen (**acciones de transición**) y los eliminan cuando ya no hacen falta (**acciones de expiración**). Las reglas pueden aplicarse a un bucket completo, a un prefijo o a objetos con una etiqueta. Así funciona el plan de contratos sin que nadie mueva archivos a mano.

### Amazon EBS y almacenamiento de instancia

**Amazon Elastic Block Store (Amazon EBS)** proporciona volúmenes de almacenamiento de bloques para instancias EC2. Un volumen Single-AZ se conecta a una instancia EC2 en la misma zona de disponibilidad. EBS Multi-AZ replica de forma síncrona los volúmenes gp3 e io2 compatibles en otra zona de la misma Región. La réplica en espera admite lecturas y escrituras después de la conmutación por error. Conserva sus datos cuando la instancia se detiene. Las **instantáneas (snapshots)** son copias de seguridad de un volumen en un momento dado, guardadas por AWS, que puede copiar a otras Regiones. Los tipos de volumen difieren en rendimiento y precio, desde SSD de uso general hasta SSD de IOPS aprovisionadas para bases de datos exigentes.

El **almacenamiento de instancia (instance store)** es un disco temporal conectado físicamente al host. Sus datos se pierden cuando la instancia se detiene o termina. Úselo solo para cachés y datos temporales.

### Almacenamiento de archivos: Amazon EFS y Amazon FSx

- **Amazon EFS** es un sistema de archivos elástico y sin servidor para cargas de trabajo Linux mediante NFS. Muchas instancias en distintas zonas de disponibilidad pueden montarlo a la vez, y crece y se reduce automáticamente.
- **Amazon FSx** ofrece sistemas de archivos totalmente administrados basados en sistemas de archivos populares: **FSx para Windows File Server** (SMB, integración con Active Directory, permisos de Windows), **FSx para Lustre** (computación de alto rendimiento), **FSx para NetApp ONTAP** y **FSx para OpenZFS**.

### Almacenamiento híbrido: AWS Storage Gateway

**AWS Storage Gateway** da a las aplicaciones locales acceso al almacenamiento en la nube. **Amazon S3 File Gateway** presenta buckets de S3 como un recurso compartido de archivos NFS o SMB en la oficina, con una caché local para los archivos recientes. Otros tipos de puerta sirven volúmenes y copias de seguridad en cinta virtual.

### Copias de seguridad: AWS Backup

**AWS Backup** centraliza y automatiza las copias de seguridad de servicios como EBS, EFS, FSx, RDS, DynamoDB y S3. Un **plan de copias de seguridad** define la programación, la retención y las reglas de copia, y asigna los recursos por etiqueta. Las **bóvedas de copias de seguridad (backup vaults)** guardan los puntos de recuperación, y puede copiarlos a otra Región o cuenta.

## Cómo funciona en la práctica

El responsable de TI escribe el plan de almacenamiento.

```text
Necesidad                     Servicio                        Ajuste
Contratos escaneados          Bucket de Amazon S3 contracts-prod  Regla de ciclo de vida abajo
Disco de la base de datos     Volumen Amazon EBS gp3         Cifrado, instantáneas diarias
de la aplicación
Unidad compartida de Windows  FSx para Windows File Server   Unido al AD del despacho,
                                                            despliegue Multi-AZ
Oficinas sucursales           Amazon S3 File Gateway         Recurso SMB, caché local
Copias de seguridad           AWS Backup                     Plan por etiqueta backup=daily
```

### La regla de ciclo de vida de los contratos

```text
{
  "Rules": [
    {
      "ID": "contracts-10-years",
      "Filter": { "Prefix": "scans/" },
      "Status": "Enabled",
      "Transitions": [
        { "Days": 30,  "StorageClass": "STANDARD_IA" },
        { "Days": 365, "StorageClass": "DEEP_ARCHIVE" }
      ],
      "Expiration": { "Days": 3650 }
    }
  ]
}
```

```text
aws s3api put-bucket-lifecycle-configuration --bucket contracts-prod --lifecycle-configuration file://lifecycle.json
```

Los escaneos nuevos empiezan en S3 Standard mientras los abogados los usan. Después de 30 días pasan a Standard-IA, que sigue siendo legible en milisegundos. Después de un año pasan a Glacier Deep Archive, la clase más barata, donde una restauración tarda horas. Después de diez años caducan. El despacho advierte a los abogados de que los contratos con más de un año necesitan una solicitud de restauración.

### El plan de copias de seguridad

El plan de AWS Backup se ejecuta cada día a la 01:00, conserva las copias diarias durante 35 días y las mensuales durante siete años, y copia los puntos de recuperación mensuales a una segunda Región. Cada volumen de EBS y el sistema de archivos de FSx llevan la etiqueta `backup=daily`, así que los recursos nuevos se incluyen automáticamente.

## Errores comunes

- **Usar almacenamiento de instancia para datos que necesita conservar.** Se pierde cuando la instancia se detiene.
- **Esperar que un volumen de EBS se conecte a muchas instancias o a otra AZ.** Usa EFS o FSx para archivos compartidos; use instantáneas para mover un volumen.
- **Elegir EFS para recursos compartidos de Windows.** EFS es NFS para Linux; los recursos compartidos SMB de Windows usan FSx para Windows File Server.
- **Archivar en Deep Archive datos que la gente necesita en minutos.** Las restauraciones tardan horas; use Glacier Instant Retrieval o Standard-IA.
- **Guardar la única copia de datos importantes en One Zone-IA.** Vive en una sola AZ; úsela solo para datos que pueda volver a crear.

## Enfoque del examen

- Distinguir el almacenamiento de objetos, de bloques y de archivos, y asociarlos a S3, EBS y EFS o FSx.
- Elegir una clase de S3 según la frecuencia de acceso y el tiempo de recuperación.
- Explicar cómo las reglas de ciclo de vida de S3 mueven y caducan los objetos.
- Saber que el almacenamiento de instancia es temporal y que EBS persiste independientemente de la instancia.
- Reconocer Storage Gateway para el acceso híbrido y AWS Backup para la gestión centralizada de copias de seguridad.

## Resumen

- S3 es almacenamiento de objetos en buckets; EBS es almacenamiento de bloques para una instancia; EFS y FSx son sistemas de archivos compartidos.
- Las clases de S3 van desde Standard para acceso frecuente hasta Glacier Deep Archive para el costo más bajo.
- Las reglas de ciclo de vida hacen transición y expiración de objetos automáticamente por antigüedad, prefijo o etiqueta.
- FSx para Windows File Server sirve recursos SMB con permisos de Windows; EFS sirve Linux mediante NFS.
- Storage Gateway conecta las sedes locales con el almacenamiento en la nube; AWS Backup centraliza los planes de copias de seguridad.
