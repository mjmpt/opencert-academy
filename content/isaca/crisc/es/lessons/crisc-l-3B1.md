---
id: crisc-l-3B1
exam: crisc
lang: es
title: "Marcos, tipos y estándares de controles"
summary: "Separa marcos de gobernanza, catálogos de controles, puntos de referencia de configuración y estándares, y muestra cómo los tipos de control trabajan juntos para tratar un riesgo y producir evidencia de aseguramiento."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief Un conjunto de controles para una empresa con tres entornos

Una empresa de logística opera un sistema de almacén local, una plataforma de analítica en la nube pública y un parque de portátiles Windows. Al nuevo director de seguridad de la información se le pide producir un marco de controles para la junta. Tres equipos envían tres respuestas distintas: TI envía un catálogo de controles con veinte familias, el equipo de nube envía una guía de configuración del proveedor y el equipo de auditoría interna envía un marco de gobernanza con dominios y objetivos. La junta pregunta cuál documento es el estándar y si adoptar los tres significa que la empresa cumple. El CISO se da cuenta de que la pregunta no es qué marco gana. Es qué capa responde cada documento.

:::

## Marcos, catálogos, puntos de referencia y estándares

La palabra marco se usa para varios objetos distintos. Ese uso laxo causa confusión real en los documentos de junta, porque los documentos responden preguntas diferentes.

Un marco de gobernanza describe cómo la organización dirige y monitorea la tecnología. COBIT es el ejemplo de ISACA. Establece objetivos de gobernanza y objetivos de gestión, y está diseñado para alinear los objetivos de gobernanza con las prioridades del negocio. Ayuda a una junta a preguntar si se están tomando las decisiones correctas, quién responde y cómo se mide el desempeño. No le da a un administrador de servidores una lista de ajustes.

Un catálogo de controles es una biblioteca de salvaguardas con una estructura común. NIST SP 800-53 es una biblioteca de salvaguardas que cubren seguridad y privacidad para sistemas de información y las organizaciones que los operan. Sus controles son flexibles y personalizables y están organizados en familias como control de acceso, respuesta a incidentes, gestión de configuración y gestión de riesgo de cadena de suministro. Un catálogo le da lenguaje y cobertura; no le dice qué controles aplican a su sistema ni cómo configurar un producto específico.

Un punto de referencia de configuración es una línea base a nivel de producto. Los CIS Benchmarks provienen de un esfuerzo compartido por profesionales de seguridad de todo el mundo para ayudar a las organizaciones a defender sus sistemas contra amenazas, y están organizados en torno a tecnologías y productos específicos. Responden una pregunta estrecha: ¿cómo debe configurarse este sistema operativo o base de datos para reducir una clase conocida de debilidad? Un punto de referencia no es un modelo de gobernanza ni un conjunto completo de controles para una organización.

Un estándar es un requisito que la organización decidió seguir. Puede venir de un regulador, un cliente, una política interna o un organismo reconocido. Los estándares dicen qué debe ser cierto; los marcos, catálogos y puntos de referencia ayudan a organizarlo y lograrlo. La pregunta de la junta, "¿cumplimos?", solo se puede responder contra un estándar nombrado y un alcance definido. Adoptar tres documentos no crea cumplimiento.

## Tipos de control y para qué sirven

Los controles también se clasifican por cuándo actúan y por cómo se implementan. Los tipos funcionales comunes son preventivo, detectivo, correctivo, directivo y compensatorio.

Los controles preventivos detienen un evento antes de que ocurra. Los flujos de aprobación, el acceso basado en roles, el cifrado y la validación de entradas pertenecen aquí. Los controles detectivos descubren un evento o una desviación después de que ocurre: revisión de registros, monitoreo de integridad de archivos, conciliación e informes de excepciones. Los controles correctivos restauran el estado deseado después de un evento: restaurar desde una copia de seguridad, revocar una credencial, aplicar un parche o conmutar a un sitio secundario. Los controles directivos dicen a las personas qué hacer: políticas, estándares y procedimientos. Los controles compensatorios brindan una salvaguarda alternativa cuando el control principal no se puede aplicar, como monitoreo adicional alrededor de un sistema heredado que no puede imponer autenticación multifactor.

