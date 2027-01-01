---
id: crisc-l-1B2
exam: crisc
lang: es
title: "Líneas de defensa: quién es dueño del riesgo, quién lo cuestiona y quién lo audita"
summary: "Describe cómo las líneas de defensa dividen la propiedad, la supervisión y el aseguramiento independiente, y cómo detectar brechas y conflictos cuando los roles se difuminan en una organización real."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---
:::brief Northbank Payments no encuentra al responsable de un parche

Un parche crítico para la pasarela de pagos se publicó un viernes y seguía faltando en dos nodos de producción tres semanas después. El equipo de aplicaciones dice que el equipo de plataforma administra los servidores. El equipo de plataforma dice que el equipo de seguridad es dueño de la política de parches. El equipo de seguridad dice que auditoría interna identificó la brecha el año pasado. Auditoría interna dice que solo prueba si los controles funcionan. Se pide al director de riesgos informar al consejo después de un incidente evitado por poco con una red de tarjetas. Empieza dibujando las tres líneas de defensa y haciendo una pregunta a cada grupo: ¿de qué era responsable, qué comprobó y qué aseguró?

:::

## Tres líneas, tres trabajos distintos

El modelo de líneas de defensa separa tres clases de trabajo que se difuminan con facilidad: operar el negocio y sus controles, supervisar el riesgo en todo el negocio y dar aseguramiento independiente al órgano de gobierno. Las líneas no son un orden jerárquico. Son una división de responsabilidades, y la división importa porque cada línea responde a una pregunta distinta.

| Línea | Quién está allí | Pregunta que responde | Resultado principal | Qué no debe hacer |
|---|---|---|---|---|
| Primera línea | Responsables de procesos de negocio, operaciones, equipos de aplicaciones y plataforma | ¿Qué riesgo asumimos al operar este proceso y qué controles operamos? | Controles en operación dentro del proceso, evidencia, entradas de riesgo, incidentes | Externalizar la responsabilidad hacia riesgos o auditoría |
| Segunda línea | Gestión de riesgos, cumplimiento, política de seguridad, arquitectura | ¿El riesgo se identifica y se gestiona dentro del marco y el apetito? | Marcos, límites, informes agregados, cuestionamiento, orientación | Operar controles de primera línea y luego declararse independiente |
| Tercera línea | Auditoría interna | ¿El sistema de controles funciona como se diseñó y como se describe? | Aseguramiento independiente, hallazgos, opinión al consejo | Diseñar u operar los controles que audita |

El órgano de gobierno está por encima de las tres. Fija el apetito, nombra a los líderes de riesgos y auditoría, recibe aseguramiento y exige cuentas a la primera línea por los resultados. Un modelo que muestra al consejo como una cuarta línea de gestión pierde el sentido. El consejo es el dueño del sistema de gobernanza, no un participante en el trabajo diario de controles.

## Primera línea: el responsable del riesgo opera el proceso y es dueño de la exposición

La primera línea es donde la organización asume realmente el riesgo. Un oficial de préstamos aprueba crédito. Una unidad hospitalaria ingresa pacientes. Un equipo de aplicaciones despliega código. Cada una de esas actividades crea exposición, y las personas que operan la actividad están mejor situadas para gestionarla.

El glosario de ISACA define al responsable del riesgo como la persona en quien la organización ha invertido la autoridad y la responsabilidad de tomar decisiones basadas en el riesgo. El responsable del control es la persona a la que la empresa ha asignado la autoridad y la responsabilidad de tomar decisiones relacionadas con controles. En una primera línea bien gestionada suelen ser personas distintas, y la diferencia es útil. El responsable del riesgo decide si el proceso debe continuar con el nivel actual de exposición. El responsable del control se asegura de que el control que mantiene esa exposición dentro de los límites esté diseñado, operado y evidenciado.

La pasarela de pagos de Northbank muestra la distinción. El jefe de pagos es el responsable del riesgo del procesamiento de transacciones con tarjeta. El líder de plataforma es el responsable del control de aplicar parches a los servidores que ejecutan la pasarela. El líder de aplicaciones es el responsable del control de la compuerta de despliegue que debió bloquear la versión sin parches. Ninguno es un espectador. Si falta el parche, la primera línea tiene una falla de control y el responsable del riesgo tiene una exposición que decidir.

La responsabilidad de la primera línea no se puede delegar a una función de riesgos ni a un auditor. Un equipo de riesgos puede aportar un marco y un auditor puede probar el resultado, pero ninguno puede operar el proceso. Cuando un líder de negocio dice que el equipo de riesgos es dueño del riesgo, el modelo ya falló.

