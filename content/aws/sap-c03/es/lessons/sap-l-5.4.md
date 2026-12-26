---
id: sap-l-5.4
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-5.4
lang: es
title: 'Diseño de automatización operativa y sistemas resilientes: runbooks, autocuración y respuesta orientada a eventos'
summary: Los runbooks son código operativo revisado. Los límites de intentos impiden que los bucles de autocuración amplifiquen interrupciones.
  Los roles limitados acotan el radio de explosión de la automatización. La sustitución sin diagnóstico oculta defectos. Las personas conservan
  decisiones nuevas; la automatización conserva la repetición.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/systems-manager/latest/userguide/systems-manager-automation.html
  title: AWS Systems Manager Automation (AWS)
  checked: 2026-12-10
  expect:
  - automation
- url: https://docs.aws.amazon.com/eventbridge/latest/userguide/eb-what-is.html
  title: What is Amazon EventBridge (AWS)
  checked: 2026-12-10
  expect:
  - eventbridge
- url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
  title: What is AWS Lambda (AWS)
  checked: 2026-12-10
  expect:
  - aws lambda
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/as-what-ec2-auto-scaling.html
  title: Amazon EC2 Auto Scaling (AWS)
  checked: 2026-12-10
  expect:
  - auto scaling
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
Las personas operadoras repiten a mano los mismos pasos de incidente: reiniciar un servicio colgado, rotar un certificado caducado, drenar una cola, y parchear una flota entre cuentas. Los scripts viven en un portátil y cada ejecución depende de quién está de guardia. Usted necesita automatización operativa que codifique runbooks, cure fallos conocidos con seguridad, y deje a las personas las decisiones nuevas.
:::

## Lo que necesita saber

### Runbooks de automatización para operaciones conocidas

AWS Systems Manager Automation define runbooks como documentos de pasos con entradas, aprobaciones, reintentos y notificaciones, ejecutados bajo roles de IAM limitados en instancias EC2, híbridas y ahora en la nube. La automatización sustituye los clics en consola para parchear flotas, rotar credenciales filtradas, reiniciar servicios, recolectar diagnósticos y ejecutar los pasos de promoción de recuperación ante desastres del dominio 4. Las programaciones de asociación ejecutan ventanas de mantenimiento fuera del impacto de negocio, y los pasos de aprobación insertan puertas humanas para acciones destructivas o con impacto en clientes. Las versiones de runbooks son infraestructura revisada en código, así que el cambio operativo hereda la disciplina IaC en lugar de scripts en portátiles.

La ejecución orientada a eventos conecta señales con runbooks. Las alarmas de CloudWatch, las reglas de EventBridge sobre cambios de estado y las programaciones de Scheduler activan documentos de Automation o funciones Lambda para remediaciones conocidas, como reiniciar un miembro enfermo de un grupo de destinos o escalar un consumidor de cola. Las barandillas acotan el radio de explosión de la automatización: destinos limitados por etiqueta, concurrencia máxima, captura de errores y pasos de reversión, y condiciones automáticas de parada cuando la remediación no mejora la señal. Una automatización que reinicia un servicio fallido en bucle sin contador se vuelve un amplificador de interrupciones, así que cada ruta de autocuración necesita límites de intentos y escalado a personas.

La revisión de seguridad de la automatización merece el mismo rigor que la revisión de código de producción porque los runbooks se ejecutan con privilegios reales contra flotas reales. La selección de destinos por etiqueta debe probarse contra errores de etiquetado, ya que una instancia de desarrollo mal etiquetada incluida en un runbook de parcheo de producción se vuelve un cambio no planeado, y la validación de parámetros debe rechazar destinos vacíos o comodín para documentos destructivos. Los controles de concurrencia impiden que ejecuciones solapadas compitan entre sí durante alarmas oscilantes, y las comprobaciones de idempotencia vuelven segura la ejecución repetida cuando los eventos se entregan dos veces. El diseño de notificaciones separa resúmenes rutinarios de éxito de escaladas por excepción, porque personas operadoras condicionadas a ignorar automatización parlanchina pierden la única ejecución que las necesita. Los pasos de reversión necesitan las mismas pruebas que los pasos hacia adelante, incluida una parada ensayada para un runbook a mitad de ejecución. Las barandillas de coste cierran el bucle, alarmando sobre volumen de ejecución de automatización y sobre capacidad de autocuración creada, para que un defecto no pueda convertir la capa de automatización en un motor ilimitado de escalado. Las organizaciones que revisan runbooks trimestralmente, podan automatizaciones obsoletas y hacen game day de las rutas peligrosas mantienen la automatización como un activo, mientras entornos que acumulan scripts no revisados terminan encontrando el incidente de automatización que enseña la lección en público.

