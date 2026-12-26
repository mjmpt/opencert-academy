---
id: gail-l-1.1b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.1
lang: es
title: El ciclo de vida del ML y la elección de un modelo de base
summary: Cómo Google Cloud estructura el ciclo de vida del aprendizaje automático en Gemini Enterprise Agent Platform y cómo los líderes seleccionan
  modelos según modalidad, contexto, seguridad, disponibilidad, costo y objetivo de negocio.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Build, scale, govern, and optimize
  - Agent Engine
  - Observability overview
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models
  title: Overview of models on Agent Platform
  checked: 2026-12-13
  expect:
  - Google first-party models
  - open-weights models
  - Model as a Service
  - Standard Pay-as-you-go
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/google-models
  title: Google models
  checked: 2026-12-13
  expect:
  - 1 million token context
  - most cost-efficient model
  - complex reasoning and coding
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-13
  expect:
  - consistent deployment pattern
  - Active vulnerability scanning
  - Model Garden organization
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-versions
  title: Model versions and lifecycle
  checked: 2026-12-13
  expect:
  - generally available (GA) models
  - shorter availability periods
  - 45 days to migrate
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
Una empresa global de logística celebra su revisión de arquitectura y presupuesto de mitad de año. Cuatro unidades de negocio han presentado proyectos independientes de IA generativa: un proceso de extracción de facturas que procesa miles de PDF por hora, un asistente de contratos legales que revisa acuerdos de proveedores de cientos de páginas, un chatbot de seguimiento de envíos y un equipo de investigación que prueba modelos de pesos abiertos. Cada unidad eligió un modelo distinto sin revisar los calendarios de retiro, el escaneo de seguridad, las opciones de servicio ni la economía de tokens. El vicepresidente de ingeniería pide un marco único que relacione cada proyecto con el ciclo de vida del aprendizaje automático y que establezca criterios claros para elegir el modelo de base adecuado en Google Cloud.
:::

## Lo que necesita saber

### Etapas del ciclo de vida del ML en Gemini Enterprise Agent Platform

Ofrecer IA fiable en producción sigue un ciclo de vida del aprendizaje automático repetible: ingesta de datos, preparación de datos, entrenamiento del modelo, despliegue del modelo y gestión del modelo. En Gemini Enterprise Agent Platform, estas etapas se distribuyen en cuatro pilares integrados de la plataforma: Build, scale, govern y optimize.

- **Ingesta y preparación de datos.** Los equipos conectan registros empresariales y preparan el contexto con RAG Engine (que conecta datos privados con LLM) y Vector Search (que almacena y recupera embeddings en un motor con ajuste automático), o preparan conjuntos de datos de ajuste en cuadernos como Colab Enterprise.
- **Entrenamiento y personalización del modelo.** Los equipos descubren modelos de base preentrenados, modelos ajustables y soluciones específicas de tarea en Model Garden, o ejecutan el ajuste supervisado de Gemini, el ajuste por preferencias, el ajuste fino por aprendizaje por refuerzo y el ajuste de embeddings.
- **Despliegue del modelo.** Según el modelo, los equipos consumen API gestionadas sin gestión de infraestructura mediante Model as a Service (MaaS), despliegan modelos abiertos de Model Garden en endpoints con un patrón de despliegue coherente o despliegan flujos de trabajo agénticos completos en Agent Engine.
- **Gestión del modelo.** Una vez en producción, los equipos evalúan la calidad de los resultados con el Gen AI evaluation service (que incluye rúbricas adaptativas, evaluaciones offline y evaluación simulada), supervisan el estado, la latencia y las trazas de ejecución en Cloud Observability, aplican políticas mediante Agent Gateway e IAM, y hacen seguimiento de las fechas de retiro de las versiones del modelo para planificar las actualizaciones antes de que expiren los endpoints.

### Descubrir, acceder y asegurar modelos en Model Garden

Model Garden es la biblioteca central de IA/ML de Gemini Enterprise Agent Platform para descubrir, probar, personalizar y desplegar modelos de Google, de socios y de comunidades abiertas. Organiza los modelos en tres categorías: modelos de base (modelos multitarea preentrenados que se personalizan mediante Agent Studio, la API de Agent Platform o el SDK), modelos ajustables (modelos afinados mediante cuadernos o pipelines personalizados) y soluciones específicas de tarea (modelos prediseñados listos para usar).

Model Garden abarca tres familias de modelos: modelos de primera parte de Google (Gemini, Gemma, Veo y Lyria), modelos de socios de proveedores líderes de IA (como Anthropic Claude, Grok y Mistral AI) y modelos de pesos abiertos (como DeepSeek, Llama y Qwen). Los equipos filtran las entradas del catálogo por tarea, colección de modelos, proveedor o funcionalidad, y revisan la ficha de cada modelo antes de elegir entre las API gestionadas de MaaS y el despliegue en un endpoint personalizado.

