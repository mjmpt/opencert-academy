---
id: awsscs-l-025
exam: aws-security-specialty
exam_version: SCS-C03, in use beginning 2025-12-02
objective_ids:
- awsscs-iam-4.1
lang: es
title: Centralice el inicio de sesión del personal mediante la federación
summary: Elija un patrón de federación de identidades para los usuarios del personal y trace su ruta de autenticación hacia las cuentas de AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
  title: What is IAM Identity Center?
  checked: '2026-12-13'
  expect:
  - connect your existing identity provider
  - permission sets
  - AWS access portal
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_providers_saml.html
  title: SAML 2.0 federation
  checked: '2026-12-13'
  expect:
  - without you having to create an IAM user
  - AssumeRoleWithSAML
  - temporary security credentials
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_mfa.html
  title: AWS Multi-factor authentication in IAM
  checked: '2026-12-13'
  expect:
  - phishing-resistant MFA
  - Passkeys and security keys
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
Un banco regional tiene doce cuentas de AWS y un equipo de ingenieros, analistas y auditores. Cada cuenta contiene usuarios locales de IAM, y el personal conserva el acceso después de cambiar de equipo porque los responsables de las cuentas actualizan los usuarios en distintos momentos. El equipo de seguridad quiere un único inicio de sesión para el personal, acceso a las cuentas asignado centralmente y una forma confiable de retirar el acceso cuando una persona se va.
:::

## Lo que necesita saber

### La autenticación y el acceso a las cuentas son decisiones distintas

La autenticación establece quién inició sesión. La autorización decide qué puede hacer esa identidad. Un proveedor de identidades (IdP) externo puede autenticar a un empleado con el directorio, el inicio de sesión único y la autenticación multifactor existentes del banco. AWS aún necesita una ruta definida que convierta esa identidad autenticada en una sesión con permisos en una cuenta de AWS de destino. Tratar estos pasos por separado facilita la resolución de problemas: un inicio de sesión corporativo exitoso no demuestra que el usuario tenga una asignación de cuenta de AWS ni que pueda realizar una acción permitida.

IAM Identity Center conecta a los usuarios del personal con las cuentas de AWS y las aplicaciones compatibles. Puede sincronizar usuarios y grupos desde una fuente de identidad existente o administrar usuarios en su propio almacén. Con una instancia de organización, los administradores crean conjuntos de permisos para funciones laborales, los aprovisionan en varias cuentas y los asignan a personas o grupos. Los conjuntos de permisos se convierten en roles de IAM en las cuentas asignadas. El portal de acceso de AWS presenta esas cuentas y aplicaciones a los usuarios.

El banco puede incluir a los ingenieros en un grupo sincronizado, asignar a ese grupo un conjunto de permisos para cuentas seleccionadas y retirar a un usuario del grupo en la fuente de identidad. Los administradores deben comprender la sincronización y revisar el alcance de los permisos. La centralización no vuelve seguro un conjunto de permisos demasiado amplio.

### Federación con roles de IAM

La federación SAML 2.0 es otra forma de que un IdP de la organización proporcione acceso a AWS. El IdP autentica al usuario y emite una aserción SAML firmada. IAM de AWS tiene una configuración de proveedor de identidades SAML que representa al IdP de confianza. Una política de confianza de rol identifica al proveedor y la acción de federación permitida. AWS Security Token Service (STS) valida la aserción mediante la relación de confianza configurada y devuelve credenciales temporales para el rol. La política de permisos del rol determina las acciones de AWS permitidas.

En este flujo, los empleados no necesitan un usuario individual de IAM en cada cuenta de AWS. Esto reduce la duplicación de contraseñas y claves de acceso. También hace que la configuración de confianza sea importante. Una entrada de proveedor SAML, una política de confianza de rol, los atributos de la aserción y la política de permisos del rol resuelven cada uno una parte distinta de la ruta. Si los usuarios se autentican correctamente pero no pueden asumir un rol, revise el proveedor y la relación de confianza del rol antes de editar la política de permisos del rol. Si los usuarios asumen el rol pero reciben un mensaje de acceso denegado, inspeccione los permisos efectivos y las políticas de recursos.