### Autocuración y comportamiento resiliente de sistemas

Los sistemas resilientes se recuperan de fallos comunes sin intervención humana. Auto Scaling sustituye instancias enfermas, las comprobaciones de estado del balanceador drenan destinos fallidos, RDS Multi AZ conmuta ante pérdida de zona, y los consumidores de cola escalan desde señales de profundidad. La autocuración a nivel de aplicación incluye reciclaje de pools de conexiones, refresco de caché ante detección de obsolescencia, e interruptores de feature flag que desactivan una ruta de función rota sin redespliegue. Las plantillas de infraestructura recrean recursos perdidos idénticamente, lo que es recuperación por sustitución en lugar de reparación. Estos mecanismos funcionan cuando las señales de salud prueban condiciones reales de usuarias, como enfatizó la lección de observabilidad, y cuando existe capacidad de sustitución en las zonas supervivientes.

El diseño de automatización distingue curar de ocultar. La sustitución repetida de instancias ante un despliegue malo revuelve capacidad mientras el defecto persiste, así que la sustitución basada en salud se empareja con señales de reversión de despliegue. La automatización de rotación de certificados renueva antes de la caducidad y valida el certificado nuevo en destinos, porque un fallo silencioso de rotación se vuelve la interrupción de mañana. La automatización de drenaje de colas escala consumidores hasta un máximo definido con alarmas de coste, porque el escalado ilimitado de consumidores contra un mensaje venenoso quema dinero mientras la dead letter queue espera inspección humana. Cada automatización registra sus acciones en CloudTrail y en el historial de ejecuciones de SSM para revisión tras incidentes.

### Operaciones humanas sobre la automatización

La automatización gestiona lo conocido y repetitivo para que personas operadoras gestionen lo nuevo y consecuente. El personal de guardia recibe ejecuciones con paneles vinculados, aprueba pasos sometidos a puertas, y escala cuando se disparan los límites de intentos de la automatización. ChatOps y las herramientas de incidentes invocan runbooks con el mismo alcance de roles que la automatización programada, manteniendo una sola ruta de ejecución auditada. La formación y los game days ejercitan modos de fallo de la automatización: un runbook con destinos equivocados, un bucle de autocuración contra un despliegue malo, y una regla de EventBridge disparándose durante un incidente ajeno. El acceso para invocar runbooks destructivos es un conjunto privilegiado de permisos revisado como el acceso a producción.

Las métricas de excelencia operativa prueban que el sistema mejora. Las medidas incluyen tiempo medio de detección, tiempo medio de remediación de fallos conocidos, tasa de éxito de automatización, conteo de intervenciones manuales y tasa de incidentes repetidos. Las revisiones trimestrales retiran automatizaciones que ya no coinciden con el entorno y promueven pasos manuales de incidentes a runbooks tras la segunda ocurrencia. El examen espera que las respuestas de automatización operativa combinen disparadores de SSM Automation y EventBridge, roles limitados, límites de intentos, puertas de aprobación y auditoría de ejecución, con personas retenidas para llamadas de juicio. Esa combinación es el pilar de excelencia operativa hecho concreto.

## Cómo funciona en la práctica

Codifique los cinco procedimientos manuales principales de incidentes como runbooks de Automation activados por alarmas y programaciones. El bloque de comandos inicia una forma de ejecución de Automation para un runbook de parcheo de flota.

