---
id: cdl-l-3.2b
exam: gcp-cdl
lang: es
title: "Construir con sus propios datos: Gemini Enterprise Agent Platform, Agent Studio, AutoML y BigQuery ML"
summary: "Qué hace Gemini Enterprise Agent Platform, cómo Agent Studio y AutoML permiten a los equipos construir modelos y agentes con sus propios datos, y cómo BigQuery ML ejecuta machine learning con SQL."
---

## Escenario

Una cadena de gimnasios pierde socios cada enero. El equipo de membresías guarda todos los datos de los socios en BigQuery: visitas, clases, pagos y quejas. Los analistas conocen bien SQL, pero nunca entrenaron un modelo. Por su parte, el equipo de marketing quiere un asistente que responda las preguntas de los socios sobre horarios de clases y reglas de membresía, usando los documentos de políticas del propio gimnasio. La directora de operaciones abre una solicitud de proyecto: "Predecir quién va a cancelar para llamarlo primero, y darles a los socios un asistente que conozca nuestras reglas. Sin un nuevo equipo de ciencia de datos."

## Lo que necesita saber
### Gemini Enterprise Agent Platform

**Gemini Enterprise Agent Platform** es la plataforma unificada de Google Cloud para construir, desplegar y administrar modelos de machine learning, aplicaciones de IA generativa y agentes de IA. En lugar de herramientas separadas para cada paso, una sola plataforma cubre todo el ciclo de vida:

- **Acceso a modelos**: Gemini y muchos otros modelos de Google, de socios y abiertos, disponibles a través de Model Garden.
- **Construcción de agentes y apps generativas**: diseñar prompts, basar las respuestas en datos de la empresa, conectar herramientas y probar agentes.
- **Entrenamiento de modelos personalizados**: con AutoML de poco código o con código propio en frameworks populares.
- **Despliegue e inferencia**: ejecutar modelos detrás de endpoints que escalan.
- **Operaciones (MLOps)**: pipelines, monitoreo, evaluación y gobernanza de los modelos en producción.

Los casos de uso de negocio incluyen agentes de atención al cliente, procesamiento de documentos, recomendaciones personalizadas, pronóstico de demanda, detección de fraude y asistentes internos de conocimiento.

### Agent Studio

**Agent Studio** en Agent Platform es el espacio de trabajo donde los equipos diseñan, prueban y refinan prompts, modelos y agentes. Un equipo puede probar distintos modelos, darle instrucciones a un agente, conectarlo a fuentes de datos de la empresa para que sus respuestas se basen en los documentos del gimnasio y evaluar los resultados antes del lanzamiento. Como es en gran parte visual y basado en prompts, los equipos de producto y de negocio pueden participar, no solo los ingenieros.

### AutoML

**AutoML** en Agent Platform entrena modelos personalizados con sus propios datos etiquetados, con poco o ningún código. Proporciona un conjunto de datos y el objetivo que quiere predecir; AutoML se encarga de la ingeniería de características, la selección del modelo y el ajuste. Los objetivos habituales incluyen:

- **Clasificación**: predecir una categoría, como "va a cancelar" o "se queda".
- **Regresión**: predecir un número, como el gasto del mes siguiente.
- **Pronóstico**: predecir una serie de valores futuros, como la demanda diaria de tres meses.

AutoML conviene a equipos con buenos datos y un objetivo claro, pero poca experiencia en ML. La calidad del resultado sigue dependiendo de la calidad y el tamaño de los datos de entrenamiento.

### BigQuery ML

**BigQuery ML** permite crear, entrenar y ejecutar modelos de machine learning dentro de BigQuery usando **SQL** estándar. No hace falta exportar los datos a otra herramienta, lo que ahorra tiempo y reduce el movimiento de datos y su riesgo de gobernanza. Los analistas que conocen SQL pueden:

- Entrenar modelos como regresión lineal y logística, clustering, árboles potenciados y pronóstico de series temporales.
- Evaluar modelos y hacer predicciones con funciones SQL.
- Llamar a Gemini y a otros modelos desde SQL para tareas como resumir el texto de una columna.

La flexibilidad para experimentar es un beneficio clave: un analista puede probar un modelo en una tarde, compararlo con otro y seguir iterando sin mover datos.

