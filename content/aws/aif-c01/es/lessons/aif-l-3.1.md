---
id: aif-l-3.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: es
title: 'Diseño de aplicaciones con FM: selección de modelo, parámetros de inferencia, costo de personalización y agentes'
summary: Cómo elegir un modelo fundacional, qué hacen la temperatura, el top P y los límites de longitud, cómo ayuda la caché de prompts, cómo
  se comparan el preentrenamiento, el ajuste fino, el aprendizaje en contexto, RAG y la destilación en costo, y dónde encajan los agentes.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Inference request parameters (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - temperature
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/prompt-caching.html
  title: Prompt caching (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - prompt caching
  - cache checkpoint
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/custom-models.html
  title: Customize your model (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - distillation
  - fine-tuning
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/agents.html
  title: Amazon Bedrock Agents
  checked: 2026-11-24
  expect:
  - agents
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - prompt caching
  - in-context learning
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
El equipo digital de un banco está construyendo un asistente para sus gestores de relación con clientes. Debe responder preguntas sobre las normas internas de productos, resumir notas largas de reuniones con clientes, trabajar en inglés y en español, y responder en menos de tres segundos. El primer prototipo usó el modelo más grande disponible con la configuración por defecto: las respuestas eran buenas pero lentas y caras, y a veces "creativas" con los tipos de interés. El líder técnico recibe un ticket de revisión de diseño: "Elija el modelo y la configuración adecuados, decida cómo personalizarlo y estime el costo de cada opción".
:::

## Lo que necesita saber
### Criterios de selección de un modelo fundacional

La guía del examen enumera los criterios principales:

- **Costo**: precio por token de entrada y de salida (o por imagen), con su volumen previsto.
- **Modalidad**: solo texto, imágenes, audio, video, embeddings o multimodal.
- **Latencia**: tiempo hasta el primer token y tiempo total de respuesta. Los modelos más pequeños suelen ser más rápidos.
- **Soporte multilingüe**: calidad en cada idioma que necesite, no solo "soporta español".
- **Tamaño y complejidad del modelo**: más parámetros suele significar mejor razonamiento, pero también más costo y latencia.
- **Personalización**: si el modelo admite ajuste fino o destilación cuando el prompt no basta.
- **Longitud de entrada y de salida**: la ventana de contexto y el máximo de tokens de salida.
- **Caché de prompts**: si el modelo admite guardar en caché los prefijos de prompt repetidos para reducir costo y latencia.

### Parámetros de inferencia

Los parámetros de inferencia cambian la forma en que el modelo elige cada token siguiente. Amazon Bedrock los documenta por modelo; los habituales son:

| Parámetro | Efecto | Uso típico |
|---|---|---|
| Temperatura | Valores altos hacen la salida más aleatoria y variada; valores bajos la hacen más concentrada y predecible | Bajo para hechos y normas; alto para lluvia de ideas |
| Top P | Limita las opciones a los tokens más probables cuyas probabilidades suman P | Bajo para respuestas concentradas |
| Top K | Limita las opciones a los K tokens más probables | Bajo para respuestas concentradas |
| Longitud máxima (max tokens) | Limita el número de tokens de salida | Controla el costo, la latencia y la verbosidad |
| Secuencias de parada | Cadenas que terminan la generación al aparecer | Parar al final de un campo o de una sección |

La longitud de la entrada también importa: un prompt más largo cuesta más y tarda más en procesarse. Para las respuestas sobre normas de producto del banco, una temperatura baja reduce los números inventados. Para los resúmenes de reuniones, un límite de longitud de salida mantiene los resúmenes cortos y baratos.

### Caché de prompts

La **caché de prompts** en Amazon Bedrock permite que los modelos compatibles reutilicen un prefijo de prompt que se repite entre solicitudes, como instrucciones de sistema largas o un documento de referencia. Reduce la latencia y el costo de los tokens de entrada. Se marca un **punto de control de caché** después de la parte estática del prompt; la caché tiene un tiempo de vida (muchos modelos admiten cinco minutos) que se reinicia con cada acierto. Mantenga el contenido estático al principio del prompt y el contenido variable al final.

### Enfoques de personalización y su costo

| Enfoque | Qué cambia | Perfil de costo | Encaja cuando |
|---|---|---|---|
| Aprendizaje en contexto (prompting, ejemplos few-shot) | Nada del modelo; los ejemplos y las instrucciones van en el prompt | Costo inicial más bajo; más tokens de entrada por llamada | Primera opción; rápido de cambiar |
| RAG | Nada del modelo; se recuperan documentos relevantes y se añaden al prompt | Moderado: embeddings, almacén vectorial, recuperación en cada llamada | Las respuestas deben usar documentos actuales o privados |
| Ajuste fino (fine-tuning) | Se ajustan los pesos del modelo con ejemplos etiquetados | Costo de entrenamiento por token procesado, almacenamiento del modelo, a menudo alojamiento dedicado | Estilo, formato o comportamiento en la tarea que el prompting no consigue |
| Destilación | Un modelo alumno más pequeño se ajusta con las respuestas de un modelo maestro más grande | Costo de entrenamiento y después una inferencia más barata y rápida | Volumen alto donde un modelo pequeño debe igualar a uno grande en una tarea |
| Preentrenamiento continuo | El modelo se entrena más con texto de dominio grande y sin etiquetar | Costo de entrenamiento alto | Vocabulario especializado o conocimiento de dominio |
| Preentrenamiento desde cero | Un modelo nuevo construido con datos masivos | El más alto con diferencia | Rara vez justificado fuera de los proveedores de modelos |

La regla general: empiece con prompting, añada RAG para el conocimiento, considere el ajuste fino o la destilación para el comportamiento y el costo a escala, y deje el preentrenamiento a los proveedores de modelos.

### Agentes de IA y sus aplicaciones de negocio

Un **agente de IA** usa un FM para planear pasos y llamar a herramientas para completar una tarea, no solo para responder una pregunta. Las aplicaciones de negocio incluyen agentes de atención al cliente que modifican pedidos, agentes de TI que restablecen accesos o abren tickets, agentes financieros que concilian facturas, y agentes de investigación que reúnen y resumen información. Los agentes aportan valor cuando una tarea necesita varios pasos entre sistemas. También añaden riesgo, porque actúan, así que necesitan herramientas limitadas, aprobaciones y registros.

## Cómo funciona en la práctica

El líder técnico hace una pequeña comparativa con 150 preguntas reales y 30 notas de reuniones en ambos idiomas.

```text
Comparativa de modelos (revisión de diseño DR-114), mismos prompts, temperatura 0.2

Modelo        Calidad (calificada)  Calidad ES  Latencia p50  Costo por 1.000 solicitudes
Grande        94%                   93%         6,8 s         alto
Mediano       92%                   91%         2,1 s         medio
Pequeño       81%                   74%         0,9 s         bajo

Decisión: modelo mediano
  Ajustes: temperatura 0.2, top P 0.9, max tokens 400 (respuestas), 250 (resúmenes)
  Secuencia de parada: "</answer>"
  Caché de prompts: punto de control después del prompt de sistema de 3.500 tokens + resumen de normas de producto
  Conocimiento: RAG sobre la biblioteca de normas de producto (las respuestas citan el ID de la norma)
  Personalización: ninguna por ahora; reconsiderar la destilación si el volumen supera 1 M de solicitudes al mes
```

### Por qué no ajustar ahora

Los errores con los tipos de interés venían de que el modelo adivinaba números que no tenía. El ajuste fino le enseñaría las normas tal como estaban en la fecha de entrenamiento, y cada cambio de tipos exigiría reentrenar. RAG recupera el documento de normas vigente para cada pregunta, así que las actualizaciones son un cambio de documento, no un trabajo de entrenamiento. El ajuste fino tendría sentido más adelante si el equipo necesita un estilo de respuesta fijo que el prompting no consiga mantener.

### Efecto de los ajustes

Con temperatura 0,2 el modelo se ajusta de cerca a las normas recuperadas. El límite de 400 tokens corta las respuestas largas y habladoras, lo que redujo aún más la latencia p50 y bajó los tokens de salida por llamada en alrededor de un tercio. El prompt de sistema en caché se lee desde la caché en la mayoría de las llamadas, así que la gran parte fija de cada prompt cuesta menos y se procesa más rápido.

:::predict En la evaluación comparativa, el modelo grande obtiene un 94 % pero tarda 6.8 segundos, mientras que el modelo mediano obtiene un 92 % y responde en 2.1 segundos frente a un objetivo de tres segundos. ¿Cuál debería elegir el equipo para el diseño actual?
Elegir el modelo mediano porque cumple el objetivo de respuesta y su calidad medida está cerca de la del modelo grande, con un costo menor. Mantener el conjunto de pruebas y las calificaciones por idioma, y reconsiderar la elección si cambia un requisito del negocio o la supervisión muestra una calidad inferior al umbral acordado.
:::

:::warning Errores comunes
- **Elegir el modelo más grande por defecto.** Pruebe con sus propios datos; un modelo mediano puede cumplir el listón con menos costo y latencia.
- **Subir la temperatura en tareas de hechos.** Una temperatura más alta añade aleatoriedad y puede aumentar los detalles inventados.
- **Ajustar el modelo para añadir hechos cambiantes.** Usa RAG para el conocimiento que cambia; ajusta para el comportamiento y el formato.
- **Poner el texto variable antes del texto estático.** La caché de prompts funciona sobre un prefijo estable; cambiar el inicio rompe la caché.
- **Tratar los agentes como chatbots.** Los agentes actúan mediante herramientas y necesitan controles sobre lo que pueden hacer.
:::

:::exam-lens Enfoque del examen
- Elegir un FM usando costo, modalidad, latencia, idiomas, tamaño, personalización, longitud de entrada y salida, y caché de prompts.
- Explicar el efecto de la temperatura, el top P, el top K, la longitud máxima y las secuencias de parada.
- Ordenar los enfoques de personalización por costo: aprendizaje en contexto, RAG, ajuste fino, destilación y preentrenamiento.
- Describir qué son los agentes de IA y nombrar aplicaciones de negocio.
:::

## Resumen

- Seleccione modelos según la calidad, la latencia y el costo medidos en sus idiomas, no solo por el tamaño.
- Una temperatura baja da una salida concentrada y repetible; el máximo de tokens controla la longitud, el costo y la latencia.
- La caché de prompts reutiliza un prefijo estático del prompt para reducir costo y latencia.
- El prompting y RAG son baratos y flexibles; el ajuste fino y la destilación cuestan más al inicio; el preentrenamiento cuesta más.
- Los agentes planean y actúan mediante herramientas para completar tareas de negocio de varios pasos.
