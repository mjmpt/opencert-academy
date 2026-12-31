---
id: cisa-l-1B3
exam: cisa
lang: es
title: Recopilar evidencia que sustente una conclusión de auditoría
summary: Una empresa minorista entrega capturas y una hoja de cálculo para revisar accesos. La evidencia puede estar incompleta,
  modificada o provenir de una población filtrada.
---
:::brief Caso operativo
Una empresa minorista entrega capturas de pantalla y una hoja de cálculo para revisar accesos. La evidencia puede estar incompleta, modificada o generada a partir de una población filtrada.
:::

## La evidencia debe responder una pregunta definida

La evidencia de auditoría es información que permite evaluar una condición frente a criterios. Un archivo grande no necesariamente es evidencia sólida. Un registro breve del sistema puede servir más si es auténtico, completo, pertinente y está vinculado al objetivo. Antes de pedir registros, indique qué pregunta debe responder la evidencia. Así se evita recopilar grandes volúmenes de datos que no sustentan ninguna conclusión.

La empresa entrega capturas que muestran que un gerente revisó accesos. Las imágenes pueden mostrar una página completada, pero el auditor aún debe saber qué población se revisó, cuándo, si el gerente tenía autoridad y qué ocurrió con excepciones. La solicitud debe incluir población revisada, parámetros del informe de sistema, identidad del revisor, fecha, decisiones y registros de corrección.

Los procedimientos generan evidencia distinta. La indagación explica un proceso. La observación muestra lo ocurrido durante el período observado. La inspección examina registros o configuraciones. La repetición independiente vuelve a ejecutar un cálculo o paso. La confirmación solicita evidencia externa. La analítica identifica patrones inusuales en una población. Una auditoría sólida suele combinar procedimientos porque uno solo no responde todas las preguntas.

:::brief Una captura sin su población
El dueño de acceso envía una imagen que muestra una marca de finalización. No entrega el informe fuente ni explica el filtro aplicado. El auditor no puede determinar si se incluyeron contratistas ni si la revisión cubrió todas las aplicaciones. La captura puede corroborar que alguien usó la pantalla, pero no demuestra integridad de la población ni resolución de excepciones. El siguiente paso es obtener los parámetros y datos fuente o una evidencia alternativa confiable.
:::

## Evalúe relevancia y confiabilidad

La relevancia pregunta si la evidencia responde al criterio y objetivo. La confiabilidad considera su origen y forma de obtención. La evidencia directa de sistema puede ser fuerte, pero solo si se establece qué registró, quién podía modificarla y si la extracción está completa. Una confirmación externa puede ser útil, aunque también necesita validar remitente, alcance y fecha.

La evidencia generada por el auditor suele ser más confiable cuando el procedimiento es controlado y reproducible. Una observación directa aporta información sobre el momento observado, pero no necesariamente sobre todo el período. Una entrevista puede explicar excepciones, pero debe corroborarse con registros u observación. El juicio depende de pregunta, riesgo y contexto.

Para el acceso de la empresa minorista, inspeccione el informe y su configuración. Averigüe si el sistema registra todos los usuarios, aplicaciones y roles, si el filtro excluye cuentas de servicio o contratistas y si se conservaron los parámetros de ejecución. Compare totales y campos con otra fuente cuando sea posible. Si el informe no es confiable, identifique una exportación alternativa o pruebe una muestra desde fuentes independientes.

## Compruebe integridad, exactitud y contexto

La integridad es que la evidencia abarque los elementos pertinentes. La exactitud es que los datos representen correctamente lo ocurrido. Un informe puede tener números razonables y aun así omitir una unidad de negocio. Un archivo puede incluir todos los registros pero asignar una zona horaria incorrecta. Pruebe ambos aspectos de forma apropiada al uso.

Cuando utilice un informe generado por el cliente, documente origen, fecha, parámetros, filtros, lógica de extracción y persona que lo produjo. Compare registros o conteos con una fuente autorizada. Si se transforman datos, preserve la versión fuente, documente fórmulas y reglas de exclusión y compruebe que la transformación no alteró el resultado.

Contexto también importa. Una captura que muestra «aprobado» quizá no indique quién aprobó, para qué transacción o cuándo. Un registro de acceso puede mostrar una cuenta, pero no la persona detrás de una cuenta compartida. Una política prueba requisitos documentados, no necesariamente operación. Vincule cada artefacto con su significado y límites.

## Preserve integridad y cadena de custodia

