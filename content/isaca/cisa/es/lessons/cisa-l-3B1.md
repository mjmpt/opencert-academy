---
id: cisa-l-3B1
exam: cisa
lang: es
title: Determinar si un sistema está listo para implementarse
summary: Un banco regional planea lanzar un servicio nuevo de préstamos. Las pruebas funcionales pasan, pero faltan resultados
  de accesibilidad, seguridad, recuperación y aceptación de usuarios.
---
:::brief Caso operativo
Un banco regional planea lanzar un servicio de préstamos que reemplaza al actual. Las pruebas funcionales pasan, pero los resultados de accesibilidad, seguridad, recuperación y aceptación de usuarios están incompletos. El equipo quiere mantener la fecha anunciada.
:::

## La preparación es una decisión sustentada en evidencia

La preparación para implementar pregunta si el sistema, sus controles, datos y acuerdos de soporte están listos para producción. Pasar una serie de pruebas funcionales es solo una parte de la decisión. La organización debe definir criterios de preparación antes de las pruebas y usar evidencia para decidir si cada criterio se cumple.

El servicio de préstamos tiene resultados incompletos de accesibilidad, seguridad, recuperación y aceptación de usuarios. La fecha de lanzamiento no hace que el sistema esté listo. Auditoría debe determinar quién es responsable de la decisión, qué criterios aplican, qué evidencia existe y cómo se tratan asuntos pendientes. El lanzamiento puede retrasarse, limitarse o aprobarse con una decisión de riesgo autorizada, pero debe ser informada.

:::brief El informe dice «aprobado», pero nunca se ejecutó la prueba de recuperación
El tablero del proyecto muestra estado verde. El entorno de prueba de recuperación no estaba disponible y el equipo marcó la prueba como no aplicable. No consultó al responsable de continuidad del negocio. El auditor debe verificar el criterio, determinar si la recuperación está dentro del alcance y evaluar si una prueba alternativa aportaría evidencia. Una prueba faltante no es aprobada.
:::

## Defina criterios de preparación antes de los resultados

Los criterios deben reflejar requisitos de negocio, objetivos de control, necesidades del servicio y riesgos de implementación. Pueden abarcar aceptación funcional, pruebas de seguridad, rendimiento, conversión de datos, accesibilidad, preparación de usuarios, soporte, respaldo, recuperación, monitoreo y reversión. Los criterios deben identificar responsable, evidencia y condición aceptable.

Algunos criterios son obligatorios. Otros pueden admitir una excepción aprobada. El proyecto debe distinguir un defecto de una limitación aceptada. Un defecto indica que el sistema o proceso no satisface un requisito. Un riesgo aceptado es una exposición que una persona autorizada permite conscientemente. Un gerente de proyecto no puede tratar cada prueba fallida como aceptable para proteger el calendario.

Defina umbrales para problemas que bloquean. Una falla grave de autorización sin resolver puede impedir el lanzamiento. Un defecto estético menor quizá se pueda rastrear después del despliegue si no tiene efecto importante. La clasificación debe seguir gravedad documentada e impacto comercial, no presión de interesados o preferencia del proveedor.

## Pruebe requisitos y riesgos

Las pruebas deben rastrearse hasta requisitos aprobados y objetivos de control. Las pruebas funcionales verifican comportamiento comercial. Las de integración comprueban interfaces e intercambio de datos. Las de seguridad evalúan acceso, configuración, manejo de entradas, registro y vulnerabilidades. Las de rendimiento comprueban carga normal y máxima. Las de recuperación examinan restauración de respaldo y reanudación. La aceptación de usuarios verifica necesidades operativas.

Ningún tipo de prueba demuestra que todo el sistema está listo. Una demostración exitosa puede pasar por alto la configuración de producción. Un escaneo de seguridad puede omitir lógica del negocio. La aceptación de usuarios puede confirmar facilidad de uso sin verificar integridad de datos. El paquete de preparación debe mostrar cobertura y límites en áreas de riesgo pertinentes.

Las condiciones de prueba deben poder repetirse y ser representativas. Use entornos y datos aprobados. Determine si los datos de producción contienen información personal o sensible y si su uso está autorizado. Confirme que los entornos tienen integraciones, roles y configuración pertinentes. Si el entorno difiere de producción, documente la diferencia y evalúe su efecto en resultados.

