---
id: sap-l-3.1
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-3.1
lang: es
title: 'Diseño según modelos de precios de AWS para cómputo: On-Demand, Reserved, Savings Plans y Spot'
summary: On-Demand compra flexibilidad; los compromisos compran líneas base con descuento. Spot solo es seguro donde la interrupción está diseñada.
  Savings Plans comprometen dólares de cómputo; Reserved Instances comprometen formas. El dimensionamiento correcto debe preceder al compromiso
  o los descuentos fijan el desperdicio. La cobertura y el desperdicio son métricas recurrentes de gobernanza.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/savingsplans/latest/userguide/what-is-savings-plans.html
  title: What are Savings Plans (AWS)
  checked: 2026-12-10
  expect:
  - savings plans
- url: https://aws.amazon.com/ec2/pricing/on-demand/
  title: Amazon EC2 On-Demand pricing (AWS)
  checked: 2026-12-10
  expect:
  - on-demand
  - pricing
- url: https://aws.amazon.com/pricing/
  title: AWS pricing (AWS)
  checked: 2026-12-10
  expect:
  - pricing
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
Una plataforma ejecuta 120 instancias EC2 en línea base estable más un lote nocturno que sube a 300. Cada instancia es On-Demand, finanzas pregunta por qué la línea base estable paga precio completo por años de uso predecible, y un intento de ahorrar moviendo todo a Spot causó fallos en lotes durante interrupciones de capacidad. Usted necesita un diseño de compra de cómputo que ajuste el compromiso a la predictibilidad y el riesgo de capacidad a la tolerancia de la carga.
:::

## Lo que necesita saber

### Modelos de precios como asignación de riesgo

Los precios On-Demand cobran por segundo u hora sin compromiso, lo que encaja en picos impredecibles, experimentos de corta duración y cargas cuya forma aún se está aprendiendo. Reserved Instances comprometen una configuración concreta de instancia en una Region durante uno o tres años a cambio de un descuento, con opciones de flexibilidad regional y variantes convertibles que cambian familia o tamaño. Savings Plans comprometen una cantidad en dólares por hora de uso elegible de cómputo durante uno o tres años en lugar de una forma concreta de instancia, aplicando descuentos automáticamente entre familias, tamaños y Regions dentro del ámbito del servicio. Spot Instances usan capacidad disponible con descuentos profundos con avisos de interrupción cuando se reclama capacidad, lo que encaja en trabajo tolerante a fallos, sin estado y por lotes que puede guardar puntos de control o reiniciar.

La pregunta de arquitectura es la predictibilidad. La carga de línea base que corre cada hora del año es la candidata al compromiso, porque un compromiso no usado desperdicia dinero exactamente como las instancias inactivas. La carga variable pertenece a On-Demand o Spot según la tolerancia a interrupciones. Las cargas nuevas o que cambian rápido deben probar su forma en On-Demand antes de comprometerse, porque un compromiso de tres años con la familia equivocada fija el desperdicio. Savings Plans reducen el riesgo de forma frente a Reserved Instances clásicas porque el cómputo puede moverse entre familias y tamaños bajo el compromiso, aunque aún exigen una previsión de utilización. El examen evalúa esta correspondencia entre forma de carga y modelo de precios, no el porcentaje de descuento.

La aritmética de cobertura de compromisos merece un hábito concreto porque los porcentajes engañan cuando se leen sin las horas subyacentes. La cobertura responde qué parte del uso elegible descontó un compromiso, mientras el desperdicio responde qué parte del compromiso quedó sin usar, y ambos números se necesitan antes de elogiar o alarmarse. Un plan al cien por cien de cobertura con veinte por ciento de desperdicio compró demasiado compromiso para la línea base real, mientras un noventa por ciento de cobertura con cero desperdicio puede ser el punto económico correcto donde el uso restante permanece flexible para crecer. El movimiento de familias de instancias tras la compra complica más la lectura, ya que Savings Plans siguen cómputo elegible entre formas mientras las formas rígidas Reserved dejan descuentos varados cuando los equipos redimensionan. Las revisiones trimestrales recalculan por tanto cobertura y desperdicio por cuenta y prevén la forma de los próximos trimestres desde partidas de la hoja de ruta como migraciones a contenedores, lanzamientos de productos nuevos y retiradas. La centralización de la autoridad de compra importa aquí porque una compra entusiasta de tres años en una sola cuenta puede dejar varado más dinero del que un programa diligente de dimensionamiento correcto ahorra en un año. El artefacto de gobernanza es una previsión viva ligada a etiquetas, para que las decisiones de producto vean precios efectivos en lugar de tarifas de catálogo.

### Dimensionamiento correcto antes de comprometerse

