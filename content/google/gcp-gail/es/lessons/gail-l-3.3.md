---
id: gail-l-3.3
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.3
lang: es
title: 'Fundamentar las salidas del modelo: Google Search, Agent Search y RAG'
summary: Cómo el grounding conecta las respuestas de Gemini con datos verificables propios, de terceros y del mundo mediante Google Search, Agent
  Search y RAG Engine.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/overview
  title: Grounding overview
  checked: 2026-12-06
  expect:
  - Reduces model hallucinations
  - Anchors model responses
  - configurable managed RAG service
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-google-search
  title: Grounding with Google Search
  checked: 2026-12-06
  expect:
  - world knowledge
  - Google Search Suggestions
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/grounding-with-vertex-ai-search
  title: Grounding with Agent Search
  checked: 2026-12-06
  expect:
  - Grounding with Agent Search
  - responses include grounding metadata
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/grounding/ground-responses-using-rag
  title: Ground responses using RAG
  checked: 2026-12-06
  expect:
  - Grounding generation API
  - Check grounding API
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
Un banco minorista tiene en marcha un asistente FAQ piloto para sus asesores de sucursal. Durante una reunión del comité directivo, los responsables de cumplimiento señalan un fallo grave: cuando un asesor preguntó por un cambio de comisiones anunciado tres días antes, el modelo inventó una política de exención de comisiones plausible a partir de sus datos de entrenamiento estáticos. El piloto también tuvo dificultades con las listas de verificación hipotecarias internas, almacenadas en carpetas de PDF, y no pudo mostrar qué documento respaldaba cada afirmación. La dirección detiene el despliegue y pide al responsable de IA que diseñe una estrategia de grounding que separe los hechos públicos de la web de las políticas internas del banco y que proporcione a los auditores enlaces claros a las fuentes.
:::

## Lo que necesita saber

### Qué es el grounding y por qué importa

Los modelos fundacionales generan respuestas a partir de patrones aprendidos durante el entrenamiento, lo que crea una fecha de corte del conocimiento y los deja ciegos ante los documentos privados de la empresa. En la IA generativa, el grounding es la capacidad de conectar la salida del modelo con fuentes de información verificables. Dar acceso a fuentes de datos específicas vincula la respuesta del modelo a esos hechos y reduce la probabilidad de contenido inventado.

En Gemini Enterprise Agent Platform, el grounding ofrece tres beneficios prácticos para el negocio:

- **Menos alucinaciones.** El grounding reduce las alucinaciones del modelo, que se producen cuando genera contenido fluido que no es factual.
- **Respuestas ancladas.** Las respuestas se mantienen vinculadas a sus fuentes de datos aprobadas, en lugar de a patrones genéricos del entrenamiento.
- **Auditabilidad.** Las respuestas fundamentadas pueden devolver el soporte de grounding, que incluye enlaces y metadatos que muestran qué fragmentos de origen respaldan afirmaciones concretas.

Cuando un prompt se fundamenta correctamente en un almacén de datos de Agent Search, la respuesta incluye `groundingMetadata`. Esos metadatos contienen `groundingChunks` (los elementos de origen recuperados) y `groundingSupport` (los segmentos de la respuesta emparejados con los índices de los fragmentos). Los modelos anteriores también devolvían puntuaciones de confianza de 0 a 1 para cada afirmación, aunque las puntuaciones de confianza no están disponibles para Gemini 2.5 y versiones posteriores. Si la relevancia de la fuente es baja o la información está incompleta, los metadatos de grounding pueden omitirse y la respuesta no quedará fundamentada.

### Datos empresariales propios, datos de terceros y datos del mundo

Elegir la fuente de grounding adecuada empieza por clasificar dónde reside la verdad para el caso de uso de su negocio.

