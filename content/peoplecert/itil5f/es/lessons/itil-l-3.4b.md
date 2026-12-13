---
id: itil-l-3.4b
exam: itil5f
lang: es
title: Operar, entregar y dar soporte a las actividades
summary: Explicar las actividades de operación, entrega y soporte de los servicios
  tras la transición.
---

## Escenario

Una empresa de suministro de agua gestiona las alertas de fugas, los mensajes a clientes y la coordinación de los equipos de campo mediante una plataforma. Durante una semana de tormentas, el volumen de alertas se triplica, las plantillas de mensajes confunden a los residentes y los equipos reciben trabajos duplicados desde dos colas. La plataforma siguió disponible, pero los clientes juzgaron el servicio por las visitas incumplidas y los mensajes imprecisos. La persona responsable de guardia debe distinguir entre operar la plataforma, entregar el resultado y dar soporte a quienes dependen de ambos.

## Qué necesita saber

### La operación mantiene las capacidades en funcionamiento

La operación abarca el funcionamiento diario de las capacidades: supervisión, capacidad, fiabilidad, seguridad y administración rutinaria. Incluye las métricas de disponibilidad, así como la aplicación de parches, la verificación de copias de seguridad y las comprobaciones del rendimiento de los proveedores. La operación es necesaria y, cuando funciona bien, suele pasar inadvertida. Sus medidas describen el estado de la plataforma, una evidencia importante, pero nunca toda la historia del servicio.

Cuando un escenario destaca el tiempo de actividad durante una semana con malos resultados, clasifique ese dato como evidencia de operación y siga buscando evidencias de entrega y soporte.

### La entrega genera el resultado para el consumidor

La entrega es la prestación continua del resultado del servicio a los consumidores: alertas enviadas correctamente, trabajos coordinados una sola vez, mensajes comprendidos y compromisos cumplidos en los plazos prometidos. Las medidas de entrega evalúan la puntualidad, la precisión y la experiencia del resultado en condiciones normales y de máxima demanda. Los trabajos duplicados y las plantillas imprecisas son fallos de entrega, aunque los servidores sigan funcionando sin problemas.

Evalúe la entrega mediante los registros de resultados para el consumidor, no mediante recuentos de actividad interna. Que los equipos reciban un único trabajo correcto a tiempo demuestra más que un panel lleno de comprobaciones verdes de la plataforma.

### Límites entre operar, entregar y dar soporte

Operar mantiene la capacidad en funcionamiento: capacidad, disponibilidad y estado de la plataforma. Entregar pone el valor al alcance de los consumidores: aprovisionamiento, cumplimiento y transferencia del resultado. Dar soporte ayuda a las personas a alcanzar sus objetivos y a recuperarse cuando algo falla. Confundir estas responsabilidades provoca errores habituales, como equipos de soporte centrados en los tickets mientras los defectos de entrega siguen generándolos. Unos límites claros permiten que cada actividad mida aquello de lo que es responsable: el estado, la recepción del resultado y la calidad de la recuperación, respectivamente.

Clasifique el trabajo según su objeto: la capacidad en funcionamiento, el resultado para el consumidor o la persona que necesita ayuda. Las tres medidas son distintas.

### La información del soporte debe llegar al diseño

Los equipos de soporte escuchan la primera versión sincera de cada servicio. Cuando los tickets, las quejas y las soluciones provisionales se quedan dentro de las métricas de soporte, el diseño y el desarrollo repiten los mismos defectos en la siguiente versión. Las vías estructuradas de comunicación trasladan los temas recurrentes a la gestión de problemas y a elementos de la cartera de producto, junto con las evidencias correspondientes. Así, la mesa de soporte se convierte en un sensor del ciclo de vida, en lugar de ser un receptáculo para sus defectos, y los consumidores perciben las correcciones en vez de recibir explicaciones.

Realice un seguimiento de cuántos temas del soporte se convierten en elementos de la cartera de trabajo. Una organización de soporte cuyas conclusiones nunca llegan al diseño es un callejón sin salida para el aprendizaje.

### El soporte ayuda y guía a las personas

El soporte ayuda a los consumidores a recuperar el valor cuando algo falla o les genera confusión. Incluye la gestión de incidentes, el cumplimiento de solicitudes, la orientación, las soluciones provisionales y una comunicación honesta hasta que se resuelve el problema. La calidad del soporte influye en la confianza tanto como el fallo original. Un mensaje claro durante una tormenta puede mantener la confianza mientras trabajan los equipos de reparación; por eso, las plantillas de comunicación forman parte de la preparación del soporte.

En los escenarios, distinga entre corregir la causa técnica y ayudar a las personas afectadas. A menudo, la respuesta correcta hace ambas cosas, en ese orden de visibilidad para el consumidor.

