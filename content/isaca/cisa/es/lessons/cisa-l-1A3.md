---
id: cisa-l-1A3
exam: cisa
lang: es
title: Planificar auditorías según riesgo y evidencia
summary: Una cooperativa de crédito tiene pocas horas de auditoría, un servicio nuevo para abrir cuentas en línea y una revisión
  atrasada de un sistema de informes heredado.
---
:::brief Caso operativo
Una cooperativa de crédito tiene pocas horas de auditoría, un servicio nuevo para abrir cuentas en línea y una revisión atrasada de un sistema heredado de informes. El líder debe decidir qué examinar primero y explicar por qué importa el trabajo seleccionado.
:::

## Por qué el riesgo define el plan de auditoría

Un plan de auditoría es una decisión razonada sobre dónde pueden aportar más información útil los recursos limitados de aseguramiento. Un calendario que repite el programa del año anterior puede omitir un servicio nuevo, un cambio importante o una amenaza emergente. La planificación basada en riesgo parte de los objetivos de la organización y de las formas en que la tecnología puede impedir que se cumplan. Luego considera evidencia disponible, entorno de control, resultados anteriores y costo de una demora.

El riesgo no se limita a una vulnerabilidad de seguridad. Incluye la posibilidad de que falle un proceso, la información sea inexacta, se omitan obligaciones o un servicio no atienda a sus usuarios. Un sistema puede ser técnicamente seguro y aun así producir informes financieros poco confiables. Un proceso bien controlado puede volverse de alto riesgo después de una fusión que cambia rutas de acceso y responsabilidades. La planificación debe considerar consecuencias para el negocio, no solo etiquetas tecnológicas.

Para la cooperativa, el servicio nuevo procesa datos de identidad y afecta el ingreso de clientes. El sistema heredado de informes también puede importar si los líderes usan sus totales para decisiones financieras o regulatorias. El responsable debe comparar exposición e incertidumbre de ambas áreas, sin poner automáticamente la tecnología nueva por encima de la antigua.

:::brief Elegir entre un servicio nuevo y un informe anterior
El servicio de cuentas comenzó a operar hace poco e incluye un componente de identidad administrado por un proveedor. La gerencia dice que pasó pruebas de lanzamiento, pero el equipo de auditoría no revisó el modelo de acceso del proveedor ni el proceso de excepciones por datos de identidad discordantes. El sistema de informes es antiguo, pero finanzas concilió sus resultados y no hubo cambios relevantes este año. Un plan basado en riesgo puede priorizar el servicio nuevo porque controles y dependencias importantes siguen sin verificarse. Aun así debe registrar por qué se difirió el sistema de informes y qué evento justificaría revisarlo antes.
:::

## Defina el universo de planificación

Antes de ordenar el trabajo, identifique sistemas, procesos, ubicaciones, proveedores e información que respaldan objetivos importantes. Las fuentes incluyen estrategia empresarial, inventario de sistemas, mapas de arquitectura, registro de riesgos, incidentes, cartera de proyectos, registro de proveedores, hallazgos previos, obligaciones y entrevistas con responsables. Ninguna fuente está completa. El inventario puede omitir hojas de cálculo mantenidas por el personal. El registro de riesgos puede ir atrasado después de una reorganización.

Defina el horizonte de planificación y reúna datos sobre cambios. Servicios nuevos, adquisiciones, migraciones a la nube, parches importantes, cambios de liderazgo, nuevas leyes e incidentes sin resolver pueden modificar prioridades. Confirme que las responsabilidades estén actualizadas. Si la propiedad de un sistema cambió, el contacto anterior puede no conocer sus controles ni aportar evidencia.

El universo debe incluir servicios tercerizados y herramientas informales cuando apoyen objetivos importantes o manejen información sensible. Una operación puede depender de un portal de proveedor, una cuenta de servicio o un conjunto local de datos. Pregunte dónde se crea, transforma y consume la información. Los límites organizativos de un contrato no siempre coinciden con la ruta real de datos o de acceso.

## Recopile evidencia antes de asignar prioridad

El análisis de riesgos puede seguir una metodología estructurada como la guía NIST SP 800-30. Esta ayuda a identificar fuentes de amenaza, eventos, vulnerabilidades, probabilidad e impacto para informar decisiones. El auditor no debe copiar una calificación sin comprender supuestos, alcance ni datos. La evaluación apoya la planificación, pero la gerencia conserva las decisiones de tratamiento y auditoría define el trabajo independiente que puede ofrecer evidencia.

Las fuentes de evidencia tienen fortalezas diferentes. Un registro reciente de incidente puede demostrar una falla. Un cambio de diseño puede revelar una debilidad nueva antes de que ocurra un incidente. La inquietud de un gerente puede señalar un área de indagación, pero debe corroborarse. Un resultado limpio de auditoría anterior es pertinente, pero no garantiza eficacia actual. Pregunte si cambió el sistema, la amenaza, la propiedad o los criterios desde el trabajo anterior.

El líder debe registrar por qué un área candidata tiene prioridad alta. Por ejemplo: el servicio es nuevo, el proveedor opera el componente de identidad, las diferencias de identidad de clientes pueden abrir cuentas incorrectas y nadie revisó de manera independiente el flujo de excepciones. Eso es más útil que anotar «riesgo alto» sin explicar la base. Permite que otra persona cuestione las suposiciones y que el plan se actualice cuando cambien los hechos.

## Priorice sin convertir el plan en una competencia de puntajes

