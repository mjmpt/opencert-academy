---
id: cisa-l-3B3
exam: cisa
lang: es
title: Controlar migración de sistemas y conversión de datos
summary: Una aseguradora regional migra pólizas a una plataforma nueva con datos de clientes, imágenes, roles de acceso e
  interfaces de facturación y reclamos.
---
:::brief Caso operativo
Una aseguradora regional migra registros de pólizas a una plataforma nueva. La migración incluye datos de clientes, imágenes de documentos, roles de acceso e interfaces con facturación y reclamos.
:::

## La migración cambia el negocio y sus controles

La migración mueve sistemas, datos, servicios o infraestructura de un estado a otro. Puede cambiar significado de datos, acceso, interfaces, rendimiento y responsabilidades de soporte. Un plan debe definir qué se mueve, cuándo, cómo se valida y qué hacer si el estado objetivo queda incompleto.

La aseguradora migra pólizas, imágenes, roles e interfaces de facturación y reclamos. Una transferencia de archivos exitosa no demuestra que los registros estén completos, legibles, vinculados correctamente ni protegidos. La auditoría debe determinar si la organización definió poblaciones de origen y destino, reglas de transformación, conciliación, manejo de errores y aceptación del negocio.

:::brief Coinciden los conteos, pero no los vínculos de pólizas
El informe de migración muestra la misma cantidad de registros en origen y destino. Una muestra revela documentos vinculados al número de póliza incorrecto. El equipo no debe depender solo de conteos. Debe probar integridad de relaciones, campos clave y uso posterior y evaluar si el problema afecta cobertura, reclamos o atención al cliente.
:::

## Defina alcance y responsabilidades de migración

Identifique sistemas, conjuntos de datos, ubicaciones, interfaces, usuarios, proveedores y procesos afectados. Establezca quién responde por el origen, transformación, destino, aceptación y decisiones de reversión. Una migración puede cruzar varios equipos. La propiedad clara evita que cada grupo suponga que otro validará los resultados.

El dueño comercial debe definir resultados aceptables. Los equipos tecnológicos pueden mover datos y configurar infraestructura, pero el personal comercial determina si los registros sirven para operaciones de pólizas y reclamos. Responsables de seguridad y privacidad revisan acceso y manejo de datos. Operaciones asume soporte y monitoreo después del corte. Auditoría debe inspeccionar cómo se coordinan esas funciones.

Inventaríe tipos de datos y dependencias. Los registros de pólizas pueden referenciar clientes, coberturas, documentos, pagos e historial de reclamos. Las interfaces pueden usar códigos o identificadores que cambian en el sistema nuevo. Mapee las relaciones antes de convertir e identifique datos que no se puedan mover automáticamente.

## Valide calidad de origen y reglas de conversión

Antes de migrar, evalúe integridad, exactitud, duplicados, valores obsoletos y errores pendientes. Establezca si el origen es autoritativo para cada campo. Si hay problemas de calidad, decida si se corrigen antes de convertir o se conservan con resolución documentada.

Las reglas de conversión deben aprobarse y poder probarse. Documente mapeos de campos, traducciones de códigos, formatos de fecha, redondeo, valores nulos, resolución de duplicados y lógica de relaciones. Una transformación puede conservar el conteo y cambiar el significado. Pruebe campos y relaciones importantes, no solo transferencia de archivos.

Proteja datos durante extracción, transferencia, preparación e importación. Limite acceso, use métodos autorizados, registre quién manejó archivos y elimine copias temporales cuando ya no se necesiten. Si se usan datos de producción en pruebas, confirme salvaguardas apropiadas de privacidad y seguridad.

## Concilie origen y destino

La conciliación compara datos de origen y destino para encontrar registros faltantes, alterados, duplicados o mal vinculados. Use totales y conteos de control cuando sirvan y después pruebe atributos y relaciones clave. Un total puede revelar filas faltantes pero no valores incorrectos. Una muestra prueba atributos, pero puede omitir un error sistemático en una regla.

