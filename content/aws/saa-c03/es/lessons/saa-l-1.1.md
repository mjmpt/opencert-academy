---
id: saa-l-1.1
exam: saa-c03
lang: es
title: "Proteger el acceso a los recursos de AWS: identidades IAM, políticas y lógica de evaluación"
summary: "Diseñe quién y qué puede llegar a los recursos de AWS: usuario raíz, usuarios IAM, grupos, políticas, MFA y cómo AWS decide permitir o denegar."
---

## Escenario

Una empresa de medios tiene 14 cuentas de AWS. Los desarrolladores guardan claves de acceso de larga duración en sus portátiles. Un ingeniero de soporte tiene la contraseña del usuario raíz de la cuenta principal en una hoja de cálculo compartida. Una nueva norma de cumplimiento dice que nadie puede tener más acceso del que necesita su trabajo, que todas las personas usan MFA, y que un desarrollador que puede crear roles de IAM no debe poder concederse a sí mismo derechos de administrador. Le piden rediseñar el modelo de autorización antes de la próxima auditoría.

## Lo que necesita saber
### Las identidades de una cuenta

Cada cuenta de AWS empieza con un **usuario raíz**, la identidad vinculada a la dirección de correo que se usó para crear la cuenta. Tiene acceso completo y sin restricciones, y algunas tareas solo las puede hacer él, como cerrar la cuenta o cambiar el plan de soporte. Trátelo como una identidad de emergencia. Active MFA en él, elimine las claves de acceso que tenga, guarde las credenciales en una bóveda y no lo use para el trabajo diario.

Un **usuario de IAM** es una identidad de largo plazo con un nombre y credenciales (una contraseña de consola, claves de acceso, o ambas). La práctica recomendada de AWS es evitar los usuarios de IAM para las personas y usar federación con credenciales temporales. Los usuarios de IAM siguen existiendo para herramientas heredadas que no pueden asumir un rol. Un **grupo de IAM** es una colección de usuarios de IAM. Asocia políticas al grupo y cada miembro hereda esas políticas. Un grupo no puede ser un principal en una política basada en recursos, y los grupos no pueden contener otros grupos.

Un **rol de IAM** es una identidad con permisos pero sin credenciales permanentes. Cualquier persona o servicio autorizado a asumirlo recibe credenciales temporales. Los roles se explican en la siguiente lección. Por ahora, recuerde que las personas deben llegar a AWS a través de un rol o de IAM Identity Center, y que las cargas de trabajo deben usar roles.

### Políticas: el lenguaje de los permisos

Una política es un documento JSON formado por sentencias. Cada sentencia tiene un `Effect` (Allow o Deny), un `Action`, un `Resource` y, opcionalmente, un `Principal` y una `Condition`. AWS define varios tipos de política, y el examen espera que sepa cuál responde a cada problema de diseño.

| Tipo de política | Se asocia a | Qué hace |
|---|---|---|
| Política basada en identidad | Usuario, grupo o rol | Concede permisos a esa identidad. Existen variantes administradas por AWS, administradas por el cliente y en línea. |
| Política basada en recursos | Un recurso, como un bucket de S3, una cola de SQS o una clave de KMS | Concede permisos a los principales indicados, incluidos principales de otras cuentas. |
| Límite de permisos | Usuario o rol | Fija el máximo de permisos que una política basada en identidad puede dar a esa identidad. No concede nada por sí mismo. |
| Política de control de servicios (SCP) | Raíz de la organización, UO o cuenta | Fija el máximo de permisos para las cuentas de AWS Organizations. No concede nada por sí misma. |
| Política de sesión | Una sesión de rol o una sesión federada | Limita aún más los permisos de una sesión temporal concreta. |

Las políticas administradas por AWS son un buen punto de partida. Las políticas administradas por el cliente son mejores en producción porque controla su contenido y sus versiones, y puede asociarlas a muchas identidades. Las políticas en línea pertenecen a una única identidad y desaparecen con ella. Úselas solo cuando una relación estricta uno a uno sea el objetivo.

### Cómo evalúa AWS una solicitud

Cuando un principal hace una solicitud, AWS construye un contexto de la solicitud (quién, qué acción, qué recurso, qué condiciones) y evalúa todas las políticas que se aplican. La lógica es corta y conviene memorizarla:

1. Por defecto, toda solicitud se deniega. Es la **denegación implícita**.
2. Una **denegación explícita** en cualquier política aplicable termina la evaluación. La denegación siempre gana.
3. Si no, la solicitud necesita un permiso. Dentro de una cuenta, basta con un Allow en una política basada en identidad o en una política basada en recursos, siempre que ningún límite, SCP o política de sesión la bloquee.
4. Si la identidad tiene un límite de permisos o la cuenta está bajo una SCP, la acción también debe estar permitida por esas políticas. El permiso efectivo es la intersección.

Las condiciones afinan las sentencias. Las claves de condición más comunes son `aws:SourceIp`, `aws:MultiFactorAuthPresent`, `aws:PrincipalOrgID`, `aws:RequestedRegion` y `aws:SecureTransport`. Una condición le permite decir "permitir esto solo desde el rango corporativo, solo con MFA, solo dentro de nuestra organización".

### Autenticación multifactor

