---
id: cdl-l-2.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-2.2]
lang: es
title: "Elegir un producto de datos de Google Cloud: Cloud SQL, AlloyDB, Spanner, Bigtable, Firestore, BigQuery y Cloud Storage"
summary: "Datos relacionales y no relacionales, SQL y NoSQL, almacenamiento de objetos, y qué producto de datos de Google Cloud encaja en cada caso de uso de negocio."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/introduction
    title: "Cloud SQL overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["MySQL", "PostgreSQL", "SQL Server"]
  - url: https://cloud.google.com/alloydb/docs/overview
    title: "AlloyDB overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["PostgreSQL"]
  - url: https://cloud.google.com/spanner/docs/overview
    title: "Spanner overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Spanner", "horizontal"]
  - url: https://cloud.google.com/bigtable/docs/overview
    title: "Bigtable overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Bigtable", "low latency"]
  - url: https://cloud.google.com/firestore/docs/overview
    title: "Firestore overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["document"]
  - url: https://cloud.google.com/bigquery/docs/introduction
    title: "BigQuery overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["data warehouse"]
  - url: https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console
    title: "Load and query data (BigQuery documentation)"
    checked: 2026-12-23
    expect: ["Preview table data", "Query table data", "assigned_sex_at_birth"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Revisión de arquitectura: cinco cargas, no más "una base para todo"
Una empresa global de viajes reconstruye su plataforma digital y presenta cinco cargas ante la junta de arquitectura: un motor mundial de reservas que exige consistencia fuerte ininterrumpida, una aplicación móvil de itinerarios con sincronización sin conexión en aviones, flujos de sensores de vuelo provenientes de aerolíneas asociadas, un sistema financiero exigente ya construido sobre PostgreSQL y un centro analítico con diez años de reservas históricas. La directiva de la presidencia marca el rumbo: "Basta de forzar cada carga en una sola base de datos. Elijan el almacén adecuado de Google Cloud para cada necesidad".
:::

## Modelos fundamentales: relacional, NoSQL y almacenamiento de objetos

Seleccionar el producto administrado correcto exige dominar cuatro términos clave:

- **Base de datos relacional**: guarda registros estructurados en tablas de filas y columnas enlazadas mediante claves, imponiendo esquemas estrictos e integridad transaccional (el pago y la reserva se confirman juntos o se revierten juntos).
- **SQL (Structured Query Language)**: lenguaje estándar abierto para consultar y gestionar datos relacionales entre distintas herramientas y proveedores.
- **Base de datos no relacional (NoSQL)**: organiza datos como documentos flexibles, pares clave-valor o columnas anchas en lugar de tablas rígidas normalizadas, priorizando escala horizontal elástica, baja latencia y esquemas ágiles.
- **Almacenamiento de objetos**: guarda archivos binarios no estructurados (imágenes, PDFs, videos, respaldos, archivos crudos de lake) dentro de **buckets** planos con metadatos ricos en lugar de consultas fila por fila.

## Los siete productos clave de datos de Google Cloud comparados

| Producto | Modelo y categoría | Fortaleza principal | Ejemplo en viajes |
|---|---|---|---|
| **Cloud SQL** | Relacional administrada (MySQL, PostgreSQL, SQL Server) | Aplicaciones empresariales estándar, migración sencilla | CRM regional de oficina |
| **AlloyDB for PostgreSQL** | Administrada compatible con PostgreSQL, alto rendimiento | PostgreSQL exigente más analítica mixta en tiempo real | Libro financiero con reportes en vivo |
| **Spanner** | Relacional distribuida globalmente, **escala horizontal** | Consistencia fuerte, SQL y disponibilidad 99.999% global | Motor mundial de reservas de vuelo |
| **Bigtable** | NoSQL administrada de **columnas anchas** | Escala masiva, consultas por clave en pocos milisegundos | Telemetría de sensores de aerolíneas |
| **Firestore** | NoSQL serverless de **documentos** | Sincronización en tiempo real y **soporte móvil offline** | App móvil de itinerarios de viaje |
| **BigQuery** | **Data warehouse** empresarial serverless | Analítica SQL a escala de petabytes, BI y ML integrado | Diez años de reservas históricas |
| **Cloud Storage** | **Almacenamiento de objetos** escalable | Medios no estructurados, respaldos, archivos y data lakes | Pases de abordar, fotos de hoteles |

Cada uno de estos servicios es **totalmente administrado** o **serverless**: Google Cloud se encarga del aprovisionamiento, parches de sistema operativo, replicación y durabilidad mientras los equipos se concentran en el modelado de datos, las políticas de seguridad y el valor de negocio.

### Compare la vista previa y los resultados en BigQuery

El equipo de viajes quiere consultar años de reservas en su almacén. Use un ejemplo público pequeño para localizar dónde se comprueban las columnas de origen y dónde aparece un informe. Las capturas proceden de la guía de nombres de bebés de Google. Esa guía carga la tabla de ejemplo `babynames.names_2024`.

```oca-walkthrough
{
  "id": "cdl-l-2-2-bigquery-console",
  "mode": "screen",
  "platform": "Google Cloud console: BigQuery",
  "title": "Compare la vista previa y los resultados en BigQuery",
  "trademark": "Google publicó las dos capturas en su guía de BigQuery. Se reproducen con fines didácticos según las directrices de Google. El resaltado se muestra en una capa aparte. Google Cloud and BigQuery are trademarks of Google LLC.",
  "steps": [
    {
      "label": "Abra Preview",
      "img": "/static/course/gcp-cdl/bigquery-table-preview.webp",
      "alt": "Abra Preview",
      "hotspots": [
        {
          "x": 32.02846975,
          "y": 0.79681275,
          "w": 16.72597865,
          "h": 14.34262948
        }
      ],
      "note": "Antes de escribir la consulta, revise las columnas name, assigned_sex_at_birth y count en las filas de muestra."
    },
    {
      "label": "Abra Results",
      "img": "/static/course/gcp-cdl/bigquery-query-results.webp",
      "alt": "Abra Results",
      "hotspots": [
        {
          "x": 38.52242744,
          "y": 19.26229508,
          "w": 23.4828496,
          "h": 14.75409836
        }
      ],
      "note": "Después de ejecutar la consulta SQL, revise las cinco filas que devuelve el filtro en orden descendente."
    }
  ]
}
```

```sql
SELECT name, count
FROM `babynames.names_2024`
WHERE assigned_sex_at_birth = 'M'
ORDER BY count DESC
LIMIT 5;
```

La pestaña Preview muestra algunas filas de origen, entre ellas valores que el filtro excluye. En el editor SQL, el ejemplo selecciona registros de nacimientos con sexo masculino asignado, los ordena por count y devuelve cinco nombres. Results muestra la salida de esa consulta.

Crédito de las capturas ([Google BigQuery documentation](https://docs.cloud.google.com/bigquery/docs/quickstarts/load-data-console), [Google screenshot guidance](https://about.google/brand-resource-center/guidance/)).

## Traducir decisiones técnicas a justificación ejecutiva

Al presentar elecciones ante directivos no técnicos de la empresa de viajes, evite jerga y lidere directamente con capacidades de negocio:

```text
Sistema                Producto elegido       Justificación empresarial en una línea
---------------------  ---------------------  ----------------------------------------------------
Reservas mundiales     Spanner                Escala globalmente sin dividir bases de datos por país
App móvil de itinerario Firestore             Sincroniza sin problemas sin conexión al abordar vuelos
Flujo de telemetría de vuelo Bigtable          Ingresa miles de millones de filas de sensores con lecturas en ms
Finanzas (PostgreSQL)  AlloyDB for PostgreSQL Conserva las habilidades de PostgreSQL con informes en vivo más rápidos
Operaciones regionales Cloud SQL (MySQL)      Menor fricción, totalmente administrado, sin aplicar parches al sistema operativo
Almacén BI de 10 años  BigQuery               Un centro SQL sin servidor para finanzas y marketing
Documentos e imágenes  Cloud Storage          Almacenamiento de objetos duradero y económico para archivos de cualquier tamaño
```

Observe cómo separar **almacenes operativos** de **warehouses analíticos** evita picos de latencia frente al cliente. Los analistas que consultan diez años de reservas en **BigQuery** jamás ralentizan los cobros activos en **Spanner** o **Cloud SQL**.

## Compromisos relacionales frente a NoSQL para líderes

Los ejecutivos suelen preguntar por qué una sola base de datos no cubre todas las aplicaciones. Cada modelo optimiza físicas distintas:

- **Cloud SQL**: es el aterrizaje predeterminado para cargas MySQL, PostgreSQL o SQL Server dentro de una sola región. Google Cloud administra respaldos automáticos, recuperación puntual, parches de sistema operativo y failover opcional de alta disponibilidad entre zonas para que equipos pequeños eliminen mantenimiento rutinario de DBA.
- **AlloyDB for PostgreSQL**: responde a aplicaciones PostgreSQL que superaron límites estándar o exigen **procesamiento híbrido transaccional y analítico (HTAP)** sin pipelines nocturnos complejos. Los equipos conservan total compatibilidad con PostgreSQL.
- **Spanner**: resuelve el problema más exigente de bases distribuidas: ofrecer **escalado horizontal global** *y* **consistencia SQL relacional fuerte** simultáneamente. Minoristas, bancos y plataformas de reservas mundiales evitan la fragmentación manual por país.
- **Bigtable**: intercambia joins SQL complejos por rendimiento masivo y **latencia constante de pocos milisegundos** sobre petabytes de columnas anchas para telemetría IoT, series de tiempo y fraude en vivo.
- **Firestore**: elimina servidores para **aplicaciones web y móviles** interactivas. Los oyentes en tiempo real empujan actualizaciones al instante mientras la **persistencia offline** mantiene las apps funcionales en vuelos o cobertura celular débil.

## Ubicación, respaldos y por qué los servicios administrados aceleran entregas

Las bases de datos y el almacenamiento de objetos cooperan en un solo diseño: guarde registros operativos en **Cloud SQL**, **AlloyDB**, **Spanner**, **Bigtable** o **Firestore**, y aloje adjuntos pesados (recibos, PDFs, fotos, videos) en **Cloud Storage** enlazados por URL o referencia. Así los respaldos siguen pequeños, rápidos y económicos mientras **Cloud Storage** gestiona durabilidad y ciclo de vida. Confirme siempre que **residencia regional**, **alta disponibilidad** y **rutas de exportación SQL** cumplan las exigencias regulatorias. Al auditar aplicaciones antes de migrar, documente cuatro datos por base: **tamaño total**, **transacciones pico por segundo**, **tiempo máximo de caída tolerable** y **compatibilidad de motor**. Esas cuatro cifras resuelven casi todo debate entre productos y mantienen la documentación operativa ordenada mientras crecen las cargas. Autoalojar bases sobre VMs retiene ingenieros en parches y guardias; los servicios administrados devuelven ese tiempo a la innovación del producto.

:::predict Un desarrollador propone guardar imágenes de hoteles de 5 MB dentro de una columna PostgreSQL en Cloud SQL y ejecutar agregaciones de marketing de diez años sobre esa misma instancia productiva. Qué dos alternativas son mejores?
Mueva todos los archivos multimedia a **Cloud Storage** (almacenando solo URLs o metadatos en Cloud SQL) y replique registros históricos hacia **BigQuery** para que los reportes analíticos corran en un data warehouse serverless sin sobrecargar transacciones en vivo.
:::

:::warning Evite sobredimensionar con Spanner o usar BigQuery para OLTP
**Spanner** brilla en escala horizontal global multirregión; elegirlo para un CRM regional modesto añade costo y complejidad innecesarios cuando **Cloud SQL** encaja con naturalidad. A la inversa, nunca utilice **BigQuery** como base transaccional de cobros en vivo.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-2.2
Memorice la frase clave de cada producto: **Cloud SQL** (MySQL/PostgreSQL/SQL Server administrado), **AlloyDB** (PostgreSQL de alto rendimiento con analítica mixta), **Spanner** (escala relacional horizontal global), **Bigtable** (NoSQL masiva de baja latencia para series de tiempo/IoT), **Firestore** (NoSQL serverless de documentos y sync offline móvil), **BigQuery** (data warehouse SQL serverless) y **Cloud Storage** (almacenamiento de objetos no estructurados).
:::
