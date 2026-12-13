---
id: itil-l-5.2
exam: itil5f
lang: es
title: Mapeo y gestión del flujo de valor
summary: Explicar la finalidad del mapeo y la gestión, la relación entre ambos y los
  elementos de un mapa útil.
---

## Escenario

Tras un invierno de esperas en camillas, el equipo de altas de un hospital dibuja su flujo en una pizarra. El esquema muestra doce pasos y tres colas, pero nadie registra los tiempos, los responsables ni dónde se devuelven los informes de alta para corregirlos. Dos meses después, el cartel está desactualizado y las esperas se producen en otro punto. El responsable de operaciones retoma el trabajo correctamente: mapea el estado actual con tiempos medidos para cada paso, acuerda el estado futuro y, después, gestiona semanalmente el flujo según métricas para que el mapa siga siendo una herramienta útil y no un mero adorno en la pared.

## Lo que necesita saber

### El mapeo hace que el flujo sea visible y medible

El mapeo del flujo de valor registra los pasos que sigue una demanda, las colas entre esos pasos, los traspasos y el tiempo que se tarda en cada paso o se espera en él. Un buen mapa mide por separado el tiempo de trabajo y el tiempo de espera, porque las esperas suelen dominar el tiempo total de flujo y quedan ocultas en los traspasos. También señala los ciclos de retrabajo, en los que la falta de información hace que el trabajo retroceda. Su finalidad es mejorar la calidad de las decisiones: los esfuerzos de mejora se dirigen a la restricción medida, en lugar de a la queja más insistente.

Evalúe un mapa según si registra los tiempos, las colas y los responsables. Un diagrama de cajas sin mediciones es una opinión, no un mapa del estado actual.

### La gestión mantiene la mejora del flujo después del mapa

La gestión del flujo de valor es la disciplina continua que revisa las métricas de flujo, elimina bloqueos y ajusta el flujo a medida que cambian la demanda y la capacidad. El mapeo responde a dónde estamos ahora y adónde queremos llegar. La gestión responde a cómo funciona el flujo esta semana, qué ha cambiado y qué restricción debe abordarse a continuación. Los equipos que mapean una vez y nunca gestionan suelen ver cómo la restricción se desplaza a otro paso mientras sus mejoras siguen dirigidas al anterior.

Elija la opción que hable de gestión cuando el escenario incluya revisiones semanales, cuellos de botella que se desplazan o un mapa que ha dejado de reflejar la realidad.

### Elementos de un mapa útil del flujo de valor

Un mapa útil muestra el evento desencadenante, cada paso en secuencia, el responsable de cada paso, el tamaño de las colas o los tiempos de espera, los tiempos de trabajo, los traspasos y sus tasas de fallo, y la medida del resultado al final. Señala los pasos facilitadores y los proveedores externos con el mismo cuidado que los pasos internos. Las fechas y las fuentes de datos son importantes, porque un mapa dibujado de memoria en enero puede llevar a tomar decisiones equivocadas en junio. El último elemento es el conjunto de medidas: tiempo de flujo, rendimiento, tasa de retrabajo y calidad del resultado.

Cuando una opción del examen enumere los elementos del mapa, prefiera el conjunto completo: pasos, responsables, esperas, traspasos, retrabajo y métricas de resultados, cada uno vinculado a una fuente de datos.

### El diseño del estado futuro sigue la restricción medida

Una vez medido el estado actual, el equipo diseña un estado futuro que aborda el bloque que constituye la restricción, lo protege con criterios de entrada y límites de trabajo, y especifica la mejora esperada en el tiempo de flujo. Los cambios pequeños y reversibles, probados en el flujo real, dan mejor resultado que los grandes rediseños elaborados en talleres. Cada cambio del estado futuro tiene un responsable y una fecha de revisión, lo que convierte el mapa de análisis en gestión. El caso del alta hospitalaria solo mejoró cuando se midió y corrigió la calidad de los informes en el paso de planta, reduciendo las devoluciones que volvían a llenar la cola.

Vincule cada afirmación sobre el estado futuro con un valor medido del estado actual. Los beneficios no medidos son esperanzas, y en los exámenes rara vez se premian las esperanzas por encima de las pruebas.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizarse. Vuelva a abrir el registro de la incidencia del flujo de altas hospitalarias y compare el valor anterior, la acción realizada y el valor posterior en los mismos campos. Compruebe que el cambio persiste, además de verificar el resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado superarán una revisión superficial, pero fallarán en la siguiente auditoría o incidencia. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio sigue apuntando al contrato vigente. Si ha cambiado un mapa del flujo de valor, confirme que el responsable y los recuentos actuales de pasos siguen coincidiendo con el panel del equipo. Si se ha actualizado una guía de prácticas, confirme que el procedimiento local apunta a la nueva versión y no a una copia descargada que ya no tiene responsable. Registre la fuente exacta que ha consultado, la fecha y el campo que demuestra que el resultado es correcto, para que un revisor pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en una respuesta respaldada por pruebas. Las pruebas son lo que premian las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, el alcance y la restricción indicados.

