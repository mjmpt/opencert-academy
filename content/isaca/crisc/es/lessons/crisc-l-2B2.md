---
id: crisc-l-2B2
exam: crisc
lang: es
title: "Análisis de impacto en el negocio: de la interrupción a objetivos de recuperación"
summary: "Explica cómo un análisis de impacto en el negocio identifica las funciones críticas, cuantifica el efecto de la interrupción a lo largo del tiempo y produce los objetivos de recuperación de los que dependen las decisiones de continuidad y riesgo."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Revisión de la plataforma de registros de Meridian Regional Health

Meridian Regional Health prepara un caso de negocio para una nueva plataforma de registros ambulatorios. La junta del programa aprobó el gasto, pero no acordó cuánto tiempo pueden trabajar radiología, farmacia y admisiones sin la plataforma. Una demostración del proveedor promete un objetivo de tiempo de recuperación de cuatro horas, y la junta da esa cifra por resuelta. El equipo de riesgos nota que la cifra proviene de la arquitectura de referencia del proveedor, no de ningún dueño de proceso de Meridian. Realiza un análisis de impacto en el negocio para las tres funciones antes de firmar el contrato. El resultado muestra que admisiones puede tolerar un día sin conexión, mientras que radiología no puede tolerar más de dos horas sin perder exploraciones programadas.

:::

## Qué se le pide responder al BIA

Un análisis de impacto en el negocio parte de una pregunta simple: si esta función o su servicio de apoyo se detiene, qué ocurre, con qué rapidez y con qué magnitud. El glosario de ISACA enmarca el ejercicio en la criticidad y sensibilidad de los activos de información y en el efecto de perder el apoyo que brinda cualquier recurso. NIST lo describe como un análisis de las funciones operativas y del efecto que una interrupción podría tener sobre ellas. Ambas definiciones apartan la mirada del inventario tecnológico y la dirigen al trabajo que hace la organización.

El resultado es un conjunto de decisiones de negocio expresadas como objetivos y prioridades. Para cada función usted debería poder indicar la interrupción máxima tolerable, la cantidad de pérdida de datos que el negocio puede absorber, la pérdida que crece con el tiempo y los recursos sin los cuales la recuperación no puede comenzar. Esas declaraciones pertenecen al dueño del proceso, no al equipo de infraestructura.

NIST IR 8286D amplía el alcance más allá de la planificación de continuidad. Señala que el análisis de impacto en el negocio ha establecido históricamente los requisitos de disponibilidad para la continuidad del negocio, y que el mismo proceso puede extenderse para mostrar el impacto potencial de muchos tipos de pérdida sobre la misión. Esa extensión importa para el trabajo de riesgos: un BIA puede alimentar valores de impacto y la categorización de activos en el proceso de riesgo empresarial, no solo en un plan de recuperación.

## Comenzar por las funciones y la curva de pérdida

El primer paso práctico es listar las funciones en el lenguaje del negocio: liberar un contenedor, admitir a un paciente, liquidar un pago, incorporar a un cliente. Los sistemas vienen después, como dependencias. Una lista centrada en sistemas tiende a reproducir el registro de activos y omite el hecho de que dos sistemas pueden apoyar una función o que un sistema puede apoyar varias con tolerancias muy distintas.

Para cada función, pregunte cómo se ve la pérdida a una hora, un día y una semana. La forma de esa curva suele ser más útil que una sola cifra. Una función de pagos puede perder poco en la primera hora y luego perder comisiones por transacción y confianza del cliente de manera constante. Una función de seguridad puede volverse intolerable después de minutos. La curva también muestra dónde un recurso manual cambia la pendiente.

| Categoría de impacto | Pregunta para el dueño del proceso | Medida de ejemplo |
|---|---|---|
| Financiero | ¿Cuánto cuesta cada hora de interrupción, de forma directa y en margen perdido? | Ingresos, horas extra, penalización, personal inactivo |
| Regulatorio y contractual | ¿Qué informe, plazo o nivel de servicio se incumple, y cuándo? | Plazo de presentación, crédito contractual por disponibilidad |
| Seguridad y clínico | ¿A quién se puede dañar si la función no está disponible? | Tratamiento retrasado, alerta omitida |
| Cliente y reputación | ¿Qué notarán los clientes o el público, y durante cuánto tiempo? | Pedidos perdidos, declaración pública |
| Operativo y legal | ¿Qué trabajo se acumula y qué reclamaciones siguen? | Atraso acumulado, exposición a responsabilidad |

