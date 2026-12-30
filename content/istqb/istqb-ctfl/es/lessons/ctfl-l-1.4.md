---
id: ctfl-l-1.4
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.4]
lang: es
title: "Actividades del proceso de prueba, testware, trazabilidad y roles principales"
summary: "Conecta las siete actividades centrales de prueba, adapta el proceso de prueba al contexto del proyecto, organiza los productos de trabajo del testware, mantiene la trazabilidad bidireccional y distingue los roles de gestión de pruebas y de pruebas."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/traceability
    title: "Traceability (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - traceability
      - requirements
  - url: https://csrc.nist.gov/glossary/term/configuration_management
    title: "Configuration Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - configuration management
      - control
  - url: https://docs.python.org/3/library/unittest.html
    title: "unittest: Unit testing framework (Python Documentation)"
    checked: '2026-12-30'
    expect:
      - test fixture
      - test case
      - test suite
      - test runner
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Lanzamiento de suscripciones multirregión en CloudNote
CloudNote está desplegando facturación empresarial escalonada en Norteamérica y la UE. Cuatro equipos contribuyen en paralelo: backend de facturación, interfaz web de administración, identidad SSO y generación de facturas en PDF. A mitad del ciclo de lanzamiento, cambia una regla de exención fiscal en Jira, pero nadie sabe qué suites de prueba automatizadas cubren esa regla, qué fixtures de staging siguen siendo válidos ni si el líder de pruebas o el SDET sénior es responsable de actualizar los criterios de salida e informar el riesgo residual. Un proceso de prueba repetible con testware claro y trazabilidad convierte ese caos en una ejecución de lanzamiento predecible.
:::

## Las siete actividades centrales de prueba

Las pruebas varían notablemente según el dominio y el ciclo de vida, pero la mayoría de los procesos de prueba maduros organizan el trabajo en **siete grupos principales de actividades de prueba**. Aunque los diagramas suelen listarlas de manera secuencial, en equipos de entrega reales se ejecutan de forma **iterativa y en paralelo** (por ejemplo, la monitorización y el control de pruebas operan continuamente desde el inicio hasta el cierre, mientras el análisis y el diseño de próximas historias avanzan junto con la ejecución de las compilaciones actuales).

1. **Planificación de pruebas**: define los objetivos de prueba, selecciona un enfoque adecuado al contexto del proyecto, asigna recursos y calendarios, y establece criterios de entrada y salida dentro de las restricciones del proyecto.
2. **Monitorización y control de pruebas**: la *monitorización* compara continuamente el progreso real con el plan (defectos encontrados, cobertura alcanzada, bloqueos de entorno). El *control* toma medidas correctivas cuando aparecen desviaciones, como repriorizar funciones de riesgo, reasignar testers o escalar un entorno de prueba retrasado.
3. **Análisis de pruebas**: examina la **base de prueba** (requisitos, historias de usuario, especificaciones de API, registros de riesgos) para identificar características comprobables, detectar anomalías o ambigüedades en esa base, definir **condiciones de prueba** ("qué probar") y evaluar la capacidad de prueba. El análisis suele emplear técnicas de prueba estructuradas.
4. **Diseño de pruebas**: desarrolla las condiciones de prueba en casos de prueba de alto nivel y cartas de prueba ("cómo probar"), identifica los **datos de prueba** necesarios, diseña el **entorno de prueba** y la infraestructura o herramientas requeridas, y determina los **elementos de cobertura**.
5. **Implementación de pruebas**: crea o adquiere el **testware** concreto necesario para la ejecución: scripts de prueba detallados (manuales o automatizados), suites de prueba ordenadas en calendarios lógicos de ejecución, datos de prueba preparados, entornos verificados y fixtures o stubs de apoyo.
6. **Ejecución de pruebas**: ejecuta las suites de prueba contra el objeto de prueba (de forma manual o mediante ejecutores automatizados de CI), compara los resultados reales con los esperados, registra resultados, investiga anomalías (por ejemplo, timeouts de red intermitentes frente a defectos reales del producto), informa defectos confirmados y sigue el progreso de la ejecución.
7. **Cierre de pruebas**: ocurre en hitos como la salida de una versión, el cierre de un sprint o la finalización de un proyecto. El equipo archiva el testware reutilizable, transfiere activos aprobados a los equipos de mantenimiento, registra defectos sin resolver como solicitudes de cambio o elementos del backlog, resume lecciones aprendidas para futuras mejoras y publica un **informe de cierre de pruebas**.

