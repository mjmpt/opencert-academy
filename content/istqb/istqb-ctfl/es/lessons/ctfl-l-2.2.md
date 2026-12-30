---
id: ctfl-l-2.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-2.2]
lang: es
title: "Niveles de prueba, tipos de prueba, pruebas de confirmación y pruebas de regresión"
summary: "Distingue los cinco niveles de prueba de CTFL v4.0.1, clasifica los cuatro tipos principales de prueba a través de los niveles y separa las pruebas de confirmación de las pruebas de regresión en flujos reales de CI y lanzamiento."
origin: ai-draft
sources:
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - integration test
      - system test
      - regression
      - hermetic
  - url: https://csrc.nist.gov/glossary/term/black_box_testing
    title: "Black Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - black box testing
      - functional
  - url: https://csrc.nist.gov/glossary/term/white_box_testing
    title: "White Box Testing (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - white box testing
      - internal
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Caída en temporada alta en PeakGear Commerce
PeakGear Commerce actualiza su microservicio de reserva de inventario antes de una campaña de rebajas de invierno. Todas las pruebas unitarias del desarrollador pasan, pero durante las pruebas de carga la tienda pierde el 12 % de los pedidos al comunicarse con la API externa del ERP del almacén. Los responsables desconcertados preguntan por qué "las pruebas pasaron" si el contrato de la API externa falló, si las pruebas de rendimiento pertenecen a las pruebas unitarias o de sistema y por qué el equipo sigue volviendo a ejecutar comprobaciones antiguas del pago tras corregir una sola línea del código de reservas. Separar **niveles de prueba**, **tipos de prueba**, **pruebas de confirmación** y **pruebas de regresión** aporta claridad inmediata.
:::

## Los cinco niveles de prueba de CTFL v4.0.1

Los **niveles de prueba** son grupos de actividades de prueba organizados y gestionados conjuntamente. Cada nivel opera como una fase o capa cohesionada con atributos diferenciados para evitar brechas o solapamientos innecesarios: **objeto de prueba, objetivos de prueba, base de prueba, defectos o fallos típicos, y enfoque o responsabilidades**. Tenga en cuenta que los niveles de prueba suelen **solaparse en el tiempo** (por ejemplo, las pruebas de componente y la planificación de pruebas de aceptación suelen ejecutarse simultáneamente en sprints ágiles).

De forma importante, **CTFL v4.0.1 define cinco niveles de prueba distintos** (dividiendo explícitamente las pruebas de integración en integración de componentes e integración de sistemas):

| Nivel de prueba | Objeto de prueba | Enfoque / objetivo principal | Base de prueba típica | Responsable típico |
|---|---|---|---|---|
| **1. Pruebas de componente** *(pruebas unitarias)* | Módulos, clases o funciones individuales de forma aislada | Verificar lógica interna, cálculos y manejo de errores; detectar defectos pronto | Diseño detallado, código, especificaciones de componente, modelos de datos | Desarrolladores (normalmente con frameworks unitarios y arneses) |
| **2. Pruebas de integración de componentes** *(integración unitaria)* | Interfaces e interacciones entre componentes internos | Encontrar desajustes de interfaz, errores de formato de datos y fallos de orden de llamada mediante estrategias descendente, ascendente o big-bang | Diseño de software o sistema, diagramas de secuencia, contratos internos de API | Desarrolladores (a menudo con mocks/stubs para vecinos) |
| **3. Pruebas de sistema** | El sistema o producto completo e integrado | Validar el comportamiento global de extremo a extremo, flujos funcionales y cualidades no funcionales en un entorno representativo | Especificaciones de sistema, historias de usuario, análisis de riesgos, arquitectura | Equipo de prueba independiente o QA integrado (puede simular subsistemas externos) |
| **4. Pruebas de integración de sistemas** | Interfaces entre el sistema bajo prueba y sistemas o servicios **externos** | Verificar intercambio real de datos entre sistemas, autenticación, reintentos y timeouts con ERP de terceros, pasarelas de pago o API de socios | Especificaciones de interfaz, esquemas OpenAPI/mensajes, SLA, protocolos de red | Equipo de prueba o especialistas en integración en entorno similar a producción |
| **5. Pruebas de aceptación** | Sistema completo visto desde perspectivas de usuario, negocio y operación | Validación y preparación para despliegue; generar confianza de las partes interesadas en que las necesidades están cubiertas | Procesos de negocio, necesidades de usuario, contratos, regulaciones, procedimientos operativos | Usuarios previstos, propietarios de producto, operaciones, clientes, reguladores |

