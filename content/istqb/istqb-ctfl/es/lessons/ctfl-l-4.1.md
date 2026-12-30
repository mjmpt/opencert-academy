---
id: ctfl-l-4.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-4.1]
lang: es
title: "Panorama de las técnicas de prueba: categorías de caja negra, caja blanca y basadas en la experiencia"
summary: "Comprende cómo las técnicas sistemáticas de prueba guían el análisis y el diseño de pruebas, distingue las categorías de caja negra, caja blanca y basadas en la experiencia, y elige la combinación adecuada de técnicas para cualquier contexto de proyecto."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Test Analysis
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White box testing glossary term (NIST CSRC)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert: { by: '', date: '' }
  second: { by: '', date: '' }
status: draft
---

:::brief Probar una calculadora hipotecaria con conjeturas frente a estructura
Un equipo fintech lanza una calculadora de capacidad hipotecaria que acepta ingresos del solicitante, puntaje crediticio, porcentaje de cuota inicial, plazo del préstamo y tipo de propiedad. Probar cada combinación posible de entradas numéricas es matemáticamente imposible. Hacer clics sin orden cubre algunos caminos principales y pasa por alto un caso límite donde los préstamos sin cuota inicial para veteranos chocan con un umbral máximo de relación deuda-ingresos. Las técnicas sistemáticas de prueba reemplazan las conjeturas a ciegas por un conjunto compacto y defendible de casos de prueba vinculado directamente a elementos de cobertura medibles.
:::

## Por qué existen las técnicas sistemáticas de prueba

Las pruebas exhaustivas son imposibles para el software no trivial. Las técnicas de prueba ayudan a los testers a resolver dos problemas centrales de manera disciplinada y repetible:

- **Análisis de prueba ("qué probar")**: Extraer **condiciones de prueba** comprobables y definir **elementos de cobertura** explícitos a partir de la base de prueba o del diseño interno.
- **Diseño de prueba ("cómo probar")**: Seleccionar **datos de prueba** concretos y ensamblar un conjunto relativamente pequeño pero suficiente de **casos de prueba** que ejerciten esos elementos de cobertura.

En lugar de inventar cincuenta escenarios aleatorios que verifiquen la misma regla mientras dejan otra rama sin tocar, una técnica estructurada elimina la redundancia y ofrece a los equipos una métrica clara de parada llamada **cobertura**: el porcentaje de elementos de cobertura identificados que fueron ejercitados por un conjunto de pruebas.

El estándar **ISO/IEC/IEEE 29119-4** cataloga técnicas formales de prueba de software en la industria. El programa de estudios CTFL v4.0 organiza las técnicas fundamentales en tres categorías complementarias: **caja negra**, **caja blanca** y **basadas en la experiencia** (seguidas de enfoques basados en la colaboración centrados en prevenir defectos antes de escribir código).

## Comparación de las tres categorías de técnicas de prueba (FL-4.1.1)

Cada categoría observa el objeto de prueba a través de una lente distinta, depende de artefactos diferentes y expone clases distintas de defectos.

| Característica | Caja negra (basada en la especificación) | Caja blanca (basada en la estructura) | Basada en la experiencia |
|---|---|---|---|
| **Base principal** | Comportamiento externo especificado (requisitos, historias de usuario, especificaciones de API, modelos) | Estructura interna y procesamiento (código fuente, flujo de control, arquitectura) | Conocimiento del tester, intuición del dominio, defectos históricos y habilidad investigativa |
| **¿Referencia la implementación interna?** | No | Sí | No es estrictamente obligatorio; puede inspeccionar indicios externos o internos |
| **Cuándo pueden crearse las pruebas** | Tan pronto existan especificaciones o requisitos (temprano en el SDLC) | Solo después de que exista el diseño interno o el código fuente | En cualquier momento; especialmente valiosa bajo plazos ajustados o documentación escasa |
| **Resiliencia ante refactorización** | Alta; las pruebas siguen siendo válidas si el código cambia mientras el comportamiento requerido permanece constante | Menor; la reestructuración interna o los cambios de ramas suelen requerir actualizar pruebas | Moderada; depende de la adaptación humana y del aprendizaje continuo de defectos |
| **¿Medida objetiva de cobertura?** | Sí (particiones, límites, reglas de decisión, estados/transiciones) | Sí (sentencias, ramas, rutas) | Limitada (elementos de lista de comprobación, finalización de cartas de prueba, notas de sesión) |
| **Punto ciego** | Ramas defensivas no implementadas o no documentadas y código muerto | Defectos de omisión (requisitos que los desarrolladores olvidaron programar) | Depende en gran medida de la habilidad individual del tester; más difícil de repetir de manera idéntica |
| **Técnicas CTFL v4.0** | Partición de equivalencia, análisis de valores límite, tablas de decisión, transiciones de estado | Pruebas de sentencias, pruebas de ramas | Predicción de errores, pruebas exploratorias, pruebas basadas en listas de comprobación |

