---
id: itil-l-5.1
exam: itil5f
lang: es
title: 'Flujos de valor: principales, habilitadores y complejidad'
summary: Defina los flujos de valor, distinga los flujos principales de los habilitadores
  y aplique el pensamiento de complejidad al diseño del flujo de trabajo.
---

## Escenario

Una entidad prestamista intenta reducir los tiempos de aprobación pidiendo al equipo de crédito que trabaje más deprisa. Los tiempos apenas cambian, porque los retrasos se producen al solicitar documentos, en las colas del sistema y en los traspasos ajenos al equipo. La persona responsable de la mejora representa el trabajo como un flujo de valor: los pasos que sigue una solicitud desde el primer contacto hasta la decisión, además de los flujos de apoyo que proporcionan datos, acceso y comprobaciones especializadas. Solo entonces quedan visibles los pasos que limitan el flujo, y solo entonces puede la entidad mejorarlo en lugar de limitarse a exigir más al personal.

## Lo que necesita saber

### Un flujo de valor sigue un resultado de principio a fin

Un flujo de valor es la secuencia de actividades que lleva una demanda concreta, como una solicitud de préstamo o la resolución de un incidente, desde el desencadenante hasta el resultado para un consumidor. Los pasos pueden corresponder a varios equipos, proveedores y sistemas automatizados, por lo que el flujo atraviesa límites organizativos que los planes de proyecto y las listas de tareas de los equipos suelen ocultar. Representar el flujo permite ver dónde espera el trabajo, dónde se repite y dónde se toma dos veces una decisión. La unidad de análisis es todo el recorrido hasta obtener valor, no la tarea más activa de un equipo.

Cuando un escenario mencione una cola, un traspaso o trabajo repetido entre equipos, piense en un flujo de valor. Sin visibilidad del flujo, la rapidez local suele trasladar el retraso en vez de eliminarlo.

### Los flujos principales crean el resultado y los habilitadores los respaldan

Un flujo de valor principal proporciona el resultado que ha solicitado el consumidor, como dar de alta a un cliente o restablecer un servicio. Los flujos de valor habilitadores proporcionan lo que necesitan los flujos principales para funcionar, como comprobaciones de identidad, preparación de datos, entrega de proveedores o capacidad de la plataforma. Los flujos habilitadores son importantes porque los retrasos del flujo principal suelen originarse en un flujo de apoyo que nadie mide. Distinguir ambos tipos evita un error habitual: optimizar los pasos principales visibles mientras un paso de apoyo limita silenciosamente todo el flujo.

Clasifique cada paso preguntándose si el consumidor notaría directamente su ausencia. Los pasos cuya falta percibiría el consumidor son principales. Los pasos que alimentan otros pasos son habilitadores.

### El pensamiento de complejidad cambia la gestión de los flujos de trabajo

El pensamiento de complejidad considera el flujo de valor como un sistema en el que los pequeños cambios pueden tener efectos desiguales, la información de retorno llega tarde y una misma intervención puede dar resultados distintos en contextos diferentes. En situaciones complejas, la predicción detallada da paso a ciclos breves de retroalimentación, lotes pequeños, colas visibles y comprobaciones frecuentes de los resultados. Los equipos prueban un cambio, observan su efecto en todo el flujo y se adaptan. Por eso, la gestión de flujos de valor combina la representación con la medición continua, en vez de tratar el mapa como un artefacto de proyecto puntual.

Cuando un escenario destaque la imprevisibilidad, la interdependencia o los efectos que aparecen lejos del cambio que los provocó, opte por el lenguaje de la retroalimentación y la adaptación en lugar de los planes detallados a largo plazo.

### Optimice el flujo antes de optimizar sus pasos

Mejorar un solo paso puede dejar intacto el tiempo total de flujo si la limitación está en otro lugar. Por tanto, la optimización del flujo empieza por la espera más larga, el traspaso que más se repite o el paso al que la demanda vuelve con mayor frecuencia por falta de información. A continuación, la capacidad, los límites del trabajo en curso y unos criterios de entrada claros para cada paso protegen la mejora. En el escenario, la entidad prestamista mejoró el flujo cuando empezó a comprobar que los documentos estuvieran completos desde el inicio, un paso a cargo de un flujo habilitador, en vez de pedir al equipo de crédito que aprobara más deprisa.

Priorice las mejoras según su efecto en el tiempo total de flujo y en la calidad del resultado. Un paso con mucha actividad local, pero que no limita el flujo, rara vez es el mejor primer objetivo.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizarse. Vuelva a abrir el registro del ticket del flujo de aprobación del préstamo y compare en los mismos campos el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además del resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una revisión rápida y fallar en la siguiente auditoría o ante el próximo incidente. Compruebe también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que la persona responsable y el número actual de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de prácticas, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tenga responsable. Anote la fuente exacta consultada, la fecha y el campo que demostró que la comprobación fue satisfactoria, para que otra persona pueda repetirla sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia, y la evidencia es lo que premian las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, el alcance y la limitación indicados.

