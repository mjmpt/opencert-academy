---
id: aif-l-4.2
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-4.2
lang: es
title: 'Modelos transparentes y explicables: herramientas, compromisos y diseño centrado en las personas'
summary: La diferencia entre modelos transparentes y opacos, las herramientas que los documentan y explican (SageMaker Model Cards, evaluaciones
  de Bedrock, Clarify, modelos abiertos y licencias), el compromiso entre interpretabilidad y rendimiento, y el diseño centrado en las personas
  para la IA explicable.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
  title: AIF-C01 exam guide, Domain 4 (AWS)
  checked: 2026-11-24
  expect:
  - sagemaker model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/evaluation.html
  title: Evaluate the performance of Amazon Bedrock resources
  checked: 2026-11-24
  expect:
  - evaluation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-model-explainability.html
  title: Model explainability (Amazon SageMaker Clarify)
  checked: 2026-11-24
  expect:
  - shap
  - feature attribution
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
Una entidad de crédito al consumo deniega en línea una solicitud de préstamo. La cliente reclama ante el regulador que "un ordenador dijo que no y nadie me supo explicar por qué". El regulador pide a la entidad que demuestre cómo llega el modelo de crédito a sus decisiones, con qué datos se entrenó, cómo se probó y qué se dice a los clientes. El equipo de riesgo de modelos de la entidad descubre que la documentación del modelo es una presentación de diapositivas de hace dos años, y que la carta al cliente solo dice "su solicitud no cumplió nuestros criterios". La responsable de riesgo de modelos debe corregir tanto las pruebas como la experiencia del cliente.
:::

## Lo que necesita saber
### Transparente y explicable frente a opaco

- Un modelo **transparente** es aquel cuyo funcionamiento puede inspeccionarse y entenderse: puede ver cómo las entradas conducen a las salidas. Un árbol de decisión corto o un modelo lineal con pocas características es transparente: cada peso o regla puede leerse.
- Un modelo **explicable** es aquel para el que puede dar una razón útil de una salida concreta, aunque el modelo en sí sea complejo. Las herramientas de explicación estiman qué entradas pesaron más en una decisión.
- Un modelo **opaco** (caja negra), como una red neuronal profunda o un modelo fundacional grande, tiene millones o miles de millones de parámetros. Nadie puede leer su razonamiento directamente.

La transparencia también abarca el **proceso**: qué datos se usaron, quién construyó el modelo, cómo se probó, cuáles son sus límites y quién lo aprobó.

### Por qué importa

- **Regulación**: las decisiones de crédito, seguros, contratación y sanidad suelen exigir una razón que la persona pueda entender.
- **Confianza**: los clientes y el personal aceptan decisiones que pueden entender.
- **Depuración**: las explicaciones revelan cuándo un modelo se apoya en una característica equivocada o injusta.
- **Responsabilidad**: los modelos documentados tienen responsables y aprobaciones.

### Herramientas de transparencia y explicabilidad

| Herramienta | Qué aporta |
|---|---|
| Amazon SageMaker Model Cards | Un único lugar para documentar un modelo: uso previsto, calificación de riesgo, detalles del entrenamiento, resultados de evaluación, responsables, aprobaciones |
| Amazon SageMaker Clarify | Atribuciones de características basadas en SHAP (valores de Shapley) para modelos completos y predicciones individuales, además de gráficos de dependencia parcial (ya no está abierto a nuevos clientes) |
| Evaluaciones de Amazon Bedrock | Resultados de evaluación documentados y repetibles para FM y bases de conocimiento |
| Modelos de código abierto | Pesos y arquitectura publicados que puede inspeccionar y probar |
| Datos abiertos y documentación | Información publicada sobre las fuentes de datos de entrenamiento |
| Licencias | Condiciones claras sobre cómo puede usarse un modelo y sus salidas |

**SHAP** se basa en el valor de Shapley de la teoría de juegos cooperativos. Asigna a cada característica un valor de importancia para una predicción concreta, por ejemplo "la relación deuda-ingresos bajó esta puntuación más que nada".

### Los compromisos

