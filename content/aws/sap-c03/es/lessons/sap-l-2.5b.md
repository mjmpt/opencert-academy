---
id: sap-l-2.5b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-2.5
lang: es
title: 'Gobernanza de AI responsable: evaluación, supervisión y supervisión humana en sistemas de ML'
summary: Las métricas de equidad pertenecen junto a las de precisión en la aprobación. La supervisión de deriva detecta cambios del mundo que
  las comprobaciones de salud pierden. Las anulaciones son señal de entrenamiento y evidencia de gobernanza, no defectos. La puntuación en sombra
  prueba un modelo candidato antes de que decida. La reproducibilidad de decisiones pasadas exige modelos y datos versionados.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI (AWS)
  checked: 2026-12-10
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend (AWS)
  checked: 2026-12-10
  expect:
  - comprehend
- url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/WhatIsCloudWatch.html
  title: What is Amazon CloudWatch (AWS)
  checked: 2026-12-10
  expect:
  - cloudwatch
- url: https://docs.aws.amazon.com/audit-manager/latest/userguide/what-is.html
  title: What is AWS Audit Manager (AWS)
  checked: 2026-12-10
  expect:
  - audit manager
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
Una entidad prestamista usa un modelo de aprendizaje automático para marcar solicitudes para revisión. Los reguladores preguntan cómo se probó el modelo frente a sesgos entre grupos protegidos, qué ocurre cuando los datos de entrada derivan, quién puede anular una marca, y cómo una persona solicitante puede obtener una decisión humana. El equipo de ciencia de datos tiene notebooks y un endpoint desplegado pero ninguna supervisión formal ni rastro de revisión. Usted necesita una gobernanza que cubra el ciclo de vida del modelo desde los datos de entrenamiento hasta el comportamiento de anulación.
:::

## Lo que necesita saber

### Evaluación antes del despliegue

La AI responsable empieza con los datos de entrenamiento y el diseño de evaluación. Amazon SageMaker Clarify puede analizar conjuntos de datos y modelos en busca de medidas de sesgo e información de explicabilidad antes y después del despliegue. Los conjuntos de evaluación deben representar a la población que el modelo puntuará, incluidos grupos protegidos donde la regulación exige análisis de impacto dispar, reservados del conjunto de entrenamiento para que las métricas sean honestas. Los umbrales de rendimiento cubren medidas estilo precisión y medidas de equidad juntas, porque un modelo puede ser preciso en promedio mientras falla en un subgrupo. Las tarjetas de modelo o documentación equivalente registran uso previsto, procedencia de datos de entrenamiento, resultados de evaluación, limitaciones conocidas y usos prohibidos.

Para sistemas generativos la misma disciplina aparece como conjuntos de evaluación externos con casos adversariales y fuera de alcance, comprobaciones de cita y comportamiento de rechazo, como se trató en la lección anterior. Para sistemas predictivos, la prueba retrospectiva en periodos históricos y el análisis de sensibilidad sobre características de entrada revelan fragilidad antes de que las personas solicitantes la experimenten. La aprobación de despliegue debe exigir el registro de evaluación, no solo un enlace a un notebook. El examen trata la evidencia de evaluación como un componente de arquitectura con responsable y ubicación, junto al propio endpoint.

La reproducibilidad de versiones es la propiedad de gobernanza que las personas auditoras e investigadoras realmente prueban. Una decisión impugnada meses después exige la versión exacta del modelo, la versión de la canalización de características, la configuración de umbrales y la instantánea de entrada que la produjo, retenidos bajo los mismos controles de acceso que los datos de producción. La disciplina estilo registro de modelos de SageMaker, el seguimiento de experimentos y el versionado de datos convierten ese requisito en artefactos guardados en lugar de arqueología en notebooks. Los resultados de anulaciones pertenecen al mismo conjunto de registros, porque el desacuerdo de revisoras concentrado en un segmento es a menudo la primera señal medible de deriva o sesgo que las métricas agregadas pierden. Los disparadores de reentrenamiento combinan entonces revalidación programada con disparadores por evento como alarmas de deriva, picos de tasa de anulación y cambios de población de entrada desde un canal nuevo. Cada reentrenamiento repite la evaluación de sesgo y calidad antes de promover, y la versión anterior permanece desplegable hasta que la nueva completa la comparación en sombra. Las organizaciones que retienen esta cadena pueden responder con precisión una pregunta de un regulador sobre cualquier decisión histórica, mientras las organizaciones que sobrescriben endpoints en lugar pueden solo describir el comportamiento actual y esperar que coincida con el pasado.

