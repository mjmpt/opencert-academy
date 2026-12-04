---
id: clf-l-3.4
exam: clf-c02
lang: es
title: "Bases de datos en AWS: RDS, Aurora, DynamoDB y motores de propósito específico"
summary: "Bases de datos autoadministradas frente a administradas, relacionales frente a NoSQL, qué motor de propósito específico encaja con la caché, los grafos o los documentos, y cómo AWS DMS mueve una base de datos con poco tiempo fuera de servicio."
---

## Escenario

Una empresa de reservas de viajes ejecuta Oracle en dos servidores de su propio centro de datos. El equipo de bases de datos dedica dos días cada trimestre al parcheo y a comprobar las copias de seguridad, y un disco que falló el año pasado causó una caída de seis horas. La nueva aplicación móvil necesita una tienda para el carrito de compras que responda en pocos milisegundos a cualquier escala, incluidas las ventas relámpago. El equipo antifraude quiere encontrar redes de cuentas vinculadas que comparten tarjetas, dispositivos y direcciones. El responsable de datos recibe un ticket: "Proponga una base de datos para cada necesidad, y una forma de mover Oracle con menos de una hora de tiempo fuera de servicio".

## Lo que necesita saber
### Autoadministrada o administrada

Puede ejecutar una base de datos en AWS de dos formas.

| Enfoque | Lo que usted administra | Lo que administra AWS | Cuándo elegirla |
|---|---|---|---|
| **Base de datos en Amazon EC2** | Instalación del motor, parches, copias de seguridad, replicación, conmutación, SO | Hardware, hipervisor | Motor o versión poco comunes, o se necesita acceso al nivel del sistema operativo |
| **Servicio de base de datos administrado** | Esquema, datos, usuarios, ajuste y configuración que usted elige | Aprovisionamiento, parches, copias de seguridad, conmutación, hardware | La mayoría de las cargas de trabajo, para quitar el trabajo rutinario |

Los fines de semana de parcheo y copias de seguridad cada trimestre son el tipo de trabajo que un servicio administrado elimina.

### Bases de datos relacionales: Amazon RDS

Una **base de datos relacional** almacena los datos en tablas con filas y columnas, aplica relaciones y se consulta con SQL. **Amazon Relational Database Service (Amazon RDS)** ejecuta motores relacionales como un servicio administrado. Los motores compatibles incluyen MySQL, PostgreSQL, MariaDB, Oracle, Microsoft SQL Server e IBM Db2. RDS se encarga de:

- **Copias de seguridad automatizadas** con recuperación a un punto en el tiempo, y capturas manuales.
- **Parcheo** dentro de una ventana de mantenimiento que usted elige.
- **Despliegues Multi-AZ**: un respaldo en otra zona de disponibilidad con conmutación automática.
- **Réplicas de lectura**: copias que atienden el tráfico de lectura y descargan la instancia principal.

### Amazon Aurora

**Amazon Aurora** es un motor de base de datos relacional creado por AWS para la nube y compatible con **MySQL** y **PostgreSQL**. Su capa de almacenamiento está distribuida en varias zonas de disponibilidad y crece automáticamente. **Aurora Serverless** ajusta la capacidad según la demanda. Elija Aurora cuando quiera compatibilidad con MySQL o PostgreSQL con más rendimiento y disponibilidad que un motor estándar en RDS.

### NoSQL: Amazon DynamoDB

Las bases de datos **NoSQL** almacenan los datos en formatos flexibles, como pares clave-valor o documentos, y escalan horizontalmente. **Amazon DynamoDB** es una base de datos **NoSQL sin servidor** para datos de clave-valor y documentos. Cree una tabla y elija una clave primaria; no hay servidores ni tamaños de instancia. Ofrece un rendimiento de un solo dígito en milisegundos a cualquier escala. La capacidad **bajo demanda** cobra por solicitud, y las **tablas globales** replican los datos entre Regiones. El carrito de compras encaja en DynamoDB.

### Bases de datos de propósito específico

| Necesidad | Servicio | Notas |
|---|---|---|
| Caché en memoria, almacén de sesiones | **Amazon ElastiCache** | Valkey, Redis OSS o Memcached; lecturas de microsegundos delante de una base de datos |
| Base de datos en memoria duradera | **Amazon MemoryDB** | Compatible con Valkey y Redis OSS, con durabilidad |
| Relaciones en forma de grafo | **Amazon Neptune** | Redes de fraude, redes sociales, grafos de recomendación |
| Documentos JSON con compatibilidad con MongoDB | **Amazon DocumentDB** | Cargas de trabajo de documentos que usan los controladores de MongoDB |
| Almacén de datos para analítica | **Amazon Redshift** | Consultas analíticas grandes, tratadas en la lección de analítica |

### Relacional o NoSQL

