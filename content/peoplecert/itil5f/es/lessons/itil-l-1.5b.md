---
id: itil-l-1.5b
exam: itil5f
lang: es
title: Clientes, usuarios, patrocinadores y socios
summary: Distinguir entre cliente, usuario, patrocinador y socio al tomar decisiones
  sobre las relaciones de servicio.
---

## Escenario

Una universidad implanta un servicio de computación para investigación que utilizan los doctorandos, que se financia con los presupuestos de las facultades, que patrocina el vicerrector adjunto y que se presta con un socio externo de servicios en la nube. Un cambio en la cuota de almacenamiento satisface al patrocinador, enfada a los usuarios intensivos y vulnera una cláusula de asistencia del socio que nadie leyó en voz alta. El responsable del servicio debe distinguir quién paga, quién utiliza, quién decide y quién presta el servicio, porque en la revisión del incidente se mezclan continuamente todas esas voces en una reunión tensa donde nadie asume una decisión.

## Qué necesita saber

### El cliente, el usuario y el patrocinador desempeñan funciones distintas

El usuario utiliza el servicio directamente y experimenta su calidad al realizar cada tarea. El cliente es la organización o el grupo que selecciona y financia el servicio, y evalúa su valor desde la perspectiva presupuestaria. El patrocinador impulsa la inversión y asume la responsabilidad organizativa de la decisión de seguir adelante. En una organización pequeña, una persona puede desempeñar los tres papeles. Sin embargo, en las organizaciones grandes suelen estar separados, y los escenarios del examen aprovechan deliberadamente esa distinción.

Pregúntese a quién corresponde la opinión que describe el escenario. Tanto la queja de un usuario por la lentitud como la preocupación de un cliente por el coste total pueden ser válidas, aunque requieran acciones distintas.

### Los socios y los proveedores prestan apoyo con condiciones distintas

Un proveedor proporciona bienes o servicios en virtud de un contrato con entregables definidos. Un socio trabaja en una relación de colaboración más estrecha para lograr un resultado compartido, a menudo con planificación conjunta y riesgos compartidos. Esta distinción afecta a las vías de escalamiento, la transparencia y los derechos de cambio. Tratar a un socio como a un proveedor distante dificulta la resolución conjunta de problemas, mientras que tratar a un proveedor como a un socio puede generar compromisos sin financiación.

Busque indicios en el lenguaje contractual del escenario. Los entregables definidos y las penalizaciones indican condiciones propias de un proveedor. Los objetivos y la planificación compartidos indican una relación de colaboración. La acción adecuada depende del tipo de relación real.

### El énfasis en cada papel cambia a lo largo del ciclo de vida

Las mismas personas pueden desempeñar los papeles de patrocinador, cliente y usuario, pero el énfasis cambia con el tiempo. Durante la inversión, el patrocinador y el cliente predominan en las decisiones sobre financiación y requisitos. Durante la operación, predominan los usuarios a través de su experiencia, adopción y comentarios. Los socios y proveedores mantienen sus respectivas posiciones contractuales en todo momento. La gestión de relaciones adapta sus foros y métricas al énfasis del momento, en lugar de tratar la relación como algo invariable desde la fecha de firma.

Relacione el papel predominante con la fase del ciclo de vida. Las preguntas sobre financiación corresponden a los patrocinadores; las preguntas sobre el valor cotidiano, a los usuarios.

### Influir en la compra no equivale a tener experiencia de uso

Los patrocinadores y los clientes determinan la demanda, la financiación y los criterios de aceptación. Los usuarios determinan el valor mediante su práctica diaria y sus comentarios. Una decisión que satisface al patrocinador pero dificulta las tareas de los usuarios acabará dando lugar a soluciones alternativas, compras al margen o una baja adopción. Por ello, la gestión de relaciones reúne evidencias de ambos niveles y explicita las concesiones cuando entran en conflicto, en vez de dejar que quien controle el presupuesto y alce más la voz decida sobre la experiencia de uso.

Cuando la satisfacción del patrocinador entra en conflicto con la experiencia de los usuarios, busque la opción que exponga ambas métricas y asigne la decisión sobre la concesión a la persona responsable. Pasar por alto a los usuarios sin comunicarlo propicia problemas de adopción.

