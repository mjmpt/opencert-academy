---
id: ghf-l-024
exam: github-foundations
objective_ids:
- ghf-5.3
lang: es
title: Reutilice respuestas cuidadosas y asigne responsabilidades claras
summary: Use respuestas guardadas para mantener una comunicación coherente y personas asignadas para que la responsabilidad en las incidencias
  y las solicitudes de incorporación de cambios sea visible.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/writing-on-github/working-with-saved-replies/about-saved-replies
  title: About saved replies (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - reusable response to issues and pull requests
  - maximum of 100 saved replies
- url: https://docs.github.com/en/issues/tracking-your-work-with-issues/using-issues/assigning-issues-and-pull-requests-to-other-github-users
  title: Assigning issues and pull requests (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Assignees clarify who is working
  - up to 10 assignees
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
El equipo de plataforma de una organización sin fines de lucro recibe informes recurrentes sobre documentación inaccesible y enlaces rotos. Las personas responsables del mantenimiento dedican tiempo a volver a escribir la misma solicitud de pasos para reproducir el problema, mientras que varias incidencias no tienen una persona responsable visible. El equipo quiere dar primeras respuestas coherentes y aclarar las responsabilidades, sin renunciar a que una persona revise cada informe.
:::

## Lo que necesita saber

### Las respuestas guardadas ofrecen texto reutilizable para los comentarios

Una respuesta guardada es un texto reutilizable para responder a una incidencia o solicitud de incorporación de cambios. Puede ayudar a una persona responsable del mantenimiento a solicitar siempre los mismos datos útiles, como la página afectada, el navegador, los pasos para reproducir el problema y el resultado esperado. La respuesta está vinculada a la cuenta de GitHub de cada persona, por lo que quien la crea puede usarla en distintos repositorios y organizaciones. GitHub permite un máximo de 100 respuestas guardadas por cuenta.

Las respuestas guardadas ayudan a mantener una comunicación coherente, pero no son respuestas automáticas. La persona responsable del mantenimiento elige una mientras redacta un comentario. Puede usar el texto como comentario completo o editarlo antes de publicarlo. Esta distinción es importante porque una plantilla no debe afirmar que un informe es inválido, que se aceptó o que se resolvió antes de que alguien lo lea. Use un lenguaje neutral que invite a quien informa a proporcionar datos, sin atribuir culpas.

La respuesta guardada se puede editar con el tiempo. Asígnele un título claro que facilite seleccionarla y mantenga el cuerpo actualizado según el proceso de recepción de incidencias del equipo. Evite incluir datos privados, detalles internos de escalamiento o promesas sobre tiempos de respuesta en una plantilla de uso general, salvo que esos datos sean apropiados en todos los contextos en los que podría usarse la respuesta.

### Las personas asignadas hacen visible la responsabilidad

Las personas asignadas aclaran quién trabaja en una incidencia o solicitud de incorporación de cambios. Asignar un elemento es una señal útil para hacer la transferencia: se espera que la persona responsable investigue o coordine el trabajo. Las personas con acceso de escritura a un repositorio pueden asignar elementos. Entre las personas que pueden asignarse se incluyen la persona usuaria actual, quienes hayan comentado, quienes tengan permiso de escritura y los miembros de la organización con acceso de lectura a ese repositorio. GitHub admite hasta diez personas asignadas por incidencia o solicitud de incorporación de cambios.

Una persona asignada no es necesariamente la única colaboradora, revisora o aprobadora. Para entregar un cambio complejo, el equipo puede necesitar varias personas, pero incluir demasiados nombres puede volver confusa la responsabilidad. Asigne una persona responsable principal si esa es la convención del equipo, o incluya un grupo pequeño si realmente comparten la responsabilidad del trabajo. Use revisores y los procesos del equipo para las tareas de revisión; no dé por sentado que la asignación por sí sola equivale a una aprobación.

En los proyectos, la información de asignación también puede aparecer como metadatos del proyecto. Si un proyecto está agrupado por persona asignada, se pueden mover elementos entre los grupos correspondientes. Según la configuración del proyecto y la integración del estado de las incidencias, los cambios de asignación pueden afectar al estado del proyecto. Este comportamiento refuerza la necesidad de mantener campos de responsabilidad con información útil y de conocer la configuración de sincronización del proyecto.

| Necesidad | Función útil | Lo que no garantiza |
|---|---|---|
| Solicitar los mismos datos de diagnóstico | Respuesta guardada | Que la solicitud sea válida o esté completa |
| Mostrar quién se ocupa de un elemento | Persona asignada | Que esa persona haya aprobado el cambio |
| Buscar el trabajo de una persona | Agrupación del proyecto o filtros de incidencias | Que todos los elementos coincidentes estén avanzando activamente |
| Compartir un proceso estándar | Plantilla de respuesta mantenida con cuidado | Que todas las situaciones requieran la misma respuesta |

### La comunicación aún necesita contexto

Un comentario reutilizable debe establecer una base coherente y dejar espacio para observaciones específicas. Por ejemplo, una persona responsable del mantenimiento puede pegar una solicitud de la URL afectada y los datos del navegador, y luego agregar una oración que indique qué parte del informe actual no está clara. Esto ahorra tiempo de escritura y, a la vez, permite responder directamente al caso concreto de quien informa.

El mismo principio se aplica a la responsabilidad. Asigne una incidencia después de comprobar que la persona o el equipo tienen el contexto y la capacidad para actuar. Cuando el trabajo cambie de manos, actualice la asignación cuanto antes. Una persona asignada que ya no está activa hace que una cola parezca tener una persona responsable, aunque nadie se ocupe de ella en ese momento. Si la responsabilidad corresponde a un equipo rotativo, documente la convención del equipo y use las opciones de asignación admitidas por el repositorio.

## Cómo funciona en la práctica

La persona responsable del mantenimiento crea una respuesta guardada desde la configuración de su cuenta de GitHub. En Settings, en “Code, planning, and automation”, abre Saved replies, proporciona un título descriptivo, redacta la respuesta, obtiene una vista previa y la guarda. Un título útil podría ser “Solicitar detalles para reproducir el problema”. El cuerpo puede solicitar la URL, el comportamiento esperado, el comportamiento observado, el navegador y los pasos para reproducir el problema. No debe solicitar contraseñas, tokens de acceso ni otras credenciales.

Cuando llega una incidencia nueva, la persona responsable del mantenimiento la abre y selecciona la respuesta guardada en el editor de comentarios. Antes de publicarla, lee el informe y edita la plantilla. Si quien informa ya incluyó el navegador y los pasos, elimina esa solicitud y pregunta solo por la información que falta. Así evita que la plantilla parezca un rechazo automatizado.

Cuando la incidencia contiene suficiente información, la persona responsable del mantenimiento elige a alguien que se ocupe de ella. Abre el control Assignees de la incidencia, busca a la persona adecuada y selecciona su cuenta. Si el equipo acordó que una persona coordine cada elemento, asígnele esa tarea y mencione a las demás personas colaboradoras en el debate de la incidencia o en los campos del proyecto. Si la persona responsable del mantenimiento no sabe con certeza quién debería encargarse, debe derivar el elemento al proceso de clasificación en lugar de asignárselo a alguien al azar.

Por ejemplo, la respuesta podría adaptarse así:

```text
Thanks for reporting the broken link. Could you share the page URL and the steps
that lead to the error? Please omit credentials or private account data.
I can reproduce the problem on the page linked in your report, so I have assigned
the issue to the documentation maintainer for investigation.
```

La respuesta guardada en sí debe seguir siendo genérica. Las dos oraciones finales son específicas de este informe y solo deben agregarse si son ciertas. Esta separación mantiene la precisión del texto reutilizable y hace que el comentario refleje la responsabilidad de quien responde.

En un proyecto, la persona coordinadora puede mostrar el campo Assignees en una tabla o agrupar un tablero por persona asignada para revisar la carga de trabajo. Esto ayuda a visualizar el trabajo, pero no registra el tiempo. Una columna con muchos elementos asignados a una persona debería dar pie a conversar sobre su capacidad, las prioridades y el trabajo estancado. No debe interpretarse como una medida precisa del esfuerzo o la productividad.

El equipo revisa periódicamente las respuestas guardadas y las prácticas de asignación. Elimina las instrucciones obsoletas, actualiza los enlaces que hayan cambiado y confirma que el texto siga reflejando el proceso actual para informar problemas. Durante la clasificación, comprueba que las incidencias activas tengan una persona responsable y que las resueltas ya no aparezcan como una responsabilidad activa. Estos pequeños hábitos mantienen la utilidad de los atajos y evitan que generen registros engañosos.

### Diagnóstico práctico: redactar una respuesta reutilizable que pida evidencia

Quien mantiene el proyecto selecciona y publica una respuesta guardada; no es una decisión automática sobre el informe. Para informes recurrentes sobre accesibilidad y enlaces rotos, solicita la página afectada, navegador, pasos de reproducción y resultado esperado con lenguaje neutral. Después añade una frase adaptada al informe para indicar qué dato falta. No marques el informe como inválido antes de leerlo ni prometas un tiempo de respuesta que quizá no se aplique a todos los repositorios.

La asignación es un traspaso distinto. Elige una persona responsable principal con contexto y capacidad para investigar, y usa personas revisoras o procesos de equipo para las obligaciones de aprobación. Una persona asignada no aprueba automáticamente un cambio. Si el proyecto agrupa elementos por responsable, mantén la asignación al día cuando cambie el trabajo para que la vista siga siendo útil.

:::predict Evidencia: un informe solo dice «la documentación está rota» y quien mantiene el proyecto tiene una respuesta guardada que solicita página, navegador, pasos y resultado esperado. La issue tampoco tiene responsable. ¿Cuál es la respuesta y traspaso adecuados?
Usa la respuesta guardada como borrador, adáptala al informe y solicita con neutralidad los detalles de reproducción que faltan sin declarar inválido el informe. Asigna una persona principal adecuada para coordinar el seguimiento. Mantén separadas las responsabilidades de revisión y aprobación.
:::

```oca-lab
{
  "id": "ghf-024-saved-reply-and-owner",
  "type": "branch",
  "title": "Usar una respuesta guardada y asignar un seguimiento claro",
  "prompt": "Issue sintética: quien informa escribe «la documentación está rota» sin indicar página, navegador, pasos de reproducción ni resultado esperado. La issue no tiene persona asignada. Quien mantiene el proyecto tiene una respuesta guardada neutral que solicita esos datos. Elige la respuesta y después el paso de asignación.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Cómo debe utilizar la respuesta guardada quien mantiene el proyecto?",
      "choices": [
        {
          "label": "Publícala sin cambios y marca el informe como inválido antes de leer más.",
          "verdict": "avoid",
          "outcome": "Una respuesta guardada es texto reutilizable, no una decisión automática sobre la validez del informe.",
          "explain": "Adapta el comentario al informe concreto."
        },
        {
          "label": "Úsala como borrador, adáptala y pide de manera neutral la evidencia que falta.",
          "verdict": "best",
          "outcome": "Así se mantiene la coherencia y se responde al caso real de quien informa.",
          "explain": "Quien mantiene el proyecto elige y puede editar una respuesta guardada.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "¿Qué debe ocurrir con la asignación?",
      "choices": [
        {
          "label": "Asigna a todas las personas posibles y trata la asignación como aprobación.",
          "verdict": "avoid",
          "outcome": "Demasiadas personas asignadas pueden ocultar la responsabilidad; además, la asignación no equivale a aprobación.",
          "explain": "Usa personas revisoras y el proceso del equipo para las obligaciones de revisión."
        },
        {
          "label": "Asigna una persona principal adecuada para coordinar la investigación y mantén aparte las funciones de aprobación.",
          "verdict": "best",
          "outcome": "La persona asignada hace visible la responsabilidad sin atribuirse autoridad de aprobación.",
          "explain": "Elige a alguien con contexto y capacidad."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Publicar una respuesta guardada sin leer el informe.** Edite el texto para que solicite solo la información que falta y aborde la incidencia concreta.
- **Tratar una respuesta guardada como una decisión automatizada.** Una persona la selecciona y la publica, por lo que no debe dar a entender que se tomó una decisión que aún no se ha tomado.
- **Pedir credenciales a quienes informan.** Solicite datos que permitan reproducir el problema y mantenga los secretos y la información privada de las cuentas fuera de los comentarios.
- **Asignar a alguien para que dé una aprobación indirecta.** Las personas asignadas indican quién es responsable del trabajo; la revisión y la aprobación siguen sus propios procesos.
- **Asignar a todas las personas colaboradoras posibles.** Mantenga clara la responsabilidad y siga las convenciones del equipo para el trabajo compartido.
- **Dejar en una incidencia a una persona responsable que ya no está activa.** Actualice la asignación cuando cambie la responsabilidad para que las vistas del proyecto sigan siendo útiles.
:::

:::exam-lens Enfoque del examen
- Explique cómo las respuestas guardadas reducen la escritura repetitiva y siguen siendo comentarios editables.
- Reconozca que las respuestas guardadas pertenecen a la cuenta de la persona usuaria y se pueden reutilizar en distintos repositorios.
- Identifique la asignación como una forma de aclarar quién trabaja en una incidencia o solicitud de incorporación de cambios.
- Distinga la responsabilidad de la aprobación de revisión y de la garantía de que el trabajo avance.
:::

## Resumen

- Las respuestas guardadas ofrecen texto reutilizable para los comentarios de incidencias y solicitudes de incorporación de cambios.
- Revise y adapte el texto antes de publicarlo en respuesta a un informe concreto.
- Las personas asignadas hacen visible la responsabilidad y se pueden cambiar cuando el trabajo se transfiere.
- La asignación no sustituye la revisión, la aprobación ni la gestión de la capacidad.
- Mantenga actualizadas las plantillas y los registros de responsabilidad para facilitar una colaboración clara.
