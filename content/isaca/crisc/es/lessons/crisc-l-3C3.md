---
id: crisc-l-3C3
exam: crisc
lang: es
title: "KRI, KCI y KPI: medidas que activan una decisión"
summary: "Explica cómo distinguir los indicadores de riesgo, los indicadores de control y las medidas de desempeño, cómo diseñar indicadores anticipados con umbrales ligados a la tolerancia y cómo conectar cada medida con una respuesta."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief El tablero verde de Aster Bio

El comité de riesgos de Aster Bio revisa un tablero mensual con 140 indicadores, casi todos en verde. Dos semanas después de la reunión de marzo, un incidente de ransomware cifra un sistema de información de laboratorio durante cuatro días. La revisión posterior al incidente descubre que la intrusión comenzó por un servicio de acceso remoto sin parchar y que la acumulación de parches pendientes en hosts expuestos a internet había crecido durante cinco meses. La métrica que habría mostrado el crecimiento existía en un informe operativo pero nunca se presentó al comité. El director de riesgos pide una revisión de cómo la organización selecciona e informa las métricas de riesgo y control.

:::

## Tres preguntas, tres tipos de medida

Un programa de métricas de riesgo y control falla de manera predecible: mide todo e informa una pared de verde. La solución es separar las preguntas que responden las medidas.

El glosario de ISACA define el indicador clave de riesgo como una selección estrecha de medidas de riesgo que importan mucho y tienen alta probabilidad de señalar o pronosticar un riesgo significativo. NIST define el indicador clave de riesgo de forma más breve como una métrica usada para medir el riesgo. Un indicador clave de control mide qué tan bien funciona un control y señala una falla o debilidad que podría elevar la probabilidad o el impacto de un evento de riesgo. Un indicador clave de desempeño es un tipo de medición de desempeño.

Esas definiciones corresponden a tres preguntas distintas. La tabla siguiente muestra la diferencia.

| Medida | Pregunta que responde | Ejemplo | Dueño típico | Acción cuando se cruza el umbral |
|---|---|---|---|---|
| KRI | ¿Está cambiando la probabilidad o el impacto de un riesgo? | Crecimiento de hosts expuestos a internet sin parchar | Dueño del riesgo | Reevaluar el riesgo, considerar tratamiento |
| KCI | ¿Está fallando o debilitándose un control? | Porcentaje de revisiones de accesos completadas a tiempo | Dueño del control | Corregir el control, probarlo |
| KPI | ¿Está funcionando el proceso o servicio? | Disponibilidad del servicio, tiempo de resolución de tickets | Dueño del proceso | Gestionar el desempeño |

La misma cifra puede aparecer en más de una columna con significados distintos. Un recuento creciente de reportes de phishing podría ser un KPI para la mesa de servicio y un KRI para el riesgo de ingeniería social. Lo que importa es que la etiqueta declare la pregunta que se responde y la acción que la medida activa.

## Indicadores anticipados y rezagados

Un indicador anticipado se mueve antes del evento de riesgo. Un indicador rezagado registra lo que ya ocurrió. La mayoría de las organizaciones informan indicadores rezagados porque son fáciles de recopilar: incidentes, pérdidas, hallazgos de auditoría y brechas. Son útiles para confirmar una tendencia, pero llegan demasiado tarde para cambiarla.

Un KRI debe ser anticipado cuando sea posible. La acumulación de parches, las tasas de inicios de sesión fallidos, las vulnerabilidades críticas abiertas, las atestaciones vencidas de proveedores y las excepciones a la revisión de accesos se mueven antes de un incidente. La prueba no es si la cifra es fácil de recopilar. La prueba es si un cambio en la cifra da al dueño del riesgo tiempo para actuar.

NIST SP 800-137 describe el monitoreo continuo como dar confianza duradera de que los controles de seguridad que la organización planificó y construyó siguen coincidiendo con su tolerancia al riesgo. Un buen conjunto de indicadores ofrece esa garantía de forma continua, no una vez al año. Si la única evidencia de que un riesgo está bajo control es una auditoría anual, la organización gestiona con indicadores rezagados.

