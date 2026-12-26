---
id: ghf-l-030
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-6.5
lang: es
title: Administrar la configuración de la organización, los equipos y los roles
summary: Use los valores predeterminados de la organización, los equipos y los roles con alcance definido para conceder el acceso necesario para
  trabajar y, al mismo tiempo, limitar el alcance administrativo.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization
  checked: '2026-12-13'
  expect:
  - sets of permissions
  - Organization owners have complete administrative access
- url: https://docs.github.com/en/organizations/organizing-members-into-teams
  title: Organizing members into teams
  checked: '2026-12-13'
  expect:
  - cascading access permissions
  - team maintainer role
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/setting-base-permissions-for-an-organization
  title: Setting base permissions for an organization
  checked: '2026-12-13'
  expect:
  - apply to all members
  - do not apply to outside collaborators
- url: https://docs.github.com/en/organizations/managing-organization-settings/restricting-repository-creation-in-your-organization
  title: Restricting repository creation in your organization
  checked: '2026-12-13'
  expect:
  - Organization owners can always create
  - does not prevent changing the visibility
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
Una empresa manufacturera ha agregado varios equipos de productos a su organización de GitHub. Los ingenieros necesitan acceso de escritura a sus propios repositorios, los coordinadores de lanzamientos necesitan administrar incidencias y solicitudes de incorporación de cambios, y un pequeño grupo de plataforma administra la configuración de la organización. La configuración actual concede a todos los miembros de la organización un amplio acceso base y permite crear repositorios sin restricciones.
:::

## Lo que necesita saber

### Los roles agrupan permisos en distintos alcances

Un permiso es la capacidad de realizar una acción. Un rol es un conjunto de permisos asignados a una persona o un equipo. GitHub tiene roles de nivel de organización para administrar recursos de la organización, roles de equipo para administrar equipos y roles de repositorio para trabajar dentro de un repositorio. El alcance del rol es importante: el acceso de escritura a un repositorio no convierte a alguien en propietario de la organización, y el mantenimiento de un equipo no concede automáticamente la administración completa de la organización.

Los propietarios de la organización tienen acceso administrativo completo a la organización y sus repositorios. GitHub recomienda limitar este rol y mantener al menos dos propietarios para garantizar la continuidad. Los miembros tienen un rol predeterminado no administrativo y pueden tener capacidades básicas, como crear repositorios o proyectos, según la configuración de la organización. Otros roles predefinidos o personalizados pueden conceder funciones organizativas más específicas. Los roles de organización personalizados solo están disponibles en GitHub Enterprise Cloud.

Los roles de repositorio ofrecen un acceso al trabajo más granular. Read es adecuado para quienes necesitan ver o debatir. Triage permite administrar incidencias, debates y solicitudes de incorporación de cambios sin acceso de escritura al código. Write es para colaboradores activos. Maintain permite administrar proyectos sin realizar acciones confidenciales o destructivas. Admin incluye el control completo del repositorio, incluida la configuración confidencial y la eliminación. Por lo general, el rol con menos privilegios que aún permite realizar la tarea es más fácil de revisar y auditar.

### Los equipos representan la pertenencia a grupos y el acceso

Los equipos agrupan a los miembros de la organización según la forma en que se organiza el trabajo. Un equipo puede recibir acceso a repositorios, y los equipos anidados pueden reflejar una jerarquía. Los permisos de acceso heredados permiten que los equipos secundarios hereden el acceso asociado a los equipos principales. Esto puede reducir las asignaciones duplicadas, pero la jerarquía debe reflejar los límites de acceso reales. Un árbol de equipos diseñado solo para reflejar la estructura de informes puede hacer que los permisos sean menos predecibles de manera involuntaria.

Los mantenedores de equipo pueden administrar la pertenencia y la configuración del equipo sin convertirse en propietarios de la organización. Los propietarios y los mantenedores de equipo pueden agregar miembros a un equipo. Los propietarios también pueden invitar a personas que no son miembros para que se unan a un equipo y a la organización. La visibilidad del equipo puede ser pública o secreta. La visibilidad del equipo controla si se puede encontrar el equipo, pero no sustituye las comprobaciones de acceso al repositorio.

