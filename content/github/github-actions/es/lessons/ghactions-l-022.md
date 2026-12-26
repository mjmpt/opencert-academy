---
id: ghactions-l-022
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-actions-3
lang: es
title: Cree un contrato de acción con metadatos y una estructura de archivos clara
summary: Defina los metadatos, las entradas, las salidas y los archivos de tiempo de ejecución de la acción para que quienes la llamen puedan
  usar un contrato estable.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/metadata-syntax
  title: Metadata syntax reference (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - action metadata files use YAML syntax
  - the metadata filename must be either action.yml or action.yaml
  - Specifies whether this is a JavaScript action, a composite action, or a Docker container action
- url: https://docs.github.com/en/actions/tutorials/create-actions/create-a-javascript-action
  title: Creating a JavaScript action (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Create a new file named action.yml
  - basic components needed to create and use a packaged JavaScript action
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
Un equipo de plataforma ha copiado un paso para asignar etiquetas de compilación en seis repositorios. Cada copia acepta un nombre de entrada distinto, y un repositorio apunta a un archivo JavaScript que no está incluido en la versión publicada. El equipo quiere una acción reutilizable con una estructura de directorios clara y una interfaz que quienes la llamen puedan entender y mantener.
:::

## Lo que necesita saber

### Los metadatos son el contrato de entrada de la acción

Una acción personalizada necesita un archivo de metadatos llamado `action.yml` o `action.yaml`. GitHub prefiere `action.yml`. El archivo asigna un nombre y una descripción a la acción, declara entradas y salidas opcionales e identifica cómo se ejecuta. No es un archivo de flujo de trabajo. Un flujo de trabajo llama a la acción mediante un paso, mientras que los metadatos describen la implementación de la acción que invoca ese paso.

La sección `runs` determina el tipo de implementación y los detalles de ejecución. Una acción JavaScript especifica un entorno de ejecución, como `node24`, y un archivo `main`. Una acción compuesta usa `using: composite` y enumera los pasos. Una acción Docker describe su imagen o Dockerfile y su punto de entrada. Los metadatos y los archivos de implementación deben coincidir. Cambiar el tipo de entorno de ejecución no es una modificación cosmética. Cambia los archivos y la configuración del entorno de ejecución que necesita la acción.

Los metadatos forman parte del contrato con quienes llaman a la acción. Los ID de entrada deben ser únicos dentro del mapa de entradas y usar caracteres de identificador admitidos. Use ID estables y descriptivos en minúsculas, como `working-directory` o `report-path`. Asigne una descripción útil a cada entrada. Use `required` para comunicar el contrato esperado para quienes llaman a la acción y `default` cuando exista un valor predeterminado seguro. No invente un valor predeterminado solo para ocultar una configuración ausente. La implementación de la acción debe validar de todos modos cualquier valor necesario para que funcione correctamente.

En las acciones JavaScript, las entradas declaradas están disponibles mediante el mecanismo de entrada documentado. Las acciones compuestas no reciben automáticamente las mismas variables de entorno `INPUT_<NAME>`. Sus pasos pueden leer las entradas mediante el contexto `inputs`. Esta diferencia importa al adaptar una acción de un tipo de implementación a otro. Quien llama a la acción puede pasar una clave `with` sintácticamente válida mientras la implementación lee otro mecanismo o identificador, y el valor queda vacío.

### Las salidas describen valores que puede consumir un paso posterior

Una acción puede exponer salidas a los pasos siguientes. Las acciones JavaScript y Docker pueden declarar identificadores y descripciones de salida en los metadatos. Las acciones compuestas asignan un valor de salida a una salida de paso mediante una expresión. Quien llama a la acción hace referencia entonces al ID del paso de la acción y al ID de salida, por ejemplo `steps.label.outputs.short-name`. Los nombres deben coincidir en los metadatos, la implementación y el flujo de trabajo.

Mantenga las salidas pequeñas y con un propósito claro. Genere una etiqueta, la ruta de un informe o un valor de decisión como salida cuando los pasos posteriores del flujo de trabajo lo necesiten. No use las salidas para transferir archivos de compilación grandes. Los artefactos están diseñados para archivos; las salidas, para valores. Una declaración de salida documenta el contrato, pero la implementación aún debe establecer el valor correspondiente durante la ejecución.

### La estructura de directorios depende de cómo se consuma la acción

Un repositorio publicado como acción JavaScript suele tener `action.yml`, código fuente, un paquete de distribución, archivos de paquetes, pruebas y un README. Los metadatos apuntan al archivo compilado, a menudo dentro de `dist/`. El directorio del código fuente es útil para quienes mantienen la acción, pero GitHub debe recibir el archivo de ejecución empaquetado en la ruta indicada. Incluir las dependencias en el archivo de distribución evita suponer que el usuario final instalará paquetes durante el flujo de trabajo.

Una acción local puede estar en un directorio del repositorio, como `.github/actions/create-label`. Quien llama a la acción hace referencia a esa ruta con `uses: ./.github/actions/create-label` después de extraer el repositorio. La carpeta debe contener sus metadatos y los archivos que necesita su implementación. Si no se realiza la extracción o la ruta es incorrecta, GitHub no puede cargar la acción local. Una acción remota se invoca mediante su repositorio y referencia. La versión publicada necesita los mismos metadatos y archivos de ejecución en la referencia seleccionada.

Use un README para explicar el propósito, las entradas, las salidas, las variables de entorno, los secretos y un ejemplo de invocación. No reemplaza los metadatos legibles por máquina. Mantenga el ejemplo alineado con el contrato real.

### La reutilización debe conservar un comportamiento predecible

Evite las suposiciones ocultas sobre el directorio de trabajo de quien llama a la acción, las herramientas, el sistema operativo o la estructura del repositorio. Documente las suposiciones o detecte las condiciones pertinentes. Defina si las rutas de entrada son relativas al espacio de trabajo o a la carpeta de la acción, y valide los valores restringidos.

Asigne a las salidas nombres que describan el resultado, no su variable interna. La interfaz debe seguir siendo válida tras una refactorización de JavaScript a una implementación compuesta si quienes llaman a la acción no dependen de detalles de implementación. A la inversa, no afirme que hay compatibilidad si la nueva implementación cambia el comportamiento predeterminado, la interpretación de las entradas o el significado de las salidas. Revise los cambios de versión teniendo en cuenta las llamadas existentes.

## Cómo funciona en la práctica

El equipo de plataforma crea `.github/actions/build-label` como una acción compuesta local porque el trabajo consta de dos pasos de shell que ya están disponibles en el ejecutor. Quien llama a la acción extrae el código fuente, invoca la acción y lee una salida en un paso posterior. El directorio de la acción incluye `action.yml`, un README y cualquier archivo de script al que hagan referencia sus pasos. Cada comando de ejecución especifica un shell, y las rutas de los scripts se resuelven desde el directorio de la acción o desde una ruta explícita a esta.

Un contrato de metadatos simplificado es el siguiente:

```yaml
name: Build label
description: Create a short label from a release name
inputs:
  release-name:
    description: Release name to normalize
    required: true
outputs:
  short-label:
    description: Normalized label for later steps
    value: ${{ steps.normalize.outputs.label }}
runs:
  using: composite
  steps:
    - id: normalize
      shell: bash
      env:
        RELEASE_NAME: ${{ inputs.release-name }}
      run: echo "label=${RELEASE_NAME}" >> "$GITHUB_OUTPUT"
```

Este ejemplo muestra la asignación. Una acción de producción también validaría la entrada y codificaría los valores de salida de forma segura para el formato que se escribe en `GITHUB_OUTPUT`. Pasar valores mediante una variable de entorno evita colocar una expresión directamente en el código fuente del shell. El flujo de trabajo invoca la acción con `uses: ./.github/actions/build-label`, asigna un ID como `label` y pasa `release-name` bajo `with`. Un paso posterior lee `steps.label.outputs.short-label`.

Antes de reemplazar las copias, el equipo estandariza los identificadores y actualiza conjuntamente los metadatos, la implementación, el README y las llamadas de ejemplo. Un flujo de trabajo de prueba comprueba un valor válido, un valor mal formado y la salida recibida por un paso posterior.

Si más adelante el equipo convierte la acción compuesta en JavaScript, los nombres públicos de entrada y salida `with` pueden conservarse. Los metadatos cambian la sección `runs` para indicar un entorno de ejecución de Node compatible y apuntan `main` a un archivo de entrada empaquetado. El código JavaScript lee la entrada declarada y escribe su salida mediante el kit de herramientas de Actions o los comandos de flujo de trabajo documentados. El paquete de distribución y los paquetes requeridos deben incluirse en la referencia del repositorio. El README debe indicar cualquier suposición nueva sobre el entorno de ejecución o la plataforma.

| Parte del contrato | Metadatos o ubicación | Interacción de quien llama a la acción |
|---|---|---|
| Nombre visible y descripción | `name`, `description` | Identifica la acción en los registros del trabajo |
| Entrada | `inputs.<id>` | Se pasa con el mapa `with` del paso |
| Salida | `outputs.<id>` y la implementación | Se lee mediante el ID del paso de la acción |
| Tipo de implementación | `runs.using` | Determina el modelo de ejecución de la acción |
| Archivo de entrada JavaScript | `runs.main` | Debe existir en la referencia de acción seleccionada |
| Pasos compuestos | `runs.steps` | Se ejecutan como un solo paso en un trabajo |
| Orientación para las personas | `README.md` | Explica el uso, el comportamiento y las suposiciones |

:::predict Evidencia: seis repositorios llaman a la misma action de etiquetas de build, pero una copia usa un ID de entrada distinto y otra dirige `runs.main` a un archivo que no existe en el ref de release seleccionado. ¿Qué debe corregirse antes de migrar a los llamadores?
Respuesta: estandariza los IDs públicos de entrada y salida, asegúrate de que el archivo de entrada de metadatos y los archivos de runtime empaquetados existan en el ref seleccionado, y actualiza el README y los llamadores para que usen el mismo contrato.
:::

:::warning Errores comunes
- **Tratar `action.yml` como si fuera un flujo de trabajo.** Un flujo de trabajo define trabajos y desencadenadores. Los metadatos de la acción definen las entradas, las salidas y su implementación.
- **Apuntar los metadatos a código fuente que no se distribuye.** Confirme que el archivo de entrada exacto exista en la referencia seleccionada, incluidos los paquetes generados.
- **Suponer que las entradas compuestas se convierten automáticamente en variables de entorno.** Léalas mediante el contexto `inputs` o asígnelas explícitamente a `env` para un paso.
- **Declarar una salida sin establecerla.** Verifique que la implementación escriba la salida y que quien llama a la acción use el ID correspondiente.
- **Marcar todas las entradas como obligatorias sin validarlas.** Los metadatos comunican la intención, mientras que el código debe mostrar un error útil cuando falten datos necesarios.
- **Documentar una interfaz distinta en el README.** Mantenga los ejemplos sincronizados con los ID y los valores predeterminados de los metadatos.
:::

:::exam-lens Enfoque del examen
- Identifique el nombre de archivo obligatorio de los metadatos y el propósito de `name`, `description`, `inputs`, `outputs` y `runs`.
- Relacione los metadatos de JavaScript con su entorno de ejecución y archivo de entrada `main`.
- Distinga la estructura de metadatos de las acciones compuestas de la de una acción JavaScript.
- Siga un identificador de entrada o salida desde una llamada del flujo de trabajo hasta la implementación.
- Elija una estructura de directorios y de empaquetado adecuada para una acción local o publicada.
:::

## Resumen

- `action.yml` es el contrato de metadatos de una acción personalizada, no la definición de un flujo de trabajo.
- La declaración `runs` identifica el tipo de implementación y los archivos de ejecución necesarios.
- Los ID de entrada y salida, el código de implementación y las referencias de quien llama a la acción deben coincidir.
- Las acciones compuestas usan su contexto `inputs` y asignan las salidas compuestas a partir de las salidas de los pasos.
- Incluya los archivos indicados por los metadatos en la referencia exacta de la acción que usan quienes la llaman.
- Mantenga los ejemplos del README alineados con el contrato legible por máquina.
