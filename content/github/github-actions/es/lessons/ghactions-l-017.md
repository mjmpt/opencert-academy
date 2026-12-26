---
id: ghactions-l-017
exam: github-actions
exam_version: Current GitHub Learn exam outline, checked 2026-12-12
objective_ids:
- gha-consume-5
lang: es
title: Elija plantillas de flujo de trabajo para configurar repositorios de forma repetible
summary: Seleccione plantillas de flujo de trabajo de la organización, flujos de trabajo iniciales públicos o flujos de trabajo reutilizables
  según si los equipos necesitan una copia, un punto de partida o una ejecución con mantenimiento centralizado.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/create-workflow-templates
  title: Creating workflow templates for your organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - create a new repository named .github
  - workflow-templates
- url: https://docs.github.com/en/actions/how-tos/write-workflows/use-workflow-templates
  title: Using workflow templates (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Choose a workflow
  - Click Configure
- url: https://docs.github.com/en/actions/how-tos/reuse-automations/reuse-workflows
  title: Reuse workflows (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - on must include workflow_call
  - directly within a job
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
Un grupo de software tiene 35 repositorios y, al crear flujos de trabajo, los equipos nuevos suelen omitir la misma configuración de pruebas y permisos. El equipo de plataforma quiere que aparezca una configuración inicial aprobada en el proceso de configuración de Actions. También quiere que la lógica de compilación compartida reciba correcciones de errores después de que los equipos la hayan adoptado.
:::

## Lo que necesita saber

### Las plantillas resuelven el problema de la primera ejecución

Una plantilla de flujo de trabajo ayuda a alguien a crear un archivo de flujo de trabajo en un repositorio. Es un punto de partida que se copia en el repositorio de destino. Después de crearla, el repositorio de destino es propietario de su copia. Si se edita la plantilla original más adelante, no se reescriben silenciosamente los flujos de trabajo que ya copiaron otros repositorios. Esto hace que las plantillas sean útiles para proporcionar valores predeterminados y una configuración guiada, pero no para imponer cambios futuros de forma centralizada.

GitHub proporciona plantillas públicas de flujos de trabajo iniciales para lenguajes y tareas comunes. El propietario de un repositorio puede seleccionar un flujo de trabajo sugerido en la interfaz de Actions, revisar sus comentarios y ajustar el desencadenador, los permisos, los pasos de compilación y los secretos antes de confirmar los cambios. Son aceleradores útiles. Aun así, necesitan revisión porque una plantilla no puede conocer el destino de implementación, la política de ramas ni los nombres de secretos de cada repositorio.

Las organizaciones pueden proporcionar sus propias plantillas mediante un repositorio llamado `.github` y un directorio `workflow-templates`. Cada plantilla es un archivo de flujo de trabajo emparejado con un archivo de metadatos que describe cómo se presenta. La plantilla de la organización aparece como opción para los repositorios con visibilidad compatible. Un repositorio público `.github` pone las plantillas a disposición de todos los tipos de repositorio. Un repositorio interno está disponible para los repositorios internos y privados. Una plantilla en un repositorio privado está disponible solo para los repositorios privados. Por lo tanto, la visibilidad privada o interna requiere conceder acceso de lectura a los usuarios o equipos previstos.

El archivo de flujo de trabajo es la configuración que se puede copiar. Los metadatos proporcionan su nombre para mostrar, descripción y categoría. Use `$default-branch` cuando el flujo de trabajo deba seguir la rama predeterminada del destino. GitHub reemplaza el marcador de posición al crear el archivo.

### Los flujos de trabajo reutilizables resuelven el problema de la ejecución compartida

Un flujo de trabajo reutilizable es un flujo de trabajo al que llama otro flujo de trabajo. Permanece en su ubicación de origen y se ejecuta como parte de la ejecución del llamador. Una corrección en el flujo de trabajo compartido puede beneficiar a quienes lo llaman cuando usan una referencia que apunta a la nueva revisión. El llamador no recibe una copia independiente de todos sus pasos.

El archivo llamado debe estar en `.github/workflows` y declarar `workflow_call` bajo `on`. El llamador lo invoca desde un trabajo mediante la clave `uses`. Esta ubicación es importante: un flujo de trabajo reutilizable es una unidad de nivel de trabajo, no una acción que se usa dentro de un paso. Las entradas y los secretos cruzan el límite mediante la interfaz del flujo de trabajo reutilizable. Declarar entradas tipadas hace visible el contrato y permite que el flujo de trabajo llamado rechace los datos obligatorios que falten.

Por ejemplo, un flujo de trabajo central puede compilar y probar un servicio mientras cada repositorio proporciona una versión del entorno de ejecución. El archivo central es propietario de la secuencia de trabajos. El llamador es propietario de su desencadenador y proporciona la entrada. Si se necesitan credenciales, pase solo el secreto necesario o use la herencia documentada cuando sea compatible. Una plantilla copiada que hace referencia a un secreto sigue requiriendo que el repositorio de destino lo defina.

### Adapte el componente al límite del cambio

Elija una plantilla de flujo de trabajo cuando quiera facilitar que un repositorio instale un flujo de trabajo inicial. Elija un flujo de trabajo reutilizable cuando los equipos deban ejecutar trabajos compartidos desde una única definición con mantenimiento centralizado. Una acción compuesta es otra unidad reutilizable: agrupa una secuencia de pasos y se invoca dentro de un trabajo como paso. No es propietaria del trabajo completo del llamador, la selección del ejecutor ni el grafo de dependencias a nivel de trabajo.

Este límite afecta al mantenimiento. Los equipos pueden personalizar las copias de una plantilla, pero estas pueden divergir. Un flujo de trabajo reutilizable mantiene la ejecución centralizada, mientras que los llamadores dependen de su interfaz y referencia. Una acción compuesta sirve para pasos repetibles, como configurar una herramienta, mientras cada llamador conserva la estructura de sus trabajos.

| Necesidad | Componente adecuado | Lo que el repositorio recibe o invoca |
|---|---|---|
| Ofrecer un flujo de trabajo inicial recomendado en el selector de Actions | Plantilla de flujo de trabajo inicial de la organización o de GitHub | Un nuevo archivo de flujo de trabajo copiado en ese repositorio |
| Mantener centralizada una secuencia de trabajos compartida | Flujo de trabajo reutilizable | Un trabajo que llama a un archivo de flujo de trabajo mediante `uses` |
| Reutilizar una secuencia breve de pasos en distintos trabajos | Acción compuesta | Un paso que apunta a un directorio o repositorio de acciones |

## Cómo funciona en la práctica

El equipo de plataforma quiere que cada servicio empiece con un flujo de trabajo de pruebas, pero quiere que la validación de implementación siga teniendo mantenimiento centralizado. Crea una plantilla de flujo de trabajo de la organización para CI básico y luego publica un flujo de trabajo reutilizable en un repositorio de automatización controlado para las comprobaciones de implementación.

El repositorio de plantillas de la organización tiene esta estructura:

```text
.github/
└── workflow-templates/
    ├── service-ci.yml
    └── service-ci.properties.json
```

El archivo de flujo de trabajo puede incluir un desencadenador predeterminado seguro y un comando de prueba. El archivo de metadatos proporciona al selector un título y una descripción útiles. Los comandos de compilación exactos deben revisarse para los lenguajes que admite la organización. La plantilla no debe contener credenciales de producción ni dar por supuesto que existe un secreto. Sus comentarios pueden indicar a los responsables del mantenimiento del repositorio qué valores deben configurar.

La organización usa un marcador de posición de rama para que el ejemplo siga la rama predeterminada de cada destino:

```yaml
name: Service CI
on:
  push:
    branches: [$default-branch]
  pull_request:
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - run: make test
```

Cuando un responsable del mantenimiento selecciona la plantilla, GitHub crea un archivo de flujo de trabajo en ese repositorio. El responsable comprueba que el proyecto usa `make test`, revisa los permisos y el comportamiento del desencadenador, y confirma el archivo. Las copias existentes necesitan actualizaciones deliberadas, a menos que el diseño cambie para llamar a la automatización compartida.

Para la validación de implementación, el equipo mantiene un flujo de trabajo reutilizable independiente:

```yaml
name: Deployment checks
on:
  workflow_call:
    inputs:
      target:
        required: true
        type: string
jobs:
  validate:
    runs-on: ubuntu-latest
    steps:
      - run: ./scripts/validate-deployment "$TARGET"
        env:
          TARGET: ${{ inputs.target }}
```

Un servicio lo llama a nivel de trabajo:

```yaml
jobs:
  deployment-checks:
    uses: example-org/automation/.github/workflows/deployment-checks.yml@v1
    with:
      target: staging
```

La referencia mostrada es un ejemplo de etiqueta de versión. Para una dependencia sensible desde el punto de vista de la seguridad, revise las pautas de uso seguro de GitHub y considere fijar un flujo de trabajo externo a un SHA de confirmación completo. Cuando un llamador usa una ruta relativa del mismo repositorio, usa el flujo de trabajo de la misma confirmación que el llamador. Antes de combinar los cambios, un responsable del mantenimiento también debe comprobar los permisos efectivos del llamador y las necesidades del flujo de trabajo reutilizable.

Durante el despliegue, inventaríe los repositorios según su finalidad y visibilidad. Mantenga el catálogo de plantillas centrado, use metadatos claros y pruebe el flujo de trabajo copiado en un repositorio desechable. Por separado, pruebe el flujo de trabajo reutilizable con llamadores representativos y entradas opcionales ausentes. Una instalación correcta demuestra que se creó un archivo, no que sea adecuado para todos los proyectos.

### Diagnóstico práctico: distinguir una copia de inicio de una ejecución compartida

Un repository nuevo selecciona el workflow inicial del equipo de plataforma, cambia el comando de prueba y commitea el archivo. Una corrección posterior de la plantilla original no actualiza la copia de ese repository. Si el equipo necesita una secuencia de validación de despliegue mantenida centralmente, modificar la plantilla inicial no es el límite de mantenimiento adecuado. Coloca los jobs compartidos en un workflow reutilizable e invócalo desde los llamadores mediante su interfaz documentada. Conserva la plantilla inicial para ayudar a crear el primer workflow de un repository nuevo.

Antes de mover lógica, identifica qué debe seguir siendo local. El llamador mantiene su trigger y proporciona entradas declaradas o los secrets necesarios. El workflow llamado mantiene la secuencia de jobs. Al cambiar el archivo central, revisa la revisión referenciada y la interfaz porque los llamadores dependen de ese contrato. Una composite action encaja mejor con una secuencia repetida de steps dentro del job llamador, no con la propiedad central de una secuencia completa de jobs.

:::predict Evidencia: los repositorios copiaron un workflow inicial y después personalizaron sus comandos de prueba. Ahora el equipo de plataforma quiere que las correcciones lleguen centralmente a un job de validación de despliegue. ¿Debe actualizar la plantilla original y qué límite reutilizable encaja con el requisito?
No. Actualizar la plantilla no reescribe las copias ya commiteadas por los repositorios. Mantén la plantilla para la configuración inicial y mueve la secuencia compartida del job de despliegue a un workflow reutilizable invocado a nivel de job. Documenta sus entradas y secrets, y haz que cada llamador referencie la revisión prevista.
:::

:::warning Errores comunes
- **Esperar que una edición de la plantilla actualice las copias antiguas.** Una plantilla crea un flujo de trabajo en el destino. Use un flujo de trabajo reutilizable cuando las correcciones centrales posteriores deban ejecutarse para quienes lo llaman.
- **Colocar un flujo de trabajo reutilizable en un directorio workflows anidado.** Los archivos de flujos de trabajo reutilizables deben estar directamente en `.github/workflows`; no se admiten subdirectorios.
- **Llamar a un flujo de trabajo como paso.** Coloque la referencia `uses` del flujo de trabajo reutilizable en un trabajo, porque representa un flujo de trabajo de trabajo y no un paso de acción.
- **Confundir un flujo de trabajo inicial con uno reutilizable.** Los flujos de trabajo iniciales proporcionan un archivo nuevo, mientras que los flujos de trabajo reutilizables se invocan durante la ejecución.
- **Suponer que la visibilidad del repositorio de plantillas concede acceso en todas partes.** Compruebe la compatibilidad de visibilidad documentada y los permisos de lectura para las plantillas privadas o internas.
- **Dejar ocultas las suposiciones específicas de la plantilla.** Revise los nombres de rama, las etiquetas de ejecutor, los comandos, los secretos y los permisos después de configurar el archivo copiado.
:::

:::exam-lens Enfoque del examen
- Decida si un equipo necesita un punto de partida copiado o una ejecución compartida.
- Identifique el repositorio `.github` y el directorio `workflow-templates` que se usan para las plantillas de la organización.
- Reconozca la combinación del flujo de trabajo y el archivo de metadatos de una plantilla de la organización.
- Explique cuándo resulta útil el marcador de posición `$default-branch`.
- Distinga la visibilidad de las plantillas de las reglas de acceso de una referencia a un flujo de trabajo reutilizable.
:::

## Resumen

- Las plantillas de flujo de trabajo ayudan a los usuarios a añadir un archivo de flujo de trabajo inicial mediante la experiencia de configuración de Actions.
- Las plantillas de la organización se encuentran en un directorio `.github/workflow-templates` e incluyen metadatos.
- Los cambios en las plantillas no modifican automáticamente las copias ya confirmadas en otros repositorios.
- Los flujos de trabajo reutilizables centralizan la ejecución a nivel de trabajo y declaran `workflow_call`.
- Las acciones compuestas agrupan pasos reutilizables, no trabajos completos del llamador.
- Inspeccione los comandos, permisos, desencadenadores, entradas y suposiciones sobre secretos antes de adoptar una solución.
