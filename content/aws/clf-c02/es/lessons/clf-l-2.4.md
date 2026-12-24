---
id: clf-l-2.4
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-2.4]
lang: es
title: "Servicios de seguridad: Shield, WAF, GuardDuty, Inspector, Security Hub y dónde buscar ayuda"
summary: "Qué servicio de AWS bloquea los ataques, cuál detecta amenazas, cuál encuentra vulnerabilidades o datos sensibles, cómo encajan los controles de red y dónde están los consejos y los productos de seguridad."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/shield-chapter.html
    title: "AWS Shield (AWS documentation)"
    checked: 2026-11-24
    expect: ["DDoS"]
  - url: https://docs.aws.amazon.com/waf/latest/developerguide/waf-chapter.html
    title: "AWS WAF (AWS documentation)"
    checked: 2026-11-24
    expect: ["web application firewall"]
  - url: https://docs.aws.amazon.com/guardduty/latest/ug/what-is-guardduty.html
    title: "What is Amazon GuardDuty? (AWS documentation)"
    checked: 2026-11-24
    expect: ["threat detection"]
  - url: https://docs.aws.amazon.com/inspector/latest/user/what-is-inspector.html
    title: "What is Amazon Inspector? (AWS documentation)"
    checked: 2026-11-24
    expect: ["vulnerability", "Amazon EC2 instances", "container images in Amazon ECR", "Lambda functions"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-is-securityhub.html
    title: "What is AWS Security Hub? (AWS documentation)"
    checked: 2026-11-24
    expect: ["security posture"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-11-24
    expect: ["close security gaps"]
  - url: https://docs.aws.amazon.com/securityhub/latest/userguide/what-are-securityhub-services.html
    title: "What are Security Hub and Security Hub CSPM?"
    checked: 2026-12-24
    expect: ["Security Hub CSPM", "Security Hub", "GuardDuty", "Inspector"]
  - url: https://docs.aws.amazon.com/macie/latest/user/what-is-macie.html
    title: "What is Amazon Macie?"
    checked: 2026-12-24
    expect: ["sensitive data", "Amazon S3"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Plan de respuesta ante una semana de incidentes
Una empresa recibe tráfico DDoS, intentos web, alertas de claves comprometidas y vulnerabilidades de software. La responsable debe asignar protección, detección y análisis a servicios AWS adecuados.
:::

## Escenario

Una venta de entradas en línea tiene una mala semana. El martes una avalancha de tráfico golpea el sitio durante una gran venta de un concierto. El miércoles sus registros muestran llamadas a la API desde un rango de IP conocido por sus ataques, usando una clave de acceso que solo debería usarse desde la oficina. El jueves un escaneo informa de una biblioteca desactualizada con una vulnerabilidad conocida en dos instancias EC2. El viernes el CISO pide al responsable de operaciones un plan: qué servicio de AWS atiende cada problema, cómo ve el equipo todos los hallazgos en un solo lugar, y dónde buscar ayuda la próxima vez.

## Lo que necesita saber
### Proteger, detectar, encontrar, responder

Los servicios de seguridad de AWS se agrupan en pocas categorías. Aprender primero la categoría hace más fácil reconocer la respuesta correcta.

| Grupo | Pregunta | Servicios |
|---|---|---|
| **Proteger** | ¿Cómo bloqueamos los ataques antes de que lleguen a la aplicación? | AWS Shield, AWS WAF, AWS Firewall Manager, grupos de seguridad, ACL de red |
| **Detectar** | ¿Está pasando algo sospechoso ahora mismo? | Amazon GuardDuty |
| **Encontrar debilidades** | ¿Qué en nuestro entorno es vulnerable o está expuesto? | Amazon Inspector, Amazon Macie, AWS Trusted Advisor |
| **Agregar** | ¿Dónde vemos todo junto? | AWS Security Hub |
| **Investigar** | ¿Qué causó este hallazgo? | Amazon Detective |

### AWS Shield

**AWS Shield** protege contra ataques de denegación de servicio distribuida (DDoS). **Shield Standard** es automático e incluido sin costo adicional para todos los clientes de AWS. Defiende contra los ataques más comunes de la capa de red y de transporte en servicios como Amazon CloudFront y Amazon Route 53. **Shield Advanced** es un servicio de pago que añade más detección y mitigación, visibilidad de los ataques, acceso al equipo de respuesta de AWS Shield y protección de costos frente a los cargos por escalado causados por un ataque.

### AWS WAF

**AWS WAF** es un cortafuegos de aplicaciones web. Escribe reglas, o usa grupos de reglas administrados, que inspeccionan las solicitudes HTTP y HTTPS y las permiten, bloquean o cuentan. Las reglas pueden detener ataques comunes como la inyección SQL y el cross-site scripting, limitar la tasa de solicitudes, bloquear bots dañinos o filtrar por país. WAF se ejecuta sobre recursos como distribuciones de Amazon CloudFront, Application Load Balancers y APIs de Amazon API Gateway. Shield detiene las avalanchas; WAF filtra las solicitudes según su contenido.

### Amazon GuardDuty

**Amazon GuardDuty** es un servicio de detección de amenazas. Analiza fuentes de datos como eventos de AWS CloudTrail, registros de flujo de VPC y registros DNS, y usa inteligencia de amenazas y aprendizaje automático para generar hallazgos. Ejemplos son llamadas a la API desde una dirección IP maliciosa conocida, una instancia que se comunica con un grupo de minería de criptomonedas, o credenciales usadas desde una ubicación inusual. Lo activa por Región sin agentes que instalar para las fuentes de datos principales.

### Amazon Inspector

**Amazon Inspector** es un servicio automatizado de gestión de vulnerabilidades. Escanea instancias de Amazon EC2, imágenes de contenedores en Amazon ECR y funciones de AWS Lambda en busca de vulnerabilidades de software conocidas y exposición de red no prevista, y puntúa cada hallazgo. Vuelve a escanear cuando se publican nuevas vulnerabilidades.

### Amazon Macie y Amazon Detective

- **Amazon Macie** descubre datos sensibles, como información personal, en Amazon S3 e informa de los buckets que son públicos o no están cifrados.
- **Amazon Detective** ayuda a investigar la causa raíz de un hallazgo construyendo un grafo de actividad relacionada.

### AWS Security Hub

**AWS Security Hub** ofrece una vista de su postura de seguridad en varias cuentas. Reúne los hallazgos de GuardDuty, Inspector, Macie y herramientas de socios en un solo lugar, y ejecuta comprobaciones automáticas frente a estándares de seguridad y buenas prácticas. Ahí es donde el responsable de operaciones ve juntos los cuatro días de la mala semana.

### Controles a nivel de red

- Los **grupos de seguridad** son cortafuegos con estado sobre instancias e interfaces de red, con reglas solo de permiso.
- Las **ACL de red** son reglas sin estado sobre subredes, con reglas de permiso y de denegación.
- **AWS Firewall Manager** aplica reglas de WAF, protecciones de Shield Advanced y políticas de grupos de seguridad en muchas cuentas de una organización.

### Dónde encontrar ayuda de seguridad

- **AWS Trusted Advisor** revisa su entorno y recomienda cambios para ahorrar dinero, mejorar la disponibilidad y el rendimiento, o ayudar a cerrar brechas de seguridad, como puertos abiertos o un usuario raíz sin MFA. Todas las comprobaciones requieren Business Support+ o superior; el plan básico obtiene un conjunto básico.
- **AWS Marketplace** enumera productos de seguridad de terceros, como cortafuegos y protección de endpoints, que puede comprar e implantar en AWS.
- La **documentación de AWS**, el **AWS Knowledge Center**, el **AWS Security Center** y el **AWS Security Blog** ofrecen guías oficiales y ejemplos.

## Cómo funciona en la práctica


```oca-walkthrough
{
  "id": "clf-l-2-4-security-pipeline",
  "mode": "flow",
  "platform": "AWS Layered Security Architecture",
  "title": "Asignar DDoS, ataques web, amenazas activas y CVE a los servicios de seguridad AWS adecuados",
  "caption": "Shield absorbe ataques DDoS, WAF filtra tráfico HTTP malicioso, GuardDuty detecta amenazas activas mediante registros, Inspector analiza vulnerabilidades de software y Security Hub agrega los hallazgos.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    {
      "id": "sh",
      "role": "Defensa DDoS",
      "label": "AWS Shield"
    },
    {
      "id": "waf",
      "role": "Filtro HTTP de capa 7",
      "label": "AWS WAF"
    },
    {
      "id": "gd",
      "role": "Detección de amenazas",
      "label": "Amazon GuardDuty"
    },
    {
      "id": "insp",
      "role": "Análisis de CVE",
      "label": "Amazon Inspector"
    },
    {
      "id": "hub",
      "role": "Vista unificada",
      "label": "AWS Security Hub"
    }
  ],
  "edges": [
    {
      "from": "sh",
      "to": "waf",
      "label": "tráfico limpio L3/L4"
    },
    {
      "from": "waf",
      "to": "gd",
      "label": "registros de ejecución"
    },
    {
      "from": "gd",
      "to": "hub",
      "label": "hallazgos de amenazas"
    },
    {
      "from": "insp",
      "to": "hub",
      "label": "hallazgos de CVE"
    }
  ],
  "steps": [
    {
      "label": "1. Absorbe ataques volumétricos DDoS en el borde (AWS Shield)",
      "note": "Shield Standard es automático y gratuito para todas las cuentas AWS (protección L3/L4 en CloudFront y Route 53). Shield Advanced, de pago, añade mitigación mejorada, acceso al Shield Response Team (SRT) y protección frente a costos de escalado por DDoS.",
      "activeNodes": [
        "sh"
      ],
      "states": {
        "sh": "DDoS mitigado"
      },
      "badge": "Shield detiene inundaciones; WAF inspecciona cargas HTTP"
    },
    {
      "label": "2. Filtra solicitudes HTTP maliciosas y bots (AWS WAF)",
      "note": "Asociado a CloudFront, Application Load Balancers o API Gateway, AWS WAF bloquea inyección SQL, XSS, bots maliciosos, tráfico geobloqueado e IP de scraping de alta frecuencia.",
      "activeNodes": [
        "sh",
        "waf"
      ],
      "activeEdge": "sh->waf",
      "states": {
        "waf": "Reglas de SQLi y tasa"
      },
      "badge": "Usa AWS Firewall Manager para aplicar reglas WAF/Shield en toda la organización"
    },
    {
      "label": "3. Detecta compromisos activos a partir de registros (Amazon GuardDuty)",
      "note": "GuardDuty analiza CloudTrail, VPC Flow Logs y registros DNS con inteligencia de amenazas y ML, sin agentes, para detectar claves comprometidas, minería de criptomonedas o IP maliciosas.",
      "activeNodes": [
        "gd"
      ],
      "states": {
        "gd": "Clave robada detectada"
      },
      "badge": "Servicio regional: habilita GuardDuty en cada Región activa"
    },
    {
      "label": "4. Analiza EC2, imágenes ECR y Lambda para detectar CVE (Amazon Inspector)",
      "note": "Inspector analiza continuamente instancias EC2, imágenes de contenedor ECR y funciones Lambda para buscar vulnerabilidades conocidas y exposición de red involuntaria. Vuelve a analizar cuando se publican nuevos CVE.",
      "activeNodes": [
        "insp"
      ],
      "states": {
        "insp": "CVE en biblioteca desactualizada"
      },
      "badge": "¿Necesitas detectar información personal sensible en S3? Combínalo con Amazon Macie"
    },
    {
      "label": "5. Agrega hallazgos y puntuaciones de postura (AWS Security Hub)",
      "note": "Security Hub reúne hallazgos de GuardDuty, Inspector, Macie y herramientas de socios en un panel entre cuentas, evaluado frente a estándares de seguridad. Amazon Detective ayuda a investigar la causa raíz.",
      "activeNodes": [
        "gd",
        "insp",
        "hub"
      ],
      "activeEdge": "insp->hub",
      "states": {
        "hub": "Vista unificada de postura"
      },
      "badge": "Convierte alertas dispersas en una cola priorizada de acciones"
    }
  ]
}
```



El responsable de operaciones escribe el plan como una sola tabla de problemas y controles, y después los pasos de configuración.

### Activar la detección

Desde la CLI, el equipo activa GuardDuty en la Región principal:
Esta operación crea y habilita un detector regional, por lo que corresponde solo a una cuenta de entrenamiento aprobada y a una ventana autorizada.

```bash
aws guardduty create-detector --enable --region eu-west-1
```

Los hallazgos aparecen en la consola de GuardDuty con una gravedad, el recurso afectado y una acción recomendada. Security Hub los muestra después junto con los hallazgos de Inspector.

### Una regla de tasa en AWS WAF

El equipo añade una regla basada en la tasa a la ACL web de la distribución de CloudFront: bloquear cualquier dirección IP única que envíe más de un número determinado de solicitudes en una ventana de cinco minutos. Los fans legítimos están repartidos entre muchas direcciones, así que pasan, mientras que una única fuente ruidosa queda bloqueada.

### Responder al hallazgo de GuardDuty

La clave de acceso del hallazgo se desactiva de inmediato, y se revisa CloudTrail para cada llamada hecha con ella. El script que usaba la clave pasa a un rol de IAM, así que no queda ninguna clave de largo plazo que robar.

:::predict Prevé antes de comprobar: ¿qué servicios detectan CVE en EC2 e imágenes ECR y datos personales sensibles expuestos en S3?
Usa **Amazon Inspector** para vulnerabilidades de software en EC2, ECR y Lambda, y **Amazon Macie** para descubrir información personal sensible en S3.
:::

:::warning Confusiones entre servicios de seguridad AWS
Shield ayuda a mitigar DDoS; WAF filtra solicitudes web. GuardDuty detecta amenazas. Inspector busca vulnerabilidades; Macie descubre datos sensibles; Security Hub agrega hallazgos.
:::

:::exam-lens Puntos de verificación del CLF-C02 para clf-2.4
Asocia Shield y WAF con protección, GuardDuty con detección, Inspector con CVE, Macie con datos sensibles y Security Hub con agregación.
:::

## Errores comunes

- **Elegir WAF para un DDoS volumétrico.** Shield maneja el DDoS; WAF filtra las solicitudes por contenido y tasa. Trabajan juntos.
- **Confundir GuardDuty con Inspector.** GuardDuty detecta amenazas activas a partir de registros. Inspector encuentra vulnerabilidades de software y exposición.
- **Pensar que Shield Standard tiene costo adicional.** Es automático e incluido para todos los clientes. Shield Advanced es el nivel de pago.
- **Usar Macie para vulnerabilidades.** Macie encuentra datos sensibles en S3; Inspector encuentra vulnerabilidades.
- **Activar un servicio en una sola Región.** GuardDuty y Security Hub son regionales; actívelos donde ejecute sus cargas de trabajo.

## Enfoque del examen

- Relacionar una amenaza con el servicio correcto: DDoS con Shield, filtrado de solicitudes con WAF, detección de amenazas con GuardDuty, vulnerabilidades con Inspector.
- Conocer la diferencia entre Shield Standard y Shield Advanced.
- Reconocer Security Hub como la vista central de hallazgos y comprobaciones de postura.
- Identificar dónde encontrar información de seguridad: Trusted Advisor, Knowledge Center, Security Center, documentación, Marketplace.
- Ubicar los grupos de seguridad y las ACL de red como controles a nivel de red.

## Resumen

- Shield protege contra DDoS; Standard es gratuito y automático, Advanced añade ayuda de respuesta y protección de costos.
- WAF filtra solicitudes web con reglas sobre CloudFront, balanceadores de carga y API Gateway.
- GuardDuty detecta amenazas a partir de registros; Inspector encuentra vulnerabilidades; Macie encuentra datos sensibles.
- Security Hub reúne los hallazgos y compara la postura con los estándares.
- Trusted Advisor, la documentación de AWS y Marketplace son los lugares principales para ayuda y productos de seguridad.
