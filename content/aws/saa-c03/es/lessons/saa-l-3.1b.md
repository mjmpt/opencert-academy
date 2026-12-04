---
id: saa-l-3.1b
exam: saa-c03
lang: es
title: "Rendimiento de S3, almacenamiento híbrido y movimiento de datos: Storage Gateway, DataSync y Transfer Family"
summary: "Obtenga el mejor rendimiento de Amazon S3 y conecte los entornos locales con AWS Storage Gateway, DataSync y Transfer Family."
---

## Escenario

Un estudio de cine conserva el material en bruto en sus instalaciones y renderiza en AWS. Los editores necesitan abrir archivos desde un recurso compartido local respaldado por almacenamiento en la nube, las subidas de equipos remotos en otros continentes son lentas, y un socio entrega lotes diarios por SFTP a un servidor que el estudio ya no quiere parchear. Además, deben trasladarse a S3 diez petabytes de material de archivo en los próximos meses. Debe elegir los servicios para cada flujo.

## Lo que necesita saber
### Cómo escala S3

Amazon S3 guarda objetos (de hasta 5 TB cada uno) en buckets. Escala las tasas de solicitudes por **prefijo**: la parte de la clave que precede al nombre del objeto. Una aplicación puede alcanzar miles de solicitudes por segundo por prefijo, y puede repartirse entre prefijos para aumentar el total, de modo que un data lake con muchos prefijos puede alcanzar tasas agregadas muy altas. S3 es fuertemente consistente en las lecturas tras las escrituras y en los listados. Ya no necesita prefijos de clave aleatorios para el rendimiento, pero una partición sensata (por fecha o por inquilino) sigue ayudando al acceso paralelo.

Técnicas de rendimiento:

- La **carga multiparte** divide los objetos grandes (recomendada por encima de 100 MB, obligatoria por encima de 5 GB) y sube las partes en paralelo, reintentando solo las partes fallidas.
- Las **lecturas por rango de bytes** descargan partes de un objeto en paralelo, o solo la cabecera necesaria.
- **S3 Transfer Acceleration** enruta las subidas a través de la ubicación de borde de CloudFront más cercana y después por la red troncal de AWS, lo que ayuda a las transferencias de larga distancia hacia un bucket. Tiene un cargo y se activa por bucket.
- El **paralelismo y los clientes basados en AWS CRT** usan varias conexiones para saturar la red.
- **S3 Select y Athena** recuperan solo los datos necesarios de los objetos.
- **CloudFront** almacena en caché los objetos cerca de los lectores.
- **S3 Express One Zone** es una clase de alto rendimiento en una sola AZ para cargas sensibles a la latencia, con acceso de un solo dígito en milisegundos, usando buckets de directorio.
- **Mountpoint para Amazon S3** presenta un bucket como un sistema de archivos local para cargas con muchas lecturas en Linux.

### Almacenamiento híbrido con AWS Storage Gateway

Storage Gateway conecta las aplicaciones locales con el almacenamiento en la nube mediante un dispositivo local (máquina virtual, dispositivo de hardware) o en EC2. Tipos de gateway:

| Gateway | Presenta | Respaldado por | Uso |
|---|---|---|---|
| S3 File Gateway | Recursos compartidos NFS o SMB | Objetos de S3, con caché local | Recursos compartidos de archivos, copias de seguridad, ingesta a data lake |
| Volume Gateway | Volúmenes iSCSI | Volúmenes en caché o almacenados, con instantáneas de EBS en S3 | Copias de seguridad de almacenamiento de bloques, DR |
| Tape Gateway | Biblioteca de cintas virtual | S3 y Glacier | Sustituir la copia de seguridad en cinta física |

La caché local mantiene en las instalaciones los datos usados recientemente para una latencia baja. Use Storage Gateway cuando las aplicaciones siguen funcionando en local y necesitan una conexión continua con el almacenamiento de AWS.

### AWS DataSync

DataSync es un servicio gestionado de transferencia de datos para mover grandes volúmenes entre almacenamiento local (NFS, SMB, HDFS, almacenes de objetos), otras nubes y almacenamiento de AWS (S3, EFS, FSx). Un **agente** de software en el origen lee los datos, y DataSync gestiona la programación, el paralelismo, el cifrado en tránsito, la comprobación de integridad y la limitación de ancho de banda. Es más rápido que las herramientas de copia improvisadas, y encaja tanto en migraciones puntuales como en replicación recurrente. También puede transferir entre servicios de almacenamiento de AWS.

### AWS Transfer Family