## Cómo funciona en la práctica

Represente el flujo de aprobación del préstamo e indique los pasos principales, los habilitadores, las esperas y los ciclos de repetición del trabajo.

1. Enumere el desencadenante, el resultado para el consumidor y todos los pasos desde el primer contacto hasta la decisión.
2. Clasifique cada paso como principal o habilitador e indique el equipo responsable o proveedor de cada uno.
3. Registre el tiempo medio de espera y de trabajo por paso a partir de casos recientes, no solo de estimaciones.
4. Marque los traspasos en los que el trabajo vuelve por falta de información y cuente cuántas veces ocurre por cada cien casos.
5. Identifique el bloque de mayor retraso total y pruebe un cambio allí antes de modificar otros pasos.
6. Vuelva a medir el tiempo de flujo de principio a fin tras el cambio y revise el mapa semanalmente.

```text
stream: loan application to decision
core steps: intake, assessment, decision, offer
Enabling steps: identity data, document service, credit bureau feed
largest delay block: document chase between intake and assessment
first change: completeness checklist at entry
```

El ejemplo funciona porque el primer cambio se aplica a un paso habilitador que privaba al flujo principal de lo necesario. El enfoque de flujo de valor encuentra ese tipo de causa siguiendo la demanda, no el organigrama. También explica por qué el pensamiento de complejidad es pertinente: la información de retorno sobre el tiempo de flujo llega después de procesar lotes de casos, por lo que los equipos necesitan ciclos breves de medición y disciplina para cambiar una limitación cada vez.

| Tipo de flujo | Finalidad | Medida de mejora habitual |
|---|---|---|
| Flujo de valor principal | Proporciona de principio a fin el resultado para el consumidor | Eliminar las esperas y la repetición del trabajo entre pasos |
| Flujo de valor habilitador | Proporciona datos, acceso o capacidad a los pasos principales | Mejorar la calidad de entrada y los plazos de respuesta del proveedor |
| Gestión de flujos de valor | Mantiene la medición y la mejora continua del mapa | Revisar las métricas de flujo y ajustar una limitación cada vez |

## Errores habituales

- **Optimizar equipos ocupados en vez del flujo.** El tiempo total solo se reduce cuando mejora el bloque que limita el flujo.
- **Tratar el mapa como un cartel.** Un mapa sin mediciones queda desactualizado en pocas semanas y lleva a elegir mal las mejoras.
- **Ignorar los flujos habilitadores.** Los pasos de apoyo suelen fijar el límite de capacidad del flujo principal.
- **Predecir con detalle fijo un flujo complejo.** En situaciones complejas, los ciclos breves de retroalimentación superan a las previsiones a largo plazo.
- **Añadir capacidad en todas partes.** La capacidad adicional fuera del punto que limita el flujo aumenta los costes sin mejorar el flujo.

## Enfoque del examen

- Defina en una frase cada uno de estos conceptos: flujo de valor, flujo de valor principal y flujo de valor habilitador.
- Justifique el uso de ciclos breves de retroalimentación y lotes pequeños mediante el pensamiento de complejidad.
- Identifique el paso del flujo que causa un retraso, incluidos los pasos habilitadores.
- Distinga la evidencia obtenida al representar el flujo de las acciones de gestión cuando un escenario combine ambas.

## Resumen

- el flujo de aprobación del préstamo Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Un flujo de valor sigue un resultado de principio a fin**: Un flujo de valor es la secuencia de actividades que lleva una demanda concreta, como una solicitud de préstamo o la resolución de un incidente, desde el desencadenante hasta el resultado para un consumidor.
- **Los flujos principales crean el resultado y los habilitadores los respaldan**: Un flujo de valor principal proporciona el resultado que ha solicitado el consumidor, como dar de alta a un cliente o restablecer un servicio.
- **El pensamiento de complejidad cambia la gestión de los flujos de trabajo**: El pensamiento de complejidad considera el flujo de valor como un sistema en el que los pequeños cambios pueden tener efectos desiguales, la información de retorno llega tarde y una misma intervención puede dar resultados distintos en contextos diferentes.
- **Optimice el flujo antes de optimizar sus pasos**: Mejorar un solo paso puede dejar intacto el tiempo total de flujo si la limitación está en otro lugar.
- Cierre el ticket solo cuando una comprobación reciente confirme que se ha cumplido el objetivo y la evidencia quede registrada.
