---
id: cisa-l-4A4
exam: cisa
lang: es
title: Auditar interfaces desde el origen hasta el destino
summary: La plataforma de pedidos de un minorista envía ventas, pagos y envíos a varios servicios. Los estados no coinciden
  y cada dueño de sistema afirma que su aplicación funciona bien.
---
:::brief Caso operativo
La plataforma de pedidos de un minorista envía registros de ventas, pagos y envíos a varios servicios. Atención al cliente ve estados que no coinciden, pero cada responsable dice que su aplicación funciona correctamente.
:::

## Una interfaz es un límite de control

Las interfaces de sistemas transfieren información o solicitudes entre aplicaciones, bases de datos, dispositivos, organizaciones y proveedores. Pueden ser archivos por lotes, API, colas de mensajes, enlaces entre bases de datos o intercambios manuales. Un servicio puede fallar en una interfaz mientras ambos extremos parecen saludables.

La plataforma envía ventas, pagos y envíos a varios servicios. Atención al cliente observa estados inconsistentes. Auditoría debe mapear el flujo, identificar responsables de origen y destino y determinar cómo se validan, transmiten, reciben y concilian registros.

:::brief Se acepta un pedido, pero nunca llega el estado de pago
El proveedor de pagos procesó una transacción, pero la respuesta a la plataforma agotó el tiempo. El proveedor muestra el pago completado y el pedido sigue pendiente. La interfaz necesita una ruta de excepción que detecte la discrepancia, asigne responsable y concilie la transacción antes de volver a cobrar.
:::

## Documente interfaz y propósito

Para interfaces importantes, registre origen, destino, responsable, elementos de datos, dirección, frecuencia, método, autenticación, manejo de errores y propósito comercial. Identifique si el intercambio es sincrónico o programado y si participa un proveedor o intermediario. La documentación debe reflejar operación actual, no solo el diseño original.

Compare inventarios de interfaz con diagramas, contratos, ajustes de aplicaciones y registros operativos. Busque extracciones no documentadas, conexiones de soporte y scripts locales. Una transferencia pudo comenzar como solución temporal y volverse una ruta crítica sin propiedad formal.

Determine qué campos de datos son autoritativos. Un código de estado puede tener significado distinto en dos aplicaciones. Una tabla de mapeo debe definir traducciones y controlarse cuando cambia. Si se transforman datos, documente la lógica y pruebe que el significado se preserve.

## Proteja datos en tránsito y en los extremos

Las interfaces deben usar identidades, acceso y protecciones de transmisión aprobados según datos y riesgo. El origen debe enviar solo información necesaria. El destino debe validar remitente y datos. Las credenciales y claves necesitan almacenamiento, rotación y revocación controlados. Varios equipos pueden compartir esos controles, por lo que las responsabilidades deben estar claras.

Revise quién puede crear o cambiar una interfaz, destino, mapeo y horario. Un desarrollador que puede redirigir una fuente podría exponer información o alterar registros. Los cambios deben autorizarse, probarse y registrarse. Los cambios del proveedor pueden afectar interfaces de clientes y necesitan aviso y análisis de impacto.

Inspeccione registros de intentos de conexión, fallas, reintentos y cambios administrativos. Los registros deben ayudar a investigar sin exponer datos sensibles innecesarios. Si el proveedor conserva los registros de origen, establezca cómo los solicita la organización y cuánto tiempo están disponibles.

## Valide integridad y exactitud

Los controles deben detectar registros faltantes, duplicados, alterados o fuera de orden. Las técnicas pueden incluir totales de control, conteos, sumas de verificación, acuses, números de secuencia, reglas de validación y conciliación. El diseño debe ajustarse a la transacción y sistemas. Un conteo puede revelar registros faltantes, no valores incorrectos.

Concilie origen y destino mediante identificadores y atributos importantes. Si una exportación contiene 500 pedidos, confirme que el destino recibió 500 y que valores clave coinciden. Investigue rechazos y cargas parciales. Un archivo marcado como entregado aún puede contener registros inválidos excluidos por el destino.

