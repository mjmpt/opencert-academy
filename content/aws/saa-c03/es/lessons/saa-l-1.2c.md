---
id: saa-l-1.2c
exam: saa-c03
lang: es
title: "Servicios de detección de amenazas y gobierno: GuardDuty, Macie, Inspector, Security Hub, Config y CloudTrail"
summary: "Elija los servicios de seguridad de AWS que detectan amenazas, localizan datos sensibles, analizan vulnerabilidades y registran la actividad."
---

## Escenario

Una empresa de logística recibe una alerta de un cliente: una instancia EC2 de su cuenta está contactando con un conocido pool de minería de criptomonedas. Nadie lo notó durante una semana. El responsable de seguridad descubre además que un bucket de S3 guarda hojas de cálculo de clientes con números de identidad nacionales, que varias AMI ejecutan paquetes vulnerables y que nadie puede saber qué persona eliminó un grupo de seguridad el mes pasado. El equipo tiene presupuesto para servicios gestionados, no para construir una canalización de detección propia.

## Lo que necesita saber
El examen describe muchos servicios de seguridad por su caso de uso. Una forma fiable de distinguirlos es preguntarse qué pregunta responde cada uno.

| Pregunta | Servicio |
|---|---|
| ¿Alguien está atacando o usando mal mi cuenta o mis cargas de trabajo ahora mismo? | Amazon GuardDuty |
| ¿Dónde se almacenan datos sensibles en S3? | Amazon Macie |
| ¿Son vulnerables mis instancias, imágenes de contenedor o funciones Lambda? | Amazon Inspector |
| ¿Cuál es la postura de seguridad combinada entre cuentas y servicios? | AWS Security Hub |
| ¿Quién llamó a qué API, desde dónde y cuándo? | AWS CloudTrail |
| ¿Cuál es la configuración de mis recursos y se ha desviado de las reglas? | AWS Config |
| ¿Qué causó un hallazgo y hasta dónde se extendió? | Amazon Detective |

### Amazon GuardDuty

GuardDuty es un servicio gestionado de detección de amenazas. Analiza los eventos de gestión y de datos de CloudTrail, los registros de flujo de VPC, los registros de consultas DNS y, con planes de protección opcionales, los eventos de datos de S3, los registros de auditoría de EKS y la actividad en tiempo de ejecución, la actividad de inicio de sesión de RDS, la actividad de red de Lambda y el malware en volúmenes EBS u objetos de S3. Usa fuentes de inteligencia de amenazas y aprendizaje automático, y genera hallazgos con gravedad. No instala agentes para las fuentes de datos básicas ni tiene que activar los registros usted mismo. En una organización, una cuenta de administrador delegado puede activar GuardDuty para todas las cuentas miembro. Los hallazgos pueden activar reglas de EventBridge que invocan Lambda o Systems Manager para aislar una instancia.

### Amazon Macie

Macie descubre y protege los datos sensibles en Amazon S3. Inventaría los buckets, marca los públicos o sin cifrar, y ejecuta trabajos de descubrimiento que usan identificadores de datos administrados (por ejemplo, números de tarjeta de crédito y de identidad nacional) e identificadores personalizados. Los resultados son hallazgos que van a Security Hub y a EventBridge. Use Macie cuando el requisito sea "encontrar información personal identificable en S3".

### Amazon Inspector

Inspector analiza vulnerabilidades de software y exposiciones de red no previstas en instancias de Amazon EC2, imágenes de contenedor en Amazon ECR y funciones de AWS Lambda. Se ejecuta de forma continua y vuelve a analizar cuando se publica una nueva vulnerabilidad o cambia la carga de trabajo. Los hallazgos incluyen una puntuación de riesgo basada en la explotabilidad y la exposición. El análisis de EC2 usa el agente de Systems Manager, o un método sin agente para las instancias que no lo tienen.

### AWS Security Hub

Security Hub recopila hallazgos de GuardDuty, Inspector, Macie, Firewall Manager, IAM Access Analyzer y productos de socios, los normaliza en un formato estándar y ejecuta comprobaciones automáticas frente a estándares como las AWS Foundational Security Best Practices y el CIS AWS Foundations Benchmark. Ofrece una puntuación y un único lugar donde ver las tendencias entre cuentas y Regiones.

### AWS CloudTrail

CloudTrail registra las llamadas a la API y las acciones de la consola como eventos. Los **eventos de gestión** (plano de control, por ejemplo `CreateBucket`) se registran por defecto en el historial de eventos de 90 días. Los **eventos de datos** (por ejemplo, `GetObject` de S3 e `Invoke` de Lambda) tienen coste adicional y deben activarse. Un **trail** entrega los eventos a S3, opcionalmente a CloudWatch Logs, y puede cubrir todas las Regiones y toda la organización. Active la validación de los archivos de registro para detectar manipulaciones, cifre con KMS y envíe los registros a una cuenta separada de archivo de registros con acceso restringido. CloudTrail Lake ofrece consultas SQL sobre los eventos.

