---
id: crisc-l-1B5
exam: crisc
lang: es
title: "Marcos, leyes y contratos: las obligaciones que un programa de riesgos debe respetar"
summary: "Muestra cómo difieren los requisitos legales, regulatorios, contractuales y de marco, cómo convertir cláusulas contractuales en obligaciones de control y cómo ejecutar una revisión de alineación cuando los requisitos se superponen o cambian."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---
:::brief Atlas Pay entra en un nuevo mercado con tres conjuntos de reglas

Atlas Pay procesa pagos con tarjeta para comercios en línea y está abriendo una oficina en la Unión Europea. Un gran cliente minorista firma un contrato que exige notificación de brechas en 24 horas, derechos de auditoría anuales y almacenamiento de datos de pago en la región. Un regulador financiero pide a Atlas que muestre cómo gestiona el riesgo tecnológico en sus operaciones. La empresa ya tiene un certificado ISO 27001 y ha usado una lista de controles durante años. Se pregunta al jefe de riesgos si el marco existente es suficiente y por dónde empezar.

:::

## Tres fuentes de obligación

Los programas de riesgos responden a varios tipos de requisito a la vez. No son intercambiables, y cada uno tiene un responsable, un mecanismo de aplicación y una consecuencia distintos.

| Fuente | Quién la impone | Ejemplo | Consecuencia de un incumplimiento | Responsable típico |
|---|---|---|---|---|
| Legal y regulatoria | Legislaturas, reguladores, organismos de supervisión | Norma de notificación de brechas, ley de protección de datos, regulación de la industria de pagos | Multas, sanciones, condiciones de licencia, acción de ejecución | Cumplimiento y legal |
| Contractual | Clientes, proveedores, socios, aseguradoras | Aviso de brecha en 24 horas, derechos de auditoría, residencia de datos, niveles de servicio | Incumplimiento de contrato, penalizaciones, terminación, pérdida de negocio | Responsable del contrato y legal |
| Marco o estándar | Organismos de estándares, grupos de la industria o la propia organización | NIST RMF, COBIT, ISO 27001, línea base de controles internos | Pérdida de certificación o hallazgo de auditoría si se adopta; si no, brecha interna | Liderazgo de riesgos y seguridad |

Un marco no es una ley. Se vuelve obligatorio cuando un regulador lo espera, un cliente lo exige o la organización lo adopta como su propio estándar. Un certificado no es prueba de cumplimiento de cada contrato. Las tres fuentes pueden superponerse y pueden entrar en conflicto. El programa de riesgos tiene que ver todas y decidir qué requisito prevalece cuando no coinciden.

El temario de CRISC reúne los marcos y los requisitos legales, regulatorios y contractuales en un solo objetivo porque el trabajo del profesional es conectarlos. Un control que satisface un marco puede no satisfacer a un regulador, y un contrato puede exigir más que ambos. El trabajo de alineación es la habilidad.

## Qué aportan los marcos y qué no pueden

NIST SP 800-39 describe un enfoque estructurado pero flexible para gestionar el riesgo de seguridad de la información. Aporta una forma de organizar el programa en toda la organización, definir roles y conectar decisiones de riesgo en distintos niveles. NIST SP 800-37 describe el marco de gestión de riesgos, un proceso disciplinado que incluye categorización, selección de controles, implementación y evaluación, autorización de sistemas y controles comunes, y monitoreo continuo. NIST SP 800-53 aporta un catálogo de controles de seguridad y privacidad para sistemas de información y organizaciones, con la nota explícita de que los controles son flexibles y personalizables.

Esas cualidades son fortalezas y también límites. Un marco da una estructura y un vocabulario. No dice qué ley aplica a su nueva oficina, qué dice un contrato específico de cliente ni si su evidencia satisfaría a un regulador. Tampoco toma una decisión por usted. Un catálogo de controles enumera opciones; la organización todavía tiene que elegirlos, implementarlos y probarlos en su propio contexto.

Atlas puede usar su marco para organizar el trabajo. No debe suponer que el certificado cubre las nuevas obligaciones. La primera tarea es inventariar lo que aplica y luego asignar las obligaciones a controles y evidencia.

## Leer un contrato como documento de riesgo

Una cláusula contractual que menciona seguridad es una obligación con una fecha límite, un responsable y, por lo general, un requisito de evidencia. El equipo de riesgos debe leer la cláusula, reformularla como requisito y vincularla a un control. La tabla siguiente muestra el patrón para el contrato de cliente de Atlas.

