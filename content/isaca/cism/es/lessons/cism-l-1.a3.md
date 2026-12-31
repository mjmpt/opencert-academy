---
id: cism-l-1.a3
exam: cism
lang: es
title: Defina roles y responsabilidades de seguridad
summary: Aclare autoridad, tareas, escalamiento y rendición de cuentas en decisiones de seguridad.
---
## Distinga rendición de cuentas y participación

La seguridad abarca muchos equipos. Eso no significa que todos tengan la misma autoridad para cada decisión. La rendición de cuentas identifica quién debe asegurar un resultado y responder por la decisión. La responsabilidad identifica quién realiza una tarea. La consulta aporta conocimientos. La comunicación informa a quienes necesitan el resultado. Los roles pueden coincidir, pero la ambigüedad crea brechas.

En una adquisición, identidad puede operar aprovisionamiento y los dueños de producto definir quién necesita acceso. Ingeniería de seguridad establece controles comunes. Recursos humanos envía eventos de salida. Un ejecutivo empresarial asume consecuencias de exposición. Si el mapa solo dice «TI es dueña del acceso», cada equipo puede suponer que otro debe actuar. El modelo útil nombra un rol para cada decisión y las tareas de apoyo.

Una matriz de responsabilidades no sustituye autoridad. Un gráfico no concede facultades que la dirección no delegó. Confirme quién aprueba excepción de riesgo alto, quién puede detener un lanzamiento y quién acepta riesgo residual. Si esos derechos no están claros, el órgano de gobierno debe resolverlos antes de depender del proceso.

## Organice roles alrededor de decisiones

Empiece por decisiones importantes: aprobar política, aceptar riesgo, conceder excepción, asignar recursos, declarar incidente y aprobar recuperación. Para cada una documente dueño de decisión, asesoría necesaria, tareas de implementación, evidencia y escalamiento. No empiece por una lista de títulos. Un rol puede participar de distintas formas en decisiones diferentes.

El mapa debe explicar límites. Un dueño de producto puede aprobar acceso de una función dentro de estándar aprobado, pero no una excepción que afecte datos regulados u otra unidad. Identifique el umbral de escalamiento. Puede depender de impacto, duración, población afectada, deberes legales o apetito de riesgo. «Riesgo alto» no basta si no se define cómo se determina.

| Decisión | Rol accountable | Apoyo | Evidencia |
| --- | --- | --- | --- |
| Aprobar acceso estándar | Dueño empresarial de aplicación | Operaciones de identidad y asesoría de seguridad | Solicitud, aprobación, rol y vencimiento |
| Aprobar excepción | Dueño de riesgo delegado | Seguridad, legal y dueño del servicio | Motivo, salvaguardas, riesgo y revisión |
| Deshabilitar identidad al salir | Dueño del proceso de identidad | RR. HH., gerente y operadores | Aviso, hora de cierre y traspasos fallidos |
| Aceptar exposición entre empresas | Autoridad ejecutiva según gobierno | Riesgo, legal y dueños de servicio | Opciones, decisión, servicios y escalamiento |

## Alinee estructura con el trabajo real

La estructura debe ajustarse al tamaño, servicios y operación. Una empresa pequeña puede combinar roles. Una grande puede distribuirlos entre regiones y subsidiarias. Ambos modelos funcionan si las responsabilidades son explícitas y los conflictos se revisan.

Separe funciones cuando alguien pueda solicitar, aprobar y ejecutar cambio sensible sin revisión independiente. No siempre se necesitan empleados distintos. Puede bastar segundo aprobador, control automático, registro o revisión posterior cuando hay poco personal. La alternativa debe basarse en riesgo y probarse. Una política de doble aprobación falla si el flujo permite que una persona termine sola.

Antes de consolidar entornos de identidad adquiridos, la dirección define dueño de política, fuente de estado laboral, operador de conectores y autoridad para acceso empresarial. Puede haber dueño técnico y dueño de negocio distintos. Se necesitan ambos. Ser dueño técnico no autoriza decidir qué roles ven expedientes de clientes.

## Haga útil el escalamiento

