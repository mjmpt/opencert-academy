---
id: gail-l-3.1
exam: gcp-gail
lang: es
title: "Cómo superar las limitaciones de los modelos fundacionales con grounding, ajuste y controles de seguridad"
summary: "Limitaciones habituales de los modelos de IA generativa y cómo Google Cloud combina grounding, RAG, diseño de prompts, ajuste fino, filtros de seguridad, Model Armor y supervisión humana."
---

## Escenario

Una red regional de servicios de salud lanzó un chatbot piloto interno para responder a las preguntas de los empleados sobre las normas de baja médica y las actualizaciones de codificación clínica. En dos semanas, los responsables de RRHH señalaron errores graves en una revisión del comité directivo. El modelo inventó una asignación de baja parental desactualizada, anterior a una revisión reciente de la política, dio respuestas incoherentes cuando los empleados formulaban las preguntas en español en lugar de en inglés y repitió una redacción sesgada que aparecía en un fragmento de encuesta sin editar y pegado en el prompt. Antes de que el piloto pueda reabrirse, usted debe explicar por qué los modelos fundacionales fallan de estas maneras y proponer una arquitectura práctica de mitigación que use los controles de Google Cloud.

## Lo que necesita saber

### Limitaciones habituales de los modelos fundacionales

Los modelos fundacionales aprenden patrones a partir de conjuntos de datos de entrenamiento masivos, lo que les da una fluidez amplia, pero crea modos de fallo predecibles en los entornos empresariales. Comprender estos límites ayuda a elegir la salvaguarda adecuada antes del despliegue:

- **Fecha de corte del conocimiento.** Un modelo preentrenado solo conoce la información presente en sus datos de entrenamiento hasta el momento en que se entrenó, así que no puede verificar por sí mismo los cambios recientes de política, los precios actuales ni los acontecimientos de actualidad.
- **Alucinaciones del modelo.** Cuando un modelo carece de contexto verificado, puede seguir produciendo texto fluido y con apariencia de seguridad que resulta inexacto, irrelevante o carente de sentido.
- **Dependencia de los datos y calidad.** La exactitud, la estructura y el sesgo de los prompts y de los documentos de entrada determinan directamente la calidad de la salida; las entradas defectuosas o mal estructuradas producen salidas defectuosas.
- **Amplificación de sesgos y brechas de equidad.** Los modelos pueden reforzar los prejuicios sociales presentes en los datos de entrenamiento. Además, la mayoría de los benchmarks y de las evaluaciones de equidad se centran en el inglés, por lo que el rendimiento y la calidad pueden variar en otros idiomas o en dialectos poco representados.
- **Casos límite y conocimiento de dominio limitado.** Las situaciones inusuales y raras, poco representadas en los datos de entrenamiento, pueden provocar una confianza excesiva del modelo o una interpretación errónea del contexto, mientras que los campos técnicos especializados suelen recibir respuestas superficiales si no se aporta conocimiento del dominio.
- **Límites de tokens de entrada y de salida.** Los modelos aplican un máximo de tokens; si una entrada o una salida supera ese límite, los clasificadores de seguridad pueden no aplicarse como se pretende, lo que degrada la fiabilidad y la seguridad.

### Grounding y RAG para la exactitud factual

El grounding (fundamentación) conecta las salidas del modelo con fuentes de verdad verificables, en lugar de depender únicamente de la memoria preentrenada. En Gemini Enterprise Agent Platform, el grounding vincula las respuestas a hechos externos, reduce las alucinaciones del modelo, ancla las respuestas a los datos empresariales y aporta trazabilidad mediante los enlaces de soporte de grounding hacia las fuentes subyacentes.

Google Cloud admite varias vías de grounding según el lugar donde residan los hechos autorizados:

- **Grounding con Google Search y Google Maps.** Conecta los modelos con el conocimiento del mundo, los acontecimientos públicos recientes o el contexto geoespacial.
- **Web Grounding for Enterprise y búsqueda web Parallel.** Usa un índice web con controles de cumplimiento adecuados para sectores muy regulados, o bien un índice web optimizado para LLM, para hechos web recientes.
- **Grounding con Agent Search en Gemini Enterprise Agent Platform.** Usa generación aumentada por recuperación (RAG) para conectar los modelos con datos de sitios web o con repositorios de documentos almacenados en Agent Search.
- **Grounding con RAG Engine en Gemini Enterprise Agent Platform.** Ofrece un servicio RAG gestionado y configurable sobre sus documentos empresariales privados, junto con opciones para hacer grounding con Elasticsearch o con su propia API de búsqueda.

RAG cambia el comportamiento del modelo en el momento de la consulta sin reentrenar los pesos del modelo. Al recuperar primero fragmentos actuales y relevantes e incluirlos en el prompt, RAG resuelve directamente las fechas de corte del conocimiento y los hechos empresariales que faltan.

