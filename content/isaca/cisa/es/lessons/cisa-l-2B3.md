---
id: cisa-l-2B3
exam: cisa
lang: es
title: Preparar informes de desempeño y riesgo de TI para decidir
summary: Un banco regional recibe tableros mensuales con disponibilidad, estado de proyectos y conteo de incidentes, pero
  las quejas y demoras de recuperación aumentan mientras las métricas siguen en verde.
---
:::brief Caso operativo
Un banco regional recibe tableros mensuales de tecnología con disponibilidad, estado de proyectos y cantidad de incidentes. Varias medidas siguen en verde mientras aumentan las quejas de clientes y las demoras de recuperación.
:::

## Las medidas deben ayudar a decidir

El monitoreo de desempeño proporciona a los líderes información para determinar si servicios e inversiones tecnológicas respaldan objetivos empresariales. Un indicador clave de desempeño (KPI) mide un resultado o nivel de rendimiento. Un indicador clave de riesgo (KRI) señala cambios en exposición o la posibilidad de que se amenace un objetivo. Las organizaciones pueden definir estos términos de manera distinta, por lo que el auditor debe entender el catálogo de medidas aprobado.

El tablero del banco muestra disponibilidad y cantidad de incidentes, pero aumentan quejas y demoras de recuperación. Quizá las medidas no incluyan servicios que utilizan los clientes, tiempo para restaurar una función específica ni efecto de incidentes repetidos. Un informe puede ser matemáticamente correcto y aun inducir a error si la medida no representa el resultado comercial.

:::brief Servicio en verde con recuperación fallida
La plataforma de pagos cumplió su meta mensual de disponibilidad. Durante un incidente importante, el procesamiento de transacciones tardó seis horas en recuperarse, pero el tablero contó solo el periodo en que el portal estuvo totalmente inaccesible. Aumentaron las quejas mientras el KPI seguía en verde. El auditor debe inspeccionar la definición, cronología del incidente, impacto comercial y respuesta de la dirección.
:::

## Relacione las medidas con los objetivos

Comience por el resultado empresarial. Si el objetivo es procesar pagos con confiabilidad, identifique servicio, impacto en usuarios, expectativas de recuperación y dependencias. La disponibilidad del servidor puede ser pertinente, pero incompleta. Una medida de transacciones exitosas o tiempo para restaurar la función de pagos podría aportar más contexto útil.

Cada medida debe tener definición, responsable, fuente, cálculo, frecuencia, umbral y audiencia prevista. Documente exclusiones y supuestos. Si la métrica es «disponibilidad», defina límites del servicio, punto de medición, exclusiones de mantenimiento y forma de contar fallas parciales. Un número sin definición puede interpretarse de manera distinta en operaciones y entre ejecutivos.

Use un conjunto equilibrado. Las medidas de resultados muestran lo que ocurrió. Los indicadores anticipados pueden señalar presión de capacidad, mantenimiento vencido, vulnerabilidades sin resolver o menor cobertura de pruebas. Los indicadores de riesgo deben tener responsable y ruta de respuesta. Demasiadas medidas generan ruido, pero muy pocas ocultan exposición relevante. Elija medidas útiles para decisiones y no solo para llenar un tablero.

| Componente de la medida | Pregunta de auditoría | Ejemplo |
| --- | --- | --- |
| Objetivo | ¿Qué resultado comercial debe respaldar? | Completar pagos de clientes |
| Definición | ¿Qué se cuenta exactamente? | Transacciones exitosas por intervalo de servicio |
| Fuente | ¿De dónde provienen los datos? | Eventos de aplicación conciliados con liquidaciones |
| Umbral | ¿Cuándo debe actuar alguien? | Incumplimiento inicia revisión del responsable de servicio |
| Responsable | ¿Quién investiga y decide? | Dueño del servicio de pagos |
| Acción | ¿Qué sigue al incumplir el umbral? | Análisis de incidente, corrección e informe a la dirección |

## Pruebe datos de origen y cálculos

Los informes dependen de datos confiables. Rastree la métrica a sus sistemas de origen y verifique integridad, exactitud, oportunidad y transformaciones. Compare una muestra de valores del tablero con registros de origen. Inspeccione filtros, agregación, zonas horarias, ajustes manuales y exclusiones. Determine si el informe incluye solicitudes fallidas, degradación parcial del servicio e incidentes de proveedores.

