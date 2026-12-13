---
id: itil-l-3.4
exam: itil5f
lang: es
title: Actividades de transición
summary: Explique el trabajo de transición que prepara las ofertas para su puesta
  en servicio con seguridad.
---

## Escenario

Un grupo escolar migra la planificación de exámenes a una nueva plataforma durante las vacaciones de verano. La versión superó las pruebas en mayo, la formación del personal terminó en junio y el proveedor declara que todo está listo en julio. En agosto, el periodo de inscripción revela que faltan datos de aulas, no se han probado las comprobaciones de accesibilidad y el guion del servicio de asistencia corresponde al sistema antiguo. El responsable de transición debe explicar por qué probar las funcionalidades nunca equivalió a realizar la transición de un servicio y qué evidencias de preparación deberían haber condicionado la fecha de puesta en servicio.

## Lo que debe saber

### La transición pone un servicio en funcionamiento

Las actividades de transición preparan a las personas, los procesos, la información, la tecnología y los socios para la operación en vivo. Las pruebas de la versión son una parte del proceso, junto con las comprobaciones de migración de datos, la finalización de la formación, la preparación del soporte, la comunicación, la planificación de la reversión y el soporte inicial. Cada elemento protege frente a un tipo de fallo distinto. La falta de datos de aulas es una carencia de preparación de la información, los guiones desactualizados reflejan una carencia de preparación de los procesos y la falta de pruebas de accesibilidad indica que no se ha comprobado la preparación de los consumidores.

En un escenario, enumere la preparación por dimensión en vez de aceptar una única declaración de que todo está listo. El elemento que falta señala la brecha de transición que evalúa la pregunta.

### Las puertas de preparación protegen la fecha de puesta en servicio

Una puerta de preparación evalúa las evidencias con respecto a criterios acordados antes de autorizar una versión. Entre los criterios pueden figurar los umbrales de defectos, la conciliación de datos, la cobertura de soporte con personal formado, el envío de las comunicaciones, un ensayo de reversión y la capacidad del proveedor confirmada para los picos de demanda. Las puertas no son burocracia cuando sus criterios se vinculan a modos de fallo conocidos. Evitan que el optimismo se convierta directamente en riesgo operativo durante la semana de inscripción.

Cuando un escenario combine ambas cosas, dé prioridad a las evidencias de la puerta frente a la presión del calendario. Una fecha sin evidencias de preparación es una esperanza con una fecha límite.

### La transición aprende de las primeras evidencias en vivo

El soporte inicial existe porque las condiciones reales siempre revelan algo que las pruebas no detectaron. El volumen, el comportamiento de los usuarios y los tiempos de respuesta de los proveedores en producción difieren de los de los ensayos. Los equipos de transición que instrumentan las primeras semanas y las revisan a diario pueden corregir la formación, los umbrales y la capacidad antes de que las pequeñas carencias se conviertan en hábitos arraigados. Este aprendizaje alimenta la mejora continua y a menudo vuelve al diseño o a la construcción para la siguiente versión.

Busque medidas de hypercare, revisiones diarias iniciales y correcciones que vuelvan a los equipos de construcción o diseño. El valor por sí solo no constituye soporte inicial.

### El soporte inicial cierra el ciclo

El soporte inicial proporciona una atención reforzada tras la transición: más personal, clasificación rápida de defectos, comprobaciones diarias de resultados y una vía clara de escalado a los equipos de construcción. Los hallazgos alimentan la mejora y, en ocasiones, hacen que el trabajo vuelva a diseño o construcción. Sin soporte inicial, el ruido normal de la transición se convierte en desconfianza de los usuarios, y el personal reconstruye procesos paralelos justo durante las semanas en que el nuevo servicio más necesita un uso sincero.

Adapte la intensidad del soporte inicial al riesgo y a la novedad. Una plataforma que se utiliza una vez al año para las inscripciones necesita una cobertura intensa durante ese periodo y más ligera después.

La verificación requiere una observación reciente, no el recuerdo del cambio que acaba de realizar. Vuelva a abrir el registro de la incidencia relacionada con la puerta de preparación de la transición escolar y compare en los mismos campos el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además del resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio que no corresponde superarán una revisión rápida, pero fallarán en la siguiente auditoría o incidencia. Compruebe también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa del flujo de valor, confirme que el responsable y los recuentos de pasos actuales sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local remita a la nueva versión y no a una copia descargada que ya no tiene responsable. Anote la fuente exacta consultada, la fecha y el campo que demuestra el éxito, para que otra persona pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta verosímil en evidencia, y las opciones del examen premian las evidencias cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, el alcance y la restricción indicados.

