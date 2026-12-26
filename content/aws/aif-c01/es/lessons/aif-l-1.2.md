---
id: aif-l-1.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.2
lang: es
title: Casos prácticos de IA, cuándo no usar IA y cómo elegir la técnica de ML
summary: Dónde la IA aporta valor, cuándo una regla o un informe supera a un modelo, y cómo relacionar una pregunta de negocio con regresión,
  clasificación o agrupamiento.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - regression, classification, clustering
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - regression
  - binary classification
  - multiclass classification
- url: https://docs.aws.amazon.com/personalize/latest/dg/what-is-personalize.html
  title: What is Amazon Personalize?
  checked: 2026-11-24
  expect:
  - personalize
  - recommendations
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una empresa de logística tiene una lista de "ideas de IA" con doce elementos tras un taller de estrategia. El director de sistemas pide al equipo de arquitectura que las clasifique antes de la próxima reunión de dirección. Algunas ideas encajan bien: predecir cuántos paquetes recibirá cada depósito la semana que viene, marcar paquetes dañados a partir de imágenes de cámaras de la cinta transportadora, agrupar clientes según su comportamiento de envío. Otras son dudosas: "usar IA para calcular el IVA de las facturas", "usar IA para decidir qué conductor puede legalmente conducir esta noche" y "usar IA para el informe mensual de ingresos". El equipo necesita una forma clara de decir sí, no o "usa algo más sencillo", y, para cada sí, saber qué técnica de ML aplica.
:::

## Lo que necesita saber
### Dónde aportan valor la IA y el ML

La guía del examen nombra tres tipos generales de valor:

- **Asistir decisiones humanas.** El modelo ordena, puntúa o sugiere, y una persona decide. Un gestor de siniestros ve una puntuación de riesgo de fraude; un médico ve una zona resaltada en una radiografía.
- **Escalabilidad.** Un modelo puede revisar cada transacción, cada imagen o cada ticket de soporte, a cualquier hora, algo que ningún equipo puede hacer a mano.
- **Automatización.** Las tareas repetitivas de juicio, como enrutar correos a la cola correcta o extraer campos de formularios, pueden ejecutarse sin una persona en los casos rutinarios.

La IA encaja mejor cuando el problema tiene un **patrón oculto en los datos**, las reglas son demasiadas o demasiado difusas para escribirlas a mano, existen **datos de buena calidad** en cantidad suficiente, y es aceptable una respuesta probabilística que acierta la mayoría de las veces.

### Cuándo la IA no es la herramienta adecuada

- **Se requiere un resultado exacto y específico.** El IVA se define por ley como una fórmula. Un motor de reglas o un cálculo sencillo da la respuesta exacta siempre. Un modelo da una predicción que normalmente es aproximada, y eso no basta.
- **Las reglas son conocidas y estables.** La normativa sobre horas de conducción son reglas escritas. Codifíquelas; no entrene un modelo para adivinarlas.
- **El costo supera el beneficio.** Un modelo necesita recopilar datos, etiquetarlos, entrenarlo, alojarlo, monitorizarlo y reentrenarlo. Si la ganancia del negocio es pequeña, un **análisis de costo-beneficio** dirá que no.
- **No hay datos suficientes o los datos son malos.** Un modelo entrenado con veinte ejemplos o con un historial sesgado no ayudará.
- **Se exige explicabilidad total y el modelo no puede proporcionarla.** Algunas decisiones reguladas necesitan una razón clara que una persona pueda comprobar.
- **Un informe responde la pregunta.** Los ingresos mensuales son una suma sobre datos conocidos. Un panel de control o una consulta SQL lo resuelven, sin ninguna predicción de por medio.

### Las tres técnicas básicas

| Técnica | Salida | Tipo de aprendizaje | Pregunta de ejemplo |
|---|---|---|---|
| Regresión | Un número en una escala continua | Supervisado | ¿Cuántos paquetes recibirá el depósito 7 el próximo lunes? |
| Clasificación | Una categoría (binaria o multiclase) | Supervisado | ¿Este paquete está dañado o íntegro? ¿A cuál de cinco colas debe ir este correo? |
| Agrupamiento | Grupos de elementos similares, sin etiquetas dadas | No supervisado | ¿Qué grupos naturales existen entre nuestros clientes empresariales? |

