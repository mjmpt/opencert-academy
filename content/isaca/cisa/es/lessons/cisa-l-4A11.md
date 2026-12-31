---
id: cisa-l-4A11
exam: cisa
lang: es
title: Auditar administración y controles de bases de datos
summary: La base de datos de facturación permite acceso administrativo amplio y cambios con registros inconsistentes, mientras
  los informes de fin de mes difieren de los totales de aplicación.
---
:::brief Caso operativo
La base de datos de facturación tiene acceso amplio de administradores y registros inconsistentes de cambios. A veces los informes de fin de mes no coinciden con totales de aplicaciones. El equipo corrige diferencias manualmente, pero no puede demostrar una conciliación consistente.
:::

## Comience por el servicio de datos y sus responsables

La gestión de bases de datos abarca plataforma, estructuras, prácticas operativas y personas responsables de conservar información confiable y protegida. La auditoría comienza por entender el servicio comercial que depende de la base. El servidor puede parecer saludable aunque la aplicación devuelva resultados incompletos, un lote omita registros o una persona privilegiada cambie datos sin registro responsable.

Mapee el servicio desde la transacción del usuario hasta los datos almacenados y de vuelta. Identifique aplicación, motor, alojamiento, interfaces, lotes, extracciones de informes y dependencias de recuperación. Confirme quién es dueño de datos, quién aprueba reglas comerciales, quién administra la base y quién despliega cambios. Las funciones pueden dividirse entre equipos y proveedores. Registre dónde se superponen deberes o dónde una persona puede pedir, aprobar, ejecutar y verificar un cambio sensible.

Los totales de fin de mes no coinciden. El auditor no debe suponer que la base es la única causa. Rastree una transacción por validación de aplicación, confirmación en base, interfaz posterior e informe. Establezca el sistema autoritativo para cada campo y conciliación esperada entre componentes. Así la auditoría puede probar un objetivo de control concreto.

## Examine gobernanza de arquitectura y configuración

Revise si instancias y esquemas están inventariados, clasificados y asignados a responsables. Una copia de desarrollo desconocida puede contener datos productivos o configuración sin soporte. Compare inventario con registros de nube o infraestructura, arquitectura y conexiones observadas. Pregunte cómo se aprueban bases nuevas y se retiran instancias obsoletas, incluida destrucción o conservación de datos.

La gobernanza debe definir versiones, ajustes, extensiones, exposición de red, autenticación, integración de respaldos y monitoreo aprobados. La configuración segura exacta depende del motor, necesidad y guía del proveedor. No trate una línea base genérica como prueba de adecuación. Inspeccione producción, compare con línea base y rastree excepciones hasta decisiones de riesgo y controles compensatorios.

Cambios de esquema, procedimientos almacenados, índices, opciones y rutas de acceso pueden afectar confidencialidad, integridad, disponibilidad y comportamiento de aplicaciones. Determine si se solicitan, prueban, aprueban, separan de ejecución productiva y revisan después. Cambios de emergencia necesitan revisión posterior definida. Compare tickets aprobados con registros de despliegue e historial. Marcar un ticket completo no demuestra que el artefacto correcto llegó a la instancia adecuada.

## Pruebe acceso privilegiado y de aplicaciones

Forme una imagen de acceso con cuentas nativas de la base, grupos de directorio, identidades de servicio, roles de aplicación y herramientas administrativas. Compare acceso actual con responsabilidades y aprobaciones. La pertenencia amplia de administradores puede ocultar privilegios innecesarios, pero el nombre de rol no demuestra permisos efectivos. Inspeccione permisos reales y actividad representativa.

Separe acceso normal de aplicación de administración de base. La identidad de la aplicación puede necesitar leer y actualizar registros definidos, pero no privilegios de esquema por defecto. Administradores pueden necesitar privilegios de mantenimiento atribuibles individualmente y gobernados. Revise cuentas compartidas o inactivas, acceso de proveedores, credenciales, cuentas de emergencia y registro de sesiones o acciones privilegiadas.

