---
exam: github-actions
lang: es
id: ghactions-l-018
title: Distinga los flujos de trabajo iniciales, los flujos de trabajo reutilizables y las acciones compuestas
summary: Clasifique cada componente de automatización compartida según dónde se almacena, cómo lo invoca un llamador y si
  se copia o se ejecuta de forma centralizada.
---

## Escenario

Una empresa de medios tiene tres tipos de automatización compartida en sus repositorios. Los proyectos nuevos seleccionan un flujo de trabajo de pruebas preconfigurado desde la página Actions. Los flujos de trabajo de lanzamiento llaman a una canalización de implementación mantenida de forma centralizada. Los trabajos individuales también reutilizan una pequeña secuencia de configuración que instala una herramienta de línea de comandos y escribe un resultado. Durante una auditoría, un ingeniero etiqueta los tres mecanismos como «plantillas de flujo de trabajo», lo que oculta quién es responsable de las actualizaciones y dónde se ejecuta cada uno.

## Lo que necesita saber

### Los flujos de trabajo iniciales se copian en un repositorio

Los flujos de trabajo iniciales de GitHub y las plantillas de flujos de trabajo de la organización ayudan a los responsables de mantenimiento de repositorios a comenzar con un archivo de flujo de trabajo funcional. Un usuario selecciona uno desde la experiencia de configuración de Actions y lo configura para el repositorio. El destino confirma su propio flujo de trabajo. Después, el repositorio puede cambiar su copia sin modificar la plantilla de origen. Por el contrario, las actualizaciones del origen no modifican automáticamente las copias que ya están en uso.

Esto ayuda con la incorporación y una configuración coherente. Una plantilla es una ayuda en tiempo de diseño, no un servicio invocado durante cada ejecución. Los comentarios y los marcadores de posición pueden orientar la configuración, pero los responsables de mantenimiento deben revisar el comportamiento generado, las suposiciones sobre las herramientas y los nombres de los secretos.

Las plantillas de flujos de trabajo de la organización usan un repositorio `.github` con un directorio `workflow-templates`. Una plantilla de flujo de trabajo tiene un archivo de metadatos complementario que controla cómo se muestra. GitHub también ofrece flujos de trabajo iniciales públicos para ecosistemas comunes. Ambas opciones ayudan a crear un flujo de trabajo, pero la opción de la organización permite personalizar las alternativas para sus repositorios.

### Los flujos de trabajo reutilizables se invocan a nivel de trabajo

Un flujo de trabajo reutilizable es un archivo de flujo de trabajo completo con trabajos. Se almacena directamente en `.github/workflows` y declara `workflow_call` bajo `on`. Un llamador agrega un trabajo cuyo valor `uses` identifica el flujo de trabajo. Las entradas y los secretos forman un límite definido entre el llamador y el flujo de trabajo invocado. A continuación, el flujo de trabajo invocado se ejecuta dentro de la ejecución del llamador.

Puede definir ejecutores, pasos, dependencias entre trabajos y resultados. El llamador no pega esos pasos en su archivo. Úselo cuando un equipo de plataforma sea responsable de una secuencia de lanzamiento o una comprobación de cumplimiento compartida entre repositorios.

La ubicación de la invocación es una herramienta de diagnóstico útil. Un trabajo con `uses: owner/repo/.github/workflows/file.yml@ref` llama a un flujo de trabajo, no a un paso. Las referencias pueden usar una rama, una etiqueta o un SHA de confirmación. Un SHA es estable, mientras que una llamada relativa en el mismo repositorio usa la confirmación del llamador. Revise los tipos de entrada y los secretos obligatorios como un contrato de API. La ausencia de valores puede provocar un fallo de validación o un secreto vacío, según la declaración.

### Las acciones compuestas se invocan a nivel de paso

Una acción compuesta agrupa varios pasos en una sola acción. Su archivo de metadatos usa `runs.using: composite` y enumera los pasos. Un flujo de trabajo la invoca dentro de la matriz `steps` de un trabajo mediante la sintaxis de acción `uses`. Puede aceptar entradas y definir resultados. El trabajo externo sigue eligiendo su ejecutor y determina dónde se ubica este paso con respecto a los pasos de extracción del código, compilación y prueba.

