---
id: cisa-l-3B4
exam: cisa
lang: es
title: Revisar un sistema después de implementarlo
summary: Una ciudad lanzó una plataforma de permisos hace seis meses. El proyecto terminó a tiempo, pero hay solicitudes duplicadas,
  atrasos de soporte del proveedor y menos envíos en línea de lo previsto.
---
:::brief Caso operativo
Una ciudad lanzó una plataforma nueva de permisos hace seis meses. El proyecto terminó a tiempo, pero el personal informa solicitudes duplicadas, una cola de soporte del proveedor y menos solicitudes en línea de lo previsto.
:::

## La revisión comprueba si el proyecto generó valor

Una revisión posterior a implementación evalúa si un sistema satisfizo objetivos comerciales, requisitos, controles y necesidades operativas. También examina resultados del proyecto y lecciones para mejorar trabajo futuro. Debe ocurrir cuando ya existe suficiente evidencia operativa, pero con tiempo para atender riesgos pendientes.

La plataforma de permisos se lanzó a tiempo, pero solicitudes duplicadas y bajo uso en línea generan dudas. La revisión debe comparar desempeño real con el caso de negocio, probar controles pertinentes y evaluar soporte y preparación de usuarios. Cumplir una fecha es un resultado del proyecto. No demuestra que el sistema generó el beneficio previsto.

:::brief El equipo dice que el trabajo terminó
El equipo de implementación cerró su rastreador después del despliegue. Operaciones conserva defectos abiertos y el dueño comercial no midió tiempo de procesamiento. La revisión no debe aceptar cierre de proyecto como prueba de éxito. Necesita medidas de línea base, registros de sistema, comentarios de usuarios, evidencia de controles y un responsable de acciones restantes.
:::

## Defina objetivo y momento de la revisión

Defina qué evaluará: entrega del proyecto, resultados comerciales, desempeño de controles, adopción de usuarios, soporte operativo o una combinación. Elija alcance según riesgos y decisiones que los líderes necesitan tomar. Puede ser amplia o enfocada, pero debe indicar periodo y límites.

El momento importa. Una revisión inmediatamente después del lanzamiento puede evaluar preparación y defectos iniciales, pero tener poca evidencia de desempeño sostenido. Esperar demasiado puede permitir que persistan controles deficientes y dificultar identificar causas históricas. Programe según criticidad, realización esperada de beneficios y riesgo operativo.

La persona revisora debe ser suficientemente independiente de decisiones del proyecto. El personal puede explicar diseño y corregir hechos. Quien evalúa si se lograron objetivos no debe simplemente aprobar su propio trabajo. Si el equipo tiene poco personal, use supervisión independiente o revisión multifuncional para conclusiones importantes.

## Compare resultados con objetivos aprobados

Use el caso de negocio, requisitos, medidas de éxito y criterios de aceptación aprobados como base de comparación. Identifique cambios durante la entrega y determine si se autorizaron. Si cambió alcance, compare resultados tanto con el objetivo revisado como con el caso original.

Para la plataforma, el caso quizá previó procesamiento más rápido y más solicitudes en línea. Establezca línea base, mida resultados actuales y examine accesibilidad y facilidad de uso. Menos envíos en línea pueden reflejar capacitación deficiente, problemas de usabilidad, restricciones externas o cambio en conducta de clientes. Investigue antes de atribuir causa.

Revise supuestos de costos y beneficios. Incluya implementación, soporte, licencias, proveedores, migración y desmantelamiento. Compare gastos reales y operativos con pronósticos. Determine si los beneficios se pueden medir y si el dueño comercial tiene un plan para lograrlos.

## Pruebe requisitos y controles en operación

Las pruebas de aceptación del proyecto pueden demostrar que requisitos se cumplieron al lanzar. La revisión posterior debe determinar si siguen cumpliéndose en operación. Inspeccione configuración, actividad de usuarios, manejo de excepciones, incidentes, revisiones de acceso y desempeño.

Para solicitudes duplicadas, rastree registros desde envío por validación hasta creación de caso. Determine si el control debe rechazar duplicados, enviarlos a revisión o combinarlos. Compruebe que el comportamiento corresponda a requisitos aprobados y que el personal pueda resolver excepciones. Pruebe si el problema se limita a algunos canales o a una falla más amplia de interfaz.

Para acceso, examine asignaciones de roles, aprobaciones, cambios y actividad privilegiada actuales. Si hay soporte del proveedor, revise alcance de acceso y supervisión. Para conversión de datos, compare registros seleccionados con fuentes e informes posteriores. La revisión debe enfocarse en controles vinculados a riesgos materiales del proyecto.

