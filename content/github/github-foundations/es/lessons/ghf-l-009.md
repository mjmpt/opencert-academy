---
id: ghf-l-009
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.2
lang: es
title: Cree repositorios con una estructura inicial reproducible
summary: Elija la propiedad, la visibilidad, la inicialización y la configuración de plantilla del repositorio para dar a un proyecto nuevo un
  punto de partida fácil de mantener.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-new-repository
  title: Creating a new repository
  checked: '2026-12-13'
  expect:
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
  - You can create a new repository on your personal account or any organization where you have sufficient permissions
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - You can make an existing repository a template
  - Branches created from a template have unrelated histories
- url: https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-branches-in-your-repository
  title: Managing branches in your repository
  checked: '2026-12-13'
  expect:
  - Whenever you propose a change in Git, you create a new branch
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
Un grupo tecnológico sin fines de lucro lanza varios servicios pequeños mantenidos por distintos equipos de voluntarios. Actualmente, cada repositorio nuevo tiene una rama predeterminada diferente, carece de documentación y contiene archivos iniciales inconsistentes. Los responsables del mantenimiento quieren que los proyectos nuevos comiencen con la misma estructura útil, pero que el historial y la propiedad de cada proyecto sigan siendo independientes.
:::

## Lo que necesita saber

### Cree el repositorio con el propietario y la visibilidad previstos

Un repositorio puede pertenecer a una cuenta personal o a una organización en la que quien lo crea tenga permisos suficientes. Antes de crearlo, decida quién debe ser su propietario, quién lo mantendrá y si su contenido es adecuado para la visibilidad seleccionada. Los repositorios públicos están disponibles para todas las personas en internet. Los repositorios privados están limitados al propietario y a las personas a quienes se les concedió acceso, con reglas de acceso específicas de la organización. En GitHub Enterprise Cloud, una organización propiedad de una empresa también puede tener disponible la visibilidad interna. La visibilidad es una configuración importante, así que verifíquela antes de agregar datos reales.

El flujo de creación web permite a un administrador establecer el propietario, el nombre del repositorio, la descripción, la visibilidad y el contenido inicial opcional. Se puede completar de antemano un proyecto nuevo con un README, `.gitignore` y una licencia. Estas opciones facilitan la comprensión del repositorio inicial, pero cada una debe corresponder al proyecto. No se debe seleccionar una licencia a la ligera, y las reglas de exclusión deben ser adecuadas para los artefactos generados y las prácticas de gestión de secretos del proyecto.

Al importar un repositorio existente, evite inicializar archivos en conflicto en el destino. La guía de creación de GitHub advierte que seleccionar elementos opcionales para completar de antemano durante la importación puede causar un conflicto de fusión. Si el repositorio ya tiene un historial local, compruebe primero el algoritmo de hash y elija uno compatible. Los algoritmos de hash no se pueden cambiar una vez creado el repositorio, y los repositorios con algoritmos diferentes no pueden enviar cambios entre sí ni obtener cambios uno del otro.

### Las plantillas copian la estructura, no una línea de desarrollo compartida

Una plantilla de repositorio proporciona una estructura de directorios y archivos reproducible para proyectos nuevos. Un administrador con permisos de administración del repositorio puede marcarlo como plantilla. Una persona con acceso puede generar otro repositorio a partir de ella. De forma predeterminada, el repositorio generado usa la rama predeterminada de la plantilla; quien lo crea puede elegir incluir otras ramas. Una plantilla es adecuada para estructuras iniciales reproducibles, como el esqueleto de un servicio, un sitio de documentación o una tarea de clase.

El historial de un repositorio generado a partir de una plantilla no está relacionado con el de la plantilla. El proyecto nuevo no es una bifurcación con una relación compartida con un repositorio ascendente, y no se pueden abrir solicitudes de incorporación de cambios entre las ramas del repositorio generado y las de la plantilla. Este comportamiento suele ser conveniente para proyectos independientes. Use una bifurcación cuando la intención sea contribuir a un proyecto existente y conservar la relación con él. Use una plantilla cuando la intención sea crear un proyecto nuevo inicializado a partir de archivos reutilizables.

| Necesidad | Opción de creación | Resultado esperado |
|---|---|---|
| Iniciar un servicio independiente nuevo con archivos estándar | Repositorio de plantilla | Repositorio nuevo con estructura copiada e historial no relacionado |
| Contribuir cambios a un proyecto ascendente existente | Bifurcación | Repositorio relacionado destinado a colaborar con el proyecto ascendente |
| Cargar un proyecto que ya tiene historial de Git | Importar repositorio existente | Se transfiere el historial existente; evite inicializar archivos en conflicto |
| Crear manualmente un repositorio pequeño | Repositorio nuevo con archivos iniciales seleccionados | Repositorio nuevo solo con el contenido inicial elegido |

### Las ramas proporcionan líneas de trabajo paralelas

Una rama es una versión paralela del código del repositorio. Permite que los colaboradores propongan cambios sin modificar de inmediato la rama principal. Un equipo suele crear una rama de corta duración para un cambio específico, abrir una solicitud de incorporación de cambios, revisar y probar la propuesta y, luego, fusionarla de acuerdo con las reglas del proyecto. Las ramas forman parte del flujo de trabajo de Git; no son repositorios separados ni establecen por sí solas una política de revisión.

