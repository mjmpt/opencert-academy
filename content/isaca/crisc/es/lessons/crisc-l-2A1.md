---
id: crisc-l-2A1
exam: crisc
lang: es
title: "Eventos de riesgo: de los tickets de incidentes al riesgo identificado"
summary: "Explica cómo identificar, describir y clasificar eventos de riesgo para que las ocurrencias y los cuasi incidentes alimenten el registro de riesgos en lugar de quedarse en los registros operativos."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---
:::brief La acumulación de tickets de Lakeside Regional Health

Lakeside Regional Health opera un hospital de 600 camas y una red de clínicas. Su mesa de servicio cierra unos 1,200 tickets al mes, y el registro de riesgos no ha cambiado desde la revisión anual. Durante una revisión trimestral, el gerente de riesgos nota el mismo error de interfaz de farmacia en 40 tickets durante seis meses. Cada ticket se cerró tras un reinicio y nadie vinculó el patrón con el pedido de medicamentos. En el mismo trimestre, un mensaje de phishing llegó a una persona de programación de citas; la persona introdujo sus credenciales y la autenticación multifactor bloqueó el inicio de sesión. El comité de auditoría pregunta por qué ninguno de los dos eventos aparece en el perfil de riesgo.

:::

## Un evento no es lo mismo que un incidente

Un incidente es un evento que ya ha interrumpido un servicio o dañado un activo. Un evento de riesgo es más amplio: una ocurrencia, materializada o potencial, que podría afectar los objetivos de la organización. Las fallas de la interfaz de farmacia son eventos materializados con un costo operativo conocido. El mensaje de phishing bloqueado es un evento potencial, a menudo llamado cuasi incidente, y aun así contiene información sobre la frecuencia con que un ataque llega a un usuario y si un control resiste.

La identificación de riesgos es el trabajo de establecer qué riesgos enfrenta una empresa y documentarlos. El objetivo no es registrar cada ticket. Un ticket describe qué le ocurrió a un usuario en un día. Una entrada de evento de riesgo describe un tipo de ocurrencia, las condiciones que lo permitieron, los objetivos que podría afectar y la evidencia de que ocurre o podría ocurrir. NIST SP 800-30 enmarca este trabajo en los tres niveles de la jerarquía de gestión de riesgos, con resultados que ayudan a los líderes senior a elegir un curso de acción frente a los riesgos identificados.

## Cuatro preguntas que convierten un ticket en un evento de riesgo

Cuando llega una observación, formule cuatro preguntas en orden.

1. ¿Qué ocurrió o qué podría haber ocurrido? Declare la ocurrencia sin culpar a una persona ni a un equipo.
2. ¿Qué proceso, activo u objetivo se vio afectado? Nombre el proceso de negocio, no solo el servidor.
3. ¿Qué condición lo permitió o qué control evitó el peor resultado? Registre la causa y el estado del control.
4. ¿Qué evidencia muestra con qué frecuencia ocurre y cuán grande podría ser el impacto? Vincule los tickets, los cuasi incidentes y los registros de pérdida.

La tabla siguiente aplica las preguntas a las dos observaciones de Lakeside.

| Observación | Declaración del evento | Condición y control | Evidencia |
|---|---|---|---|
| La interfaz de farmacia se reinició 40 veces | La interfaz deja de aceptar pedidos después de una renovación de certificado | Certificado vencido; sin monitoreo en la fecha de renovación | 40 tickets, seis meses, demora promedio de 45 minutos |
| Un mensaje de phishing llegó a una persona de programación de citas | Intento de phishing de credenciales contra personal de programación clínica | El filtro de correo omitió un dominio nuevo; la autenticación multifactor bloqueó el inicio de sesión | Un reporte, sin compromiso, regla de filtro actualizada |

La primera fila es un evento materializado con una causa repetitiva; la segunda es un evento potencial en el que un control resistió. Ambos pertenecen al registro de eventos.

## Clasificar eventos para que se puedan agregar

Una lista de eventos se vuelve útil cuando las entradas se pueden agrupar y comparar. Elija una taxonomía pequeña y manténgala estable. Las categorías comunes incluyen actividad maliciosa externa, acción accidental interna, falla de proceso o control, falla de terceros e interrupción de disponibilidad o ambiental. Añada un campo de causa y un campo de impacto para que una categoría se pueda leer por frecuencia y por consecuencia.

Los factores de riesgo son las condiciones que influyen en la frecuencia, la magnitud y el impacto de negocio. Para Lakeside, el proceso de renovación de certificados es un factor de riesgo detrás de los eventos de interfaz, y el nuevo dominio de phishing es un factor de riesgo detrás del evento de correo. Registrar el factor muestra si la misma condición aparece en otros lugares.

La agregación requiere cuidado. Informar 40 tickets de interfaz como 40 riesgos separados entierra la única condición que los causó. Agrupe por causa y tipo de evento, cuente las ocurrencias y conserve los tickets como enlaces de evidencia.

## Una estimación trabajada a partir del historial de eventos

En seis meses la interfaz dejó de aceptar pedidos 40 veces, aproximadamente 80 ocurrencias al año si la condición continúa. Cada ocurrencia demoró unos 45 minutos de ingreso de pedidos para dos farmacias. El equipo no tiene una pérdida limpia en dólares, así que registra el impacto operativo y el rango de pedidos afectados.

