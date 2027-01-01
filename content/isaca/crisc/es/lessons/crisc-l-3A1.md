---
id: crisc-l-3A1
exam: crisc
lang: es
title: "Elegir entre las opciones de respuesta al riesgo"
summary: "Explica las cuatro opciones de respuesta al riesgo (aceptar, evitar, mitigar, compartir o transferir), cómo cada una cambia la probabilidad o el impacto y cómo los dueños registran la elección y su riesgo residual."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief Un sistema de farmacia pierde el flujo de parches del proveedor

Un grupo hospitalario regional opera su farmacia de pacientes internados en una aplicación de dispensación cuyo proveedor dejará de emitir parches en ocho semanas. El equipo clínico dice que la aplicación es esencial hasta que un reemplazo entre en producción el próximo año. El equipo de seguridad estima que un componente expuesto a internet sin parche daría a un atacante una probabilidad moderada de llegar a los registros de pacientes. La entrada del registro de riesgos tiene una puntuación alta, ninguna respuesta registrada y una fecha de revisión que ya pasó dos veces. La directora de seguridad de la información pide al profesional de riesgos que lleve una decisión al comité de riesgos, no otra puntuación.

:::

## Las cuatro opciones sobre la mesa

Una respuesta al riesgo es la acción que una organización elige para llevar un riesgo dentro de su apetito. NIST describe la respuesta al riesgo como aceptar, evitar, mitigar, compartir o transferir el riesgo. ISACA usa la misma familia de opciones: evitación, aceptación, mitigación y compartición o transferencia. Las etiquetas son cortas, y ahí empieza gran parte de la confusión. Dos equipos pueden escribir "mitigar" en el registro mientras proponen trabajos muy distintos con costos muy distintos.

Comience por nombrar la opción con precisión. La aceptación significa que la organización elige convivir con el riesgo tal como está, con la decisión tomada por alguien que tiene la autoridad y el presupuesto para absorber la pérdida. La evitación elimina la actividad o el activo que crea el riesgo. La mitigación agrega controles que reducen la probabilidad o el impacto. La compartición o transferencia mueve parte de la consecuencia financiera a otra parte, normalmente mediante un seguro o un contrato. Transferir no es sinónimo de arreglar el problema, y aceptar no es sinónimo de no hacer nada.

El esquema también ubica las opciones de respuesta al riesgo junto a la propiedad del riesgo y de los controles. Ese emparejamiento importa. Una opción solo es real cuando un dueño nombrado aceptó el trabajo, el costo y el riesgo restante. Un plan de respuesta sin dueño es una sugerencia en un documento.

## Qué cambia realmente cada opción

Cada opción actúa sobre una parte distinta de la ecuación de riesgo. La probabilidad baja cuando un control bloquea una ruta que usaría un atacante o un error. El impacto baja cuando un control limita cuántos datos, tiempo o dinero se pierden. La evitación elimina la ruta por completo al detener la actividad. La transferencia cambia quién paga después del evento; rara vez cambia la probabilidad de que el evento ocurra.

| Opción | Qué cambia | Evidencia típica | Error frecuente |
|---|---|---|---|
| Evitar | Elimina la actividad, el activo o la conexión | Registro de retiro, servicio deshabilitado, proyecto cancelado | Llamar pausa a una evitación cuando el riesgo vuelve el próximo trimestre |
| Mitigar | Reduce la probabilidad o el impacto mediante controles | Descripción del control, resultado de la prueba, fecha de implementación | Tratar un plan en papel como un control implementado |
| Compartir o transferir | Mueve parte de la consecuencia financiera | Póliza de seguro, cláusula contractual, acuerdo de servicio | Suponer que el contrato también transfiere la responsabilidad |
| Aceptar | Registra una elección informada de asumir el riesgo | Aceptación firmada, monto, autoridad, fecha de revisión | Registrar la aceptación porque nadie tuvo tiempo de actuar |

Lea la última columna como un conjunto de pruebas. Si una respuesta no produce evidencia en la tercera columna, no se ejecutó. El registro de riesgos puede mostrar una decisión, pero la decisión no cambió la exposición de la organización.

