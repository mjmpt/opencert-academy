---
id: dva3-l-4.2
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.2
lang: es
title: 'Instrumentar el código para la observabilidad: registros estructurados, métricas personalizadas, trazas y alarmas'
summary: 'Añada observabilidad al código de la aplicación: registros en JSON, métricas personalizadas de CloudWatch con PutMetricData y el Embedded Metric Format, filtros de métricas, anotaciones y subsegmentos de X-Ray, y alarmas sobre lo que importa a los usuarios.'
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Embedded_Metric_Format.html
  title: Embedding metrics within logs (CloudWatch Embedded Metric Format)
  checked: 2026-12-13
  expect:
  - embedded metric format
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/publishingMetrics.html
  title: Publish custom metrics (CloudWatch)
  checked: 2026-12-13
  expect:
  - putmetricdata
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/cloudwatch_concepts.html
  title: Amazon CloudWatch concepts
  checked: 2026-12-13
  expect:
  - namespace
  - dimension
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/MonitoringLogData.html
  title: Creating metrics from log events using filters
  checked: 2026-12-13
  expect:
  - metric filter
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-api-segmentdocuments.html
  title: AWS X-Ray segment documents
  checked: 2026-12-13
  expect:
  - annotations
  - metadata
- url: https://docs.aws.amazon.com/lambda/latest/dg/python-logging.html
  title: Log and monitor Python Lambda functions
  checked: 2026-12-13
  expect:
  - json
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/AlarmThatSendsEmail.html
  title: Using Amazon CloudWatch alarms
  checked: 2026-12-13
  expect:
  - alarm
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Monitor workload health
  - liveness and readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-migration.html
  title: Migrating from X-Ray instrumentation to OpenTelemetry instrumentation
  checked: 2026-12-13
  expect:
  - maintenance mode
  - OpenTelemetry
- url: https://docs.aws.amazon.com/wellarchitected/latest/container-build-lens/operate.html
  title: Operate container workloads (AWS Well-Architected)
  checked: 2026-12-13
  expect:
  - liveness probes
  - readiness probes
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-sdk-daemon-timeline.html
  title: X-Ray SDK and Daemon Support timeline
  checked: 2026-12-13
  expect:
  - Maintenance mode
  - February 25th, 2026
---

:::brief Los registros de texto sin estructura retrasan el diagnóstico en un incidente
Tras el incidente de pagos del mes pasado, la revisión descubrió que el equipo veía los errores de Lambda pero no el impacto en el negocio: nadie sabía cuántos pedidos fallaban, qué proveedor de pago iba lento ni si los clientes gold se veían afectados. El punto de acción dice: "Instrumentar el servicio de pago. Emitir una métrica de pedidos realizados y otra de pedidos fallidos por proveedor, registrar JSON con un ID de solicitud, añadir anotaciones de traza para el proveedor y el nivel de cliente, y crear una alarma sobre la tasa de fallos." Esta lección muestra cómo escribir ese código y qué funciones de AWS usar.
:::

## Instrumentar registros estructurados, métricas personalizadas, trazas y alarmas

### Registros, métricas y trazas

- Los **registros** guardan eventos con detalle: qué le pasó a una solicitud.
- Las **métricas** son números a lo largo del tiempo: cuántos, qué rápido, qué tan llenos. Son baratas de almacenar y rápidas para generar alarmas.
- Las **trazas** muestran el recorrido y el tiempo de una solicitud entre servicios.

Una buena instrumentación emite los tres tipos con identificadores compartidos (ID de solicitud, ID de traza, ID de pedido), para que pueda pasar de una alarma a los registros y trazas que la explican.

### Registro estructurado

Escriba cada entrada de registro como un objeto JSON con claves coherentes: `level`, `message`, `request_id`, `order_id`, `provider`, `duration_ms`. Lambda admite un ajuste de **formato de registro JSON** que convierte en JSON las líneas de registro propias del runtime y permite fijar los **niveles de registro** de la aplicación y del sistema sin cambiar el código. Bibliotecas como Powertools for AWS Lambda (Python, TypeScript, Java, .NET) añaden el ID de solicitud y el indicador de arranque en frío a cada línea. Nunca registre secretos ni datos personales completos.

### Conceptos de métricas de CloudWatch

Una métrica vive en un **espacio de nombres** (namespace), por ejemplo `Checkout`, tiene un nombre (`OrdersFailed`) y hasta 30 **dimensiones** (pares nombre-valor como `Provider=partner-a`). Cada combinación única de dimensiones es una métrica distinta, así que no ponga valores de alta cardinalidad (ID de pedido, ID de usuario) en las dimensiones. Las métricas tienen una **resolución**: estándar (1 minuto) o de alta resolución (hasta 1 segundo). Las **estadísticas** (Sum, Average, Minimum, Maximum, SampleCount, percentiles como p99) resumen los puntos de datos de un periodo.

