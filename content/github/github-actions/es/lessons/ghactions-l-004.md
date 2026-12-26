---
id: ghactions-l-004
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-4
lang: es
title: Comandos de flujo de trabajo y alcance del entorno
summary: Pase valores calculados de forma segura entre pasos y trabajos mediante archivos de entorno, salidas y artefactos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions
  checked: '2026-12-13'
  expect:
  - GITHUB_ENV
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
Una empresa de logística tiene un flujo de trabajo que compila una imagen de contenedor y ejecuta una prueba de integración. La prueba descubre la etiqueta de la imagen a partir de la confirmación actual, pero el siguiente paso imprime un valor vacío. Un segundo paso del flujo de trabajo necesita un fragmento generado de notas de la versión. El administrador debe distinguir una variable de shell local al paso de un valor que se pasa intencionalmente a tareas posteriores, y decidir si el valor corresponde a un solo trabajo o a varios trabajos.
:::

## Lo que necesita saber

### Alcances del entorno

GitHub Actions admite asignaciones de `env` de flujo de trabajo, trabajo y paso. Una variable de nivel de flujo de trabajo está disponible en todo el flujo de trabajo, una variable de nivel de trabajo se aplica a ese trabajo y una variable de nivel de paso se aplica solo mientras se ejecuta ese paso. Cuando los nombres se superponen, prevalece el alcance aplicable más específico. Esto permite que un trabajo reemplace un valor predeterminado general y que un paso limite aún más un valor.

El contexto `env` permite que las expresiones lean variables personalizadas en los campos admitidos del flujo de trabajo. Cuando un paso se ejecuta en un ejecutor, su shell usa la sintaxis de entorno de la plataforma: `$NAME` en Bash y `$env:NAME` en PowerShell. Estos son entornos de evaluación separados. No se puede usar una variable del ejecutor en un `if` de nivel de trabajo porque el ejecutor aún no se ha iniciado cuando GitHub decide si debe enviar ese trabajo. Cuando la orquestación necesita un valor, use un contexto disponible para la condición, como `vars` o una salida del trabajo.

No todas las variables de entorno predeterminadas proporcionadas por GitHub están disponibles mediante el contexto `env` porque no se definen con la clave `env` del flujo de trabajo. El contexto `github` expone metadatos del evento y del repositorio para usarlos en expresiones. En los comandos de shell, muchas variables predeterminadas están disponibles directamente en el entorno del ejecutor. Elija la interfaz documentada para el campo que va a completar en lugar de suponer que los contextos y las variables de proceso son intercambiables.

### Comandos de flujo de trabajo y archivos de entorno

Los comandos de flujo de trabajo permiten que una acción en ejecución o un paso de shell comunique instrucciones al ejecutor. GitHub usa archivos de entorno para varias de estas operaciones. Al escribir un nombre y un valor en la ruta indicada por `GITHUB_ENV`, esa variable de entorno queda disponible para los pasos posteriores del mismo trabajo. El paso que escribe la entrada no recibe el nuevo valor mediante este mecanismo; si necesita el valor de inmediato, debe usar su variable de shell actual.

Un paso productor típico en Bash podría añadir una línea al archivo cuyo nombre indica `GITHUB_ENV`, y luego un paso posterior leería el valor exportado. El ejecutor proporciona la ruta del archivo. No codifique de forma fija una ruta temporal supuesta del ejecutor. Del mismo modo, use la sintaxis apropiada de PowerShell cuando el flujo de trabajo se ejecute en Windows. El mecanismo está diseñado para los pasos posteriores del trabajo, no para transportar valores entre trabajos.

Las salidas tienen otro propósito. Un paso con un `id` puede establecer una salida, y un trabajo puede exponer una salida derivada de ese paso. Luego, un trabajo posterior puede acceder a ella mediante el contexto `needs`, siempre que declare el productor en `needs`. Las salidas son adecuadas para valores pequeños, como una etiqueta de imagen calculada o un destino de implementación. Para un archivo, directorio o informe de prueba grande, use artefactos. Estos mecanismos comunican distintos tipos de datos y no deben confundirse.

### El alcance también es un límite de seguridad

Una variable de entorno no es secreta automáticamente. Un valor incluido en una asignación simple de `env` puede aparecer en los registros si un comando lo imprime. Guarde las credenciales en GitHub Secrets y expóngalas solo al paso o trabajo que las necesite. Evite pasar un secreto mediante una salida o escribirlo en un artefacto. Limite el alcance de los valores sensibles de corta duración y evite los comandos de depuración que muestran todo el entorno.

