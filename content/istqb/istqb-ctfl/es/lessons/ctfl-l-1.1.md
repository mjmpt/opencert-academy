---
id: ctfl-l-1.1
exam: istqb-ctfl
exam_version: "CTFL Syllabus v4.0.1 (2024-09-15)"
objective_ids: [ctfl-1.1]
lang: es
title: "Qué abarcan las pruebas: objetivos, verificación, validación y depuración"
summary: "Define las pruebas de software más allá de la ejecución de pruebas, relaciona los nueve objetivos típicos de las pruebas con el contexto del proyecto, distingue verificación de validación y separa las pruebas de la depuración."
origin: ai-draft
sources:
  - url: https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/
    title: "Certified Tester Foundation Level (CTFL) v4.0 Overview (ISTQB)"
    checked: '2026-12-30'
    expect:
      - Certified Tester Foundation Level (CTFL) v4.0
      - Fundamentals of Testing
      - Business Outcomes
  - url: https://csrc.nist.gov/glossary/term/verification
    title: "Verification (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - verification
      - confirmation
  - url: https://csrc.nist.gov/glossary/term/validation
    title: "Validation (NIST CSRC Glossary)"
    checked: '2026-12-30'
    expect:
      - validation
      - confirmation
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Incidente de promoción en el proceso de pago de Northwind Shop
Dos horas después de que Northwind Shop despliegue una actualización de temporada en el proceso de pago, soporte recibe 140 tickets de compradores cuyo código promocional del 15 % desaparece cada vez que cambian el tipo de envío. Ingeniería insiste en que el código superó todas las aserciones automatizadas en el pipeline de pull request, mientras que el product manager señala que nadie revisó la especificación actualizada de acumulación de promociones antes de iniciar el desarrollo. Antes de que alguien empiece a editar el código de producción, el equipo necesita un lenguaje común sobre lo que las pruebas debieron detectar, qué hará la depuración a continuación y qué decisión necesitan tomar realmente las partes interesadas.
:::

## Más que hacer clic en botones o ejecutar aserciones

Muchos equipos tratan las pruebas de software como un sinónimo de una fase tardía consistente en ejecutar la aplicación y comprobar indicadores de éxito o fallo. Esa idea errónea reduce las pruebas a la **ejecución de pruebas**, dejando fuera la planificación, la monitorización, el análisis, el diseño, la implementación, el cierre y las comprobaciones sin ejecución, como las revisiones de requisitos y el análisis estático de código. En la terminología de ISTQB Foundation Level, las pruebas de software son un conjunto coordinado de actividades diseñadas para descubrir defectos y evaluar la calidad de los productos de trabajo de software. Cualquier producto de trabajo que se esté evaluando, ya sea una historia de usuario, un esquema OpenAPI, un script de migración de base de datos o un servicio de pago desplegado, se denomina **objeto de prueba**.

Las pruebas adoptan dos formas amplias. Las **pruebas dinámicas** ejecutan código dentro de un entorno de ejecución, proporcionando entradas y comparando salidas observadas con resultados esperados mediante técnicas de prueba estructuradas. Las **pruebas estáticas** examinan productos de trabajo sin ejecutarlos: los equipos realizan revisiones estructuradas de especificaciones de arquitectura o ejecutan escáneres de análisis estático sobre el código fuente para detectar fallos antes incluso de compilar un binario. Dado que las pruebas también dependen de priorizar riesgos, estimar esfuerzo, programar entornos y comunicar el estado, son tanto una disciplina técnica como una actividad gestionada. Las herramientas aceleran la ejecución y los informes, pero las pruebas siguen siendo fundamentalmente una tarea intelectual que exige conocimiento del dominio, razonamiento analítico, pensamiento crítico y pensamiento sistémico.

### Verificación frente a validación en lanzamientos reales

Una segunda idea errónea muy extendida asume que las pruebas solo comprueban si el software coincide con las especificaciones escritas. Eso cubre la **verificación**, que pregunta si el objeto de prueba cumple sus requisitos especificados, contratos de interfaz y reglas de diseño. La **validación** va más allá: evalúa si el software satisface realmente las necesidades de usuarios y partes interesadas dentro de su entorno operativo real.

Considere el incidente de pago de Northwind Shop. Suponga que la especificación indicaba explícitamente que seleccionar envío exprés elimina cualquier cupón promocional activo, y los ingenieros implementaron esa regla exacta sin ningún error de código. Las comprobaciones automatizadas pasaron (**la verificación tuvo éxito**). Sin embargo, los compradores reales abandonan sus carritos porque borrar un descuento en silencio los sorprende y contradice las expectativas de marketing (**la validación falló**). Ambas perspectivas importan antes de publicar una versión.

