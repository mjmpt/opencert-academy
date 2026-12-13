---
id: itil-l-6.2
exam: itil5f
lang: es
title: Gobernanza de la IA y capacidad
summary: Explique la gobernanza de la IA y utilice la evaluación de capacidades para
  ampliar su uso de forma responsable dentro del sistema de valor.
---

## Escenario

Un banco permite que las unidades de negocio adopten asistentes de IA con rapidez. En un trimestre, una unidad redacta cartas a clientes sin revisión, otra introduce datos de contratos en una herramienta no aprobada y una tercera comunica un ahorro de tiempo excelente que nadie puede auditar. El director de riesgos no prohíbe la IA. En su lugar, el banco establece una gobernanza de la IA: casos de uso aprobados, reglas sobre datos, responsabilidad humana, niveles de riesgo y pruebas de capacidad por unidad. El uso de la IA continúa, pero ahora cada unidad debe demostrar que tiene capacidad para ejecutar su caso de uso de forma segura antes de ampliar su alcance.

## Lo que necesita saber

### La gobernanza de la IA dirige y controla su uso

La gobernanza de la IA es el sistema de responsabilidades, políticas, controles de riesgos y evidencias que dirige cómo se selecciona, implanta y supervisa la IA en productos y servicios. Vincula las decisiones sobre IA con la gobernanza de la organización para que la rapidez no supere la supervisión, la rendición de cuentas, la gestión de riesgos y la confianza. Los niveles de gobernanza clasifican los casos de uso según el daño potencial: redactar un resumen interno requiere menos controles que las acciones que afectan a clientes, dinero o registros regulados. La gobernanza no funciona de forma aislada: se integra en la gobernanza de servicios existente, la gestión de proveedores y la mejora continua.

Seleccione opciones de gobernanza que especifiquen responsables, niveles de riesgo, reglas sobre datos y pruebas de revisión. Rechace por igual las prohibiciones generales y los permisos sin restricciones.

### El modelo de capacidad de IA evalúa la preparación para ampliar su uso

El Modelo de Capacidad de IA de ITIL ayuda a una organización a determinar en qué aspectos su capacidad de IA es sólida o débil antes de ampliar su uso. La evaluación examina la capacidad práctica para utilizar la IA en flujos de valor reales: liderazgo y rendición de cuentas, calidad de los datos y reglas de acceso, herramientas bajo control, personal cualificado y medición de resultados y riesgos. Las unidades puntúan su capacidad actual, identifican el elemento más débil y lo mejoran antes de ampliar la adopción. La evaluación de capacidades convierte las conversaciones sobre madurez en un plan de inversión secuenciado.

Utilice el lenguaje de capacidades cuando un escenario pregunte qué debe corregirse antes de ampliar la IA. El elemento evaluado más débil marca el ritmo, no el más sólido.

### La gobernanza se integra en el sistema de valor

Las actividades de gobernanza de la IA se distribuyen por todo el sistema de valor. Los principios rectores mantienen el uso alineado con el valor y la propensión al riesgo. La gobernanza establece políticas y umbrales de escalado. Las actividades de la cadena de valor aplican controles cuando la IA facilita el trabajo, desde el descubrimiento hasta el soporte. Las prácticas de gestión se ocupan de los detalles: controles de proveedores para quienes proporcionan modelos, revisiones de seguridad de los flujos de datos y mejora continua que toma muestras de la calidad de los resultados de la IA y retira los usos que no funcionan. Esta distribución evita que la gobernanza se convierta en un cuello de botella central que los equipos eludan.

Relacione cada control de IA con su lugar en el sistema de valor. Las políticas corresponden a la gobernanza. La ejecución corresponde a las actividades de la cadena y a las prácticas. El aprendizaje corresponde a la mejora continua.

### Las pruebas mantienen la confianza en el uso de la IA

El uso fiable de la IA genera pruebas: inventarios de casos de uso, decisiones sobre niveles de riesgo, muestras de precisión, registros de incidentes por fallos de la IA y revisiones periódicas de capacidades. Estas pruebas permiten a los responsables ampliar el alcance cuando los resultados se mantienen y reducirlo cuando no es así. En el caso del banco, el registro de casos de uso, las revisiones por niveles y las pruebas trimestrales de capacidad sustituyeron la improvisación de cada unidad. Las afirmaciones de ahorro de tiempo solo se mantuvieron cuando las muestras las respaldaron, y dos usos de alto riesgo pasaron a la redacción humana hasta que mejoró la calidad de los datos.

Prefiera respuestas que exijan registros, muestras y revisiones frente a las que se basan en intenciones o afirmaciones de proveedores.

