---
id: cisa-l-2B4
exam: cisa
lang: es
title: Evaluar la gestión de calidad tecnológica
summary: Un equipo de lanzamientos informa que cada despliegue pasó su lista de control, pero siguen apareciendo defectos
  y los usuarios no saben si las correcciones resolvieron la causa.
---
:::brief Caso operativo
El equipo de lanzamientos informa que cada despliegue pasó su lista de control. Aun así, aparecen defectos recurrentes después del lanzamiento y usuarios del negocio no pueden determinar si las correcciones resolvieron la causa. La persona responsable registra tickets cerrados, pero no ve tendencias de defectos por causa ni impacto en el servicio.
:::

## Calidad significa aptitud para el uso previsto

La gestión de calidad establece cómo una organización define, planifica, asegura, mide y mejora la calidad de productos y servicios de TI. La auditoría debe comenzar por los resultados que la organización declara. Un sistema puede cumplir una lista de control y fallar a los usuarios que dependen de él. A la inversa, un defecto no demuestra automáticamente que todo el programa de calidad sea ineficaz. El auditor necesita criterios vinculados con el servicio, el riesgo y los requisitos acordados.

Distinga planificación de calidad, aseguramiento, control de calidad y mejora. La planificación define objetivos, responsabilidades, normas y evidencia. El aseguramiento evalúa si los procesos están bien diseñados y se siguen. Las actividades de control detectan defectos en un producto o servicio. La mejora utiliza resultados para cambiar el proceso. Las organizaciones pueden usar estos términos de manera distinta, así que establezca funciones y actividades reales en vez de depender de etiquetas.

Para el equipo de lanzamientos, pregunte qué debe prevenir o detectar la lista de control. Determine si cubre requisitos, diseño, código, configuración, migración de datos, acceso, rendimiento, aceptación de usuarios y preparación operativa según corresponda. Un formulario completado demuestra que alguien registró su finalización, no que las revisiones fueran pertinentes o se realizaran con competencia.

## Relacione criterios de calidad con requisitos

Rastree requisitos comerciales seleccionados por diseño, implementación y validación. Los requisitos deben ser claros y comprobables, y aprobados por partes responsables. Si cambia un requisito, examine cómo se actualizan alcance, riesgo, casos de prueba, documentación y decisiones de aceptación. Criterios ambiguos causan disputas después del lanzamiento porque los equipos pueden tener distintas ideas del éxito.

Una matriz de trazabilidad puede relacionar requisitos con elementos de diseño, casos de prueba, defectos y aprobaciones. No es eficaz solo porque exista. Seleccione un requisito y siga los vínculos. Luego seleccione una prueba de alto impacto y determine qué requisito o riesgo atiende. Vínculos faltantes pueden indicar que nunca se probó un requisito o que las pruebas no reflejan el comportamiento actual.

Los criterios deben representar usuarios y condiciones operativas. Un flujo que pasa en pruebas puede fallar con volumen realista de datos, permisos de roles, integraciones o necesidades de accesibilidad. Determine cómo selecciona la organización datos representativos sin exponer información sensible. Revise si se entienden y controlan diferencias entre entornos. La meta es evidencia creíble del comportamiento en producción, no una gran cantidad de pruebas desconectada del riesgo.

## Revise aseguramiento durante el ciclo de entrega

El aseguramiento de calidad debe integrarse durante todo el ciclo de vida. Las revisiones tempranas pueden encontrar requisitos poco claros y problemas arquitectónicos antes de que cueste corregirlos. Revisión de diseño, código, control de configuración, pruebas, aprobación de lanzamiento y monitoreo posterior atienden modos de falla distintos. El auditor debe identificar controles aplicables y comprobar si las responsabilidades son claras entre producto, ingeniería, seguridad, operaciones y negocio.

Examine cómo los equipos seleccionan y mantienen normas. Una norma debe estar aprobada, accesible, ser pertinente y actualizarse cuando cambian tecnología o riesgo. Las desviaciones necesitan justificación, aprobación y responsable. Una organización que mide cumplimiento de reglas obsoletas puede producir métricas tranquilizadoras pero irrelevantes. Compare el procedimiento actual con la práctica real y los riesgos que el control debe atender.

Evalúe independencia y competencia cuando importen. Quien construye un cambio quizá no sea la única persona adecuada para revisar su evidencia de prueba. Un equipo pequeño puede no separar cada tarea, pero la gerencia puede usar revisión compensatoria, controles automáticos, muestreo o evaluación externa. El auditor debe considerar si la salvaguarda reduce el conflicto y si las excepciones son visibles a quienes deciden.

## Diseñe pruebas capaces de encontrar defectos importantes

Una estrategia de pruebas sólida explica cobertura, priorización de riesgo, entornos, datos, resultados esperados, gestión de defectos y criterios de salida. Pruebas unitarias, integración, sistema, seguridad, rendimiento, regresión y aceptación de usuarios tienen propósitos distintos. Ninguna capa demuestra por sí sola que toda la solución sea apta. Pregunte cómo sabe la organización que probó rutas comerciales críticas y rutas de falla.

