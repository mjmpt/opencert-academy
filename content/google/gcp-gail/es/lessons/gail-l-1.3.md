---
id: gail-l-1.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.3
lang: es
title: 'Las capas del panorama de la IA generativa: desde Cloud TPU hasta Gemini Enterprise'
summary: Cómo Google Cloud separa la infraestructura de IA, los modelos de base, Gemini Enterprise Agent Platform, los agentes autónomos y las
  aplicaciones de negocio, y qué significa cada capa para las decisiones empresariales.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/tpu/docs/intro-to-tpu
  title: Introduction to Cloud TPU
  checked: 2026-12-06
  expect:
  - application-specific integrated circuits
  - on-chip high-bandwidth memory
  - 128x128 systolic array
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform
  title: Gemini Enterprise Agent Platform
  checked: 2026-12-06
  expect:
  - enterprise-grade agents
  - Agent Development Kit
  - Agent Gateway
  - Agent Platform Memory Bank
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
  title: Agents overview
  checked: 2026-12-06
  expect:
  - low-code development environment
  - Agent Runtime
  - Agent Registry
  - Cloud Observability
- url: https://docs.cloud.google.com/gemini/enterprise/docs
  title: What is Gemini Enterprise?
  checked: 2026-12-06
  expect:
  - intranet search, AI assistant
  - permissions-aware access
  - Agent Gallery
  - Gemini Notebook for business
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
Un conglomerado de manufactura ultima su plan anual de inversión en IA, y cuatro departamentos tiran en direcciones opuestas. El equipo de investigación en aprendizaje automático quiere clústeres de aceleradores dedicados para entrenar un modelo de recomendación masivo. Ingeniería de productos quiere crear flujos de trabajo personalizados de varios pasos que llamen a las API internas de su ERP. Seguridad insiste en un único registro de auditoría y un plano de control de acceso antes de que cualquier bot toque los registros de la empresa. Mientras tanto, Recursos Humanos quiere que el personal busque políticas en SharePoint, Jira y Confluence el próximo mes sin escribir código. La dirección necesita un mapa de arquitectura limpio que separe la infraestructura, los modelos, las plataformas, los agentes y las aplicaciones, para que cada equipo compre o construya en la capa adecuada.
:::

## Lo que necesita saber

### Capa 1: Infraestructura (CPU, GPU y Cloud TPU)

En la base de la pila de IA generativa se encuentra la infraestructura de cómputo. En Google Cloud, las organizaciones ajustan el hardware a la carga matemática de cada trabajo entre CPU, GPU y Cloud TPU, accesibles mediante Compute Engine, Google Kubernetes Engine (GKE) y Gemini Enterprise Agent Platform:

- **CPU.** Ideales para la creación rápida de prototipos que necesitan máxima flexibilidad, modelos simples o pequeños con lotes pequeños, cargas de trabajo con muchas operaciones personalizadas de C++ o TensorFlow, o tareas limitadas por la E/S del host o por el ancho de banda de red.
- **GPU.** Adecuadas para modelos medianos y grandes con tamaños de lote efectivos mayores, modelos con operaciones personalizadas de PyTorch o JAX que deben ejecutarse parcialmente en CPU, u operaciones de TensorFlow no disponibles en Cloud TPU.
- **Cloud TPU.** Las Tensor Processing Units son circuitos integrados de aplicación específica (ASIC) desarrollados a medida por Google para operaciones matriciales a gran escala. Las TPU incluyen memoria de gran ancho de banda integrada en el chip (HBM) para modelos y tamaños de lote mayores, escalan a través de slices conectados con cambios mínimos de código y compilan los grafos mediante el compilador de álgebra lineal acelerada (XLA) en una unidad de multiplicación de matrices de arreglo sistólico de 128x128 (MXU). Las TPU destacan en modelos dominados por matrices, sin operaciones personalizadas de PyTorch o JAX en el ciclo de entrenamiento principal, en entrenamientos de semanas o meses, con tamaños de lote grandes y en embeddings ultragrandes de sistemas de ranking y recomendación.

Para los responsables de negocio, la implicación es clara: la mayoría de los equipos no necesitan aprovisionar slices de TPU sin procesar directamente, salvo que estén entrenando o sirviendo modelos personalizados masivos. Las capas superiores gestionadas consumen esta infraestructura automáticamente.

### Capa 2 y capa 3: Modelos y Gemini Enterprise Agent Platform

