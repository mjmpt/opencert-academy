---
id: crisc-l-3B2
exam: crisc
lang: es
title: "Diseño de controles: elegir salvaguardas que se ajusten al riesgo"
summary: "Explica cómo seleccionar, diseñar, implementar y analizar controles de sistemas de información para que cada control responda a un objetivo declarado, se ajuste al entorno y produzca evidencia que pueda evaluarse."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief El hallazgo de acceso a facturación de Meridian Water Authority

Meridian Water Authority atiende a 380,000 hogares mediante una plataforma de facturación que mantiene un proveedor de servicios gestionados. Una auditoría interna descubre que la plataforma tiene un control de revisión de accesos en el papel, pero las dos últimas revisiones trimestrales se firmaron en menos de un día, y seis cuentas de contratistas creadas entre revisiones seguían con acceso a producción. El comité de auditoría acepta el hallazgo y pide al equipo de riesgos rediseñar el control antes de que empiece la temporada alta de facturación en diez semanas. El dueño del riesgo ya aprobó un plan de tratamiento para reducir el acceso no autorizado, así que la pregunta ya no es si actuar sino qué control seleccionar y cómo hacerlo funcionar.

:::

## Empiece por el objetivo del control

El hallazgo de auditoría de Meridian no es una solicitud de un producto específico. Es una declaración de que una decisión de tratamiento de riesgo, reducir la probabilidad de acceso no autorizado a los datos de facturación, no se ha convertido en un control que funcione. La primera tarea es formular el objetivo del control en términos claros. El glosario de ISACA define el objetivo de control como una declaración del resultado o propósito deseado que se debe lograr al implementar procedimientos de control en un proceso determinado. Para Meridian, podría decir: el acceso a las funciones de facturación de producción se concede solo a personas aprobadas, se revisa a un intervalo definido y se retira cuando ya no se necesita.

Un objetivo claro hace tres cosas. Nombra la población (cuentas de facturación de producción), la condición que debe cumplirse (el acceso está aprobado y vigente) y la evidencia que lo demuestra (un registro de aprobación vinculado a la cuenta y al revisor). Sin esas tres partes, los equipos discuten si un control está hecho y los auditores discuten qué muestrear. Con ellas, el diseño se convierte en una serie de decisiones comprobables.

Aquí es donde fallan muchos programas de control. Un equipo recibe un hallazgo de auditoría y recurre a la herramienta más familiar: una hoja de cálculo trimestral, un flujo de trabajo nuevo o una demostración de producto. La herramienta puede ser buena, pero la selección sin un objetivo produce un control que no se puede evaluar. Un control existe para lograr un resultado, no para ocupar una línea en un registro.

## Selección: catálogo, línea base y adaptación

NIST SP 800-53 ofrece un catálogo de controles de seguridad y privacidad para sistemas de información y organizaciones, diseñado para proteger las operaciones y los activos organizativos, a las personas, a otras organizaciones y a la nación frente a un conjunto diverso de amenazas y riesgos. La palabra catálogo importa. Un catálogo es un menú de opciones con orientación, no una prescripción de que toda organización deba implementar cada elemento. NIST indica que los controles son flexibles y personalizables y se implementan como parte de un proceso de toda la organización para gestionar el riesgo.

La selección empieza por una línea base: el conjunto de controles que una organización exige para un tipo de sistema o de datos. Una línea base ahorra tiempo porque recoge decisiones que la organización ya tomó. Se vuelve peligrosa cuando los equipos la copian sin adaptarla. La adaptación plantea cuatro preguntas para cada control candidato:

1. ¿El control aborda el escenario de riesgo que registramos?
2. ¿Qué parámetros deben cambiar para nuestro entorno, como la frecuencia de revisión o el período de retención?
3. ¿Podemos heredar el control de un proveedor o una plataforma, y qué evidencia demuestra que opera?
4. ¿Se necesita un control compensatorio cuando no se puede aplicar el control estándar?

NIST SP 800-37 describe el marco de gestión de riesgos como un proceso disciplinado, estructurado y flexible para gestionar el riesgo de seguridad y privacidad que incluye la categorización; la selección, implementación y evaluación de controles; las autorizaciones de sistemas y controles comunes; y el monitoreo continuo. Dos ideas de esa lista merecen atención. La categorización fija el nivel de impacto que impulsa la elección de la línea base. Los controles comunes se comparten entre sistemas y se pueden heredar, pero la herencia es una afirmación que necesita evidencia. Si la plataforma de facturación de Meridian funciona en el entorno de un proveedor, el proveedor puede ser dueño de la plataforma de identidad, pero Meridian aún debe confirmar que la revisión de accesos del proveedor cubre las cuentas de contratistas de Meridian.

Un registro de selección sencillo ayuda. Para cada control, escriba el riesgo que aborda, el objetivo que cumple, si es nuevo o heredado, las opciones de parámetros y el motivo de cualquier desviación. Ese registro es lo que permite a un evaluador posterior entender por qué existe el control.

