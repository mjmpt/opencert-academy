---
id: cisa-l-3A3
exam: cisa
lang: es
title: Evaluar si el método de desarrollo corresponde al sistema
summary: Una agencia de servicios públicos desarrolla un sistema de gestión de casos. El equipo entrega cambios pequeños cada
  dos semanas, mientras áreas legales y de operaciones esperan aprobación formal antes de modificar requisitos y registros.
---
:::brief Caso operativo
Una agencia de servicios públicos desarrolla un sistema de gestión de casos. El equipo entrega cambios pequeños cada dos semanas, mientras las áreas legal y de operaciones esperan aprobación formal antes de modificar requisitos y registros.
:::

## El método de desarrollo determina dónde se ubican controles

La metodología de desarrollo organiza el trabajo desde la necesidad hasta diseño, construcción, pruebas, implementación y operación. Influye en cuándo se aprueban requisitos, cómo se controla el cambio, cuándo revisan el trabajo las partes interesadas y qué evidencia existe. El auditor debe entender el método que se usa realmente y no suponer que un equipo sigue un marco por su nombre en el plan.

La agencia entrega con frecuencia, mientras legal y operaciones esperan aprobación formal. Ambas necesidades pueden coexistir si el método define qué decisiones son fijas, cuáles pueden evolucionar y cómo se prueba y aprueba cada cambio. La pregunta de auditoría es si el proceso controla riesgos y produce un sistema que satisface requisitos, no si el proyecto se etiqueta iterativo o secuencial.

:::brief Entrega rápida con aceptación poco clara
El equipo despliega actualizaciones cada dos semanas. Las historias de usuario se aceptan en un rastreador de desarrollo, pero los requisitos legales están en una hoja separada y operaciones no revisa cambios hasta producción. El auditor debe rastrear un requisito legal por diseño, implementación, pruebas, aprobación de lanzamiento y evidencia operativa. El ritmo de entrega no elimina la necesidad de trazabilidad.
:::

## Compare enfoques de ciclo de vida por sus controles

Un enfoque secuencial define etapas principales y revisiones antes de avanzar. Puede aportar documentación clara y decisiones de etapa cuando los requisitos son estables. También puede descubrir tarde problemas de usabilidad o integración si los usuarios ven el sistema después de mucho trabajo de diseño y construcción.

Un enfoque iterativo desarrolla y revisa incrementos pequeños. Puede revelar comentarios temprano y adaptarse a necesidades cambiantes. Requiere gestión disciplinada del backlog, control de versiones, automatización de pruebas y gobernanza de lanzamientos. «Ágil» no significa que la documentación, aprobaciones o revisión de seguridad sean innecesarias. El equipo organiza el trabajo de otra manera y debe integrar controles en ese flujo.

Los prototipos pueden aclarar requisitos antes de construir el sistema final. Un prototipo quizá no tenga seguridad, rendimiento ni manejo de datos de producción. Usuarios y quienes deciden deben entender qué demuestra y qué falta probar. No se debe convertir silenciosamente un prototipo en un servicio activo sin revisión adecuada.

El auditor debe evaluar si el método encaja. Considere estabilidad de requisitos, obligaciones regulatorias o de seguridad física, complejidad de integración, necesidad de comentarios de usuarios, riesgo de entrega y capacidad de soporte. Un método puede ser adecuado si sus puntos de control atienden estas condiciones. Elegir un método solo por rapidez puede crear riesgo oculto.

## Siga requisitos a través del ciclo de vida

Los requisitos deben ser lo bastante específicos para diseñarlos y probarlos. Incluyen funciones de negocio, datos, acceso, disponibilidad, privacidad, registros de auditoría, rendimiento y soporte. Asigne responsables y resuelva conflictos. Si se exige conservar un caso durante un periodo definido, identifique qué sistema, tipo de registro y evento inician ese periodo.

Rastree requisitos representativos hacia decisiones de diseño, código o configuración, casos de prueba, defectos y aceptación. Esto revela si se implementó el requisito y si la prueba lo evalúa. Si cambian requisitos, conserve versiones anteriores y muestre quién aprobó el cambio y cómo se actualizaron las pruebas afectadas.

La trazabilidad también ayuda a analizar impacto. Un cambio en estado de caso puede afectar informes, retención, acceso e integraciones posteriores. El proyecto debe identificar requisitos y controles afectados antes del lanzamiento. Si el cambio es urgente, use una ruta de emergencia aprobada y complete la revisión posterior requerida.

## Integre prácticas de seguridad y privacidad

La seguridad y privacidad deben considerarse durante todo el desarrollo. El Secure Software Development Framework de NIST puede integrarse en implementaciones distintas del ciclo de vida. Esto importa porque una metodología quizá no incluya explícitamente todas las prácticas de seguridad. La organización debe definir cómo incorpora requisitos seguros, revisión de código, gestión de dependencias, pruebas, protección de lanzamientos, respuesta a vulnerabilidades y aprendizaje de defectos.

