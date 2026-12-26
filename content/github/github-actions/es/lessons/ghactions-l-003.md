---
id: ghactions-l-003
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-3
lang: es
title: Dependencias entre trabajos y rutas condicionales del flujo de trabajo
summary: Modele las dependencias y condiciones de los trabajos para que las comprobaciones obligatorias controlen las versiones y los diagnósticos
  gestionen los fallos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.needs
  - if conditional
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/contexts
  title: Contexts reference
  checked: '2026-12-13'
  expect:
  - Contains the outputs of all jobs that are defined as a dependency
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
Una empresa de programación de citas médicas publica una aplicación web desde un monorepositorio. Su flujo de trabajo actual ejecuta pruebas unitarias, empaqueta la aplicación e implementa una versión preliminar para cada solicitud de incorporación de cambios. Un fallo de empaquetado no detiene la implementación porque los trabajos no tienen una relación de dependencia. El responsable de versiones necesita que las pruebas controlen el empaquetado y que el empaquetado controle la implementación de la versión preliminar, sin dejar de ejecutar un trabajo de diagnóstico después de los fallos.
:::

## Lo que necesita saber

### Los trabajos y los pasos tienen funciones distintas

Un flujo de trabajo contiene trabajos, y cada trabajo contiene pasos ordenados. Un paso puede ejecutar un comando de shell o invocar una acción. Los pasos de un mismo trabajo comparten el espacio de trabajo del ejecutor, pero cada paso se ejecuta en su propio proceso. Ese límite entre procesos es importante: cambiar una variable de shell en un paso no la convierte en una variable de entorno para el siguiente. Use un archivo de entorno o una salida explícita si un paso posterior necesita un valor calculado.

Los trabajos son unidades independientes que se programan en ejecutores. Pueden ejecutarse simultáneamente, salvo que el flujo de trabajo declare dependencias. `jobs.<job_id>.needs` nombra los trabajos prerrequisito. Normalmente, un trabajo dependiente espera hasta que sus prerrequisitos se completen correctamente. Un grafo de dependencias puede expresar una secuencia de publicación sin hacer que las comprobaciones no relacionadas tengan que esperar. Si `package` necesita `test` y `deploy` necesita `package`, el orden está claro. Un trabajo de análisis estático independiente de esos trabajos puede ejecutarse al mismo tiempo.

El contexto `needs` expone los resultados y las salidas de los trabajos prerrequisito. Un trabajo puede leer una salida con nombre solo si el trabajo que la produce la declara como salida. Una dependencia entre trabajos no copia archivos entre ejecutores. Si un trabajo crea un paquete y otro necesita sus bytes, use la gestión de artefactos; una dependencia solo establece el orden y proporciona metadatos del trabajo.

### Las condiciones seleccionan el trabajo

La clave `if` evalúa una expresión para decidir si debe ejecutarse un trabajo o un paso. GitHub evalúa la condición antes de enviar esa unidad al ejecutor. Una condición puede hacer referencia a contextos como `github`, `needs` o `vars`, según la disponibilidad del contexto documentada para esa clave. Las variables de entorno de shell existen en el ejecutor y no están disponibles automáticamente mientras GitHub decide si debe enviar un trabajo.

Un trabajo omitido informa un resultado de omisión. Esto puede afectar a los trabajos posteriores porque las dependencias normalmente requieren que la ejecución se complete correctamente. Las funciones de estado `success()`, `failure()`, `cancelled()` y `always()` permiten que un flujo de trabajo exprese comportamientos en función del trabajo previo. No son intercambiables. Una acción de diagnóstico o limpieza que deba ejecutarse después de que falle una dependencia necesita una condición que permita ese resultado, a menudo con `always()` más una condición específica. Use `always()` con cuidado para el trabajo que realmente deba ejecutarse incluso si las tareas anteriores fallaron o se cancelaron. Una implementación no debe usarlo para eludir una puerta de control de pruebas fallidas.

