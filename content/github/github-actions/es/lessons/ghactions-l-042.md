---
id: ghactions-l-042
exam: github-actions
objective_ids:
- gha-secure-10
lang: es
title: Escale los flujos de trabajo sin multiplicar el desperdicio ni el riesgo
summary: Mejore el rendimiento de los flujos de trabajo midiendo los cuellos de botella, eligiendo un paralelismo seguro y conservando resultados
  útiles para tomar medidas.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/using-workflows/workflow-syntax-for-github-actions
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - max-parallel
  - fail-fast
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/dependency-caching
  title: Dependency caching (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Caching these files can speed up your workflow runs
  - a job should always be able to re-download or regenerate these files
- url: https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency
  title: Control the concurrency of workflows and jobs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - 'cancel-in-progress: True'
  - same concurrency group
- url: https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts
  title: Workflow artifacts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - pass files between jobs in a workflow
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
Una empresa de dispositivos prueba cada versión en tres sistemas operativos y cuatro versiones del entorno de ejecución. Las solicitudes de incorporación de cambios ahora esperan tanto tiempo que los desarrolladores vuelven a ejecutar los trabajos, mientras que el grupo de ejecutores autohospedados está saturado durante el horario laboral. El equipo necesita reducir el tiempo de respuesta sin sobrecargar los ejecutores, ocultar fallos ni descartar las pruebas necesarias para diagnosticar una combinación defectuosa.
:::

## Lo que necesita saber

### Encuentre el cuello de botella antes de cambiar el grafo

La duración total de un flujo de trabajo no equivale a la suma de las duraciones de todos los trabajos cuando estos se ejecutan simultáneamente. La determina la ruta crítica, que incluye el tiempo en cola, la preparación, la ejecución, la transferencia de artefactos y las dependencias entre trabajos. Empiece por revisar el historial de ejecuciones y los tiempos de los trabajos. Si la mayor parte del tiempo se pasa esperando un ejecutor, añadir combinaciones de matriz puede empeorar la cola. Si la preparación descarga repetidamente las mismas dependencias, una caché puede reducir el tiempo de preparación. Si una suite de pruebas domina la ejecución, divida las pruebas independientes solo si la división conserva informes de fallos útiles.

Use una matriz cuando la misma definición de trabajo deba probar varias combinaciones independientes. Por ejemplo, un sistema operativo y una versión del entorno de ejecución pueden formar trabajos separados. El paralelismo de la matriz aumenta la demanda de la capacidad disponible de los ejecutores. Establezca `max-parallel` cuando el servicio o la flota autohospedada no puedan absorber todas las combinaciones a la vez. Un límite menor puede aumentar el tiempo total de finalización, pero puede proteger la capacidad compartida y reducir la contención en la cola de los trabajos de implementación críticos.

### Conserve un comportamiento de fallo significativo

La opción `fail-fast` de la matriz controla si GitHub cancela los trabajos de matriz en curso y en cola después de que falle un trabajo de matriz. Mantener habilitada la cancelación rápida puede ahorrar tiempo cuando un fallo hace que el resto de la matriz no resulte útil. Deshabilitarla permite que terminen todas las combinaciones, lo que puede ser valioso cuando la calificación de una versión necesita una visión completa de la compatibilidad. Elija según la información que deba producir la ejecución. No la deshabilite solo para que una ejecución parezca más completa si los trabajos restantes son costosos y redundantes.

La opción `concurrency` del flujo de trabajo puede impedir que las ejecuciones obsoletas consuman recursos. Un grupo de concurrencia puede cancelar una ejecución anterior cuando llega una más reciente para la misma rama o solicitud de incorporación de cambios. Esto resulta útil para validaciones reemplazadas, como una inserción sustituida por otra confirmación. Es arriesgado en flujos de trabajo de implementación donde una operación en curso debe finalizar o donde la cancelación puede dejar los sistemas externos parcialmente actualizados. Defina deliberadamente el alcance de la concurrencia y mantenga explícita la secuenciación de las implementaciones.

### Optimice la preparación y el movimiento de datos

Las cachés de dependencias pueden reducir las descargas repetidas, pero los trabajos deben seguir funcionando cuando no haya una caché disponible. Las cachés de compilación deben usar claves que reflejen las dependencias y las diferencias pertinentes entre plataformas. Una caché compartida entre sistemas operativos o versiones de compilador incompatibles puede producir resultados poco fiables. Conserve como artefactos los resultados que otro trabajo deba consumir o que deban inspeccionarse después de la ejecución. Cargue solo los archivos necesarios en las etapas posteriores. Las rutas de artefactos amplias y voluminosas aumentan el tiempo de transferencia y el almacenamiento sin mejorar el diagnóstico.

Reutilice el trabajo dentro de un trabajo cuando los pasos compartan la misma extracción del repositorio y la instalación de herramientas. Entre trabajos, los ejecutores alojados son entornos separados, por lo que los archivos generados necesitan un mecanismo explícito de transferencia, como un artefacto. Una dependencia de trabajo (`needs`) establece el orden, pero no transfiere automáticamente el sistema de archivos. Evite volver a compilar el mismo resultado costoso en varios trabajos posteriores si se puede compartir de forma segura un artefacto validado.

### Ejecutores y límites

Los ejecutores alojados por GitHub y los autohospedados tienen distintas características de capacidad y mantenimiento. Un ejecutor autohospedado puede proporcionar software especializado o acceso a la red, pero su grupo es limitado y debe supervisarse y recibir parches. Las matrices paralelas de mayor tamaño pueden saturarlo. La capacidad alojada y los límites de trabajos también restringen el rendimiento. Optimice la cantidad y la duración de los trabajos según los datos reales de colas y tiempos de ejecución, no con el objetivo de maximizar el paralelismo.

Reduzca el trabajo redundante mediante filtros de rutas, flujos de trabajo reutilizables y selección específica de pruebas cuando esos controles sean correctos para el cambio. Un filtro de rutas que omita por accidente la lógica de compilación compartida genera una falsa confianza. Mantenga al menos una ruta de integración amplia para las dependencias cuyo impacto abarque varios directorios. Use la cancelación solo cuando el trabajo anterior realmente haya quedado obsoleto. Mantenga las comprobaciones de seguridad en la ruta crítica, aunque las tareas opcionales de documentación o generación de informes se ejecuten por separado.

## Cómo funciona en la práctica

El equipo de dispositivos realiza un seguimiento de una matriz de tres por cuatro. Cada combinación es independiente, pero el grupo autohospedado puede ejecutar cómodamente solo cuatro trabajos. Establece un límite de concurrencia de cuatro y conserva la cancelación rápida para las solicitudes de incorporación de cambios normales. Para las versiones candidatas, el equipo usa un desencadenador de validación independiente con la cancelación rápida deshabilitada, de modo que los responsables reciban los resultados de todas las combinaciones compatibles. Esta distinción refleja el propósito de las ejecuciones: respuesta rápida y temprana frente a pruebas completas para la versión.

```yaml
jobs:
  test:
    strategy:
      fail-fast: true
      max-parallel: 4
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
        runtime: ['20', '22', '24']
    runs-on: ${{ matrix.os }}
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: ${{ matrix.runtime }}
          cache: npm
      - run: npm ci
      - run: npm test
```

Esta matriz crea nueve combinaciones y permite ejecutar como máximo cuatro de forma simultánea. Un equipo con una flota autohospedada limitada puede establecer `runs-on` con las etiquetas de sus ejecutores y ajustar el límite a la capacidad medida. El ejemplo usa etiquetas alojadas actuales y la sintaxis de acciones como contexto de documentación. La política de fijación de versiones de un repositorio puede exigir SHA de confirmación completos en lugar de etiquetas.

A continuación, el equipo separa deliberadamente los resultados de compilación y prueba. Un trabajo de empaquetado produce una vez la versión candidata, la carga y, luego, los trabajos de validación específicos de cada plataforma la descargan. Si cada plataforma requiere un paquete distinto, la matriz de compilación puede crear esos resultados y asignarles nombres claros. El paso de publicación espera a que terminen todos los trabajos necesarios y consume los artefactos exactos. Así se evita el patrón accidental en el que cada trabajo de validación vuelve a compilar una versión candidata ligeramente distinta y la publicación combina resultados no relacionados.

Antes de aumentar el límite de paralelismo, compare la duración en cola, la duración de ejecución y la saturación de los equipos anfitriones durante varias ejecuciones. Si aumenta el tiempo en cola mientras el tiempo de ejecución se mantiene estable, añadir combinaciones no mejorará la finalización. Si la descarga de dependencias domina la preparación, compruebe si una caché segura ayuda. Si domina la transferencia de artefactos, reduzca las rutas de carga o cree resultados más pequeños. Si la prueba más lenta es secuencial y está limitada por la CPU, más trabajos de matriz pueden competir por los mismos recursos sin acortar esa prueba.

Para las solicitudes de incorporación de cambios, un grupo de concurrencia basado en el flujo de trabajo y la rama puede cancelar una ejecución reemplazada. Para la implementación de una versión, use un entorno estable o un grupo específico de la versión y evite cancelar el trabajo que ya haya modificado producción. Escriba la política de cancelación junto al diseño del flujo de trabajo y compruebe su comportamiento con dos confirmaciones de prueba controladas antes de depender de ella. Los registros de ejecución deben mostrar que solo se canceló la validación obsoleta.

### Tabla comparativa

| Optimización | Resulta útil cuando | Principal contrapartida |
|---|---|---|
| Paralelismo de matriz | Las combinaciones son independientes y hay capacidad de ejecución disponible | Más trabajos simultáneos consumen más capacidad |
| Límite de `max-parallel` | Es necesario proteger un grupo o servicio | Una menor concurrencia puede prolongar el tiempo total |
| Caché de dependencias | Las descargas o regeneraciones repetidas dominan la preparación | Los fallos de caché y las entradas obsoletas siguen requiriendo un manejo seguro |
| Reutilización de artefactos | Los trabajos posteriores necesitan los mismos archivos generados | La carga y la descarga añaden tiempo y almacenamiento |
| Cancelación por concurrencia | La validación nueva vuelve obsoletas las ejecuciones anteriores de una rama | La cancelación no es segura en algunas implementaciones |
| Selección específica de pruebas | El impacto del cambio se puede determinar con precisión | Los filtros incorrectos pueden omitir comprobaciones necesarias |

### Diagnóstico práctico: optimizar la ruta crítica medida

La matriz de dispositivos tiene tres sistemas operativos y cuatro versiones de runtime, así que crea doce combinaciones antes de reglas include o exclude. Antes de aumentar el paralelismo, compara tiempo en cola, tiempo de setup, duración de pruebas y transferencia de artifacts. Si el grupo self-hosted está saturado y la cola es el cuello de botella, añadir combinaciones simultáneas puede ralentizar la respuesta. Un límite de cuatro coincide con la capacidad cómoda indicada, aunque puede alargar el tiempo total de pared.

Elige fail-fast según el propósito de la ejecución. Para pull requests normales, detener trabajo redundante de matriz después de un fallo concluyente puede conservar capacidad. Para calificar un release, completar todas las combinaciones puede compensar el coste porque se necesita una visión completa de compatibilidad. Mantén los checks de seguridad obligatorios en la ruta crítica. Usa la cancelación por concurrencia solo para validaciones sustituidas, no para un despliegue que quizá ya haya cambiado un sistema externo.

:::predict Evidencia: una matriz de pruebas de doce combinaciones pasa la mayor parte del retraso en cola en un grupo self-hosted que ejecuta cómodamente cuatro jobs; el tiempo de ejecución es estable. ¿Aumentar max-parallel a doce resolvería el cuello de botella?
No. El cuello de botella medido es la saturación de cola, así que aumentar el límite elevaría la demanda en vez de acortar la cola. Mantén un límite acorde con la capacidad medida y después investiga setup, cache, transferencia de artifacts o duración de pruebas como factores separados de la ruta crítica.
:::

:::warning Errores comunes
- **Maximizar los trabajos paralelos sin comprobar la capacidad.** El tiempo en cola puede aumentar cuando la demanda supera la capacidad fija del grupo de ejecutores.
- **Suponer que `needs` comparte archivos.** Ordena los trabajos. Cargue y descargue un artefacto para transferir los resultados.
- **Cancelar todos los flujos de trabajo anteriores.** Es posible que una implementación ya tenga efectos secundarios que deban completarse de forma ordenada.
- **Deshabilitar la cancelación rápida en todas las ejecuciones.** Las matrices completas consumen recursos. Reserve ese comportamiento para las ejecuciones que necesiten una cobertura de diagnóstico completa.
- **Almacenar resultados en caché sin una clave fiable.** Incluya las dependencias y las entradas de plataforma, y conserve una ruta limpia cuando no haya una caché disponible.
- **Filtrar las comprobaciones de forma demasiado estricta.** Los cambios en herramientas compartidas pueden afectar rutas que parecen no relacionadas. Conserve una cobertura de integración amplia.
:::

:::exam-lens Enfoque del examen
- Relacione el tiempo de la ruta crítica, el tiempo en cola y la capacidad de los ejecutores con la duración del flujo de trabajo.
- Use el paralelismo de matriz para combinaciones independientes y limite su concurrencia con `max-parallel` cuando sea necesario.
- Explique cómo `fail-fast` cambia el trabajo restante de la matriz tras un fallo.
- Elija cachés para entradas reutilizables recuperables y artefactos para datos generados.
- Aplique la cancelación por concurrencia solo cuando las ejecuciones anteriores estén realmente obsoletas.
:::

## Resumen

- Mida el tiempo en cola, de preparación, de ejecución y de transferencia antes de optimizar.
- El paralelismo acorta el trabajo independiente solo cuando hay capacidad de ejecución disponible.
- `max-parallel` protege los grupos limitados, pero puede aumentar el tiempo total de ejecución.
- `fail-fast` y la concurrencia determinan qué trabajo continúa después de los cambios o los fallos.
- Almacene las dependencias en caché de forma segura y transfiera los resultados necesarios mediante artefactos.
- Conserve las pruebas y las comprobaciones de seguridad que requiera el propósito del flujo de trabajo.
