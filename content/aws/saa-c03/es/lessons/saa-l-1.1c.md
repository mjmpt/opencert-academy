---
id: saa-l-1.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: es
title: "Seguridad multicuenta: Organizations, SCP, Control Tower, Identity Center y federación"
summary: "Separe los controles de cuenta del acceso de los usuarios y verifique los controles heredados a lo largo de una jerarquía de AWS Organizations."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_scps.html
    title: "AWS Organizations service control policies"
    checked: 2026-12-23
    expect: ["management account", "service control policies"]
  - url: https://docs.aws.amazon.com/organizations/latest/userguide/orgs_manage_policies_rcps.html
    title: "AWS Organizations resource control policies"
    checked: 2026-12-23
    expect: ["maximum available permissions", "never grants permissions"]
  - url: https://docs.aws.amazon.com/controltower/latest/userguide/how-controls-work.html
    title: "How AWS Control Tower controls work"
    checked: 2026-12-23
    expect: ["detective", "proactive", "cloudformation hooks"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/permissionsetsconcept.html
    title: "Manage AWS accounts with IAM Identity Center permission sets"
    checked: 2026-12-23
    expect: ["permission set", "collection"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html
    title: "AWS CLI reference: list-policies-for-target"
    checked: 2026-12-23
    expect: ["attached directly", "service_control_policy"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Dos cuentas de AWS adquiridas deben seguir los controles de producción
Una empresa adquiere un servicio que usa dos cuentas de AWS. Los recursos de producción deben incorporarse al diseño existente de registro y acceso. Los desarrolladores necesitan permisos de experimentación más amplios en un entorno aislado dedicado. El auditor pregunta cómo saber si una restricción se hereda de una unidad organizativa, si los ingenieros adecuados tienen acceso a la cuenta y si un despliegue fue bloqueado o simplemente marcado.
:::

## Defina los límites y responsabilidades de las cuentas

AWS Organizations agrupa las cuentas en unidades organizativas (OU). Comience con grupos basados en requisitos compartidos, como producción y entorno aislado. Una cuenta separa la propiedad de los recursos y crea un límite para muchas cuotas de servicio y permisos. Una OU agrupa cuentas para la gestión común de políticas. Mantenga cuentas separadas para responsabilidades como el archivo de registros y la auditoría cuando la organización necesite operadores distintos y una separación más estricta. Determine dónde tienen lugar la creación de cuentas, los cambios de políticas y la administración delegada.

Use AWS Control Tower cuando el equipo necesite una configuración administrada de landing zone y una inscripción repetible de cuentas. Account Factory admite el aprovisionamiento estandarizado de cuentas. Defina qué recursos base, roles autorizados y ajustes de registro deben existir antes de que un equipo reciba su cuenta. Al inscribir una cuenta existente, compare sus recursos y configuración actuales con los requisitos de la landing zone y verifique su compatibilidad. Registre la OU exacta y los controles antes de moverla. Algunas aplicaciones dependen de un permiso permitido en una OU y restringido en otra, así que pruebe primero sus rutas documentadas.

| Pregunta | Mecanismo | Evidencia |
|---|---|---|
| ¿Qué puede intentar como máximo un principal cubierto en esta cuenta miembro? | Service control policy | SCP directas y heredadas y una solicitud verificada con el principal previsto |
| ¿Qué permisos siguen siendo posibles sobre un recurso cubierto de la organización? | Resource control policy | Alcance de servicios compatibles y controles del lado del recurso |
| ¿Qué empleados pueden iniciar una sesión de cuenta con un rol asignado? | Permission set y asignación de IAM Identity Center | Pertenencia al grupo, asignación de cuenta e inicio de sesión esperado exitoso |
| ¿Puede un recurso compatible aprovisionado por plantilla superar una línea base antes de crearse? | Control proactivo de Control Tower | Resultado del aprovisionamiento de CloudFormation para la plantilla probada |
| ¿Cumplen una regla los recursos ya desplegados? | Control detectivo | Un hallazgo o resultado de cumplimiento con un responsable de respuesta registrado |

## Separe el control de la concesión real

Una SCP limita los permisos máximos posibles de los principales afectados en las cuentas miembro. No concede esos permisos. Por ejemplo, un permission set de Identity Center puede otorgar permiso para describir instancias EC2 mientras una política de OU restringe acciones fuera del diseño de despliegue aprobado. Las SCP no afectan a los usuarios ni roles de la cuenta de administración de Organizations. Use identidades de práctica cuidadosamente acotadas en una cuenta miembro para probar el control y reserve la cuenta de administración para el trabajo organizativo necesario.

Una RCP establece los permisos máximos disponibles sobre los recursos compatibles en la organización. Las RCP son un tipo de política distinto para el lado del recurso del acceso. Compruebe la lista actual de servicios compatibles antes de depender de una. Una RCP por sí sola no concede acceso a un ingeniero. Revise los cambios de autorización de recursos junto con las políticas de IAM que conceden permisos y los controles a nivel de cuenta aplicables. Una política copiada con un alcance amplio de recursos puede afectar a aplicaciones que el ticket de cambio original no enumeró. Comience en una OU de entorno aislado y pruebe la ruta aprobada de la aplicación y una solicitud rechazada.

Los permission sets de IAM Identity Center son conjuntos reutilizables de políticas para el acceso a cuentas de AWS asignadas. Asigne un grupo de negocio específico a las cuentas previstas con el permission set correspondiente. Para la adquisición, otorgue al equipo operativo su acceso esperado de lectura en producción por separado del despliegue en el entorno aislado. Un inicio de sesión único exitoso solo demuestra que el proveedor de identidad admite al usuario. Confirme que la sesión asignada está disponible para la cuenta prevista y que otra cuenta queda fuera de la asignación. Compruebe la sincronización de grupos del proveedor de identidad y el estado de MFA según el procedimiento de inicio de sesión aprobado.

## Inspeccione las políticas directas y heredadas durante el traslado

La [referencia de AWS CLI de Organizations](https://docs.aws.amazon.com/cli/latest/reference/organizations/list-policies-for-target.html#examples) incluye un ejemplo que recupera las SCP adjuntas directamente a una cuenta. Esta versión de solo lectura usa un ID de cuenta miembro ilustrativo y selecciona identificadores y nombres. Ejecútela desde una sesión autorizada de administración de la organización en un entorno aislado.

```bash
aws organizations list-policies-for-target \
  --target-id 111122223333 --filter SERVICE_CONTROL_POLICY \
  --query 'Policies[].{PolicyId:Id,Name:Name}' --output json
```

Una lista directa puede estar vacía o contener solo una política base mientras se heredan más restricciones. Inspeccione la OU padre de la cuenta y cada ancestro hasta la raíz de la organización. Use el mismo comando con el ID de la OU o de la raíz para inspeccionar las asociaciones directas en esos niveles. Lea las reglas y condiciones aplicables en cada política. El nombre de una política adjunta por sí solo no demuestra qué operaciones permite. Conserve la jerarquía, los ID de política directos y las operaciones exactas verificadas en el registro de cambios.

Por ejemplo, la OU de producción permite un flujo de trabajo de auditoría de solo lectura en una Región aprobada, y la OU de entorno aislado tiene una línea base distinta. Al mover la cuenta adquirida, inspeccione qué políticas padre cambiarán y use luego un despliegue o lectura sintéticos aprobados para verificar el resultado en esa cuenta. Compare el permission set usado por el usuario con la identidad de sesión de rol en el registro de la solicitud. Si la operación se deniega, conserve tanto la sentencia de permiso de IAM como la referencia de la política de organización aplicable en la revisión. No se base en una reproducción desde la cuenta de administración para determinar si se aplica una SCP de cuenta miembro.

## Elija un comportamiento de Control Tower para el requisito de garantía

Los controles preventivos restringen operaciones seleccionadas. Los controles detectivos pueden identificar recursos desplegados cuya configuración incumple una regla y proporcionar al equipo evidencia para investigar. Los controles proactivos pueden comprobar declaraciones de recursos compatibles antes del aprovisionamiento mediante CloudFormation. Verifique cómo se implementa el control específico elegido y qué cuentas y Regiones cubre. Si un ingeniero crea un recurso por una ruta diferente, un control proactivo para CloudFormation no valida por sí solo esa ruta de despliegue.

Registre el primer despliegue de producción de la cuenta y verifique que el destino central de registros esperado reciba su registro. Asigne un responsable para actuar ante un resultado detectivo y un responsable para aprobar una excepción temporal. Ensaye cómo devolverá el equipo la cuenta al estado aprobado anterior si la inscripción o un traslado de OU cambian inesperadamente los permisos necesarios. Una cuenta con una etiqueta correcta aún puede tener desviaciones o una asignación de grupo ausente. Cierre el ticket con el comportamiento observado de la aplicación y los controles de cuenta.

:::exam-lens Localice las concesiones de permisos y los límites organizativos
Organizations aporta la jerarquía. Las SCP y RCP fijan límites en su alcance compatible, Identity Center asigna usuarios y grupos a permission sets y Control Tower aporta controles de landing zone. Compruebe la ruta de políticas heredadas y la sesión real de la cuenta antes de juzgar el acceso resultante.
:::

## Registre el traslado como un cambio

Tome el inventario de la cuenta antes del traslado y registre las asociaciones de políticas en ambas rutas de OU. Pida al responsable de la carga de trabajo que ejecute una comprobación de producción de solo lectura y su despliegue de prueba habitual en la cuenta de pruebas adecuada. El responsable de la aplicación puede identificar un fallo causado por el nuevo control antes de que otras cuentas sigan la misma ruta.
