---
id: ghactions-l-007
exam: github-actions
objective_ids:
- gha-author-7
lang: es
title: Lea el contexto del flujo de trabajo y fije sus dependencias
summary: Use los metadatos de ejecución en la etapa adecuada del flujo de trabajo y estabilice las referencias a las acciones.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The github context contains information about the workflow run and the event that triggered the run
  - You can use most contexts at any point in your workflow
- url: https://docs.github.com/en/actions/reference/security/secure-use
  title: Secure use reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Pin actions to a full-length commit SHA
  - Pin references to actions to a commit SHA in your workflow files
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
Un minorista regional ejecuta un flujo de trabajo de implementación después de inserciones y solicitudes de incorporación de cambios. Un registro de publicación debe identificar la confirmación y la rama que activaron el flujo, incluso cuando se fusiona una solicitud de incorporación de cambios. Una revisión de seguridad también detectó acciones referenciadas mediante etiquetas de versión que se pueden mover, por lo que el equipo necesita metadatos fiables y controles de dependencias antes de implementar en producción.
:::

## Lo que necesita saber

### Los contextos describen la ejecución

Los contextos de GitHub Actions son objetos estructurados que contienen datos de ejecución, evento, ejecutor, trabajo, paso y configuración. Una expresión accede a una propiedad con una sintaxis como `${{ github.ref }}` o `${{ github.sha }}`. El contexto `github` describe la ejecución del flujo de trabajo y el evento que la inició. Otros contextos tienen significados más acotados. Por ejemplo, `runner.os` identifica el sistema operativo del ejecutor, mientras que `steps.build.outputs.digest` hace referencia a una salida de un paso con ese identificador.

El contexto `github` no es intercambiable con las variables de entorno. GitHub proporciona muchas variables predeterminadas al ejecutor cuando se ejecuta un paso. Los valores de contexto también pueden evaluarse mientras GitHub prepara un trabajo, antes de que se inicie un ejecutor. Esto es importante para las condiciones a nivel de trabajo: una condición puede determinar si se debe iniciar un trabajo basándose en un valor de contexto, mientras que un comando de shell solo se ejecuta después de que el trabajo llega a un ejecutor. La tabla de disponibilidad de contextos en la referencia de flujos de trabajo documenta qué contextos se permiten para cada clave del flujo de trabajo. No dé por sentado que todos los contextos se pueden usar en todas las claves.

### Interprete ref y SHA según la semántica del evento

`github.ref` es una referencia completa a una rama o etiqueta, pero su valor depende del evento. Una inserción en una rama usa una referencia de rama como `refs/heads/main`. Una inserción de etiqueta usa `refs/tags/v2.4.0`. Para un evento `pull_request` que aún no se ha fusionado, la referencia es la rama de fusión de la solicitud de incorporación de cambios. Para `pull_request_target`, es la referencia de la rama base. Esta diferencia puede afectar las condiciones de implementación y los registros de auditoría. Una comprobación de `refs/heads/main` tiene un significado específico; una prueba que use un nombre de rama abreviado puede no distinguir las ramas de las etiquetas.

`github.sha` es el SHA de la confirmación asociado al evento que activó el flujo, y la confirmación concreta depende de ese evento. Por tanto, un flujo de trabajo de solicitud de incorporación de cambios puede informar una confirmación de fusión en lugar de la confirmación principal del colaborador. Si el registro necesita ambas, use los datos de evento pertinentes y documente la interpretación prevista. `github.run_id` se mantiene estable durante las nuevas ejecuciones de una ejecución de flujo de trabajo, mientras que `github.run_attempt` aumenta con cada intento de nueva ejecución. Registrar el ID de ejecución y el intento ayuda a un operador a encontrar el intento correcto sin tratarlos como la revisión de origen.

El contexto completo `github` incluye `github.token`. Volcar el objeto entero para depurar puede exponer valores sensibles desde el punto de vista de la seguridad o datos del evento. Prefiera una lista de campos permitidos y reducida. Trate los nombres de ramas, los títulos, los mensajes de confirmación y otros valores derivados del evento como datos no confiables cuando se incorporen a scripts, comandos de shell o archivos generados.

