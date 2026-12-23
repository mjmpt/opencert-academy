---
id: saa-l-3.5b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: es
title: "Data lakes, transformación y analítica: S3, Glue, Lake Formation, Athena, EMR y AWS Quick Sight"
summary: "Transforme un conjunto de datos de prueba en Athena, compare resultados de consultas y verifique qué puede leer cada perfil analítico."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
    title: "What is AWS Lake Formation?"
    checked: 2026-12-23
    expect: ["fine-grained access", "data catalog"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/what-is.html
    title: "What is Amazon Athena?"
    checked: 2026-12-23
    expect: ["standard sql", "amazon s3"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html
    title: "Examples of Athena CTAS queries"
    checked: 2026-12-23
    expect: ["parquet", "write_compression"]
  - url: https://docs.aws.amazon.com/athena/latest/ug/ctas-considerations-limitations.html
    title: "Considerations and limitations for Athena CTAS queries"
    checked: 2026-12-23
    expect: ["external_location", "workgroup"]
  - url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
    title: "Data discovery and cataloging in AWS Glue"
    checked: 2026-12-23
    expect: ["data catalog", "metadata"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/quick/latest/userguide/what-is.html
    title: "What is AWS Quick?"
    checked: 2026-12-23
    expect: ["aws quick sight", "business intelligence"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Marketing necesita los totales de ventas sin las direcciones de correo de clientes
Un minorista almacena en S3 las transacciones de sus tiendas y de su web. Los analistas recorren un año de archivos CSV para crear un panel diario. Marketing necesita totales por tienda. Finanzas necesita los detalles de las transacciones para conciliación. El ticket de cambio pide reducir los datos escaneados, conservar las importaciones originales y demostrar que marketing no puede leer datos de clientes que no necesita en las rutas de datos compartidas.
:::

## Definir la entrada que se conserva y la salida analítica

Use una ubicación S3 sin procesar para los archivos tal como se reciben. Añada una ubicación curada para los registros normalizados y una capa de consumo separada para agregados o vistas restringidas. La copia sin procesar permite reprocesar los datos si hay un problema de esquema o falla una transformación. Limite su uso a las personas y los trabajos adecuados. Registre el esquema de origen, la ubicación y las particiones en AWS Glue Data Catalog. Un crawler puede inferir definiciones, pero el equipo debe probar los cambios de esquema con los tipos esperados. Por ejemplo, un identificador con ceros iniciales puede inferirse por error como número. Compruebe que los valores representativos sobreviven a la conversión.

Un formato columnar, como Parquet, agrupa valores por columna. Según el formato y la disposición del almacenamiento, una consulta que seleccione algunas columnas puede leer menos datos que un CSV orientado a filas. Particionar por día permite que una consulta omita otros días si filtra por la clave de partición. Una consulta de todo el año todavía tiene que leer un volumen mayor. Evite crear un archivo por transacción. Muchos objetos muy pequeños pueden aumentar el trabajo de planificación y acceso a archivos. Mida el rendimiento con tamaños de archivo realistas y los predicados habituales de las consultas.

| Trabajo analítico | Opción de AWS | Qué comprobar |
|---|---|---|
| Catalogar archivos S3 y crear transformaciones repetibles | AWS Glue Data Catalog y trabajos de AWS Glue | Esquema, registro de particiones, resultados de trabajos y validación de salidas |
| Ejecutar SQL ocasional directamente sobre datos en S3 | Amazon Athena | Bytes escaneados, filtros de partición, grupo de trabajo y resultados |
| Ejecutar informes analíticos repetidos y concurrentes | Amazon Redshift o Redshift Serverless | Rendimiento de consultas, concurrencia de carga y coste de la configuración elegida |
| Aplicar una transformación Spark o Hive personalizada | Amazon EMR o EMR Serverless | Runtime compatible, uso de recursos y exactitud de salida |
| Controlar acceso a datos catalogados del lake | AWS Lake Formation cuando la ruta sea compatible | Acceso por identidad, columnas, filas y ubicaciones S3 subyacentes |
| Presentar un panel analítico | AWS Quick Sight | Permisos del conjunto de datos, acceso de lectores y tiempo de actualización |

## Adaptar el ejemplo de formato CTAS del proveedor en Athena

El [ejemplo Athena de formato y compresión CTAS](https://docs.aws.amazon.com/athena/latest/ug/ctas-examples.html) escribe una tabla derivada como Parquet con compresión Snappy. Esta adaptación selecciona un día de una tabla hipotética de ventas sin procesar y proyecta un subconjunto de datos para una exportación de entrenamiento. El esquema de origen usa `sale_day` como columna de partición de tipo cadena y `gross_amount` como decimal. Antes de ejecutar la consulta, deben existir la base de entrenamiento `curated` y la tabla sin procesar `raw.sales_csv`. En un entorno real, use un grupo de trabajo Athena y una identidad de prueba con permisos adecuados. La sentencia crea una tabla de catálogo y escribe los datos derivados en S3.

```sql
CREATE TABLE curated.sales_day_training
WITH (
  format = 'PARQUET',
  write_compression = 'SNAPPY'
) AS
SELECT order_id, store_id, gross_amount, sale_day
FROM raw.sales_csv
WHERE sale_day = '2026-12-22';
```

El ejemplo omite `external_location` para ajustarse a un grupo de trabajo que impone la ubicación de resultados. Athena deduce la ubicación de la tabla nueva a partir de la ubicación configurada para los resultados de consulta. Si el grupo de trabajo permite que la llamada especifique un destino CTAS, use un prefijo vacío. Athena no sobrescribe datos que ya existan en `external_location`. Una operación fallida puede dejar archivos; revise el destino o reintente con una tabla dedicada y una ruta limpia. Mantenga la salida separada de los archivos sin procesar y asegúrese de que la ubicación de resultados también cumple las reglas de acceso y retención del equipo.

Compare los recuentos y los totales brutos usando el mismo filtro. Use un conjunto de entrada conocido que incluya un pedido por importe cero y una transacción corregida. Compare exactamente los valores decimales. Las siguientes consultas SELECT son de solo lectura y se pueden adaptar después de que CTAS termine correctamente.

```sql
SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM raw.sales_csv WHERE sale_day = '2026-12-22';

SELECT COUNT(*) AS order_count, SUM(gross_amount) AS gross_total
FROM curated.sales_day_training;
```

Registre los bytes escaneados y el tiempo de Athena para consultas equivalentes antes y después de la conversión. No use como única prueba de mejora una comparación entre un escaneo bruto de todo el año y una consulta curada de un solo día. Primero compare filtros de datos equivalentes y las columnas proyectadas; después mida por separado el efecto adicional de eliminar particiones. Un panel puede leer totales de ventas preagregados, lo que cambia tanto el trabajo de consulta como la actualidad de los datos. Registre la hora de actualización del agregado y qué ocurre si la entrada llega después del límite de procesamiento.

Suponga que un conjunto de entrenamiento contiene dos transacciones de la tienda S-05 que suman 125,00, una tercera corregida a 0,00 y una transacción de la tienda S-09. El total de ambas tiendas puede parecer correcto aunque una transacción esté asignada a la tienda incorrecta. Compare recuentos y sumas decimales por tienda, compruebe un ID de pedido conocido e inspeccione el registro del cambio de esquema. Si falta un archivo de origen, documente esa discrepancia por separado de un error de transformación. Así el analista puede decidir de forma reproducible si publica el informe o espera los datos pendientes.

## Aplicar controles de acceso en los lugares donde se leen los datos

Lake Formation puede aplicar permisos de grano fino a servicios y rutas de acceso compatibles usando metadatos de Glue Data Catalog. Registre los orígenes cuando sea necesario y conceda solo el acceso requerido a tablas, columnas o filtros de datos. Compruebe el modo de acceso híbrido si el equipo está migrando una configuración IAM existente. También se deben revisar los permisos de la ubicación S3 sin procesar y del bucket de resultados de consultas Athena, porque un usuario podría leer archivos fuera de la ruta gobernada prevista.

Para la comprobación de finanzas y marketing, use identidades de prueba distintas con los roles reales de cada equipo. La identidad de finanzas puede consultar los datos de transacciones que necesita. La identidad de marketing puede consultar los totales curados y debe recibir una denegación si intenta una operación fuera de su acceso aprobado. Compruebe que una consulta sin procesar denegada no deje una nueva salida accesible para la identidad de prueba. Use registros de clientes sintéticos y excluya las columnas protegidas de la exportación de entrenamiento. Documente qué puede consultar la identidad en la capa semántica y a qué prefijos S3 puede acceder directamente.

AWS Quick Sight es la capacidad de inteligencia de negocio de AWS Quick. Algunos materiales anteriores usan el nombre Amazon QuickSight. Para un panel, configure los permisos del conjunto de datos y de los lectores y verifique los controles de acceso admitidos por la configuración elegida de datos y uso compartido. Compruebe las filas visibles para una persona autorizada de finanzas y otra de marketing, y confirme que los orígenes del panel siguen los mismos límites de datos. Si usa un conjunto de datos importado, mida el retraso de actualización por separado del rendimiento de las consultas al origen.

Incluya en el registro de aceptación la lectura que debe realizar el analista. Por ejemplo, finanzas puede confirmar un ID de pedido y comparar el total bruto diario, mientras marketing compara las ventas por tienda. Registre la hora de actualización del panel junto a la duración de ejecución de Athena. Así los consumidores pueden vincular cada cifra a una instantánea de datos aprobada concreta.

:::exam-lens Relacionar cada servicio con su función en el lake
Use Glue para catalogar y transformar datos, Athena para consultar con SQL los orígenes compatibles y Redshift cuando la carga analítica justifique un almacén. Lake Formation puede aplicar permisos a las rutas de datos catalogadas compatibles. Compare el coste de las consultas y los resultados de acceso antes de considerar terminado el cambio del lake.
:::
