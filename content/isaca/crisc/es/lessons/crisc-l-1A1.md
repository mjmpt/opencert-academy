---
id: crisc-l-1A1
exam: crisc
lang: es
title: "Vincular el trabajo de riesgo de TI con la estrategia, las metas y los objetivos"
summary: "Muestra cómo conectar la gestión del riesgo de los sistemas de información con la estrategia, las metas y los objetivos de la organización, y cómo esa conexión cambia la priorización, el informe y las decisiones de riesgo."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La junta de Northwind Freight pide una visión de riesgo de la expansión

Northwind Freight planea abrir un centro de distribución en un país nuevo en un plazo de nueve meses. La junta aprobó la expansión porque respalda una meta de tres años para acortar los plazos de entrega en el corredor oriental. El equipo de riesgo recibe el plan un viernes y debe entregar una visión de riesgo de una página para el martes. El registro de riesgos actual enumera 214 riesgos clasificados por una puntuación genérica, y ninguno menciona la meta del corredor. La jefa de riesgo nota que los diez riesgos principales apenas cambiarían si se cancelara la expansión, lo que sugiere que el registro mide la cosa equivocada. Reconstruye la visión en torno al objetivo de la expansión, los plazos que dependen de él y los sistemas en los que se apoyará el centro.

:::

## Por qué un registro de riesgos necesita la página de estrategia

El registro de Northwind no está mal mantenido. Cada entrada tiene un responsable, una puntuación y una fecha de revisión. El problema es que la clasificación responde a una pregunta que nadie formula en la reunión de la junta. Una puntuación genérica compara un incendio de almacén con una caída de nómina y produce un número que no puede decirle a la junta si la expansión se cumplirá a tiempo.

El trabajo de riesgo se gana su lugar cuando cambia una decisión que importa a la estrategia de la organización. Eso significa partir de las metas que la organización eligió, los objetivos que miden el avance hacia ellas y los compromisos (fechas, presupuestos, niveles de servicio, promesas regulatorias) que hacen concretos esos objetivos. Un riesgo es relevante cuando puede llevar uno de esos compromisos fuera de su tolerancia.

Por eso NIST SP 800-39 describe un programa integrado para toda la organización de gestión del riesgo de seguridad de la información, y no una serie de revisiones independientes de sistemas. El programa conecta los objetivos de misión y de negocio con los sistemas que los respaldan y luego devuelve la información de riesgo hacia arriba para que los líderes puedan actuar. Si su proceso de riesgo produce solo una lista técnica, falta la conexión.

## Leer la estrategia en los criterios de riesgo

Las declaraciones de estrategia suelen ser demasiado amplias para contrastar un riesgo. Debe traducirlas a criterios que un responsable de riesgo pueda usar. La tabla siguiente muestra la traducción para Northwind.

| Declaración de estrategia | Objetivo que implica | Pregunta de riesgo que crea |
|---|---|---|
| Acortar los plazos de entrega del corredor oriental | Reducir el tiempo medio de tránsito en dos días en 18 meses | ¿Qué fallas retrasarían la apertura del centro más allá de la ventana de lanzamiento? |
| Mantener plano el costo por envío | Mantener el costo operativo dentro del 4 por ciento del plan | ¿Qué controles se necesitan para evitar retrabajo y costos por penalidades? |
| Proteger la confianza del cliente | Ninguna pérdida material de datos de clientes | ¿Qué nuevos flujos de datos crea el centro y quién es su responsable? |
| Operar dentro de la ley local | Cumplir las reglas locales de residencia de datos | ¿Qué aprobaciones regulatorias condicionan el inicio de operaciones? |

Observe lo que hace la tabla. Convierte un eslogan en una prueba. Cuando un equipo propone un riesgo, el responsable puede preguntar qué fila toca y cuánto movimiento causaría.

## Un ejemplo trabajado: puntuar dos proyectos frente a un objetivo

Northwind tiene dos proyectos candidatos para la misma línea de presupuesto. El Proyecto A agrega presentación automatizada de aduanas en el centro nuevo. El Proyecto B reemplaza el sistema de gestión de almacenes obsoleto en todos los sitios. Ambos tienen caso de negocio. Al equipo de riesgo le preguntan cuál conlleva más riesgo para el objetivo de la expansión.

El equipo puntúa cada proyecto en dos dimensiones ligadas a la meta del corredor: la probabilidad de un retraso en la apertura del centro y el tamaño de ese retraso en semanas.

| Factor | Proyecto A: presentación de aduanas | Proyecto B: reemplazo de almacenes |
|---|---|---|
| Probabilidad de retraso en el inicio | 40 por ciento | 25 por ciento |
| Retraso probable si ocurre | 2 semanas | 10 semanas |
| Retraso esperado (probabilidad por retraso) | 0.8 semanas | 2.5 semanas |
| Contingencia ya financiada | Parcial | Ninguna |
| Efecto en la meta de tránsito de dos días | Neutro a positivo | Positivo si se entrega, negativo si se atrasa |

El valor esperado simple dice que el Proyecto B amenaza más el objetivo, 2.5 semanas contra 0.8 semanas. Eso no convierte automáticamente al Proyecto B en la opción equivocada. Significa que el Proyecto B necesita una contingencia financiada, una puerta de decisión más temprana y un plan alternativo antes de que la junta lo apruebe. El riesgo del Proyecto A es menor pero se concentra en una aprobación regulatoria que el equipo no controla, así que el equipo también verifica si la agencia de aduanas confirmó la interfaz de presentación.

