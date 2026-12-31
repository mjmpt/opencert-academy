---
id: cisa-l-1A4
exam: cisa
lang: es
title: Evaluar controles por propósito, alcance y dependencia
summary: Un prestamista en línea usa reglas automáticas de elegibilidad, una cola manual de excepciones y una conciliación
  nocturna.
---
:::brief Caso operativo
Un prestamista en línea depende de reglas automáticas de elegibilidad, una cola manual de excepciones y una conciliación nocturna. El equipo de auditoría debe identificar qué evento busca prevenir o detectar cada control y si funcionan de manera coordinada.
:::

## Identifique el riesgo que atiende cada control

Un control es una política, proceso, configuración o actividad que cambia la probabilidad o el impacto de un evento no deseado. El auditor debe partir del riesgo y el objetivo, y luego evaluar si el control los atiende. El nombre del control no demuestra que funcione. «Doble aprobación» puede sonar sólido, pero aporta poco si una misma persona puede aprobar ambos pasos o si el sistema permite una anulación sin registro.

Las reglas automáticas de elegibilidad del prestamista pueden impedir que algunas solicitudes no admisibles continúen. La cola manual puede enviar casos inusuales a un revisor autorizado. Una conciliación nocturna puede detectar diferencias entre solicitudes aprobadas y préstamos financiados. Los controles tienen propósitos distintos y actúan en etapas diferentes. La auditoría debe establecer cómo dependen unos de otros.

Las categorías de control ayudan a organizar el análisis, pero no sustituyen el conocimiento del sistema, proceso y evidencia. Un control preventivo puede no prevenir un evento. Uno de detección puede identificar el problema demasiado tarde. Uno correctivo puede restaurar servicio sin atender la causa. El auditor evalúa diseño y operación de cada control frente a su riesgo específico.

:::brief La excepción que eludió la regla
Durante una versión, un desarrollador cambia el umbral de elegibilidad. La regla automática aún bloquea solicitudes comunes, pero una anulación de emergencia puede financiar un préstamo sin pasar por la cola manual. Una conciliación diaria informa la diferencia la mañana siguiente. La regla preventiva es solo una parte del diseño. El auditor debe probar autorización de anulaciones, enrutamiento de la cola, integridad de conciliación y rapidez de investigación de excepciones.
:::

## Clasifique según lo que hace el control

Los controles preventivos intentan detener una acción no deseada antes de que ocurra. Algunos ejemplos son restricciones de acceso, aprobaciones requeridas, validación de entradas y barreras físicas. Los controles detectivos identifican un evento o condición durante o después de ocurrir. Algunos ejemplos son conciliaciones, alertas, informes de excepción y revisiones independientes. Los correctivos restauran o mejoran una situación después de encontrar un problema. Incluyen restaurar un respaldo, revocar acceso indebido o reparar una configuración defectuosa.

Un mismo control puede cumplir más de un propósito. Una alerta de monitoreo puede detectar un cambio y provocar una respuesta preventiva si bloquea una operación insegura. Una conciliación detecta una diferencia y forma parte de la corrección cuando el personal investiga y repara registros fuente. Clasifique los controles por comportamiento y evidencia reales, no por una etiqueta fija.

También se pueden clasificar como administrativos, técnicos o físicos. Los administrativos incluyen políticas, aprobaciones, capacitación y responsabilidades. Los técnicos incluyen autenticación, cifrado, validación, registro y flujos automáticos. Los físicos incluyen cerraduras, barreras, sensores ambientales y credenciales. Un proceso completo suele combinar categorías. Una sala de servidores protegida no garantiza que administradores de base de datos tengan acceso apropiado. Un control lógico fuerte tampoco impide que una persona entre a una instalación y manipule equipos.

Otra distinción útil es entre controles generales y controles de aplicación o proceso. Los generales apoyan la operación confiable de tecnología en varios sistemas: administración de acceso, gestión de cambios, respaldos y operaciones programadas. Los controles de aplicación actúan en una transacción o sistema particular: validar campos, aplicar reglas de negocio, ordenar flujos o conciliar resultados. Un proceso general de cambios débil puede socavar un control de aplicación bien diseñado.

## Examine el diseño antes de la operación

El diseño pregunta si el control, tal como se define, podría atender el riesgo. ¿Quién lo ejecuta? ¿Qué población cubre? ¿Qué ocurre si falla? ¿Quién revisa excepciones? Un control puede estar bien diseñado y aun así no operar. También puede ejecutarse cada día sin atender el riesgo adecuado.

Para una regla automatizada, revise el requisito aprobado, los valores configurados, los cambios permitidos y la evidencia de prueba. Confirme que las entradas cubren los casos pertinentes, que los resultados se comportan según lo previsto y que un cambio de umbral requiere autorización. Si el mismo administrador puede cambiar la regla y borrar los registros, el diseño tiene una dependencia que necesita salvaguardas.

Para una cola manual, examine quién recibe casos, qué criterio determina la revisión, quién puede aprobar y cómo se documenta la decisión. Un revisor puede procesar la cola con rapidez, pero una revisión masiva sin contexto no demuestra que evaluó el caso. Revise capacidad, cobertura, oportunidad y evidencia de excepciones.

La conciliación también necesita un diseño claro. Defina población fuente, campos comparados, tolerancias, frecuencia, revisor, escalamiento y evidencia de resolución. Una conciliación que solo muestra un saldo neto puede ocultar diferencias compensatorias. El dueño debe poder rastrear elementos sin coincidencia hasta una transacción y documentar su resolución.