| Dimensión | Verificación | Validación |
|---|---|---|
| Pregunta clave | ¿El objeto de prueba satisface sus requisitos especificados? | ¿El objeto de prueba resuelve las necesidades de las partes interesadas en operación real? |
| Evidencia principal | Especificaciones de diseño, esquemas de API, criterios de aceptación, normas regulatorias | Flujos de usuario, pruebas en entornos similares a producción, comentarios de usabilidad, pruebas de aceptación |
| Modo de fallo típico | El código ignora una regla indicada (por ejemplo, rechaza un formato de promoción válido) | La especificación en sí es defectuosa o incompleta (por ejemplo, borra el descuento al cambiar el envío) |
| Momento en la entrega | Revisiones y comprobaciones de componente/sistema a lo largo de la entrega | Demostraciones tempranas a partes interesadas más comprobaciones de aceptación y preparación operativa |

:::exam-lens Redacción de verificación frente a validación
Las preguntas de CTFL suelen describir un sistema que sigue estrictamente un requisito mal redactado y luego preguntan qué objetivo se omitió. Busque frases como "cumple la especificación" (verificación) frente a "se ajusta a las necesidades operativas o expectativas de las partes interesadas" (validación).
:::

## Mapeo de los nueve objetivos típicos de las pruebas

Los equipos prueban el software por razones concretas, no solo para mantenerse ocupados hasta el día del lanzamiento. Según CTFL v4.0.1, nueve objetivos típicos de las pruebas orientan aquello en lo que un equipo pone el foco a lo largo de un proyecto:

1. **Evaluar productos de trabajo** como requisitos, historias de usuario, diagramas de arquitectura y código fuente antes de iniciar la ejecución.
2. **Provocar fallos y encontrar defectos** durante ejecuciones dinámicas para que los problemas salgan a la luz antes de que lleguen a los clientes.
3. **Asegurar la cobertura requerida** de un objeto de prueba, por ejemplo cubriendo todas las reglas de elegibilidad de descuentos o determinadas ramas del código fuente.
4. **Reducir el nivel de riesgo** de una calidad de software inadecuada en flujos críticos como el cobro de pagos o el cálculo de impuestos.
5. **Verificar si se han cumplido los requisitos especificados** mediante comprobaciones trazables frente a especificaciones funcionales y no funcionales.
6. **Verificar el cumplimiento** de obligaciones contractuales, legales y regulatorias, como el manejo de pagos PCI DSS o los estándares de accesibilidad.
7. **Proporcionar información a las partes interesadas** para que los responsables de producto, ingeniería y operaciones puedan tomar decisiones de lanzamiento basadas en evidencia.
8. **Generar confianza** en la calidad del objeto de prueba cuando las pruebas se ejecutan de forma fiable en escenarios clave sin revelar problemas graves.
9. **Validar la completitud y la adecuación al propósito** para que el producto se comporte como esperan las partes interesadas en el uso real.

Observe cómo **el contexto modifica el orden de prioridad** entre estos objetivos. Durante la actualización rápida de un panel interno de administración, verificar la finalización de los flujos centrales y aportar información rápida sobre riesgos puede dominar. Durante la migración de un libro mayor bancario, la verificación de cumplimiento, la cobertura respaldada por trazabilidad y la confianza de las partes interesadas pasan a primer plano. El ciclo de vida de desarrollo de software (SDLC) elegido, el nivel de prueba, el perfil de riesgo del producto, la estructura corporativa, la presión competitiva y los plazos de salida al mercado determinan qué objetivos tienen mayor peso.

:::predict Una API de programación de citas sanitarias supera el 98 % de las comprobaciones funcionales y el equipo legal solicita evidencia de auditoría que demuestre que no se pueden omitir los indicadores de consentimiento del paciente. ¿Qué dos objetivos de prueba impulsan esta solicitud?
**Verificar el cumplimiento de requisitos legales y regulatorios** y **proporcionar información a las partes interesadas** (además de reducir el riesgo de una calidad inadecuada). Incluso cuando el comportamiento funcional parece sólido, los mandatos regulatorios convierten la evidencia de cumplimiento en un requisito bloqueante para el lanzamiento.
:::

## Separar las pruebas de la depuración

En equipos de ingeniería con mucha carga de trabajo, es habitual escuchar "estoy probando el error" cuando en realidad se refieren a conectar un depurador y avanzar paso a paso por la pila de llamadas. Las pruebas y la depuración son actividades distintas con objetivos, habilidades y, a menudo, responsables diferentes.