Para disponibilidad, compare el tablero con registros de incidentes y monitoreo de transacciones sintéticas. Si el tablero solo mide conectividad de red, quizá no detecte errores de aplicación. Si excluye ventanas de mantenimiento, examine quién aprueba exclusiones y si el trabajo no planificado se categoriza correctamente. No se debe cambiar una métrica después de una interrupción para que el desempeño parezca mejor.

Vuelva a calcular periodos seleccionados. Confirme que numerador y denominador coincidan con la definición. Busque eventos duplicados o faltantes. Si un proveedor suministra datos, establezca qué midió y si cubre los límites del servicio de la organización. Un informe de nivel de servicio no es necesariamente una medida del resultado para clientes.

## Distinga tendencias de resultados aislados

Un solo periodo puede ocultar deterioro o mejora. Examine tendencias, estacionalidad, cambios de línea base y consistencia de reportes. Un aumento de incidentes puede seguir a un proceso nuevo de detección y no representar más fallas. Una reducción de vulnerabilidades informadas puede deberse a que el escáner no funcionó. Explique esas posibilidades y corrobórelas con otros registros.

Segmente los resultados cuando el contexto importe. Los promedios empresariales pueden ocultar mal desempeño en una sucursal, producto o grupo de clientes. Un servicio con disponibilidad de 99 por ciento aún puede causar un gran impacto si la parte no disponible afecta una función crítica. Complemente resultados agregados con excepciones importantes y contexto específico del servicio.

## Use umbrales y rutas de escalamiento

Los umbrales deben reflejar tolerancia al riesgo, requisitos del servicio y autoridad decisoria. Defínalos antes de conocer resultados. Un umbral sin una ruta de respuesta es solo un color en pantalla. Identifique quién investiga, quién acepta riesgo, cuándo se informa a líderes y cómo se rastrea una corrección.

Compruebe que los incumplimientos se registren y reciban seguimiento. El equipo debe inspeccionar casos que superaron umbrales, análisis de causa raíz, responsables de acciones, fechas y verificación de cierre. Un incumplimiento recurrente puede indicar un umbral poco realista, un control ineficaz o falta de fondos para un cambio necesario. La respuesta debe documentarse.

Los indicadores de riesgo pueden requerir criterio. Un aumento de sistemas sin soporte, parches retrasados o incidentes de proveedores puede señalar mayor exposición. Determine si la medida tiene un denominador confiable y definición consistente. Un conteo puede aumentar porque mejoró el descubrimiento. Los líderes necesitan contexto antes de decidir si empeoró el riesgo.

## Adapte informes a quienes deciden

El personal de operaciones necesita detalle para resolver problemas y mejorar servicios. Los ejecutivos necesitan tendencias, excepciones importantes, impacto comercial y decisiones requeridas. La junta puede necesitar una visión empresarial de desempeño y riesgo. Los informes no deben ocultar excepciones relevantes bajo promedios ni usar términos técnicos sin explicación.

Presente incertidumbre y limitaciones. Si los datos de servicio están incompletos o un proveedor excluye parte del servicio, indique el hecho. Evite precisión falsa cuando los datos no la respaldan. Si un indicador es indirecto, explique qué puede y qué no puede revelar.

Los órganos de gobernanza deben formular preguntas y actuar sobre informes. Las actas pueden mostrar si líderes revisaron un incumplimiento, asignaron acciones, aceptaron exposición o solicitaron mejor información. Enviar el tablero por correo no demuestra que hubo supervisión.

## Analice el tablero del banco

El auditor obtiene la definición de disponibilidad y rastrea un mes informado hasta datos de monitoreo, registros de incidentes y resultados de liquidación. El equipo descubre que se excluyeron errores de aplicación y que el tiempo de recuperación se midió hasta que respondió el portal, no hasta que se procesaron transacciones. Compara tendencias de quejas y registros de restauración con el KPI.

El hallazgo debe explicar la brecha entre la métrica y el objetivo comercial. El auditor puede recomendar una medida de procesamiento exitoso de pagos y otro indicador de recuperación. La gerencia debe fijar umbrales y asignar un responsable. El seguimiento de auditoría debe verificar que la medida use datos confiables y que la dirección responda a incumplimientos.

## Qué evalúa este objetivo

Busque medidas definidas y vinculadas con objetivos, datos de origen confiables, umbrales útiles, responsables y acciones ante excepciones. Un indicador verde no convence si su definición omite un resultado importante del servicio o los líderes no responden a un riesgo en deterioro.

:::exam-lens Siga el número hasta una decisión
Elija la respuesta que valida definición y datos, comprueba contexto y umbrales y determina si actuó el responsable apropiado. Informar una métrica no equivale a monitorear el desempeño.
:::
