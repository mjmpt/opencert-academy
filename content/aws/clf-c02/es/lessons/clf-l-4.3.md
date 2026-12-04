---
id: clf-l-4.3
exam: clf-c02
lang: es
title: "Recursos técnicos y planes de AWS Support"
summary: "Los planes de soporte de AWS vigentes, Trusted Advisor y AWS Health, socios y AWS Marketplace, dónde encontrar documentación y respuestas de la comunidad, y cómo denunciar abusos."
---

## Escenario

Una cadena de tiendas ejecuta su sistema de pago en AWS. El mes pasado, un problema de base de datos a las 3 a. m. tuvo que esperar hasta la mañana, porque la empresa solo tenía el plan Basic y nadie de AWS podía atender un caso técnico. Las tiendas perdieron cuatro horas de pagos con tarjeta. El director de tecnología (CTO) ahora quiere ayuda técnica las 24 horas para producción, un contacto con nombre en AWS para revisiones de arquitectura antes de la temporada navideña, una forma de ver los incidentes del lado de AWS que afectan a los recursos de la empresa, y una lista de dónde deben mirar los ingenieros antes de abrir un caso. El responsable de la nube recibe el ticket.

## Lo que necesita saber
### Planes de AWS Support (oferta vigente)

| Plan | Características principales |
|---|---|
| **Basic** | Incluido en todas las cuentas. Ayuda con la cuenta y la facturación, aumentos de cuotas de servicio, documentación, documentos técnicos, AWS re:Post, comprobaciones básicas de Trusted Advisor, AWS Health Dashboard |
| **AWS Business Support+** | Soporte técnico 24x7 con ayuda basada en IA que conoce su entorno y acceso a ingenieros de AWS. Comprobaciones completas de Trusted Advisor |
| **AWS Enterprise Support** | Todo lo anterior más un **gestor técnico de cuentas (TAM)** designado, respuesta más rápida para casos críticos para el negocio, y AWS Security Incident Response incluido |
| **AWS Unified Operations** | El nivel más alto, para operaciones de misión crítica con el acompañamiento más cercano |

AWS ha anunciado que los planes anteriores **Developer**, **Business** y **Enterprise On-Ramp** terminan el 1 de enero de 2027. El material de estudio antiguo que enumera esos planes está desactualizado para los clientes nuevos.

### Elegir un plan

| Necesidad | Plan más bajo que encaja |
|---|---|
| Solo preguntas de facturación y aumentos de cuota | Basic |
| Casos técnicos 24x7 para producción | Business Support+ |
| Un TAM designado y revisiones proactivas | Enterprise Support |
| Operaciones de misión crítica con el acompañamiento más cercano | Unified Operations |

### AWS Trusted Advisor

**AWS Trusted Advisor** inspecciona su entorno de AWS y hace recomendaciones cuando hay oportunidades de ahorrar dinero, mejorar la disponibilidad y el rendimiento del sistema, o ayudar a cerrar brechas de seguridad. Las categorías incluyen optimización de costos, rendimiento, seguridad, tolerancia a fallos, límites de servicio (cuotas) y excelencia operativa. Basic incluye un conjunto básico de comprobaciones; Business Support+ y superiores obtienen todas las comprobaciones y pueden usarlas a través de la API de AWS Support.

### AWS Health

**AWS Health** ofrece visibilidad continua del estado de sus recursos y de los servicios de AWS que usa. El **AWS Health Dashboard** muestra los eventos que afectan a su cuenta, como una interrupción en una AZ, un mantenimiento programado o una acción requerida, y el estado general de los servicios. La **API de AWS Health** le permite automatizar respuestas, por ejemplo enviando eventos a Amazon EventBridge y de ahí a un canal de chat.

### Buscar respuestas antes de abrir un caso

| Recurso | Qué ofrece |
|---|---|
| **Documentación de AWS** y **documentos técnicos** | Referencia oficial de cada servicio, y guía de arquitectura |
| **AWS Prescriptive Guidance** | Estrategias, guías y patrones probados para migraciones y arquitecturas |
| **AWS Knowledge Center** | Respuestas a las preguntas de soporte más frecuentes |
| **AWS re:Post** | Preguntas y respuestas de la comunidad, con expertos de AWS participando |
| **Blogs de AWS** y **AWS Skill Builder** | Noticias, ejemplos y formación |

### Socios y Marketplace

