---
id: saa-l-1.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.3]
lang: es
title: "Cifrar datos en tránsito: TLS, ACM, rotación de claves y secretos"
summary: "Proteja los datos en movimiento con TLS y AWS Certificate Manager, exija HTTPS y gestione la renovación de certificados y la rotación de secretos."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/acm/latest/userguide/acm-overview.html
    title: "What is AWS Certificate Manager?"
    checked: 2026-12-23
    expect: ["certificate"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/rotate-keys.html
    title: "Rotate AWS KMS keys"
    checked: 2026-12-23
    expect: ["rotat"]
  - url: https://docs.aws.amazon.com/secretsmanager/latest/userguide/intro.html
    title: "What is AWS Secrets Manager?"
    checked: 2026-12-23
    expect: ["secrets manager", "rotation"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/access-control-block-public-access.html
    title: "Blocking public access to your Amazon S3 storage"
    checked: 2026-12-23
    expect: ["block public access"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/acm/describe-certificate.html
    title: "Describe an ACM certificate with AWS CLI"
    checked: 2026-12-23
    expect: ["describe-certificate", "renewaleligibility"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/managed-renewal.html
    title: "Managed certificate renewal in AWS Certificate Manager"
    checked: 2026-12-23
    expect: ["managed renewal", "imported"]
  - url: https://docs.aws.amazon.com/acm/latest/userguide/export-public-certificate.html
    title: "Export an AWS Certificate Manager public certificate"
    checked: 2026-12-23
    expect: ["public certificate", "export"]
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/cnames-and-https-requirements.html
    title: "TLS certificate requirements for CloudFront"
    checked: 2026-12-23
    expect: ["us-east-1", "certificate"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

## Escenario

Un proveedor SaaS atiende a sus clientes por HTTPS mediante un Application Load Balancer y CloudFront. El trimestre pasado, un certificado vencido dejó la página de inicio de sesión fuera de línea durante tres horas porque un desarrollador lo había cargado manualmente. La aplicación también se comunica con una base de datos RDS mediante una conexión sin cifrar, y las contraseñas de la base de datos no han cambiado desde el lanzamiento del sistema. El equipo quiere certificados que se renueven solos, cifrado en cada salto y secretos que roten.

## Lo que necesita saber

### Cifrado en tránsito

Los datos en tránsito cruzan redes entre los usuarios y su borde, entre sus niveles y entre su sitio y AWS. TLS (Transport Layer Security) ofrece confidencialidad, integridad y autenticación del servidor. Planifique el cifrado en cuatro rutas:

1. **Cliente al borde**: HTTPS en CloudFront, ALB, NLB (listener TLS) o API Gateway.
2. **Borde al origen**: CloudFront hacia ALB o S3 mediante HTTPS. Ajuste la política de protocolo de origen a solo HTTPS.
3. **Entre niveles**: aplicación a base de datos con TLS, aplicación a SQS o S3 mediante endpoints HTTPS.
4. **Enlaces híbridos**: Site-to-Site VPN (IPsec) cifra el tráfico. Direct Connect es privado pero no está cifrado de forma predeterminada, así que añada una VPN encima o use MACsec en conexiones dedicadas compatibles.

### AWS Certificate Manager

ACM aprovisiona, almacena y renueva certificados X.509 para usarlos con servicios de AWS. Las opciones de certificados incluyen estas alternativas.

| Tipo | Origen | Renovación | Dónde puede usarlo |
|---|---|---|---|
| Certificado público emitido por ACM | CA confiable de Amazon | Automática para certificados elegibles validados por DNS | CloudFront, ALB, NLB, API Gateway, App Runner y otros servicios integrados |
| Certificado importado | Su propia CA o proveedor | Usted renueva y vuelve a importar | Los mismos servicios, pero la renovación es manual |
| Certificado privado (AWS Private CA) | Su jerarquía de CA privada | Renovación administrada para certificados privados emitidos por ACM | Cargas de trabajo internas, dispositivos, mallas de servicios |

Los certificados públicos de ACM son gratuitos para los servicios integrados. Seleccione la opción de pago de certificado público exportable en el momento de la solicitud cuando deba instalarse en infraestructura administrada por el cliente. ACM puede renovar un certificado exportable elegible validado por DNS. Su canalización de despliegue aún debe instalar el certificado renovado en el servidor. Un certificado importado requiere un proceso separado de renovación y reimportación. Se prefiere la **validación DNS** con un registro CNAME en Route 53, ya que permite que ACM renueve sin intervención humana. Para CloudFront, el certificado debe solicitarse en US East (N. Virginia). Para un ALB regional, debe estar en la misma Región que el balanceador.

### Imposición del cifrado

- **S3**: una política de bucket con `"Condition": {"Bool": {"aws:SecureTransport": "false"}}` y un Deny explícito bloquea HTTP sin cifrar.
- **CloudFront**: política de protocolo de visor "Redirect HTTP to HTTPS" o "HTTPS only".
- **ALB**: un listener HTTP en el puerto 80 que redirige a 443 y una política de seguridad que deshabilita versiones antiguas de TLS.
- **RDS**: configure el parámetro que exige SSL (`rds.force_ssl` para PostgreSQL, `require_secure_transport` para MySQL) y descargue el paquete CA de la Región para que los clientes puedan verificar el servidor.
- **API Gateway** y las URL de funciones Lambda solo aceptan HTTPS.

### Rotación de claves y certificados

Para las claves KMS administradas por el cliente, la rotación automática crea nuevo material de clave según una programación (por defecto cada año, y puede elegir un periodo de 90 a 2,560 días). El ID de clave y el ARN permanecen iguales y el material antiguo sigue disponible para descifrar datos anteriores. La rotación automática aplica a claves simétricas con material generado por KMS. Para claves asimétricas, rote manualmente creando una nueva clave y actualizando llamadores o alias según corresponda. Las claves simétricas elegibles con material importado admiten rotación bajo demanda después de importar nuevo material. Las claves administradas por AWS rotan automáticamente cada año y las claves propiedad de AWS según la programación de AWS.

### Secretos: Secrets Manager y Parameter Store

Las contraseñas y claves API no deben estar en código, AMI ni archivos de entorno. **AWS Secrets Manager** almacena secretos cifrados con KMS, controla el acceso con políticas de IAM y de recursos, replica secretos entre Regiones y los rota según una programación usando rotación administrada compatible o una función Lambda. Incluye plantillas integradas de rotación para Amazon RDS, Aurora, Redshift y DocumentDB. **Systems Manager Parameter Store** almacena configuración y secretos como String, StringList o SecureString (KMS), con un nivel estándar gratuito, pero sin rotación nativa. Elija Secrets Manager cuando importen la rotación y la replicación entre Regiones, y Parameter Store para configuración sencilla a menor costo.

## Cómo funciona en la práctica

Solución para el proveedor SaaS:

1. Solicite un certificado público en ACM para `app.example.com` usando validación DNS. En Route 53 elija "Create records in Route 53" para que el registro de validación exista de forma permanente.
2. Asocie el certificado al listener HTTPS del ALB (y un segundo certificado en `us-east-1` a CloudFront).
3. Ajuste la política de visor de CloudFront para redirigir a HTTPS y la política de origen a solo HTTPS.
4. Active la imposición de SSL en el grupo de parámetros de RDS y actualice la cadena de conexión de la aplicación para verificar el certificado del servidor.
5. Mueva la contraseña de la base de datos a Secrets Manager. Habilite la rotación cada 30 días usando la plantilla de RDS y haga que la aplicación actualice el secreto cuando cambien las credenciales.
6. Añada una alarma de CloudWatch usando la métrica `DaysToExpiry` de ACM para los certificados importados. Asigne un responsable del seguimiento antes de cerrar la ventana de cambio.

Adaptado del ejemplo `describe-certificate` de AWS CLI. Sustituya un ARN de certificado de su cuenta de formación y use un rol de solo lectura con `acm:DescribeCertificate` sobre ese ARN. La consulta proyecta solo metadatos del certificado.

```bash
aws acm describe-certificate \
  --region us-east-1 \
  --certificate-arn arn:aws:acm:us-east-1:111122223333:certificate/11111111-2222-4333-8444-555555555555 \
  --query 'Certificate.{Domain:DomainName,Type:Type,Status:Status,Expires:NotAfter,Renewal:RenewalEligibility}' \
  --output json
```

Registre la fecha de expiración y compare el ARN del certificado con el que está realmente asociado a la distribución de CloudFront. Compruebe el listener de origen por separado en su Región. Un certificado público de otro emisor aún puede mostrar `ISSUED` en ACM mientras sigue siendo no elegible para la renovación administrada de ACM. Un inventario de certificados y una alerta sobre el tiempo hasta el vencimiento son útiles en ambos casos.

En un ensayo de formación, la comprobación pública de visor pasa, pero la sonda de servicio a base de datos informa que no puede verificar el nombre del servidor. Mantenga el listener existente y ajuste el cliente de base de datos con el endpoint de RDS y el paquete de confianza correctos. Luego repita la sonda desde la subred de aplicación antes de habilitar TLS obligatorio para toda la flota de aplicaciones.

## Errores frecuentes

- **Subir certificados a mano.** Vencen. Use certificados públicos de ACM con validación DNS.
- **Solicitar el certificado de CloudFront en la Región equivocada.** Debe estar en US East (N. Virginia).
- **Pasar por alto la opción de exportación al emitir.** Seleccione un certificado exportable por adelantado para un servidor autoadministrado o use un listener integrado con ACM.
- **Suponer que Direct Connect está cifrado.** Es privado, no cifrado.
- **Codificar contraseñas de base de datos en el código.** No pueden rotarse sin redesplegar. Use Secrets Manager.
- **Olvidar actualizar clientes tras la rotación.** Las aplicaciones deben volver a leer el secreto y no guardarlo en caché para siempre.

## Enfoque del examen

- Elija ACM para certificados administrados y conozca la regla de Región para CloudFront.
- Exija HTTPS en el borde, en políticas de S3 y en conexiones de base de datos.
- Añada cifrado a los enlaces híbridos (VPN sobre Direct Connect).
- Elija Secrets Manager para rotación automática y Parameter Store para configuración simple.
- Distinga la rotación automática y manual de KMS.

## Resumen

- Cifre cada salto: cliente al borde, borde al origen, nivel a nivel y enlaces híbridos.
- ACM emite y renueva certificados para servicios integrados. La validación DNS mantiene automáticas las renovaciones.
- Imponga TLS con reglas de listener, políticas de visor, `aws:SecureTransport` y parámetros de base de datos.
- Las claves KMS administradas por el cliente pueden rotar automáticamente. Las claves asimétricas requieren reemplazo manual. El material simétrico importado elegible admite rotación bajo demanda.
- Secrets Manager rota secretos y los replica. Parameter Store es más ligero y no tiene rotación nativa.
- Direct Connect necesita una capa extra si se requiere cifrado.