### Supervisar deriva, calidad y resultados en producción

Los modelos decaen cuando cambia el mundo. SageMaker Model Monitor sigue deriva de datos, deriva de modelo y calidad de predicción para endpoints desplegados, usando líneas base desde la distribución de entrenamiento y trabajos estadísticos horarios o diarios, emitiendo métricas y alarmas de CloudWatch. La deriva de entrada, como un canal nuevo de solicitud con distribuciones distintas de campos, advierte que las puntuaciones pueden ser poco fiables aunque el endpoint esté técnicamente sano. La supervisión de resultados compara predicciones con resultados observados después donde llegan etiquetas, cerrando el bucle que las métricas puras de deriva no pueden cerrar. Para servicios administrados de AI, el muestreo de calidad de salidas y las tasas de revisión humana cumplen el rol análogo.

La supervisión necesita manuales de respuesta. Una alarma de deriva debe nombrar la acción: pausar decisiones automáticas para el segmento afectado, volver a un proceso basado en reglas, reentrenar con datos recientes representativos, o revertir a la versión anterior del modelo. Los umbrales fijados durante la evaluación dan al manual números sobre los que actuar. Los despliegues versionados con puntuación en sombra permiten a un modelo candidato probarse en tráfico vivo sin afectar decisiones. La supervisión continua sin una respuesta definida es información, no gobernanza.

### Supervisión humana, anulación y apelación

Las decisiones de alto impacto necesitan una ruta humana que sea real en el diseño del sistema. El modelo prestamista marca solicitudes para revisión en lugar de rechazar automáticamente, las personas revisoras ven los códigos de motivo y los factores clave que el modelo usó, y las anulaciones se registran con identidad de la persona revisora y su justificación. Las personas solicitantes reciben motivos de acción adversa derivados de los factores del modelo y una ruta para pedir reconsideración humana con datos corregidos. Estos flujos son trabajo de diseño de producto y API: la respuesta del endpoint incluye campos de explicación, el sistema de casos guarda resultados de anulación, y los patrones de anulación alimentan la revisión periódica de sesgos.

La gobernanza asigna responsables en todo el ciclo de vida. La propiedad del riesgo del modelo reside fuera del equipo de desarrollo, la revalidación periódica repite la evaluación con datos actuales, y los cambios en características, umbrales o datos de entrenamiento activan revisión proporcional al impacto. El tratamiento de incidentes cubre un sesgo o fallo de calidad descubierto: congelar el uso automático para el segmento, notificar a la persona responsable, y preservar versiones de modelo y datos para investigación. El acceso a datos de entrenamiento en SageMaker necesita la misma disciplina de IAM, KMS y VPC endpoints que los datos de producción. La respuesta profesional presenta evaluación, supervisión, supervisión humana y responsabilidad versionada como un solo sistema en torno al modelo.

## Cómo funciona en la práctica

Añada análisis de sesgo de Clarify a la canalización de entrenamiento y Model Monitor al endpoint, con captura de anulaciones en el sistema de casos. El bloque de comandos enumera endpoints de SageMaker como el inventario al que adjuntar supervisión.

```bash
aws sagemaker list-endpoints --region us-east-1
aws sagemaker describe-endpoint --endpoint-name lending-review --region us-east-1
```

