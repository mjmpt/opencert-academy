---
id: crisc-l-2A4
exam: crisc
lang: es
title: "Construir escenarios de riesgo que sobreviven a una revisión de la junta"
summary: "Muestra cómo construir un escenario de riesgo estructurado, evaluarlo frente a criterios de probabilidad e impacto y usar escenarios para explicar el riesgo de TI a los responsables de negocio."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---
:::brief El escenario de nómina de Cedar Ridge University

Cedar Ridge University paga a 3,200 empleados cada quince días a través de un servicio de nómina gestionado. El registro de riesgos tiene una entrada para el servicio: "fraude en pagos de nómina, alto, alto". Cuando el comité de auditoría pregunta qué significa la calificación, el director de información lee la entrada en voz alta y no hay nada más escrito. El comité pregunta qué empleados se perderían una corrida de pago, cuánto tiempo podría operar la universidad y qué costaría una respuesta. El gerente de riesgos reconstruye la entrada como escenario antes de la próxima reunión.

:::

## Qué contiene un escenario de riesgo

Un escenario de riesgo es una descripción estructurada de cómo una amenaza podría actuar sobre un activo o proceso y qué ocurriría después. Es más específico que una categoría de riesgo y menos cierto que un evento. "Ransomware" es un tipo de amenaza. "Interrupción de nómina durante el inicio del semestre" es un escenario. La diferencia es la ruta y la consecuencia.

Un escenario útil responde a seis preguntas: quién o qué inicia el evento, qué condición o debilidad lo permite, qué activo o proceso de negocio se ve afectado, cuál es el evento inmediato, qué consecuencia de negocio sigue y en qué período. Añada una estimación de probabilidad e impacto después de que la descripción esté clara. Si la descripción es vaga, la estimación también será vaga.

Los escenarios también dan al equipo de riesgos un lenguaje compartido con los responsables de negocio. Los recursos de riesgo de TI de ISACA dicen que los escenarios fortalecen el trabajo de riesgo porque dan al equipo de riesgos una forma de hacer claro el riesgo para los dueños de procesos de negocio y otras partes interesadas. La prueba práctica es si el gerente de nómina puede leer el escenario y reconocer su proceso, su personal y su fecha límite.

## De una entrada débil a un escenario listo para decidir

La entrada original de Cedar Ridge falla las seis preguntas. Aquí está una reconstrucción paso a paso.

1. Actor y método: un grupo criminal con motivación financiera obtiene las credenciales de un administrador de nómina mediante un mensaje de phishing.
2. Condición: la cuenta de administrador puede aprobar cambios de pago sin un segundo aprobador, y la cuenta de soporte del proveedor de servicios no está restringida por dirección de origen.
3. Evento: el actor inicia sesión, cambia 40 registros de cuentas bancarias y presenta un cambio de corrida de pago antes de la fecha límite.
4. Consecuencia de negocio: 3,200 empleados se pierden la corrida de pago, la universidad enfrenta una queja laboral y costos de remediación, y el equipo de nómina pasa dos semanas restaurando registros, así que también se pierde la siguiente corrida quincenal.
5. Período: la próxima corrida de pago está a cuatro días, y dos semanas de recuperación cubren la corrida siguiente.
6. Evidencia: el proveedor de servicios reporta dos incidentes similares en el sector y la propia revisión de accesos de la universidad encontró credenciales compartidas.

La tabla compara la entrada antigua con la reconstruida.

| Elemento | Entrada original | Escenario reconstruido |
|---|---|---|
| Actor y ruta | No indicado | Phishing, credenciales de administrador robadas, cuenta de soporte del proveedor |
| Proceso afectado | Servicio de nómina | Corrida de pago para 3,200 empleados antes del inicio del semestre |
| Consecuencia | Alta | Pago tardío o faltante, queja, dos semanas de remediación |
| Período | No indicado | Cuatro días hasta la próxima corrida de pago |
| Evidencia | Ninguna | Incidentes del sector, hallazgo de revisión de accesos |

El escenario reconstruido es una descripción, no una predicción. Da al comité suficiente detalle para preguntar por controles: segundo aprobador, restricciones de la cuenta de soporte, monitoreo de cambios de datos bancarios y un respaldo probado para una corrida de pago de emergencia.

## Estimar probabilidad e impacto

La probabilidad y el impacto necesitan escalas definidas. Sin ellas, dos equipos usan "alto" para significar cosas distintas y las puntuaciones no se pueden comparar. Una escala simple de frecuencia podría definir rara como menos de una vez en diez años; improbable como al menos una vez en diez años pero menos de una vez en tres; posible como al menos una vez en tres años pero menos de una vez al año; probable como al menos una vez pero menos de tres veces al año; y casi cierta como tres o más veces al año. Las etiquetas importan menos que las definiciones y el uso consistente.

El impacto debe expresarse en términos de negocio. Para una universidad, la escala podría combinar horas de interrupción de un servicio crítico, número de personas afectadas, costo en dólares, exposición regulatoria o contractual y efecto reputacional. Escriba los umbrales. "Alto" significa poco hasta que dice que una corrida de pago perdida por más de un ciclo alcanza la banda alta.

Luego estime un rango, no un punto único. Para Cedar Ridge, el equipo estima una probabilidad de 10 a 25 por ciento de un ataque exitoso a credenciales en el próximo año, dadas las brechas de control actuales, y un impacto de 600,000 a 1,200,000 en remediación, horas extra y costos legales. El punto medio da una pérdida esperada de unos 157,500 al año. El rango es más honesto e invita a una pregunta de sensibilidad: ¿qué supuesto mueve más el número?

