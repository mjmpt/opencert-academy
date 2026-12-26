---
id: awsscs-l-028
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.2
lang: es
title: Limite el acceso delegado con límites, etiquetas y políticas de sesión
summary: Elija entre autorización basada en roles y basada en atributos, use límites para delegar de forma segura e investigue los permisos excesivos.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_boundaries.html
  title: Permissions boundaries for IAM entities
  checked: 2026-12-13
  expect:
  - maximum permissions
  - permissions boundary
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_iam-tags.html
  title: Control access to IAM resources using tags
  checked: 2026-12-13
  expect:
  - control access based on tags
  - aws:PrincipalTag
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies.html
  title: Policies and permissions in IAM
  checked: 2026-12-13
  expect:
  - session policies
  - do not grant permissions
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
Un equipo de operaciones regional necesita crear roles de aplicación durante las implementaciones. Una revisión reciente encontró que un rol delegado había asociado acceso de administrador a un rol temporal utilizado por un contratista. El responsable de seguridad en la nube debe permitir que el equipo cree roles aprobados y, a la vez, garantizar que ningún rol creado pueda exceder el conjunto de servicios permitido por la plataforma.
:::

## Lo que necesita saber

### El control de acceso basado en roles y el control basado en atributos resuelven problemas de escala distintos

El control de acceso basado en roles (RBAC) asigna permisos a roles que representan funciones laborales o cargas de trabajo. Un rol como `BillingReadOnly` es fácil de revisar porque su propósito es explícito. RBAC es adecuado cuando la cantidad de funciones laborales distintas es manejable y estable. La dificultad surge cuando cada proyecto, entorno o inquilino necesita un rol independiente. Aumenta la duplicación de políticas y la asignación de roles se convierte en una tarea de ciclo de vida.

El control de acceso basado en atributos (ABAC) usa atributos en las condiciones de las solicitudes. En AWS IAM, las etiquetas de principales y recursos pueden expresar la propiedad o el entorno. Por ejemplo, una política puede comparar una etiqueta del principal, como `project=alpha`, con una etiqueta del recurso que tenga la misma clave. Esto puede permitir que un rol compartido acceda a recursos que tengan las mismas etiquetas aprobadas, en lugar de crear un rol por proyecto. Las etiquetas solo son confiables cuando se rigen los permisos para establecerlas, cambiarlas y eliminarlas. Un usuario que pueda cambiar la etiqueta de autorización quizá pueda cambiar la decisión de acceso.

RBAC y ABAC pueden coexistir. Use un rol para representar la identidad de una carga de trabajo y luego use etiquetas de recursos y condiciones para limitar los recursos a los que puede acceder esa carga de trabajo. Controle las claves de etiquetas, defina los valores permitidos y supervise los cambios en las etiquetas relacionadas con la autorización. No dependa únicamente de la coincidencia de etiquetas si un actor no confiable puede proporcionar la etiqueta del principal o modificar la del recurso.

### Los límites hacen más segura la delegación, pero no conceden acceso

Un límite de permisos es una política administrada asociada a un usuario o rol de IAM. Establece los permisos máximos que las políticas basadas en identidad pueden conceder a esa entidad. El rol sigue necesitando una política de identidad que conceda las acciones específicas que requiere. Si un operador delegado puede crear roles y asociar políticas, un límite puede restringir los permisos máximos de esos roles, siempre que el operador no pueda eliminar ni reemplazar el límite fuera del proceso aprobado.

Esto no automatiza el diseño del límite. Un límite con acciones y recursos amplios establece un techo amplio. Un límite que omite una acción impide que una política de identidad habilite esa acción. Las SCP de la organización y las políticas de sesión también afectan la intersección de permisos. Las denegaciones explícitas siguen prevaleciendo sobre las autorizaciones. Revise los permisos para asociar y modificar el límite junto con los permisos `CreateRole`, `PutRolePolicy`, `AttachRolePolicy` y de administración de límites que recibe el operador delegado.