| Pregunta | Relacional (RDS, Aurora) | NoSQL (DynamoDB) |
|---|---|---|
| Forma de los datos | Esquema fijo, tablas relacionadas | Elementos flexibles, acceso por clave |
| Consultas | Combinaciones complejas (joins) y SQL ad hoc | Patrones de acceso conocidos por clave |
| Escalado | Sobre todo vertical, más réplicas de lectura | Horizontal, prácticamente ilimitado |
| Uso típico | Pedidos, contabilidad, ERP | Carritos, sesiones, perfiles de usuario, estado de juegos |

### Migrar bases de datos: AWS DMS

**AWS Database Migration Service (AWS DMS)** mueve datos de una base de datos de origen a un destino en AWS. El origen sigue en uso durante la mudanza, y DMS puede seguir replicando los cambios hasta el cambio final, lo que mantiene corto el tiempo fuera de servicio. Admite migraciones **homogéneas** (Oracle a Oracle) y **heterogéneas** (Oracle a Aurora PostgreSQL). En las mudanzas heterogéneas, **AWS Schema Conversion Tool** y DMS Schema Conversion convierten el esquema y los objetos de código.

## Cómo funciona en la práctica

El responsable de datos escribe la propuesta.

```text
Necesidad                     Servicio                      Motivo
Base de datos de reservas     Amazon RDS for Oracle,        Mismo motor; parches y copias
(Oracle)                      Multi-AZ                      gestionadas, respaldo en la 2.ª AZ
Carrito de compras            Amazon DynamoDB, bajo demanda Milisegundos a cualquier escala,
                                                            sin servidores, pago por solicitud
Caché de sesión y búsqueda    Amazon ElastiCache (Valkey)   Lecturas de microsegundos para datos calientes
Redes de fraude               Amazon Neptune                Consultas de grafos sobre tarjetas,
                                                            dispositivos y direcciones compartidas
Migración                     AWS DMS, carga completa más   El origen sigue activo, cambio final
                              replicación continua          en una ventana de cambios corta
```

### El plan de cambio final de Oracle

1. Cree la instancia de RDS for Oracle con Multi-AZ, un periodo de retención de copias y una ventana de mantenimiento fuera de las horas pico de reservas.
2. Cree una instancia de replicación de DMS, los puntos de conexión de origen y destino, y una tarea con **carga completa y captura de cambios de datos (change data capture)**.
3. Deje que termine la carga completa mientras las reservas siguen en los servidores antiguos. DMS aplica después los cambios continuos.
4. En la ventana de cambio, detenga las escrituras en el origen, deje que DMS aplique los últimos cambios, apunte la aplicación al punto de conexión de RDS y haga pruebas.
5. Mantenga los servidores antiguos en solo lectura durante una semana como plan de reserva.

### Ajustes que el equipo sigue siendo responsable de decidir

```text
aws rds create-db-instance --db-instance-identifier bookings-prod --engine oracle-se2 --db-instance-class db.m6i.xlarge --allocated-storage 500 --multi-az --backup-retention-period 14 --storage-encrypted --master-username admin --manage-master-user-password
```

El comando muestra lo que un servicio administrado sigue pidiéndole que decida: motor, tamaño, almacenamiento, Multi-AZ, retención de copias y cifrado. La contraseña maestra se guarda en AWS Secrets Manager en lugar de en la línea de comandos.

## Errores comunes

- **Ejecutar una base de datos en EC2 para ahorrar dinero sin contar el tiempo del personal.** El parcheo, las copias de seguridad y la conmutación son trabajo real; RDS los hace por usted.
- **Confundir Multi-AZ con las réplicas de lectura.** Multi-AZ es para disponibilidad con conmutación automática. Las réplicas de lectura sirven para escalar las lecturas.
- **Elegir DynamoDB para combinaciones complejas e informes ad hoc.** NoSQL encaja con patrones de acceso conocidos; lo relacional encaja con consultas complejas.
- **Pensar que Aurora es un dialecto SQL aparte.** Es compatible con MySQL y PostgreSQL.
- **Tratar ElastiCache como el sistema de registro.** Es una caché; guarde los datos autoritativos en una base de datos.

## Enfoque del examen

- Explicar la diferencia entre una base de datos en EC2 y un servicio de base de datos administrado.
- Elegir RDS o Aurora para necesidades relacionales y DynamoDB para necesidades NoSQL sin servidor.
- Relacionar necesidades de propósito específico con ElastiCache, MemoryDB, Neptune y DocumentDB.
- Saber qué aportan Multi-AZ y las réplicas de lectura, cada una.
- Reconocer AWS DMS para migrar bases de datos con un tiempo fuera de servicio mínimo, incluso entre motores distintos.

## Resumen

- Las bases de datos administradas quitan a su equipo el aprovisionamiento, el parcheo, las copias de seguridad y la conmutación.
- RDS ejecuta MySQL, PostgreSQL, MariaDB, Oracle, SQL Server y Db2; Aurora es el motor compatible con MySQL y PostgreSQL de AWS.
- DynamoDB es NoSQL sin servidor con un rendimiento de un solo dígito en milisegundos a cualquier escala.
- ElastiCache hace de caché, Neptune maneja grafos y DocumentDB maneja documentos compatibles con MongoDB.
- AWS DMS migra bases de datos mientras el origen sigue en ejecución.
