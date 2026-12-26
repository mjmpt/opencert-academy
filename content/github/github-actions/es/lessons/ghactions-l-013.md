---
id: ghactions-l-013
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-1
lang: es
title: Lea los activadores y el historial de ejecuciones como un solo registro
summary: Reconstruya por qué se ejecutó un flujo de trabajo relacionando la configuración del evento con los detalles de la ejecución y el historial
  del repositorio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - workflow_dispatch
  - Last commit on the GITHUB_REF branch or tag
- url: https://docs.github.com/en/actions/how-tos/troubleshoot-workflows
  title: Troubleshooting workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'review your workflow''s on: field'
  - skipped if the commit message contains a skip annotation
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
Un ingeniero de versiones ve dos ejecuciones de implementación después de una mañana ajetreada, pero solo una corresponde a la rama de versión aprobada. Un desarrollador también informa que no apareció una comprobación de solicitud de incorporación de cambios después de una confirmación que solo contenía documentación. El equipo necesita determinar qué configuración y evento produjeron cada ejecución antes de cambiar el flujo de trabajo.
:::

## Lo que necesita saber

### Comience con la declaración del evento

La clave `on` de un flujo de trabajo enumera los eventos que pueden iniciarlo. El nombre del evento por sí solo no constituye la regla completa. Un flujo de trabajo también puede restringir ramas, etiquetas, rutas o tipos de actividad. Lea todo el bloque del evento y compare sus filtros con el evento del repositorio. Un filtro `push` puede limitar las ejecuciones a determinadas ramas. Un filtro `pull_request` puede limitar la rama base o las rutas. Si un cambio no coincide con el filtro configurado, es posible que no haya ninguna ejecución que inspeccionar.

Por ejemplo, `push` y `pull_request` describen eventos distintos del repositorio. Un push es una actualización de referencia. Un evento de solicitud de incorporación de cambios refleja la actividad en un cambio propuesto, como abrirlo o sincronizarlo. Una misma confirmación puede estar asociada tanto a un push como a una actualización de solicitud de incorporación de cambios, por lo que cabe esperar dos ejecuciones si ambos eventos están configurados. Para determinar por qué se inició una ejecución, utilice la etiqueta del evento y la referencia de la ejecución junto con los filtros de eventos del flujo de trabajo. No deduzca el activador únicamente por el nombre del trabajo ni por el nombre de la rama.

### Lea atentamente el registro de la ejecución

La página de ejecución de Actions proporciona el nombre del flujo de trabajo, el evento, la rama o etiqueta, la confirmación, el estado y la hora. Abra primero el resumen de la ejecución y luego inspeccione los registros del trabajo y de los pasos. Estos campos responden a preguntas distintas. El evento identifica el tipo de activador; la referencia indica el contexto de la rama o la etiqueta; la confirmación identifica la revisión que se está evaluando. Una ejecución manual tiene una rama o etiqueta seleccionada. GitHub documenta que el SHA del envío manual corresponde a la última confirmación de la referencia seleccionada. La persona que hizo clic en el botón y la confirmación de la ejecución aportan contexto útil, pero ninguno demuestra que se haya completado un paso de implementación.

Utilice el número de intento al comparar reintentos. Volver a ejecutar crea otro intento asociado a una ejecución, y sus registros pueden diferir de los del intento original si cambiaron las condiciones externas. Guarde la salida del paso fallido antes de volver a ejecutar. Por lo general, el evento y la confirmación siguen siendo los datos iniciales relevantes para el diagnóstico, mientras que el intento indica qué ejecución produjo el registro actual. Registre también la ruta y la revisión del archivo del flujo de trabajo, especialmente si se editó durante el incidente.

### La ausencia de ejecuciones puede tener varias causas

La ausencia de una ejecución no significa automáticamente que haya fallado un ejecutor. Primero compruebe si el archivo del flujo de trabajo existe en la rama predeterminada cuando el evento lo requiere. Después compare el evento y los filtros. GitHub también documenta que una anotación de omisión en el mensaje de confirmación puede hacer que se omita un flujo de trabajo que, de otro modo, se ejecutaría con `push` o `pull_request`. Las solicitudes de incorporación de cambios con conflictos de combinación no se ejecutan con `pull_request`. También es posible que se haya desactivado un flujo de trabajo. Estas son explicaciones del flujo de control y se diferencian de una ejecución que se inició y falló en un trabajo.

