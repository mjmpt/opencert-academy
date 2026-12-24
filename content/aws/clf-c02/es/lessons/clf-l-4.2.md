---
id: clf-l-4.2
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-4.2]
lang: es
title: "Control de facturación en AWS: estimar, alertar, analizar y asignar"
summary: "Elija Pricing Calculator para planificar, Budgets para umbrales, Cost Explorer para analizar y etiquetas activadas de asignación de costos para imputar gastos entre cuentas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
    title: "Managing your costs with AWS Budgets (AWS documentation)"
    checked: 2026-12-24
    expect: ["actual", "forecasted", "budgeted amount"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing your costs and usage with AWS Cost Explorer (AWS documentation)"
    checked: 2026-12-24
    expect: ["view and analyze your costs and usage", "forecasted costs"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/pricing-calculator.html
    title: "Generating estimates with Pricing Calculator (AWS documentation)"
    checked: 2026-12-24
    expect: ["estimate your planned cloud costs", "purchase commitments"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-controls.html
    title: "Configuring budget actions (AWS documentation)"
    checked: 2026-12-24
    expect: ["run an action on your behalf", "manual approval"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/activating-tags.html
    title: "Activating user-defined cost allocation tags (AWS documentation)"
    checked: 2026-12-24
    expect: ["management account", "up to 24 hours"]
  - url: https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/consolidated-billing.html
    title: "Consolidated billing for AWS Organizations (AWS documentation)"
    checked: 2026-12-24
    expect: ["consolidated billing"]
  - url: https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html
    title: "Control Your AWS Costs (AWS tutorial)"
    checked: 2026-12-24
    expect: ["Monthly cost budget", "budgeted amount"]
  - url: https://aws.amazon.com/terms/
    title: "AWS Site Terms"
    checked: 2026-12-24
    expect: ["CC-BY-SA-4.0"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain4.html
    title: "CLF-C02 exam guide, Domain 4: Billing, Pricing, and Support"
    checked: 2026-12-24
    expect: ["billing", "budget", "cost management"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/budgets/describe-budget.html
    title: "AWS CLI reference: describe-budget"
    checked: 2026-12-24
    expect: ["--account-id", "--budget-name"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Sorpresa de costos en una beca de investigación
Una universidad tiene treinta cuentas miembro de AWS para distintas becas de investigación. Tras un fin de semana largo, un laboratorio descubre que un trabajo experimental con GPU estuvo funcionando más tiempo de lo previsto. Finanzas necesita estimar un reemplazo planificado, avisar al laboratorio antes de un exceso, explicar la factura al cierre del mes y asignar el gasto por beca. Cada pregunta exige una herramienta distinta. La universidad desea una revisión de solo lectura y un recorrido seguro de entrenamiento. Nadie debe crear un presupuesto real, adjuntar una acción ni cambiar ajustes de facturación de la cuenta durante esta lección.
:::

## Use la herramienta adecuada en cada etapa de facturación

| Pregunta del ticket | Herramienta | Qué proporciona | Qué no hace |
|---|---|---|---|
| «¿Cuánto podría costar esta arquitectura planificada?» | **AWS Pricing Calculator** | Una estimación modelada a partir de servicios, Regiones, uso, descuentos y supuestos de compra seleccionados. | No muestra la factura real de la cuenta ni garantiza el consumo real. |
| «¿Los costos reales o previstos se acercan a nuestro umbral?» | **AWS Budgets** | Umbrales de costo, uso, reservas y Savings Plans, con alertas y acciones presupuestarias opcionales. | Un presupuesto no es un tope rígido de gasto. Una notificación puede llegar después de que se acumule más uso. |
| «¿Qué cuenta, servicio, Región o etiqueta impulsó el cambio del mes pasado?» | **AWS Cost Explorer** | Vistas interactivas, filtros, agrupaciones, tendencias y previsiones de datos de costo y uso. | No es la herramienta que envía la notificación de umbral del presupuesto. |
| «¿Qué partidas detalladas respaldan la imputación de costos?» | **AWS Cost and Usage Report (CUR) o Data Exports** | Datos detallados de facturación y uso entregados para informes y análisis. | No sustituye a fijar un presupuesto ni a seleccionar un umbral. |
| «¿Cómo se agrupan y facturan las cuentas?» | **AWS Organizations** | Cuentas miembro, unidades organizativas, facturación consolidada y barreras de políticas. | La facturación consolidada no fusiona los recursos ni los permisos de las cuentas miembro. |
| «¿Qué beca es propietaria de la parte de costo de un recurso?» | **Etiquetas de asignación de costos o etiquetas de cuenta** | Dimensiones de costo activadas para agrupar registros de facturación elegibles. | Una etiqueta normal de recurso no es automáticamente una dimensión de facturación activa. |

Use Pricing Calculator antes de una solicitud de cambio. Use Budgets mientras se acumula el uso. Use Cost Explorer para investigar cuando se actualice el conjunto de datos de facturación. Use CUR o Data Exports cuando finanzas necesite filas detalladas para sus propios informes. Una organización puede usar todas estas herramientas juntas, pero cada una respalda una decisión distinta.

## Estime antes de aprovisionar

El laboratorio solicita un clúster de cómputo de reemplazo con base de datos, almacenamiento y entrega saliente. Quien elabora la estimación registra la Región, la familia y cantidad de instancias, las horas previstas, el volumen de almacenamiento, la transferencia de datos y cualquier cobertura planificada de Savings Plan o Reserved Instance. Guarda un enlace de la estimación y adjunta los supuestos de entrada al ticket de arquitectura. Un segundo revisor comprueba si la estimación incluye todos los servicios y si los supuestos de plazo o compromiso reflejan la propuesta.

Una estimación es un modelo, no una factura. El uso puede diferir de la previsión, los precios y descuentos pueden cambiar y la arquitectura modelada puede omitir movimiento de datos, soporte o cargos de software. Para comparar alternativas, cambie un supuesto cada vez: una instancia más pequeña, un horario de operación más corto, otro nivel de almacenamiento o un compromiso de cómputo. Si una opción parece más barata solo porque la estimación omitió E/S de base de datos o salida a internet, la propuesta está incompleta. Conserve el enlace guardado y la tabla de supuestos para comparar después un informe de Cost Explorer con el mismo alcance.

## Configure un presupuesto como control de alertas

El tutorial oficial muestra la ruta **Use a template (simplified)** y la plantilla **Monthly cost budget**. Un estudiante puede inspeccionar los controles reales a continuación sin enviar ningún formulario. Los valores de demostración y la dirección de correo provienen de la imagen fuente y son únicamente ilustrativos. No los copie en una cuenta de AWS. El valor predeterminado de **$100.00** no es un límite de gasto, ni un límite de beca, ni una autorización de gasto. La captura de demostración muestra ajustes de alerta al 85 % real, 100 % real y 100 % previsto.

El recorrido de entrenamiento resalta un control cada vez. Primero inspeccione la ruta de plantilla simplificada, luego la plantilla de costo mensual, después el campo del importe presupuestado y el resumen de alertas. Las instrucciones se detienen en la lectura del formulario. En una organización real, un administrador de facturación autorizado tendría que definir el alcance, los destinatarios correctos, los filtros de costo, los umbrales de notificación y cualquier acción aprobada antes de guardar. Una alerta financiera puede limitarse a una cuenta, servicio, etiqueta u otra dimensión compatible. La captura de entrenamiento muestra todos los servicios dentro del alcance, así que un presupuesto real de beca debe verificar explícitamente que refleja el alcance previsto.

```oca-walkthrough
{
  "id": "clf-l-4-2-monthly-budget-template",
  "mode": "screen",
  "platform": "AWS Billing and Cost Management: AWS Budgets",
  "title": "Leer una plantilla de presupuesto de costo mensual sin enviarla",
  "trademark": "Las capturas proceden del tutorial oficial AWS Control Your AWS Costs. Los recortes eliminan el encabezado de la consola y las marcas del proveedor, y se adaptan bajo CC BY-SA 4.0. Copyright Amazon Web Services. AWS y AWS Budgets son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy es independiente de AWS.",
  "steps": [
    {
      "label": "Inspeccione la ruta de plantilla simplificada",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Configuración de presupuesto con la opción Use a template simplified seleccionada",
      "hotspots": [{"x": 2.31, "y": 13.55, "w": 47.06, "h": 17.29}],
      "note": "Lea la opción seleccionada Use a template (simplified). Este recorrido es solo visual. No crea ni guarda ningún presupuesto."
    },
    {
      "label": "Localice Monthly cost budget",
      "img": "/static/course/clf-c02/budget-template-type.webp",
      "alt": "Plantilla Monthly cost budget seleccionada entre las plantillas de presupuestos de AWS",
      "hotspots": [{"x": 50.63, "y": 58.64, "w": 47.06, "h": 17.52}],
      "note": "La plantilla Monthly cost budget sirve para un objetivo recurrente de costo mensual. Seleccionarla en esta imagen no realiza ninguna acción en la cuenta."
    },
    {
      "label": "Lea el campo del importe",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Campo de importe presupuestado que muestra el valor ilustrativo 100.00",
      "hotspots": [{"x": 2.31, "y": 40.84, "w": 62.71, "h": 6.30}],
      "note": "El valor 100.00 mostrado es un ejemplo del tutorial. No es un tope y no autoriza gastos."
    },
    {
      "label": "Inspeccione los umbrales de alerta predeterminados",
      "img": "/static/course/clf-c02/budget-template-alerts.webp",
      "alt": "Resumen informativo que muestra umbrales de alerta reales y previstos",
      "hotspots": [{"x": 2.42, "y": 82.63, "w": 95.06, "h": 13.74}],
      "note": "El resumen de la plantilla muestra el gasto real al 85 % y al 100 %, además del gasto previsto al 100 %. Una notificación no es un freno rígido del gasto."
    }
  ]
}
```

### Fije una alerta y mantenga explícito el límite de producción

Para una beca de investigación aprobada, finanzas podría revisar una alerta de costo real al 70 % del objetivo mensual y una alerta de previsión al 90 %. Los umbrales son decisiones de política, no valores predeterminados universales de AWS. Una previsión requiere suficientes datos históricos de uso y puede variar conforme llega nuevo consumo. Los datos del presupuesto no son instantáneos, así que el gasto puede seguir acumulándose antes o después de un aviso de umbral. Un proyecto puede decidir configurar una acción, pero una acción requiere un rol, un destino específico y una decisión explícita de política. Algunas acciones pueden aplicar una política restrictiva de IAM o actuar sobre recursos EC2 o RDS seleccionados; no deben añadirse a la ligera a un ejemplo de entrenamiento.

Antes de aprobar, verifique el alcance de la cuenta pagadora o de la cuenta miembro, el filtro de la beca, la suscripción de correo y el tipo de umbral. Una comprobación positiva de aceptación es que el alcance y el destinatario del presupuesto guardado coincidan con el ticket de cambio firmado y que la consola muestre el tipo de costo y el período esperados. Una comprobación negativa es buscar la misma beca en Cost Explorer y confirmar que una etiqueta no activada no se trate por error como una dimensión válida de asignación de costos. Si el destinatario es erróneo o el presupuesto incluye todas las cuentas en lugar de una sola beca, deténgase y corrija el diseño antes de guardar nada.

## Lea el presupuesto guardado

En una cuenta de entrenamiento autorizada, la siguiente lectura comprueba el presupuesto nombrado e informa de su período y su importe configurados. El ID de cuenta y la respuesta son fixtures. El límite de este ejemplo (`2000` USD) es un umbral configurado de CLI distinto de la captura ilustrativa de `$100.00` de la plantilla anterior. Verifique los filtros y notificaciones por separado, y luego registre el nombre del presupuesto y la fecha de revisión en el ticket de la beca.

```bash
aws budgets describe-budget \
  --account-id 111122223333 \
  --budget-name research-training-monthly \
  --query 'Budget.{Name:BudgetName,Limit:BudgetLimit,Period:TimeUnit}' \
  --output json
```

```json
{
  "Name": "research-training-monthly",
  "Limit": {"Amount": "2000", "Unit": "USD"},
  "Period": "MONTHLY"
}
```

## Analice el gasto y asígnelo entre cuentas

Cuando se actualizan los datos del mes, la universidad agrupa Cost Explorer por servicio y cuenta vinculada, y filtra por la etiqueta de investigación. Compara el mes actual con el anterior, comprueba la granularidad de fechas y pregunta si el aumento de GPU provino de un experimento planificado o de un trabajador olvidado. Cost Explorer admite análisis visual y previsiones; un analista financiero puede usar CUR o una exportación de datos para obtener partidas detalladas y crear un informe aparte en Athena. Conserve los filtros y el rango de fechas del informe para que otro revisor pueda reproducir el hallazgo.

En AWS Organizations, la cuenta de administración controla la facturación consolidada y puede revisar los costos de las cuentas miembro. Las cuentas siguen siendo límites independientes de seguridad y de recursos aunque el pago esté consolidado. La organización puede colocar cuentas en unidades organizativas y usar Service Control Policies como límites máximos de permisos, pero una SCP no es una factura ni una etiqueta. No afirme que etiquetar una unidad organizativa asigne automáticamente los cargos de recursos individuales por proyecto.

En las etiquetas de asignación de costos definidas por el usuario, los equipos aplican primero claves coherentes como `grant-id` y `project` a los recursos admitidos. Después, la cuenta de administración de la organización activa las claves de etiqueta exactas en Billing and Cost Management. Una cuenta independiente puede activarlas para sí misma. Las cuentas miembro de una organización no activan etiquetas de asignación de costos de recursos para toda la organización desde su propia vista de facturación. Una clave puede tardar en aparecer tras etiquetar los recursos, y los informes de costos pueden necesitar una actualización posterior de datos tras la activación. Respete las mayúsculas y minúsculas: `GrantId` y `grantid` son claves distintas. Las etiquetas de cuenta son una dimensión independiente de asignación de costos y pueden cubrir cargos a nivel de cuenta que no se corresponden fácilmente con etiquetas de recursos.

La activación de una etiqueta no reescribe facturas anteriores. Si el laboratorio aplica `grant-id=marine-2026` el lunes, la activa más tarde y consulta el informe del martes, los costos recientes pueden seguir ausentes mientras se actualiza la vista de facturación. El propietario debe verificar el estado activo de la etiqueta y esperar la siguiente actualización de datos de costos. El próximo informe debe agrupar el uso elegible bajo el valor exacto. Para meses anteriores, use una tabla de correspondencia documentada o la dimensión de cuenta; no insinúe que la activación rellena retroactivamente todas las filas históricas.

## Prediga y verifique la herramienta de costos correcta

:::predict Un equipo tiene tres solicitudes: estimar un despliegue planificado de Aurora, notificar a finanzas si el gasto real o previsto cruza el umbral de una beca y explicar qué cuenta y servicio causaron el aumento del mes pasado. ¿Qué herramientas de AWS encajan con cada solicitud?
Use AWS Pricing Calculator para la estimación de la arquitectura planificada, AWS Budgets para la notificación de umbral real o previsto y Cost Explorer para el análisis histórico de costos y uso. CUR o Data Exports proporcionan filas detalladas de facturación cuando finanzas necesita un informe independiente. Un aviso de presupuesto no detiene el gasto automáticamente, y Cost Explorer no es la herramienta de alertas de umbral.
:::

:::warning Una alerta de presupuesto no es un tope rígido de gasto
AWS Budgets puede notificar y puede configurarse con acciones presupuestarias admitidas, pero el uso de AWS puede seguir acumulándose y los cargos pueden cambiar tras una notificación. Un umbral de `$100` en una imagen de tutorial no reserva fondos ni bloquea el uso del servicio. Trate un presupuesto como un control de monitoreo. Revise por separado cualquier acción automatizada en cuanto a alcance, destino, rol requerido, aprobación y reversión.
:::

:::exam-lens Objetivo clf-4.2 del CLF-C02: distinguir herramientas de facturación y costos
Pricing Calculator estima el uso planificado antes del despliegue. Budgets compara valores reales o previstos con umbrales y puede admitir acciones configuradas. Cost Explorer analiza el uso histórico y las tendencias. CUR o Data Exports ofrecen registros detallados. Organizations agrupa cuentas y consolida la facturación; las etiquetas de asignación de costos deben activarse en el ámbito de facturación adecuado. Una etiqueta normal de recurso no basta por sí sola para los informes de asignación de costos.
:::

### Crédito y origen de las capturas

Las capturas son recortes del [tutorial oficial AWS Control Your AWS Costs](https://docs.aws.amazon.com/hands-on/latest/control-your-costs-free-tier-budgets/control-your-costs-free-tier-budgets.html), que utiliza la imagen original [name-cost-budget.png](https://docs.aws.amazon.com/images/hands-on/latest/control-your-costs-free-tier-budgets/images/name-cost-budget.png). Los recortes eliminan el encabezado de la consola y las marcas del proveedor sin alterar los controles. Copyright Amazon Web Services. Adaptado bajo la [licencia internacional Creative Commons Attribution-ShareAlike 4.0](https://creativecommons.org/licenses/by-sa/4.0/) conforme a los [AWS Site Terms](https://aws.amazon.com/terms/). AWS y AWS Budgets son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy es independiente de AWS.