Para la gobernanza empresarial, Model Garden aplica escaneo activo de vulnerabilidades y evaluación comparativa a los contenedores de servicio y ajuste proporcionados por Google. Los modelos de socios de terceros destacados pasan por escaneos de puntos de control para verificar su autenticidad, mientras que los modelos de HuggingFace Hub se escanean en busca de malware, archivos pickle, capas Lambda de Keras y secretos; los modelos no seguros se bloquean para su despliegue y los sospechosos se marcan para revisión manual. Los administradores también pueden establecer una política de organización de Model Garden a nivel de organización, carpeta o proyecto para que los equipos solo puedan desplegar modelos aprobados.

### Criterios para elegir un modelo de base

Elegir un modelo es un compromiso de negocio y de arquitectura basado en siete criterios documentados en las guías de modelos de Agent Platform:

- **Modalidad y capacidades.** Haga coincidir las entradas y salidas con la tarea. Los modelos Gemini manejan texto, imágenes, video, audio y código, además de capacidades especializadas como los modelos de pensamiento, Computer Use para la interacción con interfaces y la detección de cuadros delimitadores. Los modelos de imagen como Gemini Nano Banana 2.1 y Gemini 3 Pro Image crean y editan recursos visuales, Veo 3.1 y Gemini Omni 1.2 Flash generan video, y los modelos Lyria generan música y clips de audio.
- **Ventana de contexto.** Los documentos largos requieren modelos diseñados para ventanas de contexto grandes. Gemini 4 Argon admite la generación de salidas largas de hasta 1 millón de tokens. Ese límite se refiere a la salida, no a la ventana de contexto de entrada. Google documenta una ventana de contexto de 1 millón de tokens para Gemini 4 Hydrogen y para Gemini 3.1 Pro en Preview. Gemini 2.5 Pro se retiró el 20 de octubre de 2026. Confirme los límites actuales antes de dimensionar la carga de trabajo. Gemma 3 ofrece una ventana de contexto de 128K.
- **Seguridad y gobernanza.** Confirme si el modelo puede regirse por una política de organización de Model Garden, si ha pasado el escaneo de seguridad y si se enruta detrás de Agent Gateway, IAM y los filtros de seguridad integrados.
- **Disponibilidad y fiabilidad.** Las cargas de producción necesitan ciclos de vida estables. Los modelos Gemini de disponibilidad general (GA) en la vía estándar siguen disponibles durante al menos 12 meses tras su lanzamiento inicial, mientras que los modelos con periodos de disponibilidad más cortos ofrecen al menos 45 días para migrar una vez anunciada una fecha de retiro. Los modelos en Preview quedan excluidos de las garantías de retiro de GA y no deben sustentar los SLA de producción sin un plan de migración.
- **Costo y rendimiento.** Las tareas de alto volumen y sensibles a la latencia se benefician de niveles más pequeños y rápidos, como Gemini 3.1 Flash-Lite (el modelo más rentable de Google para tráfico LLM de baja latencia) o Gemini 3.5 Flash-Lite, mientras que Gemini 3.5 Flash ofrece un rendimiento de programación y de agentes en paralelo cercano al de Pro a un precio de nivel Flash. El trabajo profundo de varios pasos en finanzas, derecho o ciencia justifica modelos de vanguardia como Gemini 4 Argon o Gemini 4 Carbon. Las opciones de consumo incluyen Standard Pay-as-you-go, Priority Pay-as-you-go y Flex Pay-as-you-go. Tenga en cuenta que los modelos abiertos de Model Garden generan cargos de cómputo por el ajuste, las predicciones en endpoints y Colab Enterprise.
- **Personalización.** Cuando el diseño de prompts no es suficiente, compruebe si el modelo candidato admite el ajuste fino supervisado, el ajuste por preferencias o el ajuste fino por aprendizaje por refuerzo, o si ofrece pesos abiertos para el ajuste en cuadernos personalizados.

### Casos de uso de negocio: crear, resumir, descubrir y automatizar

Cada decisión sobre un modelo de base se asocia en última instancia con uno de cuatro patrones de valor de negocio que destaca la guía del examen:

- **Crear.** Genere textos de marketing, código de software, recursos visuales de producto (Gemini Nano Banana 2.1, Gemini 3 Pro Image), videos promocionales (Veo 3.1, Gemini Omni 1.2 Flash) y pistas de audio (Lyria 3).
- **Resumir.** Condense expedientes financieros extensos, contratos legales o transcripciones de clientes con modelos Gemini de contexto largo, sin dividir los documentos manualmente.
- **Descubrir.** Conecte los modelos con documentos empresariales mediante RAG Engine y Vector Search para que los empleados y los clientes recuperen respuestas precisas y fundamentadas en catálogos internos.
- **Automatizar.** Impulse flujos de trabajo agénticos de varios pasos con modelos orientados al razonamiento, capacidades de Computer Use y despliegue gestionado en Agent Engine para ejecutar tareas en los sistemas de negocio.

| Nivel u opción de modelo | Modelos de ejemplo | Fortalezas típicas | Compromiso clave |
|---|---|---|---|
| Vanguardia y Pro para razonamiento | Gemini 4 Argon, Gemini 4 Carbon | Razonamiento profundo y código; Argon admite hasta 1M de tokens de salida, mientras que Gemini 4 Hydrogen tiene una ventana de contexto de entrada de 1M | Mayor costo por token y latencia que los niveles Flash-Lite |
| Flash equilibrado de uso general | Gemini 3.8 Flash, Gemini 3.5 Flash | Código de horizonte largo, agentes autónomos, presupuestos de pensamiento controlados | Menos especializado que Argon en investigación de vanguardia muy profunda |
| Flash-Lite de alto volumen | Gemini 3.1 Flash-Lite, Gemini 3.5 Flash-Lite | Costo y latencia más bajos para tráfico de alto rendimiento | Menor margen de razonamiento profundo en tareas complejas |
| Modelos de socios y abiertos | Claude, Grok, Mistral AI, Gemma, Llama, DeepSeek, Qwen | Diversidad de proveedores, personalización con pesos abiertos, servicio portable | Los modelos abiertos requieren pagar el cómputo de los endpoints y la revisión de seguridad |

## Cómo funciona en la práctica

La empresa de logística aplica una hoja de puntuación estructurada durante su revisión presupuestaria para asignar cada uno de sus cuatro proyectos al nivel de modelo, la vía de acceso y el plan de ciclo de vida adecuados.

```text
Hoja de trabajo de selección de modelos de logística (Gemini Enterprise Agent Platform)

1. Extracción de facturas de alto volumen (10,000 PDF/hora, salida JSON estricta)
   Criterios   : entrada PDF multimodal, menor costo por solicitud, estabilidad GA
   Opción     : Gemini 3.1 Flash-Lite mediante MaaS (Standard o Flex Pay-as-you-go)
   Ciclo de vida  : ciclo GA de 12 meses (publicado el 7 de mayo de 2026; retirado el 7 de mayo de 2027 o después)

2. Revisión de contratos legales de proveedores (PDF de 300 páginas, razonamiento complejo de cláusulas)
   Criterios   : ventana de contexto de entrada de 1M tokens, razonamiento profundo de varios pasos, calidad de citas
   Opción     : Gemini 4 Hydrogen mediante MaaS + RAG Engine
   Ciclo de vida  : supervisar el calendario de retiro; verificar la ruta de migración antes de las fechas de 2026/2027

3. Chatbot de seguimiento de envíos de clientes (respuestas de voz/texto de baja latencia)
   Criterios   : respuesta rápida, uso de herramientas, evaluación en línea y observabilidad
   Opción     : Gemini 3.8 Flash desplegado con Agent Engine + servicio de evaluación Gen AI
   Ciclo de vida  : hacer seguimiento de métricas y trazas en Cloud Observability

4. Piloto de investigación con pesos abiertos (experimento de dominio personalizado)
   Criterios   : control a nivel de pesos, límite estricto de gobernanza
   Opción     : modelo abierto de Model Garden con lista de permitidos de la política de organización
   Gobernanza : verificar el estado del análisis de contenedores/checkpoints; presupuestar cómputo de VM del endpoint
```

Al dirigir la extracción de alto volumen a Flash-Lite y reservar los modelos de razonamiento de vanguardia para los contratos complejos, la empresa evita gastar de más y garantiza que cada aplicación de producción esté sobre una versión GA con una postura de seguridad aprobada.

:::predict Un modelo pequeño cuesta la mitad por solicitud, pero envía el doble de registros de envío a revisión manual. ¿Qué comparación corresponde a la decisión presupuestaria?
Calcule el costo del flujo completo usando la misma muestra de envíos. Incluya tiempo de revisión, correcciones y plazos incumplidos; luego compare el costo por registro procesado correctamente al nivel de servicio requerido.
:::

