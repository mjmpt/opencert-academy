---
id: gail-l-2.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.3
lang: es
title: Transformar la experiencia del cliente con Agent Search, la fundamentación con Google Search y Gemini for CX
summary: Cómo Agent Search, Grounding with Google Search y los productos de Gemini for customer experience potencian el descubrimiento en la tienda,
  el soporte conversacional y la orientación a los representantes de servicio.
origin: ai-draft
sources:
- url: https://cloud.google.com/gemini/customer-experience
  title: Gemini for customer experience
  checked: 2026-12-13
  expect:
  - Customer Experience Agent Studio
  - AI Commerce Search
  - Customer Experience Insights
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-13
  expect:
  - Grounding with Agent Search
  - Grounding metadata
  - Grounding chunks
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-13
  expect:
  - Grounding with Google Search
  - Google Search Suggestions
  - Inline citations
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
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
Un minorista omnicanal enfrenta dos quejas de clientes tras un trimestre festivo muy intenso. Los compradores en línea se quejan de que la barra de búsqueda del sitio web devuelve coincidencias por palabras clave irrelevantes y no puede responder preguntas de producto de varias partes, mientras que los clientes por teléfono y chat esperan demasiado en espera y repiten su historial de pedidos cada vez que los transfieren a un representante en vivo. Los supervisores del centro de contacto también pasan semanas revisando a mano muestras de transcripciones de llamadas para averiguar por qué se dispararon los reembolsos en una región. Como responsable de la experiencia del cliente, usted debe combinar los servicios de fundamentación de Google Cloud y las herramientas de **Gemini for customer experience** para modernizar el descubrimiento en la tienda, automatizar la atención 24/7, orientar a los representantes humanos y mostrar información de servicio en tiempo real.
:::

## Lo que necesita saber

### Fundamentar las respuestas dirigidas al cliente con Agent Search

Cuando los clientes hacen preguntas en un sitio web o en una aplicación móvil, los modelos de lenguaje sin fundamentación corren el riesgo de inventar políticas de producto o condiciones de garantía desactualizadas. **Grounding with Agent Search** conecta los modelos Gemini compatibles directamente con las páginas de su propio sitio web o con documentos no estructurados (como archivos PDF, HTML y TXT almacenados en Cloud Storage) para implementar la generación aumentada por recuperación (RAG).

Datos clave de implementación para **Grounding with Agent Search**:

- **Fuentes de datos y configuración.** Los administradores habilitan **AI Applications** en la consola de Google Cloud (disponible en las ubicaciones `global`, `eu` y `us`) y crean almacenes de datos a partir de patrones de URL del sitio web (con reglas de inclusión y exclusión y la indexación avanzada opcional del sitio) o de carpetas de documentos de Cloud Storage, con frecuencia de sincronización configurable y análisis de documentos.
- **Escala y combinación.** Una solicitud admite hasta **10 fuentes de datos de Agent Search** y puede combinarse con **Grounding with Google Search**. El acceso se controla con permisos de IAM (`discoveryengine.servingConfigs.search` mediante los roles `Discovery Engine Viewer` o `Discovery Engine Editor`).
- **Citas verificables.** Las respuestas fundamentadas correctas devuelven `groundingMetadata`, que contiene `retrievalQueries`, `groundingChunks` (URI y títulos recuperados) y `groundingSupport` (que asocia los fragmentos de texto generado con índices de fragmento concretos), de modo que su tienda o su widget de soporte puedan mostrar citas en línea. Tenga en cuenta que una baja relevancia de las fuentes o unas respuestas incompletas pueden provocar que se omitan los metadatos, y que las puntuaciones de confianza del soporte de fundamentación no están disponibles para Gemini 2.5 y versiones posteriores.

### Fundamentación con Google Search para conocimiento general y datos web actuales

