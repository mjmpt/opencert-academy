---
id: ghf-l-036
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.6
lang: es
title: Elija una vía de colaboración que preserve el contexto
summary: La búsqueda, Explore, los temas y los archivos README ayudan a las personas a descubrir repositorios.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/creating-and-managing-repositories/creating-a-template-repository
  title: Creating a template repository
  checked: '2026-12-13'
  expect:
  - same directory structure, branches, and files
- url: https://docs.github.com/en/pull-requests/reference/forks
  title: Forks
  checked: '2026-12-13'
  expect:
  - A branch is part of one repository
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
Un grupo de ingeniería de datos quiere que otros equipos prueben una biblioteca, inicien proyectos similares y aporten correcciones al repositorio de origen. El propietario del repositorio debe elegir entre las opciones de descubrimiento, una plantilla y una bifurcación. La elección afecta a cómo encuentran el trabajo los equipos y a la relación entre sus cambios y el repositorio de origen.
:::

## Lo que necesita saber

### Repositorios fáciles de descubrir

GitHub permite descubrir repositorios mediante Explore, la búsqueda, los temas, las estrellas y el seguimiento de personas u organizaciones. La búsqueda resulta útil cuando un usuario tiene en mente un tema específico; Explore permite una exploración más amplia. Los temas clasifican los repositorios según una tecnología o un propósito. Un archivo README explica qué hace el proyecto y cómo empezar. Descubrir un repositorio no concede acceso: una persona puede encontrarlo y, aun así, no tener permiso para leerlo. La visibilidad y el acceso siguen siendo decisiones distintas.

### Plantillas para una estructura inicial

Un repositorio de plantilla proporciona una copia inicial de los archivos y la estructura de directorios para un repositorio nuevo. Un administrador puede marcar un repositorio existente como plantilla. Las personas con acceso pueden generar un repositorio a partir de ella y elegir si desean incluir otras ramas. Una plantilla resulta útil para crear estructuras estandarizadas de servicios, archivos de directivas o flujos de trabajo de ejemplo. Un repositorio generado es un nuevo punto de partida, no una rama de contribución continua. El historial de Git entre la plantilla y el repositorio generado no está relacionado, por lo que las solicitudes de incorporación de cambios no se combinan entre ellos.

### Bifurcaciones para contribuir

Una bifurcación es un repositorio independiente conectado a un repositorio de origen. Tiene sus propias ramas y su propio espacio de colaboración, a la vez que conserva una relación útil para proponer cambios al repositorio de origen. Una bifurcación es adecuada cuando quien contribuye no tiene acceso de escritura directo o necesita un espacio de trabajo independiente. En cambio, una rama permanece dentro del mismo repositorio y comparte su configuración y espacio de colaboración. Las directivas de bifurcación pueden restringir dónde se crean las bifurcaciones. Revise cuidadosamente la visibilidad y el comportamiento de la red, especialmente en el caso de repositorios privados o confidenciales.

### Seleccione según la relación deseada

Elija una plantilla cuando el objetivo sea crear muchos proyectos independientes con una estructura común. Elija una bifurcación cuando el objetivo sea modificar un proyecto existente y ofrecer cambios a su repositorio de origen. Use una rama cuando una persona autorizada contribuya directamente en el mismo repositorio. Mejore las opciones de descubrimiento cuando las personas no puedan encontrar un proyecto útil. Estas opciones resuelven distintos problemas de coordinación, así que primero determine si el nuevo trabajo debe heredar una estructura inicial, contribuir al repositorio de origen o compartir el mismo repositorio.

### Reutilización segura

Antes de crear una plantilla o una bifurcación, revise la configuración incluida, los secretos, los datos de ejemplo y las licencias. Una plantilla puede propagar valores predeterminados obsoletos a muchos proyectos. Según la visibilidad y las directivas, una bifurcación puede exponer el historial del repositorio a su propietario y a otros repositorios de la red. Documente quiénes son las personas responsables del mantenimiento y qué actualizaciones se esperan. Para el trabajo interno, confirme las reglas de visibilidad y bifurcación de la empresa. La colaboración debe ampliar la participación sin aumentar involuntariamente el acceso a información confidencial.

## Cómo funciona en la práctica

Un equipo de servicios busca un cliente de registro existente y encuentra un repositorio con un archivo README útil y un tema pertinente. Antes de adoptarlo, revisa la licencia, el mantenimiento reciente y las instrucciones del proyecto. Para un nuevo servicio que necesita el mismo diseño de directorios estándar, genera un repositorio a partir de la plantilla aprobada. Para corregir el cliente compartido, una persona colaboradora crea una rama si tiene autorización, o trabaja en una bifurcación y propone una solicitud de incorporación de cambios al repositorio de origen.

La persona responsable del mantenimiento etiqueta la plantilla con un propietario y una fecha de revisión para evitar que futuros proyectos hereden configuraciones obsoletas. El repositorio del cliente documenta cómo contribuir. Antes de empezar el trabajo, el equipo comprueba la visibilidad del repositorio y la directiva de bifurcación. Así se mantiene diferenciada la creación de proyectos independientes de la contribución al repositorio de origen.

| Necesidad | Función de GitHub adecuada | Relación con el origen |
|---|---|---|
| Iniciar un proyecto independiente | Plantilla | Nuevo repositorio con un historial no relacionado |
| Proponer cambios al repositorio de origen | Bifurcación | Repositorio independiente conectado al repositorio de origen |
| Coordinar trabajo autorizado | Rama | Mismo repositorio |

### Señales de descubrimiento y evaluación

