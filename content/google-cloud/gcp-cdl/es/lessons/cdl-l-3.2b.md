---
id: cdl-l-3.2b
exam: gcp-cdl
exam_version: "exam guide launched 2026-08-12"
objective_ids: [cdl-3.2]
lang: es
title: "Construir con sus propios datos: Gemini Enterprise Agent Platform, Agent Studio, AutoML y BigQuery ML"
summary: "Qué hace Gemini Enterprise Agent Platform, cómo Agent Studio y AutoML permiten a los equipos construir modelos y agentes con sus propios datos, y cómo BigQuery ML ejecuta machine learning con SQL."
origin: ai-draft
sources:
  - url: https://cloud.google.com/vertex-ai/docs/start/introduction-unified-platform
    title: "Introduction to machine learning on Gemini Enterprise Agent Platform (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["Gemini Enterprise Agent Platform", "AutoML"]
  - url: https://cloud.google.com/vertex-ai/docs/beginner/beginners-guide
    title: "Beginner's guide to AutoML (Gemini Enterprise Agent Platform documentation)"
    checked: 2026-11-24
    expect: ["AutoML"]
  - url: https://cloud.google.com/bigquery/docs/bqml-introduction
    title: "Introduction to AI and ML in BigQuery (Google Cloud documentation)"
    checked: 2026-11-24
    expect: ["SQL", "BigQuery ML"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Retener socios del gimnasio con habilidades SQL existentes
Una cadena regional de gimnasios pierde socios cada enero tras las inscripciones de Año Nuevo. Todas las visitas, reservas, pagos y reclamos ya residen en **BigQuery**, administrados por analistas que dominan SQL pero no Python ML. En paralelo, marketing desea un asistente web que responda preguntas estrictamente con políticas oficiales y horarios de clases. La dirección impone una restricción clara: entregar ambas soluciones rápido sin contratar un equipo nuevo de ciencia de datos.
:::

## Gemini Enterprise Agent Platform y Agent Studio

**Gemini Enterprise Agent Platform** unifica todo el ciclo de vida de IA y ML en un único entorno gobernado en lugar de ensamblar herramientas aisladas:

- **Model Garden (acceso a modelos)**: elija entre Gemini, modelos fundacionales de socios y modelos open-weight bajo una sola API consistente.
- **Agentes y aplicaciones generativas**: diseñe prompts, fundamente respuestas en documentos o bases corporativas, conecte herramientas autorizadas y evalúe comportamiento con seguridad.
- **Entrenamiento personalizado**: construya modelos predictivos con **AutoML** de bajo código o con código propio en PyTorch y TensorFlow.
- **Despliegue y servicio**: exponga endpoints de predicción administrados y escalables detrás de controles **IAM** y **VPC**.
- **MLOps**: automatice pipelines, versionado en registro de modelos, monitoreo de deriva y gobernanza continua.

Dentro de la plataforma, **Agent Studio** ofrece un espacio visual donde desarrolladores, analistas y equipos de producto crean prototipos de prompts en colaboración, comparan modelos lado a lado, conectan documentos internos para **grounding** y ejecutan pruebas de evaluación antes de publicar asistentes frente al cliente.

## AutoML frente a BigQuery ML

| Capacidad | **Agent Studio (Gemini)** | **AutoML** | **BigQuery ML** | **Entrenamiento propio** |
|---|---|---|---|---|
| Constructor principal | Desarrolladores, producto | Analistas, desarrolladores | **Analistas SQL** | Ingenieros ML |
| Dónde viven los datos | Documentos y BD conectadas | Datasets de Agent Platform | Directamente en **BigQuery** | Cualquier almacén |
| Mejor caso de uso | Asistentes de conocimiento | ML tabular/imagen bajo código | Pronósticos y churn con SQL | Arquitecturas novedosas |
| Código requerido | Bajo (visual + prompts) | Muy bajo (UI / API) | Solo SQL estándar | Python / frameworks |

**AutoML** automatiza ingeniería de características, selección de algoritmos y ajuste de hiperparámetros para tres objetivos clásicos: **clasificación** (etiquetas como "cancelará" frente a "seguirá activo"), **regresión** (valores numéricos como gasto mensual) y **pronóstico** (series de tiempo futuras como demanda semanal). **BigQuery ML** elimina exportaciones innecesarias permitiendo crear, evaluar y ejecutar modelos directamente dentro del warehouse usando **SQL** (`CREATE MODEL`, `ML.PREDICT`). Los datos sensibles de clientes nunca abandonan el límite de gobernanza de BigQuery, acortando experimentos de semanas a tardes e incluso invocando **Gemini** desde SQL para resumir columnas de texto.

## MLOps, gobernanza, evaluación previa y control de negocio

Ningún modelo termina al completar el entrenamiento: los cambios estacionales, precios y competidores degradan lentamente su precisión (**deriva del modelo**). **MLOps** aplica disciplina de ingeniería productiva a la IA versionando datos y artefactos, automatizando reentrenamientos y monitoreando calidad en vivo. Dentro de **Gemini Enterprise Agent Platform**, los datos permanecen protegidos bajo **IAM de privilegio mínimo**, **VPC Service Controls** y **Cloud Audit Logs**.

Antes de publicar asistentes construidos en **Agent Studio**, exija cuatro evaluaciones estructuradas:

- **Fundamentación fáctica**: compruebe que las respuestas citen políticas aprobadas y rechacen inventar descuentos o reglas inexistentes.
- **Seguridad y cumplimiento**: pruebe ataques de jailbreak, contenido inapropiado e intentos de extracción de datos personales antes del lanzamiento.
- **Presupuestos de latencia y costo**: mida tiempos medianos de respuesta y consumo de tokens por conversación para mantener sostenibilidad económica.
- **Transferencia humana fluida**: defina disparadores claros (disputas de cobro, intención de cancelación, reclamos complejos) que deriven al personal con un resumen conciso.

Trate prompts, índices de grounding y consultas SQL como software productivo bajo control de versiones Git, revise cambios por pares y vincule cada modelo a un **KPI de negocio** revisado mensualmente en **Looker** para confirmar impacto real en retención y margen.

## Cómo elegir entre grounding, AutoML, BigQuery ML y entrenamiento propio

Ante un nuevo requerimiento, suba progresivamente por la escalera de complejidad:

- **Preguntas sobre documentos y políticas internas**: use **Agent Studio** con **Gemini** fundamentado en sus propios archivos mediante grounding; el mantenimiento consiste en actualizar documentos, no en reentrenar redes neuronales.
- **Modelos tabulares sobre datos ya presentes en BigQuery**: arranque con **BigQuery ML** usando SQL estándar para iterar en tardes sin mover datos sensibles fuera del warehouse.
- **Clasificación de imágenes, texto o tablas con poco código**: aproveche **AutoML** dentro de **Gemini Enterprise Agent Platform** cuando cuente con buenos datos etiquetados y pocos especialistas ML.
- **Arquitecturas novedosas de alto valor diferencial**: reserve entrenamiento personalizado en PyTorch o TensorFlow únicamente cuando las opciones anteriores no alcancen el objetivo.

Capture siempre los casos límite escalados por usuarios humanos dentro de un conjunto curado de evaluación para que cada lanzamiento mensual mejore precisión, seguridad y satisfacción del cliente de forma comprobable.

## Calificación de bajas directamente en BigQuery

```sql
-- Train churn classifier directly inside BigQuery
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current active members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

Cada mañana, los socios con alta probabilidad de cancelación aparecen en la lista de llamadas del gerente mientras marketing prueba cincuenta preguntas frecuentes en **Agent Studio** antes de activar el asistente público. Si más adelante instalaciones necesita clasificar fotos de equipos dañados, **AutoML** para imágenes supera a las tablas SQL.

:::predict Un analista quiere pronosticar los ingresos del próximo trimestre desde tablas históricas limpias ya alojadas en BigQuery, sin aprender Python ni sacar PII del warehouse. Qué herramienta conviene más?
**BigQuery ML.** Permite entrenar, evaluar y predecir dentro de BigQuery usando **SQL** estándar, eliminando exportaciones y conservando intactas las políticas de gobernanza.
:::

:::warning AutoML y Agent Studio reducen código, no la obligación de evaluar
Las herramientas de bajo código jamás sustituyen datos bien etiquetados ni pruebas estructuradas. Ejecute evaluaciones de casos límite, políticas de seguridad y **reglas de derivación humana** antes de exponer agentes a clientes reales.
:::

:::exam-lens Qué evalúa Cloud Digital Leader en cdl-3.2b
Explique cómo **Gemini Enterprise Agent Platform** unifica modelos, agentes, entrenamiento, despliegue y **MLOps**. Contraste **Agent Studio** (grounding visual), **AutoML** (clasificación, regresión y pronóstico con poco código), **BigQuery ML** (SQL sin exportar datos) y **entrenamiento personalizado**.
:::
