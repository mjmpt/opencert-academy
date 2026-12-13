---
exam: github-foundations
lang: es
id: ghf-l-023
title: Configure los campos, los hitos y los flujos de trabajo del proyecto
summary: Use metadatos coherentes y flujos de trabajo integrados de alcance limitado para que el proyecto siga siendo útil
  a medida que cambia el trabajo.
---

## Escenario

Un departamento municipal de TI realiza el seguimiento en GitHub de una actualización de identidad en la que participan varios equipos. El proyecto tiene nombres de estado incoherentes, etiquetas duplicadas y problemas que siguen en curso después de que se fusionan sus solicitudes de incorporación de cambios. El coordinador del cambio necesita metadatos fiables para las revisiones y un pequeño conjunto de automatizaciones que reduzca las tareas rutinarias de limpieza sin ocultar decisiones importantes.

## Lo que necesita saber

### Los campos describen el trabajo de manera coherente

GitHub Projects puede usar metadatos integrados y campos personalizados. Los datos integrados incluyen información asociada con los problemas y las solicitudes de incorporación de cambios vinculados, como las personas asignadas, las etiquetas y los hitos. Los campos personalizados agregan metadatos específicos del equipo, por ejemplo, una fecha objetivo, una selección de prioridad, una estimación numérica o una nota breve de texto. Un campo bien elegido ayuda a las personas a filtrar, agrupar, ordenar o comparar el trabajo.

Antes de agregar un campo, defina qué decisión respalda y quién mantiene su valor. Un campo de prioridad de selección única solo funciona si el equipo acuerda qué significa cada opción. Una fecha objetivo es valiosa cuando alguien la revisa a medida que cambian las circunstancias. Un campo de texto libre puede ayudar a registrar el contexto, pero el texto incoherente es más difícil de agrupar que un conjunto pequeño y controlado de valores. Actualmente, los proyectos permiten hasta 50 campos, incluidos los metadatos integrados y los campos personalizados, así que use esa capacidad de manera deliberada en vez de tratarla como un objetivo.

Las etiquetas son metadatos de problemas del repositorio que se usan para categorizar y filtrar problemas y solicitudes de incorporación de cambios. Un equipo podría usar etiquetas para el área, la gravedad o el estado de contribución. Las etiquetas son útiles cuando esa clasificación corresponde al problema y debe poder buscarse en las listas de problemas del repositorio. Un campo del proyecto es útil cuando un valor de planificación corresponde a la vista del trabajo del proyecto, como una fecha de entrega o una prioridad específica del proyecto. Evite mantener el mismo concepto tanto en una etiqueta como en un campo del proyecto, a menos que haya un motivo claro y una persona responsable de sincronizarlos.

### Los hitos agrupan el trabajo del repositorio en torno a un objetivo

Un hito agrupa problemas y solicitudes de incorporación de cambios de un repositorio en torno a un objetivo, como una versión de mantenimiento o una etapa de migración de identidad. Su página resume el trabajo abierto y cerrado, una fecha de vencimiento y el porcentaje de finalización. Por lo tanto, los hitos pueden responder preguntas sobre el trabajo agrupado de un repositorio. Son distintos de una vista de proyecto: el proyecto es una superficie flexible de planificación que puede abarcar elementos de trabajo, mientras que un hito es una agrupación de seguimiento de problemas dentro de un repositorio.

Los hitos no demuestran automáticamente que una versión esté lista. El porcentaje de finalización cuenta el trabajo asociado según su estado abierto o cerrado. Si el equipo no ha creado problemas para tareas operativas importantes, el porcentaje puede parecer favorable mientras la versión sigue siendo insegura. Mantenga explícito el alcance, incluya los problemas y las solicitudes de incorporación de cambios pertinentes y trate las fechas de vencimiento como información de planificación que debe revisarse.

### Los flujos de trabajo integrados automatizan transiciones específicas

Projects incluye flujos de trabajo integrados que pueden establecer el Status de un elemento según determinados eventos. Algunos ejemplos son establecer en Todo los elementos recién agregados y establecer en Done un elemento cuando se cierra su problema o se fusiona su solicitud de incorporación de cambios. Dos flujos de trabajo se habilitan de forma predeterminada cuando se inicializa un proyecto: al cerrar un problema o una solicitud de incorporación de cambios, se establece su estado en Done, y al fusionar una solicitud de incorporación de cambios, se establece su estado en Done.

Otros flujos de trabajo integrados pueden agregar automáticamente elementos del repositorio que coincidan con un filtro o archivar elementos que cumplan los criterios configurados. Estas automatizaciones se ocupan del mantenimiento repetitivo del proyecto. No reemplazan la revisión del trabajo en sí por parte del equipo. Antes de habilitar la adición automática, compruebe conceptualmente el filtro con el repositorio y las etiquetas previstos. Un filtro demasiado amplio puede incorporar problemas no relacionados al proyecto y distorsionar los informes.

La sincronización del estado de los problemas es una configuración aparte. Cuando está habilitada, el estado del problema y el campo Status de un proyecto pueden afectarse entre sí a medida que cambian los elementos. Está desactivada de forma predeterminada en los proyectos que no tienen una configuración guardada. Activarla no reescribe inmediatamente todos los elementos; la sincronización comienza cuando cambia un problema o un elemento, o cuando un flujo de trabajo establece Status. Comprenda esta relación antes de usar el movimiento entre estados del proyecto para cambiar el estado de un problema, especialmente cuando varios equipos dependen del estado del problema para las notificaciones o la clasificación inicial.

