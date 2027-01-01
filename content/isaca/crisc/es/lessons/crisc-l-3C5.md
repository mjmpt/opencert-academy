---
id: crisc-l-3C5
exam: crisc
lang: es
title: "Informes de riesgo y control: mapas de calor, cuadros de mando y tableros que sustentan decisiones"
summary: "Muestra cómo seleccionar técnicas de informe para cada audiencia, mantener consistentes las escalas y la agregación del mapa de calor, y presentar información de riesgo y control que sustenta una decisión."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief Las tres versiones de la verdad de Halcyon Foods

El comité de riesgos de la junta de Halcyon Foods recibe tres documentos cada trimestre: un mapa de calor de 5x5 con 280 riesgos, un cuadro de mando con 90 indicadores y un tablero operativo. En enero, el comité de auditoría pregunta por qué un proveedor de cadena de frío aparece en la banda baja del mapa de calor mientras el mismo proveedor es una de las diez principales exposiciones en el perfil de riesgo empresarial. El equipo de riesgos descubre que los informes usan escalas de probabilidad, nombres de proveedores y fechas distintas. El director de riesgos pide un diseño de informes que dé a cada audiencia una historia consistente y una decisión clara.

:::

## Un informe existe para activar una decisión

El informe de riesgos no es un archivo de todo lo que sabe el equipo de riesgos. El temario de este dominio pide a los profesionales entregar información relevante de riesgo y control a las partes interesadas que la necesitan, en una forma que sustente una decisión basada en el riesgo. Un informe que no cambia una decisión es un costo.

Empiece por la decisión. Una junta puede necesitar aprobar un cambio de apetito o una solicitud de capital. Un comité de riesgos puede necesitar elegir un tratamiento para un riesgo por encima de la tolerancia. Un auditor puede necesitar evidencia de que el control opera. Cada decisión necesita contenido, detalle y cadencia distintos.

Escriba la decisión en la parte superior de la plantilla del informe. Si el autor no puede nombrarla, el informe es una actualización de estado.

## Elija la técnica para la pregunta

Los mapas de calor, los cuadros de mando y los tableros responden preguntas distintas. No se sustituyen entre sí, y la mayoría de las organizaciones necesita los tres en capas diferentes.

| Técnica | Pregunta que responde | Mejor uso | Falla común |
|---|---|---|---|
| Mapa de calor | ¿Dónde están los riesgos respecto del apetito? | Vista del comité del riesgo inherente y residual por banda | Las escalas cambian entre períodos o unidades |
| Cuadro de mando | ¿Cómo se desempeña cada objetivo, riesgo o control? | Comparación periódica de dueños y metas | Demasiadas medidas sin umbral |
| Tablero | ¿Cuál es el estado actual de las operaciones y los controles? | Monitoreo operativo frecuente y alertas de excepciones | No se muestra la frescura de los datos |
| Extracto del registro | ¿Cuáles son los detalles, dueños y acciones? | Registro de trabajo para dueños de riesgo y control | Se presenta a ejecutivos sin resumen |
| Informe narrativo | ¿Qué cambió, por qué y qué decisión se necesita? | Comentario para la junta y el comité | Repite las cifras sin análisis |

NIST SP 800-137 enmarca el monitoreo continuo en torno a tres tipos de visibilidad: los activos de la organización, las amenazas y vulnerabilidades, y qué tan bien funcionan los controles desplegados. Esa es la materia prima para informar. Un tablero que muestra solo uno de esos tres flujos da al lector una vista parcial.

## Mapas de calor con escalas defendibles

Un mapa de calor ubica cada riesgo en una grilla, normalmente probabilidad contra impacto. El valor proviene de una ubicación consistente, no del color. Dos reglas hacen defendible la ubicación.

Primero, publique las definiciones de escala y manténgalas estables. Si probabilidad 4 significa probable dentro de 12 meses en un trimestre y dentro de 3 años en el siguiente, el movimiento en la grilla no significa nada. El problema de enero de Halcyon fue exactamente ese: dos equipos usaban horizontes distintos.

Segundo, muestre el riesgo inherente y el residual en la misma escala, y etiquete el control o la respuesta que movió el riesgo. Un marcador residual sin explicación pide al lector que confíe en el autor.

Los mapas de calor también ocultan decisiones de agregación. Una celda de una unidad de negocio puede contener 20 riesgos. Si la celda muestra el promedio, un riesgo severo puede desaparecer detrás de muchos pequeños. Muestre el riesgo de mayor calificación en cada celda, o un recuento con una lista de detalle.

## Cuadros de mando y tableros con umbrales

Un cuadro de mando compara el desempeño con una meta. Funciona cuando las medidas son pocas, tienen dueño y están ligadas a una decisión. Un tablero muestra el estado actual y las excepciones, a menudo de sistemas en vivo. Funciona cuando los datos son frescos y el lector sabe qué hacer cuando un mosaico se pone rojo.

Tome prestada la disciplina de diseño de indicadores del objetivo 3C3. Cada medida necesita un dueño, una definición, un umbral y una respuesta. Un cuadro de mando con 90 indicadores y sin umbral es un volcado de datos. Un tablero con un mosaico verde que no tiene sello de frescura de datos es una trampa.

Use un número pequeño de capas. Un comité de riesgos necesita una página de riesgos por encima de la tolerancia, una página de excepciones de control y una página de movimiento desde la última reunión. Los dueños de control pueden ver cada verificación fallida, porque actúan sobre elementos individuales.

