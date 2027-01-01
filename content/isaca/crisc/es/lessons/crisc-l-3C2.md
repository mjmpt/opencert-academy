---
id: crisc-l-3C2
exam: crisc
lang: es
title: "Datos de riesgo: recopilar, combinar y cuestionar las cifras"
summary: "Muestra cómo recopilar datos de riesgo y control para una decisión, agregarlos entre unidades sin perder el significado, validarlos contra los registros de origen y analizarlos con sus límites declarados."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief El sorprendente paquete de riesgos de Continental Rail

El paquete mensual de riesgos empresariales de Continental Rail informa que la exposición total cayó un 20 por ciento en marzo. La junta recibe la noticia con agrado hasta que un director pregunta qué regiones mejoraron. El paquete combina puntuaciones de tres regiones: una califica los riesgos en una escala de cinco puntos, otra usa una escala de diez puntos y otra informa la pérdida esperada en moneda local. Dos regiones enviaron datos tarde, un incidente aparece dos veces con números de referencia distintos y una región cambió su método de puntuación en febrero sin avisar al equipo de riesgos. El jefe de riesgos tiene cinco días para explicar qué significa la cifra.

:::

## Empiece por la decisión que los datos deben sustentar

La recopilación de datos de riesgo no es un ejercicio de cosecha. Cada solicitud de datos debe rastrearse hasta una decisión que alguien necesita tomar: si un riesgo supera la tolerancia, dónde gastar un presupuesto de controles, si un tratamiento está funcionando o qué decir a la junta. Si ninguna decisión depende de un campo, deje de recopilarlo. Esa prueba mantiene el conjunto de datos lo bastante pequeño para validarlo.

Para Continental Rail, la junta quiere saber si la exposición de la organización está mejorando y dónde se necesita atención. Los datos necesarios para responder eso son más estrechos que lo que contiene el paquete. Necesita una vista consistente de los principales riesgos, su movimiento desde el período anterior, la evidencia detrás del movimiento y cualquier región donde cambió el método. No necesita cada riesgo de cada región combinado en una sola cifra con una falsa sensación de precisión.

NIST SP 800-137 describe el desarrollo de una estrategia de monitoreo continuo y la implementación de un programa de monitoreo continuo. Su propósito incluye visibilidad de los activos organizativos, conciencia de amenazas y vulnerabilidades, y visibilidad de la eficacia de los controles de seguridad desplegados. La visibilidad es la meta correcta para la recopilación. Una métrica que nadie puede rastrear hasta un registro de origen no es visibilidad; es una afirmación.

## Recopilación: fuentes, definiciones y metadatos

Un conjunto de datos de riesgo suele extraerse de varias fuentes: el registro de riesgos, las evaluaciones de controles, los registros de incidentes, los indicadores clave, los informes de proveedores, los hallazgos de auditoría y los análisis de impacto empresarial. Cada fuente tiene un dueño y un método de recopilación. El equipo de riesgos debe documentar ambos.

Tres prácticas hacen confiable la recopilación:

1. Defina cada campo una sola vez, en un glosario que toda la organización use. Riesgo alto debe significar lo mismo en el registro de una unidad de negocio y en el informe empresarial.
2. Registre la fuente y la fecha de extracción de cada cifra. Una cifra sin fecha no se puede comparar con otra cifra.
3. Capture el cambio de método. Si una región cambia su escala, umbral o fórmula, el cambio es parte de los datos, no una explicación agregada después.

NIST SP 800-53A incluye orientación sobre el análisis de los resultados de evaluación, y la misma disciplina se aplica a los datos de riesgo: el análisis parte de criterios y evidencia documentados, no de un resumen que alguien preparó. Para Continental Rail, el cambio de método de febrero en una región es lo primero que el equipo de riesgos debió capturar. Sin él, la comparación de marzo mezcla dos reglas distintas.

## Agregación: escalas comunes y detalle perdido

El glosario de ISACA define la agregación de riesgos como el proceso de integrar evaluaciones de riesgo a nivel corporativo para obtener una vista completa del riesgo general de la empresa. Integración es la palabra clave. Sumar cifras de escalas distintas no es integración; es aritmética con unidades incompatibles.

