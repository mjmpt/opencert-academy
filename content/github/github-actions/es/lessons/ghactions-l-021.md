---
id: ghactions-l-021
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-2
lang: es
title: Diagnostique los fallos de acciones personalizadas desde el ejecutor hacia afuera
summary: Siga el rastro de una acción personalizada fallida a través de los metadatos, la configuración del entorno de ejecución, las entradas,
  la ejecución y los registros.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Each workflow run generates activity logs
  - workflow execution involves any issues seen after the workflow was triggered
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/enable-debug-logging
  title: Enabling debug logging (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Step debug logging increases the verbosity
  - runner diagnostic logging provides additional log files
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
Un equipo de lanzamientos agrega una acción de JavaScript que etiqueta una compilación y publica un resumen. Funciona en un repositorio de prueba, pero falla en la ejecución de producción. El ingeniero de guardia debe determinar si GitHub cargó la acción, inició su entorno de ejecución o recibió un error de su código, y mantener el token de publicación fuera de los registros.
:::

## Lo que necesita saber

### Primero, encuentre el límite del fallo

Una acción personalizada es un paso dentro de un trabajo, pero el fallo puede originarse antes de que se ejecute su código. Empiece por el resumen de la ejecución del flujo de trabajo. Confirme el evento que la activó, el flujo de trabajo seleccionado, el trabajo, el ejecutor y el paso exacto que falla. Si no hay ninguna ejecución, puede haber un problema con el activador o las políticas. Un trabajo en cola apunta a la disponibilidad del ejecutor o a sus etiquetas. Que el paso de una acción aparezca en rojo no demuestra que su punto de entrada haya comenzado.

Abra el paso que falla y lea el primer error, no solo la línea final del fallo. Después, compare los pasos anteriores. Puede que falte la acción de checkout si se trata de una acción local. Una referencia a una acción pública puede apuntar a un repositorio o una referencia no disponibles. Los metadatos pueden seleccionar un entorno de ejecución no compatible con el ejecutor. Puede que falte un archivo de entrada de JavaScript en el paquete de la acción. Estos casos se ven distintos en los registros, por eso es importante conservar el primer error. La guía de solución de problemas de GitHub distingue los problemas de activación de los problemas de ejecución y recomienda usar los registros de ejecución como primera fuente de evidencia.

Registre la URL de la ejecución, el evento, el SHA de confirmación, la etiqueta del ejecutor, la referencia de la acción y el paso que falla. Comparta un fragmento breve con los datos sensibles ocultos, en lugar de copiar un volcado del entorno que podría contener credenciales.

### Revise los metadatos y el paquete

Toda acción personalizada necesita un archivo de metadatos llamado `action.yml` o `action.yaml`. Los metadatos declaran sus entradas y cómo se ejecuta. En una acción de JavaScript, `runs.using` selecciona el entorno de ejecución de Node y `runs.main` identifica el archivo de entrada. Compruebe la ortografía y las mayúsculas y minúsculas de la ruta, y luego verifique que el archivo indicado esté realmente confirmado en el paquete de la acción. Un archivo fuente en `src/` no satisface una referencia de metadatos a `dist/index.js`, a menos que el archivo de distribución se genere y se incluya.

El archivo de metadatos también es donde una acción declara sus entradas. Las claves `with` del flujo de trabajo deben corresponder a los ID de entrada, incluidos los guiones y guiones bajos exactos. Los metadatos obligatorios definen un contrato de cara al usuario, pero no dé por hecho que `required: true` garantiza un rechazo automático en tiempo de ejecución si quien llama omite la entrada. El código de la acción debe validar los valores de los que depende y devolver un error que identifique la entrada faltante sin imprimir valores sensibles. Las acciones compuestas acceden a las entradas declaradas mediante el contexto `inputs`, en lugar de recibir las mismas variables de entorno automáticas que las acciones de JavaScript y Docker.

Las dependencias crean otro límite del paquete. GitHub descarga y ejecuta una acción de JavaScript como una unidad empaquetada. Si el código en tiempo de ejecución importa paquetes que no están presentes en la distribución, la acción puede fallar con un error de resolución de módulos. Una acción compilada suele incluir un archivo de entrada agrupado y metadatos del paquete. El directorio `node_modules` no es un sustituto adecuado de un paquete de lanzamiento documentado. Verifique que la referencia exacta usada por el flujo de trabajo contenga los archivos indicados por sus metadatos.

### Lea los registros como una secuencia

Trate los registros como una cronología. Los errores de configuración ocurren antes de que se ejecute el código principal de la acción. Los errores de entrada ocurren cuando se leen o validan los argumentos. Los errores del entorno de ejecución ocurren mientras se ejecuta el archivo de entrada. Un paso posterior puede fallar después de que la acción haya tenido éxito, por ejemplo, si espera una salida con un nombre incorrecto. El resumen del paso y el gráfico del trabajo ayudan a identificar qué límite falló; el registro expandido proporciona los detalles.

Cuando los registros normales no tengan suficiente detalle, habilite la depuración de pasos estableciendo `ACTIONS_STEP_DEBUG` en `true` como secreto o variable en el repositorio que contiene el flujo de trabajo. Esto aumenta el nivel de detalle en los registros de pasos. El registro de diagnóstico del ejecutor usa `ACTIONS_RUNNER_DEBUG` y agrega registros de los procesos del ejecutor y del trabajador al archivo de registros descargado. Esos registros ayudan con problemas de coordinación y configuración que los registros del código de la acción no pueden explicar. Ambos ajustes pueden exponer más detalles operativos, así que restrinja el acceso a la ejecución y desactive los ajustes de diagnóstico temporales después de recopilar los datos.

No empiece por habilitar todos los modos de diagnóstico en cada repositorio. Primero capture los registros normales del paso e identifique qué información falta. Si la acción se inicia e imprime un error de validación específico, es poco probable que los diagnósticos del ejecutor ayuden. Si un ejecutor alojado o autohospedado nunca inicia el trabajo, el registro de pasos dentro de la acción no puede ayudar porque la acción no se ha ejecutado. Seleccione los diagnósticos que correspondan al límite sospechoso.

## Cómo funciona en la práctica

Un equipo mantiene una acción local en `.github/actions/publish-tag`. Quien la invoca extrae el repositorio antes de llamar al directorio. La acción declara `action.yml`, requiere `tag-name` y apunta a un archivo de entrada de Node agrupado. Una ejecución de producción falla con “Cannot find module” antes de que el paso imprima su primer mensaje de aplicación. El ingeniero sigue un orden fijo.

1. Abra la ejecución y confirme que el paso que falla usa `./.github/actions/publish-tag` en la confirmación esperada.
2. Confirme que el checkout haya tenido éxito en el mismo trabajo. Una acción local se lee desde el espacio de trabajo extraído.
3. Abra `action.yml`. Compare `runs.using` con el entorno de ejecución previsto e inspeccione la ruta `runs.main`.
4. Inspeccione el árbol de confirmaciones para encontrar el archivo de entrada exacto. Confirme que el proceso de compilación lo haya generado y que la confirmación lo incluya.
5. Revise las importaciones del archivo de entrada. Si importa paquetes, confirme que estén agrupados o disponibles de algún otro modo en el paquete distribuido.
6. Vuelva a ejecutar después de corregir el paquete. Si la configuración aún no está clara, habilite los diagnósticos del ejecutor para una sola nueva ejecución controlada.

Un archivo de metadatos de una acción de JavaScript declara su entorno de ejecución y su punto de entrada. Por ejemplo:

```yaml
name: Publish tag
description: Create a release tag after validation
inputs:
  tag-name:
    description: Tag to publish
    required: true
runs:
  using: node24
  main: dist/index.js
```

Si el primer error indica que el nombre de la etiqueta está vacío, es probable que el punto de entrada haya comenzado. Inspeccione la asignación `with` de quien invoca y la lectura de la entrada de la acción. Si un paso posterior no encuentra `steps.publish.outputs.tag`, compare el identificador de salida declarado o establecido por la acción con la referencia de quien la invoca. Depure cada transferencia en el productor antes de cambiar el consumidor.

Si falla una acción remota, inspeccione la referencia `uses` y la disponibilidad del repositorio. Confirme que la referencia seleccionada exista y contenga los metadatos de la acción y los archivos del entorno de ejecución. Una prueba temporal de una rama puede distinguir un problema de empaquetado de una versión upstream de un problema del flujo de trabajo que la invoca. No cambie silenciosamente a una rama flotante como solución provisional en un flujo de trabajo de lanzamiento, porque eso cambia el código que se ejecuta.

### Evidencia que debe recopilar

| Síntoma | Límite probable | Primera evidencia que debe inspeccionar |
|---|---|---|
| El flujo de trabajo no tiene ninguna ejecución | Activador o políticas | Condiciones del evento, rama predeterminada, comprobaciones omitidas |
| El trabajo no se inicia | Asignación del ejecutor | Estado de la cola, etiquetas, disponibilidad del ejecutor |
| No se puede cargar la acción | Referencia o metadatos | Ruta `uses`, referencia, nombre del archivo de metadatos de la acción |
| No se puede cargar el archivo de entrada | Paquete o entorno de ejecución | `runs.main`, archivos confirmados, importaciones de módulos |
| La entrada está vacía | Contrato con quien invoca o validación | Claves `with`, ID de entrada, validación de la acción |
| Un paso posterior no tiene un valor | Transferencia de salida | ID de salida, resultado de la acción, referencia al ID del paso |

### Diagnóstico práctico: distinguir la carga del paquete de un fallo del código de la action

El primer error ubica el límite probable. Si el log dice Cannot find module antes de que la action imprima su primer mensaje de aplicación, compara runs.main con el paquete commiteado e inspecciona si se incluyeron las dependencias. Si la action imprime un error de validación que indica que el nombre de etiqueta está vacío, es probable que haya arrancado el punto de entrada; inspecciona el mapeo with del llamador y el ID exacto de entrada. Si un step posterior no encuentra un output, compara el identificador de output del productor con la referencia del consumidor antes de cambiar el runtime.

Captura la ejecución exacta, commit, runner, referencia de action y primera línea fallida. Redacta los secrets en lugar de compartir un volcado amplio del environment. Activa los diagnósticos de step o runner solo cuando los logs normales dejan una duda concreta: una salida de validación de nivel action requiere inspeccionar código o entrada, mientras que un job que nunca empieza requiere evidencia del runner. Los ajustes de diagnóstico aumentan el detalle operativo, así que limita el acceso y desactívalos después de recopilarlo.

:::predict Evidencia: el step publish-tag falla con Cannot find module antes de su primer mensaje de aplicación y los metadatos indican que runs.main apunta a dist/index.js. ¿Qué límite debe comprobarse primero y qué observación apuntaría en cambio a una validación de entrada?
Comprueba si el paquete exacto de la action commiteada contiene dist/index.js y si sus dependencias importadas están incluidas o disponibles. Un mensaje de validación de nombre de etiqueta vacío indicaría que probablemente arrancó el punto de entrada; entonces compara la clave with del llamador con la entrada que lee la action.
:::

:::warning Errores comunes
- **Leer solo la última línea roja.** La causa raíz suele aparecer antes. Empiece por el primer error y conserve el contexto cercano.
- **Suponer que se ejecutó el código de la acción.** Un error de carga o de configuración del entorno de ejecución puede producirse antes del punto de entrada. Busque una marca de registro de la aplicación antes de depurar la lógica de negocio.
- **Cambiar el flujo de trabajo y la acción a la vez.** Cambie un límite por vez para que la nueva ejecución ponga a prueba una hipótesis clara.
- **Imprimir todo el entorno.** Esto puede revelar secretos. Registre solo el nombre de la entrada no sensible o el estado específico que necesita para diagnosticar el defecto.
- **Habilitar los diagnósticos del ejecutor por un error tipográfico en una entrada.** Use registros que correspondan a la capa sospechosa. Los registros de los procesos del ejecutor sirven para analizar el comportamiento del ejecutor.
- **Tratar una prueba local satisfactoria como prueba del paquete publicado.** Verifique que la referencia real contenga los archivos del entorno de ejecución y las dependencias que se usan en la integración continua.
:::

:::exam-lens Enfoque del examen
- Distinga los fallos de activación, asignación del ejecutor, carga de la acción, entorno de ejecución, entradas y salidas posteriores.
- Localice los campos de metadatos que seleccionan un entorno de ejecución de JavaScript y un archivo de entrada.
- Elija entre la depuración de pasos y los diagnósticos del ejecutor según el límite del fallo.
- Use los registros de ejecución como evidencia, proteja los secretos y limite el cambio que está investigando.
:::

## Resumen

- El primer error y el límite del flujo de trabajo indican dónde investigar.
- Los metadatos de la acción personalizada y el paquete confirmado deben coincidir en los nombres de archivo y el entorno de ejecución.
- Valide en el código de la acción las entradas obligatorias y compare las claves de quien invoca con los ID de los metadatos.
- Habilite los registros de depuración de pasos o del ejecutor solo cuando los registros normales dejen una carencia específica.
- Oculte los datos sensibles de los registros y evite volcar el entorno completo durante la gestión de incidentes.
