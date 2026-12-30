---
id: ctfl-l-1.3
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.3]
lang: es
title: "Los siete principios de las pruebas en decisiones reales de ingeniería"
summary: "Aplica los siete principios de las pruebas de CTFL v4.0.1 a dilemas prácticos de lanzamiento, desde evitar la trampa de las pruebas exhaustivas hasta detectar la falacia de la ausencia de defectos."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
  - url: https://sre.google/sre-book/testing-reliability/
    title: "Testing for Reliability (Google SRE Book)"
    checked: '2026-12-30'
    expect:
      - unit test
      - regression
      - release
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "Risk Management (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - risk management
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Bloqueo en la preparación del lanzamiento de ParcelFlow
ParcelFlow lanza el próximo viernes un motor de tarifas de transporte multitransportista. Un vicepresidente exige una "garantía del 100 % de que no quedan bugs", un líder de QA pide volver a ejecutar exactamente las mismas 300 pruebas de humo manuales utilizadas durante los últimos 18 meses y un product manager celebra un gestor de defectos vacío aunque tres almacenes piloto se quejan de que la nueva pantalla de etiquetas obliga a realizar el doble de escaneos por palé. Cada argumento en esa sala de reuniones infringe uno de los siete principios fundamentales de las pruebas.
:::

## Por qué siete pautas generales rigen toda estrategia de prueba

Décadas de entrega de software destilaron siete reglas prácticas que siguen siendo válidas en sistemas secuenciales, ágiles, DevOps, embebidos y web. No son procedimientos rígidos ni listas de comprobación para una sola herramienta; son barandillas que evitan que los equipos desperdicien esfuerzo en garantías imposibles o hábitos obsoletos. En el examen CTFL v4.0, espere preguntas de escenario que describan una decisión realista de equipo y pregunten qué principio se ilustra o se infringe.

| # | Principio de CTFL v4.0.1 | Qué significa operativamente | Error común al ignorarlo |
|---|---|---|---|
| 1 | **Las pruebas demuestran la presencia de defectos, no su ausencia** | Las pruebas aprobadas reducen el riesgo; nunca prueban la perfección | Prometer a las partes interesadas "cero bugs" tras una suite en verde |
| 2 | **Las pruebas exhaustivas son imposibles** | Probar cada combinación de entradas y rutas es inviable salvo en casos triviales | Pasar semanas enumerando combinaciones triviales mientras se omiten flujos de alto riesgo |
| 3 | **Las pruebas tempranas ahorran tiempo y dinero** | Empezar pronto las pruebas estáticas y dinámicas evita costosos retrabajos aguas abajo | Esperar al congelamiento final en staging para revisar requisitos |
| 4 | **Los defectos se agrupan** | Un pequeño subconjunto de módulos suele concentrar la mayoría de defectos o fallos | Repartir las horas de prueba por igual entre componentes frágiles y de bajo riesgo |
| 5 | **Las pruebas se desgastan** | Repetir pruebas idénticas pierde eficacia para encontrar defectos **nuevos** | Ejecutar el mismo paquete de regresión sin cambios esperando que aparezcan bugs nuevos |
| 6 | **Las pruebas dependen del contexto** | La estrategia cambia según riesgo, dominio, SDLC, regulación y estructura del equipo | Copiar y pegar un protocolo médico de pruebas en un prototipo interno |
| 7 | **Falacia de la ausencia de defectos** | Un software sin defectos que cumple especificaciones aún puede fallar ante necesidades reales o metas de negocio | Omitir la validación porque todos los casos de prueba de requisitos pasaron |

## Desglose de los principios 1 al 4

### 1. Las pruebas demuestran la presencia de defectos, no su ausencia

Si la suite de ParcelFlow informa 42 fallos, tiene una prueba sólida de que existen defectos. Si informa cero fallos, ha **reducido la probabilidad** de que permanezcan defectos importantes sin descubrir, pero sigue sin poder demostrar matemáticamente que no existen defectos. Una entrada no probada, una condición de carrera o un caso límite de la API de un transportista aún puede fallar tras el lanzamiento. Los informes de prueba responsables comunican el riesgo restante y el alcance de la cobertura en lugar de certeza absoluta.

### 2. Las pruebas exhaustivas son imposibles

Incluso un modesto formulario de cotización de envíos con 10 campos (peso, dimensiones, código postal de origen, código postal de destino, transportista, nivel de servicio, valor asegurado, indicador de mercancía peligrosa, indicador residencial y franja de recogida) genera miles de millones de combinaciones. Intentar cada permutación, secuencia temporal y estado de red es inviable fuera de ejemplos triviales de libro de texto. En su lugar, los equipos enfocan su esfuerzo limitado usando **técnicas de prueba** (partición de equivalencia, análisis de valores límite, tablas de decisión), **priorización de pruebas** y **pruebas basadas en riesgos** para ejecutar primero los escenarios de mayor impacto.

### 3. Las pruebas tempranas ahorran tiempo y dinero

