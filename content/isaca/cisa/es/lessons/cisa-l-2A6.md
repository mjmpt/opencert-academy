---
id: cisa-l-2A6
exam: cisa
lang: es
title: Auditar la privacidad durante el ciclo de vida de la información
summary: Una red de salud agrega un servicio de citas en línea que recopila datos de contacto, preferencias de salud y ubicación.
---
:::brief Caso operativo
Una red de salud agrega un servicio de citas en línea que recopila datos de contacto, preferencias de salud y ubicación. La auditoría debe entender el propósito, acceso, retención, uso de proveedores y gestión de solicitudes de privacidad.
:::

## La privacidad abarca todo el ciclo de vida de los datos

Un programa de privacidad gobierna cómo la organización recopila, utiliza, comparte, retiene y elimina información sobre personas. Debe relacionar el propósito comercial, obligaciones legales y contractuales, riesgos, sistemas, proveedores y expectativas individuales. La privacidad no es solo un aviso en un sitio web ni un control de seguridad alrededor de registros almacenados.

El servicio de citas recopila datos de contacto, preferencias de salud y ubicación. La auditoría debe determinar por qué se necesita cada elemento, cómo se usa, quién puede acceder, adónde se envía y cuándo se elimina o desidentifica. El equipo debe verificar qué recopila realmente el servicio y no depender solo de la descripción del producto.

:::brief Un campo agregado por comodidad
El equipo del servicio agrega un campo de ubicación precisa para ayudar a encontrar una clínica cercana. También envía ese campo a un proveedor de analítica, pero el responsable comercial no puede explicar si la ubicación exacta es necesaria. El auditor debe rastrear la recopilación y divulgación, identificar el propósito y fundamento aprobado, y probar los controles que limitan el acceso y la retención. La comodidad de una función no justifica por sí sola el uso de los datos.
:::

## Establezca propósito y autoridad

La organización debe definir el propósito comercial para recopilar información y determinar qué obligaciones rigen esa actividad. Los requisitos dependen de la persona, jurisdicción, servicio, entidad y contexto. El auditor no debe emitir una determinación legal de memoria. Especialistas calificados en privacidad y derecho interpretan requisitos pertinentes. Auditoría evalúa si la gobernanza, los controles y la evidencia respaldan las decisiones de la organización.

El propósito debe ser lo bastante específico para guiar recopilación y uso. «Mejorar el servicio» puede ser demasiado amplio para explicar por qué una aplicación necesita preferencias de salud o historial de ubicación. El dueño de datos debe describir cómo cada elemento respalda el servicio, si su uso es opcional y qué ocurre si la persona no lo proporciona. Un uso posterior debe revisarse en vez de ampliar silenciosamente el propósito declarado.

Rastree los propósitos hasta el comportamiento del sistema. Compare la evaluación de privacidad, requisitos del producto, avisos, formularios de recopilación, esquema de base de datos, cargas útiles de API y configuración del proveedor. Si la documentación dice que la ubicación solo se recopila para buscar clínicas, pero el flujo de analítica conserva coordenadas precisas, la discrepancia necesita análisis. Una declaración de intención no demuestra que el sistema la cumpla.

## Minimice datos y limite el acceso

La minimización de datos significa recopilar y conservar información adecuada para el propósito definido. No significa eliminar registros útiles sin considerar el servicio o los requisitos de retención. La organización debe justificar elementos sensibles o detallados y definir un periodo o regla de retención.

Revise el acceso según función y propósito. Una persona de programación puede necesitar datos de citas, pero no exportaciones de analítica. Un proveedor puede necesitar un conjunto limitado de campos para prestar el servicio. Los usuarios privilegiados deben contar con aprobación y monitoreo. Pruebe el acceso frente a las responsabilidades reales y examine cómo se gestionan cambios de puesto, traslados y salidas.

