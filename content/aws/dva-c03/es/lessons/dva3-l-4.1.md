---
id: dva3-l-4.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-4.1
lang: es
title: 'Análisis de causa raíz: CloudWatch Logs Insights, métricas y trazas de AWS X-Ray'
summary: 'Descubra por qué falla una aplicación: lea los errores de Lambda y de API Gateway, consulte registros con CloudWatch Logs Insights, siga las solicitudes con los mapas de servicio y las trazas de AWS X-Ray, e interprete los códigos de error HTTP y de servicio más comunes.'
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-enabling-xray.html
  title: "Set up AWS X-Ray with API Gateway REST APIs"
  checked: 2026-12-23
  expect: ["REST APIs", "active tracing"]
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/AnalyzingLogData.html
  title: Analyzing log data with CloudWatch Logs Insights
  checked: 2026-12-13
  expect:
  - logs insights
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/CWL_QuerySyntax.html
  title: CloudWatch Logs Insights query syntax
  checked: 2026-12-13
  expect:
  - filter
  - stats
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray?
  checked: 2026-12-13
  expect:
  - trace
  - segment
- url: https://docs.aws.amazon.com/xray/latest/devguide/xray-concepts.html
  title: AWS X-Ray concepts
  checked: 2026-12-13
  expect:
  - annotations
  - subsegment
- url: https://docs.aws.amazon.com/lambda/latest/dg/monitoring-cloudwatchlogs.html
  title: Sending Lambda function logs to CloudWatch Logs
  checked: 2026-12-13
  expect:
  - log group
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/api-gateway-request-throttling.html
  title: Throttle requests to your REST APIs (API Gateway)
  checked: 2026-12-13
  expect:
  - throttl
  - '429'
- url: https://docs.aws.amazon.com/aws-certification/latest/developer-associate-03/developer-associate-03-domain4.html
  title: 'Content Domain 4: Troubleshooting and Optimization (DVA-C03)'
  checked: 2026-12-13
  expect:
  - Use AWS AI tools to analyze errors and to generate troubleshooting suggestions
  - Interpret application metrics, logs, and traces
- url: https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/troubleshooting.html
  title: Troubleshooting CloudFormation
  checked: 2026-12-13
  expect:
  - stack events
  - failure event
- url: https://docs.aws.amazon.com/quick/latest/userguide/coding-agents.html
  title: Coding agents (AWS Quick)
  checked: 2026-12-13
  expect:
  - use Kiro to refactor a module
  - delegate tasks
- url: https://aws.amazon.com/documentation-overview/kiro/
  title: Kiro Documentation (AWS)
  checked: 2026-12-13
  expect:
  - generating code, tests
  - Spec-driven coding

---

:::brief Timeouts 504 intermitentes cruzan API Gateway, Lambda y DynamoDB
A las 09:40 la cola de soporte se llena de tickets de "el pago falló". El panel de API Gateway muestra errores 5xx que suben de casi cero al 8 por ciento, y la latencia p99 pasa de 300 ms a 6 segundos. Hoy no se ha desplegado nada. El desarrollador de guardia debe encontrar la causa antes de la llamada de incidencia de las 10:30: ¿es el código, una dependencia, una cuota o datos incorrectos? Esta lección recorre las pruebas que ofrece AWS y explica cómo leerlas con rapidez.
:::

## Correlacionar CloudWatch Logs Insights, métricas y trazas AWS X-Ray

### Partir del síntoma y después acotar

Un análisis de causa raíz va del síntoma que ve el usuario al componente que falló y, después, a la razón. En AWS, las principales fuentes de evidencia son:

