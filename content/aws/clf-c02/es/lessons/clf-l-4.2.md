---
id: clf-l-4.2
exam: clf-c02
lang: es
title: "Facturación y gestión de costos: Budgets, Cost Explorer, calculadora de precios, Organizations y etiquetas"
summary: "Estimar antes de construir, avisar antes de gastar de más, analizar después, y repartir una sola factura entre muchas cuentas y proyectos con AWS Organizations y las etiquetas de asignación de costos."
---

## Escenario

El departamento de TI de una universidad aloja proyectos para 30 grupos de investigación en AWS. Cada grupo tiene su propia cuenta y su propio dinero de subvención. El mes pasado, un grupo dejó encendido un clúster de GPU durante un fin de semana festivo y gastó todo su presupuesto trimestral en cuatro días. Nadie se dio cuenta hasta que llegó la factura. El gerente de TI recibe un ticket de la oficina financiera: "Dé a cada grupo una estimación antes de empezar un proyecto, una alerta antes de que se acabe el dinero, un informe mensual de quién gastó qué, y una factura única que podamos repartir de forma justa".

## Lo que necesita saber
### Antes, durante y después

Las herramientas de costos encajan en una línea de tiempo sencilla. Aprenda cuál va en cada momento.

| Cuándo | Pregunta | Herramienta |
|---|---|---|
| **Antes** de construir | ¿Cuánto costará esto? | **AWS Pricing Calculator** |
| **Durante** el mes | ¿Estamos a punto de gastar de más? | **AWS Budgets** |
| **Después** de los hechos | ¿A dónde fue el dinero y cuál es la tendencia? | **AWS Cost Explorer** |
| **Detalle** para análisis | Cada línea de factura, para nuestros propios informes | **AWS Cost and Usage Report** y exportaciones de datos |
| **Estructura** | ¿Cómo agrupamos las cuentas y repartimos la factura? | **AWS Organizations**, etiquetas de asignación de costos, categorías de costos |

### AWS Pricing Calculator

**AWS Pricing Calculator** construye una **estimación** para una arquitectura planificada. Añade servicios, elige Regiones e introduce el uso, y muestra el costo mensual y anual. Puede agrupar elementos, guardar la estimación y compartir un enlace. Usa precios públicos, así que funciona antes de que exista ningún recurso. Cada propuesta de investigación lleva adjunta una estimación.

### AWS Budgets

**AWS Budgets** le permite fijar un importe de costo o de uso y recibir **alertas** por correo electrónico o Amazon SNS cuando el gasto real o **previsto** supera un umbral, como el 80 por ciento del importe mensual. Los tipos de presupuesto incluyen presupuestos de costo, de uso, de Savings Plans y de instancias reservadas. Las **acciones de presupuesto** pueden responder automáticamente, por ejemplo aplicando una política restrictiva de IAM o deteniendo instancias EC2 concretas. Una alerta de previsión habría detectado el clúster de GPU en su primer día.

### AWS Cost Explorer

**Cost Explorer** muestra el costo y el uso pasados en gráficos y tablas, con filtros y agrupaciones por servicio, cuenta, Región, etiqueta y más. Prevé el gasto futuro y ofrece recomendaciones de dimensionamiento y de Savings Plans. Úselo para responder "¿por qué creció la factura?" y "¿qué cuenta o etiqueta gastó más?".

### Datos de facturación detallados

El **AWS Cost and Usage Report (CUR)** entrega los datos de costo y uso más detallados, línea a línea, en un bucket de S3. Los equipos lo consultan con Amazon Athena o lo cargan en una herramienta de inteligencia de negocio como Amazon Quick para sus propios informes.

### AWS Organizations y facturación consolidada

**AWS Organizations** agrupa cuentas bajo una sola **cuenta de administración**.

- La **facturación consolidada** ofrece una sola factura y un solo método de pago para todas las cuentas miembro. El uso se combina para los niveles de precio por volumen, y los descuentos de instancias reservadas y de Savings Plans pueden compartirse.
- Las **unidades organizativas (OU)** agrupan cuentas, por ejemplo "Investigación" y "Docencia".
- Las **políticas de control de servicios (SCP)** fijan los permisos máximos de las cuentas de una OU, por ejemplo "ningún tipo de instancia con GPU en la OU de Docencia".

### Etiquetas de asignación de costos

Una **etiqueta** es un par de clave y valor, como `project=genomics-lab`. Para usar las etiquetas en la facturación, las **active** como **etiquetas de asignación de costos** en la consola de Facturación y administración de costos. Las etiquetas activadas aparecen en Cost Explorer y en el Cost and Usage Report. Hay dos tipos:

- Etiquetas **generadas por AWS**, como `aws:createdBy`.
- Etiquetas **definidas por el usuario**, que usted crea y aplica.

Las etiquetas no se aplican a los costos pasados, así que actívelas pronto. Las **categorías de costos** agrupan los costos según reglas, por ejemplo todas las cuentas y etiquetas que pertenecen a una facultad.

## Cómo funciona en la práctica

El gerente de TI configura los controles de costos.

```text
Estructura
  Cuenta de administración: uni-billing (sin cargas de trabajo)
  OU Investigación: 30 cuentas de grupo
  OU Docencia: cuentas de asignaturas
  SCP en Docencia: denegar familias de instancias con GPU
Etiquetas (activadas como etiquetas de asignación de costos)
  project, grant-id, owner
Por grupo
  Estimación de Pricing Calculator adjunta a la propuesta
  Presupuesto mensual de costo = importe de la subvención / 12
    alerta 1: real > 50 por ciento  -> responsable del grupo
    alerta 2: previsto > 100 por ciento -> responsable del grupo y TI
    acción: con gasto real del 100 por ciento, aplicar política de denegar instancias nuevas
Mensual
  Informe de Cost Explorer agrupado por cuenta y grant-id
  CUR a S3, consulta de Athena para el reparto de finanzas
```

### Crear un presupuesto desde la CLI

```text
aws budgets create-budget --account-id 111122223333 --budget file://budget.json --notifications-with-subscribers file://alerts.json
```

El archivo de presupuesto fija el importe, la unidad de tiempo (mensual) y los filtros de costo. El archivo de alertas enumera los umbrales, si cada uno es real o previsto, y los suscriptores de correo o SNS. En la consola, **Budgets** y luego **Create budget** ofrece plantillas, incluido un **presupuesto de gasto cero** que avisa en cuanto aparece cualquier cargo.

### Repetir el incidente de la GPU

Con la nueva configuración, el clúster de GPU arranca el viernes por la tarde. El sábado por la mañana, la previsión supera el 100 por ciento del presupuesto mensual, así que el responsable del grupo y TI reciben un correo. Si nadie actúa, la acción de presupuesto aplica la política de denegación cuando el gasto real llega al presupuesto, y las nuevas instancias no pueden arrancar. El fin de semana cuesta una fracción de lo que costó.

### Repartir la factura

Finanzas recibe una sola factura consolidada. El informe de Cost Explorer agrupado por `grant-id` muestra la parte de cada subvención, y la consulta del CUR da las líneas que piden los auditores. Los recursos sin etiqueta aparecen como "No tag", y el gerente de TI los revisa cada mes.

## Errores comunes

- **Usar Cost Explorer para evitar gastar de más.** Analiza el gasto pasado; Budgets avisa y actúa antes de que se acabe el dinero.
- **Esperar que Pricing Calculator muestre costos reales.** Estima costos planificados; los costos reales están en Cost Explorer y en la factura.
- **Etiquetar los recursos pero nunca activar las etiquetas.** Solo las etiquetas de asignación de costos activadas aparecen en las herramientas de facturación.
- **Ejecutar cargas de trabajo en la cuenta de administración.** Resérvela para la facturación y la gobernanza.
- **Pensar que la facturación consolidada fusiona cuentas.** Las cuentas siguen separadas; solo se combinan la facturación y los descuentos.

## Enfoque del examen

- Elegir Pricing Calculator, Budgets, Cost Explorer o el Cost and Usage Report para una necesidad descrita.
- Explicar la facturación consolidada, los descuentos por volumen y los ahorros compartidos en AWS Organizations.
- Saber que las etiquetas de asignación de costos deben activarse para aparecer en las herramientas de facturación.
- Reconocer las alertas de presupuesto sobre gasto real y previsto, y las acciones de presupuesto.
- Identificar las SCP como una forma de limitar lo que pueden hacer las cuentas de una organización.

## Resumen

- Pricing Calculator estima antes de construir; Budgets avisa durante el mes; Cost Explorer analiza después.
- El Cost and Usage Report ofrece los datos más detallados, línea a línea.
- AWS Organizations ofrece una sola factura, precios por volumen combinados y descuentos compartidos entre cuentas.
- Las etiquetas de asignación de costos, una vez activadas, reparten los costos por proyecto, equipo o subvención.
- Las SCP y las acciones de presupuesto añaden barreras que detienen el gasto excesivo antes de la factura.
