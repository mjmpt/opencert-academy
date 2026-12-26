---
id: gail-l-3.3b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: es
title: Controlar la salida del modelo con parámetros de muestreo y filtros de seguridad
summary: Cómo los parámetros de muestreo, los controles de parada y los filtros de seguridad configurables determinan la longitud de la respuesta,
  la aleatoriedad, el formato y la seguridad del contenido en Agent Platform.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - Token sampling parameters
  - Stopping parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/adjust-parameter-values
  title: Experiment with parameter values
  checked: 2026-12-13
  expect:
  - Maximum number of tokens
  - recommended starting value
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/configure-safety-filters
  title: Safety and content filters
  checked: 2026-12-13
  expect:
  - Configurable content filters
  - Non-configurable safety filters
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
Una aseguradora sanitaria regional construye dos herramientas internas sobre el mismo despliegue de Gemini: un resumidor de reclamaciones para los tramitadores y un asistente de chat de bienestar para los empleados. Durante la revisión mensual de calidad, los tramitadores informan de que los resúmenes de reclamaciones redactan los factores de riesgo de forma distinta en cada ejecución y a veces se cortan a mitad de frase. Mientras tanto, el equipo de bienestar se queja de que su asistente suena robótico y en una ocasión dio una respuesta genérica de reserva, y el área jurídica pregunta cómo se bloquean las salidas ofensivas o sensibles antes de que lleguen a los usuarios. Nadie ajustó los parámetros de muestreo ni los filtros de seguridad para cada carga de trabajo.
:::

## Lo que necesita saber

### Parámetros de muestreo de tokens: Top-K, Top-P y temperatura

Cada solicitud de generación permite ajustar cómo el modelo elige el siguiente token de su vocabulario, aunque los parámetros disponibles varían según el modelo. En Gemini 3.6 Flash y modelos posteriores, los valores personalizados de `temperature`, `topP` y `topK` se ignoran, y los parámetros de penalización personalizados generan un error. En los modelos compatibles, tres parámetros de muestreo funcionan en secuencia para equilibrar la previsibilidad y la creatividad:

- **Top-K.** Limita la selección a los K tokens más probables. Un `topK` de `1` elige siempre el token más probable (decodificación voraz), mientras que `3` mantiene los tres candidatos principales. Los valores bajos dan respuestas menos aleatorias; los valores altos permiten más variedad. En Gemini 3.5 Flash, `topK` está fijado en `64` y no puede modificarse.
- **Top-P (muestreo de núcleo).** Filtra aún más la lista de candidatos, de más probable a menos probable, hasta que la suma de sus probabilidades alcanza el umbral `topP`. Por ejemplo, si los tokens A, B y C tienen probabilidades `0.3`, `0.2` y `0.1` y `topP` es `0.5`, el modelo solo considera A o B y excluye C.
- **Temperatura.** En los modelos compatibles, controla el grado de aleatoriedad durante el muestreo dentro del conjunto filtrado. Los modelos Gemini compatibles admiten valores de temperatura de `0.0` a `2.0`, con `1.0` como valor predeterminado y valor inicial recomendado. Si la temperatura se fija en `0`, las respuestas son casi deterministas porque se eligen los tokens de mayor probabilidad, lo que resulta adecuado para la extracción de hechos o los resúmenes, aunque puede haber variaciones menores. Las temperaturas más altas producen una redacción más diversa o creativa. Si un modelo da una respuesta demasiado genérica, demasiado corta o recurre inesperadamente a una respuesta de reserva, pruebe a subir la temperatura; si entra en una repetición infinita, subirla al menos a `0.1` puede ayudar.

Compruebe el modelo de destino antes de pasar valores de muestreo personalizados. Para Gemini 3.6 Flash y posteriores, los valores personalizados de `temperature`, `topP` y `topK` no son compatibles y se ignoran, mientras que los valores personalizados de `frequencyPenalty` y `presencePenalty` devuelven un error.

### Parámetros de longitud, parada, penalización y formato

Además de la aleatoriedad del muestreo, Agent Platform ofrece parámetros para controlar el tamaño, la estructura y la repetición de la salida:

- **Máximo de tokens de salida (`maxOutputTokens`).** Limita el número de tokens generados en una respuesta. Un token equivale aproximadamente a cuatro caracteres, así que 100 tokens corresponden a unas 60 a 80 palabras. En los modelos sin razonamiento, un límite bajo mantiene las respuestas cortas. En los modelos con razonamiento (Thinking), `maxOutputTokens` cubre tanto los tokens de pensamiento internos como los tokens de salida visibles. Si el pensamiento agota todo el presupuesto, la generación se detiene con el motivo de finalización `MAX_TOKENS` y devuelve texto vacío o truncado. Para reducir la latencia o el uso de tokens sin truncar en modelos con razonamiento, baje el nivel o el presupuesto de pensamiento en lugar de recortar `maxOutputTokens`.
- **Secuencias de parada (`stopSequences`).** Cadenas que distinguen mayúsculas de minúsculas e indican al modelo que se detenga de inmediato cuando aparecen. La salida se trunca en la primera aparición.
- **Penalizaciones de frecuencia y de presencia.** En los modelos anteriores a Gemini 3.6 Flash, los valores desde `-2.0` hasta (sin incluir) `2.0` penalizan los tokens que aparecen repetidamente (`frequencyPenalty`) o que ya han aparecido (`presencePenalty`), favoreciendo una redacción más variada.
- **Tipo MIME de la respuesta (`responseMimeType`).** Fuerza `text/plain` (predeterminado), `application/json` para la salida estructurada o `text/x.enum` para esquemas de clasificación.
- **Número de candidatos y semilla.** `candidateCount` (en Preview para `generateContent`) devuelve varias variantes; se pagan una vez los tokens de entrada y los tokens de salida de todos los candidatos. Fijar `seed` (en Preview) hace lo posible por devolver salidas coherentes en llamadas repetidas, aunque no se garantiza el determinismo si cambian los modelos o los parámetros.

### Filtros de seguridad y comportamiento de bloqueo

Los filtros de seguridad actúan como una barrera que impide que pasen prompts o respuestas dañinos, aunque no orientan el tono del modelo como lo hacen las instrucciones del sistema. Agent Platform aplica tres capas de filtros distintas:

- **Filtros de seguridad no configurables.** Siempre activos para bloquear daños graves, como el material de abuso sexual infantil (CSAM, `PROHIBITED_CONTENT`) y la información de identificación personal sensible (`SPII`).
- **Filtros de contenido configurables.** Evalúan las respuestas del modelo en cuatro categorías de daño: discurso de odio, acoso, contenido sexualmente explícito y contenido peligroso. Cada categoría recibe una puntuación de probabilidad y una puntuación de gravedad de `0.0` a `1.0`, agrupadas en `NEGLIGIBLE`, `LOW`, `MEDIUM` y `HIGH`. En la API de Gemini, el método predeterminado `SEVERITY` evalúa tanto la probabilidad como la gravedad, mientras que `PROBABILITY` evalúa solo la probabilidad. Entre los umbrales de Gemini API se incluyen `BLOCK_LOW_AND_ABOVE`, `BLOCK_MEDIUM_AND_ABOVE`, `BLOCK_ONLY_HIGH`, `OFF` (valor predeterminado para `gemini-3.5-flash` y modelos posteriores) y `BLOCK_NONE` (devuelve las puntuaciones sin bloquear, para que la aplicación aplique reglas personalizadas). Las etiquetas de la consola son distintas y los valores predeterminados pueden variar según la interfaz, el modelo y la versión; compruebe el ajuste de API o consola que utilice. En la consola de Google Cloud, los umbrales usan solo la probabilidad (`Off`, `Block few`, `Block some`, `Block most`). Tenga en cuenta que los filtros de contenido configurables evalúan las respuestas, no los prompts.
- **Filtros de citas y de jailbreak.** El filtro de citas evita la reproducción extensa de texto web existente (`RECITATION`) y adjunta citas de origen cuando es necesario. En `gemini-3-flash-preview`, un clasificador de jailbreak opcional y gratuito (en Preview, desactivado por defecto) también puede bloquear prompts que intentan eludir las reglas de seguridad.

Cuando se bloquea un prompt, `promptFeedback.blockReason` explica el motivo. Cuando una respuesta se detiene o se vacía (`Candidate.content` vacío), `finishReason` indica códigos como `STOP`, `MAX_TOKENS`, `SAFETY`, `RECITATION`, `SPII` o `PROHIBITED_CONTENT`.

| Control | Qué regula | Valores u opciones clave | Mejor encaje de carga de trabajo |
|---|---|---|---|
| Temperatura | Aleatoriedad dentro de los tokens muestreados | 0.0 a 2.0 (predeterminado 1.0) | Baja para la extracción de reclamaciones, predeterminada para el chat abierto |
| Top-P | Corte por probabilidad acumulada | 0.0 a 1.0 | Valores más ajustados para una redacción enfocada y previsible |
| Top-K | Número de tokens candidatos principales | Entero (fijo en 64 en Gemini 3.5 Flash) | Valores bajos para acotar la elección de vocabulario |
| Máximo de tokens de salida | Presupuesto total de tokens generados | Número de tokens (100 tokens, aprox. 60 a 80 palabras) | Dimensionado por encima de las necesidades de pensamiento más la respuesta visible |
| Secuencias de parada | Textos exactos que detienen la salida | Lista de cadenas sensible a mayúsculas | Plantillas estructuradas o diálogos de un solo turno |
| Filtros de seguridad configurables | Bloqueo de daños en la salida generada | Cuatro categorías de daño, gravedad o probabilidad | Umbrales más estrictos para el chat de cara al cliente |

## Cómo funciona en la práctica

La aseguradora divide su configuración compartida en dos perfiles de carga de trabajo, probados en Agent Studio y registrados en plantillas de despliegue.

