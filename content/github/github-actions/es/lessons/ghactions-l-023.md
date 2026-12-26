---
id: ghactions-l-023
exam: github-actions
objective_ids:
- gha-actions-4
lang: es
title: Comandos de workflow dentro de una acción
summary: Use la sintaxis de comandos de workflow y los archivos de entorno para informar anotaciones, enmascarar valores y pasar salidas de forma
  segura.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-commands-for-github-actions
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - add-mask
  - GITHUB_OUTPUT
- url: https://docs.github.com/en/actions/creating-actions/creating-a-composite-action
  title: Creating a composite action
  checked: '2026-12-13'
  expect:
  - GITHUB_OUTPUT
  - composite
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
Un equipo de plataforma mantiene una acción compuesta que valida metadatos de implementación. Un identificador de versión mal formado debe generar una anotación útil en la ejecución del llamador, mientras que un resumen generado debe estar disponible para un paso posterior. La acción también gestiona un valor de corta duración que no debe aparecer en los registros. El equipo necesita usar la interfaz de comandos del ejecutor sin confundir el texto de los registros, las salidas de los pasos y la configuración persistente del entorno.
:::

## Lo que necesita saber

### Los comandos son un protocolo del ejecutor

Los comandos de workflow de GitHub Actions permiten que un paso en ejecución se comunique con el ejecutor. Muchos comandos se escriben en la salida estándar con un formato definido, como `::warning::message`. El ejecutor interpreta esa sintaxis mientras procesa la salida del paso. Una línea normal que no coincide con un comando de workflow permanece como texto ordinario del registro. Esto significa que las cadenas de comandos son datos operativos para el ejecutor, no formato decorativo.

Un comando puede crear una anotación de advertencia o de error, agrupar líneas relacionadas del registro, añadir un valor a la lista de enmascaramiento o modificar el estado del ejecutor para pasos posteriores. Una anotación puede incluir metadatos de archivo y línea para que una persona responsable del mantenimiento pueda llegar al código fuente pertinente. No envíe texto no confiable directamente a la estructura del comando. Los saltos de línea o los delimitadores de comandos en un valor pueden cambiar la forma en que el ejecutor lo interpreta. Valide el valor, codifíquelo o escápelo según la documentación y mantenga los campos de control del comando separados del contenido proporcionado por el usuario.

### Comandos de salida estándar y archivos de entorno

Los comandos de workflow escritos en stdout son prácticos para informar de inmediato. Los archivos de entorno ofrecen una interfaz más clara para los valores que persisten más allá del proceso actual. El ejecutor proporciona rutas como `GITHUB_OUTPUT` y `GITHUB_ENV` a un paso. Escribir un nombre y un valor en el archivo de salida hace que una salida del paso esté disponible para las expresiones del workflow. Escribir un nombre y un valor en el archivo de entorno lo hace disponible como variable de entorno para los pasos posteriores del trabajo. El proceso actual no adquiere retroactivamente una variable de entorno recién escrita.

Estos mecanismos tienen ámbitos distintos. Se accede a una salida de paso mediante el identificador del paso y los pasos o trabajos posteriores pueden consumirla si el workflow la asigna explícitamente. Una variable de entorno es un estado disponible para los pasos posteriores del mismo trabajo. Prefiera una salida cuando el valor sea un resultado que deba quedar visible en el grafo del workflow. Prefiera un archivo de entorno para la configuración local del trabajo que necesiten los comandos siguientes. Ninguno de los dos mecanismos transfiere datos automáticamente a otro trabajo.

### El enmascaramiento controla los registros

El comando `add-mask` pide al ejecutor que oculte un valor cuando aparezca en la salida posterior de los registros. No cifra el valor, no restringe qué procesos pueden leerlo ni lo elimina de archivos y artefactos. Registre un valor sensible antes de que cualquier comando pueda imprimirlo. Evite imprimir secretos y use el mecanismo de secretos del repositorio o del entorno para las credenciales. El enmascaramiento protege contra la divulgación accidental en los registros, pero no sustituye al control de acceso.

Los valores de los comandos de workflow también requieren un manejo cuidadoso cuando pueden contener saltos de línea. GitHub documenta formatos basados en delimitadores para valores multilínea en archivos de entorno. El delimitador no debe aparecer solo en una línea dentro del valor. Para datos arbitrarios, use un archivo u otra codificación en lugar de depender de un delimitador elegido al azar. No incluya archivos generados en los artefactos, a menos que deban conservarse.

### Límites de las acciones compuestas