## Evaluar escenarios frente a criterios

La evaluación de riesgos es el proceso de comparar el riesgo estimado con criterios de riesgo dados para determinar su importancia. Esa comparación es donde un escenario se convierte en decisión. Cedar Ridge tiene una declaración de apetito de riesgo que sitúa la continuidad de nómina en la categoría más alta y fija una tolerancia de no más de un ciclo de pago perdido. En este escenario, la corrida que está a cuatro días se pierde y la siguiente también se pierde, así que la consecuencia supera esa tolerancia y no se puede aceptar sin tratamiento.

La evaluación también debe considerar la velocidad. Un riesgo de movimiento lento da a la organización tiempo para responder. Un escenario que pasa del robo de credenciales a datos bancarios cambiados en cuatro días deja poco tiempo para la detección. La velocidad no es una puntuación separada en cada marco, pero pertenece a la narrativa y a la decisión de tratamiento.

Cuando se comparan varios escenarios, no promedie hasta eliminar la concentración. Tres escenarios medios en la misma plataforma de nómina en la misma semana no son independientes. Agrúpelos por activo y proceso de negocio antes de que el comité vea un total.

## Dónde fallan los programas de escenarios

La primera falla es una etiqueta en lugar de una historia. "Fraude en pagos, alto" no se puede evaluar, monitorear ni tratar. Si un responsable de negocio no puede describir qué ocurriría, el escenario no está terminado.

La segunda falla es solo el peor caso. Un escenario que supone que cada control falla y cada pérdida es máxima no da al comité ninguna forma de comparar opciones. Use una ruta plausible con supuestos declarados.

La tercera falla es una estimación sin evidencia ni responsable. Una probabilidad sacada del folleto de un proveedor es una conjetura. Registre la fuente, la fecha y la confianza, y asigne un dueño del riesgo que pueda validar los supuestos y aceptar el riesgo residual.

## Mantener actualizada la biblioteca de escenarios

Una biblioteca de escenarios es un activo vivo. Revise cada escenario cuando cambie el proceso, la tecnología o la amenaza: un nuevo proveedor de servicios, una fusión, un incidente del sector, un cambio regulatorio o un proyecto de controles completado.

Versione los escenarios y conserve la versión antigua. Un comité que ve una calificación moverse de alta a media debe ver qué supuesto cambió: un nuevo control, una estimación de probabilidad menor o una cifra de impacto corregida.

Use los escenarios en ejercicios de mesa y pruebas de controles. Un escenario que prevé una interrupción de la corrida de pago da al equipo de nómina un ejercicio concreto: quién llama al proveedor de servicios, quién aprueba un archivo de pago de emergencia y cómo se informa al personal.

:::predict Un equipo de riesgos escribe el escenario "un ataque cibernético causa una interrupción importante" y califica la probabilidad como alta y el impacto como crítico. El comité de riesgos rechaza el escenario y pide más trabajo. ¿Qué falta?

El escenario no tiene actor, ruta, activo, período ni consecuencia específica. Un comité no puede probar una interrupción genérica contra controles o tolerancia. El equipo debe nombrar una ruta plausible, el proceso de negocio afectado, la duración esperada y la evidencia detrás de la estimación. La calificación puede seguir siendo alta, pero el comité podrá ver por qué y qué la reduciría.

:::

:::exam-lens Escribir escenarios de riesgo que dos equipos puedan calificar igual

Un escenario de riesgo no es un evento de riesgo, una categoría de riesgo ni una calificación de riesgo, y el punto es describir una ruta que dos equipos puedan calificar de la misma forma. Un escenario puede describir una entrada vaga del registro, una calificación que dos equipos no pueden reproducir o un escenario que ignora una dependencia. La tarea es escribir una ruta plausible con actor, condición, activo, consecuencia y período, y luego estimar probabilidad e impacto frente a criterios definidos. Las confusiones comunes incluyen tratar el escenario como un pronóstico, usar un único peor caso para cada decisión y comparar calificaciones producidas con escalas distintas. Otra confusión es suponer que un escenario está completo una vez que tiene una puntuación.

:::

:::warning Una biblioteca de escenarios que nadie lee

Si los escenarios viven en una hoja de cálculo que solo abre el equipo de riesgos, no cambiarán un control ni un plan de respuesta. Vincule cada escenario a una entrada del registro, un responsable y al menos una decisión: un proyecto de controles, un indicador de monitoreo, un ejercicio o una tolerancia aceptada. Un escenario sin decisión adjunta es un ejercicio de redacción.

:::

## De vuelta al comité de auditoría de Cedar Ridge

El escenario de nómina reconstruido llega al comité con los seis elementos, la evidencia, el rango y el responsable. El comité ve que la próxima corrida de pago está a cuatro días y que la cuenta de soporte del proveedor de servicios es alcanzable desde internet. Aprueba un segundo aprobador para cambios de datos bancarios, una restricción de la cuenta de soporte y un ejercicio de mesa antes del inicio del semestre.

La calificación sigue siendo alta hasta que se verifiquen los controles. La diferencia es que el comité ahora sabe qué significa la calificación, qué supuestos la cambiarían y quién rinde cuentas por el siguiente paso.