Suponga que el equipo mide después un costo promedio de 300 por ocurrencia en horas extra y dispensación demorada. La cifra anualizada es 80 multiplicado por 300, o 24,000. El número es impreciso, pero permite al equipo comparar el monitoreo de renovaciones con otros gastos y cuestionar los supuestos.

Para el cuasi incidente de phishing, el equipo registra el evento y fija una pregunta para la próxima revisión: ¿cuántos mensajes similares llegaron al personal y cuántos usuarios los reportaron? Un solo intento bloqueado muestra que el control funcionó una vez, no que el riesgo sea bajo.

## Los cuasi incidentes merecen un lugar en el registro

Los cuasi incidentes son lecciones baratas. Un intento que un control bloqueó muestra el camino que puede tomar un atacante o un error sin el costo de una pérdida real. Regístrelos con los mismos campos que los eventos materializados y marque el resultado. Con el tiempo, los recuentos de cuasi incidentes pueden mover una estimación de probabilidad antes de que ocurra el primer incidente importante.

La trampa es tratar los cuasi incidentes como ruido porque nada se rompió. Un mensaje de phishing reportado da al equipo de seguridad una muestra del mensaje, el dominio y el objetivo del atacante. Un intento de fraude de pago bloqueado muestra qué paso de aprobación resistió. Una organización que solo registra pérdidas aprende de los casos más caros e ignora las alertas tempranas.

## De los registros de eventos al registro de riesgos

Los datos de eventos alimentan el registro en dos direcciones. Pueden crear una nueva entrada de riesgo cuando aparece un patrón y pueden actualizar la estimación de frecuencia o impacto de una entrada existente. NIST IR 8286A describe el desarrollo de un registro de riesgos empresariales y da detalle adicional sobre identificación y análisis de riesgos. Un registro de eventos que nunca llega al registro de riesgos es un registro operativo, no un insumo de riesgo.

Mantenga el vínculo explícito. Cada entrada de riesgo debe nombrar los eventos o cuasi incidentes que la respaldan, el período cubierto y el responsable de la evidencia. En la revisión, el responsable puede ver si la condición cambió. Si el monitoreo de renovaciones entró en funcionamiento, la próxima revisión debe mostrar menos eventos de interfaz.

:::predict La mesa de servicio reporta 15 alertas de inicio de sesión fallido para una cuenta de proveedor en una semana. Las 15 fueron bloqueadas por una política de bloqueo. El proveedor dice que las alertas provinieron de un trabajo programado con una contraseña antigua. ¿Debe el equipo de riesgos registrar un evento de riesgo?

Sí. Las alertas describen un evento potencial y un control que resistió. Registre el evento, la causa y el resultado del control. Luego pregunte si la contraseña antigua se sigue usando en otros lugares y si el trabajo debería usar una cuenta de servicio. La ausencia de compromiso no elimina el evento del registro; cambia la estimación de probabilidad e impacto.

:::

## Informar eventos de riesgo sin ahogar a la junta

Un resumen de eventos útil da el período, las categorías con el mayor cambio, las causas repetitivas, los recuentos de pérdidas y cuasi incidentes, y los asuntos que necesitan una decisión. No enumera cada ticket ni presenta un recuento sin comparación, porque un recuento solo no puede mostrar si la organización está mejorando.

Cuando un miembro de la junta pregunta por qué importa un evento, la respuesta debe nombrar el proceso de negocio y el objetivo en riesgo. El evento de interfaz de Lakeside importa porque los pedidos de medicamentos dependen de él. El evento de phishing importa porque las credenciales del personal de programación llegan a sistemas clínicos. Esa conexión convierte un informe de eventos en información de riesgo.

:::exam-lens Reconocer eventos de riesgo en observaciones operativas

Detectar un evento de riesgo en observaciones operativas significa distinguirlo de un incidente, una vulnerabilidad y un factor de riesgo. Un escenario puede describir un patrón de tickets, un cuasi incidente o un evento de pérdida y preguntar qué pertenece al registro de riesgos. El registro que construya debe capturar la ocurrencia, su causa, su impacto de negocio y la evidencia de frecuencia. Las confusiones comunes incluyen registrar solo pérdidas realizadas, tratar un intento bloqueado como irrelevante e ingresar cada ticket como un riesgo separado en vez de agrupar por causa. Otra confusión es tratar un factor de riesgo, como una renovación omitida, como el evento mismo.

:::

:::warning Un registro de tickets no es un registro de riesgos

Un registro de tickets registra trabajo. Un registro de riesgos registra exposición y propiedad. Si la misma exportación se usa para ambos sin traducción, el registro de riesgos se llena de incidentes resueltos y pierde las condiciones que los causaron. Mantenga el sistema de tickets como evidencia y escriba la entrada de riesgo en términos de negocio con un responsable nombrado, una estimación de frecuencia y una fecha de revisión.

:::

## De vuelta a la revisión trimestral de Lakeside

El gerente de riesgos lleva dos entradas nuevas a la próxima revisión. La primera describe las fallas recurrentes de la interfaz, vincula 40 tickets, nombra la condición de renovación y asigna una acción de monitoreo. La segunda registra el cuasi incidente de phishing y el control que resistió. El registro crece en dos entradas, no en cuarenta.

El comité de auditoría ve una imagen distinta. Ambos eventos tienen ahora responsables, causas y evidencia, y ambos se pueden comparar con el resto del perfil de riesgo. Eso es lo que significa que un evento entre al proceso de riesgos en vez de quedarse en la cola de la mesa de servicio.