Paso 1: documente uso previsto, usos prohibidos e impacto de la decisión. Construya datos de evaluación que representen cada segmento de solicitantes, ejecute el análisis de sesgo y explicabilidad de Clarify, y registre métricas por grupo junto a métricas de precisión en el registro de aprobación del modelo.

Paso 2: despliegue mediante un endpoint versionado con puntuación en sombra para candidatos. Active Model Monitor con líneas base desde datos de entrenamiento y alarmas de CloudWatch para deriva de datos, deriva de modelo y desviaciones de calidad de predicción.

Paso 3: devuelva códigos de motivo con cada marca, exija revisión humana para rechazos, y guarde anulaciones de revisoras con justificación en el sistema de casos. Ofrezca la ruta de apelación de la persona solicitante con tratamiento de datos corregidos.

Paso 4: programe revalidación periódica y revisiones de deriva con la persona responsable de riesgo del modelo fuera del equipo de desarrollo. Ensaye la ruta de congelación: desactive la marca automática para un segmento y vuelva a revisión manual sin perder solicitudes.

### Comparación

| Etapa de gobernanza | Mecanismo | Evidencia de salida |
| --- | --- | --- |
| Evaluación previa al despliegue | Análisis de sesgo de Clarify y conjuntos de pruebas reservados | Tarjeta de modelo con métricas por grupo y de precisión |
| Despliegue controlado | Endpoint versionado y puntuación en sombra | Registro de comparación candidato frente a actual |
| Supervisión en producción | Alarmas de deriva y calidad de Model Monitor | Informes de deriva y acciones de respuesta |
| Supervisión humana | Códigos de motivo, anulación de revisora, ruta de apelación | Registro de anulaciones con justificación y revisora |
| Aseguramiento periódico | Revalidación programada por una persona responsable independiente | Informe de revalidación y aprobaciones de cambio |

:::predict La precisión general del modelo de préstamos se mantiene estable, pero Model Monitor detecta un nuevo canal de solicitudes cuyas distribuciones de entrada difieren de la referencia de entrenamiento, y aumentan las anulaciones de revisores en ese canal. ¿Qué debe hacer el responsable del riesgo antes de permitir allí decisiones automatizadas?
Suspenda las decisiones automatizadas para el canal afectado, derive los casos a revisión humana, preserve las pruebas del modelo y de las entradas, e investigue la deriva y los patrones de anulación. Vuelva a validar la calidad y la equidad entre subgrupos con datos recientes representativos antes de decidir si un modelo corregido puede volver tras una comparación en modo sombra.
:::

:::warning Errores comunes
- Desplegar por precisión promedio sin medir nunca resultados para grupos protegidos.
- Supervisar solo la salud del servidor, así la deriva de entrada degrada decisiones sin aviso.
- Permitir que el modelo rechace automáticamente sin códigos de motivo, revisión humana ni ruta de apelación.
- Reentrenar con datos recientes sin repetir la evaluación de sesgo para la versión nueva.
- Mantener versiones de modelo e instantáneas de entrenamiento irrecuperables para investigación.
:::

:::exam-lens Enfoque del examen
- Evalúe sesgo, explicabilidad y precisión en datos reservados representativos antes de la aprobación.
- Supervise deriva y calidad de predicción en producción con manuales de respuesta alarmados.
- Mantenga revisión humana, códigos de motivo y rutas de apelación en el diseño de la decisión.
- Versione modelos y datos para poder reproducir cualquier decisión histórica.
- Asigne propiedad independiente del riesgo del modelo y revalidación periódica.
:::

## Resumen

- Las métricas de equidad pertenecen junto a las de precisión en la aprobación.
- La supervisión de deriva detecta cambios del mundo que las comprobaciones de salud pierden.
- Las anulaciones son señal de entrenamiento y evidencia de gobernanza, no defectos.
- La puntuación en sombra prueba un modelo candidato antes de que decida.
- La reproducibilidad de decisiones pasadas exige modelos y datos versionados.