MFA añade una segunda prueba de identidad. AWS admite passkeys y llaves de seguridad FIDO, aplicaciones de autenticación virtuales y tokens TOTP de hardware. Para el usuario raíz y para cualquier persona con acceso a la consola, MFA es la base mínima. Puede exigir MFA con una política que deniegue todas las acciones excepto las necesarias para configurar un dispositivo cuando `aws:MultiFactorAuthPresent` es false.

### El mínimo privilegio en la práctica

El mínimo privilegio significa conceder solo los permisos necesarios para la tarea. Casi nunca sabe exactamente cuáles son el primer día. El camino habitual es empezar con una política administrada por AWS para el puesto de trabajo, observar qué se usa de verdad y ajustar. IAM Access Analyzer puede generar una política a partir de la actividad de CloudTrail, informar del acceso no utilizado y señalar los recursos compartidos fuera de su cuenta u organización. Revise la información de último uso de usuarios, roles y claves de acceso, y elimine lo que esté obsoleto.

### Límites de permisos para la administración delegada

Supongamos que quiere que los desarrolladores creen sus propios roles para funciones de Lambda sin poder escalar a administrador. Déle a los desarrolladores una política que permita `iam:CreateRole` y `iam:AttachRolePolicy` solo cuando la solicitud establezca un límite de permisos concreto, usando la clave de condición `iam:PermissionsBoundary`. Cualquier rol que creen queda limitado por ese límite, sean cuales sean las políticas que le asocien.

## Cómo funciona en la práctica

Esta es una política que deniega todo excepto la autogestión de MFA cuando el usuario no tiene MFA. Se asocia al grupo `Developers` además de la política de permiso normal del grupo.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyAllExceptMfaSetupWithoutMfa",
      "Effect": "Deny",
      "NotAction": [
        "iam:CreateVirtualMFADevice",
        "iam:EnableMFADevice",
        "iam:ListMFADevices",
        "iam:ResyncMFADevice",
        "sts:GetSessionToken"
      ],
      "Resource": "*",
      "Condition": {
        "BoolIfExists": { "aws:MultiFactorAuthPresent": "false" }
      }
    }
  ]
}
```

Pasos para aplicar el rediseño del escenario:

1. Active MFA para el usuario raíz en cada cuenta, elimine las claves de acceso del raíz y guarde las credenciales en una bóveda con dos custodios nombrados.
2. Sustituya los usuarios de IAM por acceso federado (en las próximas lecciones). Cuando una herramienta heredada todavía necesite un usuario de IAM, déle una única política restringida y rote sus claves.
3. Agrupe a las personas en grupos según su función y asocie políticas administradas por el cliente a los grupos.
4. Añada la política que exige MFA de arriba a todos los grupos de personas.
5. Cree una política de límite de permisos que enumere los servicios que los desarrolladores pueden usar. Permita que el grupo `Developers` cree roles solo con ese límite asociado.
6. Active IAM Access Analyzer. Revise cada mes sus hallazgos sobre acceso externo y permisos sin usar.

Puede probar una política antes de confiar en ella con el simulador de políticas de IAM o con la CLI:

```bash
aws iam simulate-principal-policy \
  --policy-source-arn arn:aws:iam::111122223333:user/dev1 \
  --action-names s3:GetObject \
  --resource-arns arn:aws:s3:::reports-bucket/q3.csv
```

## Errores comunes

- **Usar el usuario raíz para tareas rutinarias.** Crea un rol de administrador o un conjunto de permisos de Identity Center y reserva el usuario raíz para las pocas tareas que lo necesitan.
- **Pensar que un límite o una SCP concede acceso.** Solo limitan. Una identidad sigue necesitando un Allow en sus propias políticas.
- **Olvidar que la denegación explícita gana al permiso.** Una denegación amplia en una SCP o en un límite no puede anularse con un permiso estrecho en otro lugar.
- **Incluir claves de acceso en el código o en las AMI.** Use roles para las cargas de trabajo. Las claves se filtran por repositorios, registros e imágenes.
- **Acciones y recursos con comodines.** `"Action": "*", "Resource": "*"` es lo contrario del mínimo privilegio. Use acciones, ARN y condiciones concretos.
- **No revisar nunca los datos de último uso.** Los usuarios y las claves sin uso son acceso gratuito para un atacante. Elimínelos.

## Enfoque del examen

- Elija la identidad correcta para una persona, una carga de trabajo y una herramienta heredada, y justifique evitar las claves de largo plazo.
- Aplique MFA y el endurecimiento del usuario raíz como primera respuesta en las preguntas sobre protección de cuentas.
- Decida entre políticas basadas en identidad y basadas en recursos, y use los límites para delegar la creación de roles con seguridad.
- Recorre la lógica de evaluación: denegación implícita, denegación explícita, intersección con límites y SCP.
- Elija herramientas de mínimo privilegio: IAM Access Analyzer, información de último uso, el simulador de políticas.

## Resumen

- El usuario raíz es solo para tareas de emergencia, protegido con MFA y sin claves de acceso.
- Las personas usan federación y roles. Las cargas de trabajo usan roles. Los usuarios de IAM con claves son la excepción.
- Las políticas basadas en identidad conceden, las basadas en recursos conceden entre cuentas, y los límites y las SCP solo limitan.
- Una denegación explícita siempre gana. El valor por defecto es la denegación implícita.
- Las condiciones como MFA, la IP de origen y el ID de la organización hacen que los permisos sean precisos.
- Use Access Analyzer y los datos de último uso para mantener los permisos en el mínimo.
