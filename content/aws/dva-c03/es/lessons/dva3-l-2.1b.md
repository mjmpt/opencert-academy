---
id: dva3-l-2.1b
exam: dva-c03
exam_version: DVA-C03, in use beginning 2026-12-01
objective_ids:
- dva3-2.1
lang: es
title: 'Amazon Cognito: user pools, identity pools y tokens'
summary: Registro e inicio de sesión con user pools, tokens JWT de ID, de acceso y de actualización, federación con proveedores de identidad externos y canje de identidades por credenciales de AWS.
sources:
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/rest-api-jwt-authorizer.html
  title: "Control access to REST APIs using JWT authorizers"
  checked: 2026-12-23
  expect: ["JWT authorizer", "403 Forbidden"]
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/what-is-amazon-cognito.html
  title: What is Amazon Cognito?
  checked: 2026-12-13
  expect:
  - user pools
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/amazon-cognito-user-pools-using-tokens-with-identity-providers.html
  title: Understanding user pool JSON web tokens (JWTs)
  checked: 2026-12-13
  expect:
  - id token
  - access token
  - refresh token
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/cognito-identity.html
  title: Amazon Cognito identity pools
  checked: 2026-12-13
  expect:
  - identity pools
- url: https://docs.aws.amazon.com/cognito/latest/developerguide/role-based-access-control.html
  title: Role-based access control (Amazon Cognito)
  checked: 2026-12-13
  expect:
  - role
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-jwt-authorizer.html
  title: Controlling access to HTTP APIs with JWT authorizers
  checked: 2026-12-13
  expect:
  - jwt
---

:::brief Una aplicación móvil requiere inicio de sesión y credenciales temporales de AWS
Una startup desarrolla una app móvil y un panel web. Los usuarios deben registrarse con su correo electrónico, opcionalmente iniciar sesión con Google y luego llamar a una API detrás de API Gateway. Algunos usuarios también suben fotos directamente a su propia carpeta en S3. El equipo no quiere mantener una base de datos de contraseñas, enviar a mano los correos de restablecimiento ni incluir claves de AWS en la app. Amazon Cognito resuelve las tres cosas, pero sus dos mitades, **user pools** e **identity pools**, se confunden con frecuencia.
:::

## Separar user pools e identity pools de Amazon Cognito

### Dos servicios distintos bajo un mismo nombre

| | **User pool** | **Identity pool** (identidades federadas) |
|---|---|---|
| Propósito | **Autenticación**: un directorio de usuarios con registro e inicio de sesión | **Autorización para AWS**: canjea una identidad por credenciales temporales de AWS |
| Resultado | **Tokens JWT** (ID, acceso, actualización) | **Credenciales de AWS** (clave de acceso, secreto, token de sesión) de STS |
| Se usa para | Proteger sus propias APIs y apps | Permitir que un cliente llame directamente a servicios de AWS (S3, DynamoDB, IoT) |
| Fuentes de identidad | Usuarios locales, proveedores sociales (Google, Facebook, Apple, Amazon), proveedores de identidad SAML y OIDC | User pools, sociales, SAML, OIDC, identidades autenticadas por el desarrollador y, opcionalmente, **invitado (no autenticado)** |

La combinación habitual es la siguiente: los usuarios inician sesión en un **user pool** y después presentan el token a un **identity pool**, que devuelve credenciales de AWS limitadas por un rol de IAM.

### User pools

Un user pool ofrece una experiencia de inicio de sesión alojada (managed login) y APIs para el registro, la verificación por correo electrónico o teléfono, la política de contraseñas, la autenticación multifactor (SMS, correo electrónico o TOTP), la recuperación de cuentas, los atributos de usuario y los grupos. Los **app clients** son las aplicaciones que usan el pool, cada una con su propia configuración, flujos de OAuth permitidos, scopes y URL de callback. Los **triggers de Lambda** amplían el flujo: pre sign-up, post confirmation, pre token generation (añadir o cambiar claims), custom authentication.

