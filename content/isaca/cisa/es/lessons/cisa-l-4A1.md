---
id: cisa-l-4A1
exam: cisa
lang: es
title: Mapear componentes que entregan un servicio de TI
summary: Una empresa de distribución sufre demoras intermitentes en pedidos. El servicio depende de servidores, almacenamiento
  en la nube, identidad, redes, bases de datos e interfaz con un transportista.
---
:::brief Caso operativo
Una empresa de distribución sufre demoras intermitentes en pedidos. El equipo de aplicaciones informa que su software está disponible y redes dice que no hubo una interrupción. El servicio depende de servidores, almacenamiento en nube, identidad, enlaces de red, bases de datos e interfaz con un transportista.
:::

## Un servicio es más que su aplicación

Los componentes de TI incluyen hardware, software, redes, almacenes de datos, servicios de nube, sistemas de identidad, interfaces, instalaciones y personas que los operan. Un servicio comercial depende de combinaciones de componentes. Una auditoría limitada a la aplicación puede pasar por alto el origen de la demora o una brecha de control en una dependencia.

El servicio de pedidos depende de servidores, almacenamiento, identidad, conectividad, una base de datos e interfaz de transportista. Cada equipo informa que su componente está disponible, pero los pedidos se demoran. El auditor debe mapear la ruta desde la solicitud del cliente hasta la entrega, identificar responsables y examinar evidencia en límites entre componentes.

:::brief La aplicación funciona, pero los pedidos están atascados
La aplicación responde correctamente a usuarios. Los pedidos siguen en una cola porque la interfaz con el transportista repite mensajes fallidos. El problema cruza límites de aplicación, red y proveedor. Auditoría debe determinar quién monitorea la cola, cómo se concilian mensajes y si los informes de nivel de servicio reflejan el efecto comercial.
:::

## Establezca el límite del servicio

Comience por el resultado comercial y rastree la tecnología que lo respalda. Identifique usuarios, procesos, aplicaciones, infraestructura, datos, proveedores y conexiones externas. El límite debe incluir componentes capaces de afectar confidencialidad, integridad o disponibilidad aunque pertenezcan a otro equipo.

Use inventarios, registros de arquitectura, contratos, diagramas operativos, rutas de red y entrevistas. Compare las fuentes porque cualquiera puede estar incompleta. Un registro de compras puede mostrar una suscripción de nube ausente del catálogo de aplicaciones. Un script local puede activar un proceso crítico sin aparecer en un diagrama.

Para cada componente, identifique responsable, propósito, ubicación, criticidad, dependencias y estado de soporte. El responsable debe saber cómo contribuye al servicio y quién puede cambiarlo. Si la responsabilidad se divide entre organización y proveedor, registre el límite y la evidencia que puede entregar cada parte.

## Entienda relaciones entre componentes

Los componentes intercambian datos y dependen unos de otros. Un servicio de inicio de sesión puede depender de DNS, certificados, conectividad y un directorio. Una base de datos puede depender de almacenamiento, respaldo, monitoreo y configuración del sistema operativo. Un servicio puede fallar aunque cada componente funcione por separado si no se controla su relación.

Mapee interfaces importantes. Identifique origen y destino, protocolo o método, horario, dueño de datos, validación, manejo de errores y monitoreo. Determine si una transferencia fallida se repite, se pone en cola, se descarta o se corrige manualmente. Corrobore el diagrama con registros o una revisión paso a paso.

Considere concentración y dependencias compartidas. Varios servicios críticos pueden usar el mismo proveedor de identidad, región de nube, operador de red o plataforma de base de datos. Un componente con muchos dependientes puede causar una interrupción amplia o un gran impacto de seguridad. La gerencia debe conocer estas dependencias al establecer prioridades y planes de recuperación.

## Compruebe propiedad de configuración y cambios

Las configuraciones de componentes influyen en seguridad y comportamiento del servicio. La organización debe conocer el estado aprobado, quién puede cambiarlo y cómo se prueban y monitorean cambios. Una etiqueta de activo o valor predeterminado del proveedor no demuestra que la configuración actual sea adecuada.

Seleccione un componente crítico y compare el estado de producción con documentación aprobada. Revise versión, acceso, capacidad, monitoreo y ajustes de seguridad pertinentes. Investigue desviaciones y confirme su aprobación. Si el proveedor administra el componente, determine qué puede inspeccionar directamente la organización y qué evidencia recibe.

