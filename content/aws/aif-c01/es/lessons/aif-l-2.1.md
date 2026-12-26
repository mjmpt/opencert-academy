---
id: aif-l-2.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.1
lang: es
title: 'Conceptos de IA generativa: tokens, embeddings, transformers, ciclo de vida de los FM y precios por token'
summary: Los bloques básicos de la IA generativa (tokens, fragmentación, embeddings, vectores, transformers, modelos multimodales y de difusión),
  el ciclo de vida de un modelo fundacional, cómo funciona el precio por token y qué significa la ingeniería de contexto.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - token-based pricing
  - context engineering
  - diffusion models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
- url: https://aws.amazon.com/bedrock/pricing/
  title: Amazon Bedrock pricing
  checked: 2026-11-24
  expect:
  - input tokens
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
El equipo de soporte de una empresa de software quiere un asistente que responda las preguntas de los clientes a partir de 4.000 páginas de manuales de producto. El controller de finanzas ha visto la primera factura de un piloto de dos semanas y pregunta por qué la factura se ha triplicado cuando el equipo "solo añadió los manuales al prompt". La responsable de ingeniería también oye palabras como "tokens", "embeddings" y "ventana de contexto" en cada reunión y no sabe explicárselas a finanzas. Abre un ticket para el arquitecto de nube: "Explique los fundamentos de la IA generativa, cómo nos facturan y cómo podemos controlar el costo sin perjudicar la calidad".
:::

## Lo que necesita saber
### Tokens

Un **token** es la unidad de texto que un modelo de lenguaje lee y escribe. Suele ser una palabra o parte de una palabra, más los signos de puntuación. Una regla aproximada para el inglés es que un token equivale a unas tres cuartas partes de una palabra, pero cada modelo tiene su propio tokenizador, así que los recuentos cambian entre modelos. Cada solicitud tiene **tokens de entrada** (el prompt, incluidas las instrucciones y los documentos que pegue) y **tokens de salida** (la respuesta del modelo).

Cada modelo tiene una **ventana de contexto**: el número máximo de tokens que puede considerar en una solicitud, entrada y salida juntos. Un contexto más largo permite incluir más material, pero cuesta más y puede hacer el modelo más lento.

### Fragmentación

Los documentos grandes no caben en un prompt, y enviarlos todos cada vez es un desperdicio. La **fragmentación (chunking)** divide los documentos en piezas más pequeñas, por ejemplo de unos cientos de tokens cada una, a menudo con cierto solapamiento. Cada fragmento puede indexarse, y solo se envían al modelo los fragmentos relevantes. Amazon Bedrock Knowledge Bases ofrece estrategias de fragmentación como la de tamaño fijo, la jerárquica y la semántica.

### Embeddings y vectores

Un **embedding** es una lista de números (un **vector**) que representa el significado de un fragmento de texto, una imagen u otro dato. Lo produce un **modelo de embeddings**. Los textos con un significado parecido obtienen vectores cercanos entre sí, aunque no compartan palabras. "¿Cómo restablezco mi contraseña?" y "Olvidé mi acceso" quedan cerca. Los vectores se guardan en una **base de datos vectorial** y se buscan por similitud. Así es como un sistema encuentra el fragmento de manual correcto para una pregunta.

### Transformers, LLM y modelos fundacionales

- Un **transformer** es la arquitectura de red neuronal que está detrás de los LLM modernos. Su idea clave, la **atención**, permite al modelo ponderar cuánto se relaciona cada token de la entrada con todos los demás, así que captura el contexto en textos largos.
- Un **modelo de lenguaje grande (LLM)** es un transformer entrenado con enormes cantidades de texto para predecir el siguiente token. Ese objetivo sencillo, a gran escala, le da la capacidad de responder, resumir, traducir y escribir código.
- Un **modelo fundacional (FM)** es un modelo grande preentrenado con datos amplios que puede adaptarse a muchas tareas. Los LLM son un tipo de FM.
- Un **modelo multimodal** acepta o produce más de un tipo de dato, como texto e imágenes juntos: describir una foto o responder una pregunta sobre un gráfico.
- Un **modelo de difusión** genera imágenes (y otros medios) aprendiendo a eliminar el ruido paso a paso. Parte de ruido aleatorio y lo refina hasta obtener una imagen que coincida con el prompt de texto.

### Ingeniería de prompts en una línea

La **ingeniería de prompts** consiste en diseñar la entrada (instrucciones, contexto, ejemplos, formato) para que el modelo dé resultados útiles. Se trata en profundidad en el dominio 3.

### Casos de uso habituales de la IA generativa

Generación de texto, imágenes, video y audio; resúmenes; asistentes y chatbots de IA; traducción; generación de código; agentes de atención al cliente; búsqueda semántica; motores de recomendación.

### El ciclo de vida del modelo fundacional

| Etapa | Qué ocurre |
|---|---|
| Selección de datos | Elegir y limpiar datos de entrenamiento grandes y diversos |
| Selección del modelo | Elegir una arquitectura o un FM existente que encaje con la tarea |
| Preentrenamiento | Entrenar con datos amplios sin etiquetar (muy costoso, lo hacen los proveedores de modelos) |
| Ajuste fino | Adaptar el modelo con datos más pequeños de la tarea o del dominio |
| Evaluación | Probar la calidad, la seguridad y el costo frente a benchmarks y sus propios datos |
| Despliegue | Ponerlo disponible mediante una API o un endpoint |
| Retroalimentación | Recoger valoraciones y errores de los usuarios para mejorar los prompts, los datos o el modelo |

### Precio por token