Mientras **Agent Search** ancla las respuestas en su catálogo propietario y en su centro de ayuda, **Grounding with Google Search** conecta los modelos Gemini con datos web de acceso público, conocimiento general e información de internet en tiempo real. También incluye **Grounding with Google Image Search** (en vista previa) para aportar contexto visual a los modelos de generación de imágenes.

El despliegue de **Grounding with Google Search** en aplicaciones orientadas al cliente implica reglas operativas y de cumplimiento específicas:

- **Requisitos de visualización de Search Suggestions.** Cuando una respuesta de la API incluye **Google Search Suggestions** (antes llamadas Search Entry Points), las aplicaciones de producción deben mostrar los chips de sugerencias de búsqueda proporcionados, salvo que aplique una exención según las condiciones de servicio y de precios específicas. Los chips deben renderizarse con el HTML y el CSS proporcionados (`renderedContent`), igualar el ancho de la respuesta fundamentada, adaptarse correctamente a los modos claro y oscuro y llevar al usuario directamente a la página de resultados de Search al pulsarlos, sin pantallas intermedias ni resultados de búsqueda competidores colocados junto a ellos.
- **Configuración y límites.** En los modelos que admiten temperatura personalizada, Google recomienda `1.0` como valor inicial para obtener resultados óptimos de fundamentación con Search. Compruebe el modelo de destino antes de establecer este parámetro. El servicio tiene un límite predeterminado de **un millón de Grounding Prompts al día**, admite la localización geográfica mediante latitud y longitud (`latLng`), permite excluir dominios concretos (`exclude_domains`) y respeta las exclusiones de los editores mediante `Google-Extended` en `robots.txt`.
- **Combinación de herramientas y facturación de Gemini 3.** La API de Gemini no permite mezclar herramientas de búsqueda (`googleSearch`) con herramientas que no son de búsqueda, como la llamada a funciones (function calling) o la recuperación de RAG Engine, en la misma solicitud `generateContent`; varias herramientas solo se admiten cuando todas son de búsqueda. En los modelos **Gemini 3**, la facturación se cuenta por cada consulta de búsqueda que genera Gemini y envía a Search, lo que significa que un único prompt complejo del cliente puede provocar varias consultas de búsqueda facturables.

### Gemini for customer experience: comercio, soporte y orientación

**Gemini for customer experience** (**Gemini for CX**) unifica la búsqueda, las compras y el servicio posventa en una sola plataforma, con modelos de audio nativos para una voz natural en tiempo real en distintos idiomas y acentos, además de protocolos abiertos como el **Universal Commerce Protocol (UCP)** y el **Agent Payments Protocol (AP2)**. Sus ofertas principales cubren todo el ciclo de vida del cliente:

- **AI Commerce Search.** Sustituye las barras de búsqueda por palabras clave básicas por LLM ajustados al comercio que entienden la intención del comprador, ofrecen resultados y recomendaciones personalizadas, y generan resúmenes con IA y respuestas de varios turnos para aumentar la conversión y los ingresos por visitante.
- **Shopping agent (en vista previa).** Actúa como un conserje de compras multimodal dedicado desde el descubrimiento del producto hasta el pago: comprueba la disponibilidad en tiempo real, arma carritos complejos, aplica programas de fidelización y promociones, y ejecuta acciones con consentimiento.
- **Customer Experience Agent Studio.** Un lienzo de arrastrar y soltar que permite a empleados de cualquier nivel de habilidad crear, probar y desplegar agentes de soporte multimodal 24/7 en días y con un esfuerzo de ingeniería casi nulo. Estos agentes de soporte se conectan directamente con el **Shopping agent**, de modo que cada interacción de servicio conserva el contexto histórico de compra.
- **Agent Assist.** Ofrece a los representantes humanos de servicio al cliente orientación en el momento, recomendaciones de la mejor acción siguiente y simulaciones de formación personalizadas mediante **AI Coach** y **AI Trainer**, lo que ayuda a resolver incidencias más rápido y con mayor precisión, al tiempo que reduce el agotamiento y la rotación.
- **Customer Experience Insights.** Analiza las conversaciones con clientes en todas las operaciones y descubre tendencias de servicio expresadas en lenguaje natural, para el control de calidad en tiempo real y mejores resultados.
- **Food Ordering agent.** Diseñado para restaurantes, gestiona pedidos multilingües y multimodales en aplicaciones móviles, web, telefonía, quioscos y sistemas de los vehículos, manteniendo una voz de marca coherente.

