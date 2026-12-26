---
id: gail-l-1.4
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.4
lang: es
title: 'Los modelos de base de Google: Gemini, Gemma, Veo y casos de uso multimodales'
summary: Cómo elegir entre las familias de modelos Gemini, Gemma, Veo, Lyria y Embedding de Google en Gemini Enterprise Agent Platform, y cómo
  diseñar prompts multimodales eficaces.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - deep work in complex
  - long-horizon coding and autonomous
  - Generates full-length music tracks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/open-models/use-gemma
  title: Use Gemma open models
  checked: 2026-12-13
  expect:
  - available in several sizes
  - Mobile devices and laptops
  - trained with human language
- url: https://gemma.ai/
  title: Gemma Documentation
  checked: 2026-12-13
  expect:
  - Our most capable open models
  - Quantization-Aware Training
  - Tool calling
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/video/overview
  title: Generate videos with Agent Platform
  checked: 2026-12-13
  expect:
  - Text to video
  - First and last frames
  - reproducible video outputs
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
  title: Design multimodal prompts
  checked: 2026-12-13
  expect:
  - Clear and detailed prompts
  - Specify the output format
  - degree of randomness
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - gemini-live-2.5-flash-native-audio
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
Un conglomerado de bienes de consumo y medios quiere estandarizar su cartera de modelos de base en cuatro equipos distintos. Su grupo jurídico necesita razonamiento profundo sobre contratos masivos con proveedores. Su equipo de marketing digital necesita imágenes de producto con personajes consistentes y videos de campaña cortos de 1080p o 4K generados a partir de fotos de referencia de la marca. Su grupo de atención al cliente quiere un chatbot rápido y de bajo costo con voz de texto a voz natural. Por último, su unidad de ingeniería de campo necesita un modelo abierto compacto que se ejecute localmente en portátiles resistentes en almacenes sin conexión. La dirección debe asociar cada caso de uso con la familia de modelos de Google adecuada y establecer pautas prácticas para el prompting multimodal.
:::

## Lo que necesita saber

### Gemini: multimodal, de contexto largo y variantes especializadas

Gemini es la familia insignia de modelos de base multimodales de Google, diseñada para comprender y generar contenido a partir de texto, código, imágenes, audio y video. Dentro de Gemini Enterprise Agent Platform, los modelos Gemini abarcan niveles distintos de capacidad y precio para que los equipos nunca paguen de más por el cómputo:

- **Modelos de vanguardia y Pro para razonamiento.** `Gemini 4 Argon` y `Gemini 4 Carbon` destacan en el trabajo profundo con tareas complejas del mundo real. Argon permite generar salidas largas de hasta 1 millón de tokens. Las variantes defensivas de ciberseguridad de `Gemini 4 Argon`, `Gemini 4 Carbon` y `Gemini 4 Neon` están disponibles mediante lista de permitidos. Google documenta una ventana de contexto de 1 millón de tokens para Gemini 4 Hydrogen y Gemini 3.1 Pro en Preview. Gemini 2.5 Pro se retiró el 20 de octubre de 2026.
- **Niveles de trabajo intensivo y de velocidad.** `Gemini 3.8 Flash` está diseñado para programación de horizonte largo y agentes autónomos; `Gemini 4 Hydrogen` y `Gemini 3.5 Flash` ofrecen ejecución agéntica rápida y uso de herramientas; y `Gemini 3.1 Flash-Lite` y `Gemini 3.5 Flash-Lite` atienden tráfico de alto volumen, sensible a la latencia y eficiente en costo.
- **Modelos de voz en vivo y de habla.** `Gemini 3.8 Live` admite interacciones de audio conversacional en tiempo real. La versión de audio nativo de Gemini 2.5 Flash se retiró el 13 de diciembre de 2026 y debe tratarse como histórica, mientras que `Gemini 3.8 Flash TTS` y `Gemini 3.8 Flash-Lite TTS` proporcionan síntesis de texto a voz expresiva.
- **Modelos de imagen de Gemini.** Para la creación y edición visual, Google ofrece `Gemini Nano Banana 2.1`, `Gemini 3.1 Flash Image`, `Gemini 3.1 Flash-Lite Image` (`Nano Banana 2 Lite`), `Gemini 3 Pro Image` (composición mejorada con razonamiento, renderizado legible de texto y consistencia de personajes en hasta 14 entradas de referencia) y `Gemini 2.5 Flash Image`, programado para retirarse el 15 de marzo de 2027. Google indica Gemini 3.1 Flash-Lite Image como reemplazo. Todos los modelos Gemini admiten más de 100 idiomas.