- **Métricas de CloudWatch**: recuentos y duraciones por servicio (API Gateway `5XXError`, `4XXError`, `Latency`, `IntegrationLatency`; Lambda `Errors`, `Throttles`, `Duration`, `ConcurrentExecutions`; DynamoDB `ThrottledRequests`, `ConsumedReadCapacityUnits`; SQS `ApproximateAgeOfOldestMessage`).
- **Registros de CloudWatch Logs**: lo que escribieron el código y los servicios. Cada función de Lambda escribe en el grupo de registros `/aws/lambda/<function-name>`, con un flujo de registros por entorno de ejecución. Lambda añade las líneas `START`, `END` y `REPORT`; la línea `REPORT` muestra la duración, la duración facturada, la memoria usada y la duración de inicialización en los arranques en frío.
- **Trazas de AWS X-Ray**: el recorrido de una sola solicitud entre servicios, con los tiempos de cada segmento.
- **AWS CloudTrail**: quién cambió qué en la cuenta (un permiso eliminado, un ajuste modificado).

### Leer la latencia de API Gateway

`Latency` es el tiempo total que tarda API Gateway en responder. `IntegrationLatency` es el tiempo que se pasa en el backend (por ejemplo, Lambda). Si ambos suben a la vez, el backend va lento. Si solo sube `Latency`, revisa el propio API Gateway: authorizers, plantillas de mapeo, limitación de tasa. Las integraciones REST de API Gateway tienen un tiempo de espera máximo de integración (29 segundos por defecto), que el cliente ve como un 504.

### Códigos de error comunes y su significado habitual

| Código o error | Dónde | Causa habitual |
|---|---|---|
| 400 Bad Request | API Gateway, SDK | Entrada no válida, falló la validación de la solicitud |
| 403 Forbidden / AccessDenied | API Gateway, cualquier servicio | Falta un permiso de IAM, el authorizer denegó el acceso, política de recursos incorrecta, bloqueo de WAF |
| 404 Not Found | API Gateway | Ruta o etapa incorrectas, la API no se volvió a desplegar |
| 429 Too Many Requests | API Gateway | Limitación de tasa por cuenta, etapa, método o límites del plan de uso |
| 500 Internal Server Error | API Gateway con Lambda | Lambda devolvió un error no controlado o una respuesta de proxy mal formada |
| 502 Bad Gateway | API Gateway con proxy de Lambda | La respuesta de la función no tiene el formato esperado |
| 503 / 504 | API Gateway | Backend no disponible o tiempo de espera de la integración agotado |
| `ThrottlingException`, `ProvisionedThroughputExceededException` | Llamadas del SDK | Se superó la cuota del servicio o la capacidad de DynamoDB; reintenta con retroceso exponencial |
| `TooManyRequestsException` | Invocación de Lambda | Se alcanzó el límite de concurrencia |
| `Task timed out after N seconds` | Registros de Lambda | La función alcanzó su tiempo de espera, a menudo esperando a una dependencia lenta |

### CloudWatch Logs Insights

Logs Insights ejecuta consultas sobre uno o más grupos de registros en un intervalo de tiempo. Los comandos se encadenan con tuberías: `fields`, `filter`, `stats`, `sort`, `limit`, `parse`. Detecta automáticamente los campos de los registros JSON y, para Lambda, expone `@duration`, `@billedDuration`, `@maxMemoryUsed`, `@initDuration` y `@requestId` a partir de las líneas `REPORT`. Los registros JSON estructurados facilitan mucho las consultas frente al texto libre.

### AWS X-Ray

X-Ray recoge **trazas**. Una traza sigue una solicitud (identificada por un ID de traza que viaja en el encabezado `X-Amzn-Trace-Id`) y está formada por **segmentos** (uno por cada servicio que atendió la solicitud) y **subsegmentos** (llamadas a dependencias, como un `PutItem` de DynamoDB o una llamada HTTP a la API de un socio). Las **anotaciones** son pares clave-valor indexados por los que puede filtrar (por ejemplo, `customer_tier = "gold"`); los **metadatos** son datos adicionales que no se indexan. El **mapa de servicios** (trace map) dibuja cada servicio y la tasa de errores y latencia entre ellos, así que un nodo rojo señala la dependencia que falla. Las **reglas de muestreo** deciden cuántas solicitudes se trazan (por defecto, la primera solicitud de cada segundo y un porcentaje de las demás).

Para trazar Lambda, active el **rastreo activo** (active tracing) de la función; para una API REST de API Gateway, active el rastreo de X-Ray en la etapa. Las llamadas posteriores del SDK de AWS aparecen como subsegmentos cuando el SDK está instrumentado (SDK de X-Ray o AWS Distro for OpenTelemetry).

