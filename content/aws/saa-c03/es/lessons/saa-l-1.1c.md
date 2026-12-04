---
id: saa-l-1.1c
exam: saa-c03
lang: es
title: "Seguridad multicuenta: Organizations, SCP, Control Tower, Identity Center y federación"
summary: "Diseñe una estrategia de seguridad para muchas cuentas de AWS con Organizations, políticas de control de servicios, Control Tower, IAM Identity Center y federación de directorios."
---

## Escenario

Una empresa fintech pasó de 3 a 40 cuentas de AWS en dos años. Cada cuenta tiene sus propios usuarios de IAM. Algunos equipos desactivaron CloudTrail para ahorrar, una cuenta funciona en una Región no aprobada, y el equipo de auditoría no puede obtener una lista de quién puede acceder a qué. El CISO pide una estructura en la que las cuentas nuevas lleguen con las salvaguardas ya configuradas, el personal inicie sesión una sola vez y ciertas acciones queden bloqueadas para todos, incluidos los administradores de cuenta.

## Lo que necesita saber
### Por qué varias cuentas

Una cuenta de AWS es la frontera de aislamiento más fuerte para permisos, cuotas, facturación y radio de impacto. Las empresas separan las cuentas por entorno (producción, pruebas), por carga de trabajo, por equipo y por función (seguridad, registros, servicios compartidos). Un compromiso o un error en una cuenta no se extiende a otra. El coste es la sobrecarga de gestión, que AWS Organizations, Control Tower e IAM Identity Center están diseñados para reducir.

### AWS Organizations

AWS Organizations permite crear o invitar cuentas a una **organización** con una **cuenta de administración** en la cima. Las cuentas se agrupan en **unidades organizativas (UO)**, que pueden anidarse. Asocia políticas a la raíz, a una UO o a una cuenta, y las políticas se heredan hacia abajo. Organizations también ofrece facturación consolidada: una cuenta pagadora recibe la factura combinada y los descuentos por volumen se aplican entre cuentas. Organizations admite varios tipos de política, entre ellos las políticas de control de servicios, las políticas de etiquetas, las políticas de copias de seguridad y las políticas de exclusión de servicios de IA.

Una disposición habitual tiene UO como Security, Infrastructure, Workloads (con Prod y NonProd debajo), Sandbox y Suspended. La cuenta de administración no debe alojar cargas de trabajo. Consérvela para la facturación y la administración de la organización.

### Políticas de control de servicios

Una SCP es una salvaguarda sobre el máximo de permisos disponibles para los usuarios y roles de IAM de las cuentas miembro. Propiedades importantes:

- Las SCP nunca conceden permisos. Una identidad necesita tanto un Allow en sus propias políticas como que la SCP no la bloquee.
- Las SCP se aplican a todos los principales de la cuenta miembro, incluido el usuario raíz de la cuenta. No se aplican a la cuenta de administración.
- No afectan a los roles vinculados a servicios.
- Los permisos efectivos son la intersección de las SCP de cada nivel, desde la raíz hasta la cuenta.
- Existen dos estrategias habituales. La **lista de denegación** mantiene la política por defecto `FullAWSAccess` y añade denegaciones explícitas. La **lista de permitidos** elimina `FullAWSAccess` y enumera solo los servicios permitidos. Las listas de denegación son más sencillas de mantener.

Usos típicos de una SCP: impedir salir de la organización, impedir desactivar CloudTrail, GuardDuty o Config, restringir Regiones con `aws:RequestedRegion`, exigir cifrado y impedir crear usuarios de IAM con claves de acceso.

### AWS Control Tower

Control Tower configura y gobierna un entorno multicuenta, llamado **zona de aterrizaje** (*landing zone*), usando plantillas de buenas prácticas. Crea la estructura de UO, una cuenta de archivo de registros y una cuenta de auditoría, activa CloudTrail y Config en todas las cuentas, y configura IAM Identity Center. Los **controles** (antes llamados salvaguardas o *guardrails*) son preventivos (implementados como SCP o como políticas de control de recursos), detectivos (implementados con reglas de AWS Config) o proactivos (hooks de CloudFormation). **Account Factory** aprovisiona cuentas nuevas que siguen la línea base. Elija Control Tower cuando quiera una línea base gobernada sin construirla usted, y Organizations por sí solo cuando necesite una estructura personalizada y vaya a gestionar la línea base como código.

### IAM Identity Center

IAM Identity Center es la forma recomendada de dar a la plantilla acceso de inicio de sesión único a las cuentas y aplicaciones de AWS. Se sitúa sobre Organizations. Conecte una fuente de identidad: el directorio integrado de Identity Center, Active Directory (mediante AWS Managed Microsoft AD o un AD Connector), o un proveedor de identidad externo que hable SAML 2.0 con aprovisionamiento SCIM. Después crea **conjuntos de permisos**, que son plantillas de políticas, y asigna usuarios o grupos a cuentas con un conjunto de permisos. Identity Center crea un rol en cada cuenta de destino y los usuarios obtienen credenciales de corta duración a través del portal de acceso o de la CLI (`aws sso login`).