### Recorrido interactivo: flujo del proceso de prueba CTFL

Recorra las siete actividades de prueba a continuación para ver cómo se conectan la planificación, la monitorización y el control continuos, las tareas técnicas de ingeniería y el cierre a lo largo de un ciclo de lanzamiento.

```oca-walkthrough
{
  "id": "ctfl-l-1-4-process-flow",
  "mode": "flow",
  "title": "Actividades del proceso de prueba de CTFL v4.0.1",
  "caption": "Flujo iterativo que conecta la planificación, la monitorización y control continuos, el análisis, el diseño, la implementación, la ejecución y el cierre.",
  "trademark": "Esquema ilustrativo alineado con la terminología del programa de estudios ISTQB CTFL v4.0.1. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Planificación", "sub": "Objetivos, alcance, enfoque"},
    {"id": "mon", "label": "2. Monitorización y control", "sub": "Seguir avance, ajustar plan"},
    {"id": "an", "label": "3. Análisis de pruebas", "sub": "Qué probar (condiciones)"},
    {"id": "des", "label": "4. Diseño de pruebas", "sub": "Cómo probar (casos, datos)"},
    {"id": "imp", "label": "5. Implementación", "sub": "Crear suites, fixtures, entornos"},
    {"id": "exe", "label": "6. Ejecución de pruebas", "sub": "Ejecutar, registrar defectos"},
    {"id": "comp", "label": "7. Cierre de pruebas", "sub": "Informar, archivar, mejorar"}
  ],
  "steps": [
    {"label": "Planificar el alcance del lanzamiento", "note": "Definir los objetivos de prueba de CloudNote, prioridades de riesgo, calendario, criterios de entrada y salida, y roles del equipo antes de iniciar la ejecución.", "activeNodes": ["plan"]},
    {"label": "Monitorizar y dirigir de forma continua", "note": "Seguir el progreso de las pruebas respecto al plan durante todo el ciclo de vida y activar acciones de control cuando los riesgos o bloqueos se desvíen.", "activeNodes": ["mon"]},
    {"label": "Analizar la base de prueba", "note": "Revisar historias de usuario de facturación, especificaciones de IVA y esquemas OpenAPI para detectar ambigüedades a tiempo y derivar condiciones de prueba priorizadas.", "activeNodes": ["an", "mon"]},
    {"label": "Diseñar casos y datos", "note": "Convertir condiciones de prueba en casos de prueba, cartas exploratorias, elementos de cobertura, definiciones de datos de prueba y requisitos de entorno.", "activeNodes": ["des", "mon"]},
    {"label": "Implementar testware ejecutable", "note": "Construir scripts automatizados, procedimientos manuales, fixtures, mocks y suites ordenadas listas para ejecutarse con fiabilidad.", "activeNodes": ["imp", "mon"]},
    {"label": "Ejecutar y registrar resultados", "note": "Ejecutar suites programadas en CI y staging, comparar resultados reales frente a esperados, analizar anomalías y abrir informes de defectos reproducibles.", "activeNodes": ["exe", "mon"]},
    {"label": "Cerrar y capturar lecciones", "note": "Publicar el informe de cierre, cerrar o aplazar defectos restantes, archivar suites de regresión reutilizables y trasladar lecciones aprendidas al siguiente ciclo.", "activeNodes": ["comp"]}
  ]
}
```

## Adaptar el proceso de prueba al contexto del proyecto

Las pruebas no se ejecutan en el vacío. La formalidad exacta, la secuenciación y el peso documental de esas siete actividades dependen en gran medida de **factores contextuales**:

- **Partes interesadas**: patrocinadores ejecutivos, propietarios de producto, responsables de cumplimiento y usuarios finales tienen necesidades y tolerancias al riesgo diferentes.
- **Miembros del equipo**: plantilla, habilidades, experiencia en el dominio y herramientas disponibles determinan qué se automatiza y qué se explora manualmente.
- **Dominio de negocio**: la aviónica crítica para la seguridad o los libros mayores bancarios exigen evidencia y trazabilidad más estrictas que un micrositio interno de gestión de eventos.
- **Factores técnicos**: arquitectura del sistema, API de terceros, tipos de software y pipelines CI/CD disponibles configuran los entornos de prueba y la velocidad de ejecución.
- **Restricciones del proyecto**: alcance, presupuesto, calendario y cadencia de lanzamiento determinan qué actividades se solapan o se comprimen.
- **Factores organizativos**: estructura de la empresa, políticas de gobernanza, obligaciones regulatorias y SDLC elegido (secuencial, ágil, DevOps).

En el lanzamiento fiscal europeo de CloudNote, un sprint de Scrum de dos semanas aborda la planificación de pruebas de forma ligera dentro de la planificación del sprint y guarda condiciones de prueba directamente en tickets de Jira, mientras que la auditoría anual SOC 2 activa informes de cierre formales y registros de ejecución archivados.

## Organización de productos de trabajo del testware por actividad

Cada actividad de prueba genera productos de trabajo tangibles llamados colectivamente **testware**. Mantener el testware bajo control de versiones y gestión de la configuración evita que los equipos ejecuten scripts obsoletos contra compilaciones actualizadas.

| Actividad de prueba | Testware representativo producido | Ejemplo de facturación en CloudNote |
|---|---|---|
| **Planificación de pruebas** | Plan de prueba, calendario de pruebas, registro de riesgos, criterios de entrada y salida | Plan de prueba de facturación UE con matriz de riesgo de IVA y umbrales de lanzamiento |
| **Monitorización y control de pruebas** | Informes de progreso de pruebas, directivas, información de riesgos | Gráfico semanal de pruebas SSO bloqueadas y directiva de reasignación |
| **Análisis de pruebas** | Condiciones de prueba priorizadas, informes de defectos sobre la base de prueba | Lista de reglas de exención de IVA y ticket que señala la especificación de redondeo ausente |
| **Diseño de pruebas** | Casos de prueba, cartas de prueba, elementos de cobertura, requisitos de datos y entorno de prueba | Casos límite para 0 EUR, 99,99 EUR y facturas de inversión del sujeto pasivo en la UE |
| **Implementación de pruebas** | Procedimientos de prueba, scripts automatizados, suites de prueba, datos de prueba, calendario de ejecución, elementos de entorno (stubs, drivers, fixtures) | Suites Python `unittest` con webhooks de Stripe simulados y fixtures de clientes precargados |
| **Ejecución de pruebas** | Registros de prueba, informes de defectos | Registros JUnit de CI e informe de bug por línea fiscal duplicada en PDF |
| **Cierre de pruebas** | Informe de cierre de pruebas, acciones de mejora, lecciones aprendidas documentadas, solicitudes de cambio | Resumen de lanzamiento indicando 94 % de cobertura de riesgo y bug aplazado de exportación heredada |

:::exam-lens Análisis frente a diseño frente a implementación de pruebas
Memorice este esquema rápido para las preguntas del examen CTFL:
- **Análisis** = *"qué probar"* (condiciones de prueba derivadas de la base de prueba).
- **Diseño** = *"cómo probar"* (casos de prueba, cartas, elementos de cobertura, definiciones de datos y entorno).
- **Implementación** = *"construir y ensamblar"* (scripts, suites, calendario de ejecución, datos poblados, fixtures y entornos configurados).
:::

## Trazabilidad bidireccional entre base de prueba y testware

