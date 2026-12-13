---
id: itil-l-4.4b
exam: itil5f
lang: es
title: Métricas de la cadena de valor y sus indicadores
summary: Explique los indicadores de la cadena de valor que demuestran el flujo, los
  resultados y la mejora.
---

## Escenario

Una entidad hipotecaria mide a cada equipo por su producción local: solicitudes tramitadas, llamadas atendidas y documentos reclamados. El tiempo total desde la solicitud hasta la oferta sigue siendo de cuarenta días, el retrabajo circula entre equipos y quienes solicitan una hipoteca abandonan el proceso, que describen como silencioso. La responsable de calidad propone indicadores de cadena que sigan una solicitud de principio a fin: tiempo de flujo, corrección a la primera, demora en las transferencias, éxito de los resultados y coste por oferta satisfactoria, revisados conjuntamente cada mes.

## Qué necesita saber

### Los indicadores de flujo revelan el comportamiento del sistema

El tiempo de flujo mide el tiempo transcurrido desde que entra la demanda hasta que se entrega el resultado. La corrección a la primera cuenta los elementos que superan cada transferencia sin ser devueltos. La demora en las transferencias aísla el tiempo de espera entre actividades del tiempo de trabajo dedicado a ellas. En conjunto, estos indicadores localizan colas y retrabajos que las cifras de producción local ocultan. En el caso hipotecario, los equipos rápidos aún pueden formar parte de una cadena lenta cuando los documentos esperan días entre ellos.

Dé prioridad al tiempo de flujo integral frente a la suma de los tiempos de tramitación locales. En las cadenas de valor administrativas, la espera suele representar la mayor parte del tiempo transcurrido.

### Los indicadores de resultados evitan el fracaso disfrazado de actividad

La tasa de finalización, la calidad de los resultados y la experiencia de quienes reciben el servicio muestran si la actividad generó valor. El coste por resultado satisfactorio evita celebrar un procesamiento barato de elementos que después fracasan. La tasa de abandono refleja el criterio de quienes reciben el servicio mediante su comportamiento. Un conjunto de indicadores sin medidas de resultados recompensa a los departamentos por desplazar el trabajo de un lado a otro mientras quienes solicitan una hipoteca esperan en silencio.

Combine cada indicador de productividad con uno de resultados. La velocidad sin éxito es movimiento, no progreso.

### Los árboles de indicadores conectan las medidas de los equipos con los resultados

Los indicadores de actividad individual inducen a error cuando no están vinculados a los resultados. Un árbol de indicadores conecta medidas del equipo, como la frecuencia de despliegue o el tiempo hasta la primera respuesta, con resultados del servicio, como la finalización de tareas, las puntuaciones de experiencia y el coste por resultado. Cada nivel explica el siguiente, de modo que se hacen visibles cuanto antes las mejoras locales que perjudican los resultados. Las personas responsables de cada nivel revisan conjuntamente su rama y la rama de resultados.

Siga cualquier indicador hacia arriba. Si no puede vincularse con un resultado para quienes reciben el servicio, mide movimiento, no progreso.

### Revise los indicadores por pares, nunca de forma aislada

La revisión por pares evita las distorsiones habituales. Los indicadores de velocidad se leen junto a los de calidad, el coste junto a los resultados y la actividad junto a la experiencia. Así, una mejora conseguida a costa del indicador asociado no puede pasar inadvertida. Las reuniones de revisión que presentan una sola cifra destacada enseñan a los equipos a optimizar esa cifra. Las que presentan pares equilibrados, con objetivos y tendencias, enseñan a optimizar el servicio. Adoptar el hábito de emparejar indicadores cuesta poco y cambia el comportamiento en cuestión de semanas.

No acepte nunca un indicador presentado sin su contrapartida equilibradora. Pregunte qué podría estar perjudicando la cifra destacada sin que se vea.

### Los conjuntos de indicadores necesitan equilibrio y responsables

Un conjunto útil de indicadores de cadena equilibra flujo, calidad, resultados, coste y experiencia; asigna una persona responsable a cada indicador y establece una cadencia de revisión que permita actuar basándose en pruebas. Un exceso de indicadores dispersa la atención, mientras que un único indicador principal invita a manipular las cifras. En las reuniones de revisión se deben analizar los indicadores en conjunto, rastrear las variaciones hasta las transferencias y asignar las mejoras a los eslabones de la cadena, no solo al esfuerzo de los equipos.