La protección debe seguir los datos en copias y entornos. Una base de producción puede estar controlada mientras los entornos de prueba contienen datos de pacientes exportados. Analistas podrían descargar archivos a dispositivos locales. Los proveedores pueden conservar registros después de eliminar el registro principal. Mapee los flujos importantes y compruebe dónde aplican salvaguardas, acceso, retención y eliminación.

| Etapa del ciclo de vida | Pregunta de privacidad | Evidencia para examinar |
| --- | --- | --- |
| Recopilación | ¿Cada campo se relaciona con un propósito definido? | Requisitos, formularios, esquema de datos, avisos |
| Uso | ¿La información se usa dentro del propósito aprobado? | Lógica de aplicación, trabajos de analítica, registros de acceso |
| Intercambio | ¿Destinatarios y campos son apropiados y están gobernados? | Contratos, cargas de API, configuración de proveedores |
| Retención | ¿Hay un periodo o regla de revisión definida? | Calendario, trabajo de eliminación, excepciones |
| Eliminación | ¿Se puede verificar eliminación o desidentificación? | Registros del sistema, confirmaciones, verificaciones de muestra |
| Solicitudes | ¿Las solicitudes individuales se canalizan y completan? | Casos, verificación de identidad, evidencia de respuesta |

## Evalúe el riesgo de privacidad antes del cambio

Un servicio, elemento de datos, proveedor o uso secundario nuevo puede crear riesgo de privacidad. La organización debe evaluar a las personas afectadas, sensibilidad de información, posibles daños, flujos de datos, acceso, retención y salvaguardas. La forma de evaluación varía, pero debe influir en diseño y aprobación, no completarse después del lanzamiento.

El auditor puede seleccionar una función reciente y rastrearla por la gobernanza de cambios. Revise análisis de privacidad, aprobación, diagrama de flujo de datos, evidencia de pruebas y decisión de lanzamiento. Determine si una persona autorizada aceptó riesgos pendientes y si los supuestos se revisaron tras la implementación. Si la ubicación exacta era innecesaria, una alternativa menos precisa puede satisfacer el propósito con menor exposición.

El riesgo de privacidad no se limita a brechas de confidencialidad. Datos incorrectos pueden afectar el servicio o una decisión sobre una persona. La retención excesiva puede aumentar exposición. Un uso opaco puede reducir la confianza incluso con acceso restringido. Evalúe el tipo de daño posible, no solo la probabilidad de un ataque externo.

## Revise transparencia y solicitudes individuales

Las personas necesitan información comprensible sobre prácticas pertinentes de datos. La organización debe explicar recopilación y uso importantes por canales apropiados y evitar afirmaciones contrarias al comportamiento real del sistema. El auditor puede comparar el aviso con flujos observados y prácticas de proveedores. Un aviso puede haber sido correcto al publicarse y quedar obsoleto tras un cambio funcional.

Según los requisitos aplicables, las organizaciones pueden recibir solicitudes para acceder, corregir, eliminar u operar de otro modo sobre información personal. El programa debe canalizar solicitudes, verificar identidad, encontrar registros pertinentes, aplicar el proceso correcto y registrar finalización o excepción justificada. No suponga que una sola base de datos contiene todas las copias. También puede haber información en registros, respaldos, sistemas de proveedores y exportaciones posteriores.

Pruebe una muestra de solicitudes completadas. Rastree recepción, verificación de identidad, determinación de alcance, búsquedas en sistemas, coordinación con proveedores, respuesta y cierre. Compruebe si el plazo y destinatario eran adecuados. Un ticket cerrado no demuestra que se cumplió la solicitud. Si la organización la denegó, inspeccione fundamento y aprobación.

## Gobierne a proveedores de servicios

Cuando un proveedor procesa información para la organización, los acuerdos apropiados deben definir uso permitido, acceso, protección, retención, notificación de incidentes y expectativas de eliminación. Confirme que las condiciones contractuales coincidan con el servicio y los flujos reales. Un informe general de aseguramiento del proveedor quizá no cubra una función o configuración particular del cliente.

