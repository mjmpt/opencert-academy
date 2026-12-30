---
id: ctfl-l-3.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.2]
lang: es
title: "Retroalimentación y proceso de revisión: actividades, roles, tipos de revisión y factores de éxito"
summary: "Aplica prácticas tempranas de retroalimentación de las partes interesadas, recorre las cinco actividades genéricas del proceso de revisión, distingue los seis roles principales de revisión, compara cuatro tipos de revisión por formalidad y propósito, y reconoce qué hace que las revisiones tengan éxito."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/about-pull-request-reviews
    title: "About pull request reviews (GitHub Docs)"
    checked: '2026-12-30'
    expect:
      - pull request
      - review
      - approve
      - request changes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un rediseño de alertas clínicas construido sin enfermeras en la sala
Un equipo de software hospitalario construye una pantalla de alertas de dosificación de medicamentos durante tres sprints usando un documento de especificación antiguo. El día de la demostración, las enfermeras señalan que los avisos críticos rojos se ven idénticos a las advertencias rutinarias de inventario y requieren cuatro clics para cerrarse durante una emergencia. Debido a que las partes interesadas no dieron retroalimentación mientras se redactaban los bocetos y prototipos, el equipo pierde todo un ciclo de lanzamiento rehaciendo la interfaz y volviendo a probar flujos regulatorios.
:::

## Beneficios de la retroalimentación temprana y frecuente de las partes interesadas (FL-3.2.1)

Construir software sin puntos de control regulares con las partes interesadas expone a los equipos a una cadena predecible de fallos: necesidades mal entendidas, esfuerzo de ingeniería desperdiciado, retrabajo tardío, plazos incumplidos, fricción en el equipo y ocasionalmente la cancelación total del proyecto. La retroalimentación temprana y frecuente cierra la brecha entre lo que el equipo asume y lo que las partes interesadas realmente requieren.

Cuando las partes interesadas revisan especificaciones, prototipos visuales (wireframes), historias de usuario, contratos de API e incrementos funcionales de forma continua durante todo el SDLC, las organizaciones obtienen beneficios operativos concretos:

- **Visibilidad más temprana de problemas de calidad**: Defectos potenciales, casos límite faltantes y fallos de usabilidad salen a la luz mientras los artefactos son económicos de revisar.
- **Prevención de malentendidos en los requisitos**: La redacción ambigua se resuelve mediante el diálogo en lugar de suposiciones silenciosas durante la programación.
- **Manejo más rápido de necesidades cambiantes**: Cuando cambian las normativas, prioridades de negocio o expectativas del cliente, los puntos de contacto frecuentes ayudan a los equipos a absorber e implementar cambios de forma temprana.
- **Entendimiento compartido del producto**: Los desarrolladores y testers aprenden la intención de negocio detrás de las funcionalidades en lugar de tratar los tickets como listas aisladas.
- **Enfoque en el mayor valor y riesgo**: La participación continua dirige la capacidad limitada de ingeniería hacia las funcionalidades que entregan mayor valor a las partes interesadas y mitigan los riesgos más críticos.

La retroalimentación funciona mejor como un ritmo constante en lugar de una única aprobación al final del proyecto. En contextos ágiles, el refinamiento del backlog, las revisiones de sprint y los recorridos (walkthroughs) rápidos de maquetas complementan las revisiones formales de verificación para entregables regulados.

## El proceso genérico de revisión (FL-3.2.2)

El estándar **ISO/IEC 20246** define un marco flexible de revisión de cinco actividades. Los equipos adaptan el rigor de cada actividad para ajustarlo a su contexto: una revisión rápida de pull request mantiene la planificación mínima, mientras que una inspección crítica para la seguridad ejecuta cada paso formalmente con criterios de salida y métricas documentadas. Los productos de trabajo grandes suelen dividirse en varios ciclos de revisión para que los revisores mantengan la concentración.

Recorre las cinco actividades genéricas de revisión a continuación:

```oca-walkthrough
{
  "id": "ctfl-l-3-2-review-flow",
  "mode": "flow",
  "platform": "Proceso de revisión ISO/IEC 20246",
  "title": "Cinco actividades del proceso genérico de revisión",
  "caption": "Cada revisión escala estas cinco actividades secuenciales desde comprobaciones ligeras de equipo hasta inspecciones formales.",
  "trademark": "ISTQB es una marca registrada del International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "nodes": [
    {"id": "plan", "label": "1. Planificación", "sub": "Alcance, metas, criterios de salida"},
    {"id": "init", "label": "2. Inicio de la revisión", "sub": "Acceso, roles, preparación"},
    {"id": "indiv", "label": "3. Revisión individual", "sub": "Examinar y registrar anomalías"},
    {"id": "comm", "label": "4. Comunicación y análisis", "sub": "Discutir, clasificar, decidir"},
    {"id": "fix", "label": "5. Corrección e informe", "sub": "Actualizar artefacto e informar"}
  ],
  "steps": [
    {"label": "1. Planificación", "note": "Definir el alcance de la revisión, el propósito, el producto de trabajo objetivo, las características de calidad, las áreas de enfoque, los criterios de salida medibles, los estándares de referencia, el presupuesto de esfuerzo y el cronograma.", "activeNodes": ["plan"]},
    {"label": "2. Inicio de la revisión", "note": "Verificar la preparación antes de comenzar el trabajo. Distribuir el artefacto y las referencias de apoyo, confirmar permisos de acceso y asegurar que cada participante comprenda su rol asignado.", "activeNodes": ["init"]},
    {"label": "3. Revisión individual", "note": "Cada revisor inspecciona el artefacto de forma independiente usando técnicas seleccionadas, como la revisión basada en listas de comprobación o en escenarios, registrando anomalías, recomendaciones y preguntas.", "activeNodes": ["indiv"]},
    {"label": "4. Comunicación y análisis", "note": "Dado que las anomalías registradas no son automáticamente defectos confirmados, los participantes discuten cada elemento para asignar estado, responsable y acción requerida, y luego evalúan la calidad general y las necesidades de seguimiento.", "activeNodes": ["comm"]},
    {"label": "5. Corrección e informe", "note": "El autor o propietario corrige los defectos aceptados, registra el estado actualizado de los defectos, comprueba los criterios de salida y publica los resultados de la revisión y las métricas recopiladas a las partes interesadas.", "activeNodes": ["fix"]}
  ]
}
```

Observa la distinción clave en el paso 4: **no toda anomalía registrada es un defecto real**. Un revisor puede plantear una pregunta causada por falta de contexto, una preferencia de estilo inofensiva o una regla de negocio mal entendida. La comunicación y el análisis separan los defectos reales de las falsas alarmas, deciden quién corrige cada elemento aceptado y determinan si el artefacto cumple los criterios de salida o requiere una revisión de seguimiento.

En equipos de ingeniería modernos, los flujos de trabajo de pull requests reflejan exactamente este ciclo a menor escala. Abrir un pull request con un alcance claro y vincular requisitos refleja la planificación y el inicio; los revisores que comentan línea por línea realizan la revisión individual; las conversaciones en hilos que solicitan cambios clasifican las anomalías; aprobar después de las correcciones y de que pasen las comprobaciones completa la corrección y el informe.

:::predict Durante la revisión individual de una especificación de API de pagos, tres revisores señalan de forma independiente que un párrafo es poco claro. ¿Debe el escribiente registrarlo de inmediato como tres defectos confirmados?
No. Durante la revisión individual, los revisores registran **anomalías, recomendaciones y preguntas**. Confirmar si una anomalía es un defecto real ocurre durante la **comunicación y análisis**, donde se consolidan los duplicados y el equipo asigna un único estado claro, un responsable y la acción requerida.
:::

## Principales roles y responsabilidades de revisión (FL-3.2.3)

Una asignación clara de roles evita esfuerzos duplicados y silencios incómodos durante las reuniones. El programa de estudios CTFL v4.0 destaca seis roles principales de revisión:

| Rol | Responsabilidades principales | Distinción o restricción clave |
|---|---|---|
| **Gerente (Manager)** | Decide qué se revisa, asigna tiempo y presupuesto, supervisa el progreso y asegura la alineación de la revisión con las prioridades del proyecto | Tiene la responsabilidad de los recursos, no de facilitar la reunión |
| **Autor** | Crea el producto de trabajo bajo revisión y corrige los defectos aceptados tras el análisis | No puede actuar como líder de revisión ni escribiente en una inspección formal |
| **Moderador (facilitador)** | Dirige la reunión de revisión de manera eficaz, mantiene la discusión enfocada, gestiona el tiempo y preserva un ambiente seguro donde todos puedan hablar libremente | Controla la dinámica de la reunión sin dominar la crítica técnica |
| **Escribiente (registrador)** | Recopila las anomalías obtenidas de los revisores y documenta decisiones, acciones pendientes y cualquier anomalía recién descubierta durante las reuniones | Captura registros objetivos en lugar de debatir correcciones |
| **Revisor** | Inspecciona el producto de trabajo de forma independiente y participa en el análisis; puede ser un par, experto en la materia, tester u otra parte interesada | Aporta perspectiva de dominio, técnica o de usuario |
| **Líder de revisión** | Tiene la responsabilidad operativa general de la revisión, incluida la selección de participantes y la programación de cuándo y dónde se lleva a cabo | Coordina la logística y la ejecución general de extremo a extremo |

Existen roles más granulares en **ISO/IEC 20246**, y en equipos pequeños una misma persona puede desempeñar más de un rol durante revisiones informales. Las inspecciones formales separan deliberadamente las responsabilidades para que el autor nunca actúe como líder de revisión ni escribiente, protegiendo la objetividad y la precisión de las métricas.

## Comparación de los cuatro tipos de revisión (FL-3.2.4)

Las revisiones abarcan un espectro que va desde comprobaciones informales de escritorio hasta inspecciones documentadas con rigor. Elegir el tipo adecuado depende de tus objetivos, modelo SDLC, madurez del proceso, complejidad y criticidad del artefacto, obligaciones regulatorias, requisitos de trazabilidad de auditoría, recursos disponibles, riesgo del dominio y cultura organizacional. Los equipos suelen revisar el mismo artefacto dos veces: de forma informal durante la redacción inicial y de forma formal antes de aprobar la línea base.

| Tipo de revisión | Formalidad | Líder típico | Objetivo(s) principal(es) | Preparación individual y salidas |
|---|---|---|---|---|
| **Revisión informal** | La más baja | Ninguno requerido (comprobación entre pares) | Detectar anomalías de forma rápida y económica | Sin proceso definido; sin salida documentada obligatoria |
| **Recorrido (walkthrough)** | Baja a moderada | **Autor** | Evaluar la calidad, generar confianza, educar a los revisores, lograr consenso, generar ideas, mejorar habilidades del autor, detectar anomalías | Preparación individual opcional; suelen registrarse notas o acciones pendientes |
| **Revisión técnica** | Moderada a alta | **Moderador** (con pares técnicamente calificados) | Lograr consenso y tomar decisiones sobre problemas técnicos, además de detectar anomalías, evaluar calidad, generar ideas y crear confianza | Preparación individual típica; se documentan decisiones y registros de defectos |
| **Inspección** | La más alta | **Líder de revisión** / moderador capacitado (**nunca el autor**) | Detectar el **mayor número posible de anomalías**, evaluar calidad, generar confianza y recopilar métricas para mejorar el SDLC y el proceso de revisión | Sigue completamente las 5 actividades genéricas; se requieren criterios formales de entrada/salida, registros y métricas |

Observa los rasgos distintivos que se evalúan con frecuencia en CTFL v4.0:

- **Los recorridos (walkthroughs) son liderados por el autor** y se enfocan de manera distintiva en educar a los participantes y explicar cómo funciona un artefacto.
- **Las revisiones técnicas** involucran a pares técnicamente calificados que buscan **consenso y decisiones técnicas** bajo un moderador.
- **Las inspecciones** son las más formales, recopilan **métricas de mejora de procesos**, siguen cada actividad del proceso genérico y prohíben que el autor actúe como líder de revisión o escribiente.
- **Las revisiones informales** no tienen salidas documentadas obligatorias ni pasos rígidos de proceso, lo que las hace ideales para retroalimentación rápida como revisiones de programación en pareja o críticas espontáneas de borradores.

:::warning Nunca utilices las revisiones para evaluar el desempeño individual del personal
Si los gerentes convierten los recuentos de defectos de una revisión en calificaciones individuales de desempeño, los autores se ponen a la defensiva, los revisores suavizan sus críticas para proteger a sus colegas y los defectos críticos permanecen ocultos. Los objetivos de la revisión deben centrarse estrictamente en **mejorar el producto de trabajo y el proceso**, nunca en calificar a los empleados.
:::

## Factores de éxito que hacen efectivas a las revisiones (FL-3.2.5)

Seguir una lista de actividades por sí solo no garantiza revisiones útiles. Los equipos exitosos refuerzan de manera consistente nueve factores habilitadores:

1. **Objetivos claros y criterios de salida medibles**: Define por adelantado qué debe lograr la revisión (por ejemplo, cero defectos críticos abiertos) y nunca incluyas la evaluación de empleados como objetivo.
2. **Selección apropiada del tipo de revisión**: Ajusta la formalidad a los objetivos, tipo de producto de trabajo, nivel de riesgo, participantes y contexto organizacional en lugar de ejecutar inspecciones pesadas para ediciones triviales.
3. **Fragmentos pequeños de revisión**: Divide especificaciones grandes o cambios de código en piezas manejables para que los revisores mantengan la concentración durante la preparación individual y las reuniones.
4. **Retroalimentación procesable para autores y partes interesadas**: Cierra el ciclo con prontitud para que los equipos aprendan de los hallazgos y mejoren artefactos futuros.
5. **Tiempo adecuado de preparación**: Protege tiempo en los calendarios para la revisión individual; las reuniones sin preparación degeneran en lentas sesiones de lectura grupal.
6. **Apoyo activo de la gerencia**: Los líderes deben presupuestar horas reales para revisiones y respetar los frenos de lanzamiento cuando no se cumplan los criterios de salida.
7. **Cultura organizacional de apoyo**: Incorpora las revisiones como un hábito normal de aprendizaje y mejora para que plantear preguntas se sienta seguro y constructivo.
8. **Capacitación por roles para los participantes**: Capacita a los moderadores para facilitar, a los escribientes para registrar con claridad y a los revisores para aplicar técnicas estructuradas de lectura.
9. **Facilitación experta de reuniones**: Mantén las discusiones constructivas, acotadas en el tiempo y orientadas a soluciones sin deslizarse hacia debates de diseño sin enfoque.

:::exam-lens Trampas frecuentes en CTFL v4.0 Capítulo 3.2
- Asocia **liderado por el autor** con **recorrido (walkthrough)**, **consenso sobre un problema técnico con pares calificados** con **revisión técnica**, y **detección máxima de anomalías más métricas con separación estricta de roles** con **inspección**.
- Comprueba quién posee *qué*: el **gerente** decide qué se revisa y asigna recursos; el **líder de revisión** decide quién participa y programa la logística; el **moderador** facilita el entorno de la reunión; el **escribiente** registra anomalías y decisiones.
- Ten cuidado con opciones engañosas que afirmen que las revisiones miden el desempeño del desarrollador, que la preparación individual es obligatoria en recorridos (walkthroughs) o que todas las anomalías registradas deben corregirse de inmediato sin análisis. Las tres afirmaciones son falsas.
- Recuerda las cinco actividades exactas en orden: **planificación**, **inicio de la revisión**, **revisión individual**, **comunicación y análisis**, **corrección e informe**.
:::
