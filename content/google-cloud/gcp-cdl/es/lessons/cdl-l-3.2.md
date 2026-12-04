---
id: cdl-l-3.2
exam: gcp-cdl
lang: es
title: "Elegir IA de Google Cloud: consideraciones estratégicas, APIs preentrenadas, Gemini y AI Hypercomputer"
summary: "Cómo sopesar velocidad, esfuerzo, diferenciación, habilidades y flexibilidad al elegir un enfoque de IA, qué API o modelo preentrenado encaja en cada caso de uso y qué ofrece AI Hypercomputer."
---

## Escenario

Una empresa de logística tiene cuatro ideas de IA en su tablero de innovación. Atención al cliente quiere transcribir y traducir llamadas de conductores en cinco idiomas. El equipo del almacén quiere leer etiquetas de paquetes dañados a partir de fotos. Marketing quiere un chatbot que escriba actualizaciones de envíos en un tono amable. El equipo de precios quiere un modelo entrenado con diez años de sus propios datos de rutas para cotizar precios, y lo ve como su principal ventaja competitiva. El CTO tiene un equipo de ML pequeño y pregunta: "¿Cuáles de estas compramos, cuáles construimos, y sobre qué?"

## Lo que necesita saber
### Consideraciones estratégicas

La guía del examen enumera cinco factores para sopesar al elegir una solución de IA de Google Cloud:

- **Velocidad de implementación**: qué tan rápido necesita resultados. Las APIs preentrenadas funcionan en días.
- **Esfuerzo de desarrollo**: cuánto trabajo debe hacer el equipo para construir, entrenar y mantener.
- **Potencial de diferenciación del negocio**: si la IA da una ventaja única. Leer la etiqueta de un paquete no es único; un modelo de precios entrenado con sus propios datos puede serlo.
- **Requisitos de experiencia técnica**: qué habilidades tiene. Un equipo sin ingenieros de ML debería empezar con opciones listas para usar.
- **Opción y flexibilidad**: libertad para elegir modelos (de Google, de socios o abiertos), herramientas y opciones de despliegue, y para cambiar después.

El patrón general: cuanto más diferencia al negocio una capacidad de IA, más vale la pena personalizarla con sus propios datos. Las tareas comunes, que no diferencian, conviene comprarlas listas.

| Enfoque | Velocidad | Esfuerzo | Diferenciación | Experiencia necesaria |
|---|---|---|---|---|
| API preentrenada | La más rápida | El menor | Baja | Desarrolladores |
| Modelo fundacional (como Gemini) con prompts y grounding | Rápida | Bajo a medio | Media | Desarrolladores, algo de IA |
| Modelo personalizado con poco código (AutoML) | Media | Medio | Alta | Analistas, algo de ML |
| Entrenamiento totalmente personalizado | La más lenta | El mayor | La más alta | Ingenieros de ML, científicos de datos |

### APIs preentrenadas

Las APIs preentrenadas son modelos que Google ya entrenó. Envía datos y recibe resultados, sin necesidad de entrenar.

- **Vision API**: detecta etiquetas, objetos, rostros, logotipos y lugares conocidos en imágenes, y lee texto impreso y manuscrito (reconocimiento óptico de caracteres).
- **Cloud Translation API**: traduce texto entre muchos idiomas.
- **Speech-to-Text API**: convierte audio hablado en texto, como transcripciones de llamadas.
- **Agent Platform API**: da acceso programático a los modelos y capacidades de Gemini Enterprise Agent Platform, incluido Gemini.

### Gemini y los modelos fundacionales

**Gemini** es la familia de modelos fundacionales multimodales de Google. Puede entender y generar texto, código e imágenes, y razonar sobre ellos. A través de Gemini Enterprise Agent Platform, las organizaciones llaman a Gemini y a otros modelos de Google, de socios y abiertos, basan las respuestas en sus propios datos (grounding) y construyen agentes. Un chatbot amable de actualizaciones de envíos es un caso clásico de modelo fundacional: sin entrenamiento, solo buenos prompts y grounding en los datos de envíos.

### Relacionar casos de uso

| Caso de uso | Mejor opción |
|---|---|
| Leer texto de fotos de paquetes | Vision API |
| Traducir mensajes de conductores | Cloud Translation API |
| Transcribir llamadas | Speech-to-Text API |
| Escribir mensajes de estado amables, resumir, responder preguntas | Gemini a través de Agent Platform |
| Predecir precios con sus propios datos de rutas | Modelo personalizado en Agent Platform o BigQuery ML |