- **Datos empresariales propios.** Políticas internas, catálogos de productos, manuales de RRHH y sitios web orientados al cliente que son propiedad de la organización. En Gemini Enterprise Agent Platform, estos datos se conectan mediante Grounding with Agent Search o Grounding with RAG Engine.
- **Datos de terceros.** Índices de socios externos, índices web especializados o sistemas de búsqueda existentes gestionados fuera del índice público de Google. Agent Platform admite Grounding with Elasticsearch, Grounding with your search API, Grounding with Parallel web search para un índice web optimizado para LLM, y Web Grounding for Enterprise, que usa un índice web diseñado para sectores muy regulados, con controles de cumplimiento.
- **Datos del mundo.** Información amplia y de acceso público, y noticias de actualidad en la web abierta, o contexto geográfico según la ubicación. Los modelos se conectan con el conocimiento del mundo mediante Grounding with Google Search, y el contexto geoespacial se añade con Grounding with Google Maps.

### Grounding con Google Search

Utilice Grounding with Google Search cuando su aplicación necesite conocimiento del mundo, cobertura amplia de temas o información pública actualizada de la web. Puede activarlo con un interruptor en Agent Studio o adjuntar la herramienta Google Search en la API de Gemini. Para obtener resultados óptimos, la documentación recomienda una temperatura de `1.0`. Se pueden excluir dominios específicos y personalizar los resultados según la ubicación geográfica del usuario final mediante coordenadas de latitud y longitud.

Tres reglas operativas y de política se aplican al grounding con Google Search:

- **Sugerencias de búsqueda de Google.** Cuando una respuesta incluye sugerencias de búsqueda, debe mostrarlas en las aplicaciones de producción, salvo que se cumplan las condiciones de omisión de la página de Términos específicos del servicio y precios. La API devuelve `webSearchQueries` y HTML y CSS conformes en `renderedContent`. La sugerencia debe mostrarse sin modificar, mantenerse visible junto a la respuesta fundamentada y enviar a los usuarios directamente a la página de resultados de Search al pulsarla, sin pantallas intersticiales adicionales.
- **Controles de editores y cuotas.** El grounding con Google Search no utiliza páginas web que prohíban `Google-Extended` en `robots.txt`. El servicio tiene además un límite de un millón de prompts de grounding al día, salvo que se solicite más a la asistencia de Google Cloud.
- **Combinaciones de herramientas y facturación.** En la API de Gemini no se pueden combinar herramientas de búsqueda, como `googleSearch`, con herramientas que no son de búsqueda, como la llamada a funciones o la herramienta de recuperación de RAG Engine, en la misma solicitud `generateContent`. En los modelos Gemini 3, la facturación se realiza por cada consulta de búsqueda que Gemini genera y envía a Search, y un único prompt complejo puede desencadenar varias consultas.

### Agent Search, RAG Engine y las API RAG de componentes

Para el contenido privado de la empresa, la práctica recomendada es la generación aumentada por recuperación (RAG). Un flujo de trabajo RAG busca en un índice incrustado con el significado semántico de su texto fuente, recupera los pasajes con mejor coincidencia y los entrega al modelo antes de generar la respuesta.

Google Cloud ofrece dos rutas RAG gestionadas y bloques de construcción modulares:

- **Grounding with Agent Search.** Usa un motor de búsqueda gestionado por Google, creado en AI Applications. Los almacenes de datos se construyen a partir de patrones de URL de sitios web (con reglas opcionales de inclusión y exclusión) o de documentos no estructurados en Cloud Storage, como archivos PDF, HTML y TXT, con frecuencia de sincronización configurable y opciones de análisis. El grounding admite hasta 10 fuentes de datos de Agent Search en una solicitud y puede combinarse con Grounding with Google Search. El acceso requiere el permiso `discoveryengine.servingConfigs.search`, que proporcionan los roles IAM de Discovery Engine Viewer o Editor.
- **Grounding with RAG Engine.** Un servicio RAG gestionado y configurable en Gemini Enterprise Agent Platform, para equipos que quieren control directo sobre los corpus y la configuración de recuperación. En Agent Studio, se selecciona el corpus y se ajusta Top-K Similarity, que por defecto es 20.
- **API RAG combinables.** Mediante la API Agent Search Builder, los equipos pueden ensamblar canalizaciones RAG personalizadas a partir de componentes individuales: la API de generación de grounding para vincular recuperación y generación, el Document layout parser, que combina Document AI y Gemini para documentos complejos, Gemini Enterprise Agent Platform Vector Search para el almacenamiento vectorial de alto rendimiento, y la API Check grounding, que compara la salida de RAG con los hechos recuperados para verificar que las afirmaciones están fundamentadas antes de devolver la respuesta al usuario.