Las rutas de escalamiento son controles operativos. Indique qué lo dispara, quién recibe, cuándo hace falta decisión provisional y qué ocurre si el aprobador principal no está. Un buzón genérico no es una ruta de decisión. El destinatario necesita autoridad, contexto y plazo de respuesta.

Para la salida de un contratista, identidad define la señal autoritativa y tratamiento esperado. Si una aplicación no recibe el evento, el operador necesita ruta de excepción. El dueño de aplicación puede restringir acceso mientras identidad investiga. Si el retraso crea exposición material, debe avisarse al dueño de riesgo. Así se actúa sin asumir que una persona resuelve todas las cuestiones legales y empresariales.

Use suplentes con cuidado. Necesitan contexto y autoridad delegada suficientes. Registre duración y clases de decisión cubiertas. Un delegado temporal no debe convertirse en estructura permanente sin registro. Revise la delegación tras reorganización, salida o cambio de dueño de servicio.

## Pruebe si las responsabilidades funcionan

Siga una excepción de acceso, interrupción o cambio de proveedor de principio a fin. Identifique quién la planteó, evaluó, decidió, implementó y verificó. Compare conducta con el mapa aprobado. La diferencia puede señalar proceso deficiente, falta de formación o brecha de autoridad.

En la salida de contratista, muestree registros de RR. HH., identidad y entornos de producto. Compare tiempos y encuentre dónde se detuvo el proceso. Si RR. HH. avisó a tiempo y falló un conector, el dueño técnico corrige. Si nadie debía investigar fallos, el órgano de gobierno aclara responsabilidad. Si el mismo equipo aprobó y revisó evidencia sin compensación, cambie el control.

Las métricas deben mostrar problemas de gestión y no premiar actividad aislada. Sirven excepciones vencidas por dueño, traspasos fallidos por sistema y tiempo desde aviso autoritativo hasta deshabilitación verificada. Indique población y excepciones. Un promedio rápido puede ocultar retrasos graves, así que incluya casos vencidos y antigüedad.

Las entrevistas prueban comprensión. Pregunte a un gerente quién autoriza un rol temporal, qué datos necesita y dónde escala si excede su autoridad. Pregunte al operador qué sistema informa la salida oficial. Si las respuestas difieren, hay un problema de roles o comunicación.

## Gestione responsabilidades compartidas y externas

Un proveedor puede ejecutar una tarea, pero la organización conserva deberes que la ley o contrato le asignan. Dueños contractuales identifican tareas del proveedor y cliente, contactos, derechos de evidencia y avisos de cambio. El diagrama debe describir el servicio concreto. Una declaración genérica no dice quién responde si falla un control.

Si un proveedor deshabilita una identidad, el cliente verifica que seleccionó la cuenta correcta, retiró acceso posterior y conservó evidencia. Contrato y procedimiento explican el traspaso. El estado de éxito del proveedor puede ser una evidencia, pero el cliente valida resultado según impacto.

En decisiones con varias partes, asigne un rol interno accountable aunque participen varios proveedores. Ese dueño coordina y verifica obligaciones. Si las organizaciones discrepan sobre exposición material, sigan la ruta de escalamiento y disputa. No permitan que la responsabilidad desaparezca en una frontera de servicio.

## Aplique el enfoque del examen

Ante confusión, aprobación tardía o control sin operador, busque una respuesta que aclare autoridad y rendición de cuentas. Otro comité o herramienta puede añadir complejidad sin cerrar la brecha. Una respuesta sólida identifica dueño autorizado, funciones de apoyo y umbral de escalamiento.

Distinga quién ejecuta un control de quién posee el riesgo. El operador implementa e informa. El dueño empresarial acepta consecuencias dentro de la autoridad delegada. Seguridad asesora y supervisa. Si el asunto la supera, escale con evidencia y opciones. No se envían todas las decisiones al consejo: se dirigen al nivel más bajo con autoridad adecuada y se escalan cuando se supera el límite.

:::brief Traspaso de excepción
El patrocinador asigna al dueño de producto acceso estándar, a identidad las bajas y a seguridad la supervisión de excepciones. Un dueño de riesgo designado aprueba excepciones entre servicios. Los equipos prueban una salida de contratista en ambos entornos y registran evidencia antes de cerrar el hallazgo.
:::
