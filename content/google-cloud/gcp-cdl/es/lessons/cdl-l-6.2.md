---
id: cdl-l-6.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-6.2]
lang: es
title: "Operaciones modernas: observabilidad, confiabilidad, resiliencia, señales doradas y SRE"
summary: "Las herramientas de Google Cloud Observability, excelencia operacional, confiabilidad y alta disponibilidad, cómo diseñar infraestructura y procesos resilientes, las cuatro señales doradas y los SLI, SLO y SLA."
origin: ai-draft
sources:
  - url: https://cloud.google.com/stackdriver/docs
    title: "Google Cloud Observability documentation"
    checked: 2026-11-24
    expect: ["Observability"]
  - url: https://cloud.google.com/monitoring/docs/monitoring-overview
    title: "Cloud Monitoring overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Monitoring"]
  - url: https://cloud.google.com/logging/docs/overview
    title: "Cloud Logging overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Logging"]
  - url: https://cloud.google.com/trace/docs/overview
    title: "Cloud Trace overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://cloud.google.com/profiler/docs/about-profiler
    title: "About Cloud Profiler (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Cloud Profiler"]
  - url: https://cloud.google.com/stackdriver/docs/solutions/slo-monitoring
    title: "Concepts in service monitoring (Google Cloud Observability documentation)"
    checked: 2026-12-23
    expect: ["slo", "error budget"]
  - url: https://cloud.google.com/architecture/framework/reliability
    title: "Well-Architected Framework: Reliability pillar (Google Cloud)"
    checked: 2026-11-24
    expect: ["reliability"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Caída de cuarenta minutos en plena cena del sábado
Una aplicación de entrega de comida sufre una caída de 40 minutos durante el pico del sábado por la noche. El ingeniero de guardia pasó los primeros 25 minutos solo averiguando *qué* microservicio había fallado porque los registros estaban dispersos en VMs separadas sin tablero común. El vicepresidente de ingeniería exige tres mejoras: detectar fallos antes que los clientes, acordar objetivos medibles de confiabilidad y diseñar servicios donde una sola falla no detenga pedidos.
:::

## Google Cloud Observability y las cuatro señales doradas

| Herramienta de observabilidad | Pregunta que responde | Uso práctico durante incidentes |
|---|---|---|
| **Cloud Monitoring** | Está sano el servicio ahora? Hay que alertar? | Paneles, checks de uptime, **alertas SLO** |
| **Cloud Logging** | Qué ocurrió exactamente y cuándo? | Búsqueda centralizada de logs en todos los servicios |
| **Cloud Trace** | *Dónde* se oculta la latencia distribuida? | Detectar saltos lentos en APIs externas de pago |
| **Cloud Profiler** | Qué funciones consumen CPU o memoria? | Perfilado continuo de bajo impacto |
| **Error Reporting** | Qué excepciones son nuevas o están creciendo? | Agrupar trazas y alertar regresiones |

La práctica **SRE** vigila cuatro **señales doradas** en todo servicio orientado al usuario: **latencia** (duración de respuesta), **tráfico** (demanda entrante), **errores** (tasa de fallos HTTP 5xx o timeouts) y **saturación** (recursos cerca del límite). La resiliencia combina **redundancia**, **replicación**, **escalado automático** y **respaldos separados probados** (la replicación también copia errores o ransomware), junto con **runbooks** y **revisiones postincidente sin culpa**.

## DevOps, SRE, SLI, SLO, SLA y presupuesto de error

| Término | Significado sencillo | Audiencia | Ejemplo |
|---|---|---|---|
| **SLI** (indicador) | Medición cuantitativa de salud del servicio | Ingeniería | `%` de HTTP 2xx `< 500 ms` |
| **SLO** (objetivo) | Meta interna de confiabilidad en ventana móvil | Ingeniería y producto | 99,9 % de las solicitudes elegibles cumple el indicador en los últimos 30 días |
| **SLA** (acuerdo) | **Contrato externo** con créditos si se incumple | Clientes y legal | 99,5 % de las solicitudes elegibles cumple el mismo indicador durante 30 días |

Fijar el SLO por debajo del 100% define el **presupuesto de error**: mientras queda margen, los equipos publican funciones nuevas con agilidad; cuando una caída agota el presupuesto, se pausan lanzamientos arriesgados y se prioriza estabilidad.

Calcule el margen en la misma unidad del indicador. Un objetivo de disponibilidad medido por tiempo de 99,9 % admite unos 43 minutos de caída en 30 días. Si el indicador cuenta solicitudes, el margen es 0,1 % de las solicitudes elegibles. Durante el pico, un incidente breve puede afectar más pedidos que otro más largo de madrugada.

## Usar herramientas de observabilidad juntas durante incidentes en vivo

En una caída real, los ingenieros combinan las cinco herramientas de **Google Cloud Observability** en secuencia:

1. **Cloud Monitoring** dispara la alerta inicial cuando una **señal dorada** o tasa de consumo **SLO** cruza el umbral, confirmando impacto real al usuario y llamando al ingeniero de guardia.
2. **Error Reporting** agrupa miles de trazas idénticas de inmediato, mostrando si una nueva excepción surgió tras el último despliegue.
3. **Cloud Trace** mapea tiempos distribuidos entre microservicios, bases y APIs externas para aislar *qué salto exacto* agregó segundos de latencia.
4. **Cloud Logging** entrega eventos estructurados, IDs de solicitud y contexto de auditoría IAM para confirmar la causa raíz desde una sola consola.
5. **Cloud Profiler** muestrea CPU y memoria continuamente con bajo impacto para localizar bucles costosos o fugas durante picos.

## Resiliencia técnica, procesos operativos y cultura sin culpa

La redundancia técnica absorbe fallos de hardware: desplegar servicios sin estado en **múltiples zonas**, replicar bases entre **zonas o regiones** y combinar **Cloud Load Balancing con autoescalado** soporta ráfagas repentinas. Aun así, **la replicación jamás sustituye respaldos**: si ocurre un `DROP TABLE` accidental o ransomware, las réplicas copian el error al instante. Mantenga respaldos automáticos separados y pruebe restauraciones cada mes.

Acompañe la arquitectura con **procesos sólidos**: **runbooks** concisos enlazados a cada alerta, rotaciones sostenibles de guardia, despliegues graduales (canary o blue-green) y **revisiones postincidente sin culpa** enfocadas en mejorar sistemas en lugar de señalar personas. Un **tablero compartido de confiabilidad** visible para ingeniería, producto y ejecutivos muestra tendencias SLI, presupuesto de error restante y acciones de mejora abiertas. Junto con simulacros trimestrales de failover, convierte la **excelencia operacional** en ventaja competitiva duradera.

## Equilibrar velocidad de cambio y confiabilidad con acuerdos claros

Los equipos modernos no eligen entre *innovar rápido* o *mantener el servicio estable*; usan **SLIs**, **SLOs** y **presupuestos de error** para gestionar ambos objetivos objetivamente. Antes de exigir disponibilidad de cinco nueves para un portal interno, pregunte cuál es el costo real de cada minuto de inactividad y compare esa cifra con el gasto extra de replicación multirregión y guardias 24x7. Un SLO realista alineado al impacto de negocio evita sobreingeniería costosa y elimina fricción innecesaria entre desarrollo, operaciones y producto.

Por último, documente runbooks breves y actualizados tras cada incidente, automatice verificaciones sintéticas de disponibilidad en **Cloud Monitoring** y valide que los **respaldos** se restauren limpiamente dentro de entornos aislados cada mes para proteger al negocio frente a errores humanos, corrupción lógica o ataques de ransomware.

Asegúrese además de capacitar a nuevos ingenieros en la lectura de **Cloud Monitoring**, **Cloud Logging**, **Cloud Trace**, **Cloud Profiler** y **Error Reporting** durante su primera semana. Cuando todo el equipo comparte el mismo lenguaje de señales doradas y presupuestos de error, las decisiones durante emergencias se vuelven más rápidas, tranquilas y consistentes.

## Reconstrucción de observabilidad para `order-api`

```text
Servicio: order-api
  SLI:  Solicitudes de pedido aptas que devuelven HTTP 2xx en < 500 ms / todas las solicitudes de pedido aptas
  SLO:  Al menos el 99.9% cumple ese indicador durante los últimos 30 días
  SLA:  Al menos el 99.5% cumple el mismo indicador durante 30 días

Alertas de señales doradas (Cloud Monitoring):
  Latencia    p95 > 800 ms durante 5 min     -> avisar al ingeniero de guardia
  Errores     5xx > 1% durante 5 min         -> avisar al ingeniero de guardia
  Tráfico     caída > 50% frente a la semana pasada -> avisar al ingeniero de guardia (posible interrupción aguas arriba)
  Saturación  CPU > 85% o cola profunda      -> ticket para revisar el escalado

Resiliencia:
  Implementación balanceada en 3 zonas con escalado automático; base de datos en espera + copias de seguridad diarias probadas
  Revisión del incidente sin buscar culpables dentro de las 48 horas de cada alerta
```

Un mes después aumenta la latencia de pago. **Cloud Trace** señala al proveedor lento y la persona de guardia cambia al proveedor de respaldo. El incidente dura ocho minutos y añade 800 pedidos lentos o fallidos. En la ventana de 30 días hay dos millones de solicitudes elegibles. El SLO del 99,9 % permite que 2.000 incumplan el indicador. Ya había 1.000, de modo que quedan 200 de margen. Registre tanto la duración del incidente como los pedidos afectados. Este presupuesto se calcula con el número de solicitudes.

:::predict Un dueño de producto pide fijar el SLO interno en 100.0% y empatar el SLA externo al mismo número. Por qué lo evitan los equipos SRE?
**El 100% de confiabilidad es irreal y paraliza las entregas**, porque todo cambio conlleva riesgo. Mantener el **SLA más holgado que el SLO interno** ofrece margen de alerta temprana para corregir fallos antes de pagar penalidades contractuales.
:::

:::warning Las alertas ruidosas ocultan caídas reales del cliente
Alerte a guardia únicamente sobre **señales doradas con impacto real y consumo de SLO**, nunca por picos menores de CPU en segundo plano. Y pruebe **restauraciones mensuales** de sus respaldos.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-6.2
Distinga las cinco herramientas de **Google Cloud Observability** (**Monitoring, Logging, Trace, Profiler, Error Reporting**), nombre las **cuatro señales doradas** (**latencia, tráfico, errores, saturación**), contraste **SLI, SLO y SLA** y explique cómo el **presupuesto de error** equilibra velocidad y confiabilidad.
:::