Cuando los equipos llaman a Gemini con imágenes, PDF, audio o video, la calidad del prompt importa. La guía de diseño de prompts multimodales de Google recomienda cuatro prácticas: dar instrucciones claras y detalladas (por ejemplo, pedir que el modelo convierta las horas y ciudades de un panel de aeropuerto en una lista, en lugar de describir el panel de forma general), incluir ejemplos few-shot para fijar el formato, dividir las tareas de razonamiento visual complejo en instrucciones paso a paso y especificar formatos de salida Markdown o JSON. Los equipos también pueden ajustar parámetros de muestreo como la parámetros de muestreo como temperature y top-P solo cuando el modelo elegido los admita. Google sugiere comenzar con temperature 0.4 en la mayoría de los casos y reducirla si se observan alucinaciones claras; los valores predeterminados y los controles disponibles varían según el modelo, y verificar que el Agent Platform Service Agent tenga `roles/storage.objectViewer` al leer entradas multimedia `gs://`.

### Gemma: modelos abiertos ligeros para un despliegue flexible

Gemma es una familia de modelos de IA generativa ligeros de pesos abiertos, creados con la misma investigación y tecnología que Gemini y pensados para organizaciones que quieren control directo sobre los pesos, la personalización o la ubicación del alojamiento. Como Gemma es de pesos abiertos y está disponible en varios tamaños, los equipos pueden desplegarlo en Gemini Enterprise Agent Platform, en Google Kubernetes Engine (mediante vLLM o JetStream), en pipelines de inferencia de Dataflow o localmente en portátiles, computadoras de escritorio y dispositivos móviles con herramientas como Ollama, llama.cpp, LM Studio o Hugging Face Transformers.

Los modelos Gemma se distribuyen en versiones preentrenadas (base, que requieren ajuste), ajustadas a instrucciones (listas para prompts conversacionales) y versiones de ajuste mixto, junto con capacidades avanzadas como el entrenamiento con conciencia de cuantización y la llamada a herramientas:

- **Gemma general y multimodal.** `Gemma 4` (variantes de 31B, 26B A4B, E4B y E2B) admite entradas de texto e imagen en todas las variantes, además de audio en las variantes compactas de borde E4B y E2B. `Gemma 3` ofrece una ventana de contexto de 128K con entrada de texto e imagen en más de 140 idiomas, mientras que `Gemma 3n` (E4B y E2B) añade entrada de video y audio para dispositivos de bajos recursos.
- **Variantes de Gemma específicas por tarea.** Google ofrece modelos abiertos especializados, como `CodeGemma` (completado y generación de código), `PaliGemma` y `PaliGemma 2` (descripción de imágenes y preguntas y respuestas visuales), `ShieldGemma 2` (evaluación de seguridad de texto e imagen), `TranslateGemma` (traducción en 55 idiomas), `FunctionGemma` (llamada a funciones especializada), `EmbeddingGemma` (embeddings) y las variantes orientadas a la salud `MedGemma`, `MedSigLIP` y `TxGemma`.

### Veo, Gemini Omni, Lyria y embeddings

Para cargas de trabajo dedicadas de video, música y audio, y recuperación vectorial, Google complementa Gemini y Gemma con familias de modelos enfocadas en Gemini Enterprise Agent Platform:

- **Generación de video (`Veo` y `Gemini Omni`).** `Veo 3.1 Generate`, `Veo 3.1 Fast` y `Veo 3.1 Lite preview` crean videos de alta calidad a partir de prompts de texto e imágenes de referencia, con distintos niveles de latencia y costo. `Gemini Omni 1.2 Flash` genera y edita de forma conversacional videos de 3 a 15 segundos en resolución 360p, 720p, 1080p o 4K, junto con respuestas de texto. Las capacidades clave en Agent Platform Media Studio y las API incluyen texto a video, imagen del primer fotograma a video, primer y último fotograma a video, generación a partir de referencias, extensión, edición y escalado de videos, además de `generation_config.seed` para salidas de video reproducibles y `labels` de facturación personalizados.
- **Música y audio (`Lyria`).** `Lyria 3 Pro` (Preview) genera pistas musicales completas a partir de prompts de texto e imagen, `Lyria 3 Clip` (Preview) genera clips de audio de 30 segundos, y `Lyria 2` genera música a partir de prompts de texto.
- **Embeddings (`Embeddings for Text` y `Multimodal Embeddings`).** Convierten texto e imágenes en vectores para la búsqueda semántica, la clasificación y la agrupación en más de 100 idiomas.

