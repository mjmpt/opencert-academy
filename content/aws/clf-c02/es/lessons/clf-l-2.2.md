---
id: clf-l-2.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.2]
lang: es
title: "Seguridad, gobernanza y cumplimiento: Artifact, cifrado, CloudTrail y Config"
summary: "Dónde encontrar los informes de cumplimiento de AWS, cómo se cifran los datos en tránsito y en reposo con AWS KMS, y qué servicios registran la actividad, la configuración y la evidencia de auditoría."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html
    title: "What is AWS Artifact? (AWS documentation)"
    checked: 2026-11-24
    expect: ["on-demand downloads of aws security and compliance documents"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/overview.html
    title: "AWS Key Management Service (AWS documentation)"
    checked: 2026-11-24
    expect: ["create and control the keys used to encrypt and sign your data"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/cloudtrail-user-guide.html
    title: "What Is AWS CloudTrail? (AWS documentation)"
    checked: 2026-11-24
    expect: ["auditing"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/WhatIsConfig.html
    title: "What Is AWS Config? (AWS documentation)"
    checked: 2026-11-24
    expect: ["configuration"]
  - url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
    title: "What is AWS Audit Manager? (AWS documentation)"
    checked: 2026-11-24
    expect: ["evidence"]
  - url: https://docs.aws.amazon.com/awscloudtrail/latest/userguide/view-cloudtrail-events.html
    title: "Working with CloudTrail event history"
    checked: 2026-12-24
    expect: ["past 90 days", "management events", "data events"]
  - url: https://docs.aws.amazon.com/config/latest/developerguide/config-concepts.html
    title: "AWS Config terminology and concepts"
    checked: 2026-12-24
    expect: ["configuration history", "AWS Config rule", "COMPLIANT"]
  - url: https://docs.aws.amazon.com/kms/latest/developerguide/data-protection.html
    title: "Data protection in AWS KMS"
    checked: 2026-12-24
    expect: ["Encryption at rest", "Encryption in transit"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/cloudtrail/lookup-events.html
    title: "lookup-events (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["within the last 90 days", "--lookup-attributes", "--region"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/configservice/get-resource-config-history.html
    title: "get-resource-config-history (AWS CLI command reference)"
    checked: 2026-12-24
    expect: ["--resource-type", "--resource-id", "configurationItems"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Lista de evaluación PCI DSS
Un auditor necesita saber quién cambió un grupo de seguridad, qué configuración quedó registrada y si volúmenes EBS cumplen la regla de cifrado. Distingue historial de API, historial de configuración y evaluación de reglas.
:::

## Escenario

Una empresa de pagos se prepara para su evaluación anual de PCI DSS. El evaluador envía una lista con tres puntos. Primero, una prueba de que AWS cumple por sí mismo PCI DSS para la infraestructura que usa la empresa. Segundo, una prueba de que los datos de tarjetas almacenados están cifrados y de que la empresa controla las claves. Tercero, un registro de quién modificó el grupo de seguridad delante de la API de pagos el día 14 del mes pasado, y de cómo era el grupo antes y después. El gestor de cumplimiento reenvía la lista al equipo de nube con una nota: "Dígame qué servicio de AWS me da cada respuesta, y configúrelo para que el año que viene solo lleve una tarde".

## Lo que necesita saber
### Documentos de cumplimiento: AWS Artifact

**AWS Artifact** ofrece descargas bajo demanda de documentos de seguridad y cumplimiento de AWS, como certificaciones ISO, atestaciones de PCI DSS e informes SOC. Son informes de auditores independientes sobre los controles que AWS opera. Artifact también es el lugar donde revisa y acepta acuerdos con AWS para su cuenta u organización, por ejemplo un anexo de socio comercial para datos de salud. Se accede desde la consola y es gratuito.

Artifact demuestra lo que **AWS** es responsable de hacer. No demuestra que su propia configuración cumpla. Muestra su lado con sus propias evidencias, que es el modelo de responsabilidad compartida otra vez.

### Los programas de cumplimiento varían según el servicio

AWS participa en muchos programas de cumplimiento, y cada programa enumera los servicios incluidos en su alcance. Antes de poner datos regulados en un servicio, compruebe que el servicio aparece en la lista de ese programa. Un servicio que sirve para datos generales puede no estar todavía dentro del alcance de un marco específico en su Región.

### Cifrado en tránsito y en reposo

- **En tránsito**: los datos que se mueven entre clientes y los puntos de conexión de AWS usan TLS. También usa TLS entre sus propios componentes, por ejemplo desde la aplicación hasta la base de datos.
- **En reposo**: la mayoría de los servicios de almacenamiento y bases de datos de AWS pueden cifrar los datos en disco. Muchos ya lo hacen por defecto. Amazon S3, por ejemplo, cifra los objetos nuevos por defecto.

### AWS Key Management Service

**AWS KMS** le permite crear y controlar las claves que cifran y firman sus datos. Las claves están protegidas por módulos de seguridad de hardware y nunca salen de KMS en texto plano. Otros servicios, como Amazon S3, Amazon EBS y Amazon RDS, llaman a KMS para proteger sus claves de datos.

| Tipo de clave | Quién la administra | Uso típico |
|---|---|---|
| **Claves propiedad de AWS** | AWS, usadas en muchas cuentas | Cifrado por defecto cuando no necesita ver ni administrar la clave |
| **Claves administradas por AWS** | AWS, en su cuenta, para un solo servicio | Cifrado con una clave que puede ver en su cuenta y auditar |
| **Claves administradas por el cliente** | Usted | Su propia política de clave, ajustes de rotación y la opción de desactivar la clave |

Una **política de clave** decide quién puede usar y administrar cada clave. Para el evaluador, las claves administradas por el cliente demuestran que la empresa controla el acceso a las claves de los datos de tarjetas, y cada uso de una clave queda registrado en CloudTrail.

### Registrar actividad, configuración y evidencia

Varios servicios responden a preguntas de auditoría distintas. Apréndalos como un conjunto.

| Servicio | Responde a la pregunta | Ejemplo |
|---|---|---|
| **AWS CloudTrail** | ¿Quién hizo qué, cuándo, desde dónde? | La llamada `AuthorizeSecurityGroupIngress` del usuario dana a las 22:41 |
| **AWS Config** | ¿Cómo era este recurso a lo largo del tiempo y cumple mis reglas? | El grupo de seguridad antes y después, y una regla que marca el puerto 22 abierto a todo el mundo |
| **Amazon CloudWatch** | ¿Cómo rinde y debe avisarse a alguien? | Métricas, registros y alarmas de la API de pagos |
| **AWS Audit Manager** | ¿Cómo recojo evidencias y las asocio a un marco? | Evidencias de los controles de PCI DSS recogidas de forma continua |
| **AWS Security Hub** | ¿Dónde están mis hallazgos de seguridad y cómo me comparo con los estándares? | Una vista única de los hallazgos de varias cuentas |

### CloudTrail con más detalle

CloudTrail registra la actividad de la API en su cuenta: acciones de la consola, llamadas de la CLI y del SDK, y llamadas que hacen los servicios de AWS en su nombre. El **historial de eventos** de la consola muestra los últimos 90 días de eventos de gestión sin costo adicional. Para una retención más larga, crea un **trail** que entrega los archivos de registro a un bucket de S3, o usa CloudTrail Lake para consultar eventos.

### Config con más detalle

AWS Config registra la configuración de los recursos compatibles y mantiene un historial de los cambios. Las **reglas de Config** evalúan los recursos frente a los ajustes deseados, como "todos los volúmenes EBS cifrados" o "ningún grupo de seguridad permite SSH desde cualquier lugar", y marcan cada recurso como conforme o no conforme. Los **paquetes de conformidad (conformance packs)** agrupan reglas para un marco.

### Gobernanza a escala

Las empresas más grandes también usan **AWS Organizations** con políticas de control de servicios para bloquear acciones en todas las cuentas miembro, y **AWS Control Tower** para montar un entorno multicuenta gobernado con barreras de protección (guardrails). Estos temas vuelven en las lecciones de acceso y facturación.

## Cómo funciona en la práctica


```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress \
  --start-time 2026-11-14T00:00:00Z --end-time 2026-11-14T23:59:59Z \
  --region eu-west-1 --max-items 20 \
  --query 'Events[].{Time:EventTime,User:Username,Event:EventName,Resources:Resources}' \
  --output table

aws configservice get-resource-config-history \
  --resource-type AWS::EC2::SecurityGroup --resource-id sg-0123456789abcdef0 \
  --region eu-west-1 --max-items 20 \
  --query 'configurationItems[].{CapturedAt:configurationItemCaptureTime,Status:configurationItemStatus}' \
  --output table
```


El equipo de nube responde al evaluador punto por punto y automatiza el año siguiente.

### Encontrar el cambio en CloudTrail

Desde la CLI, el ingeniero busca el evento por nombre:

El resultado muestra el usuario, la hora, la IP de origen y los parámetros de la solicitud, que incluyen el puerto y el rango CIDR que se agregaron.

### Facilitar el año siguiente

1. Cree un **trail de organización** para que cada cuenta envíe sus registros de CloudTrail a un bucket de S3 protegido, con una retención larga.
2. Active **AWS Config** en cada cuenta y Región en uso, con un paquete de conformidad para el entorno de pagos.
3. Configure una evaluación de **AWS Audit Manager** con el marco PCI DSS para que las evidencias se recojan de forma continua.
4. Mantenga el paso de descarga de Artifact en el manual de auditoría, porque la atestación se renueva cada año.

:::predict Prevé antes de comprobar: se necesita el historial de configuración de un grupo de seguridad durante seis meses y evaluar cifrado de EBS. ¿Qué servicio cubre ambas necesidades?
**AWS Config** guarda historial de configuración y evalúa reglas. **AWS CloudTrail** registra llamadas a API y quién las realizó; úsalo para investigar al actor.
:::

:::warning Trampas de cumplimiento y auditoría
AWS Artifact proporciona informes y acuerdos. CloudTrail registra actividad; Config registra configuraciones y evalúa cumplimiento. El cifrado requiere controles y configuración.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-2.2
Asocia Artifact con documentos, KMS con claves, CloudTrail con actividad API, Config con configuración y cumplimiento, y Organizations con gobernanza.
:::

## Errores comunes

- **Usar CloudTrail para responder "cómo era"**. CloudTrail registra la llamada a la API. Config registra la configuración resultante y el estado de cumplimiento.
- **Pensar que Artifact demuestra su cumplimiento.** Cubre solo los controles de AWS. Sus propios controles necesitan sus propias evidencias.
- **Confiar en los 90 días del Historial de eventos.** Las auditorías suelen necesitar un año o más; cree un trail a S3.
- **Suponer que todos los servicios están dentro del alcance de todos los programas.** Revise la lista de servicios incluidos en el alcance del marco.
- **Tratar CloudWatch como el registro de auditoría.** CloudWatch es para métricas, registros y alarmas; CloudTrail es el registro de las acciones de la API.

## Enfoque del examen

- Saber que AWS Artifact ofrece informes de cumplimiento de AWS y acuerdos bajo demanda.
- Distinguir CloudTrail (quién hizo qué), Config (estado de los recursos y reglas) y CloudWatch (rendimiento y alarmas).
- Describir el cifrado en tránsito y en reposo, y el papel de AWS KMS en la administración de claves.
- Reconocer AWS Audit Manager para la recogida continua de evidencias asociadas a marcos.
- Entender que los requisitos de cumplimiento difieren según el servicio y según el programa.

## Resumen

- AWS Artifact ofrece descargas gratuitas de informes de auditoría de AWS y permite aceptar acuerdos.
- AWS KMS crea y controla las claves de cifrado; las políticas de clave controlan su uso.
- CloudTrail registra la actividad de la API; el Historial de eventos cubre 90 días, y los trails conservan los registros más tiempo.
- AWS Config registra el historial de configuración y lo compara con reglas.
- Audit Manager recoge evidencias para marcos; Security Hub reúne los hallazgos en una sola vista.