| Cláusula | Obligación que crea | Riesgo si se incumple | Control y evidencia | Responsable |
|---|---|---|---|---|
| Notificación de brecha en 24 horas | Detectar, evaluar y notificar al cliente en un día desde un incidente confirmado | Incumplimiento de contrato, pérdida del cliente, exposición regulatoria | Plan de respuesta a incidentes, plantilla de notificación, lista de contactos, registro de pruebas | Operaciones de seguridad |
| Derechos de auditoría anuales | Permitir que el cliente o su auditor evalúe los controles cada año | El cliente escala o termina; hallazgos de auditoría | Matriz de controles, repositorio de evidencia, informes de evaluación | Cumplimiento |
| Residencia de datos en la región | Almacenar y procesar datos de pago en ubicaciones aprobadas | Incumplimiento de contrato y exposición regulatoria | Configuración de región de nube, mapa de flujo de datos, comprobación de configuración | Ingeniería de plataforma |
| Propagación a subcontratistas | Asegurar que los proveedores cumplen las mismas obligaciones | El riesgo entra por la cadena de suministro | Registro de proveedores, términos contractuales, registro de diligencia debida | Compras y riesgos |
| Devolución de datos al salir | Devolver o destruir datos en un período indicado | Datos retenidos después de la terminación; brecha | Plan de salida, procedimiento de eliminación, certificado de destrucción | Responsable del servicio |

Dos cosas ocurren cuando un equipo escribe la tabla. Descubre obligaciones que ningún control posee actualmente y descubre cláusulas que se superponen con controles existentes. Ambos resultados son útiles. La lista de brechas se convierte en trabajo; la lista de superposiciones reduce la duplicación.

## Ejemplo trabajado: un control, tres obligaciones

El equipo de riesgos de Atlas compara el contrato de cliente, las expectativas del regulador y su línea base de marco para el mismo conjunto de controles. La tabla muestra dónde un control satisface varias obligaciones y dónde gana el requisito más estricto.

| Área de control | Requisito del contrato | Expectativa regulatoria | Línea base del marco | Decisión |
|---|---|---|---|---|
| Cifrado de datos de pago almacenados | Cifrar datos de tarjeta en reposo | Cifrado fuerte para datos de pago | Control de cifrado en la línea base | Un estándar de cifrado, evidenciado por escaneo de configuración |
| Notificación de incidentes | Notificar al cliente en 24 horas | Notificar a la autoridad en 72 horas | Proceso de respuesta a incidentes | Usar el plazo contractual de 24 horas para el aviso al cliente y el reloj regulatorio para el aviso a la autoridad; registrar ambos |
| Revisión de accesos | Derechos de auditoría anuales sobre accesos | Revisión periódica del acceso privilegiado | Revisión de accesos trimestral | Mantener revisiones trimestrales; conservar evidencia para la auditoría anual del cliente |
| Residencia de datos | Datos almacenados en la región | Expectativa de procesamiento local | Sin requisito explícito de ubicación | Restricción de región configurada y probada; añadir ubicación al mapa de flujo de datos |
| Evaluación de proveedores | Subcontratistas cumplen los términos del contrato | Supervisión de proveedores críticos | Proceso de riesgo de proveedores | Aplicar los términos contractuales más estrictos a todos los proveedores críticos de la región |

La columna de decisión es la parte importante. Cuando dos obligaciones difieren, el equipo adopta el requisito más estricto para el control y registra la fuente de cada plazo. No promedia los plazos ni elige el más fácil de cumplir. El registro de obligaciones mantiene la fuente legal, la referencia del contrato y la referencia del marco una junto a otra para que un revisor vea por qué el control está configurado como está.

El equipo también busca conflictos que no se resuelven tomando la regla más estricta. Un contrato puede exigir que los datos permanezcan en un país mientras un regulador exige acceso desde otro. Los términos estándar de un proveedor pueden limitar derechos de auditoría que el contrato de cliente promete. Esos casos van a legal y al responsable del riesgo. El profesional de riesgos documenta el conflicto, las opciones y la decisión. Resolver un conflicto legal no es una decisión de control técnico.

## Ejecutar la revisión de alineación

La revisión de alineación convierte un montón de requisitos en un plan. La secuencia siguiente es la que usa Atlas.