| Opción de grounding | Fuente de datos | Modelo de gestión | Mejor encaje empresarial |
|---|---|---|---|
| Grounding with Google Search | Datos públicos de la web y conocimiento del mundo | Índice web gestionado por Google | Noticias de mercado, hechos públicos, actualidad |
| Grounding with Agent Search | Sitios web de la empresa y documentos de Cloud Storage | Motor de búsqueda y almacenes de datos gestionados por Google | Políticas internas, preguntas frecuentes de atención al cliente, manuales de producto |
| Grounding with RAG Engine | Corpus personalizados con recuperación ajustable | Servicio RAG gestionado y configurable | Equipos que ajustan la fragmentación y la Top-K Similarity |
| Web Grounding for Enterprise | Índice web regulado | Grounding web orientado al cumplimiento | Sectores muy regulados que necesitan comprobaciones de la web pública |
| Elasticsearch o API de búsqueda | Índices existentes de terceros o empresariales | Índice gestionado por el cliente o por un socio | Organizaciones que reutilizan su infraestructura de búsqueda establecida |

## Cómo funciona en la práctica

El banco minorista diseña un plan de enrutamiento para su asistente de asesores. Antes de enviar cualquier consulta a Gemini, la aplicación clasifica el tipo de pregunta para que cada prompt llegue a la fuente de grounding adecuada y cumpla las reglas de auditoría.

```text
Ruta y verificación de consultas del asesor

1. Pregunta sobre política interna: "¿Cuál es la regla actual de exención de comisión por transferencia para cuentas Premier?"
   -> Fuente: Grounding con Agent Search (almacén de datos: bank-retail-policies-prod)
   -> Comprobación: confirmar que groundingMetadata devuelve groundingChunks y groundingSupport
   -> Salida: la respuesta cita la sección 4.2 del PDF de políticas con un enlace de origen seleccionable

2. Pregunta sobre mercado público: "¿El banco central cambió las tasas de referencia esta semana?"
   -> Fuente: Grounding con Google Search (temperature = 1.0, exclude_domains = [])
   -> Comprobación: mostrar Search Suggestions de renderedContent sin cambios junto a la respuesta
   -> Salida: decisión actual sobre tasas con enlaces web integrados y un chip de Search Suggestion

3. Borrador de cumplimiento de alto riesgo: "Resume nuestro nuevo calendario de comisiones para la carta al cliente."
   -> Fuente: corpus de RAG Engine (Top-K Similarity = 20) + Check grounding API
   -> Comprobación: verificar cada afirmación generada frente a los fragmentos de política recuperados
   -> Salida: entregar el borrador solo al asesor después de que Check grounding confirme respaldo
```

Para las preguntas que abarcan normas internas y noticias externas, el banco usa Grounding with Agent Search junto con Grounding with Google Search, pero mantiene la llamada a funciones en un paso de herramienta separado, porque la API de Gemini no mezcla `googleSearch` con herramientas que no son de búsqueda en una misma solicitud.

:::predict Un asesor de sucursal necesita una tasa de referencia publicada y una regla confidencial de descuento interno. ¿De dónde debe provenir cada parte de la respuesta?
Consulte una fuente pública autorizada y fechada para la referencia, y recupere la regla interna aprobada según los derechos de acceso del asesor. Cite cada dato por separado y omita el cálculo si falta cualquiera de las entradas.
:::