El mismo riesgo suele necesitar más de un tipo. Un control preventivo puede fallar, así que un control detectivo muestra que falló, y un control correctivo limita el daño. Un conjunto de controles solo preventivos no da evidencia de si funcionan. Un conjunto solo detectivo se entera de las pérdidas después de que ocurren.

Los controles también se describen por su implementación: administrativa, técnica y física. Un flujo de aprobación es administrativo, una regla de firewall es técnica y una puerta cerrada es física. Las etiquetas ayudan cuando se mapea un catálogo a un entorno real, porque un solo objetivo de control puede necesitar varias implementaciones en esas categorías.

## Un ejemplo trabajado: un riesgo, cinco controles

Una empresa de logística quiere tratar el riesgo de cambios no autorizados en su sistema de almacén. La tabla mapea los tipos de control a controles concretos y evidencia.

| Tipo de control | Control de ejemplo | Qué aborda | Evidencia |
|---|---|---|---|
| Preventivo | Aprobación de cambios antes del despliegue en producción | Detiene cambios no aprobados | Tickets de cambio aprobados y registros de despliegue |
| Detectivo | Monitoreo de integridad de archivos en binarios de producción | Encuentra cambios que omitieron la aprobación | Alertas, notas de triaje, registro de revisión mensual |
| Correctivo | Restauración desde una copia de seguridad verificada | Devuelve el sistema a un estado conocido | Informe de prueba de restauración y tiempo de recuperación |
| Directivo | Política y estándar de gestión de cambios | Fija la regla y los roles | Aprobación de la política y registro de capacitación |
| Compensatorio | Comparación manual entre compilaciones de producción y del repositorio | Cubre el período antes de que maduren los controles automatizados de despliegue | Hoja de comparación y firma del revisor |

Lea la tabla como un conjunto de dependencias. El control preventivo depende de la política directiva y del flujo de aprobación. El control detectivo supone que alguien revisa las alertas. El control correctivo solo es útil si la copia de seguridad se probó. El control compensatorio tiene un dueño y una fecha de vencimiento, porque cubre una brecha y no un diseño permanente.

## Elegir un marco para la pregunta

Comience por la decisión que necesita apoyar. Una junta que pregunta si el riesgo tecnológico se gobierna correctamente necesita un marco de gobernanza con objetivos, roles y medidas de desempeño claros. Un equipo de seguridad que construye una línea base de controles necesita un catálogo de controles y un mapeo a los estándares que debe cumplir. Un equipo de plataforma que fortalece una base de datos necesita un punto de referencia de producto. Un equipo de auditoría que prueba un requisito específico necesita el estándar y el procedimiento de evaluación.

La guía de diseño de COBIT hace el mismo punto desde el lado de la gobernanza: un sistema de gobernanza debe ajustarse a los objetivos, riesgos y necesidades únicos de la organización. No se puede copiar el marco de otra empresa y esperar que responda las preguntas de su junta. NIST SP 800-53 hace el mismo punto para los controles: son flexibles y personalizables, y están pensados para seleccionarse como parte de un proceso de gestión de riesgos de toda la organización. La selección es una decisión, no una descarga.

Para la empresa de logística, la respuesta es un modelo en capas. COBIT brinda la estructura de gobernanza y el lenguaje de objetivos para la junta. NIST SP 800-53 brinda un catálogo de controles del que elegir para el sistema de almacén, la plataforma de nube y el parque de endpoints. Los CIS Benchmarks brindan líneas base de producto para los sistemas operativos y bases de datos dentro de esos sistemas. Los estándares internos registran qué controles y líneas base adoptó la empresa, para qué alcance y con qué excepciones.

## Mapear sin pretender equivalencia

Las organizaciones suelen mapear un marco a otro para reducir trabajo duplicado. El mapeo es útil cuando muestra cobertura y brechas. Se vuelve peligroso cuando alguien trata una tabla de mapeo como prueba de que cumplir un control satisface otro. NIST publica tablas de correspondencia y relación, y advierte que los mapeos no siempre son uno a uno y que el análisis de relaciones puede ser subjetivo.

