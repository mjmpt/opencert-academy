---
id: crisc-l-2B4
exam: crisc
lang: es
title: "Elegir un método de análisis de riesgo que se ajuste a la decisión"
summary: "Compara métodos de análisis de riesgo cualitativos, semicuantitativos y cuantitativos, muestra cómo las estimaciones de escenario convierten frecuencia y pérdida en un rango defendible y explica cómo el análisis difiere de la evaluación de riesgo."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Actualización del sistema de control de Northgrid Power

Northgrid Power planea reemplazar las unidades terminales remotas de su red de transmisión durante dieciocho meses. La junta pide una cifra de riesgo que pueda comparar con el presupuesto del proyecto. El equipo de ingeniería trae un mapa de calor con casillas rojas, ámbar y verdes y ninguna explicación de cómo se eligieron los colores. El regulador pregunta cómo la empresa estimó la probabilidad de un compromiso del sistema de control y qué evidencia respalda la estimación. El equipo de riesgos tiene tres semanas para producir un análisis que sirva tanto a la decisión de inversión como a la revisión regulatoria.

:::

## El método sigue a la decisión

Un método de análisis de riesgo es un conjunto de reglas para convertir incertidumbre en una declaración sobre la que alguien puede actuar. El método debe ajustarse a la decisión. Un equipo que elige entre dos oficinas necesita una comparación rápida. Una junta que aprueba una inversión de red a quince años necesita estimaciones que se puedan cuestionar y comparar con cifras financieras. Un regulador que pregunta por un escenario de seguridad necesita los supuestos, las fuentes y el rango detrás de la respuesta.

NIST SP 800-30 brinda orientación para realizar evaluaciones de riesgo de sistemas y organizaciones federales de información, y ubica las evaluaciones en los tres niveles de la jerarquía de gestión de riesgos. Su propósito declarado es dar a los líderes superiores y ejecutivos la información que necesitan para elegir un curso de acción frente a los riesgos identificados. Ese propósito es una prueba útil para cualquier método: ¿el resultado le dice a quien decide qué cambia si elige una opción en lugar de otra?

NIST también describe la evaluación de riesgo como un examen sistemático del riesgo mediante procesos, métodos y herramientas disciplinados. Sistemático significa que los pasos son repetibles y los supuestos son visibles. Un método que produce una respuesta distinta según quién dirija el taller no es disciplinado, aunque el taller sea animado.

## Tres familias de métodos

La mayoría de los métodos caben en tres familias, con híbridos entre ellas. La tabla las compara en las preguntas que importan para la selección.

| Familia | Qué produce | Buena para | Límite principal |
|---|---|---|---|
| Cualitativa | Calificaciones como baja, media o alta a partir de criterios definidos | Filtrar muchos riesgos, construir una visión compartida | Las calificaciones ocultan el tamaño de la pérdida y resisten la comparación con dinero |
| Semicuantitativa | Puntuaciones construidas con escalas ordenadas, a menudo multiplicadas o ponderadas | Comparar riesgos de una cartera con datos limitados | Las escalas implican una precisión que no tienen si los anclajes son vagos |
| Cuantitativa | Frecuencia y pérdida estimadas, a menudo como rangos y valores esperados | Inversiones mayores, seguros, preguntas regulatorias | Necesita datos y estimaciones calibradas; la falsa precisión es un riesgo |

El glosario de ISACA define el análisis de riesgo como un proceso que estima la frecuencia y la magnitud de los escenarios de riesgo de TI. Esa definición aplica a las tres familias. La diferencia es la forma de la estimación: una etiqueta, una puntuación o una distribución. Cualquiera sea la forma que elija, el análisis debe indicar qué significa la estimación de frecuencia, eventos por año o una probabilidad durante un período, y qué cubre la magnitud, como costo directo, inactividad, penalización regulatoria o daño.

## Análisis de escenarios: describir frecuencia y magnitud