## Diseñar un KRI que se gane su nombre

Un KRI no es cualquier métrica con la palabra riesgo delante. Debe pasar cinco pruebas.

1. Se vincula a un escenario de riesgo específico, no a una preocupación general. El acceso remoto sin parchar lleva a ransomware es un escenario; el riesgo cibernético está aumentando no lo es.
2. Mide un impulsor de la probabilidad o del impacto, como exposición, debilidad de control, actividad de amenazas o concentración.
3. Es medible desde una fuente confiable con una frecuencia declarada y un dueño nombrado.
4. Tiene un umbral ligado al apetito o la tolerancia al riesgo, de modo que un incumplimiento signifique algo.
5. Activa una respuesta definida, como una revisión, un escalamiento o una decisión de tratamiento.

Una métrica que falla la quinta prueba es decoración. Si un indicador rojo no produce una reunión, una decisión ni una acción del dueño, el comité aprende a ignorar el rojo.

## Umbrales, apetito y respuesta

Los umbrales convierten una cifra en una decisión. Un umbral debe provenir del apetito y la tolerancia al riesgo que la organización ha fijado, no del promedio del año pasado. Si el dueño del riesgo ha dicho que no más del 5 por ciento de los hosts expuestos a internet puede estar sin parchar, ese límite es la tolerancia. La línea roja se sitúa justo por encima, y la zona ámbar por debajo da tiempo para actuar. Una lectura de exactamente 5 por ciento cumple el límite y no es un incumplimiento; el dueño del control aún confirma la cifra antes de que el comité trate la lectura como saludable.

El diseño de umbrales tiene cuatro reglas prácticas:

- Use dos niveles, ámbar y rojo, para que la organización pueda actuar antes de cruzar el límite.
- Defina la respuesta para cada nivel, incluido quién recibe aviso y para cuándo.
- Revise el umbral cuando cambie el riesgo o el entorno, no cuando la métrica sea incómoda.
- Indique si el rojo marca un incumplimiento o una advertencia temprana. En la tabla siguiente, el ámbar es la advertencia temprana y el rojo es el incumplimiento.

Una falla común es fijar el umbral justo por encima del valor actual para que el indicador siga en verde. Eso convierte la métrica en una descripción del statu quo. El umbral debe expresar lo que la organización está dispuesta a tolerar, y el valor actual debe informarse contra él con honestidad.

:::warning Cuando todos los indicadores están en verde

Un tablero donde nada está nunca en ámbar o rojo no es evidencia de un perfil de riesgo sano. Es evidencia de que los umbrales están mal fijados, los datos están obsoletos o los indicadores no miden los riesgos que importan. Pida a los dueños de control que muestren un indicador que pasó de verde a ámbar en el último trimestre y qué decisión siguió. Si no existe ningún ejemplo, recalibre el conjunto antes de la próxima reunión del comité.

:::

## KCI: medir la salud del control

Un KCI indica al dueño del control si un control se está debilitando. No es un resultado de prueba, aunque los resultados de prueba lo alimentan. Un KCI es una medida recurrente que muestra desviación antes de que una prueba encuentre una falla.

KCI útiles para controles comunes incluyen:

- Porcentaje de revisiones de accesos completadas en la fecha de vencimiento.
- Antigüedad del parche crítico abierto más antiguo en un host expuesto a internet.
- Porcentaje de respaldos restaurados con éxito en el último ciclo de prueba.
- Número de excepciones al proceso de aprobación de cambios.
- Tiempo desde la terminación de una cuenta hasta la eliminación del acceso.

Cada una de estas medidas evalúa la condición operativa de un control. Un KCI que sube indica al dueño del control que investigue antes de la próxima evaluación. Cuando el KCI se empareja con un KRI, el dueño del riesgo ve tanto la exposición como la salud de la salvaguarda.

## Ejemplo trabajado: reducir las 140 métricas de Aster Bio a 10