En las opciones del examen, elija el conjunto equilibrado de indicadores con responsables identificados en lugar de la única cifra impresionante. La resistencia a la manipulación es una característica de diseño, no una consideración posterior.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizar. Vuelva a abrir el registro del ticket correspondiente al conjunto de indicadores de la cadena hipotecaria y compare en los mismos campos el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además de verificar el resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado superarán una revisión rápida, pero fallarán en la siguiente auditoría o ante el siguiente incidente. Compruebe también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro de quien recibe el servicio sigue apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que la persona responsable y el recuento actual de pasos siguen coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunta a la nueva versión y no a una copia descargada que ya no tiene responsable. Anote la fuente exacta que consultó, la fecha y el campo que demostró el éxito, para que una persona revisora pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en pruebas, y las pruebas son lo que premian las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Elabore el conjunto de indicadores de la cadena hipotecaria y realice la primera revisión mensual a partir del seguimiento de una solicitud.

1. Siga de principio a fin cincuenta solicitudes recientes y registre el tiempo de flujo por actividad y transferencia.
2. Cuente las devoluciones y el retrabajo en cada transferencia e indique la causa del defecto con palabras sencillas.
3. Calcule el coste por oferta satisfactoria, incluido el trabajo de seguimiento que absorben los equipos de llamadas.
4. Añada pruebas sobre la experiencia de quienes solicitan una hipoteca: puntos de abandono, quejas por falta de comunicación y comentarios de las encuestas.
5. Asigne una persona responsable a cada indicador y acuerde el umbral que activa una acción a nivel de cadena.
6. Realice una revisión mensual y financie primero la solución de la mayor demora en una transferencia, antes de aumentar la capacidad local.

```text
flow time: application to offer elapsed days
handoff delay: waiting between activities
first time correctness: pass without return
outcome cost: total cost per successful offer
experience: abandonment and silence complaints
```

El conjunto de indicadores cambia la conversación: pasa del esfuerzo de los equipos al comportamiento de la cadena. Quienes solicitan una hipoteca experimentan un único flujo, así que la entidad ahora gestiona un único flujo. La solución de la mayor demora recibe financiación antes que la contratación local porque las pruebas muestran que la espera, y no el trabajo, es lo que más influye en los cuarenta días. El coste por oferta satisfactoria impide que el retrabajo barato se presente como eficiencia.

| Familia de indicadores | Pregunta a la que responde | Señal hipotecaria |
|---|---|---|
| Flujo | ¿Cuánto se tarda de principio a fin? | Cuarenta días, con predominio de la espera |
| Calidad | ¿Cuánto se devuelve? | Retrabajo entre equipos |
| Resultados y coste | ¿Qué se consigue y a qué coste? | Coste por oferta satisfactoria |
| Experiencia | ¿Qué experiencia ofrece? | Abandono y quejas por falta de comunicación |

## Errores habituales

- **Sumar los tiempos de tramitación locales.** Ese cálculo omite las colas entre actividades.
- **Celebrar solo la productividad.** Desplazar elementos de un lado a otro aún puede impedir que se alcance el resultado.
- **Usar un único indicador principal.** Las medidas aisladas invitan a manipular las cifras y ocultan la pérdida de calidad.
- **Revisar indicadores sin responsables.** Las variaciones sin responsable se convierten en comentarios mensuales.
- **Ignorar el abandono.** Quienes solicitan una hipoteca manifiestan su opinión sobre la experiencia antes de que los responsables lean las encuestas.

## Enfoque del examen

- Mida conjuntamente el tiempo de flujo, la demora en las transferencias y la corrección a la primera.
- Combine la productividad con los resultados y el coste por resultado satisfactorio.
- Equilibre flujo, calidad, coste y experiencia con responsables identificados para cada indicador.
- Financie la solución de la mayor demora de la cadena antes de añadir capacidad local.

## Resumen

- el conjunto de indicadores de la cadena hipotecaria Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Los indicadores de flujo revelan el comportamiento del sistema**: El tiempo de flujo mide el tiempo transcurrido desde que entra la demanda hasta que se entrega el resultado.
- **Los indicadores de resultados evitan el fracaso disfrazado de actividad**: La tasa de finalización, la calidad de los resultados y la experiencia de quienes reciben el servicio muestran si la actividad generó valor.
- **Los árboles de indicadores conectan las medidas de los equipos con los resultados**: Los indicadores de actividad individual inducen a error cuando no están vinculados a los resultados.
- **Revise los indicadores por pares, nunca de forma aislada**: La revisión por pares evita las distorsiones habituales.
- **Los conjuntos de indicadores necesitan equilibrio y responsables**: Un conjunto útil de indicadores de cadena equilibra flujo, calidad, resultados, coste y experiencia, asigna una persona responsable a cada indicador y establece una cadencia de revisión que permita actuar basándose en pruebas.
- Cierre el ticket solo cuando una comprobación reciente confirme el objetivo y las pruebas estén anotadas en el registro.
