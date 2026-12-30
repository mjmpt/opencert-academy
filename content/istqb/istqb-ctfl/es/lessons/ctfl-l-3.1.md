---
id: ctfl-l-3.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-3.1]
lang: es
title: "Fundamentos de las pruebas estáticas: productos de trabajo, valor y contraste con las pruebas dinámicas"
summary: "Reconoce qué productos de trabajo son adecuados para revisiones manuales y análisis estático automatizado, explica el valor económico y de calidad de las pruebas estáticas y distingue las pruebas estáticas de las pruebas dinámicas en el examen ISTQB CTFL v4.0."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Static Testing
  - url: https://owasp.org/www-community/Source_Code_Analysis_Tools
    title: "Source Code Analysis Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - static analysis
      - source code
      - false positive
  - url: https://owasp.org/www-community/Vulnerability_Scanning_Tools
    title: "Vulnerability Scanning Tools (OWASP)"
    checked: '2026-12-30'
    expect:
      - dynamic
      - automated
      - vulnerabilities
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Un defecto en una regla de facturación encontrado antes de escribir una sola línea de código
Durante el refinamiento del sprint para una plataforma regional de facturación, un tester lee el borrador de una historia de usuario sobre el redondeo del impuesto al valor agregado. Un párrafo indica que el impuesto se redondea hacia arriba en la mitad (half-up) por línea de artículo; una nota al pie especifica redondeo al par más cercano (half-even) en el total de la factura. Nadie ha escrito código de la aplicación ni ha levantado un entorno de prueba todavía. Detectar esa contradicción durante el refinamiento del backlog cuesta quince minutos de conversación en lugar de días de depuración por diferencias de centavos en disputa a través de miles de facturas en producción.
:::

## Qué define a las pruebas estáticas

Las pruebas estáticas evalúan un producto de trabajo de software sin ejecutar el software bajo prueba. En lugar de proporcionar entradas y observar salidas en tiempo de ejecución, los equipos inspeccionan los artefactos directamente mediante dos enfoques complementarios: examen manual (revisiones) y evaluación asistida por herramientas (análisis estático).

Las revisiones manuales dependen del juicio humano para evaluar claridad, exactitud, completitud, consistencia, legibilidad y facilidad de prueba. El análisis estático depende de herramientas automatizadas que analizan artefactos estructurados como código fuente, plantillas de infraestructura, esquemas de API o modelos formales frente a conjuntos de reglas. Los correctores ortográficos y analizadores de legibilidad también pertenecen al análisis estático porque examinan la estructura del documento automáticamente sin ejecutar un programa.

Las pruebas estáticas respaldan tanto la **verificación** (comprobar si el producto de trabajo cumple con los requisitos y estándares especificados) como la **validación** (comprobar si el producto de trabajo satisface las necesidades reales de las partes interesadas). Los testers suelen unirse a los propietarios del producto, analistas de negocio y desarrolladores durante el mapeo de ejemplos, la redacción colaborativa de historias y el refinamiento del backlog para verificar que los elementos del backlog cumplan la Definición de Preparado (Definition of Ready) del equipo e incluyan criterios de aceptación comprobables antes de comenzar a programar.

En los flujos de entrega modernos, el análisis estático se ejecuta automáticamente dentro de los procesos de integración continua (CI) en cada pull request. Los equipos configuran linters, verificadores de tipos, analizadores de complejidad y escáneres de pruebas estáticas de seguridad de aplicaciones (SAST) para señalar defectos, problemas de mantenibilidad y debilidades de seguridad de inmediato al confirmar código.

## Productos de trabajo examinables mediante pruebas estáticas (FL-3.1.1)

Casi cualquier producto de trabajo legible puede someterse a pruebas estáticas, aunque las revisiones manuales y el análisis estático automatizado imponen requisitos previos distintos sobre el formato del artefacto. Las revisiones se aplican a prácticamente cualquier artefacto que una persona pueda leer e interpretar. El análisis estático requiere una estructura formal o sintaxis que las reglas de software puedan analizar de manera confiable.

