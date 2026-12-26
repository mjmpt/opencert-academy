---
id: ghactions-l-024
exam: github-actions
objective_ids:
- gha-actions-5
lang: es
title: Elegir un modelo de distribución de acciones
summary: Adapte la distribución privada, pública o en Marketplace al público, el modelo de acceso y el proceso de publicación.
origin: ai-draft
sources:
- url: https://docs.github.com/en/actions/creating-actions/about-custom-actions
  title: About custom actions
  checked: '2026-12-13'
  expect:
  - your repository must be public
  - Actions can run directly on a machine or in a Docker container
- url: https://docs.github.com/en/actions/creating-actions/publishing-actions-in-github-marketplace
  title: Publishing actions in GitHub Marketplace
  checked: '2026-12-13'
  expect:
  - action.yml
  - GitHub Marketplace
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
Una empresa de software ha creado una acción que aplica etiquetas estándar y valida los metadatos de las versiones. Tres grupos quieren usarla: equipos de la misma organización, repositorios de socios seleccionados y clientes sin relación con la empresa. La persona responsable de la plataforma debe elegir cómo distribuirla para cada uso, sin suponer que una publicación en Marketplace hace público el código privado ni que un repositorio público concede acceso a dependencias exclusivas de la empresa.
:::

## Lo que necesita saber

### La distribución empieza por el público

Una acción es una automatización reutilizable descrita mediante metadatos e implementada en JavaScript, Docker o pasos compuestos. Su modelo de distribución determina quién puede descubrir y acceder a su código fuente. Un repositorio público es una opción sencilla cuando se pretende permitir una reutilización amplia y una revisión transparente. Los consumidores pueden hacer referencia al repositorio y a una versión o confirmación. La disponibilidad pública también significa que cualquiera puede inspeccionar el código fuente de la acción y la documentación asociada, por lo que no se deben incluir credenciales, puntos de conexión internos ni detalles de implementación patentados.

Un repositorio privado mantiene restringido el acceso al código fuente, pero el comportamiento del acceso depende de dónde se utilice la acción. Dentro de una organización, las acciones de repositorios privados pueden permitir la reutilización interna cuando la organización y la configuración de acceso del repositorio lo permiten. No todas las acciones privadas quedan automáticamente disponibles para todos los repositorios por el mero hecho de existir. Confirme la política de la organización, la visibilidad del repositorio y los permisos del flujo de trabajo que consume la acción. Para compartir una acción fuera de la organización propietaria, el acceso privado requiere un mecanismo de acceso compatible y configurado deliberadamente. No debe tratarse como un canal de distribución pública general.

GitHub Marketplace es un canal de descubrimiento y publicación de acciones públicas que cumplen los requisitos. Una publicación en Marketplace no convierte el repositorio subyacente en contenido privado, y para publicar se necesita un repositorio que cumpla los requisitos de Marketplace. Para que la acción aparezca automáticamente, el archivo de metadatos debe estar en la raíz del repositorio. Mantenga alineados la publicación, el repositorio del código fuente, las etiquetas de versión y la información de soporte. La publicación resulta útil cuando usuarios externos necesitan encontrar y evaluar una acción reutilizable. No es necesaria para todas las acciones públicas.

### Ubicación del repositorio y referencias

Los consumidores invocan una acción especificando una referencia al repositorio y, a veces, una ruta dentro de este. La referencia elegida debe permitir una gestión deliberada de los cambios. Una referencia a una rama mutable puede cambiar cuando los responsables actualizan el código. Una etiqueta de versión comunica un límite de versión, mientras que un SHA de confirmación completo identifica una revisión inmutable del contenido del repositorio. Las pautas de seguridad para quienes invocan acciones pueden exigir fijar las acciones de terceros mediante SHA de confirmación completos. El publicador debe documentar las versiones compatibles y publicar los cambios de manera que los usuarios puedan revisar qué se modificó.

