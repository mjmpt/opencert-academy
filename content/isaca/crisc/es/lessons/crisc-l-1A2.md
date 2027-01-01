---
id: crisc-l-1A2
exam: crisc
lang: es
title: "Quién decide, quién es dueño y quién prueba: los roles en riesgo y control"
summary: "Separa los derechos de decisión de los dueños del riesgo, los dueños del control, los operadores, los evaluadores y los roles senior de riesgo, y muestra cómo asignar y validar la responsabilidad cuando los equipos comparten trabajo."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La brecha de propiedad de las copias de seguridad en Meridian Health

Un grupo hospitalario regional, Meridian Health, consolida sus operaciones de TI en una unidad de servicios compartidos. El catálogo de servicios dice que el equipo de servicios compartidos ejecuta las copias de seguridad del sistema de registros de pacientes. El equipo de aplicaciones dice que es dueño del calendario de recuperación porque solo él sabe qué archivos son críticos. Después de una prueba de restauración fallida en una ventana de cambio, un hallazgo de auditoría pregunta quién es responsable del control de copias de seguridad. Dos directores se señalan entre sí, y el hallazgo sigue abierto porque nadie puede firmar la remediación. El director de riesgo pide un mapa de derechos de decisión antes del próximo comité de auditoría.

:::

## La estructura sigue a los derechos de decisión, no al organigrama

Un organigrama muestra líneas de reporte. No muestra quién puede aceptar un riesgo, quién debe implementar un control ni quién puede cerrar un hallazgo. Esos son derechos de decisión, y son de lo que depende el programa de riesgo.

Cuando los derechos de decisión no están claros, el trabajo igual se hace, pero la responsabilidad se atribuye después de los hechos. La copia de seguridad se ejecuta porque alguien la programa. La restauración falla porque nadie la probó. El hallazgo sigue abierto porque la persona con conocimiento no tiene autoridad para cambiar el calendario y la persona con autoridad no tiene tiempo para aprender el sistema.

La solución no es otra reunión. Es una asignación breve y escrita para cada riesgo y cada control: un nombre con autoridad para decidir, un nombre con el deber de operar y una ruta de escalamiento cuando la decisión está fuera de su autoridad.

## Cuatro roles que es fácil confundir

La mayor parte de la confusión viene de usar cuatro palabras como si significaran lo mismo. No lo significan.

| Rol | Decisión de la que es dueño | Qué produce | Confusión típica |
|---|---|---|---|
| Dueño del riesgo | Si se acepta, trata o escala un riesgo | Una decisión de riesgo y cualquier plan de tratamiento | Se confunde con la persona que siente el impacto |
| Dueño del control | Cómo se diseña, opera y mantiene el control | Una descripción del control y evidencia de su operación | Se confunde con la persona que realiza la tarea a diario |
| Operador del control | Ejecutar el paso del control según el diseño | Registros, bitácoras, aprobaciones | Se le pide certificar la eficacia |
| Evaluador o auditor | Si el control está diseñado y opera con eficacia | Un resultado de evaluación y un hallazgo | Se le pide diseñar la corrección |

Un dueño del riesgo tiene la autoridad y la responsabilidad de las decisiones basadas en riesgo y, en el glosario de ISACA, también asume la pérdida si ocurre el escenario. Un dueño del control tiene autoridad y responsabilidad sobre las decisiones de control y responde por asegurar que el control se implemente y opere con eficacia. Son responsabilidades distintas, y una misma persona puede tener ambas en un sistema pequeño, siempre que la evaluación de ese control sea independiente.

## Un ejemplo trabajado: un control de copias de seguridad fallido en Meridian

El hallazgo de auditoría de Meridian ofrece una forma concreta de ver los roles. Recorra la secuencia.

1. El evaluador prueba una restauración de la noche anterior y encuentra que la copia de seguridad de la base de datos está incompleta. El hallazgo indica que el control no operó según el diseño.
2. El dueño del control, el líder de copias de seguridad de servicios compartidos, decide cómo reparar el calendario y agrega un paso de verificación después de cada trabajo.
3. El operador del control, un ingeniero de plataforma, ejecuta el trabajo reparado y conserva los registros de salida.
4. El dueño del riesgo, el director responsable del servicio de registros de pacientes, decide si la exposición durante la brecha es aceptable, solicita un control compensatorio si no lo es y acepta el riesgo residual por escrito.
5. El evaluador vuelve a probar el control y cierra el hallazgo solo cuando la evidencia muestra que la reparación se sostiene.

Observe que el evaluador no diseña la reparación y el operador no cierra el hallazgo. Si la misma persona hiciera los cinco pasos, el hallazgo podría cerrarse más rápido, pero la evidencia sería más débil y la próxima auditoría haría la misma pregunta.

## La función ejecutiva de riesgo y el funcionario autorizador