La rama predeterminada del repositorio es la base que se muestra en las visitas habituales y suele ser la rama de destino de las solicitudes de incorporación de cambios. Un administrador del repositorio puede cambiar la rama predeterminada. Los equipos deben elegir un nombre estable para la rama predeterminada y configurar la automatización y la documentación para que coincidan. Eliminar las ramas obsoletas después de la fusión reduce el desorden, pero verifique que una rama se haya fusionado o que ya no sea necesaria antes de quitarla. GitHub permite que los usuarios con acceso de escritura eliminen ramas asociadas con solicitudes de incorporación de cambios cerradas o fusionadas, mientras que las ramas asociadas con solicitudes de incorporación de cambios abiertas no se pueden eliminar mediante ese flujo.

## Cómo funciona en la práctica

La organización sin fines de lucro crea un repositorio inicial llamado `service-template`. Primero, los responsables del mantenimiento agregan un README con los pasos de configuración, un `.gitignore` para los resultados de compilación locales, instrucciones de contribución y una licencia aprobada para su reutilización. Confirman que la plantilla no contenga credenciales, URL privadas ni datos específicos de la organización. Un administrador abre la configuración del repositorio y selecciona la opción de repositorio de plantilla. Los responsables mantienen limpia su rama predeterminada y lista para generar repositorios a partir de ella.

Un nuevo equipo de voluntarios crea un proyecto a partir de esa plantilla. En el flujo de creación del repositorio, seleccionan la organización como propietario, ingresan un nombre único, revisan la visibilidad y eligen la plantilla. Seleccionan Incluir todas las ramas solo si la plantilla mantiene deliberadamente otras ramas útiles. Inspeccionan el resultado antes de invitar a colaboradores. Como el repositorio generado tiene un historial no relacionado, el equipo no espera que las solicitudes de incorporación de cambios se envíen a la plantilla. Las mejoras a la plantilla se hacen directamente en ella y se usan en futuros proyectos generados.

Para un proyecto independiente que debe aportar una corrección a un repositorio de código abierto establecido, el equipo elige una bifurcación. Conserva la relación con el repositorio ascendente, crea una rama de trabajo en la bifurcación y abre una solicitud de incorporación de cambios al repositorio original. La elección depende de la relación de colaboración, no solo de la conveniencia.

Para el nuevo proyecto de voluntarios, el equipo configura su rama predeterminada, crea los directorios `docs/` y `src/`, y usa ramas de corta duración como `docs/install-guide`. Una solicitud de incorporación de cambios describe el cambio y apunta a la rama base elegida. Después de la revisión y las comprobaciones, el equipo la fusiona y elimina la rama de trabajo obsoleta. Si un proceso de lanzamiento depende del nombre de la rama predeterminada, los responsables del mantenimiento actualizan ese proceso cuando cambian la rama predeterminada.

### Revisión antes de la creación

Antes de hacer clic en Crear repositorio, confirme el propietario, el nombre, la visibilidad, la opción de plantilla o importación, los archivos iniciales y el algoritmo de hash cuando importe. Después de la creación, verifique la rama predeterminada, los permisos y la configuración del repositorio. Esta breve revisión permite detectar errores cuando el repositorio todavía está vacío y reduce la posibilidad de exponer archivos o crear automatizaciones basadas en la rama equivocada.

:::predict Cuatro equipos necesitan repositorios independientes con la misma estructura inicial de directorios y guía de contribución. ¿Debe reconstruir cada equipo la estructura a partir de una captura de pantalla?
Usa un repository de plantilla aprobado y revisa quién es propietario y la visibilidad de cada repository nuevo. Comprueba los archivos generados antes de invitar a personas contribuidoras. Una estructura inicial compartida no elimina la necesidad de decidir el acceso de cada proyecto.
:::

:::warning Errores comunes
- **Elegir una plantilla para contribuir a un proyecto ascendente.** Una plantilla crea un historial no relacionado; use una bifurcación si se busca colaborar con el proyecto ascendente.
- **Suponer que una plantilla siempre copia solo la rama predeterminada.** Quien crea el repositorio puede optar por incluir todas las ramas.
- **Completar de antemano una importación con archivos duplicados.** El historial existente puede entrar en conflicto con archivos README o de licencia recién inicializados.
- **Cambiar la visibilidad del repositorio sin revisar su contenido.** La visibilidad pública expone el repositorio a todas las personas en internet.
- **Tratar las ramas como límites de permisos independientes.** Los permisos y las reglas del repositorio siguen aplicándose a todas las ramas.
:::

:::exam-lens Enfoque del examen
- Elija una plantilla para obtener una estructura inicial reproducible y una bifurcación para contribuir a un proyecto ascendente.
- Explique que los repositorios generados a partir de plantillas tienen historiales no relacionados.
- Identifique las decisiones clave al crear un repositorio: propietario, nombre, visibilidad, inicialización y compatibilidad de la importación.
- Describa las ramas como trabajo paralelo y la rama predeterminada como metadatos configurables del repositorio.
:::

## Resumen

- La creación del repositorio comienza con el propietario, el nombre, la visibilidad y el contenido inicial adecuado.
- Las plantillas crean repositorios independientes a partir de una estructura reutilizable; las bifurcaciones conservan la relación con un proyecto ascendente.
- Las ramas aíslan el trabajo propuesto hasta su revisión y fusión.
- Verifique la visibilidad, la opción de historial y la configuración de las ramas antes de invitar a colaboradores.