En las condiciones de `if`, el envoltorio `${{ }}` es opcional en la posición condicional documentada. En la mayoría de los demás campos del flujo de trabajo, las expresiones usan el envoltorio. Mantenga explícita la sintaxis de las expresiones cuando ayude a los revisores a distinguir la evaluación de expresiones del texto YAML literal. Actions evalúa una condición como `if: github.ref == 'refs/heads/main'`, no Bash. Escribir `if: $BRANCH == main` no invoca la evaluación del shell.

### La política de fallos debe reflejarse en el grafo

Un flujo de trabajo debe hacer visible su política de fallos. `continue-on-error` en un paso o trabajo permite que la ejecución continúe a pesar de un fallo, pero cambia la semántica del resultado. `strategy.fail-fast` afecta a los trabajos de matriz, no a una cadena ordinaria de trabajos. Un grafo de publicación sólido hace explícitas las puertas de control obligatorias y limita los fallos tolerados al trabajo realmente opcional, como un informe de compatibilidad que no bloquea la publicación.

Un trabajo que necesita varios prerrequisitos espera los resultados de las dependencias requeridas. Una condición puede anular el comportamiento predeterminado de éxito, por lo que la expresión debe revisarse junto con `needs`. Si un trabajo usa `always()` sin comprobar los resultados de los trabajos anteriores, podría publicar pese a que haya fallado una compilación. En cambio, se puede configurar un trabajo de auditoría para que capture registros después de un fallo, mientras la implementación sigue bloqueada.

## Cómo funciona en la práctica

