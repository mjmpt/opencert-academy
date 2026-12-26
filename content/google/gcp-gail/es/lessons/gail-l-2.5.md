---
id: gail-l-2.5
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-2.5
lang: es
title: 'Herramientas de agentes: conexión de agentes con herramientas, API y memoria'
summary: Cómo los agentes de IA usan la llamada a funciones, las muestras de Agent Garden, Memory Bank, las API prediseñadas de Google Cloud y
  la diferencia entre Agent Studio y Google AI Studio.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/agents
  title: Agents overview
  checked: 2026-12-13
  expect:
  - Agent Studio
  - Agent Gateway
  - Agent Registry
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tools/function-calling
  title: Introduction to function calling
  checked: 2026-12-13
  expect:
  - Fetching data
  - Taking action
  - OpenAPI schema format
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/agent-garden
  title: Agent Garden
  checked: 2026-12-13
  expect:
  - Ready-to-use samples
  - private data stores
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/scale/memory-bank
  title: Agent Platform Memory Bank
  checked: 2026-12-13
  expect:
  - long-term memories
  - Memory poisoning
- url: https://docs.cloud.google.com/document-ai/docs/overview
  title: Document AI overview
  checked: 2026-12-13
  expect:
  - unstructured data from documents
  - Form Parser
- url: https://docs.cloud.google.com/speech-to-text/docs
  title: Cloud Speech-to-Text documentation
  checked: 2026-12-13
  expect:
  - Google speech recognition
  - text transcription
- url: https://docs.cloud.google.com/natural-language/docs
  title: Cloud Natural Language documentation
  checked: 2026-12-13
  expect:
  - sentiment analysis
  - entity analysis
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/migrate/migrate-google-ai
  title: Migrate from Google AI Studio to Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Google AI Studio
  - Provisioned Throughput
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
Una compañía de seguros revisa su presupuesto trimestral de IA tras dos prototipos de reclamaciones paralelos. Un equipo usó Google AI Studio con una clave de API personal y pidió al modelo que adivinara de memoria los límites de las pólizas. El segundo equipo construyó un agente en Gemini Enterprise Agent Platform que lee fotos de accidentes subidas, transcribe las llamadas grabadas de los ajustadores, analiza presupuestos de reparación en PDF, consulta una base de datos de reclamaciones y recuerda las preferencias de contacto de cada asegurado en visitas posteriores. Los responsables de seguridad preguntan cómo el segundo equipo evitó que el agente realizara pagos no autorizados, y los responsables financieros preguntan por qué la empresa debería migrar los prototipos de Google AI Studio a Agent Studio en Gemini Enterprise Agent Platform antes de lanzarlos a los clientes.
:::

## Lo que necesita saber

### Cómo usan los agentes la llamada a funciones y los almacenes de datos

Un modelo de lenguaje independiente solo produce texto a partir del prompt y de sus datos de entrenamiento. En Gemini Enterprise Agent Platform, los agentes de IA utilizan razonamiento y herramientas externas para automatizar flujos de trabajo, descubrir información en distintos sistemas y realizar acciones gobernadas. Dos mecanismos centrales conectan un agente con sistemas externos: la llamada a funciones (function calling) y los servidores de Model Context Protocol (MCP).

La llamada a funciones, también conocida como uso de herramientas, proporciona al modelo definiciones estructuradas de herramientas externas con formato del esquema OpenAPI. Cuando un usuario envía un prompt, el modelo decide si necesita una herramienta externa. En lugar de ejecutar código directamente, el modelo devuelve datos estructurados que indican el nombre de la función y los valores de sus argumentos. Su aplicación o el entorno de ejecución del agente ejecuta la función, envía el resultado de vuelta al modelo en un mensaje `functionResponse` y permite que el modelo complete su respuesta. La llamada a funciones admite dos patrones empresariales principales:

- **Obtención de datos.** Recuperar hechos actualizados, como conversiones de divisas, el clima, fragmentos de bases de conocimiento o consultas en lenguaje natural convertidas en consultas SQL para BigQuery.
- **Ejecución de acciones.** Realizar operaciones como enviar formularios, asignar tickets de soporte, actualizar el estado de una aplicación o transferir una conversación.

