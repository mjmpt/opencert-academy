---
id: crisc-l-2B3
exam: crisc
lang: es
title: "El registro de riesgos como documento vivo, no como archivo"
summary: "Muestra cómo diseñar y mantener un registro de riesgos cuyas entradas apoyen decisiones, cómo fusionar entradas duplicadas o heredadas y cómo los registros locales se consolidan en el perfil de riesgo empresarial."
review:
  expert: { by: "GPT-6 Luna AI (lessons)", date: "2027-01-01" }
  second: { by: "OpenAI Codex AI", date: "2027-01-01" }
status: published
---

:::brief Calderon Freight fusiona dos registros de riesgos

Calderon Freight adquiere un operador ferroviario regional y hereda su registro de riesgos junto con los depósitos y las locomotoras. El archivo combinado tiene 412 filas, 61 pares probablemente duplicados y tres definiciones distintas de una puntuación alta. Cuarenta filas no tienen dueño, y la fecha de revisión más reciente de la mitad del archivo tiene dos años. El comité de auditoría pide un único listado de los diez principales para la empresa fusionada. El nuevo jefe de riesgos ve que unir dos hojas de cálculo lleva una tarde, mientras que acordar qué significa cada fila llevará un mes.

:::

## Para qué sirve el registro

Un registro de riesgos es el documento compartido de lo que podría salir mal, de lo que la organización decidió al respecto y de quién lo vigila. El glosario de ISACA llama al registro un almacén de los atributos principales de los problemas de riesgo de TI, tanto los ya conocidos como los que pueden surgir. NIST lo describe como un registro central de riesgos presentes y detalles asociados para un alcance definido, y agrega que el registro debe conservar lo que se entendió sobre esos riesgos a lo largo del tiempo. La última parte es la que más registros pierden: muestran la puntuación de hoy y olvidan el razonamiento que la produjo.

El registro no es el proceso de riesgo en sí. La identificación, el análisis, la respuesta y el monitoreo ocurren en reuniones, evaluaciones y trabajo de controles. El registro es donde se guardan los resultados para que una decisión se pueda rastrear, comparar y revisar. Si nadie fuera del equipo de riesgos lo abre antes de tomar una decisión, se ha convertido en un artefacto de reporte.

## Campos que se ganan su lugar

Cada campo cuesta esfuerzo para completarlo y mantenerlo. Un campo se gana su lugar si un lector lo usa para tomar o cuestionar una decisión. La tabla siguiente es un mínimo práctico para un registro empresarial, con la pregunta que responde cada campo.

| Campo | Decisión que apoya | Entrada de ejemplo |
|---|---|---|
| Declaración de riesgo | ¿Qué podría ocurrir y por qué importa? | Un trabajo de copia de seguridad mal configurado deja los datos de facturación irrecuperables tras una falla de almacenamiento |
| Alcance y activo | ¿Dónde aplica esto? | Plataforma de facturación, región de producción |
| Causa y evento | ¿Qué lleva a la pérdida y qué ocurre? | Un error de cambio hace que el trabajo de copia omita un volumen |
| Dueño | ¿Quién decide la respuesta y asume la pérdida? | Director de operaciones de facturación |
| Calificación inherente | ¿Qué tan grave es esto antes de la respuesta? | Probabilidad alta, impacto alto |
| Respuesta y controles | ¿Qué se está haciendo al respecto? | Prueba de restauración cada trimestre, alertas del trabajo |
| Calificación residual | ¿Qué queda después de la respuesta? | Probabilidad media, impacto alto |
| Disposición y fecha | ¿Cuál es la decisión y cuándo se revisa? | Tratar, revisar 2027-04-30 |

Un registro con veinte columnas y la mitad vacías es más difícil de confiar que uno con ocho campos actualizados. Comience con los campos que necesitan tanto un dueño del riesgo como un auditor, y agregue campos solo cuando un informe o una decisión identificados los usen.

## Causa, evento e impacto en una fila