NIST SP 800-137 vincula el monitoreo con la tolerancia al riesgo. Coloque la tolerancia junto al umbral para que el lector vea por qué la línea está ahí. Si un umbral ha estado en rojo durante dos ciclos sin acción, el informe debe decirlo.

## Agregación en el perfil de riesgo empresarial

Los informes se vuelven peligrosos cuando se combinan sin cuidado. NIST IR 8286C describe la integración de la información del registro de riesgos de ciberseguridad en una vista holística para que los riesgos de información y tecnología entren al portafolio de riesgos empresariales, lo que sustenta un registro de riesgos empresarial y un perfil de riesgo empresarial.

Tres prácticas hacen creíble ese roll-up:

1. Use una taxonomía de riesgos y una escala de puntuación en los registros que alimentan el perfil.
2. Concilie entradas duplicadas antes de agregar. El mismo riesgo de proveedor puede aparecer en un registro de unidad de negocio, un registro de proveedores y un registro de seguridad de la información.
3. Mantenga vinculado el registro de origen. El perfil es una vista, no un reemplazo del registro que posee el detalle.

NIST SP 800-39 pide un programa integrado de toda la organización para gestionar el riesgo de seguridad de la información. El informe es donde esa integración se vuelve visible. Si la junta y el equipo de riesgos ven cifras distintas para un mismo riesgo, el programa no está integrado.

## Ejemplo trabajado: el paquete de tres capas de Halcyon

Halcyon reconstruye sus informes en seis pasos.

1. Definir una escala de probabilidad y una escala de impacto, con ejemplos para cada nivel, y publicarlas en el método de riesgos.
2. Mapear cada riesgo de los registros de seguridad de la información, proveedores y negocio a una taxonomía y un dueño.
3. Conciliar duplicados. El proveedor de cadena de frío aparece tres veces; el equipo conserva una entrada empresarial y vincula las dos entradas locales a ella.
4. Reconstruir el mapa de calor con puntuaciones residuales, mostrar el riesgo más alto en cada celda y agregar un recuento de riesgos por encima de la tolerancia.
5. Reemplazar el cuadro de mando de 90 medidas por 12 medidas tomadas de los principales escenarios de riesgo, cada una con un umbral y una respuesta.
6. Agregar una narrativa de una página que indique qué se movió, por qué y la decisión solicitada.

El primer paquete reconstruido señala que dos unidades de negocio no han mapeado sus registros, así que sus riesgos aparecen como una sección incompleta. El proveedor de cadena de frío ahora está en la banda alta tanto en el mapa de calor como en el perfil, con una puntuación y un dueño.

## Ajustar la cadencia y el detalle a la audiencia

Lectores distintos necesitan relojes distintos. La junta se reúne cada trimestre y necesita tendencia, posición frente al apetito y decisiones. El comité de riesgos se reúne mensualmente y necesita excepciones y avance del tratamiento. Los dueños de control necesitan señales semanales, y los auditores necesitan evidencia de que las excepciones se dieron seguimiento.

Una prueba útil para cualquier informe es la revisión de tres preguntas:

- ¿Puede el lector ver qué cambió desde el último informe?
- ¿Puede el lector ver qué elementos necesitan una decisión y quién es su dueño?
- ¿Puede el lector rastrear una cifra hasta el registro de origen?

Si alguna respuesta es no, el informe necesita otra pasada. Quitar medidas y agregar propiedad suele ayudar más que agregar páginas.

:::warning Un mapa de calor sin registro de cambios de escala

Cuando un riesgo se mueve en el mapa de calor, pregunte si cambió el riesgo o cambió la escala. Mantenga un registro de cambios con fecha para el método de puntuación y los umbrales. Un movimiento causado por un cambio de metodología debe etiquetarse como tal, no presentarse como un cambio de exposición. Los comités pierden confianza rápido cuando el riesgo medio del trimestre pasado se convierte en el riesgo alto de este trimestre porque alguien editó la rúbrica.

:::

:::exam-lens Seleccionar un mapa de calor, un cuadro de mando o un tablero para la audiencia

Una técnica de informe debe encajar tanto con la audiencia como con la decisión, así que un mapa de calor, un cuadro de mando, un tablero y un extracto del registro de riesgos sirven cada uno a un propósito distinto. Un escenario puede describir escalas inconsistentes, un informe que oculta un riesgo severo detrás de un promedio, un tablero con datos obsoletos, riesgos duplicados en un roll-up empresarial o un paquete que enumera cifras sin declarar la decisión necesaria. Las decisiones centrales son definir escalas estables, elegir la capa correcta para cada audiencia, conciliar y agregar los datos del registro, y presentar el movimiento, la propiedad y la decisión solicitada. Las confusiones comunes incluyen tratar un mapa de calor como un registro de riesgos completo, tratar un tablero como una evaluación de controles y suponer que un perfil de riesgo empresarial se produce promediando puntuaciones de unidades sin conciliación.

:::

## De vuelta a la junta de Halcyon

El siguiente paquete de junta de Halcyon es más corto. Tiene un mapa de calor con una escala publicada, un cuadro de mando de 12 medidas, una narrativa breve sobre el movimiento y una decisión clara sobre el proveedor de cadena de frío. La pregunta del comité de auditoría sobre dos versiones de la verdad se responde con un enlace desde cada cifra resumen hasta la entrada del registro detrás de ella.

El objetivo 3C5 le pide informar información de riesgo y control en una forma sobre la que una parte interesada específica pueda actuar. La prueba es si el lector sabe qué cambió, qué excede la tolerancia y qué decisión se solicita.
