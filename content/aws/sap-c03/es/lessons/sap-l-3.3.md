---
id: sap-l-3.3
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.3
lang: es
title: 'Asignación de costes y visibilidad: etiquetas, informes, presupuestos y diseño de facturación interna'
summary: La asignación empieza con etiquetas impuestas, no con estimaciones en hoja de cálculo. CUR muestra precios efectivos por partida tras
  descuentos. Los presupuestos y la detección de anomalías vuelven corregible el mes. Los servicios compartidos necesitan reglas explícitas de
  asignación. La visibilidad sin responsabilidad de remediación no cambia nada.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
  title: Cost and usage reports (AWS Data Exports)
  checked: 2026-12-10
  expect:
  - cost and usage reports
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/what-is-ce.html
  title: AWS Cost Management and Cost Explorer (AWS)
  checked: 2026-12-10
  expect:
  - cost management
  - aws cost
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
  title: Managing costs with AWS Budgets (AWS)
  checked: 2026-12-10
  expect:
  - aws budgets
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/IAM/latest/UserGuide/best-practices.html
  title: Security best practices in IAM (AWS)
  checked: 2026-12-10
  expect:
  - security best practices in iam
  - least privilege
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Finanzas recibe una sola factura mezclada para 40 cuentas y pregunta a cada equipo qué gastó. La ingeniería responde con conjeturas, tres cuentas comparten un conjunto de etiquetas, y un balanceador desbocado en una cuenta sandbox llega a la revisión mensual después de gastarse el dinero. Usted necesita un diseño de asignación de costes construido sobre etiquetas, informes detallados y presupuestos que asigne cada dólar a una persona responsable mientras el mes aún es corregible.
:::

## Lo que necesita saber

### Etiquetas y claves de asignación como arquitectura

La asignación de costes empieza con una estrategia de etiquetado impuesta antes de que existan recursos en volumen. Las políticas de etiquetas de AWS Organizations restringen claves y valores permitidos, las SCP pueden exigir etiquetas al crear para servicios clave, y la creación de cuentas aplica etiquetas de línea base automáticamente. Las claves útiles nombran responsable, producto, entorno, centro de coste y clasificación de datos. Las etiquetas deben activarse para asignación de costes en el centro de facturación, y las columnas CUR las llevan por partida. El gasto sin etiquetar es un defecto de gobernanza con su propio informe, porque los recursos sin etiquetar no pueden facturarse internamente y subvencionan en silencio a equipos sin etiquetar. Los grupos de recursos y el editor de etiquetas apoyan barridos de remediación entre cuentas mediante administración delegada.

Las claves de asignación deben sobrevivir al cambio de arquitectura. Etiquetar solo por equipo se rompe cuando un balanceador compartido o un NAT gateway sirve a muchos productos, así que los costes de recursos compartidos necesitan una regla de asignación: dividir por uso medido donde haya, o por un impulsor documentado como conteo de solicitudes. Las propias cuentas son una dimensión de asignación, y la estructura de UO puede reflejar unidades de negocio para que los informes financieros sumen de forma natural. El diseño registra para cada servicio compartido quién paga y cómo se calcula la división, lo que es una decisión de arquitectura que finanzas e ingeniería deben firmar ambas. Sin ese registro, los debates de facturación interna consumen los ahorros que el sistema de asignación fue construido para crear.