### Diseño de prompts frente a ajuste fino

Cuando un modelo tiene dificultades con el formato, el tono o el razonamiento especializado, en lugar de carecer de hechos actuales, los equipos eligen entre la ingeniería de prompts y el ajuste del modelo. El prompting requiere una configuración mínima y funciona mejor cuando hay pocos ejemplos etiquetados o cuando el equipo necesita prototipar con rapidez. Redactar instrucciones, restricciones y ejemplos claros suele resolver los problemas básicos de formato o la deriva de comportamiento.

Cuando el prompting avanzado sigue siendo insuficiente, el **ajuste del modelo** adapta los modelos Gemini mediante conjuntos de datos de entrenamiento de tareas específicas. El ajuste ofrece mayor exactitud en tareas especializadas, más robustez, alineación con sintaxis o reglas de dominio personalizadas, y menor latencia y coste de inferencia, porque ya no es necesario repetir instrucciones few-shot largas en cada prompt. Agent Platform admite dos enfoques de recursos y tres métodos de ajuste:

- **Ajuste eficiente en parámetros frente a ajuste completo.** El ajuste eficiente en parámetros (ajuste con adaptadores) actualiza un pequeño subconjunto de parámetros para una adaptación más rápida y económica, mientras que el ajuste fino completo actualiza todos los parámetros para tareas muy complejas, con mayor coste de cómputo y de servicio.
- **Ajuste fino supervisado (SFT).** Usa cientos o miles de ejemplos etiquetados de entrada y salida para enseñar formato estricto, clasificación, análisis de sentimiento, extracción de entidades o un estilo de dominio.
- **Ajuste por preferencias.** Usa pares de respuesta elegida frente a respuesta rechazada, procedentes de la retroalimentación humana, para alinear cualidades subjetivas como la utilidad y el tono conversacional.
- **Ajuste fino por aprendizaje por refuerzo (RLFT).** Explora trazas de razonamiento candidatas y optimiza un adaptador LoRA frente a funciones de recompensa (coincidencia de cadenas, autoevaluador de Gemini, ejecución de código Python o verificadores de Cloud Run) para razonamiento de varios pasos y tareas verificables.

### Controles de seguridad en capas y supervisión humana

Ningún filtro único detecta todos los riesgos. Gemini Enterprise Agent Platform recomienda un enfoque multicapa que cubra los riesgos de contenido, la seguridad de marca, la alineación y las amenazas de seguridad, como la inyección de prompts y la fuga de datos.

| Opción de mitigación | Problema principal que aborda | Datos o configuración necesarios | Compromiso o límite clave |
|---|---|---|---|
| Grounding y RAG | Fecha de corte del conocimiento, alucinaciones, hechos privados ausentes | Índice web verificable o documentos empresariales indexados | La calidad de la salida depende de la relevancia de la recuperación |
| Diseño de prompts e instrucciones del sistema | Formato poco claro, deriva del tono de marca, ambigüedad de la tarea | Instrucciones claras, restricciones, ejemplos opcionales | Los modelos pueden ignorar instrucciones bajo ataques adversarios |
| Ajuste fino (SFT, preferencias, RLFT) | Conocimiento de dominio limitado, sintaxis estricta, razonamiento complejo | Conjuntos de datos etiquetados de alta calidad o pares de preferencias | Mayor esfuerzo inicial; no sustituye la consulta de hechos en tiempo real |
| Filtros de seguridad, DLP y Model Armor | Contenido dañino, inyección de prompts, jailbreaks, fugas de PII | Valores de umbral, detectores de infoType, reglas de política | Añade latencia; los ajustes estrictos pueden bloquear texto inocuo |
| Supervisión humana (HITL) | Casos límite de alto impacto, equidad subjetiva, aprobaciones finales | Flujo de trabajo de revisores y criterios de escalado | Menor rendimiento; requiere personal humano formado |

Para construir una defensa en profundidad, Google Cloud combina protecciones base no configurables (para el material de abuso sexual infantil, CSAM, y para la recitación de contenido protegido por derechos de autor) con umbrales de daño configurables (`BLOCK_LOW_AND_ABOVE`, `BLOCK_MEDIUM_AND_ABOVE`, `BLOCK_ONLY_HIGH`), **Model Armor** para la detección de inyección de prompts y jailbreaks, la **API DLP** para eliminar los valores sensibles detectados o enmascararlos en la entrada y en la salida, **Gemini as a Filter** (que usa un modelo secundario rápido, como Gemini Flash, para verificar políticas, alineación de marca y alucinaciones) y las **C2PA Content Credentials** en los modelos de imagen compatibles, para la procedencia del contenido. En las decisiones que afectan materialmente a los derechos de las personas, como la elegibilidad sanitaria o la aprobación de préstamos, Google Cloud exige explícitamente una supervisión humana significativa junto con las comprobaciones automatizadas. Al mostrar en navegadores el Markdown o el HTML generados por el modelo, los equipos también sanean la salida, aplican cabeceras Content Security Policy y refuerzan los enlaces.

