---
id: ghactions-l-019
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-7
lang: es
title: Pausar un flujo de trabajo sin perder su definición
summary: Deshabilite un flujo de trabajo para detener nuevos desencadenadores y conservar su archivo y su historial en el repositorio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/disable-and-enable-workflows
  title: Disabling and enabling a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - stop a workflow from being triggered
  - doesn't cancel its existing runs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/manually-run-a-workflow
  title: Manually running a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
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
Un minorista regional descubre que su flujo de trabajo nocturno de inventario está enviando actualizaciones duplicadas a un proveedor después de un cambio en una API. El archivo del flujo de trabajo también contiene el procedimiento de recuperación aprobado, y el equipo espera reanudar la automatización después de que el proveedor confirme que corrigió el problema. El responsable del incidente necesita detener hoy los desencadenadores futuros y conservar la definición para revisarla y reactivarla más adelante.
:::

## Lo que necesita saber

### Un flujo de trabajo tiene una definición y un estado de habilitación

La definición de un flujo de trabajo es un archivo YAML almacenado en el repositorio en `.github/workflows`. Especifica eventos, trabajos, permisos y pasos. Deshabilitar un flujo de trabajo cambia si GitHub lo desencadenará. No elimina el archivo YAML de la rama. Por ello, deshabilitarlo resulta útil durante un incidente cuando el equipo espera reanudar la misma automatización después de corregir una dependencia o validar un servicio externo.

GitHub proporciona controles en la interfaz de usuario de Actions, la API REST y GitHub CLI para deshabilitar o volver a habilitar un flujo de trabajo. En la interfaz, el operador abre la pestaña Actions del repositorio, selecciona el flujo de trabajo en la barra lateral izquierda, abre el menú de opciones y elige Disable workflow. La forma de hacerlo desde la línea de comandos es `gh workflow disable WORKFLOW`, donde el valor puede ser el nombre del flujo de trabajo, su ID numérico o el nombre del archivo. Si no se especifica ningún flujo de trabajo, la CLI ofrece un menú de selección.

Deshabilitarlo es un control operativo, no un cambio de contenido. El YAML sigue disponible para inspección, y el historial del repositorio todavía muestra quién cambió su definición y cuándo. Por lo tanto, el archivo del flujo de trabajo puede seguir sujeto a la revisión de código habitual y al control de versiones mientras un administrador del repositorio suspende temporalmente su ejecución. Más adelante, volver a habilitarlo restablece los desencadenadores sin tener que reconstruir el archivo a partir de una confirmación antigua.

### Las ejecuciones existentes requieren atención por separado

Deshabilitar un flujo de trabajo no cancela las ejecuciones que ya comenzaron. Un trabajo en curso puede continuar y aún podría llamar a sistemas externos. El responsable del incidente debe inspeccionar la lista de ejecuciones y decidir por separado si se debe cancelar alguna ejecución activa. GitHub también impide volver a ejecutar una ejecución existente o uno de sus trabajos mientras el flujo de trabajo siga deshabilitado. Habilite primero el flujo de trabajo si necesita volver a ejecutarlo.

Estos detalles son importantes cuando la causa es una implementación incorrecta o una integración ruidosa. Desactivar los desencadenadores futuros reduce el trabajo adicional, pero no revierte una llamada a una API ya realizada ni garantiza que se hayan detenido los trabajos en curso. Aborde la respuesta como una secuencia: deshabilite la fuente de nuevas ejecuciones, inspeccione las ejecuciones existentes, cancele las que corresponda y verifique el estado posterior con el responsable del servicio.

### Deshabilitar y eliminar tienen consecuencias distintas

Eliminar un flujo de trabajo significa quitar el archivo del repositorio. Se trata de un cambio en el código fuente, que normalmente se revisa y confirma como cualquier otro cambio de código. Cuando el archivo ya no está en la rama activa, la definición del flujo de trabajo deja de estar disponible allí para inspeccionarla o habilitarla sin más. Puede seguir existiendo en el historial del repositorio, pero restaurarla requiere un cambio en el código fuente, como volver a incorporar el archivo.