La gobernanza de etiquetas falla de formas sociales previsibles que la herramienta por sí sola no puede corregir. Los equipos medidos por velocidad de entrega tratan el etiquetado como sobrecarga administrativa hasta que el gasto sin etiquetar aparece en su revisión presupuestaria, momento en el que la conversación se vuelve sobre equidad en lugar de ingeniería. Publicar semanalmente el gasto sin etiquetar por cuenta, con los recursos nombrados adjuntos, cambia el incentivo porque el coste del desorden se vuelve visible para su responsable mientras la corrección aún es barata. Las disputas de asignación de recursos compartidos siguen el mismo patrón, y el impulsor documentado acordado con finanzas antes del primer ciclo de facturación interna evita la renegociación mensual que destruye la confianza en los números. La calidad de datos CUR también necesita custodia, ya que los retrasos de activación de etiquetas, los identificadores de recursos que caducan con las instancias, y los movimientos de cuenta pueden romper uniones entre partidas de coste y registros de activos si nadie es dueño de la canalización. La conciliación financiera con la factura de la organización cada mes, con explicaciones de varianza registradas, es el control que prueba que el sistema de asignación aún describe la realidad. La visibilidad de costes es por tanto un acuerdo operativo entre plataforma, finanzas y equipos de producto, implementado en etiquetas e informes pero sostenido por rutinas semanales e impulsores acordados.

### Informes que muestran precios efectivos y tendencias

AWS Cost and Usage Reports, entregados mediante Data Exports a un bucket S3 dedicado en la cuenta de facturación o seguridad, aportan detalle por partida por recurso, cuenta, etiqueta y elemento de precio, incluidos descuentos aplicados. Cost Explorer ofrece vistas interactivas por servicio, cuenta, etiqueta y previsión para la revisión mensual. Los informes de asignación de costes en los datos CUR responden preguntas como qué volúmenes EBS quemaron dinero, qué NAT gateways procesaron más GB, y qué precio efectivo pagó un equipo tras Savings Plans. Las consultas Athena sobre archivos CUR convierten la factura mensual en un conjunto de datos de ingeniería que puede alertar dentro de la semana.

El diseño de visibilidad separa tres audiencias. Finanzas necesita agregaciones por cuenta y producto con precios efectivos. Plataforma necesita detalle de medidores de servicio para hallar patrones de desperdicio como snapshots huérfanos, balanceadores inactivos y volúmenes desadjuntos. Los equipos de producto necesitan su propia vista filtrada por etiqueta con presupuestos y anomalías adjuntos. Un solo panel para las tres audiencias no sirve bien a ninguna. La retención de archivos CUR sigue periodos financieros, el acceso se limita porque las partidas revelan arquitectura, y los informes se automatizan al canal de tickets o chat donde las personas responsables ya trabajan.

### Presupuestos, anomalías y bucles correctivos

AWS Budgets fija límites de coste o uso por cuenta, etiqueta, servicio o ámbito de cuenta vinculada, con previsiones y umbrales de alerta en porcentajes del presupuesto. Las acciones pueden notificar a interesadas por correo o SNS, y pueden automatizar respuestas mediante runbooks para casos seguros probados como detener una flota sandbox etiquetada. La detección de anomalías de coste marca patrones inusuales de gasto por dimensión, lo que captura el balanceador desbocado en días en lugar de a fin de mes. Los hallazgos de dimensionamiento correcto y recursos inactivos desde fuentes estilo Trusted Advisor y Compute Optimizer alimentan una cola de remediación con responsables y fechas límite, así la visibilidad se convierte en eliminaciones.

El bucle correctivo es el punto del ejercicio. La revisión semanal del gasto sin etiquetar, almacenamiento huérfano y medidores principales de NAT y transferencia evita la acumulación lenta que las revisiones mensuales descubren demasiado tarde. Las revisiones trimestrales de cobertura de compromisos conectan datos de asignación con decisiones de compra. Las excepciones como una prueba de carga que legítimamente dispara el gasto se prerregistran en el sistema presupuestario con responsable y caducidad. Una arquitectura de costes que solo informa es un proyecto de observabilidad de costes, mientras una arquitectura de costes que elimina recursos inactivos, ajusta compromisos y detiene desbocados dentro del mes es un sistema de control financiero que la ingeniería puede operar.

## Cómo funciona en la práctica

