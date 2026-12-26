---
id: ghf-l-015
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-3.3
lang: es
title: Configurar las notificaciones para gestionar el trabajo colaborativo
summary: Comprenda por qué GitHub envía notificaciones y ajuste la entrega y la gestión de la bandeja de entrada para mantener visible el trabajo
  importante.
origin: ai-draft
sources:
- url: https://docs.github.com/en/account-and-profile/managing-subscriptions-and-notifications-on-github/setting-up-notifications/about-notifications
  title: About notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Notifications provide updates about the activity on GitHub that you've subscribed to
  - You can use the notifications inbox to customize, triage, and manage your updates
- url: https://docs.github.com/en/subscriptions-and-notifications/get-started/configuring-notifications
  title: Configuring notifications (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose the type of activity on GitHub that you want to receive notifications for
  - The notifications inbox in the GitHub web interface
  - Mark completed notifications as Done and remove them from your inbox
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
Se asigna a un ingeniero de plataformas revisar varias solicitudes de incorporación de cambios y también seguir un repositorio que utiliza otro equipo. Cada mañana, el ingeniero encuentra una bandeja de entrada saturada con solicitudes de revisión, menciones en incidencias, avisos de versiones y conversaciones que ya se han atendido. Algunas actualizaciones llegan por correo electrónico, otras a la bandeja de entrada de GitHub y algunas no se reciben en el móvil. El ingeniero necesita comprender qué actividad genera una suscripción y configurar un flujo de entrega manejable.
:::

## Lo que necesita saber

### Las notificaciones dependen de las suscripciones y la actividad

Las notificaciones de GitHub proporcionan actualizaciones sobre la actividad a la que una cuenta está suscrita. Una notificación no es simplemente una copia de todos los eventos de todos los repositorios. Una persona puede recibir una actualización porque participa en una conversación o está suscrita a ella, sigue un repositorio, tiene asignada una incidencia o solicitud de incorporación de cambios, o ha sido mencionada. La etiqueta del motivo ayuda a explicar por qué aparece un elemento. Pueden aplicarse distintos motivos, y GitHub selecciona el motivo que muestra según sus reglas.

Una suscripción controla el interés en un ámbito de actividad. Un usuario puede suscribirse a una conversación, seguir un repositorio o recibir actualizaciones por su participación directa y por las asignaciones. Seguir un repositorio puede generar más actualizaciones que seguir una sola incidencia o solicitud de incorporación de cambios. Si una conversación ya no requiere atención, el usuario puede cancelar la suscripción a esa conversación. Dejar de seguir un repositorio cambia la suscripción más amplia. El usuario debe elegir el ámbito más limitado que permita realizar el trabajo e inspeccionar la configuración de notificaciones si persiste un volumen inesperado.

Una notificación es una señal para gestionar el flujo de trabajo, no una prueba de que alguien haya completado una tarea. Una solicitud de revisión requiere que la persona revisora inspeccione la solicitud de incorporación de cambios. Una mención puede plantear una pregunta o simplemente aportar contexto. Una notificación de versión puede ser informativa. Abra la conversación de origen y compruebe su estado antes de actuar.

### La entrega puede realizarse en la bandeja web, el móvil y el correo electrónico

GitHub ofrece una bandeja de notificaciones en la interfaz web y otra en GitHub Mobile. La bandeja del móvil se sincroniza con la bandeja web. También se pueden enviar notificaciones a un cliente de correo electrónico mediante una dirección verificada. Las opciones de entrega se configuran en los ajustes de notificaciones. Para usar las bandejas de GitHub y del móvil, deben habilitarse los ajustes pertinentes de notificaciones de GitHub y de correo electrónico, tal como se describe en GitHub Docs. Quienes dependan del correo electrónico deben verificar la dirección de destino y comprender cómo se configura su sincronización.

La bandeja está diseñada para clasificar y gestionar notificaciones. Los usuarios pueden marcar como Done una notificación completada, guardar otra para más adelante, cancelar la suscripción a una conversación o crear filtros personalizados. Los elementos guardados siguen disponibles para revisarlos posteriormente. La bandeja también permite inspeccionar la incidencia o solicitud de incorporación de cambios que generó una actualización y ver por qué se recibió. Estas acciones ayudan a separar el trabajo activo de la información ya atendida.

El correo electrónico es útil para flujos de trabajo centrados en un cliente de correo y para conservar archivos personales, sujeto al periodo de retención de ese cliente. También puede crear un segundo lugar para gestionar las actualizaciones. Si la persona lee un correo, pero deja sin leer la notificación de GitHub correspondiente, las dos colas pueden desincronizarse, a menos que se habilite la opción de sincronización documentada y el cliente de correo cumpla los requisitos. Elija un lugar principal para clasificar las notificaciones y establezca un proceso claro para el equipo.

### Configure las señales, no solo el volumen

Un usuario puede seleccionar qué tipos de actividad recibir y dónde recibirlos. Por ejemplo, puede que un ingeniero necesite recibir pronto las solicitudes de revisión y las menciones, pero prefiera menos correos electrónicos para la actividad habitual del repositorio. Las preferencias de notificaciones se pueden configurar a nivel de cuenta y las opciones de suscripción se pueden ajustar para repositorios o conversaciones específicos. Los controles exactos dependen de la actividad y de la interfaz actual de GitHub, así que utilice las páginas de configuración de notificaciones en lugar de suponer que todas las categorías ofrecen las mismas opciones.

Los filtros organizan la bandeja, pero no modifican la incidencia, la solicitud de incorporación de cambios ni la suscripción subyacentes. Un filtro personalizado puede mostrar una vista de las solicitudes de revisión o de un repositorio específico. Agrupar por repositorio o fecha puede reducir los cambios de contexto. Marcar algo como Done lo quita de la vista activa de la bandeja, pero no cierra una incidencia ni combina una solicitud de incorporación de cambios. Guardar significa mantener accesible la notificación, no asignarla a otra persona ni modificar el elemento de trabajo de origen.

| Acción | Efecto en la bandeja o la suscripción | Efecto en el trabajo de origen |
|---|---|---|
| Marcar la notificación como Done | Quita el elemento completado de la bandeja activa | No cierra la incidencia ni combina la solicitud de incorporación de cambios |
| Guardar la notificación | La mantiene marcada para revisarla más adelante | No asigna ni modifica el elemento de trabajo |
| Cancelar la suscripción a una conversación | Detiene las actualizaciones futuras de esa conversación | No cierra la conversación |
| Dejar de seguir un repositorio | Reduce las actualizaciones generales del repositorio | No cambia la visibilidad ni el acceso al repositorio |
| Crear un filtro de bandeja | Organiza qué notificaciones se muestran juntas | No cambia el ámbito de la suscripción |

## Cómo funciona en la práctica

El ingeniero abre primero la bandeja de notificaciones y consulta la etiqueta del motivo de cada elemento. Una solicitud de revisión requiere acción, una mención puede necesitar respuesta y una actualización de un repositorio seguido puede ser informativa. El ingeniero abre cada elemento que requiere trabajo, revisa el estado de origen y completa la acción solicitada. Después de enviar la revisión, marca la notificación como Done. Si una actualización de versión requiere seguimiento posterior, la guarda en lugar de dejarla mezclada con las tareas inmediatas.

A continuación, el ingeniero comprueba la configuración de notificaciones de la cuenta. Habilita la entrega a las bandejas de GitHub y del móvil según sea necesario y verifica la dirección de correo electrónico antes de depender de la entrega por correo. Ajusta los tipos de actividad seleccionados para prestar atención a las revisiones asignadas y a las menciones directas, mientras que las actualizaciones generales del repositorio se reciben por el canal deseado. Evita desactivar todas las notificaciones para resolver una sobrecarga temporal, porque eso puede ocultar el trabajo prioritario junto con las actualizaciones de poco valor.

Para el repositorio que se sigue solo por las versiones ocasionales, el ingeniero evalúa si sigue siendo útil seguir todo el repositorio. Si las actualizaciones de versiones son la única señal necesaria, puede cambiar la suscripción o usar los controles de notificación disponibles para limitar lo que recibe. En el repositorio activo del equipo, mantiene la suscripción más amplia si su función requiere estar al tanto. Crea un filtro de bandeja para las notificaciones que requieren revisión y otro para los elementos guardados. Los filtros hacen que la clasificación sea repetible, pero no sustituyen la comprobación de responsables y fechas de vencimiento en el proyecto del equipo.

Una rutina práctica consiste en revisar primero las solicitudes directas, actuar en la incidencia o solicitud de incorporación de cambios de origen y después marcar la notificación como Done. Guarde los elementos que requieran atención posterior y registre el seguimiento en el sistema de tareas del equipo si debe actuar otra persona. Revise periódicamente los repositorios seguidos y las suscripciones. Elimine las suscripciones obsoletas en lugar de dejar que generen ruido indefinidamente. En los flujos de trabajo por correo electrónico, confirme el comportamiento de sincronización con los ajustes actuales de GitHub y la compatibilidad del cliente de correo.

### Mantenga la responsabilidad del flujo de trabajo en el registro de origen

Las notificaciones informan a una persona de que ha ocurrido actividad relevante. Por sí solas, no son un sistema duradero para asignar trabajo al equipo. Si una incidencia necesita una persona responsable o una fecha límite, actualice la incidencia o el proyecto. Si una solicitud de incorporación de cambios necesita revisión, utilice el flujo de revisión del repositorio. Una notificación se puede marcar como Done después de que la persona atienda la señal, aunque el trabajo subyacente continúe. Esta diferencia evita confundir la limpieza de la bandeja con la finalización del proyecto.

:::predict Una persona revisora quiere recibir menos correos rutinarios del repository, pero aún necesita ver las solicitudes directas de revisión. ¿Qué debe inspeccionar antes de silenciar una conversación activa?
Comprueba por qué llegó la notificación, los ajustes de seguimiento del repository y las preferencias de entrega para solicitudes de revisión. Prueba los nuevos ajustes con una solicitud real y confirma que llegue a la bandeja prevista.
:::

:::warning Errores habituales
- **Tratar cada notificación como una tarea nueva.** Lea el motivo y compruebe el estado de origen antes de actuar.
- **Seguir todos los repositorios de forma predeterminada.** Elija el ámbito de suscripción según el trabajo que requiere atención.
- **Interpretar Done como el cierre de la incidencia.** Done se aplica a la notificación de la bandeja, no a la conversación de origen.
- **Guardar un elemento sin un plan de seguimiento.** Registre responsables o fechas de vencimiento en el sistema de seguimiento de trabajo adecuado para el equipo.
- **Depender del correo electrónico sin comprobar la dirección verificada y el comportamiento de sincronización.** Confirme la entrega en la configuración actual de notificaciones.
- **Crear filtros para cambiar las suscripciones.** Los filtros organizan la bandeja; los ajustes de suscripción controlan qué actualizaciones se reciben.
:::

:::exam-lens Enfoque del examen
- Explique que las notificaciones corresponden a actividad a la que se está suscrito o que es directamente relevante.
- Identifique las opciones de entrega web, móvil y por correo electrónico.
- Distinga las acciones de clasificación de la bandeja de los cambios en la incidencia o solicitud de incorporación de cambios subyacente.
- Elija controles de suscripción y filtros que reduzcan el ruido sin ocultar el trabajo necesario.
:::

## Resumen

- Las notificaciones señalan actividad relevante de GitHub según las suscripciones y la participación.
- La bandeja permite clasificar notificaciones, guardar elementos, marcar su estado como Done y crear filtros personalizados.
- La entrega puede incluir la bandeja web, GitHub Mobile y el correo electrónico verificado.
- Las acciones de la bandeja no cierran, asignan ni combinan el trabajo de origen.
- Revise periódicamente el ámbito de las suscripciones y mantenga las responsabilidades del equipo en los registros del proyecto.
