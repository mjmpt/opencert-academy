---
id: dva3-l-2.1c
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: es
title: Acceso programático, Signature Version 4 y patrones de autorización de API
summary: Cómo la CLI y los SDK se autentican (perfiles, SSO, credenciales de rol y Signature Version 4), y cómo se protegen los autorizadores de API Gateway y las llamadas entre servicios.
sources:
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_sigv.html
  title: AWS Signature Version 4 for API requests
  checked: 2026-12-13
  expect:
  - signature version 4
- url: https://docs.aws.amazon.com/sdkref/latest/guide/standardized-credentials.html
  title: Credential providers (AWS SDKs and Tools reference guide)
  checked: 2026-12-13
  expect:
  - credential provider chain
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-role.html
  title: Using an IAM role in the AWS CLI
  checked: 2026-12-13
  expect:
  - role_arn
  - source_profile
- url: https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-sso.html
  title: Configuring IAM Identity Center authentication with the AWS CLI
  checked: 2026-12-13
  expect:
  - sso
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/apigateway-use-lambda-authorizer.html
  title: Use API Gateway Lambda authorizers
  checked: 2026-12-13
  expect:
  - lambda authorizer
  - token
  - request
- url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/ShareObjectPreSignedURL.html
  title: Sharing objects with presigned URLs (Amazon S3)
  checked: 2026-12-13
  expect:
  - time-limited permission
  - presigned URL
---

:::brief Una llamada interna falla con SignatureDoesNotMatch
Un portátil de desarrollador, un runner de CI, una función Lambda y un servidor de lotes local llaman a las API de AWS, cada uno con credenciales distintas. El trimestre pasado, el equipo de seguridad encontró una clave de acceso subida a un repositorio público y quiere que todas las cargas de trabajo pasen a credenciales de corta duración. Al mismo tiempo, un socio necesita llamar a la API interna con su propio formato de token, y dos microservicios deben llamarse entre sí sin compartir una contraseña. Cada caso debe asignarse al método de autenticación adecuado.
:::

## Aplicar firma SigV4 y patrones de autorización de APIs

### De dónde vienen las credenciales

El acceso programático consiste en llamar a la API de AWS con el SDK, la CLI o HTTP directo. Cada solicitud se **firma** con credenciales. Los SDK y la CLI buscan las credenciales en un orden fijo llamado **cadena de proveedores de credenciales**. El orden exacto está definido en la guía de referencia de SDK y herramientas, y normalmente incluye:

1. Parámetros explícitos en el código o en la línea de comandos (se debe evitar).
2. Variables de entorno (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_SESSION_TOKEN`, `AWS_PROFILE`).
3. Token de identidad web (por ejemplo, Kubernetes o GitHub Actions mediante `AssumeRoleWithWebIdentity`).
4. Los archivos compartidos `~/.aws/credentials` y `~/.aws/config`, y los **perfiles**, incluidos **IAM Identity Center (SSO)** y los perfiles de rol.
5. Credenciales de contenedor (rol de tarea de ECS) y credenciales de **perfil de instancia** (EC2).

Lambda entrega las credenciales del rol de ejecución de la función mediante variables de entorno, así que el SDK funciona sin configuración adicional. La opción recomendada para cada carga de trabajo:

| Carga de trabajo | Origen de credenciales |
|---|---|
| Lambda, tarea de ECS, EC2, pod de EKS | El rol de IAM asociado (rol de tarea, perfil de instancia, IRSA o EKS Pod Identity) |
| Desarrollador en un portátil | IAM Identity Center con `aws sso login`, credenciales temporales |
| CI/CD (GitHub, GitLab) | Federación OIDC con un rol, sin clave almacenada |
| Servidor local | IAM Roles Anywhere (basado en certificado) o, como última opción, una clave rotada y limitada a un solo propósito |
| Acceso entre cuentas | `AssumeRole` a un rol de la cuenta de destino |

### Perfiles y roles de la CLI

`~/.aws/config` define perfiles con nombre. Un perfil puede asumir un rol mediante un perfil de origen y renovar las credenciales automáticamente:

```ini
[profile dev]
sso_session = corp
sso_account_id = 111122223333
sso_role_name = Developer
region = eu-west-1

[sso-session corp]
sso_start_url = https://example.awsapps.com/start
sso_region = eu-west-1
sso_registration_scopes = sso:account:access

[profile prod-deployer]
role_arn = arn:aws:iam::999988887777:role/prod-deployer
source_profile = dev
role_session_name = laptop
region = eu-west-1
```

`aws sso login --profile dev` abre un navegador para iniciar sesión. Después, `aws s3 ls --profile prod-deployer` asume el rol de forma transparente. `aws configure list` muestra de dónde tomó la CLI sus credenciales, y `aws sts get-caller-identity` muestra con qué identidad se resolvió.

### Signature Version 4 (SigV4)

AWS autentica cada solicitud a la API mediante una **firma** calculada con una clave derivada de su clave secreta, la fecha, la Región y el servicio. La firma cubre el método HTTP, la ruta, las cabeceras, la cadena de consulta y un hash del cuerpo. La solicitud la transporta en la cabecera `Authorization` (o en parámetros de consulta para las URL prefirmadas). Datos importantes:

- **La clave secreta nunca se envía**.
- Una firma es válida durante poco tiempo (las solicitudes con más de unos cinco minutos se rechazan), así que **el desfase del reloj** la invalida.
- Los SDK firman por usted. Solo hay que firmar a mano cuando se usan clientes HTTP propios, por ejemplo para llamar a un endpoint de API Gateway con autorización IAM o a un dominio de OpenSearch desde código que no usa un SDK de AWS.
- Las credenciales temporales agregan una cabecera `X-Amz-Security-Token`.

### Autorizar llamadas a su propia API (API Gateway)

| Mecanismo | Cuándo se usa | Qué envía el llamador |
|---|---|---|
| **Autorización IAM** | Los llamadores son entidades de AWS (otros servicios, herramientas internas) | Una solicitud firmada con SigV4. La política IAM del llamador necesita `execute-api:Invoke` |
| **Autorizador de user pool de Cognito / autorizador JWT** | Usuarios finales de un user pool o de un proveedor OIDC | `Authorization: Bearer <token>` |
| **Autorizador Lambda** | Tokens personalizados, claves de API en una base de datos, identidad de terceros, cualquier lógica que deba escribirse | Un token (tipo `TOKEN`) o parámetros de la solicitud (tipo `REQUEST`) |
| **Política de recursos** | Restringir por IP de origen, endpoint de VPC o cuenta | No aplica |
| **Claves de API con planes de uso** | Medir y limitar clientes, **no** autenticar | `x-api-key` |

Un **autorizador Lambda** ejecuta su código antes del backend. Recibe el token (o el contexto de la solicitud), lo valida y devuelve una **política IAM** que permite o deniega `execute-api:Invoke` sobre el recurso, más un mapa **context** opcional que se pasa al backend. API Gateway puede **almacenar en caché** la política durante un TTL, indexada por el token (o por determinados parámetros de la solicitud), lo que ahorra invocaciones. Una política demasiado restrictiva que queda en caché puede denegar después, de forma incorrecta, llamadas a otras rutas, así que conviene incluir el patrón de recurso correcto.

### Autenticación entre servicios en microservicios

Los servicios que se llaman entre sí no deben compartir contraseñas estáticas. Patrones habituales:

- **IAM SigV4**: el rol del llamador firma las solicitudes, y la API del destinatario (API Gateway, URL de función Lambda con autenticación `AWS_IAM`, VPC Lattice) comprueba IAM. No hay secretos que rotar.
- **Tokens de corta duración**: un servicio obtiene un JWT de un proveedor de identidad (por ejemplo, Cognito con el flujo de credenciales de cliente y ámbitos personalizados) y lo envía como token bearer.
- **mTLS** (TLS mutuo), donde ambos lados presentan certificados (véanse las lecciones de cifrado).
- **Propagar la identidad del usuario final** (un JWT o claims firmados) además de la identidad del servicio llamador, para que el servicio de destino pueda aplicar autorización detallada sobre el usuario.

### Autorización a nivel de aplicación

La autenticación dice quién es. La **autorización** dice qué puede hacer. Más allá de las comprobaciones de IAM y del gateway, la aplicación debe aplicar **reglas detalladas**: este usuario solo puede editar sus propios pedidos, este gerente puede aprobar hasta cierto límite. Herramientas típicas: roles y grupos de los claims del token, comprobaciones por elemento contra los datos (comparar el `sub` del token con el id del propietario del registro), o un motor de políticas como Amazon Verified Permissions con políticas Cedar. No conviene confiar nunca en un identificador enviado en el cuerpo de la solicitud cuando el token ya indica el usuario.

### URL prefirmadas para acceso temporal a objetos

Si un cliente debe descargar un informe privado sin recibir credenciales de AWS, genere una URL prefirmada de S3 para ese objeto y operación. La URL concede acceso temporal mediante los permisos de quien la firma. Cualquier persona que obtenga la URL puede usarla mientras siga vigente; envíela por HTTPS, no la registre en logs y mantenga un vencimiento breve. La URL no omite la política del bucket, las denegaciones explícitas ni los permisos del firmante. En CloudFront, use una URL o cookie firmada cuando necesite controlar el acceso a la distribución.

```bash
aws s3 presign s3://reports-prod/monthly/report.csv --expires-in 900
```

- **Esperar un `~/.aws/credentials` en Lambda.** No existe. El rol es la credencial.

## Depurar desfase horario, encabezados canónicos y errores IAM

Corrija el problema de las claves almacenadas paso a paso.

1. Código de Lambda y ECS: elimine las claves y confíe en el rol. El código es solo `boto3.client("s3")`.
2. Portátiles: `aws configure sso` y después `aws sso login`. No hay claves de larga duración en el disco.
3. CI: cree un proveedor de identidad OIDC y un rol cuya política de confianza acepte el token del pipeline, y después asuma ese rol. En GitHub Actions, la política de confianza tiene este aspecto:

```json
{
  "Effect": "Allow",
  "Principal": {"Federated": "arn:aws:iam::111122223333:oidc-provider/token.actions.githubusercontent.com"},
  "Action": "sts:AssumeRoleWithWebIdentity",
  "Condition": {
    "StringEquals": {"token.actions.githubusercontent.com:aud": "sts.amazonaws.com"},
    "StringLike": {"token.actions.githubusercontent.com:sub": "repo:acme/shop:ref:refs/heads/main"}
  }
}
```

4. La clave filtrada: **desactívela y elimínela**, revise en CloudTrail su uso y rote todo lo que pudiera alcanzar.

Para el token personalizado del socio, escriba un autorizador Lambda (tipo REQUEST o TOKEN):

```python
def handler(event, context):
    token = event["authorizationToken"]            # TOKEN authorizer
    valid, partner = check_partner_token(token)    # your validation
    effect = "Allow" if valid else "Deny"
    return {
        "principalId": partner or "anonymous",
        "policyDocument": {
            "Version": "2012-10-17",
            "Statement": [{"Action": "execute-api:Invoke", "Effect": effect,
                           "Resource": event["methodArn"].split("/")[0] + "/*"}],
        },
        "context": {"partnerId": partner or ""},   # visible to the backend
    }
```

Para los dos microservicios, asigne un rol a cada uno y use autorización IAM en el destinatario. El código del llamador firma automáticamente cuando usa un asistente de firma:

```python
import boto3, requests
from requests_aws4auth import AWS4Auth

c = boto3.Session().get_credentials().get_frozen_credentials()
auth = AWS4Auth(c.access_key, c.secret_key, "eu-west-1", "execute-api",
                session_token=c.token)
r = requests.get("https://abc123.execute-api.eu-west-1.amazonaws.com/prod/internal", auth=auth)
```

La política de recursos del destinatario o la política del rol del llamador debe permitir `execute-api:Invoke` sobre esa API.

:::predict ¿Por qué el SDK de AWS evita normalmente errores SignatureDoesNotMatch provocados por formato manual?
El SDK calcula automáticamente la solicitud canónica, los encabezados firmados, la región, el servicio y la marca de tiempo según Signature Version 4.
:::

:::warning Evitar implementar SigV4 manualmente cuando el SDK oficial lo resuelve
- **Claves en repositorios, imágenes y variables de CI.** Pase a roles, SSO y OIDC. Use escaneo de secretos y rote de inmediato cualquier clave expuesta.
- **Confiar en las claves de API como seguridad.** Solo identifican clientes para la limitación de tráfico.
- **Autorizador Lambda con una política demasiado estrecha en caché.** Las llamadas posteriores a otras rutas se deniegan durante el TTL de la caché. Devuelva una política que cubra la API, o indexe la caché correctamente.
- **Región o nombre de servicio incorrectos en la firma.** Las firmas fallan con `SignatureDoesNotMatch` o `InvalidSignatureException`. Revise el reloj, la región y el servicio.
- **No validar nada sobre el usuario en el backend.** Un token válido por sí solo no significa que el usuario pueda tocar este registro.
- **Usar un único rol compartido para todos los servicios.** Una brecha en un servicio expone todos. Conviene dar a cada servicio su propio rol con mínimo privilegio.
:::

:::exam-lens Elegir IAM, JWT, autorizador Lambda o política de recursos
- Elegir el origen de credenciales para cada carga de trabajo y nombrar la cadena de proveedores de credenciales.
- Configurar perfiles de la CLI para roles y SSO, y usar `get-caller-identity` para depurar.
- Explicar SigV4 en el nivel de "solicitud firmada, secreto nunca enviado, validez corta, cabecera de token temporal".
- Elegir la autorización correcta de API Gateway: IAM, Cognito o JWT, autorizador Lambda o política de recursos. Saber que las claves de API no son autenticación.
- Diseñar la autenticación entre servicios sin secretos compartidos, y aplicar la autorización a nivel de aplicación sobre los datos.

Puntos clave:

- Las cargas de trabajo usan roles. Las personas usan SSO. CI usa federación OIDC. Conviene evitar las claves de larga duración.
- El SDK y la CLI siguen una cadena de proveedores de credenciales y firman cada solicitud con SigV4.
- API Gateway ofrece autorizadores IAM, Cognito y JWT, autorizadores Lambda, políticas de recursos y planes de uso.
- Los autorizadores Lambda devuelven una política IAM y un contexto, y pueden usar caché.
- El código de la aplicación sigue aplicando autorización detallada por registro.
:::
