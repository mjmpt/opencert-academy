---
id: aif-l-1.3b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: es
title: MLOps, métricas de modelo y métricas de negocio
summary: Las prácticas de MLOps que hacen el ML repetible y listo para producción, cómo leer exactitud, precisión, recall y F1, y las métricas
  de negocio que muestran si un modelo merece seguir funcionando.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/mlops.html
  title: MLOps (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - mlops
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html
  title: Data and model quality monitoring with Amazon SageMaker Model Monitor
  checked: 2026-11-24
  expect:
  - model monitor
  - data quality
  - model quality
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/pipelines.html
  title: Amazon SageMaker Pipelines
  checked: 2026-11-24
  expect:
  - pipelines
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-registry.html
  title: Model Registry (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - model registry
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/autopilot-metrics-validation.html
  title: Metrics and validation (Amazon SageMaker Autopilot)
  checked: 2026-11-24
  expect:
  - precision
  - recall
  - harmonic mean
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
Un grupo hospitalario tiene en funcionamiento un modelo que predice qué pacientes no acudirán a su cita ambulatoria, para que el personal los llame el día anterior. Al principio funcionó bien. Seis meses después, los responsables de las clínicas se quejan: las listas de llamadas están llenas de personas que acuden de todos modos, y muchas de las ausencias nunca fueron llamadas. El científico de datos que construyó el modelo se ha ido, el cuaderno de entrenamiento ya no se ejecuta y nadie sabe qué versión está en producción. El nuevo líder de ML recibe el ticket de incidencia y dos objetivos: hacer el proceso repetible y demostrar con números si el modelo sigue valiendo la pena.
:::

## Lo que necesita saber
### Qué es MLOps

**MLOps** aplica las ideas de DevOps al aprendizaje automático. Es el conjunto de prácticas que lleva un modelo desde el experimento hasta un sistema de producción fiable y lo mantiene sano. La guía del examen enumera las ideas clave:

- **Experimentación**: registrar cada ejecución de entrenamiento, sus datos, código, parámetros y resultados, para poder compararlas y reproducirlas.
- **Procesos repetibles**: el entrenamiento y el despliegue se ejecutan como flujos automatizados, no a mano desde un portátil.
- **Sistemas escalables**: el mismo flujo funciona con más datos, más modelos y más equipos.
- **Gestión de la deuda técnica**: los sistemas de ML acumulan deuda oculta, como dependencias de datos no documentadas, código de pegamento y características obsoletas. MLOps la mantiene visible y la limpia.
- **Preparación para producción**: modelos versionados, aprobaciones, planes de reversión, seguridad y monitorización antes de que un modelo entre en vivo.
- **Monitorización del modelo**: vigilar los datos de entrada y la calidad de las predicciones en producción.
- **Reentrenamiento del modelo**: reentrenar con datos frescos según un calendario o cuando la monitorización detecte deriva.

### Deriva: por qué se degradan los modelos

Un modelo aprende el mundo tal como era en los datos de entrenamiento. Cuando el mundo cambia, la exactitud cae.

- **Deriva de datos**: cambian los datos de entrada. Tras abrir clínicas de tarde en el hospital, cambiaron los horarios de las citas.
- **Deriva de concepto**: cambia la relación entre las entradas y el resultado. Un nuevo servicio de recordatorios por mensaje de texto cambió quién no acude a sus citas.

**SageMaker Model Monitor** compara los datos en vivo y las predicciones con una línea base y emite alertas sobre la calidad de los datos, la calidad del modelo, la deriva de sesgo y la deriva de la atribución de características.

### MLOps en AWS

| Necesidad | Función de SageMaker AI |
|---|---|
| Automatizar la preparación de datos, el entrenamiento, la evaluación y el registro | SageMaker Pipelines |
| Versionar modelos, registrar métricas y aprobar para producción | SageMaker Model Registry |
| Detectar problemas de deriva y calidad | SageMaker Model Monitor |
| Seguir experimentos y ejecuciones | Seguimiento de experimentos de SageMaker AI |
| Infraestructura repetible | Infraestructura como código, CI/CD |

### Métricas de rendimiento del modelo para clasificación

Todo parte de la **matriz de confusión**:

| | Realmente positivo (ausencia) | Realmente negativo (asiste) |
|---|---|---|
| Predicho positivo | Verdadero positivo (TP) | Falso positivo (FP) |
| Predicho negativo | Falso negativo (FN) | Verdadero negativo (TN) |

- **Exactitud (accuracy)** = (TP + TN) / todas las predicciones. La proporción de predicciones acertadas. Engaña cuando las clases están desbalanceadas: si solo el 10 por ciento de los pacientes no acude a su cita, un modelo que siempre dice "asiste" tiene un 90 por ciento de exactitud y no sirve para nada.
- **Precisión (precision)** = TP / (TP + FP). De los pacientes que marcamos, ¿cuántos realmente faltaron? Una precisión alta significa pocas llamadas desperdiciadas. Importa cuando un falso positivo es costoso.
- **Recall (sensibilidad)** = TP / (TP + FN). De los pacientes que realmente faltaron, ¿cuántos marcamos? Un recall alto significa pocas ausencias sin detectar. Importa cuando un falso negativo es costoso, como pasar por alto un caso de cáncer.
- **Puntuación F1** = 2 x (precisión x recall) / (precisión + recall), la media armónica de ambas. Es útil cuando necesita equilibrio y las clases están desbalanceadas.
- **AUC** (área bajo la curva ROC) resume el rendimiento en todos los umbrales. 0,5 no es mejor que el azar; 1 es perfecto.

En regresión, las métricas habituales son **MAE**, **MSE**, **RMSE** y **R cuadrado**: miden cuánto se alejan las predicciones de los números reales.

### Métricas de negocio

Un modelo puede puntuar bien y aun así perder dinero. La guía del examen enumera métricas de negocio que hay que seguir junto con las métricas del modelo:

- **Costo por usuario** o por predicción: costos de alojamiento, inferencia y soporte divididos entre el uso.
- **Costos de desarrollo**: personas, etiquetado de datos, cómputo de entrenamiento.
- **Opinión de los clientes**: quejas, puntuaciones de satisfacción, opinión del personal sobre la herramienta.
- **Retorno de la inversión (ROI)**: (beneficio menos costo) / costo durante un periodo.

## Cómo funciona en la práctica

El líder de ML extrae las predicciones de producción del mes pasado y los registros reales de asistencia, y después calcula las métricas.

```text
Modelo de ausencias: últimos 30 días (12.000 citas)

                     Ausencia real   Asistió realmente
Predicho ausencia         540              1.460
Predicho asiste           660              9.340

Exactitud = (540 + 9.340) / 12.000         = 0,82
Precisión = 540 / (540 + 1.460)            = 0,27
Recall    = 540 / (540 + 660)              = 0,45
F1        = 2 x 0,27 x 0,45 / (0,27+0,45)  = 0,34

En el lanzamiento (conjunto de validación): precisión 0,41, recall 0,72, F1 0,52
```

La exactitud sigue pareciendo buena con 0,82, y por eso nadie lo notó. La precisión y el recall cayeron bruscamente: el personal desperdicia la mayoría de las llamadas, y más de la mitad de las ausencias nunca se llaman. Esto coincide con la queja de los responsables de las clínicas.

### Visión de negocio

```text
Costo de un hueco de cita no ocupado:          120
Ausencias evitadas el mes pasado (estimación): 540 marcadas x 35% ahorradas por la llamada = 189
Beneficio:                                     189 x 120 = 22.680
Costo: alojamiento + 2.000 llamadas x coste de personal de 3 = 1.800 + 6.000 = 7.800
ROI del mes pasado: (22.680 menos 7.800) / 7.800  = 1,9
ROI en el lanzamiento (mismo método):             unos 3,6
```

El modelo sigue pagándose solo, pero la mitad de bien que en el lanzamiento.

### La solución de MLOps

El líder de ML reconstruye el proceso como un flujo de SageMaker Pipelines: extraer los últimos 18 meses de citas, preparar las características, entrenar, evaluar con el mes más reciente y registrar el modelo en Model Registry solo si el recall es de al menos 0,65 y la precisión de al menos 0,35. Un gerente aprueba la nueva versión antes del despliegue. Model Monitor se ejecuta sobre los datos de entrada diarios con alertas de deriva, y el flujo se vuelve a ejecutar cada trimestre. Cada versión tiene ahora registrados sus datos, código, métricas y aprobador.

### Ejemplo resuelto: interpretar el cambio de métricas según los costos de la clínica

La tabla de 12 000 citas aporta más evidencias útiles que la exactitud por sí sola. La distribución de clases está desequilibrada, así que un modelo puede predecir correctamente muchas asistencias y aun así pasar por alto una gran proporción de las ausencias. Una precisión de 0.27 significa que solo se predijo correctamente a una minoría de los pacientes contactados; una exhaustividad de 0.45 significa que no se identificó a más de la mitad de las ausencias reales. La caída respecto de los valores iniciales debe motivar una revisión de los cambios en los datos de entrada, el etiquetado de resultados y el umbral operativo, pero no demuestra una causa única. Las consultas vespertinas y los recordatorios son cambios plausibles que conviene investigar, porque pueden modificar los patrones de entrada o la relación entre las características y la asistencia. Compara la población actual con la referencia de entrenamiento y verifica la calidad de los datos antes de interpretar una señal de deriva. Después, evalúa si un modelo candidato reentrenado mejora el equilibrio entre las ausencias no detectadas y las llamadas innecesarias con un conjunto de validación apropiado. También se debe revisar el cálculo de negocio: una estimación de citas evitadas no demuestra por sí sola que las llamadas hayan producido ese resultado. Haz seguimiento de los resultados operativos reales junto con las métricas y los costos del modelo. Mantén visible la versión implementada y su aprobación para que el personal sepa qué puntuaciones guiaron su trabajo.

### Nota de revisión: presenta las medidas del negocio junto a las puntuaciones del modelo

Antes de implementar un reemplazo, compara la cantidad prevista de llamadas del personal con la capacidad de la clínica y confirma que la lista de predicciones llegue a tiempo al equipo adecuado. Documenta el equilibrio aceptado entre las ausencias no detectadas y las llamadas innecesarias, y vuelve a revisarlo cuando cambie el umbral. Una comparación con versiones registradas permite interpretar resultados posteriores, en lugar de convertir un cambio de métricas en un reemplazo inexplicado del modelo.

:::predict El modelo de ausencias ahora tiene exactitud de 0.82, precisión de 0.27 y exhaustividad de 0.45, cifras inferiores a las iniciales. También cambiaron las consultas vespertinas y los recordatorios. ¿Qué debería investigar la persona responsable de aprendizaje automático?
Trata la caída como un problema de calidad en producción, pese a la cifra de exactitud. Compara los datos de entrada y los resultados actuales con la referencia para detectar cambios en los datos o en el concepto; verifica las etiquetas y el comportamiento del umbral. Después, evalúa un modelo candidato con datos reservados y compara el costo de las llamadas del personal y los resultados de las citas antes de aprobar su promoción.
:::

:::warning Errores comunes
- **Mirar solo la exactitud.** Con datos desbalanceados, la exactitud oculta el fallo. Siga la precisión, el recall y la F1.
- **Confundir precisión con recall.** La precisión pregunta "de mis alertas, ¿cuántas acertaron?". El recall pregunta "de los casos reales, ¿cuántos detecté?".
- **No controlar las versiones de los modelos.** Sin un registro no puede saber qué modelo está activo ni volver atrás.
- **Reentrenar a mano cuando alguien se acuerda.** Usa un flujo con programación o con un disparador de deriva.
- **Ignorar las métricas de negocio.** Un modelo con buena F1 puede tener un ROI negativo si ejecutarlo cuesta más de lo que ahorra.
:::

:::exam-lens Enfoque del examen
- Describir las prácticas de MLOps: experimentación, repetibilidad, escalabilidad, deuda técnica, preparación para producción, monitorización y reentrenamiento.
- Nombrar SageMaker Pipelines, Model Registry y Model Monitor y lo que hace cada uno.
- Calcular e interpretar exactitud, precisión, recall y F1, y elegir cuál importa más en un escenario.
- Elegir métricas de negocio como costo por usuario, costo de desarrollo, opinión de los clientes y ROI para juzgar un modelo.
:::

## Resumen

- MLOps hace el ML repetible: flujos, modelos versionados, aprobaciones, monitorización y reentrenamiento.
- La deriva de datos y la deriva de concepto degradan los modelos; Model Monitor la detecta.
- La precisión limita las falsas alarmas, el recall limita los casos no detectados, la F1 equilibra ambos; la exactitud engaña con datos desbalanceados.
- Las métricas de negocio como el costo por usuario y el ROI deciden si un modelo merece seguir funcionando.
- Valide las nuevas versiones de modelos con métricas acordadas antes de que lleguen a producción.
