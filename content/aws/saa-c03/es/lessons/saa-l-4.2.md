---
id: saa-l-4.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.2]
lang: es
title: "Cómputo optimizado en costes: opciones de compra, Spot, Savings Plans y dimensionamiento"
summary: "Elija una opción de compra EC2 a partir de una demanda medida y distinga un compromiso de precio de una garantía de capacidad."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["compute savings plans", "ec2 instance savings plans", "fargate"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html
    title: "Using the Savings Plans utilization report"
    checked: 2026-12-23
    expect: ["utilization", "commitment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html
    title: "AWS CLI reference: get-savings-plans-utilization"
    checked: 2026-12-23
    expect: ["--time-period", "usedcommitment"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/spot-instance-termination-notices.html
    title: "Spot Instance interruption notices"
    checked: 2026-12-23
    expect: ["two minutes", "hibernation"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-reserved-instances.html
    title: "Reserved Instances for Amazon EC2 overview"
    checked: 2026-12-23
    expect: ["billing discount", "reserved instances"]
  - url: https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/ec2-capacity-reservations.html
    title: "Amazon EC2 On-Demand Capacity Reservations"
    checked: 2026-12-23
    expect: ["availability zone", "capacity reservation"]
  - url: https://docs.aws.amazon.com/compute-optimizer/latest/ug/what-is-compute-optimizer.html
    title: "What is AWS Compute Optimizer?"
    checked: 2026-12-23
    expect: ["recommendations", "utilization metrics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Tres cargas de cálculo aparecen en una sola factura
Un editor mantiene una flota web EC2 toda la semana, añade trabajadores durante lanzamientos de libros y ejecuta trabajos de renderizado que pueden reanudarse desde puntos de control. El entorno de preproducción también funciona de noche cuando nadie lo usa. Finanzas pregunta qué gasto puede comprometer el equipo y qué costes pueden bajar con la demanda. El ticket de operaciones exige demostrar que el tráfico del lanzamiento y el plazo del renderizado siguen cumpliéndose después del cambio.
:::

## Medir la demanda de referencia antes de cambiar la compra

Enumere el uso por hora y por mes para cada carga. Separe el cálculo estable y apto de la utilización variable. Use recomendaciones de AWS Compute Optimizer y datos de CloudWatch para detectar recursos sobredimensionados. Revise siempre las métricas y el periodo de observación. Una instancia con una media mensual baja todavía puede tener el tamaño correcto si atiende un pico recurrente de una hora. Mida latencia, rendimiento y presión sobre los recursos durante el pico con la mezcla real de solicitudes. Dimensione primero la carga para que el compromiso propuesto cubra los recursos que el equipo espera conservar.

Si la flota de preproducción solo atiende horas laborables programadas, revise las horas automáticas de inicio y parada y asigne un responsable a cada excepción. Detener una instancia EC2 puede suspender el cargo de cómputo de la instancia, mientras que otros recursos, como los volúmenes EBS, siguen facturándose. Puede que preproducción necesite ejecutar un lote o una prueba durante la noche. Compruebe que el horario permite esos trabajos, documente la zona horaria y verifique que la prueba crítica pueda terminar a tiempo. Revise el almacenamiento huérfano y otros recursos por separado.

| Demanda o restricción | Opción | Verificación |
|---|---|---|
| Cómputo incierto o de corta duración | On-Demand | Uso real por hora y aparición de una base recurrente |
| Gasto previsible aunque cambien la familia de instancia o la Región | Compute Savings Plans | Gasto apto y utilización bajo el compromiso horario |
| Uso estable de una familia EC2 en una Región | EC2 Instance Savings Plans | Ámbito de instancias coincidentes y efecto de migraciones previstas sobre la base |
| Configuraciones coincidentes con un compromiso EC2 existente | Reserved Instance EC2 aplicable | Atributos de facturación y ámbito regional o zonal |
| Trabajadores tolerantes a interrupciones | Instancias EC2 Spot | Recuperación desde puntos de control y diversidad de capacidad |
| Capacidad disponible garantizada para atributos EC2 concretos en una AZ | On-Demand Capacity Reservation correspondiente | Capacidad disponible, ubicación y requisitos de recuperación |

## Separar el descuento de la reserva de capacidad

Compute Savings Plans cubren uso apto de EC2, Fargate y Lambda bajo un compromiso de gasto por hora durante el plazo elegido. EC2 Instance Savings Plans se limitan a una familia de instancias y una Región seleccionadas. El plan puede aplicar tarifas con descuento cuando sus condiciones coinciden con el uso. Si disminuye el uso apto, la parte no utilizada del compromiso sigue siendo un coste. Empiece el modelo con la base que el editor espera mantener durante las horas de baja demanda y compare qué quedaría al precio On-Demand durante un lanzamiento. Incluya en la previsión un posible cambio de familia o Región.

Savings Plans aplica tarifas al uso apto. Reserve aparte capacidad real en una AZ si el editor debe poder iniciar una configuración EC2 concreta durante una recuperación. On-Demand Capacity Reservation es un mecanismo de capacidad con atributos de instancia específicos. Una EC2 Zonal Reserved Instance puede incluir una reserva de capacidad para su ámbito coincidente, mientras que una Regional Reserved Instance ofrece el beneficio de facturación sin reservar capacidad en una AZ concreta. Antes de usar un mecanismo para cumplir el objetivo de otro, confirme los compromisos actuales de la cuenta, los requisitos de disponibilidad y las reglas de coincidencia de instancias.

En un cálculo de entrenamiento, suponga que el equipo considera un compromiso horario de 10 unidades monetarias y usa 9,8 con las tarifas de Savings Plans en una hora. La utilización es del 98 por ciento. Esta cifra no indica qué proporción del uso apto total recibió un descuento. La cobertura responde a esa otra pregunta. Una utilización alta del compromiso puede coexistir con bastante uso apto facturado a precio On-Demand. Supervise ambos informes y guarde las hipótesis de uso por carga junto al cálculo. El equipo puede elegir una base menor y aceptar deliberadamente que el pico quede sin cubrir.

## Consultar la utilización de un periodo de informe real

La [guía de utilización de Savings Plans](https://docs.aws.amazon.com/savingsplans/latest/userguide/ce-sp-usingPR.html) explica cómo se mide el porcentaje. La [referencia de utilización de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ce/get-savings-plans-utilization.html) define el periodo y los campos de respuesta. La consulta de solo lectura siguiente proyecta valores agregados de un intervalo de entrenamiento. Use una cuenta de informes de costes y un perfil autorizado para Cost Explorer. Actualice los límites a un periodo completado dentro del historial admitido por la API. La fecha inicial se incluye y la fecha final se excluye.

```bash
aws ce get-savings-plans-utilization \
  --time-period Start=2026-12-01,End=2026-12-08 \
  --query 'Total.Utilization.{Used:UsedCommitment,Unused:UnusedCommitment,Percent:UtilizationPercentage}' \
  --output json
```

Registre si los datos de la cuenta seleccionada incluyen a otros equipos y a todos los servicios AWS aplicables. Un agregado puede parecer saludable aunque la carga web haya disminuido y el consumo de otro servicio use el compromiso restante. En la revisión, identifique qué cubre realmente el compromiso y si se espera que ese consumo continúe. Compare periodos consecutivos con el mismo alcance de informe. La consulta del ejercicio solo lee cifras; no crea, compra ni modifica un compromiso tarifario.

## Ensayar una interrupción de Spot y medir el coste por resultado

Use Spot para trabajos de renderizado que puedan detenerse y reanudarse. Guarde puntos de control en almacenamiento duradero y compruebe que una instancia de sustitución pueda leerlos. Si la planificación lo permite, prefiera varios tipos de instancia compatibles y grupos de capacidad, para que una interrupción en un grupo no detenga toda la cola. EC2 suele enviar un aviso dos minutos antes de detener o terminar una instancia Spot. Si se selecciona la hibernación, esta empieza de inmediato. La política de puntos de control no debe depender de recibir un aviso con tiempo suficiente.

Para un ensayo de entrenamiento, simule la pérdida de un trabajador a mitad de una tarea de codificación. Compruebe que el siguiente trabajador restaure el último punto de control y produzca el mismo resultado final que el trabajo sin interrupciones. Mida el tiempo empleado en repetir trabajo y la espera hasta que haya otro trabajador. Una tarifa unitaria inferior sigue siendo una mala elección si los reinicios repetidos hacen imposible cumplir el plazo. Mantenga capacidad estable adecuada para las solicitudes o tareas que no toleren interrupciones.

Para migrar a AWS Graviton, pruebe la arquitectura de la aplicación y sus dependencias de compilación antes de estimar el ahorro. Para migrar a Lambda o Fargate, compare el tiempo, los recursos, el número de solicitudes y los requisitos de capacidad de la misma carga. Incluya en la comparación los objetivos de servicio y las ventanas de cambio. El cálculo de coste resulta útil si puede verificarse con una carga representativa completada y su consumo correspondiente.

:::exam-lens Relacionar el uso previsible, la tolerancia a interrupciones y la capacidad
Compare el uso estable real con el compromiso comercial. Use Spot cuando el trabajo pueda reanudarse y mida ese comportamiento. Si el escenario requiere capacidad AWS en una AZ concreta, compruebe explícitamente el mecanismo aplicable de garantía de capacidad.
:::

## Revisar las decisiones de compra según las fechas contractuales

Anote la fecha de retirada de la aplicación actual, cualquier migración prevista y la fecha en que Finanzas espera aprobar la compra. Prevea el uso cubierto durante el periodo de solapamiento. Vuelva a calcular la utilización esperada cuando desaparezca el entorno antiguo para que un pico temporal de migración no impulse un compromiso plurianual. Documente la demanda que todavía necesita una reserva de capacidad aunque se revise el compromiso financiero.