- La **AWS Partner Network (APN)** incluye a los **integradores de sistemas**, socios de consultoría que diseñan, migran y operan cargas de trabajo, y a los **proveedores de software independientes (ISV)** que venden software que se ejecuta en AWS o se integra con él. Los socios reciben formación, certificación y otros beneficios.
- **AWS Marketplace** es un catálogo digital seleccionado de software, datos y servicios de terceros que puede encontrar, comprar, desplegar y administrar en AWS. Los cargos aparecen en su factura de AWS, y ofrece herramientas para la gestión de costos, la gobernanza y los derechos.
- **AWS Professional Services** y los **arquitectos de soluciones de AWS** son los expertos propios de AWS para proyectos más grandes y orientación de diseño.

### Denunciar abusos

Si los recursos de AWS se usan para abusos, como spam, escaneo de puertos, denegación de servicio o contenido ilegal, lo denuncia ante el **equipo de Confianza y Seguridad (Trust and Safety) de AWS**, tanto si los recursos son suyos como si pertenecen a otro cliente.

## Cómo funciona en la práctica

El responsable de la nube escribe la decisión sobre el soporte.

```text
Necesidad                                 Respuesta
Ayuda técnica 24x7 para el pago           AWS Business Support+ (mínimo)
Contacto con nombre para revisiones       AWS Enterprise Support (TAM)
Incidentes del lado de AWS en nuestros recursos  AWS Health Dashboard, eventos a EventBridge
Comprobaciones de costo, seguridad y límites     Trusted Advisor, comprobaciones completas con plan de pago
Decisión: Enterprise Support en la cuenta de producción
```

### Abrir un caso a las 3 a. m.

Con el nuevo plan, el ingeniero de guardia abre el **Support Center**, elige soporte técnico, el servicio (Amazon RDS) y la gravedad que corresponde al impacto en producción. El caso también puede abrirse desde la CLI:

```text
aws support create-case --subject "RDS checkout DB unreachable" --service-code amazon-rds --severity-code urgent --category-code connectivity --communication-body "Production checkout database not accepting connections since 03:05 UTC."
```

La API de AWS Support que usa este comando requiere un plan de soporte de pago.

### Enrutar los eventos de AWS Health

El equipo crea una regla de EventBridge que coincide con los eventos de AWS Health de RDS y EC2 y los envía a un tema de SNS para el canal de guardia. Cuando AWS programa un mantenimiento en un host de base de datos, el equipo lo ve con días de antelación en lugar de durante el incidente.

### La lista de primeras paradas de los ingenieros

Antes de abrir un caso, los ingenieros revisan el AWS Health Dashboard por si hay un evento del lado de AWS, después el Knowledge Center y la documentación de AWS para el mensaje de error, y después re:Post. La revisión de arquitectura navideña está reservada con el TAM, que además organiza una revisión de los hallazgos de Trusted Advisor.

## Errores comunes

- **Esperar casos técnicos en Basic.** Basic cubre la cuenta y la facturación; el soporte técnico necesita un plan de pago.
- **Esperar un TAM en Business Support+.** Un TAM designado viene con Enterprise Support y superiores.
- **Usar nombres de planes antiguos.** Developer, Business y Enterprise On-Ramp están terminando; aprenda la oferta vigente.
- **Confundir Trusted Advisor con AWS Health.** Trusted Advisor comprueba su configuración; AWS Health informa de los eventos de AWS que le afectan.
- **Denunciar abusos solo mediante un caso de soporte.** Las denuncias de abuso van al equipo de Trust and Safety de AWS.

## Enfoque del examen

- Comparar los planes de AWS Support vigentes y elegir el más bajo que cumpla una necesidad.
- Saber qué comprueba Trusted Advisor y qué planes obtienen el conjunto completo.
- Reconocer el AWS Health Dashboard y la API de AWS Health para eventos que afectan a sus recursos.
- Identificar la documentación, Prescriptive Guidance, Knowledge Center y re:Post como recursos de autoayuda.
- Explicar los papeles de la APN, los integradores de sistemas, los ISV, AWS Marketplace y el equipo de Trust and Safety.

## Resumen

- Planes vigentes: Basic, Business Support+, Enterprise Support y Unified Operations.
- Business Support+ añade ayuda técnica 24x7; Enterprise Support añade un TAM designado.
- Trusted Advisor recomienda cambios de costo, rendimiento, seguridad, tolerancia a fallos y límites.
- AWS Health muestra los eventos de AWS que afectan a su cuenta y puede alimentar automatizaciones.
- Socios, Marketplace, documentación, re:Post y el equipo de Trust and Safety completan los recursos disponibles.
