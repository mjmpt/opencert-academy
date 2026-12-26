---
id: ghf-l-021
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-4.5
lang: es
title: Use github.dev para realizar ediciones ligeras en repositorios
summary: Compare el editor del navegador con Codespaces para decidir cuándo las ediciones ligeras de archivos no requieren cómputo remoto.
origin: ai-draft
sources:
- url: https://docs.github.com/en/codespaces/the-githubdev-web-based-editor
  title: Using VS Code for the Web from GitHub (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - The editor doesn’t clone the repository
  - The editor doesn’t clone the repository
- url: https://docs.github.com/en/codespaces/about-codespaces/what-are-codespaces
  title: What are GitHub Codespaces? (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - connect to your codespaces from your browser
  - A codespace is a development environment that's hosted in the cloud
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
Un responsable de versiones detecta un error tipográfico en una guía de implementación mientras revisa una solicitud de incorporación de cambios desde una tableta. La corrección es una breve edición de Markdown y no es necesario ejecutar ninguna compilación ni prueba. El responsable quiere preparar el cambio en un navegador, pero debe saber cuándo ese editor no es suficiente para el trabajo de desarrollo real.
:::

## Lo que necesita saber

### La edición en el navegador y el cómputo remoto resuelven problemas distintos

Al abrir un repositorio en `github.dev` se inicia VS Code for the Web, un editor ligero que se ejecuta en el navegador. Admite la navegación por repositorios, la edición de archivos, el resaltado de sintaxis, la búsqueda y las acciones de control de código fuente. Puede abrirlo con la tecla de punto mientras consulta un repositorio o una solicitud de incorporación de cambios, o cambiar el host en la URL de `github.com` a `github.dev`.

El editor se ejecuta en el entorno aislado del navegador. No clona el repositorio en un directorio de trabajo local, y las ediciones permanecen en el almacenamiento local del navegador hasta que se confirman. Este detalle importa durante la respuesta a incidentes o al cambiar de dispositivo: el trabajo no confirmado en el navegador no es un cambio compartido duradero. Confirme los cambios con regularidad y verifique que la confirmación aparezca en la rama prevista.

VS Code for the Web es adecuado cuando la tarea consiste en leer, revisar o realizar una pequeña edición que no requiere ejecución. No proporciona un terminal integrado ni recursos de cómputo asociados. No puede utilizarlo para ejecutar un conjunto local de pruebas, compilar una aplicación ni depurar un proceso que requiera dependencias del proyecto.

### Codespaces añade una máquina de desarrollo configurada

GitHub Codespaces crea un entorno alojado en la nube en una máquina virtual con un contenedor de desarrollo. Ese entorno dispone de recursos de cómputo y un terminal donde un desarrollador puede compilar, ejecutar y depurar una aplicación. La configuración del contenedor de desarrollo de un repositorio puede proporcionar el entorno de ejecución y las herramientas esperadas, aunque el aprovisionamiento puede tardar unos minutos.

Ambas experiencias pueden conectar al usuario con el trabajo en el repositorio, pero tienen propósitos distintos. Un editor web es inmediato y ligero. Codespaces proporciona una máquina de desarrollo remota. Elija según si el trabajo requiere ejecución, no según si el usuario está en un navegador. Codespaces también está disponible a través de Visual Studio Code y GitHub CLI, por lo que su uso no se limita al navegador.

### El control de código fuente sigue siendo importante

El editor del navegador proporciona una vista de Control de código fuente para preparar y confirmar ediciones. La documentación explica que el trabajo se guarda en el almacenamiento local del navegador hasta que se confirma. Por lo tanto, una edición no equivale a una solicitud de incorporación de cambios ni a una confirmación enviada. Siga el proceso de revisión del repositorio y asegúrese de que la rama y el destino sean correctos antes de confirmar los cambios o crear una solicitud de incorporación de cambios.

Un entorno de edición ligera también tiene límites en cuanto a extensiones. Solo aparecen y se pueden instalar las extensiones compatibles con la Web. Si un flujo de trabajo depende de una extensión que requiere un proceso nativo, o de compiladores y servicios personalizados, utilice Codespaces o un entorno de desarrollo local.

## Cómo funciona en la práctica

Para corregir el error tipográfico de la guía, el responsable de versiones abre la solicitud de incorporación de cambios en GitHub y presiona `.`. Se abre VS Code for the Web en el navegador. Edita el archivo Markdown, inspecciona el diff en Control de código fuente, prepara el archivo, escribe un mensaje de confirmación y confirma los cambios en la rama correspondiente. El proceso de revisión habitual del repositorio determina luego si ese cambio se integra.

Si el mismo cambio también modifica un ejemplo de código y debe superar una comprobación de formato, el responsable debe usar Codespaces o un entorno local. Un Codespace puede abrir el mismo repositorio y la misma rama, proporcionar un terminal y ejecutar los comandos del proyecto. Si el proyecto tiene un contenedor de desarrollo, esa configuración puede preparar las herramientas necesarias. Así, quien revisa obtiene evidencia de que el código realmente se ejecuta y no solo de que el texto parece correcto.

## Comparación

| Capacidad | VS Code for the Web en github.dev | GitHub Codespaces |
| --- | --- | --- |
| Inicio | Se abre rápidamente desde un repositorio o una solicitud de incorporación de cambios | Aprovisiona o reanuda un entorno en la nube |
| Cómputo | Sin recursos de cómputo asociados | Máquina virtual y contenedor dedicados |
| Terminal y ejecución de código | Sin terminal integrado para ejecutar el proyecto | El terminal permite compilar, ejecutar y depurar |
| Extensiones | Subconjunto compatible con la Web | La mayoría de las extensiones de Visual Studio Code Marketplace |
| Tarea adecuada | Revisión o edición ligera de archivos | Desarrollo que requiere herramientas, ejecución o depuración |

Antes de editar, determine qué evidencia requiere la tarea. Para un error tipográfico en la documentación, puede bastar con un diff revisado. Una corrección de código generalmente requiere resultados de pruebas de un entorno capaz de ejecutarlas. Así se evita confundir un editor práctico con una estación de trabajo de desarrollo completa.

### Proteja el cambio mediante el flujo de trabajo habitual

El editor web reduce el esfuerzo necesario para realizar una pequeña edición, pero los controles de colaboración del repositorio siguen siendo importantes. El usuario debe inspeccionar el diff para detectar modificaciones no relacionadas, confirmar la rama y seguir las revisiones requeridas de las solicitudes de incorporación de cambios. Editar un archivo en un editor no equivale a obtener aprobación. Una confirmación registra un cambio, mientras que las reglas de protección de ramas y revisión determinan cómo avanza hacia la rama predeterminada.

El almacenamiento local del navegador es una ubicación temporal de trabajo. Si se borra el perfil del navegador, se reemplaza el dispositivo o el usuario cambia a otro navegador, es posible que los cambios no confirmados no estén disponibles. La práctica segura consiste en confirmar el trabajo útil antes de abandonar la sesión. Para un cambio más amplio, una solicitud de incorporación de cambios ofrece a quienes revisan un lugar duradero donde conversar sobre las ediciones propuestas y las comprobaciones que deben superarse.

El editor web es útil para la documentación, los pequeños cambios de configuración y la inspección del código fuente. Puede servir para editar más de un archivo, pero el tamaño de la tarea no es el factor decisivo. La pregunta decisiva es si el trabajo requiere herramientas que no están disponibles en el navegador. Editar varias páginas Markdown puede seguir siendo una tarea ligera. Cambiar un programa y validar su comportamiento requiere un terminal y un entorno de ejecución, así que utilice Codespaces u otra máquina de desarrollo.

Hay una forma práctica de recuperarse si se eligió el editor equivocado. Conserve cualquier trabajo confirmado y luego abra el mismo repositorio o la misma solicitud de incorporación de cambios en Codespaces para continuar con un terminal. A la inversa, si Codespaces no está disponible o tarda en aprovisionarse, a menudo puede preparar una pequeña edición que no requiera ejecución en el editor web. Las herramientas pueden complementarse siempre que la rama y el historial de confirmaciones permanezcan claros.

Una lista práctica de comprobación pregunta: ¿debo ejecutar código, usar un terminal, instalar una extensión nativa o depurar un proceso? Si la respuesta es sí, elija Codespaces o un entorno de desarrollo local. Si la tarea consiste en inspeccionar o realizar una pequeña edición, github.dev suele ser suficiente. Después, compruebe si el trabajo se ha confirmado y revisado. Así se distingue la comodidad del editor del control de cambios.

### Diagnóstico práctico: elegir el límite del editor según el trabajo

La tarea de la persona responsable del release en una tablet es una pequeña corrección Markdown y no requiere build. github.dev encaja con esa edición ligera en navegador. Si el mismo cambio requiere ejecutar la suite de pruebas, inspeccionar una base de datos local o usar un toolchain runtime, el editor de navegador por sí solo no proporciona el environment completo de desarrollo del proyecto. La persona responsable debe pasar a un codespace u otro flujo local admitido para ese trabajo, en vez de suponer que guardar el cambio lo validó.

Antes de commitear, confirma el archivo editado y revisa el diff. Sigue el proceso de rama y pull request del repository incluso si el cambio es pequeño. Una edición rápida en navegador reduce el esfuerzo de configuración, pero no evita revisión, checks ni permisos de repository. Las instrucciones del equipo deben distinguir claramente la comodidad de edición de la necesidad de cómputo.

:::predict Evidencia: una persona responsable en una tablet debe corregir un error tipográfico en una guía de despliegue; no hace falta ejecutar build ni pruebas. Otra solicitud pide ejecutar la suite de integración por línea de comandos del repository. ¿Qué límite de editor corresponde a cada tarea?
Usa github.dev para la pequeña corrección Markdown porque solo necesita edición ligera en navegador. Usa un codespace u otro environment de desarrollo admitido para la suite de integración, que necesita runtime y ejecución de comandos del proyecto. Revisa y valida cada cambio según la política del repository.
:::

:::warning Errores frecuentes
- Elegir github.dev para una tarea que requiere un terminal. Utilice Codespaces o un entorno local para ejecutar código.
- Suponer que las ediciones en el navegador se confirman automáticamente. Revise y confirme el diff.
- Cerrar la pestaña antes de confirmar los cambios. El almacenamiento local del navegador no sustituye una confirmación guardada en el repositorio.
- Esperar que todas las extensiones de escritorio funcionen en el navegador. Compruebe si la extensión admite la ejecución en la Web.
- Tratar un Codespace como si fuera solo un editor. También proporciona recursos de cómputo remoto y un terminal.
:::

:::exam-lens Enfoque del examen
- Elija github.dev para las ediciones ligeras y la navegación por repositorios.
- Elija Codespaces cuando la tarea requiera un terminal, recursos de cómputo, compilación, ejecución o depuración.
- Reconozca que el trabajo en el navegador se almacena localmente hasta que se confirma.
- Compare la rapidez de inicio y la compatibilidad con extensiones con los recursos de cómputo disponibles en Codespaces.
:::

## Resumen

- github.dev es VS Code for the Web, un editor ligero para el navegador.
- No proporciona recursos de cómputo asociados ni un terminal para el proyecto.
- El trabajo no confirmado permanece en el almacenamiento local del navegador hasta que se confirma.
- Codespaces proporciona una máquina virtual remota y un contenedor de desarrollo.
- Elija el entorno según si necesita ejecutar, probar o depurar código.
