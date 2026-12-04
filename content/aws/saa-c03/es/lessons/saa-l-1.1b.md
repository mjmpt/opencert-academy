---
id: saa-l-1.1b
exam: saa-c03
lang: es
title: "Roles, STS y acceso entre cuentas: control de acceso basado en roles"
summary: "Use roles de IAM, AWS STS, cambio de rol, ID externos y políticas de recursos para dar acceso temporal y limitado dentro de una cuenta y entre cuentas."
---

## Escenario

Un minorista mantiene las cargas de trabajo de producción en una cuenta de AWS y el equipo de análisis en otra. El equipo de análisis necesita acceso de lectura a un bucket de S3 de producción y a una tabla de DynamoDB, y un proveedor externo de monitorización necesita acceso de solo lectura a las métricas de CloudWatch. La configuración actual tiene un usuario de IAM por analista en producción, con claves compartidas en un canal de chat. El equipo de seguridad quiere que cada acceso sea temporal, auditable y se pueda retirar en un solo paso.

## Lo que necesita saber
### Qué es un rol

Un rol de IAM tiene dos tipos de política. La **política de permisos** dice lo que el rol puede hacer. La **política de confianza** (una política basada en recursos sobre el rol) dice quién puede asumirlo. Un rol no tiene contraseña ni claves de acceso de largo plazo. Un principal que asume el rol llama a AWS Security Token Service (STS), y STS devuelve credenciales temporales: un ID de clave de acceso, una clave de acceso secreta y un token de sesión, válidos durante un tiempo limitado. La duración por defecto de una sesión de `AssumeRole` es una hora, y la duración máxima de sesión del rol se puede configurar (hasta 12 horas).

El principal que asume un rol puede ser un usuario o un rol de IAM de la misma cuenta, un principal de otra cuenta, un servicio de AWS (por ejemplo, el servicio de Lambda o de EC2), o un proveedor de identidad externo mediante federación.

### Operaciones de STS que debe reconocer

| API | Se usa para |
|---|---|
| `AssumeRole` | Un principal de su cuenta o de otra cuenta asume un rol. Es la llamada habitual para el acceso entre cuentas. |
| `AssumeRoleWithSAML` | Un usuario autenticado por un proveedor de identidad SAML 2.0 asume un rol. |
| `AssumeRoleWithWebIdentity` | Un usuario autenticado por un proveedor de identidad web (por ejemplo, OIDC) asume un rol. Amazon Cognito envuelve esta operación para aplicaciones móviles y web. |
| `GetSessionToken` | Un usuario de IAM obtiene credenciales temporales, a menudo para demostrar MFA. |
| `GetFederationToken` | Un intermediario propio obtiene credenciales para un usuario federado. |

### Roles de servicio, perfiles de instancia y roles vinculados a servicios

Un **rol de servicio** es un rol que un servicio de AWS asume para actuar en su cuenta, por ejemplo, un rol que CloudFormation usa para crear recursos. Un **perfil de instancia** es el contenedor que pasa un rol a una instancia de EC2, de modo que la aplicación lee las credenciales del servicio de metadatos de la instancia y nunca guarda claves. Las funciones de Lambda tienen un rol de ejecución. Las tareas de ECS tienen un rol de tarea. Un **rol vinculado a un servicio** viene predefinido por un servicio, se crea por usted y no puede cambiar sus permisos. Los pods de EKS pueden obtener roles para cuentas de servicio, de modo que cada carga de trabajo tiene sus propios permisos.

### Acceso entre cuentas con roles

Hay dos formas de permitir que otra cuenta use un recurso.

1. **Rol en la cuenta del recurso.** La cuenta de producción crea un rol cuya política de confianza nombra la cuenta de análisis (o un rol concreto de esa cuenta). Los analistas asumen ese rol, y la política de permisos limita lo que pueden leer. Su política basada en identidad en la cuenta de análisis también debe permitir `sts:AssumeRole` sobre el ARN de ese rol. Al asumir el rol, renuncian a sus permisos originales durante la sesión y usan solo los permisos del rol.
2. **Política basada en recursos.** Algunos servicios permiten nombrar directamente, en la política del recurso, a un principal de otra cuenta (política de bucket de S3, política de cola de SQS, política de clave de KMS, política de tema de SNS, política de recurso de Lambda). El llamante conserva su propia identidad y sus permisos. En una solicitud entre cuentas, ambos lados deben permitirla: la política del recurso en la cuenta propietaria y una política basada en identidad en la cuenta del llamante.

Los roles son adecuados cuando una persona o una herramienta necesita varios servicios de la otra cuenta. Las políticas de recursos son adecuadas para un único recurso que usan muchas cuentas, o para servicios en los que el llamante debe conservar su propia identidad, por ejemplo, un bucket de S3 que recibe registros de varias cuentas.

### Terceros y el problema del diputado confundido

