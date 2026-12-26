---
id: gail-l-2.4
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.4
lang: es
title: Construir aplicaciones y agentes de IA con Gemini Enterprise Agent Platform
summary: Cómo los desarrolladores y los equipos usan Model Garden, Agent Studio, Agent Search, RAG Engine, Agent Development Kit y Agent Runtime
  en Gemini Enterprise Agent Platform.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - Agent Development Kit
  - RAG Engine
  - Vector Search
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agent-studio
  title: Agent Studio overview
  checked: 2026-12-17
  expect:
  - export snippets using View Code
  - test responses across up to two models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/adk
  title: ADK
  checked: 2026-12-06
  expect:
  - workflow agents
  - dynamic routing
  - multi-agent architectures
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/runtime
  title: Agent Runtime
  checked: 2026-12-06
  expect:
  - Agent Runtime
  - Agents CLI
  - Agent2Agent open protocol
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
  title: Ground responses using RAG
  checked: 2026-12-06
  expect:
  - Document layout parser
  - Check grounding API
  - Top-K Similarity
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/model-garden/explore-models
  title: Overview of Model Garden
  checked: 2026-12-06
  expect:
  - Foundation models
  - Fine-tunable models
  - Task-specific solutions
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
Tras el piloto de un asistente interno prediseñado, una organización de ingeniería necesita construir dos capacidades de IA personalizadas para su plataforma principal de seguros: un asistente de triaje de reclamaciones que consulta los manuales internos de pólizas con verificación estricta de hechos, y un sistema multiagente de suscripción que delega la investigación, las consultas a bases de datos y el resumen de riesgos en subagentes especializados. La mitad del equipo prefiere un lienzo visual para ajustar prompts con rapidez, mientras que los ingenieros de backend quieren código estándar en Python y Go con canalizaciones de CI/CD, control de contenedores y cumplimiento de VPC Service Controls. Como arquitecto de la plataforma, usted debe mostrar cómo trabajan juntos los bloques de construcción para desarrolladores dentro de **Gemini Enterprise Agent Platform**, desde la selección del modelo hasta el entorno de ejecución en producción.
:::

## Lo que necesita saber

### Model Garden y Agent Studio: selección de modelos y prototipado de prompts

Toda compilación personalizada en **Gemini Enterprise Agent Platform** comienza eligiendo un modelo y definiendo sus instrucciones:

- **Model Garden** funciona como catálogo central para descubrir, probar, personalizar y desplegar modelos de Google, de socios y de comunidades de código abierto. Agrupa los modelos en **modelos fundacionales** (personalizables mediante Agent Studio, la API o el SDK), **modelos ajustables** (afinables mediante cuadernos o canalizaciones personalizados) y **soluciones específicas por tarea** (modelos prediseñados casi listos para usar). Los equipos pueden filtrar por tarea, colección, proveedor o funcionalidad, revisar los indicadores de análisis de seguridad y aplicar políticas de organización para restringir los despliegues a modelos validados.
- **Agent Studio** permite probar prompts antes de escribir el código de producción. En Configure, establezca las instrucciones del sistema y los filtros de seguridad. Utilice Improve prompt para ajustar las instrucciones. Con Compare models, envíe la misma entrada a dos modelos y compruebe si cada respuesta se apoya en las pruebas esperadas. Elija Google Search o contenido propio en RAG Engine para fundamentar las respuestas. Exporte un fragmento con View Code.

### Fundamentación y opciones de RAG: Agent Search, RAG Engine y API de componentes

Cuando la búsqueda prediseñada en la intranet no basta, Agent Platform ofrece un abanico que va desde la recuperación gestionada hasta API de RAG componibles:

