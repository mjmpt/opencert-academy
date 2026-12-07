---
id: gail-l-3.1b
exam: gcp-gail
lang: es
title: "Supervisar, evaluar y gestionar la IA generativa en producción"
summary: "Gestión de versiones y retiros de modelos, evaluaciones offline y online de agentes, seguimiento de la deriva de calidad y de los KPI, auditoría con Cloud Observability y escalado de RAG con Feature Store."
---

## Escenario

Seis meses después de lanzar un agente de atención al cliente en Gemini Enterprise Agent Platform, una empresa de comercio electrónico detecta que bajan las tasas de resolución y suben las quejas de los clientes. Las normas de devolución cambiaron el mes pasado, el tráfico se ha desplazado hacia las transcripciones de voz desde el móvil y el equipo de ingeniería acaba de recibir un aviso de que la versión del modelo Gemini subyacente alcanzará su fecha de retiro el próximo trimestre. Los responsables de operaciones quieren un plan claro para seguir los indicadores clave de rendimiento (KPI), detectar automáticamente la deriva de calidad, actualizar las versiones del modelo sin romper los flujos de trabajo, auditar cada acción del agente desde el punto de vista de la seguridad y mantener rápida la recuperación de RAG a medida que crece el catálogo.

## Lo que necesita saber

### Versiones de modelos, plazos de retiro y actualizaciones

Los modelos de IA generativa evolucionan con rapidez, así que los equipos de producción deben gestionar activamente el ciclo de vida de los modelos y no tratar un endpoint desplegado como permanente. En Gemini Enterprise Agent Platform, los modelos de disponibilidad general (GA) se agrupan en dos niveles de ciclo de vida:

- **Modelos estándar de 12 meses.** Están disponibles durante al menos 12 meses desde su lanzamiento inicial, con fechas de retiro fijas que no se adelantarán respecto de las publicadas.
- **Modelos de disponibilidad más corta.** Permanecen activos hasta que se publica un modelo sustituto y se anuncia una fecha de retiro, y ofrecen al menos 45 días para migrar una vez programado el retiro.

Cada versión de modelo que se retira indica un ID de modelo sustituto recomendado (por ejemplo, al migrar desde `gemini-2.5-pro`, que se retira, a `gemini-3.8-flash` o `gemini-3.5-flash`). Al migrar, los equipos deben actualizar las configuraciones de la aplicación para apuntar a las actualizaciones recomendadas, ejecutar pruebas de regresión en todas las funcionalidades y prompts críticos para la misión y desplegar mediante los pipelines de publicación habituales. Tratar las migraciones de versiones como operaciones rutinarias evita caídas repentinas de producción cuando se retiran los endpoints antiguos.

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

### Observabilidad completa, auditoría y Agent Platform Feature Store

Cloud Observability unifica métricas, trazas distribuidas y logs de Agent Platform, Agent Gateway y Model Armor. En la pestaña Observability de un agente, los equipos revisan vistas específicas de Overview, Evaluation, Models (latencia por modelo, llamadas y errores de cuota), Tools (latencia por herramienta, número de llamadas y frecuencia de respuestas sin herramienta), Usage (CPU, memoria y tokens del contenedor) y Logs sin procesar, además de trazas paso a paso y mapas de dependencias de Topology.

| Capacidad | Finalidad principal | Señales o salidas clave | Cadencia de producción |
|---|---|---|---|
| Versiones de modelos y ciclo de vida | Planificar las migraciones antes del retiro de los endpoints | Fechas de publicación, fechas de retiro, ID de modelos sustitutos | Aviso mínimo de 45 días para los de disponibilidad corta; 12 meses o más en GA |
| Evaluación de agentes | Probar tareas de varios turnos, herramientas y resiliencia | Trazas, Exact Match, veredictos de Task Success y Safety | Iteración local y evaluación previa a la publicación o de trazas |
| Online Monitors | Detectar automáticamente la deriva de calidad en producción | Series temporales de alucinaciones, seguridad y calidad de respuesta | Bucle programado (normalmente cada 10 minutos) |
| Cloud Observability y auditoría | Seguir el estado, la latencia, los costes y las auditorías de seguridad | Latencia p50/p95/p99, tokens, logs con `is_agentic=true` | Aplicación en línea en el gateway; logs casi en tiempo real |
| Agent Platform Feature Store | Servir embeddings vectoriales de baja latencia para RAG | Búsqueda de similitud sobre `FeatureOnlineStore` respaldado por BigQuery | Recuperación online en tiempo real para RAG Engine |

Para la seguridad y el cumplimiento normativo, Gemini Enterprise Agent Platform registra el **registro de atribución dual** en Cloud Logging. Cuando un agente actúa en nombre de un usuario, los logs de auditoría y de ejecución capturan tanto la identidad SPIFFE del agente como la identidad humana que inicia la acción, etiquetadas con `is_agentic=true`. Los equipos pueden enviar los logs a buckets WORM (Write-Once-Read-Many) bloqueados y a prueba de manipulaciones, que conservan las entradas entre 1 y 3.650 días, o exportarlos a Google SecOps, Pub/Sub o BigQuery para el análisis SIEM. Los controles en línea de Agent Gateway y Model Armor interceptan de forma síncrona y en tiempo real las infracciones de política, mientras que **Agent Anomaly Detection** evalúa de forma asíncrona la telemetría de sesión para mostrar los hallazgos `AGENT_SESSION_ANOMALY` en Security Command Center. En un incidente activo, eliminar el runtime de un agente o redirigir el tráfico de las revisiones proporciona un interruptor de emergencia inmediato, ya que las denegaciones de IAM y de Unified Access Policy pueden tardar entre 2 y 7 minutos o más en propagarse.