### Tres formas de publicar métricas personalizadas

| Método | Cómo | Ideal para | Cuidado con |
|---|---|---|---|
| API `PutMetricData` | Llamada del SDK desde el código | Contadores sencillos en aplicaciones de larga ejecución | Añade latencia y una llamada a la API por publicación; agrupa los valores |
| Embedded Metric Format (EMF) | Una línea JSON de registro con un bloque de metadatos `_aws` | Lambda y contenedores: métricas extraídas de los registros de forma asíncrona | Debe seguir el esquema de EMF exactamente |
| Filtro de métricas | Un patrón sobre un grupo de registros que cuenta las líneas que coinciden | Registros existentes, sin cambios en el código | Solo cuenta o toma valores de los registros; se aplica solo a eventos nuevos |

EMF es la respuesta habitual para Lambda: la función escribe una línea de registro, CloudWatch crea la métrica y no hay ninguna llamada síncrona a la API en la ruta de la solicitud.

### Instrumentación con X-Ray

Con el rastreo activo habilitado, Lambda crea el segmento de la función. En el código añade:

- **Subsegmentos** alrededor de las llamadas importantes (el SDK de X-Ray parchea automáticamente los clientes del SDK de AWS y HTTP, o puede abrir un subsegmento usted mismo).
- **Anotaciones**: pares clave-valor indexados (cadena, número, booleano) para filtrar trazas, como `provider` y `customer_tier`. X-Ray indexa hasta 50 anotaciones por traza.
- **Metadatos**: objetos adicionales de cualquier tipo, sin indexar, para detalles de depuración.

AWS Distro for OpenTelemetry (ADOT) es una vía alternativa de instrumentación que puede enviar trazas a X-Ray y métricas a CloudWatch.

### Alarmas

Una **alarma** de CloudWatch vigila una métrica o una expresión de **matemáticas de métricas** (por ejemplo, fallidos dividido entre totales) y cambia de estado entre `OK`, `ALARM` e `INSUFFICIENT_DATA`. Sus ajustes son: periodo, número de periodos de evaluación, puntos de datos para entrar en alarma (M de N), umbral y cómo tratar los datos ausentes. Las acciones envían una notificación de SNS, activan acciones de Auto Scaling o de EC2, o crean un OpsItem o un incidente. Las **alarmas compuestas** combinan alarmas con AND y OR para reducir el ruido. Alarme sobre los síntomas que sienten los usuarios (tasa de fallos, percentiles de latencia), no solo sobre la CPU.

### Comprobaciones de estado y dirección actual del rastreo

Un proceso activo y una aplicación lista son señales distintas. En Amazon EKS, una sonda de liveness puede detectar un proceso bloqueado que debe reiniciarse. Una sonda de readiness controla si un pod debe recibir tráfico mientras inicia o espera una dependencia. Una sonda de startup da tiempo a un contenedor de inicio lento antes de aplicar las comprobaciones de liveness. En ECS, las comprobaciones de estado del contenedor y del balanceador ayudan a determinar si una tarea puede atender solicitudes. Configure comprobaciones que prueben el comportamiento relevante de la aplicación y evite una comprobación de dependencia que marque todas las instancias como no saludables durante una interrupción breve de un servicio posterior.

AWS anunció que los SDK de X-Ray y el daemon entraron en modo de mantenimiento el 25 de febrero de 2026, con actualizaciones limitadas a correcciones de seguridad. AWS recomienda instrumentación de OpenTelemetry para aplicaciones nuevas y existentes. AWS Distro for OpenTelemetry puede exportar trazas a X-Ray. Al mantener código anterior, comprenda cómo el SDK y el daemon recopilan el contexto de la traza. Para instrumentación nueva o actualizaciones planificadas, use la guía actual de OpenTelemetry y compruebe qué colector y endpoint usa la carga de trabajo.

## Emitir logs JSON con request IDs y métricas CloudWatch EMF

El equipo instrumenta el manejador de pagos en Python:

```python
import json, time
from aws_xray_sdk.core import xray_recorder, patch_all

patch_all()  # traces boto3 and requests calls as subsegments

def emit_order_metric(provider, ok, duration_ms):
    print(json.dumps({
        "_aws": {
            "Timestamp": int(time.time() * 1000),
            "CloudWatchMetrics": [{
                "Namespace": "Checkout",
                "Dimensions": [["Provider"]],
                "Metrics": [
                    {"Name": "OrdersPlaced", "Unit": "Count"},
                    {"Name": "OrdersFailed", "Unit": "Count"},
                    {"Name": "PaymentLatency", "Unit": "Milliseconds"}
                ]
            }]
        },
        "Provider": provider,
        "OrdersPlaced": 1 if ok else 0,
        "OrdersFailed": 0 if ok else 1,
        "PaymentLatency": duration_ms
    }))

def handler(event, context):
    order = json.loads(event["body"])
    provider = choose_provider(order)
    xray_recorder.put_annotation("provider", provider)
    xray_recorder.put_annotation("customer_tier", order.get("tier", "standard"))
    start = time.time()
    ok = charge(order, provider)
    duration = int((time.time() - start) * 1000)
    emit_order_metric(provider, ok, duration)
    print(json.dumps({"level": "INFO", "message": "order processed",
                      "request_id": context.aws_request_id,
                      "order_id": order["id"], "provider": provider, "ok": ok}))
    return {"statusCode": 200 if ok else 502, "body": json.dumps({"ok": ok})}
```

`choose_provider` y `charge` son funciones propias de la aplicación. Observe que `Provider` es una dimensión (pocos valores), mientras que `order_id` aparece solo en la línea de registro.

Una alarma sobre la tasa de fallos con matemáticas de métricas:

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-failure-rate \
  --evaluation-periods 3 --datapoints-to-alarm 2 --threshold 5 \
  --comparison-operator GreaterThanThreshold --treat-missing-data notBreaching \
  --alarm-actions arn:aws:sns:eu-west-1:111122223333:oncall \
  --metrics '[
    {"Id":"f","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersFailed"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"p","MetricStat":{"Metric":{"Namespace":"Checkout","MetricName":"OrdersPlaced"},"Period":60,"Stat":"Sum"},"ReturnData":false},
    {"Id":"rate","Expression":"100*f/(f+p)","Label":"Failure %","ReturnData":true}
  ]'
```

Para la aplicación heredada, que no puede cambiarse, un filtro de métricas cuenta las líneas `"level":"ERROR"` de su grupo de registros y una alarma vigila ese recuento. Después, esa misma alarma se asocia al grupo de despliegue de CodeDeploy, de modo que una publicación que suba la tasa de fallos se revierte.

:::predict ¿Por qué emitir JSON en formato CloudWatch Embedded Metric Format (EMF) en vez de llamar PutMetricData síncronamente?
EMF extrae métricas personalizadas de forma asíncrona desde los logs estructurados sin añadir latencia ni throttling a la solicitud.
:::

:::warning Evitar registrar secretos, tokens o PII sin filtrar
- **Dimensiones de alta cardinalidad.** Cada ID de usuario se convierte en una métrica propia y la factura crece. Ponga los IDs en los registros y en las anotaciones de traza, no en las dimensiones.
- **`PutMetricData` en cada solicitud de Lambda.** Añade latencia y llamadas a la API. Use EMF.
- **Anotaciones frente a metadatos.** Solo las anotaciones se indexan para las expresiones de filtro. Ponga las claves que quiera buscar en las anotaciones.
- **Alarmas solo sobre métricas de infraestructura.** Los usuarios sienten los errores y la latencia. Alarme sobre tasas y percentiles.
- **Alarmas ruidosas basadas en un solo punto de datos.** Use M de N puntos de datos y alarmas compuestas.
- **Registrar secretos o números de tarjeta completos.** Enmascara antes de escribir y usa la protección de datos de los registros.
:::

:::exam-lens Preferir logs estructurados y EMF sobre bucles manuales de PutMetricData
- Elija entre `PutMetricData`, Embedded Metric Format y filtros de métricas.
- Conoce los espacios de nombres, las dimensiones, la resolución y las estadísticas, y evita las dimensiones de alta cardinalidad.
- Añada anotaciones, metadatos y subsegmentos de X-Ray, y sabe cuáles se pueden buscar.
- Escriba registros JSON estructurados con IDs de solicitud y configure los niveles de registro.
- Configure alarmas con matemáticas de métricas, puntos de datos para entrar en alarma, tratamiento de datos ausentes y acciones.

Puntos clave:

- Instrumente con registros, métricas y trazas vinculados por identificadores compartidos.
- Los registros JSON con un ID de solicitud facilitan las consultas y la correlación.
- EMF convierte una línea de registro en una métrica personalizada sin llamada a la API; los filtros de métricas funcionan con registros existentes.
- Las anotaciones de X-Ray se indexan para la búsqueda; los metadatos guardan detalles adicionales.
- Las alarmas sobre tasas que ven los usuarios, con ajustes de evaluación sensatos, detectan problemas y pueden revertir despliegues.
:::
