---
id: itil-l-1.5
exam: itil5f
lang: es
title: Relaciones de servicio y funciones de las partes interesadas
summary: Explique las relaciones de servicio y las funciones que asumen la responsabilidad
  dentro de ellas.
---

## Escenario

Un grupo hospitalario fusiona los equipos de TI de tres clínicas en una única organización de servicios. El superusuario de cada clínica sigue llamando a su técnico de confianza, el responsable financiero pregunta quién aceptó un cambio arriesgado durante el fin de semana y el gestor de cuenta de un proveedor insiste en que el gestor del contrato causó un retraso que nadie puede rastrear. La nueva directora de servicios necesita que las funciones estén claras y resistan la presión: quién presta el servicio, quién lo consume, quién lo patrocina, quién lo suministra y quién responde del resultado cuando una decisión afecta a todos los grupos a la vez.

## Lo que necesita saber

### Una relación de servicio conecta funciones en un mismo flujo

Una relación de servicio conecta a un proveedor de servicios, un consumidor del servicio y, a menudo, a proveedores y socios que respaldan la oferta. El valor fluye cuando cada función cumple su parte y la información circula entre ellas. La relación se gestiona como un activo y un riesgo: la confianza y el conocimiento crecen con una buena gestión, mientras que la opacidad y las soluciones alternativas se acumulan cuando se descuida. Los fallos en las relaciones suelen manifestarse primero como decisiones lentas y falta de pruebas.

Ante un escenario, enumere las funciones presentes y la contribución que corresponde a cada una. La mayoría de los problemas en las relaciones se explican por contribuciones ausentes, no por malas intenciones.

### Las funciones de las partes interesadas tienen deberes distintos

Los consumidores utilizan el servicio y evalúan los resultados. Los proveedores prestan y respaldan el servicio. Los suministradores aportan bienes o servicios en virtud de un acuerdo. Los patrocinadores financian y asumen la responsabilidad a nivel organizativo. Las funciones de relación con el negocio hacen de enlace entre el proveedor y el consumidor, mientras que los propietarios del servicio responden de los resultados de un servicio concreto. Una persona puede desempeñar varias funciones, pero confundirlas por escrito dificulta rastrear las decisiones.

Asocie cada acción de un escenario con la función autorizada para llevarla a cabo. Un suministrador puede informar de un defecto, pero solo el propietario del servicio designado puede aceptar una solución alternativa que cambie el riesgo para el consumidor.

### La gestión de las relaciones equilibra intereses divergentes

Los proveedores optimizan el margen y el esfuerzo. Los consumidores optimizan los resultados y los costes. Los patrocinadores optimizan la rentabilidad de la inversión. Estos intereses se solapan, pero rara vez coinciden, por lo que las relaciones requieren una gestión activa: revisiones del servicio, diálogo sincero sobre el rendimiento y planes de mejora conjuntos. La gestión de las relaciones hace aflorar los conflictos pronto, antes de que se conviertan en disputas contractuales o en una desvinculación silenciosa. En las relaciones colaborativas, las partes planifican juntas y comparten la responsabilidad de los resultados. Esto solo funciona cuando cada parte puede expresar sus limitaciones con claridad.

Busque revisiones, planes conjuntos y conversaciones abiertas sobre las limitaciones como indicios de una relación gestionada. El silencio suele indicar que las divergencias no se están gestionando.

### La gestión de las relaciones es un trabajo activo

Las buenas relaciones requieren acuerdos explícitos, revisiones periódicas, escalados sinceros y medidas compartidas. Las expectativas sobre resultados, costes, riesgos y periodicidad de las revisiones deben quedar registradas, no depender de la memoria personal. Cuando cambian las expectativas, también debe actualizarse el registro de la relación. Esta gestión activa evita que cada parte mantenga su propia versión de la verdad y que las reuniones se conviertan en negociaciones sobre los hechos.

Prefiera una periodicidad breve de revisión y pruebas compartidas de los resultados a una representación anual del contrato. Las pequeñas correcciones frecuentes cuestan menos que descubrir una vez al año que cada parte entendía algo distinto.