### Técnicas de prueba de caja negra (basadas en la especificación)

Las técnicas de caja negra derivan pruebas estrictamente a partir del **comportamiento especificado** del objeto de prueba, sin observar su código ni su arquitectura interna. Dado que las pruebas dependen únicamente de entradas, precondiciones y resultados externos esperados, siguen siendo valiosas incluso cuando los desarrolladores reescriben por completo la implementación subyacente. Por ejemplo, reemplazar un módulo heredado de precios en Python por un servicio compilado en Rust mantiene válida cada prueba de partición de equivalencia, valor límite y tabla de decisión mientras las reglas de negocio de precios no cambien.

Como las pruebas de caja negra solo necesitan una especificación clara, los equipos pueden diseñarlas de forma temprana en el SDLC, incluso antes de que comience la programación. Esto apoya directamente las prácticas de desplazamiento hacia la izquierda (shift-left) y el desarrollo orientado a pruebas (test-first).

### Técnicas de prueba de caja blanca (basadas en la estructura)

Las técnicas de caja blanca derivan pruebas analizando la **estructura interna y el procesamiento** del objeto de prueba. Algunos ejemplos son los grafos de flujo de control dentro de funciones, ramas condicionales, bucles y flujos de datos internos. Como estas técnicas requieren saber cómo está estructurado internamente el software, las pruebas solo pueden diseñarse después de que exista el diseño o la implementación.

Su principal fortaleza es la completitud respecto a lo que realmente se construyó: las comprobaciones de cobertura de caja blanca exponen ramas muertas, manejadores de respaldo poco visibles y rutas de error no ejercitadas incluso cuando los documentos de requisitos son vagos o están desactualizados. Su punto ciego correspondiente son los **defectos de omisión**: si un desarrollador olvida por completo implementar un descuento de fidelidad requerido, un 100% de cobertura de ramas en el código existente seguirá mostrándose en verde porque el código faltante simplemente no existe para medirse.

### Técnicas de prueba basadas en la experiencia

Las técnicas basadas en la experiencia aprovechan el **conocimiento, la intuición y el reconocimiento de patrones** de testers capacitados. Los testers se basan en cómo se comportó históricamente la aplicación, los errores comunes que cometen los desarrolladores en un lenguaje dado y los modos de fallo observados en sistemas similares.

Debido a que su eficacia depende en gran medida de la pericia del tester, las técnicas basadas en la experiencia son menos repetibles que los métodos formales de caja negra o caja blanca. Aun así, descubren de forma constante errores sutiles e inesperados que los modelos formales pasan por alto, como caracteres Unicode inusuales, condiciones de carrera por doble clic, corrupción al usar el botón de retroceso del navegador o mensajes de error confusos. **Complementan**, en lugar de reemplazar, las pruebas basadas en especificación y en estructura.

:::predict Un microservicio de pagos se refactoriza internamente para reemplazar bucles anidados por una biblioteca de flujos (streaming), mientras el contrato de API permanece idéntico. ¿Qué categoría de pruebas existentes sigue siendo directamente utilizable sin reescribirse?
Las **pruebas de caja negra** siguen siendo directamente utilizables porque dependen únicamente del comportamiento externo especificado y no de la implementación interna. Por el contrario, las pruebas de caja blanca estrechamente vinculadas a la estructura interna del código o a funciones privadas simuladas (mocks) suelen requerir actualizaciones después de la refactorización, y la cobertura debe volver a medirse sobre el nuevo flujo de control.
:::

## Cómo elegir y combinar técnicas según el contexto

Ninguna técnica individual se ajusta a todos los riesgos o artefactos. Los testers experimentados combinan técnicas en capas según la información disponible, los riesgos predominantes y la fase de entrega.

| Escenario de proyecto | Mejor categoría principal | Técnica(s) complementaria(s) | Por qué funciona esta combinación |
|---|---|---|---|
| Motor de descuentos de caja bien documentado | **Caja negra** (tablas de decisión, EP, BVA) | **Caja blanca** (cobertura de ramas) + **predicción de errores** | Las reglas de decisión cubren combinaciones, BVA detecta umbrales desplazados en uno, la cobertura de ramas expone código defensivo oculto y la predicción de errores prueba cupones caducados |
| Biblioteca utilitaria heredada con documentación obsoleta y ramificaciones complejas | **Caja blanca** (pruebas de sentencias y ramas) | **Pruebas exploratorias** | La caja blanca crea una red de seguridad objetiva sobre las rutas reales del código; las pruebas exploratorias indagan escenarios de uso reales |
| Prototipo nuevo de interfaz de consumidor con plazo ajustado y especificaciones escasas | **Basadas en la experiencia** (exploratorias y listas de comprobación) | **Caja negra** ligera (EP en formularios clave) | El aprendizaje y las pruebas simultáneos encuentran problemas de usabilidad y flujo de alto impacto sin esperar especificaciones extensas |
| Controlador de estados de dispositivo médico crítico para la seguridad | **Caja negra** (pruebas de transición de estado, todas las transiciones) | **Caja blanca** (cobertura estricta de ramas/rutas) | Verifica las secuencias de estado requeridas, comprueba transiciones inválidas de forma segura y confirma cero lógica de seguridad sin ejercitar |
| Validador de entrada de API REST de alto volumen | **Caja negra** (EP y BVA de 3 valores) | **Ataques de fallos** (inyección, cargas excesivas) | Las pruebas sistemáticas de rangos verifican el cumplimiento del contrato mientras los ataques de fallos evalúan la resiliencia de seguridad |

