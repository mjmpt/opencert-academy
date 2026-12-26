---
id: ghactions-l-011
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-11
lang: es
title: Traslade de forma segura los resultados de compilación entre trabajos del flujo de trabajo
summary: Elija outputs para valores pequeños y artefactos para archivos, y luego consuma cada uno a través del límite de trabajo o paso correspondiente.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/tutorials/store-and-share-data
  title: Store and share data with workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Use artifacts to share data between jobs in a workflow
  - Passing data between jobs in a workflow
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands
  title: Workflow commands for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - output values used by other actions
  - GITHUB_OUTPUT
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
Una empresa de software compila una herramienta de línea de comandos en cada solicitud de incorporación de cambios. El trabajo de pruebas calcula una etiqueta de versión y genera un paquete, mientras que un trabajo de publicación posterior necesita ambos. El flujo de trabajo actual intenta leer un archivo directamente desde el ejecutor anterior y falla porque cada trabajo recibe un entorno de ejecución independiente.
:::

## Lo que necesita saber

### Tres límites diferentes

Un paso se ejecuta dentro de un trabajo en un ejecutor. Su proceso puede crear archivos que los pasos posteriores del mismo trabajo pueden ver. Un paso posterior también puede recibir un output pequeño con nombre de un paso anterior, siempre que el productor escriba ese valor en el archivo `GITHUB_OUTPUT` proporcionado por el ejecutor y el flujo de trabajo lo asigne a un output del paso. Los pasos no comparten variables de shell automáticamente. Un proceso de shell nuevo no hereda variables que solo existían en un proceso anterior.

Los trabajos son límites más estrictos. GitHub programa los trabajos de forma independiente, a menudo en máquinas diferentes. Un archivo del espacio de trabajo de un trabajo no está disponible automáticamente en otro. Para una cadena corta, declare un output de paso y expóngalo como output del trabajo. Un trabajo dependiente puede leerlo a través del contexto `needs`. Para archivos como paquetes compilados, informes de pruebas o capturas de pantalla, cargue un artefacto y descárguelo en el trabajo que lo consume. El artefacto se almacena para la ejecución del flujo de trabajo y otro trabajo puede recuperarlo.

Estos mecanismos resuelven formas de datos diferentes. Los outputs son prácticos para metadatos breves: una versión, una decisión booleana o el nombre de una imagen generada. Los artefactos contienen archivos y árboles de directorios. No intente mover un paquete grande mediante una cadena de output. No espere que una descarga de artefacto cree un valor de expresión con nombre sin un paso explícito que lea el archivo y establezca un output.

### Output de paso y output de trabajo

Dentro de un paso, añada una línea `name=value` al archivo cuyo nombre se indica en `GITHUB_OUTPUT`. El ejecutor lee ese archivo después del paso y expone el valor bajo el contexto `outputs` del paso cuando este tiene un `id`. Un paso posterior del mismo trabajo puede hacer referencia a `steps.<id>.outputs.<name>`. Para cruzar el límite entre trabajos, el trabajo productor debe asignar un output de paso bajo `jobs.<job_id>.outputs`. Un trabajo consumidor debe depender del productor mediante `needs` y luego usar `needs.<job_id>.outputs.<name>`.

La dependencia del trabajo hace dos cosas: ordena los trabajos y pone los outputs declarados del productor a disposición del consumidor. No copia archivos. Un output es un valor de cadena. Trátelo como datos, no como código de shell. Si se va a insertar un valor en un comando de shell, póngalo entre comillas y valídelo para ese uso. Nunca coloque credenciales ni otros valores confidenciales en un output de trabajo solo porque la sintaxis lo permita. Los outputs pueden aparecer en los metadatos y registros del flujo de trabajo.

### Artefactos y retención

Los artefactos son archivos cargados asociados a una ejecución del flujo de trabajo. Un trabajo posterior puede descargarlos, incluso después de cambiar de máquina ejecutora. Asigne nombres descriptivos a los artefactos cuando una ejecución contenga varios archivos. Use rutas explícitas para evitar que el paso de carga capture por accidente contenido no relacionado del espacio de trabajo. Descargue en un directorio conocido e inspeccione la estructura resultante antes de usar los archivos. Un patrón glob o un directorio puede conservar una estructura importante para un comando de empaquetado.

Los artefactos son útiles para pasar un producto de compilación a un trabajo de implementación, conservar resultados de diagnóstico y compartir informes de pruebas. No sustituyen a una caché. Un artefacto es un output del flujo de trabajo que un trabajo posterior u otra persona pueden consumir. Una caché acelera el trabajo al reutilizar datos entre ejecuciones cuando coincide una clave. Si una compilación debe publicar exactamente lo que se validó en las pruebas, cargue el paquete probado como artefacto e implemente ese artefacto. Volver a compilar de forma independiente en el trabajo de publicación puede producir un archivo diferente.