Un repositorio de acciones puede contener documentación, pruebas y notas de la versión junto con los metadatos y la implementación. Si un repositorio contiene varias acciones en subdirectorios, cada acción tiene su propia ubicación de metadatos y quienes la invocan usan una referencia de ruta. Los requisitos para aparecer automáticamente en Marketplace son distintos: la acción que se desea publicar debe tener sus metadatos en la raíz del repositorio. Organice los repositorios según el público y el modelo de mantenimiento. No distribuya copias casi idénticas entre varios repositorios salvo que exista una razón clara de propiedad o compatibilidad.

### Requisitos y mantenimiento de Marketplace

Antes de publicar, consulte las instrucciones actuales de Marketplace para conocer los requisitos previos y los metadatos obligatorios. El proceso de publicación solicita al propietario que seleccione un repositorio y proporcione los detalles de la publicación. Use un nombre y una descripción que expliquen la tarea, y clasifique la acción con categorías adecuadas. Aceptar los términos forma parte del proceso de publicación. El repositorio debe exponer los metadatos de la acción en la ubicación que espera Marketplace. Estas comprobaciones hacen que la publicación sea comprensible, pero no demuestran que la acción sea segura ni que reciba mantenimiento.

El publicador sigue siendo responsable del soporte y de las versiones. Mantenga un registro de cambios o notas de la versión, pruebe los entornos de ejecución compatibles y comunique los cambios incompatibles. Revise las incidencias y los informes de seguridad. Una publicación en Marketplace puede atraer usuarios que no pueden inspeccionar todos los detalles de la implementación antes de usarla, así que limite los permisos y documente el acceso a la red, las entradas, las salidas y los efectos secundarios. Evite incorporar credenciales de larga duración. Si la acción necesita acceso a la nube, prefiera un diseño de federación de corta duración cuando sea compatible y permita que el repositorio consumidor proporcione su propio contexto de autorización.

### Comparación de los modelos

| Modelo | Público adecuado | Principal consideración operativa |
|---|---|---|
| Acción de repositorio privado | Equipos internos controlados | Configure la visibilidad y el acceso de cada consumidor |
| Acción de repositorio público | Cualquier persona que pueda acceder al contenido público de GitHub | El código fuente puede inspeccionarse públicamente; publique referencias estables y documentación |
| Publicación en Marketplace | Usuarios externos que descubren una acción pública apta | La publicación tiene requisitos y genera una expectativa continua de soporte |

Estas opciones no siempre son excluyentes. Una acción pública también puede publicarse en Marketplace. Una acción privada puede compartirse dentro de una empresa sin publicarse en Marketplace. El equipo debe elegir el modelo más restringido que aún sirva al público previsto y documentar cómo pueden obtenerla y actualizarla los consumidores.

## Cómo funciona en la práctica

El equipo de plataforma divide la solicitud según el público. La acción interna de etiquetado permanece en un repositorio privado de la organización. Los administradores de la organización confirman que los repositorios autorizados pueden acceder al código fuente y que la política de flujos de trabajo permite hacer referencia a la acción. El equipo proporciona a los flujos de trabajo consumidores una referencia versionada y prueba el acceso desde un repositorio representativo antes del despliegue. Evita hacer referencia a la rama predeterminada en producción porque eso haría que las actualizaciones fueran implícitas.

Para los equipos asociados que deben inspeccionar la implementación, pero no necesitan código exclusivo de la empresa, el equipo publica un repositorio de acciones público independiente. Este incluye un `action.yml` en la raíz, ejemplos de uso, pruebas y notas de la versión. Antes de hacerlo público, el equipo revisa el repositorio para detectar secretos y puntos de conexión internos. Etiqueta una versión inicial y registra el SHA de confirmación completo correspondiente para los consumidores que necesiten fijar una revisión inmutable. La actualización de la acción implica un cambio de código revisado, pruebas, una nueva versión y la comunicación a los consumidores.

Para facilitar el descubrimiento general, el equipo envía la acción pública apta a Marketplace. Confirma que los metadatos estén en la raíz y completa los detalles de la publicación. Después de publicarla, el equipo supervisa las incidencias y las versiones. Los usuarios pueden descubrir la acción allí, pero sus flujos de trabajo siguen haciendo referencia al repositorio y a la versión o confirmación elegida. El descubrimiento en Marketplace no elimina la necesidad de revisar los permisos, el código fuente y los cambios.

