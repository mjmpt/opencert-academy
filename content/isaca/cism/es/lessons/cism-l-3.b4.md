---
id: cism-l-3.b4
exam: cism
lang: es
title: Gobierne seguridad en proveedores y subcontratistas
summary: Conecte selección, contrato, evidencia y cambios de proveedores con riesgo.
---
## Trate relación externa como límite de riesgo

Servicio externo amplía capacidad y agrega dependencias. Proveedor procesa datos, opera infraestructura, apoya usuarios o usa otros proveedores. Gestione toda relación material, no solo empresa en factura.

Subcontratista de pipeline puede acceder a registros o sistemas de producción. Antes de continuar, identifique tarea, datos, sistemas, ubicación y gobierno del proveedor principal. Cliente entiende límite de servicio y evidencia disponible.

Riesgo de proveedor es riesgo empresarial. Buenas prácticas no bastan si faltan disponibilidad, ubicación o recuperación. Nivel inferior puede crear concentración o punto único de fallo. Compare con propósito e impacto del servicio.

## Evalúe antes de contratar y durante servicio

Diligencia comienza antes de compromiso difícil de revertir. Revise diseño, flujo, acceso, evidencia, incidentes, continuidad y subcontratistas. Profundidad responde al riesgo. Servicio de bajo impacto no necesita revisión de datos sensibles productivos.

Cuestionario no es evaluación completa. Valide respuestas importantes con informe, entrevista, demostración, contrato o prueba. Verifique servicio, ubicación y periodo. Si hay subprocesador, confirme cobertura o pida evidencia extra.

Monitoreo continúa tras alta. Defina avisos, seguimiento, incidente y renovación. Tecnología, propiedad, ubicación y subcontratos cambian. Identifique disparadores.

| Etapa | Acción | Evidencia |
| --- | --- | --- |
| Selección | Identificar riesgo y capacidad | Diligencia, arquitectura, alcance |
| Contrato | Fijar deberes y derechos | Términos, avisos, auditoría |
| Operación | Monitorear servicio y cambios | Rendimiento, incidentes, remediación |
| Renovación o salida | Revaluar y tratar datos | Evaluación, borrado o transición |

## Ponga deberes en contrato y flujo

Contrato expresa resultados gestionables: acceso, uso, ubicación, aviso, subcontratos, evidencia, continuidad, vulnerabilidad, retención, borrado y salida. Legal y compras revisan aplicabilidad.

Cada cláusula tiene dueño operativo. Si proveedor avisa subprocesador nuevo, identifique contacto y ruta a servicio, seguridad, legal, privacidad y compras. Defina materialidad y autoridad de continuidad. Cláusula sin seguimiento no da garantía práctica.

Cliente y proveedor entienden incidentes: qué evento, plazo, contacto y preservación de evidencia. Evite términos vagos. Confirme que proceso de proveedor apoya deberes del cliente.

## Gestione partes posteriores

Proveedor principal usa terceros para alojamiento, soporte, analítica o mantenimiento. Evalúe si afectan datos o servicio. No hace falta control directo de cada empresa, pero sí visibilidad adecuada.

Pida mapa de dependencias y funciones materiales. Determine si puede añadir subcontrato sin aviso. Revise cómo se trasladan requisitos y excepciones. Si tiene acceso privilegiado, pida evidencia de autorización, monitoreo y baja.

Si no revela detalle sensible, evalúe alternativa: limitar datos, exigir aseguramiento, negociar aviso o elegir otro servicio. No trate secreto como prueba de problema, pero tampoco suponga dependencia inocua.

## Revise evidencia del servicio real

Evidencia incluye informes, certificaciones, resumen de pruebas, incidentes, recuperación y remediación. Verifique alcance, fechas, exclusiones, excepciones y método. ¿Cubre plataforma y terceros pertinentes?

Compare con contrato y arquitectura. Informe de infraestructura no prueba pipeline si lo excluye. Afirmación de borrado sin evidencia de copias no cubre ciclo. Hallazgo abierto requiere gravedad, dueño, fecha y control provisional.

Rendimiento también importa. Disponibilidad y respuesta señalan ajuste. Pocos incidentes pueden indicar buenos controles o mal reporte. Pregunte cómo se definen y notifican.

## Prepare fallo y salida

Riesgo incluye interrupción, insolvencia, adquisición, ley y fin de servicio. Defina continuidad o transición: devolución, borrado, revocación, transferencia de conocimiento y evidencia. Pruebe salida crítica.

Continuidad considera dependencias compartidas. Copia alterna aún puede depender de identidad, DNS o soporte de proveedor. Mapee cómo operar sin él. Derecho contractual debe coincidir con ruta técnica.

Plan de salida solo en compras quizá no funcione. Asigne dueño, mantenga información y pruebe pasos de impacto alto. Revise cambios de proveedor y arquitectura.

## Aplique el enfoque del examen

Ante proveedor, identifique límite, datos, dependencias, contrato y dueño. Evalúe evidencia para servicio concreto y monitoree cambios. Aseguramiento principal no cubre automáticamente cada subcontratista o deber del cliente.

Respuesta fuerte conecta contrato con supervisión: aviso, revisión, remediación y salida. Si falta evidencia, limite exposición o lleve decisión a dueño autorizado en vez de asumir cumplimiento.

:::brief Revisión de subprocesador
Cliente pide detalle de acceso, aviso y cobertura. Bloquea datos sensibles hasta evaluar cambio. Dueño sigue remediación y prueba ruta de aviso en próximo ejercicio.
:::

## Defina expectativas medibles

Servicio incluye más que disponibilidad: aviso de incidente, entrega de evidencia, remediación, revisión de acceso y pruebas de continuidad. Cada expectativa tiene fuente de medida y dueño en ambas organizaciones. Si proveedor declara resuelto, cliente sabe qué evidencia confirma resultado. Revise fallos repetidos y su impacto. Remedio contractual puede cubrir incumplimiento, pero dueño aún decide si residual es aceptable mientras corrige.

Las expectativas de servicio deben cubrir más que disponibilidad. Pueden incluir aviso de incidentes, entrega de evidencia, corrección de hallazgos, revisión de accesos y pruebas de continuidad. Cada expectativa necesita una fuente de medición y una persona responsable en ambas organizaciones. Si el proveedor afirma que un problema está resuelto, el cliente debe saber qué evidencia confirma el resultado del servicio.

Revise las faltas recurrentes para encontrar su causa y efecto. Un aviso tardío puede impedir que el cliente cumpla sus propias obligaciones. Una remediación que se retrasa puede requerir una salvaguarda temporal o limitar la información compartida. Registre la decisión, su responsable y la fecha de revisión. No confunda una penalización contractual con tratamiento completo del riesgo: el servicio puede seguir expuesto mientras el proveedor corrige la causa.

El dueño del servicio debe comparar los informes del proveedor con la arquitectura y el uso real. Una meta de disponibilidad puede cumplirse mientras falla una función crítica para una unidad concreta. Pida datos desglosados cuando el promedio oculte esa diferencia. Aclare cómo se cuentan interrupciones, exclusiones y mantenimientos programados, y conserve definiciones consistentes entre periodos para interpretar las tendencias.

Al renovar el contrato, use los resultados de supervisión para decidir si los compromisos siguen siendo adecuados. Si un subprocesador cambia o se agrega una dependencia, revise las métricas y los avisos que deben cubrirla. Compras, seguridad y el responsable del negocio deben saber quién inicia esa revisión. Una expectativa solo sirve cuando el cliente puede verificarla, recibir la notificación a tiempo y actuar ante el incumplimiento.
