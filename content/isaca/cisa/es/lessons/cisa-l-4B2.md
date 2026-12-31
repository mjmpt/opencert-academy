---
id: cisa-l-4B2
exam: cisa
lang: es
title: Evaluar resiliencia entre servicios comerciales
summary: Un portal de clientes permanece disponible durante una falla regional de nube, pero identidad y pagos quedan fuera
  y los usuarios no pueden completar transacciones.
---
:::brief Caso operativo
Un portal de clientes permanece accesible durante una falla regional de nube, pero el proveedor de identidad y el servicio de pagos están fuera. Los usuarios cargan la página, pero no completan transacciones. La gerencia llama resiliente a la arquitectura porque el nivel web tiene varias instancias.
:::

## Defina resiliencia en términos de servicio

La resiliencia es la capacidad de un sistema o servicio para seguir produciendo resultados aceptables durante una interrupción, recuperar capacidad y adaptarse con la experiencia. La organización define términos y metas. Auditoría debe examinar servicio comercial y dependencias, no contar servidores redundantes.

El escenario distingue disponibilidad de componentes y resiliencia. Las páginas cargan, pero clientes no pueden autenticarse ni pagar. Defina disponibilidad desde perspectiva de usuarios y negocio. Identifique transacciones críticas, modos degradados aceptables, límites del servicio y evidencia para confirmar que los clientes pueden realizar tareas esenciales.

Resiliencia incluye preparación, respuesta, recuperación y aprendizaje. Puede abarcar arquitectura, procedimientos, personas, proveedores, comunicaciones, integridad de datos y autoridad. Un diseño puede prevenir algunas fallas, tolerar otras y recuperarse de las que no puede prevenir. Ningún control elimina toda interrupción; la gerencia debe conocer supuestos y exposición residual.

## Mapee modos de falla y dependencias

Construya un mapa desde acción de usuario por identidad, aplicación, red, datos, pagos, monitoreo y proveedores. Identifique dependencias compartidas entre componentes supuestamente separados. Dos instancias en zonas distintas quizá usen el mismo directorio, plano de control, ruta de red, versión o equipo privilegiado. La redundancia solo ayuda si la ruta alterna es independiente de la falla evaluada.

Use escenarios basados en amenazas y peligros reales: falla de equipo, defecto, error de configuración, actividad maliciosa, pérdida de instalación, interrupción de proveedor, falta de capacidad o pérdida de personal clave. Evalúe combinaciones donde una falla también afecta la recuperación. Se busca exponer supuestos, no predecir todo evento.

Para cada escenario, pregunte qué falla, qué se detecta, qué continúa, quién decide y qué evidencia confirma restauración. Considere si monitoreo y usuarios ven degradación. Una métrica de infraestructura saludable puede coexistir con transacciones comerciales fallidas. El monitoreo debe cubrir resultados y dependencias importantes y asignar claramente la investigación.

## Evalúe salvaguardas arquitectónicas y operativas

Revise decisiones que respaldan continuidad: distribución de componentes críticos, capacidad disponible, aislamiento de fallas, conectividad alterna, replicación, control de configuración y procedimientos de recuperación. Evalúe diseño ante escenarios identificados. No suponga que una función tecnológica aporta resiliencia automáticamente; inspeccione configuración, alcance, límites y comportamiento probado.

Las prácticas operativas importan igual que arquitectura. Cambios controlados reducen posibilidad de que un despliegue desactive toda redundancia. Gestión de capacidad previene sobrecarga durante conmutación. Líneas base ayudan a restaurar ajustes conocidos. Procedimientos identifican decisores y comunicaciones. El personal debe operar en modo degradado sin crear registros inseguros o inconsistentes.

La conmutación puede crear riesgo nuevo. La automática puede trasladar tráfico a una réplica dañada; una credencial compartida puede permitir que un atacante afecte ambos entornos. Un proceso manual evita una conmutación insegura, pero tarda demasiado si nadie sabe quién autoriza. Pruebe el camino real de decisión y ejecución; ni automatización ni intervención humana son inherentemente más seguras.