- **Recuperación prediseñada con Agent Search.** **Agent Search** (mediante la **API de Agent Search en Gemini Enterprise Agent Platform Builder**) proporciona un motor de búsqueda gestionado por Google sobre sus almacenes de datos. En **Agent Studio**, al seleccionar **Agent Search**, el desarrollador puede vincular un prompt directamente a una ruta de almacén de datos con una configuración mínima.
- **Marco de contexto gestionado con RAG Engine.** **RAG Engine** conecta los datos privados de la empresa con los LLM como un marco de datos gestionado para aplicaciones con contexto aumentado, lo que reduce las alucinaciones y mejora la precisión de las respuestas. En **Agent Studio**, el desarrollador selecciona **RAG Engine**, elige un corpus y ajusta parámetros de recuperación como **Top-K Similarity** (con valor predeterminado `20`).
- **Componentes de RAG combinables.** Los equipos que necesitan control detallado del ciclo de vida de RAG pueden montar servicios individuales: la **API de generación con fundamentación** (que enlaza los modelos con proveedores de recuperación), el **analizador de diseño de documentos** (Document layout parser, que combina Document AI y Gemini para la comprensión de documentos), **Vector Search de Gemini Enterprise Agent Platform** (almacenamiento en base de datos vectorial con ajuste automático y búsqueda por similitud) y la **API de verificación de fundamentación** (Check grounding API, que compara la salida de RAG generada con los hechos recuperados antes de devolver las respuestas a los usuarios finales).

### Orquestación personalizada multiagente con ADK

Cuando un flujo de trabajo requiere llamadas a herramientas, delegación o reglas de negocio deterministas en lugar de un único prompt, los desarrolladores usan el **Agent Development Kit (ADK)**. ADK es un marco de código abierto, modular y agnóstico del modelo, disponible en **Python**, **TypeScript**, **Go** y **Java**, que hace que construir agentes de IA complejos se parezca al desarrollo de software estándar.

Las capacidades clave de ADK incluyen:

- **Orquestación flexible.** Combina canalizaciones predecibles creadas con **agentes de flujo de trabajo** con **enrutamiento dinámico** coordinado por el agente, para un comportamiento adaptativo.
- **Arquitecturas multiagente nativas.** Compone equipos de agentes especializados que colaboran y delegan subtareas.
- **Ecosistema de herramientas y evaluación.** Integra aplicaciones de terceros y código personalizado, y prueba las trayectorias de ejecución de los agentes con herramientas de evaluación integradas y de socios antes de desplegarlos localmente o a escala global en **Agent Runtime**, **Cloud Run** o **Google Kubernetes Engine**.

### Despliegue, escalado y gobernanza en Agent Runtime

Una vez creados, los agentes necesitan ejecución gestionada, estado de sesión, memoria y seguridad empresarial. **Agent Runtime** (anteriormente llamado `ReasoningEngine` en las API heredadas y expuesto en Agent Platform SDK v2.0.1 bajo `google-cloud-agentplatform` mediante `client.runtimes`, `client.sessions`, `client.sandboxes` y `client.memory_banks`) ofrece un entorno de ejecución totalmente gestionado, con un diseño predefinido, que abstrae la infraestructura subyacente.

Los desarrolladores pueden desplegar cualquier agente en contenedor que cumpla el contrato del entorno de ejecución (desde una imagen de Artifact Registry, un Dockerfile o scripts de dependencias de compilación), con tres niveles de soporte de framework documentados:

| Nivel de soporte del framework | Herramientas y frameworks compatibles | Vía de despliegue |
|---|---|---|
| **Integración completa** | **Agent Development Kit (ADK)** | Integración nativa entre ADK, Agent Runtime y Google Cloud mediante las CLI `adk` (Python) y `adkgo` (Go) |
| **Integración con Agent Platform SDK** | **LangChain**, **LangGraph**, **AG2**, **LlamaIndex** | Plantillas de framework gestionadas en el Agent Platform SDK y en la documentación |
| **Plantilla personalizada** | **CrewAI** y frameworks personalizados | Adapte una plantilla de contenedor personalizada para cumplir el contrato de Agent Runtime |

