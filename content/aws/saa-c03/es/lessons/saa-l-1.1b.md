---
id: saa-l-1.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: es
title: "Roles, STS y acceso entre cuentas: control de acceso basado en roles"
summary: "Configure la confianza de roles entre cuentas, limite la sesión temporal resultante y verifique el acceso con un rol de prueba autorizado."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html
    title: "Delegate access across AWS accounts using IAM roles"
    checked: 2026-12-23
    expect: ["destination account", "originating account"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_common-scenarios_third-party.html
    title: "Access to AWS accounts owned by third parties"
    checked: 2026-12-23
    expect: ["external id", "confused deputy"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
    title: "Grant a user permissions to pass a role to an AWS service"
    checked: 2026-12-23
    expect: ["iam:passrole", "iam:passedtoservice"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html
    title: "AWS CLI reference: sts assume-role"
    checked: 2026-12-23
    expect: ["assumedroleuser", "role chaining", "durationseconds"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/sts/get-caller-identity.html
    title: "AWS CLI reference: sts get-caller-identity"
    checked: 2026-12-23
    expect: ["account", "arn"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Un ejecutor de informes necesita acceso entre dos cuentas
Una empresa de medios ejecuta informes con un rol de carga de trabajo en una cuenta de operaciones. Los informes mensuales depurados residen en una cuenta de finanzas separada. El equipo necesita que el ejecutor lea los informes aprobados y mantenga los datos sin procesar y las cargas fuera de la concesión de acceso. Seguridad también pregunta cómo distinguir la actividad del ejecutor de la de un empleado con un rol no relacionado en la cuenta de operaciones.
:::

## Defina por separado la entrada al rol y el acceso posterior

Un rol de IAM tiene una política de confianza que define quién o qué puede asumirlo. Sus políticas de permisos ayudan a determinar qué puede hacer la sesión resultante. Las credenciales temporales emitidas por AWS Security Token Service representan la sesión del rol asumido. La aplicación subyacente debe usar un proveedor de credenciales compatible para obtener y renovar credenciales temporales. Los empleados pueden obtener sesiones temporales de rol mediante federación de identidades. Las cargas de trabajo reciben un rol adecuado desde el servicio que las ejecuta, como un perfil de instancia de EC2, un rol de tarea de ECS o un rol de ejecución de Lambda.

Para el acceso entre cuentas mediante un rol, la cuenta de origen autoriza al llamador a invocar `sts:AssumeRole` sobre el rol de destino previsto. La política de confianza del rol de destino permite al principal de origen asumirlo sujeto a cualquier condición. Una vez que la llamada tiene éxito, AWS evalúa los intentos de acceso que usan la sesión del rol de destino. La política de confianza no concede acceso a los datos por sí sola. Revise los permisos del rol, la política de recursos, los requisitos del servicio y los controles de cuenta aplicables.

| Pregunta | Configuración a revisar | Observación del ensayo |
|---|---|---|
| ¿Puede el ejecutor de operaciones iniciar una sesión de rol de finanzas? | Permiso de origen para asumir el rol de finanzas específico y confianza de destino | La llamada devuelve la identidad de sesión de rol prevista |
| ¿Puede esa sesión de finanzas leer el objeto de S3 aprobado? | Acción y alcance de recurso solicitados por el rol de destino, más reglas de recurso aplicables | El informe de formación conocido se abre correctamente |
| ¿Puede la sesión leer un informe de formación no aprobado o cargar uno? | Restricciones de mínimo privilegio y controles del lado del recurso | El servicio rechaza las solicitudes fuera de alcance |
| ¿Puede un empleado fuera del grupo de actores aprobado usar la misma ruta? | Configuración de origen y destino para el rol real del empleado | El intento de asunción se rechaza |

STS devuelve un token de sesión y una fecha de expiración junto con las credenciales de acceso temporales. Las aplicaciones necesitan todos los elementos requeridos y un plan de renovación antes de que expiren. Mantenga las credenciales temporales fuera de los registros de soporte y capturas de pantalla. Cuando una sesión de rol ya asume otro rol, el encadenamiento de roles en la CLI y la API limita la siguiente sesión a una hora. El trabajo que puede durar más necesita un mecanismo de renovación aprobado o una ruta de credenciales designada diferente.

## Adapte el ejemplo de rol confiable del fabricante

El [tutorial de delegación entre cuentas de AWS](https://docs.aws.amazon.com/IAM/latest/UserGuide/tutorial_cross-account-with-roles.html) describe un actor de origen que asume un rol en una cuenta de destino para acceder a S3. Este ejemplo confía en un rol de carga de trabajo con nombre de la cuenta de origen. El ID de cuenta y el nombre del rol son marcadores de posición. La política de confianza pertenece al rol de destino. Una política de permisos de destino separada debe permitir las lecturas de objetos aprobados específicas.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "AWS": "arn:aws:iam::111122223333:role/ReportRunnerTraining"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

Pida al equipo propietario de la cuenta que conceda a su rol `ReportRunnerTraining` el permiso `sts:AssumeRole` sobre el ARN del rol de destino previsto. Vincule los permisos en la cuenta de destino a los informes sintéticos y ajuste luego la duración máxima de sesión del rol según la tarea. Evite una confianza amplia para todo un equipo cuando la solicitud nombra un único rol de automatización. Para la trazabilidad, revise el evento de origen y la identidad de sesión de destino en CloudTrail. Use un nombre de sesión coherente o un esquema compatible de identidad de origen para ayudar a los operadores a relacionar la actividad con el trabajo que la inició.

En un entorno aislado autorizado de dos cuentas, use el [comando STS assume-role](https://docs.aws.amazon.com/cli/latest/reference/sts/assume-role.html) con el perfil de origen. Este ejemplo solicita una sesión corta e imprime solo su identificador de rol. Es una comprobación de asunción, independiente de una prueba de acciones sobre recursos. Si el rol está configurado en un perfil de credenciales de AWS CLI aprobado, ejecute las comprobaciones de recursos usando ese perfil en lugar de mostrar o copiar manualmente credenciales temporales.

```bash
aws sts assume-role --profile operations-training \
  --role-arn arn:aws:iam::444455556666:role/ApprovedReportReaderTraining \
  --role-session-name reconciliation-test \
  --duration-seconds 900 \
  --query 'AssumedRoleUser.Arn' --output text
```

Antes de probar recursos, ejecute `aws sts get-caller-identity` usando el perfil del rol de destino y verifique la cuenta y el ARN de la sesión de rol. Luego lea un objeto de formación aprobado e intente la lectura o escritura fuera de alcance usando el mismo perfil. Una asunción de rol exitosa por sí sola no demuestra que la lectura del objeto esté autorizada. Un problema de renovación de credenciales también puede detener un trabajo aunque las políticas sean correctas. Incluya una prueba después de que termine la primera sesión corta y confirme que la carga de trabajo sigue la ruta de renovación esperada.

## Mantenga acotado el acceso de terceros y el paso de roles

Cuando un servicio de terceros asume roles de clientes en nombre de varios clientes, use el diseño de external ID de AWS con un valor único para la relación con el cliente. Configure la política de confianza para el principal esperado del proveedor y el external ID. El valor identifica la relación para la comprobación de confianza. Trate la autenticación de IAM y los permisos acotados del rol como los controles que protegen los datos. Pida al proveedor una prueba de formación exitosa con el ID asignado y verifique el rechazo cuando el ID requerido falta en el entorno aislado. Durante la baja del servicio, retire la entrada de confianza y revise cualquier permiso independiente sobre recursos.

Pasar un rol a un servicio de AWS es una operación distinta. Un rol de despliegue puede necesitar el permiso `iam:PassRole` para elegir el rol de ejecución de una función Lambda. Acote ese permiso a los ARN de rol aprobados y al servicio de AWS de destino cuando sea compatible. El servicio Lambda asume el rol de ejecución según su política de confianza. La persona que despliega la función no necesita los permisos de ejecución de la función en su propia sesión. Incluya el ARN del rol de ejecución aprobado y el servicio receptor en la revisión del despliegue.

:::exam-lens Siga al principal en cada traspaso
Compruebe quién puede asumir el rol, qué sesión crea AWS y qué puede hacer esa sesión. Para la delegación a terceros, verifique el external ID esperado en el lado de la confianza. Para los despliegues de servicios, identifique el rol que quien despliega puede pasar y el servicio que lo usará.
:::

## Revise juntos al llamador y al destino

Durante el ensayo, el operador de la cuenta de origen comprueba la identidad activa antes de intentar el cambio de rol. El equipo de destino es propietario de la política de confianza y confirma el ARN del llamador. Registre el ARN devuelto por la llamada de asunción de rol y use después un perfil de formación aprobado configurado para asumir el rol en una comprobación de destino separada de solo lectura. Un ARN de rol devuelto demuestra que la ruta de confianza funcionó. La lectura del objeto demuestra la autorización posterior de la API de AWS para ese objeto. Revise ambos resultados de forma independiente.

Programe un segundo ensayo con un rol que el destino nunca aprobó. El resultado esperado es una asunción de rol fallida. Conserve la denegación esperada junto con la prueba exitosa y la decisión de despliegue. Si el proveedor externo rota a un nuevo rol de AWS, actualice las condiciones de confianza mediante el proceso de aprobación y repita ambas pruebas. Cuando finalice el contrato, retire la entrada de confianza y revise también cualquier concesión permanente de política de recursos al proveedor. Un cambio solo en la confianza del rol deja otras rutas de acceso aprobadas pendientes de revisión.