Muchos registros débiles listan consecuencias como riesgos. La pérdida de datos no es una declaración de riesgo; es un impacto. El ransomware no es una declaración de riesgo; es un evento de amenaza. Una declaración utilizable nombra una causa, un evento y un efecto: un mensaje de phishing engaña a un auxiliar para que apruebe un cambio de pago, lo que mueve fondos a un atacante y retrasa los pagos a proveedores.

Escribir las tres partes hace más que mejorar la gramática. Apunta a respuestas distintas. Una causa que es un paso de verificación ausente pide un control en el proceso. Un evento que es una credencial robada pide autenticación y monitoreo. Un impacto que es un pago retrasado pide un plan de contingencia o un acuerdo de crédito. Cuando las partes están enredadas, la respuesta suele ser una diapositiva de capacitación que no cambia nada.

También hace visibles los duplicados. Dos filas que nombran el mismo evento y el mismo activo pero impactos distintos suelen ser un riesgo con una consecuencia más amplia, o dos riesgos que comparten causa. Fusionarlas después de una discusión es mejor que mantener filas paralelas que reciben puntuaciones distintas de revisores distintos.

## Un ejemplo trabajado: fusionar dos registros

El equipo de Calderon ejecuta una fusión de cinco pasos. La secuencia importa, porque deduplicar después de recalificar desperdicia el esfuerzo de puntuación y asignar dueños antes de acordar las declaraciones crea discusiones sobre la propiedad de lo incorrecto.

1. Normalizar el alcance. Asigne cada fila a las funciones y activos de la organización fusionada. Las filas que describen un sistema retirado se cierran con una razón, no se eliminan.
2. Reescribir las declaraciones. Convierta cada fila superviviente en causa, evento e impacto. Cuando dos filas describen el mismo evento sobre el mismo activo, téngalas lado a lado para revisión.
3. Fusionar duplicados. Combine las descripciones, conserve el impacto más específico y registre ambos identificadores originales para que sobreviva el historial.
4. Reconciliar calificaciones. Acuerde una tabla de criterios para probabilidad e impacto, y luego recalifique. Cuando las dos puntuaciones heredadas no coinciden, registre por qué y quién aceptó el nuevo valor.
5. Asignar dueños y disposiciones. Cada fila recibe un dueño nombrado, un estado de respuesta y una fecha de revisión. Las filas sin dueño son un hallazgo abierto, no una nota al pie.

Para el incendio del almacén, el equipo encuentra tres filas. Una dice incendio del almacén, otra dice que el sistema de rociadores falla durante un incendio, y otra dice existencias destruidas por incendio. La declaración reescrita es: un incendio en el depósito norte supera el suministro de rociadores, destruye existencias terminadas y detiene los envíos de las líneas afectadas. Una fila reemplaza a tres, el dueño es el gerente de operaciones del depósito y la respuesta combina una inspección de supresión con un plan de desvío de existencias.

## Consolidar los registros de sistemas en la vista empresarial

Un perfil de riesgo empresarial vale solo tanto como los registros que lo alimentan. NIST IR 8286 se centra en cómo los registros de riesgos presentan el riesgo de ciberseguridad y explica por qué ayuda combinar medidas de sistemas y unidades organizativas en una vista empresarial. NIST IR 8286A apoya el desarrollo de un registro de riesgos empresarial y describe documentar la probabilidad y el impacto de eventos de amenaza mediante registros que alimentan el perfil de riesgo empresarial.

La consolidación no es sumar puntuaciones. Si una división califica la probabilidad en una escala de tres puntos y otra en una escala de cinco puntos, la suma produce un número sin significado. La consolidación necesita una tabla de criterios común, una ventana de tiempo declarada y una regla sobre cuántas entradas puede aportar una función. El glosario de ISACA describe la agregación de riesgos como el trabajo de combinar evaluaciones de riesgo a nivel corporativo para que la empresa vea su riesgo general en conjunto. Ese es un juicio construido con entradas mapeadas, no una suma de números que no coinciden.

Una tabla de consolidación práctica tiene cuatro columnas: riesgo empresarial, entradas locales contribuyentes, calificación agregada según los criterios comunes y el dueño empresarial. La calificación agregada se documenta con las entradas que la sustentan, para que un lector vea qué filas locales produjeron la vista empresarial.

## Estado, propiedad y fechas de revisión