Una acción compuesta ejecuta su propia secuencia de pasos, pero esos pasos se ejecutan como parte del trabajo del llamador. La acción puede establecer salidas mediante sus metadatos y una salida de paso. Después, el llamador hace referencia a la salida del paso de la acción mediante el contexto normal `steps`. Esta ruta explícita permite revisar el flujo de datos. Si una acción emite un valor solo mediante `GITHUB_ENV`, el llamador puede verlo en los pasos posteriores del trabajo, pero la interfaz de la acción resulta menos clara y es más difícil reutilizarla de forma segura.

Una acción reutilizable debe documentar las salidas que proporciona, su formato y si los valores pueden contener datos sensibles. No debe convertir silenciosamente una validación fallida en una salida que parezca satisfactoria. Use un estado de salida distinto de cero para un fallo que deba detener la acción y una anotación cuando una persona necesite contexto. Estas señales tienen propósitos distintos: el estado controla la ejecución y la anotación explica el problema.

## Cómo funciona en la práctica

Suponga que una acción compuesta recibe una etiqueta de versión validada, calcula un resumen y emite una advertencia cuando falta un registro de cambios opcional. Sus metadatos declaran una salida y la asignan a una salida de un paso interno:

```yaml
name: Validate release metadata
description: Check release inputs and expose a digest
inputs:
  release-label:
    description: Validated release label
    required: true
outputs:
  digest:
    description: SHA-256 digest for the validated metadata
    value: ${{ steps.check.outputs.digest }}
runs:
  using: composite
  steps:
    - id: check
      shell: bash
      env:
        RELEASE_LABEL: ${{ inputs.release-label }}
      run: |
        if [[ ! "$RELEASE_LABEL" =~ ^[A-Za-z0-9._-]+$ ]]; then
          echo "::error title=Invalid release label::Use letters, digits, dot, underscore, or hyphen."
          exit 1
        fi
        digest="$(printf '%s' "$RELEASE_LABEL" | sha256sum | cut -d' ' -f1)"
        printf 'digest=%s\n' "$digest" >> "$GITHUB_OUTPUT"
        echo "::notice title=Metadata checked::Release label passed validation."
```

El llamador usa la acción como un paso normal y puede leer la salida declarada:

```yaml
- id: metadata
  uses: ./.github/actions/validate-release
  with:
    release-label: ${{ github.ref_name }}
- name: Record digest
  run: printf 'Validated digest: %s\n' "$DIGEST"
  env:
    DIGEST: ${{ steps.metadata.outputs.digest }}
```

La entrada llega al shell mediante una variable de entorno, en lugar de interpolarse en el código fuente del shell. La validación limita los caracteres aceptados antes de usar la etiqueta. El valor de salida se genera con un comando de resumen y luego se añade a la ruta de salida proporcionada por el ejecutor. Los metadatos de la acción asignan el resultado del paso interno a la salida pública de la acción. Un llamador puede usar ese valor en un paso posterior, pero un trabajo independiente necesitaría una asignación de salida del trabajo.

Si la acción detecta una credencial, debe evitar incluirla en una anotación o cadena de comandos. Registrar una máscara antes de cualquier posible diagnóstico puede reducir la divulgación accidental, pero el mejor diseño mantiene el valor completamente fuera de los registros. Trate los mensajes de anotación como datos de ejecución visibles para el usuario. Incluya suficiente contexto operativo para solucionar el problema sin exponer tokens, URL privadas ni cargas útiles.

Un fallo debe ser intencional. En el ejemplo, la entrada no válida genera una anotación de error y termina con el estado 1. El ejecutor registra el paso como fallido y los pasos posteriores siguen sus reglas condicionales habituales. Una anotación de advertencia por sí sola no haría fallar la ejecución. A la inversa, terminar con un error sin explicación puede dejar a la persona responsable del mantenimiento ante un fallo opaco. Combine la señal de control adecuada con un contexto de diagnóstico conciso.

### Cómo elegir un método de comunicación

| Necesidad | Mecanismo | Ámbito y precaución |
|---|---|---|
| Explicar un problema recuperable | Anotación `::warning::` | Visible en los registros y las anotaciones; depure el texto insertado |
| Detener una operación no válida | Estado de salida distinto de cero del proceso, opcionalmente `::error::` | Controla el resultado del paso; la anotación de error aporta contexto |
| Devolver un resultado de un paso | `GITHUB_OUTPUT` | Salida explícita del paso; asígnela para usarla en trabajos posteriores |
| Configurar pasos posteriores de este trabajo | `GITHUB_ENV` | Se aplica a los pasos siguientes, no al proceso actual |
| Reducir la exposición accidental en los registros | `::add-mask::` | Oculta datos en los registros, pero no protege archivos ni procesos |