### AI Hypercomputer

**AI Hypercomputer** es el sistema integrado de supercomputación para IA de Google Cloud. La guía nombra sus componentes principales:

- **Hardware optimizado para rendimiento**: GPUs y las **TPUs** propias de Google (Tensor Processing Units), chips diseñados para las matemáticas de las redes neuronales.
- **Software líder y estándares abiertos**: soporte para frameworks abiertos como JAX, PyTorch y TensorFlow, y para orquestación abierta como Kubernetes mediante GKE.
- **Modelos de consumo flexibles**: formas de controlar el costo, como el uso bajo demanda, los descuentos por uso comprometido, las Spot VMs y Dynamic Workload Scheduler para obtener capacidad escasa de GPU y TPU para un trabajo.

El beneficio para el negocio es mejor rendimiento y eficiencia en el entrenamiento y la inferencia de IA, sin construir un centro de datos de IA propio. La mayoría de las organizaciones usan AI Hypercomputer de forma indirecta mediante servicios administrados; los equipos que entrenan modelos grandes lo usan directamente.

### Grounding y niveles de personalización

Entre "usar tal cual" y "entrenar el suyo" hay pasos intermedios. El grounding conecta un modelo fundacional con sus propios datos en el momento de responder, de modo que las respuestas usan datos actuales de la empresa sin reentrenar. El tuning ajusta un modelo con un conjunto más pequeño de sus ejemplos para que siga más de cerca su estilo o su dominio. Cada paso agrega esfuerzo y control. La mayoría de las organizaciones empieza con prompts y grounding, mide los resultados y pasa al tuning o a modelos personalizados solo cuando el paso más simple no es suficiente.

## Cómo funciona en la práctica

El CTO ordena las cuatro ideas en una cuadrícula simple.

```text
Idea                     Differentiates?  Choice                          Time
Call transcripts + MT    no               Speech-to-Text + Translation    2 weeks
Parcel label reading     no               Vision API (text detection)     2 weeks
Shipment update chatbot  somewhat         Gemini on Agent Platform,       1 month
                                          grounded in shipment database
Route pricing model      yes (core edge)  custom model on Agent Platform  1 quarter
                                          trained on 10 years of routes,
                                          GPUs via AI Hypercomputer
```

### Por qué este orden

Las dos primeras son problemas ya resueltos. Construirlas desperdiciaría al pequeño equipo de ML. El chatbot no necesita entrenamiento; el diseño de prompts y el grounding en los datos de la empresa dan buenos resultados rápido. El modelo de precios es donde la empresa se diferencia de la competencia, así que vale el esfuerzo personalizado. El tiempo del equipo de ML va ahí.

### Vigilar el costo

Para las ejecuciones de entrenamiento del modelo de precios, el equipo usa Spot VMs en los trabajos que pueden reiniciarse, y planifica las ejecuciones más grandes con Dynamic Workload Scheduler cuando escasean las GPUs. Así el experimento se mantiene dentro del presupuesto.

## Errores comunes

- **Construir modelos personalizados para tareas comunes.** Use APIs preentrenadas para etiquetas, texto, traducción y voz.
- **Entrenar un modelo cuando bastaría un modelo fundacional.** Los prompts y el grounding suelen cubrir la necesidad más rápido.
- **Ignorar las habilidades.** Un equipo sin ingenieros de ML no debería empezar con entrenamiento totalmente personalizado.
- **Tratar AI Hypercomputer como un solo producto que se compra.** Es un sistema integrado de hardware, software y modelos de consumo.
- **Atarse a un solo modelo.** La opción y la flexibilidad permiten cambiar de modelo cuando aparecen mejores.

## Enfoque del examen

- Sopese velocidad de implementación, esfuerzo de desarrollo, diferenciación, experiencia y flexibilidad.
- Relacione Vision, Translation, Speech-to-Text, la Agent Platform API y Gemini con casos de uso.
- Explique cuándo comprar IA preentrenada y cuándo construir modelos personalizados con sus propios datos.
- Nombre los componentes de AI Hypercomputer: GPUs y TPUs, software abierto, consumo flexible.

## Resumen

- Compre IA lista para tareas comunes; personalice donde el negocio es único.
- Vision lee imágenes, Translation traduce, Speech-to-Text transcribe.
- Gemini es la familia de modelos fundacionales multimodales de Google, usada a través de Agent Platform.
- AI Hypercomputer combina GPUs, TPUs, software abierto y consumo flexible.
- Las habilidades, el tiempo y la diferenciación deciden el nivel correcto de personalización.