Deshabilitarlo conserva la definición y su ubicación actual en la rama. Es la mejor opción operativa cuando el equipo prevé una pausa temporal. Eliminarlo puede ser adecuado cuando se retira la automatización y los responsables han confirmado que ningún proceso depende de ella. No es una forma más rápida de deshabilitarlo, porque modifica el contenido del repositorio y puede complicar la auditoría o la recuperación.

| Decisión | Deshabilitar el flujo de trabajo | Eliminar el archivo del flujo de trabajo |
|---|---|---|
| Detiene los desencadenadores futuros | Sí | Sí, porque la definición ya no está presente |
| Conserva el archivo en la rama actual | Sí | No |
| Permite volver a habilitarlo sin restaurar el código fuente | Sí | No |
| Detiene automáticamente un trabajo que ya está en ejecución | No | No lo dé por sentado; inspeccione el estado de la ejecución |
| Uso habitual | Pausa temporal por un incidente | Retirar una automatización obsoleta |

### Los desencadenadores y las programaciones requieren seguimiento

Un flujo de trabajo puede responder a eventos push, pull request, schedule, manuales u otros eventos configurados. Deshabilitarlo impide que se desencadene. Los flujos de trabajo programados tienen un comportamiento relacionado: GitHub puede deshabilitar las programaciones automáticamente en casos específicos, incluidos los valores predeterminados de bifurcaciones públicas y largos períodos sin actividad en el repositorio. Los administradores deben comprobar el estado actual del flujo de trabajo en lugar de deducirlo solo del bloque YAML `on`.

Si el equipo necesita una prueba controlada después de corregir el problema, confirme que el flujo de trabajo admita `workflow_dispatch` y que quien lo invoque tenga el acceso necesario. La ejecución manual no sustituye la habilitación de un flujo de trabajo deshabilitado: GitHub exige que el flujo de trabajo esté habilitado antes de volver a ejecutar ejecuciones, y el flujo de trabajo debe estar disponible para ejecutarse. Use la interfaz o la CLI para volver a habilitarlo y, luego, inicie una ejecución manual deliberada si esa es la vía de validación aprobada.

## Cómo funciona en la práctica

El responsable del incidente del minorista identifica `supplier-sync.yml` a partir de la ejecución fallida. Antes de cambiar el estado, registra en el ticket del incidente la URL de la ejecución, el tipo de desencadenador, la confirmación y el código de respuesta del proveedor. Abre Actions, selecciona el flujo de trabajo indicado y lo deshabilita. La siguiente ejecución programada no debería crear una ejecución nueva, pero el responsable no da por hecho que esto detuvo una ejecución que ya estaba en curso.

El ingeniero de guardia comprueba la lista de ejecuciones del flujo de trabajo para encontrar trabajos en cola o en curso. Si un trabajo sigue ejecutándose, evalúa sus pasos y los efectos externos. Cancela solo las ejecuciones cuyos pasos restantes podrían repetir la actualización defectuosa. El responsable de la API del proveedor confirma que el comportamiento de actualización duplicada ha cesado, y el responsable del repositorio revisa el cambio del flujo de trabajo necesario para que los reintentos sean seguros.

Para responder desde la CLI, primero inspeccione los nombres e identificadores de los flujos de trabajo disponibles con `gh workflow list`. Luego deshabilite el flujo de trabajo exacto mediante un identificador estable:

```sh
gh workflow disable supplier-sync.yml
gh workflow list
```

El segundo comando comprueba el estado, pero por sí solo no demuestra que no quede ninguna ejecución activa. Abra los detalles de la ejecución e inspeccione su estado. Cuando la corrección haya superado la revisión y el responsable de la integración haya autorizado una prueba controlada, vuelva a habilitar el flujo de trabajo:

```sh
gh workflow enable supplier-sync.yml
```

Si el flujo de trabajo incluye `workflow_dispatch`, un operador autorizado puede iniciar una ejecución de validación deliberada desde la interfaz o con `gh workflow run supplier-sync.yml`. Registre la confirmación y las entradas utilizadas. Supervise la ejecución hasta que finalice, confirme que el proveedor recibió una sola actualización y luego compruebe que el siguiente desencadenador programado habitual funcione según lo esperado.