Cuando se ejecutan las **pruebas dinámicas**, su función es desencadenar un fallo causado por un defecto subyacente y registrar evidencia observable clara (entradas, entorno, resultado esperado frente a resultado real). Una vez observado un fallo, la **depuración** toma el relevo como actividad de desarrollo orientada a localizar, analizar y eliminar el defecto. La secuencia típica de depuración dinámica tiene tres pasos:

1. **Reproducción del fallo**: recrear las condiciones exactas que hicieron desaparecer el código promocional.
2. **Diagnóstico**: inspeccionar registros, trazas y rutas de código para aislar el defecto (por ejemplo, un reinicio de estado en React cuando el selector de envío modifica el estado del carrito).
3. **Corrección del defecto**: actualizar la implementación para que los cambios en la velocidad de envío conserven los códigos promocionales válidos.

Cuando las **pruebas estáticas** descubren un defecto directamente, como una comprobación de nulo ausente señalada por un analizador estático o una frase ambigua detectada durante la revisión de una especificación, **la reproducción y el diagnóstico son innecesarios**. El defecto ya es visible en el producto de trabajo, por lo que la depuración se centra directamente en eliminarlo.

Una vez incorporada la corrección, las pruebas se reanudan en dos formas concretas. Primero, las **pruebas de confirmación** vuelven a ejecutar la prueba que fallaba anteriormente (preferiblemente por la misma persona que ejecutó la prueba original) para confirmar que el defecto está realmente resuelto. Segundo, las **pruebas de regresión** comprueban las partes no afectadas del sistema, como el cálculo de impuestos, el canje de tarjetas regalo y los correos de confirmación de pedido, para verificar que la corrección no introdujo efectos secundarios no deseados en otro lugar.

| Actividad | Desencadenante principal | Objetivo central | Responsable típico | Siguiente paso tras finalizar |
|---|---|---|---|---|
| Pruebas dinámicas | Casos de prueba o cartas en software en ejecución | Provocar fallos y evaluar la calidad | Tester o desarrollador | Informar el fallo para depuración o actualizar el estado del lanzamiento |
| Pruebas estáticas | Producto de trabajo bajo revisión o análisis | Encontrar defectos directamente sin ejecutar código | Revisores, desarrolladores o herramientas estáticas | Eliminar el defecto directamente (no requiere reproducción) |
| Depuración | Fallo reportado por pruebas dinámicas (o hallazgo estático directo) | Reproducir, diagnosticar y corregir el defecto | Desarrollador | Entregar la compilación actualizada para pruebas de confirmación |
| Pruebas de confirmación | Defecto corregido entregado en una nueva compilación | Verificar que el fallo original ya no ocurre | Mismo tester que encontró el problema (preferible) | Cerrar el defecto y activar comprobaciones de regresión |
| Pruebas de regresión | Corrección o cambio en cualquier parte del sistema | Detectar efectos secundarios no deseados en áreas sin cambios | Suite automatizada o tester | Informar preparación para el lanzamiento o nuevos defectos |

:::warning No confunda las pruebas de confirmación con la depuración
Un desarrollador que revisa paso a paso una corrección local en su IDE está realizando depuración, no pruebas de confirmación independientes. Hasta que el escenario original que fallaba se vuelva a ejecutar en la compilación integrada (y las comprobaciones de regresión cubran el comportamiento adyacente), el defecto no debe marcarse como resuelto para su lanzamiento.
:::

## Laboratorio interactivo: clasificación del fallo en el proceso de pago

Recorra la incidencia de Northwind Shop a continuación para separar objetivos de prueba, hallazgos estáticos frente a dinámicos, depuración y verificación posterior a la corrección.

