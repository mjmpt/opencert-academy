---
id: crisc-l-1A5
exam: crisc
lang: es
title: "Planificación de la resiliencia: impacto en el negocio, continuidad y recuperación"
summary: "Conecta el análisis de impacto en el negocio, la continuidad de negocio, la recuperación de desastres y los programas de ejercicios en una sola cadena, y muestra cómo la evidencia de las pruebas cambia los objetivos de recuperación."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El cierre por tormenta de Harborline Port Authority

Una tormenta costera cierra la puerta principal de Harborline Port Authority durante 14 horas. El sistema de reserva de contenedores sigue activo porque se ejecuta en un centro de datos alojado tierra adentro. El sistema de control de puertas está en el sitio y pierde energía, y el personal que normalmente opera la alternativa manual está en una charla de seguridad. El plan de continuidad de negocio del puerto nombra el proceso de puertas como crítico pero no dice quién autoriza la liberación manual de contenedores ni dónde se guardan los formularios en papel. El plan de recuperación del sistema de puertas tiene un objetivo de tiempo de recuperación documentado de cuatro horas que el negocio nunca aprobó. La junta pregunta por qué un sistema con un objetivo de cuatro horas estuvo caído un día completo.

:::

## La resiliencia es una cadena, no un documento

La planificación de resiliencia vincula cuatro artefactos, y cada uno depende del anterior.

1. El análisis de impacto en el negocio identifica los procesos críticos, el efecto de perderlos a lo largo del tiempo y los recursos necesarios para recuperarlos.
2. El plan de continuidad de negocio establece cómo la organización continúa esos procesos durante una interrupción.
3. El plan de recuperación de desastres y el plan de contingencia de sistemas establecen cómo se restauran la tecnología y los datos para respaldar el plan de continuidad.
4. El programa de ejercicios prueba los tres y registra las brechas.

Si falta cualquier eslabón, la cadena falla en un lugar predecible. Un plan de recuperación con un objetivo de cuatro horas y una dependencia no probada es un deseo. Un plan de continuidad que nombra un proceso manual sin asignarle personal es un documento. Un análisis de impacto en el negocio que nunca llega al equipo de tecnología produce objetivos para los que nadie diseña.

## El análisis de impacto en el negocio fija los objetivos

El glosario de ISACA describe el análisis de impacto en el negocio como una forma de juzgar cuán críticos y sensibles son los activos de información, calculando lo que significaría para la empresa perder el soporte de cualquier recurso. El resultado no es una lista de sistemas. Es un conjunto de objetivos basados en tiempo para los procesos de negocio.

| Proceso | Costo de la caída | Objetivo de tiempo de recuperación | Objetivo de punto de recuperación | Dependencia crítica |
|---|---|---|---|---|
| Liberación de contenedores en puerta | $40,000 por hora más cola de camiones | 4 horas | 15 minutos | Sistema de control de puertas, formularios manuales, personal capacitado |
| Reporte aduanero | Penalidad regulatoria por día | 8 horas | 4 horas | Interfaz con el servicio de aduanas |
| Facturación | Bajo por hora, alto por mes | 3 días | 1 día | Sistema de finanzas |

El objetivo de tiempo de recuperación responde cuánto tiempo puede estar indisponible el proceso. El objetivo de punto de recuperación responde cuánta pérdida de datos es tolerable. Ambos son decisiones de negocio, no ajustes técnicos. El equipo de tecnología puede cumplir un objetivo solo después de que el dueño del proceso haya elegido uno.

La tabla también expone una dependencia que el plan de puertas pasó por alto: personal capacitado. La alternativa manual existía en papel, pero las personas que la conocían estaban en una charla. Un mapa de dependencias que solo enumera sistemas omitirá personas, instalaciones y proveedores.

## Un ejemplo trabajado: elegir qué restaurar primero

Harborline tiene un generador y dos sistemas que compiten por él después de la tormenta. El equipo de recuperación debe decidir el orden de restauración. Use los datos de impacto en el negocio en lugar del orden de las solicitudes.

1. La liberación de contenedores en puerta tiene la mayor pérdida por hora y un objetivo de cuatro horas. Recibe energía primero, seguida del procedimiento de liberación manual mientras el sistema arranca.
2. El reporte aduanero tiene un plazo regulatorio más tarde en el día. Recibe la segunda prioridad y una alternativa de presentación manual.
3. La facturación espera hasta el siguiente día hábil, dentro de su objetivo de tres días.

El equipo escribe la decisión antes del evento, en el plan, para que la elección no la haga quien llame primero a las 2 a.m. La secuencia también muestra dónde un solo generador no basta: si los sistemas de puertas y de aduanas necesitan energía dentro de las mismas cuatro horas, el plan necesita una segunda fuente de energía o un orden documentado con una aceptación de riesgo.

## BCP y DRP: planes distintos, preguntas distintas

El glosario define un plan de continuidad de negocio como el documento en el que una empresa se basa para responder a la interrupción de sus procesos críticos de negocio. Depende del plan de contingencia para restaurar los sistemas críticos. Esa dependencia es la forma más limpia de separar los dos.

| Pregunta | Plan de continuidad de negocio | Plan de recuperación de desastres |
|---|---|---|
| Qué se protege | El proceso de negocio y su gente | El servicio de tecnología y sus datos |
| Contenido típico | Roles, alternativas manuales, comunicación, contactos de proveedores | Pasos de recuperación, copias de seguridad, orden de restauración, infraestructura |
| Dueño | Dueño del proceso | Dueño de tecnología |
| Prueba | Mesa redonda o simulación con personal del proceso | Prueba de restauración con personal técnico |
| Señal de falla | El personal no conoce la alternativa | Las copias no se restauran o se incumplen los objetivos |

