---
exam: github-actions
lang: es
id: ghactions-l-004
title: Comandos de flujo de trabajo y alcance del entorno
summary: Pase valores calculados de forma segura entre pasos y trabajos mediante archivos de entorno, salidas y artefactos.
---

## Escenario

Una empresa de logística tiene un flujo de trabajo que compila una imagen de contenedor y ejecuta una prueba de integración. La prueba descubre la etiqueta de la imagen a partir de la confirmación actual, pero el siguiente paso imprime un valor vacío. Un segundo paso del flujo de trabajo necesita un fragmento generado de notas de la versión. El administrador debe distinguir una variable de shell local al paso de un valor que se pasa intencionalmente a tareas posteriores, y decidir si el valor corresponde a un solo trabajo o a varios trabajos.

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

## Errores comunes

- **Esperar que una asignación de shell persista entre pasos.** Cada paso se ejecuta en su propio proceso. Escriba el valor en `GITHUB_ENV` para los pasos posteriores de ese trabajo.
- **Esperar que `GITHUB_ENV` cruce los límites entre trabajos.** No lo hace. Publique una salida de trabajo para un valor pequeño o un artefacto para archivos.
- **Usar `$NAME` en PowerShell.** PowerShell lee las variables de entorno con `$env:NAME`; use la sintaxis correspondiente al shell del ejecutor.
- **Usar variables del ejecutor en expresiones de orquestación.** Una condición de trabajo se evalúa antes de que se inicie el ejecutor. Use un contexto admitido o una salida de trabajo.
- **Tratar una variable de entorno simple como almacenamiento protegido de secretos.** Use el contexto Secrets para las credenciales y limite los lugares donde se exponen.

## Enfoque del examen

- Compare los alcances de entorno del flujo de trabajo, el trabajo y el paso, así como su precedencia.
- Explique por qué un valor escrito mediante `GITHUB_ENV` aparece solo en los pasos posteriores de ese trabajo.
- Elija salidas de paso y de trabajo para valores pequeños que deban pasar entre trabajos.
- Distinga las salidas de los artefactos cuando los datos sean un archivo.
- Reconozca el límite entre la evaluación de expresiones de GitHub y la expansión de shell.

## Resumen

- El alcance de `env` depende de dónde aparezca la asignación; los valores de alcance más limitado tienen precedencia.
- Las variables del shell del ejecutor y los contextos de Actions se evalúan en etapas distintas.
- `GITHUB_ENV` pasa valores a los pasos posteriores de un trabajo.
- Las salidas transportan valores pequeños a través de dependencias de trabajo declaradas; los artefactos transportan archivos.
- Las credenciales deben guardarse como secretos y exponerse solo a las tareas que las necesiten.
