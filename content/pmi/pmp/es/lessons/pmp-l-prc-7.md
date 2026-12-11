---
id: pmp-l-prc-7
exam: pmp
lang: es
title: "Planificar y optimizar la calidad: requisitos y procesos"
summary: "Recopile los requisitos de calidad, planifique procesos y herramientas de calidad y ejecute el plan de calidad."
---

## Escenario

Un proveedor de dispositivos médicos lanza un tablero de informes alimentado por instrumentos de laboratorio. A los hospitales les importa más las banderas de precisión de resultados y los rastros de auditoría. A los reguladores les importa los registros de calibración y el historial de cambios. A los clínicos les importa el tiempo de respuesta desde la muestra hasta el informe legible. La primera versión aprueba las pruebas funcionales pero dos hospitales la rechazan: las banderas se muestran con la convención de color equivocada y el rastro de auditoría no puede reconstruir quién enmendó un resultado. La líder de calidad debe recopilar los requisitos de calidad por parte interesada, planificar procesos y herramientas que atrapen estas fallas antes de la aceptación hospitalaria y ejecutar el plan como un sistema de trabajo en lugar de una fase de pruebas al final.

## Lo que necesita saber

### Los requisitos de calidad proceden de cada parte interesada por separado

**Los requisitos de calidad proceden de cada parte interesada por separado**: Los requisitos de calidad declaran las características que debe tener un entregable y los estándares que debe cumplir, recopilados por grupo de partes interesadas porque juzgan atributos distintos. Los hospitales requieren banderas de precisión en su convención de color y rastros de auditoría completos. Los reguladores requieren trazabilidad de calibración y registros controlados de cambios. Los clínicos requieren respuesta dentro de minutos definidos. Recopilar estos como un único objetivo mezclado de satisfacción del usuario habría perdido cada causa de rechazo, ya que cada requisito vive con un propietario distinto. Cada requisito registra su fuente, estándar o cláusula cuando aplica, medida y punto de aceptación. Los requisitos recopilados así convierten la calidad de una aspiración vaga en criterios contra los que pueden ejecutar tanto el plan de pruebas como la aceptación hospitalaria.

Juzgue los requisitos recopilados según cada uno porte una fuente de parte interesada, un estándar donde aplique y un criterio medible.

### La calidad se planifica en los procesos, no se prueba al final

**La calidad se planifica en los procesos, no se prueba al final**: Planificar la calidad selecciona los procesos y herramientas que previenen defectos y los detectan eficientemente: revisiones de diseño para convenciones de banderas, verificación automatizada del rastro de auditoría, puertas de calibración vinculadas a la versión y reglas de muestreo para la medición del tiempo de respuesta. Las fallas del tablero comparten un patrón: ambas eran detectables temprano por proceso, revisión de la convención de color en la etapa de diseño y pruebas de reconstrucción del rastro de auditoría durante la construcción, a una fracción del costo del rechazo hospitalario. La selección de procesos pondera el costo del defecto en cada etapa. Las herramientas de prevención cuestan tiempo de analista. Las herramientas de detección cuestan tiempo de ejecución. Las fallas cuestan confianza hospitalaria y rehacer bajo penalizaciones contractuales. El plan asigna esfuerzo donde cae el costo total de calidad, no donde apunta el hábito de pruebas.

Juzgue el plan de calidad según cada requisito mayor se mapee a un proceso de prevención o detección antes de que termine la construcción.

### Las herramientas y técnicas coinciden con el modo de falla

**Las herramientas y técnicas coinciden con el modo de falla**: Las herramientas de calidad se eligen para la falla que tratan. Las hojas de verificación cuantifican errores de banderas por clínica. El análisis de causa y efecto estructura por qué fracasó la reconstrucción de auditoría. Los gráficos de control rastrean la variación del tiempo de respuesta por hora. Los diagramas de flujo vuelven visible la ruta de enmienda para que el paso faltante de auditoría sea obvio. La líder resiste la moda de herramientas y registra la razón por selección en el plan de calidad: esta herramienta, para este requisito, que produce esta evidencia en esta puerta. La salida de la herramienta alimenta decisiones. Un gráfico de control que muestra la varianza del tiempo de respuesta concentrada en un turno de instrumento dispara una revisión de dotación, que es la gestión de calidad produciendo cambio operativo en lugar de archivar gráficos.

Juzgue la selección de herramientas según cada herramienta nombre un modo de falla y la decisión que su salida informa.

### Ejecutar el plan produce evidencia en las puertas

**Ejecutar el plan produce evidencia en las puertas**: Ejecutar significa correr los procesos planeados y producir evidencia en cada puerta: registros de revisión con acciones cerradas, resultados de pruebas de reconstrucción de auditoría, aprobaciones de puerta de calibración vinculadas a versiones de lanzamiento. Las revisiones continuas de calidad durante la construcción atrapan temprano la deriva y las comprobaciones de cumplimiento regulatorio corren contra las cláusulas estándar recopiladas en la planificación. La nueva versión del tablero aprueba la aceptación hospitalaria porque la evidencia de revisión de la convención de banderas y los resultados de reconstrucción de auditoría llegan con la construcción, no como promesas. La disciplina de evidencia también protege al equipo: cuando un hospital consulta una enmienda de resultado meses después, la evidencia del rastro de auditoría producida durante la ejecución responde en minutos en lugar de disparar una investigación.

