---
id: cisa-l-1B2
exam: cisa
lang: es
title: Diseñar pruebas y muestras que sustenten la conclusión
summary: Un prestamista en línea procesó 18.000 cambios de acceso durante un trimestre. El auditor necesita evidencia de aprobación
  y anulaciones privilegiadas.
---
:::brief Caso operativo
Un prestamista en línea procesó 18.000 cambios de acceso de clientes durante un trimestre. El auditor necesita evidencia sobre aprobaciones y anulaciones privilegiadas, pero no puede revisar manualmente cada registro.
:::

## La población viene antes que la muestra

El muestreo examina menos elementos que la población completa y permite formular una conclusión sobre esa población. No corrige una población deficiente. Antes de seleccionar registros, el auditor debe identificar qué cuenta como unidad, de dónde provienen los registros y si abarcan el período y límite completos del sistema. Si la población omite cuentas de servicio o cambios manuales, una muestra del archivo no puede sustentar una conclusión sobre esos eventos excluidos.

La exportación del prestamista contiene 18.000 cambios. El auditor debe determinar si incluye altas, modificaciones, bajas, acciones de emergencia y cambios hechos por soporte del proveedor. Concilie los totales con otra fuente, como el informe de eventos del sistema o el registro de la mesa de ayuda. Investigue brechas antes de elegir elementos. Una población completa también debe tener identificadores estables, marcas de tiempo, actores y suficiente detalle para aplicar los criterios.

Defina el objetivo de prueba antes de seleccionar registros. El auditor puede probar si los cambios se aprobaron antes de implementarse, si las anulaciones privilegiadas se registraron y revisaron de manera independiente, o si se retiró oportunamente el acceso de personas dadas de baja. Cada objetivo usa atributos distintos y puede necesitar una población diferente. Mezclar transacciones distintas en una sola muestra puede ocultar excepciones y producir resultados ambiguos.

:::brief Una exportación que omite la ruta de riesgo
La persona administradora exporta cambios comunes de empleados desde el sistema de identidad. Las modificaciones de emergencia de administradores están en otro registro de eventos. Si el auditor selecciona una muestra aleatoria solo de la exportación, no puede incluir una anulación. Primero debe combinar poblaciones o probarlas por separado, y documentar el límite y la conciliación.
:::

## Decida si el muestreo responde la pregunta

El muestreo es útil cuando la población es grande y se pueden seleccionar elementos con un método definido. No siempre es necesario. Si hay pocas transacciones de alto impacto, puede ser práctico revisar todas. El auditor también puede seleccionar casos inusuales para investigar una inquietud conocida. Esa selección puede encontrar problemas, pero no sustenta por sí sola una estimación estadística de toda la población.

La unidad de muestreo debe coincidir con la prueba. Para aprobación de acceso, puede ser un cambio individual. Para baja de usuarios, un evento de terminación. Para un trabajo por lotes, una ejecución programada o configuración. Si la unidad no está clara, el auditor puede contar lo equivocado o probar solo parte del control.

Considere la evidencia y frecuencia. Una conciliación diaria puede tener 90 ejecuciones trimestrales. Una revisión de acceso puede ocurrir dos veces al año. La población de eventos no siempre equivale a la población de operaciones del control. Si la conclusión es si se hizo la revisión, puede ser más pertinente muestrear ciclos de revisión que cada cuenta de una sola revisión.

## Elija un método de muestreo según el riesgo

El muestreo estadístico usa selección basada en probabilidad y evaluación estadística. Bien diseñado y ejecutado, puede estimar una población con un nivel declarado de riesgo de muestreo. El no estadístico depende del juicio profesional, no de teoría de probabilidad. Puede ser apropiado para pruebas enfocadas, pero sus resultados no se deben presentar como proyección estadística.

El muestreo de atributos evalúa si cada elemento tiene una característica, como aprobación documentada. El muestreo de unidad monetaria selecciona valores y suele servir cuando la pregunta trata de sobrestimación de importes registrados. El muestreo de descubrimiento puede servir para buscar una excepción rara, por ejemplo, un cambio sin aprobación en una población donde se espera cumplimiento muy alto. La selección dirigida de ciertos usuarios privilegiados, campos faltantes o cuentas inusuales investiga indicadores específicos, pero no estima el índice global de error.

Documente por qué el método se ajusta al objetivo. Considere tamaño y naturaleza de población, control, riesgo, frecuencia y conclusión prevista. No seleccione una muestra por comodidad y luego declare que representa todo. Si la unidad incluye miles de cuentas pero el control se ejecuta una vez por trimestre, revise la unidad adecuada.

Al determinar tamaño y selección, considere qué conclusión necesita sostener, la tasa de desviación esperada y la posibilidad de que una excepción sea material. En una muestra estadística, use el método documentado para determinar selección y evaluación; no trate un tamaño arbitrario como garantía de confianza. Si la población tiene grupos distintos, como cambios comunes y privilegiados, sepárelos o estratifíquelos cuando las rutas de control difieran. Un solo grupo agregado puede ocultar un resultado deficiente en la población privilegiada.

La selección debe ser reproducible y proteger contra sesgo. En una selección aleatoria, conserve la población y el procedimiento que generó los elementos. En una selección sistemática, documente intervalo y punto de inicio. En una selección por juicio, explique qué señales de riesgo guiaron la decisión. Si se usan varios métodos, identifique qué elementos fueron dirigidos y cuáles podrían servir para estimar la población.

