---
id: ghf-l-011
exam: github-foundations
exam_version: Skills measured as of January 2026
objective_ids:
- ghf-2.4
lang: es
title: Leer la actividad del repositorio y las señales de visibilidad
summary: Interpretar los datos de actividad del repositorio.
origin: ai-draft
sources:
- url: https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/about-repository-graphs
  title: About repository graphs (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Repository graphs help you view and analyze data for your repository.
- url: https://docs.github.com/en/repositories/viewing-activity-and-data-for-your-repository/viewing-traffic-to-a-repository
  title: Viewing repository traffic (GitHub Docs)
  checked: '2026-12-13'
  expect:
  - Anyone with push access to a repository can view its traffic
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un equipo de plataforma está decidiendo si adoptar un repositorio público de utilidades y si sus responsables están respondiendo a los defectos. Un gerente ve una gran cantidad de estrellas y supone que el proyecto tiene mantenimiento activo. El equipo debe separar las señales de popularidad, tráfico, actividad de contribución y dependencias antes de tomar una decisión de soporte.
:::

## Lo que necesita saber

### Los gráficos del repositorio responden a preguntas diferentes

Los gráficos del repositorio presentan datos sobre el tráfico, los proyectos que dependen de él, los colaboradores, las confirmaciones, las bifurcaciones y la red del repositorio. Estas vistas ayudan a quien lo mantiene a entender quién usa el proyecto y cómo cambia la actividad. Son pruebas que sirven para investigar, no una única puntuación de estado. Un gráfico de confirmaciones puede mostrar contribuciones, mientras que una vista de tráfico puede mostrar visitas o clonaciones. Ninguno demuestra que una versión sea segura ni que un problema recibirá una respuesta oportuna.

La disponibilidad depende de la visibilidad del repositorio y del plan. GitHub documenta Pulse, Contributors, Traffic, Commits, Code frequency y Network como disponibles solo para repositorios públicos en GitHub Free. Los demás gráficos del repositorio están disponibles en todos los repositorios. GitHub Pro, Team y Enterprise Cloud ofrecen todos los gráficos del repositorio para repositorios públicos y privados. Confirme el acceso en la organización real antes de prometer un panel a una parte interesada.

Algunas estadísticas de colaboradores, confirmaciones y frecuencia de código solo están disponibles cuando un repositorio tiene menos de 10 000 confirmaciones. Ese límite importa al interpretar la ausencia de un gráfico. La falta de una vista no es necesariamente una prueba de que no haya actividad. Puede deberse al tamaño del repositorio, la visibilidad, el plan o los permisos.

### Las métricas son señales, no conclusiones

Una estrella es una expresión ligera de interés. No muestra que quien la otorgó haya implementado el software, revisado su código o vaya a ofrecerle soporte. La cantidad de bifurcaciones puede indicar que se copió o se experimentó con el repositorio, pero las bifurcaciones pueden estar desactualizadas. El tráfico y la cantidad de clonaciones ofrecen una ventana limitada a los patrones de acceso; no identifican todos los usos posteriores. El volumen de confirmaciones da cierta información sobre los cambios del repositorio, pero una cifra alta puede incluir actualizaciones generadas o mantenimiento rutinario.

Use varias señales y relaciónelas con la decisión. Para adoptar el proyecto de forma operativa, revise las versiones recientes, los problemas abiertos y cerrados, los patrones de respuesta, los avisos de seguridad y la política de soporte documentada del proyecto. Los gráficos del repositorio pueden orientar la investigación. No sustituyen una revisión de riesgos ni la confirmación directa de quien mantiene el proyecto.

### Insights y los paneles tienen significados distintos

La palabra “insights” puede referirse a los datos del repositorio en general, mientras que GitHub también documenta una experiencia Repository Insights para los repositorios propiedad de una organización. Esa experiencia muestra la actividad de las solicitudes de incorporación de cambios y los resultados de Copilot code review, lo que ayuda a identificar brechas en la cobertura de revisión y oportunidades para mejorar las prácticas de revisión. Sus requisitos previos y de acceso difieren de los de la disponibilidad general de gráficos. Verifique la función específica en vez de suponer que todos los repositorios tienen el mismo panel.

Un panel de métricas puede incluir vistas definidas por la organización. El objetivo del examen menciona los paneles de métricas y las estadísticas de dependencias junto con la visibilidad del repositorio. Considérelos medios para examinar señales sobre el uso, las contribuciones y las dependencias. Una estadística de dependencias puede ayudar al equipo a identificar qué software depende de un componente o qué paquetes utiliza, pero no demuestra que una dependencia esté aprobada, tenga sus parches aplicados o sea segura. Siga el alcance y la definición de datos del panel específico.

### Compare antes de interpretar

| Señal o vista | A qué pregunta puede ayudar a responder | Qué no puede demostrar por sí sola |
|---|---|---|
| Tráfico | ¿Hay personas que visitan o clonan el repositorio? | Quién implementó el código ni por qué |
| Colaboradores y confirmaciones | Quién ha contribuido y cuándo se incorporaron los cambios | La calidad, la profundidad de la revisión ni el soporte futuro |
| Bifurcaciones y red | Cómo se relacionan entre sí las copias del repositorio | Si las copias siguen actualizadas |
| Estrellas | ¿Hay interés visible? | La adopción en producción ni el estado del proyecto |
| Datos de dependencias | Qué paquetes o proyectos están relacionados con el repositorio | Si un componente cumple la política |
| Estadísticas de solicitudes de incorporación de cambios | Dónde puede ser necesario prestar atención a la actividad o cobertura de revisión | Si todos los cambios son correctos |

## Cómo funciona en la práctica

El equipo del gerente evalúa `edge-probe`, una herramienta pública que se utiliza para probar puntos de conexión de red. El gerente presenta las 2 000 estrellas como prueba de fiabilidad. El ingeniero de plataforma abre la pestaña **Insights** del repositorio y primero comprueba qué vistas están disponibles. Revisa el tráfico, los colaboradores, las confirmaciones, las bifurcaciones y el gráfico de red, en vez de tratar una sola cifra como el resultado.

A continuación, definen la decisión: ¿puede el equipo depender de esta herramienta durante una interrupción regional? El ingeniero revisa las confirmaciones recientes para comprobar si el mantenimiento es significativo, consulta las notas de las versiones y los patrones de respuesta a problemas, y comprueba si las vulnerabilidades notificadas tienen una vía de mitigación. El tráfico puede indicar interés actual, pero no demuestra que la versión exacta del equipo tenga soporte. Una red de bifurcaciones puede revelar trabajo relacionado, pero el equipo debe identificar qué copia es la fuente de referencia.

El equipo registra observaciones con fechas y enlaces a las fuentes. Por ejemplo, “el tráfico aumentó después de la versión de abril” es una observación acotada. “El proyecto es fiable porque el tráfico es alto” es una conclusión sin fundamento. Si un gráfico deseado no está disponible, el ingeniero comprueba la visibilidad del repositorio, el plan, los permisos y la condición documentada de disponibilidad de menos de 10 000 confirmaciones antes de informar de un problema del producto.

Para un repositorio propiedad de una organización, el equipo comprueba por separado si la función Repository Insights está habilitada y si se cumplen sus requisitos de acceso. La actividad de las solicitudes de incorporación de cambios y los resultados de Copilot code review pueden ayudar al equipo a encontrar brechas en la cobertura de revisión. No miden la tasa de incidentes en producción. El panel debe vincularse a una mejora específica del proceso, como asignar revisores a rutas de código sin propietario.

### Una nota práctica sobre las pruebas

Una nota de evaluación útil distingue los datos observados, la interpretación y el seguimiento. Registre el intervalo de fechas y la vista utilizada. Evite comparar un período corto de tráfico con un año de historial de confirmaciones como si fueran equivalentes. Si un proyecto tiene poco tráfico, pero una base estable de usuarios internos, las pruebas directas de titularidad pueden ser más relevantes. Si hay muchas estrellas, pero se han detenido las versiones y las respuestas, la popularidad no debe ocultar el riesgo de falta de mantenimiento.

El mismo método se aplica a un repositorio interno. Un panel puede identificar una caída repentina de las contribuciones o un retraso en las revisiones. Pregunte qué cambió, quién es responsable del flujo de trabajo y qué registros pueden confirmar la causa. Las métricas son útiles cuando conducen a una pregunta verificable. Se vuelven engañosas cuando un equipo combina varias señales diferentes en una sola valoración sin explicar sus definiciones.

:::predict El repository recibió el doble de commits este mes, pero la cola de soporte aún contiene los mismos incidentes sin resolver. ¿Puede quien mantiene el proyecto informar de que se duplicó la velocidad de resolución?
No. El recuento de commits describe actividad. Compara el tiempo desde la recepción hasta la resolución verificada de incidentes similares durante periodos equivalentes. Varios commits pueden contribuir a una sola corrección.
:::

:::warning Errores comunes
- **Tratar las estrellas como prueba de adopción o calidad.** Use también pruebas de actividad, soporte, versiones y seguridad.
- **Suponer que todos los repositorios tienen todos los gráficos.** Compruebe la visibilidad, el plan, los permisos y los límites documentados.
- **Interpretar la falta de datos como actividad nula.** Confirme si el gráfico está disponible para ese repositorio.
- **Considerar que todas las páginas Insights son la misma función.** Distinga los gráficos generales de Repository Insights de la organización.
- **Usar métricas sin definir un período o una definición.** Registre el alcance y el intervalo de fechas antes de comparar.
:::

:::exam-lens Enfoque del examen
- Relacione los datos de tráfico, colaboradores, confirmaciones, bifurcaciones y red con las preguntas que pueden responder.
- Reconozca las restricciones de visibilidad del repositorio y del plan para la disponibilidad de los gráficos.
- Explique por qué las estrellas y las métricas de actividad son indicadores, no pruebas de la calidad del proyecto.
- Distinga los gráficos generales del repositorio de Repository Insights de la organización.
:::

## Resumen

- Los gráficos del repositorio ayudan a analizar el tráfico, las contribuciones, las confirmaciones, las bifurcaciones y las dependencias.
- La disponibilidad depende de la visibilidad, el plan y, en ocasiones, el tamaño del repositorio.
- Las métricas de popularidad no prueban el soporte, la seguridad ni la adopción en producción.
- Use varias señales y registre su alcance antes de tomar una decisión.
- Repository Insights ofrece información específica sobre el acceso y la revisión de solicitudes de incorporación de cambios.
