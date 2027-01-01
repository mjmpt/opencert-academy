---
id: crisc-l-1B4
exam: crisc
lang: es
title: "Fijar los límites: apetito de riesgo y tolerancia al riesgo en la práctica"
summary: "Separa el apetito de riesgo, la tolerancia al riesgo y la capacidad de riesgo, muestra cómo una declaración de la junta se convierte en umbrales medibles y explica qué ocurre cuando un riesgo cruza un umbral."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---
:::brief La junta de Cobalt Cloud escribe una frase que no puede usar

Cobalt Cloud proporciona software de programación de citas a hospitales y clínicas. En la sesión anual de estrategia la junta acuerda que la empresa "no acepta ningún riesgo para los datos de pacientes" y "no tolerará interrupciones del servicio". El director de riesgos señala que la empresa opera un servicio en la nube, emplea personas que cometen errores y depende de proveedores. Una declaración que prohíbe todo riesgo no da a los equipos de producto ninguna forma de hacer una compensación. La junta le pide que regrese con una declaración de apetito con umbrales que la gerencia pueda aplicar a decisiones reales, incluida una función propuesta que enviaría datos de programación a un nuevo proveedor en otro país.

:::

## Apetito, tolerancia y capacidad son tres límites distintos

Las palabras suenan similares y a menudo se usan como sinónimos en las reuniones. Responden a preguntas distintas, y mezclarlas produce umbrales que nadie puede aplicar.

| Término | Pregunta que responde | Quién lo fija | Ejemplo | Qué desencadena |
|---|---|---|---|---|
| Apetito de riesgo | ¿Qué tipos y cantidad de riesgo estamos dispuestos a aceptar en busca de nuestros objetivos? | Junta o alta gerencia | Aceptamos riesgo de disponibilidad limitado para herramientas no clínicas, pero muy poco para la programación clínica | Dirección para la estrategia y las categorías de riesgo |
| Tolerancia al riesgo | ¿Cuánta variación o exposición es aceptable para un riesgo específico? | Alta gerencia, dentro del apetito | La disponibilidad de la programación clínica debe ser al menos 99.9 por ciento cada mes | Un umbral, una métrica y un punto de escalamiento |
| Capacidad de riesgo | ¿Cuánta pérdida podemos soportar antes de que esté en riesgo nuestra continuidad? | Junta, derivada del capital y las obligaciones | Una pérdida superior a un monto indicado incumpliría un convenio de préstamo | El límite duro que ninguna tolerancia puede cruzar |

El glosario de NIST describe el apetito de riesgo como los tipos y el volumen de riesgo, en un nivel amplio, que una organización asumirá en busca de valor. La tolerancia al riesgo es cuánto riesgo asumirá una entidad para alcanzar un resultado que desea. El glosario de ISACA añade un detalle operativo útil: la tolerancia es la cantidad de variación que la gerencia permitirá en torno a un riesgo específico mientras la empresa persigue sus objetivos. Por eso la tolerancia suele expresarse como un umbral sobre una métrica, no como una consigna.

La capacidad es el límite exterior. Una empresa puede estar dispuesta a aceptar un riesgo y una unidad de negocio puede tener una tolerancia para él, pero si la pérdida potencial incumpliera un convenio de préstamo o un requisito de capital regulatorio, la organización no puede asumirlo. La capacidad la fijan la realidad financiera, legal y contractual. El apetito es una elección dentro de ese límite. La tolerancia es el límite operativo que traduce la elección en decisiones diarias.

## Por qué el apetito se expresa en tipos y cantidades, no en un solo número

Un único número para toda la organización, como "aceptamos una puntuación de riesgo de 12 o menos", es fácil de escribir y difícil de usar. Una puntuación de 12 en un riesgo de seguridad y una puntuación de 12 en un riesgo de campaña de marketing no piden la misma decisión. El apetito funciona mejor cuando se declara por categoría, con una dirección cualitativa y un límite cuantitativo.

La junta de Cobalt separa su apetito en cuatro categorías. Para la confidencialidad de datos de pacientes, no acepta exposición que exigiera notificar a pacientes una divulgación no autorizada. Para la disponibilidad del servicio clínico, acepta una pequeña cantidad de tiempo de inactividad planificado, pero muy poca interrupción no planificada. Para la pérdida financiera, acepta pérdidas hasta un monto anual indicado antes de escalar. Para la innovación y el crecimiento, acepta mayor incertidumbre en productos nuevos, siempre que se mantengan los límites de protección de datos y disponibilidad.

Las categorías obligan a la junta a tomar decisiones. La junta no puede decir que quiere crecimiento rápido y cero cambio. Tiene que decir dónde aceptará incertidumbre y dónde no. Esa es la diferencia entre una declaración de apetito y una lista de aspiraciones. La declaración también conecta con los objetivos: el objetivo de crecimiento justifica un apetito mayor para la experimentación de productos, mientras que el objetivo de confianza clínica justifica un apetito menor para el riesgo de disponibilidad.

