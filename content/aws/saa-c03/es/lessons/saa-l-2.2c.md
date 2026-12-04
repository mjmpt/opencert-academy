---
id: saa-l-2.2c
exam: saa-c03
lang: es
title: "Capa de datos resiliente: RDS Multi-AZ, Aurora, DynamoDB, durabilidad de S3 y RDS Proxy"
summary: "Elija las opciones de base de datos y almacenamiento que mantienen los datos disponibles y duraderos ante fallos, y use proxies para proteger la base de datos durante la conmutación."
---

## Escenario

Una plataforma de comercio electrónico tiene una capa de aplicación sin estado que escala bien, pero la base de datos de pedidos es una única instancia de RDS MySQL. Durante un mantenimiento, la base de datos se reinició y la aplicación abrió miles de conexiones nuevas, lo que la mantuvo caída durante 20 minutos. El historial de pedidos está en S3 y una tabla de sesiones en DynamoDB. El equipo quiere una conmutación por error en un minuto aproximadamente, sin acción manual, y sin perder pedidos confirmados.

## Lo que necesita saber
### Durabilidad frente a disponibilidad

La **durabilidad** es la probabilidad de que los datos almacenados sobrevivan. La **disponibilidad** indica si puede acceder a ellos en este momento. Amazon S3 está diseñado para una durabilidad de 99,999999999 por ciento (11 nueves), almacenando los datos de forma redundante en varios dispositivos y en al menos tres AZ para la mayoría de las clases de almacenamiento (S3 One Zone-IA usa una sola AZ). Los diseños de disponibilidad son distintos según la clase. Los volúmenes EBS se replican dentro de su AZ, así que un fallo de la AZ puede dejar un volumen inaccesible. Use instantáneas (almacenadas en S3) y diseños multi-AZ para la resiliencia.

### RDS Multi-AZ

En un **despliegue de instancia Multi-AZ** de RDS, una instancia principal tiene un nodo en espera **síncrono** en otra AZ. Las escrituras se confirman en ambos, no hay retraso de replicación, y la conmutación por error ocurre automáticamente ante un fallo de la instancia, de la AZ, un parcheo del sistema operativo o un problema de almacenamiento. El endpoint DNS cambia al nodo en espera, normalmente en un par de minutos. En este modo, el nodo en espera no atiende lecturas, existe para la disponibilidad. Existe también un despliegue de **clúster Multi-AZ** (para MySQL y PostgreSQL) con un escritor y dos nodos en espera legibles en distintas AZ, que ofrece una conmutación más rápida y escalado de lecturas. Las copias de seguridad y la restauración a un punto en el tiempo protegen frente a errores lógicos, algo que Multi-AZ no hace.

### Amazon Aurora

Aurora almacena los datos en un volumen compartido del clúster, replicado seis veces en tres AZ y con autorreparación. Las instancias (un escritor y hasta muchas réplicas de Aurora) se conectan al volumen. Si falla el escritor, se promueve una réplica de Aurora, normalmente en menos de un minuto, y si no hay réplicas, Aurora crea una instancia nueva, lo que tarda más. Las aplicaciones usan el **endpoint del clúster** para las escrituras y el **endpoint de lectura** para las lecturas repartidas. **Aurora Global Database** replica a hasta varias Regiones secundarias con un retraso habitual de menos de un segundo, admite conmutación entre Regiones y lecturas locales en cada Región. **Aurora Serverless v2** escala la capacidad en pasos finos para cargas variables. **Backtrack** (para Aurora MySQL) rebobina una base de datos en su sitio sin restaurar desde una copia de seguridad.

### Amazon DynamoDB

DynamoDB replica los datos automáticamente en tres AZ dentro de una Región y ofrece un SLA de alta disponibilidad. **La recuperación a un punto en el tiempo** restaura una tabla a cualquier segundo de los últimos 35 días. Las **copias de seguridad bajo demanda** conservan copias completas. Las **tablas globales** replican entre Regiones con escrituras multiactivas (gana la última escritura), lo que da acceso local de baja latencia y resiliencia regional con un RPO de alrededor de un segundo. Los **Streams** capturan los cambios de los elementos. Para la caché, DAX se coloca delante.

### RDS Proxy y gestión de conexiones

Una base de datos tiene un número finito de conexiones, y cada conexión usa memoria. Cuando muchas instancias de aplicación o funciones Lambda abren conexiones a la vez, la base de datos puede quedarse sin ellas. **RDS Proxy** es un agrupador de conexiones gestionado entre la aplicación y RDS o Aurora. Mantiene un grupo de conexiones establecidas y multiplexa las sesiones de la aplicación sobre ellas. Durante una conmutación, el proxy mantiene abiertas las conexiones de la aplicación y se reconecta al nuevo principal, lo que reduce el tiempo de conmutación y evita la avalancha de conexiones. Se integra con Secrets Manager y con la autenticación de IAM, y puede exigir TLS. Se coloca en la misma VPC y las aplicaciones se conectan al endpoint del proxy. Úselo para Lambda y para aplicaciones con muchas conexiones de corta duración.

