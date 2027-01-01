---
id: crisc-l-2B1
exam: crisc
lang: es
title: "Conceptos de evaluación de riesgos y los estándares que los respaldan"
summary: "Define la evaluación de riesgos, la separa de actividades relacionadas y muestra cómo los métodos de evaluación, los criterios y los informes encajan en toda una organización."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---
:::brief Las tres puntuaciones de riesgo de Solstice Bank

El comité de riesgos del consejo de Solstice Bank recibe tres documentos sobre la nueva plataforma de préstamos en línea. Auditoría interna califica el riesgo de la plataforma como medio, un cuestionario de proveedor devuelve una puntuación alta y la revisión técnica del equipo de seguridad la califica como baja porque la mayoría de los controles están configurados. El comité pregunta cuál número es correcto. El director de riesgos descubre que los tres equipos usaron definiciones de probabilidad, escalas de impacto y supuestos de alcance distintos.

:::

## Qué es la evaluación de riesgos y qué no es

El glosario de NIST define la evaluación de riesgos como un examen sistemático del riesgo mediante procesos, métodos y herramientas disciplinados. La definición es deliberadamente amplia sobre el método y estrecha sobre el propósito. Una evaluación existe para dar a quienes deciden una visión estructurada del riesgo que les permita priorizar y elegir una respuesta.

No es una auditoría, un escaneo ni una lista de verificación de cumplimiento. Una auditoría da una opinión independiente sobre el diseño y la operación de controles, un escáner reporta hallazgos técnicos y una revisión de cumplimiento pregunta si se cumple un requisito. Cada una puede alimentar una evaluación, y ninguna reemplaza el juicio sobre probabilidad, impacto y consecuencia de negocio.

La distinción importa cuando el comité pregunta cuál número es correcto. Los números suelen responder a preguntas distintas, y una evaluación debe declarar su alcance, método, escalas y evidencia antes de que el número signifique algo.

## Los tres niveles de evaluación

NIST SP 800-30 sitúa las evaluaciones de riesgos en los tres niveles de la jerarquía de gestión de riesgos. Los niveles no son una línea de reporte. Son niveles de análisis, y cada nivel responde a una pregunta distinta.

| Nivel | Pregunta central | Responsable típico | Resultado |
|---|---|---|---|
| Organización | ¿Cómo se compara la cartera de riesgos con la estrategia y el apetito? | Consejo, director de riesgos, función de riesgos | Perfil de riesgo, visión agregada, decisiones de apetito |
| Misión o proceso de negocio | ¿Qué procesos dependen de qué sistemas y qué ocurre si fallan? | Responsable del proceso de negocio | Evaluación de riesgo del proceso, visión de impacto y dependencia |
| Sistema de información | ¿Cómo podría comprometerse este sistema y qué controles reducen el riesgo? | Responsable del sistema, equipo de seguridad | Evaluación de riesgo del sistema, recomendaciones de controles, insumo de autorización |

Una evaluación de sistema que nunca llega al nivel de proceso de negocio describe debilidades técnicas sin una consecuencia de negocio. Una evaluación de proceso que nunca llega al nivel de sistema describe una dependencia sin una decisión de control. NIST SP 800-30 enmarca el resultado como información que los líderes senior pueden usar para determinar cursos de acción apropiados frente a los riesgos identificados.

## Métodos cualitativos, cuantitativos y semicuantitativos

Tres familias de métodos dominan la práctica. Cada una tiene su lugar.

| Método | Insumos | Resultado | Fortaleza | Límite |
|---|---|---|---|---|
| Cualitativo | Escalas definidas como baja, media, alta | Calificación y justificación | Rápido, utilizable cuando los datos son escasos, fácil de explicar | Difícil de comparar entre equipos salvo que las escalas estén definidas |
| Cuantitativo | Estimaciones de frecuencia, rangos de pérdida, modelos de probabilidad | Pérdida esperada o distribución de probabilidad | Apoya el análisis costo-beneficio y la comparación con la tolerancia | Depende de supuestos y de la calidad de los datos |
| Semicuantitativo | Escalas numeradas que combinan probabilidad e impacto | Puntuación de una matriz o fórmula | Equilibra velocidad y comparabilidad | Puede parecer preciso mientras se apoya en etiquetas subjetivas |

El método debe ajustarse a la decisión. Una elección entre dos inversiones en controles se beneficia de una visión cuantitativa de la pérdida esperada. Una primera pasada sobre 40 riesgos de proveedores puede solo sostener una calificación cualitativa. Una matriz semicuantitativa se usa a menudo para el punto medio, siempre que las definiciones de escala estén escritas y se apliquen de forma consistente.

Mezclar métodos es aceptable. Comparar sus resultados sin conversión no lo es. Un "alto" cualitativo de un equipo y una pérdida esperada cuantitativa de otro describen cosas distintas. El informe debe decir qué método produjo cada número y qué sostiene el número.

## Una comparación trabajada: un escenario, tres métodos

La plataforma de préstamos en línea de Solstice Bank tiene un escenario: un atacante usa una clave de integración de socio comprometida para aprobar préstamos fraudulentos antes de la conciliación diaria. Los tres equipos podrían evaluarlo de tres formas.

El equipo cualitativo califica la probabilidad y el impacto como altos porque la clave es compartida y las pérdidas por fraude activan un informe regulatorio.

El equipo cuantitativo estima una probabilidad de 20 por ciento al año de un intento exitoso, una pérdida promedio de 4 millones por evento y una pérdida anualizada de 800,000. La estimación se apoya en supuestos sobre la frecuencia de intentos y el tamaño de la pérdida. El equipo escribe esos supuestos.

