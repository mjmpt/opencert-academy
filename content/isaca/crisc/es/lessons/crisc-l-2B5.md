---
id: crisc-l-2B5
exam: crisc
lang: es
title: "Riesgo inherente y residual: medir lo que los controles cambian"
summary: "Separa el riesgo inherente del riesgo residual, muestra cómo la evidencia de controles da forma a la estimación residual y explica cómo las dos cifras apoyan las decisiones de aceptación y tratamiento frente a la tolerancia."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Despliegue del tamizaje de fraude de Halden Payments

Halden Payments está a punto de activar un servicio de tamizaje de fraude para su portal de comercios. El equipo del proyecto reporta un riesgo residual bajo porque la herramienta de tamizaje está desplegada y configurada. La auditoría interna pide ver la evaluación que existía antes del control, la evidencia de que la herramienta opera según el diseño y el riesgo que queda si una solicitud fraudulenta pasa el tamiz. La directora de riesgos quiere saber si la exposición restante a fraude queda dentro de la tolerancia de la junta. El gerente del proyecto no entiende por qué importa la cifra anterior al control una vez que la nueva herramienta está activa.

:::

## Dos mediciones del mismo riesgo

El trabajo de riesgos usa dos cifras relacionadas para un mismo escenario. El riesgo inherente describe la exposición antes de aplicar la respuesta planificada. El riesgo residual describe lo que queda después de implementar la respuesta. El par le dice a un lector cuánto del riesgo está siendo manejado por la respuesta y cuánto sigue cargando la organización.

El glosario de ISACA define el riesgo residual como el riesgo restante después de que la gerencia implementó una respuesta al riesgo. El glosario de NIST lo describe como la porción de riesgo que queda después de aplicar medidas de seguridad. Ambas definiciones ponen el énfasis en lo que queda después de la acción, no en el control elegido. Ese énfasis es la diferencia entre un inventario de controles y una declaración de riesgo.

Las dos cifras también sirven a decisiones distintas. La cifra inherente ayuda a comparar riesgos y elegir dónde invertir. La cifra residual ayuda a decidir si la exposición restante es aceptable y qué monitoreo se necesita. Un programa que reporta solo una cifra pierde la comparación o la decisión.

## Riesgo inherente: un punto de partida deliberado

El riesgo inherente no es un mundo imaginario sin ningún control. Es una línea base definida que la organización acuerda usar para comparar. Algunos equipos lo definen como la exposición con los controles actuales eliminados. Otros lo definen como la exposición en el momento en que se propone una nueva actividad, antes de diseñar la respuesta específica para esa actividad. Cualquiera de las dos definiciones funciona si se declara y se aplica con consistencia.

La consistencia importa porque las puntuaciones inherentes suelen compararse en una cartera. Si un equipo elimina todos los controles y otro elimina solo los controles que se están proponiendo, sus puntuaciones inherentes no son comparables. La tabla de criterios debe indicar qué se supone ausente, qué se supone presente, como gestión básica de accesos o seguridad física, y cómo se asigna la calificación.

El riesgo inherente también es útil cuando un control es nuevo. El servicio de tamizaje de Halden no existía el año pasado, así que el proyecto necesita una vista previa al control de las solicitudes fraudulentas de comercios: con qué frecuencia llegan los intentos, cuántos tienen éxito sin tamizaje y qué cuesta cada solicitud exitosa en contracargos, multas y tiempo del personal. Esa vista es la línea base contra la que se juzgará el control.

## Riesgo residual: lo que queda después de la respuesta

El riesgo residual se estima después de seleccionar e implementar la respuesta. La respuesta puede ser un control, un cambio en el proceso, una transferencia o una aceptación. La estimación debe reflejar la respuesta tal como opera en realidad, no como se diseñó en papel.

