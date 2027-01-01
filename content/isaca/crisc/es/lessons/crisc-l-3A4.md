---
id: crisc-l-3A4
exam: crisc
lang: es
title: "Gestionar problemas, hallazgos, excepciones y exenciones"
summary: "Distingue hallazgos, problemas, excepciones y exenciones, y muestra cómo registrar, aprobar, remediar, volver a probar y reportar cada uno sin perder la decisión de riesgo detrás."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El hallazgo de auditoría que no se cerraba

Una auditoría interna de un banco minorista encuentra 38 cuentas privilegiadas sin dueños documentados. El equipo de TI abre un ticket de remediación y pide una excepción de 90 días para una terminal de almacén heredada que no puede soportar autenticación multifactor y cuyo reemplazo no está financiado. El comité de auditoría hace una pregunta distinta: cuáles de las 38 cuentas siguen activas, cuáles apoyan sistemas que no pueden cumplir la nueva política y quién aprobó la demora. El banco tiene una hoja de cálculo para hallazgos de auditoría, otra para excepciones de política y ningún registro de qué exenciones se revisaron alguna vez. Tres elementos marcados como cerrados nunca se volvieron a probar.

:::

## Cuatro etiquetas que describen problemas distintos

Los problemas, hallazgos, excepciones y exenciones pasan por muchas de las mismas reuniones, así que los equipos suelen usar las palabras como si fueran intercambiables. No lo son, y la diferencia cambia quién debe aprobar el elemento y cómo se puede cerrar.

Un hallazgo es una observación de una evaluación, auditoría o prueba técnica de que un control o práctica no cumple un requisito o expectativa. Un problema es una cuestión que requiere acción, normalmente confirmada después de validar el hallazgo y asignarlo a un dueño. En la política que este curso usa como ejemplo, una excepción es una aprobación con plazo para operar fuera de un requisito de política, estándar o control, con medidas compensatorias y un dueño del riesgo nombrado. Una exención es una decisión documentada de que un requisito no aplica a un sistema particular, o de que la organización no lo cumplirá, tras un análisis y una aprobación en un nivel superior. Las organizaciones redactan estas reglas de forma distinta; lo que viaja es la decisión misma: una desviación con fecha y controles, o un hallazgo de que el requisito no aplica.

Las palabras describen decisiones distintas. Un hallazgo dice "esto es lo que vimos". Un problema dice "esto necesita corregirse". Una excepción dice "podemos desviarnos por ahora, bajo estas condiciones". Una exención dice "este requisito está fuera de alcance o no se cumplirá, y aquí está quién aceptó eso". Mezclarlas produce un registro donde las desviaciones temporales parecen permanentes y las decisiones permanentes parecen tickets abiertos.

## De la observación al hallazgo y al problema

Un hallazgo debe ser lo bastante específico para probarlo. "El acceso privilegiado no se gestiona bien" es una queja. "Treinta y ocho cuentas privilegiadas no tienen dueño documentado, y once estuvieron activas en los últimos 30 días" es un hallazgo. Nombra la condición, la población y la evidencia.

La validación convierte un hallazgo en un problema o lo cierra como inexacto. El dueño revisa la evidencia, confirma la población y decide si la condición es real y material. NIST SP 800-53A describe una metodología y un conjunto de procedimientos para evaluar controles de seguridad y privacidad, incluido el análisis de resultados de evaluación. Ese paso de análisis es donde una observación en bruto se sopesa contra el objetivo del control y el riesgo que crea. Una prueba técnica puede producir una lista larga de debilidades; no todas se convierten en un problema de remediación con la misma prioridad.

Asigne un dueño del problema que pueda cambiar la condición. Registre la causa raíz, no solo el síntoma. La falta de dueño de las cuentas privilegiadas puede venir de un proceso de baja que nunca asigna uno, de una fusión que dejó dos almacenes de identidad o de una política que solo cubre empleados. La causa raíz determina si la corrección es una limpieza, un cambio de proceso o una decisión de gobernanza. Fije una fecha de vencimiento que refleje el riesgo y escriba la evidencia que probará el cierre.

## Las excepciones y exenciones son decisiones

Una excepción no es una forma de pausar un hallazgo. Es una decisión de una persona autorizada de aceptar una desviación por un período definido. Un registro de excepción utilizable contiene el requisito, el alcance, la razón, los controles compensatorios, la aceptación del dueño del riesgo, el aprobador, las fechas de inicio y fin y la condición que la termina antes. Si la excepción es por la actualización de la plataforma de identidad, el registro debe decir qué cuentas están cubiertas, qué monitoreo reemplaza al control faltante y qué ocurre en la fecha de fin si la actualización se atrasa.

Según esta política, una exención elimina el requisito o confirma que no aplica, así que recibe más escrutinio que una excepción: no tiene vencimiento natural. Razones comunes son que el sistema no puede soportar el requisito, que el requisito entra en conflicto con otra obligación o que el costo es desproporcionado respecto del riesgo. La aprobación debe venir del dueño de la política, legal y el comité de riesgos, y el registro debe incluir el análisis, el riesgo residual y una fecha de revisión. Una exención que nunca vuelve al comité es una brecha de control permanente con un número de expediente.

## Un ejemplo trabajado: clasificar cuatro elementos abiertos

La revisión del banco produce cuatro elementos. La tabla muestra cómo se clasifica cada uno y qué requiere el cierre.

