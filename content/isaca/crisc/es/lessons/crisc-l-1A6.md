---
id: crisc-l-1A6
exam: crisc
lang: es
title: "Gestión de activos: saber qué tiene y cuánto vale"
summary: "Muestra cómo el descubrimiento de activos, la propiedad, las líneas base de configuración, el monitoreo continuo y el manejo del fin de vida dan a las evaluaciones de riesgo una visión completa y actual del patrimonio."
review:
  expert: { by: "Hermes Spanish technical review AI", date: "2027-01-01" }
  second: { by: "Hermes Spanish editorial review AI", date: "2027-01-01" }
status: published
---

:::brief El servidor fantasma de Cobalt Retail Group

Un escaneo de vulnerabilidades en Cobalt Retail Group encuentra un servidor sin parches en la subred de finanzas. La base de datos de gestión de configuración enumera 1,840 servidores; el escaneo ve 1,912. Los 72 adicionales incluyen el servidor de finanzas, un clúster de prueba construido por un contratista y varias máquinas virtuales creadas a partir de plantillas que nunca se registraron. El servidor de finanzas aloja un servicio de conciliación de pagos del que depende el equipo de finanzas, y nadie puede nombrar a su dueño. El director de seguridad de la información pide un plan de gestión de activos antes de la próxima auditoría, que es en seis semanas.

:::

## Un inventario de activos es un control de riesgo, no una hoja de cálculo

Toda decisión de riesgo depende de saber qué existe. No puede evaluar el riesgo de un sistema que no ha encontrado, aplicar un parche a un dispositivo que no puede ver ni retirar datos que no puede localizar. El inventario es el primer control del proceso de gestión de activos porque determina si todos los demás controles tienen una población completa sobre la cual trabajar.

El glosario de ISACA describe la arquitectura empresarial como una descripción del diseño fundamental subyacente de los componentes del sistema de negocio, sus relaciones y cómo respaldan los objetivos de la organización. La gestión de activos es la capa operativa debajo de esa descripción. La arquitectura dice qué debería existir y cómo encaja. El inventario dice qué existe realmente, dónde y quién es su dueño.

Una lista completa pero sin dueño es solo medio útil. Una lista que tiene dueños pero omite 72 servidores da una falsa tranquilidad. La meta es ambas cosas: completitud y responsabilidad.

## Qué cuenta como activo

Los equipos suelen tratar el inventario de activos como una lista de servidores. El trabajo de riesgo necesita una visión más amplia.

| Clase de activo | Atributo que importa para el riesgo | Dueño típico | Pregunta de riesgo que responde |
|---|---|---|---|
| Hardware y máquinas virtuales | Ubicación, criticidad, nivel de parches | Equipo de infraestructura | ¿Qué se puede atacar o fallar? |
| Aplicaciones y servicios | Proceso de negocio respaldado, datos que contiene | Dueño de la aplicación | ¿Qué resultado de negocio depende de ella? |
| Datos y registros | Clasificación, retención, impacto de privacidad | Custodio de datos | ¿Cuánto costaría una pérdida o filtración? |
| Cuentas e identidades | Nivel de privilegio, dueño, último uso | Equipo de identidad | ¿Quién puede llegar a qué? |
| Proveedores y servicios | Contrato, acceso, ruta de salida | Gerente de proveedores | ¿Qué dependencia queda fuera de la organización? |
| Instalaciones y red | Zona, redundancia, acceso físico | Equipos de instalaciones y red | ¿Qué punto único de falla existe? |

Las columnas muestran por qué una lista simple de dispositivos no basta. El servidor de finanzas del escaneo de Cobalt importa por el proceso que respalda y los datos que contiene, no por su posición en el rack.

## Un ejemplo trabajado: conciliar tres listas para encontrar la brecha

Cobalt tiene tres fuentes de verdad que no coinciden. La base de datos de gestión de configuración viene de la mesa de servicio. El escáner de vulnerabilidades descubre hosts en la red. El equipo de finanzas mantiene su propia lista de sistemas que respaldan el cierre de mes. Conciliarlas es el trabajo.

1. Compare la lista del escáner con la base de datos de configuración. Los 72 hosts que faltan en la base de datos están sin gestionar o mal registrados. Cada uno necesita una verificación.
2. Para cada host faltante, encuentre el contacto de negocio. El servidor de finanzas se remonta a un servicio de conciliación que el equipo de finanzas reconoce. El clúster de prueba se remonta a un contratista que se fue.
3. Asigne un dueño y una criticidad a cada activo confirmado. Si no se encuentra un dueño, trate el activo como no gestionado y aíslelo hasta que se nombre uno.
4. Registre los activos faltantes, retire los duplicados y registre la razón de cualquier host que quede fuera de la base de datos.
5. Agregue una verificación de descubrimiento al cierre mensual para que los hosts nuevos se comparen con el registro antes del próximo escaneo.

El último paso es lo que convierte una limpieza en un control. Sin él, la brecha regresa en cuanto se clona una plantilla.

## La gestión de configuración mantiene verdadero el inventario

