---
id: crisc-l-3B3
exam: crisc
lang: es
title: "Pruebas de controles: evidencia que resiste una segunda revisión"
summary: "Muestra cómo elegir métodos de prueba de controles, definir la población y el período, separar el diseño de la eficacia operativa y analizar las excepciones para que otro revisor pueda repetir la conclusión."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief La prueba de aprobación de transferencias de Halcyon Credit Union

El equipo de auditoría interna de Halcyon Credit Union prueba la aprobación manual exigida para transferencias bancarias superiores a 50,000 dólares. El probador pregunta al supervisor de operaciones si las aprobaciones ocurren, recibe un sí y registra el control como eficaz sin excepciones. Tres meses después, una revisión externa muestrea 25 archivos de transferencias y encuentra seis sin evidencia de aprobación. El comité de auditoría pide al equipo de riesgos explicar por qué la primera prueba no detectó la brecha y definir cómo deberán realizarse las pruebas de controles en adelante.

:::

## Qué debe establecer una prueba de control

Una prueba de control responde dos preguntas separadas. ¿El control, tal como está diseñado, aborda el riesgo para el que se seleccionó? ¿Operó de esa manera durante el período objeto de revisión? NIST SP 800-53A ofrece una metodología y un conjunto de procedimientos para realizar evaluaciones de controles de seguridad y privacidad, y señala que los procedimientos de evaluación se ejecutan en varias fases del ciclo de vida del desarrollo de sistemas. La frase en varias fases es práctica: un control se puede probar durante el diseño, antes del lanzamiento o durante la operación, y la evidencia que necesita cambia según la fase.

Para Halcyon, el riesgo son transferencias bancarias no autorizadas o fraudulentas. El control es la aprobación por una persona autorizada antes de la liberación. La primera prueba no estableció ninguna de las dos preguntas. Confirmó que el supervisor conocía la política, lo cual es contexto útil pero no evidencia de que 25 transferencias fueron aprobadas. La segunda revisión encontró lo contrario: una muestra de archivos reales mostró que el control no siempre operó.

La conclusión de una prueba debe poder sobrevivir a un segundo revisor. Eso significa que el papel de trabajo indica la población, la muestra, el método, la evidencia examinada, las excepciones encontradas y el juicio aplicado a las excepciones. Si un revisor no puede seguir esa ruta, la conclusión es una opinión y no un resultado de auditoría.

## Cinco formas de reunir evidencia

Los probadores tienen un conjunto pequeño de métodos de evidencia. Cada uno demuestra algo distinto y cada uno tiene un límite.

| Método | Qué muestra | Limitación principal |
|---|---|---|
| Consulta | Qué saben o creen las personas sobre el control | Depende de la persona y no demuestra la operación |
| Observación | El control ejecutándose en un momento dado | Cubre solo el momento observado |
| Inspección | Si existe un registro, una aprobación o una configuración | Un registro puede existir sin que el control sea eficaz |
| Repetición | Si el probador puede reproducir el resultado del control | Lleva tiempo y requiere acceso a los mismos datos |
| Análisis de datos | Patrones en toda la población, como aprobaciones faltantes | Depende de extracciones de datos completas y exactas |

La consulta es el método más débil por sí solo. Sigue siendo útil al inicio de una prueba porque ayuda al probador a entender el proceso e identificar dónde viven los registros. El error es detenerse allí. Una prueba sólida combina métodos: pregunte cómo funciona el control, observe una instancia, inspeccione una muestra de registros y repita un paso o analice toda la población en busca de evidencia faltante.

NIST SP 800-115 aborda las pruebas y evaluaciones técnicas de seguridad de la información, incluidas la planificación y realización de pruebas, el análisis de hallazgos y el desarrollo de estrategias de mitigación. Sus métodos, como el escaneo de vulnerabilidades y las pruebas de penetración, producen evidencia técnica. No sustituyen la prueba de un control administrativo como la aprobación de transferencias. Una prueba de penetración puede mostrar si un atacante puede llegar a un sistema; no muestra si un supervisor aprobó una transferencia.