Federación: puede conectar un proveedor de identidad externo (Google, SAML para un directorio corporativo, cualquier proveedor OIDC). El usuario inicia sesión en el proveedor y Cognito emite **sus propios** tokens, de modo que su app solo valida un tipo de token.

### Tokens

Tras un inicio de sesión correcto, el user pool devuelve tres JSON Web Tokens:

- **Token de ID**: claims sobre el **usuario** (correo electrónico, nombre, `cognito:groups`). Demuestra quién inició sesión. Úselo en el cliente o para construir un perfil.
- **Token de acceso**: autoriza las llamadas a las APIs. Lleva scopes, grupos y un `client_id`. Es lo que debe aceptar un resource server.
- **Token de actualización**: un token de larga duración que sirve para obtener nuevos tokens de ID y de acceso sin un nuevo inicio de sesión. Nunca se envía a las APIs.

Un JWT tiene tres partes en base64url: encabezado, payload (claims como `iss`, `sub`, `aud`, `exp`, `token_use`) y firma. Para **validar** uno, compruebe la firma con las claves públicas publicadas del user pool (JWKS), el tiempo `exp`, el emisor (`iss`), que coincida con su pool, y que `token_use` y la audiencia o el id de cliente sean los esperados. API Gateway hace esta comprobación por usted cuando configura un authorizer. Las duraciones de los tokens se configuran por app client, y los tokens de actualización duran mucho más que los de acceso y de ID.

### Proteger una API con tokens

- **REST API**: añada un **Cognito user pool authorizer** al método. API Gateway valida el token y pasa los claims al backend en el contexto de la solicitud (`event.requestContext.authorizer.claims`).
- **HTTP API**: añada un **JWT authorizer** que apunte a la URL del emisor y a la audiencia. Funciona con Cognito y con cualquier proveedor OIDC.
- En una API REST, un JWT authorizer también puede validar tokens de un proveedor OIDC configurado. Defina el emisor y las audiencias permitidas y exija un scope OAuth en el método. Un token caducado devuelve 401. Un token válido sin el scope requerido devuelve 403.
- **Scopes de grano fino**: el método puede exigir scopes de OAuth concretos.
- Un **Lambda authorizer** es la alternativa cuando necesita implementar lógica personalizada (véase la siguiente lección).

### Identity pools: credenciales de AWS para los clientes

Un identity pool asigna cada identidad a un **rol de IAM**: un rol para los usuarios **autenticados** y otro para los **invitados**. Las reglas pueden elegir roles distintos según un claim del token o un grupo (`cognito:preferred_role`). Los roles contienen la política que limita lo que puede hacer el cliente. Las variables de política hacen que la política sea específica para cada usuario:

```json
{
  "Effect": "Allow",
  "Action": ["s3:GetObject", "s3:PutObject"],
  "Resource": "arn:aws:s3:::user-photos/${cognito-identity.amazonaws.com:sub}/*"
}
```

Así, cada usuario solo puede acceder al prefijo de S3 que lleva el nombre de su id de identidad.

### Cognito frente a roles de IAM frente a IAM Identity Center

Use **Cognito** para los clientes de su aplicación. Use **IAM Identity Center** (y la federación desde su directorio corporativo) para que su propio personal inicie sesión en la consola y la CLI de AWS. No cree un usuario de IAM por cada cliente.

- **Guardar el token de actualización de forma insegura.** Vale tanto como una contraseña. Use el almacenamiento seguro de la plataforma.

## Validar claims y scopes JWT en la API del backend

Cree un pool y un app client con AWS CLI v2:

```bash
aws cognito-idp create-user-pool --pool-name shop-users \
  --auto-verified-attributes email \
  --policies 'PasswordPolicy={MinimumLength=12,RequireNumbers=true,RequireSymbols=true}'

aws cognito-idp create-user-pool-client --user-pool-id eu-west-1_AbC123 \
  --client-name web --no-generate-secret \
  --explicit-auth-flows ALLOW_USER_SRP_AUTH ALLOW_REFRESH_TOKEN_AUTH
```

