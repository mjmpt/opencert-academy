---
id: ghactions-l-001
exam: github-actions
objective_ids:
- gha-author-1
lang: es
title: Elegir los desencadenadores de flujos de trabajo y controlar su alcance
summary: Asigne eventos del repositorio, filtros, inicios manuales y tareas programadas a un diseño de flujo de trabajo con privilegios mínimos.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/events-that-trigger-workflows
  title: Events that trigger workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Workflow triggers are events that cause a workflow to run
  - You can configure your workflows to run when specific activity on GitHub happens
- url: https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-syntax
  title: Workflow syntax for GitHub Actions (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - A workflow is a configurable automated process made up of one or more jobs
  - You must create a YAML file to define your workflow configuration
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
Una red regional de salud mantiene un repositorio privado para herramientas de implementación. Su tarea de publicación debe ejecutarse cuando se inserte una etiqueta de publicación firmada, mientras que las solicitudes de incorporación de cambios deben ejecutar la validación sin credenciales de implementación. El responsable de operaciones también necesita una ejecución manual ocasional para recuperación y un informe nocturno. El flujo de trabajo debe expresar claramente esos puntos de entrada para que una revisión de código rutinaria permita prever cuándo empieza el trabajo privilegiado.
:::

## Lo que necesita saber

### Eventos, tipos de actividad y filtros

Un desencadenador de flujo de trabajo se declara bajo la clave `on` de nivel superior. Un evento identifica el tipo de actividad de GitHub, como una inserción, una solicitud de incorporación de cambios, una publicación o una hora programada. Algunos eventos tienen tipos de actividad. Por ejemplo, un evento de incidencia puede representar la apertura, edición o asignación de una etiqueta a una incidencia. Especificar `types` restringe el evento a las actividades pertinentes. Sin un filtro deliberado, un flujo de trabajo puede ejecutarse con más frecuencia de la esperada por sus responsables.

Los eventos también pueden tener filtros. Un `push` puede limitarse a ramas, etiquetas o rutas. Un `pull_request` puede limitarse a ramas de destino y rutas modificadas. Estos filtros controlan si se crea la ejecución del flujo de trabajo. Por sí solos, no hacen que una tarea sea segura. Revise los permisos y secretos por separado, especialmente cuando un flujo de trabajo pueda procesar una contribución de alguien ajeno al equipo de confianza.

Un flujo de trabajo programado usa una expresión cron. Su horario se rige por UTC, así que convierta la ventana de mantenimiento local prevista y tenga en cuenta los cambios del horario de verano. Una programación es útil para informes y comprobaciones periódicas, pero no debe usarse para prometer una ejecución precisa al minuto. GitHub puede retrasar las tareas programadas cuando hay mucha carga. Para un plazo operativo estricto, use un programador externo o un proceso de implementación con garantías de servicio explícitas. Registre el retraso previsto y quién responderá si falla una ejecución programada. Una entrada de programación en verde, por sí sola, no confirma que el informe haya llegado a su destino.

### Inicios manuales y externos

`workflow_dispatch` permite que un operador inicie un flujo de trabajo desde la interfaz de Actions, GitHub CLI o la API REST. El archivo del flujo de trabajo debe existir en la rama predeterminada para que el despacho manual esté disponible. La persona que lo invoque también necesita acceso de escritura. Las entradas opcionales pueden recopilar un entorno de destino o un ticket de cambio, pero son valores proporcionados por el usuario. Valídelos antes de usarlos en comandos de shell o lógica de implementación privilegiada.

`repository_dispatch` es una forma de que un sistema externo solicite una ejecución del flujo de trabajo. No es un receptor genérico de webhook para todos los eventos. La persona que realiza la llamada externa debe autenticarse mediante la API de GitHub, y el código del flujo de trabajo debe validar el tipo de evento y los campos de la carga útil de los que depende. Mantenga la carga útil acotada. Nunca considere que un campo enviado por una integración externa autoriza por sí solo una implementación.

### Alcance y confianza de los desencadenadores

El evento determina el contexto de la ejecución, pero los permisos y las condiciones de las tareas determinan lo que esta puede hacer. Un flujo de trabajo de validación de solicitudes de incorporación de cambios puede usar permisos de `GITHUB_TOKEN` de solo lectura y evitar los secretos de implementación. Un flujo de trabajo de publicación puede usar un entorno protegido, donde las personas revisoras y las restricciones de rama controlan el acceso a las credenciales de implementación. Separar los flujos de trabajo puede facilitar la inspección de estos límites.

Evite las ejecuciones duplicadas cuando se solapen eventos. Una actualización de una solicitud de incorporación de cambios puede activar tanto un flujo de trabajo `push` como uno `pull_request`. Decida si se necesitan ambos. Si no es así, restrinja uno de los desencadenadores o use la concurrencia con una clave de grupo que corresponda al trabajo que se reemplaza. La concurrencia puede cancelar o poner en cola ejecuciones según su configuración; no sustituye la decisión sobre qué eventos son válidos.

| Mecanismo de inicio | Uso habitual | Control del alcance | Consideración operativa |
|---|---|---|---|
| `push` | Validar una rama o publicar una etiqueta | Filtros de ramas, etiquetas y rutas | Una inserción en una rama no es necesariamente una publicación |
| `pull_request` | Probar cambios propuestos | Filtros de rama base y rutas | Trate con cuidado las contribuciones que no sean de confianza |
| `schedule` | Informe periódico o comprobación de mantenimiento | Programación cron | Las ejecuciones pueden retrasarse; cron usa UTC |
| `workflow_dispatch` | Recuperación o publicación iniciada por un operador | Entradas y permisos de quien realiza la llamada | El archivo debe estar en la rama predeterminada; valide las entradas |
| `repository_dispatch` | Una integración externa solicita trabajo | Comprobaciones del tipo de evento y de la carga útil | La carga útil externa es una entrada que no es de confianza |

Al revisar un desencadenador, distinga la carga útil del evento de las condiciones que permiten iniciar una ejecución. Para una solicitud de incorporación de cambios, el filtro de rama de destino describe la rama base, mientras que los filtros de rutas describen las rutas de archivos modificadas. Por tanto, es de esperar que se omita una ejecución si ninguna ruta configurada coincide. Registre este comportamiento en el manual de operaciones del repositorio para que una persona responsable del mantenimiento no considere cada comprobación ausente como un fallo de infraestructura. Los flujos de trabajo programados tienen otra consideración operativa: su programación se define en UTC y los periodos de mucha actividad pueden retrasar la ejecución. Un proceso nocturno debe tolerar las ejecuciones tardías y no depender de una hora exacta para realizar una acción destructiva. Para el trabajo sensible, use una tarea o un flujo de trabajo independiente con sus propios permisos y una barrera de aprobación del entorno. El evento determina cuándo puede empezar el trabajo; las condiciones de la tarea y la autorización determinan qué puede hacer la ejecución admitida. Revise ambas capas cuando se modifique un flujo de trabajo.

## Cómo funciona en la práctica

El equipo separa la validación habitual de la implementación. El flujo de trabajo de validación se ejecuta para las solicitudes de incorporación de cambios y las inserciones en la rama predeterminada. El flujo de trabajo de publicación escucha las etiquetas de versión y las solicitudes manuales de recuperación. Ambos archivos se encuentran en `.github/workflows` y usan extensiones `.yml`.

```yaml
name: Validate
on:
  pull_request:
    branches: [main]
  push:
    branches: [main]
permissions:
  contents: read
jobs:
  checks:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - run: ./scripts/validate.sh
```

Este conjunto de desencadenadores valida los cambios propuestos y la actualización resultante de la rama predeterminada. Solo concede permiso de lectura del contenido del repositorio. El ejemplo usa una etiqueta de acción de versión principal para facilitar la lectura; la política de producción puede exigir que las acciones de terceros se fijen a SHA de confirmación completos.

Para la implementación, restrinja el evento a las etiquetas de publicación y proporcione una ruta manual independiente para la recuperación:

```yaml
name: Deploy
on:
  push:
    tags: ['v*']
  workflow_dispatch:
    inputs:
      target:
        description: Deployment target
        required: true
        type: choice
        options: [staging, production]
permissions:
  contents: read
  id-token: write
jobs:
  deploy:
    runs-on: ubuntu-latest
    environment: production
    steps:
      - uses: actions/checkout@v4
      - name: Deploy approved artifact
        run: ./scripts/deploy.sh
```

Antes de usar este diseño, haga coincidir el entorno seleccionado con la entrada validada. El ejemplo compacto fija el entorno en producción, por lo que la entrada `target` es ilustrativa y debe eliminarse o conectarse a una asignación de entornos controlada. No interpole entradas arbitrarias en un comando de shell. Una implementación más segura comprueba un conjunto finito de valores en expresiones del flujo de trabajo o en un script, y trata los datos como datos al entrecomillarlos. Use reglas de entorno protegido cuando se requiera aprobación humana.

Cuando un flujo de trabajo parezca no ejecutarse, inspeccione el evento y los filtros antes de depurar sus pasos. Confirme que el archivo del flujo de trabajo estaba presente en la rama prevista y, a continuación, compare la referencia insertada con los patrones de ramas y etiquetas. Para una solicitud de incorporación de cambios, compruebe la rama de destino y las rutas modificadas. Para una ejecución manual, compruebe que el archivo esté en la rama predeterminada y que el operador tenga acceso de escritura. Estas comprobaciones permiten distinguir la selección del desencadenador de una tarea que se inició y luego falló.

:::predict Evidencia: una pull request debe ejecutar la validación sin credenciales de despliegue, mientras que una etiqueta de release y una ejecución de recuperación iniciada por un operador pueden desplegar; el archivo del workflow manual está en la rama predeterminada. ¿Qué diseño de triggers y permisos encaja con la evidencia?
Respuesta: mantén separada la validación de pull request con permisos de solo lectura; usa un push filtrado por etiqueta junto con `workflow_dispatch` para el despliegue, valida la entrada manual y controla las credenciales mediante el environment de despliegue protegido.
:::

:::warning Errores habituales
- **Tratar una inserción de etiqueta como una publicación de rama.** Añada un patrón de etiqueta explícito y pruébelo con la convención de nombres real.
- **Suponer que un filtro de rutas controla la autorización.** Solo afecta a la coincidencia del desencadenador. Mantenga explícitos los permisos y los límites de los secretos.
- **Programar según la hora local sin convertirla.** Convierta la hora prevista a UTC y revise el comportamiento durante el horario de verano.
- **Exponer secretos de implementación a las solicitudes de incorporación de cambios.** Mantenga la implementación en un flujo de trabajo de confianza o en un entorno protegido con permisos limitados.
- **Confiar en una carga útil de despacho.** Valide los nombres de eventos, las opciones de entrada y los datos antes de usarlos.
:::

:::exam-lens Enfoque del examen
- Lea una declaración de evento y prediga qué actividad del repositorio inicia una ejecución.
- Distinga los filtros de eventos de las condiciones de las tareas y los controles de permisos.
- Identifique cuándo está disponible el despacho manual y quién puede invocarlo.
- Elija un desencadenador adecuado para el trabajo programado, externo, basado en ramas o basado en etiquetas.
:::

## Resumen

- Los eventos y sus filtros determinan si GitHub crea una ejecución del flujo de trabajo.
- Los tipos de actividad restringen los eventos que representan varios tipos de acción.
- El despacho manual requiere `workflow_dispatch`, un archivo de flujo de trabajo en la rama predeterminada y acceso de escritura.
- El alcance del desencadenador no sustituye los permisos de privilegios mínimos ni la validación de entradas.
- Mantenga separado el trabajo privilegiado de implementación de las comprobaciones de contribuciones que no sean de confianza.