- **Interpretabilidad frente a rendimiento**: los modelos más simples y transparentes son más fáciles de explicar, pero pueden ser menos exactos con datos complejos. Los modelos complejos pueden puntuar más alto, pero son más difíciles de explicar. Mida ambos: si un modelo transparente está dentro de un margen aceptable del complejo, el transparente puede ser la mejor opción para una decisión regulada.
- **Seguridad frente a transparencia**: publicar todos los detalles de las barreras de protección o de los datos de entrenamiento de un modelo puede ayudar a los atacantes a saltárselas o a exponer datos privados. Parte de la transparencia se ofrece a los auditores y no al público.
- **Las explicaciones son aproximaciones**: las atribuciones de características describen el comportamiento del modelo; no son una prueba de causalidad.

### Diseño centrado en las personas para la IA explicable

- **Transparencia en la decisión de IA**: informe a las personas de cuándo interviene la IA y de qué decidió, en lenguaje sencillo, con las razones principales.
- **Explicaciones accionables**: diga qué cambiaría el resultado ("un saldo menor en la tarjeta de crédito mejoraría su resultado"), no una lista de elementos internos del modelo.
- **Mecanismos de retroalimentación del usuario**: permite que los usuarios cuestionen, corrijan o recurran una decisión, y envía esa retroalimentación a una persona y de vuelta a la mejora del modelo.
- **Nivel de detalle adecuado para cada audiencia**: los clientes necesitan razones sencillas; los auditores necesitan documentación completa y resultados de pruebas.
- **Supervisión humana**: una persona puede revisar y anular las decisiones de alto impacto.

## Cómo funciona en la práctica

El equipo de riesgo de modelos rehace las pruebas y la carta al cliente.

```text
Modelo de crédito: paquete de transparencia (solicitud del regulador REG-88)

SageMaker Model Card: credit-score-v7
  Uso previsto       Préstamos personales sin garantía de hasta 25.000; no para hipotecas
  Calificación riesgo Alto
  Datos de entrenamiento  Solicitudes de 2019-2025, 1,2 M de filas; fuentes y exclusiones enumeradas
  Características     24 (sin atributos protegidos; revisión de proxies adjunta)
  Algoritmo          Árboles con gradient boosting
  Evaluación         AUC 0,81 en el conjunto reservado de 2025; resultados por subgrupo de edad y género
  Explicabilidad     Atribuciones SHAP calculadas por decisión y conservadas 7 años
  Responsable / aprobador  Modelización de riesgo de crédito / Comité de riesgo de modelos, 2026-03-14
  Limitaciones       Los expedientes de crédito finos puntúan con menos fiabilidad; estos casos pasan a revisión manual

Comparativa archivada
  Regresión logística (transparente): AUC 0,78
  Boosted trees + SHAP (elegido):     AUC 0,81
  Justificación: la ganancia se consideró material; la explicabilidad se cumple con SHAP por decisión
```

### La nueva carta al cliente

```text
No hemos podido aprobar su solicitud de préstamo del 12 de noviembre.
Los principales motivos fueron:
  1. Los saldos de sus tarjetas de crédito son altos en comparación con sus ingresos.
  2. Ha tenido dos pagos atrasados en los últimos 12 meses.
Lo que podría ayudar: reducir los saldos de las tarjetas o acumular un historial más largo de pagos puntuales.
Puede pedir que un miembro de nuestro equipo revise esta decisión: responda a esta carta
o llámenos. Una persona, no el ordenador, revisará su caso.
```

Los motivos proceden de las principales atribuciones SHAP de esa solicitud, traducidas a lenguaje sencillo. La vía de recurso es un mecanismo de retroalimentación del usuario: cada recurso se registra, lo revisa una persona, y los resultados alimentan la revisión trimestral del modelo.

### Lo que recibe el regulador

El model card, los resultados de evaluación y por subgrupo, una muestra de decisiones con sus atribuciones, la plantilla de la carta y las estadísticas de recursos. Cada pieza responde a una de las preguntas del regulador.

### Revisión guiada de una solicitud de explicación

Un paquete de explicación debe responder preguntas distintas para lectores distintos. Un cliente necesita un motivo conciso y exacto, y una vía para impugnar una decisión de consecuencias importantes. Quien revise el riesgo del modelo necesita la versión, el uso previsto, la población evaluada, los resultados por subgrupo, el método de atribución de características, las limitaciones y el registro de aprobación. Un ingeniero necesita suficiente detalle para reproducir una predicción concreta e investigar una característica que se comportó de forma inesperada. Incluir los mismos detalles técnicos sin procesar del modelo en cada respuesta no es una transparencia útil. El equipo debe decidir qué evidencia es pública, cuál está disponible para una persona afectada y cuál pertenece a un registro de auditoría con acceso controlado.