Use un mapeo para tres tareas: encontrar brechas de cobertura, evitar solicitudes duplicadas de evidencia y explicar un control a un auditor que usa otro marco. No use un mapeo para saltarse una evaluación. Si un control de un catálogo está mapeado a un requisito de otro, el evaluador aún necesita evidencia de que el control está diseñado y operando para el alcance en cuestión. El mapeo le dice dónde mirar. No le dice qué encontrará.

## Evidencia y aseguramiento

Un control existe en papel hasta que alguien muestra que funciona. Para cada control seleccionado, registre el objetivo del control, la implementación, el dueño, la frecuencia, la evidencia y el método de prueba. El objetivo del control es la declaración del resultado deseado que el control debe lograr. El método de prueba explica cómo el evaluador muestreará o inspeccionará la evidencia. Esta estructura conecta el marco con el proceso de aseguramiento.

El aseguramiento también tiene una dimensión de madurez. Una aprobación manual aplicada de manera consistente es un nivel de confianza distinto al de una tubería automatizada con compuertas impuestas y excepciones registradas. La elección del marco no fija la madurez; la evidencia operativa sí. Cuando la junta pregunta si los controles son efectivos, la respuesta debe nombrar el alcance, el período de evidencia, el método de prueba y las excepciones encontradas.

:::predict La empresa de logística adopta CIS Benchmarks para cada servidor y dice a la junta que ahora cumple. ¿Qué falta en esa afirmación?

La afirmación nombra una línea base de configuración pero ningún estándar, alcance ni aseguramiento. Los CIS Benchmarks cubren ajustes de producto, no gobernanza, revisión de accesos, respuesta a incidentes, riesgo de proveedores ni los muchos controles que requiere un conjunto completo. La empresa también necesita mostrar que los puntos de referencia se aplicaron a los sistemas correctos, que las desviaciones se aprobaron y que los ajustes permanecieron durante el período de evidencia. Un punto de referencia es una capa útil. No es una conclusión de cumplimiento.

:::

:::exam-lens Emparejar gobernanza, catálogos de controles y puntos de referencia

Los marcos, tipos de control y estándares se ubican en capas distintas, y un escenario gira en torno a ubicar la solicitud en la capa correcta. Una pregunta puede describir a una junta que pide gobernanza, un equipo que busca una biblioteca de controles o un administrador que fortalece una base de datos. Separe el marco de gobernanza del catálogo de controles, el punto de referencia de configuración y el estándar obligatorio. También separe los controles preventivos, detectivos, correctivos, directivos y compensatorios por lo que hacen. Confusiones comunes incluyen tratar un marco como una certificación, tratar un catálogo como una lista que debe implementarse completa, tratar un punto de referencia como un requisito legal y llamar control preventivo a una alerta de monitoreo.

:::

:::warning Una biblioteca de controles no es un programa de controles

Descargar un catálogo y mapear cada control a una hoja de cálculo crea la apariencia de cobertura sin el trabajo. Un programa de controles necesita selección ligada al riesgo, un dueño para cada control, evidencia de que opera y un ciclo de prueba que encuentre fallas. Si su proyecto de marco termina con un libro de mapeo y sin cambios en quién hace qué, produjo un documento de referencia, no un entorno de controles.

:::

## Vuelta a la junta de logística

El CISO lleva una página con cuatro capas. COBIT da a la junta los objetivos de gobernanza y el mapa de responsabilidades. NIST SP 800-53 da al equipo de seguridad un catálogo del que selecciona controles para cada entorno, con una breve razón para cada selección. Los CIS Benchmarks dan a los equipos de plataforma líneas base de configuración, con desviaciones aprobadas registradas. El estándar interno nombra los controles adoptados, el alcance y el ciclo de prueba. La pregunta de la junta cambia de "¿qué marco adoptamos?" a "¿qué riesgos están cubiertos, quién posee cada control y qué evidencia muestra que funciona?".
