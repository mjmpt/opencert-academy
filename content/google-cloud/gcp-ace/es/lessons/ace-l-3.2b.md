---
id: ace-l-3.2b
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.2]
lang: es
title: "Gestionar bases de datos: copias de seguridad, réplicas, conmutación por error y operaciones de BigQuery"
summary: "Opere Cloud SQL, Spanner, Firestore y BigQuery: copias de seguridad, recuperación a un momento concreto, réplicas, mantenimiento, exportación y controles de coste."
origin: ai-draft
sources:
  - url: https://cloud.google.com/sql/docs/mysql/backup-recovery/backups
    title: "Cloud SQL backups overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["backup"]
  - url: https://cloud.google.com/sql/docs/mysql/replication
    title: "Cloud SQL replication (Google Cloud)"
    checked: 2026-11-23
    expect: ["read replica"]
  - url: https://cloud.google.com/sql/docs/mysql/high-availability
    title: "Cloud SQL high availability (Google Cloud)"
    checked: 2026-11-23
    expect: ["high availability"]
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
Un desarrollador de aplicaciones ejecutó un `UPDATE` sin cláusula `WHERE` en la base de datos de pedidos a las 14:05. Tiene que restaurar los datos tal como estaban a las 14:04 sin perder el resto del día. Más tarde en la misma semana, las consultas pesadas del equipo de informes ralentizan la aplicación, se simula una caída de zona y la factura de BigQuery sube. Use copias de seguridad, réplicas, pruebas de conmutación por error y controles de consulta.
:::

## Respaldos, réplicas y operación de BigQuery
### Copia de seguridad y recuperación en Cloud SQL

Cloud SQL tiene dos mecanismos de protección:

| Mecanismo | Qué ofrece | Notas |
|---|---|---|
| **Copias de seguridad automáticas** | Una copia diaria en una ventana que elige, conservada durante un número de días | Restaurar en la misma instancia o en una nueva |
| **Copias de seguridad bajo demanda** | Una copia en el momento que elige | Se conservan hasta que las borras |
| **Recuperación a un momento concreto (PITR)** | Restaurar a cualquier segundo dentro de la ventana de retención | Necesita el registro binario o los registros de escritura anticipada activados y copias automáticas |

Una restauración crea los datos sobre la instancia existente (lo que los sobrescribe) o en una **instancia nueva**. Para una actualización accidental, restaure con PITR **en una instancia nueva** (un clon) y luego copie de vuelta las filas dañadas, lo que evita perder las escrituras buenas posteriores. Las copias de seguridad no son lo mismo que las exportaciones: una **exportación** escribe SQL o CSV en Cloud Storage y es portable, pero es una copia de un único momento y no tiene PITR.

### Alta disponibilidad, réplicas y conmutación por error

La **alta disponibilidad** (HA) coloca un nodo en espera en otra zona de la misma región, con replicación síncrona. Si el primario falla, Cloud SQL realiza una **conmutación por error** automática, y la IP de conexión sigue siendo la misma. Protege frente a fallos de zona y de mantenimiento, no frente a consultas malas. Las **réplicas de lectura** copian los datos de forma asíncrona y pueden estar en otra región, y puede promover una en un desastre regional, lo que es una **promoción** manual. Las réplicas atienden lecturas e informes, y aligeran al primario.

### Mantenimiento

Cloud SQL aplica las actualizaciones en una **ventana de mantenimiento** que elige, con un periodo de denegación opcional para proteger las fechas de mayor actividad. El mantenimiento provoca un reinicio breve, salvo que la HA reduzca el impacto. Planifique las ventanas fuera de las horas punta.

### Operaciones de Spanner, Firestore y Bigtable

**Spanner** admite copias de seguridad, recuperación a un momento concreto mediante lecturas obsoletas, y añadir o quitar capacidad de cómputo en línea. **Firestore** admite copias programadas y PITR con una ventana de retención, y exportaciones a Cloud Storage. **Bigtable** admite copias por tabla y replicación entre clústeres, lo que da alta disponibilidad mediante el enrutamiento multiclúster.

### Operaciones de BigQuery

BigQuery tiene **viaje en el tiempo** (consultar una tabla tal como estaba en un momento de los últimos siete días por defecto, ajustable) y un periodo de protección posterior para la recuperación dirigida por Google. Para controlar el coste, use columnas de **partición** y de **agrupación en clústeres**, seleccione solo las columnas necesarias, aplique `LIMIT` con cuidado (no reduce los bytes analizados en tablas sin clústeres), defina los **bytes máximos facturados** por consulta, use **ejecuciones en seco** para estimar, y elija entre precio bajo demanda o por capacidad (ranuras). Los conjuntos de datos tienen controles de acceso y ajustes de **caducidad de tablas** para eliminar automáticamente los datos obsoletos.

## Proteger el estado y controlar costos

Recupere los datos de pedidos. Clone la instancia a un punto justo antes del error:

```bash
gcloud sql instances clone orders-db orders-db-recovered \
  --point-in-time='2026-11-20T14:04:00.000Z'
```

Verifique los datos del clon, copie de vuelta las filas dañadas con SQL, o exporte la tabla e impórtela:

```bash
gcloud sql export sql orders-db-recovered gs://retail-db-exports/orders-1404.sql.gz \
  --database=orders --offload
```

