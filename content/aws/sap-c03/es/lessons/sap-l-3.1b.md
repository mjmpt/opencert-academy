---
id: sap-l-3.1b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: es
title: 'Modelos de precios más allá del cómputo: licencias, precios de servicios administrados y estrategia de compromisos'
summary: Servicios distintos cobran con medidores distintos. El coste de licencias puede dominar el coste total de una base de datos. Los compromisos
  siguen medidores estables probados, revisados por servicio. La transferencia y el procesamiento NAT son diseños de coste de primer orden. El
  showback con precios efectivos cambia el comportamiento de los equipos.
origin: ai-draft
sources:
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://docs.aws.amazon.com/cur/latest/userguide/what-is-cur.html
  title: Cost and usage reports (AWS Data Exports)
  checked: 2026-12-10
  expect:
  - cost and usage reports
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://docs.aws.amazon.com/cost-management/latest/userguide/budgets-managing-costs.html
  title: Managing costs with AWS Budgets (AWS)
  checked: 2026-12-10
  expect:
  - aws budgets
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
Finanzas revisa una factura en la nube que creció más rápido que los ingresos. Los descuentos de cómputo cubren solo parte del entorno, las licencias premium de bases de datos dominan una carga, los cargos por transferencia de datos sorprenden a dos equipos, y nadie puede explicar qué compromisos aplican a qué cuentas. Usted necesita una revisión de arquitectura de precios que se extienda más allá de instancias EC2 hacia licencias, servicios administrados y partidas de transferencia, con una estrategia sobre qué comprometer y qué mantener flexible.
:::

## Lo que necesita saber

### Las formas de precios por servicio difieren y guían el diseño

Cada servicio de AWS tiene precios de forma distinta, y la arquitectura controla el medidor. EC2 cobra por tiempo y forma. RDS cobra horas de instancia más almacenamiento y E/S según motor y opciones, mientras Aurora separa horas de instancia de almacenamiento y E/S y ofrecen una opción optimizada en E/S para bases de datos pesadas en E/S. DynamoDB cobra solicitudes y almacenamiento bajo facturación bajo demanda, o unidades de capacidad aprovisionada bajo facturación aprovisionada. Lambda cobra solicitudes y GB segundos. S3 cobra almacenamiento por clase, solicitudes y transferencia de datos saliente. Los balanceadores cobran por hora más unidades de uso. Los NAT gateways cobran por hora más procesamiento de datos. Un diseño que optimiza solo horas de instancia pierde los medidores que dominan cargas concretas.

Los modelos de licencia interactúan con la elección de servicio. Los motores comerciales de bases de datos llevan coste de licencia dentro de los precios de RDS para opciones Oracle y SQL Server, mientras Aurora y motores de código abierto evitan algunas primas de licencia. Los modelos BYOL para ciertos productos trasladan la propiedad de la licencia al cliente. Las instancias Windows incluyen la licencia dentro de las tarifas horarias en la mayoría de Regions. Mover una carga pesada en licencias a un servicio administrado compatible con código abierto es una decisión legítima de arquitectura de costes cuando las pruebas de compatibilidad la apoyan, igual que el dimensionamiento correcto. El examen espera que las personas candidatas lean el modelo de precios del servicio en el enunciado antes de recomendar un mecanismo de descuento.

