---
id: crisc-l-3C2
exam: crisc
lang: es
title: "Datos de riesgo: recopilar, combinar y cuestionar las cifras"
summary: "Muestra cómo recopilar datos de riesgo y control para una decisión, agregarlos entre unidades sin perder el significado, validarlos contra los registros de origen y analizarlos con sus límites declarados."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El sorprendente paquete de riesgos de Continental Rail

El paquete mensual de riesgos empresariales de Continental Rail informa que la exposición total cayó un 20 por ciento en marzo. La junta recibe la noticia con agrado hasta que un director pregunta qué regiones mejoraron. El paquete combina puntuaciones de tres regiones: una califica los riesgos en una escala de cinco puntos de probabilidad por impacto, otra usa una evaluación puntuada de diez puntos y otra informa la pérdida anual esperada en dólares después de que finanzas cambiara su escala en febrero sin avisar al equipo de riesgos. Dos regiones enviaron datos tarde y un incidente aparece dos veces con números de referencia distintos. El jefe de riesgos tiene cinco días para explicar qué significa la cifra.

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

Para este ejemplo, el equipo de riesgos documenta un mapeo de informe que coloca los valores presentados dentro de un rango de 0.0 a 5.0. El rango solo aplica a este informe. Las medidas de origen conservan sus propios límites inferiores, así que un 0.0 presentado no representa un mínimo compartido y los valores convertidos no son mediciones de riesgo con intervalos iguales.

La tabla siguiente muestra los envíos de ambos meses con los límites y la regla de conversión de cada medida.

| Región | Medida y límites | Febrero | Marzo | Valor informado en febrero | Valor informado en marzo | Regla de conversión |
|---|---|---|---|---|---|---|
| Norte | Probabilidad por impacto, 1 a 25 | 12 | 12 | 2.4 | 2.4 | Dividir entre 5; rango convertido de 0.2 a 5.0 |
| Sur | Evaluación puntuada, 10 a 100 | 74 | 74 | 3.7 | 3.7 | Dividir entre 20; rango convertido de 0.5 a 5.0 |
| Oeste | Puntuación en cinco puntos, 1 a 5 (retirada en febrero) | 2.6 | no se usa | 2.6 | no se usa | Método retirado, no comparable |
| Oeste | Pérdida anual esperada, de $0 a $3.0 millones | $1.86 millones | $2.52 millones | 3.1 | 4.2 | Dividir entre $0.6 millones; tope en 5.0 |

Dos lecciones están en la tabla. Primero, las filas del Oeste son comparables solo después de colocar la pérdida esperada de febrero en la misma regla de finanzas que marzo; la puntuación retirada de cinco puntos no se puede comparar con ninguno de los valores convertidos. Segundo, un rango de presentación no vuelve equivalentes medidas distintas. Los límites inferiores difieren y las conversiones no establecen intervalos iguales. Incluso un promedio de los valores presentados pierde información. Una región con un riesgo severo y nueve riesgos bajos puede tener el mismo promedio que una región con diez riesgos moderados, y las dos necesitan respuestas distintas.

Una buena agregación conserva el detalle a nivel de unidad junto a la vista empresarial. La junta ve los valores mapeados del informe, y el equipo de riesgos puede profundizar en la medida original, el registro de origen y el mapeo. Si la vista empresarial no se puede rastrear hasta un registro regional, es una presentación, no una agregación.

## Validación: completitud, exactitud y puntualidad

La validación pregunta si los datos son aptos para la decisión. Cuatro verificaciones cubren la mayoría de los problemas.

| Verificación | Pregunta | Prueba |
|---|---|---|
| Completitud | ¿Están presentes todas las unidades y los riesgos esperados? | Comparar la lista enviada con el registro autoritativo o el organigrama |
| Exactitud | ¿El valor coincide con el registro de origen? | Recalcular una muestra desde el sistema de origen |
| Consistencia | ¿Se aplican las definiciones y escalas de la misma manera? | Comparar las notas de método entre períodos y unidades |
| Puntualidad | ¿Son los datos lo bastante actuales para la decisión? | Comparar las fechas de extracción con el corte de informes |

La completitud suele ser la primera falla. Una región omite un riesgo porque el dueño no respondió, y el total cae sin que nadie lo note. El validador compara el envío con el período anterior y con el registro de riesgos, y luego da seguimiento a cada elemento faltante. La exactitud se verifica trazando una muestra de cifras hasta el registro de origen, como un auditor traza una transacción hasta un libro mayor. La consistencia se verifica leyendo las notas de método, no solo las cifras. La puntualidad se verifica por la fecha de extracción, porque un informe armado con tres semanas distintas puede mezclar un riesgo resuelto con uno nuevo.

El incidente registrado dos veces en el paquete de Continental Rail ilustra una falla relacionada: la deduplicación. El mismo evento registrado con dos números de referencia infla los recuentos de frecuencia y puede contar dos veces el impacto. Una regla de coincidencia por fecha, ubicación y descripción captura la mayoría de los duplicados, pero alguien debe revisar las coincidencias antes de publicar el informe.

## Análisis: tendencias, segmentos y límites

El análisis convierte datos validados en un juicio. Tres hábitos lo mantienen honesto.

Primero, compare lo comparable. Una tendencia mes a mes solo tiene sentido cuando el método, el alcance y el umbral se mantuvieron constantes. Cuando un método cambia, reformule el período anterior o marque la serie como interrumpida.