Por encima del hardware se sitúa la **capa de modelos**, que proporciona capacidades de base en modelos de Google (Gemini, Veo, Lyria), modelos de socios de terceros seleccionados (como Claude, Grok y Mistral) y modelos de pesos abiertos (como Llama, DeepSeek, Mistral y Qwen). Seleccionar en esta capa permite equilibrar la profundidad de razonamiento, la modalidad, la latencia y el costo sin diseñar redes neuronales desde cero.

La **capa de plataforma** es Gemini Enterprise Agent Platform, que convierte los modelos en bruto en software de producción. Agent Platform organiza todo el ciclo de vida en torno a cuatro pilares:

- **Build.** Cree sistemas fundamentados con rapidez usando Model Garden (más de 200 modelos de base), RAG Engine, Vector Search, Agent Studio, Agent Garden y el Agent Development Kit (ADK).
- **Scale.** Despliegue cargas de trabajo en entornos de ejecución sin servidor gestionados (Agent Engine / Agent Runtime), junto con Agent Platform Sessions y Agent Platform Memory Bank para la continuidad entre sesiones.
- **Govern.** Aplique la seguridad y el cumplimiento en cada interacción mediante Agent Gateway, IAM, la gobernanza semántica y la seguridad de contenido.
- **Optimize.** Mida y depure la calidad en producción mediante evaluaciones offline, evaluación simulada, supervisión en línea, optimización de prompts, trazas y vistas de topología.

Invertir en la capa de plataforma elimina la infraestructura auxiliar sin valor diferencial, al tiempo que conserva la propiedad total de los datos empresariales, las elecciones de modelo y las reglas de gobernanza.

### Capa 4: Agentes y gobernanza empresarial

Un **agente** combina un modelo de razonamiento con herramientas, memoria e instrucciones para completar tareas empresariales de varios pasos en sistemas externos, como resolver tickets de soporte, investigar prospectos o automatizar flujos de gastos. En Gemini Enterprise Agent Platform, las organizaciones eligen entre tres vías de desarrollo de agentes según la habilidad técnica:

- **Agent Studio (bajo código).** Un espacio de trabajo visual para descubrir modelos, probar prompts y crear agentes centrados en el negocio sin escribir código.
- **Managed Agents API (código gestionado).** Una API REST orientada a la configuración (combinada con la Interactions API en tiempo de ejecución) para agentes autónomos dentro de un sandbox gestionado, con habilidades y artefactos montados.
- **Agent Development Kit (ADK) (código personalizado).** Un marco modular e independiente del modelo para desarrolladores que crean orquestaciones complejas de múltiples agentes. Los equipos también pueden partir de ejemplos prediseñados en Agent Garden o de agentes especializados de Google, como CodeMender (parcheo de seguridad de código) y Gemini Deep Research Agent.

Es fundamental que la capa de agentes incluya gobernanza empresarial diseñada para escalar con múltiples agentes. Los agentes desplegados se registran en Agent Registry, reciben una identidad de agente con formato SPIFFE gestionada en IAM (con Agent Identity Auth Manager gestionando el acceso a herramientas delegado por el usuario mediante OAuth 2.0), y enrutan el tráfico a través de Agent Gateway para la inspección de Model Armor. App Design Center ofrece plantillas de infraestructura segura y repetibles, mientras que Cloud Observability (Cloud Trace, Cloud Logging, Cloud Monitoring, Topology) y el Gen AI evaluation service supervisan la latencia, el costo en tokens y las trazas de razonamiento.

### Capa 5: Aplicaciones (Gemini Enterprise)

En la parte superior de la pila se encuentra la **capa de aplicaciones**, diseñada para los trabajadores del conocimiento que quieren productividad inmediata en lugar de API o SDK. Gemini Enterprise es una plataforma de búsqueda en la intranet, asistente de IA y plataforma agéntica que conecta los datos de la organización mediante conectores prediseñados para sistemas como Confluence, Jira, Microsoft SharePoint y ServiceNow.

Gemini Enterprise ofrece una interfaz de búsqueda multimodal única con confianza integrada mediante SSO y acceso con reconocimiento de permisos, agentes listos para usar en Agent Gallery y asistentes RAG personalizables. Los empleados también usan Gemini Notebook for business junto con Gemini Enterprise para organizar notas, resumir fuentes y redactar entregables. Gemini Enterprise se ofrece en las ediciones Business, Standard, Plus, Pay-as-you-go y Frontline, y se integra con tres superficies de administración: Agent Platform (para políticas, gateway y observabilidad), Gemini Enterprise Admin (para licencias, conectores y permisos de usuario) y la Google Workspace Admin Console (para políticas de dominio de Workspace y registro de auditoría).

