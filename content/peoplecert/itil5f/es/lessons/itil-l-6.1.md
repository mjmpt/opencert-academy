---
id: itil-l-6.1
exam: itil5f
lang: es
title: IA y el producto y el ciclo de vida del servicio
summary: Definir la IA, la madurez de la IA, la IA generativa y la IA agéntica, y
  explicar cómo la IA ayuda en el trabajo del ciclo de vida y la automatización.
---

## Escenario

Un minorista pone a prueba un copiloto de soporte que resume incidentes, redacta artículos de conocimiento y sugiere causas probables a partir de registros anteriores. Los primeros resultados mejoran la calidad de la primera respuesta, pero la misma herramienta también redacta respuestas erróneas con seguridad en los tickets cuando los registros de origen son escasos. La persona responsable del servicio establece reglas sobre dónde puede redactar la IA, dónde puede actuar y dónde debe decidir una persona. La lección es práctica: la IA ayuda en actividades específicas del ciclo de vida, y su valor depende de la calidad de los datos, el diseño de la supervisión y la madurez de uso, no solo del modelo.

## Lo que necesita saber

### Términos básicos de IA utilizados en ITIL (Version 5)

La inteligencia artificial abarca sistemas que realizan tareas cuyo contexto varía, como clasificar un ticket, predecir un fallo o resumir un registro. La IA generativa produce contenido nuevo, como borradores de texto, código o resúmenes, a partir de patrones presentes en los datos de entrenamiento. La IA agéntica va más allá: los agentes planifican acciones de varios pasos, utilizan herramientas y persiguen un objetivo con una dirección humana limitada en cada paso. La madurez de la IA describe la fiabilidad con la que una organización utiliza estas capacidades, desde la experimentación hasta el uso habitual sujeto a una gobernanza. Mantener separados estos cuatro términos evita atribuir acciones autónomas a un generador de borradores.

Relacione cada término con la capacidad correspondiente en el escenario. Redactar texto es una capacidad generativa. Encadenar llamadas a herramientas para alcanzar un objetivo es una capacidad agéntica. La fiabilidad del uso habitual corresponde a la madurez.

### Dónde ayuda la IA en las actividades del ciclo de vida

La IA puede ayudar en la fase de descubrimiento agrupando la demanda y detectando patrones emergentes en tickets y comentarios. En el diseño, puede resumir opciones y modelar impactos. Durante la construcción y la transición, puede redactar contenido, pruebas y notas de versión para que una persona las revise. En la operación, puede clasificar y priorizar incidencias, correlacionar eventos y predecir el deterioro antes de que lo adviertan los consumidores. La prestación y el soporte se benefician de copilotos que reúnen el contexto para los agentes. En cada caso, una persona identificada sigue siendo responsable de la decisión que afecta a los consumidores, los contratos o los registros.

Para cada actividad del ciclo de vida, indique qué ayuda ofrece la IA y qué decisión sigue correspondiendo a una persona. La IA prepara pruebas y borradores. Las personas asumen la responsabilidad de los compromisos y las excepciones.

### Automatización con salvaguardas, sin abdicar de la responsabilidad

La IA aplicada a lo largo de la cadena de valor funciona mejor con salvaguardas diseñadas: fuentes de datos autorizadas, umbrales de confianza, colas de revisión para resultados con baja confianza y registros de auditoría de las instrucciones, las fuentes y las acciones. La automatización debe empezar donde los errores sean poco costosos y reversibles, como en la elaboración de resúmenes, y ampliarse a medida que aumenten las pruebas. En el caso del minorista, se incorporaron resúmenes erróneos a los registros porque los borradores se añadían a tickets oficiales sin umbrales de revisión. Las salvaguardas convirtieron la misma herramienta, que suponía un riesgo, en una ayuda controlada con comprobaciones de calidad mediante muestreo.

Prefiera las opciones que combinen automatización con umbrales, revisión y auditoría. Descarte las opciones que eliminen la supervisión humana de las decisiones que afectan a los consumidores.

### La madurez de la IA aumenta con un uso habitual sujeto a gobernanza

El uso inmaduro de la IA prueba herramientas de forma aislada, sin reglas comunes para los datos, medidas de calidad ni una persona responsable. A medida que madura, el uso estandariza las herramientas autorizadas, forma al personal, mide la precisión y el tiempo ahorrado, y utiliza los errores para mejorar la calidad de los datos y las instrucciones. En un nivel de madurez más alto, las ayudas de IA forman parte de los flujos de valor habituales, con responsables, métricas y vías para gestionar incidentes cuando falla la propia ayuda. Por tanto, la madurez es una característica de la organización, no una versión del modelo. Comprar un modelo más potente no permite saltarse el trabajo de gobernanza y gestión de datos.

Evalúe las afirmaciones sobre la madurez a partir de pruebas de estándares, mediciones y responsabilidades asignadas. El éxito de una prueba piloto, por sí solo, no demuestra que exista un uso habitual maduro.

