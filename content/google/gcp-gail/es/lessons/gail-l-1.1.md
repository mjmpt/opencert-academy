---
id: gail-l-1.1
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.1
lang: es
title: 'Conceptos básicos de la IA generativa: modelos, prompts, ajuste y tipos de aprendizaje'
summary: Definiciones fundamentales de inteligencia artificial, aprendizaje automático, procesamiento del lenguaje natural, modelos de base, ingeniería
  de prompts y personalización de modelos en Google Cloud.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/beginners-guide
  title: Generative AI beginner's guide
  checked: 2026-12-06
  expect:
  - field of machine learning
  - called multimodal models
  - safety filters to block prompts
- url: https://docs.cloud.google.com/docs/ai-ml
  title: AI and ML
  checked: 2026-12-06
  expect:
  - natural language understanding technologies
  - Gemini Enterprise Agent Platform
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning
  title: Introduction to tuning
  checked: 2026-12-06
  expect:
  - Parameter-efficient tuning
  - Supervised fine-tuning
  - Reinforcement learning fine-tuning
  - Preference tuning
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
  title: Introduction to prompting
  checked: 2026-12-06
  expect:
  - process of creating prompts
  - called prompt engineering
  - System instructions
  - Few-shot examples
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
Un banco regional minorista celebra una reunión trimestral de dirección de productos para revisar tres propuestas internas de IA. El equipo de cumplimiento normativo quiere un asistente que responda preguntas sobre políticas en lenguaje sencillo. El centro de llamadas quiere una herramienta que clasifique las notas de soporte entrantes y redacte resúmenes estructurados. El grupo de marketing quiere un motor que cree imágenes de banners de productos para las campañas de temporada. Durante la discusión, dos patrocinadores no coinciden en cómo construir estas herramientas. Un director insiste en que cada proyecto necesita meses de entrenamiento personalizado de modelos desde cero. Otro supone que escribir un solo prompt resolverá todos los errores de formato y las alucinaciones. Antes de aprobar presupuestos, el comité de dirección necesita definiciones compartidas de inteligencia artificial, aprendizaje automático, IA generativa, modelos de base, ingeniería de prompts y ajuste de modelos.
:::

## Lo que necesita saber

### Inteligencia artificial, aprendizaje automático e IA generativa

Los líderes suelen tratar la inteligencia artificial, el aprendizaje automático y la IA generativa como términos intercambiables, pero cada uno ocupa un ámbito distinto. La inteligencia artificial (IA) es la disciplina amplia de construir sistemas que realizan tareas asociadas con la inteligencia humana, como el razonamiento, la percepción visual o la comprensión del lenguaje. El aprendizaje automático (ML, por sus siglas en inglés) es un subconjunto de la IA en el que los sistemas aprenden patrones a partir de datos en lugar de seguir solo reglas programadas a mano. El procesamiento del lenguaje natural (NLP) se centra en comprender, interpretar y generar lenguaje humano, función que Google Cloud respalda con servicios como Cloud Natural Language API, además de con modelos generativos modernos.

La IA generativa (gen AI) es un campo del aprendizaje automático que desarrolla y utiliza modelos de ML para generar contenido nuevo. En lugar de solo predecir una etiqueta o una puntuación a partir de registros existentes, un modelo generativo produce resultados novedosos como texto, código, imágenes, audio o video. En Google Cloud, los equipos construyen, despliegan y gestionan tanto modelos de ML tradicionales como aplicaciones de IA generativa dentro de Gemini Enterprise Agent Platform. Entender dónde se sitúa un problema de negocio en esta jerarquía evita que los equipos apliquen un modelo generativo a un flujo de trabajo simple basado en reglas, o que confundan un cambio de prompt con un reentrenamiento completo del modelo.

### Modelos de base, LLM, modelos multimodales y modelos de difusión

La IA generativa moderna se apoya en los modelos de base (foundation models), que son modelos preentrenados de gran tamaño diseñados para realizar tareas generales en muchos dominios. En Gemini Enterprise Agent Platform, los modelos de base son accesibles mediante API gestionadas y se pueden explorar en Model Garden. En el examen de certificación aparecen dos categorías comunes:

