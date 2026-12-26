---
id: sap-l-5.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.3
lang: es
title: 'Diseño de soluciones de observabilidad y supervisión: métricas, logs, trazas y SLO'
summary: Los síntomas ganan a las constantes de infraestructura para buscar personas. Los logs deben sobrevivir a las instancias que los produjeron.
  Las trazas localizan la dependencia que las métricas solo sospechan. Los presupuestos de errores convierten la confiabilidad en gobernadora
  de liberaciones. Las señales de observabilidad son arquitectura tasada como cualquier carga.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/logs/WhatIsCloudWatchLogs.html
  title: What is CloudWatch Logs (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch logs
- url: https://docs.aws.amazon.com/xray/latest/devguide/aws-xray.html
  title: What is AWS X-Ray (AWS)
  checked: 2026-12-10
  expect:
  - x-ray
- url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-concepts.html
  title: CloudTrail concepts (AWS)
  checked: 2026-12-10
  expect:
  - management events
  - data events
- url: https://docs.aws.amazon.com/config/latest/developerguide/config-essentials.html
  title: AWS Config (AWS)
  checked: 2026-12-10
  expect:
  - aws config
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un servicio de pago falla lentamente durante cuarenta minutos mientras los paneles muestran servidores verdes. La CPU es normal, nadie rastrea qué dependencia trasera se ralentizó, los logs de aplicación residen en instancias que fueron sustituidas, y la primera señal del cliente es una publicación en redes sociales. Usted necesita un diseño de observabilidad entre métricas, logs y trazas con objetivos de nivel de servicio que digan a personas operadoras lo que realmente experimentan las usuarias.
:::

## Lo que necesita saber

### Métricas y alarmas ligadas a la experiencia de usuaria

Amazon CloudWatch recolecta métricas de servicios de AWS y aplicaciones, las guarda con niveles de retención, y alarma ante incumplimientos de umbral, detección de anomalías y condiciones compuestas. Las métricas de servicio como conteos de solicitudes del balanceador, tiempos de respuesta de destino y tasas 5XX describen el comportamiento de cara a usuarias mejor que la CPU del host. Las métricas personalizadas de aplicación y CloudWatch Embedded Metric Format permiten al código emitir señales de negocio como finalizaciones de pago y percentiles de latencia de pago al mismo sistema de alarmas. El diseño de alarmas sigue síntomas que las usuarias sienten: ratio de errores, percentiles de latencia y saturación del recurso limitante, con umbrales derivados de objetivos de nivel de servicio en lugar de números redondos.

El diseño de paneles refleja las preguntas que las personas operadoras hacen durante incidentes. Un panel de servicio muestra tasa de solicitudes, ratio de errores, percentiles de latencia, salud de dependencias posteriores y marcadores de despliegue en una vista. Los paneles de infraestructura como actividad de Auto Scaling y conexiones a bases de datos apoyan el diagnóstico tras dispararse alarmas de síntoma. Las alarmas compuestas suprimen tormentas de alarmas hijas cuando una condición padre conocida las explica. El enrutamiento de alarmas llega a la guardia responsable mediante SNS y herramientas de incidentes con enlaces a runbooks adjuntos, porque una alarma sin responsable ni runbook es una notificación a nadie.

### Logs que sobreviven a las instancias y responden preguntas

Los logs de aplicación enviados a CloudWatch Logs sobreviven a la sustitución de instancias y se agregan entre flotas para búsqueda. Los logs estructurados en JSON con identificadores de correlación, campos de servicio, versión e inquilino vuelven prácticas las consultas entre servicios. El diseño de ingesta de logs controla el coste mediante periodos de retención, filtros de métrica que extraen señales contables de eventos de log, y filtros de suscripción que transmiten eventos seleccionados al almacén analítico o herramientas de seguridad. El envío basado en agentes desde EC2 y locales, FireLens para contenedores, y patrones de entrega de logs Lambda cubren las fuentes principales. El registro de depuración de alto volumen se muestrea o controla por nivel, porque el coste de logs y el retardo de ingesta son resultados de arquitectura.

CloudTrail complementa los logs de aplicación registrando actividad de API para preguntas de seguridad y auditoría, mientras VPC Flow Logs registran conversaciones de red. Las tres clases de log responden preguntas distintas de incidente y pertenecen a niveles de retención ajustados a necesidades de investigación. Los datos sensibles en logs son un defecto de diseño a prevenir con disciplina de campos estructurados y enmascaramiento, porque los logs se copian ampliamente y se retienen largamente. Los filtros de métrica basados en logs pueden convertir una cadena concreta de error en una alarma cuando no existe métrica personalizada, lo que es un puente pragmático mientras se construye la instrumentación adecuada.

### Trazas distribuidas y mapas de servicio

AWS X-Ray recolecta trazas que muestran una ruta de solicitud entre servicios, con segmentos que muestran latencia posterior y errores por salto. El mapa de servicio visualiza dependencias y volumen de tráfico, lo que identifica la dependencia lenta del escenario más rápido que las métricas de host. Las reglas de muestreo equilibran exhaustividad de trazas frente a coste y sobrecarga, manteniendo trazas de cabeza para visibilidad amplia y muestreo de cola para errores y solicitudes lentas donde se admite. La instrumentación OpenTelemetry alimenta a proveedores y a X-Ray por igual, así que la inversión en trazas no queda ligada a un único backend. Los identificadores de trazas propagados en logs correlacionan una solicitud lenta entre logs, métricas y trazas de servicio durante la investigación.

Las trazas detectan modos de fallo que las métricas ocultan, como una dependencia lenta que consume pools de hilos mientras la CPU agregada permanece normal, y tormentas de reintentos entre dos servicios que inflan conteos sin errores. La detección de anomalías sobre latencia de trazas y patrones de error aflora rutas que se degradan antes de dispararse umbrales. El diseño registra tasas de muestreo por servicio, retención para trazas, y convenciones de identificadores de correlación como estándares de plataforma. La observabilidad se gobierna finalmente por objetivos de nivel de servicio y presupuestos de errores propiedad de los equipos de servicio, con paneles y alarmas generados desde definiciones SLO en lugar de ajustados a mano por incidente.

### SLO, presupuestos de errores y aprendizaje operativo

Un objetivo de nivel de servicio indica el objetivo de experiencia de usuaria, como 99,9 por ciento de pagos exitosos durante treinta días o latencia p95 por debajo de 400 ms. El complemento es el presupuesto de errores, la cantidad permitida de fallo que equilibra trabajo de confiabilidad frente a velocidad de funciones. Las alarmas de tasa de quema multiventana detectan consumo rápido de presupuesto durante incidentes y tendencias lentas de consumo antes de que falle el objetivo mensual. Los marcadores de despliegue y registros de cambio en paneles permiten a personas operadoras separar incidentes de cambio malo de incidentes de infraestructura en minutos. Las revisiones tras incidentes convierten huecos de alarma en backlog de instrumentación propiedad del equipo de servicio.

El coste de observabilidad se diseña como cualquier otro coste de carga. La resolución y retención de métricas, el volumen de ingesta de logs, el muestreo de trazas y la cardinalidad de métricas personalizadas llevan cada uno cargos que escalan con instrumentación descuidada. La disciplina de cardinalidad evita dimensiones de alta cardinalidad por usuaria o por pedido en métricas, reservando esos campos para logs y trazas. Los niveles de retención coinciden con ventanas de investigación para cada clase de señal. El examen espera que las respuestas de observabilidad combinen métricas y alarmas de CloudWatch, logs centralizados, trazado distribuido, alertas basadas en SLO y retención consciente del coste de señales en un modelo operativo, con responsables y runbooks adjuntos a cada alarma.

## Cómo funciona en la práctica

Instrumente el pago con métricas de síntoma, logs centrales estructurados y trazado X-Ray, luego alarme ante quema de SLO. El bloque de comandos crea una forma de alarma de latencia y enumera grupos de logs para el servicio.

```bash
aws cloudwatch put-metric-alarm --alarm-name checkout-p95-latency --namespace AWS/ApplicationELB --metric-name TargetResponseTime --statistic p95 --period 300 --threshold 0.4 --comparison-operator GreaterThanThreshold --evaluation-periods 2 --alarm-actions arn:aws:sns:us-east-1:111122223333:checkout-alerts --region us-east-1
aws logs describe-log-groups --log-group-name-prefix /checkout --region us-east-1
```

Paso 1: emita métricas de solicitudes, errores y latencia por servicio con dimensiones de versión de despliegue, y construya paneles indexados al SLO de pago en lugar de a la utilización de hosts.

Paso 2: envíe logs estructurados JSON a CloudWatch Logs con identificadores de correlación en cada registro, fije retención por clase de log, y cree filtros de métrica para las principales firmas de error de aplicación.

Paso 3: instrumente servicios con trazado X-Ray u OpenTelemetry, configure muestreo que retenga errores y trazas lentas, y propague identificadores de trazas en logs para correlación entre señales.

Paso 4: defina el SLO de pago y el presupuesto de errores, cree alarmas de tasa de quema multiventana enrutadas a la guardia responsable con enlaces a runbooks, y ensaye un game day de dependencia lenta para probar el tiempo de detección.

### Comparación

| Señal | Responde | Vigile el coste en |
| --- | --- | --- |
| Métricas y alarmas de CloudWatch | Si las usuarias tienen éxito y con qué rapidez | Cardinalidad y retención de métricas personalizadas |
| Logs centralizados | Qué ocurrió exactamente en esta solicitud | Volumen de ingesta y ventanas de retención |
| Trazas distribuidas | Qué salto consumió el tiempo | Tasa de muestreo en rutas de alto volumen |
| CloudTrail y flow logs | Quién llamó qué y adónde fluyó el tráfico | Ámbito de eventos de datos y volumen de consultas |
| Alarmas de tasa de quema SLO | Si gastamos el presupuesto de errores peligrosamente | Proliferación de paneles sin responsables |

:::predict La latencia de compra aumenta durante 40 minutos mientras el uso de CPU del servidor se mantiene normal, y las instancias reemplazadas ya no conservan los registros de aplicación pertinentes. ¿Qué debería usar el equipo de guardia para localizar el fallo visible para las personas usuarias?
Empiece por señales de síntomas, como la proporción de errores de compra y los percentiles de latencia; luego examine trazas para encontrar el salto posterior lento. Busque en registros estructurados centralizados por identificador de traza o correlación y compare las solicitudes afectadas con las marcas de despliegue. Que la CPU del equipo esté normal no descarta una dependencia bloqueada, la saturación del grupo de conexiones ni la amplificación de reintentos. Defina una alerta de consumo del SLO y conserve los registros más allá de la vida de las instancias para que las pruebas del incidente sigan disponibles. Asocie a la alerta la persona responsable del servicio y el manual operativo.
:::

```oca-lab
{
  "id": "sap-c03-checkout-observability-triage",
  "type": "branch",
  "title": "Siga el síntoma de compra a través de las señales",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La latencia de compra es elevada mientras la CPU del equipo permanece normal. ¿Qué pruebas debería revisar primero el equipo de guardia para localizar el fallo visible para las personas usuarias?",
      "choices": [
        {
          "label": "Compare las señales de latencia y tasa de errores de compra, y luego examine las trazas para encontrar el salto posterior lento.",
          "verdict": "best",
          "outcome": "La investigación parte de los síntomas de la clientela y sigue la solicitud hasta la dependencia que consume tiempo.",
          "explain": "Una CPU normal del equipo no descarta una dependencia lenta ni la saturación del grupo de conexiones. Las señales de latencia y errores vinculadas al SLO establecen el impacto, y las trazas identifican el salto lento.",
          "next": "second"
        },
        {
          "label": "Espere a que la CPU supere su umbral antes de abrir la telemetría de la aplicación.",
          "verdict": "avoid",
          "outcome": "El equipo de guardia podría pasar por alto un fallo que afecta a las personas usuarias pero no satura la CPU del equipo.",
          "explain": "La utilización de infraestructura aporta contexto de diagnóstico, pero no sustituye las señales de latencia y errores visibles para las personas usuarias. Siga la ruta de la solicitud afectada mientras persista el síntoma."
        }
      ]
    },
    "second": {
      "prompt": "Se reemplazaron las instancias afectadas y desaparecieron sus registros locales. ¿Cómo debería investigar el equipo las solicitudes que superaron el objetivo de latencia?",
      "choices": [
        {
          "label": "Reiniciar las instancias restantes y confiar en una nueva muestra de registros locales.",
          "verdict": "avoid",
          "outcome": "Las pruebas originales del incidente siguen sin estar disponibles y el reinicio puede borrar más contexto de diagnóstico.",
          "explain": "Los registros locales no sobreviven al reemplazo de forma fiable. Se deben conservar registros estructurados centralizados con identificadores de correlación para que el equipo encuentre los datos de las trazas lentas."
        },
        {
          "label": "Consulte los registros estructurados centralizados por identificador de traza o correlación y compare las solicitudes afectadas con las marcas de despliegue.",
          "verdict": "best",
          "outcome": "El equipo puede relacionar los detalles de solicitudes conservados con la dependencia lenta y cualquier cambio reciente.",
          "explain": "La conservación centralizada de registros mantiene las pruebas más allá de la vida de las instancias. Los identificadores de correlación vinculan los registros con las trazas, y las marcas de despliegue ayudan a distinguir un incidente causado por un cambio de un problema de dependencia."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Alarmar sobre CPU del host mientras las señales de cara a usuarias de error y latencia permanecen sin medir.
- Dejar logs de aplicación en instancias que Auto Scaling sustituye durante incidentes.
- Métricas personalizadas de alta cardinalidad por usuaria o pedido que explotan el coste sin dar visión.
- Trazar con muestreo completo en cada ruta sin atender volumen ni presupuesto.
- Crear alarmas sin responsable, runbook ni enrutamiento al equipo de servicio.
:::

:::exam-lens Enfoque del examen
- Alarme sobre métricas de síntoma de usuaria derivadas de SLO.
- Envíe logs estructurados centralmente con identificadores de correlación y niveles de retención.
- Trace solicitudes entre servicios para hallar el salto lento.
- Enrute cada alarma a una persona responsable con un enlace a runbook.
- Diseñe retención y cardinalidad de señales para coste además de visión.
:::

## Resumen

- Los síntomas ganan a las constantes de infraestructura para buscar personas.
- Los logs deben sobrevivir a las instancias que los produjeron.
- Las trazas localizan la dependencia que las métricas solo sospechan.
- Los presupuestos de errores convierten la confiabilidad en gobernadora de liberaciones.
- Las señales de observabilidad son arquitectura tasada como cualquier carga.
