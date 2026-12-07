---
id: gail-l-2.1
exam: gcp-gail
lang: es
title: "Ventajas de Google Cloud para la IA generativa: gobernanza, apertura, infraestructura y acceso de bajo código"
summary: "Cómo Gemini Enterprise Agent Platform, Model Garden, Cloud TPU, AI Hypercomputer y las herramientas de bajo código respaldan la adopción empresarial de la IA."
---

## Escenario

Durante una reunión trimestral del comité directivo de la nube, una aseguradora global quiere pasar su trabajo de IA generativa de experimentos aislados a un estándar compartido de la empresa. Tres grupos tienen exigencias contrapuestas. El responsable de seguridad de la información teme que los equipos de producto descarguen pesos abiertos sin validar desde repositorios públicos y eludan la revisión. El director de finanzas e infraestructura quiere un escalado predecible para los trabajos grandes de entrenamiento y de servicio, sin quedar atado a un único proveedor de modelos. Mientras tanto, los analistas de operaciones preguntan por qué cada solicitud de flujo de trabajo pequeño debe esperar meses a un sprint de ingeniería en Python. Como responsable de la estrategia de nube, usted necesita explicar cómo Google Cloud atiende la preparación empresarial, la apertura de modelos, la infraestructura de IA especializada y el acceso amplio de los equipos desde una sola plataforma.

## Lo que necesita saber

### Preparación empresarial: seguridad, gobernanza e IA responsable

La adopción empresarial se estanca cuando los equipos no pueden demostrar que los modelos y los agentes cumplen las normas de la empresa. **Gemini Enterprise Agent Platform** (abreviado como **Agent Platform**) está diseñada para construir, escalar, gobernar y optimizar agentes de nivel empresarial fundamentados en los datos de la empresa. La gobernanza forma parte de la plataforma desde el inicio y no se añade después:

- **Control de acceso y de tráfico.** **Identity & IAM** gestiona el control de acceso y los permisos de los agentes mediante Google Cloud IAM, mientras que **Agent Gateway** actúa como pasarela centralizada para enrutar, proteger y monitorizar el tráfico de los agentes. Las organizaciones también pueden compartir agentes de forma segura entre proyectos o en toda la organización, y **Agent Registry** almacena y gobierna los servidores de Model Context Protocol (MCP), las herramientas y los agentes de IA.
- **Políticas y salvaguardas de contenido.** La gobernanza semántica permite a los administradores configurar políticas para un comportamiento de los agentes seguro y conforme a la normativa, y la seguridad de contenido supervisa y filtra las entradas y las salidas. **Model Garden** añade una **política de organización de Model Garden** a nivel de organización, carpeta o proyecto, de modo que los administradores pueden permitir los modelos validados y denegar todos los demás.
- **Análisis de seguridad de los modelos.** Google prueba y evalúa los contenedores de servicio y de ajuste que proporciona, y aplica un análisis activo de vulnerabilidades a los artefactos de contenedor. Los modelos de socios destacados pasan por análisis de los puntos de control del modelo para confirmar su autenticidad. Los modelos de HuggingFace Hub son analizados por HuggingFace y por su analizador de terceros en busca de malware, archivos pickle, capas Lambda de Keras y secretos; los modelos no seguros se bloquean para su despliegue en Model Garden, mientras que los sospechosos o los que pueden ejecutar código remoto se marcan para revisión antes del despliegue.
- **Herramientas integradas de IA responsable.** Las API de IA generativa de Agent Platform se diseñaron teniendo en cuenta los Principios de IA de Google. Vertex AI Studio incluye filtrado de contenido integrado, y las API de IA generativa incluyen puntuación de atributos de seguridad para que los equipos prueben los filtros de seguridad y definan umbrales de confianza acordes con su tolerancia al riesgo. Google Cloud también ejecuta monitorización de abuso y exige que los clientes cumplan su Política de uso aceptable (AUP) y su Política de uso prohibido de IA generativa.

### Un enfoque abierto con Model Garden

Las empresas rara vez quieren un único modelo para todas las tareas. Los agentes de atención al cliente con razonamiento avanzado, los resúmenes rápidos de documentos, la generación de vídeo y los clasificadores privados de bajo coste tienen requisitos distintos. Google Cloud admite un enfoque abierto a través de **Model Garden**, una biblioteca de modelos de IA y de ML que reúne en un solo lugar modelos de Google, de socios y abiertos, con un patrón de despliegue coherente e integración incorporada para el ajuste, la evaluación y el servicio de modelos.

Model Garden organiza los recursos en tres categorías:

- **Modelos fundacionales.** Modelos grandes, preentrenados y multitarea, que los equipos pueden ajustar o personalizar con **Agent Studio**, la API de Agent Platform o el SDK de Agent Platform.
- **Modelos ajustables.** Modelos que los equipos de ciencia de datos pueden afinar mediante un cuaderno personalizado o una canalización personalizada.
- **Soluciones específicas por tarea.** Modelos prediseñados que casi siempre están listos para usar y que a menudo pueden personalizarse con datos de la empresa.

