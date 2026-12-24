---
id: clf-l-4.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.3]
lang: es
title: "Recursos técnicos y planes de AWS Support: elija la ruta de escalado adecuada"
summary: "Relacione los niveles actuales de AWS Support con las necesidades de escalado técnico, distinga Trusted Advisor de AWS Health y encuentre la documentación, el socio, el mercado o el canal de abuso adecuado."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/awssupport/latest/user/aws-support-plans.html
    title: "AWS Support plans (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["AWS Business Support+", "AWS Enterprise Support", "AWS Unified Operations", "24x7 phone, web, and chat"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/support-plans-eos.html
    title: "Developer, Business, and Enterprise On-Ramp end of support (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["January 1, 2027", "throughout 2026", "AWS GovCloud (US) Region"]
  - url: https://docs.aws.amazon.com/awssupport/latest/user/trusted-advisor.html
    title: "AWS Trusted Advisor (AWS Support User Guide)"
    checked: 2026-12-24
    expect: ["save money", "Service Limits category", "all Trusted Advisor checks"]
  - url: https://docs.aws.amazon.com/health/latest/ug/what-is-aws-health.html
    title: "What is AWS Health? (AWS documentation)"
    checked: 2026-12-24
    expect: ["AWS Health Dashboard", "Amazon EventBridge", "AWS Health API"]
  - url: https://docs.aws.amazon.com/health/latest/ug/cloud-watch-events-integration.html
    title: "Configuring Amazon EventBridge for AWS Health (AWS documentation)"
    checked: 2026-12-24
    expect: ["specific AWS Health events", "when events change"]
  - url: https://docs.aws.amazon.com/marketplace/latest/buyerguide/what-is-marketplace.html
    title: "What is AWS Marketplace? (AWS documentation)"
    checked: 2026-12-24
    expect: ["third-party software"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["AWS Support plans", "AWS knowledge center", "AWS Trust and Safety team"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/support/describe-services.html
    title: "AWS CLI reference: describe-services"
    checked: 2026-12-24
    expect: ["--service-code-list", "SubscriptionRequiredException"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Caída del sistema de pago a las 03:00
La API de pago de un minorista regional deja de estar disponible durante una venta festiva. El ingeniero de guardia necesita asistencia técnica, un aviso de mantenimiento de AWS específico de la cuenta y evidencia sobre un posible riesgo de configuración. El responsable de operaciones pregunta además si el plan de soporte de la empresa ofrece un contacto designado de cuenta para revisiones de arquitectura. El equipo debe dirigir cada solicitud al servicio y nivel correctos en lugar de abrir un solo ticket vago para todos los problemas.
:::

## Elija un plan de soporte según el requisito

| Plan actual | Úselo cuando el ticket requiera | Límite de servicio que recordar |
|---|---|---|
| **Basic Support** | Ayuda de cuenta o facturación, aumentos de cuotas de servicio, documentación, foros y visibilidad básica de salud del servicio. | No incluye casos de soporte técnico con Cloud Support Engineers. Basic incluye un subconjunto seleccionado de comprobaciones de Trusted Advisor. |
| **AWS Business Support+** | Acceso 24x7 a Cloud Support Engineers por teléfono, web y chat, además de más de 500 comprobaciones de Trusted Advisor y la AWS Support API. | La guía actual de AWS indica menos de 30 minutos para la atención humana en casos críticos de sistema caído. Consulte la página actual del plan para verificar elegibilidad y categoría exacta. |
| **AWS Enterprise Support** | Un Technical Account Manager (TAM) designado, revisiones estratégicas y respuesta de hasta 15 minutos en casos críticos de producción. | El TAM designado y la participación proactiva más profunda son las capacidades distintivas de escalado. |
| **AWS Unified Operations** | Colaboración operativa más profunda para cargas críticas, con un TAM designado y un Domain Specialist Engineer, guía de arquitectura, gestión de eventos y manuales operativos. | Es el nivel de colaboración más alto, no solo otro nombre para un caso de soporte estándar. |

Los derechos y nombres de los planes de soporte han cambiado. Según la comprobación del **24 de diciembre de 2026**, AWS enumera Basic, AWS Business Support+, AWS Enterprise Support y AWS Unified Operations como la oferta actual de planes. Los clientes existentes en Developer Support y Business Support clásico pueden continuar con sus planes o actualizar antes del 1 de enero de 2027. Los clientes de Enterprise On-Ramp están siendo migrados a Enterprise Support durante la renovación del contrato o en lotes periódicos durante 2026, con aviso previo por correo electrónico. AWS recoge una excepción en GovCloud (US) donde los planes heredados Developer, Business y Enterprise On-Ramp siguen disponibles. No presente un nombre heredado como un plan seleccionable nuevo en una Región comercial habitual.

Las páginas publicadas describen objetivos de respuesta por gravedad del caso y plan. Son objetivos de contacto humano inicial, no la promesa de que un incidente quedará totalmente resuelto en ese tiempo. Un responsable que necesite un TAM designado debe elegir Enterprise Support o superior; pasar de Basic a Business Support+ habilita casos técnicos pero no asigna por sí solo un TAM. Para un corte de migración en vivo o un lanzamiento importante, confirme aparte cualquier requisito de planificación de eventos. Un plan de soporte no vuelve seguro un cambio automáticamente ni sustituye a una reversión probada.

## Dirija el incidente hacia una fuente precisa de evidencia

Durante la caída del sistema de pago, distinga primero los síntomas de la aplicación de los eventos del lado de AWS. Un ingeniero puede inspeccionar AWS Health Dashboard para ver cambios programados específicos de la cuenta y recursos afectados. Los eventos de AWS Health también pueden enrutarse con Amazon EventBridge, permitiendo al equipo de operaciones notificar a su canal de incidentes cuando llegan eventos coincidentes. El panel y la entrega de eventos por EventBridge están disponibles para todos los clientes de AWS. El acceso a la AWS Health API depende del plan y de la disponibilidad regional actual del plan. Un evento público de salud del servicio no demuestra que los recursos propios del minorista estén afectados; compruebe el alcance del evento y los recursos afectados antes de desviar tráfico.

AWS Trusted Advisor responde a otra pregunta: «¿Tiene nuestra configuración de AWS un problema o una oportunidad de optimización?». Sus recomendaciones abarcan optimización de costos, rendimiento, seguridad, tolerancia a fallos, límites de servicio y excelencia operativa. Basic Support incluye todas las comprobaciones de límites de servicio y comprobaciones seleccionadas de seguridad y tolerancia a fallos, con requisitos de actualización manual para algunas comprobaciones. Business Support+, Enterprise Support y Unified Operations proporcionan todas las comprobaciones de Trusted Advisor y acceso a la API. Trusted Advisor es un servicio de recomendaciones; no aplica automáticamente cada remediación ni es la fuente de eventos de una caída de AWS.

El equipo de incidentes puede seguir una secuencia sencilla de evidencia. Registre la cuenta afectada, la Región, los identificadores de recursos, la hora de primera observación, el mensaje de error y la ventana de cambios reciente. Consulte AWS Health para buscar eventos coincidentes específicos de la cuenta. Revise los paneles de servicio en busca de eventos públicos independientes. Después inspeccione la telemetría operativa confiable y cualquier hallazgo de Trusted Advisor si el problema puede proceder de la configuración. Si un aviso de AWS Health menciona una acción de mantenimiento en un recurso, registre la fecha recomendada y el propietario. Si un hallazgo de Trusted Advisor recomienda un cambio de red o de seguridad, valide la recomendación en el servicio correspondiente y en el proceso de cambios antes de aplicarla. No trate ninguno de los dos hallazgos como una instrucción para ejecutar un cambio no revisado en producción.

## Encuentre la ayuda adecuada para el trabajo

AWS Prescriptive Guidance ofrece patrones de migración, modernización y operación. AWS Knowledge Center contiene respuestas a errores frecuentes y preguntas sobre servicios. AWS re:Post es el sitio comunitario de preguntas y respuestas de AWS, donde participan tanto personal de AWS como miembros de la comunidad. La documentación y los documentos de buenas prácticas están disponibles incluso cuando un equipo no tiene un plan de soporte técnico de pago. El orden es práctico: busque la documentación exacta del servicio y el texto del error; revise un artículo pertinente del Knowledge Center; consulte Prescriptive Guidance cuando necesite un patrón más amplio; y luego use re:Post para debate comunitario. Para un problema en producción que requiera a un ingeniero de AWS, use un plan que admita casos de soporte técnico.

Para ayuda externa, la AWS Partner Network incluye socios de consultoría o servicios administrados y proveedores de software. Un Systems Integrator puede ayudar con descubrimiento, migración u operaciones administradas; un Independent Software Vendor suministra un producto que se ejecuta en AWS o se integra con él. AWS Marketplace es un catálogo donde los clientes pueden descubrir, comprar y desplegar software, datos y servicios de terceros. Un producto de Marketplace puede aparecer en la factura de AWS, pero los términos de soporte propios del proveedor pueden seguir aplicando. AWS Professional Services son servicios de consultoría de especialistas propios de AWS, no una oferta de terceros en Marketplace.

Denuncie cualquier presunto abuso originado en recursos de AWS al equipo de AWS Trust and Safety mediante su canal de notificación de abusos. Ejemplos son correo no solicitado, escaneo de puertos, contenido malicioso o actividad de denegación de servicio. Una duda de facturación o una caída normal de servicio pertenecen a otro canal. Conserve la dirección de origen observada, el intervalo de tiempo, el destino y los registros relevantes al informar de un abuso, y evite interactuar con el presunto actor. Un caso de soporte normal no debe usarse como sustituto de un informe a Trust and Safety.

Para un proceso de escalado basado en CLI, recupere primero los códigos actuales de servicio y categoría. La siguiente lectura requiere derecho de acceso a la Support API. Verifique el servicio afectado y seleccione los códigos aplicables de categoría y gravedad antes de abrir un caso.

```bash
aws support describe-services \
  --region us-east-1 \
  --query 'services[].{Name:name,Code:code,Categories:categories[].code}' \
  --output json
```

## Aplique la ruta de escalado al caso de pago

Suponga que el minorista confirma que su propio punto de conexión RDS es inaccesible mientras fallan las comprobaciones de estado de las tareas de la aplicación. El ingeniero de guardia registra el identificador de la base de datos, la Región, la hora de inicio, el error de la aplicación, la última solicitud correcta conocida y el despliegue reciente. Si AWS Health Dashboard muestra un recurso RDS afectado o un cambio programado, vincula ese evento en el registro del incidente. Si no aparece ningún evento coincidente, esa ausencia no demuestra que la configuración de la aplicación sea correcta; continúe las comprobaciones normales de salud y red. El equipo solo puede abrir un caso técnico cuando el plan contratado incluye casos técnicos. El resumen del caso debe indicar el impacto en el negocio y la evidencia observada, no solo «base de datos caída».

Si el equipo solicita acceso 24x7 a ingenieros, Business Support+ es la capacidad de plan actual correspondiente. Si el requisito incluye un contacto técnico de cuenta designado para revisiones anuales de arquitectura, Enterprise Support es el nivel más bajo que cubre claramente la necesidad declarada. Unified Operations puede evaluarse cuando una carga crítica requiere una relación operativa continua más profunda, ingenieros especializados, gestión de eventos y manuales operativos preparados. El comprador debe comparar el costo y el alcance publicados con la colaboración requerida en lugar de elegir un nivel solo por su nombre. Ningún plan de soporte elimina la necesidad de mantener la propiedad del incidente, probar la recuperación y seguir los controles de cambio de la organización.

:::predict Un responsable pide dos controles: una alerta cuando AWS programe un cambio que afecte a un recurso RDS y un escaneo recurrente para detectar almacenamiento sin cifrar u otras recomendaciones de configuración. ¿Qué servicios encajan y qué hecho del plan importa si el equipo quiere abrir un caso técnico?
Use AWS Health, integrado opcionalmente con Amazon EventBridge, para eventos del lado de AWS que afecten a la cuenta o a los recursos. Use AWS Trusted Advisor para recomendaciones de configuración. Basic Support no ofrece casos técnicos con Cloud Support Engineers; un plan de soporte técnico de pago actual como AWS Business Support+ sí lo hace. Un TAM designado es una capacidad de Enterprise Support.
:::

:::warning No confunda un evento, un hallazgo y una respuesta de ingeniero
AWS Health informa sobre eventos de AWS y recursos afectados. Trusted Advisor analiza la configuración frente a comprobaciones y recomendaciones. Un caso de soporte ofrece a un cliente autorizado un canal hacia el personal técnico de AWS. Son funciones distintas. Confirme que un evento realmente nombra a la cuenta o al recurso, valide un hallazgo con evidencia de configuración actual y fije la gravedad del caso según el impacto documentado en lugar de elegir «urgente» para saltarse el proceso.
:::

:::exam-lens Objetivo clf-4.3 del CLF-C02: identificar recursos técnicos y opciones de soporte
Basic gestiona ayuda de cuenta y facturación y aumentos de cuotas. Business Support+ ofrece casos técnicos 24x7 y todas las comprobaciones de Trusted Advisor. Enterprise Support añade un TAM designado y una respuesta más rápida en casos críticos de producción. Unified Operations añade orientación operativa más profunda. Trusted Advisor revisa la configuración, mientras que AWS Health informa de eventos de servicio y de cuenta. AWS Prescriptive Guidance, Knowledge Center y re:Post sirven a distintos fines de autoayuda. AWS Marketplace es para productos de terceros y AWS Trust and Safety recibe denuncias de abuso.
:::