### Registro de transferencia del incidente

El ticket debe indicar qué flujo de trabajo se deshabilitó, quién realizó el cambio, por qué los nuevos desencadenadores no eran seguros y qué condición permite volver a habilitarlo. Registre por separado las decisiones sobre ejecuciones activas. Así se evita una transferencia ambigua en la que un equipo supone que el flujo de trabajo está detenido mientras otro ve un trabajo que sigue publicando datos.

### Diagnóstico práctico: separar la desactivación de la cancelación

Desactivar supplier-sync.yml impide nuevos triggers, pero no demuestra por sí solo que se detuviera un job ya en cola o en ejecución. Durante el incidente, registra el workflow, la ejecución, el commit y la respuesta del proveedor antes de cambiar el estado. Después inspecciona la lista de ejecuciones para localizar jobs activos y considera sus efectos secundarios pendientes. Cancela solo las ejecuciones cuyos steps restantes puedan repetir la actualización defectuosa. Mantén esta decisión separada de la definición del workflow, que sigue disponible para revisión y recuperación posterior.

La reactivación también requiere una condición controlada. La persona responsable del proveedor debe confirmar que se corrigió el comportamiento de actualización duplicada y el cambio del workflow debe pasar revisión antes de programar una validación deliberada. Si workflow_dispatch está disponible y el operador tiene autorización, registra el commit y las entradas, observa la ejecución hasta que termine y verifica una actualización. El estado desactivado no demuestra que se haya deshecho una solicitud en curso.

:::predict Evidencia: supplier-sync.yml está desactivado después de actualizaciones duplicadas, pero la lista todavía muestra un job en curso en el step que actualiza al proveedor. ¿Desactivar el workflow confirma que se detuvo esta actualización y qué debe hacer quien dirige el incidente?
No. Desactivar impide nuevos triggers, pero no demuestra que se haya detenido una ejecución activa. Inspecciona los steps restantes del job y los efectos externos; cancélalo si continuar puede repetir la actualización. Registra aparte la decisión sobre la ejecución activa y no reactives el workflow hasta confirmar la corrección del proveedor y las condiciones de recuperación controlada.
:::

:::warning Errores habituales
- **Suponer que deshabilitar cancela el trabajo en curso.** Inspeccione el estado de las ejecuciones y cancele las específicas cuando sus pasos restantes no sean seguros.
- **Eliminar un archivo para pausar un incidente breve.** Use el control del flujo de trabajo cuando sea importante conservar la definición y facilitar la recuperación.
- **Intentar volver a ejecutar una ejecución mientras está deshabilitado.** Vuelva a habilitar el flujo de trabajo antes de volver a ejecutar una ejecución o un trabajo.
- **Interpretar la ausencia de una ejecución programada como prueba de que está deshabilitado.** Compruebe el estado del flujo de trabajo, porque las programaciones pueden deshabilitarse automáticamente en los casos documentados.
- **Volver a habilitarlo sin un responsable de validación.** Acuerde la condición de recuperación y supervise la primera ejecución con el responsable del servicio externo.
:::

:::exam-lens Enfoque del examen
- Distinga el estado de habilitación de un flujo de trabajo de la presencia de su definición YAML.
- Elija deshabilitarlo para una pausa temporal cuando se prevé reactivarlo más adelante.
- Recuerde que deshabilitarlo no cancela las ejecuciones existentes.
- Sepa que es necesario habilitar el flujo de trabajo antes de volver a ejecutar ejecuciones.
- Identifique la interfaz de usuario, la API REST y GitHub CLI como vías de administración admitidas.
:::

## Resumen

- Deshabilitar impide nuevos desencadenadores del flujo de trabajo y conserva el archivo del repositorio.
- Eliminar quita el archivo de la rama actual y requiere un cambio en el código fuente para restaurarlo.
- Un flujo de trabajo deshabilitado puede tener ejecuciones existentes que requieran acciones por separado.
- Habilite el flujo de trabajo antes de intentar volver a ejecutar una de sus ejecuciones o trabajos.
- Registre en el ticket del incidente el motivo de la pausa, la decisión sobre las ejecuciones activas y la condición para volver a habilitarlo.