- La **regresión** predice una cantidad: un precio, una cifra de demanda, un tiempo de entrega. El **pronóstico** es regresión sobre datos de series temporales.
- La **clasificación** predice una etiqueta. La clasificación **binaria** tiene dos clases (fraude o no fraude). La **multiclase** tiene más de dos (¿a qué categoría de producto pertenece?).
- El **agrupamiento** agrupa registros por similitud sin que se le indiquen los grupos de antemano. Después, marketing les pone nombre y los usa.

### Aplicaciones reales que conviene reconocer

- **Visión por computadora**: detección de defectos en una línea de producción, lectura de matrículas, conteo de personas en una tienda.
- **NLP**: sentimiento de reseñas, extracción de nombres y fechas de contratos, clasificación de tickets de soporte.
- **Reconocimiento de voz**: convertir grabaciones de llamadas en texto para búsqueda y cumplimiento normativo.
- **Sistemas de recomendación**: "los clientes que compraron esto también compraron", el siguiente video que ver. Amazon Personalize es el servicio administrado de AWS.
- **Detección de fraude**: puntuar pagos, reclamaciones de seguros o altas de cuentas.
- **Pronósticos**: demanda, dotación de personal, carga de energía.
- **Bases de conocimiento**: responder preguntas a partir de documentos de la empresa con un modelo de IA generativa fundamentado en esos documentos.
- **IA agéntica**: un asistente que completa una tarea de varios pasos, como reprogramar una entrega, llamando a sistemas en nombre del usuario.

## Cómo funciona en la práctica

El equipo de arquitectura construye una tabla de clasificación para la reunión de dirección.

```text
Clasificación del backlog de IA (reunión de dirección, semana 47)

ID  Idea                                Veredicto    Técnica / alternativa
01  Paquetes por depósito la semana     SÍ           Regresión (pronóstico de series temporales)
02  Paquete dañado en imagen de cámara  SÍ           Clasificación (visión por computadora)
03  Agrupar clientes por comportamiento SÍ           Agrupamiento (no supervisado)
04  Calcular IVA de facturas            NO           Motor de reglas: fórmula legal exacta
05  Conductor legalmente apto esta noche NO          Motor de reglas sobre normativa de horas
06  Informe mensual de ingresos         NO           Consulta SQL + panel de control
07  Enrutar correos de soporte a colas  SÍ           Clasificación multiclase (NLP)
08  Predecir tiempo de entrega por paquete SÍ        Regresión
09  Sugerir servicios extra en la caja  SÍ           Sistema de recomendación
10  Asistente de chat para seguimiento  SÍ           IA generativa fundamentada en la API de seguimiento
11  Detectar uso inusual de tarjetas de combustible SÍ Detección de anomalías / clasificación
12  Sustituir a los despachadores      NO POR AHORA Empezar con apoyo a la decisión y medir
```

### Cómo decidió el equipo

Para cada idea se hicieron cuatro preguntas, en orden. ¿La respuesta está definida por una regla o fórmula exacta? Si es así, no hace falta ML. ¿Existen datos históricos suficientes con las etiquetas necesarias? Si no, empezar por recopilar datos. ¿Es aceptable una respuesta probabilística, con una persona o un plan de respaldo para los errores? Si no, replantear. ¿La ganancia esperada cubre el costo total de construir y operar el modelo? Solo entonces eligieron la técnica según la forma de la salida: un número significa regresión, una categoría significa clasificación, y grupos desconocidos significan agrupamiento.

### Una comprobación rápida de costo-beneficio para la idea 02

```text
Paquetes dañados que se pasan por alto hoy:  unos 1.200 al mes
Costo medio de reclamación por paquete:      40 (unidades monetarias)
Pérdida mensual:                             48.000
Costo estimado del modelo (cámaras amortizadas, alojamiento, monitorización): 9.000 al mes
Tasa de detección esperada en el piloto:     70 por ciento -> ahorra unos 33.600
Beneficio neto mensual:                      unos 24.600 -> seguir con el piloto
```

