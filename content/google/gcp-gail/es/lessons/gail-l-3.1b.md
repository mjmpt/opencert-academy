---
id: gail-l-3.1b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.1
lang: es
title: Supervisar, evaluar y gestionar la IA generativa en producción
summary: Gestión de versiones y retiros de modelos, evaluaciones offline y online de agentes, seguimiento de la deriva de calidad y de los KPI,
  auditoría con Cloud Observability y escalado de RAG con Feature Store.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - retirement dates
  - recommended upgrades
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/agent-evaluation
  title: Agent evaluation
  checked: 2026-12-13
  expect:
  - Environment simulation
  - Multi-turn evaluation
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/evaluation/evaluate-online
  title: Continuous evaluation with online monitors
  checked: 2026-12-13
  expect:
  - quality drift
  - Online Monitors
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/optimize/observability/overview
  title: Observability overview
  checked: 2026-12-13
  expect:
  - Observability signals
  - dual-attribution logging
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
  title: Use Feature Store in RAG Engine
  checked: 2026-12-13
  expect:
  - FeatureOnlineStore
  - vector similarity search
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
Seis meses después de lanzar un agente de atención al cliente en Gemini Enterprise Agent Platform, una empresa de comercio electrónico detecta que bajan las tasas de resolución y suben las quejas de los clientes. Las normas de devolución cambiaron el mes pasado, el tráfico se ha desplazado hacia las transcripciones de voz desde el móvil y el equipo de ingeniería acaba de recibir un aviso de que la versión del modelo Gemini subyacente alcanzará su fecha de retiro el próximo trimestre. Los responsables de operaciones quieren un plan claro para seguir los indicadores clave de rendimiento (KPI), detectar automáticamente la deriva de calidad, actualizar las versiones del modelo sin romper los flujos de trabajo, auditar cada acción del agente desde el punto de vista de la seguridad y mantener rápida la recuperación de RAG a medida que crece el catálogo.
:::

## Lo que necesita saber

### Versiones de modelos, plazos de retiro y actualizaciones

Los modelos de IA generativa evolucionan con rapidez, así que los equipos de producción deben gestionar activamente el ciclo de vida de los modelos y no tratar un endpoint desplegado como permanente. En Gemini Enterprise Agent Platform, los modelos de disponibilidad general (GA) se agrupan en dos niveles de ciclo de vida:

- **Modelos estándar de 12 meses.** Están disponibles durante al menos 12 meses desde su lanzamiento inicial, con fechas de retiro publicadas que Google no adelantará.
- **Modelos de disponibilidad más corta.** Permanecen activos hasta que se publica un modelo sustituto y se anuncia una fecha de retiro, y ofrecen al menos 45 días para migrar una vez programado el retiro.

Cada versión de modelo que se retira indica un ID de modelo sustituto recomendado. Consulte la tabla del ciclo de vida para comprobar la variante y el sustituto exactos. Gemini 2.5 Pro, Flash y Flash-Lite se retiraron el 2026-10-20. Son ejemplos históricos, no destinos de migración actuales ni endpoints activos. Ante un retiro actual, actualice la configuración de la aplicación con el sustituto recomendado, ejecute pruebas de regresión para las funciones y los prompts críticos y despliegue mediante el pipeline de publicación habitual.

### Evaluación estructurada del agente antes y después del despliegue

Evaluar un agente exige comprobar tanto las respuestas finales como las llamadas intermedias a herramientas en conversaciones de varios turnos. El servicio de evaluación de IA generativa de Gemini Enterprise Agent Platform organiza la evaluación en cuatro fases:

1. **Diseño.** Defina casos de evaluación que especifiquen las tareas del agente, el contexto de la conversación y, opcionalmente, planes de simulación de usuario.
2. **Ejecución.** Ejecute inferencias contra el agente para generar trazas de conversación reales o simuladas.
3. **Puntuación.** Calcule las métricas con evaluadores automáticos. Las métricas basadas en referencia (como Exact Match) comparan las salidas con respuestas conocidas, mientras que las métricas sin referencia (como Helpfulness, Task Success y Safety) califican directamente las trazas de producción o simuladas.
4. **Refinamiento.** Analice los veredictos y los patrones de fallo, aplique optimización del prompt o correcciones de herramientas, y vuelva a probar.