El equipo semicuantitativo usa una escala de probabilidad de cinco puntos y una escala de impacto de cinco puntos, multiplica las puntuaciones y obtiene 20 de 25. El resultado se coloca en la banda superior de la matriz.

Los tres métodos llevan a la misma prioridad: tratar el riesgo antes del lanzamiento. Llevan a conversaciones distintas. La visión cualitativa es fácil de cuestionar para el responsable de negocio. La visión cuantitativa apoya una comparación con el costo de un segundo aprobador y una clave de integración dedicada. La visión semicuantitativa da una clasificación consistente en toda la cartera.

## Qué aportan los estándares y los marcos

NIST SP 800-30 aporta orientación para realizar evaluaciones de riesgos. NIST SP 800-37 describe el Marco de Gestión de Riesgos, un proceso disciplinado, estructurado y flexible para gestionar el riesgo de seguridad y privacidad, con pasos que incluyen categorización, selección, implementación y evaluación de controles, autorizaciones de sistemas y controles comunes, y monitoreo continuo. NIST SP 800-39 enmarca el trabajo como un programa integrado y de toda la organización para gestionar el riesgo de seguridad de la información.

Estos documentos no producen una puntuación. Dan un vocabulario, una secuencia y expectativas sobre roles; el método todavía debe calibrarse localmente. Un marco indica categorizar un sistema y seleccionar controles, no si la probabilidad de un escenario de fraude es de 10 o 30 por ciento.

Los marcos difieren en énfasis. El Marco de Gestión de Riesgos de NIST está ligado a la autorización y el monitoreo continuo. El marco Risk IT de ISACA llena la brecha entre conceptos genéricos de gestión de riesgos y la gestión detallada del riesgo de TI. Lo que importa es que la asignación entre marcos esté documentada para que un control seleccionado en uno se pueda rastrear hasta un objetivo en otro.

## Conceptos que tropiezan a equipos experimentados

La verosimilitud, la probabilidad y la frecuencia se usan a menudo como si fueran lo mismo. La probabilidad es un número entre cero y uno para un período definido. La frecuencia es un recuento en el tiempo, como eventos por año. Una escala de verosimilitud es una etiqueta que representa una de esas dos cosas. Escriba cuál usa la escala.

El impacto es el efecto sobre el proceso de negocio o el objetivo. La consecuencia puede incluir efectos de segundo orden como acción regulatoria o pérdida reputacional. Mantenga la definición de impacto ligada a los umbrales de la propia organización.

Los criterios de riesgo son las reglas usadas para juzgar la importancia: apetito, tolerancia y las propias escalas. La evaluación de riesgos compara el riesgo estimado con esos criterios. Sin ellos, la evaluación produce un número sin significado.

La confianza y la incertidumbre pertenecen al informe. Una estimación de cuatro años de datos internos y otra de la opinión de un proveedor no deben verse igual de sólidas. Declare la evidencia, la antigüedad de los datos y el rango.

## Errores comunes en los programas de evaluación

El primer error es usar un método para cada decisión. El segundo es dejar que el método dirija el alcance: un equipo escanea lo que puede y lo llama evaluación. El tercero es informar una puntuación sin la justificación, lo que impide cuestionarla o actualizarla. El cuarto es tratar la evaluación como un proyecto único en lugar de un proceso que se repite cuando cambian el sistema, la amenaza o el proceso.

Una breve declaración de método atiende los cuatro: alcance, niveles cubiertos, escalas, fuentes de evidencia, regla de agregación y disparador de revisión. Un lector que no esté de acuerdo puede señalar el supuesto que causó el desacuerdo.

:::warning Una puntuación sin criterios

Una calificación de "media" no es una decisión hasta que la organización ha definido qué significa media y qué exige. ¿Media significa monitorear, tratar en 90 días o aceptar con aprobación del responsable? Sin criterios, el comité debatirá la etiqueta en vez de la respuesta. Publique las escalas y las bandas de acción antes del próximo ciclo de evaluación.

:::

:::exam-lens Ajustar los métodos de evaluación a la decisión de que se trate

La evaluación de riesgos no es auditoría, escaneo ni cumplimiento, y este objetivo también separa la evaluación de riesgos del análisis y de la valoración frente a criterios. Un escenario puede mostrar dos equipos que producen calificaciones distintas, una evaluación de sistema que ignora el proceso de negocio o un marco usado como si fuera un método de puntuación. La elección es elegir un método que se ajuste a la decisión, definir escalas y criterios, cubrir el nivel correcto e informar la evidencia y la incertidumbre. Las confusiones comunes incluyen tratar un marco como una puntuación, comparar resultados cualitativos y cuantitativos de forma directa y suponer que un nivel basta para cada pregunta.

:::

## De vuelta al comité de Solstice

El director de riesgos no elige uno de los tres números. Pide a cada equipo su alcance, escalas y evidencia, y luego hace que la función de riesgos asigne los resultados a una sola evaluación con un método declarado. La revisión técnica se convierte en insumo de nivel de sistema, el cuestionario de proveedor se convierte en evidencia de terceros y auditoría interna mantiene su opinión separada.

El comité recibe una calificación con una justificación, un rango y la decisión que apoya: aprobar el lanzamiento con un segundo aprobador para aprobaciones de préstamos y una clave de integración dedicada. Los tres números permanecen como evidencia, ya no como respuestas en competencia.