Cuando un proveedor asume un rol en su cuenta, existe un riesgo llamado **diputado confundido** (*confused deputy*): otro cliente del mismo proveedor podría engañarlo para que use el ARN de su propio rol contra su cuenta. La defensa es el **ID externo**. Genere un valor único, añada una condición `sts:ExternalId` a la política de confianza y entregue ese valor al proveedor. El proveedor debe presentarlo al asumir el rol. Con el mismo criterio, use las condiciones `aws:SourceArn` y `aws:SourceAccount` cuando un servicio de AWS actúa en su nombre.

### Cambio de rol en la consola

Un usuario que inició sesión con una cuenta puede cambiar a un rol de otra cuenta. La consola muestra el rol activo en la barra superior y el usuario puede volver atrás. CloudTrail registra las llamadas a `AssumeRole` con la identidad original, de modo que puede rastrear quién hizo qué. Definir un nombre de sesión o exigir `sts:SourceIdentity` ayuda a que ese rastro sea claro.

### Limitar quién puede asumir un rol

Las condiciones de la política de confianza pueden exigir MFA (`aws:MultiFactorAuthPresent`), limitar a su organización (`aws:PrincipalOrgID`) y restringir a principales concretos. Es preferible nombrar un rol o una organización, y evitar confiar en la raíz completa de otra cuenta, a menos que también controle lo que delegan los administradores de esa cuenta.

## Cómo funciona en la práctica

Objetivo: los analistas de la cuenta `222233334444` leen el bucket `orders-prod` de la cuenta de producción `111122223333`.

Política de confianza del rol de producción `AnalyticsReadOnly`:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "AWS": "arn:aws:iam::222233334444:role/AnalystsFederated" },
    "Action": "sts:AssumeRole",
    "Condition": { "Bool": { "aws:MultiFactorAuthPresent": "true" } }
  }]
}
```

Política de permisos del mismo rol:

```json
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["s3:GetObject", "s3:ListBucket"],
    "Resource": ["arn:aws:s3:::orders-prod", "arn:aws:s3:::orders-prod/*"]
  }]
}
```

Un analista ejecuta después:

```bash
aws sts assume-role \
  --role-arn arn:aws:iam::111122223333:role/AnalyticsReadOnly \
  --role-session-name asmith-q3-report
```

La respuesta contiene credenciales temporales que caducan. Para quitar el acceso, elimine la relación de confianza o el rol. No existe ninguna clave en ningún sitio, así que no hay que buscar nada.

Para el proveedor de monitorización, cree un rol con `CloudWatchReadOnlyAccess` y una política de confianza que nombre la cuenta del proveedor con una condición `StringEquals` sobre `sts:ExternalId`. Envíe el ID externo por un canal seguro y nunca lo reutilice entre proveedores.

## Errores comunes

- **Tener solo la mitad del permiso entre cuentas.** Una política de confianza del rol sin un Allow en la cuenta del llamante (o una política de bucket sin un Allow para el llamante) sigue fallando. Revise ambos lados.
- **Claves para terceros.** No cree usuarios de IAM para proveedores. Use un rol con un ID externo.
- **Sesiones de larga duración por defecto.** Mantenga las sesiones cortas salvo que una tarea realmente necesite más, y tenga en cuenta que las sesiones de rol encadenadas están limitadas a una hora.
- **Confiar demasiado en la raíz de otra cuenta.** Cualquier administrador de esa cuenta puede entonces delegar acceso. Nombre un rol concreto cuando sea posible.
- **Confundir confianza y permisos.** La política de confianza decide quién puede asumir el rol. La política de permisos decide lo que puede hacer la sesión.
- **Guardar a mano credenciales de instancia.** Usa el perfil de instancia. Nunca copie credenciales de un rol a un archivo.

## Enfoque del examen

- Elija roles con credenciales temporales en lugar de usuarios de IAM para las cargas de trabajo, el acceso entre cuentas y los terceros.
- Explique la diferencia entre política de confianza y política de permisos, y cuándo es obligatorio un ID externo.
- Elija entre un rol entre cuentas y una política basada en recursos.
- Identifique la llamada de STS que encaja con SAML, con identidad web y con el acceso entre cuentas simple.
- Diseñe un control de acceso basado en roles que se pueda auditar con CloudTrail.

## Resumen

- Un rol tiene una política de confianza (quién) y permisos (qué). STS emite credenciales temporales.
- EC2 usa perfiles de instancia, Lambda usa roles de ejecución, ECS usa roles de tarea.
- El acceso entre cuentas funciona mediante un rol asumible o una política basada en recursos, y ambas cuentas deben permitirlo.
- Use un ID externo con los terceros para evitar el problema del diputado confundido.
- Las condiciones de la política de confianza (MFA, ID de organización, ARN de origen) limitan quién puede asumir un rol.
- El acceso temporal se retira en un solo paso, y CloudTrail registra cada asunción.
