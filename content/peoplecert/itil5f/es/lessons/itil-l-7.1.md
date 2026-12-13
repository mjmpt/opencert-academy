---
id: itil-l-7.1
exam: itil5f
lang: es
title: ITIL con DevOps
summary: Explicar cómo se complementan ITIL y DevOps a lo largo del ciclo de vida
  del producto y del servicio.
---

## Escenario

Un equipo de software publica compilaciones a diario, mientras que la operación del servicio sigue celebrando comités de cambios mensuales y exigiendo autorizaciones en papel. Las versiones avanzan sin problemas por desarrollo, pero se detienen al introducirse el servicio porque la supervisión, las instrucciones de soporte y los planes de reversión llegan tarde. Los dos responsables dejan de discutir sobre qué proceso debe imponerse. Trazan un único ciclo de vida en el que las prácticas de DevOps alimentan las prácticas de ITIL: las canalizaciones generan evidencias, operaciones establece objetivos de servicio y los incidentes dan lugar a correcciones del producto en vez de buscar culpables.

## Lo que necesita saber

### Un ciclo de vida, fortalezas complementarias

ITIL y DevOps se complementan cuando se aplican a lo largo de un mismo ciclo de vida del producto y del servicio. DevOps aporta comentarios rápidos, canalizaciones automatizadas de compilación y pruebas, infraestructura como código y una estrecha responsabilidad de los equipos de producto sobre los resultados. ITIL aporta objetivos de servicio, gobernanza, disciplina en materia de proveedores y riesgos, y prácticas estructuradas para incidentes, problemas, cambios y mejora continua. Ninguno sustituye al otro. Sin disciplina de servicio, DevOps publica rápidamente y acumula deuda operativa. Sin los comentarios de DevOps, ITIL gobierna una canalización lenta que aprende demasiado tarde.

Opte por la complementariedad en lugar de la sustitución. Las opciones del examen que obligan a elegir entre ITIL y DevOps suelen describir la trampa, no la respuesta.

### Dónde se conectan las prácticas

Las prácticas de ITIL se conectan con las rutinas de DevOps en puntos concretos. La habilitación del cambio utiliza evidencias de la canalización, como pruebas automatizadas, revisiones por pares e historial de despliegues, en lugar de recopilar firmas. La gestión de incidentes aporta al backlog del producto datos sobre las causas de los fallos, mientras que la gestión de problemas convierte los incidentes recurrentes en correcciones de ingeniería. Los objetivos de nivel de servicio establecen metas de fiabilidad que se comprueban en las canalizaciones. Las revisiones de mejora continua combinan métricas de entrega con resultados del servicio, de modo que la velocidad y la estabilidad mejoran conjuntamente en lugar de competir entre sí.

Identifique el punto de conexión del escenario: evidencias de la canalización en las decisiones sobre cambios, datos de incidentes en elementos del backlog, objetivos de servicio en pruebas de la canalización.

### La responsabilidad compartida supera los muros entre equipos

El enfoque de responsabilidad de DevOps significa que los equipos de producto se hacen cargo de los servicios en producción, con la supervisión, los manuales de operaciones y la preparación del soporte ya integrados. La responsabilidad del servicio según ITIL implica que una persona responsable identificada supervise los resultados, la experiencia y la mejora continua entre proveedores y equipos. La combinación elimina el muro donde desarrollo declara que ha terminado y operaciones hereda sorpresas. Los turnos de guardia, las revisiones sin culpabilización y los objetivos de servicio compartidos hacen realidad este modelo. La gobernanza garantiza entonces los resultados y la gestión de riesgos sin reconstruir el muro mediante papeleo.

Prefiera las opciones que incluyan responsabilidad conjunta, objetivos compartidos y ciclos de retroalimentación. Descarte los modelos de traspaso en los que cada parte optimiza únicamente su propia etapa.

### La automatización sirve a resultados gobernados

La automatización de canalizaciones destaca en tareas mecánicas y repetibles: compilar, probar, desplegar y revertir. La gobernanza de ITIL decide qué resultados debe demostrar la automatización antes de una publicación y qué riesgos requieren criterio humano. Las evidencias automatizadas permiten que la habilitación del cambio avance a la velocidad de la canalización y mantenga la calidad de auditoría. Las prácticas de fiabilidad, como los presupuestos de error, convierten los objetivos de servicio en decisiones de publicación. La combinación funciona cuando la automatización aporta evidencias y la gobernanza establece umbrales, en lugar de que una de las partes pretenda asumir todo el trabajo.

Asocie cada afirmación sobre automatización con el resultado gobernado que demuestra. La velocidad respaldada por evidencias es el patrón complementario.

