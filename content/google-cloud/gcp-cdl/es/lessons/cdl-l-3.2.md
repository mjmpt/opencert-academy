---
id: cdl-l-3.2
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: es
title: "Elegir IA de Google Cloud: consideraciones estratégicas, APIs preentrenadas, Gemini y AI Hypercomputer"
summary: "Cómo sopesar velocidad, esfuerzo, diferenciación, habilidades y flexibilidad al elegir un enfoque de IA, qué API o modelo preentrenado encaja en cada caso de uso y qué ofrece AI Hypercomputer."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["gemini enterprise agent platform"]
  - url: https://cloud.google.com/vision/docs/features-list
    title: "Cloud Vision API features (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["label", "text"]
  - url: https://cloud.google.com/translate/docs/overview
    title: "Cloud Translation overview (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["translation"]
  - url: https://cloud.google.com/speech-to-text/docs
    title: "Speech-to-Text documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["Speech-to-Text"]
  - url: https://cloud.google.com/tpu/docs/intro-to-tpu
    title: "Introduction to Cloud TPU (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["TPU"]
  - url: https://cloud.google.com/ai-hypercomputer/docs
    title: "AI Hypercomputer documentation (Google Cloud)"
    checked: 2026-11-24
    expect: ["AI Hypercomputer"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cuatro propuestas de IA y un equipo pequeño de ML
Una empresa regional de logística presenta cuatro ideas de IA: transcribir y traducir llamadas de conductores en cinco idiomas, leer etiquetas dañadas de paquetes desde fotos en almacén, operar un chatbot amigable de estado de envíos y predecir tarifas personalizadas usando diez años de datos propios de rutas. Con un equipo reducido de ingenieros ML, el CTO debe decidir qué capacidades comprar listas para usar, cuáles fundamentar con modelos fundacionales y cuáles justifican entrenamiento personalizado.
:::

## Cinco factores estratégicos para elegir un enfoque de IA

Google Cloud organiza la selección de soluciones de IA en torno a cinco criterios de negocio fundamentales:

- **Velocidad de implementación**: qué tan pronto se necesitan resultados (las APIs preentrenadas se integran en días; el entrenamiento propio tarda meses).
- **Esfuerzo de desarrollo**: cuánta ingeniería se exige para construir, probar, monitorear y reentrenar los modelos.
- **Potencial de diferenciación comercial**: si los datos propios brindan una ventaja sostenible frente a la competencia. Leer etiquetas de paquetes es una tarea común; fijar tarifas de flete propias protege el margen.
- **Experiencia técnica requerida**: alinear el enfoque con analistas SQL, desarrolladores de aplicaciones o ingenieros ML especializados.
- **Opción y flexibilidad**: libertad para alternar entre modelos de Google, socios o código abierto conforme evoluciona la tecnología.

| Enfoque de IA | Velocidad de salida | Esfuerzo | Diferenciación | Habilidades requeridas |
|---|---|---|---|---|
| **API preentrenada** | Más rápida | Más bajo | Baja (tarea común) | Desarrolladores de apps |
| **Modelo fundacional (Gemini) + grounding** | Rápida | Bajo a medio | Media | Desarrolladores + prompts |
| **Bajo código (AutoML / BigQuery ML)** | Media | Medio | Alta | Analistas / ML ligero |
| **Entrenamiento totalmente personalizado** | Más lenta | Más alto | Más alta | Ingenieros ML / científicos |

## APIs preentrenadas, Gemini y AI Hypercomputer

Las **APIs preentrenadas** entregan resultados inmediatos con modelos entrenados por Google y cero datasets propios:

- **Vision API**: detecta etiquetas, objetos, logotipos, rostros, monumentos y texto impreso o manuscrito (OCR) en imágenes.
- **Cloud Translation API**: traduce texto con precisión entre decenas de idiomas.
- **Speech-to-Text API**: convierte audio grabado o en streaming a transcripciones escritas.
- **Agent Platform API**: brinda acceso programático unificado a Gemini Enterprise Agent Platform y sus modelos.

**Gemini** es la familia multimodal fundacional de Google capaz de razonar sobre texto, código, imágenes, audio y video. A través de **Gemini Enterprise Agent Platform**, los equipos conectan Gemini con registros internos actuales mediante **grounding** para responder estados de envío en vivo sin reentrenar pesos.

Cuando un equipo necesita entrenar o servir modelos propios a escala, **AI Hypercomputer** integra tres capas en un solo sistema de supercómputo: **hardware optimizado** (GPUs modernas y **TPUs** propias de Google diseñadas para redes neuronales), **software y orquestación abiertos** (PyTorch, JAX, TensorFlow y Kubernetes en GKE) y **modelos flexibles de consumo** (bajo demanda, descuentos por compromiso, **Spot VMs** y **Dynamic Workload Scheduler** para reservar aceleradores escasos).

## Escalera de personalización, pilotos y flexibilidad de modelos

Suba la escalera únicamente cuando una evaluación demuestre que el peldaño anterior no basta:

1. **Ingeniería de prompts**: defina rol, estructura de salida, restricciones y ejemplos directamente en instrucciones. Cero costo de entrenamiento; toma horas.
2. **Grounding (RAG)**: conecte modelos fundacionales como **Gemini** a bases de datos, PDFs o índices internos aprobados al consultar para citar hechos actuales y reducir alucinaciones sin reentrenar pesos.
3. **Ajuste fino (tuning)**: adapte estilo, terminología o formatos especializados usando ejemplos curados cuando se requiera máxima consistencia.
4. **Entrenamiento personalizado completo**: resérvelo estrictamente para diferenciadores competitivos clave respaldados por datasets propios, ingenieros ML dedicados y aceleradores de **AI Hypercomputer**.

Use **Spot VMs** con puntos de control para recortar costos de entrenamiento, vigile el **costo por 1,000 solicitudes** y evalúe pilotos cortos con métricas base claras antes de escalar. A través de **Gemini Enterprise Agent Platform**, mantenga portabilidad evaluando Gemini junto con modelos socios y open source bajo una misma API gobernada. Antes de desplegar cualquier API preentrenada o modelo fundacional, verifique ubicaciones regionales de procesamiento, permisos mínimos de cuenta de servicio y alertas de presupuesto en **Cloud Billing**. Compare los resultados de cada piloto corto frente a métricas base reales de negocio (tiempo de respuesta, precisión o costo por trámite) para asegurar que la inversión mejore resultados medibles y revisar cada trimestre nuevas capacidades de **Gemini** y APIs preentrenadas.

```oca-lab
{
  "id": "cdl-3-2-ai-choice-branch",
  "type": "branch",
  "title": "Árbol de decisión: elija la oferta correcta de IA en Google Cloud",
  "prompt": "Asocie un problema empresarial real al enfoque de IA más rápido y de menor esfuerzo que entregue la diferenciación necesaria.",
  "trademark": "Ejercicio ilustrativo de selección de IA para Google Cloud Digital Leader. Google Cloud, Gemini, Vision API, Cloud Translation API, Speech-to-Text, BigQuery ML y AI Hypercomputer son marcas comerciales de Google LLC. OpenCert Academy no está afiliada con Google.",
  "start": "a1",
  "nodes": {
    "a1": {
      "prompt": "Se trata de una tarea común no diferenciadora (OCR de etiquetas, traducir texto, transcribir voz)?",
      "choices": [
        {
          "label": "Sí: visión, traducción o transcripción de voz estándar",
          "outcome": "API preentrenada (Vision, Translation o Speech-to-Text)",
          "verdict": "best",
          "explain": "Compre listo para usar. Las APIs preentrenadas se despliegan en días sin entrenamiento ML, reservando ingenieros para proyectos diferenciadores."
        },
        {
          "label": "No: requiere conocimiento interno, razonamiento propio o predicción propietaria",
          "next": "a2"
        },
        {
          "label": "Entrenar un modelo de OCR propio para etiquetas impresas comunes antes de probar Vision API",
          "outcome": "Entrenamiento adicional antes de validar el requisito",
          "verdict": "avoid",
          "explain": "Pruebe primero Vision API con etiquetas representativas. Etiquetar datos y administrar un modelo propio añade trabajo. Evalúe el entrenamiento personalizado si la prueba incumple el requisito de precisión medido."
        }
      ]
    },
    "a2": {
      "prompt": "Qué necesita producir la aplicación?",
      "choices": [
        {
          "label": "Respuestas de chat, resúmenes o borradores basados en docs/BD en vivo",
          "outcome": "Gemini vía Agent Platform con grounding",
          "verdict": "best",
          "explain": "El grounding conecta Gemini con registros internos actuales en tiempo de consulta con mucho menos esfuerzo que reentrenar un modelo propio."
        },
        {
          "label": "Predicciones numéricas o clasificaciones desde tablas estructuradas en warehouse",
          "outcome": "BigQuery ML o AutoML",
          "verdict": "best",
          "explain": "Comience con BigQuery ML (SQL junto a los datos) o AutoML (bajo código) antes de invertir en redes neuronales personalizadas."
        },
        {
          "label": "Modelo propietario altamente especializado con control total y GPUs/TPUs",
          "outcome": "Entrenamiento personalizado en Agent Platform + AI Hypercomputer",
          "verdict": "best",
          "explain": "Reserve el entrenamiento personalizado completo para diferenciadores clave respaldados por ingenieros ML dedicados."
        }
      ]
    }
  }
}
```

Cuando un equipo necesita entrenar o servir modelos propios a escala, **AI Hypercomputer** integra tres capas: **hardware optimizado** (GPUs modernas y **TPUs** propias de Google), **software y orquestación abiertos** (PyTorch, JAX, TensorFlow y Kubernetes en GKE) y **modelos flexibles de consumo** (bajo demanda, descuentos por compromiso, **Spot VMs** y **Dynamic Workload Scheduler** para reservar aceleradores escasos).

## Escalera de personalización, pilotos y flexibilidad de modelos

Suba la escalera únicamente cuando una evaluación demuestre que el peldaño anterior no basta: **ingeniería de prompts**, luego **grounding (RAG)** con documentos vivos, después **ajuste fino (tuning)** con ejemplos curados y, solo al final, **entrenamiento personalizado completo**. Use **Spot VMs** con puntos de control para reducir costos de entrenamiento, vigile el **costo por 1,000 solicitudes** y evalúe pilotos cortos antes de escalar. A través de **Gemini Enterprise Agent Platform**, mantenga portabilidad evaluando Gemini junto con modelos socios y open source bajo una misma API gobernada.

## Priorización de las cuatro propuestas de logística

```text
Proposal                   Differentiates?  Recommended Google Cloud path                 Timeline
-------------------------  ---------------  --------------------------------------------  ---------
Driver call transcripts    No               Speech-to-Text + Cloud Translation API        2 weeks
Damaged parcel labels      No               Vision API (OCR text detection)               2 weeks
Shipment update chatbot    Moderately       Gemini on Agent Platform + live DB grounding  1 month
Custom route pricing ML    Yes (core edge)  Custom model on Agent Platform + Spot GPUs    1 quarter
```

:::predict Un equipo sin ingenieros ML solicita entrenar un modelo OCR personalizado desde cero para leer etiquetas de almacén. Cuál es la recomendación más acertada?
Utilice **Cloud Vision API preentrenada**. La lectura OCR de etiquetas es una tarea común resuelta donde entrenar desde cero desperdicia meses y presupuesto sin aportar ventaja competitiva.
:::

:::warning Empiece con prompts y grounding antes de ajustar o entrenar modelos propios
Muchos proyectos generativos saltan prematuramente al ajuste fino costoso. Pruebe primero prompts claros y **grounding** con datos en vivo, avanzando solo cuando la evaluación confirme carencias reales.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-3.2
Sopese **velocidad, esfuerzo, diferenciación, experiencia y flexibilidad**. Asocie **Vision API**, **Translation API**, **Speech-to-Text**, **Gemini / Agent Platform** y **BigQuery ML** a sus escenarios, y recuerde los tres pilares de **AI Hypercomputer** (**GPUs/TPUs**, **software abierto** y **consumo flexible**).
:::