La retención de artefactos se puede configurar al cargarlos y también está sujeta a la configuración de retención del repositorio o la organización. Elija una duración que se ajuste a la necesidad operativa y a las políticas. Es posible que los resultados de pruebas de corta duración no necesiten la misma retención que un paquete de publicación. No dé por sentado que un artefacto del flujo de trabajo es un sistema de archivo o que se conserva para siempre. Un recurso de publicación o un repositorio externo de paquetes puede ser más apropiado para la distribución a largo plazo.

### Archivos de entorno

GitHub proporciona rutas de archivos del ejecutor como `GITHUB_OUTPUT` para los outputs de un paso y `GITHUB_ENV` para las variables de entorno que usan los pasos posteriores. Escribir un valor en `GITHUB_ENV` no cambia el entorno del proceso actual. Actualiza el entorno para los pasos posteriores de ese trabajo. Ninguno de estos archivos crea por sí solo un estado compartido entre trabajos. Para comunicar trabajos, asigne un output o transfiera un artefacto.

Para valores multilínea, el formato de archivo de entorno admite una forma con delimitador. El delimitador no debe aparecer en una línea por sí solo dentro del valor. Para datos arbitrarios, escribir un archivo y cargarlo es más seguro que crear un output multilínea frágil. Un valor de una solicitud de incorporación de cambios no confiable no debe tratarse como un comando ni interpolarse directamente en un script.

## Cómo funciona en la práctica

Un flujo de trabajo de publicación puede calcular una versión en un trabajo de preparación y luego compilar un paquete y enviar tanto el paquete como la versión a un trabajo de publicación. Este ejemplo compacto muestra la asignación del output y la transferencia del artefacto. En producción, las referencias a acciones deben seguir la política de fijación de versiones del repositorio.

```yaml
jobs:
  prepare:
    runs-on: ubuntu-latest
    outputs:
      release_label: ${{ steps.label.outputs.release_label }}
    steps:
      - id: label
        run: echo "release_label=2.4.0" >> "$GITHUB_OUTPUT"

  build:
    needs: prepare
    runs-on: ubuntu-latest
    steps:
      - run: mkdir -p dist && printf 'package data\n' > dist/tool.txt
      - uses: actions/upload-artifact@v4
        with:
          name: cli-package
          path: dist/tool.txt

  publish:
    needs: [prepare, build]
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v4
        with:
          name: cli-package
          path: dist
      - name: Show inputs
        run: printf 'Publishing %s from %s\n' '${{ needs.prepare.outputs.release_label }}' 'dist/tool.txt'
```

El trabajo de preparación declara un output y asigna a este el output con nombre del paso. El trabajo de compilación carga un archivo; no es necesario que sea el mismo trabajo que calcula la etiqueta. El trabajo de publicación espera a que terminen ambos trabajos. Recupera el artefacto por su nombre y lee la etiqueta de `needs.prepare.outputs`. Así quedan explícitos el grafo de dependencias y la transferencia de datos. En una publicación real, verifique el artefacto y la etiqueta con respecto a la política de publicación antes de publicar.

Para datos que deban permanecer dentro de un mismo trabajo, un output suele ser más sencillo que crear y cargar un artefacto. Por ejemplo, un paso de pruebas podría calcular una cadena booleana y un paso posterior podría ejecutar condicionalmente la carga de un informe. El productor necesita un `id` para que el paso posterior pueda hacer referencia a su output. Si el valor se genera a partir de una entrada controlada por el usuario, valídelo antes de usarlo como ruta, opción o argumento de comando.

| Requisito | Mecanismo | Ámbito y contenido habitual |
|---|---|---|
| Pasar una cadena de versión entre trabajos | Output de trabajo | Metadatos pequeños expuestos mediante `needs` |
| Pasar un archivo comprimido compilado a la implementación | Artefacto | Archivos asociados a la ejecución del flujo de trabajo |
| Poner una variable a disposición de pasos posteriores | `GITHUB_ENV` | Entorno local del trabajo para los pasos posteriores |
| Reutilizar dependencias entre ejecuciones distintas | Caché | Datos de rendimiento seleccionados mediante una clave de caché |

:::predict Evidencia: el step `label` escribe `release_label=2.4.0` en `GITHUB_OUTPUT`, el job `prepare` asigna `steps.label.outputs.release_label` y `publish` declara `needs: [prepare, build]`. ¿Qué transporta la etiqueta y qué transporta el archivo del paquete?
Respuesta: el output de job declarado transporta la etiqueta pequeña mediante `needs.prepare.outputs.release_label`. El artifact cargado transporta el archivo del paquete y el job consumidor debe descargarlo.
:::

