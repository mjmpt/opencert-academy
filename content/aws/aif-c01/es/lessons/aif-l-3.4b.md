---
id: aif-l-3.4b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.4
lang: es
title: 'Evaluación de aplicaciones con FM y de resultados de negocio: RAG, agentes, flujos de trabajo y métricas de alineación'
summary: Cómo evaluar una aplicación completa con FM (recuperación y generación de RAG, agentes y flujos de trabajo de varios pasos), y cómo demostrar
  que cumple los objetivos de negocio con la tasa de finalización de tareas, la satisfacción del usuario, el costo por interacción y la productividad.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation-kb.html
  title: Evaluate RAG sources with Amazon Bedrock evaluations
  checked: 2026-11-24
  expect:
  - retrieve only
  - retrieve and generate
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/evaluations.html
  title: AgentCore Evaluations (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - evaluations
- url: https://docs.aws.amazon.com/bedrock-agentcore/latest/devguide/observability.html
  title: AgentCore Observability (Amazon Bedrock AgentCore)
  checked: 2026-11-24
  expect:
  - observability
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - task completion rate
  - cost per interaction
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
Una compañía de telecomunicaciones lanzó hace tres meses un asistente de IA en su app. Responde preguntas a partir de una base de conocimiento y también puede actuar: cambiar un plan móvil, pedir una SIM o reservar una visita de un técnico. El modelo obtuvo buenos resultados en las pruebas previas al lanzamiento. Ahora el consejo quiere una revisión trimestral: "¿Funciona, para los clientes y para nosotros?" La responsable de producto digital descubre que el equipo solo ha medido siempre la calidad de las respuestas del modelo sobre un conjunto de pruebas fijo. Nadie ha medido si los clientes terminaron realmente sus tareas, cuánto cuesta cada conversación, ni en qué paso falla cuando algo sale mal.
:::

## Lo que necesita saber
### Por qué la puntuación del modelo no basta

Un modelo fundacional es una parte de una aplicación. Un asistente RAG puede fallar porque la recuperación encontró el documento equivocado, aunque el modelo escriba bien. Un agente puede fallar porque llamó a la herramienta equivocada o porque la herramienta devolvió un error. Un flujo de trabajo puede fallar en el traspaso entre pasos. Evaluar la aplicación significa medir cada componente y el resultado de extremo a extremo.

### Evaluar aplicaciones RAG

Evalúe la recuperación y la generación por separado, y después juntas.

- **Calidad de la recuperación**: ¿el sistema trajo los pasajes que contienen la respuesta? Las medidas incluyen la relevancia del contexto (si los fragmentos recuperados tratan de la pregunta) y la cobertura del contexto (si contienen todo lo necesario).
- **Calidad de la generación**: ¿la respuesta es correcta, completa, fiel al texto recuperado (sin datos añadidos) y útil?
- **Calidad de las citas**: ¿las citas apuntan a pasajes que respaldan las afirmaciones?

Las evaluaciones de Amazon Bedrock admiten dos tipos de trabajo de evaluación RAG: **solo recuperación**, que evalúa lo que devuelve la base de conocimiento, y **recuperar y generar**, que evalúa la recuperación más la respuesta generada. Proporciona prompts con verdad de referencia (pasajes o respuestas esperadas), y el trabajo calcula las métricas usando un LLM como evaluador. Puede evaluar una base de conocimiento de Bedrock o traer las respuestas de un sistema RAG externo.

### Evaluar agentes

Los agentes necesitan comprobaciones a nivel de trayectoria, no solo comprobaciones de la respuesta final:

- **Éxito de la tarea**: ¿el agente alcanzó el objetivo?
- **Selección de herramientas**: ¿llamó a la herramienta correcta con los parámetros correctos?
- **Eficiencia de pasos**: ¿cuántos pasos y tokens usó?
- **Seguridad**: ¿se mantuvo dentro de la política, pidió confirmación cuando hacía falta y rechazó las solicitudes fuera de alcance?
- **Gestión de errores**: ¿se recuperó de los fallos de las herramientas o derivó el caso a una persona?

**AgentCore Evaluations** mide con qué eficacia los agentes y las herramientas ejecutan tareas, manejan los casos límite y mantienen una salida fiable, trabajando sobre sesiones, trazas y spans. **AgentCore Observability** traza cada paso del flujo de trabajo de un agente para que pueda inspeccionar la ruta de ejecución y encontrar los fallos.

### Evaluar flujos de trabajo

Para los flujos de trabajo de varios pasos (por ejemplo, clasificar, recuperar, redactar, aprobar), mida la salida de cada paso y la tasa de éxito de extremo a extremo. Busque primero el paso con mayor tasa de fallo; un modelo mejor rara vez arregla un traspaso roto.

### ¿El FM cumple los objetivos de negocio?

La guía del examen plantea esto como productividad, compromiso del usuario y diseño de tareas:

- **Productividad**: tiempo ahorrado por tarea, tareas gestionadas por empleado, reducción del tiempo de gestión.
- **Compromiso del usuario**: uso repetido, duración de las conversaciones, proporción de usuarios que vuelven.
- **Diseño de tareas**: si las tareas están diseñadas para que el FM pueda completarlas de forma fiable: alcance claro, las herramientas correctas, traspasos correctos.

### Métricas de alineación con los objetivos de negocio

| Métrica | Definición | Pregunta de ejemplo que responde |
|---|---|---|
| Tasa de finalización de tareas | Proporción de conversaciones en las que la tarea del usuario se completó sin una persona | ¿Los clientes consiguieron cambiar su plan? |
| Satisfacción del usuario | Valoraciones, me gusta o no me gusta, encuesta CSAT tras el chat | ¿A los clientes les gustó? |
| Costo por interacción | Costo total del modelo, la recuperación, las herramientas y el alojamiento, dividido entre las conversaciones | ¿Cuánto nos cuesta cada conversación? |
| Tasa de contención / desvío | Proporción de contactos resueltos sin un agente humano | ¿Cuántas llamadas evitamos? |
| Tasa de escalado | Proporción derivada a una persona | ¿Dónde se rinde el asistente? |

## Cómo funciona en la práctica

La responsable de producto prepara una revisión trimestral con trazas de producción y un conjunto de pruebas nuevo.

```text
Revisión trimestral del asistente (T3): fuentes de datos
  Trazas de AgentCore Observability: 410.000 sesiones
  Widget de valoración de la app: me gusta/no me gusta, comentario opcional
  Facturación: tokens del modelo, base de conocimiento, alojamiento, costos de la Lambda de herramientas
  Centro de contacto: llamadas etiquetadas "después del asistente de la app"

Evaluación de componentes
  RAG (trabajo de Bedrock recuperar-y-generar, 500 preguntas reales con verdad de referencia)
    Relevancia del contexto 0,86   Exactitud 0,88   Fidelidad 0,95
  Agente (AgentCore Evaluations sobre 2.000 sesiones muestreadas)
    Cambio de plan:   éxito 91%, media de 4,2 pasos
    Pedido de SIM:    éxito 88%
    Visita de técnico: éxito 63%  <- el más bajo
```

### Métricas de negocio

```text
                              Resultado T3   Objetivo
Tasa de finalización de tareas  74%          70%
Satisfacción del usuario (proporción de me gusta) 81%  80%
Costo por interacción          0,11          0,15
Tasa de escalado               19%           20%
Llamadas evitadas (estimación) 96.000        80.000
Costo de agente de esas llamadas evitadas a 4,50 cada una: 432.000
Costo total del asistente en T3 (410.000 x 0,11): 45.100
```

### Encontrar el paso débil

Las visitas de técnicos son las que más fallan. Las trazas muestran que el agente llama a `book_visit` antes de comprobar que la dirección del cliente está en una zona cubierta, recibe un error y se rinde. Es un problema de diseño de tareas, no del modelo. La solución es un cambio en el flujo de trabajo: llamar siempre primero a `check_coverage` y, si falla, ofrecer una llamada de devolución. Tras el cambio, una nueva ejecución de AgentCore Evaluations sobre sesiones nuevas muestra que el éxito en las visitas de técnicos sube.

### Informar al consejo

El informe tiene tres líneas: el asistente completa tres de cada cuatro tareas sin una persona, los clientes lo valoran positivamente y cuesta alrededor de una décima parte de lo que habrían costado las llamadas evitadas. También enumera el flujo débil y la corrección en curso.

:::predict ¿Qué problema debería priorizar la persona responsable del producto tras revisar los resultados trimestrales del asistente?
Evidencia: el éxito de las visitas de técnicos es del 63 por ciento, por debajo del cambio de plan, con 91 por ciento, y del pedido de SIM, con 88 por ciento; los seguimientos muestran que se intenta reservar antes de comprobar la cobertura, y luego la herramienta devuelve un error. Corrija el orden del flujo de trabajo para comprobar primero la cobertura y defina una respuesta segura cuando la dirección esté fuera del área de servicio. Después, vuelva a ejecutar la evaluación de la muestra y compare el éxito de las visitas de técnicos, la tasa de derivación, la finalización de tareas y el costo por interacción. No deduzca el éxito únicamente de la puntuación de calidad de las respuestas del modelo. Un seguimiento puede identificar el paso que falla, mientras que las métricas de negocio indican si el cambio mejoró la tarea del cliente y se mantuvo dentro de los objetivos de costo. Conserve el resultado original como referencia y asegúrese de que la muestra posterior incluya direcciones con cobertura y fuera del área de servicio.
:::

:::warning Errores comunes
- **Medir solo la calidad del modelo.** La recuperación, las herramientas y el diseño del flujo causan muchos fallos.
- **Juzgar RAG solo por la respuesta.** Si la recuperación es errónea, una respuesta fluida sigue siendo errónea. Mida la recuperación por separado.
- **Ignorar el costo por interacción.** Un asistente que resuelve tareas pero cuesta más que un agente humano no cumple el objetivo.
- **No tener trazas.** Sin trazas a nivel de paso no puede ver dónde fallan los agentes.
- **Evaluar una sola vez.** El comportamiento en producción cambia con el contenido, las herramientas y los usuarios; revíselo de forma programada.
:::

:::exam-lens Enfoque del examen
- Explicar cómo evaluar RAG (recuperación y generación), agentes (éxito de la tarea, uso de herramientas, seguridad) y flujos de trabajo (por paso y de extremo a extremo).
- Reconocer los tipos de evaluación RAG de Bedrock: solo recuperación, y recuperar y generar.
- Juzgar si un FM cumple los objetivos de negocio mediante productividad, compromiso y diseño de tareas.
- Usar métricas de alineación: tasa de finalización de tareas, satisfacción del usuario y costo por interacción.
:::

## Resumen

- Una aplicación con FM se evalúa componente a componente y de extremo a extremo.
- RAG necesita métricas de recuperación y de generación; Bedrock admite ambos tipos de trabajo.
- Los agentes se juzgan por el éxito de la tarea, la elección de herramientas, la eficiencia y el cumplimiento de la política; las trazas muestran dónde fallan.
- La alineación con el negocio se demuestra con la tasa de finalización de tareas, la satisfacción, el costo por interacción y la tasa de escalado.
- Muchos fallos se arreglan con un mejor diseño de tareas, no con un modelo más grande.