### Asociar una familia de modelos con un caso de uso de negocio

Elegir la familia de modelos de Google adecuada comienza con cuatro preguntas: ¿el equipo necesita una API gestionada o pesos locales o autoalojados? ¿Qué modalidades entran y salen? ¿Qué tamaño tiene la ventana de contexto? ¿Y el rendimiento requiere la eficiencia de costo de Flash-Lite o el razonamiento de vanguardia?

| Familia de modelos | Modalidades admitidas | Modelo de alojamiento y control | Casos de uso de negocio más adecuados |
|---|---|---|---|
| Gemini (texto y multimodal) | Texto, código, imagen, audio, video, entrada PDF; salida de texto y audio | API totalmente gestionada en Agent Platform | Razonamiento profundo (contexto de 1M), agentes autónomos, chatbots, voz en vivo |
| Modelos de imagen de Gemini | Texto y hasta 14 imágenes de referencia de entrada; salida de imagen de alta resolución | API totalmente gestionada en Agent Platform | Recursos visuales de producto, edición de campañas de varios turnos, consistencia de personajes |
| Gemma | Entrada de texto, imagen, audio y video (varía según la variante); salida de texto o embedding | Pesos abiertos en Agent Platform, GKE o dispositivos de borde locales | Apps locales sin conexión para portátiles o móviles, ajuste PEFT personalizado, tareas de dominio especializado |
| Veo y Gemini Omni | Texto y fotogramas o videos de referencia de entrada; salida de video de 360p a 4K | Media Studio y API gestionadas en Agent Platform | Clips de video de marketing, de guion gráfico a video, escalado y edición |
| Embeddings y Lyria | Vectores de texto o imagen (Embeddings); texto o imagen a música (Lyria) | API gestionadas en Agent Platform | Búsqueda semántica y RAG (Embeddings); bandas sonoras de marca (Lyria) |

## Cómo funciona en la práctica

El conglomerado de bienes de consumo asigna cada uno de sus cuatro equipos a una familia de modelos adecuada y prueba un refinamiento de prompts multimodales para su revisión del catálogo visual.

```text
Asignación de cartera y refinamiento de prompts multimodales

1. Asignación de equipos a modelos
   * Revisión de contratos legales       -> Gemini 4 Hydrogen (contexto de 1M tokens)
   * Imagen + vídeo de marketing     -> Gemini 3 Pro Image (hasta 14 referencias) + Veo 3.1 / Omni 1.2 Flash
   * Chat de clientes + agente de voz -> Gemini 3.1 Flash-Lite + Gemini 3.8 Live / Flash TTS
   * Herramienta para laptop de ingeniero de campo -> Gemma 4 E4B (ajustado a instrucciones, local mediante Ollama/llama.cpp)

2. Resolución de problemas de prompt multimodal (foto de inspección de empaque)
   Prompt inicial  : "Describe esta etiqueta de producto."
   Problema         : Devuelve un párrafo genérico en lugar de campos estructurados.
   Prompt refinado  : "Analiza el nombre del producto, el peso neto y la lista de alérgenos de esta imagen
                      al formato JSON. Piensa paso a paso si algún texto está parcialmente oculto."
   Configuración de muestreo : Usar solo controles compatibles con el modelo seleccionado; validar los campos JSON requeridos en la aplicación.
   Comprobación de almacenamiento   : Conceder el rol roles/storage.objectViewer al Agent Platform Service Agent para URI gs://.
```

Al hacer coincidir cada carga de trabajo con su modalidad y su nivel de alojamiento exactos, la empresa evita ejecutar modelos de vanguardia pesados para chat de alto volumen y ofrece a los ingenieros de campo capacidad sin conexión mediante Gemma 4 E4B.

