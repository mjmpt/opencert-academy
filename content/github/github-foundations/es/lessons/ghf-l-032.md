---
id: ghf-l-032
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-7.2
lang: es
title: Encontrar una forma útil de contribuir
summary: Describa cómo las funciones de GitHub ayudan a las personas a descubrir proyectos de código abierto, conocer las expectativas de los
  proyectos y realizar contribuciones que las personas responsables del mantenimiento puedan evaluar.
origin: ai-draft
sources:
- url: https://docs.github.com/en/get-started/exploring-projects-on-github
  title: Exploring projects on GitHub
  checked: '2026-12-13'
  expect:
  - Discover interesting projects on GitHub
  - contribute to open source by collaborating with other people
- url: https://docs.github.com/en/discussions/collaborating-with-your-community-using-discussions/collaborating-with-maintainers-using-discussions
  title: Collaborating with maintainers using discussions
  checked: '2026-12-13'
  expect:
  - contribute to the goals, plans, health, and community
  - open forum for conversation among maintainers and the community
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
Una agencia de transporte municipal encuentra una pequeña herramienta de código abierto que convierte alertas de servicio a formatos accesibles. Una analista quiere ayudar a mejorar una guía de configuración confusa, mientras que un ingeniero ha identificado un defecto reproducible. El proyecto tiene incidencias públicas y directrices de contribución, pero ninguno de los empleados ha trabajado antes con las personas responsables del mantenimiento.
:::

## Lo que necesita saber

### El descubrimiento es un punto de partida
GitHub ofrece formas de descubrir repositorios, temas y comunidades. Explore puede mostrar proyectos populares o pertinentes, mientras que la búsqueda ayuda a delimitar los resultados a una tecnología o un tema. Las estrellas permiten guardar repositorios y temas para volver a consultarlos. Estas funciones ayudan a encontrar proyectos, pero la popularidad no demuestra calidad, seguridad ni idoneidad. El equipo debe revisar la actividad reciente, la documentación, las versiones, la gestión de incidencias, la licencia y la adecuación a sus propios requisitos.

Un proyecto es más que sus archivos de código fuente. Su README puede explicar el propósito y la configuración. Las directrices de contribución pueden definir cómo informar de errores, dar formato a un cambio, ejecutar pruebas o comunicarse con las personas responsables del mantenimiento. Las incidencias pueden revelar defectos conocidos y trabajo planificado. Las discusiones pueden ser un lugar más adecuado para una pregunta abierta o una propuesta. El punto de entrada correcto depende de las instrucciones del proyecto y del tipo de contribución.

### Facilite la revisión de las contribuciones
Una contribución útil comienza con un problema claro. Para informar de un defecto, incluya la versión, el entorno, los pasos para reproducirlo, el resultado esperado y el resultado observado. Elimine credenciales, datos privados y registros no relacionados. Para un cambio en la documentación, identifique la tarea de quien la lee y el paso que falla actualmente. Una propuesta pequeña y específica es más fácil de evaluar que una reescritura amplia con varios cambios no relacionados.

Muchas contribuciones a GitHub utilizan una bifurcación y una solicitud de incorporación de cambios. Una bifurcación proporciona una copia independiente en la cuenta de quien contribuye. Esa persona modifica la copia y propone el cambio al repositorio de origen. Las personas responsables del mantenimiento pueden revisar las diferencias, hacer preguntas y decidir si las incorporan. La existencia de una solicitud de incorporación de cambios no significa que el proyecto deba aceptarla. Quien contribuye debe seguir las directrices del repositorio, responder de manera constructiva y actualizar la propuesta cuando sea necesario.

Las incidencias y las discusiones tienen propósitos distintos. Una incidencia puede hacer seguimiento de una tarea, un defecto o una solicitud concretos. Una discusión permite conversar, hacer preguntas o plantear ideas cuyo resultado aún no es un cambio de código definido. Si el repositorio tiene una categoría de discusiones para preguntas, úsela para explorar el diseño en vez de presentar un error hipotético. Si el proyecto pide abrir una incidencia antes de enviar un parche, hágalo primero para que la persona responsable del mantenimiento pueda confirmar el enfoque.

### Salud de la comunidad y apoyo al proyecto
Las funciones de GitHub pueden ayudar a las personas responsables del mantenimiento a comunicar planes, recopilar comentarios, revisar contribuciones y reconocer a integrantes de la comunidad. Un proyecto puede usar Discussions para preguntas y anuncios, incidencias para trabajo que requiere acciones, solicitudes de incorporación de cambios para cambios propuestos y documentación para la incorporación. Estas herramientas respaldan un flujo de trabajo, pero no sustituyen el criterio de las personas responsables del mantenimiento ni las políticas propias del proyecto.

Contribuir abarca más que implementar cambios. Una persona puede mejorar la documentación, informar de un error reproducible, ayudar a clasificar incidencias, responder preguntas, traducir material o asesorar a una nueva persona colaboradora. Elija tareas que se ajusten a las necesidades indicadas por el proyecto. Antes de asumir una tarea, compruebe si ya está asignada, si la incidencia sigue vigente y si las personas responsables del mantenimiento han solicitado un enfoque específico. Esta pequeña comprobación evita duplicar esfuerzos y reduce la carga de revisión.

## Cómo funciona en la práctica

La analista busca el nombre de la herramienta en GitHub y confirma el repositorio mediante la documentación de implementación existente de la agencia. Revisa el README, la licencia, la guía de contribución, las versiones recientes y las incidencias abiertas. La página de configuración indica que falta una variable de entorno obligatoria en una configuración de ejemplo. La analista comprueba si ya existe una incidencia que informe del problema y luego propone una corrección concisa de la documentación.

