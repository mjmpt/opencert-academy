---
id: ghf-l-017
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.1
lang: es
title: Automatice el trabajo del repositorio con GitHub Actions
summary: Comprenda los flujos de trabajo, los eventos, los trabajos, los ejecutores y las acciones para que las comprobaciones rutinarias se ejecuten
  en el momento adecuado del ciclo de vida de un repositorio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/get-started/understand-github-actions
  title: Understanding GitHub Actions
  checked: '2026-12-13'
  expect:
  - automate your build, test, and deployment pipeline
- url: https://docs.github.com/en/actions/writing-workflows/choosing-when-your-workflow-runs/events-that-trigger-workflows
  title: Events that trigger workflows
  checked: '2026-12-13'
  expect:
  - specific activity on GitHub happens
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
Un equipo de software financiero tiene una solicitud de incorporación de cambios que modifica un servicio de conciliación de pagos. Actualmente, los revisores piden al autor que ejecute manualmente las comprobaciones de formato y las pruebas unitarias, y de vez en cuando se incorpora un cambio sin ninguna de las dos comprobaciones. El equipo quiere un flujo de trabajo repetible que se ejecute en las solicitudes de incorporación de cambios y muestre un resultado visible antes de la fusión.
:::

## Lo que necesita saber

### Un flujo de trabajo describe el trabajo automatizado del repositorio

GitHub Actions es una plataforma de integración continua y entrega continua. Un flujo de trabajo es un proceso automatizado configurable que se define en un archivo YAML del repositorio. Puede compilar y probar solicitudes de incorporación de cambios, implementar cambios fusionados o responder a otras actividades del repositorio. Los flujos de trabajo se versionan junto con el código fuente, por lo que un cambio en la automatización puede revisarse y revertirse como cualquier otro código.

Un flujo de trabajo comienza cuando se produce un evento desencadenador configurado. Los eventos incluyen actividades del repositorio, como un envío o una solicitud de incorporación de cambios. Según el desencadenador, los flujos de trabajo también pueden ejecutarse según un horario o a partir de un evento externo a GitHub. Elegir el desencadenador es una decisión operativa: una comprobación de solicitud de incorporación de cambios debe ejecutarse antes de la integración, mientras que una implementación puede restringirse a una rama de confianza después de la revisión. Los filtros pueden limitar las ramas, las rutas o los tipos de actividad que provocan una ejecución. Evite un desencadenador tan amplio que los cambios no relacionados consuman tiempo o expongan innecesariamente credenciales de implementación.

### Los trabajos, los pasos, los ejecutores y las acciones cumplen funciones distintas

Un flujo de trabajo contiene uno o más trabajos. Cada trabajo se ejecuta en un ejecutor, que proporciona el entorno de ejecución. Un trabajo contiene pasos que ejecutan comandos o utilizan acciones reutilizables. Un trabajo puede ejecutarse independientemente de otros trabajos, o depender de trabajos anteriores cuando el orden es importante. Los pasos de un mismo trabajo se ejecutan en secuencia y comparten el espacio de trabajo de ese trabajo, lo que permite que un paso de extracción ponga los archivos del repositorio a disposición de los comandos de compilación posteriores.

Una acción es una unidad reutilizable que realiza una tarea, como extraer código o configurar una herramienta. Un comando de shell en un paso `run` no es en sí una acción. GitHub puede hospedar un ejecutor, o la organización puede mantenerlo de forma autónoma. Elija un ejecutor con el sistema operativo y las herramientas que necesita el trabajo. Los ejecutores autohospedados dan a la organización el control de la máquina, pero también conllevan responsabilidades de aplicación de parches, aislamiento y limpieza. No exponga un ejecutor interno persistente a código de solicitudes de incorporación de cambios no confiables sin un diseño de seguridad deliberado.

### Los resultados respaldan las decisiones de revisión y publicación

Un flujo de trabajo de CI puede ejecutar comprobaciones de formato, pruebas y pasos de compilación cuando se abre o actualiza una solicitud de incorporación de cambios. El resultado final aparece en la ejecución del flujo de trabajo del repositorio y puede mostrarse como una comprobación de estado. La protección de ramas puede exigir comprobaciones seleccionadas antes de la fusión. Así, el proceso se vincula a una puerta de revisión concreta, en lugar de depender de que el autor comente que las pruebas se aprobaron localmente.

Un flujo de trabajo de implementación tiene consecuencias distintas. Puede publicar artefactos o modificar un entorno, por lo que conviene revisar cuidadosamente su desencadenador, sus permisos, sus secretos y la protección del entorno. Limite los permisos a las operaciones necesarias. Almacene las credenciales mediante las funciones de secretos y variables de GitHub, en lugar de incluirlas en YAML del flujo de trabajo. Si la implementación solo debe realizarse después de una compilación validada, establezca dependencias explícitas de los trabajos de implementación respecto de las comprobaciones aprobadas.

Los flujos de trabajo pueden usar condiciones y expresiones para decidir si se ejecutan trabajos o pasos. Esto ayuda a evitar implementaciones desde una rama no confiable, pero la condición debe reflejar el límite de confianza real. Un archivo de flujo de trabajo es una automatización ejecutable. Revise sus cambios con el mismo cuidado que los cambios en el código de la aplicación, especialmente cuando gestiona permisos de escritura o acceso a producción.

## Cómo funciona en la práctica