| Capacidad o producto | Punto de contacto principal con el cliente | Mecanismo clave de datos o IA | Resultado empresarial principal |
|---|---|---|---|
| **Grounding with Agent Search** | Centros de ayuda web, aplicaciones de preguntas y respuestas internas o externas | RAG sobre hasta 10 almacenes de datos de sitios web o documentos de Cloud Storage | Respuestas fácticas y citadas a partir de contenido propio |
| **Grounding with Google Search** | Consultas de mundo abierto, actualidad y contexto visual | Google Web Search e Image Search públicos con Search Suggestions | Conocimiento general actualizado con citas en línea |
| **AI Commerce Search** y **Shopping agent** | Descubrimiento en la tienda digital y pago | LLM ajustados al comercio, razonamiento multimodal, UCP y AP2 | Mayor conversión, finalización de carritos e ingresos por visitante |
| **Customer Experience Agent Studio** | Atención al cliente por voz y chat 24/7 | Lienzo de flujos de trabajo de arrastrar y soltar, audio nativo en tiempo real, contexto compartido del Shopping agent | Resolución de autoservicio más rápida, sin repetir el historial |
| **Agent Assist** y **Customer Experience Insights** | Representantes del centro de contacto en vivo y control de calidad del servicio | AI Coach en tiempo real, simulaciones de AI Trainer, análisis de tendencias en lenguaje natural | Tiempos de atención menores, menor agotamiento de los representantes y QA basado en datos |

## Cómo funciona en la práctica

El equipo de CX minorista diseña un despliegue conectado que abarca la búsqueda en la tienda, el soporte de autoservicio y las operaciones del centro de contacto en vivo:

```text
ARQUITECTURA OMNICANAL DE EXPERIENCIA MINORISTA

1. Descubrimiento en tienda en línea y finalización de compra
   * AI Commerce Search sustituye la barra de búsqueda por palabras clave para interpretar la intención de catálogo.
   * El agente de compras (vista previa) guía la creación de carritos con varios artículos y las promociones de fidelidad.
   * El widget de preguntas y respuestas de ayuda y garantía usa Grounding con Agent Search (PDF de políticas + URL del sitio)
     y muestra citas integradas de groundingMetadata.

2. Autoservicio de soporte 24/7
   * Customer Experience Agent Studio despliega flujos de soporte por voz y chat.
   * Los agentes de soporte leen contexto histórico directamente del agente de compras.

3. Representantes en directo y aseguramiento de calidad
   * Las escalaciones complejas se transfieren a representantes mediante Agent Assist (AI Coach + AI Trainer).
   * Customer Experience Insights supervisa todas las transcripciones para detectar picos regionales de reembolsos.
```

Al combinar la fundamentación de **Agent Search** sobre políticas con **AI Commerce Search**, **Customer Experience Agent Studio**, **Agent Assist** y **Customer Experience Insights**, el minorista resuelve los fallos de búsqueda en la tienda, elimina los traspasos repetitivos y ofrece a los supervisores visibilidad en tiempo real sobre las tendencias de reembolsos.

:::predict Un cliente pregunta por el horario de hoy de la tienda y el estado de un reembolso privado. ¿Puede una búsqueda web pública fundamentar toda la respuesta?
Consulte una fuente pública actual para el horario de la tienda. Para el reembolso, verifique la identidad y consulte el servicio de pedidos autorizado. Si ese servicio no está disponible, indique que se desconoce el estado.
:::