| Producto de trabajo | ¿Adecuado para revisión manual? | ¿Adecuado para análisis estático? | Defectos típicos descubiertos |
|---|---|---|---|
| Especificaciones de requisitos e historias de usuario | Sí | Limitado (legibilidad, ortografía, reglas de formato) | Ambigüedades, contradicciones, criterios de aceptación faltantes, afirmaciones no comprobables |
| Código fuente y código de pruebas unitarias | Sí | Sí (linters, SAST, verificadores de tipos) | Variables no declaradas, código inalcanzable, alta complejidad, puntos de inyección |
| Modelos de arquitectura y diseño | Sí | Sí (si se expresan en sintaxis de modelado formal) | Modularización deficiente, esquemas de datos ineficientes, contratos de interfaz rotos |
| Planes de prueba, casos de prueba y cartas de prueba (test charters) | Sí | Limitado (cumplimiento de plantillas, gramática) | Falta de cobertura de la base de prueba, resultados esperados poco claros, casos duplicados |
| Elementos del backlog de producto y contratos | Sí | Limitado (ortografía, linting estructural) | Brechas de alcance, obligaciones legales o de SLA en conflicto, suposiciones poco realistas |
| Ejecutables compilados de terceros | No (difíciles de interpretar) | Generalmente no (a menudo prohibido por términos legales o de licencia) | No son objetivos apropiados para pruebas estáticas estándar |
| Cargas cifradas sin procesar o binarios opacos | No | No | Carecen de legibilidad humana y de análisis estructural permitido |

Cuando una pregunta del examen pregunte si un documento específico puede probarse estáticamente, aplica un filtro de dos partes. Primero, ¿puede una parte interesada con conocimiento leerlo y evaluarlo? Si la respuesta es sí, es revisable. Segundo, ¿sigue una sintaxis formal que un analizador pueda inspeccionar legalmente? Si la respuesta es sí, también aplica el análisis estático. Los ejecutables opacos de terceros fallan ambas pruebas porque las personas no pueden leerlos fácilmente y los acuerdos de licencia suelen prohibir la ingeniería inversa o la inspección con herramientas.

:::predict Un equipo hereda un SDK de pagos de terceros sin mantenimiento distribuido únicamente como una biblioteca binaria firmada con un estricto acuerdo de licencia de usuario final que prohíbe la descompilación. ¿Qué técnica de pruebas estáticas debe aplicar al SDK en sí?
Ni la revisión manual ni el análisis estático son apropiados para el binario de terceros en sí. Los revisores humanos no pueden interpretar de manera confiable código máquina compilado, y los términos legales prohíben descompilar o analizar el binario. En su lugar, el equipo debe probar estáticamente su propio código envolvente (wrapper) y sus contratos de integración mientras aplica pruebas dinámicas (como pruebas de integración y de contrato de API) contra el SDK en tiempo de ejecución.
:::

## El valor práctico de las pruebas estáticas (FL-3.1.2)

Los equipos a veces dudan en programar revisiones formales o mantener reglas de análisis estático porque esas actividades consumen horas visibles de ingeniería por adelantado. Sin embargo, en proyectos reales, las pruebas estáticas suelen producir ahorros netos sustanciales en cronograma, número de defectos y esfuerzo de mantenimiento.

Cinco beneficios fundamentales explican por qué las pruebas estáticas compensan su inversión:

1. **Detección temprana de defectos en el SDLC**: Las revisiones detectan requisitos defectuosos, diseños erróneos y criterios de aceptación vagos mucho antes de que exista código. Esto aplica directamente el principio fundamental de las pruebas tempranas, evitando que los defectos se propaguen a la implementación y a los artefactos de prueba posteriores.
2. **Detección de defectos invisibles para las pruebas dinámicas**: Ejecutar un programa no puede exponer defectos dentro de documentos no ejecutables como contratos o diagramas de arquitectura. Incluso en código ejecutable, a las pruebas dinámicas les cuesta detectar ramas muertas o inalcanzables, desviaciones de los estándares de codificación o patrones arquitectónicos que no se implementaron como se diseñaron.
3. **Evaluación de la calidad y mayor confianza**: Las partes interesadas revisan las especificaciones para confirmar que el texto refleja lo que los usuarios realmente necesitan, no solo lo que alguien supuso. Superar comprobaciones estáticas limpias genera confianza tanto en los requisitos como en el código antes de reservar entornos de sistema costosos.
4. **Entendimiento compartido y comunicación más sólida**: Involucrar a diversos roles (desarrolladores, testers, analistas de negocio, ingenieros de operaciones y especialistas en seguridad) en las revisiones crea un vocabulario común y expone suposiciones ocultas de forma temprana.
5. **Menor costo total del proyecto y menos retrabajo**: Aunque realizar revisiones requiere tiempo por adelantado, corregir una ambigüedad durante el refinamiento toma minutos en comparación con reescribir servicios integrados, migrar datos dañados y volver a probar después de las pruebas de sistema. El análisis estático automatizado también encuentra defectos de codificación específicos más rápido y con menos esfuerzo que escribir conjuntos completos de pruebas dinámicas.

:::warning Las alertas de análisis estático todavía requieren triaje humano
Las herramientas automatizadas de análisis estático suelen informar **falsos positivos**, señalando patrones de código que parecen riesgosos sintácticamente aunque el contexto de ejecución los hace seguros. Tratar cada advertencia como un bloqueador automático de lanzamiento sin triaje entrena a los desarrolladores para ignorar la herramienta por completo. Los equipos deben ajustar los conjuntos de reglas, establecer una línea base para hallazgos heredados y centrar la revisión humana en las categorías de alta severidad.
:::

## Pruebas estáticas frente a pruebas dinámicas (FL-3.1.3)

Las pruebas estáticas y las pruebas dinámicas comparten un objetivo común: encontrar defectos y mejorar la calidad del software. Son **complementarias**, no intercambiables. Una estrategia de calidad madura combina ambas porque cada técnica sobresale al exponer diferentes clases de problemas.

| Dimensión | Pruebas estáticas | Pruebas dinámicas |
|---|---|---|
| **¿Requiere ejecución?** | No; el producto de trabajo nunca se ejecuta | Sí; el software debe compilarse, desplegarse o ejecutarse |
| **Cómo surgen los defectos** | Encuentran defectos directamente en el artefacto | Provocan fallos; la depuración posterior localiza el defecto subyacente |
| **Alcance de artefactos** | Productos de trabajo ejecutables y no ejecutables | Únicamente software ejecutable |
| **Rutas difíciles de alcanzar** | Inspeccionan fácilmente manejadores de errores poco frecuentes y código muerto | Requieren entradas de prueba y estados de entorno específicos para alcanzar las rutas |
| **Características de calidad medidas** | Cualidades ajenas a la ejecución (legibilidad, mantenibilidad, complejidad, cumplimiento de estándares) | Cualidades en tiempo de ejecución (eficiencia de desempeño, consumo de memoria, concurrencia real, usabilidad) |
| **Entradas principales necesarias** | Producto de trabajo, estándares, listas de comprobación, reglas de análisis | Compilación ejecutable, entorno de prueba, datos de prueba, casos de prueba |

Entender lo que las pruebas estáticas encuentran **directamente** frente a lo que las pruebas dinámicas revelan **indirectamente** es un punto frecuente de confusión. Cuando un revisor lee `if (discount > 100)` y detecta un fallo lógico, ha identificado el defecto en sí. Cuando una prueba automatizada de extremo a extremo aplica un cupón y recibe un total de factura negativo, la prueba observa un **fallo**. Luego, un ingeniero debe depurar el sistema para rastrear ese fallo hasta el defecto responsable.

### Tipos de defectos más fáciles o económicos de encontrar de forma estática

El programa de estudios CTFL v4.0 destaca categorías específicas de defectos donde las pruebas estáticas superan a las pruebas dinámicas en velocidad, confiabilidad o cobertura:

- **Defectos de requisitos**: Contradicciones, ambigüedades, omisiones, duplicaciones, inexactitudes e inconsistencias en historias de usuario y especificaciones.
- **Defectos de diseño**: Modularización deficiente, acoplamiento fuerte, dependencias circulares o estructuras de base de datos ineficientes visibles en diagramas y esquemas.
- **Defectos específicos de codificación**: Variables no definidas o no declaradas, código inalcanzable, bloques de lógica duplicados y complejidad ciclomática excesiva.
- **Desviaciones de estándares**: Incumplimientos de convenciones de nomenclatura, pautas de formato, plantillas de documentación o patrones obligatorios de API.
- **Especificaciones de interfaz incorrectas**: Número de parámetros no coincidente, tipos de datos incompatibles u orden invertido de argumentos entre invocador e invocado.
- **Ciertas vulnerabilidades de seguridad**: Patrones estáticos como desbordamientos de búfer, secretos codificados de forma rígida, concatenación de cadenas SQL o llamadas inseguras de deserialización.
- **Brechas de cobertura de la base de prueba**: Casos de prueba faltantes para un criterio de aceptación declarado, cláusula regulatoria o condición límite descubiertos durante la revisión del testware.

Las pruebas dinámicas siguen siendo indispensables para validar el comportamiento en tiempo de ejecución bajo carga realista, confirmar el bloqueo de la base de datos bajo tráfico concurrente, medir latencia, verificar el renderizado del navegador y ejercitar integraciones externas de terceros donde el código fuente no está disponible.

### Combinación de ambos enfoques en un mismo flujo de trabajo

Considera un pull request que introduce un bucle de reintento para una API externa de impuestos. El análisis estático automatizado señala de inmediato un tiempo de espera de respaldo codificado de forma rígida, un bloque `catch` inalcanzable y una variable de excepción sin registrar. Un revisor humano detecta una brecha en la especificación: la lógica de reintento ignora los encabezados HTTP `429 Retry-After`. Una vez corregido, las pruebas dinámicas de integración levantan una API simulada que devuelve `429`, `503` y respuestas lentas para confirmar que los retrasos reales de retroceso permanecen dentro de los límites del SLA. Ninguna técnica por sí sola detecta los cuatro defectos de manera eficiente.

:::exam-lens Reconocer la redacción estática frente a la dinámica en CTFL v4.0
Las preguntas del examen para **FL-3.1.1** a **FL-3.1.3** suelen describir un defecto o una actividad y pedir que la clasifiques:
- Palabras clave como *código inalcanzable*, *violación de estándar de codificación*, *requisito ambiguo*, *encontrado directamente*, *documento no ejecutable* y *mantenibilidad* apuntan a **pruebas estáticas**.
- Palabras clave como *fallo en tiempo de ejecución*, *tiempo de respuesta*, *carga*, *caso de prueba ejecutado* y *requiere depuración para localizar el defecto* apuntan a **pruebas dinámicas**.
- Recuerda que **las pruebas estáticas detectan defectos directamente**, mientras que **las pruebas dinámicas producen fallos** que deben analizarse para localizar los defectos subyacentes.
- Recuerda que las revisiones requieren únicamente interpretabilidad humana, mientras que el análisis estático requiere una sintaxis formal y permiso legal para inspeccionar el artefacto.
:::

## Lista de comprobación práctica para adoptar pruebas estáticas

Los equipos que comienzan desde cero pueden introducir pruebas estáticas en pasos ligeros sin frenar la entrega:

- Activa reglas automatizadas de formato, linting y SAST dentro de CI para que las comprobaciones básicas de sintaxis y seguridad se ejecuten continuamente antes de invertir tiempo de revisión humana.
- Agrega una comprobación rápida de requisitos de cinco minutos durante el refinamiento del backlog para detectar contradicciones, casos negativos faltantes y redacciones no comprobables de forma temprana.
- Mantén las diferencias (diffs) de los pull requests lo suficientemente pequeñas para que los revisores puedan evaluar cuidadosamente la lógica y los contratos de interfaz en lugar de hojear cientos de líneas.
- Combina los hallazgos estáticos con pruebas dinámicas específicas siempre que el tiempo de ejecución, la concurrencia, los servicios externos o los flujos de usuario determinen la corrección.