Un plan que mezcla ambos se vuelve difícil de probar. Mantenga las decisiones de negocio en un lugar y los pasos técnicos en otro, con una referencia cruzada explícita entre el objetivo del proceso y la capacidad de recuperación.

## Practicar el plan es parte del plan

NIST SP 800-84 cubre cómo diseñar, desarrollar, ejecutar y evaluar eventos de prueba, capacitación y ejercicio, y su propósito incluye practicar los planes de TI. Un ejercicio no es una demostración. Es una forma controlada de encontrar brechas antes de que lo haga una interrupción real.

Tipos de ejercicio útiles, de menor a mayor interrupción:

- Una mesa redonda donde los participantes discuten un escenario y nombran decisiones.
- Un recorrido donde el equipo sigue el plan paso a paso sin tocar producción.
- Una simulación que ejecuta la recuperación en un entorno de prueba.
- Una conmutación por error completa que mueve servicios reales o representativos.

Después de cada ejercicio, registre tres cosas: qué supuso el escenario, qué ocurrió realmente y qué cambio al plan o a la capacidad se deriva. Asigne el cambio a un dueño con una fecha. Un ejercicio sin acción de seguimiento es capacitación, no prueba.

La tormenta de Harborline es una versión real de la brecha que habría encontrado una mesa redonda: la alternativa manual dependía de personal que no estaba disponible. Una mesa redonda de 90 minutos con los supervisores de puerta la habría expuesto por mucho menos que 14 horas de cierre.

## Extender el análisis más allá de la disponibilidad

NIST IR 8286D señala que el análisis de impacto en el negocio ha servido tradicionalmente para fijar requisitos de disponibilidad para la continuidad de negocio, y que también se puede ampliar para que la empresa comprenda los posibles efectos de cualquier tipo de pérdida en su misión. Esa extensión es útil para el trabajo de riesgo.

Pregunte qué haría la pérdida de confidencialidad o integridad al mismo proceso. Un error en el reporte aduanero puede no detener el puerto, pero una declaración falsa puede generar penalidades, auditorías y daño reputacional. Una filtración de datos de reservas de clientes puede no detener las operaciones, pero crea costos de notificación y reclamos contractuales.

La misma tabla de impacto puede llevar estas columnas. Agregue una columna para impacto de privacidad, una columna para impacto regulatorio y una columna para impacto reputacional. El dueño del proceso entonces ve que la disponibilidad es una dimensión, no todo el análisis.

:::predict El plan de recuperación de Harborline dice que el sistema de puertas se puede restaurar en cuatro horas. Las últimas tres pruebas de restauración tardaron nueve, once y siete horas. El equipo de tecnología dice que la cifra de cuatro horas es lo que especifica el proveedor. ¿Qué debe hacer el equipo de riesgo?

Tratar la cifra del proveedor como una suposición, no como evidencia. El plan debe usar el tiempo de restauración medido (nueve horas en promedio y once en la peor prueba), o el objetivo debe renegociarse con el dueño del proceso junto con un control compensatorio, como una alternativa manual más larga o un respaldo en espera. Registrar el objetivo de cuatro horas mientras la evidencia dice otra cosa oculta la brecha a la junta. Actualice el plan, declare la evidencia y asigne la corrección.

:::

:::exam-lens Mapear los roles del BIA, el plan de continuidad y el plan de recuperación

Tres documentos tienen trabajos distintos aquí: el análisis de impacto en el negocio, el plan de continuidad de negocio y el plan de recuperación de desastres, y cada uno debe conectarse con una prueba. Un escenario puede describir una interrupción, un objetivo de recuperación incumplido o un ejercicio sin seguimiento. La respuesta sigue la cadena: el dueño del proceso fija los objetivos mediante el análisis de impacto, el plan de continuidad cubre la alternativa de negocio, el plan de recuperación cubre la tecnología y los ejercicios producen acciones asignadas. Las confusiones comunes incluyen tratar el objetivo de tiempo de recuperación como una elección técnica, tratar un plan que nunca se ha practicado como evidencia de capacidad y suponer que un plan de continuidad cubre la restauración de datos. Si una opción describe un paso técnico de restauración como respuesta a una pregunta de continuidad de negocio, atiende al plan equivocado.

:::

## Volver a Harborline

La junta recibe una respuesta breve y un plan más largo. El proceso de puertas sigue siendo crítico, y el objetivo de cuatro horas de recuperación del negocio se mantiene porque el puerto puede aceptar cuatro horas con una alternativa manual, no porque el proveedor lo haya dicho. El procedimiento de liberación manual ahora nombra dos supervisores capacitados por turno y guarda los formularios en papel en un gabinete sellado en la puerta. El plan de recuperación técnico registra el tiempo de restauración medido de nueve horas en promedio y once horas en la peor prueba, y un proyecto financiado de controlador en espera busca cerrar la brecha hacia el objetivo de cuatro horas.

El próximo ejercicio es una mesa redonda en cuatro semanas, con los supervisores de puerta, el enlace de aduanas y el proveedor del generador. El puerto no eliminó la tormenta. Acortó el tiempo que pasará adivinando cuando llegue la próxima.
