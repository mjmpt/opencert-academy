---
id: crisc-l-3A2
exam: crisc
lang: es
title: "Asignar propiedad de riesgos y controles que se sostenga"
summary: "Separa al dueño del riesgo del dueño del control, muestra cómo asignar y validar ambos roles y explica cómo los registros de propiedad apoyan las decisiones de riesgo y el aseguramiento de controles."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Una pasarela de pagos con dos dueños y sin acuerdo

Una aseguradora mediana lanza una nueva pasarela de pagos. El gerente del proyecto lista al equipo de infraestructura como dueño de los "riesgos de seguridad" en la lista de verificación del lanzamiento. El registro de riesgos nombra a la jefa de siniestros como dueña del riesgo de fraude en pagos, pero ella nunca vio la entrada. El firewall de aplicación web de la pasarela es propiedad de un ingeniero de red que lo heredó de un contratista. Durante una revisión, un auditor pregunta quién aceptó el riesgo residual de fraude con tarjeta ausente y quién puede mostrar que las reglas del firewall se prueban. Nadie en la sala puede responder ambas preguntas con el mismo nombre.

:::

## Dos roles que se confunden con facilidad

La propiedad del riesgo y la propiedad del control son dos trabajos distintos, y las organizaciones que los fusionan pierden la capacidad de ver quién decidió qué. El dueño del riesgo es la persona en quien la organización invistió la autoridad y la responsabilidad de tomar decisiones basadas en riesgo, incluida la pérdida si el riesgo se materializa. El dueño del control es la persona a quien la empresa asignó la autoridad y la responsabilidad de tomar decisiones relacionadas con controles, incluido si el control está implementado y sigue funcionando. Una persona puede tener ambos roles en un área pequeña, pero los roles siguen siendo deberes separados con evidencia separada.

La distinción importa más cuando algo sale mal. Si ocurre una pérdida por fraude en pagos, el dueño del riesgo responde por la decisión de aceptar o tratar la exposición al fraude. El dueño del control responde por si las reglas de monitoreo de transacciones se configuraron, ajustaron y probaron. Una investigación que pregunta solo una de esas cosas se pierde la mitad de la historia.

El esquema de CRISC ubica la propiedad de riesgos y controles dentro de la respuesta al riesgo, junto al riesgo de proveedores y la gestión de problemas. Esa posición es deliberada. La propiedad es cómo una respuesta se vuelve real. Un comité puede aprobar un plan de tratamiento, pero hasta que una persona nombrada acepta el riesgo y otra acepta el trabajo del control, el plan no tiene dueño en el modelo operativo.

## Qué decide un dueño de riesgo

Un dueño de riesgo decide qué nivel de riesgo puede cargar el proceso de negocio dentro del apetito y la tolerancia fijados por la alta gerencia. Eso incluye proponer una respuesta, financiarla, aceptar un nivel residual cuando está autorizado y traer la decisión de vuelta cuando cambian las condiciones. El rol pertenece cerca del resultado de negocio, no automáticamente al equipo de tecnología. La jefa de siniestros posee el fraude en pagos porque posee el proceso de siniestros y la promesa al cliente. El equipo de infraestructura puede poseer los sistemas que procesan pagos, pero no posee la pérdida de negocio por un siniestro fraudulento.

Un dueño de riesgo necesita tres cosas para hacer el trabajo: autoridad para cambiar o detener la actividad, acceso al presupuesto que requiere la respuesta y una vista clara de la exposición en términos de negocio. Si falta una de las tres, la asignación está incompleta. Una falla común es nombrar a un gerente como dueño del riesgo mientras el presupuesto y el diseño del servicio están en otra división. El gerente se convierte entonces en un registrador de riesgos y no en quien decide.

## Qué entrega un dueño de control

Un dueño de control responde por el diseño, la operación y la evidencia del control. Eso significa que puede responder cuatro preguntas sin preguntar a otro: qué debe lograr el control, cómo está configurado, quién lo opera y cómo se prueba su efectividad. Para la pasarela de pagos, el ingeniero de red que posee el firewall debería poder mostrar el conjunto de reglas, el historial de cambios, el proceso de revisión de alertas y la evidencia de prueba más reciente. Si el firewall lo administra un contratista, el contrato debe nombrar al dueño interno del control que sigue respondiendo por el servicio.

La propiedad del control sigue al control, no al organigrama. Un control que corre dentro de una plataforma en la nube puede ser propiedad del equipo de plataforma aunque el equipo de aplicación posea el riesgo. Un paso de aprobación manual puede ser propiedad del gerente de operaciones de negocio que lo realiza. La prueba clave es si la persona nombrada puede cambiar la configuración del control, programar su prueba y firmar su evidencia.

## Un ejemplo trabajado: mapear un riesgo a sus controles

El riesgo de fraude en pagos de la aseguradora tiene un dueño de riesgo y varios dueños de control. La tabla muestra cómo el registro los separa.

| Elemento | Dueño | Decisión o entregable | Evidencia |
|---|---|---|---|
| Exposición a fraude con tarjeta ausente | Jefa de operaciones de siniestros | Aceptar la pérdida residual por fraude, financiar el monitoreo, fijar fecha de revisión | Decisión de riesgo firmada y umbral de pérdida |
| Firewall de aplicación web | Líder de seguridad de red | Diseño de reglas, ajuste, política de bloqueo | Revisión de reglas y muestra de alertas |
| Reglas de monitoreo de transacciones | Gerente de analítica de fraude | Umbrales de reglas, triaje de casos, ajuste | Revisión mensual de umbrales y registro de casos |
| Tokenización de pagos | Gerente de ingeniería de plataforma | Configuración de la bóveda de tokens y rotación de claves | Exportación de configuración y registro de rotación |
| Prueba trimestral de controles | Equipo de control interno | Prueba independiente de la operación de reglas | Informe de prueba y excepciones |