## Muestreo: defina la población antes de elegir elementos

El muestreo es donde muchas pruebas de control pierden su significado. El probador debe definir primero la población: cada instancia del control durante el período. Para la aprobación de transferencias de Halcyon, la población es cada transferencia por encima del umbral liberada durante el período de revisión, no cada transferencia del archivo y no los diez archivos que el supervisor guarda en el escritorio.

Una población completa proviene de un informe o libro mayor del sistema, no de la carpeta de una persona. El probador concilia el recuento de la población con una fuente independiente, como el libro mayor general o el total del sistema de transferencias, para verificar que no se eliminó nada. Después, el probador elige una muestra. El tamaño debe reflejar la frecuencia del control, el riesgo y la tasa de excepciones aceptable. Un control ejecutado 52 veces al año y un control ejecutado 12,000 veces al año necesitan enfoques distintos.

Dos hábitos mejoran la calidad de la muestra:

1. Distribuya la muestra a lo largo del período en lugar de probar solo el mes más reciente.
2. Incluya elementos de distintos operadores, sucursales o sistemas para que el resultado no sea el trabajo de una sola persona.

Si la prueba encuentra excepciones, el probador no simplemente las resta de la tasa de aprobación y sigue. El probador investiga si la excepción es un descuido puntual, una brecha de diseño o evidencia de que el control no está operando. Una tasa de excepciones del 4 por ciento en un control de alto impacto puede ser inaceptable aunque la meta sea del 5 por ciento, porque las excepciones se concentran en una sucursal específica o en un tipo específico de transferencia.

## Eficacia del diseño y eficacia operativa

La eficacia del diseño pregunta si el control, ejecutado como se describe, prevendría o detectaría el riesgo dentro de la tolerancia establecida. La eficacia operativa pregunta si se ejecutó como se describe durante todo el período. Las dos conclusiones son separadas y una prueba debe declarar ambas.

Un recorrido del diseño es la forma habitual de probar el diseño. El probador sigue una transacción de principio a fin, confirma quién realiza cada paso y verifica que el control ocurre antes del evento de riesgo. Para Halcyon, un recorrido mostraría si la aprobación ocurre antes de liberar la transferencia o después de que ya salió. Un control que aprueba después de la liberación es detective en el mejor de los casos, y el diseño puede no coincidir con la decisión de tratamiento del riesgo.

La eficacia operativa se prueba mediante muestras o análisis de datos. La muestra debe provenir del período y de toda la población. Si el control depende de una configuración del sistema, el probador inspecciona la configuración y confirma quién puede cambiarla. Si el control depende de una persona, el probador busca evidencia de que la persona lo ejecutó, no solo de que fue capacitada.

## Cuando la evidencia no coincide con el control

Las seis aprobaciones faltantes de la revisión externa plantearon otra pregunta: ¿se aprobaron las transferencias en otro sistema, como un mensaje de correo o de chat, y la evidencia nunca se archivó? El probador verifica. Dos tenían aprobaciones por correo que nunca se adjuntaron al archivo de transferencia, y cuatro no tenían aprobación en ninguna parte. Las dos primeras son brechas de evidencia; las últimas cuatro son fallas de control. La distinción importa porque la respuesta es distinta. Una brecha de evidencia exige un paso de archivado y una ubicación de registro más clara. Una falla de control exige análisis de causa raíz y un cambio en el proceso.

Por eso NIST SP 800-53A incluye orientación sobre el análisis de los resultados de la evaluación. El análisis no es contar excepciones. Es decidir qué significan las excepciones para el riesgo y qué acción sigue.

