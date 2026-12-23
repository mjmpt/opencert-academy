---
id: ace-l-2.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-2.2]
lang: es
title: "Elegir una base de datos: Cloud SQL, Spanner, Firestore, Bigtable y BigQuery"
summary: "Asocie un requisito de datos con el servicio de base de datos gestionada o de análisis adecuado y cree la primera instancia."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["spanner"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["firestore"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigtable"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["bigquery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Cuatro equipos piden una base de datos en la misma semana. Pedidos necesita una base de datos relacional con transacciones para una tienda web que funciona en una sola región. Un libro mayor global necesita consistencia fuerte entre continentes. Una aplicación móvil necesita documentos flexibles con sincronización sin conexión. Un grupo de análisis quiere consultar con SQL 20 TB de registros de clics, y un equipo de IoT necesita ingerir millones de escrituras de sensores por segundo y leerlas por clave. Tiene que elegir un servicio para cada uno.
:::

## Comparación de servicios de bases de datos
### La decisión en una tabla

| Servicio | Tipo | Escala | Bueno para | No es para |
|---|---|---|---|---|
| Cloud SQL | Relacional (MySQL, PostgreSQL, SQL Server) | Verticalmente, réplicas de lectura | Aplicaciones web habituales, migraciones directas | Escrituras a escala global |
| AlloyDB for PostgreSQL | Relacional, compatible con PostgreSQL | Verticalmente, pools de lectura | Cargas exigentes de PostgreSQL y cargas con mucho análisis | Aplicaciones muy pequeñas |
| Spanner | Relacional, escalable horizontalmente | Horizontalmente, global | Transacciones globales consistentes, escala muy alta | Aplicaciones pequeñas y sencillas |
| Firestore | Documentos (NoSQL) | Automáticamente | Aplicaciones móviles y web, esquema flexible, sincronización sin conexión | Joins relacionales pesados |
| Bigtable | NoSQL de columnas anchas | Horizontalmente por nodos | Series temporales, IoT, rendimiento muy alto por clave de fila | SQL ad hoc, transacciones entre filas |
| BigQuery | Almacén de datos sin servidor | Automáticamente | Análisis SQL sobre conjuntos de datos enormes | Transacciones de filas con baja latencia |

Una primera división útil: ¿la carga es **transaccional (OLTP)** o **analítica (OLAP)**? Los sistemas transaccionales leen y escriben registros pequeños con rapidez y necesitan consistencia. Los sistemas analíticos recorren grandes volúmenes para responder preguntas. BigQuery es analítica. Cloud SQL, Spanner y Firestore son transaccionales. Bigtable es un almacén de tipo clave-valor de alto rendimiento.

### Cloud SQL

**Cloud SQL** es MySQL, PostgreSQL o SQL Server gestionados. Google se encarga de los parches, las copias de seguridad y la conmutación por error, y usted gestiona el esquema y las consultas. Para alta disponibilidad, active la opción de **alta disponibilidad**, que coloca un nodo en espera en otra zona de la misma región con replicación síncrona y conmutación automática. Las **réplicas de lectura** descargan las lecturas y pueden estar en otras regiones, pero no son destinos automáticos de conmutación por error del primario. El almacenamiento puede crecer automáticamente, pero el cómputo se escala cambiando el tamaño de la máquina, lo que provoca un reinicio breve.

### Spanner

**Spanner** es una base de datos relacional que escala horizontalmente y ofrece consistencia fuerte, incluso entre regiones, con SQL y esquemas. La dimensiona con unidades de procesamiento o nodos y elige una configuración regional o multirregional. Elíjala cuando un modelo relacional deba escalar más allá de lo que puede manejar un único primario de Cloud SQL, o cuando usuarios de varios continentes necesiten escrituras consistentes.

### Firestore

**Firestore** es una base de datos de documentos sin servidor. Los datos se guardan en colecciones de documentos con campos flexibles. Tiene escuchas en tiempo real, soporte sin conexión en los SDK de cliente y escalado automático. Las consultas usan índices y deben coincidir con los índices disponibles. Encaja muy bien con aplicaciones móviles y datos de perfiles de usuario.

### Bigtable

**Bigtable** es un almacén NoSQL disperso de columnas anchas, con latencia muy baja y rendimiento muy alto. Diseña una **clave de fila** que reparte la carga y admite su patrón de lectura, por ejemplo el ID del sensor más una marca de tiempo invertida. No tiene joins SQL ni transacciones entre varias filas.

### BigQuery

**BigQuery** separa el almacenamiento del cómputo, cobra por los datos almacenados y por el procesamiento de las consultas (bajo demanda por bytes procesados o mediante capacidad reservada), y ejecuta SQL estándar. Cargue los datos por lotes, transmítalos en continuo o consúltelos en su sitio desde Cloud Storage con tablas externas. El **particionado** (normalmente por fecha) y el **clustering** reducen los datos que recorre una consulta, que es el principal control de coste.

## Ajustar cada carga a la base adecuada

Cree la base de datos de pedidos como instancia de Cloud SQL para PostgreSQL con alta disponibilidad y una IP privada:

```bash
gcloud sql instances create orders-db \
  --database-version=POSTGRES_16 \
  --region=europe-west4 \
  --tier=db-custom-4-16384 \
  --availability-type=REGIONAL \
  --network=projects/net-hub-prod/global/networks/retail-vpc \
  --no-assign-ip \
  --backup-start-time=02:00 --enable-point-in-time-recovery

gcloud sql databases create orders --instance=orders-db
gcloud sql users create app --instance=orders-db --password="$(openssl rand -base64 24)"
```

`--availability-type=REGIONAL` activa el nodo en espera de alta disponibilidad. Guarde la contraseña generada en Secret Manager, no en un script.

Cree una base de datos de Firestore y un conjunto de datos de BigQuery con una tabla particionada:

```bash
gcloud firestore databases create --location=eur3 --type=firestore-native

bq --location=EU mk --dataset ecom-data-dev-4823:clickstream
bq mk --table --time_partitioning_field=event_date --clustering_fields=user_id \
  ecom-data-dev-4823:clickstream.events event_date:DATE,user_id:STRING,page:STRING
```

Una instancia y una tabla de Bigtable para los sensores:

```bash
gcloud bigtable instances create iot-sensors --display-name="IoT sensors" \
  --cluster-config=id=iot-c1,zone=europe-west4-a,nodes=3
cbt -instance=iot-sensors createtable readings
cbt -instance=iot-sensors createfamily readings m
```

### Asignar los cinco equipos

| Equipo | Elección | Motivo |
|---|---|---|
| Tienda web de pedidos | Cloud SQL (HA regional) | Relacional estándar, una sola región |
| Libro mayor global | Spanner multirregional | Consistencia fuerte entre continentes |
| Aplicación móvil | Firestore | Modelo de documentos, sincronización sin conexión |
| Análisis de registros de clics | BigQuery | SQL sin servidor sobre terabytes |
| Sensores de IoT | Bigtable | Escritura de alto rendimiento, lecturas por clave |

La migración de bases de datos existentes la cubre **Database Migration Service** para MySQL, PostgreSQL y otros motores, que usa replicación continua para reducir el tiempo de inactividad del corte.

### Operar la elección: conectividad, escalado y migración

Elegir el servicio es solo la mitad del trabajo. En Cloud SQL, conecte las aplicaciones mediante el **Cloud SQL Auth Proxy** o los conectores de cada lenguaje, que usan autorización basada en IAM y cifran el tráfico, en lugar de incluir en listas blancas rangos de IP públicas. La IP privada necesita acceso a servicios privados, que reserva un rango en su VPC para los servicios gestionados por Google. La ventana de mantenimiento de la instancia y el periodo de denegación de mantenimiento le permiten mantener los reinicios lejos de los días de mayor actividad.

En cuanto al escalado, la escalera cambia según el servicio. Cloud SQL escala hacia arriba cambiando el nivel (un reinicio breve) y hacia fuera para las lecturas con réplicas. Spanner añade nodos o unidades de procesamiento en línea. Firestore escala sin intervención, aunque las escrituras intensivas sobre un mismo documento están limitadas por segundo. Bigtable añade nodos en línea y reequilibra. BigQuery escala el cómputo por debajo, y para un coste previsible puede comprar ranuras reservadas con una edición en lugar de pagar por terabyte analizado.

Cuando los equipos preguntan por mover una base de datos existente, trátelo como una decisión aparte. Database Migration Service gestiona migraciones homogéneas a Cloud SQL y AlloyDB con replicación continua y una promoción controlada. Una migración heterogénea, por ejemplo de Oracle a PostgreSQL, añade conversión de esquema y cambios en la aplicación, así que presupueste tiempo para las pruebas. Use `bq load` o BigQuery Data Transfer Service para llevar archivos y datos de SaaS al análisis, y mantenga las bases de datos operativas fuera de las consultas analíticas replicando o exportando los datos a BigQuery.

Por último, recuerda las licencias y el cumplimiento normativo. SQL Server en Cloud SQL incluye la licencia en su precio, mientras que traer su propia licencia a Compute Engine usa nodos de inquilino único para algunas reglas. Las claves gestionadas por el cliente protegen los datos en reposo en Cloud SQL, Spanner, Bigtable, Firestore y BigQuery si la política exige que controles la clave.

```oca-lab
{
  "id": "ace-l-2-2b-db-choice",
  "type": "branch",
  "title": "Seleccionar el servicio de base de datos o analítica adecuado",
  "prompt": "Asocie cada requisito de carga de trabajo con el servicio administrado recomendado en Google Cloud.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "start": "q1",
  "nodes": {
    "q1": {
      "prompt": "Un libro mayor global de pagos requiere SQL relacional, consistencia ACID fuerte entre continentes y escalado horizontal de escritura. ¿Qué servicio encaja?",
      "choices": [
        {
          "label": "Cloud Spanner",
          "next": "q2",
          "verdict": "best",
          "outcome": "Consistencia global fuerte",
          "explain": "Spanner combina SQL relacional con consistencia externa y escalado horizontal multirregión."
        },
        {
          "label": "Cloud SQL",
          "verdict": "avoid",
          "outcome": "Límite de escritura regional",
          "explain": "Cloud SQL es relacional regional sin fragmentación horizontal global de escrituras."
        }
      ]
    },
    "q2": {
      "prompt": "Un equipo de analítica necesita consultas SQL a escala de petabytes sobre exportaciones Parquet con pago sin servidor por consulta. ¿Qué servicio encaja?",
      "choices": [
        {
          "label": "BigQuery",
          "next": "q3",
          "verdict": "best",
          "outcome": "Almacén analítico serverless",
          "explain": "BigQuery está diseñado para analítica OLAP SQL a gran escala separando almacenamiento y cómputo."
        },
        {
          "label": "Cloud Bigtable",
          "verdict": "avoid",
          "outcome": "Orientado a NoSQL de baja latencia",
          "explain": "Bigtable se enfoca en series temporales clave-valor de alto rendimiento, no en analítica SQL BI."
        }
      ]
    },
    "q3": {
      "prompt": "Una flota IoT envía 200,000 lecturas por segundo con búsquedas en milisegundos de un solo dígito por ID y marca temporal. ¿Qué servicio encaja?",
      "choices": [
        {
          "label": "Cloud Bigtable",
          "verdict": "best",
          "outcome": "Escala columnar de baja latencia",
          "explain": "Bigtable sobresale en ingestión masiva de series temporales e IoT con latencia muy baja."
        },
        {
          "label": "Firestore",
          "verdict": "avoid",
          "outcome": "Orientado a documentos de app",
          "explain": "Firestore prioriza datos de documentos para apps web/móviles, no rendimiento extremo IoT."
        }
      ]
    }
  }
}
```

## Puntos críticos operativos

- **Usar Cloud SQL cuando la escala global es un requisito estricto.** Un único primario tiene límites. Spanner es la opción relacional escalable horizontalmente.
- **Usar BigQuery como base de datos de aplicación.** Está pensada para análisis, no para miles de actualizaciones de una fila por segundo.
- **Tratar las réplicas de lectura como alta disponibilidad.** Active la opción HA para la conmutación por error y use las réplicas para escalar las lecturas.
- **Una mala clave de fila en Bigtable.** Las claves secuenciales, como las marcas de tiempo, causan puntos calientes. Añada un prefijo que reparta las escrituras.
- **Tablas de BigQuery sin particionar.** Los recorridos completos cuestan más y tardan más.
- **IP pública en una base de datos.** Prefiere la IP privada y el Cloud SQL Auth Proxy o los conectores.

:::exam-lens Qué evalúa el examen
- Elija una base de datos según el tipo de carga, la escala, la consistencia y el estilo de consulta.
- Sabe qué hace la opción HA y qué no hace una réplica de lectura.
- Sabe cómo reducir el coste de BigQuery con particionado, clustering y límites de consulta.
- Reconoce el diseño de la clave de fila de Bigtable como la clave del rendimiento.
- Cree instancias con comandos básicos de gcloud, bq y cbt.
:::