| Opción | Quién la usa | Dónde están los datos | Ideal para |
|---|---|---|---|
| Gemini con grounding (Agent Studio) | Desarrolladores, equipos de negocio | Sus documentos y bases de datos | Asistentes y agentes sobre el conocimiento de la empresa |
| AutoML | Analistas, desarrolladores | Datasets de Agent Platform | Predicción personalizada con poco código |
| BigQuery ML | Analistas de SQL | BigQuery | ML rápido sobre datos del warehouse, sin exportar |
| Entrenamiento personalizado | Ingenieros de ML | Cualquiera | Control total, diseños de modelo únicos |

### MLOps en palabras simples

Un modelo no está terminado cuando se entrena. El comportamiento de los clientes cambia, así que un modelo de bajas entrenado el año pasado empeora poco a poco. MLOps es la práctica de operar los modelos en producción como cualquier otro sistema: versionar datos y modelos, reentrenar según un calendario, monitorear la calidad de las predicciones y revertir un modelo malo. Agent Platform incluye pipelines, un registro de modelos y monitoreo para esto. Para la cadena de gimnasios, un pipeline de reentrenamiento mensual y un dashboard de la exactitud de las predicciones bastan para mantener útil el modelo. Los líderes de negocio deberían preguntar quién es dueño del modelo después del lanzamiento, igual que preguntan quién es dueño de una aplicación.

## Cómo funciona en la práctica

Los analistas construyen el modelo de cancelación en BigQuery ML.

```sql
-- Train a model that predicts cancellation
CREATE OR REPLACE MODEL `clubs.churn_model`
OPTIONS (model_type = 'logistic_reg',
         input_label_cols = ['cancelled']) AS
SELECT visits_last_30d, classes_booked, months_member,
       complaints_last_90d, payment_failures, cancelled
FROM `clubs.member_history`
WHERE snapshot_date < '2026-10-01';

-- Score current members
SELECT member_id, predicted_cancelled_probs
FROM ML.PREDICT(MODEL `clubs.churn_model`,
  (SELECT * FROM `clubs.members_current`));
```

### Convertir el puntaje en acción

Cada mañana, los socios con una probabilidad de cancelación alta aparecen en una lista de llamadas para el gerente del gimnasio. Un dashboard de Looker sigue cuántos socios llamados se quedan. El modelo se reentrena cada mes a medida que llegan datos nuevos.

### Construir el asistente para socios

El equipo de marketing usa Agent Studio. Elige un modelo Gemini, escribe instrucciones ("responda solo a partir de las políticas del gimnasio, sea amable, derive al personal las disputas de facturación"), conecta los documentos de políticas y el horario de clases como fuentes de datos y prueba cincuenta preguntas comunes. Después de la revisión del área legal, el asistente se publica en el sitio web del gimnasio.

### Cuándo elegirían AutoML

Si más adelante el equipo de operaciones quiere clasificar fotos de equipos de gimnasio rotos enviadas por los socios, SQL no es la herramienta correcta. La clasificación de imágenes de AutoML, entrenada con fotos etiquetadas, encajaría mejor.

## Errores comunes

- **Exportar datos del warehouse solo para entrenar un modelo simple.** BigQuery ML entrena donde ya están los datos.
- **Suponer que AutoML no necesita buenos datos.** Reduce el código, no la necesidad de datos limpios, etiquetados y representativos.
- **Hacer fine-tuning o entrenar cuando basta el grounding.** Para respuestas a partir de documentos de la empresa, basar un modelo fundacional en esos datos suele ser más rápido y más fácil de mantener actualizado.
- **Lanzar un agente sin evaluarlo.** Pruebe preguntas comunes y difíciles y defina cuándo se pasa el caso a una persona.
- **Tratar la plataforma como algo solo para científicos de datos.** Agent Platform también sirve a desarrolladores, analistas y equipos de negocio.

## Enfoque del examen

- Describa qué hace Gemini Enterprise Agent Platform en todo el ciclo de vida de la IA y nombra casos de uso.
- Explique cómo Agent Studio y AutoML ayudan a construir modelos y agentes con datos de la empresa.
- Explique cómo BigQuery ML entrena y ejecute modelos con SQL estándar en BigQuery.
- Elija entre basar un modelo fundacional en sus datos, AutoML, BigQuery ML y entrenamiento personalizado.

## Resumen

- Gemini Enterprise Agent Platform unifica modelos, agentes, entrenamiento, inferencia y MLOps.
- Agent Studio es donde los equipos diseñan, basan en datos y prueban prompts y agentes.
- AutoML entrena modelos personalizados con sus datos y poco código.
- BigQuery ML crea y ejecuta modelos con SQL donde están los datos.
- Elija la opción que encaje con sus habilidades, la ubicación de los datos y qué tan única es la necesidad.
