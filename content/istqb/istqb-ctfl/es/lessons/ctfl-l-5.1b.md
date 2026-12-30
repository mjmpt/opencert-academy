---
id: ctfl-l-5.1b
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.1]
lang: es
title: "Técnicas de estimación, priorización de pruebas, pirámide de pruebas y cuadrantes de pruebas"
summary: "Calcular el esfuerzo de prueba mediante proporciones, extrapolación, Delphi de banda ancha y estimación PERT de tres puntos; priorizar suites de prueba por riesgo, cobertura y requisitos; y aplicar la pirámide de pruebas y los cuadrantes de pruebas."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Google SRE Book: Testing for Reliability"
    checked: '2026-12-30'
    expect: ["unit test", "integration test", "system test", "regression"]
  - url: https://agilemanifesto.org/principles.html
    title: "Principles behind the Agile Manifesto"
    checked: '2026-12-30'
    expect: ["continuous delivery", "changing requirements", "regular intervals"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estimación y ordenamiento de QA para una entrega de optimización de rutas logísticas
Un transportista de carga prepara una entrega importante de su plataforma de optimización de rutas de despacho. La dirección formula dos preguntas inmediatas: ¿cuántas horas-persona de evaluador se requieren y qué pruebas se ejecutan primero si la ventana de lanzamiento se reduce a la mitad? Los datos históricos muestran que entregas anteriores dedicaron 2 horas de pruebas por cada 3 horas de desarrollo, mientras que los ingenieros senior discrepan marcadamente sobre cuánto llevará verificar el nuevo motor de rutas para materiales peligrosos. Combinar estimación estructurada, reglas explícitas de priorización, la pirámide de pruebas y los cuadrantes de pruebas ofrece a las partes interesadas cifras honestas y un orden de ejecución defendible.
:::

## Estimación precisa del esfuerzo de prueba con cuatro técnicas

La **estimación del esfuerzo de prueba** predice la cantidad de trabajo de pruebas necesaria para lograr los objetivos de un proyecto o entrega (FL-5.1.4, K3). Toda estimación se basa en supuestos y conlleva incertidumbre, por lo que los equipos siempre deben presentar los supuestos junto con la cifra. Una regla práctica mejora la precisión de inmediato: **las tareas pequeñas son más fáciles de estimar que las grandes**. Divida las iniciativas amplias ("probar la reescritura de facturación") en tareas de prueba más pequeñas y concretas antes de asignar horas.

ISTQB CTFL v4.0 abarca cuatro técnicas de estimación agrupadas en **basadas en métricas** (impulsadas por datos históricos u observados) y **basadas en expertos** (impulsadas por experiencia humana):

| Técnica | Categoría | Cómo funciona | Ejemplo resuelto |
|---|---|---|---|
| **Proporciones (Ratios)** | Basada en métricas | Obtiene proporciones estándar de proyectos internos anteriores (la fuente más confiable) y las multiplica por estimaciones conocidas del nuevo proyecto. | La proporción histórica de desarrollo a pruebas es `3:2`. Si desarrollo toma 600 días-persona, el esfuerzo estimado de pruebas es `600*(2/3)=400` días-persona. |
| **Extrapolación** | Basada en métricas | Recoge mediciones tempranas dentro del proyecto *actual* y proyecta matemáticamente el esfuerzo restante. Se adapta especialmente bien a los SDLC iterativos. | Las pruebas tomaron 38, 42 y 40 horas en los últimos tres sprints. El esfuerzo extrapolado para el siguiente sprint es el promedio: `(38+42+40)/3=40` horas. |
| **Delphi de banda ancha (Wideband Delphi)** | Basada en expertos | Técnica iterativa de consenso: los expertos estiman de forma independiente y aislada, comparten resultados, discuten los valores atípicos fuera de los límites acordados y vuelven a estimar de forma aislada hasta alcanzar consenso. **Planning Poker** es su popular variante ágil con cartas. | Cinco evaluadores estiman individualmente una migración de seguridad (`4, 6, 8, 8, 21` horas). Tras discutir por qué un experto detectó configuración adicional de pruebas de penetración, la segunda ronda anónima converge en `13` horas. |
| **Estimación de tres puntos (PERT)** | Basada en expertos | Recoge tres cifras por tarea: optimista (`a`), más probable (`m`) y pesimista (`b`). Calcula la media ponderada `E=(a+4*m+b)/6` y la desviación estándar `SD=(b-a)/6`. | Para `a=6`, `m=9`, `b=18` horas: `E=(6+4*9+18)/6=10` horas, `SD=(18-6)/6=2` horas, informado como `10±2` horas-persona (`8` a `12`). |

Recuerde que la **desviación estándar (`SD`)** es la ventaja distintiva de la estimación de tres puntos: a diferencia de una única cifra plana, `SD=(b-a)/6` indica a las partes interesadas cuán amplia es la banda de incertidumbre. Dos tareas pueden compartir exactamente la misma estimación esperada (`E=10` horas), pero una tarea con `a=8, m=10, b=12` (`SD=0.67`) es mucho más predecible que otra con `a=2, m=8, b=26` (`SD=4`).

:::predict Suponga que una tarea de pruebas de migración tiene estimaciones `a=5`, `m=8` y `b=23` horas-persona. ¿Cuáles son el esfuerzo esperado `E` y el error de medición `SD`?
`E=(5+4*8+23)/6=60/6=10` horas-persona, y `SD=(23-5)/6=18/6=3` horas-persona. Informe la estimación como `10±3` horas-persona (`7` a `13`). Observe cómo la estimación pesimista asimétrica desplaza `E` (`10`) por encima del valor más probable (`8`).
:::

## Laboratorio práctico: corrija el estimador PERT de tres puntos en Python

Complete `pert_expected` y `pert_sd` en `estimate_pert.py` usando las fórmulas de media aritmética ponderada y desviación estándar de CTFL v4.0. Haga clic en **Run & Check** para verificar su salida en dos casos de estimación.

```oca-lab
{
  "id": "ctfl-l-5-1b-pert-lab",
  "type": "code",
  "lang": "python",
  "file": "estimate_pert.py",
  "title": "Calcular el esfuerzo PERT de tres puntos y la desviación estándar",
  "prompt": "Actualice pert_expected para calcular (a+4*m+b)/6 y pert_sd para calcular (b-a)/6 de modo que ambos casos de prueba impriman los resultados enteros esperados.",
  "trademark": "ISTQB es una marca registrada de International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "hint": "Use (a+4*m+b)/6 en pert_expected y (b-a)/6 en pert_sd. Mantenga int(...) alrededor de los valores devueltos.",
  "starter": "def pert_expected(a, m, b):\n    # TODO: replace unweighted average with (a+4*m+b)/6\n    e = (a+m+b)/3\n    return int(e)\n\ndef pert_sd(a, b):\n    # TODO: replace /3 with /6 for standard deviation\n    sd = (b-a)/3\n    return int(sd)\n\nprint(pert_expected(6, 9, 18), pert_sd(6, 18), pert_expected(4, 10, 28), pert_sd(4, 28))\n",
  "diagnostics": [
    {
      "match": "TODO",
      "why": "Reemplace ambos cálculos TODO por las fórmulas de media ponderada y desviación estándar PERT."
    }
  ],
  "tests": [
    {
      "name": "Calcula con precisión la media ponderada PERT y la SD",
      "mustMatch": "4\\s*\\*\\s*m",
      "expectOutput": "10 2 12 4",
      "okMsg": "El Caso 1 (E=10, SD=2) y el Caso 2 (E=12, SD=4) coinciden con las fórmulas PERT.",
      "failMsg": "Se esperaba la salida '10 2 12 4'. Revise (a+4*m+b)/6 y (b-a)/6."
    },
    {
      "name": "Divide (b-a) entre 6 para la desviación estándar",
      "mustMatch": "\\(\\s*b\\s*-\\s*a\\s*\\)\\s*/\\s*6",
      "okMsg": "La fórmula de desviación estándar coincide con SD=(b-a)/6.",
      "failMsg": "Use (b-a)/6 dentro de pert_sd."
    }
  ]
}
```

## Priorización de casos de prueba cuando escasea el tiempo

Una vez reunidos los casos y procedimientos de prueba en suites de prueba, el equipo debe elegir un orden de ejecución (FL-5.1.5, K3). Tres estrategias dominan la práctica:

1. **Priorización basada en riesgos:** ejecuta primero los casos de prueba que cubren los niveles de riesgo más altos, según el análisis de riesgos de producto. En la aplicación logística, las pruebas que verifican restricciones de túneles para materiales peligrosos se ejecutan antes que las comprobaciones cosméticas del color de un marcador en el mapa.
2. **Priorización basada en cobertura:** ordena los casos de prueba según cuánta cobertura (por ejemplo, de sentencias o ramas) alcanza cada caso. En su variante refinada, **priorización por cobertura adicional**, el primer caso seleccionado es el que logra la mayor cobertura total, y cada caso posterior es el que agrega *más líneas o ramas aún no cubiertas*.
3. **Priorización basada en requisitos:** sigue las prioridades de requisitos definidas por las partes interesadas del negocio, ejecutando casos vinculados a requisitos críticos para la misión antes que mejoras de menor valor.

Los cronogramas reales imponen dos **restricciones prácticas de anulación** sobre el orden puro por prioridad:

- **Dependencias:** si un caso de prueba de alta prioridad depende de uno de menor prioridad (por ejemplo, aprobar un envío requiere primero crear una cuenta válida de transportista), la prueba prerrequisito de menor prioridad *debe* ejecutarse primero.
- **Disponibilidad de recursos:** si un entorno de prueba especializado, un dispositivo de hardware o un experto en la materia está reservado solo durante el martes por la mañana, los casos dependientes se ejecutan dentro de esa ventana sin importar el orden puro de rango.

## La pirámide de pruebas: equilibrio entre velocidad, aislamiento y alcance

La **pirámide de pruebas** (popularizada originalmente por Mike Cohn) guía la asignación del esfuerzo de automatización organizando las pruebas en capas de diferente granularidad (FL-5.1.6, K1):

- **Capa inferior (pruebas unitarias / de componente):** comprobaciones pequeñas, estrechamente aisladas y rápidas que ejercitan una sola función, clase o módulo. Como cada prueba cubre un fragmento reducido, los equipos escriben **muchas** y las ejecutan en cada commit en cuestión de segundos.
- **Capa media (pruebas de servicio / integración de componentes / API):** velocidad y alcance moderados, que verifican contratos y lógica de negocio entre servicios o bases de datos interactuantes sin controlar un navegador gráfico completo.
- **Capa superior (pruebas de interfaz de usuario / extremo a extremo):** comprobaciones grandes, lentas y de menor aislamiento que recorren todo el sistema como un usuario final. Como cada prueba extremo a extremo abarca un amplio tramo de funcionalidad y tiende a ser más lenta y frágil, los equipos mantienen **pocas** centradas en los flujos principales.

Al ascender desde la base hacia el vértice, **disminuye la granularidad** (cada prueba ejercita más código combinado), **disminuye el aislamiento** (más dependencias externas pueden romper la ejecución) y **aumenta el tiempo de ejecución**. Invertir la pirámide en un "cono de helado" cargado de lentas comprobaciones de interfaz retrasa la retroalimentación y dispara los costos de mantenimiento.

## Cuadrantes de pruebas: asignación de tipos de prueba ágiles a su propósito

Propuestos por Brian Marick y popularizados por Lisa Crispin y Janet Gregory, los **cuadrantes de pruebas** ayudan a los equipos ágiles a visualizar niveles y tipos de prueba a lo largo de dos ejes (FL-5.1.7, K2): si una prueba está **orientada a la tecnología** o **orientada al negocio**, y si **apoya al equipo** (guiando el desarrollo hacia adelante) o **critica al producto** (evaluando el comportamiento terminado frente a las expectativas).

| Cuadrante | Orientación y propósito | Niveles y tipos de prueba típicos | Tendencia de automatización |
|---|---|---|---|
| **Q1** | **Orientada a la tecnología**, **apoya al equipo** | Pruebas de componente (unitarias) y pruebas de integración de componentes | Debe automatizarse e integrarse directamente en CI |
| **Q2** | **Orientada al negocio**, **apoya al equipo** | Pruebas funcionales, ejemplos, pruebas de historias de usuario, prototipos UX, pruebas de API, simulaciones (verificación de criterios de aceptación) | Automatizadas o manuales según el contexto |
| **Q3** | **Orientada al negocio**, **critica al producto** | Pruebas exploratorias, pruebas de usabilidad, pruebas de aceptación del usuario (UAT) | Orientadas al usuario y a menudo manuales |
| **Q4** | **Orientada a la tecnología**, **critica al producto** | Pruebas de humo y pruebas no funcionales *excepto* usabilidad (rendimiento, carga, seguridad, fiabilidad, portabilidad) | A menudo automatizadas con herramientas especializadas |

Observe la clásica nota de examen entre Q3 y Q4: las **pruebas de usabilidad se ubican en Q3** (crítica orientada al negocio que requiere perspectiva humana), mientras que **todas las demás pruebas no funcionales** (carga, seguridad, estrés, compatibilidad) se ubican en **Q4** (crítica orientada a la tecnología).

:::warning Las etiquetas de cuadrante describen propósito, no un orden estricto de lista
Los equipos no terminan completamente Q1 para luego avanzar a Q2, Q3 y Q4 en secuencia estricta. Los escuadrones ágiles ejecutan comprobaciones de Q1 y Q2 de forma continua mientras construyen historias, exploran la usabilidad en Q3 cuando los incrementos son utilizables y ejecutan comprobaciones de humo y no funcionales de Q4 regularmente en pipelines de CI y preproducción.
:::

:::exam-lens Qué suele preguntar CTFL v4.0 sobre las secciones 5.1.4 a 5.1.7
Espere al menos un **cálculo K3** sobre PERT de tres puntos (`E=(a+4*m+b)/6` y `SD=(b-a)/6`) o sobre proporciones/extrapolación. En **priorización (K3)**, espere una tabla pequeña de casos de prueba con restricciones de riesgo, cobertura o dependencias donde deba indicar la secuencia de ejecución válida respetando los prerrequisitos. En la **pirámide de pruebas**, relacione las capas superiores con *menor aislamiento, menor granularidad, ejecución más lenta y menos pruebas*. En los **cuadrantes de pruebas**, recuerde **Q1 = tecnología/apoyo**, **Q2 = negocio/apoyo**, **Q3 = negocio/crítica (incluida usabilidad)** y **Q4 = tecnología/crítica (humo + no funcionales excepto usabilidad)**.
:::
