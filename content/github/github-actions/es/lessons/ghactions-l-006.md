---
id: ghactions-l-006
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-author-6
lang: es
title: Estrategias de matriz para una cobertura controlada
summary: Amplíe deliberadamente las variantes de los trabajos, ajuste las combinaciones con include y exclude, y controle el comportamiento ante
  fallos y la concurrencia.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/run-job-variations
  title: Running variations of jobs in a workflow (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A matrix strategy lets you use variables in a single job definition
  - use jobs.<job_id>.strategy.matrix.include
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - jobs.<job_id>.strategy.fail-fast
  - jobs.<job_id>.strategy.max-parallel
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
Un equipo de producto de escritorio admite tres sistemas operativos y dos versiones del compilador. Actualmente, su flujo de trabajo duplica seis trabajos casi idénticos. Se añade un séptimo trabajo copiando un bloque, pero el nombre de su artefacto sigue diciendo Linux, por lo que el paquete de lanzamiento sobrescribe silenciosamente la salida equivocada. El equipo quiere una sola definición de trabajo que exprese las combinaciones admitidas, excluya una combinación no admitida, añada una compilación de diagnóstico especial y limite el uso de ejecutores durante una semana de lanzamiento con mucha actividad. También necesitan saber si un fallo debe detener las demás variantes. Una estrategia de matriz lo resuelve de forma compacta, pero solo si el equipo entiende cómo se construyen las combinaciones y qué significan realmente los controles de fallos.
:::

## Lo que necesita saber

### Producto cartesiano e identidad del trabajo

Una estrategia de matriz crea varias ejecuciones de un trabajo a partir de matrices de valores. Con `os: [ubuntu-latest, windows-latest]` y `compiler: [clang, gcc, msvc]`, GitHub crea el producto cartesiano: cada sistema operativo se combina con cada compilador, lo que da seis ejecuciones. Los valores de la matriz están disponibles mediante el contexto `matrix`, por ejemplo, `${{ matrix.os }}`. Úselos para `runs-on`, los datos de configuración, las etiquetas y los nombres de artefactos, de modo que cada trabajo generado describa su propia variante.

Cuente las combinaciones antes de añadir más ejes. Si hay cuatro sistemas operativos, tres versiones del lenguaje y dos versiones de la base de datos, el producto base contiene 24 trabajos. Cada eje adicional multiplica el número de ejecuciones. Una matriz no es un bucle que comparte una máquina entre iteraciones: cada combinación es una ejecución de trabajo independiente con su propia asignación de ejecutor, pasos, registros y resultados. Esto facilita las pruebas independientes, aunque exige tener en cuenta la capacidad y los costos.

### Include amplía sin multiplicar a ciegas

`include` es una lista de objetos que se aplica a las combinaciones de la matriz original. Un objeto include puede añadir metadatos a las combinaciones si no sobrescribe valores existentes de la matriz. Puede añadir valores selectivamente a las combinaciones que coincidan con sus campos no conflictivos. Si un objeto include no se puede añadir a ninguna combinación original sin reemplazar un valor existente, GitHub lo añade como una nueva combinación. Las entradas de include se procesan en orden y, cuando coinciden con una combinación original, las entradas posteriores pueden sobrescribir valores añadidos por las anteriores.

Este comportamiento es importante para las compilaciones especiales. Para añadir una propiedad `experimental: true` a cada combinación, se puede aplicar ampliamente un objeto include que contenga solo esa propiedad nueva. Para añadir un valor de plataforma adicional que entre en conflicto con un valor de eje existente, include puede crear una configuración adicional en vez de reemplazar las combinaciones existentes. Revise la matriz expandida después de los cambios, sobre todo cuando se solapen varias entradas include. Un flujo de trabajo sintácticamente válido puede generar más trabajos de los previstos en el plan de lanzamiento.

### Exclude elimina las combinaciones coincidentes

`exclude` enumera combinaciones de matriz parciales o completas que se deben eliminar del conjunto expandido. Una combinación se excluye cuando coinciden las claves y los valores especificados. Esto resulta útil para combinaciones no admitidas, como un par de sistema operativo y compilador que no puede compilar el producto. A menudo es más claro declarar primero los ejes de prueba relevantes y luego eliminar las combinaciones no admitidas específicas que codificar omisiones condicionales complejas en cada paso.

Una exclusión debe documentar un límite real de compatibilidad o asistencia. El uso excesivo de exclusiones puede ocultar una carencia en la cobertura prevista. Compruebe si una exclusión elimina solo una combinación o varias cuando omite un eje. Revise la lista final de trabajos en la ejecución del flujo de trabajo o valide la lógica de la matriz antes de confiar en ella. Si cambia el conjunto de variantes admitidas, actualice la exclusión junto con la decisión de asistencia para que los futuros responsables del mantenimiento entiendan por qué falta esa combinación.

### Política ante fallos y límite de paralelismo

De forma predeterminada, el comportamiento fail-fast de la matriz cancela los trabajos de matriz pendientes o en curso cuando falla un trabajo que no tiene continue-on-error. Establecer `fail-fast: false` permite que terminen las combinaciones restantes, lo cual resulta útil cuando se necesitan los detalles de los fallos de cada plataforma. Esto no hace que un trabajo fallido tenga éxito ni cambia el resultado de la combinación que falló. Se puede usar `continue-on-error` para designar un trabajo como experimental, de modo que su fallo no provoque la misma respuesta fail-fast, pero utilice ese estado con cuidado: cambia la forma en que se informa el fallo del flujo de trabajo.

`max-parallel` limita cuántos trabajos de matriz se ejecutan al mismo tiempo. No reduce el número total de combinaciones. Si una matriz se expande a 12 trabajos y `max-parallel` es 3, los 12 aún pueden ejecutarse, con un máximo de tres trabajos de matriz en ejecución simultánea. Úselo para evitar agotar un grupo limitado de ejecutores autohospedados o reducir la presión sobre un servicio de pruebas compartido. Un límite bajo puede alargar el flujo de trabajo, así que establézcalo según la capacidad y los plazos del lanzamiento.

### Comparación de los controles

| Configuración | Cambia | No cambia |
|---|---|---|
| `include` | Añade propiedades a configuraciones compatibles o añade configuraciones | Reemplazar automáticamente un valor de eje existente que esté en conflicto |
| `exclude` | Elimina las configuraciones coincidentes | Omitir solo un paso del trabajo y conservar el trabajo de matriz |
| `fail-fast` | Cancela otros trabajos de matriz después de un fallo cuando está habilitado | Reparar la configuración fallida ni hacer que su resultado sea satisfactorio |
| `max-parallel` | Limita los trabajos de matriz simultáneos | Reducir el número total de combinaciones de la matriz |

## Cómo funciona en la práctica

El equipo admite Ubuntu con Clang y GCC, y Windows con MSVC. Una compilación de diagnóstico para macOS resulta útil, pero no publica un artefacto. Ubuntu con MSVC no está admitido. Quieren información completa sobre los fallos de todas las plataformas obligatorias y no más de tres trabajos simultáneos. La matriz expresa los ejes base, elimina la combinación no admitida y luego añade una configuración de diagnóstico. El paso usa los valores de la matriz para seleccionar las herramientas y asignar nombres a los artefactos.

```yaml
jobs:
  build:
    runs-on: ${{ matrix.os }}
    strategy:
      fail-fast: false
      max-parallel: 3
      matrix:
        os: [ubuntu-latest, windows-latest]
        compiler: [clang, gcc, msvc]
        exclude:
          - os: ubuntu-latest
            compiler: msvc
          - os: windows-latest
            compiler: clang
          - os: windows-latest
            compiler: gcc
        include:
          - os: macos-latest
            compiler: clang
            diagnostic: true
    steps:
      - uses: actions/checkout@v4
      - name: Build
        run: ./scripts/build.sh "${{ matrix.compiler }}"
      - name: Name output
        run: echo "artifact=${{ matrix.os }}-${{ matrix.compiler }}" >> "$GITHUB_OUTPUT"
```

Antes de fusionar, enumere las combinaciones previstas: dos compilaciones obligatorias para Linux, una compilación obligatoria para Windows y una compilación de diagnóstico para macOS. El objeto include tiene un valor de SO nuevo que no se puede combinar con ningún par original de SO y compilador sin sobrescribir `os`, así que añade una configuración independiente. Las tres exclusiones conservan los pares obligatorios y eliminan los no admitidos. El límite de paralelismo controla la programación, no la cobertura. Como fail-fast es false, el fallo de un compilador no cancela las configuraciones restantes, lo que proporciona a los responsables del mantenimiento un informe completo de las plataformas.

El comando de shell del ejemplo demuestra cómo usar el valor de compilador seleccionado, pero los flujos de trabajo de producción deben pasar los valores no confiables con cuidado y mantener la publicación de artefactos separada para las variantes de diagnóstico. En una compilación real, condicione la carga del artefacto a `matrix.diagnostic != true` o incluya una propiedad de matriz como `publish: false` para la fila de diagnóstico. Evite crear nombres de artefactos a partir de dimensiones incompletas: incluya todos los valores necesarios para que los nombres sean únicos. Si dos trabajos cargan artefactos con el mismo nombre, la recopilación posterior puede ser ambigua o fallar según el comportamiento de la acción de carga.

Cuando una matriz tiene inesperadamente demasiados trabajos, primero calcule el producto base y luego tenga en cuenta las adiciones de include y las eliminaciones de exclude. Si tiene muy pocos, revise las exclusiones amplias y los objetos include que se esperaba que sobrescribieran un conflicto. Trate la lista expandida de trabajos como un elemento operativo: una persona revisora debería poder prever qué plataforma y cadena de herramientas cubre cada ejecución. Para una costosa suite de integración, considere dividir una matriz de compatibilidad grande de una matriz más pequeña para las solicitudes de incorporación de cambios, conservando una ejecución completa programada.

:::predict Evidencia: la matriz base cruza Ubuntu y Windows con Clang, GCC y MSVC; se excluyen tres pares no admitidos, se incluye una fila de diagnóstico macOS, `fail-fast` es false y `max-parallel` es 3. ¿Qué cobertura y concurrencia debe esperar el equipo?
Respuesta: quedan tres combinaciones base compatibles y el include conflictivo de macOS añade una combinación de diagnóstico; se programan las cuatro, con un máximo de tres ejecutándose a la vez, y un fallo no cancela las demás.
:::

```oca-lab
{
  "id": "ghactions-l-006-matrix-review",
  "type": "branch",
  "title": "Predecir la expansión de la matriz y el comportamiento ante fallos",
  "prompt": "Usa la lista sintética de plataformas admitidas y los requisitos de release indicados.",
  "start": "expand",
  "nodes": {
    "expand": {
      "prompt": "Los ejes base cruzan Ubuntu y Windows con Clang, GCC y MSVC. Las exclusiones quitan Ubuntu/MSVC y Windows/Clang, además de Windows/GCC. Un include añade macOS/Clang con `diagnostic: true`. ¿Cuántas combinaciones quedan?",
      "choices": [
        {
          "label": "Cuatro: Ubuntu/Clang, Ubuntu/GCC, Windows/MSVC y la combinación adicional de diagnóstico macOS/Clang.",
          "verdict": "best",
          "outcome": "Se mantienen los pares base admitidos y el include con un sistema operativo conflictivo añade una fila distinta.",
          "explain": "El include no puede combinarse con una fila base sin reemplazar su valor de sistema operativo.",
          "next": "failure"
        },
        {
          "label": "Tres, porque `include` reemplaza uno de los sistemas operativos originales.",
          "verdict": "avoid",
          "outcome": "La configuración adicional de diagnóstico no se cuenta.",
          "explain": "Un include conflictivo puede añadir una combinación nueva a la matriz en lugar de reemplazar un valor de eje."
        }
      ]
    },
    "failure": {
      "prompt": "El workflow establece `fail-fast: false` y `max-parallel: 3`. Falla un job obligatorio del compilador mientras se programan las cuatro combinaciones. ¿Qué deben esperar los operadores?",
      "choices": [
        {
          "label": "Las demás combinaciones pueden terminar; no se ejecutan más de tres jobs de matriz a la vez y la combinación fallida sigue marcada como fallida.",
          "verdict": "best",
          "outcome": "La ejecución recopila más diagnósticos sin superar el límite de concurrencia.",
          "explain": "`max-parallel` limita los jobs simultáneos, mientras que `fail-fast: false` evita cancelar las variantes restantes."
        },
        {
          "label": "La matriz se detiene después de tres jobs porque `max-parallel` limita el total de jobs.",
          "verdict": "avoid",
          "outcome": "Se confunde el límite de concurrencia con un límite de cobertura.",
          "explain": "Se mantienen todas las combinaciones programadas; el límite solo controla cuántas se ejecutan a la vez."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que los ejes de la matriz se emparejan por posición.** Varias matrices de valores forman todas las combinaciones posibles.
- **Esperar que `include` reemplace un valor de eje en conflicto.** En su lugar, puede añadir una configuración nueva.
- **Usar exclusiones amplias sin comprobar las coincidencias.** Enumere las combinaciones que permanecen.
- **Confundir fail-fast con el éxito de las pruebas.** Controla la cancelación de otros trabajos de matriz.
- **Tratar `max-parallel` como un límite del número de trabajos.** Limita la concurrencia mientras se siguen programando todas las combinaciones.
- **Reutilizar nombres de artefactos entre variantes.** Incluya suficientes dimensiones de la matriz para que las salidas sean únicas.
:::

:::exam-lens Enfoque del examen
- Calcule el número de trabajos que generan varios ejes de matriz.
- Prediga cuándo `include` modifica una combinación original o añade una nueva.
- Identifique qué configuraciones elimina una entrada `exclude`.
- Elija el comportamiento de fail-fast según se necesiten diagnósticos completos o no.
- Use `max-parallel` para ajustarse a la capacidad de los ejecutores sin reducir la cobertura de pruebas.
:::

## Resumen

- Los ejes de matriz forman un producto cartesiano de configuraciones de trabajo.
- Include puede enriquecer combinaciones compatibles o añadir otras cuando hay valores en conflicto.
- Exclude elimina las combinaciones que coinciden con los valores declarados.
- Fail-fast controla la cancelación después de los fallos, mientras que max-parallel limita los trabajos simultáneos.
- Los valores de matriz distintos deben determinar la selección de ejecutores y los nombres únicos de las salidas.
