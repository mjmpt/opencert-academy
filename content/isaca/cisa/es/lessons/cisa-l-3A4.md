---
id: cisa-l-3A4
exam: cisa
lang: es
title: Diseñar controles en el sistema antes del lanzamiento
summary: Una universidad desarrolla un portal de becas. Los requisitos mencionan revisión justa y registros seguros, pero
  el diseño no define evidencia de aprobación, roles de acceso ni gestión de excepciones.
---
:::brief Caso operativo
Una universidad desarrolla un portal de solicitudes de becas. Los requisitos mencionan evaluación justa y registros seguros, pero el diseño no define evidencia de aprobación, roles de acceso ni manejo de excepciones.
:::

## Identifique controles a partir del riesgo, no de la lista de funciones

La identificación de controles comienza con objetivos comerciales, riesgos, obligaciones y límites del sistema. Una lista de funciones indica lo que debe hacer el portal. El diseño de controles explica cómo el sistema y las personas prevendrán, detectarán y corregirán errores o usos indebidos mientras realizan esas funciones.

El portal de becas debe permitir una revisión justa y proteger registros de estudiantes. El proyecto debe identificar riesgos como visualización no autorizada, conflictos de revisores, solicitudes perdidas, puntajes alterados y decisiones incompletas. Para cada riesgo, defina el objetivo de control y seleccione controles que puedan atenderlo. «Agregar acceso por roles» es una decisión de diseño. «Solo revisores asignados pueden ver una solicitud y los cambios de puntaje son atribuibles y revisables» es un objetivo más fácil de probar.

:::brief El portal tiene roles, pero no reglas de asignación
El diseño define roles de «revisor» y «administrador». No especifica quién asigna revisores, cómo se detectan conflictos ni cuándo termina el acceso. La lista de roles por sí sola no asegura acceso justo o limitado. El proyecto necesita un proceso de asignación, revisión de conflictos, evidencia de aprobación y revocación al cerrar un ciclo de revisión.
:::

## Convierta riesgos en objetivos de control comprobables

Describa qué debe ser cierto. Un objetivo puede exigir que las solicitudes estén completas antes de revisarlas, que el acceso de revisores se limite a casos asignados, que los cambios de puntaje sean atribuibles y que las decisiones finales se conserven con evidencia de respaldo. Los objetivos deben relacionarse con riesgos y requisitos para que el proyecto evalúe si los controles bastan.

Considere acciones preventivas, detectivas y correctivas. La validación de entradas puede impedir solicitudes incompletas. Una verificación de conflictos puede impedir que una persona no elegible califique un caso. Un registro de auditoría puede detectar cambios posteriores. Un proceso de corrección documentado puede atender errores. El diseño debe explicar cómo interactúan estas actividades y quién es responsable.

Los objetivos de control deben cubrir pasos manuales. Un sistema puede exigir que un revisor se asigne a un caso, pero una persona puede aprobar la asignación. El diseño debe definir quién realiza la aprobación manual, qué evidencia conserva y qué sucede si no está disponible. Una pantalla con estado «aprobado» no demuestra que la autorización fuera legítima.

## Diseñe para los límites y flujos de datos del sistema

Los controles deben cubrir el proceso completo, incluidos servicios externos, interfaces, almacenamiento, administradores e informes posteriores. Identifique dónde ingresa, cambia y sale la información. Determine qué componentes aplican acceso, cuáles registran eventos y qué equipos investigan excepciones.

Para calificar solicitudes, el diseño debe proteger entradas de puntaje, conservar historial de cambios y limitar la finalización. Si un proveedor externo de identidad autentica a usuarios, el portal todavía necesita asignación correcta de roles y gestión de sesiones. Si un proveedor aloja la base de datos, los términos contractuales y su evidencia forman parte del aseguramiento de diseño.

Los controles de interfaz son importantes. Un mensaje puede fallar, duplicarse o llegar fuera de orden. Defina validación, colas de error, conciliación y propiedad. Si el estado de una solicitud se sincroniza con una plataforma de informes, pruebe que el estado y datos de decisión conserven su significado durante la transferencia.

## Equilibre fuerza del control y facilidad de uso

Los controles débiles dejan riesgo sin atender. Los excesivos pueden bloquear trabajo legítimo y alentar soluciones paralelas. El equipo de diseño debe considerar riesgo, volumen, impacto, roles, capacidad de soporte y límites operativos. Una doble revisión manual puede ser adecuada para una decisión de impacto alto, pero pesada para cada actualización menor.

Evalúe separación de funciones. Quien ingresa un puntaje quizá no deba ser la única persona que aprueba la beca final. En un departamento pequeño, la separación total puede no ser práctica. Una revisión compensatoria puede aportar cuestionamiento independiente si es oportuna, usa la evidencia pertinente y deja un registro. El control debe definir cómo se gestionan conflictos.

