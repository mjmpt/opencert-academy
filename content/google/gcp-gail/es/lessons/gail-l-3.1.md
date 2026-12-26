---
id: gail-l-3.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.1
lang: es
title: Cómo superar las limitaciones de los modelos fundacionales con grounding, ajuste y controles de seguridad
summary: Limitaciones habituales de los modelos de IA generativa y cómo Google Cloud combina grounding, RAG, diseño de prompts, ajuste fino, filtros
  de seguridad, Model Armor y supervisión humana.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/responsible-ai
  title: Responsible AI
  checked: 2026-12-06
  expect:
  - Bias amplification
  - Limited domain expertise
  - Edge cases
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
  title: Grounding overview
  checked: 2026-12-06
  expect:
  - Reduces model hallucinations
  - Web Grounding for Enterprise
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Supervised fine-tuning
  - Preference tuning
  - Parameter-efficient tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/safety-overview
  title: Safety in Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Model Armor
  - Gemini as a Filter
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
Una red regional de servicios de salud lanzó un chatbot piloto interno para responder a las preguntas de los empleados sobre las normas de baja médica y las actualizaciones de codificación clínica. En dos semanas, los responsables de RRHH señalaron errores graves en una revisión del comité directivo. El modelo inventó una asignación de baja parental desactualizada, anterior a una revisión reciente de la política, dio respuestas incoherentes cuando los empleados formulaban las preguntas en español en lugar de en inglés y repitió una redacción sesgada que aparecía en un fragmento de encuesta sin editar y pegado en el prompt. Antes de que el piloto pueda reabrirse, usted debe explicar por qué los modelos fundacionales fallan de estas maneras y proponer una arquitectura práctica de mitigación que use los controles de Google Cloud.
:::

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
Pregunta del empleado: "¿Cuál es nuestra política actualizada de licencia parental de 2026 para personal de tiempo parcial?"

Capa 1: protección de entrada (DLP API + Model Armor)
  -> Analizar el prompt para detectar patrones de jailbreak y redactar cualquier SSN o identificador de salud del empleado.

Capa 2: fundamentación (RAG Engine en Gemini Enterprise Agent Platform)
  -> Recuperar fragmentos del Manual de políticas de RR. HH. de 2026; adjuntar enlaces a fuentes para auditoría.
  -> Elimina la dependencia de datos de corte de entrenamiento obsoletos.

Capa 3: generación guiada (instrucciones del sistema + filtros de seguridad configurables)
  -> Aplicar un tono neutral y fiel a la política, y responder en el idioma del empleado.
  -> Establecer umbrales de seguridad y mantener las entradas dentro de los límites de tokens admitidos.

Capa 4: verificación de salida y escalación HITL
  -> Gemini as a Filter compara la respuesta con la política de RR. HH. recuperada para detectar alucinaciones.
  -> Si la confianza es baja o el caso implica una excepción inusual de licencia (caso límite),
     encaminar el borrador y las secciones de política citadas a un especialista de RR. HH. para revisión humana.
