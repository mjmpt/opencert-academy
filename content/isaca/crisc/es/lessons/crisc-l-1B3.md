---
id: crisc-l-1B3
exam: crisc
lang: es
title: "Leer un perfil de riesgo: la imagen detrás del registro"
summary: "Explica cómo un perfil de riesgo empresarial resume la posición general de riesgo, cómo difiere de un registro de riesgos o de un mapa de calor y cómo construir y actualizar uno a partir de registros de nivel inferior."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---
:::brief El consejo de Harbor Retail pide una página

Harbor Retail opera 180 tiendas y un negocio en línea en crecimiento. El consejo pide al director de seguridad de la información el perfil de riesgo de la empresa antes de la sesión anual de planificación. Ella envía un mapa de calor con 212 entradas de riesgo trazadas por probabilidad e impacto. El presidente del consejo dice que el gráfico muestra dónde están los riesgos, pero no a qué está expuesta la empresa en conjunto. Quiere saber las concentraciones, la dirección del movimiento y si las principales exposiciones caben dentro del apetito que fijó el consejo. El equipo de riesgos tiene tres semanas para producir un perfil que el consejo pueda usar.

:::

## Un perfil es una vista en un momento dado, no un archivo

Un registro de riesgos recoge riesgos individuales: el evento, el responsable, la calificación, los controles y la respuesta. Un perfil de riesgo describe la posición general de riesgo de la empresa en un momento dado. Responde a una pregunta distinta. El registro pregunta qué podría ocurrir y quién es su responsable. El perfil pregunta cómo se ve la exposición combinada, dónde se concentra, cómo se mueve y si cabe dentro de los límites que la organización eligió.

El glosario de ISACA describe un perfil de riesgo de TI como una descripción del riesgo de TI general identificado al que está expuesta la empresa. La redacción es breve, pero la implicación es amplia: el perfil es una descripción, no una lista. Necesita un punto de vista y un período de comparación. Un perfil que se ve idéntico cada trimestre describe una organización muy estable o, más probablemente, no se está actualizando con información nueva.

NIST IR 8286C sitúa el perfil en un contexto de gobernanza. Describe cómo la información registrada en los registros de riesgo de ciberseguridad se puede integrar en una visión holística para que los riesgos de información y tecnología se consideren debidamente en la cartera de riesgos empresariales. Esa integración apoya un registro de riesgos empresariales y un perfil de riesgo empresarial, que a su vez apoyan el logro de los objetivos empresariales. El orden importa: los registros alimentan el registro empresarial, y el registro y el perfil empresariales informan las decisiones en la cúpula.

## Las partes de un perfil

Un perfil útil tiene varios componentes. No toda organización necesita todos con la misma profundidad, pero omitir uno suele crear un punto ciego. La tabla siguiente muestra los componentes que usa el equipo de Harbor.

| Componente | Pregunta que responde | Ejemplo de Harbor |
|---|---|---|
| Exposición de objetivos | ¿Qué objetivos cargan más riesgo? | Crecimiento de ingresos en línea y exactitud de existencias en tiendas |
| Principales exposiciones | ¿Cuáles son los mayores riesgos individuales después de controles? | Interrupción de la plataforma de pagos, falla del sistema de almacén, interrupción de logística de terceros |
| Concentraciones | ¿Dónde comparten varios riesgos una misma dependencia? | Nueve entradas altas dependen del mismo sistema de gestión de almacenes |
| Dirección del movimiento | ¿La posición mejora o empeora? | Las entradas de calificación alta subieron de siete a nueve en dos trimestres |
| Posición frente al apetito | ¿Las exposiciones están dentro de los umbrales que fijó el consejo? | El riesgo de disponibilidad de la plataforma de pedidos está por encima de la tolerancia |
| Confianza en los controles | ¿Cuánto aseguramiento respalda las calificaciones? | Dos de las nueve entradas altas no tienen prueba reciente de controles |
| Supuestos y brechas | ¿Qué no sabe el perfil? | Las tiendas adquiridas todavía usan un sistema de inventario separado |

El perfil también debe decir qué cambió desde la última versión. Un consejo no necesita una narrativa nueva cada trimestre, pero sí necesita saber qué entradas se movieron, qué supuestos se reemplazaron y qué decisiones están pendientes. Ese registro de cambios suele ser más valioso que las calificaciones absolutas.

