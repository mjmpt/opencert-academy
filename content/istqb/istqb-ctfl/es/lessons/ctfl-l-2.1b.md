---
id: ctfl-l-2.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: es
title: "Pruebas shift left y retrospectivas para la mejora continua"
summary: "Aplica prácticas concretas de shift left para detectar defectos antes en el SDLC, evalúa el esfuerzo inicial frente al ahorro posterior y ejecuta retrospectivas productivas que mejoran tanto las pruebas como el desarrollo."
origin: ai-draft
sources:
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect:
      - continuous delivery
      - regular intervals
      - reflect
  - url: https://scrumguides.org/scrum-guide.html
    title: "The Scrum Guide (Schwaber & Sutherland)"
    checked: '2026-12-30'
    expect:
      - Sprint Retrospective
      - empirical
      - Scrum Team
  - url: https://dora.dev/capabilities/trunk-based-development/
    title: "Trunk-Based Development (DORA)"
    checked: '2026-12-30'
    expect:
      - trunk-based development
      - continuous integration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Sobrecarga en la fase final en BrightCart Logistics
Cada trimestre de lanzamiento en BrightCart Logistics sigue el mismo patrón agotador: los requisitos toman cuatro semanas sin un solo tester en la sala, la codificación dura seis semanas y luego las pruebas se comprimen en diez días frenéticos antes del lanzamiento. Desajustes críticos de esquemas y casos límite ausentes de almacén estallan justo antes de aprobar la versión, forzando correcciones en horas extra y retrasos en los despliegues. Mientras tanto, las retrospectivas posteriores al lanzamiento terminan con promesas vagas como "debemos comunicarnos mejor" y cero seguimiento concreto. Desplazar las pruebas hacia la izquierda y estructurar retrospectivas empíricas rompe ambos ciclos.
:::

## Qué significa realmente shift left

El enfoque **shift left** desplaza las actividades de prueba **más temprano en el ciclo de vida de desarrollo de software**, hacia el lado izquierdo de una línea temporal tradicional de izquierda a derecha (requisitos -> diseño -> codificación -> pruebas -> lanzamiento). En lugar de esperar una compilación terminada para empezar a probar, shift left integra la evaluación de la calidad en el mismo momento en que se redactan los productos de trabajo.

Shift left **no significa omitir ni eliminar niveles de prueba posteriores** como las pruebas de sistema o de aceptación. Al contrario, evita sorpresas tardías costosas al descubrir requisitos ausentes, fallos de diseño y errores de integración cuando aún son baratos de resolver. La inversión inicial aumenta ligeramente (formación adicional, sesiones de colaboración, configuración temprana de automatización), pero el coste total de calidad desciende notablemente porque muchos menos defectos se propagan hacia código posterior, scripts de prueba e incidentes en producción.

### Prácticas concretas de shift left que los equipos usan a diario

CTFL v4.0.1 destaca cinco formas prácticas de implementar shift left sin reescribir toda la cadena de herramientas:

1. **Revisar especificaciones desde una perspectiva de pruebas**: los testers inspeccionan borradores de historias de usuario, PRD y contratos de API en busca de ambigüedades, contradicciones, rutas negativas ausentes y frases no comprobables ("rápido", "fácil de usar", "manejar errores con elegancia") antes de que los desarrolladores escriban una sola línea de código.
2. **Escribir casos de prueba antes de que exista el código**: definir primero condiciones de prueba, comprobaciones ejecutables de aceptación y pruebas unitarias (TDD, ATDD, BDD) verifica el entendimiento compartido a tiempo y convierte el código en un objetivo claro que supera expectativas acordadas.
3. **Usar integración continua y entrega continua (CI/CD)**: ejecutar comprobaciones rápidas automatizadas unitarias, de contrato y de análisis estático en cada commit corto sobre la rama principal detecta regresiones en minutos en lugar de semanas.
4. **Completar el análisis estático antes de las pruebas dinámicas**: ejecutar linters, verificadores de tipos, escáneres de seguridad SAST y auditorías de dependencias de forma automática en los IDE de desarrollo y pull requests atrapa defectos predecibles antes incluso de levantar entornos en ejecución.
5. **Realizar pruebas no funcionales tempranas a nivel de componente**: medir presupuestos de respuesta, asignaciones de memoria, planes de consulta SQL y reglas de autorización en pruebas tempranas de componente o API evita cuellos de botella arquitectónicos costosos de rediseñar tras la integración completa del sistema.