La auditoría debe examinar colas de excepción y evidencia de corrección. Determine quién investiga errores, cómo se aprueban arreglos y si se reconcilia otra vez el destino. Un archivo marcado como «cargado» puede contener filas rechazadas o fallas parciales. Revise registros y compare conteos de errores con registros comerciales.

| Control de migración | Qué debe demostrar | Evidencia |
| --- | --- | --- |
| Evaluación de origen | Se entienden y autorizan los datos iniciales | Inventario, informes de calidad, aprobación del dueño |
| Mapeo | La transformación conserva el significado previsto | Definiciones, reglas, casos de prueba |
| Transferencia | Los datos siguen protegidos y atribuibles | Registros de transferencia y acceso, verificaciones |
| Conciliación | Se comparan poblaciones y valores de origen y destino | Conteos, totales, atributos muestreados, excepciones |
| Aceptación | Dueños comerciales aprueban resultados utilizables | Criterios, aprobación, limitaciones pendientes |
| Reversión | Se puede responder a un corte fallido | Plan, prueba de restauración, registro decisorio |

## Planifique despliegue de infraestructura

El despliegue incluye cómputo, almacenamiento, red, identidad, monitoreo y recuperación necesarios. Deben existir líneas base y aprobaciones de diseño antes de producción. Verifique que configuración, capacidad y seguridad coincidan con el diseño aprobado.

Revise dependencias como resolución de nombres, certificados, conectividad, sincronización de tiempo, respaldo, monitoreo y acceso. Un sistema puede pasar pruebas de aplicación y carecer de controles operativos. Si participa una plataforma de nube o proveedor, determine cómo se dividen responsabilidades y qué evidencia puede obtener la organización.

La secuencia importa. La infraestructura debe estar lista antes de conversión y corte comercial. El plan debe incluir verificaciones previas, implementación, validación, comunicaciones y activadores de reversión. Un cambio tardío en infraestructura quizá requiera repetir pruebas de aplicaciones o controles.

## Elija criterios de corte y reversión

El corte puede ocurrir de una vez, por unidad de negocio o por etapas. Cada opción tiene riesgos. Una migración de una sola vez reduce operación paralela, pero crea una ventana de falla mayor. Una migración gradual permite aprender, pero puede dejar usuarios y datos divididos entre sistemas. La decisión debe seguir dependencias y necesidades comerciales.

Defina qué representa un corte exitoso. Los criterios pueden incluir conversión completa, totales conciliados, relaciones verificadas, interfaces exitosas, acceso adecuado, monitoreo y aceptación de negocio. Establezca umbrales objetivos cuando sea posible. Si falla un criterio crítico, identifique quién puede detener o revertir.

La reversión debe considerar transacciones nuevas después del corte. Restaurar el servidor anterior podría perder o duplicar datos. El plan debe indicar cómo conservar, reproducir o conciliar transacciones. Pruebe el método o documente por qué no se puede ensayar completamente.

## Analice la migración de la aseguradora

El auditor selecciona datos de pólizas y los rastrea desde extracción por transformación y carga hasta uso en facturación. El equipo inspecciona reglas de mapeo, registros de conversión, rechazos, conciliaciones y aceptación comercial. También revisa por separado vínculos de documentos y roles, porque los totales no prueban esos detalles.

El equipo de migración informa que cargó el 100 por ciento de registros, pero la auditoría encuentra referencias de documentos sin correspondencia. Determina si el error se limita a un producto o afecta todas las pólizas. Comprueba si el personal de reclamos puede ubicar documentos correctos y si se aprobaron correcciones. El informe debe indicar población, prueba, efecto y límite pendiente, no afirmar que falló toda la migración.

## Qué evalúa este objetivo

Busque alcance definido, responsables, reglas de transformación aprobadas, conciliación completa, transferencia protegida, preparación operativa y reversión realista. Un conteo de transferencia exitoso no demuestra por sí solo que el negocio pueda confiar en información migrada.

:::exam-lens Pruebe significado, relaciones y recuperación
Elija la respuesta que valida datos convertidos con criterios comerciales, revisa interfaces y acceso y confirma que la organización puede responder a un corte fallido. Mover archivos no equivale a controlar la migración.
:::