## Convertir el apetito en umbrales de tolerancia

Una declaración de apetito se vuelve útil cuando la gerencia la convierte en métricas, umbrales y reglas de escalamiento. El equipo de riesgos de Cobalt construye la tabla siguiente con los responsables de negocio y el comité de riesgos de la junta.

| Categoría de riesgo | Métrica | Dentro de la tolerancia | Escalar en | Responsable |
|---|---|---|---|---|
| Disponibilidad de la programación clínica | Tiempo de actividad mensual del servicio de programación | 99.9 por ciento o más | Por debajo de 99.9 por ciento, o cualquier interrupción de más de dos horas | Director de tecnología |
| Confidencialidad de datos de pacientes | Divulgación no autorizada confirmada de registros de pacientes | Cero divulgaciones confirmadas | Cualquier divulgación confirmada, o cualquier falla de control con acceso a registros | Director de privacidad |
| Exposición a vulnerabilidades críticas | Tiempo para aplicar parches a una vulnerabilidad crítica expuesta a internet | 14 días o menos | 15 días o más | Director de seguridad de la información |
| Salida de proveedores | Tiempo para salir de un proveedor crítico sin pérdida de servicio | 90 días o menos | 91 días o más, o sin plan de salida probado | Director de operaciones |
| Pérdida financiera por incidentes | Pérdida directa anual por incidentes de información | Igual o por debajo del monto anual aprobado y del límite por evento único | Cualquier evento único por encima del límite delegado, o el total anual por encima del monto aprobado | Director financiero |

Los umbrales hacen dos cosas que una consigna no puede. Dicen a un equipo cuándo actuar sin esperar una reunión y dicen al comité de riesgos cuándo escalar. La línea de escalamiento es especialmente importante. Un umbral con solo una marca de aprobado no da a los equipos aviso antes de un incumplimiento, así que el dueño del riesgo observa la tendencia antes de cruzar el disparador, aunque el valor de escalamiento acordado es lo que inicia el informe.

Las métricas también necesitan definiciones. "Tiempo de actividad" debe decir si incluye mantenimiento planificado, qué servicio y cómo se mide. "Divulgación confirmada" debe decir quién la confirma y qué evidencia cuenta. Un umbral con una definición ambigua produce discusiones sobre la medición en vez de decisiones sobre el riesgo.

## La junta fija el apetito; la gerencia traduce y opera

El apetito pertenece a la junta o al grupo de alta dirección que es dueño de la estrategia de la organización. La gerencia propone la redacción, aporta los datos sobre las exposiciones actuales y explica las compensaciones. La función de riesgos ayuda a las partes interesadas a entender el impacto de distintos umbrales en los objetivos de negocio. Esa es la tarea de apoyo del temario de CRISC: ayudar a las partes interesadas clave a seleccionar umbrales de apetito y tolerancia y a entender su efecto en los objetivos.

El equipo de riesgos no debe fijar el apetito por su cuenta. Un equipo de seguridad que decide que la empresa tiene tolerancia cero al riesgo de disponibilidad se encontrará peleando con la hoja de ruta de productos, y la junta no tendrá registro de la compensación que nunca hizo. Lo mismo aplica a los umbrales de tolerancia. Un umbral es una decisión de la gerencia sobre cuánta variación puede absorber el negocio, informada por el análisis de riesgo, no un ajuste técnico elegido por el equipo de riesgos.

La delegación también importa. La junta puede fijar el apetito por categoría y los umbrales empresariales. Las unidades de negocio pueden fijar umbrales locales más estrictos, pero no pueden relajar un límite empresarial. Cuando una unidad de negocio quiere superar un umbral, pide al dueño del riesgo una decisión dentro de la autoridad delegada de esa persona. Si la exposición supera esa autoridad, la solicitud sube. El registro de quién puede aceptar qué impide que un equipo local acepte en silencio un riesgo de nivel empresarial.

## Cuando un riesgo supera la tolerancia

El temario incluye una tarea de apoyo para determinar si el riesgo supera el apetito y los umbrales de tolerancia y recomendar opciones de tratamiento. La secuencia siguiente muestra cómo Cobalt maneja un incumplimiento de un umbral.

