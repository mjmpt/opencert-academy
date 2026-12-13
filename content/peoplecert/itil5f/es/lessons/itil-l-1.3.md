---
id: itil-l-1.3
exam: itil5f
lang: es
title: Ofertas de servicio e interacciones de servicio
summary: Explicar las ofertas de servicio y las interacciones que conectan al proveedor,
  al consumidor y a los socios.
---

## Escenario

Un equipo de instalaciones e informática presta apoyo a un servicio compartido de impresión e identidad para oficinas regionales. Los responsables de oficina se quejan de que los tickets van pasando de un equipo a otro, mientras que el proveedor afirma que su contrato solo cubre los dispositivos. Los usuarios sufren problemas al iniciar sesión, bloqueos de cuentas e impresoras que fallan durante la semana de nóminas. El propietario del servicio debe describir la oferta en términos que permitan actuar a cada parte e indicar quién presta qué, quién consume qué y en qué traspasos se puede perder tiempo o responsabilidad.

## Qué necesita saber

### Una oferta define el valor y los límites

Una oferta de servicio es el conjunto definido de capacidades y resultados que se pone a disposición de un consumidor, con límites explícitos. Una descripción útil de la oferta indica quién es el consumidor, cuál es el resultado, qué capacidades incluye, qué excluye y en qué condiciones se materializa el valor. Los límites son importantes porque un contrato que solo cubre dispositivos y un resultado integral en el lugar de trabajo son ofertas distintas, con costes diferentes. La mayoría de las disputas sobre responsabilidades empiezan con una descripción imprecisa de la oferta.

Redacte la oferta de modo que una persona recién incorporada pueda decidir si una solicitud está dentro del alcance. Si dos lectores razonables llegan a respuestas opuestas, hace falta otra frase que aclare el límite, no otra reunión.

### Las interacciones crean y consumen valor

El valor se materializa mediante interacciones. El proveedor ofrece capacidades, el consumidor las aplica a su propio trabajo y los socios pueden aportar elementos intermedios. Cada interacción puede aportar claridad o generar fricción: un formulario de solicitud claro ayuda, un restablecimiento repetido de contraseña hace perder confianza y un retraso del proveedor sin comunicar interrumpe la cadena. Las interacciones de servicio incluyen solicitudes, incidentes, cambios, asesoramiento y el propio uso; por eso, el registro del servicio debe mostrar el recorrido que realmente sigue el usuario.

Trace los traspasos, no solo el estado final. Que los tickets vayan pasando de un equipo a otro es un fallo de interacción, aunque cada equipo acabe realizando bien su tarea. La solución adecuada corrige el traspaso o designa a su responsable.

### Las ofertas se preparan para responder a una necesidad del consumidor

Una oferta de servicio se diseña en torno a una necesidad del consumidor, no al catálogo interno del proveedor. El empaquetado determina qué capacidades se ofrecen juntas, cuáles son extras opcionales y cuáles debe aportar el propio consumidor. Un buen empaquetado permite alcanzar el resultado con un conjunto coherente de acciones, bienes y derechos de acceso. Un empaquetado deficiente obliga a los consumidores a ensamblar el servicio a partir de elementos sueltos y después culpar al proveedor cuando el resultado conjunto está incompleto. En los escenarios del examen se evalúa este aspecto preguntando quién es responsable del resultado ensamblado cuando sus componentes proceden de varios proveedores.

Evalúe el empaquetado por la integridad del resultado para el consumidor, no por lo ordenado que parezca el catálogo del proveedor.

### Consumidor y proveedor son funciones, no edificios

Un mismo equipo puede actuar como proveedor hacia niveles superiores y como consumidor hacia niveles inferiores. Un servicio de oficina consume servicios de red e identidad y, a su vez, proporciona resultados para el lugar de trabajo a la plantilla. Esta perspectiva basada en funciones evita confusiones cuando los equipos internos se facturan, financian o dependen unos de otros. Las funciones también aclaran quién puede aceptar riesgos, quién evalúa la experiencia y a quién hay que consultar antes de un cambio. Los edificios y los nombres de los departamentos cambian; las funciones dentro de una interacción concreta siguen siendo útiles.

En un escenario, determine las funciones de cada parte para esa interacción antes de evaluar una acción. El proveedor es proveedor para la reparación de dispositivos y, al mismo tiempo, consumidor de credenciales de acceso; cada función conlleva responsabilidades distintas.