La interpolación de expresiones y la de shell también tienen distintos límites de confianza. Si se inserta una entrada no confiable directamente en un script `run`, podría convertirse en sintaxis de shell. Es preferible pasar los valores mediante una variable de entorno y entrecomillarlos de forma segura en el script. Un comando de flujo de trabajo que escribe contenido dinámico en un archivo de entorno también debe tener en cuenta los delimitadores y los saltos de línea; un valor multilínea requiere el formato de delimitador documentado y un delimitador que no pueda aparecer en el valor.

## Cómo funciona en la práctica

El generador de imágenes calcula una etiqueta a partir del SHA de la confirmación. Una variable de shell está disponible dentro del paso actual, pero un proceso de paso independiente no puede heredarlo solo porque ambos pasos estén en el mismo trabajo. El generador escribe el valor en `GITHUB_ENV` y el paso siguiente lo recibe. Si un trabajo posterior necesita la etiqueta, defina una salida de paso y luego una salida de trabajo.

```yaml
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - name: Calculate image tag
        run: |
          image_tag="${GITHUB_SHA::12}"
          echo "IMAGE_TAG=$image_tag" >> "$GITHUB_ENV"

      - name: Run integration test
        env:
          REGISTRY: ghcr.io/example
        run: ./scripts/test-image.sh "$REGISTRY:$IMAGE_TAG"
```

Aquí, la etiqueta queda disponible para el segundo paso, no de forma retroactiva para el primero. `GITHUB_SHA` es una variable proporcionada por el ejecutor, y el script usa la sintaxis de Bash porque el ejemplo se ejecuta en Ubuntu. Si el flujo de trabajo usa PowerShell, su sintaxis de entorno es distinta. Limite los valores generados a los consumidores que los necesitan en lugar de elevar cada valor temporal al alcance del flujo de trabajo.

Para usar el valor entre trabajos, el diseño cambia. El paso productor necesita un `id`; escribe una salida mediante el mecanismo documentado para las salidas. El trabajo asigna la salida de ese paso a una salida de trabajo con nombre. Un trabajo dependiente puede leerla con `needs.build.outputs.image_tag`. Esto transfiere metadatos. Si el consumidor debe inspeccionar el propio archivo de imagen, publique o envíe la imagen a un registro, o transfiera el archivo pertinente como artefacto.

Antes de combinar los cambios, valide la ruta del valor de principio a fin. Identifique quién lo crea, qué proceso es su propietario, cuál es su alcance y si es un valor escalar o un archivo. Luego, inspeccione la sintaxis exacta del shell del ejecutor. Un eco correcto no demuestra que el siguiente trabajo pueda acceder al valor, y es posible que un valor presente en el contexto de expresiones de Actions no sea una variable de shell a menos que se asigne explícitamente.

### Cómo elegir un método de comunicación

| Necesidad | Mecanismo | Alcance |
|---|---|---|
| Configuración estática | Asignación `env` | Flujo de trabajo, trabajo o paso según su ubicación |
| Valor calculado para pasos posteriores | `GITHUB_ENV` | Pasos posteriores del mismo trabajo |
| Valor pequeño de un trabajo a otro | Salida de paso asignada a una salida de trabajo | Trabajos dependientes mediante `needs` |
| Archivo o directorio entre trabajos | Carga y descarga de artefactos | Trabajos que lo transfieren explícitamente |

### Seguir un valor del productor al consumidor

Cuando un valor aparece vacío, primero identifica dónde se crea y qué proceso lo necesita. Una variable Bash como `image_tag` pertenece al proceso de shell que la calculó. Un step posterior es otro proceso, así que la variable no se hereda automáticamente solo porque los steps compartan un job. Escribir el valor en el archivo `GITHUB_ENV` proporcionado por runner lo pone a disposición de los siguientes steps de ese job. El step que lo escribe puede seguir usando su variable actual, pero no debe esperar que la entrada del archivo environment cambie retroactivamente su propio environment.

Un job posterior es otro límite. Usa un output identificado del step y asígnalo a un output de job cuando el consumidor necesite un valor pequeño, como una etiqueta. Declara al productor en `needs` del consumidor para que el orden y el acceso sean explícitos. Si el consumidor necesita bytes de imagen, un informe u otro archivo, transfiere ese artifact o usa un registro de imágenes. Un output escalar es metadato, no un medio para transportar archivos.

Revisa a la vez la confianza y la sensibilidad del valor. Una etiqueta derivada del commit es un dato, pero si procede de un evento o una entrada dispatch, pásala por una variable de environment asignada y entrecomilla su expansión en el código de shell en lugar de interpolarla en el texto del script. No escribas credenciales en `GITHUB_ENV`, outputs de job ni artifacts. Registra productor, consumidor, ámbito y tipo para que otra persona mantenedora pueda diagnosticar un valor vacío sin volcar el environment del runner.