El responsable de versiones define las pruebas, el empaquetado, la versión preliminar y los diagnósticos. Los vínculos `needs` codifican el orden requerido. Se permite que el trabajo de diagnóstico se ejecute después de que finalice el trabajo de pruebas, independientemente de su resultado. La versión preliminar no tiene tal anulación, por lo que un paquete fallido la bloquea.

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/test.sh

  package:
    needs: test
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/package.sh

  preview:
    needs: package
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/deploy-preview.sh

  diagnostics:
    needs: test
    if: ${{ always() }}
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/collect-diagnostics.sh
```

Este ejemplo sencillo demuestra el orden, pero no transfiere un paquete de `package` a `preview`. Si los comandos se ejecutan en distintos ejecutores hospedados, el trabajo de empaquetado debe cargar un artefacto y el trabajo de versión preliminar debe descargarlo. De lo contrario, cada trabajo empieza con su propio sistema de archivos del ejecutor. El equipo también debe decidir si los diagnósticos necesitan una extracción del repositorio, credenciales o solo metadatos de ejecución. Dar al trabajo de diagnóstico secretos de implementación crearía un acceso innecesario.

Durante la revisión, trace tanto las rutas de éxito como las de fallo. Si las pruebas finalizan correctamente, comienza el empaquetado y después la versión preliminar. Si falla una prueba, se omite el empaquetado y la versión preliminar no puede implementarse. El diagnóstico sigue comenzando una vez conocido el resultado de las pruebas. Si un usuario cancela la ejecución, es posible que la política de diagnóstico deba distinguir la cancelación del fallo. La función de estado seleccionada debe ajustarse a esa política, en lugar de actuar como una anulación general.

Una implementación suele necesitar una condición de rama o evento además de las dependencias entre trabajos. Por ejemplo, las ejecuciones de solicitudes de incorporación de cambios pueden compilar versiones preliminares, mientras que solo una rama protegida puede publicar en producción. Mantenga la condición del evento o de la referencia en el límite de implementación. No confíe en un trabajo anterior para impedir una implementación insegura si el propio trabajo de implementación puede invocarse con otro evento.

### Cómo elegir una estructura

| Requisito | Mecanismo del flujo de trabajo | Significado operativo |
|---|---|---|
| Ordenar los trabajos | `needs` | Esperar a los trabajos prerrequisito y examinar sus resultados |
| Seleccionar un trabajo o paso | `if` | Evaluar una expresión antes de la ejecución en el ejecutor |
| Evitar que el análisis opcional bloquee | `continue-on-error` | Registrar el fallo y permitir que continúe el trabajo configurado |
| Conservar archivos entre trabajos | Cargar y descargar artefactos | Mover datos entre entornos aislados de ejecutores |

### Revisar ambos recorridos del grafo de dependencias

Para el workflow de planificación, prepara una tabla breve de ejecuciones antes de cambiar YAML. Registra qué debe ocurrir cuando las pruebas pasan, fallan o se cancela la ejecución. Si todo sale bien, la cadena de dependencias permite empaquetar y después desplegar una vista previa. Si falla una prueba, el comportamiento predeterminado de las dependencias impide el empaquetado y, por tanto, la vista previa. El job de diagnóstico tiene otro propósito y puede ejecutarse cuando se conoce el resultado de las pruebas. Su condición debe ser lo bastante específica para recopilar evidencia sin convertirse en una ruta alternativa de despliegue.

Un job omitido no equivale a uno fallido. Un check obligatorio que se omite porque no coincide un filtro de rutas o una condición puede requerir un tratamiento distinto de un job que se ejecutó y devolvió un error. Revisa las expectativas de protección de rama junto con las condiciones del workflow para que un gate de release omitido no se confunda con una validación correcta. Si un job usa outputs de `needs`, confirma que el productor se ejecutó y declaró el output. Si un job posterior necesita un archivo de paquete, pásalo mediante un artifact en vez de asumir que el grafo de dependencias copió el espacio de trabajo del runner.

Después de un cambio, revisa una ejecución correcta y otra de fallo controlado en un contexto no productivo. Confirma que el diagnóstico se ejecuta según lo previsto, la vista previa sigue bloqueada si el job de empaquetado no tiene éxito y ninguna condición destinada solo a informar permite llegar a un job con secrets. Revisar estos recorridos es más preciso que probar solo una build correcta.

:::predict Evidencia: `preview` necesita `package`, `package` necesita `test` y `diagnostics` necesita `test` con `if: ${{ always() }}`. Si `test` falla, ¿qué jobs deben continuar?
Respuesta: `package` y `preview` siguen bloqueados por el prerrequisito fallido, mientras que `diagnostics` puede ejecutarse después del resultado de las pruebas para recopilar evidencia; no se debe añadir `always()` al despliegue.
:::

:::warning Errores habituales
- **Suponer que los trabajos se ejecutan secuencialmente porque el YAML los enumera en orden.** Añada `needs` para cada dependencia requerida; el orden de declaración por sí solo no establece un grafo de trabajos.
- **Suponer que `needs` conserva un directorio de compilación.** Los trabajos pueden usar distintos ejecutores. Transfiera los archivos como artefactos o vuelva a compilarlos deliberadamente.
- **Usar `always()` en la implementación.** Esto puede permitir que el trabajo posterior continúe después de que falle un prerrequisito. Limítelo a los diagnósticos o la limpieza y proteja la implementación con puertas de control satisfactorias.
- **Incluir sintaxis de shell en una condición de Actions.** Actions evalúa las condiciones antes de enviar el trabajo al ejecutor. Use el contexto y los operadores de expresión correctos.
- **Establecer `continue-on-error` en una puerta de control obligatoria.** Esto cambia si un fallo bloquea el trabajo posterior. Mantenga bloqueantes las comprobaciones obligatorias y documente las opcionales.
:::

:::exam-lens Enfoque del examen
- Lea un flujo de trabajo como un grafo de trabajos, no como un script de arriba abajo.
- Identifique la función de `needs` y los metadatos disponibles mediante `needs`.
- Determine si las condiciones `if` se ejecutan durante la orquestación del flujo de trabajo o en el ejecutor.
- Distinga un prerrequisito omitido o fallido de una transferencia de artefactos.
- Seleccione una función de estado que permita los diagnósticos sin eludir una puerta de control de implementación.
:::

## Resumen

- Los pasos se ordenan dentro de los trabajos, mientras que los trabajos necesitan dependencias explícitas para establecer el orden.
- Los trabajos no comparten automáticamente los sistemas de archivos de los ejecutores.
- GitHub Actions evalúa las condiciones antes de ejecutar el trabajo seleccionado.
- Las funciones de estado pueden permitir los diagnósticos después de los fallos; úselas de forma limitada.
- Un grafo de publicación debe facilitar la revisión de las puertas de control obligatorias y las comprobaciones opcionales.