Un escenario es una historia breve sobre cómo un evento de amenaza llega a un activo y qué sigue. Le da al análisis algo concreto que estimar. NIST IR 8286A describe documentar la probabilidad y el impacto de eventos de amenaza mediante registros de riesgos que alimentan el perfil de riesgo empresarial, y ofrece métodos para determinar riesgos en el contexto de una tolerancia y un apetito declarados.

Un escenario útil tiene cinco partes: la fuente de amenaza, la vulnerabilidad o condición que explota, el evento, el activo o proceso afectado y la consecuencia. Para Northgrid: un actor externo explota un servicio de acceso remoto sin parche en una pasarela de subestación, obtiene control de los comandos de conmutación y causa una interrupción no planificada en dos alimentadores. Con esa descripción, los ingenieros pueden discutir la probabilidad y el personal de operaciones puede discutir el impacto. Sin ella, el debate deriva entre eventos imaginados distintos.

El glosario de ISACA también define un factor de riesgo como una condición que puede influir en la frecuencia, la magnitud y, en última instancia, el impacto en el negocio de un escenario. Factores como el retraso de parches, la segmentación de red y la capacitación de operadores pertenecen al análisis como impulsores de la estimación. También muestran dónde un cambio de control movería el número.

## Un ejemplo trabajado: pérdida esperada en Northgrid

Northgrid compara dos escenarios para el programa de reemplazo. Las cifras son estimaciones ilustrativas producidas con el equipo de ingeniería, y cada una se presenta como un rango antes de elegir un valor central.

| Escenario | Frecuencia por año | Pérdida por evento | Pérdida anual esperada |
|---|---|---|---|
| El compromiso de una pasarela de subestación causa una interrupción en dos alimentadores | 0.2 (rango 0.1 a 0.4) | $3 millones (rango $2 millones a $5 millones) | $600,000 |
| Una actualización de firmware fallida causa un funcionamiento incorrecto de relés | 0.05 (rango 0.02 a 0.1) | $15 millones (rango $8 millones a $20 millones) | $750,000 |

El cálculo es simple: la pérdida anual esperada es igual a la frecuencia por la pérdida por evento. El segundo escenario tiene el valor esperado más alto, 750,000 frente a 600,000, aunque es mucho menos probable. Ese resultado suele sorprender a los equipos que clasifican solo por probabilidad. Tampoco termina la discusión. Los rangos se superponen, las estimaciones de pérdida tienen distinta confianza y el segundo escenario puede reducirse con un despliegue por etapas que el primero no puede usar.

El equipo presenta tres cosas a la junta: las estimaciones centrales, los rangos y los supuestos detrás de cada rango. También muestra el efecto de un control propuesto. Si un despliegue escalonado de firmware reduce la frecuencia del segundo escenario de 0.05 a 0.02, su pérdida anual esperada baja a 300,000 con la misma estimación de pérdida. La junta ahora puede comparar el costo del control con un cambio en la pérdida esperada, y puede ver qué tan sensible es esa comparación a los supuestos.

## Calibración, sesgo y calidad de las entradas

Las estimaciones cuantitativas valen solo tanto como las personas y los datos detrás de ellas. Dos sesgos aparecen a menudo. El anclaje ocurre cuando un equipo parte de una cifra del proveedor o de la estimación del año anterior y ajusta demasiado poco. El optimismo ocurre cuando las personas que poseen un sistema estiman su tasa de falla y su tiempo de recuperación. Ambos se reducen pidiendo rangos primero, usando estimaciones independientes y comparando estimaciones pasadas con lo que realmente ocurrió.

La calibración es la práctica de comprobar si las probabilidades estimadas coinciden con los resultados a lo largo del tiempo. Un equipo que dice que un escenario tiene una probabilidad anual del 10 por ciento debería esperar aproximadamente una ocurrencia en diez años, y debería revisar el registro. Cuando faltan datos, el juicio experto estructurado con razonamiento documentado es mejor que un solo número sin fuente. El análisis también debe registrar qué evidencia no estaba disponible, porque una fuente de datos faltante es un riesgo para el propio análisis.

