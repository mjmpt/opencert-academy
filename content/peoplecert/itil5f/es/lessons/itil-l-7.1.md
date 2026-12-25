---
id: itil-l-7.1
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-7.1]
lang: es
title: "ITIL con DevOps"
summary: "Explicar cómo ITIL y DevOps se complementan mutuamente a lo largo del ciclo de vida de productos y servicios."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["works alongside frameworks such as PRINCE2", "governance, project management, and delivery frameworks"]
  - url: https://www.itil.com/professionals/certifications/ITIL-Foundation-Version-5
    title: "ITIL Foundation (Version 5) (itil.com)"
    checked: 2026-12-11
    expect: ["The guiding principles that inform practical decision-making", "The practices that enable digital product and service delivery"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Bloqueo entre el pipeline de entregas y el comité de cambios
Un equipo de ingeniería de producto digital compila y prueba software varias veces al día mediante pipelines automatizados de CI/CD, pero las entregas permanecen paradas tres semanas esperando la firma mensual de un comité asesor de cambios (CAB) manual. Mientras tanto, operaciones se resiste a desplegar más rápido porque ingeniería lanza versiones sin paneles de monitorización, guías operativas de soporte ni planes probados de reversión. Poner fin al bloqueo exige reconocer que **ITIL y DevOps son complementarios** a lo largo de un mismo ciclo de vida compartido de productos y servicios.
:::

## Complementariedad frente a rivalidad: qué aporta cada enfoque a un único ciclo de vida

Plantear "ITIL frente a DevOps" como bandos enfrentados es un error organizativo clásico. Cada uno resuelve una mitad distinta de la creación integral de valor digital:
- **DevOps sin disciplina ITIL** entrega código con rapidez hacia deuda operativa sin documentar, desalineación con proveedores, umbrales de riesgo poco claros y recuperación inconsistente ante incidentes.
- **ITIL sin retroalimentación DevOps** gobierna lotes de lanzamiento lentos e infrecuentes que aprenden de los consumidores meses tarde y dependen de formularios manuales por encima de pruebas automatizadas.

Combinados dentro de un mismo ciclo de vida, **DevOps aporta velocidad, automatización y retroalimentación rápida**, mientras que **ITIL aporta objetivos de servicio, gobernanza del riesgo y prácticas estructuradas del ciclo de vida**. Juntos eliminan la cola de tres semanas del comité de cambios sin dejar producción expuesta a despliegues sin monitorización ni capacidad de reversión.

### Cómo la habilitación del cambio por niveles de riesgo habilita pipelines rápidos de CI/CD

Los comités manuales mensuales fracasan en los equipos modernos de software porque someten una corrección de estilo de bajo riesgo exactamente a la misma ceremonia de revisión que una migración de esquema de base de datos de pagos. Sustituir colas manuales por **habilitación del cambio por niveles de riesgo** alinea ambos mundos:
- **Cambios estándar preautorizados**: las entregas rutinarias y reversibles que superan pruebas automatizadas unitarias y de integración, análisis de seguridad, revisión entre pares y comprobación de reversión dentro del pipeline de CI/CD se despliegan automáticamente siempre que el servicio siga dentro de su **presupuesto de error** mensual de fiabilidad.
- **Cambios normales evaluados por riesgo**: las modificaciones de esquema de alto impacto, cambios de pasarela de pagos de terceros o cambios normativos activan una revisión enfocada entre pares y de riesgos apoyada en la misma evidencia automatizada del pipeline, sin formularios manuales en Word.
- **Cambios de emergencia**: las correcciones críticas de caídas avanzan con rapidez mediante aprobación de la persona propietaria designada del servicio y documentación obligatoria posterior para que la velocidad nunca borre la auditabilidad.

## Puntos concretos de engranaje entre prácticas de DevOps e ITIL

| Capacidad del ciclo de vida | Aportación de DevOps | Aportación de ITIL | Resultado operativo combinado |
|---|---|---|---|
| **Decisiones de cambio** | Pruebas automatizadas unitarias/integración, revisión de código entre pares, análisis de seguridad y registros inmutables de despliegue | Niveles de riesgo, preautorización de cambios estándar y gobernanza de **habilitación del cambio** | Los cambios de bajo riesgo pasan automáticamente con evidencia verificada del pipeline; los de alto riesgo escalan con limpieza |
| **Fiabilidad y operabilidad** | Infraestructura como código, telemetría, reversión automatizada y propiedad de producto en guardia | **Objetivos de nivel de servicio (SLO)**, presupuestos de error y rendición de cuentas de un propietario designado | Monitorización, guías operativas y reversión entran en la Definición de Terminado antes de liberar |
| **Aprendizaje ante fallos** | Revisiones posincidente sin culpas e iteración rápida de correcciones | **Gestión de incidentes**, **gestión de problemas** y **mejora continua** | Los incidentes repetidos pasan directamente a los backlogs de ingeniería de producto como arreglos permanentes |
| **Medición del valor** | Frecuencia de despliegue, tiempo de entrega de cambios y tiempo medio de restauración | Resultados integrales para el consumidor, puntuaciones de experiencia y coste total del servicio | Velocidad y estabilidad mejoran juntas en lugar de sacrificarse entre sí |

## Sustituir los muros de traspaso por propiedad compartida y evidencia automatizada

Los muros tradicionales de traspaso ("ingeniería lanza código por encima del muro hacia operaciones") causan tanto entregas lentas como sistemas productivos frágiles. La adopción conjunta de DevOps e ITIL derriba ese muro de dos maneras:
1. **La evidencia automatizada sustituye a las firmas en papel**: la habilitación del cambio consume resultados reales de pruebas CI/CD, revisiones entre pares y estado del presupuesto de error directamente desde el pipeline en lugar de obligar a los ingenieros a pegar capturas en formularios manuales.
2. **Rendición de cuentas compartida del servicio**: los equipos de producto incluyen monitorización, alertas, guías operativas y pruebas de reversión en cada sprint, mientras una persona propietaria del servicio sigue los resultados del consumidor, las dependencias de proveedores y la mejora continua en todo el ciclo de vida.

```text
Contrato de publicación coordinado entre DevOps e ITIL:
- Objetivo del servicio: SLO de caja del 99.9% y presupuesto mensual de errores definido por el Service Owner
- Evidencia del pipeline: pruebas automatizadas + análisis de seguridad + revisión por pares + rollback verificado
- Regla de cambios: el nivel estándar se autoriza automáticamente si el pipeline pasa y el presupuesto de errores > 20%
- Ciclo de feedback: los incidentes P1/P2 y los registros de Problem se vinculan automáticamente al backlog del siguiente sprint
```

### Aplicar presupuestos de error y Definición de Terminado en la práctica

Observe cómo el contrato de liberación anterior responde automáticamente ante una caída de fiabilidad en producción. Suponga que tres despliegues rápidos introducen tiempos de espera agotados en el pago que consumen el 85 % del presupuesto mensual de error en diez días (dejando solo el 15 % restante, por debajo del umbral del 20 %). La autoautorización se pausa automáticamente y desplaza la capacidad del sprint desde nuevas funcionalidades hacia correcciones de causa raíz de **gestión de problemas**, mejoras de telemetría y refuerzo de reversión hasta estabilizar la fiabilidad del pago.

Al comprobar si una alianza DevOps + ITIL es saludable, audite mensualmente tres hechos operativos:
1. Porcentaje de entregas estándar del pipeline desplegadas sin demoras de comités manuales manteniendo el SLO del 99,9 %.
2. Presencia de alertas de monitorización, guías de soporte y scripts probados de reversión dentro de la **Definición de Terminado** de cada sprint.
3. Porcentaje de causas raíz de incidentes P1/P2 recurrentes incorporadas directamente en el siguiente sprint backlog de ingeniería de producto.

### Hacer real la rendición de cuentas compartida de construir y operar entre sprints

Derribar el muro de traspaso exige más que rebautizar a un grupo de operaciones como "DevOps". En el equipo de producto digital, cada sprint de funcionalidades reserva capacidad explícita para la preparación operativa y la ingeniería de fiabilidad:
- **Operabilidad dentro de la Definición de Terminado**: una funcionalidad de pago no se da por terminada al fusionarse en la rama principal; en esa misma solicitud de cambio deben integrarse alertas de salud automatizadas, guías de soporte actualizadas y un script verificado de reversión.
- **Revisiones posincidente sin culpas alimentando la gestión de problemas**: cuando un despliegue provoca errores de pago, ingenieros y analistas de soporte celebran una revisión conjunta de 30 minutos dentro de las 48 horas siguientes para aislar causas raíz y añadir pruebas permanentes de regresión al pipeline en lugar de intercambiar culpas en colas separadas.
- **Cuadro unificado de valor**: responsables de producto y líderes de operaciones revisan juntos la frecuencia de despliegue y el tiempo de entrega junto a la tasa de finalización de pagos, la salud del presupuesto de error y el coste total de soporte por transacción. Revisar ambas mitades juntas evita celebrar 20 despliegues semanales mientras se deteriora en silencio la fiabilidad para el cliente.

### Diferenciar opciones similares del examen en itil-7.1

Los escenarios de examen sobre ITIL con DevOps evalúan la complementariedad y la evidencia automatizada de gobernanza:
- Descarte opciones que presenten **DevOps como sustituto de ITIL** o que propongan **aprobación manual del CAB para cada commit rutinario de CI/CD**.
- Prefiera opciones que alimenten **evidencia automatizada de pruebas CI/CD, seguridad y revisión entre pares directamente hacia una habilitación del cambio por niveles de riesgo**, gobernada por **SLO y presupuestos de error**.
- Elija respuestas que destaquen la **propiedad compartida del ciclo de vida**, la operabilidad integrada (monitorización, guías operativas, reversión) y la **gestión de problemas** conectando causas raíz recurrentes directamente con los backlogs de producto.

:::predict Anticipe antes de comprobar: un equipo automatiza el despliegue continuo para lanzar 20 entregas semanales, pero los fallos de pago para clientes se duplican porque el equipo ignoró los presupuestos de error de fiabilidad y omitió paneles de monitorización. ¿Qué mitad de la alianza DevOps + ITIL faltaba?
**La gobernanza de servicio y objetivos de fiabilidad de ITIL (SLO, presupuestos de error, estándares de operabilidad y retroalimentación de gestión de problemas).** La automatización destaca en la mecánica repetible de compilación y despliegue, mientras que la gobernanza de ITIL define los umbrales de resultado y controles de riesgo que los pipelines automatizados deben demostrar antes de liberar.
:::

:::warning Antipatrones frecuentes al combinar ITIL y DevOps
- **Tratar ITIL y DevOps como excluyentes**: ninguno sustituye al otro; ambos fortalecen un mismo ciclo de vida.
- **Forzar despliegues automatizados de bajo riesgo a pasar por comités mensuales manuales**: consuma la evidencia de pruebas del pipeline para la autorización por niveles de riesgo.
- **Medir solo el número de despliegues**: una frecuencia alta de publicación sin métricas de resultado y estabilidad para el consumidor mide movimiento, no valor.
- **Dejar morir los incidentes repetidos en colas de mesa de servicio**: conecte directamente la gestión de problemas con los backlogs de ingeniería de producto.
:::

:::exam-lens Puntos de decisión del objetivo itil-7.1 de ITIL Foundation (Version 5)
- Seleccione siempre la **complementariedad** (ITIL + DevOps trabajando juntos en un único ciclo de vida) frente a la sustitución.
- Reconozca los engranajes concretos: **evidencia de pipelines CI/CD alimentando la habilitación del cambio**, **SLO y presupuestos de error regulando entregas**, y **datos de incidentes y problemas alimentando backlogs de producto**.
- Favorezca la **propiedad compartida** con operabilidad integrada (monitorización, guías operativas, reversión) frente a muros de traspaso entre desarrollo y operaciones.
:::