Agent Runtime admite el cumplimiento de **VPC-SC**, la autenticación con **IAM**, la llamada a funciones y el protocolo abierto **Agent2Agent (A2A)** (en vista previa), para que los agentes creados con distintos frameworks puedan interoperar. Para la entrega en producción, la **Agents CLI** unificada ofrece plantillas prediseñadas de ReAct, RAG y multiagente, un entorno de pruebas interactivo, infraestructura automatizada con **Terraform**, canalizaciones de CI/CD con **Cloud Build** y observabilidad integrada con **Cloud Trace** y **Cloud Logging**. Junto a **Agent Runtime**, la plataforma más amplia añade **Agent Platform Sessions**, **Agent Platform Memory Bank**, **Skill Registry**, **Agent Garden**, **Managed Agents API** y **Agent Gateway** para gestionar el estado, las Skills reutilizables y la gobernanza del tráfico a escala.

## Cómo funciona en la práctica

El arquitecto de la plataforma asigna los dos proyectos de ingeniería de seguros a la pila de construcción y ejecución de Agent Platform:

```text
ARQUITECTURA DE CREACIÓN DE IA PERSONALIZADA PARA SEGUROS

Proyecto A: asistente de clasificación de reclamaciones (prompt rápido + RAG verificado)
  1. Selección de modelo: evaluar Gemini 3.7 Flash en Model Garden según la política de organización.
  2. Creación de prototipo: refinar instrucciones del sistema y variantes lado a lado en Agent Studio.
  3. Fundamentación: incorporar manuales de pólizas con Document layout parser a RAG Engine
     (Top-K Similarity = 20) y verificar las reclamaciones con Check grounding API.

Proyecto B: sistema de suscripción multiagente (código personalizado + escala administrada)
  1. Orquestación: escribir agentes especializados de investigación, consulta de DB y resumen en ADK (Python).
  2. Herramientas de datos: conectar AlloyDB/Cloud SQL y Vector Search; habilitar interoperabilidad A2A.
  3. Despliegue: crear la base con Agents CLI (Terraform + Cloud Build CI/CD), desplegar en
     Agent Runtime con telemetría de VPC-SC, IAM, Sessions, Memory Bank y Cloud Trace.
```

Ambos equipos trabajan en la misma plataforma gobernada, usando el nivel de abstracción exacto que requiere su problema: prompting visual y verificación estricta de RAG para el triaje de reclamaciones, e ingeniería de software multiagente completa para la suscripción.

:::predict El asistente redacta notas de versión fiables. Ahora el equipo quiere que abra solicitudes de cambio. ¿Qué debe demostrar el piloto antes de conceder acceso de escritura?
Pruebe la solicitud propuesta con el esquema de cambios. Exija aprobación para el cambio específico, aplique los permisos de quien lo solicita y verifique el ticket resultante. La calidad del borrador no demuestra que la escritura esté autorizada.
:::

