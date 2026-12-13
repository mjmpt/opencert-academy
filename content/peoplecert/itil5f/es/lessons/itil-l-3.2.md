---
id: itil-l-3.2
exam: itil5f
lang: es
title: Descubrir y diseñar actividades
summary: Explicar cómo descubrir la demanda y diseñar productos y servicios que permitan
  alcanzar resultados.
---

## Escenario

Un ayuntamiento quiere un portal único de permisos, después de que los residentes hayan tenido que usar seis sitios web, varias bandejas de correo electrónico y una cola telefónica para tramitar licencias habituales. Los desarrolladores dan un precio para la construcción en cuestión de días, mientras que los equipos de negocio advierten de que las normas legales varían según el tipo de permiso y el personal de atención prevé picos de demanda después de las elecciones. El patrocinador pregunta qué deben resolver las fases de descubrimiento y diseño antes de la contratación, para que el ayuntamiento no compre un sistema de formularios elegante que incumpla el primer plazo legal al que se enfrente.

## Qué necesita saber

### El descubrimiento demuestra cuál es el problema y la demanda

El descubrimiento identifica el problema del consumidor, los grupos afectados, los costes y dificultades actuales, y el resultado que merece financiación. Entre las pruebas se incluyen los volúmenes, la demanda generada por fallos, las restricciones legales, las soluciones improvisadas del personal y la investigación con usuarios. El descubrimiento también comprueba si la demanda es real, recurrente y está correctamente dimensionada. Omitirlo lleva a construir con seguridad de criterio para problemas inventados. Por eso, los escenarios de examen sitúan la falta de claridad sobre la demanda al principio del ciclo de vida.

En un escenario, busque pruebas recopiladas antes de hablar de soluciones. Los volúmenes, las causas de error y las obligaciones legales corresponden al descubrimiento. Las pantallas y los proveedores vienen después.

### El diseño se ajusta al resultado, el contexto y las restricciones

El diseño convierte el problema descubierto en la forma de una oferta: resultados, alcance, interacciones, funciones, necesidades de información, aportaciones de los socios y medidas. Un buen diseño respeta a la vez la legislación, la accesibilidad, la realidad del personal y las limitaciones de los proveedores. También decide qué no se ofrecerá, lo que protege el alcance durante la construcción. El diseño no es solo decoración ni un retoque de la interfaz: es el registro de decisiones que heredarán quienes construyan y operen el servicio.

Evalúe las afirmaciones sobre el diseño preguntándose qué restricciones se han respetado y qué exclusiones se han documentado. Un diseño sin exclusiones ni modelo operativo crecerá durante la construcción.

### La calidad de las pruebas determina el paso de descubrir a diseñar

El descubrimiento produce hallazgos de calidad desigual. Las entrevistas, los datos de las incidencias y las soluciones observadas tienen distinto peso, y un diseño basado en pruebas escasas hereda esa debilidad. Una fase de descubrimiento rigurosa evalúa sus pruebas, indica los niveles de confianza y documenta lo que aún se desconoce. A continuación, el diseño toma decisiones firmes cuando las pruebas son sólidas y mantiene abiertas las opciones cuando son débiles. Esta evaluación evita el fallo habitual en el que una anécdota llamativa da inicio a una construcción costosa.

Compruebe si los resultados del descubrimiento indican la solidez de las pruebas y las incógnitas. El diseño debe heredar los niveles de confianza, no solo las conclusiones.

### El descubrimiento continúa después del diseño

Entender la demanda no es una fase que termina cuando empieza el diseño. Las reacciones a los prototipos, las limitaciones de construcción y las primeras operaciones revelan detalles de la demanda que el descubrimiento pasó por alto. Tratar el descubrimiento como una red continua de observación, alimentada por los temas de soporte y las medidas de resultados, mantiene el diseño fiel a la realidad a medida que esta se manifiesta. Los equipos que cierran el descubrimiento demasiado pronto defienden sus supuestos iniciales. Los equipos que siguen escuchando revisan el trabajo a bajo coste, mientras aún es posible hacerlo.

Mantenga abiertos los canales de descubrimiento después de aprobar el diseño. Es normal que aparezcan pruebas tardías sobre la demanda, y el ciclo de vida incluye bucles para tenerlas en cuenta.

### La participación de las partes interesadas mejora ambas fases

Los consumidores, el personal de atención, las personas responsables de los riesgos y los proveedores revelan hechos que los documentos ocultan. Los talleres, la observación directa, los prototipos y los datos de los proyectos piloto sacan a la luz casos límite cuando aún es barato hacer cambios. La participación debe estar estructurada, con las decisiones documentadas y las discrepancias recogidas. De lo contrario, la voz más alta acabará imponiéndose en el diseño. Por tanto, las fases de descubrimiento y diseño necesitan facilitación y rigor en el manejo de las pruebas, no solo entusiasmo y notas adhesivas.