Las políticas de sesión ofrecen una forma específica para cada solicitud de reducir permisos al crear un rol temporal o una sesión federada. Se intersectan con los permisos disponibles para la identidad y no añaden concesiones. Esto es útil cuando un mismo rol sirve para varias tareas, pero cada sesión debe tener un alcance menor. Una política de sesión no puede compensar la falta de una concesión base para un rol y no debe considerarse un sustituto duradero de una política de rol revisada.

| Opción de diseño | Úsela cuando | Riesgo operativo que debe controlarse |
|---|---|---|
| Roles RBAC independientes | Las funciones tienen responsabilidades distintas y estables | Proliferación de roles y asignaciones obsoletas |
| ABAC con etiquetas | Muchos recursos comparten atributos de propiedad | Los cambios no autorizados en las etiquetas alteran el acceso |
| Límite de permisos | Un equipo crea o administra identidades dentro de un límite máximo | Eliminación del límite o techo demasiado amplio |
| Política de sesión | Una sesión temporal necesita menos acceso que su rol | Se omiten los parámetros de sesión o son demasiado amplios |

### El análisis de autorización debe seguir la solicitud real

Un fallo de autorización suele ser una denegación implícita: ninguna política aplicable concedió la acción. Una denegación explícita es una prohibición directa y prevalece sobre una autorización coincidente. Analice una denegación usando el ARN del principal, la acción, el ARN del recurso y las claves de condición pertinentes de la solicitud. Una política que parece correcta por sí sola quizá no se aplique porque el principal es una sesión de rol, el ARN del recurso es distinto, falta una clave de condición o la solicitud sigue otra ruta de red.

IAM Access Analyzer puede ayudar a identificar recursos compartidos fuera de una cuenta o una organización, y validar la estructura de las políticas y los hallazgos de seguridad. Revise el principal, el recurso y la ruta de acceso del hallazgo. Un hallazgo puede ser esperado, por ejemplo, cuando una cuenta de servicio central debe leer un bucket compartido. Registre al propietario del negocio y restrinja la política si el acceso excede ese propósito. IAM Policy Simulator puede probar políticas de identidad seleccionadas y valores de solicitud, pero el comportamiento del entorno en vivo aún debe confirmarse frente a todos los tipos de políticas aplicables.

## Cómo funciona en la práctica

Suponga que un equipo de implementación debe crear roles de ejecución de Lambda limitados a acciones de aplicación aprobadas. El equipo de plataforma crea un límite administrado por el cliente con el conjunto máximo de servicios y la política de delegación exige ese límite cada vez que el equipo crea un rol. El equipo asocia una política de identidad más restrictiva para la función específica. El límite no puede ser un atajo para omitir la revisión de confianza: la política de confianza del nuevo rol aún debe nombrar al principal de servicio previsto y restringir el contexto de la carga de trabajo cuando el servicio lo admita.

El flujo de implementación del operador debe denegar el acceso de forma predeterminada si falta el límite. La revisión debe inspeccionar tanto la política de rol solicitada como el límite asociado y luego evaluar su intersección. También debe inspeccionar los permisos propios del operador: si puede editar el límite o pasar a un servicio un rol con más privilegios, el límite previsto puede eludirse en la práctica. Mantenga la administración de límites en un rol de plataforma independiente.

Para el acceso a los datos del proyecto, una política de recursos podría exigir que coincidan una etiqueta del principal y una del recurso. La idea clave se parece a este fragmento de condición:

```json
"Condition": {
  "StringEquals": {
    "aws:ResourceTag/project": "${aws:PrincipalTag/project}"
  }
}
```

Antes de usar una variable de política, verifique que la acción y el recurso admitan las claves de condición pertinentes. Decida quién puede asignar la etiqueta `project` del principal, quién puede etiquetar el recurso y si un objeto sin etiqueta debe quedar inaccesible. Pruebe un par coincidente, un par no coincidente, una etiqueta ausente y un principal de otro proyecto. Esto permite probar tanto el acceso previsto como los límites de denegación.