## Cómo funciona en la práctica

La red de servicios de salud sustituye su piloto sin fundamentación por un flujo de trabajo de remediación en capas antes de reabrir el acceso de los empleados:

```text
Employee Question: "What is our updated 2026 parental leave policy for part-time staff?"

Layer 1: Input Protection (DLP API + Model Armor)
  -> Screen prompt for jailbreak patterns and redact any employee SSN or health IDs.

Layer 2: Grounding (RAG Engine on Gemini Enterprise Agent Platform)
  -> Retrieve 2026 HR Policy Handbook chunks; attach source links for auditability.
  -> Eliminates reliance on outdated training cutoff data.

Layer 3: Guided Generation (System Instructions + Configurable Safety Filters)
  -> Enforce neutral, policy-faithful tone and respond in the employee's language.
  -> Set safety thresholds and keep inputs inside supported token limits.

Layer 4: Output Verification and HITL Escalation
  -> Gemini as a Filter checks answer against retrieved HR policy for hallucinations.
  -> If confidence is low or case involves an unusual leave exception (edge case),
     route draft and cited policy sections to an HR specialist for human review.
```

Cada capa aborda una causa raíz distinta: DLP y Model Armor frenan la inyección y la fuga de datos, RAG corrige el conocimiento desactualizado, las instrucciones del sistema mejoran la coherencia entre idiomas y la revisión humana gestiona los casos límite de alto riesgo.

## Errores comunes

- **Usar el ajuste fino para incorporar hechos que cambian con rapidez.** El ajuste fino enseña estilo, formato y patrones de dominio, pero las políticas y los precios cambian; use RAG o grounding para hechos actuales y auditables.
- **Suponer que las instrucciones del sistema bastan para bloquear la inyección de prompts.** Las instrucciones del sistema orientan el comportamiento, pero un atacante decidido puede intentar jailbreaks mientras no estén activas capas independientes, como Model Armor y los filtros configurables.
- **Probar la equidad solo en inglés.** Como las evaluaciones de benchmarks y de equidad se inclinan con fuerza hacia el inglés, los despliegues multilingües necesitan pruebas específicas en cada idioma y dialecto compatibles.
- **Superar los límites de tokens del modelo con entradas largas.** Exceder los límites de entrada o de salida puede eludir los clasificadores de seguridad y degradar la calidad del razonamiento.
- **Automatizar decisiones de alto impacto sin revisión humana.** Los casos límite de alto riesgo en sanidad, finanzas o RRHH requieren verificación humana (human in the loop) antes de que las acciones surtan efecto.

## Enfoque del examen

- Relacione cada limitación de los modelos fundacionales (fecha de corte del conocimiento, alucinaciones, dependencia de los datos, amplificación de sesgos, casos límite y conocimiento de dominio limitado) con su mitigación principal.
- Sepa cuándo elegir el diseño de prompts (configuración rápida, pocos datos), el ajuste fino (SFT para tareas etiquetadas, ajuste por preferencias para el tono humano, RLFT para razonamiento complejo) o el grounding y RAG (hechos verificables y actuales con citas).
- Reconozca las opciones de grounding de Google Cloud: Grounding with Google Search, Agent Search, RAG Engine y Web Grounding for Enterprise.
- Recuerde el conjunto de herramientas de seguridad en capas: filtros predeterminados, filtros configurables de respuesta, instrucciones del sistema, Model Armor, API DLP, Gemini as a Filter y C2PA Content Credentials.
- Identifique la supervisión humana (human in the loop) como esencial siempre que las salidas automatizadas incluyan casos límite o puedan afectar materialmente a los derechos de las personas.

## Resumen

- Los modelos fundacionales sufren fecha de corte del conocimiento, alucinaciones, sensibilidad a la calidad de los datos, amplificación de sesgos, calidad multilingüe desigual y errores en casos límite.
- El grounding y RAG anclan las respuestas a fuentes web o empresariales verificables, lo que reduce las alucinaciones y aporta enlaces de auditoría.
- El prompt engineering funciona para iterar con rapidez, mientras que el ajuste fino (SFT, ajuste por preferencias, RLFT) adapta el comportamiento del modelo a tareas de dominio especializadas y a prompts más cortos.
- La seguridad en profundidad combina instrucciones del sistema y filtros configurables con Model Armor, eliminación de valores sensibles detectados con DLP, Gemini as a Filter y pruebas de seguridad continuas.
- La supervisión humana significativa sigue siendo necesaria para los casos límite y para las decisiones que afectan a los derechos de las personas.