Una lista ordenada ayuda a comparar propuestas, pero el puntaje no debe decidir automáticamente. Dos encargos pueden recibir la misma calificación, aunque uno atienda una obligación obligatoria y el otro una mejora discrecional. Un evento de baja probabilidad aún puede merecer atención si el impacto sería grave. Un servicio de alto impacto puede tener controles maduros y buen monitoreo; eso modifica el riesgo restante, pero no elimina la importancia de supervisarlo.

Considere al menos cuatro dimensiones:

| Dimensión | Pregunta de planificación | Ejemplo de evidencia |
| --- | --- | --- |
| Impacto en objetivos | ¿Qué servicio, decisión u obligación importante depende de esta área? | Mapas de servicio, informes financieros, análisis de impacto |
| Cambio y exposición | ¿Qué cambió y quién o qué puede acceder al sistema? | Registros de proyectos, rutas de acceso, dependencias de proveedor |
| Incertidumbre de control | ¿Cuánta evidencia hay de que los controles son adecuados y funcionan? | Hallazgos anteriores, monitoreo, excepciones, pruebas independientes |
| Tiempo y límites | ¿Cuándo puede realizarse el trabajo y qué encarece una demora? | Fechas de lanzamiento, renovaciones, períodos estacionales |

El director también debe considerar la cobertura total del plan. Revisar repetidamente los mismos sistemas accesibles puede dejar intactas áreas difíciles. Un plan equilibrado puede incluir revisión profunda de un servicio de alto riesgo, trabajo enfocado en un problema conocido y una muestra menor de áreas de prioridad más baja. El objetivo es justificar la cobertura, no asignar las mismas horas a cada sistema.

## Defina el alcance del encargo seleccionado

Cuando se elige un área, defina un alcance que responda a la inquietud de planificación. Para el servicio de cuentas, la pregunta no es simplemente «seguridad de banca en línea». Puede ser si están controladas las verificaciones de identidad, el acceso privilegiado del proveedor y el manejo de excepciones. Indique sistemas y proveedores, período, ubicaciones o segmentos de cliente excluidos y criterios aplicables.

Convierta la inquietud de riesgo en objetivos de auditoría. «Determinar si las diferencias de identidad se resuelven antes de activar la cuenta» se puede probar. Define una población, un punto de decisión y evidencia. «Asegurar que la incorporación sea segura» es demasiado amplio. No indica qué significa un resultado satisfactorio.

Planifique procedimientos para responder cada objetivo. Inspeccione configuración y registros de acceso. Siga una muestra desde la solicitud del cliente hasta la decisión de activar. Compare excepciones con evidencia de apoyo. Entreviste al operador sobre anulaciones y corrobore la explicación con registros de sistema o historial de flujo. Si el dueño no puede entregar una población confiable, planifique cómo comprobar integridad antes de muestrear.

Estime competencias, tiempo y acceso necesarios. Un componente administrado por proveedor puede requerir derechos contractuales o un informe de auditoría. Una integración de identidad compleja puede requerir un especialista técnico. Si no puede obtener la evidencia necesaria, registre pronto la limitación y considere procedimientos alternativos. No prometa aseguramiento que la evidencia disponible no puede sustentar.

## Actualice el plan cuando cambie el riesgo

El plan anual no queda congelado. Un incidente nuevo, adquisición urgente, migración importante o requisito regulatorio recién identificado puede justificar reordenar el trabajo aprobado. Puede hacer falta seguimiento si sigue abierto un hallazgo de alto riesgo. Los cambios deben documentarse para que la gobernanza entienda por qué se agregó, difirió o redujo trabajo.

Use desencadenadores de revisión. Si cambia el contrato del proveedor de identidad o ocurre un incidente serio de acceso, revise la auditoría de cuentas en línea. Si el sistema de informes se migra a otra plataforma, ya no vale la baja exposición al cambio anterior. Si el regulador modifica una obligación, confirme el efecto sobre criterios y período.

Registre las postergaciones con razón y responsable. «Se difirió por falta de capacidad» es incompleto. Indique el riesgo que acepta la organización, quién aprobó la postergación, qué monitoreo permanece y qué condición activará otra revisión. Auditoría presenta exposición y alternativas. No debe suponer en silencio que la gerencia aceptó el riesgo.

## Un registro práctico de planificación

Para cada encargo propuesto, conserve un registro breve del objetivo, inquietud de riesgo, fuentes de evidencia, base de calificación, cobertura previa, alcance, usuarios previstos, competencias, fechas, dependencias y límites. Vincule la propuesta con objetivos organizacionales. Esto hace que el plan pueda explicarse a líderes y siga siendo útil cuando cambien prioridades.

El plan aporta información a la gobernanza, pero no la reemplaza. Los líderes deciden los recursos disponibles y el nivel de riesgo que aceptan. El liderazgo de auditoría explica qué puede cubrir el plan y dónde quedan brechas. Si la junta aprueba un plan que omite un área importante, la brecha debe seguir visible. No se puede inferir que el plan está completo por su extensión ni por la cantidad de revisiones programadas.

## Lo que evalúa este objetivo

En un escenario, distinga prioridad basada en riesgo de recencia o conveniencia. Identifique el objetivo empresarial, el cambio material, la incertidumbre de control y la evidencia que sustenta la preocupación. Luego elija un alcance y procedimientos que respondan una pregunta precisa. Una buena planificación hace visibles supuestos, postergaciones y límites de evidencia. No confunde la aceptación de riesgo de gerencia con una conclusión de auditoría.

:::exam-lens Elija trabajo que reduzca incertidumbre importante
Prefiera un plan basado en evidencia actual e impacto organizacional. La prioridad más alta no siempre es la tecnología más nueva ni el sistema con la etiqueta más llamativa. Busque un objetivo material, una exposición plausible y un control donde el trabajo independiente pueda producir evidencia útil.
:::