## Un ejemplo trabajado: el servidor de nómina sin soporte

Un equipo de nómina opera una aplicación en un servidor que pierde el soporte del proveedor en 60 días. La aplicación guarda datos de cuentas bancarias de 4,200 empleados. El equipo lista cuatro respuestas candidatas y les pone precio.

1. Reemplazar el sistema operativo del servidor y conservar la aplicación. El costo es de 90 días de esfuerzo de ingeniería, así que terminaría alrededor de un mes después de que acabe el soporte aunque el trabajo empiece ahora; el proveedor confirma que la aplicación funciona en la plataforma más nueva.
2. Aislar el servidor en un segmento de gestión sin acceso a internet y restringir los inicios de sesión a un host de salto. El costo es de dos semanas de trabajo de red más monitoreo continuo.
3. Mover el procesamiento de nómina a un proveedor de servicios administrados que acepta el riesgo de la plataforma en su contrato. El costo es un aumento del 22 por ciento en las tarifas anuales.
4. Aceptar el riesgo durante los 60 días hasta que el proyecto de reemplazo entregue, con copias de seguridad diarias y un proceso manual de nómina como respaldo.

El equipo compara las opciones con tres preguntas: ¿la opción cambia la probabilidad o el impacto?, ¿cuánto cuesta? y ¿qué riesgo residual queda? La opción 2 reduce la probabilidad pero deja el código sin parche, así que el riesgo residual es menor, no cero. La opción 3 transfiere parte de la responsabilidad contractual, pero el hospital aún debe verificar los controles del proveedor y mantener sus propias comprobaciones de calidad de datos. La opción 1 elimina la plataforma sin soporte, pero termina después de la fecha de fin de soporte incluso si el trabajo comienza ahora. La opción 4 es una aceptación con fecha, un respaldo compensatorio y un proceso alternativo. Es una opción legítima solo si el dueño del riesgo la firma y el comité acepta la exposición por un período definido.

Una comparación simple de pérdida esperada puede ayudar al comité a ver la disyuntiva. Si la exposición anualizada a pérdida se estima en 180,000 y la mitigación cuesta 60,000 con una exposición residual esperada de 50,000, la mitigación parece atractiva solo por costo. Las cifras son estimaciones, no hechos, así que registre los supuestos junto a ellas. La decisión sigue siendo un juicio sobre el apetito, la continuidad del servicio y la credibilidad de las estimaciones.

## Quién tiene autoridad para elegir

La persona que posee el riesgo tiene la autoridad y la responsabilidad de la decisión. Un dueño del control puede implementar un control, y un gerente de proyecto puede programar el trabajo, pero ninguno puede aceptar un riesgo en nombre de la organización a menos que esa autoridad le haya sido asignada. Por eso un registro de respuestas debe mostrar tres nombres: el dueño del riesgo que decide, el dueño del control que ejecuta y el aprobador que confirma la aceptación cuando el riesgo restante sigue por encima de la tolerancia.

Para el servidor de nómina, el director de operaciones de nómina posee el servicio y los datos. El gerente de infraestructura posee el control de aislamiento. El comité de riesgos revisa la aceptación porque la exposición cruza un umbral fijado por la alta gerencia. Si el comité descubre después que el aislamiento nunca se probó, el problema no es que la opción fuera incorrecta. El problema es que no se verificó la ejecución.

## Registrar la elección en el registro de riesgos

Una entrada útil del registro responde seis preguntas sin una reunión. ¿Cuál es el riesgo? ¿Qué opción se eligió? ¿Quién posee la decisión y el trabajo? ¿Cuál es la fecha objetivo? ¿Cuál es el riesgo residual esperado? ¿Cuándo lo revisará el dueño otra vez?

Escriba la opción como una acción, no como una etiqueta. "Mitigar" no le dice nada a un lector. "Aislar el servidor en el segmento de gestión y restringir los inicios de sesión al host de salto antes del 15 de marzo" le dice al lector qué cambiará y cuándo. Agregue la evidencia que lo probará, como una revisión de reglas de firewall o una muestra de registros del host de salto. Agregue el respaldo si la fecha se retrasa. El registro es un documento de decisiones, así que un revisor futuro debería poder ver qué se sabía en ese momento.