El equipo quiere ejecutar pruebas unitarias en las solicitudes de incorporación de cambios y realizar una implementación solo después de que los cambios lleguen a la rama de producción. Un flujo de trabajo simplificado puede hacer visible la comprobación:

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
jobs:
  tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: make test
```

El evento `pull_request` es el desencadenador. El trabajo `tests` se ejecuta en un ejecutor Ubuntu hospedado por GitHub. La acción de extracción obtiene el contenido del repositorio y, luego, el paso `run` ejecuta el comando de pruebas del proyecto. El ejemplo se limita deliberadamente a la validación. Un equipo real debe usar versiones de acciones y etiquetas de ejecutor acordes con su política de mantenimiento.

Un flujo de trabajo de implementación separado podría escuchar los envíos a `main`, pero también debería usar controles de entorno adecuados y permisos con privilegios mínimos. Si la implementación requiere resultados de pruebas, incluya el trabajo pertinente en el mismo flujo de trabajo y declare que el trabajo de implementación depende del trabajo de pruebas. Esa dependencia impide que el trabajo de implementación comience antes de que se complete correctamente el requisito previo. Revise el acceso a los secretos y confirme que las solicitudes de incorporación de cambios originadas en bifurcaciones no puedan acceder a las credenciales de implementación.

| Necesidad | Elemento del flujo de trabajo | Decisión que debe tomar |
|---|---|---|
| Iniciar la automatización | Evento desencadenador | ¿Qué actividad debe iniciar esta ejecución? |
| Agrupar el trabajo relacionado | Trabajo | ¿Pueden estas tareas ejecutarse independientemente? |
| Elegir el entorno de ejecución | Ejecutor | ¿Qué sistema operativo y nivel de confianza son adecuados? |
| Realizar tareas en orden | Pasos | ¿Qué comandos o acciones reutilizables se necesitan? |
| Aplicar la política de revisión | Comprobación de estado y reglas de rama | ¿Qué comprobaciones aprobadas se requieren antes de la fusión? |

Al depurar una ejecución fallida, inspeccione el evento y el paso que falló antes de cambiar el flujo de trabajo. Un fallo en una prueba puede indicar que el código es incorrecto, mientras que un fallo de configuración puede señalar que falta una herramienta o que no está disponible una dependencia. Es posible que un trabajo omitido esté siguiendo exactamente una condición o dependencia tal como está escrita. Compruebe el resumen de la ejecución, el grafo de trabajos y la salida del paso; después, reproduzca el fallo específico en una rama segura. Evite volver a ejecutar un trabajo de implementación solo para quitar un indicador rojo hasta que comprenda si realizó cambios antes de fallar. En un flujo de trabajo que procesa solicitudes de incorporación de cambios y envíos, rastree qué contexto de evento está presente y si coinciden los filtros de rama. Los flujos de trabajo pequeños y explícitos son más fáciles de analizar para los revisores que un único archivo grande con muchas condiciones indirectas. Documente qué valida una comprobación obligatoria para que los revisores sepan qué demuestra y qué no demuestra un resultado satisfactorio.

:::predict Un workflow debe comprobar cambios propuestos, pero su único event configurado es una ejecución programada. El job tiene éxito cada noche. ¿Por qué no se ejecuta al abrir una pull request?
La programación configurada no suscribe el workflow a la actividad de pull request. Revisa la declaración de event y los filtros pertinentes; después confirma que una pull request que cumpla las condiciones inicia el job previsto.
:::

:::warning Errores comunes
- Ejecutar la implementación en cada solicitud de incorporación de cambios. Restrinja la implementación a un evento y una rama de confianza, y use protecciones de entorno cuando sea necesario.
- Confundir un flujo de trabajo con una acción. El flujo de trabajo coordina los trabajos; las acciones realizan tareas reutilizables dentro de los pasos.
- Suponer que los trabajos comparten un sistema de archivos. Los trabajos son unidades de ejecución independientes, salvo que se utilicen artefactos u otros mecanismos de transferencia.
- Dejar un resultado de pruebas como meramente informativo cuando la seguridad de la fusión depende de él. Configure comprobaciones de estado obligatorias en las reglas del repositorio.
- Otorgar permisos amplios de escritura a todos los flujos de trabajo. Conceda únicamente los permisos que necesita cada trabajo.
- Tratar un ejecutor autohospedado como si no necesitara mantenimiento. Aplíquele parches, aísle los trabajos y controle qué código no confiable puede ejecutarse allí.
:::

:::exam-lens Enfoque del examen
- Identifique los flujos de trabajo como procesos de automatización definidos en YAML.
- Relacione los desencadenadores con actividades del repositorio, horarios o eventos externos.
- Distinga entre trabajos, pasos, ejecutores y acciones reutilizables.
- Explique cómo las comprobaciones de CI pueden respaldar la revisión de solicitudes de incorporación de cambios y las reglas de rama.
- Reconozca por qué los desencadenadores de implementación, los secretos y los permisos requieren controles más estrictos.
:::

## Resumen

- GitHub Actions automatiza la compilación, las pruebas, la implementación y otras tareas del repositorio.
- Un evento desencadenador inicia un flujo de trabajo.
- Los trabajos se ejecutan en ejecutores y contienen pasos ordenados.
- Las acciones agrupan tareas reutilizables, mientras que los pasos `run` ejecutan comandos.
- Las comprobaciones de estado pueden respaldar las reglas de fusión, y los trabajos de implementación requieren límites de confianza bien definidos.