Juzgue la ejecución según exista evidencia de puerta por requisito, fechada y vinculada a la versión que aprobó.

La verificación necesita una observación nueva, no el recuerdo de la acción recién realizada. Vuelva a abrir el registro del plan de calidad y el paquete de evidencia de puerta y compare el valor anterior, la decisión tomada y el valor posterior en los mismos campos. Compruebe también la persistencia junto con el resultado inmediato: un acuerdo guardado en el lugar equivocado, una fecha revisada que nunca llegó al cronograma compartido o una nota sobre una parte interesada archivada en el grupo equivocado pasarán una revisión rápida y fallarán en la revisión siguiente. Observe también hacia los lados, en los elementos vecinos. Si un plan cambió, confirme que el registro, la cartera o la lista de comunicaciones relacionados todavía apunten a la versión actual. Registre la fuente exacta consultada, la fecha y el campo que demostró el éxito, para que un revisor pueda repetir la comprobación sin pedirle que reconstruya el razonamiento. Ese hábito convierte una respuesta plausible en evidencia, y la evidencia es lo que premian las opciones de escenario cuando dos opciones suenan útiles, pero solo una coincide con el objetivo declarado, la restricción y el momento del ciclo de vida del proyecto.

## Cómo funciona en la práctica

Planifique la calidad para el tablero por requisitos de partes interesadas, selección de procesos, herramientas y evidencia de puerta.

1. Recopile los requisitos de calidad por grupo de partes interesadas con fuente, estándar, medida y punto de aceptación.
2. Mapee cada requisito a procesos de prevención y detección con los costos por etapa considerados.
3. Seleccione herramientas por modo de falla y registre la decisión que debe informar cada salida de herramienta.
4. Incorpore la evidencia de puerta al proceso de lanzamiento: revisiones cerradas, pruebas de reconstrucción, aprobaciones de calibración.
5. Ejecute la revisión de la convención de banderas y la prueba de reconstrucción de auditoría sobre la construcción actual y registre hallazgos.
6. Reemita a hospitales con la evidencia de puerta vinculada a la versión de lanzamiento para aceptación.

```text
quality plan gate evidence (extract)
flag convention: design review signed, 2 colour faults fixed before build
audit trail: reconstruction test 40 of 40 amendments traced, evidence linked release 2.1
calibration: gate record per instrument, release blocked until complete
turnaround: control chart by hour, variance traced to night shift staffing
acceptance: hospitals accept release with evidence pack
```

La evidencia de puerta muestra la calidad ejecutada durante la construcción en lugar de aseverada después. La revisión de banderas atrapó la convención de color en la etapa de diseño, donde corregir costó horas en lugar de un rechazo hospitalario. Las pruebas de reconstrucción prueban el requisito de auditoría con un conteo, no con una opinión. Vincular la evidencia a la versión 2.1 permite que una consulta hospitalaria posterior se responda contra la construcción exacta que produjo el resultado disputado.

| Requisito | Proceso | Evidencia de puerta |
|---|---|---|
| Convención de banderas | Revisión de diseño | Revisión firmada, fallas cerradas |
| Rastro de auditoría | Prueba de reconstrucción | 40 de 40 rastreadas |
| Calibración | Puerta de lanzamiento | Aprobación por instrumento |

## Errores comunes

- **Calidad como pruebas finales.** Los defectos detectables en el diseño se convierten en rechazos hospitalarios al máximo costo.
- **Objetivos de calidad mezclados.** Un deseo único de satisfacción oculta los criterios por parte interesada que realmente fracasan en la aceptación.
- **Selección de herramientas por moda.** Los gráficos sin un modo de falla o decisión en mente se convierten en ejercicios de archivo.
- **Evidencia prometida después.** Las afirmaciones de puerta sin registros fechados que vinculen versiones de construcción colapsan bajo la primera consulta.
- **Revisiones sin cierre.** Los hallazgos registrados e ignorados enseñan a los equipos que las puertas de calidad son teatro.

## Enfoque del examen

- Recopile los requisitos de calidad por parte interesada con estándares y criterios medibles.
- Planifique procesos de prevención y detección ajustados al costo del defecto por etapa.
- Seleccione herramientas por modo de falla, cada una vinculada a una decisión que su salida informa.
- Ejecute con evidencia fechada de puerta vinculada a la versión de lanzamiento aprobada.

## Resumen

- Los requisitos de calidad proceden de cada parte interesada por separado: mantenga al propietario nombrado, la evidencia actual y el siguiente punto de revisión juntos en un solo registro.
- La calidad se planifica en los procesos, no se prueba al final: mantenga al propietario nombrado, la evidencia actual y el siguiente punto de revisión juntos en un solo registro.
- Las herramientas y técnicas coinciden con el modo de falla: mantenga al propietario nombrado, la evidencia actual y el siguiente punto de revisión juntos en un solo registro.
- Ejecutar el plan produce evidencia en las puertas: mantenga al propietario nombrado, la evidencia actual y el siguiente punto de revisión juntos en un solo registro.
- Trabaje el plan de calidad y el paquete de evidencia de puerta en un orden fijo: observe, decida con las personas adecuadas, registre y luego verifique con una lectura nueva.
- Elija la opción que protege el objetivo del proyecto y a las personas que deben utilizar el resultado, no la opción que simplemente parece activa.