```

Cada capa aborda una causa raíz distinta: DLP y Model Armor frenan la inyección y la fuga de datos, RAG corrige el conocimiento desactualizado, las instrucciones del sistema mejoran la coherencia entre idiomas y la revisión humana gestiona los casos límite de alto riesgo.

:::predict Un manual cambió ayer. El modelo sigue citando la asignación antigua de días de licencia, pese a varios ejemplos nuevos que muestran el tono deseado. ¿Qué debe inspeccionar primero el servicio de asistencia?
Rastree el pasaje recuperado, la edición y la fecha de vigencia. Retire el material reemplazado de la colección activa y vuelva a probar la misma pregunta. Los ejemplos de tono no pueden proporcionar una regla ausente.
:::

```oca-lab
{
  "id": "gail-3.1-review",
  "type": "branch",
  "title": "Investigar una política obsoleta",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El manual actual está indexado. La recuperación devuelve el suplemento regional antiguo. ¿Qué debe comprobarse?",
      "choices": [
        {
          "label": "Solicitar una respuesta más corta.",
          "verdict": "avoid",
          "outcome": "La asignación antigua sigue en la fuente.",
          "explain": "Un límite de longitud cambia la presentación."
        },
        {
          "label": "Compare la región y los metadatos de vigencia con la solicitud del empleado.",
          "verdict": "best",
          "outcome": "El equipo puede reproducir la selección incorrecta.",
          "explain": "Un documento puede ser pertinente y aun así no ser aplicable.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Ningún suplemento aprobado cubre la ubicación de este empleado. ¿Qué debe hacer el asistente?",
      "choices": [
        {
          "label": "Aplicar la asignación de la región más cercana.",
          "verdict": "avoid",
          "outcome": "La respuesta crea un beneficio sin respaldo.",
          "explain": "La proximidad geográfica no determina el alcance de una política."
        },
        {
          "label": "Remitir la pregunta al responsable de políticas.",
          "verdict": "best",
          "outcome": "El empleado recibe una ruta hacia una respuesta autorizada.",
          "explain": "La evidencia disponible no puede establecer la elegibilidad local."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar el ajuste fino para incorporar hechos que cambian con rapidez.** El ajuste fino enseña estilo, formato y patrones de dominio, pero las políticas y los precios cambian; use RAG o grounding para hechos actuales y auditables.
- **Suponer que las instrucciones del sistema bastan para bloquear la inyección de prompts.** Las instrucciones del sistema orientan el comportamiento, pero un atacante decidido puede intentar jailbreaks mientras no estén activas capas independientes, como Model Armor y los filtros configurables.
- **Probar la equidad solo en inglés.** Como las evaluaciones de benchmarks y de equidad se inclinan con fuerza hacia el inglés, los despliegues multilingües necesitan pruebas específicas en cada idioma y dialecto compatibles.
- **Superar los límites de tokens del modelo con entradas largas.** Exceder los límites de entrada o de salida puede eludir los clasificadores de seguridad y degradar la calidad del razonamiento.
- **Automatizar decisiones de alto impacto sin revisión humana.** Los casos límite de alto riesgo en sanidad, finanzas o RRHH requieren verificación humana (human in the loop) antes de que las acciones surtan efecto.
:::

:::exam-lens Enfoque del examen
- Relacione cada limitación de los modelos fundacionales (fecha de corte del conocimiento, alucinaciones, dependencia de los datos, amplificación de sesgos, casos límite y conocimiento de dominio limitado) con su mitigación principal.
- Sepa cuándo elegir el diseño de prompts (configuración rápida, pocos datos), el ajuste fino (SFT para tareas etiquetadas, ajuste por preferencias para el tono humano, RLFT para razonamiento complejo) o el grounding y RAG (hechos verificables y actuales con citas).
- Reconozca las opciones de grounding de Google Cloud: Grounding with Google Search, Agent Search, RAG Engine y Web Grounding for Enterprise.
- Recuerde el conjunto de herramientas de seguridad en capas: filtros predeterminados, filtros configurables de respuesta, instrucciones del sistema, Model Armor, API DLP, Gemini as a Filter y C2PA Content Credentials.
- Identifique la supervisión humana (human in the loop) como esencial siempre que las salidas automatizadas incluyan casos límite o puedan afectar materialmente a los derechos de las personas.
:::

## Resumen

- Los modelos fundacionales sufren fecha de corte del conocimiento, alucinaciones, sensibilidad a la calidad de los datos, amplificación de sesgos, calidad multilingüe desigual y errores en casos límite.
- El grounding y RAG anclan las respuestas a fuentes web o empresariales verificables, lo que reduce las alucinaciones y aporta enlaces de auditoría.
- El prompt engineering funciona para iterar con rapidez, mientras que el ajuste fino (SFT, ajuste por preferencias, RLFT) adapta el comportamiento del modelo a tareas de dominio especializadas y a prompts más cortos.
- La seguridad en profundidad combina instrucciones del sistema y filtros configurables con Model Armor, eliminación de valores sensibles detectados con DLP, Gemini as a Filter y pruebas de seguridad continuas.
- La supervisión humana significativa sigue siendo necesaria para los casos límite y para las decisiones que afectan a los derechos de las personas.