Una entrada del registro tiene un ciclo de vida. Se identifica, se analiza, se asigna, se trata o se acepta, se monitorea y finalmente se cierra. El campo de estado debe dejar obvia la etapa actual: propuesta, evaluada, respuesta planificada, respuesta en curso, monitoreada, aceptada, cerrada. Cada etapa tiene una condición de entrada y un dueño.

Las fechas de revisión son compromisos. Una fecha que pasa sin revisión es una señal de que el registro no se está usando. Algunos equipos fijan fechas de revisión según la calificación de riesgo: entradas de calificación más alta antes, entradas de calificación más baja en un ciclo más largo. Cualquiera sea el ciclo, la revisión debe registrar tres cosas: si los supuestos aún se sostienen, si la respuesta está operando y si cambió la calificación o la disposición. Una revisión que solo actualiza una fecha es una tarea de ingreso de datos, no una revisión.

:::warning El registro que solo crece

El registro heredado de Calderon creció porque agregar una fila se recompensaba y cerrar una se trataba como ocultar un problema. Un registro que solo crece se convierte en una lista de todo lo que alguien alguna vez temió, y los lectores dejan de confiar en la clasificación. Fije una regla de cierre: una entrada se cierra cuando el riesgo deja de ser relevante, cuando una respuesta lo redujo y el monitoreo toma el relevo, o cuando se fusionó con otra entrada. Registre la razón y conserve el historial. Un registro más pequeño con decisiones actuales es más útil que un archivo completo sin ninguna.

:::

## Leer el registro como una historia de riesgo

Un registro debe responder las preguntas que un lector le trae. ¿Por qué este riesgo está calificado alto? ¿Qué entradas dependen del mismo proveedor? ¿Qué cambió desde el último trimestre? ¿Qué riesgos aceptados están ahora fuera de tolerancia? Esas preguntas requieren vínculos entre entradas y un registro de cambios, no solo una instantánea actual.

El equipo de Calderon agrega dos funciones simples para apoyarlas. Cada entrada lleva una línea breve de historial siempre que cambian la calificación, el dueño o la disposición. Cada entrada también lista entradas relacionadas, como un proveedor compartido o un control común. El historial hace visibles las tendencias, y los vínculos convierten una lista plana en un mapa de dependencias que una junta puede cuestionar.

:::exam-lens Tratar el registro de riesgos como un registro de decisiones

El registro de riesgos es el documento que sustenta las decisiones de riesgo, y este objetivo lo separa de tres vecinos cercanos: un registro de incidentes, un inventario de controles y un archivo de puntuaciones. Un escenario puede mostrar filas duplicadas, dueños ausentes, fechas de revisión vencidas o registros de dos unidades que usan escalas distintas. El juicio suele tratar sobre la calidad del registro: reescribir declaraciones, fusionar duplicados, acordar criterios, asignar dueños y conectar las entradas locales con la vista empresarial. Confusiones comunes incluyen sumar puntuaciones de escalas distintas, eliminar filas antiguas para ordenar el archivo y tratar un registro con más campos como más completo. La prueba es si un lector puede rastrear una decisión hasta la entrada y ver qué cambió con el tiempo.

:::

## Vuelta al comité de auditoría de Calderon

El registro fusionado conserva 351 filas: 290 entradas activas y 61 entradas cerradas de activos retirados. Cada uno de los 61 pares duplicados se fusionó en una sola fila, lo que redujo las 412 filas originales a 351; las 61 filas cerradas permanecen en el registro para conservar el historial. Cada entrada activa tiene un responsable nombrado y una declaración con causa, evento e impacto. El listado de los diez principales se construye con una tabla de criterios común, y cada entrada principal lista las filas locales que la sustentan. Las tres filas del incendio del almacén son un riesgo con una respuesta documentada.

El jefe de riesgos también incluye una página breve sobre qué cambió durante la fusión: qué entradas heredadas se cerraron, qué puntuaciones se movieron y qué dueños aceptaron la nueva calificación. El comité no necesita leer el registro para confiar en él. Puede ver cómo se construyó el documento y quién respalda cada decisión, que es el propósito que el registro siempre debió cumplir.