También puede conectar agentes a API externas, almacenes de datos privados y cajas de herramientas de bases de datos mediante Agent Garden y servidores MCP. Como los agentes empresariales deben respetar los controles de acceso, Gemini Enterprise Agent Platform combina el uso de herramientas con **Agent Identity**, **Agent Registry** y **Agent Gateway**. Agent Registry funciona como un almacén centralizado y consultable de agentes y servidores MCP propios, de Google y de terceros, incluidos los nombres de herramientas MCP y las conexiones OAuth 2.0 gestionadas. Agent Identity asigna a cada agente desplegado un ID con formato SPIFFE para que los administradores puedan conceder permisos de IAM directamente sobre buckets de Cloud Storage o conjuntos de datos de BigQuery. Agent Gateway intercepta en tiempo de ejecución cada llamada saliente a una herramienta o agente para aplicar políticas de acceso y la inspección de Model Armor.

### Muestras de agentes prediseñadas en Agent Garden

Los equipos no necesitan construir cada flujo de trabajo de agente desde cero. **Agent Garden** es una biblioteca curada dentro de Gemini Enterprise Agent Platform que ofrece muestras de agentes listas para usar y prediseñadas para patrones comunes de IA, como la generación aumentada por recuperación (RAG), el soporte al cliente y la síntesis de investigación. Cada muestra incluye una lógica preconfigurada diseñada para integrarse con RAG Engine y Vector Search en Gemini Enterprise Agent Platform, y con modelos Gemini, además del código fuente de GitHub para cuando los desarrolladores quieran una personalización profunda.

Desde la consola de Agent Platform, los equipos seleccionan una muestra, definen el proyecto, la región y el modelo, y eligen una de tres opciones de despliegue:

- **Desplegar con Agents CLI.** La vía más rápida hacia una instancia de Agent Runtime para estudiantes, prototipos y pruebas rápidas.
- **Desplegar una implementación E2E con Application Design Center.** Una ruta de configuración visual de bajo código que usa plantillas como Agent Platform con gobernanza, indicada para producción a gran escala con seguimiento de costes FinOps, control de versiones, cumplimiento y canalizaciones de CI/CD.
- **Desplegar y registrar en Gemini Enterprise con Agents CLI.** Despliega el agente en Agent Runtime y lo registra en Gemini Enterprise para que los usuarios corporativos puedan descubrirlo e invocarlo bajo una gobernanza central.

Después del despliegue, los equipos pueden probar el agente en una interfaz de chat, activar el panel de depuración para inspeccionar el razonamiento y las llamadas a herramientas, y usar el menú Tools para conectar almacenes de datos privados o API externas.

### Sesiones de corta duración frente a Agent Platform Memory Bank

Los agentes de negocio suelen fallar cuando tratan cada conversación como nueva o intentan incluir años de historial de clientes en un solo prompt. Gemini Enterprise Agent Platform separa el estado de corto y de largo plazo en dos servicios complementarios:

- **Agent Platform Sessions.** Mantiene el historial cronológico de los mensajes del usuario, las respuestas del agente y las acciones de herramientas (`SessionEvents`) dentro de una única conversación, delimitado por un ID de usuario.
- **Agent Platform Memory Bank.** Extrae, consolida y almacena de forma dinámica recuerdos a largo plazo a lo largo de varias sesiones, de modo que el agente recuerde preferencias de usuario, tickets anteriores y hechos cambiantes sin saturar la ventana de contexto.

A diferencia del RAG sobre un repositorio estático de documentos, Memory Bank evoluciona de forma continua a medida que llegan nuevas conversaciones. Admite búsqueda por similitud limitada a una identidad concreta, reglas de extracción personalizables, caducidad automática por tiempo de vida (TTL) y condiciones de IAM. Como los recuerdos almacenados persisten entre sesiones, los equipos deben protegerse contra el **envenenamiento de memoria** (memory poisoning), en el que información falsa o maliciosa guardada en la memoria induce a error en sesiones futuras. Las defensas recomendadas incluyen la inspección con Model Armor, los ejercicios de red teaming, la ejecución en sandbox de las acciones críticas, las claves de cifrado gestionadas por el cliente (CMEK), el despliegue regional para la residencia de datos y VPC Service Controls.

### Servicios de IA de Google Cloud prediseñados y API de datos

Los agentes suelen combinar el razonamiento de Gemini con servicios especializados de Google Cloud y API de IA prediseñadas. En lugar de pedir a un modelo generalista que transcriba grabaciones largas o analice formularios fiscales complejos a mano, un agente llama a API de propósito específico y almacena los artefactos en servicios de datos gestionados:

- **Cloud Storage y bases de datos.** Los agentes almacenan audios, PDF y otros artefactos sin procesar en buckets de Cloud Storage, y consultan datos operativos estructurados o conjuntos de datos de BigQuery mediante permisos con alcance de IAM y cajas de herramientas de bases de datos.
- **Cloud Speech-to-Text.** Integra el reconocimiento de voz de Google en las aplicaciones para que un agente pueda enviar audio en streaming, audio corto o audio largo y recibir una transcripción de texto precisa.
- **Document AI.** Transforma datos no estructurados de documentos en campos estructurados, tablas y pares clave-valor adecuados para una base de datos. Los equipos seleccionan procesadores como Enterprise Document OCR, Form Parser para formularios estructurados, el analizador de diseño de Gemini para fragmentos con contexto, o extractores, clasificadores y divisores personalizados, e integran los resultados con Cloud Storage, BigQuery y Agent Search.
- **Cloud Natural Language API.** Ofrece comprensión del lenguaje natural prediseñada para el análisis de sentimiento, el análisis de entidades, el análisis de sentimiento por entidad, la clasificación de contenido y el análisis sintáctico.

### Elegir entre Google AI Studio y Agent Studio

Los líderes suelen preguntar cuándo un equipo debe quedarse en Google AI Studio y cuándo debe pasar a Agent Studio en Gemini Enterprise Agent Platform. Google AI Studio es una interfaz de navegador para la API de Gemini (`generativelanguage.googleapis.com`) que usa una cuenta personal de Google y autenticación con clave de API. Funciona bien para experimentos individuales iniciales, pero no incluye acuerdos de nivel de servicio (SLA) empresariales, certificaciones de cumplimiento, capacidad dedicada ni herramientas de MLOps. Además, en el nivel gratuito de la API de Gemini, los prompts y las respuestas pueden usarse para mejorar los productos de Google.

| Dimensión | Google AI Studio (API de Gemini) | Agent Studio en Gemini Enterprise Agent Platform |
|---|---|---|
| Endpoint y registro | `generativelanguage.googleapis.com` con una cuenta de Google | `aiplatform.googleapis.com` con una cuenta de facturación de Google Cloud |
| Autenticación y seguridad | Clave de API u OAuth | Cuentas de servicio de IAM, OAuth y Virtual Private Cloud |
| Cumplimiento y SLA | Sin SLA; sin certificaciones HIPAA ni SOC2 | Soporte empresarial 24/7, SLA, HIPAA, SOC2, residencia de datos, CMEK |
| Acceso a modelos y capacidad | Modelos de Google en un endpoint global | Modelos de Google y de terceros en Model Garden; Provisioned Throughput |
| Garantía de privacidad de datos | Los datos del nivel gratuito pueden usarse para mejorar los productos de Google (el nivel de pago no) | Los prompts, las respuestas y los datos nunca se usan para mejorar los productos de Google |
| Ciclo de vida y MLOps | Conjunto estándar de funciones; sin suite de MLOps | MLOps completo: ajuste de modelos, evaluación, Model Monitoring, Model Registry |

Al pasar de Google AI Studio a Agent Studio, los equipos habilitan las API de Google Cloud necesarias (incluidas la API de Gemini Enterprise Agent Platform, la de Cloud Storage, la de Cloud Logging, la de Cloud Monitoring y la de Cloud Trace), convierten los archivos de prompts descargados a JSON para su importación, suben los conjuntos de datos de ajuste a Cloud Storage, reentrenan en Agent Platform los modelos personalizados y eliminan las claves de API que ya no se usan.

## Cómo funciona en la práctica

El equipo de reclamaciones asigna cada solicitud entrante del cliente a una canalización de herramientas gobernada en Gemini Enterprise Agent Platform antes de que se ejecute cualquier escritura en la base de datos:

```text
1. Ingreso (Cloud Storage + Cloud Speech-to-Text + Document AI)
   * El titular de la póliza carga a Cloud Storage el PDF de la factura de reparación y el audio de una llamada grabada.
   * El agente llama a Document AI Form Parser -> extrae partidas, proveedor y total.
   * El agente llama a Cloud Speech-to-Text -> transcribe la llamada de audio a texto.
   * El agente llama a Cloud Natural Language API -> puntúa el sentimiento y detecta entidades.

2. Contexto y memoria (Memory Bank + BigQuery mediante Function Calling)
   * El agente llama a Memory Bank RetrieveMemories (limitado al ID de usuario del titular).
   * El modelo selecciona get_policy_coverage(policy_id="POL-4419") mediante el esquema OpenAPI.
   * Agent Gateway verifica SPIFFE Agent Identity y la política Model Armor.
   * Runtime consulta la tabla de reclamaciones de BigQuery y devuelve límites de cobertura en functionResponse.

3. Acción gobernada (confirmación humana + actualización de memoria)
   * La acción propuesta actualiza el estado de la reclamación en la base de datos -> requiere confirmación del usuario o ajustador.
   * Tras la aprobación, Memory Bank GenerateMemories registra el canal de contacto preferido para futuras sesiones.
```

