---
id: cisa-l-4A3
exam: cisa
lang: es
title: Controlar trabajos programados y automatización en producción
summary: El trabajo nocturno de liquidación de una aseguradora a veces no recibe un archivo de socio. El personal repite el
  proceso manualmente, pero no puede demostrar si hubo transacciones duplicadas o quién aprobó el reintento.
---
:::brief Caso operativo
El trabajo nocturno de liquidación de una aseguradora a veces no recibe un archivo de un socio. El personal vuelve a ejecutar el proceso manualmente, pero no puede demostrar si se crearon transacciones duplicadas ni quién aprobó el reintento.
:::

## Los trabajos automatizados son procesos de producción

Los trabajos programados mueven, transforman, concilian e informan datos sin que una persona inicie cada paso. La automatización puede aumentar consistencia y escala, pero una falla puede retrasar o corromper procesamiento comercial. La organización debe conocer qué hace cada trabajo crítico, sus dependencias, responsable y manejo de fallas.

El trabajo de liquidación a veces pierde un archivo de socio. El personal lo repite, pero no puede demostrar si hay duplicados. Auditoría debe rastrear el trabajo desde programación por recepción de entrada, ejecución, salida, conciliación y resolución de excepción. El estado «completo» del programador no demuestra que se produjo el resultado comercial correcto.

:::brief Un reintento procesa dos veces el archivo de ayer
La primera ejecución agotó el tiempo después de escribir parte de la salida. Un operador reinició el trabajo desde el principio. El sistema aceptó registros duplicados porque el proceso no verificó si los pasos anteriores ya se habían confirmado. El diseño debe definir puntos de reinicio, manejo de transacciones y conciliación para que la recuperación no repita trabajo completado.
:::

## Mantenga un inventario y calendario de trabajos

Identifique trabajos importantes, responsables, propósito, entrada, salida, dependencias, frecuencia y criticidad. El inventario debe incluir tareas automatizadas de aplicaciones, sistemas operativos, herramientas de flujo, plataformas de nube y proveedores. Se pueden omitir scripts ocultos o automatizaciones creadas por usuarios cuando la propiedad no está clara.

Los calendarios deben considerar dependencias y ventanas de procesamiento. Una liquidación puede depender de la recepción de archivo, disponibilidad de base de datos y conciliación posterior. Si llega tarde un archivo de socio, el programador debe alertar a una persona responsable o utilizar una contingencia aprobada. Auditoría debe inspeccionar cómo se programa y si trabajos simultáneos generan competencia de recursos o datos inconsistentes.

Compare calendarios documentados con configuración de sistemas. Busque trabajos deshabilitados, tareas obsoletas, programaciones duplicadas y cambios no documentados. Confirme que los responsables pueden explicar propósito y salida comercial. Un trabajo sin dueño puede seguir ejecutándose mucho después de cambiar el proceso.

## Controle acceso y cambios a la automatización

Definiciones de trabajos, scripts, horarios, credenciales y destinos de salida son configuraciones sensibles. Limite quién puede crear, modificar, aprobar y ejecutar trabajos productivos. Los cambios deben probarse y registrarse. Las cuentas compartidas dificultan identificar quién cambió o repitió un trabajo.

Separe desarrollo y producción cuando sea práctico. Los desarrolladores no deben modificar silenciosamente un trabajo de producción para resolver un incidente. Los cambios de emergencia necesitan una ruta aprobada y revisión posterior. Confirme que los registros identifican el script o configuración desplegado.

Proteja credenciales de servicio y limite su alcance a las necesidades del trabajo. Revise quién puede recuperarlas o rotarlas. Si un trabajo usa una identidad amplia de administrador, determine si se pueden limitar permisos y atribuir actividad.