### Subtipos de pruebas de aceptación

CTFL v4.0.1 destaca seis formas habituales de pruebas de aceptación según quién valide la preparación:

- **Pruebas de aceptación de usuario (UAT)**: usuarios reales o representativos del negocio verifican que los flujos diarios encajen con sus necesidades operativas.
- **Pruebas de aceptación operativa (OAT)**: equipos de operaciones/SRE validan copias de seguridad, recuperación ante desastres, conmutación por error, alertas de monitorización, tareas de mantenimiento y parches de seguridad.
- **Pruebas de aceptación contractual**: confirman que los entregables satisfacen criterios explícitos de aceptación redactados en un contrato de proveedor o cliente.
- **Pruebas de aceptación regulatoria**: demuestran cumplimiento de normas legales, sectoriales o de seguridad (por ejemplo, HIPAA, PCI DSS, normas de aviación).
- **Pruebas alfa**: realizadas por usuarios potenciales o existentes o por un grupo independiente en la **organización del desarrollador** antes del lanzamiento amplio.
- **Pruebas beta**: realizadas por clientes o usuarios externos en sus **propias ubicaciones** bajo condiciones del mundo real.

:::exam-lens Integración de componentes frente a integración de sistemas
Observe el **límite** en el enunciado de la pregunta. Probar llamadas entre dos clases internas de PeakGear (`OrderService` -> `DiscountCalculator`) corresponde a **pruebas de integración de componentes**. Probar llamadas entre la plataforma comercial terminada de PeakGear y un ERP de almacén o procesador de pagos **externo** corresponde a **pruebas de integración de sistemas**.
:::

## Los cuatro tipos principales de prueba (y cómo cruzan niveles)

Mientras que los **niveles de prueba** definen *dónde y con qué alcance* se prueba, los **tipos de prueba** agrupan actividades de prueba orientadas a **características de calidad** concretas. La mayoría de los tipos de prueba pueden aplicarse en **cada nivel de prueba** (aunque algunos brillan más en niveles específicos, como la usabilidad a nivel de sistema o aceptación).

CTFL v4.0.1 abarca cuatro tipos principales de prueba:

1. **Pruebas funcionales**: evalúan *qué* debe hacer el software. Sus objetivos centrales son comprobar la **completitud funcional**, la **corrección funcional** y la **pertinencia funcional** (por ejemplo, verificar que PeakGear calcule correctamente los impuestos por estado y bloquee cantidades negativas).
2. **Pruebas no funcionales**: evalúan *qué tan bien* se comporta el software bajo condiciones realistas en lugar de solo comprobar si una función existe. Ejemplos incluyen eficiencia de rendimiento, fiabilidad, seguridad, usabilidad, compatibilidad, mantenibilidad y portabilidad (a menudo asociadas a las características de calidad de ISO/IEC 25010). La comprobación de PeakGear para soportar 5.000 compradores concurrentes en rebajas es una prueba no funcional.
3. **Pruebas de caja negra**: pruebas basadas en especificaciones que derivan casos a partir de **documentación externa** (requisitos, historias de usuario, especificaciones de API, flujos de usuario) **sin inspeccionar la estructura interna ni el código fuente**. Una refactorización interna no altera las expectativas de caja negra mientras los contratos externos permanezcan iguales.
4. **Pruebas de caja blanca**: pruebas basadas en estructura que derivan casos a partir de **detalles internos de implementación**, como ramas del código fuente, grafos de flujo de control, esquemas de base de datos o arquitectura del sistema. Medir si las pruebas unitarias cubren cada rama `if/else` de `DiscountCalculator` es una prueba de caja blanca.

### Combinar niveles y tipos en una matriz bidimensional

En ocasiones se confunden los tipos y los niveles de prueba como si fueran mutuamente excluyentes. En realidad, forman una **cuadrícula**:

| Nivel de prueba | Ejemplo funcional | Ejemplo no funcional | Ejemplo de caja negra | Ejemplo de caja blanca |
|---|---|---|---|---|
| **Componente** | La calculadora de impuestos devuelve 8 % para un código postal de muestra | Microbenchmark verifica que el bucle se ejecuta en menos de 1 ms | Valores límite extraídos de la documentación de la función | Lograr 100 % de cobertura de ramas en la lógica fiscal |
| **Sistema** | El comprador completa el pago con tarjeta guardada | Prueba de carga sostiene 5.000 RPS con p95 bajo 300 ms | Escenario de pago de extremo a extremo desde una historia de usuario | Comprobar en registros que se activó la ruta del disyuntor de reintento |
| **Aceptación** | El jefe de almacén aprueba el flujo de devolución masiva | Auditoría de accesibilidad con lector de pantalla supera WCAG | Lista de flujos de negocio ejecutada por usuarios de UAT | Rara vez se usa; normalmente se enfoca en el valor externo |