Si se produce una concesión inesperada, empiece por el hallazgo de IAM Access Analyzer y confirme la política del recurso en la cuenta que lo posee. Determine si el principal es una cuenta, un ARN de rol o una sesión específica. Elimine los principales o las acciones innecesarios y añada condiciones solo cuando quien realiza la llamada pueda cumplirlas de forma confiable y no pueda falsificarlas. Luego pruebe el acceso esperado y la denegación esperada. Si se produce una denegación inesperada, use los mismos datos de la solicitud e inspeccione todas las barreras pertinentes, en lugar de añadir una política de administrador como atajo de diagnóstico.

Documente la decisión en un registro de autorización: propietario de la carga de trabajo, principal de confianza, acciones permitidas, alcance del recurso, condiciones, límite, controles de la organización y fecha de revisión. Incluya una justificación para los recursos con comodines o las acciones amplias. Para ABAC, indique quién controla las etiquetas y el vocabulario permitido. Esto ayuda a los revisores a distinguir un recurso compartido deliberado de un acceso externo accidental.

:::predict Verificación de evidencia: El rol de despliegue de producción puede crear roles de aplicación y una revisión detectó que podía adjuntar permisos de administrador. ¿Qué protección debe limitar los permisos de los roles que crea?
Aplique un límite de permisos que restrinja el máximo de permisos disponibles para los roles delegados y limite qué límite y políticas puede adjuntar el rol de despliegue. Confirme que el propio límite no concede acceso y pruebe el rol resultante con acciones permitidas y prohibidas.
:::

:::warning Errores comunes
- **Tratar un límite de permisos como una política de rol.** Define el techo. Asocie una concesión independiente que otorgue al rol solo las acciones de la tarea.
- **Permitir que los operadores delegados alteren el techo.** Separe la creación rutinaria de roles de la autoría de límites y de los controles para asociarlos.
- **Confiar en etiquetas modificables.** Proteja las acciones de escritura de etiquetas y pruebe valores ausentes, mal formados y no coincidentes.
- **Hacer que un solo rol cubra cargas de trabajo no relacionadas.** Una política de sesión puede reducir los permisos de una sesión, pero las distintas necesidades de confianza y ciclo de vida suelen requerir roles independientes.
- **Tratar un hallazgo de Access Analyzer como automáticamente malicioso.** Confirme el principal y el propósito empresarial; luego restrinja o documente el acceso.
- **Probar solo el caso exitoso.** Incluya pruebas negativas para otro proyecto, una etiqueta ausente y una acción fuera del límite.
:::

:::exam-lens Enfoque del examen
- Elija RBAC para responsabilidades estables y ABAC cuando los atributos confiables permitan escalar la autorización de forma segura.
- Explique por qué la gobernanza de etiquetas forma parte de un diseño de seguridad ABAC.
- Use un límite de permisos para restringir la creación delegada de roles y mantener concesiones de permisos independientes.
- Reconozca que las políticas de sesión reducen los permisos temporales y no conceden acceso adicional.
- Investigue el acceso no previsto con Access Analyzer y los fallos de autorización con simulación de políticas y revisión de políticas en vivo.
:::

## Resumen

- RBAC agrupa el acceso por puesto de trabajo o rol de carga de trabajo; ABAC evalúa atributos confiables en las condiciones de las políticas.
- Proteja las etiquetas de autorización porque cambiar una etiqueta puede cambiar el resultado del acceso.
- Un límite de permisos restringe las concesiones basadas en identidad, pero no concede permisos por sí mismo.
- Una política de sesión reduce los permisos de las credenciales temporales y se intersecta con los permisos existentes.
- Analice la solicitud y la ruta de políticas precisas antes de cambiar una política.
- Valide tanto los casos permitidos como los denegados y mantenga la decisión de autorización sujeta a revisión.
