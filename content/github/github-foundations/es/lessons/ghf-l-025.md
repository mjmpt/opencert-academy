---
id: ghf-l-025
exam: github-foundations
objective_ids:
- ghf-5.4
lang: es
title: Lea la información del proyecto como evidencia operativa
summary: Cree e interprete gráficos actuales e históricos para hacer seguimiento del progreso del proyecto y localizar cuellos de botella.
origin: ai-draft
sources:
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/viewing-insights-from-your-project/about-insights-for-projects
  title: About insights for Projects (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - You can view and customize charts that are built from your project's data.
  - Insights does not track items you have archived or deleted.
- url: https://docs.github.com/en/issues/planning-and-tracking-with-projects/viewing-insights-from-your-project/configuring-charts
  title: Configuring charts (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - To change the type of chart, select the Layout dropdown
  - To change the type of chart, select the Layout dropdown
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
exam_version: Skills measured as of January 2026
---

:::brief Escenario
Un equipo regional de software no ha cumplido dos objetivos de lanzamiento, y su director pregunta si la causa es el aumento del alcance o la lentitud de las revisiones. El equipo realiza un seguimiento de las incidencias y las solicitudes de incorporación de cambios en un GitHub Project, pero su vista de tablero solo muestra la cola actual. Usted configurará gráficos útiles, explicará qué conclusiones permiten establecer sus datos e identificará qué aspectos aún requieren una conversación con el equipo.
:::

## Lo que necesita saber

### La información del proyecto resume los elementos del proyecto

La información de GitHub Projects permite que quienes ven un proyecto creen gráficos a partir de los elementos que contiene. Un gráfico puede facilitar la comparación de un campo como la persona asignada, el estado, la iteración, la etiqueta o una estimación numérica. El proyecto sigue conteniendo los registros de trabajo subyacentes. Un gráfico es una vista de esos registros, no una fuente de información independiente ni una medición de todas las actividades de la organización de ingeniería.

Empiece con una pregunta. «¿Cuántos elementos abiertos están asignados a cada equipo?» sugiere un gráfico actual agrupado por persona asignada o por campo de equipo, con un filtro para el estado abierto. «¿El trabajo completado avanza al ritmo del trabajo entrante?» requiere una vista histórica a lo largo del tiempo. Elegir un gráfico antes de definir la pregunta suele producir resultados atractivos, pero irrelevantes.

### Los gráficos actuales e históricos responden preguntas diferentes

Los gráficos actuales muestran los datos presentes de los elementos del proyecto. Pueden agrupar elementos actuales por campos y aplicar filtros. Por ejemplo, un gráfico puede mostrar las incidencias por iteración y apilarlas por etiqueta. El gráfico refleja los valores actuales de esos elementos. Si una incidencia se mueve a otra iteración, el gráfico actual cambia en consecuencia. Esto resulta útil para hablar sobre capacidad y asignación, pero no conserva la asignación anterior como una serie temporal.

Los gráficos históricos muestran los cambios en el estado de los elementos a lo largo del tiempo. GitHub documenta estados que incluyen abierto, completado, solicitudes de incorporación de cambios cerradas y no planificado. Un gráfico de avance puede mostrar el trabajo completado y el trabajo restante durante un período. Los gráficos históricos ayudan a responder si aumenta el trabajo completado o si se acumula el trabajo abierto. Una tendencia es evidencia que justifica investigar, no una prueba de por qué se produjo esa tendencia.

### Los campos determinan qué puede mostrar un gráfico

Los campos del proyecto dan forma al análisis. El campo de estado necesita valores coherentes para que el equipo obtenga un gráfico de estado útil. Los campos de iteración permiten visualizar los períodos de trabajo. Las etiquetas pueden agrupar el trabajo por categoría, siempre que el equipo las aplique de manera coherente. Los campos numéricos pueden agregarse mediante operaciones como suma, promedio, mínimo o máximo cuando la configuración del gráfico las admita. Estas operaciones tienen significados distintos. Sumar las estimaciones puede describir el total del trabajo estimado, mientras que un promedio puede ocultar un pequeño número de elementos excepcionalmente grandes.

Los filtros limitan los datos del gráfico. Un filtro de etiqueta podría aislar el trabajo de seguridad; un filtro de persona asignada podría centrarse en una rotación de soporte. Los filtros también limitan las conclusiones. Un gráfico filtrado para una sola iteración no permite sacar conclusiones sobre toda la hoja de ruta. Al compartir un gráfico durante una revisión, registre las condiciones del filtro para que la audiencia comprenda su alcance.

### La visibilidad y los límites de los datos importan

Los gráficos guardados están disponibles para las personas que pueden ver el proyecto. Trate un gráfico como información del proyecto y compruebe su visibilidad antes de compartirlo fuera de la audiencia prevista. La información no hace seguimiento de los elementos archivados ni eliminados. Si un equipo archiva agresivamente el trabajo completado, es posible que el proyecto actual ya no contenga los registros necesarios para analizar el historial o el trabajo completado. Decida cómo debe conservar la evidencia el ciclo de vida del proyecto antes de confiar en los gráficos para obtener métricas a largo plazo.

Los gráficos también heredan la calidad de sus datos de entrada. La falta de estimaciones, las etiquetas incoherentes, los valores de estado obsoletos y los elementos que se mantienen fuera del proyecto pueden distorsionar una conclusión. Un gráfico no puede mostrar trabajo que nunca se agregó al proyecto. Antes de comparar equipos, confirme que usan los mismos campos del proyecto y las mismas convenciones de flujo de trabajo.

### Comparación

| Enfoque del gráfico | Pregunta más adecuada | Limitación principal |
|---|---|---|
| Gráfico actual por persona asignada | ¿Quién es responsable de la cola actual? | No muestra quién era responsable anteriormente |
| Gráfico actual por iteración | ¿Qué trabajo está asignado a cada período? | Depende de que las iteraciones se asignen de manera coherente |
| Gráfico histórico de avance | ¿Cómo cambian con el tiempo los elementos abiertos y completados? | Muestra la tendencia, no su causa |
| Gráfico de etiquetas filtrado | ¿Cuánto trabajo visible tiene una etiqueta determinada? | Omite los elementos que no tienen esa etiqueta |

## Cómo funciona en la práctica

El equipo de lanzamientos quiere hacer una revisión semanal con dos preguntas: cuánto trabajo está asignado a la siguiente iteración y si el trabajo completado avanza al ritmo del trabajo entrante. Primero, confirme que todas las incidencias y solicitudes de incorporación de cambios del lanzamiento estén incluidas en el proyecto. Compruebe que el proyecto use un campo de estado mantenido y que los valores de iteración tengan un límite temporal claro. Pida al equipo que aplique la etiqueta `release-blocker` de manera coherente, ya que un gráfico no puede deducir ese significado del título de una incidencia.

Abra el proyecto y seleccione Insights en los controles del proyecto, en la esquina superior derecha. Seleccione un gráfico existente o cree uno para la cola actual. En la configuración del gráfico, elija un diseño adecuado para la comparación. Configure el eje X como Iteration y agrupe por Status si el equipo necesita distinguir entre el trabajo planificado, activo y completado. Agregue un filtro para la etiqueta del lanzamiento solo si la pregunta se refiere específicamente al trabajo con esa etiqueta. Guarde el gráfico con un título que indique su alcance, como «Elementos del lanzamiento por iteración y estado».

Para la segunda pregunta, configure un gráfico histórico. Configure el eje X como Time y seleccione un diseño de gráfico histórico, como la vista de avance. Revise el período y las categorías de estado que aparecen. El equipo puede comparar cómo cambiaron el trabajo abierto y el completado durante el período del lanzamiento. Si la tendencia cambia después de una modificación de la política de revisión, ese momento puede justificar un análisis más detallado, pero no demuestra que la política haya causado el cambio.

Durante la revisión, el director observa que aumentaron los elementos completados y que también creció la cola de trabajo abierto. El gráfico justifica una pregunta de seguimiento precisa: compare el volumen de trabajo entrante, el tiempo de espera de las revisiones y la capacidad del equipo para el mismo período. Es posible que estas medidas requieran campos adicionales, vistas guardadas o un sistema operativo independiente. No titule el gráfico «Cuello de botella en las revisiones» a menos que mida directamente los retrasos de las revisiones.

Mantenga reproducible la configuración del gráfico. Anote el proyecto, el período, los filtros, el eje, la agrupación y la agregación. Cuando el gráfico cambie tras una actualización del flujo de trabajo del equipo, registre ese cambio. Si un elemento se archiva o elimina, recuerde que la información no hace seguimiento de ese elemento. Conserve los registros del proyecto según las necesidades de informes del equipo en lugar de suponer que un gráfico preserva todos los elementos anteriores.

### Diagnóstico práctico: no convertir una tendencia en una causa

La dirección observa que aumenta el trabajo completado mientras también crece la cola abierta. El gráfico describe cambios de elementos del proyecto en el periodo elegido; no mide directamente el tiempo de espera de revisión ni identifica por qué creció la cola. Comprueba el diseño, periodo, filtros y categorías de estado antes de comparar periodos. Después investiga el trabajo entrante, el retraso de revisión y la capacidad del equipo con medidas que realmente respondan a esas preguntas.

Alinea el título con lo que mide el gráfico. «Elementos por estado a lo largo del tiempo» es más seguro que «Cuello de botella de revisión» si los datos no incluyen la duración de revisión. Guarda el proyecto, filtros, ejes, agrupación y agregación con las notas del análisis para que otra persona pueda reproducirlo. Es posible que los elementos archivados o eliminados no estén representados; explica los límites de los datos del proyecto.

:::predict Evidencia: un gráfico histórico muestra más elementos completados y una cola abierta mayor durante el mismo periodo de release. El proyecto no tiene un campo de tiempo de espera de revisión. ¿Puede concluir la dirección que la revisión de código causó el crecimiento de la cola?
No. El gráfico muestra tendencias de elementos, pero no mide el retraso de revisión ni establece la causa. Comprueba periodo y filtros; después compara trabajo entrante, espera de revisión y capacidad con evidencia adecuada. Titula el gráfico según las medidas que realmente muestra.
:::

:::warning Errores comunes
- **Tratar un gráfico actual como si fuera histórico.** Los gráficos actuales reflejan los campos actuales; use un gráfico histórico para observar cambios a lo largo del tiempo.
- **Interpretar una correlación como causa.** Una tendencia plantea una pregunta que investigar, no ofrece una explicación.
- **Ignorar los filtros al presentar los resultados.** Indique el filtro y el período para que quienes revisan los resultados puedan evaluar su alcance.
- **Comparar equipos incoherentes.** Unifique los valores de los campos, las etiquetas y la inclusión de elementos antes de comparar resultados.
- **Suponer que los elementos archivados siguen apareciendo en la información.** Planifique la conservación y el archivado según la evidencia que necesite el proyecto.
:::

:::exam-lens Enfoque del examen
- Distinga los gráficos actuales de los históricos según la pregunta que responde cada uno.
- Elija campos, filtros y diseños de gráficos que correspondan a la pregunta sobre el proyecto.
- Explique por qué los resultados de los gráficos dependen de que los datos del proyecto sean completos y coherentes.
- Interprete una tendencia como evidencia que justifica investigar, no como prueba de una causa.
:::

## Resumen

- La información de los proyectos visualiza los elementos que ya se agregaron a un proyecto.
- Los gráficos actuales describen los valores presentes de los elementos; los históricos muestran los cambios de estado a lo largo del tiempo.
- Los filtros y la calidad de los campos limitan el alcance y la fiabilidad de un gráfico.
- La información no hace seguimiento de los elementos archivados ni eliminados.
- Un gráfico ayuda a orientar una investigación, pero por sí solo no explica la causa.