## Segunda línea: marcos, límites y cuestionamiento

La segunda línea aporta supervisión y cuestionamiento especializado. Construye el marco de riesgo, traduce el apetito en umbrales, define cómo se evalúa el riesgo, agrega resultados, monitorea indicadores y formula preguntas difíciles a la primera línea. Cumplimiento cumple un papel similar para las obligaciones legales y regulatorias. Las funciones de arquitectura de seguridad y política de seguridad suelen estar aquí también.

El profesional de CRISC suele trabajar en la segunda línea o junto a ella. Esa ubicación explica las tareas de apoyo del temario: ayudar a las partes interesadas a seleccionar umbrales de apetito y tolerancia, evaluar si el riesgo los supera, revisar resultados de evaluaciones de controles e informar a las partes interesadas. El trabajo es asesor y analítico. No transfiere la propiedad del riesgo.

NIST SP 800-39 describe un programa integrado y de toda la organización para gestionar el riesgo de seguridad de la información. Ese programa necesita roles y responsabilidades que lleguen a toda la organización. La segunda línea suele ser la parte que hace consistente el programa, pero consistencia no es lo mismo que control. Un equipo de segunda línea que empieza a aprobar cambios, operar revisiones de acceso o ejecutar el escáner de vulnerabilidades ha entrado en la primera línea. Puede seguir siendo útil, pero ya no puede dar supervisión independiente de ese trabajo.

La prueba práctica es sencilla. Si la segunda línea diseña u opera un control, debe decirlo y organizar la supervisión de ese control en otro lugar. La falla común es silenciosa: un equipo de riesgos construye un control, lo monitorea, informa sobre él y luego certifica su propia eficacia.

## Tercera línea: aseguramiento independiente

Auditoría interna es la tercera línea. Aporta aseguramiento independiente al consejo y al comité de auditoría de que la gestión de riesgos y los controles funcionan. Prueba el diseño y la operación, compara lo que la organización dice con lo que hace e informa hallazgos sin ser dueño de la respuesta.

La independencia tiene dos partes. El auditor no debe diseñar u operar el control que prueba, y debe informar a un nivel que no sea objeto de la auditoría. Por eso auditoría interna suele informar al comité de auditoría y no al director financiero ni al director de información. NIST SP 800-37 describe una función ejecutiva de riesgo y un oficial autorizador como parte de su marco, y establece responsabilidad y rendición de cuentas por los controles en toda la organización. Esos roles muestran el mismo principio: alguien debe poder cuestionar el sistema desde fuera del equipo que lo construyó.

El aseguramiento de la tercera línea no sustituye el monitoreo de la segunda línea. Una auditoría una vez al año no puede decir a un banco si su pasarela de pagos tiene los parches esta semana. La tercera línea da una opinión periódica e independiente. La segunda línea da supervisión continua. La primera línea da operación diaria. Las tres son necesarias y cada una produce evidencia distinta.

## Ejemplo trabajado: quién responde por el parche de la pasarela de pagos

El director de riesgos de Northbank reconstruye la falla con una tabla. La pregunta no es solo qué ocurrió, sino qué línea era responsable de qué parte de la respuesta.

| Paso | Línea | Persona o equipo | Evidencia esperada | Qué salió mal |
|---|---|---|---|---|
| Parche publicado y riesgo evaluado | Primera línea | Líder de plataforma como responsable del control | Calificación de riesgo del parche, ventana de mantenimiento, plan de reversión | El parche se calificó como rutinario y se encoló sin fecha límite |
| Parche aplicado a producción | Primera línea | Equipo de plataforma | Registro de cambio, registro de despliegue | Dos nodos quedaron excluidos del grupo de despliegue |
| Política y proceso de excepciones | Segunda línea | Política de seguridad y riesgos | Estándar de parches, registro de excepciones, informe de atrasados | El estándar permitía una ventana de 30 días sin escalamiento en el día 21 |
| Prueba independiente | Tercera línea | Auditoría interna | Prueba de muestra del cumplimiento de parches | La auditoría anterior muestreó otro sistema y omitió la pasarela |

La tabla cambia la conversación. A nadie se le pide aceptar culpa por una responsabilidad compartida vaga. Cada línea tiene una falla específica: la primera línea omitió dos nodos y calificó el parche como rutinario, el estándar de la segunda línea no tenía alerta temprana y la muestra de la tercera línea no cubría la pasarela de pagos. El consejo puede ahora pedir tres correcciones distintas, cada una a cargo del grupo correcto.