Estas cifras son estimaciones, pero escribirlas convierte "la IA suena bien" en una decisión que el comité puede comprobar después del piloto.

### Ejemplo resuelto: ordenar la lista de tareas según la incertidumbre y las consecuencias

Para cada elemento pendiente, anota el resultado solicitado, la fuente de referencia y el costo de una respuesta incorrecta. Una estimación del volumen de paquetes puede admitir un intervalo de pronóstico si quienes planifican el personal de los depósitos pueden ajustar los turnos. Un clasificador de imágenes puede derivar los daños probables a inspección si los casos inciertos siguen siendo revisables. Agrupar clientes puede ser útil para explorar los datos, pero el equipo necesita una persona responsable del área de negocio que interprete los grupos antes de actuar. En cambio, el cálculo de impuestos y la habilitación legal de conductores se rigen por normas oficiales que deben aplicarse de forma uniforme, mientras que los ingresos mensuales se calculan a partir de transacciones registradas. Estas tareas no se benefician de un patrón probabilístico cuando una consulta o una regla exacta puede resolverlas. Después, comprueba si existen datos históricos representativos y suficientemente limpios, y si el negocio puede medir un beneficio que justifique los costos de recopilación, etiquetado, alojamiento y supervisión. Para las ideas aceptadas, elige una técnica acorde con el objetivo: una cantidad continua, una categoría conocida o grupos de similitud sin etiquetas. Registra una alternativa para los casos de baja confianza e identifica quién revisa las excepciones. Esta hoja de trabajo ayuda al equipo de arquitectura a rechazar usos inadecuados con fundamento, en vez de tratar cada sugerencia del taller como un proyecto de modelos.

### Nota de revisión: convierte la decisión en algo medible

Antes de aprobar cualquier opción, acuerda una referencia de comparación y una condición para detener el trabajo. Para los pronósticos de paquetes, compara el error con el método de planificación actual del depósito y mide si el personal puede usar el resultado a tiempo. Para detectar daños, evalúa precisión y exhaustividad con imágenes que representen la iluminación, los ángulos de cámara y las condiciones de los paquetes que producen realmente las cintas transportadoras; deriva los casos inciertos a inspección. Para los segmentos de clientes, comprueba que los grupos sean lo bastante estables como para interpretarlos y que una persona responsable de marketing pueda explicar un uso apropiado. Calcula el esfuerzo de etiquetado y revisión continua, además del costo de inferencia. Si la muestra histórica omite los picos estacionales o contiene decisiones sesgadas, el equipo debe reunir mejores evidencias antes de entrenar. Así, la conversación de arquitectura se basa en un resultado de negocio comprobable y no en la mera presencia de un modelo en el diseño.

