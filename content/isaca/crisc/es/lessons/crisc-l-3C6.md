---
id: crisc-l-3C6
exam: crisc
lang: es
title: "Riesgos emergentes: vigilar señales débiles antes de que lleguen al registro"
summary: "Muestra cómo identificar, monitorear e informar riesgos emergentes como nuevos usos de IA, cambios hacia zero trust y adopción de la nube, con indicadores, disparadores y una incertidumbre honesta."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La pregunta de la junta de Crestview Bank sobre la IA

La junta de Crestview Bank pregunta al director de riesgos qué está haciendo el banco con el personal que usa herramientas públicas de IA generativa para redactar cartas a clientes. El registro de riesgos no tiene una entrada porque no ha ocurrido ningún incidente y ninguna política cubre las herramientas. El banco también está migrando su centro de contacto a un servicio en la nube y probando un modelo de acceso zero trust para el personal remoto. La junta quiere una vista de estos cambios para la próxima reunión, incluido qué está vigilando el banco y qué lo llevaría a actuar.

:::

## Un riesgo emergente aún no tiene historial de pérdidas

Un riesgo maduro tiene evidencia: recuentos de incidentes, datos de pérdidas, resultados de pruebas y una tendencia. Un riesgo emergente tiene una señal y una incertidumbre. El cambio puede ser una tecnología nueva, el comportamiento de un atacante, una regulación, una dependencia de proveedor o un modelo de negocio. La organización todavía no puede estimar la frecuencia a partir de la experiencia.

Eso no hace que el riesgo quede sin gestionar. Lo convierte en otro tipo de informe. El equipo de riesgos debe describir qué está cambiando, por qué importa, qué está vigilando y qué movería el elemento al registro con un dueño, una puntuación y una respuesta.

El temario pide a los profesionales evaluar tecnologías emergentes y cambios en el entorno en busca de amenazas, vulnerabilidades y oportunidades. Observe la última palabra: una tecnología emergente no es solo una amenaza. También puede reducir la exposición o crear una ventaja de negocio.

## Cómo entra un riesgo emergente en la vista

Construya la rutina a partir de cuatro fuentes:

1. Admisión de tecnología: nuevas herramientas, pilotos, servicios en la nube y usos de IA solicitados por las unidades de negocio.
2. Fuentes de amenazas y vulnerabilidades: avisos de proveedores, advertencias de reguladores, grupos de intercambio del sector e informes de incidentes de pares.
3. Registros de arquitectura y cambios: nuevos patrones de integración, modelos de acceso remoto y flujos de datos.
4. Cambios legales y contractuales: nuevas obligaciones, derechos de auditoría y términos de proveedores.

NIST SP 800-145 define la computación en la nube como acceso de red bajo demanda a un conjunto compartido de recursos de computación configurables, construida con cinco características esenciales, tres modelos de servicio y cuatro modelos de despliegue. Esa definición obliga a que una entrada de la lista de vigilancia nombre el modelo de servicio y de despliegue en uso, de modo que una entrada genérica de riesgo de nube no se pueda monitorear.

La misma disciplina se aplica a la IA. NIST publicó el Marco de Gestión de Riesgos de IA 1.0 como guías voluntarias para ayudar a las organizaciones a gestionar los riesgos asociados con sistemas de IA. Una entrada de la lista de vigilancia puede citarlo para las preguntas que se deben formular, mientras la organización nombra su propio dueño, caso de uso y disparador.

## Separar la señal del ruido

Una lista de vigilancia que crece sin límite se convierte en un segundo registro sin ninguna disciplina. Manténgala pequeña y haga explícitos los criterios de entrada. Un elemento se gana un lugar cuando cumple tres pruebas:

- Se conecta con un objetivo de negocio, un servicio o una obligación regulatoria.
- Existe una ruta plausible al impacto, aunque la probabilidad sea desconocida.
- Alguien puede vigilar un indicador nombrado y reconocer un cambio.

Dé a cada entrada una fecha de revisión y una salida. Un elemento sale de la lista de vigilancia cuando se convierte en un riesgo registrado, se cierra porque el cambio no se materializó o se fusiona con un riesgo existente.

## Herramientas de monitoreo para tecnología nueva

El monitoreo de riesgos emergentes toma técnicas del monitoreo de controles pero cambia la pregunta: ¿el entorno se mueve en una dirección que cambia la exposición?

| Técnica | Qué vigila | Ejemplo para un piloto de IA |
|---|---|---|
| Inventario de casos de uso | Dónde se usa realmente la tecnología | Herramientas del personal aprobadas y no aprobadas por departamento |
| Revisión de piloto | Diseño, flujos de datos y modos de falla antes de escalar | Prueba de una herramienta de redacción de documentos con datos de clientes |
| Indicador anticipado | Movimiento temprano en exposición o comportamiento | Proporción del personal que sube texto de clientes a herramientas externas |
| Vigilancia de amenazas y proveedores | Nuevos ataques, avisos y términos | Aviso del proveedor sobre cambio de modelo o actualización de retención de datos |
| Ejercicio de mesa | Si la respuesta y la propiedad funcionan | Escenario de una carta generada por IA con errores enviada a un cliente |

NIST SP 800-207 describe zero trust como un conjunto evolutivo de paradigmas de ciberseguridad que trasladan las defensas desde perímetros estáticos basados en red hacia usuarios, activos y recursos. Supone que no se concede confianza implícita a activos ni cuentas de usuario. Un programa de zero trust traslada las decisiones de acceso de las reglas de firewall a la política de identidad, así que el monitoreo debe seguir al control.