### Fije las referencias de acciones deliberadamente

Una referencia de acción de un flujo de trabajo suele usar `owner/repository@ref`. Una etiqueta de versión principal es fácil de leer y los mantenedores pueden moverla a una confirmación más reciente. Una referencia de rama es aún más claramente mutable. Un SHA de confirmación completo fija el código fuente de la acción a un objeto Git específico. GitHub documenta la fijación mediante SHA como la opción más sólida para los repositorios que no pueden usar un archivo de bloqueo de dependencias del flujo de trabajo, y recomienda verificar que el SHA pertenezca al repositorio de la acción prevista y no a una bifurcación.

La fijación hace que la revisión del código sea reproducible. No demuestra que el código seleccionado sea seguro. Revise el código fuente de la acción, los permisos, el comportamiento de red y el historial de versiones. Mantenga un proceso para actualizar las fijaciones después de revisar las versiones originales. La función de archivo de bloqueo de dependencias del flujo de trabajo de GitHub puede registrar dependencias de acciones, incluidas las dependencias transitivas de acciones. El alcance documentado tiene límites, y las llamadas a flujos de trabajo reutilizables siguen necesitando sus propias referencias con SHA completo. Siga los controles disponibles para el repositorio y la versión de la plataforma que utiliza.

| Estilo de referencia | Qué indica a quien revisa | Compromiso operativo |
|---|---|---|
| Etiqueta `@v4` | Una familia de versiones fácil de leer | El mantenedor puede mover la etiqueta |
| Rama `@main` | Seguir el contenido actual de la rama | El contenido puede cambiar en cualquier momento |
| SHA de confirmación completo | Revisión exacta de la acción | Las actualizaciones requieren cambios de fijación revisados |

## Cómo funciona en la práctica

El flujo de trabajo del minorista debe decidir si la implementación es admisible usando metadatos que tengan en cuenta el evento y, luego, registrar una identidad de ejecución mínima. En este caso, las solicitudes de incorporación de cambios ejecutan comprobaciones, mientras que la implementación en producción se limita a inserciones en la rama protegida `main`. Actions evalúa la expresión antes de que un ejecutor ejecute el trabajo condicional.

```yaml
name: Build and deploy
on: [push, pull_request]

jobs:
  deploy:
    if: github.event_name == 'push' && github.ref == 'refs/heads/main'
    runs-on: ubuntu-latest
    steps:
      - name: Record revision metadata
        env:
          RUN_ID: ${{ github.run_id }}
          RUN_ATTEMPT: ${{ github.run_attempt }}
          SOURCE_SHA: ${{ github.sha }}
          SOURCE_REF: ${{ github.ref }}
        run: printf 'run=%s attempt=%s sha=%s ref=%s\n' "$RUN_ID" "$RUN_ATTEMPT" "$SOURCE_SHA" "$SOURCE_REF"
      - uses: actions/checkout@<reviewed-full-commit-sha>
```

El marcador de posición debe reemplazarse por un SHA de confirmación completo y revisado antes de usar el flujo de trabajo. No es un hash inventado deliberadamente. La asignación de entorno mantiene la evaluación del contexto en la capa de expresiones del flujo de trabajo y pasa los valores al shell como variables entre comillas. También evita interpolar directamente un valor de evento en el código fuente del shell. En producción, conserve el SHA y la referencia exactos en el registro de implementación solo si la política de retención y acceso lo permite.

Antes de fusionar, valide la condición con eventos representativos. Para una inserción en la rama `main`, `event_name` es `push` y `ref` es `refs/heads/main`, por lo que el trabajo de implementación es admisible. Una inserción en una etiqueta de publicación tiene una referencia de etiqueta y no cumple la condición. Un evento de solicitud de incorporación de cambios no la cumple en la comprobación del nombre del evento, independientemente de su referencia de fusión. Estas comprobaciones deben constar en una nota de revisión para que una futura edición de la condición no se confunda con una limpieza cosmética de YAML.

