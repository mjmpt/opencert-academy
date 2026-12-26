---
id: ghf-l-018
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.2
lang: es
title: Distinguir la asistencia, los agentes y la elección de modelos de Copilot
summary: Compare las sugerencias de código, los modos de chat, las tareas autónomas de agentes y la selección de modelos, manteniendo la revisión
  humana de los cambios generados.
origin: ai-draft
sources:
- url: https://docs.github.com/en/copilot/using-github-copilot/copilot-chat/asking-github-copilot-questions-in-your-ide
  title: Asking GitHub Copilot questions in your IDE
  checked: '2026-12-13'
  expect:
  - give you code suggestions, explain code, generate unit tests
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/use-copilot-agents/use-agent-mode
  title: Using agent mode in your IDE
  checked: '2026-12-13'
  expect:
  - Give Copilot a task and let it work autonomously
- url: https://docs.github.com/en/copilot/how-tos/copilot-in-your-ide/chat-with-copilot/change-the-chat-model
  title: Changing the AI model for GitHub Copilot Chat
  checked: '2026-12-13'
  expect:
  - Changing the AI model for GitHub Copilot Chat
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
Un equipo de desarrollo está preparando un parche para un defecto de análisis de fechas comunicado por un cliente. Un desarrollador solicita una explicación de la función existente, quiere pruebas candidatas y después necesita ayuda para implementar un cambio que abarca varios archivos. El equipo también tiene acceso a más de un modelo de Copilot y debe decidir cuándo cambiar de modelo y cómo revisar el trabajo resultante.
:::

## Lo que debe saber

### La asistencia para código ayuda con tareas específicas de desarrollo

GitHub Copilot puede sugerir código mientras un desarrollador trabaja, responder preguntas sobre el código, explicar una selección, generar pruebas unitarias y sugerir correcciones. En un IDE, Copilot Chat puede usar el contexto del proyecto y las referencias que muestra en su respuesta. Un desarrollador puede preguntar qué hace una función, solicitar un ejemplo o pedir un caso de prueba candidato. La respuesta es una ayuda, no una prueba de que el código sea correcto o seguro.

Una interacción específica funciona mejor cuando el desarrollador identifica el archivo o comportamiento pertinente y describe el resultado esperado. Después, el desarrollador comprueba la respuesta con respecto a las convenciones del proyecto y ejecuta los pasos habituales de validación. El código generado puede interpretar mal un caso límite, usar una API no disponible u omitir una condición importante. La persona sigue siendo responsable de confirmar el comportamiento, las implicaciones de licencias y seguridad, y si el cambio corresponde al código base.

### Los modos Ask, Agent y Plan realizan trabajos distintos

El modo Ask está optimizado para preguntas y sugerencias. Es adecuado cuando el desarrollador quiere comprender el comportamiento, explorar enfoques u obtener ayuda con una tarea de programación sin perder el control directo de las ediciones. No implica que Copilot deba realizar por su cuenta un cambio amplio.

El modo Agent acepta una tarea y puede llevarla a cabo de forma autónoma en el editor. GitHub documenta que un agente puede dividir una tarea de programación en pasos, usar herramientas para leer archivos, editar código y ejecutar comandos, y luego autocorregirse cuando algo sale mal. Esta capacidad más amplia puede ayudar con un cambio acotado que abarque varios archivos. También significa que el diff propuesto y los comandos requieren una revisión cuidadosa. La capacidad del agente para ejecutar un comando no hace que todos los comandos sean apropiados para un entorno de producción.

El modo Plan se centra en crear un plan de implementación detallado antes de realizar cambios. Es útil cuando es necesario desglosar los requisitos y comprobar que estén completos. Un plan ayuda al razonamiento, pero no aplica ningún cambio. El desarrollador puede revisar los pasos propuestos, corregir las suposiciones y luego decidir si los implementa con una herramienta o manualmente.

El selector de modos de chat y las capacidades disponibles pueden depender del editor y de las políticas de la organización o la empresa. Si no aparece un modo, compruebe el acceso y las políticas del administrador en vez de suponer que todas las interfaces de Copilot tienen los mismos controles.

### La selección de modelos cambia el modelo utilizado para el chat

Copilot Chat permite elegir entre los modelos de IA disponibles en los clientes compatibles. El selector de modelos permite cambiar el modelo que gestiona una interacción de chat. La disponibilidad puede variar según el plan, el cliente y las políticas de la organización, y las opciones de modelos pueden cambiar. No se base en una lista fija en la formación de procedimientos, a menos que se haya comprobado en la documentación vigente del producto.

La elección del modelo es independiente del modo de la tarea. Ask, Agent y Plan describen cómo se lleva a cabo la interacción. El modelo seleccionado es el modelo subyacente para las tareas de chat compatibles. Un modelo diferente puede responder de forma distinta, pero la selección de modelos no otorga permisos adicionales al repositorio ni elimina la necesidad de revisión. Al trabajar con código privado, los usuarios deben seguir las políticas aprobadas por su organización para el uso de modelos y datos.

