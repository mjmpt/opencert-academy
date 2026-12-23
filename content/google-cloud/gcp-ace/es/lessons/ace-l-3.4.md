---
id: ace-l-3.4
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: es
title: "Cloud Monitoring: métricas, paneles y el Ops Agent"
summary: "Recoja métricas de Google Cloud y de las VM, use ámbitos de métricas, cree paneles y entienda lo que añade el Ops Agent."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/agent/ops-agent
    title: "Ops Agent overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["ops agent"]
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El responsable de operaciones no puede responder si la tienda fue lenta el viernes. Existen gráficos de CPU en la consola, pero nadie ve el uso de memoria ni de disco en las VM, faltan los recuentos de peticiones de la aplicación y los paneles de cada equipo viven en un proyecto distinto. Tiene que montar una estructura de monitorización que muestre todos los proyectos en un solo lugar y recoja los datos que faltan.
:::

## Métricas de Cloud Monitoring y Ops Agent
### Qué recoge Cloud Monitoring

**Cloud Monitoring** recoge **métricas** (series temporales numéricas) de los servicios de Google Cloud de forma automática, sin configuración. Compute Engine informa de la utilización de CPU, el rendimiento de disco y los bytes de red. Cloud Run informa del recuento de peticiones y la latencia. Cloud SQL informa de conexiones y almacenamiento. Las métricas tienen un **tipo** (como `compute.googleapis.com/instance/cpu/utilization`), etiquetas y un recurso monitorizado. Muchas métricas del sistema son gratuitas, y las métricas personalizadas y algunas externas se facturan por volumen.

Las métricas visibles desde el hipervisor tienen un límite: Compute Engine no puede ver la **memoria** ni el **espacio en disco** dentro del sistema operativo invitado. Para eso instala usted el **Ops Agent**.

### Ops Agent

El **Ops Agent** es el agente de Google para las VM de Compute Engine. Combina un agente de registros (basado en Fluent Bit) y un agente de métricas (OpenTelemetry). Recoge métricas del sistema invitado, como memoria, uso de disco y procesos, además de registros del sistema y de aplicaciones de terceros como Nginx, MySQL y PostgreSQL mediante receptores configurables. Sustituye a los agentes antiguos de Monitoring y Logging. La cuenta de servicio de la VM necesita los roles Logs Writer y Monitoring Metric Writer.

### Ámbitos de métricas

Un **ámbito de métricas** define qué proyectos puede ver un proyecto de monitorización. Un **proyecto de ámbito** aloja los paneles y las políticas de alerta, y otros proyectos se añaden como **proyectos monitorizados**. Esto da una vista única de muchos proyectos, mientras los datos se quedan en cada proyecto monitorizado. Use un proyecto dedicado como proyecto de ámbito para cada entorno (por ejemplo `monitoring-prod`).

### Paneles y Metrics Explorer

Un **panel** contiene gráficos de métricas. **Metrics Explorer** es la herramienta puntual para construir un gráfico con filtros, agrupación y agregación. Las métricas se pueden consultar con el generador de la consola, con **PromQL** o con el antiguo Monitoring Query Language. Elija un **alineador** (cómo se combinan los puntos dentro de un intervalo, como la media o la frecuencia) y un **reductor** (cómo se combinan las series, como la suma por zona). Google proporciona paneles predefinidos para los servicios, y puede exportar un panel como JSON para mantenerlo en control de versiones.

### Métricas personalizadas y de aplicación

Puede emitir métricas de aplicación mediante la API de Cloud Monitoring, mediante OpenTelemetry, o exponiendo métricas de Prometheus que recoge **Managed Service for Prometheus**. Las **métricas basadas en registros** cuentan las entradas de registro que coinciden con un filtro, lo que resulta útil cuando una señal solo existe en los registros, como un mensaje de error concreto.

### Comprobaciones de disponibilidad