## Diseñe el control como un conjunto de pasos observables

Un diseño de control describe cómo opera el control, no solo qué pretende. El diseño debe responder quién realiza cada paso, cuándo, sobre qué población, con qué entrada y qué registro queda. La tabla siguiente muestra las decisiones de diseño que más importan para la revisión de accesos de Meridian.

| Decisión de diseño | Pregunta que se debe resolver | Ejemplo de Meridian |
|---|---|---|
| Momento | ¿Preventivo o detective? | Preventivo en el aprovisionamiento, detective en la revisión trimestral |
| Frecuencia | ¿Con qué frecuencia y coincide con el riesgo? | Aprobación continua antes del acceso, revisión mensual de cuentas de contratistas |
| Automatización | ¿Qué pasos puede imponer el sistema? | El flujo de trabajo bloquea el acceso a producción hasta que un aprobador firma |
| Población | ¿Qué se revisa exactamente? | Todas las cuentas de facturación de producción, incluidas contratistas y cuentas de servicio |
| Evidencia | ¿Qué registro demuestra que el paso ocurrió? | Ticket de aprobación vinculado a la cuenta, el revisor, la fecha y el rol |
| Manejo de fallas | ¿Qué ocurre cuando se omite un paso? | El acceso se suspende automáticamente después de la fecha límite |

La tabla convierte un compromiso vago en un diseño comprobable. Si el equipo elige una revisión manual trimestral, el diseño debe indicar cómo se extrae la población, quién la compara con el sistema de recursos humanos y qué ocurre con las cuentas sin aprobador. Si el equipo elige el aprovisionamiento automatizado, el diseño debe indicar quién mantiene las reglas de aprobación y cómo se manejan las excepciones cuando un aprobador no está disponible.

Los tipos de control son un vocabulario útil, no una tarjeta de puntuación. Los controles preventivos detienen un evento, los detectives lo encuentran y los correctivos reducen su efecto. La mayoría de los escenarios de riesgo necesitan más de un tipo. Un paso de aprobación preventivo detiene el acceso no autorizado, y una revisión detective encuentra el acceso que se coló. La eliminación correctiva limita el daño cuando ambos fallan. La pregunta de diseño es qué combinación reduce el riesgo a un nivel aceptable con un costo que la organización seguirá pagando.

## La implementación es un proyecto de cambio con un dueño

La selección y el diseño producen un documento. La implementación produce un control que funciona. NIST SP 800-37 enumera la implementación de controles como un paso distinto por una razón. Entre ambos hay un cambio: configuración de un flujo de trabajo nuevo, ayudas de trabajo nuevas, capacitación para revisores, fuentes de datos y un calendario. El dueño del control es la persona a quien la empresa ha asignado la autoridad y la responsabilidad de tomar decisiones relacionadas con el control. Esa persona necesita la autoridad para cambiar el proceso y la responsabilidad de responder por si opera o no.

Para Meridian, la implementación incluye cuatro piezas de trabajo:

- Configurar el flujo de trabajo para que el acceso a facturación de producción no se pueda conceder sin un registro de aprobación.
- Construir la extracción mensual que enumera cada cuenta activa y su aprobador.
- Capacitar a los revisores sobre qué están aprobando, incluido por qué un contratista con acceso a producción es distinto de un usuario de informes de solo lectura.
- Definir la ruta de escalamiento para las cuentas sin respuesta en la fecha límite de la revisión.

La implementación también tiene un modo de falla fácil de pasar por alto: el control funciona en un piloto pero no en la rutina. Un revisor que recibe una lista de 400 cuentas sin contexto aprobará todas. El diseño debe incluir la información que un revisor necesita para tomar una decisión real, como el rol, el último inicio de sesión, el gerente y el dueño del sistema. Si el revisor no puede decir si una cuenta debería existir, el control no está implementado aunque el flujo de trabajo esté activo.

## Análisis: juzgar suficiencia, eficacia y madurez

Una vez que un control opera, el equipo de riesgos analiza la evidencia para decidir si el tratamiento del riesgo está funcionando. NIST SP 800-53A ofrece una metodología y un conjunto de procedimientos para realizar evaluaciones de controles de seguridad y privacidad, e incluye orientación sobre el análisis de los resultados de la evaluación. El análisis debe separar tres preguntas que a menudo se mezclan:

| Pregunta | Qué pregunta | Evidencia típica |
|---|---|---|
| ¿Es suficiente el control? | ¿Este diseño reduciría el riesgo al nivel objetivo si funcionara? | Recorrido del diseño, escenario de riesgo, objetivo del control |
| ¿Es eficaz el control? | ¿Operó como se diseñó durante el período? | Muestra de aprobaciones, excepciones, marcas de tiempo, firma del revisor |
| ¿Es maduro el entorno de control? | ¿Puede la organización sostener y mejorar los controles? | Tendencias, hallazgos repetidos, velocidad de remediación, claridad de propiedad |

