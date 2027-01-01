---
id: crisc-l-3C1
exam: crisc
lang: es
title: "Planes de acción de riesgo: de la respuesta aceptada a la evidencia con fecha"
summary: "Muestra cómo convertir una respuesta de riesgo seleccionada en un plan accionable con dueños, hitos, dependencias y evidencia, y cómo validar el trabajo antes de cerrar el riesgo."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El compromiso de bombas de infusión de Lakeside Health Network

El registro de riesgos de Lakeside Health Network indica que 400 bombas de infusión ejecutan un sistema operativo sin soporte y no pueden recibir actualizaciones de seguridad del proveedor sin una validación clínica. El dueño del riesgo seleccionó la mitigación y firmó la entrada hace seis meses, pero la entrada contiene solo una línea: parchar las bombas. El regulador pide evidencia de que el plan avanza, y la directora de operaciones clínicas dice que nadie le ha indicado qué bombas van primero ni quién las desconectará. El equipo de riesgos tiene dos semanas para convertir la decisión en un plan que la organización pueda ejecutar e informar.

:::

## Una decisión de respuesta todavía no es un plan

El glosario de ISACA define el tratamiento del riesgo como elegir y aplicar medidas que cambian el riesgo. Muchos equipos se detienen después de la selección. Registran mitigar en el registro y dan el trabajo por hecho. La implementación es donde vive el plan, y un plan necesita más que un verbo.

Un plan de acción de riesgo traduce una respuesta elegida en una secuencia de compromisos: qué se hará, por quién, para cuándo, con qué recursos y cómo se verificará la finalización. Se sitúa entre la decisión de riesgo y el trabajo operativo. Sin él, el dueño del riesgo hizo una promesa que la organización no puede seguir, y el dueño del control tiene trabajo que nadie programó.

Para Lakeside, la respuesta es la mitigación mediante una actualización con soporte del proveedor y una red segmentada para las bombas restantes. Esa decisión es razonable. El plan debe responder las preguntas que el regulador realmente formula: cuántas bombas están en alcance, cuál es la secuencia, quién es dueño de cada paso, cuándo llega cada hito y qué evidencia mostrará que el riesgo bajó.

## Los campos que hacen accionable un plan

Un plan de acción de riesgo puede ser una página o un conjunto de registros vinculados. El formato importa menos que los campos. La tabla siguiente enumera el contenido mínimo.

| Campo | Pregunta que responde | Ejemplo de Lakeside |
|---|---|---|
| Referencia de riesgo | ¿Qué riesgo se está tratando? | Entrada del registro de riesgos por sistemas operativos de bombas sin soporte |
| Respuesta y alcance | ¿Qué tratamiento se eligió y qué cubre? | Actualizar 280 bombas, segmentar 120 que no se pueden actualizar |
| Acciones e hitos | ¿Qué pasos llevan al resultado? | Validación del proveedor, sala piloto, calendario clínico, segmentación de red |
| Dueño por acción | ¿Quién responde por cada paso? | Ingeniería clínica para la actualización, equipo de red para la segmentación |
| Fechas de vencimiento | ¿Cuándo vence cada hito? | Piloto en 90 días, actualización completa en 9 meses |
| Dependencias | ¿Qué debe ocurrir primero? | Validación del proveedor, capacitación clínica, reserva de bombas de repuesto |
| Recursos | ¿Qué presupuesto y personal están comprometidos? | Solicitud de capital y horas de enfermería de reemplazo |
| Evidencia y criterios de cierre | ¿Cómo se demostrará la finalización? | Informe de inventario, registros de prueba, escaneo de segmentación |

A un plan le falta alguno de estos campos y tiende a estancarse de manera predecible. Sin dueño, nadie programa el trabajo. Sin dependencia, el equipo descubre demasiado tarde que la validación del proveedor no está completa. Sin evidencia, el cierre se convierte en una discusión sobre si el trabajo ocurrió.

## Hitos, dependencias y el plan de acción e hitos