### Federación y servicios de directorio

Use la federación cuando las identidades ya viven en un directorio corporativo. Dos caminos:

| Necesidad | Opción |
|---|---|
| Acceso de la plantilla a muchas cuentas y aplicaciones | IAM Identity Center con el IdP o AD corporativo |
| Una cuenta, un proveedor SAML existente, sin Identity Center | Proveedor de identidad SAML de IAM y un rol por grupo |
| Cargas de trabajo Windows que necesitan Active Directory en AWS | AWS Managed Microsoft AD, con una relación de confianza con el AD local si hace falta |
| Redirigir inicios de sesión a un AD local existente sin copiar datos | AD Connector |
| Los clientes de su aplicación inician sesión | Amazon Cognito (un problema distinto del acceso de la plantilla) |

### Compartir recursos entre cuentas

AWS Resource Access Manager (RAM) comparte recursos como subredes de VPC, adjuntos de Transit Gateway, reglas de Route 53 Resolver y configuraciones de License Manager con otras cuentas o UO, sin copiarlos. Compartir dentro de la organización se puede habilitar una sola vez y no necesita invitaciones. Una cuenta de servicios compartidos es propietaria de una VPC y comparte sus subredes con las cuentas de carga de trabajo, de modo que cada equipo lanza recursos en subredes que no le pertenecen.

## Cómo funciona en la práctica

Ejemplo de SCP que bloquea acciones fuera de dos Regiones aprobadas, con excepciones para los servicios globales, y protege los servicios de seguridad para que no se desactiven. Está asociada a la UO Workloads.

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "DenyOutsideApprovedRegions",
      "Effect": "Deny",
      "NotAction": ["iam:*", "organizations:*", "route53:*", "cloudfront:*", "support:*", "sts:*"],
      "Resource": "*",
      "Condition": {
        "StringNotEquals": { "aws:RequestedRegion": ["eu-west-1", "eu-central-1"] }
      }
    },
    {
      "Sid": "ProtectSecurityServices",
      "Effect": "Deny",
      "Action": ["cloudtrail:StopLogging", "cloudtrail:DeleteTrail", "guardduty:DeleteDetector", "config:StopConfigurationRecorder"],
      "Resource": "*"
    }
  ]
}
```

Pasos de implantación:

1. Active Control Tower en la cuenta de administración y elija la Región de origen y las Regiones gobernadas.
2. Mueva las cuentas existentes a las nuevas UO (inscríbalas) para que reciban la línea base.
3. Conecte el proveedor de identidad corporativo a IAM Identity Center y active SCIM para que los grupos se sincronicen.
4. Cree conjuntos de permisos (ReadOnly, Developer, Admin) y asigne grupos a cuentas.
5. Asocie la SCP a la UO Workloads después de probarla en una UO Sandbox. Una SCP mal diseñada puede bloquear una cuenta entera.
6. Elimine los usuarios de IAM antiguos después de confirmar el acceso con SSO.

## Errores comunes

- **Esperar que una SCP conceda acceso.** Solo limita. Sin un Allow en IAM, nada funciona.
- **Asociar primero una SCP estricta en la raíz.** Pruebe en una UO de pruebas. Una denegación incorrecta bloquea todo lo que hay debajo.
- **Olvidar que las SCP no afectan a la cuenta de administración.** Mantenga las cargas de trabajo fuera de ella.
- **Usar usuarios de IAM en cada cuenta en lugar de Identity Center.** Eso multiplica las credenciales y el trabajo de auditoría.
- **Confundir Cognito con Identity Center.** Cognito es para los clientes de su aplicación, Identity Center es para su plantilla.
- **Una SCP de lista de permitidos con pocos servicios.** Rompe en silencio los servicios nuevos. Prefiera listas de denegación salvo que el régimen de cumplimiento exija una lista de permitidos.

## Enfoque del examen

- Recomienda Organizations con UO y SCP para salvaguardas en toda la organización.
- Elija Control Tower para una zona de aterrizaje gobernada y Account Factory para cuentas nuevas.
- Elija IAM Identity Center para el SSO de la plantilla, y la opción de directorio adecuada (Managed AD, AD Connector, IdP externo).
- Predice los permisos efectivos como la intersección de las políticas de IAM y las SCP.
- Seleccione RAM para compartir recursos como subredes sin copiarlos.

## Resumen

- Muchas cuentas dan aislamiento. Organizations añade estructura, facturación consolidada y políticas.
- Las SCP limitan los permisos de todos los principales de las cuentas miembro, incluida la raíz, pero nunca conceden.
- Control Tower construye y gobierna una zona de aterrizaje con controles preventivos, detectivos y proactivos.
- IAM Identity Center ofrece SSO para la plantilla con conjuntos de permisos entre cuentas.
- Elija la opción de directorio que coincida con el sistema de identidad existente.
- RAM comparte recursos entre cuentas sin duplicarlos.
