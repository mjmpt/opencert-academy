---
id: ctfl-l-2.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.1]
lang: es
title: "Pruebas en distintos modelos SDLC: enfoques test-first y pipelines DevOps"
summary: "Explica cómo los ciclos de vida secuenciales, iterativos e incrementales configuran las pruebas, recuerda las buenas prácticas universales de SDLC, distingue TDD, ATDD y BDD, y evalúa los beneficios y riesgos de DevOps para las pruebas."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/software_development_life_cycle
    title: "Software Development Life Cycle (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - software development life cycle
  - url: https://dora.dev/capabilities/continuous-integration/
    title: "Continuous Integration (DORA)"
    checked: '2026-12-30'
    expect:
      - continuous integration
      - automated
      - trunk
  - url: https://dora.dev/capabilities/test-automation/
    title: "Test Automation (DORA)"
    checked: '2026-12-30'
    expect:
      - test automation
      - automated tests
      - feedback
  - url: https://agilemanifesto.org/
    title: "Manifesto for Agile Software Development"
    checked: '2026-12-30'
    expect:
      - working software
      - responding to change
      - customer collaboration
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Dos modelos de entrega dentro de una misma fintech en LedgerLink
LedgerLink opera dos productos muy diferentes. Su pasarela central de liquidación de transferencias se publica dos veces al año bajo estricta supervisión bancaria mediante un ciclo de vida secuencial con compuertas de fase, mientras que su aplicación web de facturas orientada al cliente se despliega varias veces al día a través de un pipeline CI/CD. Cuando un director de ingeniería recién ascendido intenta imponer idénticas ceremonias de sprint, calendarios de regresión y hojas de aprobación manual en ambos equipos, la aplicación web se paraliza y el equipo de liquidación entra en pánico por la falta de compuertas de salida regulatorias. Comprender cómo la elección del SDLC reconfigura las pruebas evita este desajuste.
:::

## Cómo el SDLC elegido configura las pruebas

Un modelo de **ciclo de vida de desarrollo de software (SDLC)** describe las etapas, la secuenciación y la cadencia de retroalimentación utilizadas para convertir ideas en software desplegado. Ya sea que un equipo siga un **modelo secuencial** (como Cascada o modelo en V), un **modelo iterativo** (como prototipado o Espiral) o un **modelo incremental/ágil** (como Scrum o Kanban), el SDLC elegido determina directamente aspectos clave de las pruebas:

- **Alcance y momento de las actividades de prueba**: los modelos secuenciales concentran la ejecución dinámica de pruebas cerca del final del proyecto tras finalizar las fases, mientras que los modelos iterativos e incrementales ejecutan actividades de prueba de forma continua dentro de cada ciclo corto.
- **Nivel de detalle en la documentación de pruebas**: los proyectos con compuertas de fase suelen mantener planes de prueba detallados por adelantado, matrices de trazabilidad e informes formales de salida; los equipos ágiles priorizan documentación viva ligera, criterios compartidos en historias de usuario y comprobaciones ejecutables automatizadas.
- **Elección de técnicas y enfoque de prueba**: las entregas secuenciales de alta criticidad enfatizan el diseño formal basado en especificaciones y evidencia completa de auditoría; los equipos incrementales de cambio rápido se apoyan intensamente en comprobaciones basadas en riesgos, pruebas exploratorias y protección automatizada contra regresiones.
- **Grado de automatización de pruebas**: los lanzamientos frecuentes hacen esencial una automatización sólida para que las suites de regresión se ejecuten en minutos y no en días. Las compilaciones puntuales o que rara vez cambian pueden justificar una menor inversión en automatización.
- **Rol y responsabilidades del tester**: en equipos secuenciales, los equipos de prueba dedicados suelen trabajar en fases aisladas tras el traspaso. En equipos ágiles y DevOps, los testers se integran de forma multifuncional, colaboran en requisitos y asesoran a los desarrolladores en prácticas de calidad.

| Estilo de SDLC | Ritmo de entrega | Momento de ejecución dinámica | Documentación típica | Estrategia de regresión |
|---|---|---|---|---|
| **Secuencial (Cascada / modelo en V)** | Fases lineales; lanzamientos grandes poco frecuentes | Tras la implementación de cada fase o compilación correspondiente | Extensa y formal: planes de prueba, matrices, aprobaciones de fase | Regresión manual o automatizada programada antes del lanzamiento principal |
| **Iterativo** | Ciclos repetidos que refinan un sistema completo o prototipo | Dentro de cada iteración a medida que evolucionan las funciones | Moderada, actualizada conforme maduran los prototipos | Suite de regresión en expansión sobre flujos estabilizados |
| **Incremental / Ágil (Scrum, Kanban)** | Iteraciones cortas y fijas que entregan incrementos desplegables | Continua dentro de cada sprint; los niveles de prueba se solapan | Ligera: criterios de aceptación, documentación viva | Regresión CI fuertemente automatizada en cada fusión o ejecución nocturna |