La verificación requiere una observación nueva, no el recuerdo del cambio que acaba de realizar. Vuelva a abrir el registro del ticket del copiloto de soporte del minorista y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además del resultado inmediato: una configuración guardada en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una comprobación rápida y fallar en la siguiente auditoría o ante el siguiente incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa del flujo de valor, confirme que la persona responsable y el recuento actual de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene una persona responsable. Anote la fuente exacta que ha consultado, la fecha y el campo que demuestra que el cambio se ha realizado correctamente, para que otra persona pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en pruebas, y las pruebas son lo que se valora en las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, el alcance y la restricción indicados.

## Cómo funciona en la práctica

Establezca salvaguardas para un copiloto de soporte en las distintas actividades del ciclo de vida de una operación de servicio minorista.

1. Haga un inventario, actividad por actividad, de dónde redacta, resume, clasifica o actúa el copiloto.
2. Establezca umbrales de confianza: acepte automáticamente solo los resultados reversibles y de bajo riesgo, y envíe los demás a una cola de revisión.
3. Exija enlaces a las fuentes en cada borrador para que los agentes puedan verificar o descartar rápidamente la sugerencia.
4. Muestree semanalmente los resultados revisados para comprobar su precisión y registre los errores según sus causas relacionadas con la calidad de los datos.
5. Amplíe la automatización paso a paso a medida que se mantengan la precisión observada mediante muestreo y el ahorro de tiempo.
6. Asigne al copiloto una persona responsable, una vía para gestionar incidentes y un interruptor de emergencia bajo la responsabilidad de una persona identificada.

```text
assist: ticket summary draft (source linked)
auto-accept: low risk, high confidence, reversible
review queue: low confidence or consumer affecting
measure: accuracy sample, minutes saved, error causes
guardrail: owner, audit log, kill switch
```

Recuerde este patrón: ayuda, umbral, pruebas. La IA puede asumir un ámbito más amplio cuando demuestra un rendimiento medido dentro de las salvaguardas, actividad por actividad. Este patrón también protege la cadena de valor: la operación y el soporte ganan rapidez con los resúmenes y la clasificación de incidencias, mientras que las personas identificadas siguen siendo responsables de las decisiones que modifican registros, compromisos o resultados para los consumidores.

| Actividad del ciclo de vida | Ejemplo de ayuda de IA | Control humano que se mantiene |
|---|---|---|
| Descubrir | Agrupar la demanda y detectar patrones emergentes de fallos | Decidir qué patrones se convierten en trabajo financiado |
| Diseñar y construir | Redactar especificaciones, pruebas y notas de versión | Aprobar el contenido antes de que se convierta en oficial |
| Operar y dar soporte | Clasificar y priorizar incidencias, correlacionar eventos y resumir registros | Asumir la responsabilidad de las decisiones para los consumidores y las excepciones |

## Errores habituales

- **Atribuir decisiones a los borradores.** Los resultados generativos proponen. Las personas responsables deciden.
- **Automatizar antes de medir.** La automatización sin mediciones amplía los errores con la misma eficacia que los aciertos.
- **Omitir los enlaces a las fuentes.** Los borradores que no se pueden verificar ralentizan a los agentes y contaminan los registros.
- **Considerar maduro el uso tras una prueba piloto.** La madurez requiere estándares, mediciones y responsables, no demostraciones.
- **Permitir que los agentes redacten registros oficiales sin comprobación.** Los registros de auditoría y los umbrales evitan que los registros se deterioren sin que nadie lo advierta.

## Enfoque del examen

- Defina la IA, la IA generativa, la IA agéntica y la madurez de la IA sin confundir sus respectivos ámbitos.
- Sitúe la ayuda de IA en la actividad adecuada del ciclo de vida e indique qué decisión sigue correspondiendo a una persona.
- Seleccione las salvaguardas: umbrales, colas de revisión, enlaces a las fuentes y registros de auditoría.
- Evalúe la madurez según el uso habitual sujeto a gobernanza y los resultados medidos, no según la compra de herramientas.

## Resumen

- el copiloto de soporte del minorista Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Términos básicos de IA utilizados en ITIL (Version 5)**: La inteligencia artificial abarca sistemas que realizan tareas cuyo contexto varía, como clasificar un ticket, predecir un fallo o resumir un registro.
- **Dónde ayuda la IA en las actividades del ciclo de vida**: La IA puede ayudar en la fase de descubrimiento agrupando la demanda y detectando patrones emergentes en tickets y comentarios.
- **Automatización con salvaguardas, sin abdicar de la responsabilidad**: La IA aplicada a lo largo de la cadena de valor funciona mejor con salvaguardas diseñadas: fuentes de datos autorizadas, umbrales de confianza, colas de revisión para resultados con baja confianza y registros de auditoría de las instrucciones, las fuentes y las acciones.
- **La madurez de la IA aumenta con un uso habitual sujeto a gobernanza**: El uso inmaduro de la IA prueba herramientas de forma aislada, sin reglas comunes para los datos, medidas de calidad ni una persona responsable.
- Cierre el ticket solo cuando una nueva comprobación confirme que se ha alcanzado el objetivo y las pruebas estén anotadas en el registro.
