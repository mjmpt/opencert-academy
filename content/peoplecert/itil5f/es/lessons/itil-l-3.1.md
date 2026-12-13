---
id: itil-l-3.1
exam: itil5f
lang: es
title: El ciclo de vida de productos y servicios
summary: Explicar el ciclo de vida, sus etapas y su uso iterativo en las decisiones
  de gestión.
---

## Escenario

Una autoridad de transporte gestiona un servicio de información al pasajero que comenzó como un proyecto piloto en una sola ciudad. Cinco años después, distintos proveedores suministran horarios, alertas, enlaces para la compra de billetes e información sobre accesibilidad, y ningún equipo sabe qué etapa del ciclo de vida del servicio viene a continuación. Un cambio importante de horarios obliga a publicar versiones cada semana, pero los incidentes graves siguen sujetos a un ciclo de planificación trimestral. La persona responsable del servicio debe mostrar el ciclo de vida completo, explicar dónde se aplica la iteración y dejar de tratar cada versión como si fuera un reinicio o una crisis.

## Lo que necesita saber

### Las etapas del ciclo de vida siguen la creación de valor, no las fechas del proyecto

El ciclo de vida de productos y servicios abarca desde la identificación de una necesidad hasta la mejora y la retirada, pasando por el diseño, la creación o adquisición, la transición, la operación, la prestación y el soporte. En la práctica, las etapas se solapan porque la información obtenida durante la operación puede dar lugar a un nuevo diseño mientras el servicio sigue funcionando. Las decisiones sobre compras, personal y gobernanza varían según la etapa, por lo que interpretarla mal conduce a aprobaciones y métricas inadecuadas. Un servicio estable necesita métricas de operación, mientras que una nueva oferta requiere datos que respalden la identificación de necesidades y el diseño.

Antes de valorar la urgencia, determine en qué etapa del ciclo de vida se encuentra la situación. Retirar un canal de alertas duplicado exige un tipo de decisión distinto al de analizar la demanda de un nuevo canal.

### La iteración tiene lugar dentro del ciclo de vida

Iterar significa repetir el trabajo de las etapas en ciclos cortos, utilizando la información recibida, en vez de completar cada etapa una sola vez en una secuencia larga. Es posible retomar la identificación de necesidades cuando llegan datos de operación. El diseño puede ajustarse a partir de las lecciones aprendidas durante la transición. El trabajo de creación puede avanzar en incrementos que los clientes prueban desde una fase temprana. La iteración no elimina etapas: las programa de forma repetida, a una escala acorde con el riesgo y la rapidez con que se recibe información. Las publicaciones semanales de horarios requieren ciclos internos rápidos dentro de un marco de operación estable.

Elija la iteración cuando la información llegue con frecuencia y los cambios sean fáciles de revertir. Elija un proceso de garantía más completo cuando el riesgo, la regulación o el coste de revertir los cambios sean elevados. En el examen, las opciones evalúan este criterio.

### La responsabilidad sobre el ciclo de vida perdura cuando terminan los proyectos

Los proyectos terminan, pero los productos y servicios perduran. El ciclo de vida necesita una persona responsable que mantenga la rendición de cuentas más allá de los límites de cada proyecto y que responda por la calidad de los resultados, la experiencia de los consumidores, el rendimiento de los proveedores y el momento de la retirada. Sin esa continuidad, cada proyecto optimiza su propio entregable y nadie se ocupa del servicio que envejece, de las soluciones provisionales que se acumulan ni de la decisión de retirarlo. La gestión del ciclo de vida asigna la visión a largo plazo a una función identificada, aunque la entrega se organice mediante proyectos temporales.

Pregúntese quién es responsable de la oferta cuando se cierra el proyecto. La falta de una persona responsable es precisamente el vacío que el concepto de ciclo de vida pretende evitar.

### El ciclo de vida evita que los servicios queden sin responsable

Los servicios quedan sin responsable cuando los equipos de desarrollo se disuelven al ponerlos en marcha y los equipos de operación heredan decisiones que no están documentadas. La gestión del ciclo de vida mantiene vinculados a la oferta, a lo largo de todas sus etapas, la responsabilidad, las métricas y los criterios de retirada. La mejora continua alimenta cada etapa, mientras que la gobernanza supervisa las transiciones entre etapas, donde aumentan los costes y los riesgos. La sostenibilidad también forma parte de este enfoque: retirar canales duplicados reduce al mismo tiempo los costes de los proveedores y la confusión de los usuarios.

Pregúntese qué etapa corresponde a la decisión actual y qué registro demuestra que la oferta se encuentra en ella. Si faltan datos sobre la etapa, el verdadero problema suele ser la responsabilidad, no la falta de esfuerzo.