La verificación requiere una observación reciente, no el recuerdo del cambio que acaba de realizarse. Vuelva a abrir el registro del ticket correspondiente al bloqueo de la publicación del equipo de software y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además del resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio que no corresponde pueden superar una revisión rápida y fallar en la siguiente auditoría o ante el siguiente incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que la persona responsable y el recuento de pasos actual sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de prácticas, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene una persona responsable. Registre la fuente exacta que consultó, la fecha y el campo que demostró que la operación tuvo éxito, para que una persona revisora pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en una respuesta respaldada por evidencias, y eso es lo que valoran las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Conecte una canalización de DevOps con las prácticas de ITIL para un servicio digital.

1. Defina los objetivos de servicio y los presupuestos de error con la persona responsable del servicio antes de empezar a trabajar en la canalización.
2. Integre las evidencias de la canalización (pruebas, revisiones e historial de despliegues) en las decisiones de habilitación del cambio.
3. Envíe los incidentes y los fallos recurrentes al backlog del producto con los datos sobre sus causas.
4. Incluya la supervisión, los manuales de operaciones y las pruebas de reversión en los criterios de finalización de cada versión.
5. Revise las métricas de entrega junto con los resultados del servicio en un único foro de mejora continua.
6. Mantenga a una persona responsable del servicio identificada y accountable de los resultados en las etapas de compilación, operación y relación con proveedores.

```text
service objectives: availability, response, error budget
pipeline evidence: tests, review, deploy history
change decision: evidence plus risk tier
feedback: incidents and problems into backlog
review: delivery metrics with service outcomes
```

Repase el patrón: DevOps aporta comentarios rápidos respaldados por evidencias dentro del ciclo de vida. ITIL aporta objetivos, gobernanza y prácticas que convierten esos comentarios en resultados de servicio fiables. Los escenarios valoran los puntos de conexión: evidencias en las decisiones sobre cambios, fallos en el backlog y objetivos en las pruebas. Penalizan los muros entre equipos y la rivalidad entre procesos, porque ambos ralentizan el aprendizaje mientras los consumidores sufren las demoras.

| Capacidad | Aportación de DevOps | Aportación de ITIL |
|---|---|---|
| Decisiones sobre versiones | Pruebas automatizadas y evidencias de despliegue | Niveles de riesgo y gobernanza del cambio |
| Fiabilidad | Observabilidad y reversión rápida | Objetivos de servicio y presupuestos de error |
| Ciclos de aprendizaje | Revisiones sin culpabilización y comentarios rápidos | Gestión de problemas y mejora continua |

## Errores habituales

- **Presentar ITIL o DevOps como la opción ganadora.** El ciclo de vida necesita tanto rapidez en la retroalimentación como disciplina de servicio.
- **Anteponer los comités de cambios en papel a las evidencias de la canalización.** Las decisiones basadas en evidencias son más rápidas y fáciles de auditar.
- **Entregar compilaciones terminadas al otro equipo.** La responsabilidad debe incluir la operabilidad desde el primer sprint.
- **Medir únicamente el número de despliegues.** Combine las métricas de entrega con los resultados y la experiencia del servicio.
- **Dejar que los incidentes queden archivados en los tickets.** La gestión de problemas debe convertir los fallos recurrentes en correcciones del backlog.

## Enfoque del examen

- Explique la complementariedad: la rapidez de retroalimentación de DevOps junto con la disciplina de servicio de ITIL.
- Identifique conexiones concretas: evidencias en los cambios, incidentes en el backlog y objetivos en las pruebas.
- Prefiera la responsabilidad compartida y los objetivos conjuntos a los muros entre equipos.
- Relacione la automatización con los resultados gobernados y sus umbrales.

## Resumen

- el bloqueo de la publicación del equipo de software Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Un ciclo de vida, fortalezas complementarias**: ITIL y DevOps se complementan cuando se aplican a lo largo de un mismo ciclo de vida del producto y del servicio.
- **Dónde se conectan las prácticas**: las prácticas de ITIL se conectan con las rutinas de DevOps en puntos concretos.
- **La responsabilidad compartida supera los muros entre equipos**: el enfoque de responsabilidad de DevOps significa que los equipos de producto se hacen cargo de los servicios en producción, con la supervisión, los manuales de operaciones y la preparación del soporte ya integrados.
- **La automatización sirve a resultados gobernados**: la automatización de canalizaciones destaca en tareas mecánicas y repetibles: compilar, probar, desplegar y revertir.
- Cierre el ticket solo cuando una comprobación reciente confirme que se ha cumplido el objetivo y las evidencias estén anotadas en el registro.