Elija opciones que impliquen pronto a las funciones afectadas y documenten las pruebas que aportan. Una consulta tardía, después de la contratación, suele servir para anunciar decisiones, no para diseñar.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizar. Vuelva a abrir el registro de la incidencia del sprint de descubrimiento y diseño de permisos y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe que el cambio persiste, además de verificar el resultado inmediato: un ajuste guardado en el lugar equivocado, una función asignada al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una revisión rápida y fallar en la siguiente auditoría o ante la próxima incidencia. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y los recuentos actuales de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene responsable. Anote la fuente exacta que ha consultado, la fecha y el campo que demuestra que la comprobación ha sido satisfactoria, para que otra persona pueda repetirla sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en pruebas, y las pruebas son lo que valoran las opciones de examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Organice un sprint de descubrimiento y diseño del portal de permisos para reunir pruebas antes de la contratación.

1. Recopile los volúmenes de los últimos doce meses, los errores, la demanda telefónica y el cumplimiento de los plazos legales, desglosados por tipo de permiso.
2. Observe al personal de atención durante las semanas de máxima actividad y documente las soluciones improvisadas y sus causas.
3. Entreviste a residentes, empresas, personal jurídico y especialistas en accesibilidad sobre los requisitos de resultados.
4. Redacte el alcance de la oferta, con inclusiones, exclusiones y comprobaciones legales para cada familia de permisos.
5. Cree prototipos de los dos recorridos más complejos y pruébelos con usuarios y personal reales antes de la contratación.
6. Publique el registro de decisiones de diseño con medidas, responsables y riesgos pendientes para el patrocinador.

```text
discovery evidence: volumes, failures, legal duties, workarounds
design scope: outcomes, inclusions, exclusions
constraints: statute, accessibility, staffing, suppliers
prototype: two hardest permit journeys
decision record: measures, owners, risks
```

El sprint invierte la costumbre de pedir un presupuesto antes de descubrir el problema. Ahora, el proceso de contratación calcula el precio de una oferta definida, en lugar de basarse en conjeturas. Las soluciones improvisadas del personal pasan a ser datos para el diseño, lo que evita que la fase de transición tenga que volver a descubrirlas durante la construcción. El patrocinador puede financiar los hallazgos del descubrimiento con confianza porque cada afirmación se basa en la demanda observada o en una obligación.

| Actividad | Resultado clave | Fallo tardío que se evita |
|---|---|---|
| Descubrir | Problema, demanda y restricciones | Construir para una necesidad inventada |
| Diseñar | Forma y límites de la oferta | Ampliación del alcance durante la construcción |
| Crear prototipos | Recorridos complejos probados | Sorpresas con los plazos legales |

## Errores habituales

- **Presupuestar la construcción antes del descubrimiento.** Un precio preciso para resolver el problema equivocado sigue siendo un desperdicio.
- **Diseñar solo pantallas.** Las funciones, la legislación, los datos y los socios influyen en el éxito tanto como las interfaces.
- **Consultar después de la contratación.** La participación tardía anuncia decisiones en lugar de mejorarlas.
- **Ignorar las soluciones improvisadas.** Los atajos del personal suelen reflejar restricciones reales que el diseño debe respetar.
- **Omitir las exclusiones.** Un alcance sin límites garantiza desacuerdos sobre el trabajo y los plazos de construcción.

## Enfoque del examen

- Sitúe las pruebas de la demanda antes de seleccionar una solución en las preguntas sobre descubrimiento.
- Evalúe el diseño teniendo en cuenta conjuntamente los resultados, las restricciones, los límites y el modelo operativo.
- Implique pronto a las funciones afectadas y deje constancia de las discrepancias.
- Use prototipos para probar los recorridos complejos antes de comprometer fondos para la contratación.

## Resumen

- el sprint de descubrimiento y diseño de permisos Empiece por el resultado indicado, nombre a la persona responsable y compruebe el registro que demuestra el resultado.
- **El descubrimiento demuestra cuál es el problema y la demanda**: El descubrimiento identifica el problema del consumidor, los grupos afectados, los costes y dificultades actuales, y el resultado que merece financiación.
- **El diseño se ajusta al resultado, el contexto y las restricciones**: El diseño convierte el problema descubierto en la forma de una oferta: resultados, alcance, interacciones, funciones, necesidades de información, aportaciones de los socios y medidas.
- **La calidad de las pruebas determina el paso de descubrir a diseñar**: El descubrimiento produce hallazgos de calidad desigual.
- **El descubrimiento continúa después del diseño**: Entender la demanda no es una fase que termina cuando empieza el diseño.
- **La participación de las partes interesadas mejora ambas fases**: Los consumidores, el personal de atención, las personas responsables de los riesgos y los proveedores revelan hechos que los documentos ocultan.
- Cierre la incidencia solo cuando una comprobación reciente confirme el objetivo y las pruebas queden documentadas.
