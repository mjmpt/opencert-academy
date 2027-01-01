---
id: crisc-l-4A8
exam: crisc
lang: es
title: "Evaluar la tecnología emergente antes de que el negocio se comprometa"
summary: "Explica cómo evaluar la nube, la inteligencia artificial, zero trust y otras tecnologías emergentes en busca de amenazas, vulnerabilidades y oportunidades antes de que un piloto se convierta en una dependencia."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief El piloto de seis semanas de Northline Freight

Northline Freight quiere un asistente generativo que redacte respuestas a correos de servicio al cliente, y el director de operaciones quiere reemplazar la red privada virtual con un diseño de zero trust. El equipo de almacén también propuso sensores IoT de cadena de frío y un robot de lectura de facturas. La junta aprobó un piloto de seis semanas. El proveedor pide 18 meses de transcripciones de chat para ajustar el modelo, y al equipo de seguridad se le pide aprobar el piloto antes de la próxima reunión de la junta. El profesional de riesgo recibe cuatro propuestas, una línea de presupuesto y casi nada de tiempo. Ella decide puntuar las propuestas con los mismos criterios y adjuntar condiciones a cualquier aprobación.

:::

## La tecnología emergente sigue siendo una decisión de riesgo

La palabra emergente describe cuánto se sabe de una tecnología, no si puede evaluarse. El temario de este dominio pide al profesional evaluar tecnologías emergentes y cambios al entorno en busca de amenazas, vulnerabilidades y oportunidades. El método es conocido: comprender el caso de uso, los datos, la dependencia y la ruta de salida, y luego comparar el resultado con el apetito de riesgo de la organización.

La novedad cambia la incertidumbre, no la pregunta. Un equipo que nunca ha ejecutado un modelo en producción no sabe cómo falla. Un equipo que nunca ha salido de un servicio de nube no sabe qué tan difícil es irse. Trate la primera revisión como un ejercicio de recolección de evidencia. Pida documentación al proveedor, pida al negocio la decisión que respalda el piloto y escriba qué haría que la organización se detuviera.

La evaluación debe cubrir oportunidades y amenazas. Un servicio nuevo puede reducir el manejo manual, acortar el tiempo de recuperación o eliminar un punto único de falla. Una revisión de riesgo que solo enumera objeciones será esquivada por un patrocinador de negocio que tiene una fecha límite.

## La nube cambia el límite, no la responsabilidad

NIST SP 800-145 define la computación en la nube como un modelo para habilitar acceso de red ubicuo, conveniente y bajo demanda a un conjunto compartido de recursos de cómputo configurables. La misma definición señala cinco características esenciales, tres modelos de servicio y cuatro modelos de despliegue. Esas categorías no son trivia. El modelo de servicio indica qué capa opera el proveedor y qué capa sigue controlando su equipo. El modelo de despliegue indica quién comparte la infraestructura y dónde están los datos.

Para Northline, el asistente funciona como software como servicio. El proveedor opera el modelo y la aplicación, y Northline sigue siendo dueño de los datos que envía, de las identidades que llegan al servicio y de la decisión de conservar o eliminar la salida. El equipo de riesgo hace cuatro preguntas antes del piloto: qué datos salen de la organización, quién puede acceder a ellos dentro del proveedor, dónde se almacenan y cómo se devuelven o eliminan al salir.

La nube no elimina la responsabilidad. Mueve el límite del control. El contrato, la integración de identidad, la configuración de registro y el plan de salida son la evidencia de que el límite se gestiona.

## El riesgo de la IA necesita su propio marco

NIST publicó el marco voluntario de gestión de riesgos de inteligencia artificial (AI RMF 1.0, o framework 1.0) para ayudar a las organizaciones a gestionar los riesgos asociados con la inteligencia artificial. El marco está destinado a uso voluntario y se centra en incorporar la confiabilidad en el diseño, el desarrollo, el uso y la evaluación. Es una guía, no un certificado, y usarlo no prueba que un modelo sea seguro.