IAM Identity Center y la federación SAML directa de IAM son patrones relacionados para el personal, pero no son etiquetas intercambiables para la misma configuración. Identity Center ofrece asignaciones centralizadas de cuentas y un portal de acceso. La federación SAML directa de IAM puede adaptarse a un portal de inicio de sesión existente de la organización o a una integración de federación específica que asuma roles. Seleccione el patrón que se ajuste a la forma en que se administran las cuentas y los usuarios, y documente dónde se controlan los grupos, las asignaciones de roles y la baja de usuarios.

### Refuerce el paso de inicio de sesión

La autenticación multifactor (MFA) agrega un factor de autenticación adicional. El IdP de la organización puede exigir MFA antes de emitir una respuesta de federación. IAM Identity Center también cuenta con capacidades de MFA, según la fuente de identidad y la política configuradas. No suponga que habilitar MFA en un punto de entrada cubre automáticamente todas las rutas de inicio de sesión alternativas. Inventaríe por separado el usuario raíz, las identidades de acceso de emergencia, la federación del personal y cualquier usuario de IAM que aún exista.

AWS recomienda factores resistentes al phishing, como las claves de acceso y las claves de seguridad, cuando sea posible. Una aplicación de contraseñas de un solo uso basadas en tiempo (TOTP) sigue siendo un segundo factor, pero el código puede introducirse en una página de inicio de sesión engañosa. Una credencial FIDO está vinculada a la parte que confía legítimamente en ella y ayuda a resistir ese tipo de phishing. Mantenga procedimientos de recuperación y sustitución de autenticadores, ya que una MFA sólida sin una ruta operativa de recuperación puede crear un problema de disponibilidad durante un incidente.

### Confianza, permisos y ciclo de vida

Para cada ruta de federación, confirme la entidad de confianza, los atributos o las asignaciones que determinan el rol y los permisos que limitan la sesión. Restrinja la confianza, limite los permisos a las cuentas y los recursos necesarios y retire las asignaciones cuando termine la necesidad laboral de una persona.

Las sesiones federadas son temporales. Las credenciales temporales reducen la dependencia de claves de usuario de IAM de larga duración, pero siguen siendo confidenciales mientras sean válidas. No copie claves de sesión en tickets, en el historial del shell ni en repositorios de código fuente. Use herramientas de credenciales compatibles y sesiones de corta duración adecuadas al flujo de trabajo. La supervisión debe conservar suficiente contexto de identidad para vincular una acción de AWS con la identidad original del personal, la cuenta seleccionada y el rol asumido.

## Cómo funciona en la práctica

Para el banco, comience con un inventario de cuentas y grupos. Asigne cada grupo del personal a un conjunto reducido de funciones laborales y, luego, asigne esas funciones a conjuntos de permisos y cuentas específicas. Evite asignar a todos los empleados todas las cuentas solo porque el portal facilita mostrarlas. Use un grupo piloto y una cuenta que no sea de producción para confirmar el inicio de sesión, la asignación, la sesión del rol y el proceso de retirada antes de una implementación amplia.

Un administrador configura la instancia de organización en IAM Identity Center, selecciona la fuente de identidad existente y verifica que estén presentes los usuarios y grupos esperados. El administrador crea un conjunto de permisos para la función de ingeniería, lo aprovisiona en las cuentas de desarrollo necesarias y asigna el grupo de ingeniería. Un usuario inicia sesión en el portal de acceso de AWS y selecciona una cuenta y un rol asignados. La sesión de consola resultante es una sesión de rol en esa cuenta, no un inicio de sesión de usuario local de IAM.

Para una integración directa de roles SAML, la secuencia operativa es distinta. Registre AWS como proveedor de servicios en el IdP, configure el proveedor SAML de IAM a partir de metadatos de confianza y cree un rol cuya política de confianza nombre a ese proveedor. Configure el IdP para que envíe la información de rol esperada y verifique los atributos de la aserción. Primero realice pruebas con un rol de privilegios bajos. Confirme la identidad de la sesión del rol en AWS y revise los eventos de CloudTrail para asegurarse de que la identidad federada esperada se pueda atribuir.