Considere ciclo completo: solicitud, aprobación, aprovisionamiento, revisión periódica, cambio de función, salida y acceso de emergencia. Compare fuentes de identidad con cuentas y grupos de base. Verifique que responsables revisen excepciones y que la revocación se propague. Si un sistema no admite identidad individual para una tarea, busque atribución y monitoreo compensatorios en vez de aceptar cuenta imposible de rastrear sin análisis.

## Evalúe integridad, transacciones y conciliación

La integridad depende de validación de aplicación, restricciones, transacciones, cambios autorizados y comprobaciones de registros relacionados. Seleccione muestras de procesamiento normal e importante. Rastree documentos de origen a registros y estado de base. Inspeccione manejo de transacciones fallidas, duplicadas, revertidas y parciales. Confirme responsables, fechas y evidencia de resolución para excepciones.

Para la diferencia de facturación, compare conteos y totales en puntos definidos. Determine si el informe usa una instantánea, réplica o extracción retrasada. Revise cómo maneja registros tardíos, correcciones, redondeo y límites de tiempo. Muestree diferencias para identificar reglas conocidas, fallas de interfaz, ajustes manuales o pérdida sin explicación. Documente poblaciones, criterios y evidencia para que otro auditor pueda repetir la prueba.

Los registros deben respaldar la pregunta comercial. Un registro de base puede mostrar instrucción o cuenta, pero se necesita relacionarlo con solicitud, cambio aprobado o transacción. Compruebe consistencia temporal, mapeo de identidad, integridad de eventos, acceso y retención. No atribuya responsabilidad individual cuando solo aparece una identidad técnica compartida.

## Evalúe resiliencia y cuidado operativo

Revise responsabilidades de respaldo y recuperación con el responsable del servicio. Determine datos y configuración necesarios, dependencias y validación de servicio restaurado. Que el trabajo de respaldo termine no demuestra que se pueda restaurar una base utilizable y coherente. Inspeccione pruebas de restauración, incluidos acceso, integridad, validación de aplicaciones y acciones tras fallas.

La disponibilidad también depende de capacidad, replicación, mantenimiento, parches, monitoreo y respuesta a incidentes. Revise umbrales y cómo se investigan degradaciones. Una réplica puede mejorar continuidad pero replicar corrupción o cambios no autorizados. Entienda qué riesgo atiende cada mecanismo y cómo se verifica su funcionamiento.

Evalúe si los procedimientos controlan corrección directa de datos de producción. A veces se justifican cambios manuales, pero deben tener motivo aprobado, alcance limitado, revisión independiente, evidencia anterior y posterior y verificación de coherencia posterior. Correcciones repetidas pueden señalar defecto de proceso o aplicación que necesita análisis de causa raíz.

## Llegue a una conclusión defendible

El auditor combina evidencia de diseño y operación. Entrevistas explican funciones, exportaciones muestran estado, registros muestran gobernanza, muestras prueban integridad y restauraciones muestran recuperación. Corrobore afirmaciones importantes entre fuentes. Si gerencia dice revisar acceso cada mes, inspeccione revisión, población, excepciones y acciones.

Un hallazgo útil describe condición, criterio, causa sustentada y efecto comercial. Aquí la condición puede ser acceso amplio y evidencia de cambio débilmente vinculada. El efecto es que cambios de facturación no autorizados o sin explicación sean difíciles de investigar. Recomiende diseño de roles, revisión independiente y trazabilidad. Distinga errores confirmados de una debilidad que crea exposición.

:::exam-lens Siga el ciclo de vida de datos
Evalúe propiedad, configuración, acceso, cambios, integridad de transacciones, operación y recuperación. La evidencia sólida relaciona evento comercial con actividad autorizada y verifica que los datos resultantes sigan completos y utilizables.
:::
