---
id: cdl-l-2.2
exam: gcp-cdl
lang: es
title: "Elegir un producto de datos de Google Cloud: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery y Cloud Storage"
summary: "Datos relacionales y no relacionales, SQL y NoSQL, almacenamiento de objetos, y qué producto de datos de Google Cloud encaja en cada caso de uso de negocio."
---

## Escenario

Una empresa de viajes está reconstruyendo su plataforma. El comité de arquitectura tiene cinco sistemas nuevos en la agenda y una pregunta para cada uno: ¿qué base de datos? Los sistemas son un motor de reservas usado en todo el mundo, una app móvil que debe sincronizar los datos del viaje sin conexión, un flujo de datos de sensores de vuelo de aerolíneas socias, un sistema financiero que hoy funciona en PostgreSQL y una plataforma de reportes con diez años de reservas. La presidenta del comité escribe en el acta: "Se acabó una sola base de datos para todo. Elijan el almacén correcto para cada trabajo y explíquenlo al negocio."

El examen Cloud Digital Leader no le pide diseñar esquemas. Le pide relacionar una necesidad de negocio con el producto de datos correcto de Google Cloud y usar bien los términos básicos.

## Lo que necesita saber
### Términos clave

- **Base de datos relacional**: guarda los datos en tablas con filas y columnas, unidas por claves. Impone un esquema y admite transacciones, de modo que un pago y una actualización de reserva se aplican juntos o no se aplican.
- **SQL (Structured Query Language)**: el lenguaje estándar para consultar y modificar datos relacionales. Como es un estándar abierto, las habilidades y herramientas sirven en distintos productos.
- **Base de datos no relacional (NoSQL)**: guarda los datos en otros modelos, como documentos, pares clave-valor o columnas anchas. Cambia algunas funciones relacionales por esquemas flexibles y una escala muy grande.
- **Almacenamiento de objetos**: guarda archivos como objetos en buckets, cada uno con datos, metadatos y un nombre único. Es ideal para imágenes, video, copias de seguridad y archivos de un data lake. No es una base de datos que se consulta fila por fila.

### Las opciones relacionales

**Cloud SQL** es un servicio de base de datos relacional totalmente administrado para **MySQL, PostgreSQL y SQL Server**. Google se encarga de parches, copias de seguridad, replicación y conmutación por error. Sirve para la mayoría de las aplicaciones de negocio estándar, como un CRM, un sitio de comercio electrónico o el back end de un ERP, sobre todo si ya usan uno de esos motores. Migrar ahí exige pocos cambios.

**AlloyDB for PostgreSQL** es una base de datos totalmente administrada y compatible con PostgreSQL, creada para cargas exigentes. Busca mayor rendimiento en transacciones y añade consultas analíticas rápidas sobre los mismos datos. Encaja con un sistema PostgreSQL que superó el hosting estándar, o con una aplicación que necesita transacciones y analítica en tiempo real a la vez.

**Spanner** es una base de datos relacional totalmente administrada que escala **horizontalmente** en muchos servidores y regiones, manteniendo consistencia fuerte y SQL. Encaja con aplicaciones globales que necesitan transacciones relacionales a muy gran escala y muy alta disponibilidad, como un motor de reservas mundial, un libro contable de pagos o el inventario de un minorista global.

### Las opciones no relacionales

**Bigtable** es una base de datos NoSQL de columnas anchas, totalmente administrada, para volúmenes muy grandes de datos con baja latencia constante. Encaja con series temporales, datos de sensores IoT, datos de mercados financieros, personalización y tecnología publicitaria, donde se escriben y leen enormes cantidades de filas por clave.

**Firestore** es una base de datos NoSQL de **documentos** y serverless. Los datos viven en documentos agrupados en colecciones. Encaja con apps móviles y web que necesitan datos flexibles, actualizaciones en tiempo real y sincronización sin conexión, como un itinerario de viaje que sigue funcionando en un avión.

### La opción analítica

**BigQuery** es el **data warehouse** serverless y totalmente administrado de Google Cloud. Cargas o conecta datos y ejecuta SQL sobre conjuntos de datos muy grandes sin administrar servidores. Está hecho para el análisis, no para las muchas transacciones pequeñas de una aplicación. Sirve para reportes, dashboards, análisis ad hoc y machine learning con SQL.

### Almacenamiento de objetos