| Área de revisión | Evidencia | Posible conclusión |
| --- | --- | --- |
| Objetivos comerciales | Línea base, resultados actuales, registros de usuarios | Beneficios logrados, demorados o sin sustento |
| Requisitos | Versiones aprobadas, pruebas, comportamiento actual | Requisito cumplido o brecha pendiente |
| Controles | Configuración, registros, aprobaciones, excepciones | El control funciona, falla o carece de evidencia |
| Operaciones | Tickets, capacidad, recuperación, propiedad | El servicio puede operarse o necesita corrección |
| Entrega | Calendario, costo, cambios, defectos | Desempeño del proyecto y causas de variación |
| Lecciones | Comentarios, causas raíz, seguimiento | Mejoras para servicio actual y proyectos futuros |

## Entienda defectos y experiencia de usuarios

Los conteos de defectos necesitan contexto. Un aumento puede reflejar mejores informes. Pocos defectos graves pueden crear más riesgo que muchos cosméticos. Revise definiciones de gravedad, usuarios afectados, causa raíz, estado, solución temporal y evidencia de repetición de prueba. Confirme responsables y fechas objetivo para asuntos abiertos.

Los comentarios de usuarios pueden revelar problemas invisibles en métricas técnicas. Examine quejas, abandono, llamadas a soporte y soluciones improvisadas. Entreviste a usuarios representativos y responsables del proceso. Cuando sea posible, corrobore con datos de sistemas. Algunos comentarios negativos no prueban una falla general, pero un patrón puede indicar que las pruebas no contemplaron necesidades operativas.

Las soluciones alternativas pueden eludir controles o crear registros duplicados. Observe cómo el personal procesa casos que el sistema no maneja. Determine si la solución está autorizada, documentada, limitada por acceso y monitoreada. Una hoja informal puede ser una respuesta temporal que se volvió almacén permanente de datos.

## Compruebe propiedad de soporte y operaciones

Después del lanzamiento, la propiedad pasa del proyecto a gestión del servicio. Confirme que los equipos de soporte tengan manuales, capacitación, monitoreo, contactos de proveedores, vías de escalamiento y procedimientos de recuperación. Evalúe si se revisan capacidad, desempeño e incidentes. Si un proveedor soporta el sistema, verifique que las responsabilidades y acceso a evidencia sean utilizables.

Compruebe que se actualizaron registros de activos y arquitectura. La organización debe saber qué se desplegó, quién responde, dónde fluyen datos, de qué componentes dependen proveedores y cuándo termina soporte. Una transferencia incompleta puede debilitar respuesta a incidentes y control de cambios.

## Identifique causas y asigne acciones

Cuando los resultados difieren de expectativas, separe síntomas de causas. Solicitudes duplicadas pueden provenir de envíos repetidos, reintento de interfaz, identificadores insuficientes o brecha de requisitos. La evidencia debe establecer la causa antes de recomendar una corrección.

Asigne acciones correctivas con responsables, fechas y criterios de verificación. Una acción puede atender diseño, capacitación, monitoreo de integración o propiedad del proceso. Rastree acciones importantes hasta su finalización y vuelva a probar controles cuando haga falta. Un manual revisado o promesa del proveedor no prueba que el problema se haya resuelto.

Las lecciones deben influir en proyectos futuros. Si se subestimó calidad de datos o capacitación, actualice prácticas de estimación y preparación. Si los responsables no recibieron información oportuna, mejore informes de gobernanza. Una reunión de lecciones sin cambios de práctica tiene poco valor.

## Analice la plataforma de la ciudad

El auditor revisa caso de negocio, requisitos, registro de lanzamiento, tickets de soporte, registros de aplicación, quejas y medidas actuales. El equipo concilia duplicados con canales de envío y prueba una muestra desde recepción hasta creación del caso. Comprueba si el identificador único y manejo de reintentos funcionan según el diseño.

La revisión encuentra que el canal móvil vuelve a enviar solicitudes cuando tarda la respuesta, pero la plataforma no reconoce la solicitud original. El proyecto probó el portal y canal de escritorio, pero no la ruta de repetición móvil. El hallazgo debe identificar condición de interfaz, registros afectados y brecha de control. El responsable debe probar una corrección y confirmar que no vuelvan a duplicarse registros.

## Comunique una revisión equilibrada

Informe qué objetivos se cumplieron, cuáles siguen inciertos y qué evidencia respalda la evaluación. Distinga entrega del proyecto de beneficios comerciales y eficacia operativa. Incluya fortalezas y fallas importantes. No declare exitoso todo el proyecto solo porque se lanzó ni fallido porque un control requiere corrección.

## Qué evalúa este objetivo

Busque una revisión que compare objetivos aprobados con resultados, pruebe controles en operación, revise soporte y experiencia de usuarios, identifique causas y verifique acciones correctivas. El cierre de proyecto no demuestra que el sistema satisfaga necesidades comerciales.

:::exam-lens Revise resultados después del uso real
Elija la respuesta que examina sistema y proceso en operación, compara resultados con expectativas aprobadas y asigna seguimiento basado en evidencia. La aceptación de lanzamiento o cierre del proyecto no demuestra que beneficios y controles persistan.
:::