La verificación requiere una observación reciente, no confiar en lo que se recuerda del cambio que acaba de realizar. Vuelva a abrir el registro del ticket correspondiente al mapa del ciclo de vida del servicio de información al pasajero y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe tanto la persistencia como el resultado inmediato: una configuración guardada en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden parecer correctos a primera vista y fallar en la siguiente auditoría o ante el próximo incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que la persona responsable y el recuento de pasos actual sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de prácticas, confirme que el procedimiento local enlace con la nueva versión y no con una copia descargada que ya no tiene responsable. Anote la fuente exacta consultada, la fecha y el campo que demuestra que la comprobación fue satisfactoria, de modo que otra persona pueda repetirla sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia. En el examen se valoran las respuestas respaldadas por evidencia cuando dos opciones parecen útiles, pero solo una se ajusta al objetivo, el alcance y la restricción indicados.

## Cómo funciona en la práctica

Trace el ciclo de vida del servicio de información al pasajero y establezca reglas de iteración para el cambio semanal de horarios.

1. Sitúe cada capacidad actual en la etapa de identificación de necesidades, diseño, adquisición o creación, transición, operación, prestación y soporte, o retirada.
2. Marque en el registro las capacidades que carezcan de una persona responsable o de métricas como riesgos del ciclo de vida.
3. Defina el ciclo de iteración semanal: comprobación de los datos de horarios, publicación de una versión pequeña, aviso a los usuarios y seguimiento de incidentes.
4. Defina un ciclo más lento para los cambios de accesibilidad y contratación que requieran garantías más completas.
5. Establezca criterios para retirar canales de alertas duplicados e indique los plazos de aviso a los consumidores.
6. Publique el mapa del ciclo de vida en el registro del servicio y revíselo en cada reunión trimestral de planificación.

```text
stages: discover, design, acquire/build, transition, operate/deliver/support, improve, retire
weekly loop: data check, small release, notice, watch
slow loop: accessibility, supplier terms, assurance
retire candidates: duplicate alert channels
owner: passenger information service owner
```

El mapa pone fin a la costumbre de reiniciar el trabajo. Los cambios semanales pasan a ser iteraciones planificadas dentro de la operación, en lugar de convertirse en crisis trimestrales. Las decisiones que requieren más tiempo mantienen su proceso de garantía. La responsabilidad sobre las etapas perdura aunque cambien los proveedores, porque el historial de la oferta queda en el registro y no depende de la memoria personal.

| Etapa del ciclo de vida | Decisión habitual | Evidencia necesaria |
|---|---|---|
| Identificación de necesidades y diseño | Definir el problema y la solución | Evidencia de la demanda y la viabilidad |
| Adquisición y creación | Desarrollar, comprar o asociarse | Pruebas de coste, riesgo y adecuación |
| Transición | Poner en funcionamiento la versión | Plan de preparación y reversión |
| Operación y soporte | Gestionar y mejorar el servicio | Métricas de resultados y experiencia |

## Errores habituales

- **Tratar el ciclo de vida como una cadena unidireccional.** La información recibida puede hacer que el trabajo vuelva legítimamente a etapas anteriores.
- **Aplicar el mismo ritmo de iteración a todo.** Los cambios de alto riesgo requieren garantías más completas que las correcciones de datos de horarios.
- **Disolver la responsabilidad al poner el servicio en marcha.** Los equipos de operación heredan costes y riesgos que los equipos de desarrollo deben ayudar a prevenir.
- **Ignorar la retirada.** Los canales duplicados consumen recursos y confunden a los usuarios hasta que alguien los retira.
- **Confundir las fechas del proyecto con las etapas.** Un hito del calendario no demuestra que el servicio esté listo para avanzar en su ciclo de vida.

## En qué se centra el examen

- Determine la etapa de la oferta antes de decidir qué decisión o métrica corresponde.
- Ajuste la velocidad de iteración a la frecuencia con que se recibe información y al coste de revertir los cambios.
- Mantenga vinculados la responsabilidad y los criterios de retirada en todas las etapas.
- Descarte las opciones de escenario que describan un ciclo de vida de un único recorrido.

## Resumen

- el mapa del ciclo de vida del servicio de información al pasajero Empiece por el resultado indicado, identifique a la persona responsable y compruebe el registro que demuestra el resultado.
- **Las etapas del ciclo de vida siguen la creación de valor, no las fechas del proyecto**: El ciclo de vida de productos y servicios abarca desde la identificación de una necesidad hasta la mejora y la retirada, pasando por el diseño, la creación o adquisición, la transición, la operación, la prestación y el soporte.
- **La iteración tiene lugar dentro del ciclo de vida**: Iterar significa repetir el trabajo de las etapas en ciclos cortos, utilizando la información recibida, en vez de completar cada etapa una sola vez en una secuencia larga.
- **La responsabilidad sobre el ciclo de vida perdura cuando terminan los proyectos**: Los proyectos terminan, pero los productos y servicios perduran.
- **El ciclo de vida evita que los servicios queden sin responsable**: Los servicios quedan sin responsable cuando los equipos de desarrollo se disuelven al ponerlos en marcha y los equipos de operación heredan decisiones que no están documentadas.
- Cierre el ticket solo cuando una comprobación reciente confirme que se ha alcanzado el objetivo y la evidencia conste en el registro.
