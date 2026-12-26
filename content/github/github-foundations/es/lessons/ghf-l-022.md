---
id: ghf-l-022
exam: github-foundations
objective_ids:
- ghf-5.1
lang: es
title: Elija una disposición de Projects según la decisión que deba tomar
summary: Adapte las vistas de tabla, tablero y hoja de ruta a la pregunta de planificación, manteniendo un único conjunto compartido de elementos
  de trabajo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/learning-about-projects/about-projects
  title: About Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - adaptable table, board, and roadmap
  - high-density table layout
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/customizing-views-in-your-project
  title: Customizing views in your project (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - kanban board
  - timeline-style roadmap
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Escenario
Un equipo regional de software sanitario está preparando una versión trimestral. Los ingenieros necesitan una cola compacta de incidencias, el responsable de entregas quiere ver cómo avanza el trabajo por la revisión y los directores necesitan una vista de la versión organizada por fechas. El equipo tiene un proyecto con las mismas incidencias y solicitudes de incorporación de cambios, pero cada grupo necesita una forma distinta de examinarlas.
:::

## Lo que necesita saber

### Un proyecto es un espacio compartido de planificación

GitHub Projects es una herramienta flexible para planificar y hacer seguimiento del trabajo. Un proyecto puede contener referencias a incidencias y solicitudes de incorporación de cambios de repositorios de GitHub, además de borradores de incidencias creados directamente en el proyecto. Sus vistas presentan ese trabajo de distintas maneras. Una vista cambia la forma en que el equipo ve y agrupa los elementos. No crea una copia independiente de cada incidencia para cada público.

Los datos del proyecto pueden incluir metadatos integrados de las incidencias y campos personalizados. Los equipos pueden hacer seguimiento del estado, la prioridad, la fecha objetivo, la iteración o una breve nota operativa. Un proyecto puede guardar varias vistas, cada una con su propia disposición y filtros. Así, un grupo de clasificación puede usar una vista de la lista de pendientes y, al mismo tiempo, mantener una vista de versión independiente para la planificación. Los cambios en la información de las incidencias vinculadas pueden sincronizarse con el proyecto, y las ediciones realizadas desde un proyecto pueden reflejarse en la incidencia.

Este modelo compartido es importante durante los traspasos. Si un ingeniero actualiza el estado de una incidencia, una vista agrupada por estado puede mostrar su nueva posición. Un tablero no es una segunda base de datos del flujo de trabajo. Considere el elemento y sus campos como el registro del trabajo, y las vistas como ventanas útiles a ese registro.

### La tabla, el tablero y la hoja de ruta responden a preguntas distintas

Una tabla es una cuadrícula de alta densidad. Es útil cuando alguien necesita examinar muchos elementos y comparar campos como el estado, el asignado, la etiqueta, la prioridad y la fecha. Se parece a una hoja de cálculo, pero sus filas son elementos del proyecto conectados al trabajo de GitHub. Funciona bien para clasificar, filtrar una lista de pendientes o comprobar si una incidencia tiene un responsable.

Un tablero organiza los elementos en columnas. Por lo general, un equipo agrupa las columnas por un campo de estado, como «Lista de pendientes», «Lista», «En curso» y «Terminada». Esto ofrece una imagen rápida del flujo y facilita detectar etapas bloqueadas o sobrecargadas. Un tablero destaca el movimiento entre grupos. Es menos adecuado que una tabla cuando un revisor debe comparar muchos campos independientes en una lista extensa.

Una hoja de ruta presenta los elementos en una cronología. Es útil cuando la pregunta es cómo se relaciona el trabajo planificado con las fechas objetivo o las ventanas de versión. Puede ayudar a revelar coincidencias y problemas de secuenciación, pero una fecha objetivo es un valor de planificación, no una prueba de que el trabajo esté completo o de que se haya satisfecho una dependencia. Mantenga actualizados la incidencia subyacente y su estado.

| Disposición | Uso principal | Pregunta habitual de revisión |
|---|---|---|
| Tabla | Inspección detallada y filtrado | ¿Qué incidencias urgentes no tienen asignado? |
| Tablero | Visibilidad del flujo de trabajo y sus etapas | ¿Dónde se está acumulando el trabajo? |
| Hoja de ruta | Planificación organizada por fechas | ¿Qué trabajo está planificado para cada ventana de versión? |

### Las vistas se pueden adaptar sin dividir el trabajo

Las vistas de proyecto pueden filtrar, ordenar, agrupar y mostrar los campos seleccionados. Un equipo puede guardar una vista de versión que filtre por hito o trimestre objetivo y, a la vez, mantener una vista general de la lista de pendientes para la clasificación diaria. Se puede asignar un nombre a la vista guardada según su propósito para que los compañeros sepan qué pregunta responde. Evite crear un proyecto nuevo para cada reunión si basta con un proyecto compartido y vistas con nombres claros.

La vista debe mostrar la información necesaria para tomar una decisión. Un tablero agrupado por estado solo es útil si los estados tienen significados claros y el equipo los actualiza. Una hoja de ruta con fechas de las que nadie es responsable puede generar una confianza falsa. Una tabla con demasiados campos personalizados puede ser difícil de examinar. Elija un conjunto reducido de campos y un filtro claro; después, haga ajustes si los usuarios no pueden responder la pregunta prevista.

Projects también puede mostrar gráficos mediante la función de información. Los gráficos usan como datos de origen los elementos del proyecto y se pueden filtrar y personalizar. Pueden resumir el plan actual, pero su calidad depende de la de los datos de los elementos. Si los equipos dejan incidencias obsoletas en el proyecto o usan estados incoherentes, un gráfico pulido seguirá mostrando avances engañosos.

## Cómo funciona en la práctica

El responsable de entregas comienza con un proyecto que contiene incidencias y solicitudes de incorporación de cambios de repositorios correspondientes a una versión trimestral. Primero, crea o abre una vista de tabla y comprueba que estén visibles los campos relevantes de los elementos. Un filtro limita la vista al trabajo de la versión. Al ordenar por prioridad, el trabajo urgente aparece en la parte superior, mientras que el campo del asignado revela si hay tareas sin responsable. Esta es la mejor vista para una reunión de clasificación en la que los participantes necesitan examinar y comparar registros.

A continuación, el responsable de entregas crea una vista de tablero para el mismo proyecto y agrupa los elementos por estado. El equipo revisa las columnas y acuerda qué significa cada estado. Una incidencia en «Lista» significa que sus criterios de aceptación están claros y alguien puede empezar a trabajar en ella. «En curso» significa que el trabajo está activo. «Revisión» significa que un cambio está pendiente de revisión. «Terminada» se reserva para el trabajo completado. Esos significados son acuerdos de trabajo locales, por lo que la descripción del proyecto o la documentación del equipo debería explicarlos.

Por último, el responsable añade una vista de hoja de ruta para la conversación de planificación de la versión. Los elementos con fechas aparecen en la cronología. El equipo busca varios elementos de trabajo grandes asignados a la misma ventana y pregunta si el calendario es viable. Una fecha en la hoja de ruta es un pronóstico. El responsable registra explícitamente la incertidumbre en un campo o una actualización de estado, en lugar de presentar la fecha como un compromiso garantizado por el sistema.

El responsable puede ir al proyecto, abrir el menú de vistas, elegir una disposición y configurar los campos y la agrupación de la vista. Las etiquetas exactas de los menús pueden cambiar a medida que evoluciona GitHub, así que céntrese en la operación: crear una vista, seleccionar la disposición, elegir los campos y aplicar filtros útiles. Guarde la vista con un nombre como «Clasificación de la versión» u «Hoja de ruta trimestral». Compártala con el equipo para que los demás miembros vuelvan a la misma perspectiva configurada.

Por ejemplo, la tabla podría mostrar esta instantánea operativa:

| Elemento | Estado | Prioridad | Asignado | Fecha objetivo |
|---|---|---|---|---|
| Rotar clave de firma | Lista | Alta | Sin asignar | 2026-12-18 |
| Actualizar cliente de API | En curso | Media | A. Chen | 2026-12-22 |
| Actualizar manual de operaciones | Revisión | Baja | R. Singh | 2026-12-20 |

La primera fila revela un problema de traspaso: el trabajo de alta prioridad no tiene responsable. El tablero ayuda al equipo a analizar la capacidad de cada etapa. La hoja de ruta ayuda al responsable a cuestionar si la rotación de claves y la actualización de la API pueden compartir de forma segura una ventana de cambios. Cada vista facilita una decisión distinta mediante los mismos elementos vinculados.

### Diagnóstico práctico: dejar que cada vista responda una pregunta distinta

Elige el diseño según la pregunta de quien dirige el release. Para encontrar elementos prioritarios sin persona asignada, una tabla muestra prioridad y responsable juntas para escanear y filtrar. Para analizar dónde se acumula el trabajo, un tablero agrupado por el campo de estado del equipo hace visible el movimiento entre etapas. Para inspeccionar fechas previstas y ventanas de release, una hoja de ruta muestra los elementos en una cronología. Son vistas de los mismos elementos del proyecto compartidos, no copias independientes del trabajo.

Una fecha de la hoja de ruta es un dato de planificación, no prueba de que se haya completado una dependencia ni garantía de entrega. Antes de revisar, confirma qué significa cada estado y mantén actualizados los campos de issues vinculadas. Si una vista no responde a su pregunta, ajusta sus campos o filtros en lugar de crear registros duplicados. Ponle un nombre que explique su propósito para que el equipo sepa qué decisión apoya.

:::predict Evidencia: en la reunión de triage hay que encontrar issues de alta prioridad sin persona asignada, mientras que en la conversación de release se deben detectar varios elementos grandes previstos para la misma ventana de fechas. ¿Qué vistas apoyan mejor ambas decisiones?
Usa una tabla que muestre y ordene prioridad y persona asignada para exponer brechas de responsabilidad. Usa una hoja de ruta para la conversación de release orientada a fechas. Un tablero puede mostrar etapas de trabajo, pero no sustituye la comparación densa de campos de la tabla ni la cronología de la hoja de ruta.
:::

```oca-lab
{
  "id": "ghf-022-project-view-choice",
  "type": "branch",
  "title": "Elegir vistas de proyecto para triage y planificación",
  "prompt": "Reunión sintética de release: el grupo de triage necesita encontrar issues de alta prioridad sin asignar. La dirección quiere ver qué elementos grandes comparten una ventana de fecha objetivo. Ambos grupos trabajan con los mismos elementos de proyecto vinculados. Elige una vista para cada decisión.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Qué vista expone mejor las brechas de asignación urgente?",
      "choices": [
        {
          "label": "Una tabla con prioridad y persona asignada, ordenada o filtrada para mostrar elementos de alta prioridad sin asignar.",
          "verdict": "best",
          "outcome": "La tabla muestra ambos campos juntos para examinarlos y filtrarlos en detalle.",
          "explain": "Usa una vista que coloque juntos los campos pertinentes para la decisión.",
          "next": "second"
        },
        {
          "label": "Una hoja de ruta con fechas pero sin campo de persona asignada.",
          "verdict": "avoid",
          "outcome": "La cronología no responde qué elementos urgentes carecen de responsable.",
          "explain": "Relaciona el diseño con la pregunta."
        }
      ]
    },
    "second": {
      "prompt": "¿Qué vista apoya mejor la conversación de dirección sobre ventanas de fechas?",
      "choices": [
        {
          "label": "Otra tabla ordenada solo por prioridad.",
          "verdict": "avoid",
          "outcome": "No muestra cómo se solapa el trabajo planificado en una cronología.",
          "explain": "Usa una vista orientada a fechas para planificar ventanas de release."
        },
        {
          "label": "Una hoja de ruta que muestra elementos respecto a sus fechas objetivo.",
          "verdict": "best",
          "outcome": "La cronología revela solapamientos para conversar, pero las fechas siguen siendo valores de planificación.",
          "explain": "Una hoja de ruta no garantiza la finalización ni que las dependencias estén listas."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Tratar una vista como una lista de tareas independiente.** Las vistas muestran los elementos del proyecto. Mantenga actualizado el registro de origen de la incidencia o la solicitud de incorporación de cambios para que todas las perspectivas coincidan.
- **Elegir un tablero para todas las preguntas.** El tablero es eficaz para visualizar el flujo, mientras que la tabla es mejor para examinar muchos campos y la hoja de ruta, para consultar fechas.
- **Interpretar una fecha de la hoja de ruta como una garantía.** Las fechas expresan un plan. Compruebe por separado las dependencias, los responsables y los riesgos.
- **Crear vistas sin definir su público.** Asigne a cada vista guardada un nombre que indique su propósito y elimine los campos que no ayuden a ese público a decidir.
- **Confiar en un gráfico basado en registros obsoletos.** Revise el alcance de los elementos y la coherencia de los campos antes de presentar la información del proyecto.
:::

:::exam-lens Enfoque del examen
- Seleccione una tabla cuando la tarea requiera una revisión detallada, ordenar o comparar campos de los elementos.
- Seleccione un tablero cuando el equipo necesite una vista visual de las etapas del flujo de trabajo.
- Seleccione una hoja de ruta cuando la pregunta de planificación se centre en las fechas y la secuenciación.
- Explique que varias vistas pueden presentar el trabajo compartido del proyecto desde distintos ángulos.
:::

## Resumen

- GitHub Projects conecta las vistas de planificación con las incidencias, las solicitudes de incorporación de cambios y los campos del proyecto.
- Las disposiciones de tabla, tablero y hoja de ruta facilitan decisiones distintas.
- Las vistas guardadas pueden filtrar y organizar el trabajo compartido sin duplicarlo.
- Las fechas y los gráficos solo son útiles si los registros subyacentes siguen siendo precisos.
- Adapte la disposición a la pregunta de planificación inmediata del público.