- **Modelos de lenguaje de gran tamaño (LLM).** Los modelos de IA generativa suelen denominarse LLM por su gran tamaño y por su capacidad para comprender y generar lenguaje natural. Impulsan asistentes conversacionales, redacción de documentos, resúmenes y generación de código.
- **Modelos multimodales.** Los modelos que trabajan con varias modalidades de datos se denominan modelos multimodales. Según sus datos de entrenamiento, pueden recibir y generar combinaciones de texto, imágenes, videos, audio y documentos. Google ofrece la familia de modelos de IA generativa Gemini, diseñada específicamente para casos de uso multimodales.
- **Modelos de difusión.** Conceptualmente, los modelos de difusión son arquitecturas generativas que se usan habitualmente para crear medios, por ejemplo, para generar imágenes refinando iterativamente ruido aleatorio hasta obtener visuales coherentes guiados por un prompt.

De forma predeterminada, los modelos de base solo conocen lo que contenían sus datos de entrenamiento y pueden producir resultados inesperados u ofensivos. En Gemini Enterprise Agent Platform, convertir un modelo de base general en una aplicación empresarial fiable requiere tres capacidades de apoyo descritas en la documentación de Google Cloud: grounding (vincular las respuestas a datos externos o a búsquedas web para reducir las alucinaciones, junto con RAG y la llamada a funciones para APIs externas), verificaciones de citas (registrar metadatos de la fuente cuando un texto coincide de forma cercana con una fuente) y filtros de seguridad (bloquear prompts o respuestas que superen los umbrales de las categorías de seguridad y devolver una respuesta de reserva).

### Ingeniería de prompts frente a personalización de modelos

El flujo de trabajo de la IA generativa normalmente comienza con el prompting. Un prompt es una solicitud en lenguaje natural enviada a un modelo para obtener una respuesta, y puede incluir texto, imágenes, audio, video o documentos. El diseño de prompts es el proceso de crear prompts que obtengan la respuesta deseada, mientras que la ingeniería de prompts se refiere al proceso iterativo de actualizar repetidamente los prompts y evaluar los resultados del modelo. Un prompt bien estructurado organiza hasta cuatro componentes:

- **Tarea (obligatoria).** La pregunta o instrucción que indica al modelo qué debe producir.
- **Instrucciones del sistema (opcional).** Reglas que se pasan en el parámetro `systemInstruction` antes de la entrada del usuario para definir el personaje, el tono y los límites temáticos.
- **Ejemplos few-shot (opcional).** Demostraciones de entrada y salida dentro del prompt que muestran al modelo qué significa responder correctamente.
- **Información contextual (opcional).** Texto de referencia o tablas que el modelo usa al generar su respuesta.

El diseño de prompts requiere una configuración mínima y funciona bien para la creación rápida de prototipos o cuando los datos etiquetados escasean. Los equipos pueden guardar y refinar prompts con la herramienta de gestión de prompts de Agent Studio y con el optimizador de prompts. Sin embargo, cuando los prompts crecen mucho con muchos ejemplos few-shot, o cuando el modelo sigue sin respetar un formato estricto o la sintaxis del dominio, los equipos pasan al ajuste de modelos en Gemini Enterprise Agent Platform. El ajuste de modelos adapta el comportamiento de un modelo de base mediante un conjunto de datos de entrenamiento (normalmente 100 ejemplos etiquetados o más), de modo que el modelo realiza tareas específicas de forma consistente sin instrucciones extensas. Eliminar las instrucciones largas del prompt y los ejemplos few-shot reduce el número de tokens de entrada, lo que disminuye la latencia de inferencia y el costo.

Tenga en cuenta que la guía del examen también menciona el ajuste de prompts junto con la ingeniería de prompts como concepto de personalización. En Gemini Enterprise Agent Platform, Google documenta el ajuste eficiente en parámetros (también llamado ajuste mediante adaptadores, que actualiza un subconjunto relativamente pequeño de parámetros para una adaptación más rápida y de menor costo) y el ajuste fino completo (que actualiza todos los parámetros del modelo para tareas muy complejas, a un costo de cómputo mayor).

### Enfoques de aprendizaje automático: supervisado, no supervisado y por refuerzo

Los líderes de negocio también deben distinguir los tres paradigmas principales del aprendizaje automático y ver cómo se aplican a la personalización moderna de Gemini:

- **Aprendizaje supervisado.** Los modelos aprenden a partir de conjuntos de datos etiquetados en los que cada entrada se empareja con la salida deseada. En IA generativa, Gemini Enterprise Agent Platform admite el ajuste fino supervisado (SFT), que entrena con cientos o miles de demostraciones etiquetadas de entrada y salida. El SFT funciona mejor para el formato de salida estricto, la clasificación, el análisis de sentimiento, la extracción de entidades, el resumen simple y un tono específico del dominio.
- **Aprendizaje no supervisado.** Conceptualmente, el aprendizaje no supervisado encuentra estructuras ocultas, agrupaciones o patrones en datos no etiquetados, sin respuestas predefinidas, por ejemplo, al agrupar los comentarios de clientes por tema.
- **Aprendizaje por refuerzo.** Los modelos aprenden mediante exploración por ensayo y error, guiados por retroalimentación o puntuaciones de recompensa, en lugar de etiquetas fijas. En Gemini Enterprise Agent Platform, el ajuste fino por aprendizaje por refuerzo (RLFT) genera trazas de razonamiento y respuestas candidatas (con nivel de pensamiento MINIMAL o HIGH), las puntúa en una escala de [-1, 1] usando hasta 16 funciones de recompensa ponderadas (coincidencia de cadenas, un evaluador automático basado en Gemini, ejecución de código Python en un sandbox o un verificador personalizado en Cloud Run), y actualiza un adaptador LoRA de eficiencia en parámetros. El RLFT generaliza a partir de decenas o unos pocos cientos de prompts y destaca en el razonamiento de varios pasos y en tareas verificables, como la generación de código o SQL.

Agent Platform también ofrece el ajuste por preferencias, que se basa en el ajuste fino supervisado y optimiza las preferencias humanas por pares (respuestas elegidas frente a rechazadas) para lograr utilidad subjetiva o un estilo conversacional, así como el ajuste continuo entre puntos de control (`SFT -> SFT`, `SFT -> RLFT` y `RLFT -> RLFT`).

| Enfoque o método | Señal de entrenamiento utilizada | Tamaño típico del conjunto de datos | Mejor ajuste de negocio |
|---|---|---|---|
| Ingeniería de prompts | Tarea en lenguaje natural, instrucciones, ejemplos | De cero a unos pocos ejemplos en línea | Creación rápida de prototipos, tareas generales, datos etiquetados escasos |
| Ajuste fino supervisado (SFT) | Pares de entrada y salida etiquetados | Cientos a miles de ejemplos | Clasificación, extracción de entidades, formatos de salida estrictos |
| Ajuste por preferencias | Respuestas por pares elegidas frente a rechazadas | Cientos a miles de pares | Tono subjetivo, utilidad, alineación conversacional |
| Ajuste fino por aprendizaje por refuerzo (RLFT) | Puntuaciones de recompensa programáticas o de evaluador automático | Decenas a unos cientos de prompts | Razonamiento de varios pasos, verificación de código o SQL, reglas del dominio |

## Cómo funciona en la práctica

Volviendo a la reunión de dirección del banco regional, el comité evalúa cada propuesta en orden en lugar de lanzarse directamente al entrenamiento de modelos. Para la herramienta de clasificación y resumen del centro de llamadas, el equipo empieza con la ingeniería de prompts en Agent Studio usando instrucciones del sistema y tres ejemplos few-shot. Tras probar 200 tickets históricos, el equipo detecta un formato JSON inconsistente y costos de token elevados por los prompts largos, así que pasa al ajuste fino supervisado en Gemini Enterprise Agent Platform usando 500 resúmenes de tickets etiquetados.

```text
Revisión de propuesta bancaria: diseño del prompt -> evaluación -> decisión de ajuste

Paso 1: comenzar con diseño estructurado del prompt (clasificador del centro de atención)
  Instrucción del sistema : "Eres un clasificador de soporte bancario. Devuelve solo JSON."
  Ejemplos few-shot  : 3 pares de ticket etiquetado -> categoría + resumen
  Tarea               : Clasificar y resumir la nota de soporte entrante.

Paso 2: medir la línea base antes de gastar en entrenamiento
  Resultado en 200 tickets : 84% de cumplimiento de formato; el prompt largo agrega latencia.
  Acción                : Recopilar 500 ejemplos verificados de entrada y salida.

Paso 3: elegir el método de personalización según la necesidad de la tarea
  Formato JSON del centro de atención -> ajuste fino supervisado (SFT, ajuste de adaptadores)
  Preguntas y respuestas de políticas sobre manuales bancarios -> diseño de prompt + Grounding/RAG (sin ajustar primero)
  Imágenes para banners de marketing     -> modelo multimodal de generación de imágenes mediante API
```