Los equipos usan este marco tanto durante la iteración de desarrollo local como para evaluar agentes desplegados frente a trazas históricas o benchmarks sintéticos. Tres funciones aceleran la cobertura sin escribir pruebas a mano: la **generación de escenarios y la simulación de usuarios** para sintetizar diálogos de varios turnos, la **simulación del entorno** para inyectar datos de herramientas simulados, respuestas HTTP 503 simuladas y picos de latencia, y la **evaluación multiturno** mediante autoevaluadores que verifican el cumplimiento de instrucciones a lo largo de sesiones completas.

### Monitores online, deriva de calidad y KPI de producción

Superar las pruebas previas al lanzamiento no garantiza una calidad duradera. En producción, los agentes sufren **deriva de calidad**, una disminución observable del rendimiento a lo largo del tiempo, causada por cambios en el comportamiento de los usuarios, jerga nueva o cambios en las fuentes de datos externas.

Los **Online Monitors** detectan la deriva de forma continua mediante un bucle de evaluación programado, normalmente cada 10 minutos:

- **Consulta.** Muestrea trazas de conversación en vivo de Cloud Trace y Cloud Logging, usando filtros opcionales como la duración o el uso de tokens.
- **Evaluación.** Puntúa de forma asíncrona las trazas muestreadas con el servicio de evaluación de Gemini Enterprise Agent Platform, según métricas como la calidad de la respuesta, la seguridad y las tasas de alucinación.
- **Informe.** Escribe los veredictos en Cloud Logging y exporta las puntuaciones numéricas a los paneles de Cloud Monitoring.

Para controlar los costes de evaluación en aplicaciones de alto volumen, los administradores establecen un porcentaje de muestreo y un límite máximo de muestras por ejecución. Los Online Monitors dependen de spans y eventos de OpenTelemetry (`gen_ai.agent.name`, `gen_ai.conversation.id`, `gen_ai.input.messages`, `gen_ai.output.messages`, `gen_ai.system_instructions` y `gen_ai.tool.definitions`). Como `OnlineEvaluator` se ejecuta con una cuenta de servicio a nivel de proyecto (P4SA) que puede asociarse a los agentes del proyecto, los permisos de creación deben restringirse a administradores autorizados.

Seguir los KPI junto con las evaluaciones online convierte la calidad en un panel ejecutivo. Los equipos combinan los KPI de negocio (éxito de la tarea, tasa de contención, satisfacción del cliente) con los KPI técnicos expuestos en Cloud Observability: sesiones totales, turnos por sesión, tokens de entrada frente a tokens de salida, percentiles de latencia (p50, p95, p99), tasas de error y fallos de cuota.

### Observabilidad completa, auditoría y Feature Store

Cloud Observability unifica métricas, trazas distribuidas y logs de Agent Platform, Agent Gateway y Model Armor. En la pestaña Observability de un agente, los equipos revisan vistas específicas de Overview, Evaluation, Models (latencia por modelo, llamadas y errores de cuota), Tools (latencia por herramienta, número de llamadas y frecuencia de respuestas sin herramienta), Usage (CPU, memoria y tokens del contenedor) y Logs sin procesar, además de trazas paso a paso y mapas de dependencias de Topology.