El resultado de este ejercicio no es una puntuación para archivar. Son tres decisiones: qué aprobar, qué condición adjuntar y qué vigilar. Si la revisión de riesgo no puede nombrar una decisión, no ha terminado.

## El programa integrado no es un equipo central

Una lectura equivocada común de un programa para toda la organización es que un grupo central de riesgo debe ser dueño de cada riesgo. El programa integrado conecta niveles de la organización; no concentra la autoridad en el centro.

COBIT hace el mismo planteamiento sobre la gobernanza: el marco está construido para alinear los objetivos de gobernanza con las prioridades de negocio, y un sistema de gobernanza debe adaptarse a las metas, los riesgos y las necesidades únicas de la organización. No puede tomar la taxonomía de riesgos de otra empresa y esperar que describa su estrategia.

En la práctica, un programa integrado tiene tres conexiones:

1. Los dueños de negocio declaran los objetivos y los compromisos que importan.
2. Los equipos de riesgo y control aportan métodos, agregación y cuestionamiento.
3. Los dueños de sistemas y procesos mantienen las decisiones de riesgo y control de su área.

El rol CRISC suele ocupar la segunda conexión y se mueve entre las tres: ayuda a un dueño de negocio a declarar qué necesita proteger, le da una forma consistente de estimarlo y se asegura de que el resultado llegue a quienes fijan prioridades.

## Cuando los objetivos entran en conflicto o cambian

Los objetivos se mueven. Una fusión agrega un mercado, un regulador cambia un plazo o la junta retrasa un lanzamiento. Un registro de riesgos construido sobre las metas del año pasado seguirá informando las amenazas del año pasado.

Cuando un objetivo cambia, haga tres cosas antes de volver a puntuar. Primero, marque qué riesgos estaban ligados al objetivo anterior y perderían relevancia. Segundo, pregunte al dueño del objetivo qué contaría ahora como fracaso y para cuándo. Tercero, verifique si el cambio crea nuevas obligaciones, como una restricción de transferencia de datos o un compromiso con clientes, que necesiten una entrada de riesgo.

Una prueba simple ayuda. Tome los cinco riesgos principales del trimestre anterior y pregunte si cada uno todavía tiene un camino hacia un objetivo actual. Si cuatro de cinco no lo tienen, el registro está describiendo el pasado.

:::predict A un equipo de riesgo le piden clasificar el riesgo de un proveedor nuevo. El proveedor no aloja datos de clientes y respalda una herramienta de back office con una alternativa manual. La matriz genérica del equipo lo puntúa alto porque el proveedor es nuevo. ¿Qué falta en el análisis?

El vínculo con un objetivo y un compromiso. Un proveedor nuevo no es un riesgo por sí mismo. El equipo debe preguntar qué objetivo respalda la herramienta, qué ocurre si la herramienta no está disponible, cuánto aguanta la alternativa manual y si algún plazo del objetivo depende de ella. Con esa información la calificación puede bajar o el equipo puede encontrar otra inquietud, como una cláusula contractual que bloquea una salida rápida. La puntuación genérica respondió a una pregunta que el negocio no hizo.

:::

:::exam-lens Rastrear los riesgos hasta la estrategia y las metas

La conexión entre la gestión del riesgo y la estrategia, las metas y los objetivos es el núcleo aquí, junto con distinguir ese vínculo de tres vecinos cercanos: la puntuación genérica de riesgos, un equipo central de riesgo y las listas de verificación de cumplimiento. Un escenario puede describir un registro con puntuaciones y responsables pero sin vínculo con las metas de negocio, o una junta que pregunta por qué importa un riesgo. La decisión consiste en rastrear los riesgos hasta los objetivos y usar ese rastro para fijar prioridades y criterios. Las confusiones comunes incluyen tratar un programa integrado como un departamento central, tratar una puntuación genérica alta como prueba de impacto de negocio y suponer que cada riesgo debe mapear a una meta antes de poder registrarse. Registre el riesgo y luego haga explícito el vínculo.

:::

:::warning Una puntuación sin decisión

Una matriz de riesgo puede producir un número ordenado que sobrevive a cada auditoría y no cambia nada. La señal de alerta es una reunión de revisión cuyo único resultado es una puntuación actualizada. Antes de la reunión, decida qué aprobaciones, opciones de financiamiento o cambios de control dependen del resultado. Si ninguno depende, corte la puntuación y pase el tiempo con el dueño del objetivo. El registro será más pequeño y más útil.

:::

## Volver a la visión de una página de Northwind

Para el martes, el equipo de riesgo tiene una página que la junta puede leer. Nombra el objetivo de la expansión y la ventana de lanzamiento, enumera seis riesgos que pueden mover la ventana y muestra para cada uno el responsable, la evidencia y la decisión solicitada.

La jefa de riesgo agrega una línea a la página: el riesgo principal es una aprobación de interfaz de aduanas que está en manos de una agencia, no de Northwind. Ese único hecho cambia la petición. La junta no puede eliminar el riesgo, pero puede financiar un proceso alternativo con un agente de aduanas y fijar una fecha de decisión. Eso es la alineación en la práctica: la conversación de riesgo produce una opción que la estrategia puede usar.