### Factores que guían la selección de técnicas

Al decidir cuánto tiempo invertir en cada categoría en un proyecto real, pondera estos factores prácticos:

- **Tipo y criticidad del componente**: Las funcionalidades regulatorias, financieras y críticas para la seguridad exigen modelos rigurosos de caja negra combinados con objetivos medibles de cobertura de caja blanca.
- **Calidad y disponibilidad de la base de prueba**: Especificaciones completas y sin ambigüedades respaldan tablas de decisión, modelos de estado y BVA. Especificaciones escasas orientan a los equipos hacia pruebas exploratorias, listas de comprobación y talleres colaborativos.
- **Acceso al código fuente y al diseño**: Los binarios cerrados de proveedores restringen a los equipos a enfoques de caja negra y basados en la experiencia; el código interno habilita herramientas de cobertura de caja blanca.
- **Conocimiento y habilidades del equipo**: El modelado formal requiere capacitación, mientras que las pruebas exploratorias dependen de sólido conocimiento del dominio, curiosidad y capacidad analítica.
- **Fase del SDLC y presión de tiempo**: La planificación temprana favorece el diseño de caja negra; las pruebas unitarias favorecen comprobaciones de caja blanca; las ventanas de lanzamiento ajustadas requieren listas de comprobación priorizadas por riesgo y cartas exploratorias acotadas en el tiempo.
- **Tipos de defectos comunes esperados**: Los errores por desplazamiento en uno (off-by-one) apuntan a BVA; las combinaciones complejas de negocio apuntan a tablas de decisión; los fallos de ciclo de vida apuntan a transiciones de estado; la recuperación de errores omitida apunta a cobertura de ramas y ataques de fallos.

:::warning Una alta cobertura en una sola categoría no demuestra bajo riesgo
Alcanzar el 100% de cobertura de partición de equivalencia indica que cada clase de entrada se muestreó una vez, pero no dice nada sobre precisión en los límites, interacciones entre múltiples parámetros ni rutas internas ocultas del código. A la inversa, un 100% de cobertura de ramas no garantiza nada sobre requisitos faltantes. Combina categorías deliberadamente para que cada una compense los puntos ciegos de las demás.
:::

:::exam-lens Distinciones fundamentales para CTFL v4.0 FL-4.1.1
- **Caja negra = basada en la especificación**: Basada en el *comportamiento especificado*, independiente de la *implementación interna*. Sobrevive a la refactorización del código si el comportamiento no cambia.
- **Caja blanca = basada en la estructura**: Basada en la *estructura interna y el procesamiento*. Requiere que el diseño o el código existan primero. No puede revelar automáticamente requisitos faltantes (defectos de omisión).
- **Basada en la experiencia**: Depende fuertemente del *conocimiento y habilidad del tester*. Siempre es **complementaria** a las técnicas de caja negra y caja blanca, no un reemplazo completo para necesidades de cobertura regulada.
- **Análisis de prueba frente a diseño de prueba**: El análisis de prueba responde **qué probar** (condiciones de prueba); el diseño de prueba responde **cómo probar** (casos de prueba, datos de prueba, elementos de cobertura).
:::

## Combinando las tres perspectivas en una misma funcionalidad

Volvamos a la calculadora hipotecaria del caso inicial. Aplicar las tres categorías crea un conjunto compacto y de alto valor en lugar de cientos de clics improvisados:

1. **Caja negra**: Particiona los ingresos del solicitante, puntaje crediticio y plazo del préstamo (EP); verifica umbrales exactos como puntaje crediticio 619/620/621 (BVA); mapea el tipo de propiedad frente a las reglas de elegibilidad de cuota inicial (tabla de decisión).
2. **Caja blanca**: Ejecuta herramientas de cobertura en el módulo de amortización durante las pruebas unitarias para verificar que cada rama se ejercite, incluido el manejo de interés cero y los ajustes de depósito en garantía en años bisiestos.
3. **Basada en la experiencia**: Ejecuta una sesión exploratoria de 45 minutos probando la actualización del navegador a mitad de la solicitud, símbolos de moneda pegados, comas decimales internacionales y tasas de interés obsoletas en caché.

Cada capa descubre fallos que las otras dos dejan pasar, convirtiendo un tiempo finito de pruebas en una confianza amplia y medible.