**Cloud Storage** guarda objetos no estructurados de cualquier tamaño: imágenes, video, documentos, copias de seguridad y archivos sin procesar para un data lake. Los datos se distribuyen para lograr una durabilidad alta, y usted elige una ubicación (región, región dual o multirregión) y una clase de almacenamiento. Las clases de almacenamiento se ven en la siguiente lección.

### Comparación

| Producto | Tipo | Ideal para | Ejemplo |
|---|---|---|---|
| Cloud SQL | Relacional, MySQL/PostgreSQL/SQL Server administrado | Apps de negocio estándar | CRM regional |
| AlloyDB | Relacional, compatible con PostgreSQL, alto rendimiento | PostgreSQL exigente, transacciones y analítica mixtas | Sistema financiero con reportes en vivo |
| Spanner | Relacional, escalable horizontalmente, global | Transacciones globales a escala | Motor de reservas mundial |
| Bigtable | NoSQL de columnas anchas | Volúmenes enormes, baja latencia por clave | Series temporales de sensores de vuelo |
| Firestore | NoSQL de documentos, serverless | Apps móviles y web, sincronización sin conexión | App de itinerarios |
| BigQuery | Data warehouse, serverless | Analítica sobre grandes datos | Diez años de reservas |
| Cloud Storage | Almacenamiento de objetos | Archivos, medios, copias de seguridad, data lakes | Escaneos de pasaportes, imágenes |

## Cómo funciona en la práctica

El comité de arquitectura completa una tabla de decisión, una fila por sistema, y registra el motivo.

```text
System               Need                                 Choice
Booking engine       relational, global, always on        Spanner
Trip app             flexible docs, offline, real time    Firestore
Flight sensors       billions of rows, ms reads by key    Bigtable
Finance (Postgres)   keep Postgres, faster, live reports  AlloyDB for PostgreSQL
Back office CRM      MySQL app, regional, standard        Cloud SQL for MySQL
Reporting            10 years, SQL analysis, dashboards   BigQuery
Documents, images    files of any size, cheap, durable    Cloud Storage
```

### Cómo leer las decisiones

Tres preguntas guían la mayoría de las elecciones:

1. **¿Los datos son relacionales y con transacciones?** Si es así, elige Cloud SQL, AlloyDB o Spanner. Decida por escala y motor: Cloud SQL para necesidades estándar, AlloyDB para PostgreSQL exigente, Spanner para escala horizontal global.
2. **¿Es un volumen enorme de lecturas y escrituras por clave, o documentos flexibles de una app?** Bigtable para lo primero, Firestore para lo segundo.
3. **¿Es para análisis y no para ejecutar una app?** BigQuery.

Los archivos y medios van a Cloud Storage, a menudo con una referencia guardada en la base de datos.

### La explicación para el negocio

La presidenta del comité explica el resultado al equipo directivo con una línea por elección. Spanner permite que las reservas escalen en todo el mundo sin dividir la base de datos por país. Firestore mantiene la app funcionando sin conexión. BigQuery da a finanzas y marketing un solo lugar para hacer preguntas. Cada elección es totalmente administrada, así que el equipo no pierde tiempo aplicando parches a servidores de bases de datos.

## Errores comunes

- **Usar BigQuery como base de datos de una aplicación.** Está hecho para analítica, no para muchas transacciones pequeñas.
- **Elegir Spanner para una app regional pequeña.** Cloud SQL es más simple y más barato cuando no se necesita escala global.
- **Guardar archivos grandes dentro de una base de datos.** Deje los medios en Cloud Storage y guarde el enlace.
- **Pensar que NoSQL significa sin estructura.** Firestore y Bigtable tienen modelos de datos; simplemente no son tablas con esquemas fijos.
- **Olvidar que AlloyDB es compatible con PostgreSQL.** Es el paso natural para una carga PostgreSQL que necesita más rendimiento.

## Enfoque del examen

- Define relacional, no relacional, SQL, NoSQL y almacenamiento de objetos.
- Relacione un caso de uso de negocio con Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery o Cloud Storage.
- Distinga los almacenes transaccionales del data warehouse analítico.
- Explique el valor de negocio de los servicios de datos totalmente administrados.

## Resumen

- Relacional: Cloud SQL (estándar), AlloyDB (PostgreSQL de alto rendimiento), Spanner (escala global).
- NoSQL: Bigtable (enorme, baja latencia por clave), Firestore (documentos para apps).
- BigQuery es el data warehouse serverless para analítica.
- Cloud Storage guarda objetos como archivos, medios y datos de un data lake.
- Elija según la forma de los datos, la escala y si el objetivo es ejecutar una app o analizar.
