---
id: aif-l-2.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-2.2
lang: es
title: Lo que la IA generativa hace bien, dónde falla, y cómo elegir y medir un modelo
summary: Las ventajas y desventajas de la IA generativa (alucinaciones, interpretabilidad, imprecisión, no determinismo), los factores para elegir
  un modelo y las métricas de negocio que muestran el valor.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain2.html
  title: AIF-C01 exam guide, Domain 2 (AWS)
  checked: 2026-11-24
  expect:
  - hallucinations
  - nondeterminism
- url: https://docs.aws.amazon.com/wellarchitected/latest/generative-ai-lens/generative-ai-lens.html
  title: Generative AI Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - generative ai lens
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/inference-parameters.html
  title: Inference request parameters (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - temperature
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Contextual grounding check (Amazon Bedrock Guardrails)
  checked: 2026-11-24
  expect:
  - contextual grounding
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
El equipo directivo de un comercio en línea aprobó un presupuesto de IA generativa para el año. Tres equipos presentan en la misma reunión. Marketing quiere descripciones de producto para 50.000 artículos del catálogo en seis idiomas. Jurídico quiere una herramienta que diga a los clientes su derecho exacto a reembolso según la ley de consumo. Atención al cliente quiere un asistente de chat para las preguntas de "dónde está mi pedido". El director financiero pregunta al responsable de IA: "¿Cuál de estas funcionará de verdad, qué puede salir mal, qué modelo debe usar cada una y cómo sabremos si ha valido la pena?"
:::

## Lo que necesita saber
### Ventajas de la IA generativa

- **Adaptabilidad**: un mismo FM puede resumir, traducir, clasificar, extraer y redactar, a menudo solo cambiando el prompt. No hace falta un modelo distinto por tarea.
- **Capacidad de respuesta**: responde en segundos, a cualquier hora, y escala a muchos usuarios a la vez.
- **Capacidad conversacional**: los usuarios preguntan en lenguaje natural y hacen preguntas de seguimiento, sin aprender un lenguaje de consultas.
- **Generación de contenido**: borradores, descripciones, código, imágenes y resúmenes se producen rápido, así que las personas editan en lugar de partir de una página en blanco.
- **Barrera de entrada baja**: los modelos preentrenados a través de una API permiten que un equipo pequeño construya un prototipo en días.

### Desventajas y limitaciones

- **Alucinaciones**: el modelo produce texto fluido y seguro de sí mismo que es falso, como una política, una cita o una función de producto inventada. Predice tokens plausibles; no verifica los hechos.
- **Imprecisión**: incluso sin inventar nada, las respuestas pueden estar desactualizadas (su conocimiento se detiene en la fecha de corte del entrenamiento), ser incompletas o equivocadas en los detalles.
- **No determinismo**: el mismo prompt puede dar respuestas distintas en diferentes ejecuciones, sobre todo con una temperatura más alta. Eso hace más difíciles las pruebas y las auditorías.
- **Interpretabilidad**: es difícil explicar por qué un modelo grande produjo una salida concreta. Miles de millones de parámetros no se traducen en razones legibles por personas.
- **Otros límites**: sesgos heredados de los datos de entrenamiento, sensibilidad a la redacción del prompt, costo y latencia de los modelos grandes, y límites de la ventana de contexto.

Fundamentar las respuestas en fuentes de confianza (recuperación), bajar la temperatura, validar las salidas y mantener a una persona en el circuito reducen estos riesgos, pero no los eliminan.

### Asociar casos de uso con sus fortalezas

| Caso de uso | Encaje | Por qué |
|---|---|---|
| Descripciones de producto en seis idiomas | Bueno | Generación de contenido y traducción; un revisor comprueba una muestra; los pequeños errores se corrigen |
| Derecho exacto a reembolso según la ley | Malo tal como está planteado | Necesita una respuesta exacta y auditable; el riesgo de alucinación es un riesgo legal. Use reglas para la decisión y la IA generativa solo para explicar el resultado |
| Chat de "dónde está mi pedido" | Bueno con fundamentación | Conversacional; la respuesta debe venir del sistema de pedidos mediante una herramienta o recuperación, no de la memoria del modelo |

### Factores para elegir un modelo

- **Tipo de modelo y modalidad**: texto, imagen, embeddings, multimodal.
- **Capacidades**: calidad de razonamiento, idiomas, uso de herramientas, tamaño de la ventana de contexto.
- **Requisitos de rendimiento**: calidad sobre su propio conjunto de pruebas, no solo sobre benchmarks públicos.
- **Latencia**: tiempo hasta el primer token y tiempo total de respuesta; los modelos más pequeños suelen ser más rápidos.
- **Costo**: precio por token de entrada y de salida, o por imagen; el volumen importa.
- **Restricciones**: longitud máxima de entrada y salida, disponibilidad por región, cuotas.
- **Cumplimiento normativo**: residencia de datos, términos de licencia, términos del proveedor, certificaciones necesarias.
- **Complejidad y tamaño del modelo**: más grande no siempre es mejor; un modelo más pequeño puede cumplir el listón a una fracción del costo.
- **Personalización**: si el modelo puede ajustarse con fine-tuning cuando los prompts no bastan.

### Valor de negocio y métricas

La guía del examen enumera métricas para demostrar el valor:

- **Eficiencia**: tiempo ahorrado por tarea, tickets gestionados por agente.
- **Precisión**: proporción de respuestas que revisores o comprobaciones consideran correctas.
- **Tasa de conversión**: proporción de visitantes que compran después de leer las nuevas descripciones o de usar el asistente.
- **Ingreso medio por usuario (ARPU)**: ingresos divididos entre los usuarios activos.
- **Valor de vida del cliente (CLV)**: ingreso total esperado de un cliente a lo largo de la relación.
- **Retorno de la inversión (ROI)**: beneficio menos costo, dividido entre el costo.
- **Rendimiento entre dominios**: qué tan bien un modelo sirve a varias tareas o departamentos, lo que reparte su costo.

## Cómo funciona en la práctica

El responsable de IA responde al director financiero con una evaluación de una página.

```text
Propuestas de IA generativa: evaluación (reunión ejecutiva, T1)

1. Descripciones de producto (marketing)
   Veredicto: ADELANTE
   Modelo: modelo de texto de tamaño medio, muy bueno en varios idiomas, inferencia por lotes para reducir costo
   Controles: plantilla de estilo, muestra de revisión humana del 5%, lista de afirmaciones prohibidas
   Métricas: horas ahorradas por cada 1.000 artículos, tasa de conversión en páginas actualizadas frente a control

2. Derecho a reembolso (jurídico)
   Veredicto: REDISEÑAR
   Lógica de decisión: motor de reglas (ley exacta), no el modelo
   Papel de la IA generativa: explicar el resultado del motor de reglas en lenguaje sencillo, fundamentado en ese resultado
   Métricas: tasa de quejas, escalados jurídicos

3. Chat de estado de pedidos (atención al cliente)
   Veredicto: ADELANTE con fundamentación
   Modelo: modelo pequeño y rápido con uso de herramientas
   Fundamentación: el estado del pedido siempre se consulta en la API de pedidos, nunca se genera
   Controles: temperatura baja, comprobación de fundamentación contextual, traspaso a una persona
   Métricas: tasa de contención, satisfacción del cliente, costo por conversación
```

### Probar el no determinismo antes del lanzamiento

Para el chat de estado de pedidos, el equipo envía las mismas 100 preguntas de prueba cinco veces cada una. Con una temperatura de 0,8 las respuestas varían en la redacción y a veces en los datos. Con una temperatura baja la redacción apenas varía, y todos los datos del pedido coinciden con la API, porque el modelo solo repite lo que devolvió la herramienta. El equipo mantiene el ajuste bajo y añade una comprobación que bloquea cualquier respuesta cuyo número de pedido o fecha no coincida con el resultado de la herramienta.

### Medir el retorno

Marketing hace una prueba A/B: la mitad de las páginas del catálogo recibe las nuevas descripciones y la otra mitad conserva las antiguas. Después de cuatro semanas, la conversión de las páginas nuevas se compara con el grupo de control. El lado del costo incluye los tokens del modelo, el tiempo de los revisores y la ingeniería. Así se obtiene una cifra de ROI que el director financiero puede comprobar, en lugar de una afirmación general de que "la IA ayudó".

### Ejemplo resuelto: separar la generación de una decisión legal

El equipo de descripciones de productos del minorista puede usar un modelo para redactar textos porque los revisores pueden corregirlos antes de publicarlos. El equipo debería medir el tiempo de revisión, la exactitud de las afirmaciones y la conversión frente a páginas que mantienen las descripciones actuales. La compatibilidad con seis idiomas es un requisito para elegir el modelo, así que la evaluación debe calificar cada idioma en vez de basarse en una puntuación en inglés. Un modelo económico que omite atributos del producto en un idioma no satisface la necesidad del negocio.

El costo de equivocarse con el derecho a un reembolso es distinto. Un motor de reglas debería determinar el derecho exacto a partir de datos de entrada aprobados y la política vigente. El modelo puede explicar el resultado en lenguaje sencillo, pero no debería deducir el importe del reembolso de una conversación. Para consultar el estado de un pedido, el asistente puede responder de forma conversacional después de recuperar datos actuales de la API de pedidos. Una comprobación de validación debería comparar los identificadores y las fechas del borrador de respuesta con la respuesta de la herramienta. Si la comprobación falla, el asistente debería pedir una revisión humana.

Para cada propuesta, registra una referencia inicial antes del lanzamiento. Las descripciones de productos necesitan un grupo de control y una muestra de revisión definida. El soporte de pedidos necesita preguntas de prueba repetidas porque la salida puede variar entre ejecuciones. El equipo debería informar conjuntamente la exactitud de las respuestas, el tiempo de respuesta, el costo por conversación, el esfuerzo de revisión y los resultados para el cliente. Esas medidas muestran si el modelo cumple la tarea y si sus beneficios compensan los costos del modelo, la ingeniería y la revisión.

:::predict El asistente de estado de pedidos devuelve una fecha de pedido distinta de la que figura en la API de pedidos, aunque su respuesta suena segura. ¿Debería el equipo ajustar la redacción o bloquear la respuesta?
Bloquearla y remitir el caso a revisión, porque la API es la fuente de los datos actuales del pedido y la fluidez no demuestra exactitud. Mantener la validación vinculada a los identificadores y las fechas devueltos, e incluir este caso en pruebas repetidas para medir si el control detecta discrepancias similares.
:::

:::warning Errores comunes
- **Usar la IA generativa para decisiones exactas y auditables.** Deja que decidan las reglas o los sistemas clásicos; deje que la IA generativa explique.
- **Confiar en el texto fluido.** La fluidez no es precisión. Fundamente las respuestas y valide los hechos.
- **Probar una sola vez.** Una salida no determinista necesita ejecuciones repetidas y un conjunto de pruebas.
- **Elegir por defecto el modelo más grande.** Mida la calidad, la latencia y el costo con sus propios datos; un modelo más pequeño suele ganar.
- **Medir solo puntuaciones técnicas.** La dirección financia resultados: conversión, eficiencia, ingresos y ROI.
:::

:::exam-lens Enfoque del examen
- Enumerar las ventajas de la IA generativa: adaptabilidad, capacidad de respuesta, conversación y generación de contenido.
- Identificar las desventajas: alucinaciones, interpretabilidad, imprecisión y no determinismo, y cómo reducirlas.
- Elegir un modelo según tipo, capacidad, rendimiento, latencia, costo, restricciones, cumplimiento y complejidad.
- Elegir métricas de negocio como eficiencia, precisión, tasa de conversión, ARPU, CLV y ROI.
:::

## Resumen

- La IA generativa es flexible, rápida y conversacional, y puede redactar contenido a escala.
- Puede alucinar, equivocarse, variar entre ejecuciones y resistirse a la explicación.
- Úsela en tareas donde sea aceptable una respuesta revisada o fundamentada; use reglas para los resultados exactos.
- Elija modelos según calidad medida, latencia, costo y cumplimiento, no solo por tamaño.
- Demuestra el valor con métricas de negocio como la conversión, la eficiencia y el ROI.