La verificación requiere una observación reciente, no el recuerdo del cambio que acaba de realizar. Vuelva a abrir el registro del ticket de implantación de la gobernanza de IA del banco y compare en los mismos campos el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además de verificar el resultado inmediato: una configuración guardada en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una comprobación rápida y fallar en la siguiente auditoría o ante el próximo incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y el recuento actual de pasos coincidan con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene responsable. Anote la fuente exacta consultada, la fecha y el campo que demostró el resultado correcto, para que un revisor pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en una prueba, y las pruebas son lo que el examen valora cuando dos opciones parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Establezca la gobernanza de la IA y una referencia inicial de capacidades para las unidades de negocio del banco que adoptan asistentes.

1. Registre cada caso de uso de IA con su responsable, actividad del ciclo de vida, datos utilizados y nivel de riesgo.
2. Establezca reglas de aprobación para cada nivel: qué puede ejecutarse automáticamente, qué requiere revisión y qué necesita la aprobación de la dirección.
3. Evalúe las capacidades de cada unidad en materia de rendición de cuentas, datos, herramientas, competencias y medición.
4. Financie primero la mejora del elemento de capacidad más débil y mantenga en espera la ampliación hasta que mejoren las pruebas.
5. Tome muestras de la calidad de los resultados y registre los incidentes de IA en los registros habituales de gestión de servicios.
6. Revise el registro cada trimestre: retire los usos que no funcionan, amplíe los que han demostrado su eficacia y publique las pruebas.

```text
register: use case, owner, data, risk tier
rules per tier: auto-run, review, sign-off
capability baseline: accountability, data, tooling, skills, measurement
weakest element funded first
evidence: quality samples, incident log, quarterly review
```

El ejemplo del banco muestra la gobernanza como facilitadora, no como freno. Las reglas por niveles permiten que la redacción de bajo riesgo avance con rapidez, mientras que los usos que afectan a clientes se ganan la confianza mediante pruebas de capacidad. La evaluación de capacidades establece la secuencia: corregir el elemento más débil, demostrar la mejora con muestras y, después, ampliar el alcance. Esta secuencia refleja la mejora continua y mantiene el crecimiento de la IA dentro del sistema de valor, en lugar de al margen de este.

| Elemento de gobernanza | Decisión que controla | Pruebas que genera |
|---|---|---|
| Niveles de riesgo y aprobaciones | Cuánta supervisión necesita cada caso de uso | Decisiones sobre niveles registradas para cada caso de uso |
| Evaluación de capacidades | Qué debilidad debe corregirse antes de ampliar el uso | Puntuaciones de referencia y acciones financiadas |
| Supervisión y mejora | Si el uso de la IA se mantiene, se amplía o se detiene | Muestras de calidad y tendencias de incidentes |

## Errores habituales

- **Gobernar mediante eslóganes.** Las reglas sin registros, niveles y muestras no cambian nada.
- **Centralizar todas las aprobaciones.** Una gobernanza que crea cuellos de botella empuja a los equipos a usar herramientas no aprobadas.
- **Ampliar el uso basándose en afirmaciones de proveedores.** Las pruebas de capacidad obtenidas con sus propios datos determinan el alcance.
- **Ignorar la IA de los proveedores.** Los proveedores de modelos necesitan los mismos controles contractuales y de datos que cualquier otro proveedor.
- **No retirar nunca un uso que ha fallado.** La mejora continua debe permitir detener una ayuda basada en IA.

## Enfoque del examen

- Defina la gobernanza de la IA como un sistema de rendición de cuentas, políticas, controles de riesgos y pruebas.
- Utilice el modelo de capacidad para encontrar el elemento más débil antes de ampliar el uso de la IA.
- Sitúe los controles de IA en la gobernanza, las actividades de la cadena, las prácticas y la mejora.
- Exija registros, muestras y revisiones como base probatoria de la confianza.

## Resumen

- el despliegue de la gobernanza de IA del banco Empiece por el resultado indicado, nombre al responsable y compruebe el registro que demuestra el resultado.
- **La gobernanza de la IA dirige y controla su uso**: la gobernanza de la IA es el sistema de responsabilidades, políticas, controles de riesgos y pruebas que dirige cómo se selecciona, implanta y supervisa la IA en productos y servicios.
- **El modelo de capacidad de IA evalúa la preparación para ampliar su uso**: el Modelo de Capacidad de IA de ITIL ayuda a una organización a determinar en qué aspectos su capacidad de IA es sólida o débil antes de ampliar su uso.
- **La gobernanza se integra en el sistema de valor**: las actividades de gobernanza de la IA se distribuyen por todo el sistema de valor.
- **Las pruebas mantienen la confianza en el uso de la IA**: el uso fiable de la IA genera pruebas: inventarios de casos de uso, decisiones sobre niveles de riesgo, muestras de precisión, registros de incidentes por fallos de la IA y revisiones periódicas de capacidades.
- Cierre el ticket solo cuando una comprobación reciente confirme el objetivo y las pruebas queden registradas.
