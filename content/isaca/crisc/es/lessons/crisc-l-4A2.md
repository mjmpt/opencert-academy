---
id: crisc-l-4A2
exam: crisc
lang: es
title: "Hojas de ruta de tecnología y arquitectura empresarial: del estado objetivo a la secuencia financiada"
summary: "Muestra cómo la arquitectura empresarial describe el estado actual y el objetivo, cómo una hoja de ruta de tecnología secuencia la transición y dónde un profesional de riesgos prueba ambos en busca de brechas, dependencias y evidencia."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief La hoja de ruta de medidores de Riverton Water Authority

La junta de Riverton Water Authority aprobó un estado objetivo para los datos de medidores: las lecturas pasan de una transferencia nocturna de archivos a una plataforma en la nube gestionada, y la facturación pasa a una versión compatible. El equipo de arquitectura produjo un plano de una página. La hoja de ruta enumera dos líneas, migrar a la nube y reemplazar la facturación, con fechas en los próximos dos años presupuestarios. No contiene inventario de las interfaces actuales, ni dependencia de la actualización de la red de campo, ni punto de control de riesgos. La junta pregunta al profesional de riesgos si la hoja de ruta está lista para aprobar financiamiento.

:::

## Dos artefactos, dos trabajos

La arquitectura empresarial y la hoja de ruta de tecnología responden preguntas distintas. El glosario de ISACA define la arquitectura empresarial como una declaración del diseño central sobre el que descansan los sistemas de negocio de una organización y sus componentes. Declara cómo está construida la organización y cómo debería estarlo. Una hoja de ruta es un plan secuenciado para pasar del estado actual al estado objetivo.

El glosario define la gestión del cambio como una disciplina amplia y prospectiva para guiar a una organización desde donde está hoy hasta el estado al que quiere llegar. Una hoja de ruta es donde esa transición se vuelve concreta: qué cambios ocurren primero, qué depende de qué, quién financia cada etapa y cuándo la organización decide continuar, pausar o cambiar de dirección.

Confundir ambos crea fallas predecibles. Un diagrama de arquitectura se trata como un plan, así que nadie pregunta quién hace el trabajo ni cuándo. Una hoja de ruta se trata como una lista de compras, así que las dependencias y las brechas del estado actual nunca aparecen. El profesional de riesgos los mantiene separados y verifica que la hoja de ruta cierre las brechas que identifica la arquitectura.

## Qué contiene realmente la arquitectura empresarial

Una arquitectura empresarial describe más que un diagrama de red. Cubre los procesos de negocio que dependen de la tecnología, los datos que usan esos procesos, las aplicaciones que mueven los datos y la infraestructura que los aloja. También declara los principios y estándares que restringen las decisiones de diseño.

| Capa de arquitectura | Pregunta que responde | Ejemplo de Riverton |
|---|---|---|
| Negocio | ¿Qué proceso y resultado dependen de este sistema? | Lectura de medidores, facturación y atención al cliente |
| Datos | ¿Qué datos se mueven, quién es su dueño y cuánto tiempo se conservan? | Lecturas de medidores, saldos de cuentas, historial de consumo |
| Aplicación | ¿Qué aplicaciones intercambian datos y mediante qué interfaz? | Recolección en campo, facturación, pasarela de pagos |
| Tecnología | ¿Qué plataformas, redes y modelos de alojamiento los soportan? | Red de campo, servidor de transferencia de archivos, plataforma en la nube objetivo |

La arquitectura debe mostrar el estado actual y el objetivo, con la brecha entre ambos. Un estado objetivo sin inventario del estado actual es un boceto. No puede decir a la hoja de ruta qué interfaces se deben retirar, qué datos se deben migrar ni qué controles ya existen y se pueden reutilizar.