Encontrar un repositorio es solo el primer paso. Lea su archivo README, revise su licencia y actividad reciente, e identifique a las personas responsables del mantenimiento antes de depender de él. Los resultados de búsqueda y los temas ayudan a acotar las opciones, mientras que las estrellas permiten guardar elementos para revisarlos más adelante. Seguir a una organización o persona puede mostrar actividad de grupos cuyo trabajo sea pertinente. Estas señales facilitan la exploración, pero ninguna garantiza calidad, seguridad ni compatibilidad. El equipo debe evaluar si el repositorio se ajusta a sus necesidades técnicas y de soporte.

Si un repositorio no se puede descubrir, mejore su descripción y documentación antes de duplicar su código. Use temas pertinentes que describan la tecnología o el propósito del proyecto. Explique cuál es la versión actual y cómo contribuir. Una organización también puede documentar dónde se encuentran los proyectos comunes. Los mecanismos de descubrimiento ayudan a encontrar repositorios a los que las personas ya tienen acceso; no anulan las reglas de visibilidad. Si un colega ve un resultado de búsqueda, pero no puede abrirlo, el propietario del repositorio debe revisar los permisos en lugar de suponer que la búsqueda no funciona.

### Las plantillas conservan un patrón inicial

Las plantillas son adecuadas cuando los equipos deben empezar con los mismos archivos, pero luego tener historiales de proyecto independientes. Por ejemplo, una empresa puede ofrecer una plantilla de servicio con una estructura de documentación aprobada, archivos de flujo de trabajo y convenciones de propiedad del código. Una plantilla no debe incluir secretos ni valores específicos de un entorno que todas las personas que la adopten deban recordar reemplazar. Haga evidentes las sustituciones necesarias y valide el proyecto generado en un entorno seguro.

Una plantilla no es un administrador de paquetes y no mantiene automáticamente sincronizados los repositorios generados con los cambios posteriores de la plantilla. Si cambia una estructura compartida, los propietarios de los repositorios existentes quizá necesiten un proceso de actualización planificado. Por eso conviene usar plantillas para convenciones iniciales estables y paquetes o flujos de trabajo reutilizables para componentes que deban recibir actualizaciones continuas. Elegir el mecanismo adecuado evita suponer que la generación de una plantilla crea un vínculo activo.

### Las bifurcaciones conservan la relación con el repositorio de origen

Una bifurcación proporciona a quien contribuye un repositorio independiente y conserva una conexión con el proyecto de origen. Esa persona puede realizar cambios sin acceso de escritura directo al repositorio de origen y proponerlos para su revisión. Una bifurcación tiene su propia configuración y espacio de colaboración. Una rama es distinta porque existe dentro del mismo repositorio y sigue la configuración de ese repositorio. La elección depende de los permisos y del grado de aislamiento deseado.

El comportamiento de las bifurcaciones tiene implicaciones de seguridad. Las directivas pueden restringir si se permite bifurcar un repositorio y dónde. Las bifurcaciones públicas son públicas, y los datos de Git se comparten dentro de las redes de repositorios. El comportamiento de las bifurcaciones privadas depende de la visibilidad del repositorio de origen, las reglas de la organización y la pertenencia. Antes de permitir bifurcaciones para trabajos confidenciales, confirme quién puede acceder a ellas y cómo se gestionan los cambios de acceso. No dé por sentado que eliminar una bifurcación borra todas las copias de los datos de Git de una red.

### Secuencia sencilla para decidir

Primero, determine si el objetivo es encontrar un proyecto existente, iniciar un proyecto independiente o contribuir un cambio al repositorio de origen. Use la búsqueda, Explore y los temas para descubrir repositorios. Use una plantilla para un proyecto independiente con una estructura estándar. Use una bifurcación cuando la contribución necesite un repositorio independiente conectado al repositorio de origen. Use una rama para el trabajo autorizado en el mismo repositorio. Después, compruebe la directiva de acceso, la visibilidad y la propiedad. Esta secuencia vincula la elección de la herramienta con la relación de colaboración, en vez de elegir una función por costumbre.

:::predict Evidencia: los ingenieros necesitan tanto una estructura inicial para un servicio nuevo como una corrección a una biblioteca compartida; un equipo tiene autorización de escritura en el repository de la biblioteca y otro no. ¿Qué mecanismo de colaboración encaja con cada tarea?
Respuesta: genera un repository nuevo desde la plantilla para el servicio independiente y usa una rama en el repository de la biblioteca compartida si hay autorización, o un fork para proponer la corrección upstream si no hay acceso de escritura directo.
:::

:::warning Errores comunes
- **Usar una plantilla para contribuir al repositorio de origen.** Use una bifurcación o una rama.
- **Usar una bifurcación como estructura inicial de un proyecto.** Las plantillas proporcionan archivos iniciales reutilizables.
- **Suponer que descubrir un repositorio concede acceso.** Compruebe la visibilidad y los permisos.
- **Copiar valores predeterminados obsoletos en las plantillas.** Revise periódicamente el contenido y la propiedad.
:::

:::exam-lens Enfoque del examen
- Distinga una plantilla de una bifurcación y una rama.
- Seleccione funciones de descubrimiento para encontrar trabajo.
- Tenga en cuenta la visibilidad y las directivas al reutilizar repositorios.
:::

## Resumen

- La búsqueda, Explore, los temas y los archivos README ayudan a las personas a descubrir repositorios.
- Las plantillas crean puntos de partida independientes.
- Las bifurcaciones permiten trabajar con conexión a un repositorio de origen.
- Las ramas mantienen el trabajo autorizado en el mismo repositorio.