| Área de preparación | Evidencia para examinar | Pregunta decisoria |
| --- | --- | --- |
| Función de negocio | Trazabilidad, resultados, aceptación de usuarios | ¿Los flujos críticos operan según aprobación? |
| Seguridad y privacidad | Evaluaciones, pruebas de acceso, disposición de defectos | ¿Se corrigió la exposición importante o la aceptó una autoridad? |
| Conversión de datos | Conciliación, muestreo, excepciones | ¿Los datos convertidos son suficientemente completos y exactos? |
| Operaciones | Procedimientos, monitoreo, capacitación, propiedad | ¿El personal puede operar y dar soporte al servicio? |
| Resiliencia | Respaldo, restauración, conmutación, recuperación | ¿Puede recuperarse dentro de expectativas aprobadas? |
| Control de lanzamiento | Aprobación, configuración, reversión | ¿La compilación prevista puede desplegarse de forma segura? |

## Evalúe gestión de defectos

Los defectos deben registrarse con gravedad, requisito afectado, responsable, estado, fecha objetivo y evidencia de repetición de prueba. El equipo debe comprobar que las correcciones resuelvan el problema sin regresiones. Un defecto marcado como cerrado no demuestra corrección. Inspeccione la prueba repetida y la versión que se desplegará.

Los patrones importan. Muchos defectos de gravedad baja en un componente pueden indicar un problema de calidad más amplio. Fallas repetidas en pruebas de acceso pueden mostrar que el modelo de roles está incompleto. Un backlog solo es aceptable si la organización entiende el riesgo, prioriza trabajo y autoriza exposición residual.

Las vulnerabilidades pendientes necesitan contexto. Determine componentes afectados, exposición, facilidad de explotación, salvaguardas compensatorias y planes de respuesta. El auditor no decide la aceptación de riesgo, pero debe verificar que la autoridad responsable recibió información suficiente y actuó dentro de sus límites.

## Confirme preparación operativa

Operaciones debe saber monitorear, soportar y recuperar el nuevo servicio. Revise manuales de operación, enrutamiento de mesa de servicio, alertas, contactos de escalamiento, umbrales de capacidad, calendarios de respaldo y responsabilidades de mantenimiento. Confirme que el equipo tiene acceso y capacitación adecuados. Si el soporte depende de un proveedor, revise contactos, niveles de servicio y acceso a evidencia.

El proceso de negocio también necesita preparación. Usuarios pueden necesitar capacitación, procedimientos revisados, comunicaciones a clientes y manejo de excepciones. Un sistema técnicamente correcto puede causar errores si el personal no entiende flujos nuevos. Pruebe preparación de usuarios con tareas realistas y resultados observados.

## Haga rastreable la decisión de lanzamiento

La autoridad de lanzamiento debe recibir un resumen conciso con criterios completos, pruebas fallidas o incompletas, defectos importantes, dependencias y mitigaciones propuestas. El registro decisorio debe identificar aprobador, fecha, condiciones y riesgos aceptados. Si el despliegue es por etapas, defina grupo, monitoreo, activador de reversión y autoridad para pausar la expansión.

El auditor puede comparar la compilación aprobada con la probada. Si cambió código o configuración después de las pruebas, determine si se ejecutaron pruebas de regresión. Una aceptación de prueba de una versión anterior no aplica automáticamente a la versión candidata.

## Analice el lanzamiento del banco

El equipo rastrea un requisito de aprobación de préstamo de alto riesgo hasta los casos y resultados de pruebas. Descubre que las pruebas funcionales pasaron, pero falló una prueba de acceso para un revisor delegado. El defecto está marcado como corregido, aunque el registro de repetición utiliza otra compilación. El auditor debe verificar la versión de producción, confirmar evidencia de la nueva prueba y evaluar si se probó el proceso de excepción.

El equipo también revisa evidencia de recuperación y soporte. Si las pruebas de recuperación están incompletas, los líderes deben decidir si el servicio puede lanzarse con volumen limitado y salvaguardas compensatorias o si debe cambiar la fecha. El informe debe indicar brecha de evidencia y efecto comercial. Auditoría no toma la decisión de lanzamiento por la gerencia.

## Qué evalúa este objetivo

Busque criterios previos, cobertura de riesgos comerciales y de control, evidencia confiable, nuevas pruebas de defectos, preparación operativa y decisión autorizada. La respuesta más sólida distingue una prueba incompleta de un resultado aprobado y verifica que la compilación probada sea la de lanzamiento.

:::exam-lens La preparación sigue a la versión candidata
Elija la acción que comprueba criterios y evidencia de la compilación real, evalúa defectos y dependencias y confirma decisión de lanzamiento autorizada. El calendario o color del tablero no demuestra preparación.
:::