La integridad se refiere a proteger la evidencia frente a alteración o pérdida desde su obtención hasta su disposición. Registre quién la obtuvo, cuándo, de qué sistema y mediante qué método. Limite acceso y preserve copias fuente cuando la prueba requiera transformaciones. En una investigación formal, use controles de custodia apropiados y conserve registros de transferencia. Un hash puede ayudar a detectar cambios posteriores, pero no prueba por sí solo que la fuente original fuera completa ni que la recopilación estuviera autorizada.

| Afirmación de auditoría | Evidencia útil | Pregunta de confiabilidad |
| --- | --- | --- |
| Se revisó toda la población | Informe fuente y conciliación con identidad | ¿Se identifican filtros u omisiones? |
| Revisó un gerente autorizado | Identidad, función y evento de finalización | ¿Podía revisar su propio acceso? |
| Se investigaron excepciones | Tickets, soporte y disposición | ¿Muestra investigación o solo cierre? |
| Se retiró acceso | Evento, estado de sistema y hora | ¿La hora refleja retiro en sistemas conectados? |

## Corrobore afirmaciones y discrepancias

No dependa de una afirmación cuando puede obtener otra evidencia. Si el gerente dice que se retiró acceso, compare solicitud de terminación, evento de identidad y estado de aplicación. Si el proveedor dice que todos los usuarios fueron revisados, examine alcance, población y evidencia de cierre. La corroboración puede revelar diferencia de horario, campos omitidos, cuentas compartidas o registro tardío.

Cuando las fuentes discrepan, determine si se refieren a períodos o poblaciones distintos. Revise integridad y consistencia de cada una. Si el conflicto sigue sin resolución, informe la limitación y efecto en la conclusión. No declare que el control pasó solo porque la gerencia confirma que suele funcionar.

## Solicite evidencia de manera enfocada

Una solicitud precisa ahorra tiempo y protege información. Indique objetivo, período, sistema, campos requeridos, formato, responsable y fecha. No solicite todos los datos personales si basta una muestra o identificador seudonimizado. Si el proveedor conserva evidencia necesaria, acuerde acceso, formato y límites de uso temprano.

La solicitud debe permitir que el proveedor entregue el registro correcto. «Envíe los accesos» es ambiguo. Es mejor pedir la lista completa de cambios de rol durante un trimestre, con actor, usuario afectado, sistema, tiempo, valor anterior y nuevo, método de autorización y resultado de remoción. Documente qué queda fuera.

Si la evidencia solicitada no existe, pregunte qué fuentes alternas podrían responder la pregunta. No transforme la ausencia de registro en aprobación. Evalúe si registros de sistema, tickets, confirmación externa u observación pueden corroborar la actividad. Explique qué conclusión sigue siendo posible y cuál queda limitada.

## Solicitud práctica de evidencia

El líder puede solicitar evidencia específica para la revisión trimestral:

1. Pedir el informe base, parámetros guardados y fecha de generación.
2. Obtener la población fuente y conciliar identificadores y totales con el sistema de identidad.
3. Identificar al revisor y verificar su función durante el período.
4. Seleccionar registros completados y excepciones según el método previsto.
5. Seguir excepciones hasta notas de investigación, aprobaciones y cambios de acceso.
6. Comparar bajas seleccionadas con evidencia del sistema objetivo.
7. Registrar origen, fecha, transformaciones y diferencias abiertas en el papel de trabajo.

Cada elemento sustenta una parte distinta de la conclusión. La solicitud evita datos de empleados sin relación. Si el proveedor conserva una parte, el equipo debe acordar el alcance y acceso pronto.

## Proteja evidencia y manténgala utilizable

La evidencia tiene poco valor si el revisor no puede interpretarla o reproducir la prueba. Use nombres y referencias claros, explique siglas y vincule hallazgos con registros fuente. Mantenga contexto pertinente junto a capturas. Conserve diccionarios de datos y definiciones de campos usados en analítica. Registre fórmulas y filtros. Quite campos sensibles innecesarios de copias de trabajo cuando no afecte la prueba.

No confunda retención con recopilación indiscriminada. Recopile solo lo necesario para el objetivo. Proteja la evidencia en el repositorio aprobado y limite acceso. Cuando deje de ser necesaria, aplique requisitos de retención y eliminación.

## Lo que evalúa este objetivo

Determine si la evidencia es pertinente a un criterio, confiable en origen, completa para período y población y protegida en su manejo. Si un artefacto es débil, elija un procedimiento que atienda la brecha. Si las fuentes discrepan, investigue y documente la resolución. La conclusión no debe ser más sólida que la evidencia que la respalda.

:::exam-lens Pregunte qué demuestra la evidencia
Elija la opción que obtiene o corrobora el registro necesario, verifica integridad y protege confidencialidad. Una captura o entrevista puede contribuir, pero rara vez responde cada parte de una pregunta de control.
:::
