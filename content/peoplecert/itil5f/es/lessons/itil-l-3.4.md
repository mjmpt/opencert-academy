---
id: itil-l-3.4
exam: itil5f
exam_version: "syllabus version 5.0 (February 2026), exam launched 12 February 2026"
objective_ids: [itil-3.4]
lang: es
title: "Actividades de transición"
summary: "Explique el trabajo de transición que traslada las ofertas de forma segura al uso en vivo."
origin: ai-draft
sources:
  - url: https://www.peoplecert.org/browse-certifications/it-governance-and-service-management/ITIL-1/itil-5-foundation-version-50-4154
    title: "ITIL Foundation (Version 5) (PeopleCert)"
    checked: 2026-12-11
    expect: ["The product and service lifecycle", "operation, delivery and support"]
  - url: https://www.peoplecert.org/help-and-support/faq-itil
    title: "ITIL FAQ (PeopleCert)"
    checked: 2026-12-11
    expect: ["What is ITIL Foundation (Version 5) and who is it for?", "value system and guiding principles"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fallo de puesta en marcha del sistema de calendarios de examen de verano
Una red escolar migra su servicio de programación de exámenes a una nueva plataforma durante las vacaciones de verano. Las pruebas funcionales de software aprobaron en mayo, los seminarios web para docentes terminaron en junio y el proveedor estampó «Listo» en julio. La mañana de matriculación de agosto faltan decenas de aulas en los datos migrados, falla la accesibilidad por lector de pantalla para candidatos y el centro de servicio sigue leyendo guiones escritos para el sistema retirado. **Transición** fracasó porque superar pruebas de funciones es solo una parte de trasladar todo un servicio con seguridad al uso en vivo.
:::

## Transición prepara las cuatro dimensiones para el uso en vivo

Las actividades de **Transición** salvan la brecha entre una construcción probada y una operación diaria segura y fiable. Comprobar únicamente si el código funciona deja expuestas en la mañana del lanzamiento a las personas, los datos migrados, los procedimientos de soporte y a los proveedores externos.

| Dimensión de preparación | Evidencia de Transición exigida antes del lanzamiento | Fallo de agosto que habría detectado |
|---|---|---|
| **Información y Tecnología** | Datos de aulas y exámenes conciliados y firmados por secretarías escolares; carga pico de matrícula y accesibilidad asistiva probadas | Aulas faltantes y fallos de comprobación de accesibilidad |
| **Organizaciones y Personas** | Analistas de soporte formados y ensayados en incidentes reales de matrícula; centros informados de contactos de lanzamiento | Agentes del centro de ayuda confundidos leyendo procedimientos obsoletos |
| **Flujos de valor y Procesos** | Guías operativas actualizadas, avisos claros y un **plan de reversión ensayado** con disparador y propietario de decisión | Pánico improvisado y vuelta a hojas antiguas en papel |
| **Socios y Suministradores** | Cobertura confirmada del proveedor en ventana pico, contactos de escalado y tiempos de respuesta | Escalados lentos del proveedor durante la mañana pico de matrícula |

## Las puertas de preparación vencen a la presión del calendario

Una **puerta de preparación** evalúa evidencias objetivas frente a criterios acordados de continuación o detención antes del corte a producción. Las puertas no son burocracia cuando cada criterio corresponde directamente a un fallo operativo real (datos conciliados, umbral de defectos, soporte formado, reversión ensayada y cobertura confirmada de proveedor).

Observe cómo cada prueba de puerta de preparación expone un fallo oculto en la migración escolar antes de que lleguen los alumnos:
1. **Prueba de conciliación de datos**: Los recuentos automáticos de filas no bastan; las secretarías escolares deben conciliar capacidad de aulas, adaptaciones de examen por necesidades especiales y horarios de candidatos contra registros origen y firmar cero aulas faltantes.
2. **Verificación de accesibilidad asistiva y carga pico**: Ejecutar pruebas funcionales en mayo con diez usuarios de prueba no detecta la concurrencia de la mañana de agosto ni trampas de foco en lectores de pantalla. Transición prueba el doble de carga del día de matrícula con herramientas asistivas activas.
3. **Comprobación de guiones y simulacros del centro de servicio**: En lugar de fiarse de los seminarios de junio para docentes, Transición comprueba que los analistas resuelven realmente diez fallos verosímiles de matrícula usando las nuevas guías operativas.
4. **Disparador y autoridad de reversión ensayados**: Defina criterios exactos de repliegue (por ejemplo, fallo de importación de horarios o ruptura crítica de accesibilidad sin resolver tras 45 minutos) y compruebe que el Propietario del servicio puede revertir con limpieza sin corromper reservas activas.

Cuando una fecha fija de calendario choca con evidencias fallidas de preparación, seguir adelante convierte el optimismo en riesgo directo para los consumidores. Corrija la brecha bloqueante, reduzca el alcance inicial (migrando primero un grupo regional de escuelas) o ejecute el plan de contingencia explícitamente bajo el propietario responsable.

## El Soporte de Vida Temprana (ELS) cierra el bucle de aprendizaje

Incluso las transiciones mejor ensayadas encuentran sorpresas en producción: picos reales de tráfico, dudas imprevistas y demoras de traspaso con proveedores se comportan distinto que en laboratorio. El **Soporte de Vida Temprana (ELS / hiperatención)** aporta protección reforzada temporal durante la primera ventana en vivo:

- Dotación extra dedicada de soporte y escalado rápido directo hacia ingenieros de construcción y especialistas del proveedor.
- Revisión diaria de temas de incidentes, anomalías de calidad de datos y resultados de consumidores en los centros escolares.
- Enrutamiento estructurado de hallazgos reales hacia **Diseño**, **Construcción** y **Mejora Continua** antes de que pequeños tropiezos de transición se consoliden en desconfianza permanente.
- Criterios explícitos de salida que definen cuándo la hiperatención vuelve a operación estándar (por ejemplo, cinco días consecutivos de matrícula sin defectos graves de datos ni accesibilidad).

Dimensione el Soporte de Vida Temprana según **riesgo y demanda pico**: una plataforma de exámenes muy exigida durante la matrícula de agosto necesita cobertura intensa en esa semana y operación normal más ligera después.

### Tomar una decisión disciplinada de lanzamiento cuando faltan evidencias

Considere cómo gestiona la red escolar un dilema frecuente dos días antes de abrir la matrícula de agosto: el 98 % de las aulas concilió sin fallos, pero tres tablas de adaptaciones por necesidades especiales siguen mostrando capacidades discordantes y el proveedor externo aún no confirmó teléfonos de escalado en fin de semana. Avanzar a ciegas garantiza el caos el día de apertura. En su lugar, el Propietario del servicio ejecuta una revisión estructurada de continuación o freno:
1. **Separar brechas bloqueantes de detalles estéticos menores**: Capacidades ausentes para alumnos con adaptaciones amenazan directamente el cumplimiento legal y el acceso; una desalineación menor de fuente tipográfica en un informe interno administrativo no.
2. **Imponer remediación acotada o contención de alcance**: Exija a secretarías e ingenieros de migración conciliar las tres tablas y realizar una llamada real de prueba de escalado con el proveedor en 24 horas, o mantenga esos tres centros en el proceso de contingencia mientras migran los centros verificados.
3. **Registrar puntos de vigilancia de ELS**: Todo defecto estético menor aprobado entra en el seguimiento diario de ELS con propietario asignado y fecha objetivo para que nada se olvide al comenzar la semana de matrícula.

Al hacer explícitos los criterios de lanzamiento o pausa, Transición evita que plazos de calendario prevalezcan sobre la seguridad del consumidor y preserva la confianza de las direcciones escolares.

```text
Lista reconstruida de preparación para Transition (planificación de exámenes):
- Control de datos: 100% de las tablas de aulas y candidatos conciliadas y aprobadas por las secretarías escolares
- Carga punta y acceso: prueba de carga a 2x el pico de inscripciones y validación con lector de pantalla
- Control de soporte: nuevos scripts del help desk en producción; ensayados los 10 simulacros de incidentes principales
- Control de rollback: activador de contingencia ensayado y autoridad go/no-go asignada a un Service Owner
- Operación inicial: reunión diaria ELS durante la semana de inscripciones; reducir la frecuencia solo tras 5 días estables
```

### Diferenciar opciones similares del examen en itil-3.4

Los escenarios sobre Transición comprueban si usted confunde la **finalización de pruebas del proveedor** con la **preparación completa para producción del servicio**. Aplique tres comprobaciones para elegir la respuesta más sólida:
- Rechace opciones que den por lista una publicación únicamente porque pasaron pruebas funcionales del software o se impartieron seminarios web a usuarios.
- Prefiera opciones que exijan **evidencias en las cuatro dimensiones** (datos migrados conciliados, personal de soporte formado con guiones nuevos, disparadores ensayados de reversión y cobertura confirmada del proveedor en picos) antes de superar la puerta de preparación.
- Elija respuestas que incluyan **Soporte de Vida Temprana** ajustado al riesgo con criterios definidos de salida y retorno estructurado hacia Diseño y Mejora, en lugar de retirar la atención el día de lanzamiento.

:::predict Anticipe antes de comprobar: un patrocinador de proyecto sostiene que, como la batería QA del proveedor superó el 100 % de casos funcionales, el centro de servicio no necesita guiones actualizados ni ensayos de reversión antes del lanzamiento. ¿Qué dos áreas de preparación faltan?
**Preparación de Personas/Procesos (guiones actualizados de soporte y simulacros ensayados del centro) y control de riesgo en Transición (disparador ensayado de reversión y propietario).** Las pruebas funcionales demuestran el comportamiento del software aislado; nunca demuestran que el equipo de soporte pueda recuperar a usuarios en vivo ni replegar con seguridad si falla el pico de matrícula.
:::

:::warning Antipatrones de Transición que rompen la semana de lanzamiento
- **Equiparar QA de software con preparación del servicio**: migraciones de datos sin probar, guiones obsoletos y picos sin confirmar de proveedor hunden versiones técnicamente funcionales.
- **Permitir que fechas del calendario anulen puertas fallidas**: una fecha límite sin evidencia de preparación convierte la esperanza en caída pública.
- **Formar a usuarios finales olvidando al centro de servicio**: agentes con guiones de ayer pierden la confianza del usuario en la primera hora.
- **Escribir planes de reversión sin ensayar disparadores**: una vuelta atrás sin probar se vuelve improvisación bajo presión máxima.
- **Retirar el foco al entrar en producción**: saltarse el Soporte de Vida Temprana deja fricciones tempranas sin atender hasta que el personal vuelve a hojas paralelas.
:::

:::exam-lens Puntos de control de Transición del objetivo itil-3.4 de ITIL Foundation (Version 5)
- Distinga **pruebas de construcción/funciones** de la **preparación de Transición** en personas, procesos, datos migrados, tecnología y socios.
- Condicione la puesta en producción a **evidencias objetivas de preparación** antes que a presión de calendario, incluido un **plan de reversión ensayado** con disparador y propietario designado.
- Utilice **Soporte de Vida Temprana (ELS)** dimensionado al riesgo y uso pico para estabilizar el servicio vivo y alimentar evidencia operativa real de vuelta a diseño y mejora continua.
:::