La tabla siguiente muestra los envíos de marzo antes y después de la normalización.

| Región | Método local | Valor informado | Puntuación normalizada de 1 a 5 | Nota |
|---|---|---|---|---|
| Norte | Probabilidad por impacto en cinco puntos | 12 | 2.4 | Método estable desde enero |
| Sur | Puntuación de riesgo en diez puntos | 74 | 3.7 | Convertida con un mapeo documentado |
| Oeste | Pérdida anual esperada en moneda local | 2.4 millones | 4.2 | Convertida con bandas de pérdida de finanzas |
| Oeste (método de febrero) | Puntuación en cinco puntos | 3.1 | 3.1 | Método anterior, no comparable |

Dos lecciones están en la tabla. Primero, la aparente mejora o deterioro de la región Oeste depende del cambio de método, no de un cambio real en el riesgo. Segundo, el total empresarial se puede calcular solo después de que cada fuente se mapea a una escala común con el mapeo escrito. Aun así, promediar puntuaciones ordinales pierde información. Una región con un riesgo severo y nueve riesgos bajos puede tener el mismo promedio que una región con diez riesgos moderados, y las dos necesitan respuestas distintas.

Una buena agregación conserva el detalle a nivel de unidad junto a la vista empresarial. La junta ve la comparación normalizada, y el equipo de riesgos puede profundizar en la puntuación original, el registro de origen y el mapeo. Si la vista empresarial no se puede rastrear hasta un registro regional, es una presentación, no una agregación.

## Validación: completitud, exactitud y puntualidad

La validación pregunta si los datos son aptos para la decisión. Cuatro verificaciones cubren la mayoría de los problemas.

| Verificación | Pregunta | Prueba |
|---|---|---|
| Completitud | ¿Están presentes todas las unidades y los riesgos esperados? | Comparar la lista enviada con el registro autoritativo o el organigrama |
| Exactitud | ¿El valor coincide con el registro de origen? | Recalcular una muestra desde el sistema de origen |
| Consistencia | ¿Se aplican las definiciones y escalas de la misma manera? | Comparar las notas de método entre períodos y unidades |
| Puntualidad | ¿Son los datos lo bastante actuales para la decisión? | Comparar las fechas de extracción con el corte de informes |

La completitud suele ser la primera falla. Una región omite un riesgo porque el dueño no respondió, y el total cae sin que nadie lo note. El validador compara el envío con el período anterior y con el registro de riesgos, y luego da seguimiento a cada elemento faltante. La exactitud se verifica trazando una muestra de cifras hasta el registro de origen, como un auditor traza una transacción hasta un libro mayor. La consistencia se verifica leyendo las notas de método, no solo las cifras. La puntualidad se verifica por la fecha de extracción, porque un informe armado con tres semanas distintas puede mezclar un riesgo resuelto con uno nuevo.

Los dos incidentes duplicados en el paquete de Continental Rail ilustran una falla relacionada: la deduplicación. El mismo evento registrado con dos números de referencia infla los recuentos de frecuencia y puede contar dos veces el impacto. Una regla de coincidencia por fecha, ubicación y descripción captura la mayoría de los duplicados, pero alguien debe revisar las coincidencias antes de publicar el informe.

## Análisis: tendencias, segmentos y límites

El análisis convierte datos validados en un juicio. Tres hábitos lo mantienen honesto.

Primero, compare lo comparable. Una tendencia mes a mes solo tiene sentido cuando el método, el alcance y el umbral se mantuvieron constantes. Cuando un método cambia, reformule el período anterior o marque la serie como interrumpida.

Segundo, segmente antes de resumir. Los totales empresariales ocultan la concentración. Un operador ferroviario puede descubrir que una región concentra la mayor parte de la exposición, o que la mayor parte del recuento proviene de riesgos de bajo impacto mientras la mayor parte del impacto proviene de dos entradas de alto impacto. La segmentación por región, categoría de riesgo o proceso de negocio suele cambiar la decisión.