| Elemento | Clasificación | Aprobación | Evidencia de cierre |
|---|---|---|---|
| Treinta y ocho cuentas privilegiadas carecen de dueño | Hallazgo confirmado como problema | Dueño del problema en operaciones de TI | Inventario de cuentas con dueños nombrados y evidencia de baja |
| Una terminal de almacén heredada no puede soportar autenticación multifactor | Excepción por 90 días | Dueño del riesgo y CISO | Evidencia de aislamiento de red y revisión diaria de registros |
| La aplicación de nómina no puede eliminar registros según el calendario de retención | Solicitud de exención | Dueño de la política, legal y comité de riesgos | Análisis firmado, aceptación del riesgo residual, fecha de revisión anual |
| Credencial por defecto encontrada en un servidor de pruebas | Hallazgo, corrección inmediata | Dueño del servicio | Credencial eliminada, escaneo repetido, informe de prueba actualizado |

La tabla separa lo temporal de lo permanente y la corrección de la aceptación. La excepción tiene fecha de fin y un control compensatorio. La exención tiene fecha de revisión y una aceptación explícita. Los dos hallazgos tienen evidencia que se puede volver a probar. Ninguno de los cuatro se cierra porque un ticket se marcó como terminado.

## El registro de remediación

Un registro de remediación debe permitir que un revisor nuevo entienda el elemento sin leer correos. Use una estructura que cubra el hallazgo, el riesgo, la acción, el dueño, la fecha y la prueba. Para programas más grandes, NIST SP 800-37 describe un plan de acción e hitos, un registro que sigue la remediación de debilidades y los recursos necesarios. La misma disciplina funciona a cualquier escala: un elemento, un dueño, una fecha, una pieza de evidencia.

Siga la antigüedad por riesgo, no solo por cantidad. Un hallazgo de riesgo bajo que permanece dos años puede volverse un problema de riesgo alto cuando cambia el sistema. Un hallazgo de riesgo alto con un control compensatorio puede ser tolerable por una ventana corta. Revise la cartera mensualmente y lleve al comité de riesgos los elementos que cruzan un umbral con una recomendación: financiar la corrección, extender la excepción con nuevas condiciones o escalar la aceptación. No deje que el registro decida por inercia.

## Cierre y reporte

El cierre requiere una nueva prueba o una verificación documentada por alguien que no realizó la corrección. La nueva prueba debe usar la misma población o una muestra que pruebe que la condición desapareció. Si la corrección cambió un proceso, verifique que el nuevo proceso corrió al menos una vez. Si la corrección eliminó una cuenta, revise el almacén de identidad. Si la corrección agregó un control, pruebe la operación del control, no solo su configuración.

El reporte debe mostrar tres cosas: qué está abierto, qué está vencido y qué se aceptó. Un comité de auditoría necesita ver las excepciones que se acercan a su vencimiento y las exenciones que llegan a revisión antes de que caduquen. NIST SP 800-37 vincula la evaluación y la autorización con el monitoreo continuo, lo que significa que el registro de problemas sigue vivo después de firmar el informe de evaluación. Un hallazgo cerrado es un resultado de un momento. El monitoreo es cómo la organización sabe que la condición siguió cerrada.

:::predict Una excepción para una terminal de almacén heredada vence a fin de mes y el proyecto de reemplazo se atrasará cuatro meses. El dueño del negocio pide a TI que cambie la fecha de fin en el registro de excepción. ¿Qué debe ocurrir?

La fecha de fin no debe editarse en silencio. La excepción se aprobó sobre la base de una exposición de 90 días y controles compensatorios específicos. Una extensión de cuatro meses cambia la duración y posiblemente el riesgo residual, así que necesita una decisión nueva del aprobador original o del comité de riesgos. El profesional debe presentar los controles actuales, cualquier incidente o cuasi incidente del período y las opciones: extender con monitoreo más fuerte, restringir más la terminal o acelerar parte del reemplazo. Si se aprueba la extensión, cree un registro nuevo con las nuevas fechas y las nuevas condiciones.

:::

:::exam-lens Clasificar hallazgos, problemas, excepciones y exenciones

Gestionar problemas, hallazgos, excepciones y exenciones comienza por ubicar cada registro en la categoría correcta. Una pregunta puede describir una brecha de control, una desviación temporal con controles compensatorios o un requisito que un sistema no puede cumplir. Separe la observación de la decisión: un hallazgo reporta lo que se vio, un problema sigue la corrección, una excepción aprueba una desviación temporal y una exención registra que un requisito no aplica o no se cumplirá. Confusiones comunes incluyen tratar una excepción como una dispensa permanente, tratar una exención como una aceptación de riesgo del equipo de TI y cerrar un hallazgo sin una nueva prueba. Otra trampa es permitir que una excepción se renueve sin una nueva aprobación.

:::

:::warning Excepciones que nunca vencen

La falla más común en esta área es una excepción que se vuelve permanente por renovación. Cada renovación se aprueba como una pequeña extensión, y nadie mira el tiempo total que la organización lleva fuera del requisito. Ponga una fecha de vencimiento y un dueño de revisión en cada excepción, reporte la antigüedad de las excepciones abiertas al comité de riesgos y exija una decisión de riesgo nueva cuando cambie la razón original. Si una excepción se renovó más de una vez, pregunte si debe cambiarse el requisito o retirarse el sistema.

:::

## Vuelta a las cuentas privilegiadas del banco

El banco clasifica los cuatro elementos, vuelve a probar las dos correcciones y pone la excepción y la exención frente a los aprobadores correctos. El inventario de cuentas privilegiadas se limpia y una regla ahora asigna un dueño al momento de creación. La terminal de almacén sigue aislada bajo una excepción de 90 días con revisión diaria de registros. La exención de nómina va al dueño de la política, legal y el comité de riesgos con una fecha de revisión. El comité de auditoría ve un registro en lugar de dos hojas de cálculo y, por primera vez, puede decir qué elementos abiertos son temporales, cuáles están aceptados y cuáles esperan una corrección.