| Herramienta | Alcance | Ejemplo de uso |
|---|---|---|
| Etiqueta | Problema o solicitud de incorporación de cambios del repositorio | Encontrar trabajo relacionado con la identidad |
| Hito | Grupo de problemas y solicitudes de incorporación de cambios del repositorio | Realizar el seguimiento de una etapa de migración y su fecha de vencimiento |
| Campo del proyecto | Metadatos de los elementos del proyecto | Ordenar el trabajo del proyecto por fecha objetivo |
| Flujo de trabajo integrado | Evento del proyecto o condición configurada | Marcar como Done una solicitud de incorporación de cambios fusionada |

## Cómo funciona en la práctica

Primero, el coordinador anota las preguntas mínimas que el proyecto debe responder: en qué etapa está cada elemento, qué equipo es responsable y a qué ventana de migración corresponde. Status ya está disponible, así que el coordinador estandariza sus opciones en vez de agregar otro campo de estado. Un campo personalizado del proyecto registra la ventana de migración mediante una fecha o un valor de selección única, según cómo planifique el equipo. Las etiquetas del repositorio distinguen el trabajo de identidad del trabajo no relacionado, de modo que los ingenieros puedan encontrar la misma categoría fuera del proyecto.

A continuación, el coordinador crea un hito del repositorio con el nombre de la etapa de migración y agrega sus problemas y solicitudes de incorporación de cambios. La descripción del hito explica el resultado previsto e incluye los equipos responsables. La fecha de vencimiento se establece solo después de acordar la ventana del cambio. La página del hito ofrece a quienes revisan una vista directa de los elementos asociados, abiertos y cerrados, y del porcentaje de finalización. El proyecto sigue proporcionando una vista de planificación entre equipos, mientras que el hito organiza el trabajo del repositorio.

El coordinador abre el menú del proyecto y selecciona Workflows. Primero revisa los flujos de trabajo predeterminados de cierre y fusión. Si el equipo quiere que los elementos recién agregados comiencen en Todo, el coordinador habilita o configura ese flujo de trabajo. Si un problema se cierra fuera del proyecto, su estado debe pasar a Done mediante el flujo de trabajo correspondiente. Antes de depender de este comportamiento para una revisión de versión, el equipo prueba cambios representativos con un problema no crítico.

Supongamos que el repositorio ya tiene cientos de problemas y el equipo quiere que los problemas de identidad nuevos y pertinentes se agreguen automáticamente. El coordinador crea un filtro limitado usando una etiqueta específica, comprueba que la etiqueta se aplique de forma coherente y habilita el flujo de trabajo de adición automática. Luego, el equipo comprueba la pertenencia al proyecto cuando llegan unos pocos problemas que coinciden con el filtro. Si aparece trabajo no relacionado, pausa el flujo de trabajo y ajusta el filtro para que sea más específico. El archivado automático también se basa en criterios explícitos; confirme el comportamiento previsto de retención y visibilidad antes de habilitarlo.

La sincronización del estado de los problemas requiere una decisión propia. Si el equipo quiere que mover un elemento entre estados del proyecto actualice el estado del problema, puede habilitar la sincronización en el área Workflows. El coordinador explica que los cambios se propagan a medida que ocurren eventos futuros y valida la correspondencia prevista. Si Status del proyecto es solo un campo de planificación interna, mantenga la sincronización desactivada para que mover un elemento no altere inesperadamente el estado del problema que usan otros procesos del repositorio.

La configuración está lista cuando un elemento nuevo aparece en la vista correcta, recibe un estado significativo y se puede encontrar mediante la etiqueta o el hito previstos. Revise los resultados de la automatización durante la clasificación inicial habitual. Un flujo de trabajo forma parte de las operaciones, por lo que su responsable debe saber cómo editarlo o deshabilitarlo cuando cambie el proceso del equipo.

## Errores frecuentes

- **Crear campos sin tener una decisión en mente.** Cada campo necesita un propósito y una persona claramente responsable de actualizarlo.
- **Usar etiquetas y campos personalizados indistintamente.** Elija metadatos del repositorio o metadatos de planificación del proyecto según dónde deba usarse el valor.
- **Suponer que un hito significa que una versión está lista.** Resume los problemas y las solicitudes de incorporación de cambios asociados, pero no el trabajo que no se ha registrado ni los riesgos operativos.
- **Agregar elementos automáticamente con un filtro amplio.** Limite los criterios y verifique qué elementos cumplen las condiciones antes de depender de los informes del proyecto.
- **Habilitar la sincronización de estado sin comprobar la correspondencia.** El movimiento entre estados del proyecto puede afectar el estado del problema una vez habilitada la sincronización.
- **Tratar un flujo de trabajo predeterminado como una puerta de aprobación.** Las actualizaciones de estado automatizan el seguimiento; no autorizan la implementación ni validan un cambio.

## Enfoque del examen

- Distinga las etiquetas, los hitos, los campos del proyecto y los flujos de trabajo según su propósito.
- Explique cómo los flujos de trabajo integrados actualizan Status en respuesta a eventos.
- Reconozca el comportamiento predeterminado Done para los problemas cerrados y las solicitudes de incorporación de cambios fusionadas.
- Identifique cuándo la sincronización del estado de los problemas puede hacer que los cambios del proyecto afecten al estado del problema.

## Resumen

- Use un conjunto pequeño y definido de campos que respalde decisiones reales de planificación.
- Las etiquetas clasifican el trabajo del repositorio, mientras que los hitos lo agrupan en torno a un objetivo.
- Los flujos de trabajo del proyecto pueden automatizar cambios de estado, la adición de elementos y el archivado.
- La sincronización del estado de los problemas es independiente y debe ajustarse al proceso del equipo.
- Compruebe los elementos resultantes y el comportamiento del estado antes de depender de la automatización.