Cuando un contratista se va, deshabilítelo o elimínelo en el sistema de identidad de origen y retire las asignaciones directas que no deriven de grupos. Luego, pruebe que falle un nuevo inicio de sesión y revise las sesiones existentes según el procedimiento de respuesta. La caducidad limita el uso futuro, pero no suponga que retirar a un usuario de un grupo invalida de inmediato las credenciales ya emitidas. Un incidente de seguridad puede requerir pasos adicionales para restringir los permisos del rol o abordar las sesiones activas.

| Patrón | Fuente de autenticación | Asignación de cuenta de AWS | Uso adecuado |
|---|---|---|---|
| Instancia de organización de IAM Identity Center | Almacén de Identity Center o fuente de identidad conectada | Conjuntos de permisos y asignaciones centralizados | Acceso del personal a varias cuentas de la organización |
| Federación SAML directa a roles de IAM | IdP SAML de la organización | Confianza del rol y selección de rol del IdP | Portal SAML existente o integración de federación directa definida |
| Usuarios individuales de IAM | Credenciales de usuario de IAM en cada cuenta | Políticas y grupos locales de IAM | Casos limitados que requieren específicamente una identidad de usuario de IAM |

:::predict Verificación de evidencia: Un ingeniero cambia de equipo, pero quedan usuarios IAM locales en varias cuentas y el acceso se revoca en distintos momentos. ¿Qué control resuelve la brecha del ciclo de vida?
Centralice la autenticación del personal con el proveedor de identidad de la organización y asigne el acceso a las cuentas mediante federación administrada de forma centralizada. Quite la asignación del empleado que se fue en el proveedor y verifique que se revoque su acceso a las cuentas. Revise por separado los usuarios IAM aprovisionados, porque la federación no elimina automáticamente esas identidades.
:::

:::warning Errores comunes
- **Tratar un inicio de sesión exitoso en el IdP como prueba de autorización en AWS.** Revise por separado la asignación de cuenta, la confianza del rol y los permisos del rol.
- **Mantener un usuario de IAM por empleado en cada cuenta.** Prefiera una ruta de federación del personal para reducir las credenciales duplicadas de larga duración y las actualizaciones del ciclo de vida dispersas.
- **Conceder un conjunto de permisos amplio porque se administra centralmente.** El aprovisionamiento central puede distribuir el acceso excesivo con la misma eficacia que el acceso adecuado.
- **Confundir un proveedor SAML con una política de permisos de rol.** El proveedor y la política de confianza establecen quién puede asumir un rol; la política del rol concede acciones.
- **Suponer que retirar a alguien de un grupo cancela de inmediato las sesiones emitidas.** Siga el proceso de incidentes para las credenciales temporales activas y valide el comportamiento de la baja de usuarios.
- **Usar una única ruta de recuperación débil para el inicio de sesión privilegiado.** Proteja las identidades de alto impacto con MFA sólida y pruebe la recuperación sin debilitar el control normal.
:::

:::exam-lens Enfoque del examen
- Distinga la autenticación del personal de la autorización de roles de AWS.
- Elija asignaciones centralizadas de IAM Identity Center para el acceso del personal a varias cuentas.
- Trace la autenticación SAML a través de un IdP, un rol de IAM de confianza, STS y credenciales temporales.
- Diagnostique si un fallo se encuentra en la fuente de identidad, la asignación de cuenta, la confianza del rol o los permisos.
- Seleccione controles de MFA y del ciclo de vida que mantengan un acceso seguro y atribuible.
:::

## Resumen

- La federación permite que el personal acceda a AWS sin un usuario de IAM separado en cada cuenta.
- IAM Identity Center centraliza las asignaciones de cuentas del personal mediante conjuntos de permisos y un portal de acceso.
- La federación SAML directa usa un proveedor de confianza, una política de confianza de rol y credenciales temporales de STS.
- La autenticación, la confianza, los permisos y el ciclo de vida de los usuarios son puntos de control distintos.
- La MFA protege el inicio de sesión, mientras que la supervisión de sesiones y la baja de usuarios completan el diseño operativo.
