---
id: clf-l-4.1
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.1]
lang: es
title: "Precios de cómputo en AWS: compromisos, interrupción, capacidad y licencias"
summary: "Elija un modelo de compra según la estabilidad de la carga de trabajo, la tolerancia a interrupciones, las necesidades de capacidad y los requisitos de licencias, y luego valide el compromiso con el uso real."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/instance-purchasing-options.html
    title: "Amazon EC2 billing and purchasing options (AWS documentation)"
    checked: 2026-12-24
    expect: ["On-Demand Instances", "Spot Instances", "Dedicated Hosts", "Reserved Instances", "Savings Plans", "Capacity Reservations"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
    title: "What are Savings Plans? (AWS documentation)"
    checked: 2026-12-24
    expect: ["one or three year period", "All upfront", "Partial upfront", "No upfront"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/concepts-reserved-instances-application.html
    title: "How billing works with Reserved Instances (AWS documentation)"
    checked: 2026-12-24
    expect: ["pay for the entire term", "upfront, partially upfront, or monthly"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["capacity reservations", "pricing models"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "EC2 Spot Instance interruption notices (AWS documentation)"
    checked: 2026-12-24
    expect: ["two-minute warning", "hibernation"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Renovación de cómputo para analítica de vídeo
Una pequeña empresa de analítica de vídeo tiene cuatro costos de cómputo que revisar antes de renovar su presupuesto anual en la nube. Su API de clientes funciona todo el día, la cola nocturna de codificación puede pausarse y reanudarse desde puntos de control, una licencia de base de datos está vinculada a zócalos físicos y una demostración para un cliente está programada en una zona de disponibilidad específica. Finanzas busca una factura menor, pero el responsable de plataforma debe demostrar que la API sigue disponible y que el trabajo por lotes tolera interrupciones. La decisión parte de la evidencia de la carga de trabajo, no del mayor descuento anunciado.
:::

## Asocie las opciones de compra a la evidencia de la carga de trabajo

| Opción | Compromiso y principio de facturación | Buen encaje | Evidencia que recopilar antes de elegir |
|---|---|---|---|
| **On-Demand Instances** | Sin compromiso a largo plazo. Paga por el cómputo utilizado según las reglas de facturación del servicio. | Cargas nuevas, pruebas cortas y picos variables. | Una línea base corta es desconocida o cambia demasiado para respaldar un compromiso. |
| **Compute Savings Plans** | Compromiso de gasto horario constante durante uno o tres años. | Una línea base estable de cómputo que puede moverse entre EC2, AWS Fargate y AWS Lambda. | Recomendaciones de Cost Explorer y una línea base horaria conservadora entre los servicios probables. |
| **EC2 Instance Savings Plans** | Compromiso de importe horario para una familia de instancias EC2 en una Región durante uno o tres años. | Una familia EC2 y una Región predecibles con cierta flexibilidad en tamaño, sistema operativo o tenencia. | Familia y Región estables, con uso medido por encima del compromiso horario propuesto. |
| **Reserved Instances** | Compromiso con una configuración coincidente durante uno o tres años a cambio de un descuento de facturación. | Una configuración EC2 conocida o servicios compatibles de base de datos y caché que ofrezcan reservas. | Atributos coincidentes, plazo, opción de pago y uso esperado durante todo el plazo. |
| **Spot Instances** | Usa capacidad EC2 sobrante con descuento variable. AWS puede interrumpir la instancia. | Trabajo por lotes con puntos de control, compilaciones u otras tareas tolerantes a interrupciones. | El trabajo puede guardar puntos de control, reiniciarse sin riesgo y usar más de una opción adecuada de capacidad. |
| **Dedicated Hosts** | Paga por un host físico dedicado a la cuenta, con visibilidad de host y zócalos. | Requisitos de aislamiento y licencias vinculadas al servidor por zócalo, núcleo o máquina virtual. | Términos de licencia, plan de uso del host y aprobación de la unidad de ubicación mayor. |
| **Dedicated Instances** | Ejecuta instancias en hardware de inquilino único. | Una carga que necesita hardware dedicado pero no control a nivel de host. | Una política o requisito de aislamiento que acepte específicamente instancias dedicadas. |
| **On-Demand Capacity Reservations** | Reserva capacidad EC2 en una zona de disponibilidad nombrada a tarifas On-Demand. | Un evento conocido que debe lanzar instancias coincidentes en una AZ concreta. | Atributos de instancia, AZ, ventana temporal y plan de cancelación tras el evento. |

Un descuento y una garantía de capacidad resuelven problemas distintos. Un Savings Plan o una Reserved Instance pueden reducir la factura del uso elegible coincidente. Una On-Demand Capacity Reservation se factura a tarifas On-Demand y reserva capacidad en una zona de disponibilidad. No crea un descuento por sí sola. Una carga puede aprovechar el beneficio de un Savings Plan elegible mientras coincide con una reserva de capacidad, pero son dos decisiones separadas: una afecta a la tarifa de facturación y la otra protege la capacidad.

## Estime un compromiso sin ocultar costos residuales

Los últimos 90 días de la API muestran un mínimo entre semana cercano a 7 USD por hora y un pico sostenido en horario laboral cercano a 13 USD. Durante el lanzamiento festivo, el gasto alcanza brevemente los 19 USD. Un Compute Savings Plan propuesto de 12 USD por hora podría cubrir una parte constante del uso elegible, incluido un traslado futuro a Fargate o Lambda. No significa que cada dólar del compromiso de 12 USD se consumirá en cada hora. Si el uso elegible cae por debajo del compromiso, la parte no usada no se convierte en crédito para una hora posterior. Si el uso sube por encima, el uso elegible adicional se factura a la tarifa aplicable.

Una revisión útil abarca al menos un ciclo operativo completo. Marque los picos semanales y estacionales, identifique recursos de prueba temporales y separe el cómputo del almacenamiento, la red, las licencias y el soporte. Compare el compromiso horario con una semana habitual de baja demanda y también con un período ocupado. Si es probable migrar a un servicio nuevo, un Compute Savings Plan suele ofrecer cobertura más amplia en EC2, Fargate y Lambda que un EC2 Instance Savings Plan. Si se prevé mantener la flota en una familia EC2 y Región elegidas, puede considerarse el plan más estrecho de EC2 Instance. En ambos casos, un plan es un compromiso financiero, no una instrucción que lanza o mantiene recursos en ejecución.

Para las Reserved Instances, confirme que la carga de trabajo en ejecución coincida con los atributos de la reserva y que la organización espere aprovechar el descuento durante todo el plazo. AWS factura el plazo aunque la instancia coincidente esté detenida o no exista. Una reserva no es un interruptor que apague automáticamente una instancia al terminar el plazo. Cuando expira, la instancia sigue funcionando a su tarifa aplicable a menos que un operador la cambie o detenga. Por eso un ticket de renovación debe registrar el fin del plazo, el propietario, la decisión de reemplazo y la evidencia de Cost Explorer utilizada.

Los Savings Plans ofrecen opciones de pago **All Upfront**, **Partial Upfront** y **No Upfront**. Estas describen cuándo se paga el compromiso, no si el compromiso horario es opcional. Las opciones de pago de Reserved Instances dependen de la oferta y pueden incluir pago inicial o mensual. Compare la obligación total del plazo y el momento de desembolso en lugar de suponer que «No Upfront» significa «sin compromiso». El descuento efectivo depende del uso elegible, el tipo seleccionado y la opción de pago. No copie una cifra pública de descuento máximo en un caso de negocio sin comprobar el precio actual para la carga de trabajo exacta.

## Trate Spot como una política de interrupción

La cola de codificación guarda un punto de control tras cada segmento corto y mantiene su manifiesto de entrada fuera del trabajador. Antes de habilitar Spot, el propietario comprueba que un trabajador pueda detenerse a mitad de segmento, reiniciarse sin corromper la salida completada y evitar procesar dos veces el mismo elemento de un cliente. Un trabajo que no tolere interrupciones no debe asignarse a Spot solo porque el precio sea atractivo. Para una flota mixta, el equipo puede usar opciones de ubicación diversificadas u optimizadas para capacidad mediante un servicio de orquestación adecuado, pero la decisión de Cloud Practitioner es la misma: use Spot solo cuando la aplicación pueda gestionar interrupciones de capacidad.

Un piloto de bajo riesgo mide segmentos completados, reintentos y tiempo de reanudación durante una semana. Si una interrupción simulada de un trabajador provoca una salida ausente o una tarea facturable duplicada, el diseño de puntos de control requiere mejoras antes de un despliegue mayor. Un piloto correcto demuestra que la cola vuelve al recuento esperado y que todos los objetos terminados tienen una única suma de comprobación verificada. El propietario operativo también configura una alerta de interrupción y una ruta alternativa para ejecuciones con plazos estrictos.

## Separe la tenencia dedicada del control de licencias

El proveedor de la base de datos licencia el software por zócalo físico. Los Dedicated Hosts exponen la ubicación a nivel de host e información de zócalos o núcleos que puede respaldar licencias vinculadas al servidor elegibles. El equipo de licencias debe confirmar los términos contractuales y la configuración de AWS License Manager antes de la compra. Las Dedicated Instances ofrecen hardware de inquilino único, pero no brindan el mismo control físico de host y zócalos que exige este caso. Elegir el modelo equivocado puede volver irrelevante un ahorro aparente de cómputo porque la licencia sigue cobrándose o incumpliendo condiciones.

En la demostración anual, el coordinador de lanzamientos necesita veinte instancias coincidentes en `eu-west-1a` durante dos días. Usa una On-Demand Capacity Reservation únicamente para la forma e intervalo requeridos, verifica el estado de la reserva y los atributos coincidentes antes del evento y elimina la reserva después. La reserva no garantiza que la aplicación esté sana ni que haya cuota disponible. El registro de aceptación incluye la AZ, el tipo de instancia, la fecha objetivo, la prueba de lanzamiento y la confirmación de limpieza. Los cargos de la reserva de capacidad pueden mantenerse incluso sin uso, por lo que una reserva abierta no es un grupo gratuito en espera.

Las notificaciones de interrupción de Spot son de mejor esfuerzo. Los avisos de detención y terminación normalmente ofrecen dos minutos, mientras que la hibernación comienza de inmediato al emitirse su aviso. Guarde puntos de control durante todo el trabajo para poder reanudarlo aunque la notificación llegue demasiado tarde para terminar un archivo.

:::predict Un responsable financiero propone un descuento del 40 % para una On-Demand Capacity Reservation de veinte instancias y pregunta si las Dedicated Instances cumplen una licencia de base de datos por zócalo. ¿Qué debe corregir el responsable de plataforma?
Una On-Demand Capacity Reservation reserva capacidad coincidente en una AZ específica a tarifas On-Demand; no es un descuento en sí misma. Un Savings Plan puede reducir aparte los cargos de cómputo elegibles. Los Dedicated Hosts son la opción que debe evaluarse para licencias vinculadas al servidor por zócalo o por núcleo porque ofrecen visibilidad del host físico. Las Dedicated Instances brindan hardware de inquilino único sin ese mismo control a nivel de host.
:::

## Valide un cambio de compra con un conjunto pequeño de evidencia

Para la API, adjunte el gráfico de uso, el tipo de Savings Plan elegido, el importe horario, el plazo, la opción de pago y una previsión de lo que queda fuera del compromiso. Para la cola por lotes, adjunte la prueba de puntos de control y el resultado de interrupción. Para la base de datos, adjunte la interpretación de licencias aprobada y una estimación de ubicación en hosts. Para la demostración, adjunte la prueba de capacidad en la AZ y el responsable de limpieza. Esta evidencia permite a finanzas comparar ahorros y obligaciones mientras operaciones revisa si el servicio sigue siendo utilizable.

Rechace una propuesta cuando su previsión suponga que una reserva es un descuento, trate un compromiso horario como un límite mensual, ignore el plazo o dependa de Spot para un trabajo sin puntos de control. Una alternativa más segura es mantener la carga incierta en On-Demand mientras se recopilan datos de uso y revisar la compra después con una línea base medida. El registro de cambios también debe enumerar cargos que no son de cómputo y que la opción de compra no cubre, como volúmenes EBS, transferencia de datos, licencias de software y soporte.

:::warning Los compromisos no fijan un tope a la factura
Los Savings Plans y las Reserved Instances no limitan el gasto total en AWS. Aplican beneficios de facturación conforme a sus reglas de elegibilidad, mientras que el uso adicional y los servicios no cubiertos pueden seguir sumando cargos. Una On-Demand Capacity Reservation puede generar cargos independientemente de si una instancia usa la capacidad reservada. Revise tanto los informes de uso como los de compromiso antes de tratar un plan como un límite de control de costos.
:::

:::exam-lens Objetivo clf-4.1 del CLF-C02: comparar modelos de precios
Busque cuatro señales en el escenario: la **estabilidad** orienta hacia un compromiso; la **capacidad de interrupción** puede orientar hacia Spot; la **capacidad requerida en una AZ** orienta hacia una Capacity Reservation; y las **licencias vinculadas al servidor o la visibilidad de host** orientan hacia Dedicated Hosts. On-Demand conserva la flexibilidad sin plazo. Los Savings Plans comprometen uso horario por uno o tres años; Compute Savings Plans abarcan EC2, Fargate y Lambda, mientras que EC2 Instance Savings Plans se vinculan a una familia de instancias y una Región. Las Reserved Instances son compromisos basados en configuración. La opción de pago cambia el calendario de caja, no el hecho del compromiso.
:::