### Otras comprobaciones rápidas

- **Cambios recientes**: el historial de eventos de CloudTrail para `UpdateFunctionConfiguration`, `PutRolePolicy`, `UpdateTable` y similares.
- **Cuotas**: la consola de Service Quotas y la métrica `Throttles` de Lambda.
- **Colas de mensajes fallidos y destinos de error**: los mensajes que contienen muestran qué entradas fallaron.

### Evidencia del despliegue y asistencia de IA para solucionar problemas

Cuando falla una publicación, recopile primero la salida del servicio antes de cambiar el código. En CodeBuild, identifique la fase que falló y abra su registro de compilación y el informe de pruebas. En CodeDeploy, revise el estado del despliegue, el evento del ciclo de vida y los registros del agente o de la función asociados a ese evento. En una implementación de CloudFormation, lea los eventos de la pila para encontrar el primer recurso que falló y el motivo registrado. En ECS, compare los eventos del servicio con el motivo de detención de la tarea y el flujo de registros del contenedor. Conserve el identificador y la hora del despliegue para compararlos con la traza de la aplicación.

DVA-C03 incluye herramientas de IA de AWS que analizan errores y proponen pasos para solucionarlos. Un asistente puede resumir un fragmento de error o explicar una causa probable. Proporciónele solo el contexto mínimo aprobado y verifique la sugerencia con los registros, métricas, trazas y documentación del servicio. Reproduzca el problema o pruebe la solución propuesta en un entorno que no sea de producción. Una explicación generada orienta la investigación. La evidencia y un cambio controlado permiten establecer la causa raíz.

AWS Quick puede delegar en Kiro el análisis o la depuración del código. Comparta un fragmento de error depurado y la función pertinente; después verifique cada sugerencia con los registros, métricas, trazas y documentación del servicio de AWS.

```oca-walkthrough
{
  "id": "dva3-l-4-1-observability-flow",
  "mode": "flow",
  "platform": "CloudWatch and AWS X-Ray",
  "title": "Rastreo de una solicitud lenta a través de servicios AWS",
  "caption": "Los IDs de traza correlacionan registros, métricas y segmentos entre saltos distribuidos.",
  "trademark": "Diagrama ilustrativo basado en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {
      "id": "apigw",
      "label": "API Gateway",
      "sub": "Añade cabecera de traza"
    },
    {
      "id": "lambda",
      "label": "Lambda",
      "sub": "Segmento del handler"
    },
    {
      "id": "ddb",
      "label": "DynamoDB",
      "sub": "Latencia de subsegmento"
    },
    {
      "id": "xray",
      "label": "X-Ray & Logs",
      "sub": "Vista de causa raíz"
    }
  ],
  "steps": [
    {
      "label": "1. La traza inicia en el borde",
      "note": "API Gateway añade la cabecera de ID de traza al ingresar la solicitud.",
      "activeNodes": [
        "apigw"
      ]
    },
    {
      "label": "2. Lambda registra su segmento",
      "note": "El rastreo activo captura tiempo de inicialización y duración del handler.",
      "activeNodes": [
        "lambda"
      ]
    },
    {
      "label": "3. Capturar subsegmento posterior",
      "note": "El SDK instrumentado registra latencia y reintentos hacia DynamoDB.",
      "activeNodes": [
        "ddb"
      ]
    },
    {
      "label": "4. Correlacionar en X-Ray y Logs",
      "note": "Filtre trazas lentas y revise los registros estructurados con el mismo request ID.",
      "activeNodes": [
        "xray"
      ]
    }
  ]
}
```

## Aislar segmentos lentos posteriores frente a la ejecución propia

El desarrollador de guardia revisa las pruebas una por una.

**1. Métricas.** `IntegrationLatency` de API Gateway sube junto con `Latency`, así que el backend va lento. Los `Errors` de Lambda han subido, `Throttles` está a cero y `Duration` de la función de pago está cerca de su tiempo de espera de 6 segundos.