### Mantenga claro el límite de la revisión

Considere el resultado de Copilot como una contribución propuesta. Inspeccione los archivos modificados, las pruebas generadas, la salida de los comandos y las dependencias. Confirme que las pruebas cubran el defecto comunicado y que, cuando sea práctico, fallen antes de la corrección. Revise si hay secretos expuestos por accidente, ediciones ajenas a la tarea, comandos de shell inseguros y cambios que debiliten la validación. Para el trabajo de Agent, revise el diff completo y no solo el resumen final. Para las sugerencias del chat, pruebe el código en el contexto real del proyecto.

| Capacidad | Propósito habitual | Enfoque de la revisión humana |
|---|---|---|
| Sugerencias en línea | Completar código mientras se edita | Compruebe el contexto, la corrección y el estilo |
| Modo Ask | Explicar, responder y sugerir | Valide los datos y los fragmentos sugeridos |
| Modo Plan | Desglosar el trabajo en pasos de implementación | Compruebe el alcance, las dependencias y las omisiones |
| Modo Agent | Ejecutar una tarea acotada mediante herramientas | Inspeccione las ediciones, los comandos, las pruebas y los efectos secundarios |
| Selección de modelos | Elegir un modelo disponible para el chat | Siga las políticas de disponibilidad y datos |

## Cómo funciona en la práctica

Para el defecto de análisis de fechas, empiece con una solicitud específica en Ask: describa el formato de entrada, el comportamiento esperado de la zona horaria y la función pertinente. Pida a Copilot que identifique casos límite y proponga pruebas. Revise los casos con respecto al informe del error y luego añada o adapte pruebas según el estilo del proyecto. No pegue datos de clientes si las políticas de la organización lo prohíben.

Si el defecto afecta a un analizador, una función auxiliar de validación y las pruebas, use el modo Plan para solicitar una secuencia de cambios. Confirme que el plan incluya entradas no válidas, fechas límite y requisitos de compatibilidad. Corrija las suposiciones antes de pedir al modo Agent que implemente el plan acotado. Limite la tarea al defecto e indique qué archivos o comportamientos deben permanecer estables.

Cuando el agente termine, inspeccione el diff. Confirme que solo haya cambiado los archivos previstos, que las pruebas reflejen el requisito y que no hayan aparecido credenciales ni archivos generados ajenos a la tarea. Revise cada comando que haya ejecutado el agente y vuelva a ejecutar los comandos habituales de pruebas y análisis estático en el entorno de confianza del proyecto. Si el código requiere otro modelo compatible, use el selector de modelos y repita la revisión. Un conjunto de pruebas aprobado aporta evidencia sobre los casos probados, pero no garantiza la corrección general.

:::predict Un asistente propone un cambio en tres archivos e informa que las pruebas pasaron. Un archivo modifica reglas de acceso fuera de la tarea solicitada. ¿Qué debe hacer quien revisa antes de integrar?
Inspecciona el diff completo, elimina o justifica el cambio no relacionado y verifica las pruebas pertinentes en la revisión final. Elegir otro modelo no demostraría que el cambio de acceso pertenece a esta pull request.
:::

:::warning Errores habituales
- Tratar una sugerencia plausible como código verificado. Compruébela en el proyecto y ejecute las validaciones pertinentes.
- Usar el modo Agent para un objetivo impreciso. Defina el alcance, el comportamiento esperado y los límites antes de delegar la tarea a la herramienta.
- Confundir el modo Plan con la implementación. Un plan describe pasos; la revisión y la ejecución son decisiones independientes.
- Suponer que la elección del modelo cambia los derechos de acceso. La selección de modelos no sustituye los permisos del repositorio ni las políticas de la organización.
- Revisar solo el resumen del agente. Inspeccione el diff completo y los comandos que afectaron al espacio de trabajo.
- Compartir código fuente confidencial o información de clientes sin revisar las políticas. Utilice solo clientes aprobados y siga las reglas de tratamiento de datos.
:::

:::exam-lens Enfoque del examen
- Reconozca las formas habituales de asistencia de Copilot para código, como sugerencias, explicaciones, pruebas y correcciones.
- Distinga los modos Ask, Agent y Plan según su propósito.
- Identifique el modo Agent como un trabajo autónomo que utiliza herramientas y puede editar archivos y ejecutar comandos.
- Comprenda que la selección de modelos permite elegir entre los modelos de chat disponibles, según el cliente y las políticas.
- Mantenga la revisión humana y las pruebas en el proceso de desarrollo.
:::

## Resumen

- Copilot ofrece sugerencias y asistencia por chat para tareas de programación.
- El modo Ask responde y sugiere, el modo Plan describe el trabajo y el modo Agent puede realizar una tarea mediante herramientas.
- La selección de modelos se refiere al modelo utilizado para el chat, no a la autorización del repositorio.
- La disponibilidad depende de los clientes compatibles, los planes y las políticas de la organización.
- Los desarrolladores deben inspeccionar los cambios generados y validarlos en contexto.