La tabla hace visibles dos puntos. Primero, el dueño del riesgo no es la persona que ejecuta cada control. Segundo, cada control tiene una persona que puede producir evidencia. Cuando el auditor pregunta quién aceptó el riesgo de fraude y quién puede probar que el firewall se prueba, la respuesta sale de dos filas, no de una.

## Asignar propiedad entre negocio y tecnología

La asignación no es un nombre en una hoja de cálculo. Es una conversación que termina con una aceptación explícita. Use una secuencia breve.

1. Defina el riesgo o el control en lenguaje claro y declare el proceso de negocio que afecta.
2. Identifique a la persona que puede decidir cambiar, detener o financiar trabajo en ese proceso.
3. Confirme que la persona tiene la autoridad, el presupuesto y el acceso que el rol requiere.
4. Pida a la persona que confirme la aceptación por escrito, incluida la fecha y el alcance.
5. Registre al dueño, al delegado si lo hay y el disparador de revisión en el registro de riesgos.
6. Valide la asignación pidiendo al dueño que describa la exposición, la respuesta y la evidencia sin notas.
7. Repita la validación cuando cambie el proceso, el sistema o la organización.

El paso 6 es donde muchos programas se quedan cortos. Un nombre en un informe prueba que alguien fue listado. Un recorrido breve prueba que el dueño entiende el riesgo y puede actuar. NIST IR 8286 describe el uso de registros de riesgos para exponer el riesgo de ciberseguridad y consolidar esa información en la gestión de riesgo empresarial. Esa consolidación solo funciona si los dueños del registro son quienes realmente deciden; si no, la empresa recibe nombres sin responsabilidad.

## Roles de gobernanza alrededor de los dueños

Los dueños no trabajan solos. NIST SP 800-37 describe una función ejecutiva de riesgo que brinda una vista estratégica de toda la organización, y un funcionario autorizante que acepta el riesgo en nombre de la organización para un sistema. Estos roles fijan los límites en los que trabajan los dueños operativos de riesgo y controles. No reemplazan al dueño de negocio de un proceso. Brindan escalamiento, consistencia y una segunda mirada cuando un riesgo residual cruza un umbral.

Un modelo de gobernanza práctico tiene tres capas. Los dueños de negocio y de proceso sostienen las decisiones de riesgo y el trabajo de controles. Una función de riesgos fija el método, agrega el registro y cuestiona las calificaciones. Un ejecutivo o comité fija el apetito, aprueba las aceptaciones por encima de un umbral y resuelve conflictos entre objetivos. Cuando un auditor encuentra a un dueño sin autoridad, la corrección suele estar en la capa de gobernanza: aclarar la delegación o mover el riesgo a la persona que realmente puede decidir.

:::predict Un dueño de control se jubila y las reglas del firewall siguen funcionando durante seis meses. No se nombra un nuevo dueño. ¿El control sigue teniendo dueño?

No. El control sigue operando, pero la propiedad quedó vacante. Nadie responde por ajustar, probar o responder a un cambio en los patrones de tráfico, y nadie puede firmar la evidencia para la próxima evaluación. La brecha puede quedar invisible mientras nada cambia. Se vuelve visible durante un incidente o una auditoría, cuando la organización no puede mostrar quién decidió mantener el conjunto de reglas o quién revisó las alertas. Nombre un nuevo dueño y valide el traspaso antes del próximo ciclo de reporte.

:::

:::exam-lens Asignar la propiedad del riesgo separada de la propiedad del control

Asignar y validar la propiedad de riesgos y controles significa probar si cada persona nombrada tiene la autoridad y la evidencia que el rol requiere. Una pregunta puede describir un registro de riesgos con un dueño sin autoridad, un control sin operador nombrado o un auditor que pide dos responsabilidades distintas. Separe a la persona que decide el riesgo de la persona que ejecuta el control, y separe a ambas del comité o ejecutivo que aprueba un umbral. Confusiones comunes incluyen suponer que el equipo de tecnología posee todos los riesgos de tecnología, tratar al dueño del control como dueño del riesgo y tratar una firma en una nota de asignación como validación. Validar significa que el dueño puede explicar la exposición y producir la evidencia.

:::

:::warning Propiedad sin autoridad es un ejercicio de reporte

Si el dueño del riesgo nombrado no puede detener la actividad, mover el presupuesto o cambiar el servicio, el registro mostrará un nombre y nada cambiará. Busque las señales de alerta: dueños que reenvían cada pregunta a un gerente de proyecto, aceptaciones firmadas por personas que no pueden aprobar gasto y controles sin nadie que pueda cambiar su configuración. Corrija la delegación antes de gastar otro ciclo mejorando el formato del registro.

:::

## Vuelta a la revisión de lanzamiento de la aseguradora

La aseguradora reescribe los registros de propiedad antes del lanzamiento. La jefa de siniestros acepta el riesgo de fraude por escrito y fija una fecha de revisión. El líder de seguridad de red toma el firewall, confirma el traspaso del contratista y programa una revisión de reglas. El gerente de analítica de fraude posee las reglas de monitoreo, y el equipo de control interno programa una prueba independiente. Las dos preguntas del auditor ahora tienen dos respuestas claras, y el comité de riesgos puede ver qué decisiones pertenecen a qué persona.