## Un ejemplo trabajado en Meridian

El equipo de riesgos de Meridian entrevista a los tres dueños de proceso por separado y arma la siguiente tabla de primera pasada. Los valores son estimaciones de los dueños, marcadas como rangos cuando el dueño duda. El equipo registra la fuente de cada estimación para que un revisor posterior pueda cuestionarla.

| Función | Pérdida a 1 hora | Pérdida a 1 día | Interrupción máxima tolerable | Objetivo de punto de recuperación |
|---|---|---|---|---|
| Programación de radiología | 6 exploraciones retrasadas, 2 urgentes | 40 exploraciones retrasadas, escalamiento clínico | 2 horas | 15 minutos |
| Dispensación de farmacia | 20 recetas en cola | 150 en cola, proceso manual de etiquetas | 8 horas | 1 hora |
| Admisiones | Registro lento, formularios en papel | 80 pacientes en papel, retraso de facturación | 24 horas | 4 horas |

Lea la tabla por columna. Radiología tiene la tolerancia más corta y el daño inmediato más alto, así que marca el orden de recuperación. Farmacia puede operar con un proceso manual de etiquetas durante la mayor parte de un turno, pero el recurso alternativo necesita personal capacitado y una impresora que no dependa de la plataforma. Admisiones puede absorber un día, lo que da al equipo margen para restaurarla después de las funciones clínicas.

La promesa de cuatro horas del proveedor se ve distinta junto a estas cifras. Cuatro horas satisface a farmacia y admisiones, y falla para radiología por dos horas. El equipo no rechaza al proveedor. Pide un cambio de diseño, un respaldo en caliente para el servicio de programación o un mecanismo manual documentado con un responsable nombrado. El BIA convirtió una afirmación técnica en un requisito con una razón.

## Del impacto a los objetivos de recuperación

Tres términos cargan la mayor parte del peso en el resultado. La interrupción máxima tolerable, a veces llamada tiempo máximo tolerable de inactividad, es lo más largo que el dueño del proceso puede aceptar antes de que el impacto se vuelva inaceptable. El objetivo de tiempo de recuperación es la meta que el equipo de recuperación se compromete a cumplir para restaurar el servicio, fijada por debajo de la interrupción máxima tolerable con algún margen. El objetivo de punto de recuperación es la cantidad aceptable de pérdida de datos medida en tiempo antes de la interrupción.

Estos son objetivos de negocio, no ajustes de ingeniería. Un dueño de proceso que dice dos horas tomó una decisión sobre personal, costo y riesgo. El equipo de tecnología decide después si la replicación, las copias de seguridad o un procedimiento manual pueden cumplir la meta, y cuánto costará. Cuando las dos partes no coinciden, la brecha es un riesgo que registrar, no un número que promediar.

NIST SP 800-34 ubica este trabajo dentro de la planificación de contingencia. Describe el propósito, el proceso y el formato del desarrollo de la planificación de contingencia de sistemas de información, y trata el BIA como la entrada que identifica qué sistemas y operaciones necesitan planes de contingencia y qué tan urgentes son esos planes. La plantilla de BIA en esa guía recuerda que el análisis produce decisiones documentadas, no una conversación.

## Dependencias y los recursos alternativos que fallan

Una estimación de impacto vale solo tanto como la lista de dependencias que tiene detrás. La primera pasada de Meridian lista la plataforma, la base de datos y la red. Las entrevistas agregan personas, instalaciones y proveedores: los técnicos de farmacia que conocen el proceso manual de etiquetas, el sistema de credenciales que controla el acceso al almacén, el mensajero que traslada pedidos en papel y la cámara de compensación que acepta reclamaciones.

Dos pruebas exponen supuestos débiles. Primero, nombre a la persona que realizará el recurso alternativo a las 3 a.m. de un fin de semana. Si la respuesta es un puesto y no una lista de turnos, el recurso alternativo no está probado. Segundo, revise de qué depende el propio recurso alternativo. Un proceso manual que necesita una unidad compartida en la misma red caída no es un respaldo.