Cuando una persona cambia de puesto, elimine las pertenencias a equipos que ya no correspondan y verifique también las concesiones directas a repositorios. Un usuario puede obtener acceso a un repositorio mediante un equipo, un permiso base o una asignación directa. Eliminar una de estas vías no necesariamente elimina las demás. Las revisiones de acceso deben examinar el acceso efectivo en lugar de una sola lista de pertenencias.

### La configuración de la organización define valores predeterminados y límites

Los propietarios de la organización configuran los privilegios de los miembros, la creación de repositorios, los permisos base de los repositorios y otros parámetros administrativos. Los permisos base se aplican a los miembros de la organización en todos los repositorios, mientras que los colaboradores externos quedan excluidos de estos permisos base. Un administrador puede conceder un permiso de repositorio superior que prevalece sobre el permiso base para ese repositorio. Los cambios en los permisos base afectan tanto a los miembros nuevos como a los actuales, por lo que cambiar un valor predeterminado puede tener un efecto amplio.

La configuración de creación de repositorios controla si los miembros y las GitHub Apps pueden crear repositorios y qué visibilidad pueden elegir. Los propietarios de la organización siempre pueden crear repositorios. En GitHub Enterprise Cloud, los administradores pueden limitar a los miembros a la creación exclusiva de repositorios privados. Esta configuración rige las opciones de creación; por sí sola, no impide que un repositorio existente cambie de visibilidad. Otros controles regulan los cambios de visibilidad de los repositorios existentes.

Los valores predeterminados son eficientes cuando coinciden con el caso habitual. Un valor predeterminado amplio puede ser peligroso cuando una empresa tiene repositorios con niveles de confidencialidad muy distintos. Use una configuración básica prudente y concesiones explícitas a equipos o repositorios para las excepciones. Luego documente quién puede aprobar una excepción y cómo se revisa. La configuración debe reducir las tareas administrativas rutinarias sin ocultar la vía de acceso efectivo.

## Cómo funciona en la práctica

La empresa manufacturera primero identifica las funciones recurrentes. Los ingenieros de productos necesitan acceso de escritura a los repositorios de los productos que tienen asignados. Los coordinadores de lanzamientos necesitan capacidades de triage o maintain, según si deben cambiar la configuración del repositorio. Los administradores de plataforma se encargan de las políticas de la organización. La empresa crea equipos para estas funciones y concede a cada equipo acceso únicamente a los repositorios a los que presta asistencia.

Un propietario abre **Settings** de la organización y revisa **Member privileges**. El propietario selecciona un permiso base que se ajuste a la configuración mínima de privilegios de la organización y luego establece por separado qué roles de miembros pueden crear repositorios. Si la organización requiere que todos los repositorios nuevos comiencen como privados y el plan incluye esa opción, se configura allí. El propietario no da por hecho que esto impida cambios posteriores de visibilidad, por lo que también revisa una política independiente para esos cambios.

```text
Organization: factory-platform
Base repository permission: read
Repository creation: limited to approved member roles

Teams:
  product-line-a: write on product-a and product-a-docs
  release-coordinators: triage on assigned product repositories
  platform-admins: organization owner role, two named continuity owners

Quarterly review:
  compare team membership, direct grants, and effective repository roles
```

Los nombres y valores son un ejemplo de planificación, no valores predeterminados del producto. En particular, el acceso de propietario debe concederse a un grupo pequeño y responsable, con al menos dos propietarios para que la organización no dependa de una sola cuenta. Se asignan roles de repositorio a los equipos mediante la configuración de acceso del repositorio. En el caso de equipos anidados, los administradores revisan las concesiones a los equipos principales porque pueden propagarse a los equipos secundarios.

Al incorporar a un coordinador de lanzamientos, el propietario agrega a la persona al equipo adecuado y comprueba el acceso resultante en cada repositorio necesario. Si la persona solo necesita gestionar incidencias y solicitudes de incorporación de cambios, triage puede ser suficiente. Si debe administrar la configuración del repositorio sin tener autoridad para realizar acciones destructivas, maintain puede ser adecuado. El propietario evita conceder admin solo porque el nombre de ese rol parezca conveniente para las operaciones.