NIST SP 800-37 describe un plan de acción e hitos como una herramienta para dar seguimiento al trabajo pendiente. En el marco de gestión de riesgos, el plan registra una debilidad o deficiencia, los hitos para abordarla, los recursos necesarios y el estado. Apoya al funcionario autorizador y a la función ejecutiva de riesgo a decidir si un sistema puede seguir operando con brechas conocidas.

No toda acción de riesgo es un plan de acción e hitos formal. Un plan de acción e hitos suele estar vinculado a una deficiencia de control o a un hallazgo de evaluación, mientras que un plan de acción de riesgo puede cubrir cualquier respuesta seleccionada, incluida la evitación o la transferencia del riesgo. Los conceptos se superponen en la práctica: ambos convierten un hallazgo en trabajo con fecha, un dueño y un estado.

El hito es la unidad que hace visible el progreso. Implementar MFA no es un hito; pilotar MFA en 40 cuentas privilegiadas antes del 15 de marzo, con un registro de prueba para cada cuenta, es un hito. Los buenos hitos son binarios y tienen evidencia. Están hechos o no están hechos, y alguien puede verificarlo. Un plan con diez acciones vagas no se puede informar, mientras que un plan con cuatro hitos claros puede mostrar exactamente dónde está atascado.

Las dependencias merecen su propia línea porque son donde los planes se retrasan. La actualización de Lakeside depende de la validación del proveedor del modelo de bomba, la capacitación clínica del personal de sala y una reserva de bombas de repuesto para cubrir el tiempo de inactividad. Cada dependencia tiene una fecha y un dueño. Cuando la validación del proveedor se retrasa dos semanas, el plan muestra si la fecha del piloto se ve afectada en lugar de descubrirlo el mismo día.

## Propiedad: dueño del riesgo, dueño del control, dueño de la acción

El glosario de ISACA define al dueño del riesgo como la persona a la que la organización ha confiado la autoridad para tomar decisiones basadas en el riesgo y la responsabilidad por ellas. Un dueño del control es la persona a quien se asigna autoridad y responsabilidad para las decisiones relacionadas con el control. Un dueño de la acción es la persona que realiza una tarea. Los tres roles pueden recaer en la misma persona en una organización pequeña, pero las distinciones importan cuando un plan cruza departamentos.

El dueño del riesgo posee la decisión y el riesgo residual. Para Lakeside, es el director médico de información, que puede decidir si acepta el riesgo restante en las 120 bombas que no se pueden actualizar. El dueño del control posee el control operativo, como la regla de segmentación de red o el paso de verificación de parches. El dueño de la acción posee el hito, como el líder de ingeniería clínica que programa el piloto.

Un plan sin un dueño del riesgo nombrado es un huérfano. Cuando un hito se retrasa, no hay nadie con autoridad para cambiar la secuencia, financiar una solución alternativa o escalar la decisión. NIST SP 800-39 describe un programa coordinado que abarca la organización y gobierna cómo se gestiona el riesgo de seguridad de la información. Ese programa funciona cuando cada nivel sabe qué decisiones posee: el dueño del riesgo acepta o escala, el dueño del control opera y el dueño de la acción informa el progreso.

## Validación y cierre

El paso final es la validación. El temario de este dominio pide a los profesionales confirmar que las respuestas de riesgo se llevaron a cabo como describen los planes de acción de riesgo. La validación no es un informe de estado del dueño de la acción. Es una verificación de que la acción planificada ocurrió, de que existe la evidencia y de que el riesgo residual está dentro de la tolerancia.

Una prueba de cierre práctica tiene cuatro partes:

1. Confirmar que cada hito tiene la evidencia declarada, como un registro de prueba o un informe de inventario.
2. Confirmar que el control opera como se diseñó después del cambio, mediante una muestra pequeña o una verificación del sistema.
3. Volver a puntuar el riesgo con el nuevo control en su lugar y comparar el riesgo residual con la tolerancia al riesgo.
4. Registrar la decisión de cerrar, aceptar o extender, con el nombre del dueño del riesgo y la fecha.