Mediante Agent Platform, las organizaciones pueden elegir entre modelos de Google (**Gemini**, incluidos **Gemini 3.1 Pro** y **Gemini 3 Flash**; **Veo**, incluido **Veo 3.1** para vídeo; y **Lyria**, incluido **Lyria 3** para música y audio), **modelos de socios** curados que se ofrecen como API gestionadas (incluidos **Claude**, **Grok** y **Mistral**), y **modelos abiertos** con opciones de servicio flexibles (incluidos **Llama**, **DeepSeek**, **Mistral** y **Qwen**). Las opciones de servicio abarcan contenedores Hex-LLM en Cloud TPU, vLLM en Cloud GPU y Deep Learning Containers de HuggingFace para la inferencia con PyTorch, lo que permite a los equipos cambiar de modelo o de hardware de servicio sin reconstruir su flujo de trabajo de plataforma.

### Infraestructura optimizada para IA: Cloud TPU y AI Hypercomputer

La calidad del modelo y la latencia de servicio dependen del hardware subyacente. Google Cloud ofrece **AI Hypercomputer**, una arquitectura de supercomputación que aplica un diseño conjunto a nivel de sistemas para mejorar la eficiencia y la productividad en el entrenamiento, el ajuste y el servicio de IA. En la capa de silicio, Google desarrolla las **Tensor Processing Units (TPU)**, que son circuitos integrados de aplicación específica (ASIC) diseñados para acelerar las cargas de trabajo de aprendizaje automático.

Las TPU están diseñadas para operaciones matriciales de gran tamaño e incluyen **memoria de alto ancho de banda (HBM)** integrada en el chip, de modo que los equipos pueden ejecutar modelos grandes y lotes mayores. Las TPU también pueden conectarse en grupos llamados slices para escalar las cargas de trabajo con poco o ningún cambio de código. El código que se ejecuta en TPU lo compila el compilador de álgebra lineal acelerada (**XLA**) en código máquina para la unidad matricial de 128x128 (MXU) de tipo array sistólico. Puede consumir Cloud TPU a través de Compute Engine, de Google Kubernetes Engine o directamente dentro de Gemini Enterprise Agent Platform, para el entrenamiento y la predicción en línea.

La elección entre CPU, GPU y TPU depende de la forma de la carga de trabajo:

| Hardware | Cargas de trabajo más adecuadas | Evitar cuando |
|---|---|---|
| CPU | Prototipado rápido que necesita máxima flexibilidad, modelos sencillos o pequeños, lotes pequeños, cargas limitadas por E/S y operaciones personalizadas de C++ en TensorFlow | Entrenamiento intensivo con matrices grandes o servicio de alto rendimiento |
| GPU | Modelos medianos a grandes con lotes más grandes, modelos con operaciones personalizadas de PyTorch o JAX que se ejecutan en parte en CPU, y operaciones de TensorFlow que faltan en TPU | Entrenamiento masivo con matrices durante varias semanas, donde los slices de TPU escalan mejor |
| TPU | Modelos dominados por operaciones matriciales, entrenamientos de varias semanas o varios meses, modelos grandes con lotes grandes, embeddings muy grandes para ranking y recomendación | Ramificaciones frecuentes, operaciones elemento a elemento, aritmética de alta precisión, formas de tensor dinámicas u operaciones personalizadas en el bucle principal de entrenamiento |

### Herramientas de bajo código y sin código para todos los equipos

Google Cloud reduce la dependencia de especialistas escasos en ML al ofrecer a analistas, equipos de aplicaciones y unidades de negocio herramientas accesibles junto con los SDK para desarrolladores:

- **Opciones sin código y prediseñadas.** **Gemini Enterprise** ofrece búsqueda en la intranet, un asistente de IA y una plataforma agéntica lista para usar. **Agent Search** proporciona búsqueda de calidad Google sobre los datos de la empresa, mientras que **Agent Garden** ofrece una biblioteca de agentes prediseñados, y las **Soluciones específicas por tarea** de Model Garden funcionan con una configuración mínima.
- **Creación de bajo código.** **Agent Studio** proporciona un lienzo de bajo código para diseñar bucles de razonamiento multiagente complejos, refinar prompts y probar modelos de forma visual.
- **API preentrenadas y cuadernos gestionados.** Los equipos pueden llamar a servicios listos para usar como **Document AI**, **Cloud Translation**, **Speech-to-Text**, **Text-to-Speech**, **Cloud Vision** y **Cloud Natural Language API**, o colaborar en cuadernos gestionados de **Colab Enterprise** y de **Agent Platform Workbench**, con la seguridad y el cumplimiento de Google Cloud integrados.

## Cómo funciona en la práctica

Para responder al comité directivo, el responsable de la estrategia de nube asigna el requisito de cada equipo a una capacidad concreta de Google Cloud y define una política de adopción en cuatro pasos para el próximo trimestre:

```text
INSURER AI PLATFORM STANDARD (QUARTERLY ROLLOUT)

1. Governance & Access
   * Enforce Model Garden organization policy: allow vetted Gemini and Llama models only.
   * Route all agent traffic through Agent Gateway with IAM access controls.
   * Enable built-in safety filters and test safety attribute thresholds before launch.

2. Model & Hardware Selection
   * Use Model Garden to compare Gemini 3.1 Pro, partner models, and open weights.
   * Run large matrix-heavy model training on Cloud TPU slices via Agent Platform.
   * Use GPUs for workloads with custom PyTorch ops outside TPU coverage.

3. Team Enablement
   * Business analysts: Gemini Enterprise and Agent Search for internal policy lookup.
   * Product builders: Agent Studio low-code canvas and prebuilt Agent Garden patterns.
   * ML engineers: Colab Enterprise, Agent Platform Pipelines, and ADK.
```

Al combinar una política de organización de Model Garden con Agent Gateway y con cómputo adaptado al hardware, el equipo de seguridad mantiene un control estricto sobre la procedencia de los modelos, mientras que los equipos de producto y de operaciones entregan flujos de trabajo en días en lugar de esperar a que se escriba código de infraestructura a medida.

## Errores comunes

- **Suponer que un enfoque abierto significa cero controles.** Ofrecer modelos de Google, de socios y abiertos no obliga a una organización a permitir cualquier punto de control sin validar. Use las políticas de organización de Model Garden y los indicadores del análisis de puntos de control para restringir los despliegues a modelos aprobados.
- **Poner todas las cargas de trabajo en Cloud TPU.** Las TPU destacan en operaciones matriciales densas y formas de tensor fijas, pero las cargas de trabajo con ramificaciones frecuentes, formas dinámicas u operaciones personalizadas en el bucle de entrenamiento rinden mal en TPU y encajan mejor en GPU o CPU.
- **Confiar en los filtros de seguridad integrados sin probarlos.** Los filtros predeterminados y la puntuación de atributos de seguridad ayudan a reducir las salidas dañinas, pero los equipos siguen necesitando pruebas de seguridad para su caso de uso, supervisión humana en las decisiones de alto impacto y saneamiento de las salidas si renderizan Markdown o HTML en un navegador.
- **Obligar a todos los equipos de negocio a escribir código a medida.** Exigir canalizaciones en Python para la extracción rutinaria de documentos o para las preguntas y respuestas internas crea un cuello de botella. Las API prediseñadas, como Document AI, Agent Search y el lienzo de bajo código de Agent Studio, permiten a los equipos no especializados avanzar más rápido.
- **Ignorar las advertencias del análisis de seguridad de modelos de terceros.** Aunque Model Garden bloquea los modelos de HuggingFace no seguros, los modelos marcados como sospechosos o capaces de ejecutar código remoto aún pueden desplegarse, y antes requieren una revisión de seguridad exhaustiva.

## Enfoque del examen

- Conozca cómo **Gemini Enterprise Agent Platform** respalda la preparación empresarial mediante **IAM**, **Agent Gateway**, la gobernanza semántica, la seguridad de contenido, las **políticas de organización de Model Garden**, el análisis de seguridad de contenedores y puntos de control, y los filtros de seguridad de la **IA responsable**.
- Comprenda el enfoque abierto de Google Cloud en **Model Garden**: modelos de Google (**Gemini**, **Veo**, **Lyria**), **modelos de socios** curados (**Claude**, **Grok**, **Mistral**) y **modelos abiertos** (**Llama**, **DeepSeek**, **Mistral**, **Qwen**), desplegados mediante un patrón coherente.
- Conozca el papel de **AI Hypercomputer** y de **Cloud TPU** (ASIC diseñados a medida con HBM, compilador XLA, MXU de 128x128 y slices), y cuándo una carga de trabajo encaja en CPU, GPU o TPU.
- Relacione las herramientas de bajo código y sin código (**Agent Studio**, **Agent Search**, **Agent Garden**, **Gemini Enterprise** y las API de IA preentrenadas) con el acceso más amplio de la organización a la IA.

## Resumen

- Google Cloud combina la gobernanza empresarial, un ecosistema abierto de modelos, infraestructura de IA diseñada a medida y herramientas de bajo código en una sola pila unificada.
- **Agent Platform** ofrece **Identity & IAM**, **Agent Gateway**, gobernanza semántica, seguridad de contenido y controles de IA responsable para que los despliegues cumplan la normativa.
- **Model Garden** centraliza modelos de Google, de socios y abiertos, con análisis de vulnerabilidades y de puntos de control, además de políticas de organización que determinan qué modelos pueden desplegar los equipos.
- **AI Hypercomputer** y **Cloud TPU** aceleran el entrenamiento y el servicio de cargas grandes dominadas por matrices, y complementan a las CPU y las GPU para los distintos requisitos de carga de trabajo.
- **Agent Studio**, **Agent Garden**, **Agent Search**, **Gemini Enterprise** y las API de IA preentrenadas acercan la IA generativa a los equipos de producto, operaciones y análisis sin exigir una ingeniería de ML profunda para cada tarea.