Por último, mantener rápidas las respuestas de RAG en producción a gran escala depende de **Agent Platform Feature Store**. Cuando se aprovisiona como `FeatureOnlineStore` con servicio online optimizado y se conecta a una tabla de BigQuery mediante un `FeatureView`, Feature Store actúa como base de datos vectorial gestionada para RAG Engine. Ejecuta búsquedas de similitud vectorial de baja latencia (búsqueda aproximada de vecinos más próximos con `DOT_PRODUCT_DISTANCE`) sobre grandes corpus de documentos, y admite VPC Service Controls y CMEK.

## Cómo funciona en la práctica

El equipo de operaciones de comercio electrónico pone en marcha un bucle de gobernanza semanal y automatizado para frenar la deriva y preparar la próxima actualización del modelo:

```text
1. Continuous Drift Detection (Online Monitors + Cloud Observability)
   * Online Monitor runs every 10 minutes on 10% of live traces (capped per run).
   * Tracks Safety, Hallucination rate, and Task Success KPIs in Cloud Monitoring.
   * Tools view flags rising p95 latency on the order-lookup tool.

2. Retrieval Scaling (RAG Engine + Agent Platform Feature Store)
   * Updated return-policy chunks and embeddings are stored in BigQuery.
   * FeatureOnlineStore serves approximate nearest neighbor search at low latency.

3. Safe Model Version Upgrade (Model Lifecycle + Agent Evaluation)
   * Team updates staging config from retiring model ID to recommended replacement.
   * Agent evaluation replays multi-turn traces and simulates HTTP 503 tool errors.
   * After passing quality, safety, and latency thresholds, traffic shifts to the new revision.

4. Security Audit Trail (Cloud Logging + Security Command Center)
   * Dual-attribution logs (is_agentic=true) feed a locked WORM audit bucket and SIEM.
```

Combinar la puntuación online automatizada con la reproducción de trazas antes de cada actualización permite al equipo corregir la deriva de políticas, verificar los modelos sustitutos y demostrar el cumplimiento ante los auditores.

## Errores comunes

- **Ignorar los avisos de retiro del modelo hasta que fallan los endpoints.** Esperar más allá de las fechas de retiro publicadas provoca errores repentinos en producción; registre pronto los ID de los modelos sustitutos y pruebe las actualizaciones en staging.
- **Evaluar solo las respuestas finales en lugar de las trazas completas del agente.** Un agente puede dar una respuesta plausible tras llamar a la herramienta equivocada o fallar en silencio; inspeccione las trazas de varios turnos y las métricas de llamadas a herramientas.
- **Activar los Online Monitors en el 100 % del tráfico sin límites.** La evaluación online sin límites dispara los costes de evaluación; configure porcentajes de muestreo, filtros de traza y un máximo de muestras por ejecución.
- **Olvidar los atributos de entorno de OpenTelemetry.** Los Online Monitors y los paneles de observabilidad quedan vacíos si los agentes no exportan los spans `gen_ai.*` y los detalles de los eventos de inferencia necesarios.
- **Confiar únicamente en la propagación de denegaciones de IAM durante una brecha activa.** Como la propagación de políticas puede tardar varios minutos y no detiene de inmediato los flujos activos, elimine el runtime o redirija el tráfico para detener el acceso al instante.

## Enfoque del examen

- Sepa que Gemini Enterprise Agent Platform publica calendarios de ciclo de vida de los modelos GA e ID de modelos sustitutos, y que los equipos deben probar y migrar antes de las fechas de retiro.
- Comprenda las cuatro fases de la evaluación de agentes (Diseño, Ejecución, Puntuación, Refinamiento) y capacidades como la simulación de usuarios, la simulación del entorno (inyección de HTTP 503 o picos de latencia) y los autoevaluadores multiturno.
- Reconozca los Online Monitors como el mecanismo programado que detecta la deriva de calidad en producción, puntuando trazas muestreadas y exportando métricas a Cloud Monitoring.
- Relacione Cloud Observability con los KPI operativos (percentiles de latencia, uso de tokens, tasas de error, métricas por herramienta) y con el registro de auditoría de atribución dual (`is_agentic=true`).
- Identifique Agent Platform Feature Store como un almacén online gestionado y respaldado por BigQuery, que sirve búsquedas de similitud vectorial de baja latencia para RAG Engine a gran escala.

## Resumen

- La gestión activa de versiones sigue las fechas de retiro de los modelos y valida los modelos sustitutos recomendados frente a pruebas críticas antes del cambio.
- La evaluación de agentes puntúa trazas de varios turnos con métricas basadas en referencia y sin referencia, junto con usuarios simulados y entornos de herramientas con fallos inyectados.
- Los Online Monitors muestrean trazas OpenTelemetry en vivo en un bucle recurrente para detectar la deriva de calidad e informar de los KPI a Cloud Logging y Cloud Monitoring.
- Cloud Observability, el registro de atribución dual, los buckets de auditoría bloqueados y la detección de anomalías de Security Command Center ofrecen visibilidad operativa y de seguridad de extremo a extremo.
- Agent Platform Feature Store impulsa la recuperación vectorial online de baja latencia para RAG Engine sobre embeddings gestionados por BigQuery.