Segundo, segmente antes de resumir. Los totales empresariales ocultan la concentración. Un operador ferroviario puede descubrir que una región concentra la mayor parte de la exposición, o que la mayor parte del recuento proviene de riesgos de bajo impacto mientras la mayor parte del impacto proviene de dos entradas de alto impacto. La segmentación por región, categoría de riesgo o proceso de negocio suele cambiar la decisión.

Tercero, declare el límite de los datos. Una puntuación de riesgo es una estimación construida con supuestos. Puede decir a la junta que la exposición se concentra en los sistemas de señalización; no puede probar que ocurrirá una falla el próximo trimestre. NIST SP 800-137 enmarca el monitoreo continuo como una garantía continua de que los controles de seguridad planificados e implementados están alineados con la tolerancia al riesgo de la organización. El juicio de alineación necesita la evidencia y los supuestos, no solo la puntuación.

:::predict El paquete de marzo de Continental Rail muestra la exposición total un 20 por ciento abajo, con la región Oeste en 4.2 después de que finanzas cambiara su escala en febrero. ¿Debe la junta aceptar que la exposición mejoró?

No. El titular compara una vista de febrero construida con escalas mezcladas con una vista de marzo en una nueva escala de finanzas, y nunca muestra un total reformulado. Con la regla común, la pérdida de febrero del Oeste de 1.86 millones de dólares se convierte en 3.1 y la de marzo de 2.52 millones en 4.2; Norte y Sur no se movieron (2.4 y 3.7). El promedio sin ponderar de los tres valores presentados pasa de 3.07 a 3.43, alrededor del 12 por ciento. Trate esa cifra como una estadística de esta vista de informes, no como una tendencia válida de exposición: las escalas convertidas tienen mínimos distintos y no establecen intervalos iguales. El incidente duplicado cambia el recuento de incidentes, no las puntuaciones. La junta debe preguntar por qué subió la pérdida esperada del Oeste y pedir evidencia comparable y completa antes de afirmar una tendencia empresarial.

:::

## Ejemplo trabajado: reconstruir el paquete mensual

El equipo de riesgos reconstruye el paquete en cinco pasos.

1. Enumerar las decisiones que el paquete sustenta: supervisión de la junta sobre los diez riesgos principales, desempeño regional e incumplimientos de tolerancia.
2. Reducir el envío a los campos que esas decisiones necesitan: referencia de riesgo, región, dueño, puntuación, método, fecha de origen y estado de la acción.
3. Documentar y aplicar las reglas de mapeo del informe: dividir el producto de Norte entre 5, la evaluación de Sur entre 20 y la pérdida esperada del Oeste en millones entre 0.6 con tope en 5.0. Comprobar que cada valor convertido cabe en el rango de 0.0 a 5.0.
4. Validar la completitud contra el registro de riesgos (los dos envíos tardíos se siguieron antes de cerrar el paquete), trazar cinco cifras por región hasta los registros de origen y eliminar el incidente duplicado, que cambia el recuento de incidentes en uno y deja las puntuaciones iguales.
5. Presentar la vista empresarial con el detalle regional, ambos meses con la misma regla y el cambio de método en una línea separada, de modo que la junta vea qué se movió y por qué.

El paquete reconstruido no respalda una disminución del 20 por ciento. Norte y Sur no cambiaron (2.4 y 3.7 en ambos meses), mientras que la pérdida anual esperada del Oeste subió de $1.86 millones en febrero a $2.52 millones en marzo, y pasó de 3.1 a 4.2 con la regla de finanzas. El promedio sin ponderar de los tres valores presentados sube de 3.07 a 3.43, alrededor del 12 por ciento, pero esa estadística del informe no mide válidamente la exposición general porque las conversiones no establecen intervalos iguales. Quitar el duplicado reduce el recuento de incidentes en uno y no cambia las puntuaciones. La junta debe preguntar por qué subió la pérdida esperada del Oeste y pedir evidencia comparable y completa antes de afirmar una tendencia empresarial.

:::exam-lens Convertir datos de riesgo sin procesar en una vista validada

Los datos de riesgo y control sin procesar se vuelven útiles solo después de convertirse en una vista validada que sustenta una decisión. Un escenario puede describir puntuaciones de escalas distintas sumadas entre sí, un total que cayó porque una unidad no informó, incidentes duplicados, un cambio de método presentado como mejora o una muestra trazada a la fuente equivocada. El trabajo implica definir primero la pregunta, mapear las fuentes a una escala común, probar la completitud y la exactitud, y conservar el detalle a nivel de unidad detrás del agregado. Las confusiones comunes incluyen tratar la agregación como una suma simple, tratar un total informado como completo sin conciliación, tratar un cambio de método como un cambio de riesgo y tratar la precisión de la cifra como confianza en la estimación.

:::

:::warning El tablero limpio sin linaje

Un tablero que no puede mostrar el registro de origen detrás de una cifra es un riesgo en sí mismo. Elija cualquier cifra de la página y pida su fuente, fecha de extracción y cálculo. Si la respuesta tarda más de un día, la cadena de informes está rota en algún punto. Corrija el linaje antes de agregar otro gráfico, porque una decisión de la junta basada en una cifra no rastreable no se puede defender cuando la cifra se cuestiona.

:::

## De vuelta a la junta de Continental Rail

El jefe de riesgos presenta el paquete reformulado con los cambios de método, el duplicado y los envíos faltantes señalados. La junta no recibe una sola cifra para recordar. Recibe una vista que puede cuestionar, que es para lo que sirve un informe de riesgos.

El objetivo 3C2 le pide recopilar datos con un propósito, agregarlos sin perder su significado, validarlos contra las fuentes y analizarlos con sus límites declarados. Ese trabajo es menos visible que un tablero, pero es lo que hace confiable al tablero.