Para una predicción individual, la atribución de características puede mostrar qué entradas contribuyeron al resultado del modelo. Describe el comportamiento del modelo para esa predicción, no una explicación causal de las circunstancias de la persona. Una atribución alta para una característica no demuestra que cambiarla produciría el resultado predicho. La explicación también depende del valor de referencia, la representación de las características y la versión del modelo que use la herramienta. Conserve juntas la predicción original y su atribución, anote la versión y el contexto de evaluación, y pida a una persona revisora que compare la explicación con la regla de negocio y los datos de origen. Si parece basarse en un sustituto inválido, trátelo como un hallazgo de revisión del modelo, en vez de reescribir la carta al cliente para que suene más segura.

La documentación permite repetir esas comprobaciones. Una Model Card puede registrar el uso previsto, las fuentes de datos de entrenamiento, las limitaciones conocidas, los resultados de las pruebas, la clasificación de riesgo, el responsable y las aprobaciones. Debe actualizarse cuando cambien el modelo, los datos o el uso. Las evaluaciones de Bedrock pueden ofrecer resultados documentados y reproducibles para un modelo fundacional o una base de conocimiento, pero no sustituyen la evaluación de la decisión de la aplicación ni de sus efectos en los usuarios. Para un modelo entrenado o alojado en otro lugar, registre la arquitectura, la licencia y la documentación de datos disponibles, e indique qué se desconoce. No dé a entender que los pesos publicados revelan todos los datos de entrenamiento ni el razonamiento interno.

La aparente ventaja de rendimiento de un modelo complejo debe sopesarse frente al costo de explicarlo y gobernarlo. Compare las opciones con los mismos datos reservados y el mismo objetivo de decisión. Pregunte si la diferencia es relevante para los usuarios, si el rendimiento por subgrupo es aceptable y si un modelo más sencillo puede alcanzar la calidad requerida. En entornos regulados, la revisión humana y la apelación forman parte del diseño, no son una medida posterior para corregir errores. Registre quién puede anular un resultado, cómo se atiende una impugnación y si los comentarios modifican evaluaciones futuras. Quien revise debe poder rastrear una decisión sin exponer información privada ajena al caso ni publicar detalles que debiliten las salvaguardas.

Un paquete de revisión útil también distingue la evidencia del modelo de la evidencia del flujo de trabajo. Una puntuación estable de referencia indica cómo rindió un modelo en un conjunto de prueba definido; no muestra que las entradas reales sigan la misma distribución, que la aplicación use correctamente el resultado ni que el usuario reciba un aviso comprensible. Mantenga junto a cada resultado la división de datos, la definición de la métrica, la fecha de evaluación y la versión del modelo. Si cambia la población real o la política de decisión, compárela con los supuestos originales y programe una nueva evaluación. Evite comparar la puntuación de una opción en un conjunto de datos con la de un modelo anterior en otro conjunto y llamar a la diferencia una mejora del modelo.

Las explicaciones también necesitan una comprobación de calidad propia. Revise una muestra de atribuciones con especialistas del dominio y situaciones de usuarios afectados. Busque motivos inestables entre entradas casi idénticas, características importantes ausentes o motivos que no puedan traducirse en una explicación veraz y útil. Una persona revisora debe poder discrepar y registrar la razón. Si la herramienta de explicación es aproximada, comunique esa limitación cuando sea pertinente y no presente una clasificación de características como una afirmación causal. Estos controles permiten al equipo dar motivos significativos y mantener la diferencia entre una estimación, una decisión de política y un hecho sobre el cliente.

:::predict La Model Card de un modelo crediticio limita su uso previsto a préstamos personales sin garantía. Un equipo de negocio propone usar la misma puntuación para fijar tarifas de seguros porque su AUC publicado es alto y hay explicaciones por decisión. ¿Qué debe exigir el responsable del riesgo del modelo antes de reutilizarlo?
No considere el rendimiento ni las explicaciones para los préstamos como aprobación para otro uso. Defina el uso propuesto en seguros y la población afectada, revise los requisitos legales y de política, y evalúe el modelo con datos representativos de seguros, incluidos los resultados por subgrupo y las consecuencias de los errores. Documente las nuevas limitaciones, la vía de explicación y apelación, y la supervisión humana requerida en la Model Card y el registro de aprobación. No use la puntuación para fijar tarifas de seguros hasta que el nuevo uso supere su propia revisión.
:::