Configure a la vez copias diarias, PITR y HA en la instancia original:

```bash
gcloud sql instances patch orders-db \
  --backup-start-time=02:00 --retained-backups-count=14 \
  --enable-point-in-time-recovery --retained-transaction-log-days=7 \
  --availability-type=REGIONAL \
  --maintenance-window-day=SUN --maintenance-window-hour=3
```

Añada una réplica de lectura en otra región para informes y recuperación ante desastres, y pruebe la conmutación por error:

```bash
gcloud sql instances create orders-db-replica --master-instance-name=orders-db --region=europe-west1
gcloud sql instances failover orders-db
```

El comando `failover` convierte el nodo en espera en primario, simulando un fallo de zona. Hazlo dentro de una ventana, después de confirmar que las aplicaciones se reconectan sin errores.

Para BigQuery, estime el coste antes de ejecutar, limítelo y recupere una tabla:

```bash
bq query --use_legacy_sql=false --dry_run \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq query --use_legacy_sql=false --maximum_bytes_billed=50000000000 \
  'SELECT user_id, COUNT(*) FROM `ecom-data-dev-4823.clickstream.events` WHERE event_date = "2026-11-20" GROUP BY user_id'

bq cp ecom-data-dev-4823:clickstream.events@-3600000 ecom-data-dev-4823:clickstream.events_restored
bq update --time_partitioning_expiration 7776000 ecom-data-dev-4823:clickstream.events
```

El decorador `@-3600000` lee la tabla tal como estaba hace una hora (en milisegundos), una restauración por viaje en el tiempo. El último comando elimina automáticamente las particiones con más de 90 días.

### Comparar las opciones de recuperación

| Problema | Solución |
|---|---|
| Actualización errónea en un momento conocido | PITR en un clon, y luego copiar las filas de vuelta |
| Fallo de zona | Conmutación por error automática de HA |
| Fallo de región | Promover una réplica entre regiones |
| Tabla de BigQuery eliminada | Viaje en el tiempo o instantánea de la tabla |
| Necesita una copia portable | Exportar a Cloud Storage |

### Elegir los objetivos de recuperación

Cualquier plan de recuperación parte de dos cifras. El **objetivo de punto de recuperación (RPO)** es cuántos datos puede permitirte perder, y el **objetivo de tiempo de recuperación (RTO)** es cuánto tiempo puede estar caído. Una copia nocturna por sí sola implica un RPO cercano a 24 horas. PITR lo reduce a segundos o minutos. La conmutación por error de HA da un RTO de uno o dos minutos dentro de una región. Promover una réplica entre regiones da un RTO de minutos a horas y un RPO igual al retraso de replicación, que puede vigilar en Monitoring como retraso de la réplica. Escriba los objetivos en el runbook y pruébelos al menos una vez al año.

La seguridad forma parte de las operaciones. Restrinja con IAM quién puede borrar copias e instancias, active la **protección contra eliminación** en la instancia de producción para que un borrado accidental falle, y use claves de cifrado gestionadas por el cliente si la política lo exige. Los registros de auditoría recogen acciones de administración como `cloudsql.instances.delete` y `cloudsql.instances.restoreBackup`. Cree alertas sobre ellas en producción, y verá una acción peligrosa en minutos en lugar de descubrirla por la queja de un usuario.

## Puntos críticos operativos

- **Restaurar sobre producción.** Pierde las escrituras buenas hechas después del error. Clone primero.
- **No tener PITR.** Una copia diaria puede dejar hasta un día de datos perdidos.
- **Usar una réplica como HA.** Las réplicas no hacen conmutación por error automática.
- **Ejecutar informes en el primario.** Las consultas pesadas ralentizan la aplicación, así que envíelas a una réplica.
- **Consultas de BigQuery sin límites.** Añade filtros de partición y un máximo de bytes facturados.
- **Probar la conmutación por error por primera vez durante un incidente.** Practique en una ventana.

:::warning La facturación bajo demanda de BigQuery se basa en los bytes escaneados
Ejecutar `SELECT *` en una tabla ancha de escala de petabytes lee todas las columnas y puede generar cargos inesperados de inmediato. Use tablas **particionadas** por fecha u hora y **agrupadas** en clústeres, seleccione solo las columnas necesarias y revise la estimación de bytes del validador de consultas (o use `--dry_run`) antes de ejecutar consultas ad hoc.
:::

:::predict Una instancia de producción de **Cloud SQL** está en una zona de `us-central1` y debe conmutar automáticamente si esa zona falla. ¿Qué cambio de configuración proporciona alta disponibilidad regional?
Habilite **Cloud SQL High Availability (HA)** para mantener una **instancia en espera** síncrona en una segunda zona de la misma región. Las **réplicas de lectura** descargan tráfico de lectura de forma asíncrona y no sustituyen a la conmutación automática de alta disponibilidad.
:::

:::exam-lens Qué evalúa el examen
- Elija copias de seguridad, PITR, HA o réplicas para un fallo concreto.
- Restaure a un momento en el tiempo sin sobrescribir datos buenos.
- Configure las ventanas de mantenimiento y sepa qué provoca reinicios.
- Controle el coste de BigQuery con particiones, ejecuciones en seco y límites de bytes.
- Conoce el viaje en el tiempo y la caducidad de tablas.
:::