:::predict Evidencia: el primer step de Ubuntu calcula `image_tag` a partir de `GITHUB_SHA` y lo añade a `GITHUB_ENV`; un step posterior del mismo job lo lee, pero otro job también necesita la etiqueta. ¿Qué transporte se requiere en cada límite?
Respuesta: `GITHUB_ENV` pone el valor a disposición de los steps posteriores del mismo job; para el job separado, expón un output de step como output de job y declara al productor en `needs`.
:::

```oca-lab
{
  "id": "ghactions-l-004-value-scope",
  "type": "branch",
  "title": "Transferir de forma segura una etiqueta de imagen calculada",
  "prompt": "Usa la evidencia sintética del productor y el consumidor. Elige un mecanismo que coincida con el tipo y el ámbito del valor.",
  "start": "steps",
  "nodes": {
    "steps": {
      "prompt": "Un step Bash calcula `image_tag` y lo escribe en `GITHUB_ENV`; el siguiente step del mismo job lo ve. Otro job también necesita la etiqueta. ¿Cuál es el diseño correcto entre jobs?",
      "choices": [
        {
          "label": "Asigna un output identificado del step a un output de job y declara al productor en `needs` del job consumidor.",
          "verdict": "best",
          "outcome": "El valor escalar pequeño cruza el límite del job mediante metadatos declarados.",
          "explain": "`GITHUB_ENV` llega a los steps posteriores del mismo job, no a otro job.",
          "next": "type"
        },
        {
          "label": "Supón que el environment del runner se comparte entre todos los jobs del workflow.",
          "verdict": "avoid",
          "outcome": "El job separado no puede depender del proceso runner del productor.",
          "explain": "Los jobs usan contextos de ejecución de runner separados."
        }
      ]
    },
    "type": {
      "prompt": "Otro consumidor ahora necesita los bytes del archivo de imagen, no solo el texto de la etiqueta. ¿Qué mecanismo debe transportar ese valor?",
      "choices": [
        {
          "label": "Pon los bytes del archivo en un output de job y trátalo como la etiqueta.",
          "verdict": "avoid",
          "outcome": "Se usa un output de metadatos para un tipo de dato incorrecto.",
          "explain": "Usa artifacts o un registro cuando un job posterior necesite contenido de archivo."
        },
        {
          "label": "Publica o transfiere la imagen mediante un registro o mecanismo de artifacts y haz que el consumidor la recupere de forma explícita.",
          "verdict": "best",
          "outcome": "El contenido del archivo se transfiere mediante un mecanismo previsto para artifacts.",
          "explain": "Los outputs de job sirven para valores pequeños, no para transportar archivos o directorios."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Esperar que una asignación de shell persista entre pasos.** Cada paso se ejecuta en su propio proceso. Escriba el valor en `GITHUB_ENV` para los pasos posteriores de ese trabajo.
- **Esperar que `GITHUB_ENV` cruce los límites entre trabajos.** No lo hace. Publique una salida de trabajo para un valor pequeño o un artefacto para archivos.
- **Usar `$NAME` en PowerShell.** PowerShell lee las variables de entorno con `$env:NAME`; use la sintaxis correspondiente al shell del ejecutor.
- **Usar variables del ejecutor en expresiones de orquestación.** Una condición de trabajo se evalúa antes de que se inicie el ejecutor. Use un contexto admitido o una salida de trabajo.
- **Tratar una variable de entorno simple como almacenamiento protegido de secretos.** Use el contexto Secrets para las credenciales y limite los lugares donde se exponen.
:::

:::exam-lens Enfoque del examen
- Compare los alcances de entorno del flujo de trabajo, el trabajo y el paso, así como su precedencia.
- Explique por qué un valor escrito mediante `GITHUB_ENV` aparece solo en los pasos posteriores de ese trabajo.
- Elija salidas de paso y de trabajo para valores pequeños que deban pasar entre trabajos.
- Distinga las salidas de los artefactos cuando los datos sean un archivo.
- Reconozca el límite entre la evaluación de expresiones de GitHub y la expansión de shell.
:::

## Resumen

- El alcance de `env` depende de dónde aparezca la asignación; los valores de alcance más limitado tienen precedencia.
- Las variables del shell del ejecutor y los contextos de Actions se evalúan en etapas distintas.
- `GITHUB_ENV` pasa valores a los pasos posteriores de un trabajo.
- Las salidas transportan valores pequeños a través de dependencias de trabajo declaradas; los artefactos transportan archivos.
- Las credenciales deben guardarse como secretos y exponerse solo a las tareas que las necesiten.