Tercero, declare el límite de los datos. Una puntuación de riesgo es una estimación construida con supuestos. Puede decir a la junta que la exposición se concentra en los sistemas de señalización; no puede probar que ocurrirá una falla el próximo trimestre. NIST SP 800-137 enmarca el monitoreo continuo como una garantía continua de que los controles de seguridad planificados e implementados están alineados con la tolerancia al riesgo de la organización. El juicio de alineación necesita la evidencia y los supuestos, no solo la puntuación.

:::predict El paquete de marzo de Continental Rail muestra la exposición total un 20 por ciento abajo, impulsada sobre todo porque la región Oeste pasó de 3.1 a 4.2 después de cambiar su método de puntuación. ¿Debe la junta aceptar que la exposición mejoró?

No. El cambio del Oeste es un cambio de medición, no evidencia de reducción del riesgo. La junta debe pedir que los riesgos del Oeste se reformulen con el método anterior o que el método nuevo se aplique al período anterior, y luego comparar. Si la vista reformulada todavía muestra mejora, la mejora es real. Si no, el paquete describe un cambio en los informes, no un cambio en el riesgo.

:::

## Ejemplo trabajado: reconstruir el paquete mensual

El equipo de riesgos reconstruye el paquete en cinco pasos.

1. Enumerar las decisiones que el paquete sustenta: supervisión de la junta sobre los diez riesgos principales, desempeño regional e incumplimientos de tolerancia.
2. Reducir el envío a los campos que esas decisiones necesitan: referencia de riesgo, región, dueño, puntuación, método, fecha de origen y estado de la acción.
3. Mapear la puntuación de cada región a la escala común de cinco puntos y publicar el mapeo junto con el paquete.
4. Validar la completitud contra el registro de riesgos, trazar cinco cifras por región hasta los registros de origen y fusionar los incidentes duplicados haciendo coincidir fecha, ubicación y descripción.
5. Presentar la vista empresarial con el detalle regional y una línea separada para los cambios de método, de modo que la junta vea qué se movió y por qué.

El paquete reconstruido muestra que el cambio real de febrero a marzo es un aumento del 4 por ciento en la exposición, no una disminución del 20 por ciento. La diferencia proviene de reformular la región Oeste con un método consistente y eliminar un incidente duplicado. La decisión de la junta cambia de reconocer una mejora a financiar el control del sistema de señalización.

:::exam-lens Convertir datos de riesgo sin procesar en una vista validada

Los datos de riesgo y control sin procesar se vuelven útiles solo después de convertirse en una vista validada que sustenta una decisión. Un escenario puede describir puntuaciones de escalas distintas sumadas entre sí, un total que cayó porque una unidad no informó, incidentes duplicados, un cambio de método presentado como mejora o una muestra trazada a la fuente equivocada. El trabajo implica definir primero la pregunta, mapear las fuentes a una escala común, probar la completitud y la exactitud, y conservar el detalle a nivel de unidad detrás del agregado. Las confusiones comunes incluyen tratar la agregación como una suma simple, tratar un total informado como completo sin conciliación, tratar un cambio de método como un cambio de riesgo y tratar la precisión de la cifra como confianza en la estimación.

:::

:::warning El tablero limpio sin linaje

Un tablero que no puede mostrar el registro de origen detrás de una cifra es un riesgo en sí mismo. Elija cualquier cifra de la página y pida su fuente, fecha de extracción y cálculo. Si la respuesta tarda más de un día, la cadena de informes está rota en algún punto. Corrija el linaje antes de agregar otro gráfico, porque una decisión de la junta basada en una cifra no rastreable no se puede defender cuando la cifra se cuestiona.

:::

## De vuelta a la junta de Continental Rail

El jefe de riesgos presenta el paquete reformulado con los cambios de método, el duplicado y los envíos faltantes señalados. La junta no recibe una sola cifra para recordar. Recibe una vista que puede cuestionar, que es para lo que sirve un informe de riesgos.

El objetivo 3C2 le pide recopilar datos con un propósito, agregarlos sin perder su significado, validarlos contra las fuentes y analizarlos con sus límites declarados. Ese trabajo es menos visible que un tablero, pero es lo que hace confiable al tablero.