Un compromiso aplicado a instancias sobredimensionadas descuenta desperdicio en lugar de eliminarlo. El dimensionamiento correcto usa la utilización de CloudWatch y recomendaciones estilo Trusted Advisor o Compute Optimizer de AWS para elegir familias de instancias que coincidan con comportamiento de CPU, memoria y red, incluidas instancias basadas en Graviton donde la compatibilidad Linux ARM permite menor coste por rendimiento. Los costes adjuntos de almacenamiento y red siguen a las elecciones de instancia, así que una instancia menor con volúmenes EBS dimensionados correctamente elimina desperdicio en varias partidas. La previsión bidireccional importa: los planes de crecimiento aumentan el compromiso seguro, mientras una migración planeada a contenedores o sin servidor reduce el uso futuro de EC2 y argumenta a favor de Savings Plans flexibles frente a formas Reserved rígidas.

Las opciones de compra interactúan con patrones de arquitectura. Los grupos de Auto Scaling pueden mezclar capacidad base On-Demand con capacidad Spot para ráfagas, diversificada entre tipos de instancia y zonas para que una reclamación de un pool Spot no vacíe el grupo. Los sistemas por lotes diseñan puntos de control y reintentos idempotentes para que las interrupciones Spot desperdicien minutos en lugar de trabajos. Los niveles web sin estado incluso pueden correr en gran medida en Spot cuando se combinan con mínimos On-Demand y sustitución rápida. El patrón erróneo en el escenario es pensar en un solo modelo: todo Spot rompe servicios predecibles, todo On-Demand sobrepaga la línea base. Los diseños profesionales dividen la flota por tolerancia y prevén cada porción por separado.

### Previsión y gobernanza de compromisos

Las decisiones de compromiso necesitan una previsión fundamentada en datos de uso. Los informes de coste y uso con identificadores de instancia muestran horas reales por familia, tamaño, Region y etiqueta, lo que apoya un cálculo de utilización y cobertura: qué porcentaje del uso estable cubriría un compromiso propuesto, y qué desperdicio aparece si cae la demanda. Las revisiones de reequilibrio trimestrales ajustan compromisos al evolucionar el entorno. Los descuentos propios aplicados automáticamente a nivel de factura deben ser visibles en la asignación de costes para que los equipos vean precios efectivos, porque en caso contrario los números de facturación interna engañan las decisiones de producto.

Las barandillas evitan la proliferación de compromisos. La autoridad de compra reside en el equipo central de plataforma bajo SCP o políticas de IAM que las cuentas de carga no pueden usar para comprar compromisos de tres años a la ligera. Las alarmas se disparan cuando cae la cobertura, cuando crece el desperdicio por compromiso no usado, o cuando un equipo lanza flotas On-Demand grandes fuera del modelo. Los registros de arquitectura indican la línea base supuesta, la tolerancia a interrupciones por carga, y la fecha de revisión. El examen espera que las personas candidatas recomienden On-Demand para formas de aprendizaje y con picos, compromisos para líneas base probadas, y Spot solo donde el tratamiento de interrupciones está diseñado, con dimensionamiento correcto realizado antes de cualquier compra de compromiso.

## Cómo funciona en la práctica

Divida la flota: comprometa la línea base probada con Savings Plans, mantenga la ráfaga en On-Demand, y mueva lotes con puntos de control a Spot diversificado. El bloque de comandos crea una forma de grupo de Auto Scaling que mezcla opciones de compra mediante ajustes estilo proveedor de capacidad.

```bash
aws autoscaling create-auto-scaling-group --auto-scaling-group-name orders-web --min-size 20 --max-size 120 --desired-capacity 40 --vpc-zone-identifier subnet-111aaa,subnet-222bbb --region us-east-1
```

Paso 1: exporte noventa días de uso de instancias desde informes de coste por familia, tamaño y etiqueta. Identifique la línea base estable que corrió continuamente, el patrón predecible por lotes, y los picos verdaderos que duraron horas.

Paso 2: dimensione correctamente primero la línea base, incluida una prueba piloto de Graviton para cargas Linux compatibles, y confirme el rendimiento en staging. Dimensione el compromiso de Savings Plans a la línea base probada con un objetivo de cobertura que tolere error de previsión.

Paso 3: mantenga el nivel web sin estado en una mezcla de capacidad base comprometida y ráfaga On-Demand, escalando por seguimiento de objetivo. Restablezca el experimento fallido de todo Spot: los lotes pasan a Spot solo con puntos de control, pools diversificados de instancias y lógica de reintento, con respaldo On-Demand para trabajos críticos de plazo.

Paso 4: centralice la autoridad de compra, alarme sobre cobertura y desperdicio, y revise el compromiso trimestralmente frente a migraciones a contenedores o sin servidor que cambien la forma EC2.

### Comparación