:::predict La campaña necesita una descripción de una foto proporcionada y un nuevo clip de vídeo basado en un guion gráfico aprobado. ¿Puede una sola prueba de comprensión de imágenes calificar ambas tareas?
Pruebe la descripción de la foto frente a los detalles visibles. Evalúe por separado el vídeo generado con respecto al movimiento, la coherencia y el cumplimiento del guion gráfico. Comprender una imagen proporcionada no demuestra capacidad para generar vídeo.
:::

:::warning Errores comunes
- **Usar un modelo de razonamiento insignia para un chat simple de alto volumen.** Los modelos de vanguardia como Gemini 4 Argon destacan en el razonamiento legal o financiero complejo, mientras que los modelos Flash-Lite mantienen el tráfico de alto volumen rápido y asequible.
- **Desplegar Gemma preentrenado sin ajustar.** Las variantes base preentrenadas de Gemma no están entrenadas para seguir instrucciones de chat; utilice las variantes ajustadas a instrucciones, listas para usar, o ajuste primero el modelo base preentrenado.
- **Escribir prompts multimodales vagos.** Pedir a un modelo que simplemente describa una imagen produce prosa; indique explícitamente los campos requeridos, el formato JSON o Markdown y el razonamiento paso a paso.
- **Suponer que todos los modelos admiten controles de muestreo.** Consulte la documentación del modelo antes de configurar temperature, top-P o top-K. Google documenta modelos que ignoran los valores de muestreo personalizados.
- **Olvidar los permisos de Cloud Storage para los archivos multimedia.** Las solicitudes multimodales `gs://` fallan con HTTP 403 a menos que el Agent Platform Service Agent (y el llamador de la Interactions API) tenga `roles/storage.objectViewer`.
:::

:::exam-lens Enfoque del examen
- Conozca los niveles de Gemini en Agent Platform: modelos de vanguardia y Pro (Argon admite hasta 1 millón de tokens de salida; Hydrogen tiene una ventana de contexto de entrada de 1 millón), Flash como caballo de batalla, Flash-Lite para eficiencia de costo, modelos de voz y TTS en vivo, y modelos de imagen de Gemini.
- Entienda que Gemma es la familia de modelos abiertos de pesos ligeros de Google que se ejecuta en Agent Platform, GKE o dispositivos de borde locales, incluidas variantes especializadas como CodeGemma, PaliGemma, ShieldGemma 2 y MedGemma.
- Reconozca Veo 3.1 y Gemini Omni 1.2 Flash para la generación, edición y escalado de video (además de `generation_config.seed` para la reproducibilidad), Lyria para la generación de música y Embeddings para la recuperación semántica.
- Aplique las buenas prácticas de diseño de prompts multimodales: instrucciones específicas, ejemplos few-shot, descomposición en tareas, reglas de formato de salida y controles de muestreo según el modelo.
- Asocie escenarios de negocio con familias de modelos según modalidad, latencia, costo, longitud de contexto y necesidades de pesos abiertos frente a API gestionada.
:::

## Resumen

- Gemini ofrece modelos multimodales gestionados en niveles de razonamiento de vanguardia; Argon admite hasta 1 millón de tokens de salida y Hydrogen tiene una ventana de contexto de entrada de 1 millón. También ofrece niveles Flash-Lite de alta velocidad, voz y TTS en tiempo real, y generación y edición de imágenes.
- Gemma ofrece modelos de pesos abiertos en tamaños que van desde dispositivos de borde (E2B y E4B) hasta clústeres de servidores (27B y 31B), junto con variantes de dominio para código, visión, seguridad, traducción y salud.
- Veo 3.1 y Gemini Omni 1.2 Flash generan, extienden, editan y escalan videos a partir de texto o fotogramas de referencia, mientras que Lyria crea pistas musicales y Embeddings impulsa la búsqueda vectorial.
- Los prompts multimodales eficaces combinan instrucciones claras, ejemplos few-shot, descomposición paso a paso y formatos de salida explícitos. Use parámetros de muestreo solo si el modelo elegido los admite y no suponga que garantizan resultados deterministas.
- Asociar cada unidad de negocio con la familia de modelos adecuada optimiza el costo, la latencia, la gobernanza de datos y la flexibilidad de despliegue entre la nube y el borde.