El glosario de ISACA separa el análisis de la evaluación. La evaluación de riesgo compara el riesgo estimado con criterios de riesgo dados para determinar su importancia. Esa separación importa: el análisis produce frecuencia y magnitud, mientras que la evaluación decide si el resultado es aceptable frente al apetito y la tolerancia. Mezclar las dos produce razonamiento circular, donde un riesgo se califica alto porque es inaceptable e inaceptable porque se califica alto.

## Documentar el método y sus supuestos

Un análisis que no se puede repetir es una opinión con una hoja de cálculo. La nota del método debe ser lo bastante corta para leerla y lo bastante específica para reproducirla. Incluya el alcance, las declaraciones de escenario, las escalas o modelos usados, las fuentes de datos y sus fechas, los supuestos, las personas consultadas y la sensibilidad del resultado a los supuestos principales.

Guarde la nota del método junto al resultado, no en una carpeta separada. Cuando un regulador o un auditor pregunta cómo se produjo la estimación, la respuesta debe estar a un documento de distancia. Cuando cambia un control, la nota muestra qué entrada debe moverse y cuál debe quedarse fija.

:::predict La junta de Northgrid pide un solo número para el escenario de compromiso de la pasarela y rechaza el rango por indeciso. ¿Qué debe proporcionar el equipo de riesgos?

Proporcione la estimación central con su rango y los supuestos que impulsan el rango, y explique qué decisión apoya el rango. Un solo número sin rango invita a una falsa confianza y no puede mostrar cómo un control cambia la estimación. El equipo aún puede dar a la junta una cifra principal, 600,000 de pérdida anual esperada, mientras mantiene visibles el rango y los impulsores principales. Si la junta necesita un número más firme para una decisión, la respuesta correcta es más evidencia o un alcance más estrecho, no un rango más silencioso.

:::

:::exam-lens Seleccionar métodos de análisis cualitativos o cuantitativos

Elegir y usar métodos de análisis de riesgo significa separar el análisis de la evaluación, la calificación y la selección de respuesta. Un escenario puede darle una decisión, un conjunto de datos y dos métodos candidatos, o puede mostrar un mapa de calor usado donde se necesita una comparación financiera. El ajuste es la prueba: métodos cualitativos para filtrar y compartir entendimiento, métodos cuantitativos para inversiones mayores y preguntas regulatorias, y un rango documentado cuando las estimaciones son inciertas. Confusiones comunes incluyen tratar una calificación de riesgo como un análisis, comparar puntuaciones construidas en escalas distintas y presentar una estimación puntual como si fuera un hecho medido. Otra trampa es saltar del análisis a la respuesta sin evaluar el resultado frente al apetito y la tolerancia.

:::

:::warning Un mapa de calor no es una estimación

Un mapa de calor es una presentación de calificaciones. Si los criterios subyacentes son vagos, los colores se ven precisos mientras el juicio detrás queda oculto. Dos equipos pueden ubicar un riesgo en la casilla roja por razones distintas y con pérdidas esperadas distintas. Antes de que un mapa de calor impulse financiamiento, pregunte qué frecuencia y magnitud implica la casilla roja, quién la asignó y qué evidencia respalda la ubicación. Si nadie puede responder, el mapa es un inicio de conversación, no una base para una decisión mayor.

:::

## Vuelta a la revisión regulatoria de Northgrid

Northgrid entrega dos productos. El caso de inversión lleva la tabla de escenarios con rangos, pérdida anual esperada y la sensibilidad del resultado al despliegue escalonado. La respuesta regulatoria lleva la nota del método: cómo se construyeron los escenarios, qué informes de amenazas y datos de incidentes se usaron, a quién se consultó y dónde la evidencia era débil.

El regulador no aprueba la estimación. Confirma que la empresa puede explicar cómo llegó al número y cómo notaría si cambiaran los supuestos. La junta aprueba el programa con la condición de que el despliegue de firmware sea escalonado y que la estimación de frecuencia se revise después del primer año. El análisis hizo su trabajo: convirtió una casilla de color en una decisión con una razón y un punto de revisión.
