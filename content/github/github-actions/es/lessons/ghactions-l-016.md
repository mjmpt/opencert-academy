---
id: ghactions-l-016
exam: github-actions
objective_ids:
- gha-consume-4
lang: es
title: Diagnosticar ejecuciones de flujos de trabajo, registros y artefactos
summary: Navegue desde el resumen de una ejecución hasta los registros de trabajos y pasos; después, recupere y evalúe los artefactos teniendo
  en cuenta la ejecución y su contexto de retención.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/monitor-workflows/use-workflow-run-logs
  title: Using workflow run logs
  checked: '2026-12-13'
  expect:
  - view, search, and download the logs for each job
  - If the run failed, you can view and search the build logs
- url: https://docs.github.com/en/actions/how-tos/manage-workflow-runs/download-workflow-artifacts
  title: Downloading workflow artifacts
  checked: '2026-12-13'
  expect:
  - You can download archived artifacts before they automatically expire
  - By default, GitHub stores build logs and artifacts for 90 days
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
---

:::brief Escenario
El equipo de una aplicación financiera recibe un informe de que su flujo de trabajo nocturno falló después de generar un paquete de pruebas firmado. El ingeniero de guardia debe localizar el paso fallido, distinguir el intento actual de los anteriores y recuperar el paquete para investigar una versión. El repositorio tiene varios flujos de trabajo con nombres similares, por lo que es importante identificar la ejecución correcta antes de compartir registros o artefactos.
:::

## Lo que necesita saber

### Comience por el repositorio y el flujo de trabajo

La pestaña Actions muestra los flujos de trabajo y sus ejecuciones. Elija el flujo de trabajo cuyo desencadenador y propósito coincidan con el incidente; después, seleccione la ejecución con la rama, la confirmación, el evento y la hora pertinentes. Una ejecución reciente en la rama predeterminada puede no ser la misma que una comprobación de solicitud de incorporación de cambios. Verifique el identificador de confirmación y los detalles del evento antes de sacar conclusiones.

El resumen de la ejecución indica si esta está en curso o completa y, cuando está completa, muestra el resultado. Una ejecución de flujo de trabajo contiene trabajos, y cada trabajo contiene pasos. El gráfico visual ayuda a localizar un trabajo fallido o una dependencia que no se inició. Abra el trabajo para ver el estado de los pasos y sus registros. Un trabajo omitido no equivale a uno fallido; inspeccione sus dependencias y condiciones.

Los controles de acceso al repositorio determinan la visibilidad. Los datos de Actions de un repositorio público también requieren una cuenta de GitHub con sesión iniciada para consultar información sobre ejecuciones. Se necesita acceso de lectura para ver registros y descargar artefactos. Si un compañero no puede abrir la ejecución, compruebe el acceso al repositorio antes de suponer que GitHub la eliminó.

### Lea los registros desde el punto más específico que resulte útil

GitHub expande automáticamente los pasos fallidos en la vista de registros del trabajo. Comience con el primer paso fallido y, a continuación, lea suficiente salida anterior para identificar las entradas y la configuración. Los fallos posteriores pueden ser consecuencias. Las entradas `Set up job` y `Complete job` se agregan alrededor de los pasos configurados. La entrada de configuración puede mostrar información de la imagen del ejecutor hospedado, mientras que la de finalización registra el fin del trabajo.

Se pueden buscar términos en los registros, pero solo participan en los resultados los pasos expandidos. Expanda primero los pasos pertinentes. Buscar una cadena de error distintiva en un trabajo puede localizar mensajes repetidos más rápido que desplazarse por el contenido. Copiar un enlace a una línea específica del registro ofrece a un compañero un punto de partida útil, pero esa persona sigue necesitando acceso de lectura al repositorio.

La vista de ejecución del flujo de trabajo también permite descargar archivos de registros. Cuando solo se vuelven a ejecutar algunos trabajos, el archivo de esa repetición parcial incluye los trabajos de ese intento. Para reconstruir todos los registros del historial completo, recupere también los archivos de los intentos anteriores. Conserve el contexto de cada intento al reunir las pruebas del incidente.

GitHub CLI puede enumerar e inspeccionar ejecuciones de flujos de trabajo y descargar registros. Use los identificadores del repositorio y de la ejecución para evitar elegir un flujo de trabajo con un nombre similar. Los comandos de la CLI pueden ser útiles durante un incidente, pero no eluden los permisos de la cuenta. Asocie un comando que se ejecute correctamente con un repositorio y un ID de ejecución conocidos, en lugar de usar la ejecución reciente que seleccione una solicitud interactiva.

### Distinga los registros de los artefactos

Los registros explican la ejecución. Los artefactos son archivos que carga un flujo de trabajo, como un informe de pruebas, un paquete o un conjunto de datos de diagnóstico. Un artefacto solo existe si un paso del flujo de trabajo lo carga y la ejecución llega a ese paso correctamente. Un flujo de trabajo fallido aún puede tener artefactos de trabajos o pasos anteriores que se completaron correctamente. A la inversa, una ejecución satisfactoria puede no tener artefactos si no se cargó ninguno.

