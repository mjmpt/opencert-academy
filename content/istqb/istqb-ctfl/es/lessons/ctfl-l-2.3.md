---
id: ctfl-l-2.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.3]
lang: es
title: "Pruebas de mantenimiento: desencadenantes, alcance y análisis de impacto"
summary: "Resume cuándo y por qué se ejecutan pruebas de mantenimiento en sistemas en producción, distingue los desencadenantes de modificación, migración y retirada, y aplica el análisis de impacto para acotar el esfuerzo de regresión con seguridad."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Testing Throughout the Software Development Lifecycle
      - Waterfall, Agile, DevOps
  - url: https://dora.dev/capabilities/version-control/
    title: "Version Control (DORA)"
    checked: '2026-12-30'
    expect:
      - version control
      - configuration
      - traceability
  - url: https://dora.dev/capabilities/deployment-automation/
    title: "Deployment Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - deployment automation
      - automated
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Traslado de base de datos heredada y retirada de sistema en MetroTransit
MetroTransit mantiene operativo su sistema de tarjetas de transporte las 24 horas en 180 estaciones. Durante los próximos seis meses, el equipo afronta tres eventos operativos muy distintos: desplegar un parche de emergencia para un certificado TLS caducado, migrar la base de datos central de pasajeros desde un clúster local antiguo a una base de datos gestionada en la nube y retirar un portal de informes de quioscos de hace diez años cuyos registros históricos deben seguir siendo legibles durante siete años para cumplir normas de auditoría pública. Ninguno es un desarrollo desde cero, pero omitir pruebas de mantenimiento específicas arriesga detener los tornos de la mañana.
:::

## Qué cubren las pruebas de mantenimiento (y por qué difieren)

Una vez que el software entra en producción, el trabajo de ingeniería pasa del desarrollo inicial a **mantener** sistemas activos: corregir defectos (correctivo), adaptarse a nuevos entornos o regulaciones (adaptativo), mejorar rendimiento o mantenibilidad (perfectivo) o retirar de forma segura servicios al final de su vida útil. Las **pruebas de mantenimiento** evalúan tanto:

1. **Los cambios en sí mismos** (comprobar que un parche, actualización, script de migración o procedimiento de retirada funciona con precisión).
2. **Partes sin cambios del sistema** que podrían sufrir efectos secundarios no deseados (pruebas de regresión).

A diferencia de los proyectos nuevos desde cero, las pruebas de mantenimiento suelen operar bajo condiciones más estrictas: documentación heredada incompleta u obsoleta, entornos limitados para igualar el volumen de datos de producción, fuertes requisitos de disponibilidad y clientes que dependen activamente del comportamiento existente. Por tanto, decidir **cuánto** probar exige equilibrar el **riesgo del cambio**, el **tamaño del sistema existente** y el **tamaño del cambio**.

## Los tres desencadenantes de las pruebas de mantenimiento

CTFL v4.0.1 agrupa todos los eventos que inician pruebas de mantenimiento en **tres desencadenantes distintos**: **modificaciones**, **migraciones** y **retiradas**.

### 1. Modificaciones

Las modificaciones incluyen **mejoras planificadas** (actualizaciones de funciones en lanzamientos), **cambios correctivos** (correcciones de bugs planificadas), **cambios de emergencia** (hotfixes urgentes ante interrupciones críticas o vulnerabilidades activas de seguridad) y **cambios en el entorno operativo** (como parches de seguridad del sistema operativo, actualizaciones de librerías o rotaciones de certificados TLS).

Observe cómo el alcance se adapta a la urgencia: una mejora funcional trimestral planificada puede ejecutar ciclos completos de análisis, diseño y regresión, mientras que un hotfix de pagos de emergencia a las 2:00 de la madrugada se centra estrictamente en reproducir y confirmar la corrección más pruebas de humo y regresión de alto riesgo de inmediato, seguidas de validación más amplia después si el tiempo fue limitado.

