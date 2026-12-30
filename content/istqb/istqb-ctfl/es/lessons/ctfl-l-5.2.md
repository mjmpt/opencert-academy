---
id: ctfl-l-5.2
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-5.2]
lang: es
title: "Gestión de riesgos: riesgos de proyecto, riesgos de producto, análisis y control"
summary: "Calcular el nivel de riesgo a partir de probabilidad e impacto, distinguir riesgos de proyecto de riesgos de producto, usar el análisis de riesgos de producto para definir alcance y exhaustividad de las pruebas, y seleccionar respuestas de control de riesgos como mitigación, aceptación, transferencia y contingencia."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect: ["Certified Tester Foundation Level (CTFL) v4.0", "Managing The Test Activities"]
  - url: https://csrc.nist.gov/glossary/term/risk_management
    title: "NIST CSRC Glossary: Risk Management"
    checked: '2026-12-30'
    expect: ["risk management"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Triaje bajo presión de plazo en una plataforma de telemedicina
Un proveedor de telemedicina está desplegando un módulo actualizado de renovación de recetas que atiende a 40 clínicas. Con solo cinco días de prueba restantes antes del despliegue, QA identifica doce problemas potenciales: una alerta de interacción medicamentosa podría no dispararse, las recepcionistas de la clínica podrían encontrar confuso el cuadro modal de confirmación, el proveedor de la pasarela SMS de preproducción lleva dos días de retraso y el ingeniero líder de automatización toma una licencia médica inesperada. Probar cada pantalla con idéntica profundidad resulta imposible. La gestión de riesgos ofrece al equipo una forma disciplinada de separar amenazas de entrega de amenazas de calidad del software y enfocar las limitadas horas de prueba donde el daño sería mayor.
:::

## Atributos del riesgo y cómo funciona el nivel de riesgo

En pruebas de software, un **riesgo** es un evento, peligro, amenaza o situación futura potencial cuya ocurrencia causaría un efecto adverso (FL-5.2.1, K1). Una vez que un problema ya ocurrió, deja de ser un riesgo; se convierte en un **incidente o problema activo** que requiere gestión.

Dos atributos fundamentales describen cada riesgo:

- **Probabilidad del riesgo:** la posibilidad de que ocurra el evento adverso. Matemáticamente, la probabilidad se sitúa estrictamente entre cero y uno (0 < p < 1). Un evento con probabilidad 0 es imposible, y un evento con probabilidad 1 es una certeza en lugar de un riesgo incierto.
- **Impacto del riesgo (daño):** la severidad de las consecuencias si el riesgo realmente ocurre, medida en pérdida financiera, retraso de cronograma, interrupción para usuarios, multas regulatorias, daño reputacional o daño a la seguridad.

La combinación de probabilidad e impacto genera el **nivel de riesgo**, que sirve como puntuación de prioridad para decidir con qué urgencia y exhaustividad responder. Niveles de riesgo más altos exigen un tratamiento más fuerte y atención más temprana.

Los equipos determinan el nivel de riesgo usando uno de tres enfoques:

- **Enfoque cuantitativo:** multiplica la probabilidad numérica por el impacto numérico (por ejemplo, una probabilidad de 0.4 multiplicada por un costo de interrupción de $50,000 produce una exposición esperada de $20,000).
- **Enfoque cualitativo:** asigna calificaciones categóricas como Bajo, Medio y Alto sobre una **matriz de riesgos** (por ejemplo, probabilidad Alta combinada con impacto Alto produce un nivel de riesgo Crítico).
- **Enfoque híbrido:** utiliza escalas numéricas (como del 1 al 5 tanto para probabilidad como para impacto) para calcular una puntuación de 1 a 25, y luego agrupa las puntuaciones en bandas codificadas por color (Bajo, Medio, Alto, Crítico) para los informes ejecutivos.

Utilizar el análisis y el control de riesgos para seleccionar, priorizar y gestionar las actividades de prueba se denomina **pruebas basadas en riesgos**. Implementa directamente el principio de que las pruebas exhaustivas son imposibles al invertir la verificación más profunda allí donde un fallo duele más.

## Riesgos de proyecto frente a riesgos de producto

ISTQB CTFL v4.0 divide los riesgos de prueba en dos categorías distintas (FL-5.2.2, K2). Confundirlas conduce a respuestas deficientes, porque no es posible resolver una escasez de personal de un proveedor ejecutando más pruebas de valores límite.

| Dimensión | Riesgos de proyecto | Riesgos de producto |
|---|---|---|
| **Enfoque principal** | Gestión y control del proyecto de pruebas y del proceso de entrega | Características de calidad del propio producto de software (alineado con ISO/IEC 25010) |
| **Categorías típicas** | Organizacionales (entregables tardíos, estimaciones inexactas, recortes presupuestarios); Personas (brechas de habilidades, conflictos, rotación, fallas de comunicación); Técnicos (corrupción del alcance, herramientas inadecuadas); Proveedores (retrasos de terceros, insolvencia del proveedor) | Defectos funcionales (funciones faltantes o erróneas, cálculos incorrectos), fiabilidad (caídas en ejecución), eficiencia de rendimiento (respuesta lenta, algoritmos deficientes), usabilidad (interfaz confusa), seguridad (vulnerabilidades), mantenibilidad (arquitectura deficiente) |
| **Consecuencias al materializarse** | Plazos incumplidos, presupuestos excedidos, alcance reducido, incapacidad para completar los objetivos de prueba planificados | Usuarios insatisfechos, pérdida de ingresos o confianza, daño a terceros, sobrecarga de mesa de ayuda, altos costos de mantenimiento, multas regulatorias o, en sistemas críticos para la seguridad, lesiones o pérdida de vidas |
| **Ejemplos del escenario de telemedicina** | El proveedor de la pasarela SMS de preproducción lleva dos días de retraso; el ingeniero líder de automatización está de licencia | La alerta de interacción medicamentosa no se dispara; el cuadro modal de confirmación confunde al personal de la clínica |
| **Responsable principal de mitigación** | Gerente de pruebas, gerente de proyecto, líder de entrega o compras | Desarrolladores, arquitectos, propietario de producto, ingenieros de seguridad y evaluadores |

Observe que los **riesgos de proyecto pueden causar riesgos de producto** si no se gestionan. Cuando un ingeniero de automatización sale de licencia (un riesgo de proyecto) y nadie cubre la ejecución de regresión, un defecto de cálculo no detectado puede escapar a producción (un riesgo de producto materializado). Aun así, mantenga ambas categorías separadas en su registro de riesgos porque sus acciones de mitigación temprana difieren por completo.

:::predict Una startup de pagos descubre dos riesgos la misma mañana: (1) la licencia de su herramienta de pruebas de carga en la nube vence tres días antes de las pruebas de temporada alta, y (2) la lógica de redondeo de divisas puede perder fracciones de centavo en los reembolsos. ¿Cuál es un riesgo de proyecto y cuál es un riesgo de producto?
El vencimiento de la licencia de la herramienta de pruebas de carga es un **riesgo de proyecto** (categoría técnica/proveedor que afecta el cronograma y la capacidad de ejecución de pruebas). El error de redondeo de divisas es un **riesgo de producto** (característica de calidad de corrección funcional que afecta a los clientes y al cumplimiento financiero).
:::

## Análisis de riesgos de producto: identificación y evaluación

La gestión de riesgos se divide en dos fases continuas: **análisis de riesgos** (comprender los riesgos) y **control de riesgos** (actuar sobre ellos y comprobar resultados). Dentro de las pruebas, el **análisis de riesgos de producto** busca generar una conciencia compartida para concentrar el esfuerzo de prueba donde reduzca con mayor eficacia el riesgo residual de producto. Idealmente, comienza temprano en el SDLC, durante el levantamiento de requisitos o la planificación de entregas, en lugar de esperar a que el código esté escrito.

El análisis de riesgos de producto consta de dos subactividades (FL-5.2.3, K2):

1. **Identificación de riesgos:** generar una lista exhaustiva de qué podría salir mal con el producto. Los equipos reúnen puntos de vista diversos (propietarios de producto, desarrolladores, evaluadores, ingenieros de soporte, responsables de cumplimiento y, en ocasiones, usuarios finales del dominio) mediante sesiones de lluvia de ideas, talleres estructurados, entrevistas, revisiones históricas de defectos, listas de verificación o diagramas de causa y efecto.
2. **Evaluación de riesgos:** agrupar los riesgos identificados en categorías (como seguridad, rendimiento o precisión de facturación), asignar calificaciones de probabilidad e impacto, calcular cada nivel de riesgo, ordenar los riesgos por prioridad y proponer opciones candidatas de tratamiento. La categorización importa porque los riesgos de una misma categoría suelen compartir una estrategia de mitigación común (por ejemplo, todos los riesgos de omisión de autorización pueden compartir una suite automatizada de seguridad de API y una revisión de la matriz de roles).

Una vez evaluado, el análisis de riesgos de producto moldea directamente tanto el **alcance de prueba** como la **exhaustividad de prueba** de seis formas concretas:

- **Alcance de prueba:** decidir qué funcionalidades, integraciones y flujos de usuario deben probarse y qué áreas de bajo riesgo reciben comprobaciones ligeras de humo.
- **Niveles y tipos de prueba:** seleccionar los niveles apropiados (componente, integración, sistema, aceptación) y tipos (como pruebas de carga para riesgos de rendimiento o pruebas de penetración para riesgos de inyección).
- **Técnicas de prueba y objetivos de cobertura:** elegir técnicas más estrictas (por ejemplo, análisis de valores límite de 3 valores o cobertura de ramas en lugar de cobertura de sentencias) para la lógica de alto riesgo.
- **Estimación del esfuerzo:** asignar más horas y casos de prueba a los módulos de alto riesgo que a las páginas informativas estáticas.
- **Priorización:** programar primero las pruebas de los riesgos más altos para que los defectos críticos salgan a la luz temprano mientras aún hay tiempo para corregirlos.
- **Actividades ajenas a las pruebas:** determinar si se justifican salvaguardas adicionales más allá de las pruebas (como rediseño arquitectónico, auditorías formales de código, despliegues canario o capacitación adicional para desarrolladores).

## Control de riesgos de producto: mitigación, aceptación, transferencia y contingencia

Tras analizar los riesgos de producto, el equipo pasa al **control de riesgos de producto** (FL-5.2.4, K2), que combina la **mitigación de riesgos** (ejecutar acciones elegidas para reducir el nivel de riesgo) con el **monitoreo de riesgos** (seguir si esas acciones realmente bajaron el riesgo, recoger nuevos datos para refinar estimaciones previas y detectar riesgos emergentes).

Cuatro opciones estratégicas de respuesta se aplican a un riesgo de producto analizado:

1. **Mitigación (reducción) de riesgos:** tomar medidas proactivas para bajar la probabilidad, el impacto o ambos. Las pruebas mitigan el riesgo de producto principalmente al encontrar defectos de forma temprana para que los desarrolladores los corrijan antes de la entrega, pero ofrecen palancas específicas: asignar evaluadores con habilidades especializadas adecuadas, aplicar mayor independencia de pruebas, ejecutar revisiones estáticas y análisis estático, exigir técnicas de prueba más fuertes y metas de cobertura más altas, ejecutar tipos de prueba no funcionales específicos y correr suites dinámicas y de regresión.
2. **Aceptación del riesgo:** decidir no invertir más esfuerzo en mitigar un riesgo porque el costo de mitigarlo supera el daño esperado, o porque el riesgo residual cae dentro de la tolerancia de las partes interesadas. La aceptación siempre debe ser deliberada, documentada y aprobada por alguien responsable de las consecuencias, nunca un descuido accidental.
3. **Transferencia del riesgo:** trasladar la consecuencia financiera u operativa de un riesgo a un tercero, como contratar un seguro de responsabilidad cibernética, usar un procesador de pagos externo que asuma la exposición de almacenamiento de tarjetas PCI o incluir indemnizaciones de nivel de servicio en un contrato con proveedor. Note que la transferencia suele reducir el impacto para su organización en lugar de eliminar el defecto de software en sí.
4. **Planificación de contingencia:** preparar un procedimiento de respaldo que se activa *solo si* el riesgo se materializa en producción, como banderas de funcionalidad para reversión instantánea, disyuntores que desactivan un widget de recomendaciones sobrecargado o un flujo manual de fax farmacéutico cuando la receta electrónica pierde conexión.

:::warning Las pruebas reducen el riesgo de producto, pero no garantizan riesgo cero
Incluso las pruebas rigurosas basadas en riesgos dejan **riesgo residual**. Las pruebas detectan defectos en las rutas y condiciones examinadas; no pueden demostrar la ausencia completa de fallos ante cada posible entrada o entorno futuro. Combine la mitigación mediante pruebas con monitoreo y procedimientos claros de reversión o contingencia para las rutas críticas en producción.
:::

## Escenario interactivo: triaje de riesgos de producto en telemedicina

Recorra dos decisiones vinculadas del lanzamiento de renovación de recetas en telemedicina mediante el escenario interactivo siguiente. Concéntrese en alinear su respuesta con el tipo y el nivel real del riesgo.

```oca-lab
{
  "id": "ctfl-l-5-2-risk-triage",
  "type": "branch",
  "title": "Triaje de análisis y control de riesgos de producto",
  "prompt": "Con cinco días de prueba restantes antes de lanzar renovaciones de recetas en 40 clínicas, realice el triaje del escenario de mayor riesgo y elija la estrategia de control de riesgos más sólida.",
  "trademark": "ISTQB es una marca registrada de International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "start": "classify",
  "nodes": {
    "classify": {
      "prompt": "Cuatro riesgos figuran en la pizarra. ¿Cuál requiere mitigación inmediata de riesgo de producto mediante un diseño y ejecución de pruebas más profundos?",
      "choices": [
        {
          "label": "El proveedor de la pasarela SMS de preproducción entregó su entorno sandbox dos días tarde",
          "verdict": "avoid",
          "outcome": "Riesgo de proyecto clasificado erróneamente como riesgo de producto",
          "explain": "Un entorno sandbox retrasado por un proveedor es un riesgo de proyecto (problema de suministro) que amenaza el cronograma. Escale a la gestión del proyecto o simule temporalmente la pasarela en lugar de gastar horas de diseño de pruebas clínicas tratándolo como riesgo de defecto del software."
        },
        {
          "label": "La alerta de interacción medicamentosa podría fallar en silencio ante medicamentos incompatibles (probabilidad media, impacto catastrófico en seguridad del paciente)",
          "next": "control",
          "verdict": "best",
          "outcome": "El mayor riesgo de producto quedó priorizado primero",
          "explain": "Incluso con probabilidad media, un daño catastrófico a la seguridad del paciente genera un nivel de riesgo Crítico. Bajo pruebas basadas en riesgos, este riesgo de producto recibe máxima prioridad, revisión clínica especializada y la cobertura de prueba más estricta."
        },
        {
          "label": "La fuente de un banner de marketing se muestra 1 píxel más estrecha en una tableta antigua (probabilidad baja, impacto cosmético)",
          "verdict": "avoid",
          "outcome": "Riesgo cosmético de bajo impacto ubicado antes que la seguridad del paciente",
          "explain": "Una probabilidad baja y un impacto insignificante producen un nivel de riesgo Bajo. Invertir escasos días previos al lanzamiento aquí viola las pruebas basadas en riesgos; este riesgo es un candidato clásico para aceptación documentada o postergación."
        }
      ]
    },
    "control": {
      "prompt": "Los desarrolladores corrigieron el motor de alertas de interacción y quedan tres días antes del despliegue. ¿Qué combinación de medidas de control de riesgos de producto es la más sólida?",
      "choices": [
        {
          "label": "Transferir el riesgo solo mediante un seguro del proveedor y omitir pruebas de regresión para cumplir la fecha",
          "verdict": "avoid",
          "outcome": "Dependencia peligrosa y excesiva de la transferencia de riesgos",
          "explain": "Un seguro puede compensar costos legales después del daño, pero no evita que un paciente reciba medicamentos incompatibles. Un riesgo alto para la seguridad del paciente exige mitigación activa antes del lanzamiento."
        },
        {
          "label": "Asignar un evaluador independiente con experiencia en el dominio, ejecutar análisis estático más pruebas de tabla de decisión y de límites en las reglas de interacción, repetir comprobaciones de regresión y preparar una reversión de contingencia con bandera de funcionalidad",
          "verdict": "best",
          "outcome": "Mitigación en capas combinada con planificación de contingencia",
          "explain": "Un control sólido de riesgos de producto combina verificaciones estáticas preventivas, pruebas dinámicas dirigidas de alta cobertura por evaluadores independientes capacitados y un plan concreto de contingencia (reversión más verificación clínica manual) por si aparece un caso borde inesperado en producción."
        },
        {
          "label": "Aceptar verbalmente el riesgo restante en la reunión diaria porque los desarrolladores confían en su corrección",
          "verdict": "avoid",
          "outcome": "Aceptación informal y no verificada del riesgo",
          "explain": "La confianza de los desarrolladores no es evidencia de prueba, y los riesgos críticos de seguridad del paciente requieren verificación formal y gobernanza ejecutiva, no aceptación verbal informal."
        }
      ]
    }
  }
}
```

:::exam-lens Trampas de gestión de riesgos en CTFL v4.0
En las preguntas de examen de la Sección 5.2, verifique primero si el enunciado describe un **riesgo de proyecto** (entrega, presupuesto, personal, proveedor, herramientas, corrupción del alcance) o un **riesgo de producto** (fallo de un atributo de calidad visible para usuarios o partes interesadas). Luego, preste atención a la redacción absoluta: la probabilidad está estrictamente entre 0 y 1, la aceptación del riesgo requiere evaluación consciente de las partes interesadas en lugar de apatía, y la transferencia del riesgo desplaza las *consecuencias* en lugar de eliminar el defecto. Por último, recuerde que el **monitoreo de riesgos** no es una casilla de una sola vez; comprueba si las mitigaciones funcionaron y detecta nuevos riesgos introducidos por cambios tardíos en el código.
:::