| Decisión de planificación | Pregunta que se debe resolver | Ejemplo de cambios de acceso |
| --- | --- | --- |
| Población | ¿Qué conjunto completo respalda el objetivo? | Cambios de empleados y anulaciones privilegiadas registradas por separado |
| Unidad | ¿Qué elemento se selecciona y evalúa? | Un evento con actor, hora, objetivo y registro de aprobación |
| Método | ¿Se necesita proyección, prueba enfocada o detección de eventos raros? | Muestra probabilística para estimar una tasa, casos dirigidos para una elusión conocida |
| Atributo | ¿Qué debe existir para aprobar un elemento? | Aprobación válida previa a implementación por persona autorizada |
| Tolerancia | ¿Qué cantidad o tasa de desviación acepta la conclusión? | Definirla según objetivo y riesgo, no después de ver resultados |

## Seleccione elementos sin introducir sesgo

En muestreo probabilístico, cada elemento debe tener una probabilidad conocida de selección según el diseño. Un método de números aleatorios puede servir si la población es estable y los elementos tienen identificadores únicos. Una selección sistemática puede servir si el punto inicial es aleatorio y el orden no produce un patrón oculto. Elegir sin criterio no equivale a elegir aleatoriamente. Tomar registros fáciles de recuperar puede inclinar la muestra hacia casos limpios y bien documentados.

La estratificación separa elementos con características de riesgo distintas. El auditor puede analizar cambios privilegiados aparte de los rutinarios, o separar transacciones por servicio, ubicación o mes. Esto enfoca la prueba, pero se deben documentar estratos y conclusiones. Si se sobremuestrean elementos de mayor riesgo, no combine las tasas como si todos tuvieran la misma probabilidad de selección.

## Defina la condición de aprobación antes de inspeccionar

Antes de probar, defina qué hace que un elemento pase. Para aprobación, identifique quién está autorizado, qué evidencia es válida y si debe ocurrir antes de implementar. Un ticket abierto después puede documentar el evento, pero no satisfacer un requisito de aprobación previa. El nombre de un supervisor en un comentario no necesariamente prueba que aprobó esa acción.

Defina qué hacer cuando no hay evidencia. Una aprobación faltante puede ser una desviación, una falla de retención o un problema de población. No se debe cambiar a aprobado solo porque el dueño afirma que existió. Busque corroboración y aplique criterios de manera consistente. Si existe una fuente alternativa válida, documente por qué es confiable.

## Evalúe excepciones y amplíe con cuidado

Describa cada excepción con precisión. Identifique el elemento, atributo fallido, evidencia revisada y criterio aplicable. Luego determine si está aislada o comparte una causa. Una aprobación tardía, una cuenta compartida y un registro ausente pueden indicar debilidades diferentes. Evite agrupar casos distintos bajo una etiqueta vaga como «no se siguió el proceso».

Si hay más desviaciones de lo previsto, pause y reevalúe. Puede hacer falta ampliar pruebas, revisar una muestra dirigida, investigar el diseño o reconsiderar la evaluación de riesgo. Los elementos adicionales deben responder una pregunta definida. No se deben agregar registros hasta que el resultado parezca favorable. Si cambia la población después de exportarla, conserve la original y explique cómo se creó la lista revisada.

En una muestra estadística, aplique reglas de evaluación seleccionadas, incluido el tratamiento de falta de respuesta y desviaciones. Considere el riesgo de muestreo y la confianza que necesita la conclusión. En una muestra por juicio, describa la razón de selección y evite proyectar estadísticamente. En ambos casos, conecte el resultado con la población y el alcance probados.

## Recorra la prueba del prestamista

El auditor obtiene primero las poblaciones de cambios de empleados y privilegiados del trimestre. Concilia los totales con eventos del sistema de identidad y registros de servicio. Después separa cambios comunes y privilegiados porque sus flujos de aprobación difieren. Define aprobación previa como la decisión registrada de un aprobador autorizado antes de implementar el cambio. Para la población privilegiada también prueba si el uso de emergencia se registró y revisó posteriormente.

El auditor selecciona registros con el método documentado, conserva la lista y registra evidencia de cada elemento. Si el sistema muestra el cambio antes de la aprobación, marca una desviación e investiga si aplicó una ruta de emergencia válida. Si falta el ticket, busca evidencia del sistema y del flujo sin permitir que el dueño cambie el criterio. Evalúa resultados por población e informa el método y los límites.

El trabajo sustenta una conclusión sobre aprobación y supervisión. No demuestra automáticamente que cada permiso sea apropiado, cada usuario esté autorizado ni que el servicio de identidad sea seguro. Eso requiere objetivos y pruebas separados.

## Mantenga la conclusión dentro del alcance de la muestra

Informe población, período, método de selección, tamaño de muestra, criterios, desviaciones y evaluación. Para una muestra por juicio, diga que fue dirigida y no produce una estimación estadística. En trabajo estadístico, explique proyección e incertidumbre según sea apropiado. Declare si la población estaba incompleta, faltó evidencia o se ajustó la muestra.

El líder debe preservar reproducibilidad. Otro revisor debe poder identificar población, ver cómo se eligieron elementos, inspeccionar criterios de aprobación y seguir cada excepción hasta evidencia. Conserve consulta, método de aleatorización, filtros y conciliación. Una hoja ordenada sin explicación no constituye un registro defendible.

## Lo que evalúa este objetivo

Busque integridad de población, unidad clara, método adecuado y criterios definidos antes de probar. Distinga proyección estadística de selección por juicio. Si surge una desviación, investigue y evalúe su efecto sin cambiar criterios después. La mejor respuesta sustenta la conclusión prevista y declara los límites de la muestra.

:::exam-lens Una muestra depende de la población
Elija una acción que establezca qué elementos podían seleccionarse, use un método adecuado y evalúe desviaciones frente a criterios previos. Evite conclusiones amplias de una población incompleta o una selección por conveniencia.
:::
