---
id: clf-l-2.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.3]
lang: es
title: "Gestión de accesos: usuarios, roles y políticas de IAM, el usuario raíz e IAM Identity Center"
summary: "Quién puede hacer qué en una cuenta de AWS, por qué el usuario raíz se mantiene bajo llave, cómo funcionan las políticas, los roles y el mínimo privilegio, y dónde encajan IAM Identity Center y Secrets Manager."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
    title: "Security best practices in IAM (AWS documentation)"
    checked: 2026-11-24
    expect: ["temporary credentials", "least-privilege", "MFA"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html
    title: "AWS account root user (AWS documentation)"
    checked: 2026-11-24
    expect: ["root user"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/what-is.html
    title: "What is IAM Identity Center? (AWS documentation)"
    checked: 2026-11-24
    expect: ["IAM Identity Center"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["rotate"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
    title: "IAM policy evaluation logic"
    checked: 2026-12-23
    expect: ["explicit deny", "identity-based policies"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html
    title: "Identity-based policy examples for Amazon S3"
    checked: 2026-12-23
    expect: ["s3:getobject", "s3:putobject", "s3:listbucket"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html
    title: "Generate credential reports for your AWS account"
    checked: 2026-12-23
    expect: ["credential report", "generated within the past four hours"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/iam/get-credential-report.html
    title: "AWS CLI command reference: get-credential-report"
    checked: 2026-12-23
    expect: ["base64-encoded", "generatedtime"]
  - url: https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html
    title: "Revoke user access in IAM Identity Center"
    checked: 2026-12-23
    expect: ["permission set assignments", "revoke user access"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/rotating-secrets.html
    title: "Rotate AWS Secrets Manager secrets"
    checked: 2026-12-23
    expect: ["automatic rotation", "rotation by lambda function"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/access_policies_identity-vs-resource.html
    title: "Identity-based policies and resource-based policies"
    checked: 2026-12-24
    expect: ["Identity-based policies are attached", "Resource-based policies are attached", "both accounts"]
  - url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic_policy-eval-basics.html
    title: "Policy evaluation for requests within a single account"
    checked: 2026-12-24
    expect: ["explicit deny in any", "same account"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Corrección de acceso antes de auditoría
Una función Lambda debe leer un archivo de campaña y escribir un informe, sin listar el bucket de origen ni borrar el dato. El ticket exige mínimo privilegio y comprobar la prioridad del Deny explícito.
:::

## Escenario

Una agencia de marketing abrió su cuenta de AWS hace dos años con el correo electrónico del fundador. Todos siguen entrando como usuario raíz con una contraseña compartida. La clave de acceso de un script de informes nocturno está pegada en un documento compartido, y un contratista que se fue en primavera todavía conoce la contraseña. Un cliente ha programado una revisión de seguridad para el próximo mes. El nuevo gerente de TI recibe un ticket: "Arregle los accesos antes de la revisión. Nadie usa el usuario raíz, cada uno tiene su propio inicio de sesión, y el script deja de usar una clave guardada".

## Lo que necesita saber
### El usuario raíz

El correo electrónico y la contraseña que se usaron para crear la cuenta pertenecen al **usuario raíz (root user)**. Tiene acceso completo a todos los servicios y recursos de la cuenta, y las políticas de IAM de la cuenta no pueden limitarlo. Por ese poder, AWS recomienda:

- Proteger el usuario raíz con **MFA**. AWS exige MFA para los usuarios raíz, pero usted sigue registrando y protegiendo el dispositivo.
- No crear claves de acceso para el usuario raíz.
- Usarlo solo para las tareas que lo requieren, y usar otras identidades para el trabajo diario.

Las tareas que requieren el usuario raíz incluyen cambiar el correo electrónico o la contraseña del usuario raíz, cerrar la cuenta, restaurar permisos cuando el único administrador de IAM se ha bloqueado a sí mismo, y editar una política de bucket de S3 que deniega a todos los principales. La documentación de IAM mantiene la lista completa.

### Bloques básicos de IAM

**AWS Identity and Access Management (IAM)** controla quién puede iniciar sesión (autenticación) y qué puede hacer (autorización).

| Elemento | Qué es | Para qué se usa |
|---|---|---|
| **Usuario de IAM** | Una identidad con credenciales de largo plazo en una cuenta | Casos raros que no pueden usar federación o roles |
| **Grupo de IAM** | Un conjunto de usuarios que comparten políticas | Dar los mismos permisos a varios usuarios |
| **Rol de IAM** | Una identidad que asume alguien o algo, con credenciales temporales | Cargas de trabajo en AWS, acceso entre cuentas, personal federado |
| **Política de IAM** | Un documento JSON que permite o deniega acciones sobre recursos | Definir permisos |

### Cómo funcionan las políticas

Una política tiene declaraciones (statements). Cada declaración tiene un **Effect** (Allow o Deny), **Actions** (como `s3:GetObject`), **Resources** (como un bucket concreto) y **Conditions** opcionales. Las solicitudes se deniegan por defecto. Un Allow explícito concede acceso, y un Deny explícito siempre gana a un Allow.

Las **políticas administradas por AWS** las escribe y actualiza AWS para funciones de trabajo habituales. Las **políticas administradas por el cliente** son suyas y pueden ser más precisas. Empiece con políticas administradas para ponerse en marcha, y luego pase a políticas administradas por el cliente que concedan solo lo necesario.

### Buenas prácticas que el examen evalúa

- **Mínimo privilegio**: conceda solo los permisos que necesita una tarea, y después ajústelos con datos de acceso.
- **Credenciales temporales**: las personas inician sesión mediante federación, y las cargas de trabajo usan roles. Una instancia EC2 o una función de Lambda recibe un rol de IAM en lugar de una clave de acceso guardada.
- **MFA** para cada persona con acceso a la consola, y sobre todo para el usuario raíz.
- **Elimine lo que no se usa**: usuarios, roles, claves y permisos. IAM muestra la información de último uso para ayudarle.
- **Use condiciones** para añadir barreras de protección, como exigir MFA o una red concreta.

### IAM Identity Center

**AWS IAM Identity Center** es la forma recomendada de dar acceso a la plantilla a muchas cuentas y aplicaciones de AWS. Los usuarios inician sesión una vez, usando el directorio de Identity Center o un proveedor de identidades externo como Microsoft Entra ID u Okta. Los **conjuntos de permisos (permission sets)** definen qué puede hacer un usuario en cada cuenta, y Identity Center crea los roles correspondientes. Cuando alguien se va, desactivarlo en el proveedor de identidades elimina el acceso en todas partes.

### Secretos y claves

**AWS Secrets Manager** guarda secretos como contraseñas de bases de datos y claves de API, controla quién puede leerlos con IAM, y puede **rotarlos** automáticamente. **AWS Systems Manager Parameter Store** guarda valores de configuración y secretos más sencillos. Las aplicaciones obtienen el secreto en tiempo de ejecución, así que nunca está en el código ni en un documento compartido.

### Comparar formas de dar acceso

| Necesidad | Mejor opción |
|---|---|
| Acceso del personal a varias cuentas con un solo inicio de sesión | IAM Identity Center con conjuntos de permisos |
| Una instancia EC2 que lee de S3 | Rol de IAM adjunto a la instancia |
| Una cuenta de socio que lee un bucket | Rol de IAM entre cuentas o política de bucket |
| Una herramienta de terceros que no puede usar roles | Usuario de IAM con una política restringida y claves rotadas, como último recurso |

## Cómo funciona en la práctica


```oca-lab
{
  "id": "clf-l-2-3-iam-policy",
  "type": "policy",
  "title": "Evaluar mínimo privilegio y denegación explícita de AWS IAM",
  "prompt": "Habilita las reglas mínimas para que el rol Lambda pueda leer campaigns/q4.csv y escribir reports/q4.csv, sin borrar el archivo de entrada ni enumerar el bucket de origen.",
  "trademark": "Ejercicio simulado de políticas AWS IAM. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "rules": [
    {
      "id": "iam-lambda-read-campaign",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-lambda-write-reports",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "enabled": false
    },
    {
      "id": "iam-lambda-broad-delete-legacy",
      "effect": "ALLOW",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": true
    },
    {
      "id": "iam-explicit-deny-delete-campaign",
      "effect": "DENY",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "El rol Lambda lee agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "ALLOW",
      "explain": "Allow explícito concede acceso de lectura al bucket de campañas de origen."
    },
    {
      "label": "El rol Lambda escribe en agency-reports",
      "subject": "reporting_lambda_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::agency-reports/reports/q4.csv",
      "expect": "ALLOW",
      "explain": "Habilita iam-lambda-write-reports para que el rol escriba los informes terminados."
    },
    {
      "label": "El rol Lambda intenta s3:DeleteObject en agency-campaign-data",
      "subject": "reporting_lambda_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv",
      "expect": "DENY",
      "explain": "Habilita iam-explicit-deny-delete-campaign (o deshabilita el Allow heredado): un Deny explícito siempre prevalece sobre cualquier Allow."
    },
    {
      "label": "El rol Lambda intenta enumerar el bucket de origen",
      "subject": "reporting_lambda_role",
      "action": "s3:ListBucket",
      "resource": "arn:aws:s3:::agency-campaign-data",
      "expect": "DENY",
      "explain": "El worker lee una clave conocida. Ninguna regla concede la acción ListBucket a nivel de bucket."
    }
  ]
}
```

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    },
    {
      "Effect": "Allow",
      "Action": "s3:PutObject",
      "Resource": "arn:aws:s3:::agency-reports/reports/q4.csv"
    }
  ]
}
```

```bash
aws iam get-credential-report --query Content --output text | base64 --decode > credential-report.csv
```

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyRequestsWithoutTLS",
      "Effect": "Deny",
      "Principal": "*",
      "Action": "s3:*",
      "Resource": [
        "arn:aws:s3:::agency-campaign-data",
        "arn:aws:s3:::agency-campaign-data/*"
      ],
      "Condition": { "Bool": { "aws:SecureTransport": "false" } }
    },
    {
      "Sid": "AllowReportRoleReadInput",
      "Effect": "Allow",
      "Principal": { "AWS": "arn:aws:iam::111122223333:role/reporting_lambda_role" },
      "Action": "s3:GetObject",
      "Resource": "arn:aws:s3:::agency-campaign-data/campaigns/q4.csv"
    }
  ]
}
```

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": { "Service": "lambda.amazonaws.com" },
      "Action": "sts:AssumeRole"
    }
  ]
}
```


El gerente de TI planifica la solución como un solo cambio con cuatro pasos.

### Una política de mínimo privilegio para el script

El rol puede leer un bucket y escribir en otro. No se permite nada más, porque todo lo que no está permitido se deniega por defecto.

### Comprobar el resultado

El panel de IAM de la consola muestra recomendaciones de seguridad, como MFA para el usuario raíz. Desde la CLI:

El resumen cuenta usuarios, roles y dispositivos MFA. El informe de credenciales enumera a cada usuario con la antigüedad de su contraseña y de sus claves y su último uso, y ese informe va al paquete de evidencias para el cliente.

:::predict Prevé antes de comprobar: un grupo permite `s3:*` y otro deniega `s3:DeleteObject` para `agency-campaign-data/*`. ¿Puede el usuario borrar objetos?
No. Un **Deny explícito** prevalece sobre cualquier Allow. Reduce también el permiso amplio y concede solo acciones y recursos necesarios.
:::

:::warning Trampas comunes de IAM
Un Allow no neutraliza un Deny explícito. `s3:GetObject` y `s3:ListBucket` son acciones distintas con ARN de objeto y de bucket. No concedas listar si el worker conoce la clave.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-2.3
Distingue usuarios, grupos, roles y políticas; aplica mínimo privilegio; comprende MFA, credenciales y precedencia de Deny sobre Allow.
:::

### Revisar permisos efectivos y evidencia de credenciales

Evalúa cada solicitud con el principal que la realiza, la acción, el recurso y el contexto. Una política basada en identidad puede permitir `s3:GetObject` sobre el ARN del archivo de entrada, pero no concede por ese motivo `s3:ListBucket`. Esa acción se aplica al ARN del bucket. Para escribir el informe, el rol necesita `s3:PutObject` únicamente sobre el objeto de destino. El acceso a la clave de entrada no debe incluir `s3:DeleteObject`. Si una política heredada amplia concede borrado, una denegación explícita de ese recurso prevalece. En producción, elimina el Allow sobrante cuando sea posible; mantener permisos contradictorios hace más difícil revisar el acceso.

La política de confianza del rol y la política de permisos resuelven preguntas distintas. La primera determina quién puede asumir el rol; en esta fixture, la entidad de confianza es el servicio Lambda. La segunda determina qué puede hacer el rol después de asumirlo. No otorgues permisos de administración al servicio para resolver un error de acceso a un solo objeto. Revisa el mensaje de denegación, confirma el ARN exacto y añade únicamente la acción requerida en el recurso correcto. Una condición como `aws:SecureTransport` puede exigir TLS en las solicitudes al bucket, pero no sustituye permisos de lectura o escritura.

El informe de credenciales de IAM sirve para revisar el estado de credenciales de usuarios IAM, como fechas de uso o rotación. El comando de esta lección recupera el informe disponible y lo decodifica localmente; no crea usuarios ni rota claves. Trata el CSV como información sensible, limita el acceso al archivo, bórralo de ubicaciones compartidas cuando ya no se necesite y no lo incluyas en una captura o repositorio. Para acceso humano, prefiere credenciales temporales mediante IAM Identity Center y MFA en lugar de compartir claves de larga duración. La documentación describe [políticas de ejemplo para Amazon S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/example-policies-s3.html), la [revocación de permisos de usuario en IAM Identity Center](https://docs.aws.amazon.com/singlesignon/latest/userguide/revoke-user-permissions.html) y el [informe de credenciales de IAM](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_credentials_getting-report.html).

## Errores comunes

- **Usar el usuario raíz para el trabajo diario.** Las políticas de IAM no pueden limitar al usuario raíz. Protéjalo con MFA y úselo solo para tareas exclusivas del usuario raíz.
- **Guardar claves de acceso en instancias o en el código.** Adjunta un rol y deja que AWS entregue credenciales temporales.
- **Conceder AdministratorAccess para avanzar más rápido.** Empiece con el mínimo privilegio y añada permisos cuando surja una necesidad real.
- **Pensar que un Allow gana a un Deny.** Un Deny explícito siempre gana.
- **Crear usuarios de IAM en cada cuenta para cada persona.** Usa IAM Identity Center para el inicio de sesión centralizado entre cuentas.

## Enfoque del examen

- Explicar por qué el usuario raíz debe protegerse con MFA y reservarse para tareas exclusivas del usuario raíz.
- Distinguir usuarios, grupos, roles y políticas de IAM, y elegir un rol para las cargas de trabajo.
- Aplicar el mínimo privilegio y reconocer las reglas de denegación por defecto y de Deny explícito.
- Elegir IAM Identity Center para el inicio de sesión único del personal entre cuentas.
- Elegir Secrets Manager para guardar y rotar credenciales.

## Resumen

- El usuario raíz tiene acceso completo e ilimitado; protéjalo con MFA y evite usarlo a diario.
- Los usuarios, grupos, roles y políticas de IAM definen quién puede hacer qué; los roles dan credenciales temporales.
- Las solicitudes se deniegan por defecto, Allow concede, y un Deny explícito siempre gana.
- IAM Identity Center da al personal un solo inicio de sesión para muchas cuentas mediante conjuntos de permisos.
- Secrets Manager guarda y rota los secretos para que nunca estén en el código ni en documentos.