El análisis de licencias merece la misma disciplina de medidores que el análisis de cómputo porque las primas de licencia se ocultan dentro de precios horarios donde la ingeniería rara vez mira. Un motor de base de datos con una prima pequeña de instancia en una prueba puede dominar el coste total a forma de producción en E/S y almacenamiento, así que las comparaciones de motores deben incluir el precio del patrón completo de carga incluidas duplicación Multi AZ, réplicas, almacenamiento de copias y transferencia de datos. Los acuerdos BYOL trasladan el coste de licencias a acuerdos propios del cliente cuyos términos de cumplimiento restringen la ubicación en la nube y la movilidad de instancias, lo que puede borrar ahorros aparentes cuando las cargas necesitan moverse entre formas o Regions. Las primas de Windows y Linux comercial dentro de los precios EC2 siguen la misma regla, relevantes cuando un estándar de flota se eligió por familiaridad en lugar de coste total. La migración a motores administrados compatibles con código abierto empieza por tanto con evidencia de compatibilidad, pruebas de patrones de consulta y revisión de obligaciones de licencia; luego se recalcula el precio de toda la pila de medidores. El examen espera que las preguntas de coste se respondan a nivel de coste total de la carga, y los enunciados pesados en licencias son trampas diseñadas para candidatas que optimizan solo la partida de hora de instancia.

### Estrategia de compromisos en todo el entorno

Los compromisos deben seguir un consumo probado y estable a nivel organizativo, visible mediante informes de coste y uso unidos con etiquetas. Los Savings Plans de cómputo y Reserved Instances cubren EC2 y familias relacionadas de cómputo. Las Reserved Instances de RDS descuentan horas de instancia de base de datos por un compromiso de forma. Los precios de almacenamiento de Amazon S3 no tienen un descuento general por compromiso comparable al cómputo, así que el trabajo de coste de almacenamiento sigue el diseño de clase y ciclo de vida en su lugar. Los programas de descuento empresarial y acuerdos privados de precios son constructos negociados cuya implicación de arquitectura es simplemente mantener el consumo en los servicios y Regions comprometidos que cubre el acuerdo.

Los fallos de estrategia reflejan fallos de una sola instancia a escala del entorno. Comprometer con una estructura de cuentas equivocada puede dejar descuentos varados si el uso se mueve entre cuentas sin ajustes de uso compartido entendidos. Comprometer un servicio que la hoja de ruta abandonará desperdicia dinero durante el plazo. Comprar compromisos antes del dimensionamiento correcto y antes de fijar rutas de transferencia de datos descuenta los medidores equivocados. Una cadencia central de revisión recalcula la cobertura por servicio y cuenta, retira compromisos que ya no coinciden con la hoja de ruta, y mantiene cobertura flexible On Demand para crecimiento genuinamente variable. Los registros de decisiones de arquitectura indican qué medidores se comprometen, cuáles permanecen flexibles y por qué.

### Diseñar el consumo para que los precios jueguen a favor

Moldear el consumo es arquitectura. Las ventanas por lotes pueden usar Spot y clases de almacenamiento de menor coste. Los niveles sin estado escalan a cero fuera del horario laboral donde el producto lo permite. Los servicios sin servidor eliminan coste inactivo para cargas de eventos con picos al precio de economía por solicitud con tasas altas constantes, así que el punto de cruce se calcula desde el volumen de solicitudes en lugar de suponerse. El diseño de transferencia de datos, tratado en las próximas lecciones, importa a menudo más que los descuentos de instancias para sistemas pesados en datos. El coste de observabilidad también pertenece a la revisión, porque el registro de alto volumen y la retención de métricas son costes legítimos pero no gestionados.

La previsión cierra el bucle. Los presupuestos con alertas capturan consumo desbocado antes de fin de mes. La detección de anomalías marca picos por servicio, cuenta y etiqueta. Los informes de showback usando etiquetas CUR atribuyen precios efectivos con descuento a equipos, lo que cambia el comportamiento de forma más fiable que las charlas sobre desperdicio. La respuesta profesional de precios cubre por tanto mucho más que EC2: elección de motor consciente de licencias, medidores por servicio, cobertura organizativa de compromisos, moldeado de consumo y observabilidad financiera, cada uno revisado en una cadencia.

## Cómo funciona en la práctica

Reconstruya la revisión de la factura desde datos de coste y uso por medidor de servicio y etiqueta. El bloque de comandos consulta coste por servicio para la revisión de compromisos.

