---
id: crisc-l-4A6
exam: crisc
lang: es
title: "Gestión de portafolio y proyectos: financiar el trabajo de riesgo en el lugar correcto"
summary: "Muestra cómo las decisiones de portafolio, programa y proyecto determinan qué riesgos reciben financiamiento, y cómo mantener intactos la propiedad del riesgo y la evidencia de control en la entrega en cascada y ágil."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La lista de proyectos de una empresa de servicios públicos no tiene columna de riesgo

Una empresa regional de servicios públicos planea 34 proyectos para el próximo año, clasificados por valor del caso de negocio y costo. Dos proyectos reemplazarían dispositivos de red al final de su vida útil y agregarían autenticación multifactor a la sala de control, pero ninguno se ubica entre los diez primeros porque muestran evitación de costos en lugar de ingresos nuevos. Una aplicación móvil para clientes ocupa el segundo lugar y depende de una plataforma de identidad que el equipo de seguridad dice que está atrasada en su reemplazo. El director de riesgos pregunta dónde está el trabajo de reducción de riesgo en la lista y quién decide si no recibe financiamiento. La oficina de portafolio no tiene una columna de riesgo ni un responsable de la dependencia.

:::

## Portafolio, programa, proyecto: tres niveles de decisión

Las palabras no son sinónimos. Un proyecto es un esfuerzo temporal con un resultado, un cronograma y un presupuesto definidos. Un programa es un grupo de proyectos relacionados que se gestionan juntos para lograr un resultado de negocio. Un portafolio es la colección de inversiones y trabajo que la organización elige gestionar como un conjunto, y el glosario de ISACA describe un portafolio como una agrupación de objetos de interés gestionados y monitoreados para optimizar el valor de negocio.

El riesgo se gestiona de manera distinta en cada nivel. Un proyecto gestiona el riesgo de entrega: alcance, cronograma, costo y si la solución cumple sus requisitos. Un programa gestiona el riesgo de dependencias y beneficios entre proyectos. Un portafolio gestiona el riesgo de concentración y asignación, incluido si el trabajo de riesgo obligatorio recibe financiamiento.

A nivel de proyecto, pregunte si el registro de riesgos es real y si las acciones de tratamiento tienen responsables. A nivel de programa, pregunte si las dependencias compartidas son visibles. A nivel de portafolio, pregunte si el perfil de riesgo del conjunto de inversiones coincide con el apetito.

## El portafolio es donde el trabajo de riesgo compite por dinero

El tratamiento del riesgo no es gratuito. Un proyecto de control, un programa de automatización de parches, una limpieza de datos y un reemplazo de proveedor compiten con proyectos de ingresos por el mismo capital y los mismos equipos de entrega. Si el trabajo de riesgo no está en el portafolio, se financia con el presupuesto operativo de alguien hasta que ese presupuesto se agota, o no se financia en absoluto.

Una vista práctica del portafolio agrega tres columnas: el riesgo abordado, el responsable del riesgo y la consecuencia de no financiar. La última cambia la conversación. "Este proyecto reduce el riesgo" es fácil de aplazar. "Si se aplaza, la sala de control mantiene acceso de un solo factor y el responsable del riesgo acepta esa exposición por escrito" es una decisión.

| Proyecto | Caso de negocio | Riesgo abordado | Responsable del riesgo | Si se aplaza |
|---|---|---|---|---|
| Aplicación móvil para clientes | Crecimiento de ingresos | Depende de una plataforma de identidad envejecida | Director digital | El lanzamiento se retrasa o hereda el riesgo de la plataforma |
| Reemplazo de dispositivos de red | Evitación de costos | Dispositivos al final de su vida útil sin soporte del proveedor | Gerente de infraestructura | El riesgo de falla crece cada trimestre |
| Autenticación multifactor para la sala de control | Cumplimiento y seguridad | Acceso de un solo factor a tecnología operativa | Director de operaciones | Exposición aceptada por operaciones |
| Limpieza de retención de datos | Evitación de costos | Los registros antiguos amplían el alcance de una brecha | Oficial de protección de datos | El costo de brecha y el alcance de divulgación siguen altos |

La clasificación cambia cuando la dependencia y el responsable del riesgo son visibles. La aplicación móvil no puede aprobarse sin una decisión sobre la plataforma de identidad. El proyecto de acceso a la sala de control sube porque el responsable del riesgo está dispuesto a declarar la exposición por escrito. La gestión de portafolio hace explícitas esas compensaciones.

## Gestión de proyectos: el registro de riesgos tiene que usarse

Un registro de riesgos de proyecto que se crea para el acta constitutiva y nunca se revisa es un documento, no un control. Un proceso de riesgo de proyecto que funciona tiene entradas con una causa, un evento, un efecto, un responsable, una respuesta y una fecha. Se revisa con una cadencia que coincide con el ritmo del proyecto. En un proyecto en cascada, puede ser una reunión semanal. En un proyecto ágil, puede ser un punto fijo en la planificación y la revisión.

Dos fallas son comunes. El registro solo enumera amenazas al cronograma y al presupuesto, no amenazas al entorno de control. Un proyecto puede entregar a tiempo y dejar una plataforma sin parches o un control sin probar. O el responsable del riesgo no tiene autoridad para financiar la respuesta, lo que convierte la entrada en una observación en lugar de un responsable.

NIST SP 800-53 Revisión 5 proporciona un catálogo de controles de seguridad y privacidad para sistemas de información y organizaciones y señala que los controles son flexibles y personalizables. Los proyectos seleccionan y adaptan controles, y el proceso de riesgo debe registrar por qué y quién aceptó el riesgo residual.

