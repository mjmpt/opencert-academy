---
id: dva3-l-2.1
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: es
title: 'IAM para desarrolladores: roles, políticas, STS y acceso entre cuentas'
summary: Políticas de identidad y de recursos, cómo se evalúa una solicitud, roles y políticas de confianza, AssumeRole, PassRole y patrones entre cuentas.
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_policies_evaluation-logic.html
  title: Policy evaluation logic (AWS IAM)
  checked: 2026-12-13
  expect:
  - explicit deny
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles.html
  title: IAM roles
  checked: 2026-12-13
  expect:
  - iam role
  - temporary
- url: https://docs.aws.amazon.com/STS/latest/APIReference/API_AssumeRole.html
  title: AssumeRole (AWS STS API reference)
  checked: 2026-12-13
  expect:
  - assumerole
  - durationseconds
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/id_roles_use_passrole.html
  title: Grant a user permissions to pass a role to an AWS service
  checked: 2026-12-13
  expect:
  - passrole
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM
  checked: 2026-12-13
  expect:
  - least privilege
  - temporary credentials
---

:::brief El rol de ejecución de Lambda tiene permisos comodín sobre S3 en producción
Una función Lambda de informes en la cuenta A necesita leer un bucket de S3 propiedad de la cuenta B, y una tarea de CI de un desarrollador debe desplegar en una cuenta de producción sin que nadie cree claves de acceso de larga duración. Un compañero pegó `"Action": "*", "Resource": "*"` en una política "solo para que funcione". Se le pide reemplazarla por privilegio mínimo y explicar por qué la lectura entre cuentas falla con `AccessDenied` incluso después de cambiar la política del bucket.
:::

## Aplicar roles IAM, políticas, STS AssumeRole y acceso entre cuentas

### Entidades principales, identidades y credenciales

Una **entidad principal (principal)** es una entidad que puede realizar una solicitud: un usuario de IAM, un rol de IAM, un usuario federado, un servicio de AWS o un invocador anónimo. Para las aplicaciones, la recomendación de AWS es constante: **no use claves de acceso de larga duración**. Entregue a las cargas de trabajo **roles de IAM** y deje que reciban **credenciales temporales** (un ID de clave de acceso, una clave secreta y un token de sesión) desde AWS Security Token Service (STS). Los roles son asumidos por funciones Lambda, tareas de ECS, instancias EC2 (mediante perfiles de instancia), trabajos de CI/CD y personas mediante federación.

### Tipos de políticas

- **Políticas basadas en identidad**: JSON adjunto a un usuario, grupo o rol. Indican qué puede hacer esa identidad.
- **Políticas basadas en recursos**: JSON adjunto a un recurso (política de bucket de S3, política de cola de SQS, política de clave KMS, política de recurso de Lambda, política de confianza de un rol). Indican quién puede acceder a ese recurso, incluidas entidades principales de otras cuentas.
- **Límites de permisos (permissions boundaries)**: fijan los permisos máximos que una política basada en identidad puede otorgar a un usuario o rol.
- **Políticas de control de servicios (SCP)** en AWS Organizations: fijan el máximo para las cuentas.
- **Políticas de sesión**: se pasan al asumir un rol para restringir aún más esa sesión.

Una declaración de política tiene `Effect` (Allow o Deny), `Action`, `Resource`, `Principal` opcional (solo en políticas de recursos) y `Condition` opcional.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Sid": "ReadOneTable",
    "Effect": "Allow",
    "Action": ["dynamodb:GetItem", "dynamodb:Query"],
    "Resource": "arn:aws:dynamodb:eu-west-1:111122223333:table/Orders",
    "Condition": {"ForAllValues:StringEquals": {"dynamodb:LeadingKeys": ["${aws:userid}"]}}
  }]
}
```

### Cómo se evalúa una solicitud

Para una solicitud, AWS evalúa todas las políticas aplicables:

1. De manera predeterminada, **todo está denegado** (una denegación implícita).
2. Una **denegación explícita (Deny)** en cualquier política aplicable prevalece sobre cualquier Allow.
3. En otro caso, debe existir un **Allow**, y los límites (SCP, permissions boundary, política de sesión) también deben permitirlo.
4. Dentro de **una sola cuenta**, basta con un Allow en la política de identidad **o** en la política de recursos (con algunas excepciones como las claves KMS, cuya política de clave debe permitir el acceso).
5. Para el acceso **entre cuentas**, **ambos** lados deben permitirlo: la política de identidad en la cuenta del invocador y la política de recursos en la cuenta del recurso.

Esta es la respuesta al escenario: la política del bucket en la cuenta B permitía al rol de la cuenta A, pero el rol de la función en la cuenta A no tenía permiso `s3:GetObject` para ese bucket. El acceso entre cuentas necesita un Allow en ambos lados.

### Roles: política de confianza y permisos

Un rol de IAM tiene dos clases de política:

- Una **política de confianza** (una política basada en recursos sobre el rol) que dice **quién puede asumirlo**, por ejemplo `lambda.amazonaws.com`, un rol en otra cuenta o una identidad federada.
- **Políticas de permisos** que dicen qué puede hacer el rol una vez asumido.

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/ci-deployer"},
    "Action": "sts:AssumeRole",
    "Condition": {"StringEquals": {"sts:ExternalId": "partner-7781"}}
  }]
}
```