El glosario de ISACA describe la respuesta al riesgo como una combinación de evitación, aceptación, compartición o transferencia y mitigación elegida para que el riesgo residual quede dentro de los límites de apetito, sujeto al presupuesto disponible. La palabra combinación es deliberada. Las respuestas reales suelen mezclar opciones: aislar el servidor ahora, comprar un seguro cibernético para la exposición restante y programar el reemplazo de la plataforma. Registre cada parte con su propio dueño y fecha.

## Riesgo residual y la próxima revisión

El riesgo residual es lo que queda después de implementar la respuesta. No es la puntuación que alguien esperaba cuando se aprobó el proyecto. Para el servidor de nómina, el control de aislamiento reduce la probabilidad, pero la aplicación sin parche aún tiene vulnerabilidades que un insider decidido o un administrador comprometido podría explotar. La puntuación residual debe reflejar esa ruta. Si la tolerancia de la organización a la pérdida de datos de nómina es menor que la puntuación residual, la aceptación no está disponible en ese nivel. El comité debe elegir una opción más fuerte, fijar una ventana de aceptación más corta o cambiar el diseño del servicio.

Las fechas de revisión son parte de la respuesta. Una aceptación que vence en 60 días necesita una entrada de calendario, un revisor nombrado y un disparador para lo que ocurre si el reemplazo se retrasa. Una mitigación necesita una fecha de verificación, porque un control instalado no es lo mismo que un control que funciona. Incorpore la revisión al registro en lugar de confiar en la memoria.

:::predict El comité de riesgos acepta un servidor de nómina sin parche durante 60 días y registra la decisión. En la semana tres el proyecto de reemplazo se retrasa dos trimestres. El servidor sigue aislado. ¿Qué debe hacer el profesional de riesgos?

Llevar la aceptación de vuelta al dueño del riesgo y al comité antes de que termine la ventana de 60 días. Las condiciones que sustentaban la decisión cambiaron: la exposición ahora dura mucho más que el período aceptado, y la fecha de reemplazo que justificaba la aceptación ya no es creíble. El profesional debe presentar el riesgo residual actual, el costo del reemplazo original de la plataforma y cualquier opción interina. Extender una aceptación es una decisión nueva, no una edición administrativa de la anterior.

:::

:::exam-lens Elegir una opción de respuesta y justificar la elección

Una opción de respuesta al riesgo debe elegirse y justificarse en una situación concreta, y las opciones deben distinguirse por lo que cambia cada una. Un escenario puede describir a un dueño del riesgo que quiere aceptar exposición sin autoridad, un contrato confundido con una transferencia total o un plan de mitigación sin evidencia de ejecución. Separe la opción de la etiqueta: pregunte qué cambia, quién decide y qué riesgo residual queda. Confusiones comunes incluyen tratar la aceptación como ausencia de acción, tratar la transferencia como eliminación de la responsabilidad y tratar la evitación como una pausa temporal. Otra trampa es elegir una respuesta sin comprobar si el riesgo restante queda dentro del apetito y la tolerancia declarados.

:::

:::warning La aceptación necesita una firma y una fecha

Una aceptación registrada en un registro sin el nombre del dueño del riesgo, el monto o nivel aceptado y una fecha de vencimiento no es una decisión. Es una brecha en el registro que parece un control. Antes de cerrar una respuesta como aceptada, compruebe que la persona que firmó tiene autoridad para asumir la pérdida, que la aceptación cubre un período definido y que hay una revisión programada. Si falta cualquiera de las tres cosas, mantenga el elemento abierto.

:::

## Vuelta a la cola de farmacia

El profesional lleva cuatro opciones al comité de riesgos con costos, estimaciones residuales y dueños. El comité elige el aislamiento ahora, aprueba un reemplazo de plataforma financiado para el próximo trimestre y firma una aceptación de 60 días para la exposición restante. El registro muestra la decisión, el dueño del control, la fecha de aceptación y la fecha de revisión. La puntuación no desapareció. La organización ahora sabe qué parte del riesgo eligió cargar, por cuánto tiempo y quién responde si la elección falla.