Para el asistente de políticas de cumplimiento normativo, el comité rechaza el ajuste fino porque las políticas cambian cada mes; el grounding y RAG proporcionan al modelo documentos fuente actuales sin reentrenar los pesos. Para los banners de marketing, el equipo selecciona un flujo de generación visual gestionado en lugar de entrenar un modelo personalizado.

:::predict El banco cambia el nombre de una categoría cada semana. Un modelo sigue devolviendo la etiqueta de la semana pasada, aunque el resumen del ticket es preciso. ¿Qué debe probar el equipo antes de programar una ejecución de entrenamiento?
Proporcione el conjunto actual de etiquetas y algunos ejemplos representativos. Valide la categoría devuelta con esa lista usando tickets retenidos. Mida por separado la precisión del resumen para que una corrección de formato no oculte una pérdida de significado.
:::

:::warning Errores comunes
- **Empezar con el ajuste fino antes de probar los prompts.** El diseño de prompts es más rápido, no requiere un trabajo de entrenamiento y establece una línea base clara para medir si el ajuste realmente es necesario.
- **Confundir lagunas de conocimiento con lagunas de estilo.** El ajuste de modelos enseña sintaxis, tono y estructura de tarea, mientras que el grounding y RAG aportan datos externos actualizados.
- **Esperar que la cantidad compense las etiquetas ruidosas.** La guía de ajuste de Google Cloud subraya que los datos de alta calidad y bien etiquetados, que coinciden con los formatos de prompt de producción, superan a conjuntos de datos más grandes pero inconsistentes.
- **Ignorar los costos de cómputo del ajuste fino completo.** Actualizar todos los parámetros exige mucho más cómputo, tanto para el entrenamiento como para el servicio, que el ajuste eficiente mediante adaptadores.
- **Omitir los filtros de seguridad en prototipos de producción.** Incluso los modelos bien ajustados pueden recibir entradas inesperadas o producir texto sensible, por lo que los filtros de seguridad integrados y las respuestas de reserva siguen siendo obligatorios.
:::

:::exam-lens Enfoque del examen
- Conozca la jerarquía que conecta la inteligencia artificial, el aprendizaje automático, el procesamiento del lenguaje natural y la IA generativa.
- Distinga entre LLM (modelos de lenguaje centrados en texto), modelos multimodales (como Gemini, que procesa texto, imágenes, audio y video) y modelos de difusión.
- Reconozca los cuatro componentes del prompt (tarea, instrucciones del sistema, ejemplos few-shot e información contextual) y por qué la ingeniería de prompts precede al ajuste de modelos.
- Diferencie el ajuste fino supervisado (ejemplos de entrada y salida etiquetados), el ajuste por preferencias (retroalimentación humana por pares) y el ajuste fino por aprendizaje por refuerzo (funciones de recompensa y trazas de razonamiento), además del aprendizaje no supervisado a nivel conceptual.
- Recuerde cómo el ajuste mediante adaptadores eficiente en parámetros reduce el costo y la latencia al acortar los prompts y actualizar solo un pequeño subconjunto de parámetros.
:::

## Resumen

- La inteligencia artificial es el campo amplio, el aprendizaje automático aprende patrones a partir de datos, y la IA generativa crea contenido nuevo en texto, código, imágenes, audio y video.
- Los modelos de base como Gemini ofrecen capacidades multimodales generales mediante API gestionadas, respaldadas por grounding, RAG, llamada a funciones, verificaciones de citas y filtros de seguridad.
- La ingeniería de prompts refina de forma iterativa las tareas, las instrucciones del sistema, los ejemplos few-shot y el contexto antes de que los equipos inviertan en personalización.
- El ajuste de modelos en Gemini Enterprise Agent Platform incluye el ajuste mediante adaptadores eficiente en parámetros y el ajuste fino completo, que reducen la longitud de los prompts, la latencia de inferencia y el costo.
- El ajuste fino supervisado aprende de demostraciones etiquetadas, el ajuste por preferencias alinea la calidad subjetiva, el ajuste fino por aprendizaje por refuerzo optimiza el razonamiento de varios pasos mediante recompensas, y el aprendizaje no supervisado descubre estructura sin etiquetas.
