---
id: ctfl-l-5.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.3]
lang: es
title: "Monitoreo, control y finalización de pruebas, métricas e informes"
summary: "Conectar los datos de monitoreo de pruebas con directivas de control, recordar las siete categorías de métricas de prueba, comparar los informes de progreso de prueba con los informes de finalización de prueba y elegir canales eficaces de comunicación de estado por audiencia."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://docs.gitlab.com/ci/testing/unit_test_reports/
    title: "Unit test reports (GitLab Docs)"
    checked: '2026-12-30'
    expect: ["unit test", "junit", "pipeline", "report"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Desviación de señales a mitad de sprint en un equipo SaaS de nómina
A mitad de un sprint de dos semanas, un equipo de plataforma de nómina observa que su gráfico de ejecución de pruebas automatizadas sube de forma constante del 40% al 75%. La dirección asume que la entrega va cómodamente adelantada al cronograma. Mientras tanto, el tablero de CI muestra 14 nuevos defectos de cálculo fiscal de severidad alta esperando triaje, dos entornos de prueba bloqueantes fallaron durante la noche y ninguno de los scripts de alto riesgo de impuestos estatales se ha ejecutado aún porque los evaluadores priorizaron comprobaciones rápidas del camino feliz. El porcentaje bruto de ejecución parecía tranquilizador, pero una mala selección de métricas y un informe débil ocultaron el riesgo real de lanzamiento hasta el final del sprint.
:::

## Cerrar el ciclo: monitoreo, control y finalización

Tres actividades de gestión vinculadas mantienen las pruebas alineadas con los objetivos del proyecto a lo largo del ciclo de vida:

- El **monitoreo de pruebas** recopila continuamente datos objetivos sobre el progreso de las pruebas, la calidad del producto, los riesgos, los defectos y el uso de recursos. Su propósito es medir cómo se comparan las pruebas reales con el plan de prueba y verificar si se están cumpliendo los criterios de salida (como metas de cobertura de riesgos, cobertura de requisitos o criterios de aceptación).
- El **control de pruebas** actúa sobre los datos de monitoreo emitiendo **directivas de control**: orientación específica o ajustes correctivos que redirigen las pruebas hacia resultados eficaces y eficientes. Entre los ejemplos de directivas de control se incluyen repriorizar pruebas cuando un riesgo identificado se convierte en un problema activo, reevaluar si un elemento de prueba aún cumple los criterios de entrada tras retrabajo repetido, ajustar el cronograma de pruebas porque un entorno llegó tarde, sumar evaluadores especialistas para desbloquear un cuello de botella o pedir a la dirección que revise los criterios de salida si el alcance cambió realmente.
- La **finalización de pruebas** ocurre al cierre de un hito, iteración, nivel de prueba o proyecto. Recopila y archiva el testware, confirma que los defectos hayan sido atendidos o pospuestos adecuadamente, captura lecciones aprendidas para futuras entregas, evalúa las pruebas frente al plan original y genera el informe resumen final.

Sin monitoreo, el control se convierte en adivinación. Sin control, el monitoreo degenera en producir gráficos sobre los que nadie actúa.

## Métricas utilizadas en pruebas

Para monitorear con objetividad, los equipos recopilan **métricas de prueba** cuantitativas en lugar de depender puramente de corazonadas (FL-5.3.1, K1). CTFL v4.0 destaca siete familias principales de métricas, cada una orientada a una pregunta de gestión distinta:

| Categoría de métricas | Pregunta principal que responde | Ejemplos típicos |
|---|---|---|
| **Métricas de progreso del proyecto** | ¿Avanza el trabajo general del proyecto según el plan? | Tasa de finalización de tareas, uso de recursos, esfuerzo consumido frente al presupuesto planificado |
| **Métricas de progreso de pruebas** | ¿Qué tan avanzadas están las actividades de prueba planificadas? | Porcentaje de casos de prueba ejecutados, recuentos de aprobados/fallidos/bloqueados, porcentaje de pruebas planificadas automatizadas |
| **Métricas de calidad del producto** | ¿Qué tan bien cumple el software los objetivos de calidad? | Disponibilidad, tiempo medio de respuesta, índices de fiabilidad, tiempo medio entre fallos |
| **Métricas de defectos** | ¿Cuál es el volumen, la tendencia y la eficacia de detección de defectos? | Número de defectos encontrados frente a corregidos, densidad de defectos (defectos por KLOC o punto de historia), porcentaje de detección de defectos (DDP), defectos abiertos por severidad |
| **Métricas de riesgo** | ¿Cuánto riesgo de producto permanece sin atender? | Nivel de riesgo residual, número de áreas de alto riesgo aún sin probar, porcentaje de riesgos críticos mitigados |
| **Métricas de cobertura** | ¿Con qué exhaustividad hemos ejercitado la base de prueba o el código? | Cobertura de requisitos, cobertura de historias de usuario o criterios de aceptación, cobertura de sentencias, cobertura de ramas |
| **Métricas de costos** | ¿Estamos invirtiendo económicamente el presupuesto de pruebas? | Costo total de pruebas, costo por defecto detectado, costo organizacional de la calidad (prevención, evaluación, fallos internos/externos) |

Una trampa frecuente aparece justo en el escenario SaaS de nómina anterior: depender de una **única métrica de vanidad**. Ejecutar el 75% de los casos de prueba casi no dice nada a las partes interesadas si ese 75% cubre pantallas de bajo riesgo mientras cero pruebas de cálculo de impuestos estatales se han ejecutado. Combinar métricas de progreso de pruebas con **métricas de riesgo**, **métricas de defectos** y **métricas de cobertura** brinda una imagen equilibrada. De modo similar, contar "errores encontrados" en bruto sin considerar la severidad ni el **porcentaje de detección de defectos** (la proporción de defectos totales detectados antes del lanzamiento frente a los encontrados por los clientes) premia registrar erratas triviales mientras oculta interrupciones escapadas a producción.

:::predict Un equipo presume que las pruebas unitarias automatizadas de CI alcanzaron un 92% de cobertura de sentencias de código, pero los clientes siguen reportando deducciones de nómina defectuosas cada mes. ¿Qué dos perspectivas de métricas faltantes explican mejor este punto ciego?
Primero, la **cobertura de requisitos y de riesgos** puede estar incompleta si las reglas fiscales o sus casos borde nunca se escribieron en las especificaciones ni en las pruebas. Segundo, las **métricas de defectos**, como el porcentaje de detección de defectos (DDP) y los defectos escapados a producción, muestran si las pruebas realmente detectan fallos relevantes en lugar de limitarse a ejecutar líneas de código con aserciones débiles.
:::

## Informes de progreso de prueba frente a informes de finalización de prueba

La generación de informes convierte métricas en bruto en narrativas estructuradas adaptadas a decisiones humanas (FL-5.3.2, K2). CTFL v4.0 distingue dos tipos principales de informes (reflejados en ISO/IEC/IEEE 29119-3, donde los informes de progreso se denominan *informes de estado de prueba*).

| Atributo | Informe de progreso de prueba | Informe de finalización de prueba |
|---|---|---|
| **Cuándo se produce** | Periódicamente durante el monitoreo y control activos de pruebas (diario, por sprint o semanal) | Una vez, durante la finalización de pruebas cuando concluye un proyecto, entrega, nivel de prueba o ciclo de pruebas (idealmente tras cumplir criterios de salida) |
| **Propósito principal** | Apoyar el **control de pruebas** en curso: señalar desviaciones temprano para que los equipos ajusten cronogramas, personal, alcance o planes | Resumir un esfuerzo de pruebas completado, evaluar la calidad frente a los objetivos y criterios de salida originales e informar ciclos futuros |
| **Fuentes de datos** | Herramientas actuales de seguimiento, tableros de CI, gestores de defectos, registros diarios de entorno | Informes de progreso consolidados, backlog final de defectos, instantáneas de cobertura, notas de retrospectiva |
| **Contenido principal** | Periodo informado; progreso frente al plan y desviaciones notables; impedimentos activos y soluciones temporales; métricas de prueba actuales; riesgos nuevos o modificados; pruebas planificadas para el próximo periodo | Resumen ejecutivo de pruebas; evaluación de calidad y pruebas frente al plan original (objetivos y criterios de salida); desviaciones de cronograma, duración y esfuerzo planificados; impedimentos y soluciones temporales; métricas consolidadas; riesgos no mitigados y defectos sin corregir; **lecciones aprendidas** |
| **Formalidad y cadencia típicas** | Frecuente, a menudo ligero o informal dentro del mismo equipo ágil (o resumen conciso para gerencia) | Plantilla formalizada, producida una vez por hito, archivada para auditoría y estimación histórica |

Ambos informes comparten varios bloques básicos (métricas, impedimentos/soluciones temporales, desviaciones), razón por la cual las preguntas de examen suelen evaluar los **diferenciadores únicos**. Solo el **informe de progreso de prueba** incluye una sección prospectiva que describe las pruebas planificadas para el *próximo periodo de informe* a fin de orientar directivas de control inmediatas. A la inversa, solo el **informe de finalización de prueba** evalúa el logro final de los criterios de salida en todo el ciclo, enumera riesgos no mitigados y defectos no corregidos arrastrados fuera del ciclo y captura **lecciones aprendidas** para mejorar futuras estimaciones y procesos de prueba.

## Adaptación de la comunicación de estado a la audiencia

Incluso un informe exacto fracasa si llega en el formato incorrecto, con la frecuencia equivocada o ahogado en jerga que el lector ignora (FL-5.3.3, K2). Los equipos comunican el estado de las pruebas mediante cinco canales principales:

1. **Comunicación verbal:** reuniones diarias, trabajo en pareja junto al escritorio, charlas rápidas y revisiones de sprint. Rápida, interactiva y útil para aclarar matices, aunque fácil de olvidar si no se registran después las decisiones clave.
2. **Tableros (dashboards):** vistas en vivo de pipelines de CI/CD, widgets de informes de pruebas unitarias JUnit, tableros Kanban y gráficos burndown del sprint. Excelentes para la transparencia continua y la detección de regresiones repentinas, siempre que todos comprendan qué significan verde y rojo.
3. **Canales electrónicos:** hilos de chat, mensajes instantáneos y resúmenes por correo electrónico. Eficaces para actualizaciones asincrónicas entre turnos o escalamientos rápidos de bloqueos, aunque ruidosos si no se curan.
4. **Documentación en línea:** wikis compartidas, resúmenes de prueba versionados y páginas de preparación para lanzamiento. Buena fuente única de verdad que vincula defectos, decisiones de riesgo y evidencia de prueba.
5. **Informes formales de prueba:** documentos estructurados de progreso y finalización alineados con ISO/IEC/IEEE 29119-3 o plantillas de industrias reguladas (salud, finanzas, automotriz).

La elección del canal y del nivel de detalle depende de las **necesidades de la audiencia**, la estrategia de prueba organizacional, las obligaciones regulatorias y la estructura del equipo:

- **Compañeros de equipo (desarrolladores y evaluadores)** se benefician de tableros de CI en tiempo real, actualizaciones verbales breves y enlaces directos a registros de pruebas fallidas para corregir causas raíz en minutos.
- **Propietarios de producto y partes interesadas del negocio** se enfocan en la preparación de funcionalidades, defectos abiertos visibles para el usuario, riesgo de producto restante y si se aprobaron los criterios de aceptación, más que en trazas de pila o recuentos de pruebas unitarias.
- **Ejecutivos y comités de gobernanza de entregas** necesitan vistas concisas de tendencia: estado de aprobación o rechazo respecto de los criterios de salida, desviación de costo y cronograma, riesgos críticos no mitigados y evidencia de cumplimiento regulatorio.
- **Equipos distribuidos o en múltiples zonas horarias** dependen más de resúmenes electrónicos escritos, documentación estructurada en línea e informes formales que los equipos ubicados en un mismo lugar, porque las actualizaciones informales en pasillo no llegan a compañeros que duermen en otra zona horaria.

:::warning Mantenga las métricas como diagnóstico, nunca como castigo
Cuando los equipos vinculan bonificaciones o evaluaciones de desempeño directamente a recuentos de defectos o velocidad de ejecución de pruebas, el comportamiento se distorsiona al instante: los desarrolladores dejan de registrar defectos abiertamente y los evaluadores dividen flujos simples en suites infladas para aumentar los recuentos de aprobados. Enmarque cada métrica informada como evidencia de apoyo a las decisiones para reducir riesgos y mejorar el sistema de entrega.
:::

## Reescritura de la actualización del sprint de nómina

Aplicado al equipo SaaS de nómina, un informe honesto de progreso a mitad de sprint reemplaza el engañoso titular "75% ejecutado" por información procesable:

- **Estado frente al plan:** la ejecución general está en 75% por recuento de pruebas, pero **retrasada en el alcance de alto riesgo** porque los scripts de impuestos estatales (0% ejecutados) esperan detrás de dos entornos bloqueados.
- **Métricas clave:** 14 nuevos defectos fiscales de severidad alta abiertos; tiempo promedio de corrección de defectos de 36 horas; cobertura de requisitos para cálculos fiscales principales del 22%.
- **Impedimentos y soluciones temporales:** los trabajos de sincronización de la base de datos de preproducción fallaron durante la noche; DevOps restaurará una instantánea a las 13:00 mientras los evaluadores ejecutan localmente comprobaciones de cálculo sin estado.
- **Riesgos nuevos o modificados:** el retraso en las pruebas fiscales estatales eleva el riesgo de calcular mal las retenciones trimestrales; la mitigación exige recuperar de inmediato el entorno y repriorizar pruebas.
- **Planificado para el próximo periodo / directiva de control:** congelar comprobaciones de interfaz de bajo riesgo, reasignar dos evaluadores a la verificación de impuestos estatales en cuanto se recupere preproducción y reevaluar la preparación para el lanzamiento 48 horas antes del cambio.

Esa actualización de media página brinda a la dirección la evidencia exacta para aprobar una directiva de control en lugar de llegar a ciegas al día de lanzamiento.

:::exam-lens Distinciones clave a vigilar en la Sección 5.3
Las preguntas de CTFL v4.0 suelen emparejar el **monitoreo de pruebas** (recopilar información) con el **control de pruebas** (emitir directivas correctivas). Si una opción describe cambiar el orden de pruebas, agregar recursos o revisar criterios de salida, se trata de **control de pruebas**, no de monitoreo. Al comparar informes, busque las **pruebas planificadas para el próximo periodo** (informe de progreso) frente a las **lecciones aprendidas y la evaluación contra criterios de salida** (informe de finalización). Y en preguntas de comunicación (FL-5.3.3), favorezca respuestas que adapten canal, formalidad y granularidad de métricas a la **audiencia y a la distribución geográfica**.
:::
