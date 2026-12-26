---
id: ghf-l-005
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-1.5
lang: es
title: Use GitHub Flow para integrar de forma segura un cambio revisado
summary: Siga un cambio desde su rama hasta la revisión, las comprobaciones obligatorias y la integración, manteniendo conectado el contexto de
  la incidencia y la solicitud de incorporación de cambios.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/using-github/github-flow
  title: GitHub flow
  checked: '2026-12-13'
  expect:
  - By creating a branch, you create a space to work without affecting the default branch
  - Create a pull request to ask collaborators for feedback
- url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests
  title: Collaborating with pull requests
  checked: '2026-12-13'
  expect:
  - Discover how to create, review, and merge pull requests
  - Use pull requests to propose, discuss, and merge changes on GitHub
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
Un equipo de software sanitario necesita actualizar una comprobación de implementación después de una versión fallida. La rama predeterminada debe seguir siendo utilizable mientras se prepara, revisa y prueba el cambio. El responsable de versiones pide al autor que muestre cómo GitHub Flow proporciona un área de trabajo aislada y una ruta rastreable hasta la integración.
:::

## Lo que necesita saber


### Una rama aísla un flujo de trabajo

GitHub Flow es un Al crear una rama, crea un espacio para trabajar sin afectar la rama predeterminada. Una rama proporciona un lugar para realizar cambios sin modificar la rama predeterminada. Un nombre conciso como `fix-deploy-check` hace visible el trabajo. Use una rama separada para el trabajo no relacionado, de modo que la revisión y la reversión sigan siendo comprensibles.

### Los commits describen el progreso

En la rama, edite archivos y cree commits con mensajes descriptivos. Un commit captura un cambio en el historial del repositorio. Envíe la rama para que los colaboradores puedan inspeccionarla y el trabajo tenga una copia de seguridad remota. Un commit no solicita por sí mismo una revisión ni integra el cambio en la rama predeterminada.

### Una solicitud de incorporación de cambios solicita colaboración

Una solicitud de incorporación de cambios presenta los cambios propuestos y ofrece un espacio para un resumen, el debate, la revisión y las comprobaciones. Enlace una incidencia relacionada para que las partes interesadas puedan navegar entre el problema y la solución propuesta. Una solicitud de incorporación de cambios en borrador resulta útil cuando se desea recibir comentarios iniciales antes de que el autor considere que el trabajo está listo. Los repositorios pueden exigir revisiones aprobatorias o comprobaciones satisfactorias antes de la integración.

### Los comentarios de revisión generan más commits en la rama

Los revisores pueden comentar en la solicitud de incorporación de cambios o en líneas específicas. El autor puede realizar más cambios, crear un commit y enviarlo a la misma rama. La solicitud de incorporación de cambios se actualiza a medida que cambia la rama. Esto crea un debate visible vinculado al cambio propuesto exacto, en lugar de un hilo de mensajes separado y desvinculado del código.

### La integración completa la ruta de colaboración

Después de la aprobación y de que se completen las comprobaciones obligatorias, un colaborador integra la solicitud de incorporación de cambios. Los cambios aparecen entonces en la rama predeterminada, según la configuración del repositorio. Resuelva cualquier conflicto antes de integrar. Elimine la rama de funcionalidad después de la integración para indicar que el trabajo está completo; el historial de la solicitud de incorporación de cambios y de los commits sigue disponible.

## Cómo funciona en la práctica

Para el ticket de la comprobación de implementación, use una rama pequeña y mantenga el cambio enfocado. Un ejemplo de línea de comandos podría ser el siguiente:

```sh
git switch -c fix-deploy-check
# edit the check and its test
git add deploy/check.sh deploy/check_test.sh
git commit -m "Fix deployment health check"
git push -u origin fix-deploy-check
```

A continuación, cree una solicitud de incorporación de cambios en el repositorio. Indique el fallo observado, el comportamiento que cambió y cómo lo cubre la prueba. Añada un enlace a la incidencia con una palabra clave de cierre adecuada si la integración debe cerrar esa incidencia. Revise el diff y las comprobaciones de estado de la solicitud de incorporación de cambios. Cuando los comentarios soliciten un cambio, edite en la misma rama, cree un commit y envíelo. La solicitud de incorporación de cambios se actualiza; no es necesario abrir otra para el mismo cambio. Antes de integrar, verifique que se hayan satisfecho las aprobaciones y comprobaciones obligatorias. Si la rama tiene conflictos con la base, resuélvalos y vuelva a ejecutar las comprobaciones. Después de la integración, elimine la rama desde la interfaz de la solicitud de incorporación de cambios o mediante Git. GitHub Flow puede completarse mediante la interfaz web, la línea de comandos, GitHub CLI o GitHub Desktop; las etapas de colaboración siguen siendo las mismas.