La auditoría debe determinar si los equipos conocen las prácticas exigidas y si la evidencia del proyecto las demuestra. Inspeccione acceso al código fuente, aprobación de cambios, resultados de pruebas de seguridad, registros de dependencias y disposición de defectos. Un resultado de escaneo no demuestra que el sistema sea seguro. Muestra lo que una herramienta detectó con una configuración particular en un momento determinado.

Revise cómo maneja el equipo pruebas fallidas y vulnerabilidades sin resolver. La autoridad de lanzamiento debe conocer gravedad, componentes afectados, salvaguardas compensatorias y responsable del riesgo. Una persona con autoridad apropiada debe aprobar excepciones y establecer una condición de revisión. Los desarrolladores no deben omitir silenciosamente un control fallido para cumplir la fecha.

| Actividad del ciclo de vida | Pregunta de control | Evidencia |
| --- | --- | --- |
| Requisitos | ¿Se aprueban y rastrean necesidades de negocio y control? | Versiones, responsables, criterios de aceptación |
| Diseño | ¿Se revisan arquitectura, datos y límites de confianza? | Decisiones, análisis de amenazas, aprobaciones |
| Construcción | ¿Se controlan y atribuyen cambios? | Acceso al repositorio, revisiones, dependencias |
| Pruebas | ¿Los casos cubren requisitos y riesgos? | Resultados, defectos, repetición, criterio de cobertura |
| Lanzamiento | ¿La preparación se aprueba con criterios definidos? | Registro, excepciones de riesgo, plan de reversión |
| Operación | ¿Incidentes y defectos mejoran el desarrollo? | Monitoreo, respuesta a vulnerabilidades, lecciones |

## Evalúe control de código e integridad de compilación

El entorno de desarrollo necesita acceso responsable, separación de funciones cuando corresponda y registros confiables. Compruebe quién puede cambiar código, aprobar fusiones, modificar parámetros de compilación y desplegar. Las cuentas compartidas debilitan atribución. Un desarrollador que puede cambiar el código, eludir revisión y desplegar directamente puede socavar controles independientes.

Los procesos de compilación y despliegue deben preservar la relación entre fuente aprobada, artefacto probado y lanzamiento en producción. El auditor puede seleccionar una versión y rastrear versión fuente, aprobaciones, pruebas, paquete y despliegue. Si la compilación se crea manualmente en la estación de trabajo de una persona, investigue si se puede reproducir y si podrían introducirse cambios no autorizados.

## Evalúe el enfoque de pruebas

La planificación de pruebas debe relacionarse con requisitos y riesgos. Las pruebas funcionales muestran si las funciones se comportan según lo especificado. Las pruebas de seguridad examinan riesgos como acceso no autorizado y tratamiento inseguro de entradas. Las de integración comprueban interfaces e intercambio de datos. Las de rendimiento y recuperación atienden requisitos de servicio. La aceptación de usuarios confirma adecuación comercial, pero no reemplaza pruebas técnicas de controles.

Revise cómo selecciona el equipo los datos de prueba. Los datos de producción pueden contener información personal o confidencial. Determine si su uso está aprobado y protegido o si bastan datos sintéticos representativos. Inspeccione gravedad de defectos, evidencia de repetición y decisiones de lanzamiento. Un defecto marcado como «cerrado» debe tener prueba de la corrección.

## Analice el lanzamiento de la agencia

El auditor selecciona un cambio reciente que afecta la retención de casos. El equipo rastrea la historia hasta el requisito legal y aprobación del responsable. Examina diseño, revisión de código, caso de prueba, resultado fallido, corrección y aprobación de lanzamiento. El rastreador muestra aceptación del dueño de producto, pero no revisión legal ni preparación operativa. Luego el auditor comprueba si el método asignó estas aprobaciones en otra parte.

Si nunca se rastreó el requisito, determine si otra evidencia demuestra que el sistema lo cumple. Si no, informe la brecha y su efecto. No concluya que todo el método iterativo es deficiente por un paso omitido. La recomendación debe atender propiedad del requisito y evidencia de lanzamiento sin imponer otro enfoque de entrega.

## Qué evalúa este objetivo

Busque si la metodología integra requisitos, seguridad, pruebas, aprobación y comentarios durante todo el ciclo de vida. La respuesta más sólida evalúa evidencia del trabajo real y evita suponer que un nombre de metodología garantiza control.

:::exam-lens Pruebe el método según la práctica
Elija la respuesta que rastrea un requisito o riesgo por diseño, construcción, pruebas, lanzamiento y operación. El método funciona cuando sus controles producen evidencia y decisiones informadas en los momentos apropiados.
:::
