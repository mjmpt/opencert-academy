---
id: cisa-l-3B2
exam: cisa
lang: es
title: Controlar configuración e implementación de versiones en producción
summary: Un banco planea desplegar una actualización de préstamos. La compilación probada pasó, pero el paquete se reconstruyó
  tras cambiar una dependencia y no se actualizó el registro de configuración.
---
:::brief Caso operativo
Un banco planea desplegar una actualización de su servicio de préstamos. La compilación probada pasó, pero se reconstruyó el paquete después de un cambio de dependencia y no se actualizó el registro de configuración.
:::

## Una versión es un cambio controlado a una configuración conocida

La gestión de configuración y versiones conserva una relación confiable entre requisitos aprobados, componentes, cambios probados y estado en producción. Una línea base registra el punto de partida aprobado. El control de cambios evalúa propuestas y las autoriza. La gestión de versiones coordina empaquetado, pruebas, despliegue, comunicación y reversión.

El paquete del banco se reconstruyó después de modificar una dependencia. El resultado previo de pruebas quizá no corresponda al artefacto nuevo. El auditor debe determinar qué cambió, quién lo aprobó, si se repitieron pruebas afectadas y si la configuración de producción coincidirá con el paquete autorizado.

:::brief El identificador del paquete no coincide con el registro de prueba
El entorno de pruebas usó un paquete, pero producción recibirá otro con distinto identificador de compilación. El desarrollador dice que el cambio solo actualizó una biblioteca. El responsable de lanzamiento debe verificar la dependencia, evaluar el impacto y exigir nuevas pruebas adecuadas antes del despliegue. Una explicación no sustituye evidencia de versión.
:::

## Mantenga una línea base conocida

Una línea base identifica la configuración aprobada de un sistema o componente en un momento determinado. Puede incluir versiones de software, ajustes, dependencias, interfaces, roles de acceso e infraestructura. La organización debe definir quién es responsable, cómo se aprueba y cómo se detectan desviaciones.

Las líneas base deben reflejar producción. Un documento de configuración estándar quizá no muestre lo que realmente está desplegado. Compare ajustes aprobados con registros de sistemas, repositorios de configuración, artefactos de despliegue y monitoreo. Investigue diferencias. Algunas pueden ser excepciones aprobadas; otras, desviaciones o cambios no documentados.

Los elementos de configuración deben tener identificadores y relaciones. Una versión puede depender de esquema de base de datos, imagen de sistema operativo, biblioteca externa y ajustes funcionales. Si el equipo no identifica componentes de una versión, no puede determinar de manera confiable el efecto de cambios ni reproducir la compilación.

## Evalúe y autorice cambios propuestos

Las solicitudes de cambio deben describir motivo, alcance, componentes afectados, riesgo, plan de pruebas, pasos de implementación, reversión y aprobaciones. Quien revisa debe evaluar impacto comercial, seguridad, privacidad, capacidad, compatibilidad y dependencias. La aprobación debe ocurrir antes de implementar salvo que aplique un proceso de emergencia definido.

La actualización de biblioteca puede afectar vulnerabilidades, compatibilidad y comportamiento en ejecución. El registro debe identificar versión de dependencia, origen, análisis de impacto, pruebas y aprobación. Una etiqueta de versión menor no demuestra riesgo bajo. Determine qué componente cambió y de qué controles depende.

Separe funciones cuando sea práctico. En un cambio de alto riesgo, solicitante, desarrollador, aprobador, persona que prueba e implementador no deben ser la misma persona. Los equipos pequeños pueden necesitar revisión compensatoria, como aprobación independiente e inspección posterior. Los cambios de emergencia deben revisarse pronto y compararse con criterios autorizados.

| Control de lanzamiento | Pregunta de auditoría | Evidencia |
| --- | --- | --- |
| Línea base | ¿Se conoce y mantiene el estado aprobado? | Registro, repositorio, comparación con producción |
| Solicitud | ¿Se documentan alcance, riesgo e impacto? | Solicitud, componentes afectados, evaluación |
| Aprobación | ¿La autoridad apropiada aprobó antes del despliegue? | Registro, funciones, excepciones |
| Pruebas | ¿Se probó el artefacto realmente cambiado? | Identificador, resultados, defectos, repetición |
| Despliegue | ¿Producción recibió el paquete aprobado? | Manifiesto, registros, revisión de configuración |
| Reversión | ¿Puede recuperarse el servicio tras una versión fallida? | Procedimiento, evidencia, responsable decisorio |

## Proteja integridad de compilación y paquete