:::predict Evidencia: una composite action debe devolver un digest generado a un step posterior, anotar una etiqueta de release mal formada y gestionar un valor sensible de corta duración sin exponerlo en logs. ¿Qué mecanismos del runner tienen el ámbito correcto?
Respuesta: valida y falla ante la etiqueta mal formada, escribe el digest en `GITHUB_OUTPUT` y mantén el valor sensible fuera de los logs; `add-mask` puede reducir una exposición accidental en logs, pero no es control de acceso.
:::

```oca-lab
{
  "id": "ghactions-l-023-workflow-command-safety",
  "type": "branch",
  "title": "Devolver resultados de action sin exponer datos de control",
  "prompt": "Usa metadatos de release y evidencia de logs sintéticos. Separa el estado de la action, el transporte de output y la gestión de secrets.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "La action recibe `release-label` con un salto de línea seguido de texto parecido a un comando de workflow. El valor no es una etiqueta de release válida. ¿Qué debe hacer la action?",
      "choices": [
        {
          "label": "Escribe el valor sin procesar en la salida estándar dentro de una anotación y continúa.",
          "verdict": "avoid",
          "outcome": "El valor puede afectar a la interpretación de comandos del runner y la operación no válida continúa.",
          "explain": "Valida y codifica de forma segura el contenido de comando antes de enviarlo al runner."
        },
        {
          "label": "Valida la etiqueta con el formato permitido, emite una anotación de error breve con texto seguro y termina con un código distinto de cero antes de usarla.",
          "verdict": "best",
          "outcome": "La entrada inválida falla deliberadamente sin convertirse en sintaxis de comandos del runner.",
          "explain": "No se debe insertar texto no confiable directamente en un comando de workflow.",
          "next": "digest"
        }
      ]
    },
    "digest": {
      "prompt": "Para una etiqueta válida, un step posterior del llamador necesita el digest generado y la action recibe brevemente una credencial. ¿Qué tratamiento es adecuado?",
      "choices": [
        {
          "label": "Imprime una vez la credencial, registra una máscara después y coloca el digest en `GITHUB_ENV` para cualquier job futuro.",
          "verdict": "avoid",
          "outcome": "La credencial puede haber quedado expuesta y el archivo de environment no transfiere datos entre jobs.",
          "explain": "Registrar la máscara más tarde no protege la salida anterior; usa outputs para resultados explícitos."
        },
        {
          "label": "Escribe el digest en `GITHUB_OUTPUT`, mantén la credencial fuera de los logs y usa `add-mask` solo como protección adicional ante exposiciones accidentales.",
          "verdict": "best",
          "outcome": "El resultado es un output explícito de la action y la credencial no se registra intencionadamente.",
          "explain": "El enmascaramiento oculta salidas posteriores de logs, pero no protege archivos ni procesos."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Tratar una advertencia como un fallo.** Una anotación comunica la gravedad a una persona; use el estado de salida del proceso para hacer fallar el paso.
- **Escribir en `GITHUB_ENV` y esperar que cambie el shell actual.** El ejecutor aplica la configuración a los pasos posteriores. Establezca directamente una variable de shell cuando el mismo proceso la necesite.
- **Suponer que una salida pasa automáticamente de un trabajo a otro.** Asigne la salida del paso mediante las salidas del trabajo y consúmala a través de `needs`.
- **Imprimir un secreto y confiar en el enmascaramiento.** Evite la divulgación desde el origen. El enmascaramiento solo protege los registros y tiene límites de orden y formato.
- **Insertar entradas en el código fuente del shell.** Pase los valores mediante variables de entorno, valídelos y entrecomille las expansiones.
- **Usar un delimitador multilínea fijo para contenido arbitrario.** El delimitador puede coincidir con los datos. Elija un delimitador seguro o use un enfoque basado en archivos.
:::

:::exam-lens Enfoque del examen
- Distinga los comandos de workflow en stdout de la comunicación mediante archivos de entorno.
- Explique el ámbito de las salidas de paso y las variables de entorno.
- Elija una anotación y un estado de salida que correspondan al resultado operativo.
- Describa qué hace el enmascaramiento y por qué no sustituye a la protección de secretos.
- Identifique la construcción insegura de comandos que involucre valores no confiables.
:::

## Resumen

- El ejecutor interpreta los comandos de workflow mientras procesa la salida del paso.
- `GITHUB_OUTPUT` expone un resultado explícito del paso; `GITHUB_ENV` configura pasos posteriores.
- Los metadatos de una acción compuesta pueden publicar la salida de un paso como una interfaz estable para el llamador.
- Las anotaciones explican los resultados, mientras que el estado de salida controla el éxito o el fallo.
- El enmascaramiento reduce la exposición accidental en los registros, pero no protege el valor subyacente.
