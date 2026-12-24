---
id: pmp-l-prc-8
exam: pmp
exam_version: "Exam Content Outline, July 2026 update"
objective_ids: [pmp-prc-8]
lang: es
title: "Planificar y gestionar el cronograma: construir y fijar línea base"
summary: "Prepare el cronograma según el enfoque elegido, estime tareas y fije la línea base del plan."
origin: ai-draft
sources:
  - url: https://www.pmi.org/certifications/project-management-pmp
    title: "Project Management Professional (PMP) (PMI)"
    checked: 2026-12-11
    expect: ["180 questions", "4 hours", "Business Environment 26%"]
  - url: https://www.pmi.org/certifications/project-management-pmp/new-exam
    title: "PMP exam update and domain weights (PMI)"
    checked: 2026-12-12
    expect: ["Business Environment"]
  - url: https://www.pmi.org/learning/library/schedule-101-basic-best-practices-6701
    title: "Scheduling 101 (PMI)"
    checked: 2026-12-24
    expect: ["critical path"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Escenario del proyecto
Una autoridad portuaria planifica ampliar una terminal combinando obras civiles, compra de grúas y un nuevo sistema operativo. Las obras civiles dependen de ventanas climáticas y tablas de mareas. La fabricación de las grúas está planificada en 30 semanas. El equipo de software trabaja en incrementos ágiles, pero debe integrarse en fechas fijas de puesta en marcha. El gerente del programa debe construir un único cronograma respetando la columna vertebral predictiva, estimar tareas con evidencia, coordinar con operaciones portuarias y el proyecto vecino de dragado, y fijar la línea base para medir desviaciones con honestidad.
:::

## Construcción y línea base del cronograma del proyecto

### La preparación del cronograma sigue al enfoque de desarrollo

**La preparación del cronograma sigue al enfoque de desarrollo**: preparar un cronograma empieza por el enfoque elegido por componente. Las obras civiles reciben una red predictiva respaldada por mareas y clima. Las grúas reciben hitos de compra hacia atrás desde su plazo de fabricación. Los incrementos de software reciben planes de iteración anclados a fechas de integración sin fingir alcance fijo con trimestres de anticipación. La coherencia híbrida vive en las uniones: el software se alinea con la entrega de grúas y disponibilidad de muelle. Un solo artefacto porta los tres ritmos, detallado a corto plazo y en hitos a largo plazo.

Evalúe la preparación comprobando si el ritmo de cada componente coincide con su enfoque y las uniones se alinean con las fechas clave.

### La estimación utiliza referencias, historia y tres puntos

**La estimación utiliza referencias, historia y tres puntos**: las estimaciones combinan duraciones, dependencias, hitos y, cuando aplica, puntos de historia apoyados en datos históricos y referencias. El puerto compara el montaje de grúas con dos terminales similares y aplica tres puntos donde la incertidumbre es amplia. Un paquete con optimista 10, más probable 14 y pesimista 18 semanas se estima en (10 + 4×14 + 18) / 6 = 14 semanas. Las tasas históricas de interrupción por marea ajustan duraciones civiles en vez de dejar el clima como advertencia verbal. Registrar la base permite distinguir error de estimación, retraso de ejecución o cambio de alcance.

Evalúe las estimaciones comprobando si la base, fuente histórica y valores de tres puntos constan por tarea relevante.

### Las dependencias y la coordinación exponen las restricciones reales

**Las dependencias y la coordinación exponen las restricciones reales**: crear el cronograma exige secuenciar por dependencias, incluidas las externas: traspaso del canal por el proyecto de dragado, cierres de atraque de operaciones portuarias y desvíos de servicios públicos municipales. El montaje espera tanto el envío de la grúa como el refuerzo paralelo del muelle. La línea base sitúa ambos predecesores en la semana 36. Un retraso en cualquiera puede mover el inicio del montaje, así que asigne propietario a cada rama y vigile ambas.

Evalúe la red comprobando si las dependencias externas tienen propietarios y fechas confirmadas por ellos.

### Fijar la línea base congela la referencia de medición

**Fijar la línea base congela la referencia de medición**: fijar la línea base registra las fechas aprobadas como referencia de desempeño tras acordar hitos y propiedad de holguras. La línea base portuaria incluye la semana de entrega de grúas, la puerta de disponibilidad de muelle y los eventos de integración de software, versionada y compartida con operaciones y el proyecto vecino. Luego la ejecución opera con un plan de gestión del cronograma que define cadencia de actualización, umbrales de desviación y rutas de cambio.

Evalúe la línea base comprobando si las fechas de hito aprobadas están versionadas, compartidas y bajo control de cambios.

## Mapeo de la ruta crítica e hitos

Construya y fije la línea base del cronograma de ampliación de la terminal en obras civiles, grúas e incrementos de software.

1. Planifique el ritmo de cada componente según enfoque, detallado a corto plazo y en hitos a largo plazo.
2. Estime tareas clave con referencias e historia, aplicando tres puntos donde haya amplia incertidumbre.
3. Secuencie dependencias incluyendo entrega de dragado, cierres de atraque y desvíos con fechas confirmadas.
4. Trace la cadena de grúas para identificar el predecesor determinante y concentrar allí contingencia y atención.
5. Acuerde hitos y propiedad de holguras con partes interesadas, luego fije línea base y versión.
6. Publique el plan de gestión del cronograma: cadencia de actualización, umbrales y ruta de cambio.

```text
extracto de línea base de cronograma
obras civiles de atraque: red predictiva, ventanas de marea, hito semana 40
grúas: fabricación termina semana 30, envío termina semana 36
refuerzo paralelo de muelle: listo semana 36
montaje semanas 36 a 42, luego puesta en marcha hasta semana 44
puerta de puesta en marcha: semana 48, compartida con operaciones portuarias
software: incrementos cada 3 semanas, evento de integración semana 44
ejemplo tres puntos: (10 + 4x14 + 18) / 6 = 14 semanas
versión de línea base 1.0, proyecto vecino de dragado notificado
```

El extracto muestra planificación híbrida en un único artefacto. El detalle ágil de software permanece a corto plazo mientras su integración se fija a la cadena de grúas. El cálculo de tres puntos queda auditable con sus entradas. Notificar al proyecto de dragado en la línea base convierte la coordinación en dependencia gestionada.

| Componente | Ritmo | Ancla clave |
|---|---|---|
| Obras civiles | Red predictiva | Hito de marea semana 40 |
| Grúas | Hitos de compra | Envío y muelle listos semana 36 |
| Software | Incrementos de 3 semanas | Integración semana 44 |

## Trampas de entrega que conviene vigilar

- **Detalle uniforme en todo.** Software lejano sobreplanificado y obras climáticas poco protegidas.
- **Estimaciones sin base.** Desviaciones imposibles de diagnosticar desperdician la conversación de recuperación.
- **Dependencias externas supuestas.** Fechas no confirmadas de vecinos se vuelven sorpresas críticas.
- **Contingencia repartida por igual.** Los predecesores determinantes requieren protección prioritaria.
- **Sin línea base.** El retraso se vuelve opinión al no existir referencia fija.

:::predict La tarea C tiene 6 días de **holgura total** y 2 días de **holgura libre**. Se retrasa 4 días. ¿Se mueve la fecha final del proyecto?
No. Como el retraso de 4 días cabe dentro de la **holgura total** de 6 días de la tarea C, la fecha final del proyecto no cambia, aunque supera los 2 días de **holgura libre** y retrasa 2 días a su sucesora inmediata.
:::

:::warning Vigile también las rutas casi críticas
Una ruta con solo 1 o 2 días de holgura puede volverse la nueva ruta crítica tras un retraso menor de proveedor. Monitoree tanto actividades de holgura cero como casi críticas en cada ciclo de informe.
:::

### Comprobación de dependencias y amortiguadores del cronograma

Antes de publicar una línea base, cuestione duraciones optimistas con datos históricos y estimaciones de tres puntos donde la incertidumbre es alta. Verifique que adelantos, retrasos, hitos externos de proveedores y ventanas regulatorias estén explícitos en el diagrama de red para que la ruta crítica refleje restricciones operativas reales.

### Cierre la decisión de holgura sin mover la fecha equivocada

En la verificación de holgura, el planificador posee el cálculo de red y el propietario de la actividad confirma el fin real. Registre los seis días de holgura total por separado de los dos días de holgura libre antes de aprobar cualquier recuperación. Un retraso de cuatro días consume toda la holgura libre de dos días, retrasando dos días a la sucesora inmediata. El mismo retraso queda dentro de la holgura total de seis días, dejando dos días de holgura total; bajo los supuestos de la red, no mueve el fin del proyecto. El gerente actualiza el pronóstico de la sucesora, recalcula la ruta y notifica a ese propietario sin declarar cuatro días de atraso total.

La evidencia de aceptación es un extracto fechado con fechas base y proyectadas, ambas holguras, desviación de cuatro días y fecha resultante de la sucesora. Esta distinción coincide con el caso de la terminal en la lección 8b, donde los 10 días laborables de holgura relativa del envío y los 10 días de margen a la puerta son medidas diferentes. La actualización semanal conserva la línea base, muestra qué holgura se consumió y asigna recuperación solo si el pronóstico recalculado amenaza la puerta aprobada.

:::exam-lens Lo que evalúa el ECO de julio de 2026
- Preparar ritmos de cronograma por enfoque con uniones alineadas en un único artefacto.
- Estimar desde historia y referencias con valores de tres puntos registrados.
- Confirmar dependencias externas con propietarios y fechas antes de fijar línea base.
- Fijar línea base de hitos bajo control de cambios con un plan de gestión.
:::
