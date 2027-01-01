---
id: crisc-l-4B2
exam: crisc
lang: es
title: "Construir un programa de concientización que cambie el comportamiento, no solo las tasas de finalización"
summary: "Muestra cómo diseñar un programa de aprendizaje de seguridad y riesgo en torno a roles, riesgos, ejercicios y medidas de comportamiento en lugar de un solo número anual de finalización."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La tasa de finalización del 98 por ciento de Harbor Bank

Harbor Bank informa un 98 por ciento de finalización de su módulo anual de concientización sobre phishing. Tres semanas después, un auxiliar de cuentas por pagar cambia un dato bancario de un proveedor tras un correo de un dominio similar y libera un pago. El auxiliar había completado el módulo dos veces. La junta pregunta a la jefa de riesgo si el programa de concientización funciona. Ella observa que el programa informa tasas de finalización y de clics, y nada sobre qué hace el personal cuando cambia una solicitud de pago. Piden al equipo de riesgo reconstruir el programa en torno a los riesgos que el banco realmente conlleva.

:::

## La finalización es una entrada, no un resultado

Una tasa de finalización mide si las personas abrieron y terminaron un módulo. No mide si reportan un correo sospechoso, verifican un cambio de dato bancario o cuestionan una solicitud que parece incorrecta. Esos son comportamientos, y son los que le importan al registro de riesgos.

NIST SP 800-50 Rev. 1 describe un enfoque de ciclo de vida para construir un programa de aprendizaje de ciberseguridad y privacidad y cubre cómo una organización gestiona la concientización, la capacitación y la educación. La publicación declara que el programa debe fomentar el cambio de comportamiento como parte de la gestión de riesgos y ayudar a desarrollar una cultura de seguridad y privacidad. Ese propósito fija la medida. Si el programa no puede mostrar un cambio de comportamiento vinculado a un riesgo, ha entregado contenido, no aprendizaje.

El número del 98 por ciento de Harbor Bank sigue siendo útil. Muestra que el canal de entrega funciona y que casi todos tienen un registro. Es un punto de partida para preguntas sobre comportamiento, no la respuesta a la pregunta de la junta.

## Un programa de aprendizaje tiene un ciclo de vida

NIST SP 800-50 Rev. 1 trata el programa como un ciclo en lugar de un evento anual. El ciclo comienza con la comprensión de los riesgos, roles y obligaciones de la organización, luego diseña el contenido, lo desarrolla, lo entrega y evalúa el resultado. La evaluación alimenta el siguiente ciclo.

El ciclo de vida tiene consecuencias prácticas. Un programa que solo revisa el contenido una vez al año se perderá un nuevo patrón de fraude, una nueva regulación o un cambio de rol. Un programa que nunca evalúa conservará un módulo que el personal recorre sin aprender nada.

Asigne al programa un responsable con nombre, un presupuesto y un calendario de revisiones. Mantenga un registro de quién debe tomar qué módulo y por qué. Registre el riesgo que aborda cada módulo. Cuando cambia una evaluación de riesgo, el plan de capacitación debe cambiar con ella.

## Diseñe por rol y por riesgo

Un solo módulo para cada empleado es barato de ejecutar y débil para cambiar el comportamiento. El auxiliar de finanzas que libera pagos necesita práctica distinta del desarrollador que escribe código de autenticación, del ejecutivo que aprueba una excepción y del contratista que se conecta a la red durante tres meses.

Construya un mapa de audiencias a partir de los roles y de los riesgos que cada rol puede afectar. Luego elija el formato. Los módulos cortos funcionan para la concientización. La práctica de escenarios funciona para decisiones bajo presión. Las ayudas de trabajo funcionan para un procedimiento que debe seguirse exactamente, como la verificación por devolución de llamada. Las sesiones informativas para gerentes funcionan cuando un equipo necesita discutir un incidente reciente.

El diseño también debe considerar el entorno operativo. El personal que trabaja en una planta puede no estar sentado en un escritorio. Los contratistas pueden llegar con sus propios dispositivos. Las personas que usan un segundo idioma pueden necesitar material traducido o simplificado. Un programa que solo funciona para empleados de escritorio se perderá a la población que maneja las transacciones más sensibles.

## Ejemplo trabajado: convertir un incidente en una intervención de aprendizaje

El equipo de riesgo de Harbor Bank toma el incidente de fraude de pagos y construye una pequeña intervención. La tabla conecta evidencia del incidente con una audiencia, una acción y una medida.

| Evidencia del incidente | Audiencia | Intervención de aprendizaje | Medida de éxito |
|---|---|---|---|
| No se reportó el dominio similar | Todo el personal | Simulación corta con un botón de reporte de un clic | Tasa de reporte y tiempo hasta el primer reporte |
| El cambio de dato bancario no se verificó por teléfono | Cuentas por pagar | Práctica de devolución de llamada con un guion y una ayuda de trabajo | Cumplimiento de devolución de llamada en cambios muestreados |
| El gerente aprobó el cambio sin cuestionarlo | Gerentes de finanzas | Sesión de caso sobre responsabilidad de aprobación | La revisión de aprobación muestra el cuestionamiento registrado |
| La mesa de ayuda no tenía un guion para sospecha de fraude | Mesa de servicio | Procedimiento actualizado y sesión de práctica | Escalamiento correcto en llamadas de prueba |

