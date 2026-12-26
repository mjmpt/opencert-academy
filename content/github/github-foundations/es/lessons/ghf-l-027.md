---
id: ghf-l-027
exam: github-foundations
objective_ids:
- ghf-6.2
lang: es
title: Asignar el rol adecuado para el repositorio y la organización
summary: Adapte el acceso de GitHub a la tarea distinguiendo los roles de repositorio de los roles de organización.
origin: ai-draft
sources:
- url: https://docs.github.com/en/organizations/managing-user-access-to-your-organizations-repositories/managing-repository-roles/repository-roles-for-an-organization
  title: Repository roles for an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - From least access to most access, the roles for an organization repository are
  - Organization owners can set base permissions that apply to all members
- url: https://docs.github.com/en/organizations/managing-peoples-access-to-your-organization-with-roles/roles-in-an-organization
  title: Roles in an organization (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Organization-level roles are sets of permissions that can be assigned to individuals or teams
  - Organization owners have complete administrative access to your organization.
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Escenario
Una organización de software sanitario está preparando un repositorio público de documentación y un repositorio privado de implementación. Un contratista de documentación debe clasificar los problemas entrantes, un equipo de versiones necesita enviar cambios revisados y una persona responsable de seguridad debe administrar la configuración de seguridad en todos los repositorios. El propietario solicita un acceso que permita realizar cada tarea sin convertir a todos los colaboradores en propietarios.
:::

## Lo que necesita saber

### Los permisos son acciones y los roles son conjuntos

Un permiso concede una capacidad, como cambiar la configuración de un repositorio o enviar confirmaciones. Un rol agrupa permisos para que una organización pueda asignar a una persona o equipo un conjunto práctico de capacidades. El acceso existe en distintos ámbitos. Un rol de repositorio rige un repositorio; un rol de organización rige los recursos y la configuración de la organización. Una persona puede necesitar un tipo de acceso sin necesitar el otro.

Para los repositorios de una organización, GitHub ofrece los roles Read, Triage, Moderate, Write, Maintain y Admin, ordenados de menor a mayor acceso. Read es adecuado para quienes necesitan ver o debatir el trabajo. Triage permite administrar problemas, debates y solicitudes de incorporación de cambios sin acceso de escritura. Moderate añade capacidades de moderación. Write es adecuado para quienes envían cambios de forma activa. Maintain permite administrar el repositorio sin realizar acciones confidenciales o destructivas. Admin incluye el control completo del repositorio, incluida la configuración confidencial y la eliminación.

Elija un rol según la tarea. Alguien que debe clasificar y asignar problemas, pero no debería enviar código, suele necesitar Triage. Un colaborador que debe enviar cambios necesita Write. Un gerente de proyecto que mantiene un repositorio, pero no debería controlar opciones destructivas, podría necesitar Maintain. Reserve Admin para quienes deban administrar el acceso o la configuración de seguridad y acepten el riesgo asociado.

### Los roles de organización tienen un ámbito más amplio

Los roles de organización pueden administrar recursos, equipos, configuración o capacidades específicas de la organización. El rol de miembro es la opción habitual como nivel básico no administrativo. Los propietarios tienen acceso administrativo completo a la organización y acceso de administrador a todos los repositorios que posee. GitHub recomienda limitar el número de propietarios y mantener al menos dos personas por continuidad. Un rol de administrador de seguridad puede delegar la administración de políticas y alertas de seguridad sin convertir a la persona asignada en propietario.

No confunda un rol de organización con un rol de repositorio que simplemente se aplica a muchos repositorios. Los roles predefinidos incluyen opciones de acceso a todos los repositorios, como acceso de lectura o escritura a todos los repositorios, y roles especializados, como administrador de seguridad. Su ámbito y sus capacidades son diferentes. Consulte la tabla de permisos actual antes de asignar un rol, especialmente para la configuración que puede estar restringida por el plan o la configuración de la organización.

### Los permisos base y las concesiones directas interactúan

Los propietarios de la organización pueden establecer permisos base para los miembros en todos los repositorios de la organización. También pueden administrar el acceso de personas y equipos a un repositorio específico. Los equipos ofrecen una forma práctica de conceder el mismo rol de repositorio a un grupo. Un permiso base establece el nivel predeterminado para los miembros; no significa que todos los colaboradores externos tengan el mismo acceso. Revise el acceso efectivo al repositorio para la persona o el equipo correspondiente.

Las revisiones de acceso deben incluir equipos, asignaciones individuales, colaboradores externos y roles de toda la organización. Quitar a alguien de un equipo puede no eliminar su acceso si otro equipo o una asignación directa todavía se lo concede. La documentación de roles de repositorio también advierte que la clave privada de una clave de implementación puede seguir proporcionando acceso al repositorio incluso después de que se quite a un usuario de la organización. Por lo tanto, la revocación de credenciales es una parte separada del proceso de baja. Registre la fecha de revisión y quién la aprobó para que la siguiente auditoría pueda comparar los cambios con una decisión atribuible. Conserve la matriz de roles aprobada junto con el registro de revisión de acceso para la siguiente persona revisora.

| Necesidad | Opción de acceso probable | Por qué no se necesita un acceso más amplio |
|---|---|---|
| Ver o debatir un repositorio | Read | No se necesita enviar cambios ni administrar el repositorio |
| Clasificar problemas y solicitudes de incorporación de cambios | Triage | Permite coordinar sin enviar código |
| Enviar cambios revisados | Write | Permite contribuir activamente sin administrar la configuración |
| Administrar el trabajo habitual del repositorio | Maintain | Evita los controles confidenciales y destructivos |
| Administrar toda la configuración de la organización | Owner | La autoridad amplia requiere una limitación estricta |
| Administrar las políticas y alertas de seguridad | Security manager, si está disponible | Delega el trabajo de seguridad sin conceder la propiedad completa |

## Cómo funciona en la práctica

Para el contratista de documentación, conceda acceso únicamente al repositorio público de documentación y elija Triage si necesita etiquetar, asignar y organizar problemas. Si solo necesita leer y comentar, Read es suficiente. No lo añada como propietario de la organización simplemente porque sea un contratista que trabaja con ella.

Para el equipo de versiones, cree o utilice un equipo cuya membresía se gestione mediante el proceso de acceso de la organización. Conceda a ese equipo Write en el repositorio privado de implementación. Confirme que sus miembros puedan enviar cambios, pero que no necesiten administrar la configuración del repositorio. Si cambia la tarea de algún miembro del equipo, ajuste su membresía o el rol de repositorio del equipo en lugar de acumular concesiones directas.

Para la persona responsable de seguridad, determine si el trabajo requerido consiste en administrar políticas y alertas en toda la organización o únicamente la configuración de un repositorio. Cuando el rol de administrador de seguridad ofrezca las capacidades de seguridad necesarias para toda la organización, asígnelo en lugar de Owner. Si el trabajo requiere una acción específica del repositorio que el rol de administrador de seguridad no ofrece, conceda el rol de repositorio más limitado para ese repositorio y documente el motivo. Verifique los permisos actuales del rol antes de asignarlo.

Para auditar el repositorio de implementación, abra su configuración y revise el acceso. Compare las personas con acceso directo, los equipos, los colaboradores externos y los permisos heredados de la organización con la lista de acceso aprobada. Compruebe el permiso base de la organización e identifique los roles que se aplican a todos los repositorios. Después, inspeccione por separado las credenciales de automatización, como las claves de implementación. Al dar de baja a una persona que deja el equipo de versiones, quite su acceso directo y mediante equipos; luego, rote o elimine las claves y los tokens que podría utilizar.

Por último, confirme que haya un segundo propietario disponible para garantizar la continuidad y evite utilizar el acceso de propietario para clasificar problemas o revisar código como parte del trabajo habitual. Un modelo de privilegio mínimo no se configura una sola vez. Revise el acceso después de cambios en los equipos, transferencias de repositorios y cambios de responsabilidades.

### Diagnóstico práctico: separar el trabajo en repository de la seguridad de organización

Asigna cada responsabilidad a su ámbito más reducido. Una persona contratista de documentación que clasifica issues pero no debe enviar cambios encaja con Triage en el repository público de documentación. El equipo de release necesita Write en el repository privado de despliegue para publicar cambios revisados, no Admin rutinario. Una persona responsable de seguridad que gestiona políticas y alertas de toda la organización puede encajar con el rol security manager si está disponible; verifica sus capacidades actuales y concede un rol de repository solo para tareas que no cubra.

Revisa el acceso efectivo, no solo una asignación directa. Comprueba equipos, colaboradores externos, permisos base heredados, concesiones directas y credenciales de automatización como deploy keys. Quitar a alguien de un equipo no revoca acceso concedido por otro medio, y revocar claves es un paso separado de salida. Mantén al menos dos propietarios de organización para continuidad y reserva el acceso de owner para administrar la organización.

:::predict Evidencia: una persona contratista de documentación debe etiquetar y asignar issues, pero no enviar código; el equipo de release debe publicar cambios revisados en un repository privado de despliegue. ¿Qué roles de repository corresponden y debe recibir la persona contratista el rol Owner de la organización?
Usa Triage para la persona contratista en el repository de documentación y Write para el equipo de release en el repository privado de despliegue. No concedas a la persona contratista Owner de organización; ese rol permite administración amplia de organización y repositorios, más allá del triage de issues.
:::

:::warning Errores comunes
- **Convertir a todos los colaboradores en propietarios.** Utilice roles de repositorio para las tareas del repositorio y reserve la propiedad para la administración de la organización.
- **Utilizar Write para clasificar problemas.** Triage permite administrar la colaboración sin acceso para enviar cambios.
- **Suponer que los roles de repositorio controlan la configuración de la organización.** Elija un rol de organización para el trabajo en el ámbito de la organización.
- **Olvidar el acceso heredado y el acceso de los equipos.** Revise todas las concesiones al auditar los permisos efectivos de una persona.
- **Quitar a un usuario y conservar sus credenciales.** Revoque las claves de implementación y otras credenciales como parte del proceso de baja.
:::

:::exam-lens Enfoque del examen
- Distinga los roles de ámbito de repositorio de los roles de ámbito de organización.
- Seleccione Read, Triage, Write, Maintain o Admin según las acciones necesarias.
- Reconozca que los propietarios tienen un amplio acceso a la organización y a los repositorios.
- Tenga en cuenta los permisos base, el acceso de los equipos y las asignaciones directas durante una revisión de acceso.
:::

## Resumen

- Los permisos describen acciones; los roles agrupan permisos en un ámbito definido.
- Los roles de repositorio van de Read a Admin y satisfacen distintas necesidades de trabajo.
- Los propietarios de la organización tienen amplio acceso administrativo y su número debe limitarse.
- Las concesiones a equipos y los permisos base afectan al acceso efectivo a los repositorios.
- El proceso de baja incluye eliminar el acceso mediante credenciales además de las asignaciones de roles.