Este flujo mantiene los archivos sensibles de los clientes dentro de un perímetro gobernado de Google Cloud, dirige cada llamada externa a través de Agent Gateway y separa las consultas de solo lectura de las acciones que modifican el estado.

:::predict Un cliente que vuelve recuerda una reclamación del mes pasado. Las notas del agente indican que estaba abierta, pero la API de reclamaciones informa que está cerrada. ¿Qué información corresponde incluir en la respuesta?
Después de confirmar el acceso y la identidad de la reclamación, use el registro actual del sistema. Trate la memoria como contexto de la conversación. Escale los registros contradictorios si el servicio no puede establecer qué reclamación recuperó.
:::

:::warning Errores comunes
- **Dar a un agente demasiadas herramientas activas a la vez.** Suministrar demasiadas funciones solapadas puede aumentar el riesgo de seleccionar una herramienta incorrecta o poco adecuada. Mantenga activas solo las herramientas pertinentes y tome como orientación un máximo sugerido de alrededor de 10 a 20; no es un mínimo ni un límite estricto. Si el catálogo es más amplio, seleccione las herramientas dinámicamente según el contexto de la conversación.
- **Ejecutar escrituras de alto impacto sin validación.** Permitir que la llamada a funciones actualice una base de datos o envíe un pedido sin confirmación del usuario implica errores costosos cuando los argumentos del modelo son incorrectos.
- **Escribir descripciones vagas de funciones y parámetros.** Los modelos se basan en los nombres del esquema, en las descripciones y en tipos de parámetro sólidos (como enumeraciones y enteros) para elegir la herramienta correcta y proporcionar entradas válidas.
- **Dejar las aplicaciones de producción en el nivel gratuito de Google AI Studio.** Ejecutar cargas reguladas o de cara al cliente con claves de API personales renuncia a los SLA, al cumplimiento de HIPAA y SOC2, a los controles de VPC y a los compromisos empresariales de privacidad de datos.
- **Omitir los controles de gobernanza de Memory Bank.** Persistir hechos entre sesiones sin aislamiento regional, límites de TTL ni comprobaciones con Model Armor expone las sesiones futuras al envenenamiento de memoria y a incumplimientos normativos.
:::

:::exam-lens Enfoque del examen
- Sepa que la llamada a funciones conecta los modelos con sistemas externos para obtener datos y ejecutar acciones, mientras que Agent Registry y Agent Gateway gobiernan los servidores MCP y el tráfico de herramientas.
- Reconozca Agent Garden como fuente de muestras de agentes prediseñadas (con RAG, cajas de herramientas de bases de datos y opciones de despliegue empresarial mediante Application Design Center).
- Distinga Agent Platform Sessions (historial de eventos de una sola conversación) de Agent Platform Memory Bank (personalización de largo plazo entre sesiones).
- Relacione las API prediseñadas de Google Cloud con las tareas de los agentes: Cloud Speech-to-Text para la transcripción de audio, Document AI para convertir documentos no estructurados en datos estructurados y Cloud Natural Language API para el análisis de sentimiento y de entidades.
- Identifique cuándo migrar de Google AI Studio a Agent Studio en Gemini Enterprise Agent Platform: SLA empresariales, IAM, cumplimiento (HIPAA, SOC2), amplitud de Model Garden, Provisioned Throughput y MLOps completo.
:::

## Resumen

- Los agentes interactúan con entornos externos mediante la llamada a funciones definida con OpenAPI, servidores MCP y almacenes de datos privados, gobernados por Agent Identity, Agent Registry y Agent Gateway.
- Agent Garden acelera la entrega con muestras listas para usar y admite la creación rápida de prototipos con CLI o despliegues empresariales gobernados mediante Application Design Center.
- Agent Platform Sessions registra el historial de la conversación actual, mientras que Agent Platform Memory Bank extrae y consolida hechos de usuario entre sesiones con protecciones de IAM y Model Armor.
- Servicios prediseñados como Cloud Storage, BigQuery, Cloud Speech-to-Text, Document AI y Cloud Natural Language API dan a los agentes capacidades especializadas sin entrenamiento de ML personalizado.
- Google AI Studio sirve para la creación de prototipos individuales en fases iniciales, mientras que Agent Studio en Gemini Enterprise Agent Platform aporta seguridad empresarial, SLA, cumplimiento, capacidad dedicada y MLOps.