En el resumen de la ejecución, busque la sección Artifacts y seleccione el artefacto necesario. GitHub CLI puede descargar todos los artefactos de una ejecución o uno con nombre específico. Cuando se descargan varios artefactos, la CLI los coloca en directorios basados en sus nombres. Anote el ID de ejecución, el nombre del artefacto y la confirmación en las notas del incidente para que el archivo pueda rastrearse hasta su origen.

Los artefactos y los registros caducan según la configuración de retención. GitHub documenta un período de retención predeterminado de 90 días, que se puede personalizar según el tipo de repositorio. La configuración de retención puede ser más breve. Si falta un artefacto, compruebe si caducó, si se cargó y si quien lo consulta tiene acceso de lectura. No suponga que el flujo de trabajo no lo generó hasta verificar esas posibilidades.

| Prueba | Qué permite determinar | Qué no permite establecer |
|---|---|---|
| Resumen de la ejecución | Resultado, evento, rama, confirmación e identidad de la ejecución | La causa raíz de un comando fallido |
| Registros del trabajo y de los pasos | Qué paso falló y qué imprimió | Que un archivo cargado no se modificó después de descargarse |
| Entrada del artefacto | Qué archivos conservó el flujo de trabajo para descargar | Que el resultado del flujo de trabajo fuera satisfactorio |
| Intento repetido | El resultado de repetir el trabajo seleccionado | Los registros de los trabajos que no se repitieron en el archivo de ese intento |
| Configuración de retención | Cuánto tiempo pueden seguir disponibles los registros y artefactos | Si realmente se ejecutó un paso de carga específico |

## Cómo funciona en la práctica

Un ingeniero de guardia recibe el ID de ejecución `8123456789` en una alerta de versión. En la pestaña Actions del repositorio, abre el flujo de trabajo correspondiente y verifica la confirmación y la rama de la ejecución. El resumen muestra una ejecución fallida e identifica `package` como el trabajo fallido. El ingeniero abre ese trabajo y lee el primer paso fallido, en lugar de comenzar por el último elemento rojo del gráfico.

El registro del paso indica que la firma del paquete no pudo leer un archivo obligatorio. El paso de compilación anterior se completó correctamente. El ingeniero comprueba si existe el artefacto del informe esperado y, a continuación, usa GitHub CLI para recuperar ese artefacto con nombre en un directorio de trabajo controlado:

```sh
gh run download 8123456789 -n test-report
```

La CLI extrae un único artefacto seleccionado en el directorio actual. Si hay varios artefactos, crea directorios separados con el nombre de cada uno. El ingeniero comprueba el nombre del artefacto y la confirmación de la ejecución antes de usar el informe como prueba del incidente. Si la ejecución incluye una repetición parcial, también descarga los registros del intento anterior para los trabajos que no volvieron a ejecutarse.

Para clasificar el incidente en la interfaz, siga esta ruta: repositorio, Actions, flujo de trabajo, ejecución, trabajo, paso fallido. Abra el paso y busque dentro de su contenido expandido. Si aparece el mismo mensaje en varios trabajos, compare si usan el mismo comando o dependencia. Un error compartido puede indicar una configuración común. Un error aislado a un ejecutor puede deberse a un comportamiento específico de la plataforma, pero el registro debe demostrar esa relación.

Si la sección Artifacts está vacía, el ingeniero comprueba el archivo del flujo de trabajo para localizar el paso de carga y verificar si sus condiciones permitían que se ejecutara. Inspecciona las dependencias de los trabajos y el estado de los pasos. Una compilación fallida que se detiene antes de la carga no deja ningún paquete para descargar. Si la carga se completó antes, pero el artefacto ya no aparece, el ingeniero comprueba la política de retención y la antigüedad de la ejecución. Estas comprobaciones permiten distinguir entre una salida que nunca se generó y un almacenamiento caducado.

Al compartir las pruebas, el ingeniero copia un enlace permanente a la línea del registro que falló y anota el ID de ejecución, el trabajo, el intento, la confirmación y el nombre del artefacto. El enlace puede agilizar la revisión, pero no concede acceso. Para un revisor externo del incidente, el equipo sigue su proceso de acceso en lugar de colocar registros o paquetes sin procesar en una ubicación pública no aprobada. Los registros pueden contener detalles operativos, por lo que el alcance de lo que se comparte debe corresponder al público del incidente.

### Diagnóstico práctico: conservar el límite entre intentos

La alerta del release identifica la ejecución 8123456789, el job package y un error de firma porque no se pudo leer un archivo obligatorio. El step de build anterior pasó. Empieza por esa ejecución exacta y el primer step fallido; no saltes al workflow más reciente con un nombre parecido. Confirma la rama, el event, el commit, el job y el intento para que el informe se refiera a la ejecución que produjo el paquete.

Un artifact de informe de pruebas no demuestra que la firma haya tenido éxito. Comprueba si se ejecutó la carga, registra el nombre del artifact y el commit, y mantenlo separado de los logs. Si solo se repitieron jobs seleccionados, el archivo de la última ejecución puede omitir jobs de intentos anteriores. Recupera los logs anteriores cuando sea necesario y conserva el contexto del intento. Un enlace permanente a la línea fallida ayuda a otra persona a empezar la revisión, pero sigue haciendo falta acceso de lectura al repository.