| Capacidad | Finalidad principal | Señales o salidas clave | Cadencia de producción |
|---|---|---|---|
| Versiones de modelos y ciclo de vida | Planificar las migraciones antes del retiro de los endpoints | Fechas de publicación, fechas de retiro, ID de modelos sustitutos | Aviso mínimo de 45 días para los de disponibilidad corta; 12 meses o más en GA |
| Evaluación de agentes | Probar tareas de varios turnos, herramientas y resiliencia | Trazas, Exact Match, veredictos de Task Success y Safety | Iteración local y evaluación previa a la publicación o de trazas |
| Online Monitors | Detectar automáticamente la deriva de calidad en producción | Series temporales de alucinaciones, seguridad y calidad de respuesta | Bucle programado (normalmente cada 10 minutos) |
| Cloud Observability y auditoría | Seguir el estado, la latencia, los costes y las auditorías de seguridad | Latencia p50/p95/p99, tokens, logs con `is_agentic=true` | Aplicación en línea en el gateway; logs casi en tiempo real |
| Feature Store | Servir embeddings vectoriales de baja latencia para RAG | Búsqueda de similitud sobre `FeatureOnlineStore` respaldado por BigQuery | Recuperación online en tiempo real para RAG Engine |

Para la seguridad y el cumplimiento normativo, Gemini Enterprise Agent Platform registra el **registro de atribución dual** en Cloud Logging. Cuando un agente actúa en nombre de un usuario, los logs de auditoría y de ejecución capturan tanto la identidad SPIFFE del agente como la identidad humana que inicia la acción, etiquetadas con `is_agentic=true`. Los equipos pueden enviar los logs a buckets WORM (Write-Once-Read-Many) bloqueados y a prueba de manipulaciones, que conservan las entradas entre 1 y 3.650 días, o exportarlos a Google SecOps, Pub/Sub o BigQuery para el análisis SIEM. Los controles en línea de Agent Gateway y Model Armor interceptan de forma síncrona y en tiempo real las infracciones de política, mientras que **Agent Anomaly Detection** evalúa de forma asíncrona la telemetría de sesión para mostrar los hallazgos `AGENT_SESSION_ANOMALY` en Security Command Center. En un incidente activo, las actualizaciones de IAM y Unified Access Policy suelen aplicarse en unos 2 minutos, pero pueden tardar 7 minutos o más. Bloquean nuevas llamadas salientes, pero no necesariamente cierran los flujos ya establecidos. Para detener la ejecución de inmediato, elimine el runtime del agente o redirija el tráfico a una revisión conocida; aplique también una regla de denegación.

Una opción para la recuperación de baja latencia es **Feature Store**. Cuando se aprovisiona como `FeatureOnlineStore` con servicio online optimizado y se conecta a una tabla de BigQuery mediante un `FeatureView`, Feature Store actúa como base de datos vectorial gestionada para RAG Engine. Ejecuta búsquedas de similitud vectorial de baja latencia (búsqueda aproximada de vecinos más próximos con `DOT_PRODUCT_DISTANCE`) sobre grandes corpus de documentos, y admite VPC Service Controls y CMEK.

## Cómo funciona en la práctica

El equipo de operaciones de comercio electrónico pone en marcha un bucle de gobernanza semanal y automatizado para frenar la deriva y preparar la próxima actualización del modelo:

```text
1. Detección continua de deriva (monitores en línea + Cloud Observability)
   * Online Monitor se ejecuta cada 10 minutos en el 10% de las trazas activas (con límite por ejecución).
   * Rastrea KPI de seguridad, tasa de alucinaciones y éxito de tareas en Cloud Monitoring.
   * La vista Tools señala el aumento de latencia p95 en la herramienta de consulta de pedidos.

2. Escalado de recuperación (RAG Engine + Feature Store)
   * Los fragmentos y embeddings actualizados de la política de devoluciones se almacenan en BigQuery.
   * FeatureOnlineStore sirve búsqueda aproximada de vecino más cercano con baja latencia.

3. Actualización segura de versión de modelo (ciclo de vida del modelo + evaluación de agente)
   * El equipo actualiza la configuración de preparación del ID del modelo que se retira al reemplazo recomendado.
   * La evaluación del agente reproduce trazas de varios turnos y simula errores HTTP 503 de herramientas.
   * Tras superar los umbrales de calidad, seguridad y latencia, el tráfico pasa a la revisión nueva.

4. Rastro de auditoría de seguridad (Cloud Logging + Security Command Center)
   * Los registros de atribución doble (is_agentic=true) alimentan un bucket de auditoría WORM bloqueado y SIEM.
```

