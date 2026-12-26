---
id: ghf-l-014
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.2
lang: es
title: Conecte el trabajo con referencias a incidencias, plantillas, filtros y asignaciones
summary: Mantenga el trabajo del repositorio fácil de encontrar vinculando las solicitudes de incorporación de cambios con las incidencias y aplicando
  prácticas uniformes de recepción, búsqueda y asignación de responsabilidades.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/filtering-and-searching-issues-and-pull-requests
  title: Filtering and searching issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - filter, sort, and search issues and pull requests
  - issues and pull requests that are assigned to you
- url: https://docs.github.com/en/communities/using-templates-to-encourage-useful-issues-and-pull-requests/configuring-issue-templates-for-your-repository
  title: Configuring issue templates for your repository (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - issue templates for your repository
  - customize the templates that are available for contributors to use when they open new issues
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests to other GitHub users (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working on specific issues and pull requests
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
Una empresa regional de software recibe informes de errores, correcciones de documentación y solicitudes de funciones en un mismo repositorio. La cola de incidencias contiene informes incompletos y muchas tareas sin asignar. A menudo, los revisores no pueden determinar qué incidencia aborda una solicitud de incorporación de cambios, y los ingenieros vuelven a buscar manualmente en la misma lista. Los responsables del repositorio quieren uniformar la recepción y establecer una ruta clara desde el informe hasta la implementación, sin convertir cada función de conveniencia en un proceso rígido.
:::

## Lo que necesita saber

### Vincule el cambio con el elemento de trabajo

Una incidencia describe el trabajo que se debe seguir. Una solicitud de incorporación de cambios (PR) propone cambios en una rama para que se revisen. Vincular ambas permite que un revisor y quienes mantengan el repositorio posteriormente pasen de la solicitud original al cambio de código. Una PR puede mencionar el número de una incidencia en su descripción o conversación. Las palabras clave de cierre admitidas también pueden cerrar una incidencia referenciada cuando la PR se combina en la rama predeterminada del repositorio. El vínculo documenta una relación; no garantiza que la implementación satisfaga la solicitud.

Una incidencia útil tiene un título específico, detalles que permitan reproducir el problema cuando corresponda y contexto suficiente para evaluar el impacto. La PR debe indicar su propósito, describir las decisiones de implementación pertinentes e identificar la validación. Para una PR destinada a resolver una tarea, use una referencia de cierre explícita, como `Fixes #42`. Compruebe que el número de incidencia sea correcto y corresponda al mismo repositorio o a uno especificado deliberadamente. Una referencia equivocada puede cerrar trabajo no relacionado o dejar sin resolver la incidencia prevista.

Parte del trabajo está relacionado con una PR, pero esta no lo completa por completo. En ese caso, use una referencia normal, como `Related to #42`, en la descripción, en lugar de una palabra clave de cierre. Esto indica el contexto y mantiene abierta la incidencia. Los equipos deben distinguir entre dependencia, seguimiento y resolución al redactar. Si una PR aborda varias tareas, indique cada relación con claridad y evite dar a entender que un cambio parcial completa todos los elementos.

### Las plantillas mejoran la recepción

Una plantilla de incidencia pide a las personas que proporcionen información útil al crearla. Una plantilla para errores puede solicitar los pasos para reproducir el problema, el comportamiento esperado, el comportamiento real, el entorno y detalles de diagnóstico seguros. Una plantilla de solicitud de función puede preguntar por el problema del usuario, el resultado propuesto y las restricciones. Las plantillas se pueden configurar en archivos del repositorio o mediante la configuración de plantillas admitida por el repositorio. El formulario debe solicitar información que ayude a clasificar las incidencias y evitar recopilar secretos o datos personales innecesarios.

Las plantillas uniforman el punto de partida, pero no la calidad del informe enviado. Cuando está disponible, los usuarios pueden elegir una incidencia en blanco, y una plantilla no puede validar todas las afirmaciones ni garantizar una reproducción completa. Mantenga las indicaciones breves, explique por qué es importante la información solicitada y proporcione instrucciones para informes de seguridad sensibles. Revise las plantillas cuando cambie el producto o el proceso de soporte. Las indicaciones obsoletas pueden generar informes confusos o dirigir a los usuarios a etiquetas y flujos de trabajo desactualizados.

### Los filtros y las búsquedas guardadas reducen la fricción en la cola

GitHub proporciona filtros predeterminados para vistas comunes, como elementos abiertos, elementos creados por el usuario actual, elementos asignados al usuario actual y elementos donde se menciona al usuario. Los filtros reducen una lista según campos o calificadores de búsqueda. La ordenación cambia el orden de visualización; no cambia el estado ni la asignación de una incidencia. La sintaxis de búsqueda permite combinar condiciones para encontrar un subconjunto útil de incidencias y PR.

Por ejemplo, una persona responsable del mantenimiento puede buscar errores abiertos con la etiqueta `bug`, asignados a esa persona o creados durante una semana de lanzamiento. Los términos y calificadores de búsqueda permiten volver a obtener esa vista más adelante. Es posible que un filtro no muestre todos los conceptos de negocio del proceso del equipo. Si el equipo tiene campos de proyecto personalizados, use la vista del proyecto correspondiente a esos campos. No considere que una búsqueda sin resultados demuestra que no existe trabajo relacionado; compruebe la ortografía, el ámbito del repositorio, el estado y los permisos.

### Las asignaciones indican la responsabilidad actual

Las personas asignadas ayudan a aclarar quién trabaja en una incidencia o PR. La asignación puede ser útil cuando alguien ha aceptado la tarea o se espera que dé un siguiente paso concreto. No equivale a solicitar una revisión, suscribirse a las actualizaciones ni conceder permisos del repositorio. Una persona asignada a un elemento no obtiene automáticamente autoridad para combinar código. Los permisos del repositorio siguen rigiéndose por el modelo de acceso del repositorio o la organización.

Evite asignar todos los elementos abiertos a una sola persona coordinadora solo para que la lista parezca organizada. Eso transmite una señal falsa de responsabilidad. Los equipos pueden dejar sin asignar el trabajo pendiente de clasificación, usar campos del proyecto para indicar el estado general de la cola o asignar a una persona responsable de la clasificación cuyas obligaciones estén claramente definidas. Revise las asignaciones cuando cambien las prioridades. GitHub admite varias personas asignadas hasta un límite documentado, pero el equipo debe usar solo las necesarias para que la responsabilidad quede clara.

| Función | Propósito principal | Pregunta operativa a la que responde |
|---|---|---|
| Referencia a una incidencia en una PR | Vincular la implementación con el trabajo | ¿Qué solicitud aborda este cambio? |
| Plantilla de incidencia | Recopilar detalles uniformes al recibirla | ¿Qué información debe proporcionar quien informa? |
| Filtro o búsqueda | Encontrar un subconjunto de registros | ¿Qué elementos requieren mi atención ahora? |
| Persona asignada | Indicar a una persona responsable | ¿Quién ha aceptado el trabajo de este elemento? |

## Cómo funciona en la práctica

Una persona responsable del mantenimiento configura un formulario de informe de errores con campos para la versión, los pasos, el resultado esperado, el resultado real y si el problema se reproduce con una configuración mínima. La plantilla indica a los usuarios que no peguen tokens, credenciales ni datos de clientes. Una plantilla aparte para solicitudes de funciones pregunta qué problema se debe resolver y qué flujo de trabajo se ve afectado. El equipo prueba cada plantilla con un informe de ejemplo y revisa las indicaciones que produzcan respuestas ambiguas.

Cuando llega un informe de error válido, una persona responsable del mantenimiento comprueba si hay duplicados y le asigna etiquetas conforme a las convenciones del repositorio. Quien informó proporciona una reproducción segura. Un ingeniero acepta la responsabilidad de la corrección y se le asigna la incidencia. El ingeniero crea una rama y abre una PR con una prueba. En el cuerpo de la PR, `Fixes #42` vincula el cambio con la incidencia. El revisor confirma que `#42` sea la incidencia prevista, comprueba la diferencia y las pruebas de validación, y solicita cambios si la implementación está incompleta. Si el código se combina en la rama predeterminada, la incidencia puede cerrarse mediante la palabra clave admitida. Si se abandona la PR, el equipo vuelve a evaluar la incidencia en lugar de asumir que se resolvió.

Para la clasificación diaria, una persona responsable del mantenimiento abre la vista Issues del repositorio y aplica un filtro para ver los elementos abiertos que tiene asignados. Para encontrar todos los informes de errores abiertos, puede buscar con un calificador de etiqueta, por ejemplo `is:issue is:open label:bug`. La disponibilidad de calificadores y los resultados dependen de los datos del repositorio y de los permisos. Si un equipo usa un proyecto para hacer seguimiento de la prioridad o el lanzamiento, la persona responsable del mantenimiento cambia a la vista de ese proyecto para consultar esos campos, en lugar de asumir que los filtros habituales de incidencias representan todo el plan.

Use una regla operativa breve: cree una incidencia para el trabajo, añada una referencia a la PR, asigne solo a quien haya aceptado la responsabilidad y use filtros para la siguiente acción de clasificación. Esta regla hace que la cola sea fácil de entender y permite que los equipos adapten las etiquetas y los flujos de trabajo de proyectos. Revise los registros vinculados durante el traspaso para que la incidencia, la revisión del código y el estado resultante sigan siendo coherentes.

### Compruebe la relación después de la combinación

Después de combinar los cambios, confirme que la incidencia prevista haya cambiado de estado y que la PR muestre la rama base esperada. Si una PR tiene como destino una rama de lanzamiento en lugar de la rama predeterminada, no dé por sentado que el comportamiento de cierre sea el mismo que el de una PR combinada en la rama predeterminada. Si una tarea queda parcialmente completada, cree una incidencia de seguimiento y haga referencia al contexto original. Esto mantiene el cierre significativo para futuras búsquedas y auditorías.

:::predict Una issue está asignada a Priya, pero quien revisa no puede saber qué cambio propuesto la resuelve. ¿Qué debe añadir la persona autora a la pull request?
Referencia la issue en la pull request y explica qué criterios de aceptación cubre el cambio. La asignación identifica a una persona responsable, no la implementación.
:::

```oca-lab
{
  "id": "ghf-014-review",
  "type": "branch",
  "title": "Vincular una corrección con un informe",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Tres informes de issue incluyen detalles distintos del mismo fallo. ¿Qué puede mejorar la recepción de futuros informes?",
      "choices": [
        {
          "label": "Asigna todas las issues a la misma persona sin modificar el formulario.",
          "verdict": "avoid",
          "outcome": "Los informes aún pueden omitir detalles esenciales.",
          "explain": "La responsabilidad asignada no aporta datos de reproducción que faltan."
        },
        {
          "label": "Añade una plantilla que solicite la versión afectada, pasos de reproducción y resultado observado.",
          "verdict": "best",
          "outcome": "Los siguientes informes pedirán detalles comparables.",
          "explain": "Una plantilla puede solicitar evidencia cuando la persona contribuidora presenta el informe.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Una corrección propuesta cubre solo una de las dos tareas pendientes en la issue. ¿Cómo debe describirla la persona autora?",
      "choices": [
        {
          "label": "Usa una palabra clave de cierre y describe toda la issue como resuelta.",
          "verdict": "avoid",
          "outcome": "La tarea pendiente podría desaparecer del seguimiento activo.",
          "explain": "El cambio propuesto solo cubre parte del trabajo indicado."
        },
        {
          "label": "Enlaza la issue e indica qué tarea sigue abierta.",
          "verdict": "best",
          "outcome": "Quienes revisan pueden distinguir el progreso de la finalización.",
          "explain": "Una referencia aporta contexto sin afirmar que se hayan completado todos los requisitos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar una palabra clave de cierre para una dependencia.** Use una referencia normal si la incidencia debe permanecer abierta.
- **Suponer que el vínculo verifica la corrección.** Revise por separado el resultado solicitado, la diferencia y la validación.
- **Hacer que las plantillas sean demasiado largas.** Solicite solo la información que cambie la clasificación o la investigación.
- **Asignar trabajo antes de que alguien lo acepte.** Deje sin asignar el trabajo recibido o designe a una persona responsable de la clasificación con un alcance claro.
- **Confundir los filtros con cambios de estado.** La búsqueda y la ordenación modifican la vista, no el estado subyacente del trabajo.
- **Tratar una referencia de PR como una concesión de permisos.** Las reglas de acceso al repositorio determinan quién puede revisar o combinar cambios.
:::

:::exam-lens Enfoque del examen
- Explique cómo una PR puede hacer referencia a una incidencia o cerrarla.
- Relacione las plantillas con la recepción uniforme de incidencias y los filtros con la búsqueda de registros pertinentes.
- Distinga a una persona asignada de un revisor, una persona suscrita o alguien con permisos de colaborador.
- Reconozca que los resultados de búsqueda dependen de la consulta y del ámbito del repositorio.
:::

## Resumen

- Vincule la implementación con la incidencia que aborda y use palabras clave de cierre solo cuando el trabajo resuelva esa incidencia.
- Las plantillas recopilan información uniforme, pero no garantizan informes precisos.
- Los filtros y la búsqueda permiten repetir las vistas habituales de la cola.
- Las asignaciones indican responsabilidad y no conceden permisos del repositorio.
- Revise los vínculos y el estado después de una combinación o de abandonar una PR.