```oca-lab
{
  "id": "gail-1.1b-review",
  "type": "branch",
  "title": "Elegir un piloto de envíos",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Ambos modelos aprueban la prueba en inglés. La mitad del volumen planificado está en español. ¿Cómo debe decidir el equipo?",
      "choices": [
        {
          "label": "Pruebe ambos con envíos representativos en español.",
          "verdict": "best",
          "outcome": "La estimación de revisión abarca ambos idiomas.",
          "explain": "La muestra en inglés no puede establecer la precisión en español.",
          "next": "second"
        },
        {
          "label": "Duplicar la muestra en inglés.",
          "verdict": "avoid",
          "outcome": "La carga de trabajo en español sigue sin medirse.",
          "explain": "Más ejemplos de un solo grupo no cierran la brecha de cobertura."
        }
      ]
    },
    "second": {
      "prompt": "Un modelo no alcanza la precisión requerida con formularios manuscritos. Esos formularios pueden desviarse por separado. ¿Qué se puede lanzar?",
      "choices": [
        {
          "label": "Aprobar todos los formularios usando el promedio general.",
          "verdict": "avoid",
          "outcome": "Los formularios manuscritos siguen sin alcanzar el objetivo.",
          "explain": "Una muestra amplia de formularios impresos puede ocultar un bajo rendimiento en escritura manual."
        },
        {
          "label": "Probar los formatos validados y enviar los formularios manuscritos a revisión.",
          "verdict": "best",
          "outcome": "El piloto tiene un límite definido.",
          "explain": "La desviación separada mantiene la falla conocida fuera del procesamiento automatizado."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar un modelo de vanguardia para cada carga de trabajo.** Enviar la clasificación o la extracción simple de alto volumen a modelos de razonamiento de nivel superior incrementa innecesariamente los costos y la latencia.
- **Desplegar modelos en Preview en producción sin un plan alternativo.** Los modelos en Preview no tienen garantías de retiro de GA; las aplicaciones de producción necesitan modelos GA con al menos 12 meses de disponibilidad o un plan de migración probado.
- **Ignorar las fechas de retiro de modelos GA antiguos.** Modelos como Gemini 2.5 Pro y Gemini 2.5 Flash tienen fechas de retiro fijas, por lo que los equipos deben vigilar los IDs de reemplazo en la tabla del ciclo de vida.
- **Suponer que los modelos abiertos son gratuitos al ejecutarlos en Cloud.** Los modelos de pesos abiertos no tienen sobreprecio de API propietaria, pero aun así se paga el cómputo del entrenamiento personalizado, las máquinas virtuales de servicio de endpoints y Colab Enterprise.
- **Omitir las políticas de organización de Model Garden.** Sin listas blancas a nivel de organización, los equipos pueden desplegar puntos de control de terceros no revisados o marcados que incumplen los estándares de seguridad.
:::

:::exam-lens Enfoque del examen
- Conozca las cinco etapas del ciclo de vida del ML (ingesta de datos, preparación de datos, entrenamiento del modelo, despliegue del modelo y gestión del modelo) y cómo Agent Platform organiza el trabajo en Build, scale, govern y optimize.
- Entienda el papel de Model Garden como catálogo unificado de modelos de primera parte de Google, de socios y de pesos abiertos, además de sus escaneos de seguridad de contenedores y puntos de control y sus políticas de organización.
- Relacione los requisitos de negocio con los criterios de selección: modalidad, ventana de contexto (como 1 millón de tokens), seguridad, disponibilidad GA frente a disponibilidad a plazo más corto o Preview, niveles de costo y rendimiento, y personalización.
- Distinga las API gestionadas MaaS (sin gestión de infraestructura) de los endpoints autogestionados en Model Garden.
- Conecte los objetivos de negocio con los cuatro patrones de valor de la IA generativa: crear, resumir, descubrir y automatizar.
:::

## Resumen

- Gemini Enterprise Agent Platform unifica el descubrimiento, el ajuste, el despliegue, la gobernanza, la evaluación y la observabilidad de modelos a lo largo del ciclo de vida del ML.
- Model Garden ofrece modelos de Google, de socios y de pesos abiertos con patrones de despliegue coherentes, escaneo de vulnerabilidades y controles de políticas de organización.
- Elegir un modelo requiere equilibrar modalidad, ventana de contexto, seguridad, garantías de disponibilidad, niveles de costo (Standard, Priority y Flex Pay-as-you-go) y necesidades de ajuste.
- Los modelos GA ofrecen disponibilidad mínima de 12 meses o planes de vida más cortos con al menos 45 días de aviso de migración antes del retiro.
- Alinear las cargas de trabajo con crear, resumir, descubrir y automatizar evita pagar de más por el razonamiento de vanguardia en tareas simples de alto volumen.