La responsable del riesgo, la jefa de pagos, sigue siendo dueña de la exposición residual. Decide si suspender los dos nodos, aceptar el riesgo por un período corto o exigir controles compensatorios como monitoreo reforzado. La segunda línea asesora sobre la decisión y la registra. Auditoría interna prueba después si la nueva comprobación de despliegue funciona. Ese es el modelo operando como se pretendía, después de los hechos.

## Dónde se rompe el modelo

Las organizaciones pequeñas rara vez tienen tres equipos completos. El modelo sigue aplicándose como un conjunto de funciones, pero combinar roles crea conflictos que necesitan gestión explícita. Un único gerente de riesgos que escribe políticas, opera controles de seguridad y los audita ha asumido las tres líneas. La organización puede no tener otra opción por su tamaño, pero debe documentar el conflicto y obtener revisión independiente para las áreas de mayor riesgo.

Los servicios externalizados complican la propiedad. Un proveedor de nube o un proveedor de servicios gestionados suele operar controles de primera línea en nombre del cliente. El cliente sigue siendo el responsable del riesgo, y el contrato debe aportar la evidencia y los derechos de auditoría necesarios para la supervisión de segunda línea y el aseguramiento de tercera línea. Decir que el proveedor es dueño del riesgo suele ser incorrecto, salvo que el contrato transfiera la exposición de una forma que la organización haya aceptado conscientemente.

Otra falla es tratar la segunda línea como un guardián que aprueba cada cambio. Cuando los equipos de riesgos se convierten en aprobadores, los equipos de negocio aprenden a rodearlos o a tratar la aprobación como una formalidad. El valor de la segunda línea está en los estándares, el cuestionamiento y la visibilidad agregada, no en convertirse en un cuello de botella sin autoridad sobre los resultados.

La última falla es auditar lo incorrecto. Una función de auditoría interna que revisa políticas sin probar transacciones da comodidad al consejo y poco aseguramiento. La tercera línea debe probar si los controles operan en la práctica, incluida la evidencia de la primera línea y la supervisión de la segunda. Si el consejo solo escucha sobre actualizaciones de políticas, el aseguramiento es débil.

:::predict El equipo de riesgos de segunda línea construye un nuevo proceso de revisión de accesos, ejecuta las revisiones cada trimestre e informa al consejo una tasa de finalización del 98 por ciento. ¿Qué debe cambiar?

El equipo de riesgos ha pasado a la primera línea para ese control. Debe transferir la operación de la revisión al responsable de negocio o de plataforma, conservar el estándar y la supervisión, y acordar una prueba independiente de la revisión por auditoría interna. De lo contrario, el consejo recibe un informe del mismo grupo que hizo el trabajo, sin una comprobación independiente de si las revisiones fueron significativas.

:::

:::exam-lens Distinguir las tres líneas por la pregunta que responden

Cada línea de defensa responde a una pregunta distinta: operar el proceso y ser dueño de la exposición, supervisar el riesgo y cuestionar al negocio, y aportar aseguramiento independiente al órgano de gobierno. Un escenario puede describir una falla de control en la que los equipos se señalan entre sí, o una organización que combinó roles de una forma que elimina la independencia. Su juicio debe colocar la responsabilidad en el responsable del riesgo, mantener a la segunda línea fuera de la operación de los controles que supervisa y proteger a la tercera línea de diseñar u operar lo que audita. Las confusiones comunes incluyen tratar las líneas como una escala de antigüedad, suponer que la función de riesgos es dueña de cada riesgo y aceptar un hallazgo de auditoría como prueba de que la primera línea corrigió el control.

:::

## De vuelta a la sesión informativa de Northbank

El director de riesgos lleva la tabla y una página de decisiones al consejo. La primera línea añadirá una compuerta de despliegue que bloquee versiones hacia nodos excluidos y calificará los parches con una fecha límite. La segunda línea revisará el estándar para escalar parches atrasados en el día 14 e informará mensualmente la lista de atrasados. Auditoría interna añadirá la pasarela de pagos a su próximo ciclo de muestreo.

El consejo ve ahora un modelo que funciona en lugar de una disputa. Cada grupo tiene una pregunta que responde y evidencia que produce. El incidente evitado por poco se convierte en un conjunto de asignaciones en vez de una búsqueda de culpables.