Saber que un activo existe no es lo mismo que saber qué contiene. NIST SP 800-128 aborda la gestión de configuración enfocada en seguridad de los sistemas de información. Supone que la seguridad de la información es parte integral de la gestión de configuración general de una organización, con foco en los ajustes de seguridad que hacen confiable a un sistema.

Una línea base de configuración es el estado aprobado de un sistema: versión del sistema operativo, nivel de parches, servicios habilitados, cuentas presentes y ajustes de seguridad. Cuando un sistema se desvía de la línea base, la desviación es un evento de riesgo esperando un disparador. Un servicio nuevo abierto para una sesión de diagnóstico y nunca cerrado es un cambio pequeño con una vida larga.

El ciclo práctico tiene cuatro pasos:

- Defina la línea base para cada clase de activo.
- Detecte desviaciones mediante escaneo o evaluación de configuración.
- Apruebe o rechace el cambio mediante el proceso de cambio.
- Actualice la línea base cuando un cambio aprobado se vuelva permanente.

El inventario y la línea base de configuración trabajan juntos. El inventario responde qué existe. La línea base responde en qué estado debería estar. Un activo sin línea base no se puede evaluar por desviaciones.

## El monitoreo continuo convierte el inventario en visibilidad

NIST SP 800-137 describe el desarrollo de una estrategia de monitoreo continuo y la implementación de un programa de monitoreo continuo. Su propósito incluye visibilidad sobre los activos de la organización, conciencia de amenazas y vulnerabilidades, y visibilidad sobre la eficacia de los controles de seguridad desplegados.

Para la gestión de activos, el monitoreo continuo cambia la pregunta de "¿la lista está completa hoy" a "¿con qué rapidez la lista refleja la realidad". Tres medidas ayudan:

- Tiempo desde la conexión de un activo hasta su registro.
- Porcentaje de activos descubiertos con un dueño y una criticidad nombrados.
- Porcentaje de activos que reportan una evaluación de configuración actual.

Estas medidas son más útiles que un porcentaje de finalización de una sola vez. Un registro que estaba 100 por ciento completo el trimestre pasado y está 80 por ciento completo hoy le dice que el proceso no se mantiene al día.

## Fin de vida: datos, medios y retiro

Los activos salen de servicio, y el riesgo no siempre se va con ellos. El glosario de ISACA define el ciclo de vida de los datos como la secuencia de pasos por los que pasan los datos, desde la recolección o generación hasta el archivado o la eliminación al final de su vida útil. El retiro es un paso de ese ciclo, no una ocurrencia tardía.

Cuando Cobalt da de baja un servidor, el plan debe responder cuatro preguntas:

1. ¿Qué datos están en el activo y dónde se clasifican?
2. ¿Los datos se migran, se archivan o se destruyen?
3. ¿Cómo se desinfectan los medios y quién lo verifica?
4. ¿Qué rutas de acceso, certificados y cuentas se eliminan?

La cuarta pregunta es la que los equipos olvidan. Un servidor dado de baja puede conservar una cuenta de servicio en el directorio, un registro DNS o una regla de firewall que mantiene una ruta abierta. El activo se fue; el acceso permanece. Cierre el acceso como parte del registro de retiro.

:::warning Un inventario que solo cuenta lo que conoce la mesa de servicio

Si su registro de activos se construye con órdenes de compra y tickets de servicio, omitirá todo lo que llegó por un contratista, una consola de nube o un clon de plantilla. Compare el registro con el descubrimiento de red a un intervalo regular y trate cada host sin explicación como un incidente hasta que un dueño lo reclame. La alternativa es una evaluación de riesgo que describe una organización más pequeña que la que realmente opera.

:::

:::exam-lens Vincular la completitud del inventario de activos con la visibilidad de riesgo

La gestión de activos alimenta la visibilidad de riesgo solo cuando el inventario está completo, y este objetivo gira en torno a distinguir un inventario de activos de una línea base de configuración, un escaneo de descubrimiento y una lista de retención de datos. Un escenario puede mostrar un registro incompleto, un servidor sin dueño, una desviación de configuración o un dispositivo dado de baja con credenciales activas. La prioridad es establecer primero la completitud y la propiedad, y luego mantener el registro verdadero mediante la gestión de configuración y el monitoreo continuo. Las confusiones comunes incluyen tratar un escaneo de descubrimiento como el inventario, tratar una línea base de configuración como un proyecto de una sola vez y tratar la baja como una tarea de hardware en lugar de una tarea de datos y acceso. Una lista sin dueño no es un registro de activos para fines de riesgo.

:::

## Volver al servidor fantasma de Cobalt

Cobalt concilia las listas en cinco días hábiles. El servidor de finanzas recibe un dueño, una calificación de criticidad y una ventana de parches. El clúster de prueba del contratista se aísla y luego se reconstruye bajo una plantilla registrada. Los hosts restantes se registran o se documentan como excepciones con una razón.

El escaneo y el registro ahora se ejecutan en el mismo ciclo mensual, y la diferencia entre ellos se informa al comité de riesgo como un asunto abierto. El registro no es perfecto. Está medido, tiene dueño y está mejorando, que es lo que un control de gestión de activos debe parecer.
