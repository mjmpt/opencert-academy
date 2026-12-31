---
id: cisa-l-4A5
exam: cisa
lang: es
title: Evaluar riesgo de TI paralela y herramientas de usuarios
summary: Un equipo de ventas usa una hoja en nube y una cuenta personal de automatización para calcular descuentos de clientes.
  Nadie es dueño y el resultado se importa a facturación.
---
:::brief Caso operativo
Un equipo de ventas usa una hoja de cálculo en nube y una cuenta personal de automatización para calcular descuentos. Nadie es dueño de la herramienta, pero su salida se importa a facturación.
:::

## Las herramientas informales pueden convertirse en sistemas críticos

TI paralela se refiere a tecnología adquirida o utilizada sin supervisión ordinaria de la organización. La computación de usuario final (EUC) incluye hojas de cálculo, bases de datos, scripts y otras herramientas que el personal comercial crea o mantiene. Pueden resolver necesidades reales con rapidez. También pueden manejar datos o decisiones importantes sin controles confiables.

La hoja del equipo calcula descuentos y alimenta facturación. Un error de fórmula puede afectar ingresos o cobros a clientes. Un vínculo compartido amplio puede exponer datos. Una cuenta personal de automatización podría dejar de funcionar cuando una persona se va. Auditoría debe evaluar propósito, datos, usuarios, dependencias y efecto en decisiones comerciales.

:::brief Una fórmula cambia antes del cierre de mes
Una persona agrega un nuevo nivel de descuento poco antes del cierre de facturación. Nadie revisa el cambio independientemente y el archivo de importación no tiene identificador de versión. El auditor debe determinar quién autorizó la regla, si se probó, cómo se detectan errores y si facturación puede rastrear el cálculo de origen.
:::

## Descubra herramientas con algo más que inventarios

La tecnología no aprobada puede no aparecer en el catálogo de aplicaciones. Búsquela en compras y gastos, listas de cuentas de nube, descubrimiento de red, registros de identidad, flujos de datos, entrevistas e informes de soluciones alternativas. La meta es encontrar tecnología que pueda afectar materialmente operaciones o información, no prohibir cada herramienta local.

Pregunte dónde almacena el personal datos, automatiza tareas, crea informes e intercambia archivos. Siga un resultado comercial importante hasta su origen. Si facturación importa un archivo de descuentos, determine qué proceso lo generó, qué herramienta se usó y quién puede cambiar la lógica. Un control posterior puede depender de una hoja que nadie conoce.

El descubrimiento debe respetar privacidad y autorización. Use métodos de monitoreo y acceso aprobados. Evite recopilar información personal ajena a la auditoría. Documente fuente y confiabilidad de los datos porque un registro de facturación de nube o red quizá no muestre propósito comercial.

## Evalúe relevancia y riesgo comercial

Evalúe efectos de una herramienta EUC en informes financieros, decisiones sobre clientes, operaciones, privacidad, seguridad y cumplimiento. Considere sensibilidad de datos, volumen de transacciones, complejidad, cantidad de usuarios, automatización y posibilidad de reconstruir resultados. Una hoja pequeña puede ser de alto riesgo si determina un pago crítico o informe regulatorio.

Determine si la herramienta es una ayuda o un sistema de registro. Compruebe quién depende de ella y qué ocurre si no está disponible o se equivoca. Si calcula descuentos, revise si las condiciones de origen están vigentes y si el resultado se concilia con acuerdos aprobados.

Busque dependencia de una sola persona. Una base creada por usuario puede tener un único mantenedor y fórmulas sin documentar. Si esa persona falta, el personal quizá no sepa corregir errores o recuperar datos. La organización debe asignar responsable y conservar documentación suficiente.

