---
id: cism-l-4.b5
exam: cism
lang: es
title: Elimine la causa y restaure operación confiable
summary: Retire la causa, valide fuentes de recuperación y vuelva al servicio bajo controles.
---
## La erradicación trata la causa

Erradicación elimina amenaza y condiciones que la permitieron. Recuperación devuelve servicio y datos a estado aceptable. Quitar proceso sospechoso no basta si se reutilizan credenciales o vulnerabilidad. Una copia sin verificar puede reintroducir la amenaza.

La herramienta remota desapareció, pero la vía sigue abierta. Determine instalación, identidad o falla que la permitió y persistencia. Responsables coordinan reparación. El líder incluye sistemas y credenciales relacionados.

No retome operación normal hasta tener confianza suficiente. No exige certeza perfecta; sí base documentada, fuente confiable, salvaguardas probadas y vigilancia. El dueño del riesgo entiende incertidumbre restante.

## Valide fuentes de recuperación

Identifique copias, imágenes, configuración y software adecuados. Revise integridad, origen, antigüedad y protección. Determine si el actor cambió la fuente o alcanzó respaldos. Use verificación separada si se puede.

Una copia completada no demuestra limpieza ni uso. Pruebe en entorno controlado. Compare con configuración aprobada, inspeccione artefactos, revise fechas y cambios. Documente qué revisó y qué duda queda.

| Fuente | Pregunta | Evidencia |
| --- | --- | --- |
| Datos de copia | ¿Completa y de punto aceptable? | Prueba e integridad |
| Imagen | ¿Incluye configuración insegura? | Comparación e inspección |
| Credenciales | ¿Claves o tokens comprometidos? | Rotación y revisión |
| Paquete | ¿Versión confiable? | Origen y lanzamiento |
| Configuración | ¿Mantiene controles? | Cambio y revisión |

## Retire acceso y persistencia

Contención limita propagación. Erradicación trata persistencia y causa. Revoque credenciales y tokens, cierre acceso explotado, actualice sistemas y revise accesos relacionados. Evite crear otra caída o dejar ruta alternativa.

Busque actividad relacionada en identidad, endpoint, red y aplicaciones. Si falta registro, comunique límite y amplíe vigilancia después. Un análisis de malware no demuestra por sí solo que desapareció la amenaza.

Coordine proveedor que controla parte del entorno. Confirme quién corrige, qué evidencia entrega y cómo valida el dueño. “Resuelto” necesita hechos delimitados y comprobación posterior.

## Restaure con secuencia controlada

Use recuperación por dependencias. Restaure servicios base, valide acceso y configuración, luego aplicaciones y flujos. Mantenga restricciones temporales hasta aprobación del líder y dueño. No reconecte a ruta potencialmente comprometida sin validación.

Defina aceptación: transacciones, datos válidos, acceso restringido, monitoreo y ausencia de señales conocidas. Ajuste criterios a riesgo y servicio. Dueño confirma necesidad y seguridad confirma salvaguardas e incertidumbre.

Si no vuelve todo, defina operación reducida, funciones faltantes, quién acepta y próxima revisión. Continuidad administra trabajo manual. Concilie registros alternos.

## Vigile después del retorno

Refuerce vigilancia ante dudas. Observe accesos, conducta, configuración y controles. Asigne dueño y condiciones de escalamiento. Defina duración o disparador relacionado con incidente, no etiqueta indefinida.

Siga correcciones, evidencia y riesgo residual. Un servicio puede volver con hallazgos abiertos. Dueño del riesgo decide aceptación o tratamiento. Disponibilidad no significa cierre del incidente.

Retire cuentas, rutas y excepciones temporales cuando acabe necesidad. Concilie cambios urgentes con configuración normal. Actualice activos y guías.

## Aplique el enfoque del examen

Determine si se trató causa y persistencia, si la fuente es confiable y si se validó servicio. Restaure por dependencias y mantenga vigilancia.

No use imagen sin revisar ni cierre porque desapareció un proceso. Confirme integridad, asigne riesgo residual y retire salvaguardas con autorización.

:::brief Retorno controlado
El equipo rota credenciales expuestas, cierra acceso y valida copia aislada. Restaura por secuencia, prueba transacciones y vigila hasta cumplir condiciones de salida.
:::

## Decida cuándo finalizar vigilancia reforzada

Defina criterios antes de volver a controles normales: cerrar persistencia, validar credenciales, operar estable y no detectar señales en periodo acordado. Líder y dueño acuerdan evidencia y autoridad.

Un periodo tranquilo no prueba eliminación. Revise si telemetría es completa y si pudo usarse una vía no observada. Con visibilidad limitada, mantenga revisión dirigida o explique aceptación de incertidumbre. No use duración fija sin relación con alcance.

Después reduzca vigilancia gradualmente si procede. Informe hallazgos residuales y quite restricciones deliberadamente. Registre motivo para que la revisión posterior juzgue decisión.

## Ejemplo práctico: validar una restauración confiable

Un incidente de ransomware cifra el servicio de pedidos y alcanza una cuenta de administrador compartida. El equipo de respuesta aísla los equipos afectados y preserva los registros. Recuperación identifica una copia anterior al primer inicio sospechoso, pero el sistema de copias comparte credenciales con producción. El punto de restauración se considera no confiable hasta validar su procedencia y sus accesos.

En un entorno de recuperación aislado, el equipo analiza la imagen, compara su configuración con la línea base aprobada y rota los secretos que pudieron exponerse. Restaura los servicios de identidad antes que la aplicación de pedidos y prueba pedidos representativos, roles de acceso y totales de transacción. El responsable del servicio compara los registros empresariales con el último punto de conciliación conocido como limpio.

Durante la prueba aparece una alerta desde una subred de recuperación. El líder del incidente detiene la liberación, preserva la alerta y descubre que un agente de prueba conservaba un token antiguo. El equipo elimina ese token y repite la validación. No declara recuperado el servicio solo porque inicia la base de datos o la imagen supera una suma de verificación.

Se restablece el acceso de producción cuando el responsable del servicio acepta los resultados y seguridad confirma que la ruta de recuperación está monitoreada. El registro del incidente conserva la incertidumbre restante y los criterios para terminar el monitoreo reforzado.
