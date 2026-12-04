---
id: clf-l-2.2
exam: clf-c02
lang: es
title: "Seguridad, gobernanza y cumplimiento: Artifact, cifrado, CloudTrail y Config"
summary: "Dónde encontrar los informes de cumplimiento de AWS, cómo se cifran los datos en tránsito y en reposo con AWS KMS, y qué servicios registran la actividad, la configuración y la evidencia de auditoría."
---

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

El equipo de nube responde al evaluador punto por punto y automatiza el año siguiente.

```text
Punto 1: evidencia de PCI DSS de AWS
  Consola: AWS Artifact > Informes > buscar "PCI"
  Descargar la atestación vigente y guardarla en la carpeta de auditoría

Punto 2: cifrado de los datos de tarjetas almacenados
  Bucket S3 card-vault: cifrado por defecto SSE-KMS, clave administrada por el cliente
  Base de datos RDS payments: almacenamiento cifrado con la misma familia de claves
  Política de la clave: solo el rol payments-app puede descifrar
  Evidencia: JSON de la política de clave, resultados de reglas de Config, eventos Decrypt de CloudTrail

Punto 3: cambio del grupo de seguridad el día 14
  CloudTrail: evento AuthorizeSecurityGroupIngress, usuario, IP de origen, hora
  Config: línea de tiempo de la configuración de sg-0a1b2c3d, antes y después
```

### Encontrar el cambio en CloudTrail

Desde la CLI, el ingeniero busca el evento por nombre:

```text
aws cloudtrail lookup-events --lookup-attributes AttributeKey=EventName,AttributeValue=AuthorizeSecurityGroupIngress --max-results 20
```

El resultado muestra el usuario, la hora, la IP de origen y los parámetros de la solicitud, que incluyen el puerto y el rango CIDR que se agregaron.

### Facilitar el año siguiente

1. Cree un **trail de organización** para que cada cuenta envíe sus registros de CloudTrail a un bucket de S3 protegido, con una retención larga.
2. Active **AWS Config** en cada cuenta y Región en uso, con un paquete de conformidad para el entorno de pagos.
3. Configure una evaluación de **AWS Audit Manager** con el marco PCI DSS para que las evidencias se recojan de forma continua.
4. Mantenga el paso de descarga de Artifact en el manual de auditoría, porque la atestación se renueva cada año.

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