:::predict La lista de tareas incluye pronosticar el volumen de paquetes, detectar daños con cámaras, agrupar clientes, calcular exactamente el IVA, determinar la habilitación legal de conductores y elaborar un informe mensual de ingresos; ¿cuáles deberían avanzar como opciones de aprendizaje automático?
Considera como opciones el pronóstico, la clasificación de imágenes y la agrupación de clientes, si la calidad de los datos y el beneficio medible son adecuados. Usa reglas o cálculos exactos para el IVA y la habilitación de conductores, y una consulta o un panel para los ingresos. Relaciona, respectivamente, las técnicas candidatas con la regresión, la clasificación y la agrupación no supervisada.
:::
```oca-lab
{
  "id": "aif-c01-backlog-triage",
  "type": "branch",
  "title": "Clasifica una lista de tareas de IA según el objetivo y las evidencias",
  "start": "exact",
  "nodes": {
    "exact": {
      "prompt": "La lista de tareas de logística incluye el cálculo del IVA y la habilitación de conductores. ¿Qué debería hacer primero el equipo de arquitectura?",
      "choices": [
        {
          "label": "Aplica reglas exactas al IVA y a la habilitación de conductores, y reserva la evaluación de aprendizaje automático para tareas con patrones en los datos y beneficios medibles.",
          "verdict": "best",
          "outcome": "La lista evita respuestas probabilísticas cuando la decisión debe regirse por normas oficiales.",
          "explain": "Un modelo no es adecuado cuando una regla estable o un cálculo exacto produce el resultado necesario. Separa esos elementos antes de elegir opciones de aprendizaje automático.",
          "next": "candidate"
        },
        {
          "label": "Entrena un clasificador con facturas y decisiones anteriores sobre conductores para sustituir las reglas actuales.",
          "verdict": "avoid",
          "outcome": "La propuesta podría reproducir incoherencias históricas en lugar de aplicar exactamente las normas vigentes.",
          "explain": "Las etiquetas históricas no convierten un requisito basado en reglas en un problema de predicción. Mantén deterministas las decisiones exactas y comprueba si los demás casos presentan un patrón real."
        }
      ]
    },
    "candidate": {
      "prompt": "El equipo evalúa pronosticar la cantidad de paquetes de cada depósito para la próxima semana. ¿Qué técnica y criterio de aceptación son adecuados?",
      "choices": [
        {
          "label": "Usa agrupación y considera la etiqueta de cada grupo como la cantidad exacta de paquetes prevista.",
          "verdict": "avoid",
          "outcome": "Los grupos de similitud no proporcionan directamente un pronóstico numérico para cada depósito.",
          "explain": "La agrupación encuentra grupos sin etiquetas; no predice la cantidad continua de paquetes. Ajusta el método al objetivo y evalúa el resultado."
        },
        {
          "label": "Evalúa una regresión supervisada con cantidades históricas representativas y mide el error del pronóstico frente a una referencia de planificación.",
          "verdict": "best",
          "outcome": "El equipo puede determinar si un pronóstico numérico mejora la planificación del depósito lo suficiente como para justificar su operación.",
          "explain": "La cantidad de paquetes es una medida continua, por lo que la regresión es una opción adecuada. Compárala con una referencia y con el valor para el negocio antes de implementarla."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Usar ML donde existe una fórmula.** Los impuestos, los intereses y los umbrales legales necesitan respuestas exactas. Use reglas.
- **Confundir regresión con clasificación.** Si la salida es un número en una escala, es regresión, aunque después lo redondees.
- **Tratar el agrupamiento como clasificación.** El agrupamiento no tiene etiquetas de antemano. Si ya conoce las categorías y tiene ejemplos etiquetados, es clasificación.
- **Saltarse el análisis de costo-beneficio.** Un modelo que ahorra menos de lo que cuesta ejecutarlo es un proyecto fallido, por muy preciso que sea.
- **Prometer automatización total desde el primer día.** Empiece asistiendo decisiones humanas, mida la tasa de error y después automatice los casos rutinarios.
:::

:::exam-lens Enfoque del examen
- Reconocer cuándo la IA y el ML aportan valor: apoyo a la decisión, escala y automatización.
- Reconocer cuándo no: se necesitan resultados exactos, reglas conocidas, datos pobres, costo por encima del beneficio.
- Elegir regresión, clasificación o agrupamiento según la forma de la respuesta y si existen etiquetas.
- Asociar aplicaciones con nombre (visión, NLP, voz, recomendaciones, fraude, pronósticos, bases de conocimiento, agentes) con problemas de ejemplo.
:::

## Resumen

- La IA ayuda a las personas a decidir, escala la revisión a todos los datos y automatiza el juicio rutinario.
- Si la respuesta debe ser exacta o las reglas son conocidas, usa reglas o un informe, no un modelo.
- La regresión predice números, la clasificación predice categorías, el agrupamiento encuentra grupos sin etiquetar.
- El pronóstico es regresión sobre el tiempo; las recomendaciones, la puntuación de fraude y la visión son patrones aplicados habituales.
- Pondere siempre el costo total de un modelo frente al beneficio del negocio antes de construirlo.