| Forma de carga | Modelo de precios | Requisito de diseño |
| --- | --- | --- |
| Desconocida o con picos, corta duración | On-Demand | Sin compromiso hasta probar la forma |
| Línea base estable durante un año o más | Savings Plans o Reserved Instances | Previsión dimensionada correctamente con objetivo de cobertura |
| Trabajo interrumpible sin estado o por lotes | Spot Instances | Puntos de control, reintentos y pools diversificados |
| Nivel web mixto | Línea base comprometida más ráfaga On-Demand | Auto Scaling entre zonas en un nivel sin estado |
| Formas de instancia que cambian rápido | Savings Plans frente a formas Reserved rígidas | Flexibilidad entre familia, tamaño y Region |

:::predict Una revisión de ajuste de capacidad muestra que una flota de cómputo ha funcionado cerca de la misma línea base durante seis meses, pero el compromiso propuesto cubre el pico y se prevé cambiar los tamaños de las instancias recientes. ¿A qué debería comprometerse ahora el comprador?
Comprométase solo con la línea base estable medida después del ajuste de capacidad y la revisión de compatibilidad. Mantenga el pico incierto en capacidad flexible On-Demand y vuelva a evaluar la cobertura después del cambio de instancias, en vez de fijar el pico actual.
:::

```oca-lab
{
  "id": "sap-l-3.1-branch",
  "type": "branch",
  "title": "Elegir el alcance del compromiso",
  "prompt": "Revise las pruebas en cada punto de decisión y elija la acción que corresponda.",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Los datos de costos muestran una línea base estable, un pico estacional y un próximo cambio de familia de instancias. ¿Qué decisión de compra debería aprobar el responsable de FinOps para esta revisión?",
      "choices": [
        {
          "label": "Comprometerse con la línea base estable ajustada y cubrir con flexibilidad la demanda máxima incierta hasta medir el cambio de familia.",
          "verdict": "best",
          "outcome": "La compra cubre la demanda estable medida sin pagar tarifas de compromiso por un pico estacional.",
          "explain": "Mantener flexible el pico incierto y volver a revisar el compromiso después de medir el cambio de familia de instancias.",
          "next": "second"
        },
        {
          "label": "Comprometerse con el pico actual usando reservas rígidas de instancias antes de validar el cambio de familia previsto.",
          "verdict": "avoid",
          "outcome": "La reserva fijaría capacidad de pico mientras la demanda y el ajuste a la familia de instancias siguen siendo inciertos.",
          "explain": "Una configuración rígida puede dejar compromiso sin usar después del ajuste de capacidad o la migración; primero verifique la línea base y la compatibilidad."
        }
      ]
    },
    "second": {
      "prompt": "El ajuste de capacidad redujo la línea base estable y el uso se mantiene por debajo de la previsión original. ¿Qué debe comprobar el responsable antes de renovar la cobertura?",
      "choices": [
        {
          "label": "Vuelva a calcular la cobertura a partir del uso actual y la compatibilidad, y comprométase solo con la línea base verificada.",
          "verdict": "best",
          "outcome": "La compra revisada refleja la línea base estable más pequeña y la compatibilidad actual de la familia.",
          "explain": "Use las pruebas actuales de uso y compatibilidad antes de renovar un compromiso; mantenga flexible la demanda incierta."
        },
        {
          "label": "Renovar el compromiso previsto original sin comprobar el uso actual ni el ajuste a la familia de instancias.",
          "verdict": "avoid",
          "outcome": "Esto renovaría capacidad que el ajuste de capacidad ya mostró que quizá no se necesita.",
          "explain": "La previsión original es anterior a la reducción medida y al cambio de familia previsto, por lo que no es una base sólida para renovar."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Comprometer tres años con instancias sobredimensionadas y descontar desperdicio a escala.
- Ejecutar servicios predecibles con estado en Spot sin tratamiento de interrupciones.
- Comprar formas Reserved rígidas para una flota a punto de migrar a contenedores.
- Mezclar modelos de compra sin leer la utilización por familia y etiqueta desde datos de coste.
- Permitir que cada cuenta compre compromisos sin revisión central de cobertura ni desperdicio.
:::

:::exam-lens Enfoque del examen
- Asigne modelos de precios según predictibilidad y tolerancia a interrupciones.
- Dimensione correctamente antes de comprometerse, incluidas opciones Graviton donde sean compatibles.
- Use Savings Plans para compromiso flexible de línea base y Spot para tolerancia a fallos diseñada.
- Prevea cobertura desde datos de coste y uso y revise trimestralmente.
- Centralice la autoridad de compra y alarme sobre cobertura y desperdicio.
:::

## Resumen

- On-Demand compra flexibilidad; los compromisos compran líneas base con descuento.
- Spot solo es seguro donde la interrupción está diseñada.
- Savings Plans comprometen dólares de cómputo; Reserved Instances comprometen formas.
- El dimensionamiento correcto debe preceder al compromiso o los descuentos fijan el desperdicio.
- La cobertura y el desperdicio son métricas recurrentes de gobernanza.