Una **comprobación de disponibilidad** sondea una URL pública, un puerto TCP o un recurso de la nube desde ubicaciones de todo el mundo a intervalos regulares, y registra el éxito, la latencia y la caducidad del certificado. Las políticas de alerta pueden dispararse con las comprobaciones fallidas.

## Instrumentar VMs y crear paneles claros

Instale el Ops Agent en una VM y confirme que se ejecuta:

```bash
curl -sSO https://dl.google.com/cloudagents/add-google-cloud-ops-agent-repo.sh
sudo bash add-google-cloud-ops-agent-repo.sh --also-install
sudo systemctl status "google-cloud-ops-agent*"
```

Para flotas, use la política que instala y mantiene los agentes automáticamente en las VM con una etiqueta:

```bash
gcloud compute instances ops-agents policies create ops-agents-prod \
  --agent-rules="type=ops-agent,version=current-major,package-state=installed,enable-autoupgrade=true" \
  --os-types=short-name=debian,version=12 \
  --group-labels=env=prod \
  --zones=europe-west4-a,europe-west4-b
```

Recoja registros y métricas de un servidor Nginx ampliando la configuración del agente en `/etc/google-cloud-ops-agent/config.yaml`:

```yaml
logging:
  receivers:
    nginx_access:
      type: nginx_access
  service:
    pipelines:
      nginx:
        receivers: [nginx_access]
metrics:
  receivers:
    nginx:
      type: nginx
      stub_status_url: http://localhost/status
  service:
    pipelines:
      nginx:
        receivers: [nginx]
```

Reinicie con `sudo systemctl restart google-cloud-ops-agent`. Añada los proyectos de producción al proyecto de ámbito central mediante la consola (Monitoring, Configuración, Ámbito de métricas) o la API. Después cree un panel a partir de un archivo JSON:

```bash
gcloud monitoring dashboards create --config-from-file=shop-dashboard.json
gcloud monitoring dashboards list --format="table(displayName,name)"
```

Lea una métrica desde la línea de comandos con la API de Monitoring mediante `curl` para una comprobación rápida, o con una consulta PromQL en Metrics Explorer, como una frecuencia de peticiones agrupada por revisión:

```
sum by (revision_name) (rate(run_googleapis_com:request_count[5m]))
```

Cree una métrica basada en registros para los pagos fallidos, de modo que exista un número para los paneles y las alertas:

```bash
gcloud logging metrics create payment_failures \
  --description="Payment failures from checkout" \
  --log-filter='resource.type="cloud_run_revision" AND jsonPayload.event="payment_failed"'
```

### Lo que añade el agente

| Pregunta | ¿Necesita Ops Agent? |
|---|---|
| Utilización de CPU de una VM | No, métrica del hipervisor |
| Memoria usada dentro de la VM | Sí |
| Espacio de disco usado | Sí |
| Frecuencia de peticiones de Nginx | Sí, con un receptor |
| Recuento de peticiones de Cloud Run | No, integrado |
| Contador de errores de la aplicación | Métrica personalizada o basada en registros |

### Métricas, registros y alertas como un solo sistema

Las tres herramientas responden preguntas distintas. Las métricas son números baratos a lo largo del tiempo, buenos para gráficos y alertas. Los registros son eventos detallados, buenos para averiguar por qué. Las trazas conectan eventos entre servicios. Una configuración de operaciones sólida usa las métricas para detectar un problema, los registros para explicarlo y las trazas para localizarlo. Cuando salta la alerta de latencia del pago, el panel muestra qué revisión y qué región son lentas, los registros muestran el texto del error, y una traza muestra que el paso lento es una llamada a la base de datos.

La retención también es distinta. Las métricas se conservan 24 meses con distintas resoluciones, con más detalle para los datos recientes. Si debe conservar el historial de rendimiento durante años o cruzar métricas con datos de negocio, expórtelas o use Managed Service for Prometheus con almacenamiento a largo plazo, y envíe los agregados clave a BigQuery. Guarde los paneles como código, con archivos JSON en un repositorio, y aplíquelos con `gcloud monitoring dashboards create`, para que un proyecto reconstruido desde Terraform recupere sus gráficos.