Una revisión práctica pregunta qué se le permite hacer al modelo, de qué datos aprende, quién revisa su salida y cómo se detecta una respuesta incorrecta. Para el asistente de correo de Northline, las respuestas dan forma al piloto. El asistente redacta respuestas y una persona las envía. El proveedor no puede entrenar con datos de Northline a menos que el contrato lo diga. Los prompts y las salidas se registran durante un periodo limitado. El piloto excluye números de cuenta y registros de quejas hasta que se acuerde el manejo de datos.

Escriba las respuestas en los términos del piloto. Un marco que solo vive en una diapositiva no restringe al proveedor, el flujo de datos ni a la persona que quiere salir a producción antes de tiempo.

## Zero trust es un principio de diseño, no un producto

NIST SP 800-207 describe zero trust como un conjunto de paradigmas que mueven las defensas de perímetros estáticos basados en red hacia un enfoque en usuarios, activos y recursos. Declara que zero trust supone que no se otorga confianza implícita a activos o cuentas de usuario solo por la ubicación o propiedad de la red. La autenticación y la autorización se tratan como funciones separadas que se realizan antes de establecer una sesión a un recurso.

Esa definición cambia la pregunta que Northline debe formular. La pregunta no es "qué producto dice zero trust en la caja" sino "qué recursos alcanza esta sesión y qué prueba que el usuario y el dispositivo deben alcanzarlos". Un proveedor puede vender una pasarela, una verificación de postura o una herramienta de microsegmentación. La arquitectura es el conjunto de decisiones sobre identidad, estado del dispositivo, sensibilidad del recurso y registro.

Una primera fase razonable limita el acceso a la aplicación más sensible, exige autenticación fuerte y registra cada sesión. El equipo mide cuántas rutas de acceso siguen dependiendo de la ubicación de red anterior. Un piloto que solo renombra la red privada virtual no ha probado el diseño.

## Ejemplo trabajado: puntuar cuatro propuestas

El equipo de riesgo de Northline puntúa las cuatro propuestas con las mismas cuatro dimensiones: sensibilidad de los datos, reversibilidad, dependencia del proveedor y capacidad de detectar una falla. La tabla registra el resultado y la decisión.

| Propuesta | Datos involucrados | Reversibilidad | Dependencia del proveedor | Detectabilidad | Decisión del piloto |
|---|---|---|---|---|---|
| Asistente de redacción de correo | Mensajes de clientes, sin números de cuenta | Alta, solo borradores | Alta, modelo y plataforma | Borradores revisados por una persona | Aprobar con límites de datos y revisión humana |
| Reemplazo de red por zero trust | Metadatos de sesión y acceso a recursos | Media, por fases según la aplicación | Alta, pasarela y proveedor de identidad | Registros de sesión y decisiones de política | Piloto en una aplicación sensible |
| Sensores IoT de cadena de frío | Temperatura y ubicación | Media, hardware instalado | Alta, firmware del dispositivo y nube | Alertas del dispositivo, limitadas por cobertura | Aplazar hasta acordar un estándar de dispositivos |
| Robot de lectura de facturas | Facturas de proveedores | Baja, alimenta el sistema de pagos | Media, modelo y flujo de trabajo | Solo muestreo y conciliación | Rechazar por ahora, revisar con un control separado |

El asistente de correo obtiene una buena puntuación en reversibilidad porque una persona envía cada respuesta. Obtiene una mala puntuación en manejo de datos hasta que el contrato bloquea el entrenamiento con datos de Northline y fija un periodo de retención. El piloto se aprueba con esas condiciones y una fecha de revisión.

La propuesta de zero trust es un cambio de diseño en lugar de un nuevo almacén de datos. Reduce la confianza implícita en la red pero agrega una dependencia del proveedor de identidad y la pasarela. El piloto se limita a una aplicación sensible, con autenticación fuerte, autorización por sesión y registro, y una medida de cuántas rutas de acceso aún dependen de la red anterior.