Active políticas de etiquetas y activación de etiquetas a nivel de cuenta, entregue CUR al bucket financiero, y fije presupuestos por cuenta con detección de anomalías. El bloque de comandos crea un presupuesto mensual para un ámbito de cuenta.

```bash
aws budgets create-budget --account-id 111122223333 --budget file://budget.json
```

Paso 1: defina la taxonomía de etiquetas con finanzas: responsable, producto, entorno y centro de coste como claves obligatorias con valores permitidos en una política de etiquetas. Active las claves para asignación de costes y audite semanalmente el gasto sin etiquetar hasta que se acerque a cero.

Paso 2: entregue informes de coste y uso a un bucket S3 en la cuenta central con acceso Athena para consultas de plataforma, y publique vistas guardadas de Cost Explorer por unidad de negocio usando dimensiones de cuenta y etiqueta.

Paso 3: cree presupuestos por cuenta y por etiqueta de producto en previsión más una banda de tolerancia, notifique a responsables mediante temas SNS que supervisan, y active monitores de detección de anomalías por dimensión.

Paso 4: documente reglas de asignación para NAT gateways, balanceadores y transit gateways compartidos por impulsor de uso, revise semanalmente hallazgos de recursos inactivos, y concilie totales de facturación interna con la factura organizativa cada mes con finanzas presente.

### Comparación

| Capa de visibilidad | Pregunta que responde | Acción de la persona responsable |
| --- | --- | --- |
| Partidas CUR con etiquetas | Qué costó exactamente cada recurso | Elimine o redimensione el recurso nombrado |
| Cost Explorer por cuenta y etiqueta | Cómo muestra tendencia cada producto mes a mes | Reprevea y ajuste compromisos |
| Presupuestos con umbrales | Si estamos a punto de incumplir el plan | Actúe antes de que cierre el mes |
| Detección de anomalías | Qué se disparó inesperadamente esta semana | Investigue la dimensión mañana |
| Informe de gasto sin etiquetar | El coste de quién no puede atribuirse | Etiquete o asigne propiedad en días |

:::predict Un informe mensual de costos muestra que el gasto de un proyecto se duplicó, pero muchos recursos no tienen etiquetas de propietario y la factura los agrupa como no asignados. ¿Cuál es la primera medida correctiva?
Use los datos de costo y uso para identificar los recursos y cuentas detrás del aumento; después, asigne responsables y corrija las etiquetas de asignación mediante el proceso de aprovisionamiento. Configure una alerta de presupuesto o anomalía y verifique que el próximo informe refleje la titularidad corregida.
:::

:::warning Errores comunes
- Permitir que los equipos inventen claves de etiqueta por cuenta para que los datos de asignación no puedan unirse.
- Revisar una sola factura organizativa mezclada mensualmente y descubrir desbocados sandbox tras el pago.
- Asignar costes compartidos de NAT y balanceadores sin impulsor documentado, causando disputas de facturación interna.
- Comprar paneles sin responsable, con hallazgos de recursos inactivos envejeciendo sin revisión.
- Informar precios sin mezclar a equipos mientras finanzas paga precios efectivos mezclados, erosionando la confianza.
:::

:::exam-lens Enfoque del examen
- Imponga una taxonomía de etiquetas con políticas de etiquetas y líneas base de creación de cuentas.
- Entregue datos CUR centralmente y consúltelos por recurso y etiqueta.
- Dé a finanzas, plataforma y producto audiencias vistas separadas.
- Presupueste por cuenta y etiqueta con alertas de anomalía dentro del mes.
- Documente impulsores de asignación de costes compartidos y cierre el bucle semanal de remediación.
:::

## Resumen

- La asignación empieza con etiquetas impuestas, no con estimaciones en hoja de cálculo.
- CUR muestra precios efectivos por partida tras descuentos.
- Los presupuestos y la detección de anomalías vuelven corregible el mes.
- Los servicios compartidos necesitan reglas explícitas de asignación.
- La visibilidad sin responsabilidad de remediación no cambia nada.
