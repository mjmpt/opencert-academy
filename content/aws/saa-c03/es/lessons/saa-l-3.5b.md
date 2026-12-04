---
id: saa-l-3.5b
exam: saa-c03
lang: es
title: "Data lakes, transformación y analítica: S3, Glue, Lake Formation, Athena, EMR y QuickSight"
summary: "Construya y asegure un data lake, transforme datos entre formatos, y elija los servicios de consulta y de visualización."
---

## Escenario

Una cadena de tiendas quiere un único lugar para los datos de ventas de sus tiendas, de su web y de su CRM. Hoy los analistas copian exportaciones CSV a sus portátiles. Las consultas sobre un año de CSV en S3 tardan minutos y cuestan mucho. El equipo de cumplimiento normativo quiere que los datos financieros solo los vea el grupo de finanzas, y marketing no debe ver los correos de los clientes. Debe diseñar un data lake con capas de transformación, consulta y visualización.

## Lo que necesita saber
### Bloques de construcción de un data lake

Un **data lake** guarda datos brutos y procesados en su formato nativo a cualquier escala, normalmente en Amazon S3, y usa servicios separados para el catálogo, la transformación, el gobierno, las consultas y la visualización. Zonas habituales: bruta (de llegada), limpia o curada (formatos homogéneos) y de consumo (agregados para informes). S3 ofrece durabilidad, bajo coste, clases de almacenamiento y notificaciones de eventos. Particione los datos por columnas como la fecha, por ejemplo `s3://lake/sales/year=2026/month=11/`, de modo que las consultas lean solo lo que necesitan.

### Formatos de datos

El formato cambia el coste y la velocidad. **CSV** y **JSON** están orientados a filas, son legibles y lentos de recorrer. **Apache Parquet** y **ORC** son formatos **columnares** y comprimidos, que permiten que una consulta lea solo las columnas necesarias, lo que reduce los bytes escaneados y el coste. Convertir CSV a Parquet con compresión y particionado es la optimización estándar. Avro encaja con el streaming orientado a filas y con la evolución del esquema. Los formatos de tabla como Apache Iceberg añaden transacciones ACID, evolución del esquema y viaje en el tiempo sobre S3.

### AWS Glue

Glue es un servicio de integración de datos sin servidor. Componentes:

- **Glue Data Catalog**: un repositorio central de metadatos (bases de datos, tablas, esquemas, particiones) que usan Athena, Redshift Spectrum, EMR y Lake Formation.
- **Crawlers**: recorren datos de S3 o de bases de datos, infieren esquemas y crean o actualizan tablas del catálogo.
- **Trabajos ETL**: trabajos de Spark (Python o Scala) o de shell de Python que extraen, transforman y cargan. Glue Studio y Glue DataBrew ofrecen preparación visual y sin código. Los marcadores de trabajo (*job bookmarks*) registran los datos ya procesados para que un trabajo lea solo los nuevos.
- **Flujos de trabajo y disparadores**, y las reglas de **Glue Data Quality**.

Use Glue para ETL sin servidor y catalogación. Use EMR para tener más control de los frameworks Spark, Hive y Presto y de los clústeres personalizados.

### Amazon Athena

Athena ejecuta SQL estándar directamente sobre los datos de S3 sin servidores, usando el Glue Data Catalog. Paga por datos escaneados, así que Parquet, la compresión y las particiones reducen mucho el coste. Admite consultas federadas a otros orígenes, grupos de trabajo para controlar el coste y CTAS (crear tabla como selección) para convertir formatos. Elija Athena para consultas ad hoc y ocasionales sobre un lake.

### Amazon Redshift

Redshift es un almacén de datos columnar y de procesamiento masivo en paralelo, para SQL complejo y rápido con muchos usuarios simultáneos, con Redshift Serverless, **Spectrum** para consultar datos de S3 y vistas materializadas. Elíjalo para analítica y BI repetidas y críticas para el rendimiento. Athena encaja con consultas ad hoc y poco frecuentes; Redshift, con informes pesados, frecuentes y de alta concurrencia.

### AWS Lake Formation

Lake Formation construye y asegura data lakes. Registra ubicaciones de S3 y concede **permisos de grano fino** (a nivel de base de datos, tabla, columna, fila y celda) mediante un modelo central de concesiones, en lugar de escribir políticas de S3 e IAM por equipo. Admite el control de acceso basado en etiquetas y el uso compartido entre cuentas, y aplica los permisos a Athena, Redshift Spectrum, EMR y Glue. Los filtros de datos ocultan columnas sensibles, como el correo del cliente, a marketing.

### Amazon EMR