:::predict Un desarrollador inspecciona los bloques `catch` de una función interna de reintento de pagos y escribe pruebas específicamente para activar cada rama de manejo de errores manteniendo la latencia bajo 50 ms ante timeout. ¿Qué nivel de prueba y qué tipos de prueba se aplican?
**Pruebas de componente** (una sola función aislada). Combina **pruebas de caja blanca** (derivadas de la estructura interna de ramas `catch`) con **pruebas no funcionales** (presupuesto de latencia / eficiencia de rendimiento) y comportamiento **funcional** de manejo de errores.
:::

## Pruebas de confirmación frente a pruebas de regresión

Cada vez que se incorpora un cambio de código (ya sea para corregir un defecto o añadir una función), dos comprobaciones distintas relacionadas con cambios protegen la calidad del lanzamiento:

| Dimensión | Pruebas de confirmación *(reprueba)* | Pruebas de regresión |
|---|---|---|
| **Propósito principal** | Confirmar que el **defecto original realmente fue corregido** | Verificar que el cambio **no rompió partes sin modificar** del software ni sistemas conectados |
| **Qué pruebas se ejecutan** | La(s) prueba(s) exacta(s) que anteriormente **fallaron** (más cualquier prueba nueva que reproduzca el bug) | Pruebas previamente **aprobadas** que cubren áreas afectadas, dependencias compartidas y flujos críticos |
| **Alcance** | Reducido, centrado en el defecto resuelto concreto | Más amplio: abarca el componente modificado, módulos vecinos y a veces sistemas externos conectados |
| **Cuándo ayuda la automatización** | Útil si el bug se reproduce dentro de un script automatizado, aunque suele ejecutarse manualmente una vez para verificar | **Candidata ideal para automatización**: las suites se ejecutan repetidamente y crecen de forma continua entre versiones |
| **Papel del análisis de impacto** | Generalmente no es necesario (el defecto objetivo ya se conoce) | Crítico para elegir el subconjunto adecuado cuando ejecutar toda la suite en cada commit resulta demasiado lento |

En PeakGear Commerce, corregir el pedido perdido de reserva en el ERP activa **ambas**:
1. **Pruebas de confirmación**: volver a ejecutar el escenario exacto de timeout del ERP que perdió el 12 % de los pedidos y verificar que no se pierda ninguno.
2. **Pruebas de regresión**: ejecutar la suite automatizada más amplia que cubre totales de carrito, acumulación de promociones, cobro de pagos, correos de recibo y reposición de inventario para asegurar que el parche de reintento no generó reservas duplicadas ni ralentizó el pago.

:::warning Recuerde el Principio 5 ante suites de regresión crecientes
Las suites de regresión crecen de forma natural en cada lanzamiento, por lo que ejecutar cada prueba manualmente pronto resulta inviable. Automatice las pruebas de regresión estables y de alto valor en CI/CD (especialmente en DevOps) y utilice **análisis de impacto** junto con priorización por riesgos para enfocar ejecuciones más profundas allí donde los cambios recientes tienen un radio de impacto real.
:::

:::exam-lens Cuidado con el término "reprobar"
CTFL utiliza **pruebas de confirmación** (a veces llamadas coloquialmente repruebas o re-testing) estrictamente para verificar que la *corrección de un defecto conocido funcionó*. Comprobar si *otras funciones siguen funcionando* después de esa corrección siempre es **pruebas de regresión**. Si una pregunta describe volver a ejecutar una suite tras un parche de entorno o sistema operativo para comprobar efectos secundarios, se trata de **pruebas de regresión** (y forma parte de las pruebas de mantenimiento, que se tratan a continuación).
:::

## Mantener alineados niveles, tipos y pruebas de cambio

Una terminología clara elimina de inmediato la confusión en PeakGear: las pruebas unitarias permanecen enfocadas en lógica aislada y rápida (con alta precisión de caja blanca), las pruebas de integración de sistemas protegen explícitamente el contrato externo con el ERP, las pruebas no funcionales de carga miden la capacidad en temporada alta, las pruebas de aceptación confirman la preparación operativa real y los pipelines de CI ejecutan automáticamente pruebas de confirmación y de regresión en cada parche.