| Capa del panorama | Servicios principales de Google Cloud | Usuario o equipo principal | Decisión clave de negocio |
|---|---|---|---|
| Infraestructura | Cloud TPU, GPU, CPU (Compute Engine, GKE) | Ingenieros de plataformas de ML y de sistemas | Optimizar el costo de cómputo bruto, el tamaño de lote y la velocidad de entrenamiento |
| Modelos | Gemini, Veo, Lyria, Claude, Mistral, Llama, Qwen | Desarrolladores de IA y científicos de datos | Equilibrar la modalidad, la profundidad de razonamiento y el precio por token |
| Plataformas | Gemini Enterprise Agent Platform (RAG Engine, Vector Search, Model Garden) | Equipos de ingeniería de aplicaciones y MLOps | Construir, escalar, gobernar y optimizar sistemas de IA personalizados |
| Agentes | Agent Studio, ADK, Managed Agents API, Agent Runtime, Agent Gateway | Desarrolladores de código avanzado y creadores de bajo código | Automatizar tareas de varios pasos con identidad, herramientas y barreras de protección |
| Aplicaciones | Gemini Enterprise, Agent Gallery, Gemini Notebook for business | Todos los trabajadores del conocimiento y administradores de negocio | Adoptar rápidamente búsqueda, chat y agentes prediseñados listos para usar |

## Cómo funciona en la práctica

El conglomerado de manufactura asigna la solicitud de cada departamento a la capa más alta adecuada de la pila, evitando trabajo innecesario de infraestructura personalizada.

```text
Mapa de asignación de la pila de fabricación

Solicitud 1: búsqueda de políticas de RR. HH. en SharePoint, Jira, Confluence (plazo: 1 mes)
  Capa  : Aplicaciones (Gemini Enterprise)
  Acción : Habilitar conectores preconfigurados, SSO, búsqueda con permisos y Agent Gallery.
  Motivo    : No se requiere código personalizado; la gobernanza se aplica mediante Gemini Enterprise Admin.

Solicitud 2: flujo de excepciones de órdenes ERP que llama a API internas
  Capa  : Agentes + plataformas (Gemini Enterprise Agent Platform)
  Acción : Crear con ADK (o prototipar en Agent Studio), desplegar en Agent Runtime.
  Motivo    : Asigna SPIFFE Agent Identity y enruta mediante Agent Gateway + Model Armor.

Solicitud 3: servicio de resumen de documentos con modelos fundacionales administrados
  Capa  : Modelos + plataformas (MaaS + RAG Engine)
  Acción : Llamar a Gemini APIs con trazas de Cloud Observability y evaluación Gen AI.
  Motivo    : No se requiere administrar clústeres de VM o aceleradores.

Solicitud 4: entrenamiento de varias semanas de embeddings masivos de clasificación
  Capa  : Infraestructura (Cloud TPU mediante GKE o Agent Platform)
  Acción : Usar segmentos Cloud TPU con formas de tensor estáticas (múltiplos de 128/8).
  Motivo    : La carga de matrices con lotes grandes coincide con el diseño HBM y MXU de TPU.
```

Al ubicar Recursos Humanos en la capa de aplicaciones y reservar las Cloud TPU exclusivamente para el modelo de ranking a gran escala, la empresa obtiene victorias rápidas para el negocio y concentra las horas de ingeniería escasas donde el ajuste del hardware importa.

:::predict La fábrica ya tiene capacidad informática y un modelo probado. El personal aún copia los resultados entre la consola del modelo y un sistema de órdenes de trabajo. ¿Qué parte del plan de inversión aborda la demora?
Financie la conexión de la aplicación y su flujo de aprobación. Mida una orden de trabajo completa antes y después del piloto. Una inferencia más rápida por sí sola deja intacta la transferencia manual.
:::