```oca-lab
{
  "id": "ghactions-l-011-boundary-transfer",
  "type": "branch",
  "title": "Elegir el transporte para cada límite del workflow",
  "prompt": "Una pipeline de build sintética debe entregar una etiqueta y un paquete probado a un job posterior. Asocia cada tipo de dato con un mecanismo explícito.",
  "trademark": "Ejercicio ilustrativo de GitHub Actions con evidencia sintética de un equipo.",
  "start": "label",
  "nodes": {
    "label": {
      "prompt": "El step `prepare` tiene `id: label` y escribe `release_label=2.4.0` en `GITHUB_OUTPUT`. El job `publish` necesita esta cadena. ¿Qué debe declarar el workflow?",
      "choices": [
        {
          "label": "Lee `steps.label.outputs.release_label` directamente desde el job publish.",
          "verdict": "avoid",
          "outcome": "El consumidor referencia un context de step que pertenece a otro job.",
          "explain": "El acceso entre jobs usa un output de job asignado mediante el context `needs`."
        },
        {
          "label": "Asigna el output del step como output del job `prepare` y enumera `prepare` en el `needs` del consumidor.",
          "verdict": "best",
          "outcome": "El valor corto queda expuesto explícitamente al cruzar el límite del job.",
          "explain": "El output de un step pertenece a su job hasta que el job productor lo asigna para un consumidor dependiente.",
          "next": "package"
        }
      ]
    },
    "package": {
      "prompt": "El job build también produce `dist/cli.tar.gz`, que el job publish debe desplegar. ¿Qué transferencia corresponde al contenido del archivo?",
      "choices": [
        {
          "label": "Carga el paquete seleccionado como artifact y después descarga ese artifact con nombre en el job publish.",
          "verdict": "best",
          "outcome": "El archivo exacto producido por la ejecución se transfiere a su consumidor.",
          "explain": "Los artifacts llevan archivos entre jobs; los outputs de job llevan valores de texto pequeños."
        },
        {
          "label": "Escribe los bytes del archivo como output de job e interpólalos en el comando de publicación.",
          "verdict": "avoid",
          "outcome": "Se fuerza un archivo en un canal de metadatos que no está diseñado para transportar su contenido.",
          "explain": "Usa un artifact para el paquete y reserva los outputs para valores como una etiqueta de versión."
        }
      ]
    }
  }
}
```

:::warning Errores habituales
- **Suponer que el siguiente trabajo hereda el espacio de trabajo.** Los trabajos pueden ejecutarse en máquinas distintas. Cargue y descargue archivos al cruzar ese límite.
- **Escribir en `GITHUB_OUTPUT` sin un ID de paso.** El ejecutor registra los valores de output, pero el flujo de trabajo no tiene un nombre de paso práctico para hacer referencia a ellos.
- **Declarar un output de paso, pero no un output de trabajo.** Un trabajo posterior no puede usar el contexto de paso de otro trabajo. Asígnelo en el trabajo productor y declare la dependencia.
- **Usar un output para un archivo binario.** Los outputs contienen cadenas. Cargue el paquete como artefacto y pase solo su nombre o los metadatos relacionados como output.
- **Tratar `GITHUB_ENV` como almacenamiento entre trabajos.** Afecta a los pasos posteriores de su trabajo. Un trabajo dependiente necesita una transferencia explícita de output o artefacto.
- **Cargar un directorio amplio sin comprobar su contenido.** Los directorios de compilación pueden contener archivos temporales o confidenciales. Seleccione las rutas deseadas y defina la retención de forma deliberada.
:::

:::exam-lens Enfoque del examen
- Elija un output de trabajo para un valor pequeño que necesite otro trabajo dependiente.
- Elija un artefacto cuando un flujo de trabajo deba transferir uno o más archivos entre trabajos.
- Siga el output del paso productor a través de la asignación del output de trabajo hasta `needs`.
- Distinga el comportamiento de los archivos de entorno del almacenamiento de artefactos y el almacenamiento en caché.
:::

## Resumen

- Los pasos comparten el ejecutor de un trabajo, pero los trabajos separados deben tratarse como espacios de trabajo distintos.
- `GITHUB_OUTPUT` registra un output de paso, y los outputs de trabajo exponen valores seleccionados a los trabajos dependientes.
- Los artefactos transportan archivos entre trabajos y permanecen asociados a una ejecución del flujo de trabajo durante el período de retención configurado.
- `GITHUB_ENV` actualiza los pasos posteriores del mismo trabajo, no otros trabajos.
- Especifique las rutas de transferencia, los nombres de artefactos, la confidencialidad de los datos y la retención.