| Práctica | Hábito tradicional (desplazado a la derecha) | Hábito shift left | Qué cambia en el coste del defecto |
|---|---|---|---|
| **Calidad de requisitos** | Especificaciones poco claras enviadas directo a desarrollo; los bugs surgen en UAT | Revisión conjunta desde la perspectiva de capacidad de prueba mientras son borradores | Las ambigüedades se corrigen en minutos sin reescribir código |
| **Redacción de pruebas** | Pruebas escritas solo tras el congelamiento de funciones | Casos y condiciones redactados antes de codificar (TDD/ATDD/BDD) | Previene lógica mal entendida antes de la implementación |
| **Análisis estático** | Escaneo de seguridad o estilo ejecutado una vez antes del lanzamiento trimestral | Comprobaciones automatizadas en el IDE y en cada pull request | Elimina bugs obvios antes de fusionar o ejecutar dinámicamente |
| **Comprobaciones no funcionales** | Prueba de carga ejecutada días antes del lanzamiento | Benchmarks de componente y revisión de planes de consulta integrados en CI | Detecta límites de escalabilidad antes de rediseñar el sistema |
| **Retroalimentación de integración** | Ramas largas fusionadas una vez al mes | Pequeños commits en trunk probados continuamente en CI | Aísla los cambios que rompen algo en un único commit pequeño |

### Recorrido interactivo: ciclo de retroalimentación shift left

Avance por cómo BrightCart adelanta comprobaciones estáticas, redacción test-first, automatización en CI y verificaciones no funcionales tempranas mientras cierra el ciclo con retrospectivas.

```oca-walkthrough
{
  "id": "ctfl-l-2-1b-shiftleft",
  "mode": "flow",
  "title": "Pruebas shift left y ciclo de retroalimentación continua",
  "caption": "Las comprobaciones tempranas de calidad reducen el retrabajo en requisitos, diseño, codificación, integración CI y retrospectivas de lanzamiento.",
  "trademark": "Esquema ilustrativo alineado con la terminología del programa de estudios ISTQB CTFL v4.0.1. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "nodes": [
    {"id": "req", "label": "1. Borradores", "sub": "Revisión de capacidad de prueba"},
    {"id": "tfirst", "label": "2. Diseño test-first", "sub": "TDD / ATDD / BDD"},
    {"id": "static", "label": "3. Pruebas estáticas", "sub": "Linters, SAST, revisión PR"},
    {"id": "ci", "label": "4. Controles CI", "sub": "Unitarias + NFR tempranas"},
    {"id": "sys", "label": "5. Sistema y UAT", "sub": "E2E, exploratorias, valor"},
    {"id": "retro", "label": "6. Retrospectiva", "sub": "Retroalimentar hacia la izquierda"}
  ],
  "steps": [
    {"label": "Revisar especificaciones antes de codificar", "note": "Testers y propietarios de producto eliminan reglas ambiguas de almacén y rutas de error ausentes en los borradores de historias de usuario.", "activeNodes": ["req"]},
    {"label": "Redactar pruebas antes del código", "note": "Definir pruebas unitarias, escenarios Given/When/Then y expectativas de contrato de API para que la implementación apunte a un comportamiento claro.", "activeNodes": ["tfirst", "req"]},
    {"label": "Filtrar pull requests de forma estática", "note": "Ejecutar verificadores de tipos, linters, escáneres SAST y revisiones por pares antes de fusionar para que los defectos no entren en entornos dinámicos.", "activeNodes": ["static"]},
    {"label": "Ejecutar CI rápido y NFR tempranas", "note": "Verificar comportamiento de componente, contratos de integración y límites base de latencia y memoria en cada commit en la rama principal.", "activeNodes": ["ci"]},
    {"label": "Validar preparación completa del sistema", "note": "Mantener las pruebas de sistema, sesiones exploratorias y aceptación de usuario centradas en flujos reales en lugar de cazar erratas básicas de código.", "activeNodes": ["sys"]},
    {"label": "Devolver mejoras de retrospectiva hacia la izquierda", "note": "Convertir defectos escapados y cuellos de botella en actualizaciones concretas de plantillas, listas de comprobación o controles de CI para el próximo ciclo.", "activeNodes": ["retro", "req"]}
  ]
}
```

:::exam-lens Reconocer los compromisos de shift left
Las preguntas de CTFL suelen indagar sobre **posibles inconvenientes o requisitos previos** de shift left. Recuerde: shift left **puede requerir formación, esfuerzo y coste adicionales al principio del proceso**, y **exige apoyo de las partes interesadas y preparación del equipo** (los testers deben participar pronto; los desarrolladores deben adoptar hábitos test-first). Sin embargo, se espera que **ahorre tiempo y dinero en conjunto** más adelante en el SDLC.
:::

## Retrospectivas como motor de mejora de procesos