Aquí es donde muchas evaluaciones se equivocan. Un equipo multiplica la puntuación inherente por un factor de efectividad tomado del diseño del control y reporta el resultado como riesgo residual. El número parece riguroso y se apoya en el supuesto de que el control funciona siempre. Un enfoque mejor usa evidencia: resultados de pruebas, datos de incidentes, tendencias de monitoreo y excepciones conocidas. Si la evidencia es débil, la estimación residual debe llevar un rango más amplio y una condición para reunir evidencia.

El glosario de ISACA también vincula la aceptación de riesgo con el apetito y la tolerancia. La aceptación es una decisión tomada según el apetito y la tolerancia de riesgo fijados por la alta gerencia, donde la empresa puede asumir el riesgo y absorber cualquier pérdida. Esa definición ubica el riesgo residual en el centro de la gobernanza: la estimación residual es de lo que trata la decisión de aceptación.

## Un ejemplo trabajado en Halden

Halden evalúa solicitudes fraudulentas de comercios para el portal. El equipo usa una escala de probabilidad e impacto de cinco puntos y registra la evidencia detrás de cada puntuación. La tabla muestra la evaluación inherente, el control, la evidencia y la evaluación residual.

| Elemento | Evaluación inherente | Respuesta y evidencia | Evaluación residual |
|---|---|---|---|
| Probabilidad de que se apruebe una solicitud fraudulenta | 4 de 5, según el volumen de solicitudes y las brechas de revisión manual | El servicio de tamizaje verifica identidad, cuenta bancaria y señales de dispositivo; probado en 60 casos conocidos | 2 de 5, con 3 excepciones encontradas en las pruebas |
| Impacto de un comercio fraudulento aprobado | 4 de 5, contracargos, multas del esquema e investigación del personal | Proceso de recuperación y reserva mantenida por finanzas | 4 de 5, impacto sin cambios por el tamizaje |
| Calificación general | Alta | El tamizaje es preventivo y detectivo | Media, dentro de la tolerancia de pérdida por fraude |

Lea las filas con cuidado. El control reduce la probabilidad, no el impacto. Una solicitud que pasa el tamiz sigue creando contracargos y costo de investigación, así que la calificación de impacto se queda en 4. La calificación residual general baja porque la combinación de probabilidad e impacto se mueve, y el equipo registra que la mitad de impacto de la exposición no cambia.

La evidencia importa tanto como la calificación. Las pruebas en 60 casos conocidos encontraron tres excepciones, que el equipo registra como una limitación. La puntuación residual de 2 para probabilidad es por lo tanto provisional hasta que se entiendan las excepciones. Si las tres excepciones comparten un patrón, como solicitudes que usan un tipo de documento particular, la estimación de probabilidad para ese patrón puede ser más alta que la puntuación agregada.

## La efectividad del control es una cuestión de evidencia

Un control puede estar bien diseñado y fallar en operación. La efectividad de diseño pregunta si el control, tal como se especificó, abordaría el riesgo si funcionara según lo previsto. La efectividad operativa pregunta si realmente funcionó durante el período revisado. El riesgo residual depende de la segunda pregunta.

El glosario de ISACA define un indicador clave de control como una medida de la efectividad de los controles que indica una falla o debilidad que puede aumentar la probabilidad o el impacto de eventos de riesgo. Un KCI útil para Halden es la proporción de solicitudes aprobadas fuera de las reglas de tamizaje, o la antigüedad de la excepción sin revisar más antigua. Estos indicadores dan al dueño del riesgo una señal temprana de que la estimación residual está derivando.

Las pruebas suministran la evidencia. Una muestra de solicitudes, una repetición de casos de fraude conocidos y una revisión de excepciones responden cada una a una pregunta distinta. La evaluación debe nombrar la prueba realizada, la muestra, el resultado y la persona que lo revisó. Sin ese registro, la calificación residual es una opinión.

## Cuando el riesgo residual queda por encima de la tolerancia