## Evalúe diseño de recuperación e integridad

Determine cómo restaura la organización servicios y datos. Identifique dependencias, secuencia, personal, recursos alternos y validación. No declare recuperado un sistema solo porque se inició un proceso. Confirme transacciones prioritarias e integridad de registros.

Replicación y respaldos atienden fallas distintas. La replicación puede aportar disponibilidad y también copiar un cambio erróneo o malicioso. Un respaldo puede conservar estado anterior, pero su restauración tarda y puede necesitar credenciales o infraestructura separadas. La organización debe conocer diferencias y probar la ruta que corresponda.

Para el portal, evalúe alternativas de identidad y pagos, comportamiento de sesiones y seguridad de reintentos. Un reintento que duplica un pago es una falla comercial aunque la API responda bien. La conciliación y tratamiento idempotente pueden formar parte de evidencia de resiliencia. Verifique afirmaciones con pruebas e incidentes.

## Ejercite supuestos y aprenda de interrupciones

Los ejercicios prueban un objetivo y revelan si personas, procesos, tecnología y proveedores trabajan juntos. Una discusión puede validar funciones y decisiones. Una prueba técnica verifica un componente bajo condiciones específicas. Ninguna demuestra por sí sola recuperación integral. Entienda alcance, exclusiones, controles contra impacto productivo y similitud con interrupciones plausibles.

Examine planes, escenarios, participantes, tiempos, defectos y acciones. Pregunte si se probaron dependencias y resultados comerciales. Confirmar que existe un archivo de respaldo es menos que restaurarlo y validar la aplicación. Una prueba aislada quizá no demuestre coordinación de proveedores ni comunicación con clientes.

Revise informes reales en busca de alertas tardías, soluciones prolongadas, problemas de conciliación y autoridad poco clara. Compare incidentes con análisis de riesgo y mapas. Las lecciones deben actualizar diseño, procedimientos, capacitación, acuerdos de proveedor o prioridades. Verifique responsables y eficacia de acciones posteriores.

## Use medidas con contexto

Los indicadores pueden incluir transacciones exitosas, tiempo de detección y restauración, resultados de pruebas, cobertura de dependencias, hallazgos sin resolver e incidentes repetidos. Defina cálculo y decisión asociada. El tiempo promedio de recuperación puede ocultar un evento extremo o excluir validación comercial. Informe distribuciones y excepciones cuando el promedio oculta riesgo.

| Evidencia | Qué puede demostrar | Qué no demuestra por sí sola |
| --- | --- | --- |
| Inventario redundante | Existe algo de capacidad duplicada | Independencia o continuidad completa |
| Prueba de conmutación exitosa | Funcionó una ruta en esas condiciones | Recuperación ante toda falla o integridad |
| Registro de respaldo completado | El proceso informó finalización | Restauración utilizable y validación comercial |
| Tablero de disponibilidad | Pasaron verificaciones técnicas definidas | Éxito de transacciones de extremo a extremo |
| Revisión de incidente | Respuesta y aprendizaje documentados | Eficacia continua de correcciones |

## Forme una conclusión de aseguramiento

El auditor relaciona objetivos con requisitos, arquitectura, controles, ejercicios e incidentes. Obtenga evidencia de cada capa. Las entrevistas explican diseño, pero se corroboran con configuración, monitoreo, resultados y validación de transacciones. Si un proveedor controla una dependencia, revise su aseguramiento y contingencias y monitoreo propios de la organización.

Para el portal, informe que redundancia web no conserva transacciones cuando fallan identidad y pagos. Determine si el negocio aceptó esa exposición y si hay alternativas probadas. La recomendación puede mejorar mapa de dependencias, validar recuperación integral o habilitar servicio degradado controlado. La acción depende de impacto y viabilidad.

:::exam-lens Pruebe todo el servicio durante una interrupción
Evalúe independencia de dependencias, detección, continuidad, recuperación, integridad, calidad de ejercicios y seguimiento. La evidencia de resiliencia debe mostrar resultados comerciales aceptables, no solo componentes redundantes.
:::