```oca-lab
{
  "id": "aif-c01-model-explanation-review",
  "type": "branch",
  "title": "Dé un motivo útil y conserve la evidencia de revisión",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "Un cliente impugna el rechazo de un préstamo. El registro actual contiene una atribución SHAP por decisión, pero el borrador de la carta enumera nombres de características sin procesar y no ofrece una vía de apelación. ¿Qué debe preparar el equipo?",
      "choices": [
        {
          "label": "Envíe la lista de características tal como está porque la atribución es el razonamiento causal exacto del modelo.",
          "verdict": "avoid",
          "outcome": "El cliente recibe jerga y una afirmación causal que el método de explicación no demuestra.",
          "explain": "La atribución de características describe el comportamiento del modelo y es una aproximación, no una prueba de que cambiar una característica causaría un resultado distinto. Exprese en lenguaje claro los motivos respaldados y conserve una vía de revisión."
        },
        {
          "label": "Exprese los motivos respaldados en lenguaje claro, indique las principales limitaciones y ofrezca una vía de apelación humana.",
          "verdict": "best",
          "outcome": "El cliente recibe una explicación útil y una forma de impugnar la decisión.",
          "explain": "Las explicaciones centradas en las personas deben ser comprensibles y útiles. Conserve la atribución por decisión y la versión del modelo en el registro controlado para quienes revisan, no como jerga sin explicar dirigida al cliente.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Un regulador pregunta cómo se probó la decisión y quién aprobó la versión del modelo. ¿Qué evidencia debe proporcionar el equipo de riesgo?",
      "choices": [
        {
          "label": "Publique todos los parámetros del modelo y el corpus interno completo de entrenamiento para todos los clientes.",
          "verdict": "avoid",
          "outcome": "La divulgación puede exponer datos privados o detalles sensibles de implementación sin responder a las preguntas concretas del regulador.",
          "explain": "La transparencia debe corresponder al público. Los auditores pueden necesitar evidencia detallada y controlada; los clientes necesitan motivos claros y una vía para impugnar, no acceso irrestricto a datos internos."
        },
        {
          "label": "Proporcione la Model Card vigente, los resultados de evaluación y por subgrupo, el responsable y el registro de aprobación, además de una decisión de muestra con su atribución.",
          "verdict": "best",
          "outcome": "Quien revisa puede relacionar el uso previsto y las limitaciones con la evidencia de pruebas versionada y la rendición de cuentas.",
          "explain": "Una Model Card documenta el uso previsto, el riesgo, los datos, las evaluaciones, los responsables y las aprobaciones. Acompáñela con evidencia por decisión y mantenga controlado el acceso a los detalles sensibles."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Suponer que explicable significa transparente.** Un modelo complejo puede explicarse decisión a decisión sin ser transparente en conjunto.
- **Elegir el modelo más preciso sin valorar la explicabilidad.** En decisiones reguladas, una pequeña ganancia de precisión puede no justificar un modelo opaco.
- **Explicaciones llenas de jerga.** Los clientes necesitan razones sencillas y accionables.
- **No tener un canal de retroalimentación.** Los usuarios deben poder cuestionar y recurrir las decisiones.
- **Documentación que nunca se actualiza.** Mantenga los model cards al día con cada versión.
:::

:::exam-lens Enfoque del examen
- Distinguir modelos transparentes, explicables y opacos.
- Identificar herramientas: SageMaker Model Cards, evaluaciones de Bedrock, Clarify, modelos de código abierto, documentación de datos y licencias.
- Explicar los compromisos entre interpretabilidad y rendimiento, y entre seguridad y transparencia.
- Describir los principios de diseño centrado en las personas: transparencia de la decisión y mecanismos de retroalimentación del usuario.
:::

## Resumen

- Los modelos transparentes pueden leerse directamente; los modelos explicables pueden dar razones de cada salida.
- Los Model Cards documentan en un solo lugar el propósito, los datos, la evaluación, los responsables y los límites.
- Las atribuciones de características SHAP explican qué entradas impulsaron una predicción.
- Pondere la interpretabilidad frente al rendimiento, y la transparencia frente a la seguridad.
- Diga a las personas cuándo decide la IA, déles razones sencillas y ofrézcales una vía para recurrir.