Una prueba útil es pedir el artefacto que responde cada capa. Si la capa de negocio no puede nombrar al dueño del proceso, la hoja de ruta priorizará trabajo de tecnología sin una decisión de negocio. Si la capa de datos no puede nombrar al dueño y la regla de retención, el plan de migración llevará obligaciones desconocidas a la nueva plataforma.

## Una hoja de ruta es una secuencia de decisiones

Una hoja de ruta de tecnología organiza el cambio en horizontes de tiempo, normalmente una ventana de corto plazo, una ventana intermedia y una vista más larga. Los horizontes no son una promesa de que cada elemento recibirá financiamiento. Muestran orden, dependencias y los puntos de decisión en los que se confirman el financiamiento y el alcance.

Construya la hoja de ruta en una secuencia que mantenga visible la lógica:

1. Establecer el estado actual, incluido el inventario de activos, las interfaces, los contratos y las brechas de control conocidas.
2. Confirmar el estado objetivo y los principios de arquitectura que lo restringen.
3. Enumerar las brechas entre el estado actual y el objetivo, luego agruparlas en iniciativas con un resultado medible.
4. Mapear dependencias, incluidos trabajo de campo, entrega de proveedores, migración de datos, capacitación y aviso regulatorio.
5. Ubicar las iniciativas en horizontes y marcar la puerta de decisión donde se aprueban el financiamiento o el alcance.
6. Agregar los puntos de control de riesgos, la evidencia requerida en cada puerta y el dueño que acepta el riesgo residual.
7. Fijar una cadencia de revisión para que la hoja de ruta cambie cuando cambien los supuestos o las amenazas.

La hoja de ruta no es un cronograma con cada tarea. Es una herramienta de decisión. Un plan de proyecto responde cómo se entregará una iniciativa. Una hoja de ruta responde por qué esta iniciativa va antes que aquella, qué debe ser cierto antes de que empiece y qué sabrá la organización en la próxima puerta.

## Dónde entra el riesgo en la hoja de ruta

COBIT describe una orientación de gobernanza que ayuda a una empresa a alinear los objetivos de gobernanza con las prioridades de negocio y a diseñar un sistema de gobernanza en torno a sus objetivos, riesgos y necesidades únicos. Esa es la prueba para una hoja de ruta: ¿la secuencia sirve a las prioridades de negocio y refleja los riesgos que esta organización realmente carga?

NIST SP 800-39 describe un único programa que abarca toda la organización y coordina cómo maneja el riesgo de seguridad de la información, junto con una forma estructurada pero flexible de llevar a cabo ese trabajo. La hoja de ruta es un lugar natural para conectar el programa con la entrega. Cada iniciativa debe llevar el riesgo que aborda, el riesgo que introduce y la evidencia que mostrará si el tratamiento funcionó.

El profesional de riesgos busca cuatro cosas aquí. Primero, si la hoja de ruta está ligada al registro de riesgos y al perfil de riesgo, no solo a un calendario de renovación de tecnología. Segundo, si las dependencias incluyen terceros y compromisos de cadena de suministro. Tercero, si retirar un sistema antiguo incluye retención de datos, eliminación de accesos y cierre de contratos. Cuarto, si la hoja de ruta crea un nuevo riesgo de concentración, como mover varios servicios a un proveedor en la misma ventana.

## Ejemplo trabajado: la hoja de ruta de medidores de Riverton

El profesional de riesgos pide al equipo de arquitectura agregar el inventario del estado actual y el mapa de dependencias. La hoja de ruta revisada tiene cuatro iniciativas y dos puertas que aparecen como puntos de control de riesgos.