## Ejemplo trabajado: construir el perfil de Harbor a partir de tres registros

Harbor tiene tres registros: uno de operaciones de tiendas, uno de comercio digital y uno de funciones corporativas. El equipo de riesgos los consolida en un único registro de riesgos empresariales, elimina duplicados y busca dependencias compartidas. La tabla muestra lo que encuentra.

| Registro | Entradas | Calificación alta | Dependencia compartida |
|---|---|---|---|
| Operaciones de tiendas | 96 | 4 | Sistema de gestión de almacenes, red de tiendas |
| Comercio digital | 71 | 4 | Sistema de gestión de almacenes, plataforma de pagos, región de nube |
| Funciones corporativas | 45 | 1 | Proveedor de identidad, proveedor de nómina |
| Combinado tras deduplicación | 198 | 9 | El sistema de almacén aparece en 5 entradas altas; la plataforma de pagos en 3 |

El recuento del registro baja de 212 a 198 porque 14 entradas describían el mismo evento con palabras distintas. Esa limpieza importa, pero el hallazgo más importante es la concentración. Cinco de las nueve entradas de calificación alta dependen de un sistema de gestión de almacenes y tres dependen de una plataforma de pagos. Ninguno de los dos hechos es visible en un solo registro, y ninguno es visible en un mapa de calor que traza cada entrada por separado.

El equipo escribe la declaración del perfil en términos sencillos. La posición general de riesgo de Harbor está dominada por dos dependencias de plataforma. El sistema de almacén apoya el reabastecimiento de tiendas y el cumplimiento de pedidos en línea, así que una interrupción afectaría ambos objetivos a la vez. La plataforma de pagos afecta los ingresos en línea y la confianza del cliente. El perfil también señala que las entradas de calificación alta aumentaron en dos durante dos trimestres, impulsadas por un nuevo compromiso de cumplimiento, y que dos entradas altas carecen de pruebas recientes de controles.

La declaración de apetito del consejo dice que la empresa no aceptará una interrupción de servicio que detenga los pedidos en línea más de un día hábil. El perfil muestra que el plan de recuperación actual para el sistema de almacén nunca se ha probado con esa duración. Esa es una comparación directa entre el perfil y el apetito. Da al consejo una decisión: financiar una prueba, aceptar la brecha con un plan con fecha o cambiar el compromiso. Un mapa de calor por sí solo no habría hecho la comparación.

## Perfil, registro, mapa de calor: tres herramientas distintas

Las personas usan las palabras como si fueran intercambiables. No lo son, y confundirlas lleva al artefacto equivocado para la audiencia.

| Artefacto | Qué contiene | Mejor uso | Limitación |
|---|---|---|---|
| Registro de riesgos | Entradas detalladas: evento, responsable, causa, controles, calificación, respuesta | Seguimiento del trabajo y la rendición de cuentas | Demasiado detallado para un consejo; sin visión agregada |
| Mapa de calor | Cada riesgo trazado en ejes de probabilidad e impacto | Discusión visual de calificaciones individuales | Oculta concentraciones, tendencias y dependencias |
| Perfil de riesgo | Posición agregada, concentraciones, movimiento, comparación con el apetito, brechas | Supervisión del consejo, priorización, planificación | Depende de la calidad del registro y de escalas consistentes |

Un mapa de calor puede ser un componente de un perfil. No puede ser el perfil. El perfil necesita explicar qué tienen en común los puntos y qué está haciendo la organización al respecto.

## Mantener actualizado el perfil

Un perfil tiene vida útil. Debe actualizarse en un ciclo regular y también cuando cambia algo material. El equipo de Harbor enumera los disparadores que exigen una actualización fuera de ciclo: un cambio en un objetivo estratégico, una adquisición o desinversión, una nueva plataforma o acuerdo de externalización, un incidente material, un cambio de apetito y una nueva regulación o contrato con obligaciones de seguridad.

