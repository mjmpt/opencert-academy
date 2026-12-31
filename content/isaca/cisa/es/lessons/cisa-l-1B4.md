---
id: cisa-l-1B4
exam: cisa
lang: es
title: Usar analítica sin confiar ciegamente en el resultado
summary: Un equipo recibe una exportación grande de transacciones y busca pagos duplicados y acciones inusuales de administrador.
---
:::brief Caso operativo
Un equipo recibe una exportación grande de transacciones y quiere encontrar pagos duplicados a proveedores y acciones inusuales de administradores. Los datos provienen de dos sistemas con identificadores diferentes.
:::

## La analítica amplía lo que puede revisar el auditor

La analítica de auditoría usa datos para identificar patrones, relaciones, excepciones y cambios que orientan el trabajo. Un script puede comparar muchos registros más rápido que una revisión manual. Esto no valida el resultado por sí solo. El auditor debe comprender fuente, población, campos, transformación y lógica antes de confiar en la salida.

El equipo quiere detectar pagos duplicados a proveedores. Finanzas guarda facturas por identificador de proveedor. Compras conserva otro identificador de abastecedor. Si los identificadores no se relacionan de manera consistente, una unión puede omitir coincidencias o mezclar entidades distintas. Antes del análisis, el equipo necesita una correspondencia confiable, una definición de duplicado y una comprobación de integridad en ambas poblaciones fuente.

La analítica puede apoyar planificación, pruebas de control, procedimientos sustantivos, monitoreo continuo y seguimiento. Puede señalar dónde conviene investigar más. No prueba automáticamente fraude, falla de control ni impacto de negocio. Un valor atípico es una señal para indagar. El auditor determina qué significa.

:::brief Pagos que parecen duplicados
La consulta encuentra dos pagos del mismo importe y fecha de factura. Uno pertenece a un proveedor con otra entidad legal y otro número de factura. Otro parece ser un pago dividido que ingresaron dos unidades. El resultado sirve para dirigir la atención, pero el auditor debe revisar registros fuente y entender el proceso antes de llamar duplicado a cualquiera.
:::

## Enfoque el análisis en un objetivo de auditoría

Empiece con la pregunta. «Buscar actividad inusual» es demasiado amplio. «Identificar facturas con el mismo proveedor, referencia, moneda e importe pagadas más de una vez durante el trimestre» define un patrón que se puede probar. El auditor debe determinar si créditos, reversos, divisas y facturas divididas afectan la lógica.

Para actividad de administrador, defina cuentas privilegiadas, operaciones pertinentes, período, fuentes y comportamiento que requiere investigación. Un volumen alto de actividad puede ser normal durante una versión. Una operación poco frecuente puede ser crítica si cambia una regla de pagos. La analítica necesita criterios vinculados al riesgo y al proceso.

Defina población y unidad de análisis. La unidad puede ser factura, pago, cambio de acceso o evento. Indique las fuentes incluidas y excluidas, la fecha de extracción y el tratamiento de cancelaciones, reversos, registros nulos y duplicados. Si los datos se recopilaron para facturación y no auditoría, compruebe si campos y períodos sirven al objetivo.

## Valide datos fuente antes de transformarlos

Antes de aplicar lógica, revise integridad, exactitud, definiciones y consistencia. Concilie conteos y totales con informes reconocidos. Compruebe cobertura temporal, campos obligatorios, valores vacíos, precisión y cambios de formato. Identifique quién generó el archivo y qué parámetros utilizó. Un informe con nombre «completo» puede excluir anulaciones o proveedores inactivos.

Cuando combina sistemas, documente la clave de unión y su calidad. Examine correspondencias uno a uno, faltantes y casos con varias coincidencias. Una tabla de conversión necesita dueño, fecha y fuente. Pruebe entidades conocidas para determinar si se unen correctamente. No asuma que dos campos con nombre similar representan lo mismo.

Conserve originales y registre transformaciones. Normalizar espacios, fechas o moneda puede ser necesario, pero cambia el dato. Explique fórmula y motivo. Compare resultados antes y después en casos conocidos. Evite reemplazar un valor nulo por cero sin entender qué representa; tal cambio puede crear patrones que no existían.

## Diseñe y pruebe la lógica analítica

Traduzca el criterio a una regla. Para pago duplicado, defina campos coincidentes, estado, intervalo y tratamiento de reversos o cuotas. Para actividad administrativa, describa cuentas y acciones que crean una excepción, umbral y ventanas temporales. La regla debe poder explicar por qué un elemento aparece y qué evidencia se necesita para evaluarlo.

Pruebe la lógica con casos conocidos. Incluya duplicados confirmados, pagos legítimos similares, cuotas divididas, transacciones revertidas y valores de límite. Inspeccione una muestra de resultados y otra de registros no marcados. Esto puede revelar falsos positivos y casos que la regla omite. Un resultado sin alertas puede reflejar una regla demasiado estrecha, datos incompletos o ausencia real de excepciones.