```oca-lab
{
  "id": "gail-3.3-review",
  "type": "branch",
  "title": "Revisar una respuesta fundamentada",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Ambas citas se abren, pero la página de referencia corresponde al trimestre pasado. ¿Qué debe cambiar?",
      "choices": [
        {
          "label": "Obtener una fuente que cubra la fecha solicitada.",
          "verdict": "best",
          "outcome": "La tasa se puede verificar para el periodo pertinente.",
          "explain": "Que un enlace funcione solo demuestra disponibilidad.",
          "next": "second"
        },
        {
          "label": "Usar el primer número de la página.",
          "verdict": "avoid",
          "outcome": "La respuesta puede aplicar una tasa obsoleta.",
          "explain": "La posición en la búsqueda no establece la fecha de vigencia."
        }
      ]
    },
    "second": {
      "prompt": "El asesor no tiene acceso a la regla de descuento. ¿Qué puede devolver el asistente?",
      "choices": [
        {
          "label": "Inferir el descuento a partir del ejemplo de otra sucursal.",
          "verdict": "avoid",
          "outcome": "El resultado no tiene una regla aplicable.",
          "explain": "Otra sucursal puede tener condiciones distintas."
        },
        {
          "label": "Proporcionar la referencia verificada y explicar el requisito de acceso.",
          "verdict": "best",
          "outcome": "La parte pública sigue siendo útil.",
          "explain": "El cálculo interno requiere una fuente autorizada."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que el grounding con Search funciona con cualquier herramienta.** Combinar `googleSearch` con la llamada a funciones o con la herramienta de recuperación de RAG Engine en una única llamada a `generateContent` falla en la API de Gemini.
- **Ocultar las sugerencias de búsqueda de Google.** Omitir las sugerencias de búsqueda o alterar su estilo infringe las reglas de visualización en producción, salvo que el caso de uso cumpla las condiciones de los Términos específicos del servicio y precios.
- **Omitir el paso de Check grounding en salidas sensibles.** Recuperar fragmentos no garantiza que cada frase de un resumen se mantenga fiel a la fuente; la API Check grounding añade una verificación explícita.
- **Superar el límite de 10 almacenes de datos.** Conectar más de 10 almacenes de datos de Agent Search a una misma solicitud de grounding no es compatible; consolide las colecciones de documentos relacionadas en AI Applications.
- **Ignorar los permisos de IAM en los almacenes de datos.** Los usuarios o principales de servicio sin `discoveryengine.servingConfigs.search` no pueden recuperar resultados fundamentados de Agent Search.
:::

:::exam-lens Enfoque del examen
- Sepa cómo el grounding reduce las alucinaciones, ancla las salidas a fuentes aprobadas y favorece la auditabilidad mediante `groundingMetadata`.
- Diferencie los datos empresariales propios (Agent Search, RAG Engine), los índices de terceros (Elasticsearch, API de búsqueda personalizadas, Web Grounding for Enterprise) y los datos del mundo (Google Search, Google Maps).
- Compare el RAG preconfigurado con Agent Search frente al RAG Engine configurable y las API modulares, como Document layout parser, Vector Search, la API de generación de grounding y la API Check grounding.
- Recuerde las reglas del grounding con Google Search: requisitos de visualización de las sugerencias de búsqueda, temperatura recomendada de 1.0, límite diario de un millón de prompts y restricciones de combinación de herramientas.
:::

## Resumen

- El grounding vincula las respuestas de la IA generativa a fuentes verificables para reducir las alucinaciones y aportar enlaces a las fuentes.
- Elija Google Search para el conocimiento público del mundo, Agent Search o RAG Engine para los documentos propios, y Web Grounding for Enterprise o API de búsqueda externas para necesidades especializadas de terceros.
- Agent Search admite hasta 10 almacenes de datos de sitios web o archivos no estructurados de Cloud Storage y puede combinarse con el grounding de Google Search.
- Las API RAG modulares permiten combinar Document layout parser, Vector Search, la API de generación de grounding y la API Check grounding para una verificación más estricta.
- Siga siempre las reglas de producción sobre sugerencias de búsqueda, permisos de IAM y combinaciones de herramientas de la API de Gemini.