La condición `ExternalId` protege contra el problema del "diputado confundido" (confused deputy) cuando un tercero asume roles en su cuenta.

### AWS STS y AssumeRole

`sts:AssumeRole` devuelve credenciales temporales para un rol. `DurationSeconds` tiene un valor predeterminado de una hora, y la duración máxima de sesión del rol (de una hora hasta 12 horas) lo limita. El encadenamiento de roles (un rol que asume otro rol) está limitado a sesiones de una hora. Llamadas relacionadas: `AssumeRoleWithWebIdentity` (proveedores de identidad OIDC, usados por cuentas de servicio de Kubernetes y GitHub Actions), `AssumeRoleWithSAML` y `GetSessionToken`. `aws sts get-caller-identity` le indica qué identidad está usando.

### PassRole

Cuando entrega un rol a un servicio (por ejemplo, al crear una función Lambda con un rol de ejecución o una tarea de ECS), quien realiza la llamada necesita **`iam:PassRole`** sobre ese rol. Esto evita que un usuario entregue un rol más poderoso a un servicio y escale privilegios. Restrinja PassRole a ARN de roles específicos y al servicio mediante la clave de condición `iam:PassedToService`.

### Roles de servicio y roles de ejecución

Un **rol de servicio** es un rol que un servicio asume para actuar en su cuenta (CodePipeline, CloudFormation, Lambda). Mantenga cada uno acotado, por función o por pipeline.

### Acceso basado en atributos y en condiciones

Las condiciones refinan los permisos por etiqueta, IP, hora, cifrado, autenticación multifactor o etiquetas de la entidad principal de la solicitud. **ABAC (control de acceso basado en atributos)** compara las etiquetas de la entidad principal y del recurso (`aws:PrincipalTag/team` igual a `aws:ResourceTag/team`) para que una sola política escale a muchos equipos.

| Patrón de acceso | Úselo para | Comprobación principal |
|---|---|---|
| Rol de IAM con credenciales temporales | Cargas de trabajo y acceso entre cuentas | Ajustar las políticas de confianza y permisos |
| Grupo de usuarios de Cognito | Inicio de sesión de usuarios | Validar el JWT y las notificaciones esperadas |
| Grupo de identidades de Cognito | Credenciales temporales de AWS para usuarios | Limitar el rol a los recursos del usuario |
| URL prefirmada | Acceso temporal a una operación de S3 | Proteger la URL como credencial portadora |

- **Una sesión más larga de lo que permite el rol.** `DurationSeconds` no puede superar la duración máxima de sesión del rol.

```oca-lab
{
  "id": "dva3-l-2-1-iam-least-privilege",
  "type": "policy",
  "title": "Verificación de mínimo privilegio para rol de ejecución de Lambda",
  "prompt": "Ajuste las reglas para que order_fn lea orders/in.json, escriba results/out.json y no pueda borrar pedidos ni ejecutar acciones IAM ajenas.",
  "trademark": "Simulación en navegador basada en la documentación oficial de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada a AWS.",
  "rules": [
    {
      "id": "allow-s3-get-orders",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "allow-s3-put-results",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "enabled": false
    },
    {
      "id": "allow-s3-delete-legacy",
      "effect": "ALLOW",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": true
    },
    {
      "id": "deny-s3-delete-orders",
      "effect": "DENY",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "enabled": false
    }
  ],
  "requests": [
    {
      "label": "order_fn lee orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:GetObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "ALLOW",
      "explain": "La función necesita acceso de lectura al objeto de entrada."
    },
    {
      "label": "order_fn escribe results/out.json",
      "subject": "order_fn_role",
      "action": "s3:PutObject",
      "resource": "arn:aws:s3:::acme-orders/results/out.json",
      "expect": "ALLOW",
      "explain": "Active allow-s3-put-results para que el worker guarde los resultados."
    },
    {
      "label": "order_fn intenta borrar orders/in.json",
      "subject": "order_fn_role",
      "action": "s3:DeleteObject",
      "resource": "arn:aws:s3:::acme-orders/orders/in.json",
      "expect": "DENY",
      "explain": "Active deny-s3-delete-orders o desactive allow-s3-delete-legacy."
    },
    {
      "label": "order_fn intenta iam:CreateUser",
      "subject": "order_fn_role",
      "action": "iam:CreateUser",
      "resource": "*",
      "expect": "DENY",
      "explain": "La denegación implícita bloquea acciones IAM sin regla Allow."
    }
  ]
}
```