Si la estimación residual queda dentro de la tolerancia de la junta, el dueño del riesgo puede aceptarla y fijar monitoreo. Si está por encima de la tolerancia, el dueño tiene un conjunto más pequeño de opciones: agregar o fortalecer controles, cambiar el proceso para evitar la exposición, transferir parte de la pérdida o buscar una aceptación explícita de la autoridad que posee la tolerancia. La última opción es una decisión con nombre y fecha, no un valor por defecto.

El glosario de ISACA define la respuesta al riesgo como una combinación de evitación, aceptación, compartición o transferencia y mitigación que lleva a una situación en la que la mayor cantidad posible de riesgo residual futuro queda dentro de los límites de apetito de riesgo. Las opciones de respuesta son aceptar, evitar, mitigar, compartir o transferir el riesgo. En cada caso la prueba es la misma: ¿la respuesta elegida lleva la estimación residual dentro de la tolerancia y qué evidencia muestra que lo hará?

:::warning El riesgo residual no es una promesa

Una puntuación residual es una estimación hecha en un momento con la evidencia disponible entonces. Se vuelve engañosa cuando se trata como una garantía, especialmente después de que un control pasó una prueba o cuando el control depende de un proveedor. Escriba la estimación con sus supuestos, la fecha y la evidencia. Revísela cuando cambie el control, cuando aparezca una excepción o cuando se mueva el entorno de amenazas. Una calificación residual sin fecha de vencimiento es una afirmación de que el futuro ya quedó resuelto.

:::

## Leer las dos cifras juntas

El riesgo inherente y el residual son más útiles lado a lado. La brecha entre ellos muestra el efecto que la organización atribuye a su respuesta. Una brecha grande en un riesgo inherente alto dice que la respuesta está haciendo un trabajo sustancial, e invita a preguntar si la evidencia respalda tanta reducción. Una brecha pequeña en un riesgo inherente alto dice que la exposición sigue siendo cargada en gran parte, e invita a una decisión sobre tratamiento o aceptación.

El par también expone evaluaciones inconsistentes. Si un equipo reporta riesgo inherente alto y residual bajo para cada riesgo, el patrón sugiere que las calificaciones residuales están impulsadas por el optimismo o por la presencia de un control y no por evidencia. Si el residual siempre está cerca del inherente, la respuesta puede ser ineficaz o la evaluación puede estar ignorando controles. Ninguno de los patrones es prueba de un problema, pero ambos merecen una revisión de muestra.

:::exam-lens Leer el riesgo inherente y residual frente a la tolerancia

El riesgo inherente, el riesgo residual y la respuesta que los conecta son tres piezas separadas, y este objetivo usa las dos cifras en una decisión. Un escenario puede dar una evaluación antes de un control, evidencia de pruebas después del despliegue y un umbral de tolerancia, y luego preguntar qué debe concluir o recomendar el profesional. La conclusión depende de si la estimación residual está respaldada por evidencia y de si queda dentro de la tolerancia. Confusiones comunes incluyen tratar el riesgo inherente como el riesgo actual, reducir el impacto cuando un control solo reduce la probabilidad, usar una calificación de diseño como prueba de efectividad operativa y tratar la aceptación como algo que un equipo de proyecto puede decidir solo. Otra trampa es suponer que un control desplegado garantiza la puntuación residual.

:::

## Vuelta a la pregunta de auditoría de Halden

El equipo de riesgos entrega al comité de auditoría tres páginas. La primera muestra la evaluación inherente y por qué la exposición previa al control se calificó alta. La segunda muestra el servicio de tamizaje, los resultados de las pruebas, las tres excepciones y la calificación residual con sus condiciones. La tercera declara la decisión: la exposición residual a fraude está dentro de la tolerancia, sujeta a cerrar las excepciones en sesenta días y reportar el KCI de excepciones mensualmente.

El gerente del proyecto ahora entiende por qué importa la cifra anterior. Sin ella, la junta podría ver una puntuación residual baja pero no podría decir si el servicio de tamizaje redujo una exposición grande o solo documentó una pequeña. Con ambas cifras y la evidencia entre ellas, la decisión de aceptación tiene una base que el comité puede cuestionar y revisar.
