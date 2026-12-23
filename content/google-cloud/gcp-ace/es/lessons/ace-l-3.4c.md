---
id: ace-l-3.4c
exam: gcp-ace
exam_version: "exam guide current on 2026-11-22 (PDF carries no date)"
objective_ids: [ace-3.4]
lang: es
title: "Alertas, incidentes, comprobaciones de disponibilidad y diagnóstico de aplicaciones"
summary: "Cree políticas de alerta y canales de notificación, use comprobaciones de disponibilidad, piense en SLO y use las herramientas de errores, trazas y perfilado para encontrar fallos."
origin: ai-draft
sources:
  - url: https://cloud.google.com/monitoring/alerts
    title: "Alerting overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["alerting polic"]
  - url: https://cloud.google.com/monitoring/uptime-checks
    title: "Uptime checks (Google Cloud)"
    checked: 2026-11-23
    expect: ["uptime check"]
  - url: https://cloud.google.com/error-reporting/docs
    title: "Error Reporting (Google Cloud)"
    checked: 2026-11-23
    expect: ["error reporting"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud)"
    checked: 2026-11-23
    expect: ["trace"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario operativo
El mes pasado el servicio de pago fue lento durante dos horas antes de que nadie lo notara. La alerta que existía se disparaba con la CPU, que fue normal en todo momento. Le piden alertar sobre lo que sienten los usuarios, avisar al ingeniero de guardia, evitar despertar a la gente por fallos puntuales y dar a los desarrolladores las herramientas para encontrar el código lento.
:::

## Alertas, uptime checks y diagnósticos
### Políticas de alerta

Una **política de alerta** vigila una condición y abre un **incidente** cuando se cumple. Una política tiene una o más **condiciones**, **canales de notificación** y una documentación opcional que indica al responsable qué hacer. Tipos de condición:

| Tipo | Se dispara cuando |
|---|---|
| Umbral de métrica | Una métrica supera o baja de un valor durante un tiempo |
| Ausencia de métrica | No llegan datos durante un tiempo |
| Previsión | Se prevé que una métrica cruce un umbral |
| Coincidencia en registros | Aparece una entrada de registro que coincide |
| Fallo de comprobación de disponibilidad | Fallan las sondas desde varias ubicaciones |
| PromQL | Una expresión PromQL es verdadera |

La **duración** (cuánto tiempo debe mantenerse la condición) evita el ruido de los fallos puntuales. Use una ventana deslizante y un percentil para la latencia, como el percentil 95 de la latencia de las peticiones por encima de 1,5 segundos durante 5 minutos. Los **canales de notificación** incluyen correo, SMS, notificaciones push al móvil, Slack, Pub/Sub, webhooks y PagerDuty. Las políticas pueden combinar condiciones con AND y OR, y pueden usar un **silenciado** para callar un mantenimiento planificado.

### Diseño de alertas

Alerte sobre **síntomas**: los errores que ven los usuarios y la latencia, en lugar de sobre cada causa. Una CPU al 90 por ciento puede ser normal. Las tasas altas de error y las respuestas lentas nunca lo son. Un **objetivo de nivel de servicio (SLO)** fija una meta, como que el 99,9 por ciento de las peticiones tengan éxito en 30 días. Cloud Monitoring admite la monitorización de SLO con alertas de **tasa de consumo** que se disparan cuando el presupuesto de errores se consume demasiado deprisa. Escriba en cada política la documentación con el enlace al panel y los primeros pasos de diagnóstico, para que el responsable actúe sobre la alerta.

### Comprobaciones de disponibilidad

Una **comprobación de disponibilidad** envía peticiones a un endpoint público desde varias regiones a intervalos regulares. Puede validar códigos de estado, contenido de la respuesta y la caducidad del certificado TLS. Las **comprobaciones privadas** llegan a recursos internos usando un directorio de servicios y una VPC. Un fallo de la comprobación desde más de una ubicación sugiere una caída real y no un problema de la sonda.

### Diagnóstico de aplicaciones

| Herramienta | Responde a |
|---|---|
| **Error Reporting** | Agrupa excepciones y trazas de pila, cuenta, muestra la primera y la última vez vistas, y notifica los errores nuevos |
| **Cloud Trace** | Dónde se va el tiempo de una petición a través de varios servicios (spans y latencia) |
| **Cloud Profiler** | Qué funciones usan CPU y memoria en producción, con poca sobrecarga |
| **Registros y Cloud Code** | Inspeccionar el código en ejecución mediante registros y herramientas del IDE, ya que Cloud Debugger ya no está disponible |
| **Gemini Cloud Assist** | Ayuda en lenguaje natural para investigar problemas y explicar registros y errores |

Trace funciona con la instrumentación de OpenTelemetry. Cloud Run, App Engine y GKE con las bibliotecas adecuadas emiten trazas. El muestreo mantiene bajo el coste.

## Convertir señales en incidentes accionables

Cree un canal de notificación y una política de alerta para la latencia del pago. Primero el canal:

```bash
gcloud beta monitoring channels create --display-name="On-call email" \
  --type=email --channel-labels=email_address=oncall@retail.example
gcloud beta monitoring channels list --format="table(displayName,name)"
```

Después la política desde un archivo. Avise cuando el percentil 95 de la latencia de las peticiones de Cloud Run supera 1500 ms durante cinco minutos:

```yaml
displayName: "checkout p95 latency high"
combiner: OR
conditions:
- displayName: "p95 latency over 1.5 s"
  conditionThreshold:
    filter: 'resource.type="cloud_run_revision" AND resource.labels.service_name="checkout" AND metric.type="run.googleapis.com/request_latencies"'
    aggregations:
    - alignmentPeriod: 60s
      perSeriesAligner: ALIGN_PERCENTILE_95
    comparison: COMPARISON_GT
    thresholdValue: 1500
    duration: 300s
notificationChannels:
- projects/ecom-web-prod-4821/notificationChannels/1234567890
documentation:
  content: "Open the checkout dashboard. Compare revisions. Roll back with gcloud run services update-traffic."
  mimeType: text/markdown
```

```bash
gcloud alpha monitoring policies create --policy-from-file=checkout-latency.yaml
```

Cree una comprobación de disponibilidad para el sitio público y una alerta que se dispare cuando falle desde dos ubicaciones:

```bash
gcloud monitoring uptime create shop-homepage --resource-type=uptime-url \
  --resource-labels=host=shop.retail.example,project_id=ecom-web-prod-4821 \
  --protocol=https --path=/healthz --period=1 --regions=europe,usa-oregon,asia-pacific
```

Use Error Reporting para ver un grupo de excepciones nuevo después de una publicación. Aparece automáticamente para los registros que contienen trazas de pila de lenguajes compatibles. En Cloud Trace, abra la lista de trazas, filtre por latencia superior a 1 segundo, abra una traza y lea la cascada de spans. Si un span `GET /inventory` tarda 1,4 segundos mientras los demás tardan milisegundos, la llamada a inventario es la causa. Active el perfilador en un servicio para ver un gráfico de llamas:

```bash
pip install google-cloud-profiler
# in application start-up code: googlecloudprofiler.start(service="checkout", service_version="1.5.0")
```

### De la alerta a la resolución

1. La alerta se dispara y el responsable abre el panel enlazado.
2. Compare las revisiones o versiones para ver si el cambio coincide con una publicación.
3. Revierta si es así (lección 3.1c). Investigue con trazas y registros.
4. Resuelve, y registra la causa y una acción de prevención.
5. Ajuste la política si fue ruidosa o llegó tarde.

### Ruido, responsabilidad y revisión

Una política de alerta es una promesa de que alguien actuará. Asigne a cada política un responsable, una gravedad y un enlace al runbook, y revise la lista cada trimestre. Elimine las políticas que nunca se disparan de forma útil, suba las duraciones de las que se disparan y se resuelven solas, y añada políticas para los incidentes que ocurrieron sin alerta. Cuente los avisos por turno de guardia, porque más de unos pocos por turno para la misma causa indican un problema de diseño y no de alertas.

Use **varias condiciones** para reducir los falsos positivos: por ejemplo, avisar solo si la tasa de errores supera el 2 por ciento Y el volumen de peticiones supera un mínimo, para que una noche tranquila con tres peticiones y un error no despierte a nadie. Use **límites de frecuencia de notificación** para evitar tormentas de mensajes, y la **agrupación de alertas** para que los incidentes relacionados sean un único hilo. Durante un trabajo planificado, cree un silenciado en las políticas afectadas en lugar de desactivarlas, para que las políticas vuelvan solas.

Para servicios internos sin URL pública, una comprobación de disponibilidad privada o un monitor sintético ejecutado desde un trabajo de Cloud Run puede probar el recorrido del usuario, incluidos el inicio de sesión y el pago. Las comprobaciones sintéticas detectan fallos que las métricas de componentes no ven, como una redirección de pago rota. Mantenga las comprobaciones pequeñas, use cuentas de prueba y avise solo después de dos fallos consecutivos desde ubicaciones distintas.

## Puntos críticos operativos

- **Alertar solo sobre métricas de infraestructura.** Los usuarios no sienten la CPU. Alerte sobre errores y latencia.
- **No tener duración.** Una sola petición lenta despierta a alguien por la noche.
- **Sin documentación en la política.** El responsable empieza desde cero.
- **Usar medias para la latencia.** Las medias ocultan las colas lentas. Use percentiles.
- **Un solo canal de notificación con una sola persona.** Use turnos rotativos y un segundo canal.
- **Alertar sobre todo.** El ruido enseña a la gente a ignorar las alertas.

:::warning Configure alertas para síntomas, no para picos transitorios ruidosos
Configure las políticas de alertas con una **ventana de duración** significativa, por ejemplo, una tasa de error superior al 2 % sostenida durante cinco minutos. Así, una sola sonda de estado perdida a las 03:00 no despierta al responsable de guardia. Añada un bloque de **documentación** conciso con enlaces directos al runbook y al panel pertinente.
:::

:::predict Un sitio externo de marketing devuelve HTTP `503` a usuarios de Europa, mientras las métricas internas de CPU de las VM se mantienen estables en el 5 %. ¿Qué herramienta de Cloud Monitoring detecta de inmediato el problema desde el exterior?
Configure una **comprobación de disponibilidad de Cloud Monitoring (Uptime Check)** que sondee el endpoint HTTPS público desde varias regiones globales y vincule una política de alertas a los fallos de esas comprobaciones.
:::

:::exam-lens Qué evalúa el examen
- Cree una política de alerta con la condición, la duración y el canal adecuados.
- Elija comprobaciones de disponibilidad, alertas de coincidencia en registros o alertas de métricas según el síntoma.
- Use Error Reporting, Trace y Profiler para la pregunta de diagnóstico correcta.
- Explique los SLO y las alertas de consumo del presupuesto de errores a nivel básico.
- Silencia los mantenimientos planificados con silenciados.
:::
