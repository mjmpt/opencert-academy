---
id: cdl-l-6.2
exam: gcp-cdl
lang: es
title: "Operaciones modernas: observabilidad, confiabilidad, resiliencia, señales doradas y SRE"
summary: "Las herramientas de Google Cloud Observability, la excelencia operativa, la confiabilidad y la alta disponibilidad, cómo diseñar infraestructura y procesos resilientes, las cuatro señales doradas, y los SLI, SLO y SLA."
---

## Escenario

Una app de reparto de comida se cae durante 40 minutos un sábado por la noche, su hora de mayor uso. Los clientes se quejan en las redes sociales. El ingeniero de guardia pasó los primeros 25 minutos solo buscando qué servicio había fallado, porque los registros estaban en servidores separados y nadie tenía un dashboard. En la revisión posterior al incidente, el VP de ingeniería escribe tres acciones: "Ver los problemas antes que los clientes. Acordar qué tan confiables debemos ser. Diseñar para que una falla no detenga los pedidos."

## Lo que necesita saber
### Google Cloud Observability

**Google Cloud Observability** (antes llamada operations suite) es el conjunto de herramientas para vigilar y entender los sistemas que se ejecutan en Google Cloud y en otros lugares:

- **Cloud Monitoring**: reúne métricas, muestra dashboards y envía alertas cuando se cumple una condición, como una tasa de errores superior al 2% durante cinco minutos. También admite verificaciones de disponibilidad (uptime checks) y monitoreo de servicios con SLO.
- **Cloud Logging**: reúne, guarda, busca y analiza en un solo lugar los registros de los servicios de Google Cloud y de las aplicaciones.
- **Cloud Trace**: sigue las solicitudes a través de los servicios y muestra dónde se va el tiempo, para que pueda encontrar cuellos de botella de latencia.
- **Cloud Profiler**: muestrea de forma continua el uso de CPU y memoria de las aplicaciones en ejecución con poca sobrecarga, y muestra qué código usa más recursos.
- **Error Reporting**: agrupa los errores y fallos de las aplicaciones, los cuenta y avisa al equipo cuando aparecen errores nuevos.

| Herramienta | Pregunta que responde |
|---|---|
| Cloud Monitoring | ¿El sistema está sano ahora mismo? ¿Hay que llamar a alguien? |
| Cloud Logging | ¿Qué pasó exactamente y cuándo? |
| Cloud Trace | ¿Dónde está lenta la solicitud? |
| Cloud Profiler | ¿Qué código usa más CPU o memoria? |
| Error Reporting | ¿Qué errores son nuevos o están creciendo? |

Modernizar las operaciones significa pasar de revisar servidores individuales a mano a una observabilidad central y automatizada.

### Términos básicos de operaciones

- **Excelencia operativa**: ejecutar y mejorar los sistemas de forma eficiente, con automatización, procesos claros y aprendizaje de los incidentes.
- **Confiabilidad**: la capacidad de un sistema de cumplir su función de manera constante, como esperan los usuarios.
- **Alta disponibilidad**: diseñar un sistema para que siga accesible con un tiempo de inactividad mínimo, normalmente eliminando los puntos únicos de falla.

### Diseñar infraestructura y procesos resilientes

- **Redundancia**: duplicar los componentes críticos, como ejecutar instancias en varias zonas, para que una falla quede cubierta.
- **Replicación**: mantener copias de los datos en más de un lugar, como una réplica de la base de datos en otra zona o región.
- **Infraestructura escalable**: autoescalado y balanceo de carga para que el sistema soporte los picos en lugar de caerse.
- **Copias de seguridad**: copias periódicas y probadas de los datos, guardadas por separado, para recuperarte de borrados, corrupción o ransomware. La replicación sola también copia los errores.

Los procesos importan tanto como la infraestructura: runbooks, rotaciones de guardia, revisiones de incidentes sin culpables y práctica de la recuperación.

### Medir el rendimiento y la confiabilidad: las cuatro señales doradas

La práctica de SRE de Google recomienda cuatro señales para cualquier servicio que usen los usuarios:

- **Latencia**: cuánto tardan las solicitudes. Siga por separado las solicitudes exitosas lentas y los errores lentos.
- **Tráfico**: cuánta demanda recibe el sistema, como solicitudes por segundo.
- **Errores**: la tasa de solicitudes fallidas.
- **Saturación**: qué tan lleno está el sistema, como CPU, memoria o profundidad de cola cerca de su límite.

Si solo puede vigilar cuatro cosas, vigila estas.

### DevOps y Site Reliability Engineering

**DevOps** es una cultura y un conjunto de prácticas que une el desarrollo y las operaciones para entregar cambios rápido y de forma confiable. **Site Reliability Engineering (SRE)** es la forma en que Google opera la producción: aplica ingeniería de software a los problemas de operación y usa objetivos de confiabilidad medibles.