La suficiencia es un juicio de diseño. Si Meridian revisa solo a empleados de tiempo completo e ignora las cuentas de contratistas, el diseño es insuficiente para el riesgo, sin importar cuán perfectamente se ejecute la revisión. La eficacia es un juicio de operación. Una revisión bien diseñada que se omitió durante dos trimestres es ineficaz durante ese período. La madurez es un juicio más amplio sobre si el proceso es consistente, medido y está mejorando.

Los resultados de la evaluación deben alimentar el registro de riesgos, no un archivador. Cuando una evaluación de control encuentra excepciones, el profesional de riesgos registra si el riesgo sigue dentro de la tolerancia, si el control necesita rediseño y qué acción se requiere. NIST SP 800-37 usa un plan de acción e hitos para dar seguimiento al trabajo pendiente. El plan conecta el hallazgo con un compromiso con fecha, que es el tema de la lección sobre planes de acción de riesgo más adelante en este dominio.

:::warning Un control que produce una firma, no una decisión

Si los revisores aprueban cada cuenta en minutos, el control está produciendo firmas, no decisiones. Verifique qué información ve el revisor y si alguna vez alguna cuenta se ha eliminado por la revisión. Una revisión que nunca ha rechazado una cuenta no está automáticamente rota, pero merece una prueba: tome tres cuentas activas y pida al revisor que explique por qué cada una sigue necesitando acceso. Si el revisor no puede responder, al diseño le falta el contexto que hace funcionar el control.

:::

## Un ejemplo trabajado: tres diseños para las cuentas de contratistas de Meridian

El equipo de riesgos compara tres diseños para el problema de acceso de contratistas. El escenario de riesgo es acceso no autorizado a datos de facturación de producción mediante una cuenta de contratista no eliminada. La probabilidad se evalúa como alta porque se encontraron seis cuentas, y el impacto es alto porque los datos incluyen detalles de pago. El equipo puntúa cada opción según reducción del riesgo, esfuerzo, calidad de la evidencia y ajuste operativo.

| Opción de diseño | Cómo funciona | Reducción del riesgo | Debilidad principal |
|---|---|---|---|
| A. Revisión manual trimestral de todas las cuentas | El gerente revisa una extracción cada trimestre | Media | Lenta, evidencia débil, omite cuentas creadas entre revisiones |
| B. Aprovisionamiento automatizado con aprobación antes del acceso | El flujo de trabajo bloquea el acceso hasta que un aprobador firma, y el acceso vence al terminar el contrato | Alta | Requiere un flujo confiable de fechas de fin de contrato |
| C. Aprovisionamiento automatizado más informe mensual de excepciones | Opción B más un informe mensual de cuentas sin inicio de sesión reciente o con contrato vencido | Alta | Más esfuerzo operativo para resolver excepciones |

La opción B aborda el lado preventivo, pero su debilidad es real: si el flujo de fechas de fin llega tarde, la cuenta permanece. La opción C agrega una verificación detective que captura la falla. El equipo selecciona la opción C y registra el diseño: el sistema de gestión de contratistas envía las fechas de fin semanalmente, el flujo de trabajo bloquea el acceso nuevo sin aprobación y el informe mensual llega al dueño del control con una ventana de respuesta de cinco días. El objetivo del control, el diseño, el dueño y la evidencia quedan por escrito antes de que empiece la implementación.

:::exam-lens Diseñar y evaluar un control que se ajuste al riesgo

Una decisión de tratamiento de riesgo solo es útil cuando se convierte en un control que puede evaluarse. Un escenario puede describir un control elegido directamente de un marco, una línea base copiada sin adaptación, un control sin dueño o resultados de evaluación que no se analizan. Los juicios abarcan formular el objetivo del control, seleccionar y adaptar el control, asignar un dueño del control y juzgar la suficiencia por separado de la eficacia operativa. Las confusiones comunes incluyen tratar un catálogo como una lista obligatoria, tratar un control heredado como uno que no necesita evidencia, tratar un control documentado como uno implementado y tratar una alta tasa de aprobación de la muestra como prueba de que el diseño aborda el riesgo. Un control puede operar exactamente como se diseñó y aun así ser el control equivocado para el riesgo.

:::

## De vuelta a la temporada alta de Meridian

Meridian implementa el flujo de trabajo en seis semanas y ejecuta el primer informe de excepciones en la semana ocho. El informe encuentra 11 cuentas de contratistas sin inicio de sesión reciente, y el dueño del control elimina 9 y documenta 2 con razones de negocio. El comité de auditoría recibe un análisis de una página: el cambio de diseño, el primer mes de evidencia, las dos excepciones abiertas y la calificación de riesgo restante.

El hallazgo se cierra porque el equipo de riesgos puede mostrar el objetivo del control, el diseño adaptado, la evidencia de implementación y los resultados operativos. Esa cadena es lo que describe el objetivo 3B2. Un control no es un documento en un marco. Es una decisión sobre el riesgo que se ha convertido en un proceso que alguien posee y una evaluación que alguien puede repetir.