Las acciones compuestas son adecuadas para secuencias de pasos repetidas, como leer una entrada, instalar una herramienta y exponer el resultado de una versión. No pueden reemplazar el grafo de trabajos del llamador. Una acción puede estar en su propio repositorio o en un directorio del llamador, normalmente bajo `.github/actions`.

Estas distinciones se refieren a la unidad reutilizable, no simplemente a su extensión de archivo. Los tres mecanismos pueden usar YAML. La pista más clara es la interacción del llamador: selección y copia para un flujo de trabajo inicial, `uses` a nivel de trabajo para un flujo de trabajo reutilizable y `uses` a nivel de paso para una acción compuesta.

| Propiedad | Flujo de trabajo inicial o plantilla de la organización | Flujo de trabajo reutilizable | Acción compuesta |
|---|---|---|---|
| Propósito principal | Proporcionar una configuración de flujo de trabajo inicial a un repositorio | Reutilizar un flujo de trabajo mantenido de forma centralizada | Reutilizar un conjunto de pasos |
| Cuándo se usa | Durante la configuración o la creación | Durante una ejecución del flujo de trabajo | Durante una ejecución del flujo de trabajo |
| Ubicación del llamador | Selección desde el selector de flujos de trabajo de Actions | Un trabajo con `uses` | Un paso con `uses` |
| Contenido principal | Archivo de flujo de trabajo copiado en el repositorio del llamador | Archivo de flujo de trabajo con `workflow_call` | Metadatos de acción con `runs.using: composite` |
| Es responsable de trabajos completos | El archivo copiado puede definir trabajos | Sí, el flujo de trabajo invocado define trabajos | No, el llamador define el trabajo |

Estos tres mecanismos de reutilización operan en distintos momentos del proceso de ingeniería. Un flujo de trabajo inicial es una plantilla de repositorio que ayuda a un equipo a crear un archivo de flujo de trabajo inicial; después de copiarlo, el repositorio es responsable de su copia. Un flujo de trabajo reutilizable sigue siendo un archivo de flujo de trabajo invocable y puede centralizar la lógica a nivel de trabajo para los llamadores. Una acción compuesta agrupa una secuencia de pasos detrás de metadatos de acción y se usa desde un paso. Esta distinción afecta la responsabilidad y las actualizaciones. Un cambio en una plantilla de flujo de trabajo inicial no reescribe automáticamente los repositorios que ya la copiaron. Un cambio en un flujo de trabajo reutilizable o una acción alojados de forma centralizada puede afectar a los llamadores que siguen una referencia mutable, por lo que son importantes las prácticas de lanzamiento y revisión. Al decidir entre ellos, pregúntese si el equipo necesita una estructura inicial, una canalización completa de trabajos o una secuencia de pasos reutilizable. Luego, compruebe las reglas de acceso, las entradas obligatorias, los secretos, los permisos y las referencias de versión. Los nombres y la documentación claros deben indicar al llamador qué límite está adoptando.

## Cómo funciona en la práctica

El ingeniero auditor abre tres archivos y rastrea cómo llega un repositorio a cada componente. El primer archivo se creó al seleccionar una plantilla de configuración. Su ruta actual es `.github/workflows/ci.yml`, y ahora es un flujo de trabajo ordinario del que es responsable ese repositorio. Ninguna referencia en tiempo de ejecución apunta al flujo de trabajo inicial original.

El segundo archivo contiene una declaración de flujo de trabajo reutilizable:

```yaml
name: Shared release
on:
  workflow_call:
    inputs:
      environment:
        required: true
        type: string
jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
      - run: ./deploy.sh "$ENVIRONMENT"
        env:
          ENVIRONMENT: ${{ inputs.environment }}
```

El llamador tiene una referencia a nivel de trabajo:

```yaml
jobs:
  release:
    uses: media-platform/automation/.github/workflows/release.yml@v2
    with:
      environment: production
```

Esta evidencia indica que se trata de un flujo de trabajo reutilizable. El archivo invocado es responsable de un trabajo y sus pasos. El llamador proporciona la entrada. Ahora, el revisor comprueba quién puede modificar el repositorio referenciado, a qué se resuelve `v2` y si el llamador y el flujo de trabajo invocado usan los permisos previstos. Si se requiere una referencia inmutable más estricta, el equipo puede usar un SHA completo de una confirmación revisada.