Pruebe manejo de errores. Determine si mensajes inválidos se rechazan, encolan, reintentan o descartan silenciosamente. Compruebe que una persona responsable y un umbral correspondan a la cola. Los reintentos repetidos pueden causar duplicados si el destino no reconoce solicitudes procesadas. El sistema necesita una manera definida de distinguir nueva transacción de repetición cuando sea pertinente.

| Control de interfaz | Riesgo atendido | Evidencia para examinar |
| --- | --- | --- |
| Autenticación | Una parte no confiable envía o recibe datos | Identidad, configuración de acceso, registros de conexión |
| Validación | Ingresan datos inválidos o incompletos | Reglas, rechazos, resultados de pruebas |
| Conciliación | Se pierden, duplican o alteran registros | Conteos, totales, identificadores, excepciones |
| Cola de errores | Las fallas pasan inadvertidas | Métricas, alertas, responsables, tickets |
| Control de cambios | Se cambia mapeo o destino sin aprobación | Solicitud, revisión, prueba, despliegue |
| Monitoreo | La degradación afecta el negocio | Medidas, alertas, incidentes |

## Monitoree disponibilidad y oportunidad

La disponibilidad de interfaz incluye transferencia y procesamiento oportunos, no solo conexión de red. Un lote que finaliza después de una fecha límite comercial puede equivaler a indisponibilidad. Defina expectativas, monitoree latencia y antigüedad de colas y alerte a responsables al superar umbrales.

La sincronización de tiempo afecta orden de eventos e investigación de incidentes. Compruebe si origen y destino usan zonas horarias consistentes y si el sistema registra cuándo ocurrió y cuándo se recibió un evento. Un mensaje retrasado puede ser válido u obsoleto según reglas comerciales.

La capacidad importa a medida que crece el volumen. Una cola puede soportar actividad ordinaria y fallar en un pico estacional. Revise tendencias, umbrales, acumulación y planes de recursos. Si el proveedor limita rendimiento, confirme que métricas contractuales y monitoreo reflejen necesidades.

## Evalúe interfaces manuales

Las transferencias manuales también son interfaces. Una persona puede exportar un archivo, editar columnas y cargarlo a otro sistema. Hay riesgo de selección incorrecta, cambios no autorizados, almacenamiento inseguro y cargas omitidas. El proceso debe definir funciones, verificar totales, conservar evidencia y proteger copias temporales.

Observe un intercambio manual y rastree registros de muestra. Compare salida de origen, transformación, importación de destino y conciliación. Determine si el personal puede alterar datos sin revisión independiente. Si una hoja de cálculo integra sistemas, identifique dueño, versión, fórmulas, acceso y control de cambios.

## Analice la respuesta de pago

El equipo rastrea un pago muestreado por plataforma, proveedor, respuesta y estado final del pedido. Compara identificadores, tiempos, mensajes, reintentos y conciliación. Encuentra que una demora deja el pedido pendiente y que una respuesta posterior no se relaciona porque el formato de referencia es distinto.

El auditor debe determinar cuántas transacciones fueron afectadas, si se cobró dos veces a clientes y si el personal identificó discrepancias. Inspeccione cambio de mapeo y pruebe la corrección. El hallazgo debe centrarse en la correspondencia y control de excepción, no afirmar que un extremo dejó de estar disponible.

## Revise gobernanza de interfaz a lo largo del tiempo

Las interfaces evolucionan al cambiar procesos y proveedores. Revise si responsables reevalúan mapeos, destinos, credenciales, volúmenes y condiciones de error ante actualizaciones importantes. Retire conexiones obsoletas y sus credenciales. Al reemplazar una interfaz, concilie registros durante la transición para que el solapamiento no genere omisiones o duplicados. Documente revisiones y asigne correcciones a un responsable de servicio.

## Qué evalúa este objetivo

Busque propiedad mapeada, transferencia protegida, configuración controlada, validación, conciliación, manejo de errores y monitoreo. La respuesta más sólida sigue un registro por la interfaz y comprueba que las excepciones lleguen a una persona responsable.

:::exam-lens Pruebe ambos extremos y la transferencia
Elija la respuesta que valida datos de origen y destino, revisa errores y reintentos y confirma conciliación. Una conexión exitosa no demuestra que los registros llegaran completos y correctos.
:::