| Área de riesgo | Pregunta de auditoría | Evidencia |
| --- | --- | --- |
| Propiedad | ¿Quién aprueba el uso y acepta riesgos? | Asignación y aprobación comercial |
| Lógica | ¿Son exactas y controladas fórmulas y scripts? | Historial de versiones, revisión, casos de prueba |
| Datos | ¿Se clasifican y protegen los datos? | Configuración de uso compartido, acceso, retención |
| Salida | ¿El sistema posterior valida resultados? | Conciliación, controles de importación, excepciones |
| Continuidad | ¿Se puede mantener y recuperar la herramienta? | Documentación, respaldos, responsable alterno |
| Cambio | ¿Se revisan actualizaciones importantes antes de usar? | Historial, aprobación, validación |

## Diseñe controles compensatorios

Reemplazar una herramienta local con una aplicación empresarial puede ser costoso o tardado. La gerencia puede reducir riesgos con controles compensatorios mientras evalúa una solución duradera. Los controles deben ser proporcionales al impacto y comprobables.

Para una hoja crítica, las salvaguardas pueden incluir acceso limitado, celdas de cálculo protegidas, revisión independiente de fórmulas, control de versiones, validación de entradas, propiedad documentada y conciliación de salidas. El diseño debe dificultar cambios de lógica sin detección. Una contraseña por sí sola no prueba exactitud ni evita errores de usuarios autorizados.

Para importaciones automatizadas, valide estructura, fuente, totales y manejo de duplicados. Limite quién envía archivos y quién aprueba excepciones. Conserve cálculo de origen y resultado de importación para rastrear decisiones de facturación. Si el control es manual, defina autoridad del revisor, momento, evidencia y seguimiento.

## Evalúe acceso y manejo de datos

Revise quién puede acceder a la herramienta, datos, fórmulas, scripts y resultados. Una configuración de uso compartido en nube puede dar acceso fuera del equipo previsto. Las cuentas personales pueden impedir que la organización revoque acceso o conserve registros comerciales. Determine si autenticación, intercambio y almacenamiento cumplen requisitos.

Compruebe si la herramienta contiene datos personales, financieros o confidenciales. Determine cómo se respaldan, conservan y eliminan. Si se copian datos a cuenta personal o servicio de consumo, evalúe si la organización sabe dónde se procesan y quién accede.

## Pruebe lógica y controles posteriores

Seleccione cálculos representativos, incluidos casos normales, límites y excepciones. Repita el cálculo con condiciones de origen aprobadas. Compare resultados esperados con la salida y revise cambios de fórmulas o scripts. Para automatización, examine flujo, errores y permisos de cuenta.

Luego rastree resultados a facturación. Confirme que recepción valida campos, totales, identidad de fuente y aprobación. Si facturación acepta cualquier archivo cargado, existe una brecha aunque la hoja sea exacta hoy. Pruebe si se detectan cambios y se investigan excepciones.

No considere que toda hoja es poco confiable. La meta es entender riesgos y controles. Una herramienta documentada y controlada con revisión independiente puede ser adecuada para uso limitado. La conclusión debe reflejar evidencia, materialidad y propósito comercial.

## Analice el cálculo de descuentos

El auditor obtiene la política vigente y selecciona clientes de la importación de facturación. Rastrea condiciones hasta acuerdos de origen, recalcula descuentos y compara resultados con la hoja. Inspecciona quién cambió fórmulas, si se revisaron las actualizaciones y cómo la importación valida totales.

La herramienta no tiene dueño y usa una cuenta personal de automatización. El equipo comprueba si la organización puede revocar acceso, recuperar el archivo e identificar acciones automatizadas. Evalúa si una revisión temporal puede reducir riesgo mientras se planea una solución soportada. El informe debe identificar exposición y evidencia específicas, no etiquetar toda EUC como inaceptable.

## Qué evalúa este objetivo

Busque descubrimiento, impacto comercial, propiedad, control de lógica, protección de datos, continuidad y validación posterior. La respuesta más sólida evalúa cómo una herramienta informal afecta un resultado comercial real y si las salvaguardas compensatorias funcionan.

:::exam-lens Siga la salida de la herramienta al proceso comercial
Elija la respuesta que identifica la herramienta, evalúa su lógica y datos y prueba el control que depende de su resultado. La tecnología no aprobada importa cuando crea riesgo material o elude supervisión requerida.
:::
