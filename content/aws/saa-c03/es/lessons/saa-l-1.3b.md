---
id: saa-l-1.3b
exam: saa-c03
lang: es
title: "Cifrado de datos en tránsito: TLS, ACM, rotación de claves y secretos"
summary: "Protege los datos en movimiento con TLS y AWS Certificate Manager, exige HTTPS, y gestiona la renovación de certificados y la rotación de secretos."
---

## Escenario

Un proveedor SaaS sirve a sus clientes por HTTPS a través de un Application Load Balancer y de CloudFront. El trimestre pasado, un certificado caducado dejó sin servicio la página de inicio de sesión durante tres horas, porque un desarrollador lo había subido a mano. La aplicación también se comunica con una base de datos RDS por una conexión sin cifrar, y las contraseñas de la base de datos no han cambiado desde el lanzamiento del sistema. El equipo quiere certificados que se renueven solos, cifrado en cada salto y secretos que roten.

## Lo que necesita saber
### Cifrado en tránsito

Los datos en tránsito cruzan redes entre los usuarios y su borde, entre sus capas y entre su centro de datos y AWS. TLS (Transport Layer Security) proporciona confidencialidad, integridad y autenticación del servidor. Planifique el cifrado en cuatro caminos:

1. **Cliente al borde**: HTTPS en CloudFront, ALB, NLB (listener TLS) o API Gateway.
2. **Borde al origen**: CloudFront hacia ALB o S3 por HTTPS. Defina la política de protocolo del origen como solo HTTPS.
3. **Entre capas**: la aplicación hacia la base de datos con TLS, y la aplicación hacia SQS o S3 mediante endpoints HTTPS.
4. **Enlaces híbridos**: una VPN Site-to-Site (IPsec) cifra el tráfico. Direct Connect es privado, pero no está cifrado por defecto, así que añade una VPN sobre él, o usa MACsec en las conexiones dedicadas compatibles.

### AWS Certificate Manager

ACM aprovisiona, almacena y renueva certificados X.509 para usarlos con servicios de AWS. Existen dos tipos principales:

| Tipo | Origen | Renovación | Dónde puede usarlo |
|---|---|---|---|
| Certificado público emitido por ACM | CA de confianza de Amazon | Automática, mientras la validación por DNS o correo siga funcionando | CloudFront, ALB, NLB, API Gateway, App Runner y otros servicios integrados |
| Certificado importado | Su propia CA o un proveedor | Usted lo renueva e importa de nuevo | Los mismos servicios, pero la renovación es manual |
| Certificado privado (AWS Private CA) | Su jerarquía de CA privada | Renovación gestionada para certificados privados emitidos por ACM | Cargas de trabajo internas, dispositivos, mallas de servicios |

Los certificados públicos de ACM son gratuitos para los servicios integrados. No se pueden exportar para instalarlos en una instancia EC2, una limitación que importa en el examen: para un certificado en un servidor web dentro de una instancia, use una opción exportable (un certificado público exportable de pago donde se ofrezca, un certificado privado o uno importado), o termina TLS en un balanceador de carga. Se prefiere la **validación por DNS** con un registro CNAME en Route 53, ya que permite que ACM renueve sin intervención humana. Para CloudFront, el certificado debe solicitarse en Este de EE. UU. (N. Virginia). Para un ALB regional, debe estar en la misma Región que el balanceador de carga.

### Forzar el cifrado

- **S3**: una política de bucket con `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` y una denegación explícita bloquea el HTTP sin cifrar.
- **CloudFront**: política de protocolo del visor "Redirect HTTP to HTTPS" o "HTTPS only".
- **ALB**: un listener HTTP en el puerto 80 que redirige a 443, y una política de seguridad que desactive las versiones antiguas de TLS.
- **RDS**: defina el parámetro que exige SSL (`rds.force_ssl` para PostgreSQL, `require_secure_transport` para MySQL) y descarga el paquete de CA de la Región para que los clientes puedan verificar el servidor.
- **API Gateway** y las URL de función de Lambda solo aceptan HTTPS.

### Rotación de claves y certificados