El equipo también pregunta a cada dueño qué dejaría de hacer primero. Las prioridades quedan más claras cuando se pide a una función que suelte trabajo. Radiología puede posponer la exploración de rutina un día, pero no el informe urgente. Admisiones puede dejar de recopilar campos demográficos no esenciales. Esa clasificación alimenta la secuencia de recuperación y mantiene el plan lo bastante corto para usarlo.

:::predict El dueño de admisiones de Meridian dice que la función puede tolerar una interrupción de 24 horas porque el personal puede usar formularios en papel. El equipo descubre que solo dos de los catorce auxiliares de admisiones han usado el proceso en papel, y que los formularios se guardan en el mismo edificio que el switch de red caído. ¿Qué debe registrar el BIA para admisiones?

La tolerancia no está probada, no es de 24 horas. El recurso alternativo en papel depende de personal capacitado y del acceso a los formularios, y ninguno se ha demostrado en las condiciones supuestas. El BIA debe registrar la estimación como provisional, fijar un ejercicio para probar el recurso alternativo y tratar la brecha como un riesgo hasta que el ejercicio se apruebe. El dueño del proceso aún puede aceptar la meta de 24 horas, pero la aceptación ahora se apoya en evidencia y no en un documento.

:::

## Mantener el análisis honesto

Un BIA envejece rápido. Un proveedor nuevo, un equipo fusionado, una regulación modificada o un sistema migrado pueden mover una curva de pérdida. Tres hábitos mantienen el documento utilizable. Revise las funciones críticas en un calendario fijo y después de cualquier cambio mayor. Conserve las notas de entrevista y los supuestos junto a las cifras, porque una meta sin su razonamiento no se puede defender cuando llega un desafío presupuestario. Repita el ejercicio para cualquier recurso alternativo en el que se apoye el plan.

También hay un límite que respetar. El BIA no elige la respuesta al riesgo. Muestra la consecuencia de la interrupción y las metas que el negocio necesita. Si financiar una segunda sede, aceptar una interrupción más larga o transferir la pérdida a una aseguradora es una decisión de riesgo que se toma con esa información. Mezclar las dos conversaciones produce metas que en realidad son deseos de presupuesto.

:::exam-lens Uso del análisis de impacto en el negocio para fijar prioridades de recuperación

El análisis de impacto en el negocio aporta el impacto y las metas de los que dependen la evaluación de riesgos y las decisiones de continuidad. Un escenario puede darle una interrupción, varias funciones y estimaciones en conflicto de dueños, proveedores o equipos de tecnología. La decisión suele tratar sobre qué función marca el orden de recuperación, qué meta es una decisión de negocio o qué evidencia falta antes de confiar en una tolerancia. Confusiones comunes incluyen tratar el objetivo de tiempo de recuperación como un ajuste técnico, aceptar la promesa de recuperación de un proveedor como requisito del negocio y usar un inventario de sistemas en lugar de una lista de funciones. Otra trampa es tratar el BIA como la decisión de respuesta; aporta impacto y metas, mientras que la elección de respuesta pertenece al dueño del riesgo.

:::

:::warning Un solo número sin dueño

Un BIA que termina en un solo número de recuperación para toda la plataforma invita a una falsa tranquilidad. Distintas funciones comparten la plataforma y toleran interrupciones diferentes. Cuando el resultado es una sola meta, la tolerancia más corta queda oculta dentro de un promedio, y el proceso que no puede esperar recibe el mismo orden de recuperación que el que sí puede. Publique metas por función, nombre al dueño que fijó cada una y declare los supuestos del recurso alternativo junto a ellas. Si una meta no tiene dueño, es un supuesto esperando que un incidente lo ponga a prueba.

:::

## Vuelta a la revisión del contrato de Meridian

Hacia el final de la semana, el equipo de riesgos tiene un resumen de impacto de dos páginas para la plataforma. Radiología lleva una tolerancia de dos horas y una meta de punto de recuperación de quince minutos. Farmacia lleva ocho horas con un procedimiento manual de etiquetas probado como condición. Admisiones lleva veinticuatro horas y un ejercicio para demostrar el proceso en papel.

Se pide al proveedor que responda a esas tres filas en lugar de a una promesa genérica de cuatro horas. El equipo de compras agrega una cláusula que exige una prueba anual de recuperación y un informe de resultados. La junta sigue aprobando la plataforma, y ahora la aprobación se apoya en lo que el hospital realmente necesita y no en una arquitectura de referencia.