Combinar la puntuación online automatizada con la reproducción de trazas antes de cada actualización permite al equipo corregir la deriva de políticas, verificar los modelos sustitutos y demostrar el cumplimiento ante los auditores.

:::predict La puntuación de calidad semanal no cambia, pero las quejas del personal nocturno se duplicaron. ¿Qué comparación debe solicitar el responsable?
Separe los resultados por turno y tipo de solicitud. Compare los recuentos de quejas con el tráfico, muestree interacciones fallidas y compare las mismas tareas entre turnos. Una carga nocturna pequeña puede desaparecer en un promedio semanal.
:::

:::warning Errores comunes
- **Ignorar los avisos de retiro del modelo hasta que fallan los endpoints.** Esperar más allá de las fechas de retiro publicadas provoca errores repentinos en producción; registre pronto los ID de los modelos sustitutos y pruebe las actualizaciones en staging.
- **Evaluar solo las respuestas finales en lugar de las trazas completas del agente.** Un agente puede dar una respuesta plausible tras llamar a la herramienta equivocada o fallar en silencio; inspeccione las trazas de varios turnos y las métricas de llamadas a herramientas.
- **Activar los Online Monitors en el 100 % del tráfico sin límites.** La evaluación online sin límites dispara los costes de evaluación; configure porcentajes de muestreo, filtros de traza y un máximo de muestras por ejecución.
- **Olvidar los atributos de entorno de OpenTelemetry.** Los Online Monitors y los paneles de observabilidad quedan vacíos si los agentes no exportan los spans `gen_ai.*` y los detalles de los eventos de inferencia necesarios.
- **Confiar únicamente en la propagación de denegaciones de IAM durante una brecha activa.** Las actualizaciones de políticas pueden tardar varios minutos y no cierran los flujos ya establecidos. Elimine el runtime o redirija el tráfico, y aplique también la denegación para bloquear nuevas llamadas.
:::

:::exam-lens Enfoque del examen
- Sepa que Gemini Enterprise Agent Platform publica calendarios de ciclo de vida de los modelos GA e ID de modelos sustitutos, y que los equipos deben probar y migrar antes de las fechas de retiro.
- Comprenda las cuatro fases de la evaluación de agentes (Diseño, Ejecución, Puntuación, Refinamiento) y capacidades como la simulación de usuarios, la simulación del entorno (inyección de HTTP 503 o picos de latencia) y los autoevaluadores multiturno.
- Reconozca los Online Monitors como el mecanismo programado que detecta la deriva de calidad en producción, puntuando trazas muestreadas y exportando métricas a Cloud Monitoring.
- Relacione Cloud Observability con los KPI operativos (percentiles de latencia, uso de tokens, tasas de error, métricas por herramienta) y con el registro de auditoría de atribución dual (`is_agentic=true`).
- Identifique Feature Store como un almacén online gestionado y respaldado por BigQuery, que sirve búsquedas de similitud vectorial de baja latencia para RAG Engine a gran escala.
:::

## Resumen

- La gestión activa de versiones sigue las fechas de retiro de los modelos y valida los modelos sustitutos recomendados frente a pruebas críticas antes del cambio.
- La evaluación de agentes puntúa trazas de varios turnos con métricas basadas en referencia y sin referencia, junto con usuarios simulados y entornos de herramientas con fallos inyectados.
- Los Online Monitors muestrean trazas OpenTelemetry en vivo en un bucle recurrente para detectar la deriva de calidad e informar de los KPI a Cloud Logging y Cloud Monitoring.
- Cloud Observability, el registro de atribución dual, los buckets de auditoría bloqueados y la detección de anomalías de Security Command Center ofrecen visibilidad operativa y de seguridad de extremo a extremo.
- Feature Store impulsa la recuperación vectorial online de baja latencia para RAG Engine sobre embeddings gestionados por BigQuery.
