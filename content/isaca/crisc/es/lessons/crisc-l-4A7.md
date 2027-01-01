---
id: crisc-l-4A7
exam: crisc
lang: es
title: "Planes de recuperación que responden al negocio, no a la sala de servidores"
summary: "Muestra cómo construir resiliencia tecnológica y recuperación ante desastres en torno al análisis de impacto en el negocio, objetivos de recuperación probados y planes que consideran las dependencias."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief La recuperación de tres días de Meridian Health

Un incidente de ransomware deja fuera de línea los portales de programación y registros de Meridian Health un viernes por la noche. El plan de recuperación ante desastres enumera un objetivo de tiempo de recuperación de cuatro horas para programación y de ocho horas para registros. El equipo restaura el portal de registros desde copia de seguridad en cinco horas y el portal de programación en nueve horas, pero ambos portales dependen de un proveedor de identidad que el plan nunca enumeró. Su recuperación termina el lunes por la mañana, así que los pacientes esperan tres días. La junta hace una pregunta simple: el plan prometía horas, entonces por qué los pacientes esperaron tres días. Piden al profesional de riesgo explicar la brecha y asegurarse de que el siguiente incidente tenga una respuesta creíble.

:::

## Las promesas de recuperación comienzan con un análisis de impacto en el negocio

La cifra de cuatro horas de Meridian la escribió el equipo de infraestructura sin un responsable de negocio en la sala. Esa es la primera falla. Un objetivo de recuperación es una decisión de negocio sobre cuánto tiempo puede detenerse un proceso, no una estimación de qué tan rápido se puede restaurar un servidor.

Un análisis de impacto en el negocio (BIA) proporciona esa decisión. El BIA examina cada proceso de negocio, identifica los sistemas y datos de los que depende y estima el efecto cuando se pierde ese soporte. NIST SP 800-34 trata el BIA como parte de la planificación de contingencia y publica una plantilla para él. El resultado no es una puntuación para una diapositiva. Es un conjunto de objetivos de recuperación con un responsable.

Dos términos cargan la mayor parte del peso. El objetivo de tiempo de recuperación (RTO) es el tiempo máximo aceptable antes de que un proceso deba volver a funcionar. El objetivo de punto de recuperación (RPO) es la cantidad máxima aceptable de pérdida de datos, por lo general expresada como una ventana de tiempo. Una clínica que puede trabajar en papel durante dos horas tiene un RTO distinto al de un sistema de pagos que no debe perder una sola transacción. Escriba ambos valores, nombre al responsable de negocio que los aceptó y registre la fecha.

## La planificación de contingencia es una familia de planes, no un documento

NIST SP 800-34 explica por qué existe la planificación de contingencia de sistemas de información, cómo se lleva a cabo y cómo se organiza el documento resultante, y explica cómo se relaciona esa planificación con otros planes de seguridad y de gestión de emergencias. La palabra "familia" importa aquí. Un plan de recuperación ante desastres aborda la restauración de la tecnología. Un plan de continuidad del negocio describe cómo los procesos críticos siguen funcionando mientras la tecnología está caída. Un plan de respuesta a incidentes cubre la detección, la contención y las primeras horas de un evento. Un plan de contingencia para un sistema une sus pasos de recuperación y dependencias.

Meridian tenía un documento etiquetado "plan de DR" que mezclaba los tres y no era dueño de ninguno. El proveedor de identidad del portal, su ruta de red y su contrato de soporte con el proveedor no aparecían en ninguna parte. El equipo tenía un plan para los servidores y ningún plan para el servicio.

Asigne a cada plan un responsable y un disparador. Una lista útil de disparadores incluye un cambio mayor, un proveedor crítico nuevo, una adquisición, una prueba fallida y un incidente que expuso una brecha. Cada disparador debe producir una revisión, no un correo de recordatorio que nadie programa.

## La resiliencia agrega la capacidad de seguir operando

La recuperación pregunta qué tan rápido regresa a la normalidad. La resiliencia pregunta cuánto puede absorber el servicio antes de detenerse. NIST SP 800-160 Vol. 2 describe la ingeniería de resiliencia cibernética como el trabajo que ayuda a un sistema a mirar adelante, resistir, volver y ajustarse cuando las condiciones se vuelven adversas, ya sea por tensión, un ataque o un compromiso. Los cuatro verbos forman una lista de verificación útil.

- Anticipar: qué condiciones degradarían este servicio y qué señal temprana las muestra.
- Resistir: qué mantiene utilizable el servicio mientras el evento está en curso.
- Recuperar: qué secuencia restaura el servicio completo y cómo se prueba.
- Adaptar: qué cambia después del evento para que la misma condición haga menos daño la próxima vez.

Un hospital que opera un proceso de admisión en papel durante una interrupción está resistiendo. Un hospital que redirige las citas a través de una segunda región está recuperándose. Un hospital que cambia cómo prueba el cambio de sitio está adaptándose. Ninguna de estas reemplaza el plan de recuperación. Cambian lo que el plan debe cubrir.

## Ejemplo trabajado: clasificar por niveles los servicios de Meridian

El equipo de riesgos de Meridian reconstruye la vista de recuperación servicio por servicio. La tabla registra los valores de RTO y RPO que se están revisando, la capacidad real del equipo y la decisión que sigue.