```bash
aws ssm start-automation-execution --document-name AWS-RunPatchBaseline --parameters InstanceIds=tag:LogicalEnv=prod --region us-east-1
aws events put-rule --name checkout-auto-remediation --event-pattern file://pattern.json --region us-east-1
```

Paso 1: inventaríe procedimientos manuales repetidos desde tickets de incidentes y seleccione los cinco principales por frecuencia y riesgo. Reescriba cada uno como un runbook versionado de Automation con roles limitados, etiquetas de destino, puertas de aprobación y pasos de reversión.

Paso 2: active remediaciones conocidas seguras desde alarmas de CloudWatch mediante EventBridge, con límites de intentos, topes de concurrencia y escalado a guardias cuando las señales no se recuperan.

Paso 3: añada pares de autocuración: sustitución de instancias basada en salud con señales de reversión de despliegue, rotación de certificados con alarmas de validación, y escalado de consumidores de cola con tareas de inspección de la dead letter queue.

Paso 4: mida mensualmente éxito de automatización, tiempo medio de remediación y conteos de intervención manual, haga game day trimestral de las automatizaciones peligrosas, y promueva cada paso manual repetido de incidente a un runbook tras su segunda ocurrencia.

### Comparación

| Patrón de automatización | Gestiona | Barandilla |
| --- | --- | --- |
| Runbook programado de Automation | Parcheo, rotación y ventanas de mantenimiento | Puertas de aprobación y etiquetas limitadas de destino |
| Remediación activada por alarma | Pasos conocidos de recuperación de servicio | Límites de intentos con escalado humano |
| Sustitución basada en salud | Instancias y destinos fallidos | Señales de reversión de despliegue para detener bucles de revuelta |
| Escalado orientado a eventos | Profundidad de cola y demanda por programación | Concurrencia máxima y alarmas de coste |
| Feature flags interruptor de parada | Ruta de función rota en producción | Auditoría de cambios de flag y revisión de responsable |

:::predict Una corrección activada por una alarma reinicia cada minuto un servicio que falla, pero la tasa de errores no baja y la capacidad de reemplazo sigue creciendo. ¿Qué cambio debería hacer la persona responsable de la automatización?
Detenga la acción repetida y limite el manual operativo con un máximo de intentos, un tope de concurrencia y una condición clara de escalamiento. Antes de reiniciar más instancias, compruebe si un defecto de despliegue o un fallo de dependencia causa la señal de estado. Use una función de alcance limitado y etiquetas de destino, registre cada ejecución en el historial de auditoría y defina claramente cómo detenerse o revertir. Derive el incidente no resuelto a una persona con el panel y el contexto del manual operativo enlazados. La recuperación automática debe abordar un modo de fallo conocido, no amplificar uno desconocido.
:::

:::warning Errores comunes
- Automatizar un bucle de reinicio sin límite de intentos contra un despliegue defectuoso.
- Ejecutar runbooks bajo roles amplios de administradora en cada cuenta.
- Curar instancias mientras se oculta el defecto de despliegue que sigue fallando comprobaciones de salud.
- Mantener runbooks como scripts en portátiles fuera del control de versiones y la auditoría.
- Activar automatización destructiva desde alarmas sin aprobación ni condición de parada.
:::

:::exam-lens Enfoque del examen
- Codifique procedimientos repetidos como runbooks versionados de Automation con roles limitados.
- Active remediaciones seguras desde alarmas y programaciones mediante EventBridge.
- Acote cada automatización con límites de intentos, topes de concurrencia y escalado.
- Empareje la autocuración con señales de reversión para que los defectos afloren en lugar de revolver.
- Mida el tiempo de remediación y promueva pasos manuales repetidos a runbooks.
:::

## Resumen

- Los runbooks son código operativo revisado.
- Los límites de intentos impiden que los bucles de autocuración amplifiquen interrupciones.
- Los roles limitados acotan el radio de explosión de la automatización.
- La sustitución sin diagnóstico oculta defectos.
- Las personas conservan decisiones nuevas; la automatización conserva la repetición.
