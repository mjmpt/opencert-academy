---
id: saa-l-1.1
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.1]
lang: es
title: "Proteger el acceso a los recursos de AWS: identidades IAM, políticas y lógica de evaluación"
summary: "Diseñe un rol de AWS con mínimo privilegio, valide su política de identidad y verifique tanto las operaciones permitidas como las denegadas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM"
    checked: 2026-12-23
    expect: ["temporary credentials", "least-privilege"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "permissions boundary"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_testing-policies.html
    title: "IAM policy testing with the IAM policy simulator"
    checked: 2026-12-23
    expect: ["policy simulator", "live aws environment"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html
    title: "IAM Access Analyzer examples using AWS CLI"
    checked: 2026-12-23
    expect: ["validate-policy", "policy-document"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief La auditoría pregunta quién puede descargar los informes financieros
Una empresa de medios encuentra credenciales permanentes de AWS en portátiles de desarrolladores y ningún responsable claro para los accesos heredados. Finanzas pide al equipo conceder a un proceso de conciliación acceso de lectura a los informes aprobados y mantener restringidos los demás datos. También debe demostrar que los empleados usan sesiones temporales y que las nuevas cargas de trabajo reciben solo los permisos escritos en sus tickets de soporte.
:::

## Elija la identidad antes de escribir permisos

Use el usuario raíz de la cuenta de AWS para tareas a nivel de cuenta que lo requieran. Proteja su inicio de sesión, exija MFA y elimine cualquier clave de acceso raíz. Mantenga un procedimiento autorizado de recuperación para la cuenta. En una organización que administra de forma centralizada el acceso raíz de las cuentas miembro, revise el enfoque de la organización respecto a las credenciales raíz de los miembros y las tareas con privilegios. La administración rutinaria corresponde a un rol administrativo asignado por separado con sesiones identificables y registro.

Use federación, como IAM Identity Center, para los empleados que acceden a AWS. Inician sesión mediante el proveedor de identidad configurado y obtienen sesiones temporales con el acceso aprobado. Asocie MFA al flujo de inicio de sesión configurado y pruébelo con una identidad de prueba dedicada. Un usuario de IAM es una identidad persistente y puede ser necesario para una herramienta heredada documentada, pero aplique mínimo privilegio y un plan revisado por su responsable para cualquier credencial que necesite. Un grupo de IAM reúne usuarios de IAM para asignar permisos. No puede ser por sí mismo un principal en una política de recursos.

Las cargas de trabajo reciben permisos mediante un rol de IAM admitido por su servicio de cómputo. El rol tiene una política de confianza que determina quién o qué puede asumirlo y una política de permisos que determina qué acciones puede realizar la sesión resultante. Mantenga el rol de la aplicación separado de la persona que la despliega, para que cada uno tenga solo los permisos necesarios. En el ticket de finanzas, el trabajo de conciliación necesita leer informes almacenados. Quien lo despliega puede necesitar permisos no relacionados de compilación y despliegue sin conservar también permiso para leer los informes.

## Aplique la evaluación de políticas a una solicitud concreta

| Política | Propósito | Pregunta para verificar |
|---|---|---|
| Política basada en identidad | Concede permisos seleccionados a un usuario, grupo o rol | ¿Está permitida la acción solicitada para el recurso exacto? |
| Política basada en recursos | Controla qué principales pueden acceder a un recurso compatible | ¿Confía el recurso en la identidad o cuenta prevista? |
| Límite de permisos | Limita los permisos basados en identidad que un usuario o rol puede recibir | ¿Está la identidad delegada restringida al conjunto de permisos aprobado? |
| Service control policy | Fija un límite máximo de permisos para las cuentas cubiertas en una organización | ¿Permite el control la actividad en esa cuenta miembro? |
| Resource control policy | Fija los permisos disponibles sobre los recursos cubiertos en una organización | ¿Permite el control del lado del recurso la operación solicitada? |
| Política de sesión | Limita los permisos de una sesión temporal | ¿Encaja la acción en el alcance de la sesión actual? |

Comience por la solicitud exacta. Registre el principal, la acción, el recurso y cualquier valor de condición que use la política. Las solicitudes carecen de permiso por defecto. Una denegación explícita aplicable prevalece sobre una autorización. Para una identidad autorizada mediante una política de identidad, evalúe también su límite de permisos y los controles de organización aplicables además de esa política. En una configuración real, una política de recursos o una confianza entre cuentas y un requisito de autorización propio del servicio también pueden afectar el resultado. Use la documentación de evaluación para saber qué políticas se aplican a ese principal y recurso en lugar de tratar un ejercicio pequeño como un simulador completo de políticas de AWS.

Cuando delegue la creación de roles, exija un límite de permisos aprobado donde corresponda y limite quién puede modificar el límite o la relación de confianza. Un límite de permisos por sí solo no concede ningún permiso. Si el rol necesita una nueva ruta de datos, revise la solicitud de permiso frente a la carga de trabajo esperada y conserve la versión funcional anterior de la política. Evalúe el alcance y la reutilización de una política administrada por el cliente antes de instalar una política administrada amplia en todo un grupo.

## Adapte el ejemplo de política de S3 del fabricante

Los [ejemplos de políticas basadas en identidad de Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html) muestran permisos de objetos restringidos a un prefijo. Esta adaptación es para el ejecutor del trabajo que recupera objetos con claves conocidas en el prefijo de formación aprobado. Guárdela como `reports-read.json` en un directorio de práctica. El nombre del bucket es ilustrativo. El listado de un bucket de S3 usa el ARN del bucket y la acción `s3:ListBucket`. En cambio, leer un objeto conocido usa `s3:GetObject` y el ARN de un objeto. El ticket del ejecutor requiere lecturas de objetos sin una operación de listado separada.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "ReadApprovedReports",
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::finance-training/approved/*"
    }
  ]
}
```

El [ejemplo de validación de políticas de AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_accessanalyzer_code_examples.html) usa el comando `validate-policy` de IAM Access Analyzer. Esta variante selecciona de forma explícita `IDENTITY_POLICY` porque el ejemplo está pensado para los permisos de un rol. Ejecútelo con una identidad autorizada de AWS CLI v2 en un entorno aislado. El comando analiza el documento local y no lo adjunta ni concede permisos.

```bash
aws accessanalyzer validate-policy --region eu-west-1 \
  --policy-type IDENTITY_POLICY --policy-document file://reports-read.json
```

Revise los hallazgos de validación y compare la acción permitida y el ARN con el ticket del trabajo. La validación comprueba el documento frente a la gramática y las prácticas recomendadas de las políticas de IAM. Verifique el acceso real por separado porque el resultado no representa todas las políticas y condiciones de acceso en una cuenta desplegada. En un entorno aislado con informes sintéticos, asuma el rol de formación y lea un objeto conocido en `approved/`. Pruebe un objeto conocido en otro prefijo de prueba y verifique que el acceso se deniegue. Compruebe también que una operación de escritura quede fuera de las acciones permitidas. Si la lectura aprobada falla, examine el principal exacto y el contexto de la solicitud, los permisos del rol y los controles sobre el bucket. Registre los resultados observados sin exponer el contenido de los informes.

Mantenga actualizada la evidencia de permisos del trabajo. El responsable del rol revisa la lista de acciones aprobadas y retira privilegios cuando el trabajo cambia. Los hallazgos de IAM Access Analyzer, la actividad de CloudTrail y los datos de último acceso pueden ayudar en la revisión. Algunas operaciones son poco frecuentes, como la recuperación periódica. Verifique esos casos de uso con el equipo responsable antes de decidir si un permiso aparentemente sin uso puede retirarse con seguridad. Una revisión distingue el acceso necesario en operaciones rutinarias del acceso de emergencia regido por un flujo de trabajo separado.

:::exam-lens Relacione el tipo de política con la decisión de acceso
Identifique el actor y la solicitud exacta. Una política de confianza controla quién puede asumir un rol. Las políticas de identidad o de recursos aportan permisos, y los límites y controles de organización restringen el alcance donde corresponda. Un diseño verificado de mínimo privilegio incluye un acceso esperado exitoso y evidencia de que las acciones fuera de alcance se rechazan.
:::

## Vuelva a probar cuando cambie la carga de trabajo o la ruta

Ejecute la comprobación de políticas con el mismo rol que usará la carga de trabajo. Un desarrollador que ejecuta un comando con un perfil administrativo ejercita un conjunto diferente de permisos y no puede verificar el despliegue. Prepare dos objetos en el mismo bucket de formación. Coloque uno dentro del prefijo aprobado y otro junto a él. La lectura permitida debe devolver el objeto aprobado. La lectura adyacente debe devolver un error de autorización. Registre el ARN del rol, el bucket y la clave del objeto para cada prueba. Mantenga el contenido de los objetos fuera del ticket.

El responsable del cambio puede revisar entonces un seguimiento habitual. La carga de trabajo necesita buscar informes usando un prefijo de fecha. Añadir `s3:ListBucket` sobre el bucket aprobado es un cambio distinto de añadir `s3:GetObject` a un ARN de objeto. Evalúe el filtro de prefijo previsto e incluya un intento de listado contra un prefijo vecino en la siguiente prueba. Mantenga vigentes los permisos de la ruta de lectura previamente desplegada durante toda la prueba.