La verificación requiere una observación nueva, no confiar en la memoria del cambio que acaba de realizar. Vuelva a abrir el registro del ticket para la descripción de la oferta compartida para el lugar de trabajo y compare, en los mismos campos, el valor anterior, la acción realizada y el valor posterior. Compruebe también que el cambio persiste, además de verificar el resultado inmediato: un ajuste guardado en el lugar equivocado, una función asignada al grupo incorrecto o un documento vinculado desde el registro de servicio equivocado pueden pasar una revisión rápida y fallar en la siguiente auditoría o ante el siguiente incidente. Revise también los elementos relacionados. Si ha cambiado un registro de proveedor, confirme que el registro del consumidor del servicio siga apuntando al contrato vigente. Si ha cambiado un mapa de flujo de valor, confirme que el responsable y el recuento actual de pasos sigan coincidiendo con el tablero del equipo. Si se ha actualizado una guía de práctica, confirme que el procedimiento local apunte a la nueva versión y no a una copia descargada que ya no tiene responsable. Anote la fuente exacta que ha consultado, la fecha y el campo que demuestra que la comprobación se ha superado, para que una persona revisora pueda repetirla sin pedirle que vuelva a iniciar sesión. Este hábito convierte una respuesta plausible en evidencia, y las opciones del examen premian la evidencia cuando dos respuestas parecen útiles, pero solo una se ajusta al objetivo, al alcance y a la restricción indicados.

## Cómo funciona en la práctica

Redacte la descripción de la oferta y el recorrido de interacción para el servicio compartido del lugar de trabajo y, después, compruébelos frente al fallo durante la semana de nóminas.

1. Indique el grupo de consumidores, el resultado y las condiciones mensuales en las que ese resultado es más importante.
2. Enumere las capacidades incluidas y las dos exclusiones más discutidas con palabras sencillas.
3. Trace el recorrido de la solicitud desde el usuario de oficina hasta el centro de servicio, el equipo de identidad, el equipo de red y el proveedor.
4. Asigne a cada traspaso un responsable identificado y especifique la evidencia que acompaña al ticket.
5. Convierta un tipo de ticket que va pasando de un equipo a otro en un único recorrido con un responsable claro y un plazo para la escalación.
6. Publique la descripción donde puedan leerla tanto quienes solicitan el servicio como los proveedores, y vincúlela desde el registro de servicio.

```text
offering: workplace sign in and printing for regional offices
consumer outcome: staff work without access delay
included: identity support, print repair, guided requests
excluded: personal device repair (separate offering)
handoff owner: service desk for user facing path
```

La descripción resuelve la disputa con el proveedor al separar la reparación de dispositivos del resultado más amplio para el lugar de trabajo. El responsable del traspaso se ocupa del recorrido del usuario, aunque los equipos especializados realicen las reparaciones. Los escenarios del examen valoran esta separación porque muestra dónde recae la responsabilidad sin negar que los socios realizan tareas reales dentro del servicio.

| Elemento | Pregunta a la que responde | Fallo cuando falta |
|---|---|---|
| Límites de la oferta | ¿Qué se incluye y qué se excluye? | Disputas sobre el alcance y tickets que van pasando de un equipo a otro |
| Recorrido de interacción | ¿Cómo se transmite el valor? | En los traspasos se pierde evidencia y tiempo |
| Perspectiva de las funciones | ¿Quién presta el servicio y quién lo consume en este caso? | La responsabilidad se atribuye según los edificios |

## Errores habituales

- **Redactar una oferta sin exclusiones.** Parece que todo está incluido, así que cada fallo acaba siendo culpa de otra persona.
- **Representar los equipos, pero no los traspasos.** Los equipos pueden parecer completos mientras se desmorona el recorrido del usuario entre ellos.
- **Tratar los departamentos como funciones.** Un equipo puede prestar un servicio y consumir otro durante la misma semana.
- **Permitir que el proveedor defina el resultado para el usuario.** Una cláusula sobre dispositivos no cubre la experiencia al iniciar sesión ni las exigencias de la semana de nóminas.
- **Dejar la descripción en una presentación.** Publíquela en el registro del servicio, donde quienes solicitan el servicio puedan actuar conforme a ella.

## Enfoque del examen

- Indique el consumidor, el resultado, las inclusiones y las exclusiones antes de evaluar cuestiones sobre el alcance.
- Siga el recorrido de interacción cuando el escenario describa tickets que van pasando de un equipo a otro o pérdida de evidencia.
- Determine las funciones de proveedor y consumidor para cada interacción, no según el organigrama de los departamentos.
- Elija al responsable del traspaso frente al equipo especializado más cercano.

## Resumen

- la descripción de la oferta compartida para el lugar de trabajo. Empiece por el resultado indicado, nombre al responsable y compruebe el registro que demuestra el resultado.
- **Una oferta define el valor y los límites**: Una oferta de servicio es el conjunto definido de capacidades y resultados que se pone a disposición de un consumidor, con límites explícitos.
- **Las interacciones crean y consumen valor**: El valor se materializa mediante interacciones.
- **Las ofertas se preparan para responder a una necesidad del consumidor**: Una oferta de servicio se diseña en torno a una necesidad del consumidor, no al catálogo interno del proveedor.
- **Consumidor y proveedor son funciones, no edificios**: Un mismo equipo puede actuar como proveedor hacia niveles superiores y como consumidor hacia niveles inferiores.
- Cierre el ticket solo cuando una comprobación nueva confirme que se ha cumplido el objetivo y la evidencia conste en el registro.