Un mantenedor actualiza la acción checkout buscando la confirmación de publicación del repositorio oficial de la acción, comprobando que el SHA provenga del repositorio esperado, leyendo el cambio y actualizando el flujo de trabajo. Quien revisa confirma que el SHA tenga la longitud completa requerida y que la versión de la acción sea compatible con el flujo de trabajo. Después del cambio, ejecute el flujo de trabajo en una rama que no sea de producción e inspeccione el registro de ejecución. Registre la actualización de la fijación en el proceso habitual de revisión de dependencias.

### Verificación operativa

Un registro de implementación debe permitir vincular la publicación de la aplicación con su intento de flujo de trabajo y revisión de origen. Verifique que los valores registrados de `run_id`, `run_attempt` y `sha` coincidan con la página de ejecución de Actions y la revisión obtenida. No registre el objeto completo `github` para obtener estos valores. Si un operador ve un SHA distinto después de una nueva ejecución o una solicitud de incorporación de cambios, inspeccione el tipo de evento y el intento de ejecución antes de concluir que los metadatos están dañados.

La fijación de la acción es un control independiente. Confirme que el archivo contiene el SHA revisado y que ninguna otra invocación siga usando una etiqueta flotante. Si el repositorio adopta un archivo de bloqueo de dependencias, asegúrese de que se actualice en el mismo cambio revisado y de que las llamadas de flujo de trabajo requeridas estén fijadas según las reglas documentadas. Una ejecución correcta solo demuestra que esta ejecución se completó; no establece que el código fuente de una acción sea confiable ni que las actualizaciones futuras sigan siendo seguras.

:::predict Evidencia: production solo se despliega en un push donde `github.ref` es `refs/heads/main`; las pull requests también ejecutan el workflow y checkout usa actualmente una etiqueta de action móvil. ¿Qué comprobaciones mantienen deliberados el registro de ejecución y el source de la action?
Respuesta: limita el despliegue con el nombre del evento y el ref completo de la rama, registra solo los metadatos necesarios de ejecución, como `github.sha`, y sustituye la etiqueta móvil de la action por un SHA completo de commit revisado del repositorio previsto.
:::

:::warning Errores comunes
- **Tratar `github.ref` como un nombre de rama abreviado.** Compare la referencia completa y el tipo de evento para gestionar deliberadamente las etiquetas y las referencias de solicitudes de incorporación de cambios.
- **Suponer que `github.sha` siempre significa la confirmación principal de un colaborador.** Interprételo según el evento que activó el flujo y capture el SHA principal por separado cuando la auditoría lo requiera.
- **Confundir el ID de ejecución con la identidad del origen.** Mantenga el SHA de confirmación en el registro de implementación; el ID de ejecución identifica la ejecución del flujo de trabajo.
- **Imprimir todo el contexto durante la depuración.** Seleccione los campos necesarios y evite exponer tokens o datos de eventos no confiables.
- **Fijar a un SHA copiado de una bifurcación no relacionada.** Verifique su origen de repositorio y revise el código fuente correspondiente.
- **Dejar una fijación obsoleta para siempre.** Programe actualizaciones revisadas para poder adoptar deliberadamente las correcciones y las versiones compatibles.
:::

:::exam-lens Enfoque del examen
- Seleccione una propiedad de contexto que responda a una pregunta sobre la ejecución, el evento, la rama, la revisión o el ejecutor.
- Explique por qué la disponibilidad de contextos varía según la clave del flujo de trabajo y la etapa de ejecución.
- Interprete las referencias de ramas, etiquetas, solicitudes de incorporación de cambios y ramas de destino de solicitudes de incorporación de cambios según el evento.
- Distinga los identificadores de ejecución y los números de intento de la identidad de la confirmación.
- Elija la fijación mediante SHA de confirmación completo para mantener estable el código de la acción y explique la revisión necesaria para actualizarlo.
:::

## Resumen

- Los objetos de contexto exponen metadatos estructurados del flujo de trabajo, pero los contextos permitidos dependen de la clave del flujo de trabajo.
- Los valores de ref y SHA deben interpretarse teniendo en cuenta el evento que activó el flujo.
- Registre solo los metadatos necesarios para rastrear una implementación.
- Un SHA de confirmación completo fija la revisión de la acción que solicita el flujo de trabajo.
- Revise el origen del SHA y el código de la acción, y luego mantenga las fijaciones mediante actualizaciones controladas.
