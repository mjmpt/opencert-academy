---
id: cysa-l-4.1b
exam: cysa
exam_version: V4 (CS0-004), launched 2026-06-23
objective_ids:
- cysa-4.1
lang: es
title: Métricas de gestión de vulnerabilidades, SLA y participación de responsables
summary: Cómo diseñar SLA de corrección, elegir y calcular métricas, crear paneles que impulsen acciones y colaborar con responsables de activos,
  proveedores y dirección para mantener las correcciones en marcha.
origin: ai-draft
sources:
- url: https://csrc.nist.gov/pubs/sp/800/40/r4/final
  title: SP 800-40 Rev. 4, Guide to Enterprise Patch Management Planning (NIST)
  checked: 2026-11-24
  expect:
  - patch management
- url: https://csrc.nist.gov/glossary/term/key_performance_indicator
  title: Key performance indicator (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - performance
- url: https://csrc.nist.gov/glossary/term/service_level_agreement
  title: Service level agreement (NIST CSRC glossary)
  checked: 2026-11-24
  expect:
  - service level agreement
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
Seis meses después de implantar los nuevos informes del hospital, el CIO pide al responsable de vulnerabilidades definir SLA de corrección, incluirlos en los acuerdos de servicio de TI y presentar un panel en la reunión mensual de operaciones. Los líderes de equipo temen que los SLA sean imposibles y que el panel se use para culparlos. El responsable debe diseñar objetivos y métricas justos, medibles y útiles para mejorar la seguridad.
:::

## Lo que necesita saber

### Diseño de SLA de corrección

Un SLA establece el plazo máximo para corregir una vulnerabilidad, normalmente por nivel de riesgo. Un SLA basado en riesgo considera:

- **Gravedad**, por ejemplo, intervalos de puntuaciones CVSS base.
- **Explotación:** las vulnerabilidades que se sabe que están explotándose reciben los plazos más breves.
- **Exposición:** los activos expuestos a Internet van antes que los internos.
- **Criticidad del activo:** primero, sistemas con datos sensibles o servicios esenciales.

| Nivel de riesgo | Criterios de ejemplo | Objetivo |
|---|---|---|
| Emergencia | Explotada y expuesta a Internet | 72 horas |
| Crítica | CVSS 9.0 o superior, o explotada en un entorno interno | 15 días |
| Alta | CVSS de 7.0 a 8.9 | 30 días |
| Media | CVSS de 4.0 a 6.9 | 90 días |
| Baja | Menos de 4.0 | Siguiente ciclo de mantenimiento o aceptación |

Acuerde los objetivos con la dirección de TI y ajústelos a la capacidad de mantenimiento. Los SLA poco realistas generan excepciones para todo. Defina cuándo comienza el plazo, en la primera detección, y cuándo termina, cuando un nuevo escaneo verifica la corrección.

### Métricas importantes

- **Tiempo medio de corrección (MTTR):** días desde la detección hasta la corrección verificada, por nivel y equipo.
- **Cumplimiento del SLA:** porcentaje de hallazgos corregidos dentro del plazo.
- **Antigüedad de pendientes:** hallazgos abiertos por intervalo de antigüedad, de 0 a 30, de 31 a 90 y de más de 90 días.
- **Cobertura:** porcentaje de activos inventariados escaneados y proporción con escaneo autenticado.
- **Estado de excepciones:** cantidad activas y vencidas, y cuántas carecen de controles compensatorios.
- **Tendencia del riesgo:** puntuación ponderada a lo largo del tiempo, por ejemplo, cantidad de hallazgos multiplicada por criticidad del activo.
- **Latencia de parches:** días desde la publicación del proveedor hasta el despliegue en plataformas importantes.

### Paneles

Un buen panel muestra pocas métricas coherentes, tendencias y responsables. Use vistas por equipo para que cada responsable vea su trabajo y una vista ejecutiva de tendencias generales. Evite métricas decorativas, como el total de escaneos. Muestre las fuentes y definiciones de datos para generar confianza.

### Participación de las partes interesadas

- **Responsables de activos:** acuerde prioridades, proporcione instrucciones claras y verifique las correcciones rápidamente con nuevos escaneos.
- **Gestión de cambios:** cree cambios estándar previamente aprobados para el mantenimiento rutinario de parches.
- **Proveedores:** controle fechas de corrección prometidas y escale retrasos mediante contratos.
- **Dirección:** presente decisiones necesarias, como presupuesto, tiempo de inactividad o aceptación de riesgos, no solo problemas.
- **Reconocimiento:** destaque los equipos que mejoran.

### Proceso de excepciones

Las excepciones requieren una solicitud con justificación, controles compensatorios, firma del responsable del riesgo, vencimiento y revisión periódica. Informe su cantidad con transparencia. Si aumentan, es una señal de riesgo.

### Referencias y contexto

Los números tienen más sentido en contexto. Compare MTTR y cumplimiento del SLA del mismo equipo en distintos períodos, no de equipos muy diferentes. Un equipo de dispositivos médicos especializados no igualará a otro que instala parches automáticamente en estaciones de trabajo. Al presentar tendencias, explique cambios de alcance: añadir un sitio nuevo a los escaneos aumenta la cantidad de hallazgos sin implicar una pérdida de seguridad. Si la dirección pregunta cómo se compara la organización con otras, consulte informes sectoriales con cuidado y céntrese en sus propias tendencias y riesgos.

### Métricas vinculadas a decisiones de riesgo

Las métricas son más útiles cuando motivan decisiones: aprobar ventanas de mantenimiento, financiar automatización, sustituir sistemas sin soporte o aceptar riesgos concretos con conocimiento. Termine cada revisión del panel con las decisiones necesarias y documéntelas para que la reunión produzca acciones.

## Cómo funciona en la práctica

```text
Política de SLA v1 (aprobada por CIO)
  - El reloj comienza con la primera detección y se detiene con la corrección verificada en un nuevo análisis
  - Emergencia 72h, crítico 15d, alto 30d, medio 90d
Panel mensual (reunión de operaciones)
  Equipo        Críticos abiertos  Cumplimiento de SLA  MTTR crítico  Vencidos >90d  Excepciones (vencidas)
  Servidores          4        88%        11 d          2              5 (0)
  Red                  1        92%         9 d          0              2 (0)
  Ingeniería clínica  9        40%        48 d         14             12 (3)
  Web                 0       100%         6 d          0              0 (0)
Acciones
  - Ingeniería clínica: reunión con el proveedor sobre el programa de parches de dispositivos; renovar 3 excepciones vencidas
    con controles compensatorios actualizados o escalar al comité de riesgos
  - Servidores: cambio estándar aprobado para parches mensuales del sistema operativo -> MTTR previsto 8 d
```

Calcular MTTR de un equipo es sencillo cuando se exportan los datos:

```text
MTTR (critical, Servers) = sum(fix_date - detect_date) / number_fixed
                         = (10 + 12 + 9 + 13) / 4 = 11 days
```

### Evitar incentivos contraproducentes

Si solo se evalúa a los equipos por cantidades, pueden corregir primero elementos fáciles y de bajo riesgo. Pondere las métricas por riesgo y controle por separado hallazgos críticos y explotados. Si los incumplimientos del SLA se usan para culpar, los equipos podrían ocultar activos. Reconozca la cobertura y la transparencia.

### Mejora continua

Revise los SLA cada año. A medida que mejore la automatización, como aplicar parches automáticamente a estaciones, se pueden acortar los plazos. Comparta resultados antes y después con la dirección para justificar inversiones en herramientas y personal.

### Comunicación de cambios en métricas

Si cambia la definición de una métrica, el objetivo de SLA o el alcance del escaneo, anúncielo antes del próximo informe y muestre los números anteriores y nuevos uno junto al otro durante un período. Los cambios inexplicados en el panel reducen rápidamente la confianza; una nota breve ayuda a interpretar los números de la misma manera. Mantenga un registro de cambios del panel, con fecha y motivo.

Invite cada trimestre a los líderes de equipo a sugerir mejoras para el panel. Las métricas que los responsables ayudan a diseñar generan más confianza y se usan más.

Registre sus propuestas y la decisión tomada.

Publique los cambios acordados en el siguiente panel mensual para que todos puedan verlos.

### Ejemplo trabajado: interpretar una métrica antes de cambiar un SLA

Un panel mensual informa 40 hallazgos abiertos de ingeniería clínica, frente a 25. Al mismo tiempo, la cobertura de análisis autenticado aumentó del 62 por ciento al 91 por ciento porque se corrigieron credenciales para varios segmentos de dispositivos. El gerente debe mostrar ese cambio de alcance junto al recuento. El total nuevo representa trabajo importante, pero compararlo con el mes anterior como si se hubieran medido los mismos activos induciría a error.

El equipo separa luego los hallazgos por nivel de riesgo, antigüedad, importancia del servicio y estado de excepción. Tres hallazgos críticos afectan dispositivos con un proceso de mantenimiento controlado por el proveedor. El responsable del activo confirma la siguiente ventana de servicio aprobada y aporta la referencia de soporte del proveedor. El responsable de vulnerabilidades registra un plan de acción fechado, identifica a quien lo ejecutará y revisa si siguen vigentes los controles de aislamiento y supervisión existentes. Cada excepción tiene aprobador y fecha de vencimiento. El panel puede mostrar que los elementos siguen abiertos y explicar la restricción administrada.

Antes de proponer un SLA más estricto, el gerente revisa la definición del reloj y los tiempos recientes de corrección verificada del equipo. El reloj comienza con la detección y termina después de confirmar la corrección, no cuando se marca completo el ticket. Las medias se muestran junto con el recuento y los intervalos de antigüedad porque unos pocos casos pueden hacer que una media parezca mejor o peor que la cola real. El cumplimiento de SLA se presenta junto con la cobertura de análisis para que los equipos no parezcan exitosos por dejar activos sin revisar.

En la reunión de operaciones, el gerente solicita una decisión de coordinación con el proveedor y una ventana de mantenimiento recurrente. El siguiente informe mostrará si la ventana redujo el riesgo vencido y si la cobertura se mantuvo alta. Si cambian las definiciones o el alcance, el panel anota la fecha y el motivo y presenta un período con resultados comparables de antes y después.

:::predict Un panel muestra que aumentaron los hallazgos abiertos del equipo de ingeniería clínica después de que un análisis autenticado llegara a dispositivos no vistos antes, mientras el tiempo medio de corrección se mantuvo estable; ¿qué debe explicar el gerente?
Separa el cambio de cobertura del rendimiento de corrección, muestra el alcance anterior y el ampliado e informa del riesgo verificado según la antigüedad y la criticidad del activo. El recuento mayor puede reflejar mejor visibilidad en lugar de una respuesta peor, pero los hallazgos recién descubiertos aún necesitan responsables y prioridades. Mantenga constantes las definiciones y las ventanas de medición, divulgue cómo se cuentan las excepciones y no compare equipos distintos sin contexto. Use la revisión para identificar una decisión, como una ventana de mantenimiento del proveedor o más recursos de análisis. Las métricas deben aclarar el riesgo y los pasos siguientes, no premiar una cobertura incompleta.
:::

:::warning Errores habituales
- **Definir SLA sin considerar explotación ni exposición.**
- **Detener los plazos al cerrar tickets** en vez de al verificar la corrección con otro escaneo.
- **Usar demasiadas métricas** que nadie lee.
- **Usar los paneles para culpar a equipos**, lo que fomenta ocultar activos.
- **Mantener excepciones sin vencimiento ni revisión.**
:::

:::exam-lens Enfoque del examen
- Diseñe SLA de corrección según el riesgo.
- Calcule e interprete MTTR, cumplimiento del SLA, antigüedad de pendientes y cobertura.
- Cree paneles e informes que motiven acciones.
- Colabore con responsables, proveedores y dirección, y gestione excepciones.
:::

## Resumen

- Base los SLA en gravedad, explotación, exposición y criticidad del activo.
- Verifique la corrección con un nuevo escaneo antes de detener el plazo.
- Controle pocas métricas ponderadas por riesgo y defina su significado.
- Use paneles para apoyar a los equipos, no para culparlos.
- Gestione excepciones con responsables, controles y fechas de vencimiento.
