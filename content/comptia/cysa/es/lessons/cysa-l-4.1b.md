---
id: cysa-l-4.1b
exam: cysa
lang: es
title: Métricas de gestión de vulnerabilidades, SLA y participación de responsables
summary: Cómo diseñar SLA de corrección, elegir y calcular métricas, crear paneles que impulsen acciones y colaborar con responsables de activos, proveedores y dirección para mantener las correcciones en marcha.
---

## Escenario

Seis meses después de implantar los nuevos informes del hospital, el CIO pide al responsable de vulnerabilidades definir SLA de corrección, incluirlos en los acuerdos de servicio de TI y presentar un panel en la reunión mensual de operaciones. Los líderes de equipo temen que los SLA sean imposibles y que el panel se use para culparlos. El responsable debe diseñar objetivos y métricas justos, medibles y útiles para mejorar la seguridad.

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
SLA policy v1 (approved by CIO)
  - Clock starts at first detection; stops at verified fix in rescan
  - Emergency 72h, Critical 15d, High 30d, Medium 90d
Monthly dashboard (operations meeting)
  Team        Open crit  SLA attain  MTTR crit  Overdue >90d  Exceptions (expired)
  Servers          4        88%        11 d          2              5 (0)
  Network          1        92%         9 d          0              2 (0)
  Clinical eng.    9        40%        48 d         14             12 (3)
  Web              0       100%         6 d          0              0 (0)
Actions
  - Clinical engineering: vendor meeting on device patch program; renew 3 expired exceptions
    with updated compensating controls or escalate to risk committee
  - Servers: standard change approved for monthly OS patching -> expected MTTR 8 d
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

## Errores habituales

- **Definir SLA sin considerar explotación ni exposición.**
- **Detener los plazos al cerrar tickets** en vez de al verificar la corrección con otro escaneo.
- **Usar demasiadas métricas** que nadie lee.
- **Usar los paneles para culpar a equipos**, lo que fomenta ocultar activos.
- **Mantener excepciones sin vencimiento ni revisión.**

## Enfoque del examen

- Diseñe SLA de corrección según el riesgo.
- Calcule e interprete MTTR, cumplimiento del SLA, antigüedad de pendientes y cobertura.
- Cree paneles e informes que motiven acciones.
- Colabore con responsables, proveedores y dirección, y gestione excepciones.

## Resumen

- Base los SLA en gravedad, explotación, exposición y criticidad del activo.
- Verifique la corrección con un nuevo escaneo antes de detener el plazo.
- Controle pocas métricas ponderadas por riesgo y defina su significado.
- Use paneles para apoyar a los equipos, no para culparlos.
- Gestione excepciones con responsables, controles y fechas de vencimiento.
