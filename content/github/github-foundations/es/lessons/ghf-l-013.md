---
id: ghf-l-013
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.1
lang: es
title: Canalice el trabajo del equipo mediante incidencias, solicitudes de incorporación de cambios y debates
summary: Elija el espacio de colaboración de GitHub que corresponda a una tarea registrada, un cambio propuesto o una conversación abierta de
  la comunidad.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/about-issues
  title: About issues (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Issues can track bug reports, new features and ideas
  - create issues in your repository to plan, discuss, and track work
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/about-discussions
  title: About discussions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use discussions to ask and answer questions, share information, make announcements
  - an administrator must enable GitHub Discussions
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
Una pequeña empresa de software mantiene una herramienta pública de línea de comandos y un servicio interno de implementación. El equipo de soporte informa que se ignora una marca de configuración después de una actualización. Al mismo tiempo, un colaborador propone una corrección de código, mientras que los usuarios quieren debatir si se debería cambiar el nombre de la marca. Los responsables de mantenimiento necesitan una forma de registrar el defecto, revisar el cambio en sí y mantener una conversación más amplia sobre el producto sin mezclar esos registros.
:::

## Lo que necesita saber

### Las incidencias registran trabajo que requiere acción

Una incidencia de GitHub es un registro del repositorio para el trabajo que requiere atención. Los equipos usan incidencias para errores, solicitudes de características, tareas e ideas. Una incidencia proporciona al equipo una URL estable, un título, una descripción, comentarios, etiquetas, personas asignadas y un estado, como abierto o cerrado. La incidencia es útil incluso antes de que alguien edite el código. Puede registrar cómo reproducir un fallo, el comportamiento esperado, el impacto y pruebas, como un fragmento del registro.

Una incidencia no modifica por sí misma los archivos del repositorio. Su conversación puede ayudar a las personas a acordar el alcance, identificar a una persona responsable y mantener visible el estado. Las etiquetas pueden categorizar el trabajo, pero por sí solas no imponen un flujo de trabajo. El equipo también puede usar proyectos para planificar y hacer seguimiento del trabajo que abarca varias incidencias. Se puede crear una incidencia desde la interfaz del repositorio y mediante otras vías admitidas. La configuración del repositorio determina si las incidencias están habilitadas.

Para el informe sobre la marca ignorada, el ingeniero de soporte debería abrir una incidencia que indique la versión afectada y proporcione una reproducción mínima. Quien informa del problema debe evitar incluir credenciales, datos de clientes o registros de producción confidenciales. Los responsables de mantenimiento pueden solicitar aclaraciones en los comentarios y usar una etiqueta como `bug` si esa es la convención del repositorio. La incidencia es el elemento de trabajo permanente. No sustituye una propuesta de código revisada.

### Las solicitudes de incorporación de cambios proponen y revisan cambios

Una solicitud de incorporación de cambios (PR) propone cambios en una rama del repositorio y ofrece a los colaboradores un espacio para debatirlos antes de incorporarlos. La PR presenta una diferencia, el historial de confirmaciones, la conversación de revisión y las comprobaciones de estado, si el repositorio las tiene configuradas. Una persona revisora puede comentar una línea específica, solicitar cambios, aprobar o dejar comentarios generales. El estado de incorporación de la PR depende de las reglas del repositorio y de los permisos de las personas involucradas.

Una PR está asociada con una rama de origen y una rama de destino. Se puede abrir como borrador cuando quien la crea desea recibir comentarios preliminares antes de solicitar una revisión final. La PR no significa que el cambio propuesto ya forme parte de la rama de destino. Una operación de incorporación integra los cambios según las opciones y reglas de incorporación del repositorio. Las pruebas o comprobaciones de estado pueden aportar pruebas, pero no demuestran que un cambio sea correcto en todos los entornos.

En el ejemplo de la marca, un colaborador puede crear una rama, cambiar el analizador, añadir una prueba específica y abrir una PR dirigida a la rama predeterminada. La descripción de la PR debería indicar qué incidencia aborda, explicar el cambio de comportamiento y describir la validación. Luego, las personas revisoras inspeccionan tanto la implementación como su efecto en los usuarios actuales. Mantenga el debate sobre el diseño y los comentarios de implementación sobre líneas específicas en la PR cuando ayuden a evaluar esa diferencia concreta.

### Los debates facilitan el intercambio abierto

GitHub Discussions ofrece un espacio para conversar sobre la dirección y el futuro de un proyecto. Es adecuado para preguntas, anuncios, encuestas y decisiones que aún no tienen una tarea de implementación clara. A diferencia de una incidencia, un debate no es inherentemente un elemento de trabajo registrado. Una persona responsable de mantenimiento puede convertir el resultado en una incidencia cuando el grupo acuerde que alguien debe implementar un cambio concreto. Los administradores del repositorio o de la organización deben habilitar Discussions para que se pueda usar allí.

Para el cambio de nombre propuesto para la marca, quizá los usuarios deban comparar los costos de migración, las opciones de nombres y las integraciones posteriores. Un debate permite que varios usuarios contribuyan sin que la publicación inicial tenga que convertirse en un informe de error o una solicitud de característica. Si los responsables de mantenimiento deciden cambiar el nombre, pueden crear una incidencia o enlazar una existente que registre los criterios de aceptación y luego usar una PR para el código y la documentación. Así se conserva una secuencia clara desde la idea hasta el trabajo registrado y la implementación revisada.

### Elija el registro según la etapa del trabajo

Las tres características pueden hacer referencia unas a otras, pero tienen propósitos distintos. Una incidencia responde qué trabajo requiere seguimiento. Una PR responde qué cambio del repositorio se propone y cómo se revisa. Un debate responde qué piensan las personas o qué necesitan explorar. Un flujo de trabajo maduro puede incluir las tres para una misma iniciativa. Las descripciones deberían vincularlas para que quien las lea pueda pasar del contexto de los usuarios a la implementación sin tener que adivinar.

| Necesidad | Mejor punto de partida | Qué debe incluir el registro |
|---|---|---|
| Defecto reproducible o tarea asignada | Incidencia | Impacto, pasos para reproducir, resultado esperado, responsable o etiquetas si son útiles |
| Cambio concreto en una rama para revisión | Solicitud de incorporación de cambios | Alcance, diferencia, trabajo relacionado, validación y conversación de revisión |
| Pregunta, anuncio o decisión general sobre la dirección | Debate | Contexto, alternativas, aportes de la comunidad y resumen de la decisión |

## Cómo funciona en la práctica

El ingeniero de soporte crea una incidencia en el repositorio de la herramienta de línea de comandos. El título identifica la regresión observada, y el cuerpo indica la versión, el sistema operativo, la configuración mínima, el resultado esperado y el resultado real. Una persona responsable de mantenimiento confirma el informe y enlaza las incidencias relacionadas si existe una duplicada. El equipo asigna a una persona responsable solo cuando alguien ha aceptado esa responsabilidad. La incidencia permanece abierta mientras se investiga el defecto.

Luego, un colaborador prepara una rama y envía una PR. La descripción de la PR explica el cambio en el analizador y la prueba añadida. Hace referencia a la incidencia mediante una palabra clave de cierre admitida, como `Fixes #42`, donde `42` es el número de la incidencia en el mismo repositorio. La persona revisora comprueba que la referencia apunte a la tarea prevista, examina la diferencia y verifica que los resultados de las comprobaciones correspondan a la rama propuesta. Cuando la PR se incorpora a la rama predeterminada del repositorio, GitHub puede cerrar la incidencia enlazada mediante la referencia de cierre. Si se cierra la PR sin incorporarla, la incidencia puede permanecer abierta porque la corrección solicitada no se integró.

Mientras tanto, el cambio de nombre de la marca se plantea en un debate. Los usuarios describen scripts que dependen del nombre actual. Una persona responsable de mantenimiento resume las ventajas y desventajas y, después de tomar una decisión, abre una incidencia para el trabajo de compatibilidad. Esa incidencia puede enlazar al debate. Así se evita que una conversación prolongada sobre el producto sea el único registro de un compromiso concreto.

Antes de usar estas características, acuerde un pequeño conjunto de convenciones del repositorio. Solicite a quienes informan de problemas detalles seguros para reproducirlos, mantenga las PR lo bastante acotadas para que se puedan revisar y especifique qué significa el resultado de un debate. No copie secretos en los cuerpos de las incidencias ni en capturas de pantalla. Si el tema es confidencial, use la vía privada de notificación aprobada por la organización en lugar de una incidencia o un debate público. El acceso y la visibilidad dependen de la configuración del repositorio y de la organización.

### Distinga el propósito del estado

Que una incidencia esté abierta no garantiza que el trabajo haya comenzado. Que se haya incorporado una PR no demuestra que la característica esté implementada para todos los clientes. Que un debate tenga muchos comentarios no significa automáticamente que represente una decisión del equipo. Use etiquetas, campos de proyecto, hitos, el estado de revisión o un resumen escrito de la decisión cuando estén configurados. Cada característica proporciona registros de colaboración, mientras que el equipo sigue siendo responsable de mantener un estado preciso y asignar claramente la responsabilidad.

:::predict Una persona de la comunidad pregunta si el proyecto debe admitir otra plataforma. El equipo no ha decidido nada y no hay código propuesto. ¿Dónde debe comenzar la conversación?
Usa una discusión si está habilitada. Cuando el equipo acuerde un entregable específico, crea una issue con criterios de aceptación y enlaza la pull request posterior a esa issue.
:::

:::warning Errores comunes
- **Abrir una PR para una idea sin una diferencia propuesta.** Use un debate para una exploración general o una incidencia cuando haya un elemento de trabajo concreto.
- **Tratar una incidencia como una revisión de código.** Envíe los comentarios sobre líneas específicas y la aprobación en la PR que contiene los cambios propuestos.
- **Suponer que una PR cierra automáticamente todas las incidencias relacionadas.** Añada una referencia de cierre admitida y verifique el destino y el resultado de la incorporación.
- **Usar los debates como una lista de tareas sin seguimiento.** Convierta el trabajo acordado en incidencias con una persona responsable y criterios de aceptación.
- **Publicar secretos operativos en registros públicos.** Oculte la información confidencial de los registros y las credenciales, y use el canal privado de divulgación aprobado para los informes confidenciales.
:::

:::exam-lens Enfoque del examen
- Asocie un error o una tarea con una incidencia, una propuesta de código con una PR y un intercambio abierto de la comunidad con un debate.
- Explique en qué se diferencia la revisión de una PR del seguimiento de incidencias.
- Reconozca que la configuración del repositorio afecta la disponibilidad de las incidencias y los debates.
- Describa cómo los registros relacionados conservan el contexto entre una conversación y una implementación.
:::

## Resumen

- Las incidencias registran el trabajo que requiere acción y su contexto.
- Las solicitudes de incorporación de cambios proponen cambios para debatirlos y revisarlos antes de incorporarlos.
- Los debates facilitan preguntas abiertas, anuncios, encuestas y conversaciones sobre la dirección del proyecto.
- Una misma iniciativa puede usar las tres características si cada registro tiene un propósito distinto.
- Enlace los registros con cuidado y mantenga la información operativa confidencial fuera del contenido público.