## Agile cambia la cadencia, no la responsabilidad

Agile es un enfoque de entrega en el que el trabajo se divide en fases cortas, el cliente participa de cerca y los planes se reevalúan con frecuencia. El glosario de ISACA incluye agile with scrum, un marco en el que equipos pequeños dividen el trabajo en sprints con tiempo limitado y rastrean el progreso.

No elimina la necesidad de un responsable del riesgo, un requisito de control o evidencia. El profesional de riesgo se adapta de cuatro maneras:

1. Poner criterios de aceptación de seguridad y control en la definición de terminado para que una historia no esté completa sin ellos.
2. Mantener los elementos de riesgo en el mismo backlog que el trabajo de entrega, con un responsable y una fecha de revisión, para que el trabajo de riesgo sea visible y priorizado.
3. Usar las revisiones y retrospectivas de sprint como evidencia de operación del control, no solo como demostraciones de funciones.
4. Confirmar que el propietario del producto tiene autoridad para aceptar el riesgo residual, o dirigir esa aceptación al responsable adecuado.

El modo de falla es el trabajo de riesgo invisible: una tarea de seguridad en un rastreador separado, un control que se supone cubierto por una canalización, o una aceptación hecha por un equipo que no es dueño del riesgo.

## Portafolio de inversiones y riesgo de concentración

El glosario describe un portafolio de inversiones como la colección de inversiones que se consideran o realizan. A nivel empresarial, la concentración es un riesgo en sí mismo. Un portafolio que depende de un proveedor de nube, una plataforma de integración o un proveedor conlleva riesgo correlacionado. Un portafolio que financia solo ingresos nuevos y ningún trabajo de resiliencia conlleva riesgo diferido.

La oficina de portafolio y la función de riesgo deben compartir una vista: qué inversiones dependen de qué activos, qué activos tienen brechas y qué perdería la organización si fallara una dependencia compartida. Eso es agregación de riesgo aplicada a la lista de proyectos. Responde una pregunta de la junta: si aprobamos este plan, ¿qué riesgo estamos concentrando?

## Ejemplo trabajado: la decisión de financiamiento de la empresa de servicios públicos

El comité de portafolio de la empresa se reúne con las columnas de riesgo en su lugar. La aplicación móvil depende de la plataforma de identidad, así que el comité divide la decisión: aprobar la aplicación y financiar el reemplazo de la plataforma de identidad como requisito previo. El reemplazo de dispositivos de red pasa al plan porque la fecha de fin de vida útil crea una restricción estricta. El proyecto de autenticación de la sala de control se aprueba con un responsable de operaciones que acepta el riesgo residual hasta su finalización. La limpieza de datos se integra al proyecto de plataforma para que la migración no copie registros antiguos.

El comité establece una regla para el siguiente ciclo: cada proyecto por encima de un umbral de costo debe nombrar el riesgo que aborda o el riesgo que crea, y cada dependencia de un activo con una brecha conocida debe tener un responsable.

:::predict Un equipo de proyecto informa que su registro de riesgos tiene 40 riesgos abiertos, todos clasificados como medios, y ninguno tiene un responsable de respuesta. El proyecto está en cronograma. ¿Se está gestionando el riesgo del proyecto?

No. Un registro de riesgos sin responsables y sin respuestas es una lista, no un proceso de gestión. Las clasificaciones también aportan poca información si cada entrada es media. El profesional debe probar una muestra de entradas en busca de una causa, un efecto, un responsable con autoridad y una respuesta con fecha, y luego preguntar qué riesgos ha aceptado el patrocinador del proyecto. El desempeño del cronograma no muestra si el proyecto está creando una brecha de control o dejando una dependencia sin resolver.

:::

:::exam-lens Conectar las decisiones de portafolio y proyecto con el riesgo

La gestión de portafolio y proyectos se conecta con las decisiones de riesgo mediante el financiamiento, la propiedad y la aceptación. Compruebe que puede separar un riesgo de proyecto de un riesgo de concentración del portafolio, un programa de un portafolio, la aceptación del propietario del producto de la aceptación del responsable del riesgo, y la cadencia ágil de la responsabilidad ágil. Un escenario puede describir trabajo de riesgo sin financiamiento, un registro de proyecto sin responsables o una dependencia que solo aparece al ver dos proyectos juntos. La decisión suele ser hacer visible el riesgo en el nivel donde están el dinero y la autoridad, asignar el responsable correcto y registrar la aceptación. Las confusiones comunes incluyen tratar el portafolio como una lista de proyectos más grande, tratar a un equipo ágil como exento de evidencia de control y tratar una clasificación media como sustituto de una respuesta.

:::

## De vuelta a la lista de proyectos de la empresa de servicios públicos

La siguiente revisión de portafolio muestra 34 proyectos, tres de ellos recién etiquetados como tratamiento de riesgo, y una dependencia marcada antes de la aprobación. El director de riesgos puede señalar el proyecto de la sala de control en el plan y al director de operaciones que es dueño de la exposición restante. La aplicación móvil avanza con un requisito previo financiado en lugar de una brecha heredada.

La gestión de portafolio y proyectos no hace desaparecer el riesgo. Decide qué riesgos reciben dinero, cuáles se aceptan y cuáles se ocultan en una dependencia. El trabajo del profesional es hacer visibles esas elecciones antes de que empiece el año, no después de la primera interrupción.