Una regla aduanera ausente detectada durante una sesión de refinamiento de backlog de 20 minutos se aclara en cuestión de minutos. Si nadie la detecta hasta las pruebas de integración de sistema, los ingenieros deben reescribir columnas de base de datos, microservicios de precios, pantallas de interfaz, documentación de API y casos de prueba automatizados. Iniciar tanto las **pruebas estáticas** (revisiones, análisis estático) como las **pruebas dinámicas** (comprobaciones unitarias, prototipos tempranos) lo antes posible reduce el coste de calidad al impedir que los defectos iniciales se propaguen a productos de trabajo derivados.

### 4. Los defectos se agrupan

El historial operativo ilustra de forma consistente el **principio de Pareto**: una pequeña fracción de módulos contiene la mayoría de los defectos o provoca la mayoría de los incidentes de producción. En ParcelFlow, el adaptador heredado de tarifas de transportistas (parcheado 19 veces en seis meses por cuatro contratistas distintos) produce sistemáticamente cuatro veces más errores que la pantalla estática de consulta de direcciones de almacén. Tanto los **grupos de defectos previstos** (código complejo, refactorizado recientemente o muy acoplado) como los **grupos de defectos observados** (focos históricos de incidentes) sirven como entradas clave para las pruebas basadas en riesgos.

:::exam-lens Atención al quinto principio renombrado
En las guías de estudio antiguas de CTFL v3.1, el Principio 5 se llamaba "la paradoja del pesticida". En **CTFL v4.0.1**, el programa de estudios lo renombra como **"Las pruebas se desgastan."** Espere esta redacción actualizada en el examen y recuerde su matiz exacto: las pruebas sin cambios siguen aportando valor para la comprobación automatizada de regresión.
:::

## Desglose de los principios 5 al 7

### 5. Las pruebas se desgastan

Así como los insectos se adaptan al mismo pesticida, el código se endurece rápidamente frente a un conjunto fijo de pruebas. Después de que ParcelFlow ejecute las mismas 300 pruebas de humo manuales durante 18 meses, cada error que esas entradas concretas podían exponer ya ha sido corregido. Repetirlas sin cambios deja de descubrir defectos **nuevos**. Los equipos combaten el desgaste de las pruebas revisando y actualizando periódicamente los casos de prueba, rotando datos de prueba, añadiendo nuevas cartas exploratorias y escribiendo pruebas para características recién modificadas y escenarios reportados por clientes.

Existe una excepción importante: las **pruebas de regresión automatizadas** repiten intencionalmente pruebas existentes para verificar que cambios recientes en el código no hayan roto funcionalidades que antes funcionaban. Así, repetir pruebas sigue siendo beneficioso cuando el objetivo es la protección contra regresiones y no la búsqueda de defectos inéditos.

### 6. Las pruebas dependen del contexto

Ningún plan de prueba universal sirve para todos los proyectos. Probar un módulo de control de vuelo de aviónica requiere trazabilidad estricta, revisiones formales, evidencia de aceptación regulatoria y alta independencia del tester. Probar un micrositio de marketing de fin de semana exige comprobaciones ligeras de diseño adaptable, validación de enlaces, verificación de analítica y pruebas exploratorias rápidas. El riesgo, las normas de cumplimiento, la arquitectura, las habilidades del equipo, el presupuesto y el modelo SDLC definen qué significa hacer "buenas pruebas" en cada entorno.

### 7. Falacia de la ausencia de defectos

Imagine que ParcelFlow corrige cada defecto registrado en Jira y supera el 100 % de los criterios de aceptación redactados a partir de los requisitos originales. ¿Podría fracasar igualmente el lanzamiento? Sí. Si los requisitos obligaran a los operarios de almacén a escanear cada palé dos veces en lugar de una, o si omitieran una función de manifiesto por lotes instantáneo que ya ofrece la competencia, el producto triunfa en **verificación** pero fracasa en **validación**. Entregar valor útil exige validar flujos de usuario reales y objetivos de negocio, no solo llevar el recuento de bugs a cero.

:::predict Un equipo de banca móvil despliega una suite unitaria automatizada de 2.500 pruebas que ha permanecido en verde durante nueve meses sin una sola edición en sus pruebas, incluso después de añadir transferencias internacionales instantáneas. ¿Qué principio explica por qué siguen llegando nuevos errores de transferencias a producción?
**Las pruebas se desgastan** (Principio 5). Las 2.500 pruebas existentes protegen funciones antiguas frente a regresiones, pero nunca se ampliaron ni actualizaron con nuevos datos y escenarios para transferencias internacionales, por lo que no pueden detectar nuevos defectos en esa área.
:::

:::warning El Principio 4 es una señal de riesgo, no una excusa para omitir todo lo demás
Concentrar cobertura adicional en módulos propensos a defectos es una gestión de riesgos inteligente, pero ignorar por completo módulos con pocos defectos aún puede dejar intacto un bug grave si una refactorización reciente introduce un cambio allí. Reequilibre siempre el esfuerzo cuando cambie la rotación de código o la tendencia de incidentes.
:::

## Laboratorio interactivo: resuelva la reunión de lanzamiento de ParcelFlow