NIST IR 8286A explica que documentar la probabilidad y el impacto mediante registros de riesgo de ciberseguridad integrados en un perfil de riesgo empresarial ayuda a priorizar y comunicar después la respuesta y el monitoreo. Ese vínculo es práctico. Si el perfil se construye con registros que nunca se validan, las prioridades que produce son conjeturas con un diseño pulido. El equipo debe comprobar que las calificaciones usan las escalas vigentes, que los responsables siguen en sus roles y que los controles citados como mitigantes tienen evidencia detrás.

La consistencia de las escalas es un problema común. Un registro califica la probabilidad en una escala de cinco puntos, otro usa rangos de frecuencia y un tercero usa la puntuación de un proveedor. Agregarlos sin normalización produce un perfil que parece preciso y significa poco. El equipo de Harbor asigna cada fuente a una definición común de cinco puntos antes de la consolidación y registra la asignación para que un revisor pueda seguir la lógica.

Otro problema son las entradas obsoletas. Un riesgo que se cerró en un registro puede seguir contado en el perfil porque la actualización nunca llegó a la copia empresarial. El dueño del perfil debe reconciliar el registro empresarial con los registros de origen en cada ciclo y explicar cualquier entrada que se eliminó o se rebajó.

## Qué permite el perfil

El perfil no se produce por sí mismo. Apoya varias decisiones. El consejo lo usa para confirmar o revisar el apetito y para preguntar si la organización asume el nivel correcto de riesgo para su estrategia. El comité de riesgos lo usa para priorizar el tratamiento y cuestionar a los responsables cuyas exposiciones están por encima de la tolerancia. Auditoría interna lo usa para planificar el trabajo de aseguramiento en las áreas de mayor exposición y evidencia más débil. Finanzas y los equipos de proyectos lo usan para probar si una nueva inversión añade una concentración o reduce una.

En Harbor, el perfil lleva a tres decisiones en una reunión. El consejo aprueba financiamiento para una prueba de conmutación por error del almacén, pide a la gerencia incorporar a un segundo proveedor de logística a la revisión de primer nivel y solicita un plan de pruebas de controles para las dos entradas altas sin aseguramiento reciente. Cada decisión se rastrea hasta una línea del perfil. Esa trazabilidad es la marca de un perfil útil: termina en una elección, no en un gráfico.

:::warning Un perfil que solo repite el registro

Si el perfil enumera cada riesgo del registro en el mismo orden, es un informe, no un perfil. Un perfil debe reducir la información a los pocos patrones sobre los que una audiencia senior puede actuar: concentraciones, movimiento, incumplimientos del apetito y brechas de evidencia. Mantenga el registro completo como apéndice o enlace. Si el consejo no puede encontrar las tres decisiones que el perfil apoya, reescriba el resumen antes de la reunión.

:::

:::exam-lens Construir un perfil de riesgo que apoye la supervisión del consejo

Un perfil de riesgo no es un registro de riesgos ni un mapa de calor, y este objetivo se centra en cómo se construye un perfil a partir de información de riesgo de nivel inferior y cómo se usa para la supervisión. Un escenario puede mostrar un consejo que recibe un gráfico o una lista y sigue sin poder decir a qué está expuesta la organización, o una empresa que no tiene visión de las concentraciones entre unidades de negocio. El trabajo es agregar registros, identificar dependencias compartidas, comparar la posición con el apetito e indicar la dirección del movimiento. Las confusiones comunes incluyen tratar el perfil como un documento único, suponer que un mapa de calor es el perfil y sumar puntuaciones ordinales de escalas distintas como si fueran cantidades.

:::

## De vuelta al consejo de Harbor

El director de seguridad de la información regresa con un perfil de dos páginas. La página uno muestra las dos concentraciones de plataforma, el movimiento en las entradas de calificación alta y la comparación con la tolerancia de disponibilidad del consejo. La página dos enumera las brechas de evidencia y las tres decisiones solicitadas. El mapa de calor sigue adjunto, ahora como detalle de apoyo y no como mensaje principal.

La pregunta del presidente tiene respuesta. El perfil de Harbor no es una lista de 212 elementos. Es la descripción de una empresa cuya exposición se concentra en dos plataformas, cuyo recuento de calificación alta está subiendo y cuya capacidad de recuperación probada queda por debajo del compromiso que el consejo ha asumido. El consejo puede ahora decidir si cambiar el compromiso, financiar la capacidad o aceptar la brecha con un plan con fecha.