Si el riesgo residual sigue por encima de la tolerancia, el plan no se cierra. Puede pasar a otra respuesta, como la aceptación del riesgo con una decisión documentada del dueño del riesgo, o la evitación del riesgo retirando el servicio. Cerrar un plan porque el proyecto salió a producción es una falla común. Salir a producción es un hito de acción; la reducción del riesgo es el resultado que el plan existe para lograr.

:::warning Un plan que informa el porcentaje completado

El porcentaje completado oculta el hecho que un comité de riesgos necesita: qué hito está atrasado y qué significa para el riesgo. Informe los hitos como hechos, en curso o atrasados, con la evidencia y la próxima fecha de decisión. Si un plan lleva dos trimestres con un 80 por ciento completado, el 20 por ciento restante es el riesgo.

:::

## Ejemplo trabajado: el plan de bombas de Lakeside

El equipo de riesgos reescribe la entrada de una línea en cuatro hitos y una puerta de decisión.

| Hito | Dueño | Vencimiento | Evidencia | Dependencia |
|---|---|---|---|---|
| Validación del proveedor para dos modelos de bomba | Ingeniería clínica | 45 días | Carta del proveedor y resumen de pruebas | Calendario del proveedor |
| Actualización piloto en una sala de 20 camas | Ingeniería clínica | 90 días | Registro de actualización y visto bueno clínico | Validación, reserva de bombas de repuesto |
| Segmentar 120 bombas no actualizables | Equipo de red | 120 días | Escaneo de segmentación y revisión de reglas de firewall | Lista de activos |
| Actualización completa de 280 bombas | Ingeniería clínica | 9 meses | Informe de inventario y lista de excepciones | Resultados del piloto, capacitación |

El plan incluye una puerta de decisión a los 120 días. Si la validación del proveedor se retrasa o el piloto muestra riesgo clínico, el dueño del riesgo debe elegir entre extender el cronograma, aceptar el riesgo en un conjunto definido de bombas o evitar el riesgo reemplazando los modelos afectados. Esa puerta da al comité una decisión que tomar en lugar de una actualización de estado que recibir.

En la puerta del día 120, la validación del proveedor había llegado dos semanas tarde, en el día 59, y el piloto había pasado en el día 90. El dueño del riesgo extiende la actualización completa un mes y mantiene el hito de segmentación en el cronograma. El riesgo residual se vuelve a puntuar después de la segmentación, y las 120 bombas pasan de alto a medio porque el control de red reduce la probabilidad de explotación. El riesgo restante sigue abierto hasta que se cierra la actualización completa.

:::exam-lens Convertir una respuesta de riesgo en un plan accionable

Una respuesta de riesgo seleccionada necesita un plan accionable, y ese plan difiere de una entrada del registro de riesgos, de un cronograma de proyecto y de una nota de cierre. Un escenario puede describir una respuesta registrada sin dueño ni fecha, hitos sin evidencia, un plan que se atasca en una dependencia o un plan cerrado al salir a producción sin verificar el riesgo residual. Las decisiones implican nombrar al dueño del riesgo, definir hitos con fechas de vencimiento y evidencia, dar seguimiento a dependencias y recursos, y validar la respuesta antes del cierre. Las confusiones comunes incluyen tratar mitigar como un plan, tratar una lista de tareas de proyecto como plan de acción de riesgo sin vincularla al riesgo, tratar al dueño del control como dueño del riesgo y cerrar un plan porque el trabajo se entregó en lugar de porque el riesgo quedó dentro de la tolerancia.

:::

## De vuelta al regulador de Lakeside

Lakeside envía al regulador un plan con dueños nombrados, hitos con fecha, evidencia y una puerta de decisión. El regulador no pide una promesa de que las bombas se arreglarán antes. Pregunta si la organización sabe qué bombas siguen expuestas y quién responde por el siguiente paso.

Eso es lo que ofrece un plan de acción de riesgo. Convierte una decisión de tratamiento en un cronograma que la organización puede ejecutar y en un registro que un auditor puede probar. El objetivo 3C1 le pide construir ese puente y mantenerlo actualizado cuando las dependencias se muevan.