1. Inventaríe las obligaciones. Enumere las leyes, regulaciones, contratos y marcos adoptados que aplican al alcance. Registre la fuente, el requisito, la fecha de entrada en vigor y el responsable de negocio.
2. Asigne cada obligación al marco y a los controles que la atienden. Use el catálogo de controles como referencia, pero escriba la asignación en lenguaje sencillo para que un responsable de negocio pueda revisarla.
3. Evalúe la brecha. Para cada obligación, indique si el control está diseñado, implementado, probado y evidenciado. Distinga una brecha de diseño de una brecha de operación.
4. Cree un plan de remediación. Para cada brecha, asigne un responsable, una fecha y un resultado requerido. NIST SP 800-37 usa un plan de acción e hitos para este tipo de seguimiento, y la misma disciplina aplica fuera de entornos NIST.
5. Valide la evidencia. Confirme que la evidencia existe, está vigente y satisfaría a la fuente de la obligación. Un documento de política no prueba que una configuración esté aplicada.
6. Monitoree el cambio. Asigne a alguien para vigilar nuevas regulaciones, renovaciones de contratos y actualizaciones de marcos. Añada un disparador de revisión cuando la organización entre en un nuevo mercado o cambie un proveedor crítico.

La revisión necesita un responsable con autoridad para resolver conflictos. NIST SP 800-37 describe una función ejecutiva de riesgo y un oficial autorizador como roles que aportan ese tipo de autoridad de decisión en su marco. Los nombres difieren entre organizaciones, pero la función no: alguien debe poder aceptar riesgo, aprobar una excepción y exigir remediación cuando la brecha cruza una tolerancia.

## Cuando los requisitos entran en conflicto o cambian

Los requisitos se mueven. Un regulador emite nueva orientación, un cliente renueva con términos más estrictos, un marco publica una nueva versión o la empresa se expande a otra jurisdicción. El programa de riesgos necesita una forma de absorber el cambio sin reconstruir todo.

El primer movimiento es comprobar si el nuevo requisito es realmente nuevo. Muchas actualizaciones cambian la evidencia esperada o el plazo, no el control subyacente. El equipo de Atlas mantiene una asignación de cada requisito a un control para ver rápido el radio de impacto de un cambio.

El segundo movimiento es clasificar el conflicto. Si un requisito es más estricto, adopte el más estricto y documente por qué. Si dos requisitos son mutuamente excluyentes, escale a legal y al responsable del riesgo con las opciones y las consecuencias. Si el requisito no está claro, pida aclaración a la fuente en vez de adivinar en un documento de control.

El tercer movimiento es actualizar el registro. El registro de obligaciones, la matriz de controles y el registro de riesgos deben coincidir. Una excepción aprobada en un sistema pero ausente en los otros es un hallazgo de auditoría esperando ocurrir. La excepción debe nombrar el requisito, la razón, el control compensatorio, el responsable y la fecha de vencimiento.

:::exam-lens Alinear obligaciones legales, contractuales y de marco

Los requisitos legales y regulatorios, las obligaciones contractuales y los marcos o estándares tiran en direcciones distintas, y este objetivo muestra cómo un programa de riesgos alinea sus prácticas con los tres. Un escenario puede describir una empresa que tiene un certificado pero incumple una cláusula contractual, dos jurisdicciones con plazos de notificación distintos o una brecha de marco que un regulador trata como hallazgo. La ruta práctica es inventariar las obligaciones, asignarlas a controles y evidencia, adoptar el requisito más estricto cuando difieren y escalar los conflictos reales. Las confusiones comunes incluyen tratar un marco o certificado como ley, suponer que una política global satisface cada contrato y resolver un conflicto legal dentro de un documento de control en vez de escalarlo.

:::

## De vuelta a Atlas Pay

El jefe de riesgos empieza con un inventario de obligaciones en vez de con un nuevo marco. El equipo encuentra 14 requisitos legales y regulatorios, 22 cláusulas contractuales de tres clientes y una línea base de marco que cubre la mayoría de los controles técnicos. Las brechas se concentran en la evidencia: la empresa puede mostrar políticas pero no comprobaciones de configuración, y dos subcontratistas no tienen términos de propagación.

El equipo construye un plan de remediación con responsables y fechas. Adopta el plazo de aviso al cliente de 24 horas, añade comprobaciones de región al mapa de flujo de datos y revisa los contratos de proveedores. El regulador recibe una asignación clara de requisito a control a evidencia. El certificado ISO sigue siendo útil como referencia de marco, pero nadie afirma que demuestre cumplimiento con el nuevo mercado.

:::warning Un certificado no es una respuesta de cumplimiento

Cuando un cliente o un regulador pide evidencia, un certificado responde a una pregunta más estrecha: un auditor encontró que el sistema de gestión cumple con un estándar en un momento dado. No muestra que una cláusula contractual específica se cumpla, que una configuración sea correcta hoy ni que una nueva regulación esté cubierta. Conserve el certificado y conserve la asignación de requisito a control a evidencia junto a él. Esa asignación es lo que convierte un marco en una respuesta.

:::