| Tipo de control | Propósito en el prestamista | Evidencia típica | Señal de debilidad |
| --- | --- | --- | --- |
| Preventivo | La regla bloquea una solicitud no admisible | Requisito, configuración, cambios y pruebas | Umbral modificable sin autorización |
| Detectivo | La cola o conciliación señala una excepción | Registro de cola, diferencias, revisión y escalamiento | Excepciones sin responsable |
| Correctivo | El equipo revierte una financiación impropia | Aprobación, reversión, registro y seguimiento | Se corrige el saldo sin investigar la causa |
| Administrativo | Responsables aprueban reglas y excepciones | Políticas, roles, decisiones y capacitación | Responsabilidad confusa o ignorada |
| Técnico | Flujo por rol restringe anulaciones | Configuración, membresía, actividad | Privilegios excesivos o cuentas compartidas |
| Físico | Acceso restringido protege operaciones de pago | Entradas, visitantes y revisiones de acceso | Credenciales compartidas o escolta ineficaz |

## Evalúe controles manuales y automatizados

Un control manual depende del juicio, ejecución y evidencia de una persona. Revise competencia, autoridad, segregación, oportunidad, instrucciones y supervisión. Un control automatizado depende de configuración, lógica, datos de entrada, acceso a cambios y operación tecnológica. La automatización puede producir resultados consistentes, pero una regla incorrecta puede aplicarse repetidamente a toda la población. Ningún tipo es eficaz solo por su categoría.

La prueba debe corresponder al mecanismo. Para una revisión manual, observe o inspeccione evidencia de decisiones y excepciones. Para una regla automatizada, compare la configuración desplegada con el requisito aprobado y pruebe casos esperados y límites. Confirme controles generales de cambio, acceso y operación que sostienen la regla. Si el sistema registra una aprobación automáticamente, determine si la identidad y el evento registrados son confiables.

## Pruebe el sistema de controles, no una etiqueta aislada

Los controles se pueden diseñar como conjunto. El preventivo reduce un evento, el detectivo identifica fallas y la corrección limita daños continuos. El conjunto aún necesita propiedad y escalamiento claros. Si la conciliación diaria detecta una diferencia pero nadie es responsable de la alerta, puede existir técnicamente y fallar en la operación.

Considere controles complementarios. Un sistema de acceso privilegiado puede exigir autenticación fuerte y registrar cambios administrativos. La autenticación ayuda a autorizar; el registro ayuda a detectar y atribuir. Si se comparte la cuenta, ambos controles pierden valor porque el registro quizá no identifique a una persona. El auditor debe evaluar esa dependencia, no solo confirmar que el registro está activado.

Los controles compensatorios reducen exposición cuando uno preferido no es viable. Una operación pequeña quizá no pueda asignar personas diferentes a cada etapa de aprobación. Una revisión diaria independiente y documentada puede compensar si es oportuna, basada en evidencia y realizada por alguien con autoridad. No basta que la gerencia diga que «alguien lo revisa». Determine qué registros ve, qué excepciones investiga y cómo demuestra que terminó la revisión.

## Use riesgo y evidencia para evaluar eficacia

No cuente controles sin considerar su cobertura. Cuatro controles débiles pueden proteger menos que uno bien diseñado y monitoreado. A la inversa, un único control puede ser un punto crítico de falla si no tiene una comprobación independiente. Considere consecuencia de falla, fuerza de evidencia, frecuencia y cobertura de población.

Antes de probar, defina qué cuenta como instancia satisfactoria. Para aprobación, identifique aprobador válido, oportunidad, datos de transacción y evidencia requerida. Para una regla automática, defina comportamiento esperado y configuración pertinente. Para conciliación, establezca poblaciones fuente completas, tolerancia, dueño de revisión y manejo de excepciones. Los criterios claros hacen repetibles los resultados y reducen sesgo retrospectivo.

Si aparece una excepción, investigue causa y alcance. Una anulación puede indicar falta de capacitación, defecto de diseño, elusión deliberada o proceso de emergencia. Determine si es aislada o parte de un patrón. Compare registros, tickets y aprobaciones relacionados. No generalice a partir de un evento hasta que la población y el muestreo sustenten la conclusión.

## Revise el cambio de versión

El equipo puede rastrear el cambio de umbral en todo el sistema. Primero compare la solicitud con un requisito aprobado. Después examine ticket, pruebas, aprobación y registro de despliegue. Luego revise quién podía cambiar el umbral y si el valor configurado coincide con el aprobado. Seleccione solicitudes alrededor de la versión para determinar si la regla se comportó como se esperaba.

Para la cola manual, identifique la población completa de excepciones y seleccione casos. Confirme que el revisor tenía autoridad y que revisó antes de financiar. Examine cómo se escalaron decisiones inusuales. Para la conciliación, compare poblaciones de entrada con registros fuente, inspeccione elementos sin coincidencia y confirme que responsables investigaron y resolvieron diferencias. Finalmente, evalúe si los controles combinados protegen a tiempo y si una anulación puede eludir el conjunto.

Este trabajo evita una conclusión estrecha como «la regla de elegibilidad está activa». La pregunta real es si la regla y controles relacionados limitan financiamientos no autorizados, identifican excepciones y provocan corrección. El informe debe declarar la evidencia y límites, como registros históricos incompletos o la imposibilidad de confirmar toda la población.

## Lo que evalúa este objetivo

Cuando un escenario mencione un control, clasifique lo que debe hacer y después pruebe si diseño y evidencia respaldan ese propósito. Busque dependencias y rutas de elusión. Distinga una política de un mecanismo configurado, el mecanismo configurado de evidencia de operación y una alerta de una investigación terminada. La mejor respuesta vincula control y riesgo e identifica evidencia necesaria.

:::exam-lens Siga el control desde diseño hasta resultado
Prefiera respuestas que identifiquen riesgo, propósito, evidencia operativa y salvaguardas relacionadas. Una etiqueta o captura de configuración rara vez sustenta por sí sola una conclusión amplia.
:::