:::predict Evidencia: la ejecución 8123456789 muestra que el step build pasó y que la firma del paquete falló porque no se podía leer un archivo obligatorio; aparece un artifact de informe de pruebas de un step anterior. ¿El artifact demuestra que existe un paquete de release firmado y qué debe inspeccionar a continuación la persona de guardia?
No. El artifact es un informe de pruebas y no demuestra que terminara la firma. Inspecciona el step fallido de firma y el setup anterior, verifica el nombre del artifact y el commit de la ejecución, y comprueba si la carga llegó a ejecutarse. Si la ejecución se repitió parcialmente, incluye los logs de intentos anteriores antes de reconstruir el historial completo.
:::

```oca-lab
{
  "id": "gha-016-run-artifact-boundary",
  "type": "branch",
  "title": "Seguir una ejecución fallida de release y su artifact",
  "prompt": "Evidencia sintética del incidente: la ejecución 8123456789 falló al firmar el paquete porque no se pudo leer un archivo obligatorio. El step build pasó y aparece un artifact de informe de pruebas. Elige qué inspeccionar primero y después cómo tratar una repetición parcial.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "¿Cuál es el primer paso útil de investigación?",
      "choices": [
        {
          "label": "Abre el workflow más reciente con nombre parecido y descarga todos los artifacts.",
          "verdict": "avoid",
          "outcome": "Una ejecución más reciente con nombre parecido puede tener otro commit y no explica el fallo de firma informado.",
          "explain": "Compara primero repository, ID de ejecución, event, commit, job e intento."
        },
        {
          "label": "Abre la ejecución exacta, verifica su commit e intento y después inspecciona el primer step fallido de firma y el setup anterior.",
          "verdict": "best",
          "outcome": "Esto sigue la evidencia desde la ejecución indicada hasta el fallo pertinente más temprano sin suponer que se firmó el paquete.",
          "explain": "La identidad de la ejecución y la evidencia del primer fallo establecen qué ejecución se revisa.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Solo se repitieron jobs seleccionados y el archivo más reciente no incluye otros jobs. ¿Qué debe incluir el registro del incidente?",
      "choices": [
        {
          "label": "Trata el archivo más reciente como el historial completo porque el workflow ya terminó.",
          "verdict": "avoid",
          "outcome": "El archivo de una repetición parcial puede omitir jobs de intentos anteriores.",
          "explain": "Conserva los límites entre intentos al reconstruir logs."
        },
        {
          "label": "Recupera logs de intentos anteriores según haga falta y registra ID de ejecución, nombre de artifact, commit e intento.",
          "verdict": "best",
          "outcome": "Esto rastrea el artifact de informe de pruebas y recupera el contexto de logs ausente sin afirmar que sea un paquete firmado.",
          "explain": "Los logs explican la ejecución; el nombre del artifact y el commit identifican el archivo conservado."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Abrir la ejecución más reciente sin verificar su confirmación puede llevar a analizar un cambio distinto. Compare la rama, el evento, la confirmación y la hora con la alerta.
- Buscar en los registros antes de expandir el paso pertinente puede no dar resultados. Expanda el paso y vuelva a buscar.
- Considerar que todo elemento rojo es la causa raíz pasa por alto los fallos posteriores. Comience por el primer paso fallido del trabajo.
- Suponer que el archivo de una repetición parcial incluye el historial de todos los trabajos omite los intentos anteriores. Descargue también los archivos de los demás intentos.
- Suponer que la ausencia de un artefacto se debe a que falló el flujo de trabajo pasa por alto si se ejecutó la carga, si caducó la retención o si falta el acceso.
- Compartir un enlace permanente a un registro no concede acceso al repositorio. Confirme que el destinatario tenga permisos de lectura.
:::

:::exam-lens Enfoque del examen
- Navegar desde la pestaña Actions de un repositorio hasta una ejecución, un trabajo y un paso específicos.
- Usar los registros de pasos expandidos y el estado de fallo para identificar dónde se detuvo la ejecución.
- Explicar por qué el archivo de registros de una repetición parcial puede no contener los registros de otros trabajos.
- Distinguir los registros de ejecución de los artefactos cargados por el flujo de trabajo.
- Comprobar la presencia del artefacto, los permisos y la retención antes de concluir que la salida nunca se generó.
:::

## Resumen

- Verifique la identidad de la ejecución por confirmación, evento, rama y hora.
- Inspeccione el trabajo fallido y comience por su primer paso fallido.
- Expanda los pasos antes de buscar en sus registros y use enlaces a líneas para compartir una ubicación precisa.
- Los registros describen la ejecución; los artefactos son archivos cargados asociados a una ejecución.
- Las repeticiones parciales tienen registros específicos de cada intento, por lo que también pueden ser necesarios los intentos anteriores.
- La retención y el acceso al repositorio determinan si los artefactos siguen disponibles.