| Control del trabajo | Pregunta de auditoría | Evidencia |
| --- | --- | --- |
| Programación | ¿El horario refleja dependencias y ventanas comerciales? | Configuración, historial, mapa de dependencias |
| Entrada | ¿El archivo o datos previstos están completos y válidos? | Recepción, validación, totales de origen |
| Ejecución | ¿Se identifican y controlan ejecuciones? | Registros, identidad de operador, historial de cambios |
| Falla | ¿Se detectan errores y se asignan? | Alertas, tickets, reglas de repetición |
| Reintento | ¿Se reanuda sin resultados faltantes o duplicados? | Procedimiento, comprobaciones, conciliación |
| Salida | ¿El resultado llega al destino y se concilia? | Registros, totales, confirmación posterior |

## Monitoree finalización y resultado comercial

El monitoreo debe capturar inicio, finalización, duración, estado, conteos pertinentes y excepciones. Un trabajo puede finalizar con avisos o salida parcial. Los umbrales deben reflejar impacto comercial. La falta de un archivo de pagos quizá requiera alerta inmediata. Un informe de menor prioridad puede tener otra ruta de escalamiento.

La persona responsable debe revisar excepciones y documentar resolución. Compruebe si las alertas llegan a un canal atendido y si se analizan fallas repetidas. Si operadores borran avisos para vaciar una cola, determine si se investiga la causa y se concilian registros.

Concilie salidas con origen y registros posteriores cuando importe la integridad. Un código de retorno exitoso quizá demuestre solo que se ejecutó el programa. No demuestra que el socio recibiera un archivo completo ni que coincidan los totales siguientes.

## Diseñe reanudación y recuperación seguras

Los procedimientos deben definir dónde reanudar y cómo manejar trabajo parcial. La organización puede usar controles de transacción, puntos de control, detección de duplicados o conciliación. El diseño debe corresponder al sistema y datos. Un reintento manual sin evidencia puede crear transacciones duplicadas, faltantes o fuera de secuencia.

Pruebe escenarios de falla. Simule entrada no disponible, almacenamiento lleno, conexión interrumpida, registro inválido y finalización parcial cuando sea viable. Compruebe si el trabajo se detiene de forma segura, alerta al responsable, conserva un estado claro y puede continuar. Una ejecución normal exitosa no prueba recuperación.

Para trabajos administrados por proveedores, establezca qué registros y evidencia se obtienen. Confirme responsabilidades de aprobación de reintentos, aviso a clientes y conciliación. La organización no debe depender de un proceso opaco de proveedor para transacciones críticas sin supervisión.

## Analice la falla de liquidación

El auditor selecciona varias noches con fallas y reintentos. Compara horarios de recepción del socio, registros del programador, conteos de entrada, totales de salida, acciones de operadores y conciliación posterior. Un reintento comenzó después de escribir salida parcial. El equipo comprueba si hay detección de duplicados y quién autorizó la reanudación.

Si el proceso no conserva un punto de control, la organización necesita un método de recuperación controlado. Auditoría puede informar el riesgo de registros de liquidación duplicados o faltantes y recomendar criterios aprobados, propiedad de alertas y conciliación integral. El seguimiento debe probar una falla y confirmar que el proceso se reanuda sin corromper resultados.

## Revise fallas y excepciones repetidas

Las fallas repetidas pueden indicar problemas de dependencia, capacidad insuficiente, programación deficiente o diseño débil de recuperación. Compare incidentes en el tiempo, identifique trabajos con varios reintentos y compruebe acciones correctivas. Una solución temporal puede mantener el procesamiento y conservar riesgo. El responsable debe fijar plazo y verificar la falla subyacente en vez de dejar que una respuesta de emergencia se vuelva normal.

## Qué evalúa este objetivo

Busque propiedad del trabajo, horarios y cambios controlados, entradas completas, ejecución monitoreada, reanudación segura y salida conciliada. El estado exitoso del trabajo no convence si no se verificó el resultado comercial.

:::exam-lens Siga el trabajo desde la entrada hasta la salida conciliada
Elija la acción que comprueba dependencias, permisos, fallas, reintentos y resultados posteriores. La automatización necesita responsabilidad operativa y evidencia igual que un proceso manual.
:::