1. Valide la medición. Confirme la definición de la métrica, la fuente de datos y el período. Un incumplimiento de umbral basado en un error de informe desperdicia un escalamiento.
2. Declare la exposición frente al umbral. Por ejemplo, la disponibilidad de la programación clínica fue de 99.6 por ciento el mes pasado frente a una tolerancia de 99.9 por ciento, causada por dos interrupciones en el mismo clúster de bases de datos que en conjunto mantuvieron el servicio caído alrededor de dos horas y cincuenta minutos.
3. Identifique la causa y los controles existentes. El clúster de bases de datos no tiene conmutación por error automatizada y la última prueba de conmutación por error fue hace más de un año.
4. Enumere las opciones de respuesta. El equipo puede mitigar con conmutación por error automatizada, evitar moviendo la carga de trabajo a una plataforma más resistente, transferir parte de la pérdida mediante seguro o aceptar la exposición si el dueño del riesgo tiene autoridad.
5. Compare las opciones por costo, tiempo, riesgo residual y efecto en los objetivos. La conmutación por error automatizada reduce el riesgo en dos trimestres con un costo indicado. La aceptación dejaría la exposición por encima de la tolerancia, así que requiere una excepción explícita del dueño del riesgo y un plan con fecha.
6. Recomiende un tratamiento y registre la decisión. El dueño del riesgo aprueba el proyecto de conmutación por error y una excepción temporal con fecha de revisión. La segunda línea registra la excepción, la justificación y el plan de monitoreo.
7. Monitoree el riesgo residual. La métrica vuelve al umbral y el equipo de riesgos informa la tendencia hasta que el proyecto se cierra.

La secuencia no es una fórmula rígida. Su valor es que cada paso produce evidencia y una decisión clara. También separa la autoridad del dueño del riesgo del análisis del equipo de riesgos. El equipo de riesgos recomienda; el responsable decide; la junta ve las excepciones por encima del nivel delegado.

## Errores comunes

El primer error es una consigna en lugar de un apetito. "Tomamos la seguridad en serio" no dice a un equipo de producto si puede lanzar una función con un nuevo proveedor. El segundo error es una tolerancia sin métrica. "Baja tolerancia al riesgo de interrupción" no se puede medir ni escalar. El tercero es tratar la tolerancia como una meta. Una tolerancia de disponibilidad de 99.9 por ciento es un piso, no una meta a la que se deba gestionar a la baja.

El cuarto error es ignorar la capacidad. Una tolerancia que permite una pérdida mayor de la que la organización puede absorber no es una tolerancia válida, diga lo que diga la declaración de apetito. El quinto es fijar el apetito una vez y nunca revisarlo. La estrategia cambia, y los límites también deben cambiar. Una adquisición que añade un negocio regulado puede exigir un apetito menor en una categoría. Un nuevo mercado puede justificar uno mayor.

NIST IR 8286A señala que los ejemplos pueden mostrar la tolerancia al riesgo y el apetito de riesgo en acción, y cómo se determinan los riesgos en un contexto específico. Esa palabra, contexto, es el punto. El mismo umbral numérico puede ser apropiado para un servicio e imprudente para otro. El apetito y la tolerancia son elecciones de la gerencia sobre una organización particular que persigue objetivos particulares, no constantes universales.

:::predict El jefe de una unidad de negocio acepta un riesgo de proveedor que está por encima de la tolerancia empresarial, argumentando que el contrato del proveedor tiene una cláusula de responsabilidad. ¿Qué tiene de malo la decisión?

La aceptación se hizo fuera de la autoridad delegada. Una cláusula de responsabilidad puede transferir parte de la pérdida financiera, pero no cambia la tolerancia empresarial ni da al jefe de la unidad de negocio autoridad para superarla. La exposición debe escalarse al dueño del riesgo con los detalles del contrato, y el dueño del riesgo debe decidir si aceptarla como excepción, exigir tratamiento o rechazar el acuerdo.

:::

:::exam-lens Convertir el apetito de la junta en umbrales medibles

El apetito de riesgo, la tolerancia al riesgo y la capacidad de riesgo son tres ideas distintas, y este objetivo las conecta con decisiones sobre umbrales y tratamiento. Un escenario puede mostrar una declaración de la junta que no se puede medir, una unidad de negocio que acepta riesgo por encima de su autoridad o un equipo que trata una tolerancia como una meta. El juicio consiste en traducir un apetito amplio en umbrales específicos, comprobar si una exposición los supera y escalar al dueño del riesgo cuando ocurre. Las confusiones comunes incluyen tratar apetito y tolerancia como sinónimos, suponer que el equipo de riesgos fija el apetito y creer que una declaración de riesgo cero es un apetito válido.

:::

## De vuelta a la junta de Cobalt

El director de riesgos regresa con una declaración de apetito de una página y una tabla de umbrales. La junta aprueba las categorías y delega los umbrales detallados en el comité de riesgos. Para el nuevo proveedor, el equipo de producto tiene ahora una prueba que puede aplicar: el proveedor guardaría datos de programación de pacientes fuera de la región actual, lo que toca la categoría de confidencialidad y el umbral de salida de proveedores. El equipo completa una evaluación, el director de privacidad exige cifrado y un plan de salida probado, y el dueño del riesgo decide si la exposición residual está dentro de la tolerancia.

La frase original de la junta se ha convertido en un conjunto de opciones que puede defender. La empresa sigue asumiendo riesgo. Ahora sabe qué riesgos está eligiendo y quién puede elegirlos.
