---
id: saa-l-1.2b
exam: saa-c03
lang: es
title: "Proteger las aplicaciones en el borde: WAF, Shield, CloudFront, Cognito y seguridad de APIs"
summary: "Defiende las aplicaciones públicas frente a DDoS y ataques web, y controla el acceso de los usuarios con AWS WAF, AWS Shield, CloudFront, Amazon Cognito y los autorizadores de API Gateway."
---

## Escenario

Una empresa que vende entradas en línea abre la venta de un concierto muy popular. Durante la última venta, unos bots golpearon la página de inicio de sesión, un intento de inyección SQL llegó al endpoint de búsqueda y un ataque volumétrico ralentizó el sitio durante un rato. Además, la app móvil guarda las contraseñas de los usuarios en su propia base de datos, algo que el equipo de seguridad quiere dejar de hacer. Le piden proteger el borde de la aplicación y trasladar el inicio de sesión de los usuarios a un servicio gestionado.

## Lo que necesita saber
### Vectores de amenaza fuera de AWS

La guía del examen menciona amenazas como DDoS e inyección SQL. Se asignan a capas del modelo OSI, y AWS ofrece un servicio para cada capa.

| Amenaza | Capa | Defensa habitual |
|---|---|---|
| SYN flood, reflexión UDP, DDoS volumétrico | 3 y 4 | AWS Shield, CloudFront, Route 53, Global Accelerator |
| HTTP flood, tráfico de bots | 7 | Reglas basadas en tasa de AWS WAF, Bot Control, CloudFront |
| Inyección SQL, cross-site scripting | 7 | Grupos de reglas administradas de AWS WAF |
| Credential stuffing, toma de control de cuentas | 7 | Prevención de toma de control de cuentas de WAF, Cognito, MFA |
| Origen expuesto | Red | Restringir el origen a CloudFront, grupos de seguridad, subredes privadas |

### AWS Shield

**Shield Standard** se activa automáticamente para todos los clientes de AWS sin coste adicional y protege frente a los ataques habituales de la capa de red y de transporte (capas 3 y 4). **Shield Advanced** es una suscripción de pago que añade protección para recursos concretos (distribuciones de CloudFront, zonas alojadas de Route 53, aceleradores de Global Accelerator, Elastic Load Balancers, direcciones IP elásticas), detección y mitigación de ataques más grandes, acceso al Shield Response Team, protección de costes por los cargos de escalado causados por ataques, y visibilidad de ataques casi en tiempo real. En el examen, Shield Standard es la respuesta por defecto para "protección básica incluida", y Shield Advanced es la respuesta cuando la pregunta menciona el equipo de respuesta, la protección de costes o el diagnóstico avanzado de ataques.

### AWS WAF

AWS WAF es un cortafuegos de aplicaciones web que inspecciona las solicitudes HTTP y HTTPS. Asocie una **ACL web** a un recurso compatible: una distribución de CloudFront, un Application Load Balancer, una API REST de API Gateway, una API de AppSync, un user pool de Cognito o un servicio de App Runner. Una ACL web contiene reglas y grupos de reglas, cada una con una acción: Allow, Block, Count o CAPTCHA/Challenge. Tipos de reglas:

- **Grupos de reglas administradas** de AWS (conjunto de reglas base, base de datos SQL, entradas maliciosas conocidas, reputación de IP) o de vendedores del marketplace. Son la forma rápida de cubrir la inyección SQL y el cross-site scripting.
- **Reglas basadas en tasa** cuentan las solicitudes de una IP (u otra clave de agregación) dentro de una ventana de tiempo y bloquean cuando se supera el límite. Detienen los HTTP floods sencillos y la fuerza bruta.
- **Reglas personalizadas** comparan conjuntos de IP, geografía, cabeceras, cuerpo, cadenas de consulta y expresiones regulares.

WAF es regional para ALB, API Gateway y otros recursos, y global cuando protege CloudFront. Empiece las reglas nuevas en modo Count, revise los registros y después cambie a Block.

### CloudFront como capa de seguridad

Servir el tráfico a través de Amazon CloudFront oculta el origen y absorbe los ataques volumétricos en el borde. Use HTTPS entre los visitantes y CloudFront, y entre CloudFront y el origen. Para un origen de S3, use **control de acceso de origen (OAC)** para que el bucket acepte solicitudes solo de la distribución y el propio bucket siga privado. Para un origen personalizado como un ALB, añada una cabecera secreta que el origen compruebe, o restrinja el grupo de seguridad del ALB a la lista de prefijos administrada de CloudFront. Las URL firmadas y las cookies firmadas restringen el acceso a contenido de pago o privado. Las restricciones geográficas bloquean o permiten países.

### Amazon Cognito

Cognito gestiona el inicio de sesión de los clientes de su aplicación. Tiene dos partes:

- Los **user pools** son directorios de usuarios. Gestionan el registro, el inicio de sesión, las políticas de contraseña, MFA, la recuperación de cuenta, la federación social y SAML u OIDC, y emiten JSON Web Tokens (tokens de ID, de acceso y de actualización).
- Los **identity pools** cambian un token de un user pool, de un proveedor social o de otro proveedor de identidad por credenciales temporales de AWS, de modo que una app móvil puede llamar directamente a S3 o DynamoDB con permisos limitados. Los identity pools también admiten invitados no autenticados con roles restringidos.

Una API REST de API Gateway puede usar un **autorizador de Cognito** que valida los tokens del user pool sin escribir código. Un **autorizador de Lambda** ejecuta lógica personalizada para tokens de otros sistemas. La autorización de IAM (SigV4) encaja en las llamadas de servicio a servicio. Las claves de API y los planes de uso sirven para medir y limitar el uso, y no son un mecanismo de autenticación.

### Otras protecciones para aplicaciones

Use **AWS Firewall Manager** para desplegar en todas las cuentas de una organización las políticas de WAF, Shield Advanced y grupos de seguridad. **AWS Network Firewall** añade inspección con estado y filtrado por dominio dentro de una VPC. **ACM** proporciona los certificados TLS. **Amazon Route 53** resiste los ataques a nivel de DNS y admite registros de alias para los endpoints protegidos.

## Cómo funciona en la práctica

Pasos para endurecer el sitio de venta de entradas:

1. Ponga una distribución de CloudFront delante del ALB. Apunte el DNS (un registro de alias) a la distribución.
2. Haga que el ALB sea accesible solo desde CloudFront: permita la lista de prefijos administrada de CloudFront en su grupo de seguridad y añada una comprobación de cabecera personalizada.
3. Cree una ACL web global asociada a la distribución con el conjunto de reglas base administrado de AWS, el grupo de reglas de base de datos SQL y la lista de reputación de IP.
4. Añada una regla basada en tasa que limite cada IP a 500 solicitudes en cinco minutos en la ruta `/login`. Use Count primero y revise las solicitudes de muestra.
5. Active el registro de WAF en Amazon Data Firehose o en S3 y revise las solicitudes bloqueadas.
6. Traslade el inicio de sesión a un user pool de Cognito con MFA activado. Añada un autorizador de Cognito a las rutas de API Gateway.
7. Suscribe los recursos críticos a Shield Advanced si el negocio necesita el equipo de respuesta y la protección de costes.

Fragmento de una regla basada en tasa en JSON de WAFv2:

```json
{
  "Name": "LoginRateLimit",
  "Priority": 1,
  "Action": { "Block": {} },
  "Statement": {
    "RateBasedStatement": {
      "Limit": 500,
      "AggregateKeyType": "IP",
      "ScopeDownStatement": {
        "ByteMatchStatement": {
          "SearchString": "/login",
          "FieldToMatch": { "UriPath": {} },
          "TextTransformations": [{ "Priority": 0, "Type": "NONE" }],
          "PositionalConstraint": "STARTS_WITH"
        }
      }
    }
  },
  "VisibilityConfig": { "SampledRequestsEnabled": true, "CloudWatchMetricsEnabled": true, "MetricName": "LoginRateLimit" }
}
```

## Errores comunes

- **Esperar que un grupo de seguridad detenga la inyección SQL.** Los grupos de seguridad trabajan en las capas 3 y 4. Use WAF para los contenidos de la aplicación.
- **Dejar el origen público.** Si los atacantes encuentran la dirección del ALB o del bucket, se saltan CloudFront y WAF. Bloquee el origen.
- **Bloquear antes de probar.** Una regla nueva en modo Block puede cortar el acceso a usuarios legítimos. Ejecútela primero en Count.
- **Confundir user pools con identity pools.** Los user pools autentican. Los identity pools autorizan con credenciales de AWS.
- **Tratar las claves de API como seguridad.** Sirven para identificar clientes y limitar el uso. Para el control de acceso, use autorizadores.
- **Olvidar la regla de región de las ACL web.** Una ACL web para CloudFront se crea en el ámbito global, y una ACL para un ALB en la misma Región que el ALB.

## Enfoque del examen

- Relacione la amenaza (DDoS, inyección, bots) con Shield, WAF, CloudFront o la limitación por tasa.
- Distingue Shield Standard de Shield Advanced.
- Elija los user pools de Cognito para el inicio de sesión y los identity pools para credenciales temporales de AWS.
- Escoja el método de autorización de API adecuado para usuarios, tokens personalizados y servicios.
- Proteja los orígenes con OAC o listas de prefijos para que no se pueda eludir el borde.

## Resumen

- Shield Standard es automático. Shield Advanced añade el equipo de respuesta, la protección de costes y una detección más completa.
- WAF filtra la capa 7 con reglas administradas, reglas basadas en tasa y reglas personalizadas en una ACL web.
- CloudFront absorbe el tráfico y oculta los orígenes, y OAC mantiene S3 privado.
- Los user pools de Cognito gestionan el inicio de sesión de los clientes. Los identity pools dan credenciales temporales de AWS.
- API Gateway ofrece autorizadores de Cognito, Lambda e IAM.
- Firewall Manager aplica las protecciones en toda la organización.