La propuesta de sensores parece simple y no lo es. Los dispositivos estarán en almacenes durante años, necesitan identidad y parches, y crean una dependencia de un proveedor que puede cambiar de dueño. La decisión es aplazar, no porque los sensores sean malos, sino porque la organización no tiene un estándar de ciclo de vida de dispositivos que aplicar.

El robot de facturas se rechaza para el piloto porque un error fluye directamente al pago. Eso no cierra la idea. Mueve la conversación a un caso de uso más estrecho con un control de conciliación y una auditoría de muestra.

## Ejecute el piloto con criterios de salida

Un piloto es un experimento acotado con una decisión al final. Use una secuencia corta para mantenerlo acotado.

1. Declare la hipótesis y la medida que sustentaría escalar o detener.
2. Clasifique los datos y limite el piloto al conjunto menos sensible que pueda probar la hipótesis.
3. Acuerde términos contractuales para entrenamiento, retención, acceso, notificación de brechas y eliminación.
4. Implemente controles: inicio de sesión único, privilegio mínimo, registro, revisión humana y un interruptor de apagado.
5. Monitoree el uso y recolecte evidencia para la fecha de revisión.
6. Decida escalar, extender con nuevas condiciones o detener, y registre la razón.

Los criterios de salida deben escribirse antes de que empiece el piloto. Un piloto que termina con "a los usuarios les gustó" midió entusiasmo, no riesgo. Un piloto que termina con evidencia sobre flujos de datos, tasas de error y operación de controles da a la junta algo que puede aprobar o rechazar.

:::predict Un proveedor dice que su producto "entrega zero trust" porque verifica la postura del dispositivo al iniciar sesión. Northline todavía permite que cualquier portátil de la empresa en la red de oficina alcance cada aplicación interna sin otra verificación. ¿El diseño es de zero trust?

No. Una verificación de postura al iniciar sesión es una entrada. Zero trust supone que no hay confianza implícita basada en la ubicación de red y autoriza cada sesión a un recurso específico. La red de oficina todavía otorga alcance amplio a las aplicaciones internas. El equipo debe mapear el acceso a recursos, exigir autenticación y autorización para cada sesión y reducir el movimiento lateral antes de llamar al diseño zero trust.

:::

:::exam-lens Evaluar amenazas y oportunidades de tecnología emergente

Las tecnologías emergentes exigen una evaluación de amenazas, vulnerabilidades y oportunidades antes de que la adopción avance. Un escenario puede describir un servicio de nube, un piloto de inteligencia artificial o una propuesta de zero trust con una afirmación de proveedor adjunta. Las decisiones que deben separarse son el modelo de servicio y despliegue, el límite de datos y control, la naturaleza voluntaria de un marco de riesgo y la diferencia entre una función de producto y un principio de arquitectura. Las confusiones comunes incluyen tratar la nube como automáticamente menos segura o automáticamente conforme, tratar el marco de riesgo de IA como una certificación, tratar zero trust como un segmento de red o un solo producto, y tratar la aprobación de un piloto como aprobación de producción. El patrón seguro es acotar el piloto, limitar los datos, escribir criterios de salida y mantener la decisión con el responsable de negocio.

:::

## De vuelta al piloto de Northline

La junta recibe una decisión de una página. El asistente de correo funciona durante seis semanas con un buzón limitado, sin números de cuenta, revisión humana y un contrato que bloquea el entrenamiento con datos de Northline. La propuesta de sensores espera un estándar de dispositivos. El robot de facturas regresa como un experimento más estrecho con un paso de conciliación.

El equipo de riesgo también entrega al director de operaciones un mapa de zero trust: qué recursos son alcanzables desde la red de oficina, qué sesiones dependen de la ubicación en lugar de la identidad y qué aplicación debería ser la primera en exigir autorización por sesión. El piloto no convirtió a Northline en zero trust. Dio a la organización una forma de probar la afirmación y un registro de lo que aún debe cambiar.
