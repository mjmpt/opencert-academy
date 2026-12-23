---
id: ace-l-3.4b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: es
title: "Cloud Logging: buckets de registros, receptores, registros de auditoría y consultas"
summary: "Encuentre y enrute registros: consulte con el lenguaje de consultas de Logging, enrute con receptores y entienda los tipos de registros de auditoría, la retención y las exclusiones."
origin: ai-draft
sources:
  - url: https://cloud.google.com/logging/docs/routing/overview
    title: "Routing and storage overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["sink"]
  - url: https://cloud.google.com/logging/docs/audit
    title: "Cloud Audit Logs overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["admin activity"]
  - url: https://cloud.google.com/logging/docs/analyze/query-and-view
    title: "Query and view logs (Google Cloud)"
    checked: 2026-11-23
    expect: ["log"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
Seguridad pregunta quién borró un bucket el martes pasado y quiere que todos los registros de auditoría se conserven durante un año fuera de los proyectos de producción. El equipo de plataforma quiere enviar los registros de aplicaciones a BigQuery para analizarlos, y finanzas detecta que los registros de depuración de un servicio cuestan más que el propio servicio. Use Logging para encontrar la respuesta y para enrutar y recortar los datos.
:::

## Buckets, sinks, registros de auditoría y consultas
### Cómo fluyen los registros

Las aplicaciones y los servicios de Google escriben **entradas de registro** en Cloud Logging. Cada proyecto, carpeta y organización tiene un **Log Router**. El enrutador evalúa los **receptores** (sinks), cada uno con un filtro y un destino, y almacena las entradas. Cada proyecto tiene dos **buckets de registros** predeterminados: `_Required` (registros de auditoría de actividad de administración y de eventos del sistema, que se conservan 400 días y no se pueden cambiar ni desactivar) y `_Default` (todo lo demás, que se conserva 30 días por defecto, configurable). Un receptor `_Default` envía los registros no obligatorios a `_Default`, y puede editarlo o desactivarlo.

### Registros de auditoría

**Cloud Audit Logs** registra quién hizo qué, dónde y cuándo:

| Tipo | Registra | Por defecto |
|---|---|---|
| Actividad de administración | Cambios de configuración y metadatos (crear, eliminar, cambios de IAM) | Siempre activo, gratuito |
| Acceso a datos (Data Access) | Lecturas de configuración y lecturas o escrituras de datos de usuario | Desactivado en la mayoría de servicios (los de BigQuery están activos), facturable |
| Evento del sistema | Cambios iniciados por Google, como la migración en vivo | Siempre activo |
| Denegación de política | Peticiones denegadas por una política de seguridad, como VPC Service Controls | Activo |

La respuesta a "quién borró el bucket" es una entrada de Actividad de administración con `protoPayload.methodName="storage.buckets.delete"`, con el correo del principal en `protoPayload.authenticationInfo.principalEmail`.

### Receptores y destinos

Un receptor exporta las entradas que coinciden a un destino, como:

| Destino | Uso |
|---|---|
| Bucket de registros (en otro proyecto) | Retención centralizada, consultas de Log Analytics |
| Conjunto de datos de BigQuery | Análisis SQL y joins |
| Bucket de Cloud Storage | Archivo a largo plazo de bajo coste |
| Tema de Pub/Sub | Envío en streaming a SIEM u otras herramientas |
| `_Default` de otro proyecto o bucket personalizado | Proyecto de registro central |

Los receptores tienen una **identidad de escritor** (una cuenta de servicio) a la que hay que conceder permiso para escribir en el destino. Un **receptor agregado** a nivel de carpeta u organización con `--include-children` exporta los registros de todos los proyectos que dependen de él, y así se construye un archivo central de auditoría.

### Retención, exclusiones y coste

La **retención** se define por bucket. Aumentarla cuesta más. Los **filtros de exclusión** descartan entradas antes de almacenarlas, y son útiles para registros de depuración ruidosos. Reducen el coste, pero los registros excluidos no se pueden recuperar, así que exclúyalos con cuidado. Los registros enviados a receptores se siguen evaluando antes de la exclusión en el receptor del bucket de destino, según la configuración.

### Consultas y Log Analytics

El **Explorador de registros** usa el **lenguaje de consultas de Logging**: campos con operadores, por ejemplo `resource.type="gce_instance" AND severity>=ERROR AND timestamp>="2026-11-18T00:00:00Z"`. **Log Analytics** actualiza un bucket para que pueda ejecutar SQL sobre los registros, y vincularlo con BigQuery. IAM controla quién puede ver qué registros: `roles/logging.viewer`, `roles/logging.privateLogViewer` (para los registros de Data Access) y `roles/logging.admin`. Las **vistas de registros** restringen el acceso a una parte de un bucket.

## Enrutar y filtrar flujos de logs

Averigüe quién borró el bucket:

```bash
gcloud logging read \
  'protoPayload.methodName="storage.buckets.delete" AND timestamp>="2026-11-17T00:00:00Z"' \
  --project=ecom-web-prod-4821 --limit=5 \
  --format="table(timestamp,protoPayload.authenticationInfo.principalEmail,protoPayload.resourceName)"
```

Cree un archivo central y agregado de auditoría en Cloud Storage durante un año, que cubra toda la organización:

```bash
gcloud storage buckets create gs://retail-audit-archive --location=europe-west4 --uniform-bucket-level-access
gcloud storage buckets update gs://retail-audit-archive --retention-period=1y

gcloud logging sinks create org-audit-sink storage.googleapis.com/retail-audit-archive \
  --organization=ORG_ID --include-children \
  --log-filter='logName:"cloudaudit.googleapis.com"'
```

El comando muestra la identidad de escritor del receptor. Concédale el rol de creador de objetos sobre el bucket:

```bash
gcloud storage buckets add-iam-policy-binding gs://retail-audit-archive \
  --member="serviceAccount:WRITER_IDENTITY" --role="roles/storage.objectCreator"
```

Envíe los registros de aplicaciones de un proyecto a BigQuery:

```bash
bq mk --dataset ecom-data-dev-4823:app_logs
gcloud logging sinks create app-to-bq bigquery.googleapis.com/projects/ecom-data-dev-4823/datasets/app_logs \
  --project=ecom-web-prod-4821 --use-partitioned-tables \
  --log-filter='resource.type="cloud_run_revision" AND severity>=INFO'
```

Reduzca el coste excluyendo los registros DEBUG de un servicio ruidoso en el receptor predeterminado, y alarga la retención solo donde haga falta:

```bash
gcloud logging sinks update _Default --project=ecom-web-prod-4821 \
  --add-exclusion=name=drop-debug,filter='resource.type="cloud_run_revision" AND resource.labels.service_name="catalog" AND severity<=DEBUG'
gcloud logging buckets update _Default --location=global --retention-days=60 --project=ecom-web-prod-4821
```

Active los registros de auditoría Data Access de Cloud Storage editando la configuración de auditoría de IAM del proyecto, que añade los tipos de registro `DATA_READ` y `DATA_WRITE` para el servicio. Aplíquelo con:

```bash
gcloud projects get-iam-policy ecom-web-prod-4821 --format=json > policy.json
# add an auditConfigs entry for storage.googleapis.com with DATA_READ and DATA_WRITE, then:
gcloud projects set-iam-policy ecom-web-prod-4821 policy.json
```

Use los recursos `google_logging_project_sink` o `google_logging_organization_sink` de Terraform para mantener estas configuraciones como código.

### Elegir un destino

| Necesidad | Destino |
|---|---|
| Buscar en la consola, de 30 a 400 días | Bucket de registros |
| Cruzar con datos de negocio, SQL | BigQuery o Log Analytics |
| Archivo de cumplimiento a largo plazo y más barato | Cloud Storage con retención |
| Enviar a un SIEM externo | Pub/Sub |

### Operar la configuración de registros

Trate el registro como un servicio que usted gestiona. Ponga el receptor central de auditoría en Terraform, y mantenga el bucket de destino en un proyecto de registro dedicado que solo pueda administrar el equipo de seguridad. Compruebe que los registros llegan: después de crear un receptor, realice una acción que coincida con el filtro y confirme que aparece un objeto o una fila en pocos minutos. Cree una alerta sobre la métrica de Logging `logging.googleapis.com/exports/error_count`, que cuenta las exportaciones fallidas, para detectar un receptor roto en lugar de descubrirlo durante una auditoría.

Entienda los factores de coste. La ingesta se factura por volumen en los buckets de registros, con una cuota mensual gratuita, y se factura el almacenamiento más allá de la retención predeterminada. El enrutamiento a Cloud Storage o BigQuery tiene su propio coste de almacenamiento. Los ahorros habituales son excluir los registros de depuración, acortar la retención en entornos que no son de producción, evitar rutas duplicadas (la misma entrada enviada a dos buckets de pago) y elegir Cloud Storage para los archivos a largo plazo. Si una norma de cumplimiento exige registros inmutables, envíelos a un bucket con una política de retención bloqueada, como en la lección 3.2.

Por último, protege la privacidad. Los registros pueden contener datos personales, tokens y contraseñas escritos por código descuidado. Sensitive Data Protection puede inspeccionar y desidentificar los registros, y las vistas de registros limitan quién puede leer campos sensibles. Los desarrolladores nunca deben registrar cuerpos completos de peticiones en flujos de pago o de datos de salud.

## Puntos críticos operativos

- **Olvidar el permiso de la identidad de escritor.** El receptor existe, pero no llega nada.
- **Esperar registros de Data Access por defecto.** Están desactivados en la mayoría de servicios y son facturables.
- **Excluir registros que podría necesitar para la auditoría.** Las exclusiones son definitivas.
- **Receptores solo a nivel de proyecto.** Los receptores agregados cubren los proyectos nuevos automáticamente.
- **Suponer que `_Required` puede acortarse.** Está fijado a 400 días.
- **Dar `logging.admin` a todo el mundo.** Use roles de visor y vistas de registros.

:::warning Las categorías de Cloud Audit Logs tienen distinta retención y coste
Los registros de auditoría de **Admin Activity** están siempre habilitados sin coste adicional y muestran quién creó, eliminó o modificó recursos o políticas de IAM. Los registros de **Data Access** están deshabilitados de forma predeterminada, salvo en BigQuery, porque el registro de lecturas de gran volumen puede elevar los costes de ingesta. Habilite Data Access de forma selectiva para buckets sensibles o secretos.
:::

:::predict Seguridad exige exportar todos los cambios de IAM y registros de actividad administrativa de producción a un archivo inmutable de otro proyecto, propiedad del equipo de seguridad, durante cinco años. ¿Cómo puede enrutar esos registros automáticamente?
Cree un **log sink** con un filtro de inclusión para los registros de auditoría deseados y elija como destino un **bucket de Cloud Storage** con Retention Lock o un **conjunto de datos de BigQuery** en el proyecto central de seguridad. Conceda a la identidad escritora del sink permisos sobre el destino.
:::

:::exam-lens Qué evalúa el examen
- Averigüe quién hizo qué con los registros de auditoría de Actividad de administración.
- Cree un receptor con el filtro y el destino adecuados, y conceda permiso a su identidad de escritor.
- Conoce los buckets predeterminados, la retención y qué registros de auditoría están activos por defecto.
- Reduzca el coste con exclusiones y retención más corta.
- Elija un destino de registros según su finalidad.
:::
