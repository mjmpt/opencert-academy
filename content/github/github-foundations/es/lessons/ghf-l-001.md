---
id: ghf-l-001
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.1
lang: es
title: Use el control de versiones para que el historial de cambios sea útil
summary: Use un historial de cambios compartido para revisar el trabajo, coordinar a los colaboradores y recuperar versiones anteriores del proyecto.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-git/about-git
  title: About Git (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A version control system, or VCS, tracks the history of changes
  - Which changes were made?
- url: https://docs.github.com/en/get-started/using-github
  title: GitHub FAQ
  checked: '2026-12-13'
  expect:
  - You can discuss specific projects and changes
  - You can discuss specific projects and changes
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
Una organización regional sin fines de lucro implementa un pequeño servicio de programación utilizado por cinco oficinas. Después de una actualización apresurada que cambia la forma en que se envían los recordatorios de citas, el personal informa que faltan notificaciones y el administrador no puede determinar qué archivo cambió ni cómo restaurar el comportamiento anterior. El equipo necesita un registro confiable de las ediciones y una forma de coordinar las correcciones sin sobrescribir el trabajo de los demás.
:::

## Lo que necesita saber

### Un historial responde preguntas operativas

El control de versiones registra los cambios sucesivos de un proyecto. En lugar de mantener carpetas con nombres asignados manualmente, como `release-final`, `release-final2` y `release-final-really-final`, los colaboradores realizan cambios en un repositorio y los registran como confirmaciones. El historial ayuda a responder preguntas concretas: qué cambió, quién lo registró, cuándo se registró y qué motivo se indicó. Esta evidencia resulta útil durante la revisión de un incidente, el traspaso de tareas de mantenimiento o una conversación sobre aprobaciones.

El historial también permite la recuperación. Si un nuevo cambio interrumpe el envío de recordatorios, el equipo puede inspeccionar versiones anteriores e identificar una implementación cuyo funcionamiento esté comprobado. La recuperación no es automática: alguien aún debe diagnosticar el defecto, decidir qué debe restaurarse e implementar una corrección. Sin embargo, las versiones registradas reducen las conjeturas y permiten revertir los cambios o aplicar una corrección de manera deliberada.

### Colaboración sin una única ventana de edición compartida

Las personas suelen trabajar en distintos momentos y en copias separadas. Un sistema de control de versiones ofrece a los colaboradores una vista coherente del historial registrado del proyecto. Pueden preparar el trabajo de forma independiente y luego comparar y combinar los cambios. Esto hace viable el trabajo en paralelo: una persona puede actualizar las plantillas de notificación mientras otra corrige un error de programación.

Git es un sistema de control de versiones distribuido. Cada clon contiene los archivos y el historial del proyecto, por lo que un desarrollador puede inspeccionar el historial y crear confirmaciones locales sin una conexión constante al alojamiento central. Se necesita acceso a la red para las operaciones que intercambian trabajo con un remoto, como enviar confirmaciones o obtener las actualizaciones de los compañeros. Por lo tanto, una confirmación local no equivale a un cambio publicado en GitHub.

El control de versiones es útil más allá del código fuente. Un proyecto puede incluir configuración, documentación, scripts o archivos de políticas. Su principal beneficio es gestionar el historial de cambios. Los equipos siguen necesitando controles de acceso, prácticas de revisión, copias de seguridad y un proceso de implementación adecuado para el sistema. Un registro de confirmación por sí solo no demuestra que un cambio haya sido correcto, aprobado o implementado.

### La visibilidad de los cambios mejora la coordinación

Cuando un equipo puede ver el trabajo que ya está en curso, sus integrantes pueden evitar ediciones conflictivas y distribuir las responsabilidades. El historial aporta contexto al archivo actual: un revisor puede ver el cambio junto con las versiones anteriores, en lugar de inferir la intención únicamente a partir del texto final. Un mensaje de confirmación útil indica el propósito, como `restore reminder retry handling`, en vez de limitarse a decir `update`.

El historial también puede acotar una investigación. Suponga que una interrupción del servicio comienza después del lanzamiento del martes. El equipo puede comparar la versión implementada con las confirmaciones anteriores y centrarse en los cambios realizados desde el último lanzamiento cuyo buen funcionamiento se conoce. Esto no sustituye los registros ni la supervisión, porque el historial de versiones registra los cambios del proyecto, no cada evento de ejecución. Complementa la evidencia operativa al relacionar un cambio de comportamiento con las ediciones de origen.

El historial tiene límites prácticos en cuanto a lo que puede recuperar. Si un equipo nunca hizo seguimiento de un archivo, lo eliminó antes de su primera confirmación o almacenó datos importantes fuera del repositorio, Git no puede recrear ese registro faltante. Los equipos deciden qué archivos pertenecen al control de versiones y cuáles deben gestionarse mediante otro sistema. Por ejemplo, el código fuente y la configuración de muestra suelen estar bajo seguimiento, mientras que las credenciales y los archivos de salida generados de gran tamaño requieren otro tratamiento. Las reglas claras del repositorio ayudan a los colaboradores a conservar un historial útil sin exponer datos privados ni llenarlo de archivos descartables.

Otro límite es la interpretación. Una confirmación puede mostrar que una línea cambió, pero no si el nuevo comportamiento es aceptable en el contexto empresarial. Los revisores necesitan el ticket, los resultados de las pruebas y las restricciones operativas para evaluarlo. Un cambio bien delimitado y un mensaje significativo facilitan el uso del registro, pero la revisión cuidadosa sigue siendo responsabilidad de las personas.

| Necesidad | Cómo ayuda el control de versiones | Qué no establece por sí solo |
|---|---|---|
| Recuperar una versión anterior de un archivo | Mantiene disponibles las instantáneas registradas anteriores | Si es seguro implementar esa versión ahora |
| Entender un cambio | Muestra las diferencias y el historial asociado | Si el autor tenía aprobación |
| Coordinar el trabajo en paralelo | Permite que los colaboradores desarrollen por separado y combinen los cambios | Si dos cambios son compatibles desde el punto de vista lógico |
| Investigar una regresión | Ayuda a identificar los cambios entre versiones | La causa en tiempo de ejecución sin registros ni pruebas |

## Cómo funciona en la práctica

El administrador comienza por colocar los archivos bajo seguimiento del servicio en un repositorio Git. El equipo acuerda mantener los secretos fuera del repositorio y registra una confirmación específica para cada unidad de trabajo comprensible. Para corregir una notificación, la secuencia podría ser la siguiente:

```text
git status
git diff
git add src/reminders.py tests/test_reminders.py
git diff --staged
git commit -m "restore reminder retry handling"
```

`git status` indica si los archivos no tienen seguimiento, se modificaron o están preparados. `git diff` muestra las ediciones que aún no están preparadas. `git add` selecciona los cambios para la siguiente instantánea y `git diff --staged` permite al autor inspeccionar exactamente lo que se seleccionó. `git commit` registra esa instantánea preparada en el historial local. Revisar los cambios preparados antes de confirmar ayuda a evitar incluir ediciones no relacionadas o registrar accidentalmente una configuración de depuración.

Luego, el desarrollador comparte la confirmación con el repositorio remoto del equipo y abre una revisión según las políticas del equipo. Otros responsables del mantenimiento pueden comparar el trabajo propuesto con la versión existente, solicitar una prueba y debatir el efecto operativo. Si más adelante aparece un error, el equipo usa el historial para identificar y corregir el cambio pertinente. El registro es más sólido cuando los mensajes de confirmación y los debates de revisión explican por qué era necesario el cambio y qué evidencia lo respaldaba.

Para recuperarse, primero determine qué versión está afectada e inspeccione el historial de cambios pertinente. Revertir un cambio suele crear un cambio nuevo que deshace su efecto y conserva el registro de auditoría. Reescribir el historial puede eliminar o alterar registros compartidos, por lo que requiere cuidado y acuerdo del equipo. El método de recuperación adecuado depende de si el cambio ya se compartió y del flujo de trabajo del repositorio. Nunca considere una operación destructiva del historial como un atajo rutinario para responder a un incidente.

:::predict Una release cambió una dirección en una guía de soporte. Dos commits posteriores corrigieron errores ortográficos no relacionados. ¿Cómo puede quien revisa recuperar la dirección anterior sin perder esas correcciones?
Compara las revisiones en torno al cambio de dirección, confirma el valor anterior con soporte y envía una corrección específica. Sustituir toda la guía por la copia antigua descartaría las correcciones ortográficas posteriores.
:::

:::warning Errores comunes
- **Tratar una confirmación como una copia de seguridad de todo el equipo.** Solo abarca el contenido bajo seguimiento en ese repositorio. Mantenga copias de seguridad adecuadas para los demás datos.
- **Suponer que el historial de versiones demuestra la aprobación.** Use controles de revisión y procedimientos de cambio para registrar la autorización.
- **Confirmar todos los archivos del directorio de trabajo.** Inspeccione el estado y las diferencias preparadas para evitar incluir archivos generados, secretos o trabajo no relacionado.
- **Confundir el historial del código fuente con la evidencia de ejecución.** Durante un incidente, complemente el historial del código con los registros de implementación, los registros del sistema y la supervisión.
- **Suponer que el trabajo local ya se compartió.** Una confirmación local permanece en el equipo hasta que se envía a un remoto.
:::

:::exam-lens Enfoque del examen
- Explique cómo el historial ayuda a comprender y recuperar cambios del proyecto.
- Identifique cómo el control de versiones distribuido permite que las personas trabajen sin una conexión constante al servidor central.
- Relacione los beneficios de la colaboración con cambios visibles y revisables, sin suponer que el control de versiones concede aprobación.
:::

## Resumen

- El control de versiones registra los cambios de un proyecto a lo largo del tiempo.
- El historial ayuda a los equipos a identificar qué cambió, quién lo registró, cuándo y por qué.
- Los repositorios distribuidos de Git contienen el historial local del proyecto y permiten trabajar de forma independiente.
- Las confirmaciones separadas y las diferencias revisables facilitan la comprensión de la colaboración.
- El historial permite la recuperación, pero no sustituye la autorización, las copias de seguridad, las pruebas ni la supervisión en tiempo de ejecución.