La mayoría de los FM administrados, incluidos los modelos bajo demanda de Amazon Bedrock, se cobran **por token**, con precios separados para los tokens de entrada y los de salida. Los tokens de salida suelen costar más por token que los de entrada. Eso tiene efectos directos:

- **Los prompts largos cuestan dinero en cada llamada.** Pegar un manual de 30.000 tokens en cada pregunta factura 30.000 tokens de entrada por pregunta.
- **Las respuestas largas cuestan más y tardan más.** La salida se genera token a token, así que la latencia crece con la longitud de la respuesta.
- **Los modelos más grandes suelen costar más por token** y responder más lento que los pequeños.

### Ingeniería de contexto

La **ingeniería de contexto** consiste en decidir qué entra en la ventana de contexto del modelo en cada solicitud: las instrucciones del sistema, los fragmentos recuperados relevantes, el historial de la conversación, los resultados de las herramientas y la pregunta del usuario. Una buena ingeniería de contexto da al modelo exactamente lo que necesita y nada más. Mejora la precisión (menos ruido, menos contradicciones), baja el costo (menos tokens de entrada) y reduce la latencia.

## Cómo funciona en la práctica

El arquitecto saca los recuentos de tokens de los registros del piloto y compara dos diseños.

```text
Diseño A del piloto: sección completa del manual pegada en cada prompt
  Instrucciones del sistema    800 tokens
  Secciones del manual pegadas 28.000 tokens
  Pregunta                      60 tokens
  Respuesta                    400 tokens
  Por pregunta: 28.860 de entrada + 400 de salida
  Preguntas al día: 3.000
  Tokens de entrada al día:  86.580.000
  Tokens de salida al día:    1.200.000

Diseño B: fragmentar e indexar los manuales, enviar solo los 5 fragmentos más relevantes
  Instrucciones del sistema    800 tokens
  Fragmentos recuperados (5 x 300) 1.500 tokens
  Pregunta                      60 tokens
  Respuesta (limitada)         300 tokens
  Por pregunta: 2.360 de entrada + 300 de salida
  Tokens de entrada al día:   7.080.000
  Tokens de salida al día:      900.000
  Además: embeddings únicos de 4.000 páginas, pequeño costo diario por las páginas nuevas
```

El diseño B reduce los tokens de entrada diarios más de un 90 por ciento. Como solo entran los fragmentos relevantes, el modelo también tiene menos texto no relacionado que le confunda, así que las respuestas mejoran.

### Explicárselo a finanzas

El arquitecto envía al controller tres puntos. La factura creció porque cada pregunta llevaba una parte grande de los manuales como tokens de entrada. La solución es la recuperación: guardar los manuales como embeddings, encontrar los pocos fragmentos que coinciden con cada pregunta y enviar solo esos. El equipo también limitará la longitud de las respuestas y usará un modelo más pequeño para las preguntas sencillas, lo que reduce el costo de salida y la latencia.

### Comprobar la calidad

Antes de cambiar, el equipo pasa 200 preguntas reales anteriores por ambos diseños y dos ingenieros de soporte califican las respuestas. El diseño B obtiene igual o mejor puntuación en el 93 por ciento de ellas, a una fracción del costo.

:::predict El equipo de soporte pegaba 28.000 tokens de texto de los manuales de soporte en cada una de 3.000 solicitudes diarias, aunque las respuestas pertinentes del piloto solían proceder de unas pocas secciones. ¿Qué diseño debería recomendar el arquitecto y por qué?
Usar recuperación sobre manuales divididos en fragmentos y enviar solo los fragmentos pertinentes junto con la pregunta. Así se reduce el tamaño de la entrada repetida, bajan los cargos por tokens y la latencia, y el modelo recibe contexto relacionado con la solicitud de soporte. Antes de sustituir el piloto, el equipo debería comparar la calidad de recuperación y el total de tokens con las mismas preguntas.
:::

:::warning Errores comunes
- **Tratar los tokens como palabras.** Los recuentos dependen del tokenizador; estime con los recuentos propios del modelo que aparecen en los registros.
- **Ignorar los tokens de salida.** Suelen cobrarse más caros por token y determinan la latencia.
- **Saturar la ventana de contexto.** Más contexto no siempre es mejor. El texto irrelevante sube el costo y puede bajar la precisión.
- **Confundir los embeddings con la respuesta generada.** Los embeddings son vectores para búsqueda y similitud; no son texto para los usuarios.
- **Mezclar modelos de difusión y transformers.** Los modelos de difusión son la opción habitual para generar imágenes eliminando ruido; los transformers dominan el texto.
:::

:::exam-lens Enfoque del examen
- Definir tokens, fragmentación, embeddings, vectores, transformers, LLM, FM, modelos multimodales y de difusión.
- Reconocer casos de uso de IA generativa como resúmenes, asistentes, traducción, generación de código y búsqueda.
- Ordenar las etapas del ciclo de vida de un FM, desde la selección de datos hasta la retroalimentación.
- Explicar cómo el precio por token de entrada y de salida afecta al costo y a la latencia.
- Describir la ingeniería de contexto y por qué mejora la calidad y el costo.
:::

## Resumen

- Los tokens son la unidad de facturación y de procesamiento; la entrada y la salida se cuentan por separado.
- La fragmentación y los embeddings permiten encontrar y enviar solo las partes relevantes de los documentos grandes.
- Los transformers usan la atención y dan poder a los LLM; los modelos de difusión generan imágenes a partir de ruido.
- El ciclo de vida de un FM va desde la selección de datos y de modelo, pasando por el preentrenamiento, el ajuste fino, la evaluación y el despliegue, hasta la retroalimentación.
- La ingeniería de contexto pone en cada solicitud la información correcta, y solo esa.