Los equipos rara vez dominan shift left en el primer sprint. Las **retrospectivas** ofrecen el ciclo estructurado de retroalimentación que convierte resultados reales del proyecto en mejoras medibles tanto en los procesos de desarrollo como en los de prueba.

Los equipos suelen celebrar retrospectivas al **final de una iteración (como una Retrospectiva de Sprint), en un hito de lanzamiento, al finalizar un proyecto o cuando surge una necesidad específica** (por ejemplo, tras una caída grave en producción). Observe que CTFL considera las retrospectivas útiles en **cualquier ciclo de vida**, no exclusivamente en Scrum.

### Qué examina una retrospectiva productiva

Para evitar convertirse en una vaga sesión de quejas, los participantes (testers, desarrolladores, arquitectos, propietarios de producto, analistas de negocio y representantes de operaciones) inspeccionan hechos concretos a través de tres preguntas centrales:

- **¿Qué salió bien y debe mantenerse?** (Prácticas que detectaron defectos a tiempo o aceleraron entregas fiables.)
- **¿Qué no salió bien y necesita mejora?** (Cuellos de botella, entornos inestables, requisitos omitidos, entregas apresuradas.)
- **¿Cómo implementaremos mejoras concretas y conservaremos los éxitos?** (Asignando responsables específicos, plazos y señales medibles.)

De forma decisiva, **las retrospectivas se apoyan en evidencia empírica**: tasas de éxito en CI, recuento de defectos escapados, tiempos de revisión y registros de caída de entornos reemplazan las suposiciones. Cada acción debe registrarse, tener un responsable y revisarse en la siguiente retrospectiva para que las mejoras realmente se consoliden.

### Beneficios típicos de las pruebas en retrospectivas eficaces

Cuando las pruebas participan activamente en las retrospectivas, los equipos obtienen cinco beneficios recurrentes:

1. **Mayor eficacia y eficiencia de las pruebas**: los casos de prueba inestables se ponen en cuarentena o se reescriben, las listas manuales lentas pasan a ser comprobaciones rápidas de CI y las pruebas redundantes desaparecen.
2. **Mayor calidad del testware**: planes de prueba, scripts, plantillas de informe de defecto y fixtures precargados se mantienen precisos y fáciles de mantener.
3. **Mayor cohesión y aprendizaje del equipo**: desarrolladores, testers y operaciones comparten perspectivas de forma segura, revelando supuestos ocultos sin culpar a las personas.
4. **Mejor calidad de la base de prueba**: encontrar repetidamente especificaciones poco claras impulsa a los equipos a reforzar las listas de Definición de Listo (Definition of Ready) antes de empezar a codificar.
5. **Mejor cooperación entre desarrollo y pruebas**: las acciones compartidas alinean controles de pull request, expectativas de revisión y propiedad de los entornos entre roles.

:::predict En la última retrospectiva de BrightCart, los ingenieros observan que el 40 % de los bugs escapados de almacén provienen de reglas poco claras de "envío parcial de palés". Compare estas dos acciones: (A) "Los testers deben probar con más cuidado el próximo sprint." (B) "Añadir un ejemplo de envío parcial a la plantilla de historias e invitar a QA al refinamiento de backlog desde el martes; revisar el recuento de bugs escapados en 2 sprints." ¿Cuál se alinea con la guía de retrospectivas de CTFL?
**Opción B.** Las retrospectivas eficaces transforman evidencia empírica de causa raíz en mejoras de proceso específicas, asignadas y medibles (actualizar la Definición de Listo y la práctica de refinamiento y seguir el resultado). La opción A asigna culpas y no cambia ningún proceso subyacente.
:::

:::warning Omitir el seguimiento destruye la confianza en la retrospectiva
Cuando los equipos plantean repetidamente la misma caída de entorno o suite inestable en CI sin completar las acciones asignadas, los participantes dejan de hablar con sinceridad y las retrospectivas se vuelven teatro vacío. Limite cada ciclo a **entre una y tres mejoras de alto impacto con responsable asignado** y verifique el avance de forma visible antes de añadir más.
:::

## Combinar shift left y retrospectivas

Piense en **shift left** como acercar la red de detección de defectos al lugar donde ocurren las equivocaciones, y en las **retrospectivas** como reparar y ajustar esa red tras cada iteración. Al combinar revisiones tempranas de especificaciones, colaboración test-first, comprobaciones estáticas automatizadas y controles rápidos en CI con retrospectivas disciplinadas, sin culpas y basadas en evidencia, BrightCart transforma las caóticas rectas finales de lanzamiento en ciclos de entrega serenos y repetibles.
