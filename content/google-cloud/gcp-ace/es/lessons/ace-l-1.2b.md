---
id: ace-l-1.2b
exam: gcp-ace
lang: es
title: "Presupuestos, alertas y exportación de facturación"
summary: "Cree presupuestos con umbrales de alerta, enrute las notificaciones y exporte los datos de facturación a BigQuery para analizarlos."
---

## Escenario

Un equipo de ciencia de datos ejecutó un trabajo largo de entrenamiento durante un fin de semana y nadie se dio cuenta hasta la factura mensual. Finanzas pide una alerta al 50, 90 y 100 por ciento de un importe mensual, un correo al responsable del equipo y una forma de ver el coste por servicio y etiqueta en un panel. Va a construir las tres cosas y además explicar lo que un presupuesto no hace.

## Lo que necesita saber
### Presupuestos

Un **presupuesto** controla el gasto frente a un importe que define para una cuenta de facturación, opcionalmente filtrado por proyectos, servicios, etiquetas o periodo de tiempo. El importe puede ser fijo o puede establecerse igual al **gasto del periodo anterior**. Asocia **reglas de umbral**: porcentajes del presupuesto, evaluados sobre el gasto real o previsto. Cuando se supera un umbral, Cloud Billing envía una notificación.

Un presupuesto de **solo alertas** registra el gasto y envía notificaciones; no detiene el uso ni la facturación. Google Cloud también ofrece **presupuestos con límite de gasto** para los servicios compatibles. Se configuran por separado y limitan el uso a nivel de proyecto, así que compruebe la compatibilidad actual antes de depender de ellos.

Para otras medidas de control, puede enrutar las notificaciones programáticas por Pub/Sub a su propia automatización. Por ejemplo, una función de Cloud Run puede desvincular la facturación de un proyecto que no sea de producción o escalar una carga de trabajo a cero. Esta respuesta separada puede tardar en ejecutarse y no garantiza un límite estricto. Desvincular la facturación también detiene los servicios en ejecución.

Los filtros del presupuesto permiten acotar: un presupuesto por entorno, por etiqueta de equipo o por producto. Los créditos se pueden incluir o excluir cuando se calcula el presupuesto, lo que cambia el comportamiento de las alertas, así que lea la opción al crear el presupuesto.

### Canales de notificación

- Las alertas por **correo** llegan por defecto a los administradores y usuarios de la cuenta de facturación, y puede añadir canales de notificación de Cloud Monitoring para llegar a otras personas.
- Las notificaciones de **Pub/Sub** envían un mensaje JSON según un calendario y cada vez que se supera un umbral. Son el bloque básico para la automatización.

### Exportación de facturación

La **exportación de Cloud Billing a BigQuery** escribe datos de coste detallados en un conjunto de datos que usted elige. Hay varios tipos de exportación: coste de uso estándar, coste de uso detallado (con datos a nivel de recurso) y datos de precios. Las exportaciones empiezan desde el momento en que las habilita y no se rellenan retroactivamente para periodos anteriores, por eso habilitarlas pronto es un hábito operativo. Con los datos en BigQuery puede consultar por proyecto, SKU, etiqueta y tiempo, y representarlos en Looker Studio.

El conjunto de datos de exportación está en un proyecto y una ubicación que elige. Elija una ubicación que cumpla la política de datos. El acceso a los datos necesita roles de BigQuery además de los roles de facturación.

### Control de costes más allá de los presupuestos

| Herramienta | Finalidad |
|---|---|
| Presupuesto de solo alertas | Notificar cuando el gasto real o previsto supera un umbral |
| Presupuesto con límite de gasto (solo servicios compatibles) | Limitar el uso en el proyecto cuando se alcanza el límite |
| Cuotas | Limitar la cantidad de un recurso que puede usar un proyecto |
| Recomendaciones (Recommender) | Sugerir VM inactivas, ajuste de tamaño y discos sin conectar |
| Descuentos por uso comprometido | Precio más bajo a cambio de un compromiso de uso |
| VM Spot | Cómputo más barato que puede interrumpirse |

Las cuotas limitan recursos concretos; los presupuestos con límite de gasto limitan el uso de servicios compatibles. Ninguno sustituye la supervisión y la revisión de costes.

## Cómo funciona en la práctica

Cree el presupuesto mensual con alertas de umbral para el proyecto de datos:

```bash
gcloud billing budgets create \
  --billing-account=0X0X0X-0X0X0X-0X0X0X \
  --display-name="data-science-monthly" \
  --budget-amount=2000USD \
  --filter-projects=projects/ecom-data-dev-4823 \
  --threshold-rule=percent=0.5 \
  --threshold-rule=percent=0.9 \
  --threshold-rule=percent=1.0 \
  --notifications-rule-pubsub-topic=projects/billing-ops/topics/budget-alerts
```