:::warning Errores comunes
- **Combinar la fundamentación con Google Search y la llamada a funciones en una sola llamada a la API.** La API de Gemini rechaza las solicitudes que mezclan `googleSearch` con herramientas que no son de búsqueda, como la llamada a funciones o RAG Engine, en la misma llamada a `generateContent`. Mantenga las herramientas que no son de búsqueda en solicitudes separadas o en pasos de orquestación distintos.
- **Quitar las Search Suggestions de las respuestas fundamentadas.** Cuando la fundamentación con Google Search devuelve Search Suggestions, no mostrar los chips como se especifica (con estilos sin modificar, ancho equivalente y acceso directo a la página de resultados) incumple los requisitos de visualización, salvo que se cumpla una exención.
- **Dejar la temperatura de cara al cliente en valores bajos predeterminados para la fundamentación con Google Search.** En los modelos que admiten temperatura personalizada, Google recomienda `1.0` para Grounding with Google Search, en lugar de ajustes demasiado restrictivos. Compruebe el modelo de destino antes de cambiar este parámetro.
- **Tratar la búsqueda en la tienda y las preguntas sobre políticas como silos desconectados.** Cuando **Customer Experience Agent Studio** se conecta directamente con el **Shopping agent** y con los almacenes de datos de políticas fundamentadas, los clientes no tienen que repetir el contexto de su carrito o de su pedido durante el soporte.
- **Ignorar la facturación por consulta de la fundamentación con Search en Gemini 3.** Un único prompt complejo puede hacer que Gemini 3 emita varias consultas facturables de Google Search, así que vigile el diseño de los prompts y la expansión de consultas en momentos de mucho tráfico.
:::

:::exam-lens Enfoque del examen
- Sepa cuándo elegir **Grounding with Agent Search** (hasta 10 almacenes de datos propios de sitios web o documentos de Cloud Storage, controlados por IAM, con citas en línea) frente a **Grounding with Google Search** (conocimiento web público, hasta 1 millón de prompts al día, reglas de visualización de Search Suggestions y la recomendación de temperatura `1.0` para modelos que admiten temperatura personalizada).
- Conozca la restricción de la **API de Gemini** que impide combinar `googleSearch` con herramientas que no son de búsqueda en una sola llamada a `generateContent`, y cómo **Gemini 3** factura cada consulta de búsqueda generada.
- Identifique los productos de **Gemini for customer experience** (**Gemini for CX**) descritos en la documentación de Google Cloud: **AI Commerce Search**, **Shopping agent**, **Customer Experience Agent Studio**, **Agent Assist** (**AI Coach** y **AI Trainer**), **Customer Experience Insights** y **Food Ordering agent**.
- Comprenda cómo la conexión de **Customer Experience Agent Studio** con el **Shopping agent** conserva el historial del cliente entre el descubrimiento y el soporte.
:::

## Resumen

- **Grounding with Agent Search** ancla las respuestas de Gemini en hasta 10 almacenes de datos empresariales de sitios web o documentos, con citas verificables en línea y control de acceso mediante IAM.
- **Grounding with Google Search** aporta a los modelos contexto web y de imágenes públicas en tiempo real, regido por reglas de visualización de Search Suggestions, límites diarios de prompts y restricciones de tipo de herramienta.
- **AI Commerce Search** y el **Shopping agent** mejoran el descubrimiento de productos en la tienda, la creación de carritos y la conversión en el pago.
- **Customer Experience Agent Studio** permite desplegar rápidamente agentes de soporte por voz y chat 24/7 que comparten el contexto histórico con los flujos de compra.
- **Agent Assist** orienta a los representantes en vivo con **AI Coach** y **AI Trainer**, mientras que **Customer Experience Insights** convierte las conversaciones con clientes en análisis de servicio en tiempo real.