Transfer Family proporciona endpoints gestionados de **SFTP, FTPS, FTP y AS2** que almacenan los datos en S3 o EFS. Los socios siguen usando sus clientes actuales y el estudio elimina el servidor. La autenticación puede usar usuarios gestionados por el servicio, Active Directory o un proveedor de identidad personalizado a través de API Gateway y Lambda. Admite endpoints de VPC y direcciones IP fijas con IP elásticas.

### AWS Snow Family

Para conjuntos de datos muy grandes o con conectividad deficiente, los dispositivos AWS Snowball Edge se le envían, carga los datos y los devuelve. La decisión es un cálculo: compare el tamaño del conjunto de datos con el ancho de banda disponible. Mover 10 PB por un enlace de 1 Gbps tarda años, mientras que los dispositivos Snowball Edge o un enlace de Direct Connect pueden terminar en meses.

### Cómo elegir

| Necesidad | Servicio |
|---|---|
| Recurso compartido local respaldado por almacenamiento en la nube, con caché | Storage Gateway (S3 File Gateway) |
| Copia masiva puntual o programada a S3, EFS o FSx | DataSync |
| Socios que usan SFTP o FTP | Transfer Family |
| Petabytes con una red débil | Snowball Edge |
| Subidas más rápidas de larga distancia a un bucket | S3 Transfer Acceleration |
| Acceso de aplicación en tiempo real con latencia baja | S3 Express One Zone, EBS o FSx |

## Cómo funciona en la práctica

Para el estudio:

1. Despliegue en local una VM de S3 File Gateway con un disco de caché de 2 TB. Los editores montan el recurso compartido SMB. Los archivos aparecen como objetos en S3 para la granja de renderizado.
2. Active Transfer Acceleration en el bucket de subidas, y haga que los equipos remotos usen el endpoint acelerado con carga multiparte.
3. Cree un servidor SFTP de Transfer Family con un endpoint de VPC, una IP elástica y un usuario gestionado por el servicio asociado a una carpeta de S3 para el socio.
4. Pida dispositivos Snowball Edge para los primeros 6 PB, y use DataSync sobre Direct Connect para el resto y para los cambios incrementales posteriores.

```bash
aws s3 cp footage.mov s3://studio-uploads/ --endpoint-url https://studio-uploads.s3-accelerate.amazonaws.com
aws datasync create-task --source-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0src \
  --destination-location-arn arn:aws:datasync:eu-west-1:111122223333:location/loc-0dst \
  --name archive-to-s3 --options VerifyMode=ONLY_FILES_TRANSFERRED,BytesPerSecond=-1
```

Antes de pedir dispositivos, calcule: 10 PB a 800 Mbps efectivos son unos 10 x 10^15 x 8 bits divididos entre 8 x 10^8 bits por segundo, es decir, unos 1 x 10^8 segundos, más de tres años. Por eso se elige un transporte físico para la carga masiva.

## Errores comunes

- **Subidas de archivos grandes en un solo hilo.** Usa carga multiparte y paralelismo.
- **Activar Transfer Acceleration para clientes de la misma Región.** Solo ayuda en distancias largas, y cuesta más.
- **Usar Storage Gateway para una migración puntual.** La herramienta de migración es DataSync o Snowball.
- **Tratar S3 como un sistema de archivos con bloqueo POSIX.** Usa EFS o FSx cuando haga falta.
- **Ejecutar un servidor SFTP autogestionado.** Transfer Family elimina los parches y escala.
- **Ignorar el cálculo de red.** El tamaño del conjunto de datos dividido entre el ancho de banda real determina si hace falta un transporte físico.

## Enfoque del examen

- Elija Storage Gateway, DataSync, Transfer Family, Snowball o Transfer Acceleration para el escenario.
- Aplique las técnicas de rendimiento de S3: carga multiparte, solicitudes paralelas, lecturas por rango de bytes, prefijos.
- Elija soluciones de almacenamiento híbrido para uso de archivos, bloques y cintas.
- Determina el almacenamiento que escala para el futuro con S3.
- Calcule el tiempo de transferencia para decidir entre red y transporte físico.

## Resumen

- S3 escala por prefijo y paralelismo. La carga multiparte y Transfer Acceleration aceleran las subidas grandes y lejanas.
- Storage Gateway mantiene el acceso local al almacenamiento en la nube con una caché local.
- DataSync mueve grandes conjuntos de datos con paralelismo, comprobaciones de integridad y programación.
- Transfer Family proporciona SFTP, FTPS, FTP y AS2 gestionados hacia S3 o EFS.
- Snowball Edge gestiona datos masivos sobre redes débiles.
- Calcule siempre el ancho de banda frente al tamaño de los datos.