EMR ejecuta Spark, Hive, Presto y otros a gran escala en clústeres o sin servidor. Elíjalo para procesamiento personalizado a gran escala, preparación para aprendizaje automático, y cuando deba ajustar el framework. Los clústeres transitorios ahorran coste.

### Visualización: Amazon Quick Suite y QuickSight

Amazon Quick (el nombre de la guía del examen; su capacidad de inteligencia de negocio surgió de Amazon QuickSight) ofrece paneles, analítica integrada y consultas en lenguaje natural, con datos de Athena, Redshift, S3, RDS y otros. **SPICE** es el motor en memoria para paneles rápidos. La seguridad a nivel de fila restringe lo que ve cada usuario. Compruebe el nombre y las funciones actuales en la documentación al preparar el examen.

### Cómo elegir

| Necesidad | Servicio |
|---|---|
| Catálogo y ETL sin servidor | Glue |
| SQL ad hoc sobre S3 | Athena |
| Consultas de BI pesadas y repetidas, combinaciones, muchos usuarios | Redshift |
| Spark, Hive o Presto personalizados a gran escala | EMR |
| Permisos centrales sobre un data lake | Lake Formation |
| Paneles e informes | Quick (QuickSight) |
| Búsqueda y analítica de registros | OpenSearch Service |

## Cómo funciona en la práctica

Diseño para la cadena de tiendas:

1. Lleve los CSV brutos a `s3://retail-lake/raw/sales/` mediante Firehose, DMS y DataSync, con cifrado SSE-KMS y Block Public Access.
2. Ejecute un crawler de Glue para registrar la tabla bruta, y después un trabajo ETL de Glue que convierta los CSV a Parquet particionado en `curated/sales/`.
3. Registre la ubicación de S3 en Lake Formation. Conceda al grupo de finanzas acceso a las tablas financieras, y dé a marketing un filtro de datos que excluya la columna `email`.
4. Los analistas consultan con Athena a través de un grupo de trabajo con un límite de datos escaneados por consulta. Los paneles para la dirección se conectan a Athena o a Redshift Spectrum a través de Quick.
5. Use reglas de ciclo de vida de S3 para pasar los datos brutos a clases más baratas tras 90 días.

CTAS para convertir el formato con Athena:

```sql
CREATE TABLE curated.sales
WITH (format = 'PARQUET', external_location = 's3://retail-lake/curated/sales/',
      partitioned_by = ARRAY['year','month'], write_compression = 'SNAPPY') AS
SELECT order_id, store_id, amount, email, year, month
FROM raw.sales_csv;
```

Comprobación de coste: una consulta sobre 1 TB de CSV escanea 1 TB. Tras convertir a Parquet y seleccionar tres de las veinte columnas de un mes de los doce, puede escanear bastante menos del 1 por ciento de esa cantidad.

```bash
aws lakeformation grant-permissions --principal DataLakePrincipalIdentifier=arn:aws:iam::111122223333:role/finance \
  --permissions SELECT --resource '{"Table":{"DatabaseName":"curated","Name":"sales"}}'
```

## Errores comunes

- **Dejar los datos en CSV.** Conviértalos a Parquet comprimido y particionado.
- **Particionar en exceso.** Millones de particiones diminutas ralentizan las consultas. Particione por las columnas que filtran las consultas.
- **Gestionar el acceso con una política de bucket por equipo.** Use Lake Formation para el control de columnas y filas.
- **Ejecutar un crawler sobre un bucket enorme en cada consulta.** Prográmelo y use proyección de particiones cuando proceda.
- **Usar Redshift para consultas poco frecuentes.** Athena no cuesta nada cuando está inactivo.
- **Olvidar asegurar el lake.** Cifra, bloquea el acceso público, registra los accesos y aplica el mínimo privilegio.

## Enfoque del examen

- Construya un data lake con S3, Glue Data Catalog, Lake Formation y Athena.
- Transforme datos entre formatos, por ejemplo de CSV a Parquet, con Glue o con CTAS de Athena.
- Elija Athena, Redshift, EMR o Glue para cada trabajo.
- Asegure el lake con permisos a nivel de columna y de fila.
- Elija un enfoque de visualización y protéjalo con seguridad a nivel de fila.

## Resumen

- Un data lake guarda los datos brutos y curados en S3, con servicios separados para cada tarea.
- Los formatos columnares comprimidos y las particiones reducen el coste y el tiempo de consulta.
- Glue cataloga y transforma. Athena consulta S3 sin servidores. Redshift atiende el BI pesado.
- Lake Formation centraliza los permisos de grano fino.
- EMR atiende el procesamiento personalizado a gran escala.
- Quick (QuickSight) proporciona paneles, con seguridad a nivel de fila para los usuarios.