La revisión trimestral compara tres vías: los permisos base de la organización, las concesiones a equipos y las concesiones directas a repositorios. También comprueba por separado a los colaboradores externos, porque no están cubiertos por el permiso base de los miembros. Un cambio en la configuración base se considera un cambio que afecta a toda la organización y se revisa para evaluar sus efectos tanto en los miembros actuales como en los futuros.

| Alcance | Ejemplo de rol o configuración | Úselo para | Límite que debe recordar |
|---|---|---|---|
| Organización | Owner, member o rol de organización personalizado | Administración de toda la organización o una función organizativa específica | Los propietarios tienen un amplio control administrativo; los roles personalizados requieren Enterprise Cloud. |
| Equipo | Mantenedor de equipo | Administración de la pertenencia y la configuración del equipo | No equivale a ser propietario de la organización. |
| Repositorio | Read, triage, write, maintain, admin | Asignación de acceso de trabajo a una persona o un grupo | Las concesiones superiores para el repositorio pueden superar el permiso base de la organización. |
| Valor predeterminado de la organización | Permisos base y creación de repositorios | Definición de la configuración básica para los miembros y los repositorios nuevos | El permiso base excluye a los colaboradores externos; las reglas de creación no rigen los cambios posteriores de visibilidad. |

:::predict Evidencia: las personas ingenieras de producto necesitan escribir código en los repositorios asignados, quienes coordinan release gestionan issues y pull requests pero no cambian ajustes de repository, y el personal de plataforma administra ajustes de organización. ¿Qué diseño de acceso mantiene acotadas las responsabilidades?
Respuesta: concede Write de repository a las personas ingenieras mediante los equipos pertinentes, da a quienes coordinan el rol de repository menos potente que admita su trabajo con issues y pull requests, y reserva Owner de organización para administración de plataforma con cobertura de continuidad.
:::

:::warning Errores comunes
- **Conceder el rol de propietario a todas las personas que administran un proyecto.** Asigne un rol de repositorio o un rol de organización específico cuando la persona no necesite el control administrativo completo.
- **Suponer que ser mantenedor de equipo equivale a ser propietario de la organización.** Use ese rol para administrar equipos y conceda por separado las funciones de la organización.
- **Quitar a un usuario de un equipo y suponer que ya no tiene acceso.** Compruebe las concesiones directas, los demás equipos, los permisos base y todos los repositorios afectados.
- **Establecer un permiso base amplio por comodidad.** Recuerde que afecta a los miembros actuales y nuevos en todos los repositorios.
- **Usar las restricciones de creación de repositorios para controlar los cambios de visibilidad.** La configuración de creación no impide que un repositorio existente cambie de visibilidad.
- **Olvidar a los colaboradores externos al cambiar los permisos base.** Su acceso se administra mediante sus asignaciones a repositorios, no mediante el permiso base de los miembros.
:::

:::exam-lens Enfoque del examen
- Distinga los alcances de los roles de organización, equipo y repositorio.
- Seleccione roles de repositorio según si la tarea requiere ver, gestionar incidencias, escribir código, realizar mantenimiento o administrar por completo.
- Explique cómo los equipos agrupan a los miembros y pueden proporcionar acceso heredado a repositorios.
- Identifique qué configuración de la organización rige los valores predeterminados, los privilegios de los miembros y la creación de repositorios.
- Reconozca los efectos de los permisos base en los miembros actuales y nuevos, así como la exclusión de los colaboradores externos.
:::

## Resumen

- Los roles son conjuntos de permisos, y es esencial el nivel en el que se aplican.
- Los propietarios de la organización administran la organización; los mantenedores de equipo administran la configuración y la pertenencia a los equipos.
- Los equipos pueden conceder acceso a repositorios, incluso mediante estructuras anidadas.
- Los permisos base se aplican a los miembros de la organización y pueden afectar tanto a los miembros actuales como a los futuros.
- Las restricciones de creación de repositorios no impiden cambios posteriores de visibilidad en los repositorios existentes.
- Revise el acceso efectivo mediante los valores predeterminados, los equipos y las concesiones directas.