```oca-lab
{
  "id": "ctfl-l-1-1-triage",
  "type": "branch",
  "title": "Fallo en la promoción del pago: clasificación entre pruebas y depuración",
  "prompt": "Un código promocional de comprador desaparece cada vez que cambia el tipo de envío en Northwind Shop. Elija la acción adecuada en cada paso.",
  "trademark": "ISTQB es una marca registrada de International Software Testing Qualifications Board. OpenCert Academy es independiente y no está afiliada ni respaldada por ISTQB.",
  "start": "s1",
  "nodes": {
    "s1": {
      "prompt": "Los tickets de soporte informan que la promoción del 15 % desaparece tras cambiar de envío estándar a envío exprés. El código superó las pruebas unitarias de CI. ¿Cuál es el primer paso para pasar del ticket a la acción de ingeniería?",
      "choices": [
        {
          "label": "Declarar el problema un fallo de las pruebas porque las pruebas unitarias pasaron y desplegar un hotfix directamente",
          "verdict": "avoid",
          "outcome": "Omite el diagnóstico y arriesga interrupciones secundarias",
          "explain": "Superar las pruebas unitarias solo reduce el riesgo; no puede demostrar que no existan defectos. Desplegar un hotfix sin verificar ni reproducir ni diagnosticar el fallo corre el riesgo de dañar la lógica de impuestos o pagos."
        },
        {
          "label": "Reproducir el fallo con las entradas exactas del carrito y el cambio de envío, y luego diagnosticar la mutación de estado durante la depuración",
          "next": "s2",
          "verdict": "best",
          "outcome": "Límite claro entre el fallo observado y la depuración",
          "explain": "Las pruebas dinámicas sacan a la luz el fallo; la depuración luego lo reproduce, localiza el defecto subyacente en el código o en la gestión de estado e implementa una corrección específica."
        },
        {
          "label": "Eliminar el requisito de la promoción de la especificación para que las pruebas existentes sigan en verde",
          "verdict": "avoid",
          "outcome": "Sacrifica la validación por el papeleo",
          "explain": "Debilitar los requisitos para ajustarlos a un comportamiento defectuoso oculta una necesidad real de las partes interesadas. Eso vuelve verde una comprobación de verificación mientras garantiza que la validación falle."
        }
      ]
    },
    "s2": {
      "prompt": "Durante el diagnóstico, los ingenieros también encuentran una frase ambigua en la especificación del PR que dice 'recalcular descuentos al actualizar el carrito' sin aclarar la persistencia de la promoción. ¿Qué tipo de hallazgo es ese?",
      "choices": [
        {
          "label": "Un fallo dinámico en tiempo de ejecución que necesita reproducirse en staging",
          "verdict": "avoid",
          "outcome": "Confunde defectos de productos de trabajo estáticos con fallos dinámicos",
          "explain": "Una frase ambigua en una especificación es un defecto encontrado en un producto de trabajo estático. No necesita ejecutar software ni reproducir un fallo en tiempo de ejecución para aclararla y corregirla."
        },
        {
          "label": "Un defecto identificado en un producto de trabajo estático que puede eliminarse directamente sin reproducción",
          "next": "s3",
          "verdict": "best",
          "outcome": "Manejo correcto de pruebas estáticas",
          "explain": "Las pruebas estáticas identifican defectos directamente en documentos o código fuente, por lo que la depuración elimina la ambigüedad de inmediato sin requerir un paso de reproducción en ejecución."
        }
      ]
    },
    "s3": {
      "prompt": "El desarrollador confirma una corrección que preserva los códigos promocionales válidos durante los cambios de envío. ¿Qué par de pruebas debe ejecutarse antes de que Northwind despliegue el parche?",
      "choices": [
        {
          "label": "Solo el desarrollador revisando paso a paso la línea modificada localmente en un depurador",
          "verdict": "avoid",
          "outcome": "Se detiene en la depuración sin confirmación independiente",
          "explain": "La inspección local con un depurador confirma la intención del desarrollador, no la preparación para el lanzamiento. Omite tanto las pruebas de confirmación formales sobre la compilación como la regresión de rutas relacionadas del pago."
        },
        {
          "label": "Pruebas de confirmación del escenario original de promoción que fallaba (preferiblemente por el mismo tester), más pruebas de regresión de impuestos, totales de envío y tarjetas regalo",
          "verdict": "best",
          "outcome": "Ciclo completo de pruebas posterior a la corrección",
          "explain": "Las pruebas de confirmación verifican que el defecto original ha sido eliminado, mientras que las pruebas de regresión comprueban que el cambio en el estado del carrito no afectó a cálculos vecinos del proceso de pago."
        }
      ]
    }
  }
}
```

## Cómo aplicar este límite en su propio equipo de entrega

Antes de iniciar las pruebas de un sprint o lanzamiento, escriba explícitamente los dos o tres objetivos de prueba principales dentro del plan de prueba o de las notas de inicio de la historia. Combine comprobaciones dinámicas sobre compilaciones en ejecución con comprobaciones estáticas sobre especificaciones y pull requests, y mantenga una regla clara de entrega: los testers y las comprobaciones automatizadas aportan evidencia reproducible de los fallos, los desarrolladores depuran para localizar y eliminar los defectos de raíz, y las suites de confirmación y regresión validan la compilación resultante antes de aprobar el lanzamiento.