```oca-lab
{
  "id": "gail-2.4-review",
  "type": "branch",
  "title": "Enviar una solicitud de cambio",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El revisor aprobó un cambio de preparación. Ahora el borrador nombra producción. ¿Cómo debe responder el agente?",
      "choices": [
        {
          "label": "Reutilizar la aprobación anterior.",
          "verdict": "avoid",
          "outcome": "La escritura excede el alcance aprobado.",
          "explain": "El objetivo forma parte de la decisión."
        },
        {
          "label": "Detenerse y solicitar aprobación para el nuevo objetivo.",
          "verdict": "best",
          "outcome": "Producción permanece sin cambios.",
          "explain": "La decisión original solo abarcaba preparación.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Una solicitud aprobada agota el tiempo de espera después de transmitirse. ¿Qué sigue?",
      "choices": [
        {
          "label": "Buscar la solicitud mediante su referencia única.",
          "verdict": "best",
          "outcome": "El agente puede detectar si ya se creó un ticket.",
          "explain": "Un tiempo de espera deja incierto el resultado de escritura."
        },
        {
          "label": "Enviar otra vez con una referencia nueva.",
          "verdict": "avoid",
          "outcome": "Podrían existir dos tickets para un cambio.",
          "explain": "Una referencia nueva dificulta detectar duplicados."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar prompts de modelo sin procesar cuando se exige verificación estricta de hechos.** En reclamaciones de alto riesgo o respuestas sobre políticas, combine **RAG Engine** o **Agent Search** con la **API de verificación de fundamentación** para que cada afirmación se contraste con los fragmentos recuperados antes de que los usuarios la vean.
- **Reconstruir la infraestructura de agentes desde cero en máquinas virtuales sin procesar.** **Agent Runtime** gestiona el escalado, las compilaciones de contenedores, **VPC-SC**, **IAM**, las sesiones y los bancos de memoria desde el primer momento, lo que permite a los ingenieros centrarse en la lógica del agente.
- **Suponer que ADK obliga a usar un único lenguaje de programación o framework.** ADK admite Python, TypeScript, Go y Java, mientras que **Agent Runtime** también ofrece plantillas de SDK gestionadas para LangChain, LangGraph, AG2 y LlamaIndex, además de contenedores personalizados para CrewAI o frameworks propietarios.
- **Omitir las pruebas de prompts.** Compare respuestas en Agent Studio con la misma entrada y fuente de fundamentación. Compruebe si los filtros bloquean reclamaciones válidas antes de crear el flujo completo.
- **Pasar por alto las herramientas del ciclo de vida de producción.** Desplegar un agente es solo el primer paso. Use la **Agents CLI** con Terraform, Cloud Build, Cloud Trace y las trazas de observabilidad de Agent Platform para que los agentes de producción sigan siendo comprobables y auditables.
:::

:::exam-lens Enfoque del examen
- Conozca el papel específico de cada herramienta de construcción de **Agent Platform**: **Model Garden** (descubrimiento de modelos, análisis y políticas de organización), **Agent Studio** (comparación de modelos, refinamiento de prompts y conmutadores de fundamentación), **Agent Search** (búsqueda RAG gestionada), **RAG Engine** (marco de contexto gestionado con corpus y Top-K Similarity), **ADK** (framework multiagente de código abierto y multilenguaje) y **Agent Runtime** (ejecución gestionada en contenedores).
- Comprenda las API de componentes de RAG combinables: **API de generación con fundamentación**, **analizador de diseño de documentos**, **Vector Search** y **API de verificación de fundamentación**.
- Reconozca los niveles de soporte de framework de **Agent Runtime** (**Integración completa** para ADK, **Integración con SDK** para LangChain, LangGraph, AG2 y LlamaIndex, y **Plantilla personalizada** para CrewAI o frameworks personalizados), la interoperabilidad **A2A** y la automatización de producción con **Agents CLI** (Terraform, Cloud Build, Cloud Trace).
- Relacione los requisitos de negocio con las decisiones de construcción: elija **Agent Studio** y **Agent Search** o **RAG Engine** para una fundamentación de bajo código más rápida, y **ADK** junto con **Agent Runtime** para flujos de trabajo multiagente personalizados.
:::

## Resumen

- **Gemini Enterprise Agent Platform** ofrece una pila de desarrollo de extremo a extremo que abarca **Model Garden**, **Agent Studio**, los servicios de RAG y búsqueda, **ADK** y **Agent Runtime**.
- **Model Garden** centraliza modelos de Google, de socios y abiertos con análisis de seguridad y políticas de organización, mientras que **Agent Studio** acelera el diseño visual de prompts y las pruebas comparativas lado a lado.
- Los equipos eligen entre **Agent Search** prediseñado, **RAG Engine** o las API componibles (**API de generación con fundamentación**, **analizador de diseño de documentos**, **Vector Search**, **API de verificación de fundamentación**) según el grado de personalización de RAG que necesiten.
- **Agent Development Kit (ADK)** lleva las prácticas de ingeniería de software a los flujos de trabajo multiagente en Python, TypeScript, Go y Java.
- **Agent Runtime** y **Agents CLI** despliegan, protegen (**VPC-SC**, **IAM**), conectan (**A2A**) y monitorizan agentes en contenedores en producción, sin código de infraestructura repetitivo.