```bash
aws ce get-cost-and-usage --time-period Start=2026-11-01,End=2026-12-01 --granularity MONTHLY --metrics UnblendedCost --group-by Type=DIMENSION,Key=SERVICE --region us-east-1
```

Paso 1: exporte informes de coste y uso y descomponga el gasto por medidor de servicio: horas de cómputo, horas y E/S de bases de datos, almacenamiento por clase, solicitudes, transferencia de datos saliente, procesamiento NAT y uso de balanceadores. Nombre los cinco medidores principales por cuenta.

Paso 2: para bases de datos pesadas en licencias, pruebe una ruta de migración a Aurora o compatible con código abierto en staging con comprobaciones completas de compatibilidad de aplicación y rendimiento. Valore el movimiento por coste total de medidores, no solo por horas de instancia.

Paso 3: calcule la cobertura de compromisos por servicio desde uso estable, compre centralmente para la organización, y confirme la aplicación de descuentos entre cuentas en la factura. Retire o evite compromisos para servicios en la hoja de ruta de salida.

Paso 4: fije presupuestos y alertas de anomalías por cuenta y etiqueta, publique showback con precios efectivos, y revise medidores trimestralmente cuando cambios de arquitectura muevan consumo entre servicios.

### Comparación

| Medidor de coste | Palanca principal de diseño | Encaje de compromiso |
| --- | --- | --- |
| Horas de instancia de cómputo | Dimensionamiento correcto y mezcla de modelos de compra | Savings Plans o Reserved para línea base probada |
| Horas, almacenamiento y E/S de bases de datos | Elección de motor, opciones Aurora, dimensionamiento de instancias | RDS Reserved para formas estables de base de datos |
| Volumen y solicitudes de almacenamiento | Diseño de clase y ciclo de vida | Sin compromiso amplio, disciplina de clase en su lugar |
| Transferencia de datos y procesamiento NAT | Diseño de rutas con endpoints y caché | Fije rutas antes de comprometer cualquier otra cosa |
| Solicitudes y GB segundos en sin servidor | Volumen de solicitudes y dimensionamiento de memoria | Análisis de cruce de cómputo, no migración ciega |

:::predict Una base de datos funciona de manera continua con demanda predecible, mientras que una flota de desarrollo solo se usa durante el horario laboral y puede detenerse. ¿Qué plan de compra se ajusta mejor a estas pruebas?
Evalúe un compromiso para la línea base estable de la base de datos después de confirmar el motor, la región y el dimensionamiento. Programe la detención de la flota de desarrollo fuera del horario laboral y mida la reducción del uso antes de adquirir otro compromiso.
:::

:::warning Errores comunes
- Descontar horas EC2 mientras los precios de bases de datos pesadas en licencias dominan la factura sin tocarse.
- Comprometer un servicio que la hoja de ruta del producto abandona el año que viene.
- Optimizar precio de instancia ignorando medidores de transferencia de datos y procesamiento NAT.
- Dejar descuentos varados en cuentas cuyo uso se movió, sin revisión de cobertura.
- Migrar a sin servidor por eslogan sin calcular el cruce de volumen de solicitudes.
:::

:::exam-lens Enfoque del examen
- Lea el medidor de precios de cada servicio antes de elegir una palanca.
- Incluya elecciones de motor conscientes de licencias en la arquitectura de costes.
- Comprometa centralmente frente a uso estable probado por servicio.
- Moldee consumo por ciclo de vida, escalado a cero y patrones por lotes.
- Revise cobertura, desperdicio y medidores principales en cadencia trimestral.
:::

## Resumen

- Servicios distintos cobran con medidores distintos.
- El coste de licencias puede dominar el coste total de una base de datos.
- Los compromisos siguen medidores estables probados, revisados por servicio.
- La transferencia y el procesamiento NAT son diseños de coste de primer orden.
- El showback con precios efectivos cambia el comportamiento de los equipos.