### AWS Config

Config registra los cambios de configuración de los recursos compatibles y mantiene un historial. Las **reglas de Config** evalúan los recursos frente a los ajustes deseados (por ejemplo, "los buckets de S3 deben tener el cifrado activado" o "los grupos de seguridad no deben permitir 0.0.0.0/0 en el puerto 22"). Las **acciones de remediación** usan documentos de automatización de Systems Manager para corregir los incumplimientos. Los **conformance packs** agrupan reglas. Los agregadores reúnen datos de muchas cuentas.

### Otros servicios de la misma familia

- **Amazon Detective** construye un grafo a partir de CloudTrail, los registros de flujo de VPC y los hallazgos de GuardDuty para investigar la causa raíz.
- **IAM Access Analyzer** detecta los recursos compartidos fuera de su zona de confianza y los accesos no utilizados.
- **Patch Manager de AWS Systems Manager** aplica los parches. Inspector encuentra la vulnerabilidad y Patch Manager la corrige.
- **Amazon Security Lake** centraliza los datos de seguridad en un formato estándar (OCSF) dentro de su cuenta.

## Cómo funciona en la práctica

Plan de respuesta al incidente de minería, construido con servicios gestionados:

1. Active GuardDuty en todas las cuentas y Regiones con el administrador delegado de la organización. Hallazgos como `CryptoCurrency:EC2/BitcoinTool.B!DNS` aparecen en la consola.
2. Cree una regla de EventBridge que coincida con los hallazgos de GuardDuty de alta gravedad.
3. Asigne como destino una función Lambda (o un automatismo de SSM) que cambie el grupo de seguridad de la instancia por un grupo de aislamiento, cree instantáneas de los volúmenes y etiquete la instancia.
4. Active Macie en el bucket con las hojas de cálculo y ejecute un trabajo de descubrimiento. Corrija el bucket con cifrado y una política más restrictiva.
5. Active Inspector para EC2 y ECR. Use los hallazgos para priorizar los parches y construya una nueva AMI de referencia.
6. Revise el historial de eventos de CloudTrail buscando `DeleteSecurityGroup` y lea `userIdentity` para saber quién lo hizo.
7. Use Config para ver cómo era el grupo de seguridad antes del cambio y añada una regla que avise cuando SSH esté abierto.

Un patrón de evento de EventBridge para los hallazgos de GuardDuty con gravedad 7 o superior:

```json
{
  "source": ["aws.guardduty"],
  "detail-type": ["GuardDuty Finding"],
  "detail": { "severity": [{ "numeric": [">=", 7] }] }
}
```

Consulte un evento desde la CLI:

```bash
aws cloudtrail lookup-events \
  --lookup-attributes AttributeKey=EventName,AttributeValue=DeleteSecurityGroup \
  --max-results 5
```

## Errores comunes

- **Usar GuardDuty para encontrar datos sensibles.** Eso es Macie. GuardDuty encuentra amenazas.
- **Esperar que CloudTrail genere alertas.** Registra. Combínelo con filtros de métricas de CloudWatch, EventBridge o GuardDuty.
- **Dejar desactivados los eventos de datos.** Los eventos de gestión no muestran quién leyó un objeto de S3.
- **Guardar los trails en la misma cuenta a la que pueden llegar los atacantes.** Envía los registros a una cuenta de archivo bloqueada.
- **Confundir Config con CloudTrail.** CloudTrail indica quién hizo qué. Config indica cómo es el recurso y si cumple las reglas.
- **Activar los servicios en una sola Región.** Las amenazas aparecen también en las Regiones que no usa.

## Enfoque del examen

- Asocie un requisito con GuardDuty, Macie, Inspector, Security Hub, Detective, Config o CloudTrail.
- Diseñe la remediación automática con EventBridge, Lambda y Systems Manager.
- Centralice los registros y los hallazgos entre cuentas con funciones a nivel de organización.
- Proteja los registros de auditoría con validación, cifrado KMS y una cuenta separada.
- Elija reglas de Config para la desviación de cumplimiento y CloudTrail para la auditoría de API.

## Resumen

- GuardDuty detecta amenazas a partir de registros y fuentes de inteligencia, Macie encuentra datos sensibles en S3 e Inspector encuentra vulnerabilidades.
- Security Hub agrega los hallazgos y comprueba los estándares. Detective ayuda en la investigación.
- CloudTrail registra la actividad de la API. Los eventos de gestión están activos por defecto en el historial de eventos, los eventos de datos son opcionales.
- Config sigue el estado de los recursos y evalúa reglas, con remediación opcional.
- EventBridge conecta los hallazgos con la respuesta automática.
- Active los servicios en todas las cuentas y Regiones a través de la organización.