- **Indicador de nivel de servicio (SLI)**: una medición del rendimiento, como el porcentaje de solicitudes de pedido que se completan con éxito en menos de 500 ms.
- **Objetivo de nivel de servicio (SLO)**: la meta para un SLI en un periodo, como 99.9% de solicitudes buenas en 30 días. Un SLO útil está por debajo del 100%, porque la diferencia define el **presupuesto de errores**: la cantidad de falta de confiabilidad que usted acepta. Mientras quede presupuesto, los equipos publican funciones; cuando se acaba, se concentran en la confiabilidad.
- **Acuerdo de nivel de servicio (SLA)**: un contrato con los clientes que indica el nivel de servicio prometido y las consecuencias, como créditos, si no se cumple. Los SLA suelen ser más holgados que los SLO internos, para que el equipo reciba una advertencia antes de romper una promesa.

| Término | Qué es | Público |
|---|---|---|
| SLI | El valor medido | Ingeniería |
| SLO | La meta interna | Ingeniería y producto |
| SLA | La promesa contractual con consecuencias | Clientes y área legal |

## Cómo funciona en la práctica

El equipo de ingeniería escribe su nuevo plan de confiabilidad.

```text
Service: order-api
SLI   good requests = HTTP 2xx and latency < 500 ms
SLO   99.9% good over rolling 30 days  (error budget = 0.1%, about 43 min)
SLA   99.5% monthly to restaurant partners, with service credits
Golden signal alerts (Cloud Monitoring)
  latency  p95 > 800 ms for 5 min      -> page on-call
  errors   5xx rate > 1% for 5 min      -> page on-call
  traffic  drop > 50% vs last week      -> page (possible outage upstream)
  saturation  CPU > 85% or queue depth high -> ticket, scale review
Tools
  logs from all services in Cloud Logging, saved queries per service
  Cloud Trace on checkout path; Error Reporting notifies on new errors
  Cloud Profiler on order-api to find hot code paths
Resilience
  order-api in 3 zones behind a load balancer, autoscaling on
  database with a standby in another zone; daily backups, restore tested monthly
Process
  blameless review within 48 h of any page; runbook per alert
```

### El siguiente incidente

Un mes después, sube la latencia en el paso de pago. Una alerta llama al ingeniero de guardia en menos de cinco minutos. Cloud Trace muestra que la demora está en una llamada a un proveedor de pagos externo. El equipo cambia a un proveedor de respaldo siguiendo el runbook. Impacto total para los clientes: ocho minutos, dentro del presupuesto de errores.

### Usar el presupuesto de errores

La caída de 40 minutos había consumido la mayor parte del presupuesto del mes, así que el equipo dedicó el siguiente sprint a trabajo de confiabilidad. Cuando el presupuesto se recupera, vuelve el trabajo en funciones. El SLO convierte "¿qué tan confiable es suficiente?" en un número que todos acordaron.

## Errores comunes

- **Apuntar a una confiabilidad del 100%.** Es irreal y bloquea los cambios; defina un SLO por debajo del 100% con un presupuesto de errores.
- **Confundir SLO y SLA.** El SLO es la meta interna; el SLA es el contrato con consecuencias.
- **Tratar la replicación como copia de seguridad.** Las réplicas copian los borrados y la corrupción; guarde copias de seguridad separadas.
- **Alertar sobre todo.** Demasiadas alertas esconden los problemas reales; alerta sobre las señales doradas y los SLO.
- **Registros en servidores individuales.** Centralice los registros para poder buscarlos durante un incidente.
- **Omitir las pruebas de restauración.** Una copia de seguridad que nunca se restauró puede no funcionar.

## Enfoque del examen

- Describa Google Cloud Observability: Cloud Monitoring, Cloud Logging, Cloud Trace, Cloud Profiler y Error Reporting.
- Defina excelencia operativa, confiabilidad y alta disponibilidad.
- Reconoce el diseño resiliente: redundancia, replicación, infraestructura escalable y copias de seguridad.
- Nombre las cuatro señales doradas: latencia, tráfico, errores, saturación.
- Distingue SLI, SLO y SLA, y explica el presupuesto de errores.

## Resumen

- Las herramientas de observabilidad muestran salud, registros, trazas, perfiles y errores en un solo lugar.
- La confiabilidad y la alta disponibilidad vienen de eliminar los puntos únicos de falla.
- La resiliencia usa redundancia, replicación, autoescalado y copias de seguridad probadas.
- Las señales doradas son latencia, tráfico, errores y saturación.
- Los SLI miden, los SLO fijan metas, los SLA prometen a los clientes.
- Los presupuestos de errores equilibran la velocidad de las funciones con la confiabilidad.