Los eventos programados pueden retrasarse durante períodos de mucha carga. Un flujo de trabajo programado no garantiza una hora de inicio precisa. Si la tarea depende del tiempo, utilice el historial de ejecuciones para distinguir un inicio retrasado de una entrada de programación ausente o de un trabajo fallido. Evite iniciar manualmente una implementación de producción solo para probar una programación, a menos que la ruta manual del flujo de trabajo tenga medidas de protección equivalentes y el cambio esté autorizado.

### Trate el contexto del evento como evidencia, no como intención

Un archivo de flujo de trabajo indica qué debería coincidir, mientras que una ejecución indica qué evaluó GitHub. La confirmación puede modificar el propio flujo de trabajo, así que inspeccione la versión asociada a la ejecución en lugar de suponer que es idéntica a la copia de la rama predeterminada. Compare la carga del evento, los filtros, la referencia seleccionada, la confirmación y los registros. Si un flujo de trabajo utiliza expresiones o condiciones, inspecciónelas también: el evento puede iniciar el flujo de trabajo mientras una condición a nivel de trabajo impide que se ejecute un trabajo determinado.

Un trabajo omitido es distinto de un flujo de trabajo omitido. Si existe una ejecución pero un trabajo figura como omitido, revise su condición `if` y sus dependencias. Si no hay ninguna ejecución, inspeccione la disponibilidad del activador, los filtros de rama y ruta, las anotaciones de omisión, los conflictos y la habilitación del flujo de trabajo. Esta distinción acota la búsqueda sin cambiar prematuramente la configuración.

## Cómo funciona en la práctica

Un equipo de repositorio espera validaciones en las solicitudes de incorporación de cambios dirigidas a `main` y publicaciones en los pushes a etiquetas de versión. Su flujo de trabajo comienza así:

```yaml
name: Validate and publish
on:
  pull_request:
    branches: [main]
  push:
    tags: ['v*']
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

Una ejecución muestra el evento `push`, la referencia `refs/tags/v2.4.0` y la confirmación `4e6a...`. Esa evidencia coincide con el filtro de etiquetas. Un push a `main` no cumpliría el filtro de push configurado, aunque una solicitud de incorporación de cambios dirigida a `main` puede iniciar el flujo de trabajo. El revisor debe inspeccionar el flujo de trabajo exacto en la confirmación registrada, confirmar que la etiqueta apunta a la confirmación de versión prevista y leer el resultado del trabajo antes de describir el resultado de la implementación.

Si falta una ejecución de solicitud de incorporación de cambios, siga esta secuencia:

1. Confirme que la solicitud de incorporación de cambios está dirigida a `main` y que no tiene conflictos de combinación.
2. Abra el archivo del flujo de trabajo desde la rama predeterminada y confirme que se declara el evento `pull_request`.
3. Compare los filtros de rama y ruta con la rama base de la solicitud de incorporación de cambios y las rutas modificadas.
4. Compruebe si el mensaje de confirmación contiene una anotación de omisión y confirme que el flujo de trabajo esté habilitado.
5. Si existe una ejecución, inspeccione las condiciones de los trabajos y los resultados de las dependencias, en lugar de considerar que un trabajo omitido indica que falta el activador.

Anote los hallazgos antes de modificar los filtros. Si la causa fue una anotación de omisión deliberada, no hace falta editar el flujo de trabajo. Si el filtro de rama excluye un destino previsto, proponga el cambio mínimo del filtro y revise la cobertura de eventos resultante.

## Tabla comparativa

| Evidencia | Qué le indica | Qué no demuestra |
|---|---|---|
| Declaración y filtros de `on` | Qué configuraciones de eventos pueden coincidir | Que realmente haya ocurrido un evento |
| Evento y referencia de la ejecución | Qué tipo de evento y referencia asoció GitHub a una ejecución | Que todos los trabajos se iniciaran o terminaran correctamente |
| SHA de la confirmación | Qué revisión del repositorio evaluó la ejecución | Que el archivo del flujo de trabajo en la rama predeterminada fuera idéntico |
| Registros del trabajo y de los pasos | Dónde se detuvo o falló un trabajo ejecutado | Por qué no se creó ninguna ejecución |
| Número de intento | Qué ejecución produjo los registros visibles del intento | Que sea seguro volver a ejecutar en producción |

:::predict Evidencia: un registro de ejecución muestra el event `push`, el ref `refs/tags/v2.4.0` y el commit `4e6a...`; el filtro `push` del workflow es `tags: ['v*']`, mientras que `pull_request` apunta a `main`. ¿Qué declaración coincide con la ejecución y qué debe revisarse antes de afirmar que la publicación tuvo éxito?
Respuesta: el push de etiqueta coincide con el filtro `push`. Inspecciona los resultados de jobs y steps de la ejecución y la revisión del workflow en ese commit antes de afirmar que la publicación tuvo éxito.
:::

```oca-lab
{
  "id": "ghactions-l-013-trigger-evidence",
  "type": "branch",
  "title": "Explicar una ejecución e investigar un check ausente",
  "prompt": "Usa evidencia sintética de event y ejecución para distinguir un trigger coincidente de la falta de una ejecución.",
  "trademark": "Ejercicio ilustrativo de GitHub Actions con evidencia sintética de un equipo.",
  "start": "tag-run",
  "nodes": {
    "tag-run": {
      "prompt": "El registro indica event `push`, ref `refs/tags/v2.4.0` y commit `4e6a...`. El workflow declara `push.tags: ['v*']` y `pull_request.branches: [main]`. ¿Cómo se debe clasificar la ejecución?",
      "choices": [
        {
          "label": "Atribuye la ejecución al filtro de rama `pull_request` porque el release procede de un cambio.",
          "verdict": "avoid",
          "outcome": "La explicación contradice el event registrado en la ejecución.",
          "explain": "Usa el nombre del event y el ref del registro en vez de inferir el trigger a partir del historial del repository."
        },
        {
          "label": "Relaciona el ref de etiqueta con el filtro `push` para tags y después inspecciona los jobs y steps para conocer el resultado.",
          "verdict": "best",
          "outcome": "El patrón configurado de etiquetas explica el trigger sin suponer que el despliegue tuvo éxito.",
          "explain": "El event y el ref identifican el trigger coincidente; los resultados de jobs y steps establecen el resultado de la ejecución.",
          "next": "missing-check"
        }
      ]
    },
    "missing-check": {
      "prompt": "Una pull request de documentación que apunta a `main` no tiene registro de ejecución. El equipo aún no ha comprobado las rutas modificadas ni el mensaje del commit. ¿Cuál es el siguiente paso de diagnóstico?",
      "choices": [
        {
          "label": "Vuelve a ejecutar el último intento de despliegue y considéralo una prueba del trigger ausente de pull request.",
          "verdict": "avoid",
          "outcome": "Un intento de despliegue existente no explica por qué otro event no creó una ejecución.",
          "explain": "Diagnostica el trigger ausente a partir de la disponibilidad del workflow, los filtros de event y la evidencia del repository."
        },
        {
          "label": "Compara la versión del workflow en la rama predeterminada y sus filtros de event con la pull request; después comprueba las rutas y las anotaciones de omisión.",
          "verdict": "best",
          "outcome": "El equipo comprueba las causas documentadas de una ejecución ausente antes de cambiar la configuración.",
          "explain": "Los filtros y las anotaciones de omisión del commit pueden impedir una ejecución; un log de runner no explica una ejecución que nunca se creó."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Suponer que un push a una rama activa todos los flujos de trabajo. Compruebe los filtros de eventos y distinga entre un push a una rama y un push a una etiqueta.
- Tratar la ausencia de una ejecución como una interrupción del ejecutor. Primero compruebe las anotaciones de omisión, los conflictos de combinación, los filtros, el estado de desactivación y los requisitos de la rama predeterminada.
- Leer solo la versión actual del flujo de trabajo. Compare el archivo en la confirmación de la ejecución, ya que el propio flujo de trabajo puede haber cambiado.
- Confundir la omisión de un trabajo a nivel de `if` con un fallo del activador. Puede existir una ejecución mientras se omite deliberadamente un trabajo.
- Volver a ejecutar antes de guardar la evidencia del fallo original. Conserve los registros del primer intento e identifique cualquier estado externo que pueda hacer que un reintento se comporte de forma distinta.
:::

:::exam-lens Enfoque del examen
- Inferir qué eventos configurados pueden producir una ejecución determinada.
- Relacionar el evento, la referencia y la confirmación de una ejecución con la configuración del flujo de trabajo.
- Diagnosticar por qué un push o una solicitud de incorporación de cambios no creó una ejecución.
- Distinguir entre la ausencia de una ejecución del flujo de trabajo y un trabajo omitido o un paso fallido.
:::

## Resumen

- Lea todo el bloque `on`, incluidos los filtros y los tipos de actividad.
- Utilice conjuntamente el evento, la referencia, la confirmación y la revisión del flujo de trabajo para explicar una ejecución.
- Inspeccione las condiciones de los trabajos cuando exista una ejecución, pero un trabajo no se haya ejecutado.
- Si no hay ninguna ejecución, compruebe las anotaciones de omisión, los conflictos, las reglas de la rama predeterminada y el estado de desactivación.
- Conserve los registros de los intentos antes de repetir acciones operativas.