Diseñe para fallas. Si no está disponible el proveedor de identidad, el sistema no debe otorgar silenciosamente acceso amplio. Si se llena el registro de auditoría, el sistema debe alertar a una persona responsable o bloquear acciones sensibles según el riesgo. Si se envía dos veces una solicitud, el sistema debe conservar un registro claro. Las rutas de excepción deben diseñarse y probarse, no improvisarse al lanzamiento.

| Riesgo | Objetivo de control | Evidencia de diseño |
| --- | --- | --- |
| Visualización no autorizada | Limitar registros a revisores asignados y aprobados | Modelo de roles, reglas de asignación, pruebas de acceso |
| Conflicto de intereses | Prevenir o detectar asignaciones conflictivas | Criterios, flujo de declaración, registro de revisión |
| Alteración de puntaje | Atribuir cambios y exigir revisión autorizada | Registro, aprobación, prueba de integridad |
| Solicitud perdida | Confirmar recepción y conciliar procesamiento | Identificador, monitoreo de cola, conciliación |
| Finalización indebida | Exigir aprobaciones definidas antes de decidir | Criterios de flujo, separación de roles, pruebas |

## Rastree controles hasta requisitos y pruebas

El diseño de controles debe aparecer en requisitos, arquitectura, tareas de desarrollo y planes de pruebas. Cada objetivo importante necesita una prueba o procedimiento de revisión. Un requisito sin prueba puede olvidarse. Una prueba sin requisito quizá valide una función que no reduce un riesgo importante.

Para asignar revisores, pruebe casos normales, conflictos, acceso vencido y excepciones de emergencia. Confirme que el sistema bloquea asignaciones prohibidas y registra quién aprobó una excepción. Para cambios de puntaje, pruebe si se conservan valores anteriores y motivos y si los usuarios pueden alterar registros. Pruebe qué ocurre cuando fallan componentes o faltan datos.

Mantenga el vínculo entre riesgo, control y prueba. Cuando cambia un requisito, revise controles afectados. Si falla una prueba, corrija el defecto u obtenga una decisión de riesgo autorizada antes del lanzamiento. El estado del proyecto no debe volver verde un control fallido sin evidencia.

## Evalúe propiedad y operación del control

Cada control necesita un responsable de operación, monitoreo, manejo de excepciones y revisión periódica. El equipo de desarrollo puede implementar una regla automatizada, pero el dueño comercial define criterios de decisión y autoridad de excepción. Seguridad y privacidad asesoran sobre salvaguardas. Operaciones mantiene el servicio. Documente la transferencia para que los controles continúen después de disolverse el equipo del proyecto.

El diseño debe incluir medidas y evidencia. Un control de asignación necesita un registro que se pueda examinar. Una alerta necesita responsable de respuesta y proceso de cierre. Un rol debe revisarse cuando cambian responsabilidades. Si un control depende de un proveedor, defina cómo obtiene evidencia la organización y responde a brechas.

Considere la mantenibilidad. Cambian valores de configuración, mapeos de roles, reglas e interfaces. El diseño debe identificar cómo se autorizan, prueban y documentan cambios. Un control difícil de mantener puede degradarse después del lanzamiento. Incluya necesidades de capacitación y soporte en el plan.

## Analice un cambio de puntaje de beca

El auditor selecciona un requisito que protege la integridad del puntaje. El diseño permite a revisores cambiar puntajes antes de enviarlos, pero el proyecto no definió si conserva valores anteriores. El equipo inspecciona el modelo de datos, historial de cambios, permisos y pruebas planeadas. Pregunta si un administrador puede editar después de finalizar y si el cambio genera una alerta.

Si el diseño no puede identificar quién cambió el puntaje, el equipo debe plantear la brecha antes del lanzamiento. Un control compensatorio, como un informe periódico, solo ayudaría si está completo, tiene revisión independiente y es oportuno para detectar y corregir el cambio. El proyecto debe decidir si rediseña el control o acepta el riesgo documentado por la autoridad pertinente.

## Informe brechas de diseño con precisión

Describa qué riesgo carece de objetivo de control o qué diseño no lo satisface. Distinga ausencia de diseño de defecto de implementación. Un control propuesto que aún no se construye puede ser un riesgo del proyecto; un control implementado que falla la prueba es otra condición. Explique el proceso y evidencia afectados.

Las recomendaciones pueden aclarar propiedad, agregar manejo de excepciones, fortalecer auditabilidad o incluir pruebas faltantes. Evite prescribir un producto cuando se necesita un resultado de control. El seguimiento debe verificar implementación y comportamiento previsto.

## Qué evalúa este objetivo

Busque objetivos de control basados en riesgo, cobertura de interfaces y excepciones, responsables claros y trazabilidad desde diseño hasta pruebas. La respuesta más sólida evalúa si los controles son adecuados y comprobables antes del lanzamiento, en vez de depender de una lista de funciones.

:::exam-lens Siga el control desde el riesgo hasta la prueba
Elija la respuesta que nombra el riesgo, expresa el resultado de control requerido, revisa propiedad y excepciones y verifica que las pruebas cubran el diseño. Un rol o una configuración por sí solos no demuestran que se cumpla el objetivo de control.
:::