La organización debe conocer los proveedores que reciben información y si participan subcontratistas. La supervisión puede incluir diligencia debida, revisión contractual, informes de aseguramiento, coordinación de incidentes y planificación de salida. Auditoría debe determinar si la supervisión se basa en riesgo y si la organización puede obtener evidencia cuando la necesita.

Para el proveedor de analítica, inspeccione campos enviados, propósito, rutas de acceso, configuración de retención y términos del contrato. Determine si se necesita la ubicación precisa y si el servicio puede operar con menos detalle. Si el proveedor no puede confirmar la eliminación, registre la limitación del control y su efecto en el riesgo de privacidad de la organización.

## Gestione incidentes y excepciones

Los incidentes de privacidad pueden incluir acceso no autorizado, información mal dirigida, recopilación excesiva, pérdida, divulgación incorrecta o incumplimiento de una solicitud individual. El proceso de respuesta debe identificar, evaluar, contener, investigar y comunicar incidentes mediante funciones asignadas. Las obligaciones y plazos de notificación dependen de los requisitos aplicables, por lo que el auditor debe verificarlos con especialistas calificados.

Las excepciones deben documentar propósito, alcance, responsable, salvaguardas, aprobación, fecha de revisión y vencimiento. Una exportación temporal para migración no debe convertirse en una copia permanente sin control. Si cambia el propósito comercial, reevalúe si la recopilación, acceso y retención siguen siendo apropiados.

## Compruebe si el programa aprende de resultados operativos

La supervisión de privacidad debe utilizar tendencias de incidentes, retrasos en solicitudes, excepciones de acceso, fallas de retención y cambios de proveedores para actualizar controles. La auditoría puede comparar incidentes informados con registros de mesa de servicio y eventos de seguridad para detectar fallas de escalamiento. También puede comprobar si una queja o incidente cambió diseño o capacitación. El cierre de un ticket de incidente no demuestra que se corrigiera la debilidad subyacente. Verifique la acción y pruebe una instancia posterior cuando el riesgo lo justifique.

## Informe lo que demuestra la evidencia

Relacione el hallazgo con un flujo de datos, propósito, obligación y control específicos. Indique si el problema se refiere a recopilación, uso, acceso, intercambio, retención, solicitudes o eliminación. Evite afirmar que hubo una infracción legal salvo que el análisis calificado lo respalde. Explique los efectos reales y posibles con cuidado y proteja detalles sensibles en el informe.

Las recomendaciones pueden aclarar propiedad de datos, exigir revisión de privacidad para funciones nuevas, reducir campos innecesarios, mejorar supervisión de proveedores o verificar eliminación. La gerencia elige el diseño y acepta riesgo residual dentro de su autoridad. El seguimiento debe probar comportamiento y registros reales del sistema, no solo una política revisada.

## Verifique eliminación y desidentificación

Eliminar puede ser más complejo que borrar una fila de la base principal. La organización puede conservar respaldos, índices de búsqueda, informes exportados y registros en poder de proveedores. Confirme qué sistemas incluye la regla de retención y qué evidencia demuestra su cumplimiento. Un trabajo de eliminación debe registrar fallas y canalizarlas a un responsable. Para desidentificación, determine si los datos resultantes todavía se pueden vincular con personas mediante otra información conservada. No trate una etiqueta como «anónimo» como prueba de que sea imposible volver a identificar.

## Qué evalúa este objetivo

Busque gobernanza de privacidad durante todo el ciclo de vida. La respuesta más sólida identifica propósito, alcance, flujo de datos, responsable, salvaguardas y evidencia. Un aviso de privacidad, control de acceso o contrato de proveedor no demuestra por sí solo la eficacia de todo el programa.

:::exam-lens Siga la información desde la recopilación hasta la eliminación
Elija la acción que comprueba por qué se recopila la información, cómo se mueve y utiliza, quién accede y cómo se gestionan solicitudes y retención. Limite la conclusión a sistemas y periodos realmente examinados.
:::