La intervención no es un curso. Es un conjunto de acciones dirigidas a las decisiones que fallaron. Cada acción tiene una medida que puede observarse en el trabajo normal. El equipo revisa las medidas después de un trimestre y ajusta el contenido.

El mismo patrón funciona después de cualquier incidente. Pregunte qué decisión permitió el evento, quién toma esa decisión, qué les ayudaría a tomar una distinta y cómo sabrá la organización que el comportamiento cambió.

## Los ejercicios prueban la respuesta y enseñan al equipo

NIST SP 800-84 cubre el diseño, desarrollo, realización y evaluación de eventos de prueba, capacitación y ejercicio. Su propósito es ayudar al personal a prepararse para situaciones adversas, ejercitar los planes de TI y probar sistemas para que la organización pueda prepararse, responder, gestionar y recuperarse de interrupciones.

Un ejercicio de mesa es una forma de bajo costo de hacer tres cosas a la vez. Capacita a las personas en la sala, prueba si el plan coincide con el entorno actual y revela brechas en capacidades y respuestas. El temario de este dominio también pide al profesional facilitar ejercicios de mesa para verificar e identificar brechas en escenarios de riesgo, capacidades y respuestas.

Ejecute el ejercicio con un escenario, un facilitador y un reloj. Registre las decisiones que toman las personas, la información que no pueden encontrar y los puntos donde el plan guarda silencio. Cierre con una revisión posterior a la acción. Cada brecha recibe un responsable y una fecha. Rastree las brechas hasta su cierre y use el siguiente ejercicio para probar la corrección.

## Mida el comportamiento y la salud del programa

Las medidas deben combinar entrega con comportamiento. Las medidas de entrega incluyen finalización, precisión de asignación y puntualidad. Las medidas de comportamiento incluyen tasa de reporte de phishing, tasa de falla en simulaciones, cumplimiento de devolución de llamada, uso del botón de reporte y causas de incidentes repetidos. Las medidas de salud del programa incluyen fechas de revisión de contenido, cierre de brechas y número de excepciones abiertas.

Evite convertir una medida en un castigo. Si el personal es disciplinado por hacer clic en un enlace de simulación, el reporte caerá y la organización perderá su mejor alerta temprana. Trate los resultados de simulación como una señal sobre el contenido y el proceso, no como un registro disciplinario.

Informe las medidas juntas. Una tasa de finalización creciente con una tasa de reporte plana es una advertencia. Una tasa de clics decreciente con una tasa de reporte creciente es progreso. Un solo número no puede decirle a la junta si el programa está reduciendo el riesgo.

:::predict El equipo de concientización informa 98 por ciento de finalización y una tasa de clics del 4 por ciento en la última simulación de phishing. El director de seguridad de la información llama al programa un éxito. ¿Qué falta en esta conclusión?

Evidencia de comportamiento y de resultados. Una tasa de clics baja en una simulación y una finalización alta muestran que las personas abrieron y terminaron la capacitación. No muestran que el personal reporte mensajes sospechosos, verifique cambios de pago ni que los incidentes que involucran acción humana estén disminuyendo. El equipo debe agregar tasa de reporte, cumplimiento de verificación y tendencias de causa raíz de incidentes, y compararlas con una línea base a lo largo del tiempo.

:::

:::exam-lens Separar los resultados de concientización, capacitación y educación

La concientización, la capacitación y la educación difieren entre sí, y un programa debe separar la finalización del comportamiento y la capacitación del ejercicio. Un escenario puede describir un programa con finalización alta y una pérdida por phishing exitosa, un ejercicio de mesa que encuentra brechas o una solicitud de recortar el presupuesto de capacitación. La decisión suele ser vincular el programa con riesgos específicos, diseñar por rol, evaluar el comportamiento y alimentar los hallazgos al siguiente ciclo. Las confusiones comunes incluyen tratar una tasa de finalización anual como prueba de una cultura consciente del riesgo, tratar una tasa de clics de phishing como la única medida, tratar un ejercicio como solo una prueba del plan y no también como un evento de capacitación, y tratar la concientización como una tarea de recursos humanos y no como un control de riesgo.

:::

## De vuelta al programa de Harbor Bank

El equipo de riesgo presenta un programa revisado a la junta. Cuentas por pagar recibe práctica de devolución de llamada y una ayuda de trabajo. Los gerentes de finanzas reciben una sesión de caso sobre responsabilidad de aprobación. Todo el personal recibe un botón de reporte y una simulación corta. La mesa de servicio recibe un guion y una llamada de prueba. El banco mantiene el reporte de finalización y agrega tasa de reporte, cumplimiento de devolución de llamada y tiempo hasta el primer reporte.

La junta todavía ve 98 por ciento de finalización. También ve que el banco ahora mide el comportamiento que falló en el incidente. La siguiente revisión mostrará si el cambio se sostuvo. Si no lo hizo, el programa tiene evidencia para ajustar, algo más de lo que el número de finalización alguna vez proporcionó.