## Cómo funciona en la práctica

Rehaga el plan de transición escolar con puertas de preparación que habrían detectado los fallos de agosto.

1. Concilie los datos migrados de aulas, personal y exámenes, con la aprobación de cada administración escolar.
2. Realice comprobaciones de accesibilidad y carga máxima con volúmenes de inscripción reales y herramientas de asistencia.
3. Forme al personal de soporte con los nuevos guiones y ensaye los principales tipos de incidencias durante la inscripción.
4. Confirme la cobertura del proveedor durante el periodo de inscripción, incluidos los tiempos de escalado y los contactos.
5. Ensaye la reversión al proceso anterior de planificación de exámenes y el criterio que la activa.
6. Asigne personal al soporte inicial a diario durante la inscripción y reduzca la cobertura después según las medidas de resultados.

```text
gate evidence: data reconciled, accessibility passed, support trained
peak test: registration volumes and scripts
rollback: rehearsed trigger and owner
supplier cover: confirmed for registration window
early life: daily checks until outcomes stable
```

El plan actualizado considera la preparación como un conjunto de evidencias en varias dimensiones. Los datos, las personas, los procesos, la tecnología y la cobertura de los socios condicionan cada uno la fecha. El soporte inicial convierte la primera semana de inscripción en un periodo de aprendizaje supervisado, en vez de un fallo público, y protege la confianza en un servicio que las escuelas utilizan en su momento de mayor presión.

| Área de preparación | Evidencia | Fallo de agosto evitado |
|---|---|---|
| Información | Datos de aulas y exámenes conciliados | Registros de aulas que faltan |
| Personas | Personal de soporte y centros escolares formados | Respuestas confusas del servicio de asistencia |
| Proceso | Guiones actualizados y plan de reversión | Resurgimiento de soluciones provisionales antiguas |
| Socios | Cobertura confirmada para los picos de demanda | Retrasos en el escalado al proveedor |

## Errores habituales

- **Equiparar las pruebas de funcionalidades con la preparación.** El uso en vivo también requiere evidencias sobre datos, personas, procesos y socios.
- **Dejar que el calendario prevalezca sobre las puertas.** Las fechas sin evidencias convierten el optimismo en riesgo operativo.
- **Formar a los usuarios, pero no al soporte.** Los servicios de asistencia fallan públicamente cuando sus guiones no están al día con el nuevo servicio.
- **Omitir el ensayo de reversión.** Una reversión que no se ha ensayado se convierte en improvisación durante los picos de demanda.
- **Dejar de prestar atención tras la puesta en servicio.** El soporte inicial detecta el ruido de la transición antes de que surja la desconfianza.

## Enfoque del examen

- Diferencie la preparación para la transición de las pruebas de construcción en todos los escenarios.
- Condicione las fechas de puesta en servicio a evidencias sobre personas, procesos, información, tecnología y socios.
- Ensaye la reversión e indique su criterio de activación y responsable.
- Financie un soporte inicial adaptado al riesgo y a los picos de uso.

## Resumen

- la puerta de preparación de la transición escolar Parta del resultado indicado, identifique al responsable y compruebe el registro que demuestra el resultado.
- **La transición pone un servicio en funcionamiento**: Las actividades de transición preparan a las personas, los procesos, la información, la tecnología y los socios para la operación en vivo.
- **Las puertas de preparación protegen la fecha de puesta en servicio**: Una puerta de preparación evalúa las evidencias con respecto a criterios acordados antes de autorizar una versión.
- **La transición aprende de las primeras evidencias en vivo**: El soporte inicial existe porque las condiciones reales siempre revelan algo que las pruebas no detectaron.
- **El soporte inicial cierra el ciclo**: El soporte inicial proporciona una atención reforzada tras la transición: más personal, clasificación rápida de defectos, comprobaciones diarias de resultados y una vía clara de escalado a los equipos de construcción.
- Cierre la incidencia solo cuando una comprobación reciente confirme el objetivo y la evidencia quede registrada.