El equipo de riesgos parte de los cinco escenarios de riesgo principales y trabaja hacia atrás. Para cada escenario, selecciona uno o dos KRI anticipados y un KCI, luego define el umbral y la respuesta.

| Escenario de riesgo | KRI | KCI | Umbral y respuesta |
|---|---|---|---|
| Ransomware por acceso remoto sin parchar | Hosts expuestos a internet sin parchar | Parche completado dentro de la ventana de la política | Ámbar desde el 3 por ciento hasta el 5 por ciento, inclusive: el dueño del control valida y planifica; rojo por encima del 5 por ciento: congelar nuevos cambios de acceso remoto y escalar al dueño del riesgo |
| Brecha de datos de un proveedor | Proveedores sin atestación de seguridad vigente | Revisiones de proveedores completadas según el calendario | Ámbar al 10 por ciento vencido: el gerente de proveedores contacta; rojo al 20 por ciento: revisión de riesgo |
| Uso indebido de acceso privilegiado | Cuentas privilegiadas sin revisión reciente | Tasa de finalización de revisiones de accesos | Rojo ante cualquier cuenta vencida por 30 días: suspender el acceso y notificar al dueño del control |
| Pérdida de respaldos | Pruebas de restauración fallidas en el último ciclo | Tasa de éxito de trabajos de respaldo | Rojo ante cualquier restauración fallida: revisión del incidente y nueva prueba en 10 días |
| Error en informes regulatorios | Envíos regulatorios tardíos o corregidos | Excepciones de conciliación | Ámbar con dos excepciones: revisión de calidad; rojo con cinco: escalamiento |

La primera fila prueba el límite. El ámbar aplica desde el 3 por ciento hasta el 5 por ciento, incluido exactamente el 5 por ciento. Con 5 por ciento se cumple el máximo declarado, así que el ámbar es una advertencia temprana y no un incumplimiento. Una lectura por encima del 5 por ciento es roja e incumple el límite. Una lectura verde justifica validar el recuento y el umbral antes de que el comité confíe en ella; el verde por sí solo no prueba ni salud ni defecto.

El equipo retira 130 métricas que no responden a ninguna pregunta de decisión. Algunas permanecen como KPI operativos para los equipos de servicio; salen del paquete del comité de riesgos. El comité ahora revisa 10 medidas con dueños nombrados, umbrales y respuestas definidas. En la siguiente reunión, el indicador de hosts sin parchar está en ámbar y el comité financia un sprint de remediación. El incidente que motivó la revisión no se repite en el año siguiente.

:::exam-lens Elegir métricas que muestren la salud del riesgo y del control

La métrica correcta responde una pregunta específica: si el riesgo está cambiando para el dueño del riesgo o si un control se está debilitando para el dueño del control. Un escenario puede describir un KPI presentado como KRI, un KCI que mide actividad en lugar de salud del control, un umbral fijado por encima del valor actual o un tablero sin respuesta asociada. Las decisiones prácticas son hacer coincidir la medida con la pregunta, vincularla a un escenario de riesgo, fijar umbrales desde el apetito y la tolerancia, y definir la acción que activa un incumplimiento. Las confusiones comunes incluyen tratar cualquier métrica como KRI, tratar un resultado de prueba de control como KCI, tratar una medida de desempeño como la disponibilidad como predictor de riesgo y suponer que un tablero verde significa que el riesgo es bajo.

:::

## De vuelta al comité de Aster Bio

El director de riesgos presenta el nuevo conjunto con una regla: cada indicador de la página debe tener un dueño, un umbral y una respuesta. El comité deja de preguntar por qué todo está en verde y empieza a preguntar qué indicadores se movieron y qué se decidió.

El objetivo 3C3 le pide distinguir los indicadores de riesgo de los indicadores de control y de las medidas de desempeño, seleccionar medidas que predigan o revelen riesgos importantes y conectar cada una con un umbral y una acción. Un conjunto de métricas funciona cuando una cifra cambia y alguien hace algo al respecto.