La verificación requiere una observación reciente, no confiar en la memoria del cambio que acaba de realizarse. Vuelva a abrir el registro del ticket correspondiente a las partes interesadas del servicio de computación para investigación y compare en los mismos campos el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persista, además del resultado inmediato: un ajuste guardado en el lugar equivocado, un rol asignado al grupo incorrecto o un documento vinculado al registro de servicio erróneo pueden superar una revisión rápida y fallar en la siguiente auditoría o ante el siguiente incidente. Compruebe también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y el recuento actual de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local remita a la versión nueva y no a una copia descargada que ya no tenga responsable. Anote la fuente exacta consultada, la fecha y el campo que confirmó el resultado, para que otra persona pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia, y los exámenes premian la evidencia cuando dos opciones parecen útiles, pero solo una se ajusta al objetivo, el alcance y la limitación indicados.

## Cómo funciona en la práctica

Prepare el registro de decisiones de las partes interesadas para el cambio de la cuota de almacenamiento, de modo que cada papel quede reflejado según sus responsabilidades.

1. Registre el impacto para los usuarios en términos de tareas, e indique los grupos afectados y las soluciones alternativas que utilizan.
2. Registre el efecto en los costes para el cliente y la justificación del patrocinador en términos presupuestarios.
3. Indique qué cláusula del socio afecta al cambio y qué consentimiento o aviso exige.
4. Asigne la decisión sobre la concesión al responsable del servicio designado, con visibilidad para el patrocinador.
5. Elija medidas de mitigación para los usuarios antes de la fecha del cambio, no después de que las quejas alcancen su punto máximo.
6. Publique el registro para que en las revisiones posteriores pueda saberse qué criterio de cada papel motivó la decisión.

```text
users: doctoral candidates, task impact listed
customer: faculties, cost effect listed
sponsor: deputy vice chancellor, rationale recorded
partner: cloud provider, clause checked
decision owner: research service owner
```

El registro evita que se confundan los papeles durante una revisión tensa. La satisfacción del patrocinador sigue siendo una evidencia válida, pero no puede anular que los usuarios no puedan realizar sus tareas solo porque se exprese con más fuerza. Se leen las condiciones del socio antes de asumir compromisos. El responsable designado puede decidir abiertamente qué se prioriza y financiar medidas de mitigación mientras los usuarios aún confían en el servicio.

| Papel | Evalúa según | Derecho de decisión habitual |
|---|---|---|
| Usuario | Realización de tareas y experiencia | Informa, adopta y busca soluciones alternativas |
| Cliente | Valor de los resultados frente al coste | Selecciona y financia el servicio |
| Patrocinador | Adecuación estratégica y responsabilidad | Impulsa la inversión |
| Socio | Condiciones para lograr resultados conjuntos | Da su consentimiento conforme a las condiciones de colaboración |

## Errores habituales

- **Dejar que quien paga hable en nombre de los usuarios.** La aprobación presupuestaria no demuestra que las tareas cotidianas se realicen correctamente.
- **Dejar que los usuarios decidan por sí solos sobre las concesiones presupuestarias.** La experiencia importa, pero las decisiones de financiación corresponden a los papeles del cliente.
- **Ignorar las cláusulas del socio.** Las condiciones de colaboración también contienen reglas vinculantes sobre avisos y consentimientos.
- **Confundir al patrocinador con el responsable del servicio.** El patrocinador financia la decisión; el responsable del servicio asume el riesgo operativo.
- **Ocultar los conflictos.** Las concesiones que no se registran reaparecen más adelante como fallos de adopción y gastos al margen.

## Enfoque del examen

- Distinga entre usuario, cliente, patrocinador y proveedor o socio antes de valorar las evidencias.
- Relacione cada criterio del escenario con el papel autorizado para expresarlo.
- Exponga explícitamente los conflictos entre el patrocinador y los usuarios, y asigne la responsabilidad de decidir qué se prioriza.
- Compruebe las condiciones de colaboración o de suministro antes de comprometer fechas para los cambios.

## Resumen

- el registro de las partes interesadas del servicio de computación para investigación: parta del resultado indicado, nombre a la persona responsable y compruebe el registro que acredita el resultado.
- **El cliente, el usuario y el patrocinador desempeñan funciones distintas**: El usuario utiliza el servicio directamente y experimenta su calidad al realizar cada tarea.
- **Los socios y los proveedores prestan apoyo con condiciones distintas**: Un proveedor proporciona bienes o servicios en virtud de un contrato con entregables definidos.
- **El énfasis en cada papel cambia a lo largo del ciclo de vida**: Las mismas personas pueden desempeñar los papeles de patrocinador, cliente y usuario, pero el énfasis cambia con el tiempo.
- **Influir en la compra no equivale a tener experiencia de uso**: Los patrocinadores y los clientes determinan la demanda, la financiación y los criterios de aceptación.
- Cierre el ticket solo cuando una comprobación reciente confirme que se ha alcanzado el objetivo y la evidencia conste en el registro.