**2. Logs Insights** sobre `/aws/lambda/checkout` de la última hora:

```
fields @timestamp, @requestId, @message
| filter @message like /Task timed out/ or level = "ERROR"
| sort @timestamp desc
| limit 50
```

La mayoría de los errores son `Task timed out after 6.00 seconds`. Una segunda consulta compara las duraciones cada cinco minutos:

```
filter @type = "REPORT"
| stats avg(@duration), max(@duration), count(*) by bin(5m)
```

Las duraciones subieron bruscamente a las 09:38.

**3. X-Ray.** El mapa de servicios muestra la función de pago en amarillo y una arista roja hacia el endpoint HTTP externo `payments.partner.example`. Una traza de una solicitud fallida muestra un subsegmento de 5,8 segundos en la llamada al socio. Filtrar las trazas con la anotación `payment_provider = "partner-a"` confirma que todas las solicitudes lentas usan ese proveedor.

**4. Conclusión y acción.** La API del socio va lenta, la función espera hasta su propio tiempo de espera y API Gateway devuelve 5xx. El equipo reduce el tiempo de espera del cliente HTTP a 2 segundos con un reintento, devuelve una respuesta de "inténtelo de nuevo" en lugar de quedarse colgado y activa el proveedor de respaldo mediante un indicador de funcionalidad. La latencia baja en minutos. Tareas de seguimiento: una alarma sobre la latencia de las llamadas al socio y un circuit breaker.

En otro incidente, un pico de 429, el análisis empezaría por la configuración de limitación de tasa de API Gateway y por los planes de uso; un `ProvisionedThroughputExceededException` en los registros apuntaría a la capacidad de DynamoDB o a una clave de partición muy cargada (hot partition).

:::predict Una API muestra latencia p99 alta con p50 normal. ¿Qué herramienta revela qué llamada posterior se detuvo en solicitudes lentas?
El rastreo distribuido AWS X-Ray muestra latencia segmento por segmento entre API Gateway, Lambda y servicios AWS.
:::

:::warning Evitar adivinar la causa raíz usando solo una métrica promedio
- **Leer solo el mensaje de error del código.** "Timed out" es el síntoma; las trazas muestran qué llamada estaba esperando.
- **Subir el tiempo de espera de Lambda como solución.** Oculta la dependencia lenta y hace esperar más a los usuarios. Ponga los tiempos de espera del cliente por debajo del tiempo de espera de la función.
- **Registros de texto libre.** Son difíciles de consultar. Registre JSON con un ID de solicitud y campos clave.
- **Trazado desactivado en producción.** Active X-Ray con muestreo, para que existan trazas cuando empiece un incidente.
- **Confundir 403 y 429.** 403 son permisos o un authorizer; 429 es limitación de tasa.
- **Ignorar los cambios recientes de configuración.** Revisa CloudTrail aunque "no se haya desplegado nada".
:::

:::exam-lens Elegir consultas Logs Insights, métricas o X-Ray según el síntoma
- Lea las métricas y los registros de CloudWatch para localizar un componente que falla, incluidas las líneas `REPORT` de Lambda.
- Escriba consultas sencillas de Logs Insights con `filter`, `stats` y `bin`.
- Use los mapas de servicio, las trazas, los segmentos, los subsegmentos y las anotaciones de X-Ray para encontrar llamadas lentas o fallidas.
- Interprete los códigos de estado HTTP de API Gateway y las excepciones comunes del SDK.
- Distingue los problemas de limitación de tasa, de permisos, de tiempo de espera y de respuestas mal formadas.

Puntos clave:

- Trabaje del síntoma al componente y de ahí a la causa, usando métricas, registros, trazas y CloudTrail.
- `Latency` frente a `IntegrationLatency` de API Gateway indica si el backend va lento.
- Logs Insights consulta rápido los registros estructurados; los campos `REPORT` de Lambda muestran duración y memoria.
- Las trazas de X-Ray y el mapa de servicios muestran qué llamada posterior falla o espera.
- Corrija la causa (tiempos de espera, reintentos, capacidad, permisos), no solo el síntoma.
:::