La verificación requiere una observación reciente, no el recuerdo del cambio que acaba de realizar. Vuelva a abrir el registro del ticket para la revisión del servicio de la semana de tormentas y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe tanto la persistencia como el resultado inmediato: una configuración guardada en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una comprobación superficial y fallar en la siguiente auditoría o ante el siguiente incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y los recuentos actuales de pasos sigan coincidiendo con el panel del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tenga responsable. Anote la fuente exacta que consultó, la fecha y el campo que demostró que la comprobación fue satisfactoria, para que una persona revisora pueda repetirla sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia, y las opciones del examen premian la evidencia cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Revise la semana de tormentas desde las perspectivas de operación, entrega y soporte, y después corrija la causa de los trabajos duplicados.

1. Confirme los datos de operación: disponibilidad, margen de capacidad y rendimiento de los proveedores durante el pico de la tormenta.
2. Mida los datos de entrega: precisión de las alertas, tasa de trabajos duplicados, quejas sobre la claridad de los mensajes y visitas completadas.
3. Revise los datos de soporte: tiempo de espera para contactar, claridad de las plantillas, actualizaciones sobre la resolución y contactos repetidos.
4. Rastree los trabajos duplicados hasta las dos colas y asigne a una persona responsable de una de ellas, con una regla para combinar los trabajos.
5. Reescriba las plantillas para residentes, de modo que se adapten a las tormentas e indiquen con claridad el siguiente paso y el plazo.
6. Defina los activadores del modo de máxima demanda para que la dotación de personal, las plantillas y las reglas de las colas cambien conjuntamente antes de la siguiente tormenta.

```text
operation: platform available, capacity held
 delivery: duplicate jobs, vague templates, missed visits
support: waits, updates, repeat contacts
fix: single job queue, storm templates, peak triggers
proof: visits completed once, messages understood
```

La revisión reconoce la importancia de la operación sin permitir que determine por sí sola el veredicto. Las evidencias de entrega identifican el perjuicio para el consumidor y las evidencias de soporte, el perjuicio para la confianza. Corregir a la vez las colas y las plantillas muestra por qué, durante los picos de demanda, las tres actividades necesitan una única persona responsable de guardia, en lugar de tres informes separados.

| Actividad | Pregunta clave | Evidencia de la semana de tormentas |
|---|---|---|
| Operar | ¿Están funcionando las capacidades? | La plataforma siguió disponible |
| Entregar | ¿Está llegando el resultado a las personas? | Trabajos duplicados y visitas incumplidas |
| Dar soporte | ¿Se guía a las personas para que se recuperen? | Plantillas imprecisas y llamadas repetidas |

## Errores habituales

- **Presentar el tiempo de actividad como prueba del éxito del servicio.** Los clientes valoran las visitas y los mensajes, no solo el estado de los servidores.
- **Contar la actividad interna como entrega.** Crear trabajos por duplicado puede dar sensación de actividad, pero los resultados siguen fallando.
- **Corregir la tecnología sin revisar las plantillas.** Los residentes necesitan orientación mientras los equipos se desplazan para realizar las reparaciones.
- **Activar el modo de máxima demanda por costumbre.** Los activadores de tormenta deben cambiar conjuntamente la dotación de personal, las colas y los mensajes.
- **Pasar por alto las colas duplicadas.** Dos colas que parecen correctas pueden, aun así, perjudicar un mismo resultado.

## Enfoque del examen

- Distinga las medidas de operación, entrega y soporte en las revisiones de incidentes.
- Evalúe la entrega según la puntualidad, la precisión y la experiencia del resultado para el consumidor.
- Considere la calidad de la comunicación una actividad de soporte que requiere preparación.
- Use activadores de máxima demanda que ajusten conjuntamente la operación, la entrega y el soporte.

## Resumen

- la revisión del servicio de la semana de tormentas Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **La operación mantiene las capacidades en funcionamiento**: La operación abarca el funcionamiento diario de las capacidades: supervisión, capacidad, fiabilidad, seguridad y administración rutinaria.
- **La entrega genera el resultado para el consumidor**: La entrega es la prestación continua del resultado del servicio a los consumidores: alertas enviadas correctamente, trabajos coordinados una sola vez, mensajes comprendidos y compromisos cumplidos en los plazos prometidos.
- **Límites entre operar, entregar y dar soporte**: Operar mantiene la capacidad en funcionamiento: capacidad, disponibilidad y estado de la plataforma.
- **La información del soporte debe llegar al diseño**: Los equipos de soporte escuchan la primera versión sincera de cada servicio.
- **El soporte ayuda y guía a las personas**: El soporte ayuda a los consumidores a recuperar el valor cuando algo falla o les genera confusión.
- Cierre el ticket solo cuando una comprobación reciente confirme el objetivo y la evidencia quede registrada.