```text
Perfil de carga A: resumidor para ajustadores de reclamaciones (modelo anterior a 3.6)
- temperature: 0.0 (minimizar variación entre revisiones de reclamaciones)
- topP: 0.85, topK: 20 (mantener enfocado el vocabulario)
- maxOutputTokens: 1200 (espacio para campos estructurados sin corte MAX_TOKENS)
- responseMimeType: application/json (aplicar un esquema legible por máquina)
- safetySettings: BLOCK_MEDIUM_AND_ABOVE en las 4 categorías de daño
-> Resultado: resúmenes de reclamaciones JSON coherentes; los términos médicos poco frecuentes se validan mediante pruebas

Perfil de carga B: asistente de chat de bienestar para empleados
- temperature: 1.0 (valor inicial recomendado para respuestas naturales)
- maxOutputTokens: 600 (se reduce el presupuesto de pensamiento para que la respuesta visible no quede vacía)
- stopSequences: ["END_TURN"]
- safetySettings: BLOCK_LOW_AND_ABOVE para discurso de odio y acoso
-> Resultado: tono conversacional con bloqueo estricto de respuestas perjudiciales
```

Al probar ambos perfiles, el responsable de ingeniería también revisa `finishReason` en los registros, para que cualquier evento `MAX_TOKENS` o `SAFETY` dispare una alerta en lugar de mostrar una pantalla en blanco a los usuarios finales.

:::predict La aseguradora reduce la variabilidad del muestreo y ahora obtiene el mismo límite de póliza incorrecto en cada ejecución. ¿Ha mejorado el cambio la precisión factual?
El resultado es más coherente, pero el límite sigue fallando la comprobación de referencia. Compare el pasaje recuperado con la póliza aprobada y valide el valor frente a ella. Mida la coherencia y la precisión por separado.
:::

:::warning Errores comunes
- **Pasar parámetros de muestreo heredados a modelos más recientes.** Gemini 3.6 Flash y posteriores ignoran los valores personalizados de `temperature`, `topP` y `topK`, y devuelven un error si se envían `frequencyPenalty` o `presencePenalty`.
- **Dejar sin margen a los modelos con razonamiento con un maxOutputTokens bajo.** Como `maxOutputTokens` cuenta tanto los tokens de pensamiento como el texto final, un límite demasiado ajustado puede producir respuestas vacías con `finishReason` en `MAX_TOKENS`.
- **Confiar en la temperatura 0 o en la semilla para lograr un determinismo estricto.** Incluso con `temperature` en `0` o con una `seed` fija, pueden aparecer pequeñas variaciones en la salida.
- **Suponer que los filtros de contenido configurables revisan los prompts del usuario.** Estos filtros revisan las respuestas generadas; combínelos con instrucciones del sistema, comprobaciones de prompts o capas de seguridad dedicadas si los prompts entrantes no son de confianza.
- **Dejar sin probar los umbrales de seguridad.** Los umbrales demasiado estrictos pueden bloquear términos médicos o de seguros inocuos, mientras que `OFF` (valor predeterminado de Gemini API para `gemini-3.5-flash` y modelos posteriores) deja desactivado el bloqueo configurable de respuestas, salvo que se configure explícitamente. Compruebe los ajustes de consola o API del modelo y la versión concretos.
:::

:::exam-lens Enfoque del examen
- Explique cómo interactúan Top-K, Top-P y la temperatura durante la selección de tokens, y cuándo conviene usar valores más bajos o más altos.
- Sepa qué cuenta `maxOutputTokens` (incluidos los tokens de pensamiento en los modelos con razonamiento), cómo funcionan las `stopSequences` y qué fuerza `responseMimeType`.
- Distinga los filtros de seguridad no configurables (`PROHIBITED_CONTENT`, `SPII`), los filtros de contenido configurables (discurso de odio, acoso, contenido sexualmente explícito, contenido peligroso) y el filtro de citas (`RECITATION`).
- Conozca la diferencia entre los métodos de bloqueo `SEVERITY` y `PROBABILITY` y el significado de los valores de `finishReason`, como `STOP`, `MAX_TOKENS` y `SAFETY`.
:::

## Resumen

- Top-K, Top-P y la temperatura controlan la aleatoriedad en los modelos que admiten muestreo personalizado, con `1.0` como temperatura predeterminada recomendada.
- Gemini 3.6 Flash y posteriores ignoran la configuración de muestreo personalizada y rechazan los parámetros de penalización, así que compruebe la compatibilidad del modelo antes de ajustarlo.
- `maxOutputTokens` limita la longitud de la respuesta e incluye los tokens de pensamiento interno en los modelos con razonamiento, mientras que `stopSequences` detiene la generación ante cadenas exactas.
- Los filtros no configurables bloquean automáticamente el CSAM y la SPII, mientras que los filtros configurables permiten ajustar los umbrales en cuatro categorías de daño.
- Pruebe siempre las combinaciones de parámetros y filtros con prompts reales de su dominio, y supervise `finishReason` y `promptFeedback` en producción.