La verificación requiere una observación reciente, no el recuerdo del cambio que acaba de realizarse. Vuelva a abrir el registro de la incidencia para consultar el mapa de funciones de las clínicas fusionadas y compare el valor anterior, la acción realizada y el valor posterior en los mismos campos. Compruebe tanto la persistencia como el resultado inmediato: una configuración guardada en el lugar equivocado, una función asignada al grupo incorrecto o un documento vinculado al registro de servicio equivocado pueden superar una comprobación superficial y fallar en la siguiente auditoría o incidencia. Compruebe también los elementos relacionados. Si se ha modificado un registro de proveedor, confirme que el registro del consumidor del servicio sigue apuntando al contrato vigente. Si se ha modificado un mapa de flujo de valor, confirme que el propietario y los recuentos actuales de pasos siguen coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunta a la nueva versión y no a una copia descargada que ya no tiene propietario. Anote la fuente exacta que consultó, la fecha y el campo que confirmó el resultado, para que otra persona pueda repetir la comprobación sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en pruebas, y las pruebas son lo que se valora en las opciones del examen cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, el alcance y la limitación indicados.

## Cómo funciona en la práctica

Prepare el mapa de funciones del servicio de las clínicas fusionadas y compárelo con el cambio del fin de semana que está en disputa.

1. Enumere una sola vez cada grupo como consumidor, proveedor, suministrador, patrocinador o propietario del servicio para este servicio.
2. Escriba la contribución mensual que corresponde a cada función, incluida la información y las decisiones.
3. Identifique al propietario del servicio que acepta el riesgo para el consumidor en los cambios y las soluciones alternativas.
4. Registre quién financia, quién suministra y a quién hay que consultar antes de realizar trabajos durante el fin de semana.
5. Establezca la periodicidad de las revisiones y las medidas compartidas de resultados que consultarán ambas partes.
6. Publique el mapa en el registro del servicio y vincule a él la decisión sobre el cambio en disputa.

```text
service: clinic workplace and scheduling support
consumer: clinic users and managers
provider: merged IT service organisation
supplier: device and network vendors
owner: named service owner accepts risk
```

El mapa pone fin a la costumbre de acudir al técnico de confianza porque deja visible la vía de responsabilidad. Las conversaciones informales siguen siendo útiles para pedir consejo, pero las decisiones se tramitan mediante funciones designadas. La pregunta financiera sobre el cambio del fin de semana obtiene una respuesta rastreable porque la aceptación del riesgo corresponde a una función, no a quien estuviera presente en la reunión.

| Función | Contribución principal | Confusión habitual |
|---|---|---|
| Consumidor | Utiliza el servicio y evalúa el resultado | Se confunde con quien lo financia |
| Proveedor | Presta y respalda el servicio | Se confunde con quien acepta el riesgo |
| Suministrador | Aporta los elementos contratados | Se confunde con el propietario del servicio |
| Propietario del servicio | Responde del resultado y de las decisiones sobre riesgos | Queda diluido entre quienes prestan ayuda |

## Errores habituales

- **Permitir que las relaciones personales sustituyan a las funciones.** Acudir siempre a los mismos contactos dificulta la supervisión y deja sin pruebas.
- **Confundir al suministrador con el proveedor.** Los elementos contratados no responden del resultado para el consumidor.
- **Ocultar quién acepta el riesgo.** Las decisiones de fin de semana requieren una función designada que haya aceptado el riesgo para el consumidor.
- **No dejar por escrito las expectativas.** Las versiones privadas de la verdad afloran como disputas durante las incidencias.
- **Revisar solo una vez al año.** La desviación gradual se vuelve costosa antes de que la revisión anual la detecte.

## Enfoque del examen

- Enumere las funciones de proveedor, consumidor, suministrador, patrocinador y propietario antes de valorar cualquier acción.
- Asigne la aceptación del riesgo a la función de propietario del servicio, no a quien hable más alto.
- Trate los registros de las relaciones como activos gestionados con periodicidad de revisión y medidas compartidas.
- Descarte las decisiones tomadas por canales informales cuando el escenario haga hincapié en la trazabilidad.

## Resumen

- el mapa de funciones de las clínicas fusionadas Empiece por el resultado indicado, identifique al propietario y compruebe el registro que demuestra el resultado.
- **Una relación de servicio conecta funciones en un mismo flujo**: Una relación de servicio conecta a un proveedor de servicios, un consumidor del servicio y, a menudo, a proveedores y socios que respaldan la oferta.
- **Las funciones de las partes interesadas tienen deberes distintos**: Los consumidores utilizan el servicio y evalúan los resultados.
- **La gestión de las relaciones equilibra intereses divergentes**: Los proveedores optimizan el margen y el esfuerzo.
- **La gestión de las relaciones es un trabajo activo**: Las buenas relaciones requieren acuerdos explícitos, revisiones periódicas, escalados sinceros y medidas compartidas.
- Cierre la incidencia solo cuando una nueva comprobación confirme que se ha cumplido el objetivo y las pruebas estén anotadas en el registro.