El ingeniero reproduce el defecto con un archivo de entrada depurado y registra los pasos exactos. Antes de cambiar el código, lee la guía de contribución y comprueba si la incidencia tiene una persona responsable asignada. El ingeniero crea una bifurcación, trabaja en una rama pequeña, ejecuta las comprobaciones documentadas y abre una solicitud de incorporación de cambios vinculada a la incidencia pertinente. La descripción indica el comportamiento anterior y posterior al cambio, y enumera la prueba realizada.

Una contribución lista para revisión podría resumirse así:

```text
Problem: parser drops an alert when the optional locale field is absent
Reproduction: sanitized fixture attached to the issue
Change: use the documented default locale for this input
Validation: unit tests pass with field present and absent
Scope: parser behavior only; no formatting changes
```

La persona responsable del mantenimiento puede inspeccionar las diferencias y las pruebas realizadas. Si el comportamiento propuesto entra en conflicto con la dirección del proyecto, puede solicitar cambios o cerrar la solicitud de incorporación de cambios. El empleado debe considerar esa decisión parte del mantenimiento colaborativo, no un fallo del servicio. Internamente, la agencia conserva sus propios controles de pruebas e implementación. Que un cambio se incorpore al proyecto de origen no significa automáticamente que la agencia deba implementarlo sin su revisión habitual de versiones.

## Comparación

| Actividad de GitHub | Más adecuada para | Resultado útil de la contribución |
|---|---|---|
| Búsqueda o Explore | Encontrar repositorios, temas y comunidades | Lista preliminar para evaluar |
| Marcar un repositorio con una estrella | Guardar proyectos para volver a consultarlos | Lista personal de descubrimientos |
| Incidencia | Hacer seguimiento de un defecto o una tarea concretos | Registro compartido que permite actuar |
| Discusión | Explorar una pregunta o propuesta | Comentarios y orientación de la comunidad |
| Solicitud de incorporación de cambios | Revisar un cambio propuesto | Decisión de la persona responsable del mantenimiento sobre unas diferencias específicas |

:::predict Evidencia: se solicita una app de revisión de código para tres repositorios piloto, pero la pantalla de instalación ofrece todos los repositorios y la app pide acceso a los miembros de organización sin relación declarada con informar resultados. ¿Qué debe resolver quien revisa antes de instalarla?
Respuesta: confirma quién publica la app y su propósito, pregunta por qué necesita permiso sobre miembros y selecciona solo los repositorios piloto si se admite. Pausa la aprobación hasta que los permisos solicitados coincidan con una función documentada.
:::

:::warning Errores frecuentes
- **Elegir únicamente por el número de estrellas.** Evalúe el mantenimiento, la licencia, la seguridad y la adecuación operativa.
- **Publicar secretos al describir cómo reproducir un problema.** Depure los registros, los datos de ejemplo y la configuración antes de compartirlos.
- **Abrir una solicitud de incorporación de cambios sin leer las directrices de contribución.** Siga el proceso y las comprobaciones preferidos por el proyecto.
- **Usar una incidencia para cada pregunta.** Compruebe si Discussions o la documentación existente son lugares más adecuados.
- **Suponer que un parche propuesto ya ha sido aceptado.** Las personas responsables del mantenimiento deciden si incorporan las contribuciones y cuándo lo hacen.
:::

:::exam-lens Enfoque del examen
- Relacione las herramientas de descubrimiento con la exploración general, la búsqueda específica y el guardado de repositorios.
- Distinga las incidencias, las discusiones y las solicitudes de incorporación de cambios según su propósito.
- Describa cómo una bifurcación puede proporcionar una copia independiente para una contribución propuesta.
- Reconozca que los pasos claros para reproducir un problema y las directrices del proyecto facilitan la revisión de las contribuciones.

### Respeto de los límites del proyecto
Un proyecto público no es una cola de solicitudes que controla una organización. Las personas responsables del mantenimiento establecen las prioridades, definen los requisitos para contribuir y deciden si una propuesta tiene cabida en el proyecto. Aun así, una empresa puede planificar el uso de una dependencia manteniendo una alternativa probada, asignando tiempo de ingeniería o eligiendo otro componente. Una comunicación clara ayuda a explicar el impacto, pero la urgencia dentro de una organización no cambia automáticamente la hoja de ruta del proyecto.

Cuando se acepta una contribución, vincule el registro interno con la solicitud de incorporación de cambios de origen y con la versión que la incluye. Esto facilita el seguimiento de futuras actualizaciones. Si las personas responsables del mantenimiento sugieren un diseño distinto, compare la alternativa con la necesidad original en vez de insistir en la primera implementación. El objetivo es resolver un problema de uso u operación de una forma que se ajuste al proyecto, conservando al mismo tiempo los controles locales de pruebas e implementación.
:::

## Resumen

- Las funciones de descubrimiento ayudan a encontrar proyectos, temas y comunidades.
- Las estrellas permiten guardar repositorios y temas para consultarlos más adelante.
- Las incidencias hacen seguimiento del trabajo que requiere acciones, mientras que Discussions permite mantener conversaciones abiertas.
- Una solicitud de incorporación de cambios propone un cambio específico para que lo revise la persona responsable del mantenimiento.
- La calidad de una contribución incluye claridad, ejemplos seguros, control del alcance y respeto por el proceso del proyecto.