NIST SP 800-37 describe un proceso disciplinado, estructurado y flexible para gestionar el riesgo de seguridad y privacidad. Dos roles de ese marco son vocabulario útil incluso en organizaciones que no siguen el marco.

La función ejecutiva de riesgo mira todo el portafolio. Ayuda a fijar la tolerancia al riesgo, resuelve conflictos entre dueños de sistemas y da a los líderes senior una visión coherente. No aprueba cada sistema; hace visible la imagen agregada.

El funcionario autorizador acepta el riesgo de operar un sistema en nombre de la organización. En un contexto federal es una decisión formal de autorización. En un entorno comercial, el equivalente es el ejecutivo que firma la aprobación de inicio de operaciones y es dueño de la declaración de riesgo residual.

Cuando a un programa le falta cualquiera de las dos funciones, se repiten dos fallas. Los equipos de sistemas toman decisiones locales de riesgo que suman una exposición de portafolio inaceptable, y nadie puede decir quién aceptó el riesgo de un sistema que ya está en producción.

## Asignar y validar la propiedad

La tarea de apoyo de CRISC es establecer la responsabilidad asignando y validando niveles adecuados de propiedad de riesgo y control. Ambos verbos importan. Asignar es un acto de gestión. Validar es la comprobación de que la asignación es real.

Un registro práctico de asignación tiene seis campos: el riesgo o control, el dueño, la autoridad que tiene el dueño (presupuesto, calendario o excepción de política), la evidencia que el dueño verá, la ruta de escalamiento y la fecha de revisión. Si el dueño no puede nombrar el presupuesto o la ruta de excepción, la asignación es una etiqueta, no una autoridad.

La validación es una conversación, no una firma. Pida al dueño que explique el riesgo con sus propias palabras y que describa qué haría si la probabilidad se duplicara. Un dueño que no puede responder recibió un formulario, no una decisión.

## Lo que un RACI no corrige

Una matriz de responsabilidades es un artefacto útil, pero no resuelve problemas estructurales por sí sola.

- Un comité como dueño del riesgo diluye la responsabilidad. Los comités pueden asesorar; un solo nombre debería seguir decidiendo.
- Un dueño sin autoridad sobre presupuesto o calendario escalará todo o aceptará todo en silencio.
- Un servicio compartido que opera un control para otra unidad de negocio necesita un nivel de servicio escrito y una pista de evidencia, o la unidad de negocio no puede confiar en él.
- Un evaluador que reporta al dueño del control tiene un conflicto de interés que debilita el hallazgo.

Verifique estos cuatro puntos cada vez que una reorganización cambia quién hace el trabajo. La mayoría de las brechas de propiedad aparecen en las costuras entre equipos, no dentro de ellos.

:::warning Compartido no significa con dueño

Cuando la descripción de un control enumera dos departamentos como responsables conjuntos, el resultado práctico es que cada uno espera al otro. Escriba un solo nombre responsable en el registro y deje que el segundo departamento aparezca como colaborador u operador. Si el trabajo realmente se divide, divida el control en dos controles con dueños separados y evidencia separada.

:::

:::exam-lens Asignar las funciones de riesgo y control al rol correcto

Cuatro roles están en el centro de este objetivo: la persona que decide sobre el riesgo, la persona que decide sobre el control, la persona que ejecuta el control y la persona que lo evalúa. Un escenario puede darle un hallazgo, una reorganización o un escalamiento y preguntar qué debe ocurrir después. La decisión suele girar en torno a la autoridad y la evidencia: el dueño del riesgo acepta el riesgo, el dueño del control diseña y mantiene el control, el operador produce registros y el evaluador prueba. Las confusiones comunes incluyen dar al auditor responsabilidad sobre la corrección, permitir que un comité directivo retenga la responsabilidad que pertenece a un solo dueño y suponer que un dueño que conoce el sistema también tiene autoridad para cambiarlo. Si una opción describe la tarea correcta para el rol equivocado, no es la mejor respuesta.

:::

## Volver al hallazgo de Meridian

El director de riesgo obtiene un mapa de una página antes del comité de auditoría. El director de registros de pacientes es el dueño del riesgo de la exposición. El líder de copias de seguridad de servicios compartidos es el dueño del control de copia y restauración, con un nivel de servicio documentado para el equipo de aplicaciones. El ingeniero de plataforma se nombra como operador, y el equipo de auditoría interna conserva el rol de evaluador.

El hallazgo se cierra dos semanas después con una nueva prueba, no con una promesa. El mapa también resuelve una pregunta más pequeña que había estado abierta durante un año: quién paga por una segunda copia de seguridad. El dueño del riesgo la paga, porque el dueño del control presentó el costo frente a la exposición. La estructura no eliminó el desacuerdo, pero le dio al desacuerdo un lugar donde terminar.