La propiedad de cambios debe ser clara entre límites. Un transportista puede cambiar una función de enrutamiento y la organización controlar su configuración de interfaz. Un cambio del proveedor puede afectar al cliente sin que este lo haya iniciado. Contratos y procedimientos deben definir avisos, pruebas y responsabilidades de respuesta.

| Componente | Dependencia del servicio | Evidencia de auditoría |
| --- | --- | --- |
| Aplicación | Aplica reglas de pedido y crea solicitudes | Versión, configuración, registros de transacción |
| Identidad | Autentica personal y cuentas de servicio | Roles, eventos, revisión de excepciones |
| Base de datos | Almacena pedidos y cambios de estado | Esquema, acceso, integridad, respaldo |
| Red | Conecta usuarios y servicios dependientes | Mapa, monitoreo, capacidad, incidentes |
| Interfaz de proveedor | Envía pedidos al transportista | Contrato, mensajes, conciliación de colas |
| Personal de operaciones | Monitorea y resuelve excepciones | Manuales, tickets, responsables y escalamiento |

## Evalúe soporte, capacidad y ciclo de vida

Los componentes necesitan soporte, capacidades, reserva y mantenimiento. Identifique hardware o software sin soporte, contratos por vencer, limitaciones de recursos y dependencias de especialistas. Un componente viejo no implica automáticamente una falla, pero la gerencia debe comprender riesgos y tratamiento previsto.

Las medidas de capacidad deben reflejar el servicio. La utilización promedio del servidor puede ocultar crecimiento de colas o demanda máxima. Examine volumen de transacciones, tiempo de respuesta, crecimiento de almacenamiento, atrasos de interfaces y periodos comerciales. Determine si los umbrales generan acciones y si los pronósticos incluyen proyectos nuevos.

Los acuerdos de soporte deben identificar quién responde, cómo se canalizan incidentes y qué información está disponible. Si operaciones depende de una persona o proveedor, evalúe continuidad. Los manuales deben reflejar arquitectura actual e identificar dependencias de recuperación.

## Evalúe seguridad de componentes en contexto

Los controles de seguridad abarcan componentes. Acceso, configuración, registros, parches, salvaguardas físicas y protecciones de red deben ajustarse al riesgo. Una aplicación segura puede quedar expuesta por una interfaz de administración o cuenta compartida. Una base protegida aún puede ser vulnerable si los respaldos tienen acceso amplio.

Use enfoque basado en riesgo. Identifique datos sensibles y funciones críticas y luego examine controles de componentes que los almacenan, procesan, transmiten o administran. Revise si los registros cubren eventos importantes y llegan a un responsable. Compruebe que el monitoreo cruce límites de proveedor y organización para correlacionar eventos.

No suponga que un componente es seguro por ser nube, virtualizado o administrado por especialista. Determine configuración y distribución de responsabilidades. La organización debe conservar información suficiente para entender riesgos y responder a incidentes.

## Analice la demora del servicio de pedidos

El auditor mapea la ruta desde entrada de pedido hasta confirmación del transportista. El equipo revisa registros de aplicación, métricas de cola, eventos de red, estado de base de datos y tickets del proveedor. Identifica que la aplicación crea mensajes, el servicio de integración repite entregas fallidas y operaciones no recibe alerta cuando la antigüedad de cola supera el umbral comercial.

El hallazgo debe identificar el control de monitoreo y conciliación faltante en la interfaz. No debe afirmar que fallaron todos los componentes de aplicación. Auditoría puede recomendar responsable, umbral de cola, flujo de excepción y medida integral del servicio. El seguimiento debe confirmar que un mensaje fallido genere alerta oportuna y que la conciliación detecte pedidos faltantes.

## Qué evalúa este objetivo

Busque límites completos de servicio, responsables de componentes, dependencias, interfaces, configuración, capacidad y soporte. La respuesta más sólida rastrea un resultado comercial por varios componentes en lugar de depender del informe de un solo equipo.

:::exam-lens Siga el servicio a través de sus límites
Elija la acción que mapea componentes e interfaces del proceso comercial y prueba responsabilidad y evidencia en dependencias. La disponibilidad aislada de un componente no demuestra que funcione el servicio completo.
:::