El proceso debe conservar la relación entre código fuente, dependencias, compilación, pruebas y artefacto desplegado. Registre versiones y aprobaciones. Limite cambios en flujos de compilación y repositorios de lanzamiento. Proteja credenciales de despliegue. Si se recompila después de probar, identifique diferencias y determine si las pruebas siguen siendo válidas.

Un flujo automatizado puede volver compilaciones más repetibles, pero aún necesita configuración controlada y revisión. Una persona administradora del flujo podría modificar pasos o eludir verificaciones. Auditoría debe revisar quién puede cambiarlo, si se revisan cambios y si los registros identifican actor y artefacto.

Los componentes externos requieren supervisión. Mantenga inventario de dependencias importantes y monitoree actualizaciones pertinentes. Determine si el equipo obtiene componentes de fuentes confiables, verifica integridad y evalúa vulnerabilidades. Un parche del proveedor puede corregir un defecto, pero cambiar comportamiento o necesitar pruebas de compatibilidad.

## Planifique despliegue y reversión

Los procedimientos deben especificar secuencia, responsabilidades, horario, verificación, comunicación y criterios de éxito. El equipo debe conocer condiciones que inician pausa o reversión y quién decide. Revertir puede no ser sencillo si cambian esquemas de datos o registros de clientes. El plan debe explicar restauración de servicio e integridad de datos.

Considere despliegue por etapas o limitado cuando reduzca riesgo. Un piloto puede revelar defectos antes de ampliar, pero se debe seleccionar y monitorear su población. Defina cómo se decidirá continuar. Un despliegue gradual que avanza automáticamente pese a errores graves no es una salvaguarda real.

Después del despliegue, verifique estado de producción y monitoree efectos inesperados. Compare identificadores de versión y ajustes clave con el registro. Revise incidentes, errores, transacciones y cambios de acceso. Confirme que documentación y materiales de soporte reflejen el estado nuevo.

## Gestione cambios de emergencia y no autorizados

Puede necesitarse una corrección urgente durante una interrupción o incidente de seguridad activo. El proceso de emergencia debe identificar solicitante autorizado, evaluar riesgo inmediato, preservar evidencia y limitar alcance. La revisión posterior debe comprobar qué cambió, si se probó y si debe mantenerse.

Un cambio no autorizado puede detectarse mediante monitoreo de configuración o diferencias con la línea base. Determine cuándo ocurrió, quién lo hizo, sistemas afectados y si modificó seguridad o comportamiento comercial. No suponga que una diferencia es maliciosa; compruebe si hay registro aprobado y evalúe impacto.

Los cambios de emergencia repetidos pueden señalar mala planificación, capacidad insuficiente o proceso normal ineficaz. Revise tendencias y causas. La organización quizá deba mejorar entornos de prueba, calendarios, coordinación de proveedores o gestión de deuda técnica.

## Analice la versión del banco

El auditor compara el identificador de paquete probado con el manifiesto de lanzamiento. La actualización de dependencia creó un artefacto nuevo. El equipo inspecciona solicitud, información de dependencia, análisis de impacto para pruebas, aprobación y nueva evidencia de prueba. Confirma si el flujo puede cambiar el artefacto después de aprobarlo y si el registro de producción identifica exactamente el paquete.

Si la dependencia afecta al servicio y no se ejecutó una regresión pertinente, la decisión de preparación carece de evidencia. El auditor informa brecha y riesgo, no supone que la actualización causó una falla. La gerencia puede exigir pruebas, retrasar lanzamiento o aceptar un riesgo documentado con autoridad apropiada.

## Verifique cierre de la versión

El cierre incluye confirmar el estado desplegado, actualizar registros de configuración, cerrar o asignar defectos y documentar lecciones. Marcar un ticket de lanzamiento como completo no demuestra que el sistema coincida con la línea base. Seleccione componentes y compare ajustes reales con la versión aprobada.

El seguimiento debe verificar que despliegues fallidos y reversiones se registren e investiguen. Si una versión se revirtió, determine si también se revirtieron cambios de datos o configuración. Si la organización aceptó una excepción temporal, compruebe su vencimiento y condición de revisión.

## Qué evalúa este objetivo

Busque líneas base controladas, análisis de impacto, aprobación previa, pruebas del artefacto real, despliegue seguro, reversión y verificación posterior. Una prueba exitosa de una compilación anterior no respalda automáticamente una versión modificada en producción.

:::exam-lens Rastree el artefacto aprobado hasta producción
Elija la respuesta que confirma versiones, aprobaciones, pruebas, evidencia de despliegue y preparación para revertir. Una etiqueta de lanzamiento o promesa del desarrollador no demuestra integridad de configuración.
:::