### 2. Migraciones

Las migraciones trasladan un sistema, base de datos o conjunto de datos **de una plataforma operativa, entorno o versión a otra**, por ejemplo, mover la base de datos de pasajeros de MetroTransit de Oracle local a PostgreSQL en la nube, pasar un cliente de escritorio a Linux o actualizar una flota de tornos de estación a una nueva versión de entorno de ejecución.

Las pruebas de migración comprueban **ambos** entornos y el puente entre ellos:
- **Pruebas operativas del nuevo entorno** (configuración, conectividad, latencia, controles de acceso, conmutación por error).
- **Pruebas del software migrado** en la nueva plataforma (regresión funcional y no funcional).
- **Pruebas de conversión e integridad de datos** (recuentos de filas, sumas de comprobación, codificaciones de caracteres, desfases horarios, reglas de redondeo, integridad de claves foráneas y ensayos de reversión al migrar datos desde almacenes heredados).

### 3. Retirada

Cuando una aplicación o componente alcanza el **final de su vida útil**, darlo de baja requiere pruebas cuidadosas en lugar de simplemente apagar el interruptor de un servidor. Las pruebas de retirada verifican:
- **Migración o archivado de datos**: los registros históricos (como los logs de auditoría de siete años de MetroTransit) se trasladan limpiamente a almacenamiento de archivo y permanecen recuperables y legibles si los reguladores o auditores los solicitan más adelante.
- **Procedimientos de restauración y recuperación**: los equipos prueban realmente extraer registros archivados en lugar de suponer que las copias de seguridad funcionan.
- **Coexistencia y seguridad del corte**: durante ventanas de transición donde conviven el sistema antiguo y el nuevo, las pruebas verifican que no queden tareas en segundo plano huérfanas, webhooks ni flujos de facturación escribiendo al servicio retirado ni integraciones pendientes rotas.

| Desencadenante de mantenimiento | Ejemplo en MetroTransit | Enfoque principal de pruebas | Riesgo clave oculto si se omite |
|---|---|---|---|
| **Modificación** | Parche urgente de certificado TLS / seguridad o actualización planificada de zonas tarifarias | Comportamiento modificado + regresión en flujos conectados | El hotfix rompe reintentos de lectura de tarjeta o autenticación silenciosa de API |
| **Migración** | Trasladar la base de datos de pasajeros de un clúster local a la nube | Operación en la nueva plataforma, integridad de conversión de datos, regresión | Tarifas decimales truncadas, desfases de zona horaria o planes de consulta lentos |
| **Retirada** | Apagar el portal heredado de informes de quioscos | Archivado de datos, recuperación/restauración de auditoría, corte limpio de dependientes | Archivos de cumplimiento ilegibles o tareas de facturación aguas abajo caídas |

:::exam-lens Clasificar desencadenantes de mantenimiento rápidamente
Relacione el desencadenante con el **verbo** del escenario:
- *"Parcheado, actualizado, corregido de emergencia, mejorado o actualizado un SO/librería"* -> **Modificación**.
- *"Movido de la Plataforma A a la Plataforma B o datos convertidos a un nuevo sistema"* -> **Migración**.
- *"Dado de baja, retirado, apagado o archivado una aplicación al final de su vida útil"* -> **Retirada**.
:::

## Análisis de impacto: decidir qué probar con seguridad

Dado que los cambios de mantenimiento tocan sistemas vivos con años de dependencias acumuladas, probar todo desde cero rara vez resulta práctico, pero probar *solo* las líneas modificadas pasa por alto llamadores rotos aguas abajo. El **análisis de impacto** resuelve esto evaluando qué partes del software, datos, pruebas y sistemas conectados podrían verse afectadas por un cambio, *antes* de que el equipo comprometa el alcance y calendario de pruebas.

En la práctica, el análisis de impacto responde cuatro preguntas concretas:

1. **¿Qué componentes, API, bases de datos y sistemas externos dependen del artefacto modificado?** (Los grafos de dependencias, el historial de control de versiones y los vínculos de trazabilidad bidireccional revelan el radio de impacto directo e indirecto.)
2. **¿Qué casos de prueba y datos de prueba existentes siguen siendo válidos, necesitan actualización o deben retirarse?**
3. **¿Qué pruebas nuevas deben escribirse para cubrir el comportamiento modificado o el script de migración?**
4. **¿Qué tamaño debe tener la suite de pruebas de regresión que ejecutemos para mantener el riesgo residual en un nivel aceptable?**

### Cuándo se dificulta el análisis de impacto

Incluso los equipos experimentados encuentran fricción al realizar análisis de impacto en sistemas antiguos. CTFL señala varios obstáculos clásicos:

- **Especificaciones y documentación ausentes, obsoletas o inexactas** (conocimiento informal perdido cuando los autores originales se marcharon).
- **Trazabilidad deficiente o rota** entre requisitos, módulos de código, esquemas de base de datos y casos de prueba.
- **Casos de prueba sin mantenimiento o poco documentados** en los que nadie confía o que nadie comprende.
- **Conocimiento limitado del dominio o soporte insuficiente de herramientas** (sin mapeo de dependencias, sin pruebas de contrato automatizadas, acoplamiento enmarañado).
- **Poca atención a la mantenibilidad durante el diseño original**, haciendo que incluso ediciones diminutas repercutan de manera impredecible en módulos no relacionados.

:::predict MetroTransit retirará el próximo mes su portal heredado de informes de quioscos. Un responsable argumenta: "No se necesitan pruebas porque estamos eliminando software, no añadiendo funciones." ¿Cómo respondería usando los principios de pruebas de mantenimiento de CTFL?
La **retirada es un desencadenante explícito de las pruebas de mantenimiento**. Incluso al apagar una aplicación, el equipo debe probar la precisión del archivado o migración de datos, verificar que los registros archivados puedan restaurarse y leerse durante la ventana de auditoría de siete años, y confirmar que las tareas aguas abajo o integraciones de socios fallen con control o se trasladen limpiamente al servicio sustituto.
:::

:::warning Los hotfixes de emergencia siguen necesitando análisis de impacto
Cuando ocurre una caída crítica, los ingenieros sienten presión por desplegar de inmediato un parche de una sola línea. Incluso una **comprobación de impacto de cinco minutos** (revisando llamadores directos, migraciones de base de datos y ejecutando pruebas críticas de humo y confirmación) reduce notablemente la probabilidad de convertir una interrupción en un fallo en cascada peor.
:::

## Lista de comprobación práctica antes de cualquier cambio de mantenimiento

Antes de que MetroTransit ejecute una ventana de modificación, migración o retirada, el equipo se alinea en una compuerta concisa de preparación:

- **Identificar el desencadenante** (modificación, migración o retirada) y su urgencia (planificado frente a emergencia).
- **Ejecutar análisis de impacto** usando diferencias de control de versiones, vínculos de trazabilidad y mapas de dependencias para acotar tanto las áreas modificadas como los objetivos de regresión.
- **Actualizar el testware** (refrescar datos de prueba obsoletos, ajustar aserciones afectadas, añadir pruebas para nuevas comprobaciones de migración o simulacros de restauración de archivo).
- **Ensayar la reversión y verificar observabilidad** mediante pipelines automatizados de despliegue para que regresiones inesperadas puedan revertirse limpiamente.
- **Documentar el riesgo residual** para las partes interesadas cuando los límites de tiempo obliguen a una ventana de regresión de emergencia más reducida, y programar comprobaciones de seguimiento justo tras la estabilización.

Al tratar las modificaciones, migraciones y retiradas con la misma disciplina estructurada que las nuevas funciones, apoyadas en análisis de impacto y trazabilidad fiable, los equipos protegen la disponibilidad sin paralizar las operaciones.