```oca-walkthrough
{
  "id": "ace-l-3-4-monitoring-ops",
  "mode": "flow",
  "platform": "Google Cloud Observability",
  "title": "Canalización de telemetría con Ops Agent hacia paneles y alertas",
  "caption": "Recolección de métricas de SO y logs de aplicación desde VMs hacia Cloud Monitoring y Cloud Logging.",
  "trademark": "Simulación ilustrativa basada en documentación de Google Cloud. Google Cloud, gcloud, Compute Engine, GKE, Cloud Storage y Cloud IAM son marcas comerciales de Google LLC. OpenCert Academy no está afiliada ni respaldada por Google.",
  "nodes": [
    {
      "id": "vm",
      "label": "VM Compute Engine",
      "sub": "Ops Agent instalado"
    },
    {
      "id": "mon",
      "label": "Cloud Monitoring",
      "sub": "Memoria, disco y métricas"
    },
    {
      "id": "log",
      "label": "Cloud Logging",
      "sub": "Logs de sistema y app"
    },
    {
      "id": "alert",
      "label": "Política de alerta",
      "sub": "Slack / PagerDuty / Email"
    }
  ],
  "steps": [
    {
      "label": "1. Ops Agent",
      "note": "Las métricas del hipervisor no muestran memoria ni disco; instale Ops Agent para telemetría del SO.",
      "activeNodes": [
        "vm"
      ]
    },
    {
      "label": "2. Ingesta de métricas",
      "note": "Cloud Monitoring almacena series temporales para paneles en proyectos supervisados.",
      "activeNodes": [
        "mon"
      ]
    },
    {
      "label": "3. Ingesta de logs",
      "note": "Cloud Logging reúne registros estructurados y los enruta a buckets, BigQuery, Pub/Sub o Cloud Storage.",
      "activeNodes": [
        "log"
      ]
    },
    {
      "label": "4. Alertas de incidentes",
      "note": "Las políticas evalúan umbrales o métricas de log y notifican al canal de guardia.",
      "activeNodes": [
        "alert"
      ]
    }
  ]
}
```

## Puntos críticos operativos

- **Esperar gráficos de memoria sin el agente.** No existen hasta que se instala.
- **Agente sin permisos.** La cuenta de servicio de la VM necesita roles de escritura, o los datos no llegan.
- **Paneles en el proyecto de cada equipo.** Use un proyecto de ámbito central.
- **Alertar solo con medias.** Ocultan la latencia de cola. Use percentiles.
- **Métricas personalizadas con etiquetas sin límite.** Usar IDs de usuario como etiquetas dispara el coste.
- **Olvidar los límites de retención de las métricas.** El análisis a largo plazo puede necesitar exportación a BigQuery.

:::warning Las métricas predeterminadas del hipervisor no muestran la memoria ni el uso del disco de la VM
Google Cloud Monitoring recopila automáticamente del hipervisor métricas de CPU y red, pero **no** puede ver dentro del sistema operativo invitado el uso de RAM, swap o el espacio libre del sistema de archivos hasta que instale el **Ops Agent** en la VM.
:::

:::predict El equipo de operaciones quiere un panel central de Cloud Monitoring que muestre CPU y tasas de error de doce proyectos de producción, sin dar a todo el mundo un panel separado por proyecto. ¿Qué función de Cloud Monitoring resuelve esto?
Configure un **ámbito de métricas de Monitoring** en un proyecto central dedicado a observabilidad y añada los doce proyectos de producción como **proyectos supervisados**.
:::

:::exam-lens Qué evalúa el examen
- Sabe qué se recoge automáticamente y qué necesita el Ops Agent.
- Use un ámbito de métricas para monitorizar varios proyectos juntos.
- Construya gráficos con filtros, alineadores y reductores.
- Elija métricas basadas en registros para señales que solo aparecen en los registros.
- Use comprobaciones de disponibilidad para la disponibilidad externa.
:::
