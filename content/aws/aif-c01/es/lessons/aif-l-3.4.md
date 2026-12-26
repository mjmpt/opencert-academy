---
id: aif-l-3.4
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.4
lang: es
title: 'Evaluación de modelos fundacionales: revisión humana, benchmarks, evaluaciones de Bedrock y métricas'
summary: Cómo evaluar la salida de los FM con revisión humana en el circuito, conjuntos de datos de referencia y evaluaciones de Amazon Bedrock,
  y qué miden ROUGE, BLEU, BERTScore y LLM-as-a-judge.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-11-24
  expect:
  - evaluation
  - judge model
  - human workers
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain3.html
  title: AIF-C01 exam guide, Domain 3 (AWS)
  checked: 2026-11-24
  expect:
  - rouge
  - bertscore
  - llm-as-a-judge
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Amazon Augmented AI for human review (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - human review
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
Una empresa de medios quiere usar un modelo fundacional para redactar los resúmenes breves que aparecen bajo cada artículo de noticias y traducirlos al alemán y al francés. El director editorial no aprueba nada sin pruebas: "Muéstreme que los resúmenes son precisos y respetan nuestro tono, y que las traducciones son buenas antes de publicar cualquiera". La ingeniera de ML tiene tres modelos candidatos y dos semanas. Necesita un plan de evaluación en el que la dirección pueda confiar y que el equipo pueda volver a ejecutar cada vez que cambie un modelo o un prompt.
:::

## Lo que necesita saber

### Enfoques de evaluación

| Enfoque | Qué es | Fortaleza | Debilidad |
|---|---|---|---|
| Evaluación con humanos en el circuito | Personas califican o comparan resultados según criterios | Juzga matices, tono y precisión factual | Lenta, costosa, puede variar entre evaluadores |
| Conjuntos de datos de referencia (benchmarks) | Conjuntos públicos estándar con respuestas conocidas o resultados de referencia | Comparables entre modelos, repetibles | Pueden no coincidir con su dominio; los modelos quizá ya los hayan visto |
| Su propio conjunto de pruebas | Prompts reales de su caso de uso con respuestas de referencia | Lo más relevante | Requiere esfuerzo para crearlo y mantenerlo |
| Métricas automáticas | Algoritmos que puntúan la salida frente a referencias | Rápidas, baratas, repetibles | No captan el significado ni el tono |
| LLM-as-a-judge | Un segundo modelo puntúa las salidas según criterios y explica la puntuación | Escala como la automatización y se acerca más al juicio humano | El juez tiene sus propios sesgos; verifíquelo con muestras humanas |

Los buenos planes combinan estos enfoques: métricas automáticas y un juez LLM sobre cientos de ejemplos, más revisión humana de una muestra.

### Evaluaciones de Amazon Bedrock

Las evaluaciones de Amazon Bedrock pueden evaluar modelos y bases de conocimiento, incluidos modelos y fuentes RAG que no están en Bedrock si usted aporta sus respuestas:

- **Trabajos de evaluación de modelos programáticos (automáticos)** puntúan un modelo en una tarea usando conjuntos de datos integrados o su propio conjunto de prompts.
- **Trabajos de evaluación basados en personas** usan un equipo de trabajadores, sus propios empleados o expertos en la materia, para calificar respuestas según las métricas que usted defina.
- **Evaluaciones con modelo juez** usan un segundo LLM para puntuar cada respuesta y dar una explicación.
- **Evaluaciones RAG** miden si una base de conocimiento recupera información relevante y si las respuestas generadas son correctas y útiles.

Los resultados llegan como un informe con puntuaciones por métrica, para que pueda comparar modelos lado a lado. Para la revisión humana de predicciones individuales en producción, Amazon Augmented AI (Amazon A2I) ofrece flujos de trabajo de revisión humana.

### Métricas para texto generado

| Métrica | Mide | Tarea típica |
|---|---|---|
| ROUGE (Recall-Oriented Understudy for Gisting Evaluation) | Solapamiento de palabras o secuencias de palabras entre el texto generado y una referencia, con foco en el recall | Resumen |
| BLEU (Bilingual Evaluation Understudy) | Solapamiento de secuencias de palabras con traducciones de referencia, con foco en la precisión | Traducción automática |
| BERTScore | Similitud semántica entre el texto generado y el de referencia usando embeddings, así que las paráfrasis también puntúan bien | Resúmenes, respuestas, traducción |
| LLM-as-a-judge | Un modelo califica criterios como corrección, completitud, utilidad y nocividad | Respuestas abiertas, chat |

Otras medidas habituales incluyen la exactitud en tareas de clasificación o de preguntas y respuestas, la robustez (si la salida sigue siendo correcta cuando el prompt cambia ligeramente) y la toxicidad.

ROUGE y BLEU premian las palabras coincidentes. Un resumen que dice lo mismo con otras palabras puede obtener una puntuación baja. BERTScore y los jueces LLM captan mejor el significado, pero deben contrastarse con el juicio humano.

### Construir un buen conjunto de pruebas

La calidad de una evaluación depende más del conjunto de pruebas que de la métrica. Un conjunto útil se extrae de solicitudes reales, no inventadas, y cubre los casos fáciles, los difíciles y los casos límite: artículos muy largos, artículos con muchas cifras, temas sensibles y contenido en cada idioma de destino. Cada elemento necesita una respuesta de referencia escrita o aprobada por un experto, para que las métricas automáticas y los jueces tengan con qué comparar. Mantenga el conjunto de pruebas separado de cualquier ejemplo usado en prompts o en ajuste fino; de lo contrario, las puntuaciones medirán memoria, no capacidad. Versione el conjunto de pruebas como si fuera código y añada elementos nuevos cuando producción muestre un fallo que el conjunto no cubría.

### Diseñar la evaluación humana

Las calificaciones humanas solo son tan consistentes como las instrucciones. Dé a los evaluadores una rúbrica breve con escalas claras, por ejemplo "exactitud: 1 = contiene una afirmación falsa, 5 = totalmente exacta", y algunos ejemplos ya calificados. Use al menos dos evaluadores por elemento en una muestra y compruebe con qué frecuencia coinciden. Oculte qué modelo produjo cada resultado, para que los evaluadores no se dejen influir por sus expectativas. Los trabajos de evaluación humana de Amazon Bedrock le permiten definir las métricas y el método de calificación para su equipo de trabajo.

## Cómo funciona en la práctica

La ingeniera de ML elabora el plan de evaluación.

```text
Evaluación de resúmenes y traducciones de artículos (EVAL-31)

Conjunto de pruebas  400 artículos recientes con resúmenes escritos por editores (referencia)
                     150 de esos resúmenes con traducciones profesionales al alemán y al francés
Candidatos           Modelo A (grande), Modelo B (mediano), Modelo C (pequeño)
Prompt               misma plantilla, temperature 0.2, máximo 60 palabras

Automática           Trabajo programático de Bedrock: resumen sobre el conjunto de datos propio
                     ROUGE-L y BERTScore frente a los resúmenes de los editores
                     BLEU para DE y FR frente a las traducciones profesionales
Juez LLM             Trabajo de modelo juez en Bedrock: corrección (sin datos que no estén en el artículo),
                     completitud, estilo de la casa; puntuación de 1 a 5 con explicación
Humana               Trabajo de evaluación humana en Bedrock: 3 editores califican 60 resúmenes por modelo
                     (exactitud, tono, ¿lo publicaría? sí/no)
Umbral de aprobación cero errores factuales en la muestra humana; corrección del juez >= 4.5;
                     "lo publicaría" >= 90%
```

### Resultados

```text
Modelo  ROUGE-L  BERTScore  BLEU-DE  BLEU-FR  Juez, corrección  Editores: publicar
A      0.41     0.90       0.38     0.42     4.7                94%
B      0.39     0.89       0.36     0.41     4.6                92%
C      0.33     0.85       0.27     0.31     4.0                71%
```

El modelo C no supera el umbral. Los modelos A y B están muy igualados en todas las medidas, y B es más barato y más rápido, así que B sigue adelante. Una nota de un editor muestra por qué importan las personas: el modelo A usó una vez una frase que los editores consideran sensacionalista, y ninguna métrica automática lo detectó.

### Repetir la evaluación

El conjunto de pruebas, el prompt y la configuración de los trabajos quedan guardados. Cuando el equipo cambia el prompt o aparece una nueva versión del modelo, vuelve a ejecutar los mismos trabajos y compara los resultados con esta línea base antes de cambiar.

:::predict ¿Debería el equipo elegir Model A porque tiene la puntuación ROUGE-L más alta?
Evidencia: A tiene una puntuación ROUGE-L de 0.41, mientras que B tiene 0.39; B tiene una puntuación BERTScore de 0.89, una corrección de 4.6 según la evaluación, y una aprobación editorial del 92 por ciento, valores cercanos a los correspondientes de A: 0.90, 4.7 y 94 por ciento. Primero aplique el umbral de aprobación establecido, que exige cero errores factuales en la muestra revisada por personas. Si A y B lo superan, la diferencia de calidad medida es pequeña, y el menor costo y el tiempo de respuesta más rápido de B respaldan la compensación indicada por el equipo. Antes de cambiar, verifique que la muestra revisada por personas no contenga errores factuales. ROUGE-L mide la coincidencia con la redacción de referencia, por lo que aventajar en esa métrica no demuestra por sí solo precisión, tono ni aptitud para publicar. Conserve el mismo conjunto de pruebas y vuelva a ejecutarlo después de cambiar el modelo o las instrucciones.
:::

```oca-lab
{
  "id": "aif34-branch-evaluation-choice",
  "type": "branch",
  "title": "Elegir una decisión de evaluación",
  "start": "metric",
  "nodes": {
    "metric": {
      "prompt": "Model A supera a ROUGE-L por 0.02, pero ambos candidatos tienen puntuaciones de evaluación y aprobación editorial similares. ¿Qué evidencia debería orientar la selección?",
      "choices": [
        {
          "label": "Elegir A únicamente porque su valor ROUGE-L es el más alto.",
          "verdict": "avoid",
          "outcome": "La elección ignora la revisión humana y otros criterios.",
          "explain": "ROUGE-L mide la coincidencia de secuencias de palabras con los textos de referencia."
        },
        {
          "label": "Compruebe el umbral de errores factuales en la revisión humana y compare el conjunto completo de métricas antes de considerar el costo y la velocidad.",
          "verdict": "best",
          "outcome": "La decisión aplica el umbral de calidad del equipo y las compensaciones de negocio.",
          "explain": "La coincidencia por sí sola no demuestra exactitud factual ni conformidad con el estilo de la organización.",
          "next": "rerun"
        }
      ]
    },
    "rerun": {
      "prompt": "Las instrucciones cambian antes del lanzamiento. ¿Cómo debería comprobar el equipo si hay regresiones?",
      "choices": [
        {
          "label": "Crear una muestra nueva y más fácil, y comparar las puntuaciones sin ajustar.",
          "verdict": "avoid",
          "outcome": "La comparación no permite aislar el cambio en las instrucciones.",
          "explain": "Una muestra diferente cambia la base de comparación."
        },
        {
          "label": "Volver a ejecutar el conjunto de pruebas guardado con la misma configuración de evaluación y comparar con la referencia.",
          "verdict": "best",
          "outcome": "Las instrucciones nuevas se comparan usando evidencia repetible.",
          "explain": "Mantener estables el conjunto de datos y la configuración permite interpretar el cambio."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Confiar solo en los benchmarks públicos.** Muestran la capacidad general, no el rendimiento con su contenido y su estilo.
- **Tomar ROUGE o BLEU como la verdad.** Cuentan palabras coincidentes y no detectan paráfrasis correctas ni errores factuales.
- **Omitir la revisión humana.** El tono, la sensibilidad y los errores factuales sutiles requieren personas, al menos en una muestra.
- **Confiar a ciegas en un juez LLM.** Compare sus puntuaciones con calificaciones humanas antes de depender de él.
- **Evaluar una sola vez.** Vuelva a ejecutar las evaluaciones cada vez que cambien el modelo, el prompt o los datos.
:::

:::exam-lens Enfoque del examen
- Elegir entre evaluación humana, conjuntos de datos de referencia, métricas automáticas y LLM-as-a-judge para un escenario.
- Describir lo que ofrecen las evaluaciones de Amazon Bedrock: evaluaciones programáticas, basadas en personas, con modelo juez y RAG.
- Asociar ROUGE con el resumen, BLEU con la traducción y BERTScore con la similitud semántica.
- Explicar los límites de las métricas basadas en solapamiento.
:::

## Resumen

- Combinar métricas automáticas, un juez LLM y revisión humana para lograr una evaluación confiable.
- Las evaluaciones de Bedrock ejecutan trabajos programáticos, humanos, con modelo juez y RAG, e informan puntuaciones.
- ROUGE mide el solapamiento en resúmenes, BLEU en traducciones y BERTScore mide el significado.
- LLM-as-a-judge escala una calificación parecida a la humana, pero necesita verificaciones humanas por muestreo.
- Mantener el conjunto de pruebas y repetir las evaluaciones en cada cambio.