Las apps móviles y de navegador son **clientes públicos**: no pueden guardar un secreto, así que créelas sin client secret y use el flujo de código de autorización con PKCE. Las apps del lado del servidor pueden usar un client secret.

Inicie la sesión de un usuario con el SDK (flujo Secure Remote Password: el nombre de usuario y la contraseña nunca viajan en texto claro):

```python
import boto3
idp = boto3.client("cognito-idp")

resp = idp.initiate_auth(
    ClientId="3abc...", AuthFlow="USER_PASSWORD_AUTH",
    AuthParameters={"USERNAME": "ana@example.com", "PASSWORD": "••••"},
)
tokens = resp["AuthenticationResult"]     # IdToken, AccessToken, RefreshToken, ExpiresIn
```

(El flujo `USER_PASSWORD_AUTH` debe estar habilitado en el app client. Es preferible SRP o la interfaz alojada.) Llama a la API con el token de acceso:

```bash
curl -H "Authorization: Bearer $ACCESS_TOKEN" https://api.example.com/orders
```

En una REST API con authorizer de Cognito, API Gateway rechaza con `401` un token ausente, caducado o inválido antes de que se ejecute su función. Dentro de la función, lea el usuario de los claims:

```python
def handler(event, context):
    claims = event["requestContext"]["authorizer"]["claims"]
    user_id = claims["sub"]                       # stable unique id of the user
    groups = claims.get("cognito:groups", "")
    ...
```

Cuando caduca el token de acceso, el cliente usa el token de actualización con `AuthFlow="REFRESH_TOKEN_AUTH"` para obtener uno nuevo. Para las subidas directas a S3, la app envía el token de ID al identity pool (`GetId` y, después, `GetCredentialsForIdentity`) y recibe credenciales de AWS de corta duración limitadas por el rol por usuario descrito antes.

:::predict Una app web necesita autenticar usuarios para llamar a API Gateway y subir archivos a S3 con credenciales IAM temporales. ¿Qué componentes de Cognito necesita?
Use un user pool de Cognito para autenticación y JWT, y un identity pool para intercambiarlos por credenciales IAM temporales.
:::

:::warning Evitar confundir tokens de autenticación con credenciales IAM temporales
- **Confundir los dos pools.** Si necesita un JWT para su API, necesita un user pool. Si necesita credenciales de AWS en un cliente, necesita un identity pool.
- **Enviar el token de ID a un resource server** que espera un token de acceso (o al revés). Compruebe `token_use`.
- **Confiar en un token sin validarlo.** Verifica siempre la firma, la caducidad, el emisor y la audiencia, o deja que lo haga API Gateway.
- **Poner un client secret en una app móvil o de navegador.** Cualquiera puede extraerlo. Use un cliente público con PKCE.
- **Un rol autenticado demasiado amplio.** Una única política con `s3:*` sobre los datos de todos los usuarios. Use variables de identidad para limitar el acceso.
- **Activar el acceso de invitado por defecto.** Permite identidades no autenticadas solo cuando haga falta y da a ese rol casi ningún permiso.
:::

:::exam-lens Elegir user pool, identity pool o ambos según el flujo cliente
- Decida entre un user pool (autenticar, JWT) y un identity pool (credenciales de AWS), y cómo se combinan.
- Nombre los tres tokens y para qué sirve cada uno. Sepa qué token valida una API.
- Use los authorizers de Cognito de API Gateway (REST) o los JWT authorizers (HTTP) para proteger las APIs.
- Federe proveedores sociales, SAML u OIDC en un user pool.
- Limite los roles de un identity pool por usuario con variables de política.

Puntos clave:

- Los user pools autentican a los usuarios y emiten JWT de ID, de acceso y de actualización.
- Los identity pools canjean una identidad por credenciales temporales de AWS regidas por roles de IAM.
- API Gateway puede validar tokens JWT de Cognito y de otros proveedores, así que su código recibe claims verificados.
- Los clientes públicos usan PKCE y no tienen secreto. Los tokens de actualización permanecen en el cliente.
- Use Cognito para los clientes de la aplicación e IAM Identity Center para su personal.
:::