### Resiliencia del almacenamiento y de los archivos

- **EFS** almacena los datos en varias AZ de una Región (o en una sola AZ con las clases One Zone), y puede replicarse a otra Región.
- **FSx** ofrece sistemas de archivos Multi-AZ para Windows File Server, ONTAP y OpenZFS.
- Las **instantáneas de EBS** pueden copiarse entre Regiones. Multi-Attach (volúmenes io1 e io2) permite que unas pocas instancias Nitro de la misma AZ compartan un volumen para aplicaciones en clúster.
- **S3**: el versionado, la replicación (CRR y SRR) y Object Lock añaden protección frente al borrado, y las clases de almacenamiento multi-AZ dan resiliencia ante la pérdida de una AZ.

### Cómo elegir

| Requisito | Opción |
|---|---|
| Relacional, conmutación automática entre AZ, mismo motor | RDS Multi-AZ |
| Conmutación más rápida, mayor escalado de lecturas, nativo de la nube | Aurora con réplicas |
| DR relacional entre Regiones con RPO bajo | Aurora Global Database o réplica de lectura entre Regiones |
| Clave-valor, activo-activo multirregión | Tablas globales de DynamoDB |
| Muchas conexiones de corta duración o Lambda | RDS Proxy |
| Sistema de archivos compartido entre AZ | EFS o FSx Multi-AZ |

## Cómo funciona en la práctica

Corrección de la base de datos del comercio electrónico:

1. Convierte la instancia MySQL en Aurora MySQL con un escritor en la AZ a y un lector en la AZ b (usa una restauración de instantánea o una réplica de lectura de Aurora de la instancia de RDS y promociónela).
2. Cree un RDS Proxy para el clúster con las credenciales en Secrets Manager. La aplicación se conecta al endpoint del proxy con TLS.
3. Dirige los informes de solo lectura al endpoint de lectura.
4. Active una retención de copias puntuales de 14 días y copie las instantáneas a otra Región con AWS Backup.
5. Active la recuperación a un punto en el tiempo de DynamoDB en la tabla de sesiones, y conviértala en tabla global si las sesiones deben sobrevivir a la pérdida de una Región.
6. Pruebe la conmutación desde la consola o la CLI en una ventana de poca actividad, y mida el tiempo de recuperación:

```bash
aws rds failover-db-cluster --db-cluster-identifier orders-cluster
aws dynamodb update-continuous-backups --table-name sessions \
  --point-in-time-recovery-specification PointInTimeRecoveryEnabled=true
```

La aplicación debe reconectarse con reintentos y retroceso exponencial, de modo que una conmutación sea una breve pausa en lugar de una caída.

## Errores comunes

- **Tratar el nodo en espera de Multi-AZ como una réplica de lectura.** En el modo de instancia no atiende lecturas.
- **Esperar que Multi-AZ cubra los borrados accidentales.** Use copias de seguridad, recuperación a un punto en el tiempo e instantáneas.
- **Escribir los endpoints de instancia en el código.** Usa los endpoints del clúster, de lectura y del proxy para que la conmutación sea transparente.
- **Dejar que Lambda se conecte directamente a una base de datos pequeña.** Usa RDS Proxy.
- **Confundir durabilidad con disponibilidad.** Once nueves de durabilidad no significan que los datos sean accesibles durante una caída.
- **Ignorar el retraso de replicación en diseños entre Regiones.** Determina el RPO real.

## Enfoque del examen

- Elija RDS Multi-AZ, Aurora y las tablas globales de DynamoDB según los requisitos de disponibilidad y RPO.
- Distingue Multi-AZ (disponibilidad) de las réplicas de lectura (rendimiento).
- Use RDS Proxy para gestionar avalanchas de conexiones y reducir el impacto de la conmutación.
- Conoce el diseño de durabilidad de S3 y cuándo hacen falta la replicación o el versionado.
- Reconoce las ventanas de recuperación a un punto en el tiempo y las funciones de copia de seguridad.

## Resumen

- RDS Multi-AZ ofrece un nodo en espera síncrono y conmutación automática. En modo instancia no atiende lecturas.
- Aurora usa un volumen compartido de seis copias, promoción rápida de réplicas y Global Database para la DR regional.
- DynamoDB es multi-AZ por defecto, con recuperación a un punto en el tiempo de 35 días y tablas globales multiactivas.
- RDS Proxy agrupa conexiones y suaviza las conmutaciones.
- La durabilidad de S3 es de once nueves. El versionado y la replicación protegen frente a la pérdida lógica.
- Use endpoints que sigan a la conmutación, y reintente con retroceso.