Inspeccione casos y evidencia de ejecución para una muestra de cambios. Confirme que se definieron resultados esperados antes de probar y que no se reclasificaron fallas silenciosamente como aceptables. Revise gravedad, responsable, antigüedad, repetición y cierre de defectos. Un ticket marcado como corregido debe vincularse con evidencia de que el defecto ya no ocurre y de que la funcionalidad relacionada sigue operando.

Los defectos recurrentes pueden deberse a que las pruebas cubren la ruta normal, pero omiten un rol, interfaz, límite de datos o condición de recuperación. Compare incidentes de producción con escenarios de prueba. Busque defectos que escaparon, patrones por componente y cambios posteriores al lanzamiento. No equipare una alta tasa de aprobación con calidad sólida si las pruebas son estrechas o los resultados esperados son débiles.

## Use medidas con criterio

Las medidas útiles pueden incluir defectos que llegaron a producción por gravedad, retrabajo, cambios fallidos, incidentes reportados por clientes, antigüedad de defectos sin resolver, cobertura de requisitos críticos y tiempo hasta la corrección. Elija pocas que respalden decisiones. Defina numerador, denominador, población, periodo, fuente, responsable e interpretación. Una tasa induce a error si cambia el denominador o los equipos modifican clasificaciones.

| Medida | Decisión que puede respaldar | Pregunta de auditoría |
| --- | --- | --- |
| Defectos escapados por gravedad | Si los controles previos al lanzamiento omiten fallas importantes | ¿Se vinculan incidentes consistentemente con lanzamientos? |
| Defectos reabiertos | Si las correcciones atienden la causa reportada | ¿Qué evidencia se exige para cerrar un defecto? |
| Cambios fallidos | Si se controla el riesgo de cambio | ¿Cómo se definen reversión e impacto? |
| Cobertura de requisitos críticos | Si se prueban necesidades clave de usuarios | ¿Quién aprueba el requisito y el resultado esperado? |
| Esfuerzo de retrabajo | Dónde las debilidades de proceso causan costos evitables | ¿Son comparables las estimaciones entre equipos? |

Las métricas necesitan contexto. Un equipo puede reducir defectos informados si desalienta a usuarios de registrarlos. Una reducción también puede reflejar un periodo con menos lanzamientos. Corrobore el tablero con registros de incidentes, comentarios de usuarios, muestras y pruebas independientes. Pregunte si los gerentes investigan tendencias negativas y asignan acciones correctivas.

## Investigue causas y verifique mejora

Un programa útil aprende de defectos y casi incidentes. El análisis de causa raíz debe distinguir el detonante directo de las condiciones de proceso que permitieron el problema. Por ejemplo, un cálculo incorrecto puede ser el síntoma; la causa puede ser un requisito ambiguo, contrato de interfaz pasado por alto, revisión débil o entorno de prueba sin datos representativos. No acepte «error humano» como explicación completa sin examinar cómo el proceso permitió el error.

Las acciones correctivas deben tener responsables, fechas, alcance y evidencia de eficacia. Algunas corrigen un defecto puntual. Otras cambian normas, capacitación, herramientas, revisiones o criterios de lanzamiento. Dé seguimiento comprobando implementación y si datos posteriores muestran mejora. Actualizar una política no demuestra que hayan cesado fallas recurrentes.

En este caso, compare defectos antes y después de los cambios propuestos. Verifique clasificaciones, inspeccione ejemplos y compruebe si usuarios afectados confirmaron la restauración del servicio. Si la organización no puede establecer una línea base confiable, recomiende mejorar calidad de datos antes de afirmar una tendencia. Declare la limitación y no exagere causalidad.

## Forme una conclusión de auditoría

Use evidencia equilibrada: normas, planes, trazabilidad de requisitos, artefactos de prueba, defectos, incidentes de producción, métricas y entrevistas. Evalúe diseño y operación. Un proceso maduro puede tener fallas aisladas; una muestra limpia puede ocultar cobertura débil. Explique alcance y limitaciones de la muestra.

Un hallazgo debe vincular la práctica observada con un requisito aprobado o riesgo empresarial demostrable. Indique si las puertas de calidad están bien diseñadas, se aplican de manera consistente y mejoran con evidencia de resultados. Las recomendaciones deben apuntar a causas bajo control de la gerencia, como cobertura de pruebas basada en riesgo, revisión independiente, validación de defectos más sólida o seguimiento de tendencias con responsables.

:::exam-lens Verifique resultados, no formularios
Evalúe si los criterios de calidad reflejan necesidades comerciales, los controles del ciclo de vida funcionan, las pruebas pueden detectar fallas importantes y el aprendizaje de defectos produce cambios eficaces. Una lista completada es parte de la evidencia, no la conclusión de calidad.
:::