Cuando una regla de exención fiscal cambia a mitad del sprint en CloudNote, el equipo necesita visibilidad instantánea sobre qué cambió aguas abajo. La **trazabilidad** establece vínculos explícitos entre elementos de la **base de prueba** (requisitos, historias, riesgos, cláusulas regulatorias) y el **testware** resultante (condiciones de prueba, casos de prueba, scripts automatizados, resultados de ejecución, defectos).

Mantener una **trazabilidad bidireccional y precisa** aporta cinco beneficios prácticos:

- **Verificación de cobertura**: vincular casos de prueba con requisitos confirma que cada regla crítica cuenta con pruebas asociadas.
- **Evaluación del riesgo residual**: vincular resultados de prueba con riesgos identificados revela cuánto riesgo queda sin mitigar antes del lanzamiento.
- **Análisis de impacto de cambios**: cuando un requisito cambia, los vínculos hacia adelante identifican de inmediato cada caso de prueba, fixture y script afectado que requiere actualización.
- **Auditorías y gobernanza de TI**: los auditores externos pueden verificar de manera independiente que los controles obligatorios realmente se probaron y superaron.
- **Informes más claros para las partes interesadas**: los informes de progreso y cierre resultan más fáciles de interpretar cuando muestran el estado de éxito o fallo directamente sobre funciones de negocio o requisitos en lugar de recuentos opacos de scripts.

:::predict Un propietario de producto cambia una política de cancelación de suscripciones dos días antes del congelamiento de código. El equipo pregunta qué pruebas automatizadas existentes deben actualizarse y si algún requisito orientado al cliente perderá cobertura. ¿Qué práctica responde ambas preguntas de inmediato?
La **trazabilidad bidireccional** entre la base de prueba (el requisito de cancelación) y el testware (condiciones de prueba, casos de prueba, scripts automatizados y resultados de prueba). Sin vínculos hacia adelante y hacia atrás, los ingenieros adivinan qué scripts se ven afectados y se arriesgan a publicar aserciones obsoletas.
:::

## Rol de gestión de pruebas frente a rol de pruebas

CTFL v4.0.1 se centra en **dos roles principales** en lugar de imponer un organigrama rígido de puestos corporativos. Las asignaciones reales varían según el contexto, el tamaño del equipo y la combinación de habilidades.

| Rol principal | Enfoque central | Actividades de prueba principales | Quién puede desempeñarlo |
|---|---|---|---|
| **Rol de gestión de pruebas** | Responsabilidad general sobre el proceso de prueba, el equipo y el liderazgo de las pruebas | Planificación de pruebas, monitorización de pruebas, control de pruebas, cierre de pruebas | Gestor de pruebas, líder de equipo, líder de desarrollo, equipo Scrum (compartido en ágil) o líder de pruebas entre equipos |
| **Rol de pruebas** | Responsabilidad general sobre el aspecto técnico (ingeniería) de las pruebas | Análisis de pruebas, diseño de pruebas, implementación de pruebas, ejecución de pruebas | Ingeniero QA, analista de pruebas, SDET, desarrollador de software o analista de negocio |

Es importante destacar que **diferentes personas pueden asumir estos roles en diferentes momentos**, y en equipos pequeños **una misma persona puede desempeñar ambos roles simultáneamente**. En un equipo ágil de CloudNote, desarrolladores y testers colaboran diariamente en el rol de pruebas, comparten la monitorización a nivel de sprint durante las reuniones diarias y cuentan con un gestor de pruebas de capítulo fuera del equipo para coordinar la gobernanza de lanzamiento entre equipos.

:::warning Los títulos de puesto no son compartimentos estancos
Asumir que solo alguien con "Test Manager" en su cargo puede realizar la planificación o el cierre deja sin liderazgo a los equipos ágiles. CTFL define roles por **actividades y responsabilidades**, no por títulos de recursos humanos ni número de personas.
:::

Mantener visibles las siete actividades, versionado el testware, actualizados los vínculos de trazabilidad y asignados explícitamente ambos roles garantiza que los cambios repentinos de requisitos a mitad de sprint nunca descarrilen la aprobación de un lanzamiento.