| Etapa analítica | Pregunta de control | Evidencia que se debe conservar |
| --- | --- | --- |
| Extracción | ¿La consulta cubrió período y fuentes previstos? | Consulta, parámetros, totales y dueño de fuente |
| Preparación | ¿Se normalizaron o excluyeron registros? | Script de transformación y registro de cambios |
| Análisis | ¿La lógica representa el objetivo? | Definición, casos de prueba y versión |
| Validación | ¿Casos conocidos produjeron resultados esperados? | Repetición, conciliación y ejemplos revisados |
| Investigación | ¿Qué significan excepciones en contexto? | Registros fuente, respuesta y resolución |
| Conclusión | ¿Qué población y riesgo sustenta la salida? | Límites y conclusión vinculada a evidencia |

## Interprete resultados con escepticismo profesional

Una excepción no es un hallazgo hasta investigarla. Obtenga factura, aprobación, datos de proveedor, confirmación bancaria, reverso u otra evidencia fuente. Compare con el flujo de negocio y pida contexto al dueño. La explicación debe corroborarse cuando sea posible. Un pago similar puede ser una cuota válida o un duplicado; la consulta sola no decide.

Considere falsos positivos, falsos negativos y sesgo de datos. Una regla puede señalar pagos válidos por formatos distintos. Puede omitir un duplicado si el proveedor usó otra cuenta o referencia. Compare resultados con incidentes y conocimiento del proceso. Documente qué pruebas muestran confiabilidad y qué casos quedan inciertos.

Evite inferir intención. Una acción administrativa inusual puede corresponder a mantenimiento, emergencia, prueba o abuso. Revise tickets, horarios, identidad, cambios aprobados y actividad relacionada. Informe hechos sustentados y limitaciones, no una motivación que los datos no prueban.

## Proteja datos y gestione riesgos de herramientas

Los archivos analíticos pueden incluir información personal y financiera. Use repositorios autorizados, limite acceso, proteja credenciales, defina retención y evite exponer datos en logs de script. Compruebe que el equipo use copias de trabajo protegidas y que exportaciones temporales se eliminen conforme al proceso.

Controle scripts y consultas usados en la auditoría. Conserve versión, fecha, autor y revisión de cambios materiales. Una consulta escrita por el dueño puede ser útil, pero el auditor valida la lógica. Inspeccione scripts obtenidos de fuentes externas antes de ejecutarlos. Guarde credenciales de forma segura y no las incruste en código ni papeles.

La automatización aumenta escala y consistencia, pero también amplifica errores. Una unión incorrecta aplicada a todos los registros produce un error masivo y consistente. El revisor debe inspeccionar lógica y ejemplos, no inferir exactitud por volumen ni presentación. Documente analista responsable y revisión realizada.

## Revise la consulta de pagos

El equipo concilia primero la exportación financiera con totales del período y comprueba si se representaron pagos cancelados o revertidos. Valida la correspondencia de proveedores con registros de compras. La consulta agrupa facturas por proveedor, referencia, moneda, importe y estado. También marca referencias parecidas para encontrar posibles errores de transcripción.

El auditor prueba la consulta con cuotas válidas conocidas y duplicados anteriores. Después revisa cada resultado frente a facturas, aprobaciones, confirmación bancaria y notas de crédito. Confirma un duplicado. Otro es una cuota válida. Un tercero sigue sin resolver porque el identificador no se relaciona con entidad legal. El informe comunica la condición confirmada y la limitación, no todos los resultados como hallazgos.

Para eventos administrativos, un análisis separado agrupa acciones por cuenta y operación. El equipo comprueba la zona horaria, excluye actividad programada solo después de validar el registro de cuentas de servicio e inspecciona acciones privilegiadas en torno a la versión. Un volumen inusual guía seguimiento, pero no demuestra intención.

## Mantenga el análisis reproducible

Otro revisor debe poder volver a ejecutar o inspeccionar el análisis. Conserve consulta, archivos fuente o referencias, definiciones de campo, parámetros, historial de transformaciones, resultados, validaciones y resolución de excepciones. Marque como exploratorios los análisis cuya lógica o datos no se validaron. Registre versión y fecha de extracción.

Si la organización cambia la consulta después de la auditoría, conserve la versión usada para la conclusión. Si una versión de sistema cambia el significado de datos, reevalúe validez. La analítica se puede reutilizar solo si siguen aplicando población, definiciones y supuestos de riesgo.

## Lo que evalúa este objetivo

Ante un conjunto grande de datos, primero defina objetivo y población. Valide insumos y lógica. Pruebe con casos conocidos. Investigue excepciones mediante evidencia fuente. Mantenga la conclusión dentro de lo que realmente establece el análisis.

:::exam-lens Trate la salida como una pista hasta validarla
Prefiera una respuesta que valide datos fuente y lógica, y luego corrobore excepciones con evidencia independiente. El resultado de consulta no prueba por sí solo una falta ni un control fallido.
:::