```oca-lab
{
  "id": "gail-1.3-review",
  "type": "branch",
  "title": "Localizar la demora de fábrica",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La inferencia tarda dos segundos. Un supervisor dedica cuatro minutos a volver a escribir cada resultado. ¿Qué prueba apunta a la demora?",
      "choices": [
        {
          "label": "Completar un borrador de orden de trabajo para revisión.",
          "verdict": "best",
          "outcome": "El supervisor puede revisar un registro preparado.",
          "explain": "El borrador aborda el tiempo de transferencia medido.",
          "next": "second"
        },
        {
          "label": "Comprar aceleradores más rápidos.",
          "verdict": "avoid",
          "outcome": "Volver a escribir sigue tardando cuatro minutos.",
          "explain": "La computación solo representa segundos del proceso."
        }
      ]
    },
    "second": {
      "prompt": "El borrador ahorra tiempo, pero a veces nombra la máquina equivocada. ¿Qué debe impedir el envío?",
      "choices": [
        {
          "label": "Exigir que coincida con el registro del activo seleccionado.",
          "verdict": "best",
          "outcome": "Una discrepancia detiene el borrador para corregirlo.",
          "explain": "El identificador del activo determina adónde se dirige el trabajo."
        },
        {
          "label": "Aceptar una descripción fluida de la máquina.",
          "verdict": "avoid",
          "outcome": "Un borrador plausible puede llegar al equipo equivocado.",
          "explain": "La fluidez no confirma la identidad del equipo."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Construir desde la capa de infraestructura cuando una aplicación ya cubre la necesidad.** Aprovisionar clústeres de GPU o TPU para la búsqueda estándar en la intranet desperdicia meses, cuando Gemini Enterprise ya incluye conectores SaaS prediseñados y acceso con reconocimiento de permisos.
- **Ejecutar bucles personalizados de Python o formas dinámicas en Cloud TPU.** Como el compilador XLA compila los grafos justo a tiempo para el primer lote y rellena las dimensiones que no están alineadas a 128, las formas de tensor dinámicas o la lógica de ramificación degradan la eficiencia de la TPU.
- **Desplegar agentes con cuentas de servicio compartidas.** Usar credenciales genéricas compartidas oculta quién actuó sobre los datos; asigne a cada agente una identidad de agente única en IAM y enrute las llamadas a través de Agent Gateway.
- **Tratar la selección de modelos como toda la plataforma.** Las API de modelos en bruto carecen de RAG empresarial, memoria de sesión, trazas de observabilidad y aplicación de políticas, a menos que se combinen con los servicios de Agent Platform.
- **Pasar por alto la separación de las superficies de administración.** Los equipos de seguridad de la plataforma gestionan Agent Gateway e IAM en Agent Platform, mientras que los permisos de espacios de trabajo y conectores se gestionan en Gemini Enterprise Admin y en la Google Workspace Admin Console.
:::

:::exam-lens Enfoque del examen
- Conozca las cinco capas del panorama de la IA generativa (infraestructura, modelos, plataformas, agentes y aplicaciones) y el valor de negocio de comprar o construir en cada capa.
- Contraste CPU, GPU y Cloud TPU (ASIC, HBM, compilador XLA, MXU de 128x128, entrenamiento matricial de lotes grandes) y sepa qué cargas de trabajo encajan en cada una.
- Reconozca los cuatro pilares de Gemini Enterprise Agent Platform (Build, Scale, Govern, Optimize) y las tres vías de agentes (Agent Studio, Managed Agents API y ADK).
- Entienda cómo Agent Registry, Agent Identity, Agent Gateway, Model Armor y Cloud Observability gobiernan a los agentes empresariales.
- Conozca Gemini Enterprise como capa de aplicación para el usuario final, que ofrece búsqueda en la intranet, conectores SaaS prediseñados, acceso con reconocimiento de permisos, Agent Gallery y Gemini Notebook for business.
:::

## Resumen

- El panorama de la IA generativa abarca cinco capas: infraestructura, modelos, plataformas, agentes y aplicaciones, lo que permite a las organizaciones adoptar capacidades al nivel de abstracción adecuado.
- Las Cloud TPU aceleran el entrenamiento grande y dominado por matrices, así como las cargas de embeddings ultragrandes, mediante ASIC personalizados, HBM y compilación XLA, mientras que las GPU y las CPU cubren operaciones personalizadas y prototipos pequeños.
- Gemini Enterprise Agent Platform conecta modelos de Google, de socios y abiertos con los datos y la gobernanza empresariales a través de los pilares Build, Scale, Govern y Optimize.
- La capa de agentes admite el desarrollo de bajo código (Agent Studio), de código gestionado (Managed Agents API) y de código avanzado (ADK), protegidos por Agent Identity, Agent Registry y Agent Gateway.
- Gemini Enterprise aporta valor inmediato en la capa de aplicaciones, con búsqueda con reconocimiento de permisos sobre herramientas SaaS, asistentes de Agent Gallery y Gemini Notebook for business.