## Buenas prácticas de prueba válidas en cualquier SDLC

A pesar de las diferencias en cadencia y herramientas, **cuatro buenas prácticas de prueba se aplican a todos los modelos SDLC**, ya sean secuenciales, ágiles o DevOps:

1. **Toda actividad de desarrollo de software tiene una actividad de prueba correspondiente**, asegurando que el control de calidad verifique cada artefacto producido, desde los requisitos iniciales hasta los paquetes de despliegue.
2. **Cada nivel de prueba tiene objetivos específicos para ese nivel** (por ejemplo, las pruebas de componente aíslan funciones individuales mientras que las pruebas de aceptación validan la preparación para usuarios de negocio reales), evitando puntos ciegos o duplicación innecesaria.
3. **El análisis y diseño de pruebas para un nivel dado comienzan durante la actividad de desarrollo correspondiente** (una aplicación concreta del enfoque shift left: redactar condiciones de prueba de sistema mientras se escriben las especificaciones de sistema, no después de completar el código).
4. **Los testers participan en la revisión de productos de trabajo tan pronto como existen borradores**, detectando ambigüedades, casos límite ausentes y problemas de capacidad de prueba mientras los cambios siguen siendo económicos.

:::exam-lens Buenas prácticas frente a decisiones específicas del SDLC
Si una pregunta de CTFL pregunta qué práctica de prueba se aplica a **todos los modelos SDLC**, busque esos cuatro principios universales: actividades de prueba emparejadas, objetivos específicos por nivel, análisis y diseño tempranos alineados con las fases de desarrollo, y participación temprana del tester en revisiones de borradores. La documentación extensa y las ceremonias de Scrum son *específicas del contexto*, no universales.
:::

## Enfoques test-first: TDD, ATDD y BDD

Tres enfoques de desarrollo populares utilizan las pruebas para **guiar** la codificación y el diseño en lugar de tratarlas como una tarea posterior escrita cuando termina la implementación. Los tres ejemplifican el **principio de pruebas tempranas** y **shift left** porque los equipos definen expectativas ejecutables *antes* de escribir el código de producción.

### Desarrollo Guiado por Pruebas (TDD)

**TDD** opera a nivel de desarrollador o componente en un ciclo breve rojo-verde-refactorización:
1. Escribir una pequeña prueba automatizada que describa una parte del comportamiento deseado y que actualmente falle (rojo).
2. Escribir solo el código de producción suficiente para que esa prueba pase (verde).
3. Refactorizar el código de forma limpia manteniendo todas las pruebas en verde.

TDD orienta un diseño de código más limpio y modular y genera automáticamente una suite rápida de pruebas de regresión a nivel de componente.

### Desarrollo Guiado por Pruebas de Aceptación (ATDD)

**ATDD** reúne a desarrolladores, testers y partes interesadas de negocio (los "tres amigos") *antes* de codificar una historia de usuario. Juntos derivan criterios de aceptación concretos y pruebas de aceptación ejecutables que describen cómo debe comportarse la función para usuarios reales. La codificación avanza frente a esas pruebas compartidas, reduciendo malentendidos entre las expectativas de negocio y el código implementado.

### Desarrollo Guiado por el Comportamiento (BDD)

**BDD** expresa el comportamiento deseado de la aplicación en **lenguaje natural simple y estructurado** (habitualmente sintaxis Given/When/Then, es decir, Dado/Cuando/Entonces) que partes interesadas no técnicas, propietarios de producto, testers y desarrolladores pueden leer y acordar conjuntamente. Esos escenarios legibles suelen traducirse directamente en pruebas de aceptación automatizadas, actuando como documentación viva del comportamiento del sistema.

| Enfoque | Nivel principal de enfoque | Colaboradores principales | Artefacto clave escrito primero | Beneficio principal |
|---|---|---|---|---|
| **TDD** | Comportamiento de código / componente | Desarrolladores | Prueba unitaria/de componente fallida | Diseño modular limpio y retroalimentación rápida al desarrollador |
| **ATDD** | Historia de usuario / aceptación | Negocio, desarrollo y pruebas | Pruebas de aceptación compartidas a partir de criterios de la historia | Elimina malentendidos en requisitos antes de codificar |
| **BDD** | Comportamiento del sistema en términos del dominio | Partes interesadas, producto, desarrollo, pruebas | Escenarios estructurados en lenguaje natural (p. ej., Given/When/Then) | Entendimiento compartido en lenguaje claro y documentación viva |