Un archivo de metadatos de repositorio útil tiene un nombre y una descripción claros, entradas tipadas, salidas declaradas cuando corresponda y una declaración del entorno de ejecución compatible. No debe solicitar un token salvo que la tarea lo necesite. Si lo necesita, explique los permisos mínimos requeridos y si quien invoca la acción puede proporcionar un token con un alcance más limitado. No use una insignia de Marketplace como sustituto de una revisión de seguridad. Antes de adoptarla, la organización consumidora puede revisar a los responsables, el código fuente, los permisos, el historial de versiones y el comportamiento de las dependencias.

El proceso de publicación debe preservar la compatibilidad. Para una corrección que no interrumpa la compatibilidad, publique una nueva referencia de nivel de parche de acuerdo con la política declarada del proyecto. Para un cambio de comportamiento que requiera modificaciones por parte de los consumidores, documente la migración y proporcione una nueva referencia principal. Los consumidores deciden cuándo actualizar, por eso son importantes las referencias inmutables y las notas de la versión claras. Una acción interna privada puede usar un despliegue coordinado, pero el equipo propietario sigue necesitando saber qué repositorios han adoptado el cambio.

Durante una incidencia, identifique la referencia exacta de la acción que utilizó la ejecución fallida. El nombre de Marketplace por sí solo no basta para reconstruir qué código se ejecutó. El archivo del flujo de trabajo y los metadatos de ejecución identifican el repositorio y la referencia. Si se ha movido una etiqueta, una referencia a una confirmación completa ofrece un registro más fiable de la revisión del código. Mantenga un registro de las referencias aprobadas para los flujos de trabajo de despliegue críticos y revise los cambios inesperados antes de volver a ejecutarlos.

:::predict Evidencia: los equipos internos necesitan la action, algunos repositorios de partners necesitan acceso controlado y clientes no relacionados deberían descubrir otra herramienta reutilizable; la action contiene dependencias exclusivas de la empresa. ¿Qué decisión de distribución mantiene explícito el límite de cada audiencia?
Respuesta: usa un repository privado con acceso aprobado para consumidores internos y seleccionados, y publica una action pública separada solo si su source y dependencias son adecuados para acceso amplio; una ficha en Marketplace no concede acceso a dependencias privadas.
:::

:::warning Errores habituales
- **Suponer que Marketplace es necesario para reutilizar una acción.** Una referencia a un repositorio permite reutilizarla sin publicarla en Marketplace.
- **Tratar un repositorio privado como si fuera accesible automáticamente.** Verifique explícitamente la política de la organización y el acceso de los consumidores.
- **Publicar material interno en un repositorio público de acciones.** Revise el código fuente, los ejemplos, los puntos de conexión y el historial para detectar información confidencial.
- **Poner los metadatos solo en un subdirectorio y esperar que la acción aparezca automáticamente en Marketplace.** Si sigue el proceso de Marketplace, coloque los metadatos de publicación en la raíz del repositorio.
- **Usar una referencia móvil para una dependencia de producción controlada.** Siga la política de fijación de versiones del consumidor y registre la revisión seleccionada.
- **Creer que una publicación en Marketplace certifica la seguridad.** Revise el código, los permisos, los responsables, las dependencias y el historial de versiones.
:::

:::exam-lens Enfoque del examen
- Asocie un repositorio privado con la reutilización interna controlada y valide el acceso de los consumidores.
- Reconozca que un repositorio público expone el código fuente a un público amplio.
- Distinga el alojamiento de acciones públicas del descubrimiento en Marketplace.
- Identifique el requisito de metadatos en la raíz para publicar en Marketplace.
- Explique por qué la publicación sigue requiriendo control de versiones, documentación y mantenimiento.
:::

## Resumen

- Elija la distribución según los consumidores previstos y la visibilidad del código fuente.
- Las acciones privadas necesitan una configuración de acceso explícita para los repositorios consumidores.
- Una acción pública se puede reutilizar sin aparecer en Marketplace.
- Marketplace ofrece descubrimiento para las acciones públicas aptas, sujeto a requisitos del repositorio y de los metadatos.
- Las referencias estables, las notas de la versión, las pruebas y el soporte siguen siendo responsabilidad del publicador.