| Horizonte | Iniciativa | Brecha abordada | Dependencia | Puerta y evidencia |
|---|---|---|---|---|
| Corto plazo | Reemplazar la transferencia nocturna de archivos por una interfaz gestionada | Sin monitoreo, reintento manual | Actualización de la red de campo | Prueba de integridad de datos e informe de conciliación antes del retiro |
| Corto plazo | Retirar el servidor de transferencia antiguo | Sistema operativo sin soporte | Interfaz en vivo durante dos semanas consecutivas | Puerta 1: retirar solo después de dos semanas consecutivas de lecturas estables de la interfaz; registrar eliminación de accesos y sanitización de medios |
| Intermedio | Migrar la facturación a una versión compatible | El soporte del proveedor termina el próximo año | Interfaz estable, entorno de pruebas listo | Prueba de reversión y muestra de exactitud de facturación antes de aprobar el cambio |
| Largo plazo | Mover los datos de medidores a la plataforma en la nube | Límites de capacidad y resiliencia | Contrato, integración de identidad, revisión de residencia de datos | Puerta 2: aprobar el corte solo después de tener un plan de salida y una prueba de restauración; registrar la revisión del contrato y de residencia de datos |

La junta ahora ve una secuencia y dos puertas explícitas. La Puerta 1 retiene el retiro hasta que la interfaz gestionada tenga dos semanas consecutivas de lecturas estables. La Puerta 2 retiene el corte a la nube hasta que estén listos el plan de salida y la prueba de restauración. Un retraso en la actualización de la red de campo mueve la fecha de retiro.

El profesional de riesgos señala que la actualización de la red de campo ya está atrasada. La junta acepta la hoja de ruta con la condición de que la Puerta 1 espere dos semanas consecutivas de lecturas estables y que la Puerta 2 exija el plan de salida y la prueba de restauración, lo que convierte ambos supuestos en puntos de decisión.

## Puertas de revisión que mantienen honesta una hoja de ruta

Una hoja de ruta se desvía cuando nadie verifica los supuestos detrás de ella. Coloque una revisión en cada puerta, no solo al final del año.

:::warning Una hoja de ruta sin estado actual es una lista de deseos

Si la hoja de ruta no puede mostrar qué existe hoy, no puede mostrar qué se debe retirar, migrar o conservar. Pida el inventario, la lista de interfaces y los contratos antes de aprobar la secuencia. Un estado objetivo sin línea base oculta el trabajo y el riesgo.
:::

En cada puerta, pregunte si los supuestos anteriores aún se cumplen, si las dependencias se movieron, si el riesgo sigue dentro del apetito y si el próximo horizonte aún coincide con las prioridades de negocio. Si una dependencia se retrasa, la hoja de ruta debe mostrar el efecto posterior en lugar de absorberlo en silencio.

## Dónde se decide

:::exam-lens Arquitectura empresarial, hoja de ruta y plan de proyecto

Una descripción de arquitectura no es un plan de transición ni un cronograma de proyecto, y ambos deben probarse contra las prioridades de negocio y el riesgo. Un escenario puede presentar un plano del estado objetivo sin línea base, una hoja de ruta con fechas pero sin dependencias o un plan de proyecto presentado como hoja de ruta empresarial. El análisis se centra en la evidencia del estado actual, el alcance del estado objetivo, la secuenciación, las dependencias, las puertas de financiamiento y los puntos de control de riesgos que hacen responsable la transición. Las confusiones comunes incluyen tratar un diagrama de arquitectura como hoja de ruta, tratar una hoja de ruta como una lista de compras, suponer que un estado objetivo está financiado y aprobar una secuencia que saca de la vista las dependencias y el riesgo residual.
:::

## De vuelta a la junta de Riverton

La junta de Riverton aprueba el primer horizonte y retiene la migración a la nube para la próxima puerta. El equipo de arquitectura publica el inventario del estado actual. La hoja de ruta ahora muestra por qué la interfaz va antes del retiro y por qué la migración a la nube espera el plan de salida. El profesional de riesgos mantiene el supuesto sobre la red de campo en la lista de vigilancia.

El valor no es un documento más largo. Es una secuencia que la junta puede financiar, detener o cambiar con evidencia. Eso es lo que ofrece la combinación de arquitectura empresarial y hoja de ruta de tecnología cuando cada artefacto hace su propio trabajo.