El tercer componente tiene metadatos de acción y aparece entre los pasos de un trabajo:

```yaml
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v6
      - uses: ./.github/actions/setup-cli
        with:
          version: '4.2'
      - run: cli-tool test
```

Dentro del directorio de la acción, `action.yml` declara `runs.using: composite` y describe sus pasos. Es una acción compuesta porque el llamador la coloca en `steps`. El trabajo `test` sigue siendo responsable de `runs-on`, y el llamador controla el orden en torno a la extracción del código y el comando de prueba. El revisor confirma que las entradas de la acción se asignan de forma segura y que cualquier ruta de script se resuelve desde el propio directorio de la acción cuando sea necesario.

Use una tabla de seguimiento durante la revisión de incidentes:

| Evidencia encontrada | Clasificación | Consecuencia operativa |
|---|---|---|
| El responsable de mantenimiento eligió un flujo de trabajo en la interfaz de configuración y confirmó el archivo resultante | Plantilla inicial o de la organización | Las ediciones posteriores de la plantilla no actualizan la copia de este repositorio |
| El trabajo contiene una referencia a un archivo en `.github/workflows` | Flujo de trabajo reutilizable | El flujo de trabajo compartido se ejecuta como parte de la ejecución del llamador |
| El paso contiene una referencia a una carpeta con metadatos de acción compuesta | Acción compuesta | Los pasos reutilizados se ejecutan dentro del trabajo del llamador |

Esta clasificación asigna la responsabilidad tras un fallo. Compare un archivo de CI copiado con su plantilla actual. Para un flujo de trabajo reutilizable, inspeccione su revisión y las entradas del llamador. Para una acción compuesta, inspeccione los metadatos, los scripts y el contexto del ejecutor. Errores similares pueden tener responsables distintos.

Antes de estandarizar, decida cuán centralizado debe ser el componente. Las plantillas permiten que los equipos personalicen libremente. Los flujos de trabajo reutilizables comparten trabajos, pero necesitan una interfaz estable y una política de referencias. Las acciones compuestas comparten pasos mientras los llamadores crean sus propios trabajos. Documente quién es responsable del origen y el proceso de cambios.

## Errores frecuentes

- **Llamar plantilla a cada archivo reutilizable.** Compruebe si el archivo se copia durante la configuración o se invoca durante una ejecución.
- **Confundir un paso de acción con un trabajo del flujo de trabajo.** Una acción compuesta pertenece a `steps`; un flujo de trabajo reutilizable pertenece a un trabajo.
- **Esperar que las actualizaciones de las plantillas iniciales se propaguen.** Los repositorios existentes son responsables de las copias confirmadas y deben actualizarlas deliberadamente.
- **Esperar que una acción compuesta cree el grafo completo de trabajos.** El flujo de trabajo que la rodea sigue eligiendo el ejecutor y las dependencias entre trabajos.
- **Ignorar los valores de la interfaz.** Valide las entradas obligatorias, los tipos de datos, el envío de secretos y los resultados en el límite del flujo de trabajo.
- **Suponer que YAML determina el tipo de componente.** Determine el mecanismo a partir de sus metadatos y la ubicación de invocación.

## Enfoque del examen

- Inferir el tipo de componente a partir de un archivo de flujo de trabajo y su llamador.
- Identificar `workflow_call` como la declaración de flujo de trabajo reutilizable.
- Distinguir las llamadas a flujos de trabajo a nivel de trabajo de las llamadas a acciones a nivel de paso.
- Explicar que las plantillas crean copias independientes de flujos de trabajo.
- Elegir una acción compuesta para compartir pasos y un flujo de trabajo reutilizable para compartir trabajos.

## Resumen

- Los flujos de trabajo iniciales ayudan a crear un archivo de flujo de trabajo del que el repositorio es responsable durante la configuración.
- Un flujo de trabajo reutilizable declara `workflow_call` y se referencia desde un trabajo.
- Una acción compuesta declara metadatos compuestos y se referencia desde un paso.
- Las plantillas, los flujos de trabajo y las acciones agrupan distintos niveles de automatización.
- Antes de solucionar problemas, compruebe el punto de invocación, la interfaz, quién es responsable del origen y la referencia.