Para las claves administradas por el cliente de KMS, la rotación automática genera nuevo material de clave según un calendario (por defecto cada año, y puede elegir un periodo de 90 a 2.560 días). El ID de la clave y el ARN se mantienen, y el material antiguo sigue disponible para descifrar datos antiguos. La rotación automática se aplica a claves simétricas con material generado por KMS. Para material de clave importado y claves asimétricas, la rotación es manual: crea una clave nueva y apunta un alias a ella. Las claves administradas por AWS rotan automáticamente cada año, y las claves propiedad de AWS según el calendario de AWS.

### Secretos: Secrets Manager y Parameter Store

Las contraseñas y las claves de API no deben estar en el código, en las AMI ni en archivos de entorno. **AWS Secrets Manager** almacena secretos cifrados con KMS, controla el acceso con IAM y políticas de recursos, replica los secretos entre Regiones y los rota según un calendario con una función Lambda. Incluye plantillas de rotación integradas para Amazon RDS, Aurora, Redshift y DocumentDB. **Parameter Store de Systems Manager** almacena configuración y secretos como String, StringList o SecureString (KMS), con un nivel estándar gratuito, pero no tiene rotación nativa. Elija Secrets Manager cuando importen la rotación y la replicación entre Regiones, y Parameter Store para configuración sencilla a menor coste.

## Cómo funciona en la práctica

Solución para el proveedor SaaS:

1. Solicite en ACM un certificado público para `app.example.com` con validación por DNS. En Route 53, elija "Create records in Route 53" para que el registro de validación exista de forma permanente.
2. Asocie el certificado al listener HTTPS del ALB (y un segundo certificado en `us-east-1` para CloudFront).
3. Defina la política de visor de CloudFront para redirigir a HTTPS y la política de origen como solo HTTPS.
4. Active la exigencia de SSL en el grupo de parámetros de RDS y actualice la cadena de conexión de la aplicación para verificar el certificado del servidor.
5. Mueva la contraseña de la base de datos a Secrets Manager. Active la rotación cada 30 días con la plantilla de RDS, y haga que la aplicación obtenga el secreto al arrancar.
6. Añada una alarma de Amazon EventBridge o de CloudWatch sobre la métrica `DaysToExpiry` de ACM para los certificados importados.

```bash
aws acm request-certificate --domain-name app.example.com --validation-method DNS
aws secretsmanager rotate-secret --secret-id prod/app/db --rotation-lambda-arn arn:aws:lambda:eu-west-1:111122223333:function:SecretsManagerRDSRotation --rotation-rules AutomaticallyAfterDays=30
```

El código de la aplicación obtiene el valor actual para que siga funcionando después de cada rotación:

```python
import boto3, json
secret = boto3.client("secretsmanager").get_secret_value(SecretId="prod/app/db")
creds = json.loads(secret["SecretString"])
```

## Errores comunes

- **Subir certificados a mano.** Caducan. Use certificados públicos de ACM con validación por DNS.
- **Solicitar el certificado de CloudFront en la Región equivocada.** Debe estar en Este de EE. UU. (N. Virginia).
- **Intentar exportar un certificado público de ACM para un servidor EC2.** Termina TLS en un balanceador de carga o usa un certificado que pueda instalar.
- **Suponer que Direct Connect está cifrado.** Es privado, no cifrado.
- **Escribir contraseñas de base de datos en el código.** No pueden rotar sin volver a desplegar. Use Secrets Manager.
- **Olvidar actualizar los clientes tras la rotación.** Las aplicaciones deben volver a obtener el secreto y no guardarlo en caché para siempre.

## Enfoque del examen

- Elija ACM para los certificados gestionados y conozca la regla de Región para CloudFront.
- Exige HTTPS en el borde, en las políticas de S3 y en las conexiones a base de datos.
- Añada cifrado a los enlaces híbridos (VPN sobre Direct Connect).
- Elija Secrets Manager para la rotación automática y Parameter Store para configuración sencilla.
- Distingue la rotación automática y la manual de KMS.

## Resumen

- Cifre cada salto: cliente al borde, borde al origen, capa a capa y enlaces híbridos.
- ACM emite y renueva certificados para los servicios integrados. La validación por DNS mantiene las renovaciones automáticas.
- Exige TLS con reglas de listener, políticas de visor, `aws:SecureTransport` y parámetros de base de datos.
- Las claves administradas por el cliente de KMS pueden rotar automáticamente. Las claves importadas y asimétricas rotan a mano.
- Secrets Manager rota y replica secretos. Parameter Store es más ligero y no tiene rotación nativa.
- Direct Connect necesita una capa adicional si se exige cifrado.
