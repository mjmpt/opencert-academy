---
id: gail-l-1.1b
exam: gcp-gail
lang: es
title: "El ciclo de vida del ML y la elección de un modelo de base"
summary: "Cómo Google Cloud estructura el ciclo de vida del aprendizaje automático en Gemini Enterprise Agent Platform y cómo los líderes seleccionan modelos según modalidad, contexto, seguridad, disponibilidad, costo y objetivo de negocio."
---

## Escenario

Una empresa global de logística celebra su revisión de arquitectura y presupuesto de mitad de año. Cuatro unidades de negocio han presentado proyectos independientes de IA generativa: un proceso de extracción de facturas que procesa miles de PDF por hora, un asistente de contratos legales que revisa acuerdos de proveedores de cientos de páginas, un chatbot de seguimiento de envíos y un equipo de investigación que prueba modelos de pesos abiertos. Cada unidad eligió un modelo distinto sin revisar los calendarios de retiro, el escaneo de seguridad, las opciones de servicio ni la economía de tokens. El vicepresidente de ingeniería pide un marco único que relacione cada proyecto con el ciclo de vida del aprendizaje automático y que establezca criterios claros para elegir el modelo de base adecuado en Google Cloud.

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
Logistics Model Selection Worksheet (Gemini Enterprise Agent Platform)

1. High-volume invoice extraction (10,000 PDFs/hour, strict JSON output)
   Criteria   : Multimodal PDF input, lowest cost per request, GA stability
   Choice     : Gemini 3.1 Flash-Lite via MaaS (Standard or Flex Pay-as-you-go)
   Lifecycle  : GA 12-month track (released May 7, 2026; retired May 7, 2027 or later)

2. Legal vendor contract review (300-page PDFs, complex clause reasoning)
   Criteria   : 1M token input context window, deep multi-step reasoning, citation quality
   Choice     : Gemini 4 Hydrogen via MaaS + RAG Engine
   Lifecycle  : Monitor retirement schedule; verify migration path before 2026/2027 dates

3. Customer shipment tracking chatbot (low-latency voice/text responses)
   Criteria   : Fast turn-around, tool use, online evaluation and observability
   Choice     : Gemini 3.8 Flash deployed with Agent Engine + Gen AI evaluation service
   Lifecycle  : Track online metrics and traces in Cloud Observability

4. Open-weights research pilot (custom domain experiment)
   Criteria   : Weight-level control, strict governance boundary
   Choice     : Open model from Model Garden with org policy allowlist
   Governance : Verify container/checkpoint scan status; budget endpoint VM compute
```

Al dirigir la extracción de alto volumen a Flash-Lite y reservar los modelos de razonamiento de vanguardia para los contratos complejos, la empresa evita gastar de más y garantiza que cada aplicación de producción esté sobre una versión GA con una postura de seguridad aprobada.

## Errores comunes

- **Usar un modelo de vanguardia para cada carga de trabajo.** Enviar la clasificación o la extracción simple de alto volumen a modelos de razonamiento de nivel superior incrementa innecesariamente los costos y la latencia.
- **Desplegar modelos en Preview en producción sin un plan alternativo.** Los modelos en Preview no tienen garantías de retiro de GA; las aplicaciones de producción necesitan modelos GA con al menos 12 meses de disponibilidad o un plan de migración probado.
- **Ignorar las fechas de retiro de modelos GA antiguos.** Modelos como Gemini 2.5 Pro y Gemini 2.5 Flash tienen fechas de retiro fijas, por lo que los equipos deben vigilar los IDs de reemplazo en la tabla del ciclo de vida.
- **Suponer que los modelos abiertos son gratuitos al ejecutarlos en Cloud.** Los modelos de pesos abiertos no tienen sobreprecio de API propietaria, pero aun así se paga el cómputo del entrenamiento personalizado, las máquinas virtuales de servicio de endpoints y Colab Enterprise.
- **Omitir las políticas de organización de Model Garden.** Sin listas blancas a nivel de organización, los equipos pueden desplegar puntos de control de terceros no revisados o marcados que incumplen los estándares de seguridad.

## Enfoque del examen

- Conozca las cinco etapas del ciclo de vida del ML (ingesta de datos, preparación de datos, entrenamiento del modelo, despliegue del modelo y gestión del modelo) y cómo Agent Platform organiza el trabajo en Build, scale, govern y optimize.
- Entienda el papel de Model Garden como catálogo unificado de modelos de primera parte de Google, de socios y de pesos abiertos, además de sus escaneos de seguridad de contenedores y puntos de control y sus políticas de organización.
- Relacione los requisitos de negocio con los criterios de selección: modalidad, ventana de contexto (como 1 millón de tokens), seguridad, disponibilidad GA frente a disponibilidad a plazo más corto o Preview, niveles de costo y rendimiento, y personalización.
- Distinga las API gestionadas MaaS (sin gestión de infraestructura) de los endpoints autogestionados en Model Garden.
- Conecte los objetivos de negocio con los cuatro patrones de valor de la IA generativa: crear, resumir, descubrir y automatizar.

## Resumen

- Gemini Enterprise Agent Platform unifica el descubrimiento, el ajuste, el despliegue, la gobernanza, la evaluación y la observabilidad de modelos a lo largo del ciclo de vida del ML.
- Model Garden ofrece modelos de Google, de socios y de pesos abiertos con patrones de despliegue coherentes, escaneo de vulnerabilidades y controles de políticas de organización.
- Elegir un modelo requiere equilibrar modalidad, ventana de contexto, seguridad, garantías de disponibilidad, niveles de costo (Standard, Priority y Flex Pay-as-you-go) y necesidades de ajuste.
- Los modelos GA ofrecen disponibilidad mínima de 12 meses o planes de vida más cortos con al menos 45 días de aviso de migración antes del retiro.
- Alinear las cargas de trabajo con crear, resumir, descubrir y automatizar evita pagar de más por el razonamiento de vanguardia en tareas simples de alto volumen.