:::predict Un probador inspecciona 30 aprobaciones de revisión de accesos y encuentra las 30 firmadas. La revisión la realiza mensualmente el mismo gerente, y cada firma tiene la misma marca de tiempo a las 08:00 del primer día del mes. ¿Es eficaz el control?

No necesariamente. La muestra muestra que existen firmas, no que ocurrió una revisión. Marcas de tiempo idénticas en muchos registros sugieren una firma por lotes o una marca automatizada. El probador debe observar una revisión, inspeccionar la lista de accesos subyacente y cualquier eliminación, y comparar las aprobaciones con los cambios reales de cuentas. Un registro firmado es evidencia de un paso solo cuando el registro está vinculado al trabajo que afirma aprobar.

:::

## Ejemplo trabajado: reconstruir la prueba de aprobación de transferencias de Halcyon

El equipo de riesgos reescribe la prueba en seis pasos.

1. Definir la población como todas las transferencias superiores a 50,000 dólares liberadas de enero a junio, extraídas del sistema de transferencias y conciliadas con el libro mayor general.
2. Recorrer una transferencia desde la solicitud hasta la liberación para confirmar que la aprobación ocurre antes de la liberación e identificar el registro que la demuestra.
3. Seleccionar una muestra distribuida en los seis meses, las tres sucursales y ambos operadores de transferencias.
4. Inspeccionar cada archivo muestreado en busca de una aprobación que nombre al aprobador, la fecha y el monto, y comparar la aprobación con la hora de liberación.
5. Repetir la verificación de aprobación para dos archivos trazando la aprobación hasta la lista de aprobadores autorizados.
6. Analizar toda la población en busca de transferencias liberadas sin un registro de aprobación coincidente, e investigar cada falla de coincidencia antes de concluir.

La prueba encuentra cuatro fallas de control y dos brechas de evidencia. El dueño del control agrega un bloqueo automático en el sistema de transferencias que impide la liberación sin un código de aprobación, y el equipo de operaciones traslada las aprobaciones por correo al archivo de transferencia. La siguiente prueba puede usar análisis de datos sobre toda la población en lugar de depender de una muestra pequeña.

:::exam-lens Aplicar un método de prueba que produzca evidencia

Una prueba de control creíble comienza por elegir un método que produzca evidencia para el control que se prueba. Un escenario puede describir una prueba basada solo en consultas, una muestra extraída de la población equivocada, un escaneo técnico usado como prueba de un control administrativo o excepciones que se contaron pero nunca se analizaron. Las decisiones clave son hacer coincidir el método con el control, definir la población y el período, separar la eficacia del diseño de la eficacia operativa y juzgar qué significan las excepciones. Las confusiones comunes incluyen tratar la consulta como evidencia suficiente, tratar una observación puntual como cobertura de todo el período, tratar un escaneo de vulnerabilidades como prueba de control y tratar una muestra sin excepciones como prueba de que el control funciona en toda la población.

:::

## De vuelta al comité de auditoría de Halcyon

El comité recibe la metodología de prueba, la conciliación de la población, la muestra, el análisis de excepciones y el plan de remediación. La conclusión original se retira. La nueva conclusión declara que el control no operó eficazmente durante el período, identifica las transferencias afectadas y muestra el cambio de diseño que evitará una repetición.

La lección no es que el primer probador fue descuidado. Es que una prueba basada en una conversación no puede sustentar una conclusión sobre la eficacia operativa. Una prueba de control se gana su nombre cuando define la población, reúne evidencia del período y declara qué significan las excepciones. Ese estándar es el que el objetivo 3B3 le pide aplicar.

:::warning La muestra elegida por comodidad

Si la muestra proviene de una carpeta que el dueño del control preparó para usted, la población es lo que el dueño decidió conservar. Pida el informe sin procesar del sistema y concilie su recuento con un total independiente antes de seleccionar elementos. Una muestra cómoda puede producir un resultado limpio que no dice nada sobre la población, y la brecha suele aparecer en la siguiente revisión externa.

:::