## Restringir roles de ejecución y políticas de confianza al mínimo privilegio

Reemplace la política con comodín para la función de informes. Primero descubra qué necesita (por ejemplo, a partir de CloudTrail o la generación de políticas de IAM Access Analyzer), y luego escriba la declaración acotada en la cuenta A:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject"],
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

Y en la cuenta B, la política del bucket:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": {"AWS": "arn:aws:iam::111122223333:role/report-reader"},
    "Action": "s3:GetObject",
    "Resource": "arn:aws:s3:::partner-b-reports/monthly/*"
  }]
}
```

Con ambas en su lugar la función puede leer. Si el bucket usa SSE-KMS con una clave administrada por el cliente, la política de clave en B también debe permitir al rol (consulta la lección de KMS).

Para CI, asuma un rol de despliegue en lugar de almacenar claves. Desde un shell:

```bash
CREDS=$(aws sts assume-role \
  --role-arn arn:aws:iam::999988887777:role/prod-deployer \
  --role-session-name ci-$CI_JOB_ID \
  --duration-seconds 3600 \
  --query Credentials --output json)

export AWS_ACCESS_KEY_ID=$(echo "$CREDS" | jq -r .AccessKeyId)
export AWS_SECRET_ACCESS_KEY=$(echo "$CREDS" | jq -r .SecretAccessKey)
export AWS_SESSION_TOKEN=$(echo "$CREDS" | jq -r .SessionToken)
aws sts get-caller-identity
```

En código, el SDK puede hacer lo mismo y refrescar antes de la caducidad:

```python
import boto3

sts = boto3.client("sts")
resp = sts.assume_role(RoleArn="arn:aws:iam::999988887777:role/prod-deployer",
                       RoleSessionName="deploy")
c = resp["Credentials"]
s3 = boto3.client("s3", aws_access_key_id=c["AccessKeyId"],
                  aws_secret_access_key=c["SecretAccessKey"],
                  aws_session_token=c["SessionToken"])
```

Un perfil de la CLI puede hacerlo de forma declarativa, con `role_arn` y `source_profile` en `~/.aws/config`. Por último, añade una denegación para la acción peligrosa como barrera de seguridad, ya que un Deny explícito no puede ser anulado:

```json
{"Effect":"Deny","Action":"s3:DeleteBucket","Resource":"*"}
```

:::predict Una política de identidad permite s3:DeleteObject mientras la política del bucket lo deniega explícitamente. ¿Cuál es el resultado?
Deny. En AWS IAM una denegación explícita prevalece siempre sobre cualquier permiso Allow.
:::

:::warning Evitar incrustar claves de acceso IAM duraderas en el código
- **Comodines en políticas de producción.** Use acciones y ARN de recursos específicos. Empiece por lo que llama el código.
- **Arreglar solo un lado de una llamada entre cuentas.** Tanto la política de identidad como la política de recursos deben permitirlo.
- **Claves de acceso de larga duración en código o variables de CI.** Usa roles, federación de identidad web o IAM Identity Center.
- **Olvidar `iam:PassRole`.** Crear una función o tarea con un rol falla con "not authorized to perform iam:PassRole".
- **Confundir política de confianza y política de permisos.** "Not authorized to perform sts:AssumeRole" es un problema de confianza. "Not authorized to perform s3:GetObject" es un problema de permisos.
- **Suponer que Allow vence a Deny.** Un Deny explícito siempre gana.
:::

:::exam-lens Evaluar políticas de identidad, recursos y denegaciones explícitas
- Decida dónde vive un permiso faltante: política de identidad, política de recursos, política de confianza, límite de permisos, SCP o política de clave KMS.
- Aplique la regla de evaluación: denegación implícita, la denegación explícita gana, el acceso entre cuentas requiere ambos lados.
- Use roles y credenciales temporales mediante STS en lugar de claves de acceso, y elija `AssumeRoleWithWebIdentity` para federación OIDC.
- Use correctamente `iam:PassRole`, y condiciones o ABAC para privilegio mínimo a escala.
- Lea una política y determina qué permite.

Puntos clave:

- Prefiera roles y credenciales temporales. Evite claves de larga duración.
- Las solicitudes se deniegan por defecto. Un Deny explícito gana. El acceso entre cuentas necesita Allow en ambos lados.
- Un rol tiene una política de confianza (quién puede asumirlo) y políticas de permisos (qué puede hacer).
- STS emite las credenciales temporales, con una sesión predeterminada de una hora.
- `iam:PassRole` resguarda la entrega de roles. Las condiciones y ABAC escalan el privilegio mínimo.
:::