## Cómo funciona en la práctica

Elabore un mapa del estado actual del proceso de alta hospitalaria y, después, diseñe y gestione el estado futuro.

1. Siga veinte altas recientes de principio a fin y mida cada paso y cada cola a partir de los registros del sistema.
2. Añada al mapa los responsables, el número de fallos en los traspasos y los motivos de las devoluciones de cada paso.
3. Publique el estado actual, desglosando el tiempo de flujo en tiempo de trabajo y tiempo de espera para cada paso.
4. Diseñe el estado futuro en torno al bloque de espera más largo y establezca criterios de entrada para ese paso.
5. Asigne la responsabilidad del flujo y establezca una revisión semanal que mida el tiempo de flujo, el rendimiento y el retrabajo.
6. Actualice el mapa después de cada cambio para que la siguiente decisión sobre la restricción se base en mediciones recientes.

```text
trigger: decision to discharge
steps: summary, pharmacy, transport, bed release (owners recorded)
measure per step: work minutes, queue minutes, bounce back rate
outcome measures: total flow time, discharges per day, readmission watch
review: weekly, stream owner accountable
```

Observe cómo estos elementos convierten un cartel en un instrumento. Los responsables permiten actuar sobre los pasos, las mediciones de espera dejan al descubierto la verdadera restricción y el ritmo de gestión semanal mantiene el mapa actualizado a medida que esta se desplaza. Esta relación es importante para el examen: el mapeo diagnostica y la gestión mantiene las mejoras. Los escenarios que elogian un ejercicio puntual de mapeo, pero nunca revisan el flujo, describen una gestión incompleta del flujo de valor.

| Elemento del mapa | Qué registrar | A qué pregunta responde |
|---|---|---|
| Pasos y responsables | Secuencia y equipo o proveedor responsable | ¿Adónde va el trabajo y quién es responsable de cada paso? |
| Tiempos y colas | Tiempo de trabajo, tiempo de espera y tamaño de la cola en cada paso | ¿En qué punto se acumula realmente el tiempo de flujo? |
| Traspasos y retrabajo | Número de fallos y motivos de devolución | ¿En qué punto se pierde calidad entre pasos? |
| Medidas de resultados | Tiempo de flujo, rendimiento y calidad del resultado | ¿Está mejorando el flujo para el consumidor? |

## Errores habituales

- **Dibujar los pasos sin mediciones.** Las esperas ocultan el tiempo de flujo, por lo que los mapas sin mediciones desvían los esfuerzos.
- **Mapear una vez y no volver a gestionar.** Las restricciones se desplazan, por lo que el cartel pronto describe la situación del trimestre anterior.
- **Eliminar los picos al calcular promedios.** El comportamiento de las colas en los periodos de mayor actividad determina el tiempo de flujo, no los promedios de los periodos tranquilos.
- **Rediseñarlo todo de una vez.** Pruebe los cambios en la restricción medida, aprenda y luego amplíelos.
- **Omitir a los proveedores del mapa.** Los traspasos externos determinan los tiempos de espera y las tasas de devolución reales.

## Enfoque del examen

- Indique la finalidad del mapeo del flujo de valor: hacer visible el flujo mediante mediciones.
- Indique la finalidad de la gestión del flujo de valor: revisar y ajustar el flujo de forma continua.
- Enumere los elementos del mapa y relacione cada uno con la decisión que permite tomar.
- Prefiera eliminar restricciones medidas antes que exhortar de forma genérica a trabajar más rápido.

## Resumen

- el flujo de altas hospitalarias: Empiece por el resultado indicado, identifique al responsable y compruebe el registro que demuestra el resultado.
- **El mapeo hace que el flujo sea visible y medible**: El mapeo del flujo de valor registra los pasos que sigue una demanda, las colas entre esos pasos, los traspasos y el tiempo que se tarda en cada paso o se espera en él.
- **La gestión mantiene la mejora del flujo después del mapa**: La gestión del flujo de valor es la disciplina continua que revisa las métricas de flujo, elimina bloqueos y ajusta el flujo a medida que cambian la demanda y la capacidad.
- **Elementos de un mapa útil del flujo de valor**: Un mapa útil muestra el evento desencadenante, cada paso en secuencia, el responsable de cada paso, el tamaño de las colas o los tiempos de espera, los tiempos de trabajo, los traspasos y sus tasas de fallo, y la medida del resultado al final.
- **El diseño del estado futuro sigue la restricción medida**: Una vez medido el estado actual, el equipo diseña un estado futuro que aborda el bloque que constituye la restricción, lo protege con criterios de entrada y límites de trabajo, y especifica la mejora esperada en el tiempo de flujo.
- Cierre la incidencia solo cuando una comprobación reciente confirme que se ha cumplido el objetivo y las pruebas queden registradas.