El flujo de trabajo es un patrón de colaboración, no una garantía de que un cambio sea correcto o seguro. Una solicitud de incorporación de cambios puede mostrar un diff limpio aunque el cambio siga basándose en una suposición incorrecta. Los revisores deben comparar la implementación con la incidencia, tener en cuenta a los usuarios afectados e inspeccionar las comprobaciones pertinentes. Las comprobaciones automatizadas solo aportan evidencia sobre las condiciones que evalúan. Si una comprobación es inestable o no cubre el comportamiento modificado, un resultado satisfactorio no sustituye una revisión específica. Del mismo modo, una aprobación registra una decisión de revisión conforme a las reglas configuradas en el repositorio; no transfiere la responsabilidad operativa del autor o los responsables de mantenimiento. Después de la integración, los equipos pueden implementar automáticamente o mediante un proceso de lanzamiento separado. GitHub Flow describe cómo se propone e integra un cambio, mientras que la política de implementación determina cuándo llega a producción. El equipo debe dejar clara esa distinción en la descripción de la solicitud de incorporación de cambios y en el manual operativo. Así, quien responda a un incidente podrá determinar si «integrado» significa incorporado a la rama predeterminada o ya publicado para los usuarios.

 Esta división también facilita la respuesta a incidentes. Antes de decidir si se necesita una acción de implementación separada, el equipo puede identificar la propuesta exacta, el debate de revisión, los resultados de las comprobaciones y el commit de integración.



## Comparación

Un equipo de software hospitalario recibe un ticket para corregir una comprobación de implementación. El autor crea `fix-deploy-check` desde la rama predeterminada del repositorio, cambia la comprobación, crea un commit con la actualización aislada y envía la rama. Una solicitud de incorporación de cambios resume el impacto de la interrupción y enlaza el ticket. Se ejecutan las comprobaciones automatizadas y un revisor solicita una aserción de tiempo de espera. El autor crea un commit con ese ajuste y vuelve a enviar la rama. El revisor aprueba, se completan las comprobaciones obligatorias y un compañero autorizado integra la solicitud de incorporación de cambios. Después, el equipo elimina la rama completada. La rama predeterminada no se modificó durante la preparación, y el ticket, la revisión, los commits, las comprobaciones y la integración quedan conectados en un único registro de colaboración.

| Etapa | Acción de GitHub Flow | Propósito operativo |
|---|---|---|
| Aislar | Crear una rama descriptiva | Mantener el trabajo sin terminar fuera de la rama predeterminada |
| Cambiar | Editar, crear commits y enviar | Conservar un historial revisable y compartir el progreso |
| Solicitar | Abrir una solicitud de incorporación de cambios con un resumen y un enlace a la incidencia | Solicitar comentarios y vincular el trabajo con su motivo |
| Perfeccionar | Atender los comentarios y actualizar la rama | Mantener la propuesta al día durante la revisión |
| Integrar | Integrar después de la aprobación y de las comprobaciones obligatorias | Incorporar el trabajo aceptado a la rama predeterminada |
| Limpiar | Eliminar la rama integrada | Marcar como completo el flujo de trabajo |

:::predict Ayer alguien aprobó una pull request. Después, la autora cambió la implementación y ahora falla un check obligatorio. ¿Qué debe ocurrir antes de integrar?
Investiga el check fallido en la revisión actualizada, actualiza la rama y vuelve a confirmar los requisitos aplicables de revisión y checks. La aprobación anterior se refiere a otro estado del cambio.
:::

:::warning Errores comunes
- Crear commits directamente en la rama predeterminada mientras el cambio todavía está en revisión. Trabaje en una rama para aislar la propuesta.
- Combinar cambios no relacionados en una sola rama. Sepárelos para que el revisor pueda analizar cada cambio y retraso.
- Abrir una solicitud de incorporación de cambios sin resumen ni contexto de la incidencia. Explique el problema y enlace la incidencia pertinente.
- Tratar un comentario de revisión como una aprobación de integración. Compruebe los requisitos de revisión y las comprobaciones de estado reales del repositorio.
- Crear una segunda solicitud de incorporación de cambios para cada revisión. Actualice la rama original para que la solicitud existente refleje el nuevo commit.
- Mantener indefinidamente ramas obsoletas después de la integración. Elimine las ramas completadas y conserve el historial de la solicitud de incorporación de cambios.
:::

:::exam-lens Enfoque del examen
- Describa GitHub Flow como un flujo de trabajo ligero basado en ramas.
- Explique cómo una rama separa los cambios propuestos de la rama predeterminada.
- Identifique la solicitud de incorporación de cambios como la petición de comentarios y revisión.
- Siga cómo los comentarios, los commits y las comprobaciones actualizan una solicitud de incorporación de cambios.
- Reconozca la integración y la eliminación de la rama como las etapas de finalización y limpieza.
:::

## Resumen

- Una rama aísla el trabajo propuesto de la rama predeterminada.
- Los commits y los envíos comparten un historial de cambios revisable.
- Las solicitudes de incorporación de cambios ofrecen un espacio para resúmenes, enlaces a incidencias, comentarios y comprobaciones.
- La misma solicitud de incorporación de cambios se actualiza cuando el autor envía revisiones.
- La integración se realiza después de la aprobación y de cumplir los requisitos del repositorio; eliminar la rama no elimina el historial.