| Servicio | Proceso de negocio | RTO | RPO | Capacidad actual | Decisión |
|---|---|---|---|---|---|
| Portal de programación | Citas ambulatorias | 4 horas | 15 minutos | La restauración de copia de seguridad tarda 9 horas; el inicio de sesión espera al proveedor de identidad hasta el lunes | Agregar espera activa, corregir dependencia de identidad, volver a probar |
| Portal de registros | Acceso a notas clínicas | 8 horas | 1 hora | Restauración 5 horas; el inicio de sesión espera al proveedor de identidad hasta el lunes | Corregir dependencia de identidad, agregarla al plan y probar |
| Nómina | Pago del personal | 24 horas | 24 horas | Alojada en proveedor, exportación diaria | Confirmar términos de recuperación del proveedor |
| Facturación | Envío de reclamaciones | 12 horas | 4 horas | Existe solución manual | Documentar solución y capacitar |

La fila de programación explica la brecha de restauración de cinco horas; la dependencia de identidad explica el resto de la espera. El servicio tenía un RTO de cuatro horas y una capacidad de restauración de nueve horas. La brecha es de cinco horas y ninguna cantidad de práctica en un portátil la cierra. Incluso una restauración perfecta habría dejado el portal inutilizable hasta que volviera el proveedor de identidad, porque el plan nunca lo enumeró como dependencia. El equipo compara tres opciones: construir una espera activa, replicar datos a un segundo sitio o pedir al negocio que acepte un RTO más largo. Cada opción tiene un costo y un riesgo residual. El responsable de negocio elige la espera activa y firma la solicitud de financiamiento.

La fila de registros muestra un patrón distinto. La restauración en sí tomó cinco horas, dentro de su objetivo de ocho horas, pero la dependencia de identidad mantuvo el portal inutilizable hasta el lunes, así que el servicio incumplió el objetivo de extremo a extremo. La corrección es agregar la dependencia al plan y al guion de pruebas y fijar un objetivo de recuperación para el proveedor de identidad, no cambiar el RTO de registros.

## Pruebe la ruta de recuperación, no el documento del plan

Un plan que solo se ha leído es una esperanza con números de página. Pruebe la ruta de extremo a extremo: restaure la copia de seguridad, levante el servicio, confirme que la autenticación funciona, revise el contacto del proveedor y mida el tiempo transcurrido frente al RTO.

Pase de pruebas baratas a pruebas costosas a medida que crece la confianza. Un recorrido confirma que los pasos están vigentes. Un ejercicio de mesa somete al equipo a un escenario y expone decisiones que el plan no asigna. Una restauración de componente prueba la copia de seguridad. Una conmutación por error completa prueba toda la ruta, incluidas las personas que están de vacaciones esa semana.

Conserve evidencia de cada prueba: fecha, escenario, participantes, tiempo transcurrido, brechas encontradas, responsable y fecha de vencimiento. Un hallazgo de auditoría se cierra cuando la brecha se corrige y se vuelve a probar, no cuando el equipo escribe una explicación.

:::warning Un plan que ignora sus propias dependencias

La mayoría de las fallas de recuperación no se deben a una copia de seguridad faltante. Se deben a una dependencia que nadie escribió: un proveedor de identidad, una zona DNS, un servicio de gestión de claves, un circuito de red, una línea directa del proveedor o un único administrador que tiene la contraseña. Agregue una columna de dependencias al plan y revísela en cada prueba. Si una dependencia no puede recuperarse dentro del RTO, el plan está incompleto, sin importar lo completo que parezca la lista de servidores.

:::

:::exam-lens Probar las afirmaciones de resiliencia contra los objetivos de recuperación del negocio

La resiliencia tecnológica y la recuperación ante desastres solo tienen sentido frente al impacto en el negocio, así que hay que mantener separados cuatro elementos: el análisis de impacto en el negocio, los objetivos de recuperación que fija, los planes que describen la respuesta y las medidas de resiliencia que mantienen utilizable un servicio durante el evento. Un escenario puede describir un plan que promete un tiempo de recuperación que el equipo nunca probó, o un incidente en el que una dependencia fuera del plan causó el retraso. La decisión suele ser medir la capacidad real, compararla con el objetivo de negocio y cerrar la brecha con una opción financiada o una aceptación documentada. Las confusiones comunes incluyen tratar el RTO como una estimación de TI, tratar la copia de seguridad como el plan, tratar la recuperación ante desastres como toda la continuidad del negocio y tratar una prueba exitosa como prueba de que la siguiente recuperación tendrá éxito.

:::

## De vuelta a la pregunta de la junta de Meridian

El profesional de riesgos regresa a la junta con una vista de una página. El director de pacientes ambulatorios revisa y firma el RTO de cuatro horas para programación como objetivo de negocio; la evidencia de restauración muestra una capacidad actual de nueve horas y la dependencia de identidad retrasa el servicio hasta el lunes. La espera activa tiene un responsable, presupuesto y fecha de nueva prueba para cerrar esa brecha. El responsable de registros confirma el RTO de ocho horas, que el servicio incumplió de extremo a extremo por la dependencia de identidad; el plan ahora incluye esa dependencia y un objetivo de recuperación para ella. Facturación tiene una solución manual que el personal ha practicado, y nómina confirma los términos de recuperación del proveedor frente a una exportación diaria probada.

La junta no recibe una promesa de que el siguiente incidente tardará cuatro horas. Recibe algo más útil: una capacidad de recuperación medida, un responsable claro de la brecha restante y evidencia de que la brecha se está cerrando. Así se ve la resiliencia en una página que una junta puede leer.