La marca `--notifications-rule-pubsub-topic` publica las alertas en Pub/Sub. El correo de la cuenta del presupuesto se envía igualmente, a menos que lo desactive.

Una pequeña función de Cloud Run puede suscribirse a ese tema y leer `costAmount` y `budgetAmount` del mensaje. Podría publicar en el chat al 90 por ciento y, solo para un proyecto de sandbox, desvincular la facturación al 100 por ciento:

```python
import base64, json
def on_budget(event, context):
    data = json.loads(base64.b64decode(event["data"]))
    if data["costAmount"] >= data["budgetAmount"]:
        print("Budget reached for", data["budgetDisplayName"])
```

Habilite la exportación en la consola: Facturación, Exportación de facturación, y después seleccione el conjunto de datos de BigQuery para el coste de uso estándar y el detallado. Luego consúltelo:

```sql
SELECT service.description AS service,
       (SELECT value FROM UNNEST(labels) WHERE key = 'team') AS team,
       ROUND(SUM(cost), 2) AS cost
FROM `billing-ops.billing_export.gcp_billing_export_v1_0X0X0X`
WHERE usage_start_time >= TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 30 DAY)
GROUP BY service, team
ORDER BY cost DESC;
```

Para el trabajo de entrenamiento del fin de semana, la solución preventiva es una cuota de GPU para el proyecto de datos y un umbral de gasto previsto, que avisa antes de que se gaste el dinero.

### Leer una notificación de presupuesto

El mensaje de Pub/Sub es un objeto JSON. Los campos que más usará son `budgetDisplayName`, `costAmount`, `budgetAmount`, `alertThresholdExceeded` (una fracción como 0.9) y `costIntervalStart`, que marca el inicio del periodo del presupuesto. Una función que solo actúa cuando `alertThresholdExceeded` es al menos 1.0 ignorará los avisos tempranos, lo que suele ser lo deseado para el paso automático, mientras que una notificación al chat puede saltar con cada mensaje. Como Pub/Sub entrega al menos una vez, haga que la función sea segura si se ejecuta dos veces: compruebe si el proyecto ya está desvinculado antes de volver a llamar a la API de facturación.

Planifique también el acceso a la exportación. Las personas que leen los datos de coste necesitan BigQuery Data Viewer sobre el conjunto de datos, y algunas podrían necesitar el rol de visor de facturación para ver los informes de la consola. Mantenga el conjunto de datos en un proyecto propio, para que un desarrollador con Editor en un proyecto de carga de trabajo no pueda leer ni alterar el registro financiero.

Un hábito de revisión de costes completa el cuadro. Una vez al mes, abra la página de Recommender para ver recursos inactivos, compare el coste por etiqueta con el presupuesto y decida si alguna cuota debe reducirse. Los equipos que hacen esto rara vez tienen una sorpresa en la factura, porque la alerta, la cuota y la revisión detectan cada una un tipo distinto de error.

## Errores comunes

- **Tratar un presupuesto de solo alertas como un límite de gasto.** Solo notifica. Use un presupuesto con límite de gasto para un servicio compatible o automatización cuidadosamente diseñada para otras respuestas.
- **Vigilar solo el gasto real.** Un umbral previsto da un aviso más temprano cuando la factura crece rápido.
- **Que el correo no llegue a nadie.** Los destinatarios por defecto son los administradores de facturación. Añada el canal del equipo o las alertas no llegarán al responsable.
- **Habilitar la exportación tarde.** Los datos empiezan desde el día en que la activas. No hay relleno retroactivo.
- **Desvincular la facturación en producción.** Un interruptor automático de emergencia sirve para sandboxes. En producción convierte un problema de costes en una caída del servicio.
- **No tener etiquetas en los recursos.** La exportación tiene una columna de etiquetas, pero está vacía si los equipos nunca las definen.

## Enfoque del examen

- Distinga los presupuestos de solo alertas de los presupuestos con límite de gasto, disponibles únicamente para servicios compatibles.
- Elija Pub/Sub cuando un presupuesto deba activar automatización.
- Elija la exportación de facturación a BigQuery para un análisis de costes detallado y consultable.
- Seleccione cuotas y Recommender para la prevención de costes y la limpieza.
- Sabe que las reglas de umbral pueden usar gasto real o previsto.

## Resumen

- Un presupuesto compara el gasto con un importe y notifica en los umbrales que defina.
- Por defecto es solo informativo; la automatización mediante Pub/Sub es lo que permite actuar sobre él.
- La exportación de facturación a BigQuery ofrece datos detallados y sensibles a las etiquetas desde el día en que se habilita.
- Las cuotas, las etiquetas y Recommender son los controles de coste prácticos que rodean a los presupuestos.
- Acote los presupuestos a proyectos o etiquetas para que el responsable correcto reciba la alerta.
- Pruebe la automatización en un proyecto de sandbox antes de confiar en ella.