Avance por tres dilemas realistas de lanzamiento de la reunión de ParcelFlow y elija la respuesta alineada con los principios de prueba de CTFL v4.0.1.

```oca-lab
{
  "id": "ctfl-l-1-3-principles",
  "type": "branch",
  "title": "Dilemas de lanzamiento de ParcelFlow: aplicación de los siete principios",
  "prompt": "Tome decisiones de lanzamiento y estrategia de prueba que respeten los siete principios de prueba de CTFL v4.0.1.",
  "trademark": "ISTQB es una marca registrada de International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "start": "d1",
  "nodes": {
    "d1": {
      "prompt": "Un vicepresidente pide a su equipo garantizar 'cero defectos en todo el motor de tarifas de transporte' antes del lanzamiento del viernes. ¿Cómo debe responder?",
      "choices": [
        {
          "label": "Ejecutar todas las combinaciones de entrada posibles en todos los transportistas hasta que no pueda quedar ningún defecto",
          "verdict": "avoid",
          "outcome": "Infringe los Principios 1 y 2",
          "explain": "Las pruebas exhaustivas son imposibles en sistemas no triviales y las pruebas nunca pueden demostrar la ausencia total de defectos."
        },
        {
          "label": "Informar la cobertura actual, los riesgos abiertos conocidos y el riesgo residual mediante priorización basada en riesgos en lugar de prometer cero bugs",
          "next": "d2",
          "verdict": "best",
          "outcome": "Respeta los Principios 1 y 2",
          "explain": "Las pruebas demuestran la presencia de defectos y reducen la probabilidad de riesgo, mientras que las pruebas basadas en riesgos concentran el esfuerzo limitado donde el fallo perjudica más."
        }
      ]
    },
    "d2": {
      "prompt": "El adaptador heredado de tarifas de transportistas generó el 62 % de los bugs de producción del último trimestre, mientras que la tabla estática de zonas postales generó el 2 %. Mientras tanto, el paquete manual de pruebas de humo no ha cambiado en 18 meses. ¿Qué ajuste ayuda más?",
      "choices": [
        {
          "label": "Mantener exactamente el mismo paquete de pruebas de humo y dividir las horas de prueba al 50/50 entre ambos módulos por equidad",
          "verdict": "avoid",
          "outcome": "Ignora los Principios 4 y 5",
          "explain": "El esfuerzo equitativo ignora la agrupación de defectos y ejecutar repetidamente un paquete manual sin cambios sufre el desgaste de las pruebas para encontrar nuevos defectos."
        },
        {
          "label": "Asignar mayor esfuerzo basado en riesgos al adaptador de tarifas, mantener las comprobaciones automatizadas de regresión y añadir pruebas frescas junto con cartas exploratorias",
          "next": "d3",
          "verdict": "best",
          "outcome": "Respeta los Principios 4 y 5",
          "explain": "La agrupación de defectos orienta atención adicional hacia módulos frágiles, mientras que los datos renovados y las nuevas cartas contrarrestan el desgaste sin perder el valor de la regresión automatizada."
        }
      ]
    },
    "d3": {
      "prompt": "El gestor de defectos muestra cero bugs abiertos frente a las especificaciones escritas, pero los operarios piloto de almacén informan que la pantalla de etiquetas duplica su tiempo de escaneo por palé. ¿Cómo debe evaluar la dirección la preparación para el lanzamiento?",
      "choices": [
        {
          "label": "Lanzar de inmediato porque cero defectos verificados contra la especificación garantiza el éxito del negocio",
          "verdict": "avoid",
          "outcome": "Cae en el Principio 7 (falacia de la ausencia de defectos)",
          "explain": "Corregir cada defecto respecto a especificaciones escritas no salva un lanzamiento que ralentiza a los usuarios reales o incumple objetivos operativos."
        },
        {
          "label": "Detenerse y realizar sesiones de validación con los operarios de almacén para evaluar el ajuste del flujo y ajustar requisitos antes del despliegue completo",
          "verdict": "best",
          "outcome": "Evita el Principio 7 mediante validación",
          "explain": "La verificación comprueba la conformidad con la especificación; la validación asegura que el flujo construido respalda realmente las necesidades de las partes interesadas y las expectativas competitivas."
        }
      ]
    }
  }
}
```

## Uso de los principios como comprobación rápida en la planificación

Cada vez que un plan de proyecto parezca sospechoso, contrástelo con los siete principios antes de aprobarlo. Cualquier promesa de perfección choca con el Principio 1. Cualquier exigencia de probar "todas las combinaciones" choca con el Principio 2. Las revisiones tardías chocan con el Principio 3. Los presupuestos de prueba uniformes sobre bases de código desiguales ignoran el Principio 4. Las suites manuales estancadas chocan con el Principio 5. Las plantillas rígidas impuestas a productos no relacionados ignoran el Principio 6. Y celebrar una lista de bugs vacía sin validación con usuarios invita al Principio 7. Utilice los siete principios como filtros de diagnóstico rápidos durante la planificación de sprints, las revisiones de estrategia de prueba y las aprobaciones de lanzamiento.