## Informar la incertidumbre sin ocultarla

Un informe de riesgo emergente que presenta una sola puntuación roja invita a dos errores. La junta trata una conjetura como una medición, o el equipo de riesgos espera suficientes datos, lo que suele ocurrir después de que llegó el impacto.

Informe cuatro cosas por cada elemento: la señal, el resultado plausible, el indicador que se vigila y el disparador que cambia la respuesta. Agregue un nivel de confianza en palabras sencillas y declare el supuesto que cambiaría la vista.

El informe pide una decisión incluso cuando la decisión es seguir vigilando: aprobar la lista de vigilancia, asignar un dueño o financiar una revisión de controles.

## Ejemplo trabajado: la lista de vigilancia de Crestview

El equipo de riesgos de Crestview construye una lista de vigilancia en cinco pasos.

1. Inventariar los cambios en curso: uso de herramientas de IA, la migración del centro de contacto a la nube y el piloto de zero trust.
2. Escribir una entrada por caso de uso, no por tecnología. La entrada de IA nombra los departamentos y los datos involucrados.
3. Nombrar un indicador que se pueda recopilar ahora. Para IA, usar registros de red y informes de gastos mensuales; para la nube, una lista de verificación de residencia y un informe de aseguramiento del proveedor.
4. Fijar un disparador y una respuesta. Cualquier carga confirmada de datos de clientes activa una revisión de incidente; la falta de evidencia de residencia pausa el corte a la nube.
5. Asignar una fecha de revisión y un dueño. El gerente de riesgos de información revisa la entrada de IA mensualmente; el líder del programa revisa la entrada de la nube en cada puerta de migración.

En la siguiente reunión de la junta, el informe tiene tres entradas y ninguna puntuación de riesgo. Una entrada pasó al registro porque el banco decidió desplegar la herramienta de redacción con IA en todas las sucursales. El dueño del riesgo está nombrado, la puntuación proviene de un piloto pequeño y la respuesta es una regla de prevención de pérdida de datos más una política de uso. Las otras dos entradas siguen en vigilancia.

## Cuándo un riesgo emergente se convierte en riesgo registrado

La transición debe ser una decisión con criterios, no un ascenso por antigüedad. Use criterios como:

- Se tomó una decisión de escalar la tecnología o cambiar el proceso.
- Un indicador cruzó su disparador más de una vez.
- La organización puede estimar el impacto contra un proceso de negocio o un activo.
- Un dueño del riesgo aceptó la responsabilidad de la exposición.

Cuando el elemento se mueve, lleve la evidencia con él. La entrada del registro debe vincularse al historial de la lista de vigilancia, los indicadores y los supuestos, y tomar los campos estándar: dueño, puntuación, respuesta, plan de acción y fecha de revisión.

:::predict El equipo de riesgos presenta un informe de riesgo emergente con una sola puntuación general de 14 sobre 25 para IA generativa y ningún otro detalle. El director de riesgos pregunta qué significa la puntuación y qué debe hacer la junta. ¿Qué debe proporcionar el equipo a continuación?

Reemplace la puntuación única con la señal, el caso de uso, la exposición de negocio, el indicador, el disparador y la decisión solicitada. Una puntuación construida sin datos de pérdidas implica una precisión que el equipo no tiene. La junta puede actuar sobre un caso de uso nombrado y un disparador claro, no sobre una cifra no rastreable.

:::

:::warning Una lista de vigilancia sin salidas

Si cada elemento agregado a la lista de vigilancia de riesgos emergentes se queda allí para siempre, la lista deja de ser un sistema de alerta y se convierte en un segundo registro de riesgos con propiedad más débil. Dé a cada elemento un dueño, una fecha de revisión y uno de tres resultados en la revisión: promover al registro, cerrar o fusionar. Informe los resultados al comité para que la lista siga siendo una herramienta de decisión viva.

:::

:::exam-lens Informar riesgos emergentes antes de que entren al registro

Un riesgo emergente todavía no es un riesgo registrado, e informarlo significa trabajar bajo incertidumbre. Un escenario puede describir una tecnología nueva ya en uso sin entrada en el registro, una lista de vigilancia que nunca cierra elementos, un informe que da una puntuación precisa sin evidencia o un control que pasó de una regla de firewall a una política de identidad. Las decisiones abarcan nombrar el caso de uso, definir indicadores y disparadores, declarar confianza y supuestos, asignar un dueño y una fecha de revisión, y decidir cuándo el elemento pasa al registro. Las confusiones comunes incluyen tratar la adopción como automáticamente de alto riesgo, esperar datos de incidentes, usar la precisión de una puntuación de riesgo maduro y tratar el AI RMF o zero trust como una certificación.

:::

## De vuelta a la junta de Crestview

La junta de Crestview recibe un informe breve con tres elementos, cada uno vinculado a un cambio de negocio, un indicador, un disparador y un dueño nombrado. La herramienta de redacción con IA pasó al registro con un plan de tratamiento. La migración a la nube y el piloto de zero trust siguen en la lista de vigilancia con fechas para la próxima decisión.

La junta no recibe una promesa de que las nuevas tecnologías sean seguras. Recibe una vista clara de qué está vigilando el banco, qué lo llevaría a actuar y quién responde por la próxima decisión. El objetivo 3C6 le pide construir esa vista y mantenerla actualizada.