:::predict El equipo de facturas de LedgerLink quiere que product managers, analistas de cumplimiento e ingenieros acuerden las reglas de aprobación de facturas en lenguaje claro antes de escribir código de API y luego automaticen esos mismos escenarios. ¿Qué enfoque test-first encaja mejor?
**Desarrollo Guiado por el Comportamiento (BDD)** (estrechamente combinado con la colaboración de ATDD). BDD utiliza explícitamente escenarios en lenguaje natural que comprenden tanto partes interesadas técnicas como no técnicas y que las herramientas pueden automatizar directamente como comprobaciones ejecutables.
:::

## DevOps y su impacto en las pruebas

**DevOps** es un enfoque organizativo y cultural que alinea desarrollo (incluidas las pruebas) y operaciones en torno a objetivos compartidos de entrega. En lugar de tratar a QA y operaciones como guardianes separados tras finalizar la codificación, DevOps enfatiza la **autonomía del equipo, los ciclos rápidos de retroalimentación, las cadenas de herramientas integradas, la integración continua (CI) y la entrega continua (CD)**.

### Cómo beneficia DevOps a las pruebas

- **Retroalimentación rápida sobre la calidad del código**: las compilaciones automatizadas de CI ejecutan pruebas unitarias, de componente, análisis estático y comprobaciones de integración en cada commit en la rama principal, detectando regresiones en cuestión de minutos.
- **Mayor shift left**: los desarrolladores entregan código de mayor calidad acompañado de comprobaciones automatizadas antes de fusionar, evitando que compilaciones rotas bloqueen a sus compañeros.
- **Pipelines de entrega automatizados y entornos repetibles**: la infraestructura como código y la automatización del despliegue eliminan las discrepancias de "en mi equipo funciona" entre los entornos de prueba y producción.
- **Visibilidad no funcional**: los pipelines automatizados exponen métricas de rendimiento, seguridad y fiabilidad de manera continua en lugar de esperar a un ciclo tardío previo al lanzamiento.
- **Menor riesgo repetitivo de regresión**: ejecutar suites de regresión automatizadas con frecuencia reduce la probabilidad de que commits pequeños afecten funciones maduras.

### Riesgos y desafíos que DevOps introduce en las pruebas

DevOps no es una solución mágica sin coste; CTFL destaca compromisos concretos que los equipos deben gestionar de manera intencional:

- **Coste de configuración y mantenimiento del pipeline**: diseñar, asegurar y mantener en funcionamiento un pipeline confiable de CI/CD exige una inversión dedicada de ingeniería.
- **Exigencias de herramientas de integración continua**: los equipos deben introducir, configurar y mantener frameworks de prueba automatizados, entornos efímeros y registros de artefactos.
- **Alto esfuerzo de automatización e inestabilidad (flakiness)**: lograr suites rápidas y fiables requiere un mantenimiento disciplinado; las pruebas automatizadas mal diseñadas generan falsas alarmas y ralentizan cada fusión.
- **Las pruebas manuales siguen importando**: una alta automatización **no** elimina la necesidad de pruebas exploratorias manuales, evaluación de usabilidad ni revisión de flujos complejos orientados al usuario, especialmente cuando los requisitos cambian rápidamente.

:::warning Un pipeline de CI en verde no significa cero pruebas manuales
El equipo de facturas de LedgerLink a veces celebra un 100 % de automatización del pipeline mientras ignora las sesiones exploratorias. Las comprobaciones automatizadas destacan detectando regresiones conocidas con rapidez; siguen necesitándose personas capacitadas para descubrir fricciones inesperadas de flujo, mensajes de error confusos y casos límite no guionizados.
:::

## Ajustar la estrategia a los dos productos de LedgerLink

Al reconocer cómo el SDLC condiciona las pruebas, LedgerLink deja de imponer una única plantilla rígida a ambos productos. Su pasarela semestral de liquidación de transferencias mantiene trazabilidad estructurada de modelo en V, informes formales de salida de fase y comprobaciones regulatorias de aceptación, al mismo tiempo que adelanta revisiones estáticas y análisis de pruebas a la redacción de requisitos. Mientras tanto, su aplicación web de facturas se apoya en TDD, escenarios BDD, controles automatizados de regresión en CI/CD y pruebas exploratorias dirigidas dentro de incrementos cortos. Ambos productos respetan las cuatro buenas prácticas universales de prueba en el SDLC, expresadas con la cadencia y profundidad que cada contexto requiere realmente.
