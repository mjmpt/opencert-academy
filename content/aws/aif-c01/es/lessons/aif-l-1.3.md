---
id: aif-l-1.3
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.3
lang: es
title: 'El ciclo de vida de desarrollo de IA y ML: etapas del flujo, orígenes de los modelos y opciones de producción'
summary: Las etapas de un flujo de ML desde el objetivo de negocio hasta la monitorización, de dónde vienen los modelos, cómo se sirven en producción
  y qué servicios de AWS apoyan cada etapa.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI?
  checked: 2026-11-24
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/wellarchitected/latest/machine-learning-lens/machine-learning-lens.html
  title: Machine Learning Lens (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - machine learning lens
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/sms.html
  title: Amazon SageMaker Ground Truth
  checked: 2026-11-24
  expect:
  - ground truth
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/feature-store.html
  title: Amazon SageMaker Feature Store
  checked: 2026-11-24
  expect:
  - feature store
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/studio-jumpstart.html
  title: SageMaker JumpStart (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - jumpstart
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: What is Amazon Bedrock?
  checked: 2026-11-24
  expect:
  - amazon bedrock
  - foundation models
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - kiro
  - amazon quick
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
Una compañía eléctrica quiere predecir qué transformadores de su red tienen probabilidades de fallar en los próximos 90 días, para que las cuadrillas de campo los reemplacen antes de un corte de suministro. Un científico de datos construyó el trimestre pasado un modelo prometedor en un cuaderno, pero nadie sabe cómo llevarlo a producción, quién es su responsable ni cómo mantenerlo preciso. El gerente de operaciones abre un ticket: "Necesitamos un proceso repetible desde los datos hasta un modelo en vivo, con etapas claras y servicios de AWS con nombre, antes de financiar la fase dos". El arquitecto de nube presenta el ciclo de vida.
:::

## Lo que necesita saber
### Las etapas de un flujo de ML

El Marco de Machine Learning de AWS Well-Architected describe el ciclo de vida del ML como un conjunto de fases. En términos sencillos:

1. **Objetivo de negocio y planteamiento del problema.** ¿Qué decisión apoyará el modelo y cómo se medirá el éxito? "Reducir un 20 por ciento los cortes no planificados de transformadores" es un objetivo. El planteamiento lo convierte en una tarea de ML: clasificación binaria, fallo en 90 días sí o no.
2. **Recopilación de datos.** Reunir lecturas de sensores, registros de mantenimiento, clima y antigüedad de los activos desde sus sistemas de origen hacia un almacén central como Amazon S3.
3. **Preparación de datos (preprocesamiento).** Limpiar valores faltantes, corregir unidades, unir fuentes y dividir en conjuntos de entrenamiento, validación y prueba.
4. **Ingeniería de características.** Convertir los datos brutos en entradas de las que el modelo pueda aprender, como "temperatura media del aceite en los últimos 30 días" o "años desde el último servicio". Las características pueden almacenarse y compartirse en un almacén de características.
5. **Etiquetado.** En el aprendizaje supervisado, cada ejemplo de entrenamiento necesita la respuesta correcta. Aquí: ¿este transformador falló en los 90 días posteriores a la lectura?
6. **Entrenamiento del modelo.** Ejecutar el algoritmo sobre los datos de entrenamiento.
7. **Ajuste de hiperparámetros.** Probar distintas configuraciones del algoritmo (como la profundidad del árbol o la tasa de aprendizaje) y quedarse con la mejor.
8. **Evaluación.** Medir el modelo con datos que no ha visto, usando las métricas elegidas al plantear el problema.
9. **Despliegue.** Poner el modelo a disposición para la inferencia: un endpoint, un trabajo por lotes o una API.
10. **Monitorización y retroalimentación.** Vigilar el modelo en producción, detectar la deriva en los datos o en la calidad, y devolver los nuevos datos etiquetados al reentrenamiento.

El flujo es un bucle, no una línea. Los resultados de la monitorización devuelven trabajo a la recopilación de datos y al entrenamiento.

### Servicios de AWS para cada etapa

| Etapa | Servicio o función de AWS |
|---|---|
| Recopilar y almacenar datos | Amazon S3, AWS Glue |
| Preparar datos | SageMaker Data Wrangler, AWS Glue |
| Almacenar y compartir características | SageMaker Feature Store |
| Etiquetar datos | SageMaker Ground Truth |
| Entrenar y ajustar | Trabajos de entrenamiento de SageMaker AI, ajuste automático de modelos |
| Construir sin código | SageMaker Canvas |
| Modelos preentrenados y abiertos | SageMaker JumpStart, Amazon Bedrock |
| Registrar y aprobar modelos | SageMaker Model Registry |
| Desplegar | Endpoints de SageMaker AI, transformación por lotes |
| Monitorizar | SageMaker Model Monitor |
| Automatizar todo el flujo | SageMaker Pipelines |

La guía del examen también nombra **Amazon Quick**, un espacio de trabajo donde los usuarios de negocio trabajan con datos, informes y asistentes de IA, y **Kiro**, una herramienta de IA de AWS para desarrolladores que ayuda a escribir y modificar código. Solo necesita reconocer dónde encaja cada una: Quick del lado del usuario de negocio, Kiro del lado del desarrollador, y Bedrock y SageMaker AI para construir y ejecutar modelos.

### De dónde vienen los modelos

- **Modelos preentrenados de código abierto o de terceros.** Partes de un modelo que otro entrenó con datos masivos. SageMaker JumpStart y Amazon Bedrock ofrecen muchos. Esto ahorra tiempo y costo de entrenamiento.
- **Modelos ajustados (fine-tuned).** Toma un modelo preentrenado y continúe entrenándolo con sus propios datos para su tarea.
- **Modelos a medida entrenados desde cero.** Construye el modelo usted mismo con sus datos. En problemas tabulares, como el fallo de un transformador, es habitual y asequible. Para modelos fundacionales grandes, entrenar desde cero rara vez compensa el costo.

### Formas de usar un modelo en producción

| Opción | Qué significa | Compromiso |
|---|---|---|
| Servicio de API administrado | Llamar a un modelo alojado por el proveedor, como un modelo fundacional en Amazon Bedrock | Sin infraestructura que operar; paga por uso; menos control sobre el entorno de ejecución |
| API autoalojada | Desplegar el modelo en su propio endpoint, como un endpoint de SageMaker AI o contenedores que usted gestiona | Control y personalización totales; usted dimensiona, escala, parchea y paga la capacidad |

## Cómo funciona en la práctica

El arquitecto escribe el plan de ciclo de vida para la fase dos.

```text
Modelo de fallo de transformadores: plan de ciclo de vida (ticket OPS-3310)

Objetivo   Reducir un 20% los cortes no planificados de transformadores en 12 meses
Planteamiento Clasificación binaria: fallo en 90 días (sí/no), puntuación semanal por activo
Datos      Exportaciones de sensores SCADA + sistema de mantenimiento + clima -> s3://grid-ml-raw/
Preparar   Trabajo de Glue cada noche: limpiar, unir, agregar por activo y por semana
Características oil_temp_avg_30d, load_peak_7d, age_years, days_since_service
           -> SageMaker Feature Store (compartido con el equipo de fiabilidad)
Etiquetas  De los registros de cortes: failed_within_90d = 1 / 0
Entrenar   Trabajo de entrenamiento de SageMaker AI, algoritmo integrado XGBoost, ajuste optimizando recall
Evaluar    Año 2025 reservado, recall mínimo de 0,75 con precisión de 0,30
Registrar  SageMaker Model Registry, estado PendingManualApproval
Desplegar  Transformación por lotes cada lunes a las 05:00 -> lista para las cuadrillas de campo
Monitorizar SageMaker Model Monitor sobre los datos de entrada; revisión trimestral del recall
Reentrenar Cada trimestre, o cuando salte la alarma de deriva
```

### Por qué lotes y autoalojado aquí

Las cuadrillas de campo planifican su semana el lunes por la mañana. Nadie necesita una puntuación en milisegundos, así que una transformación semanal por lotes sale más barata que un endpoint en tiempo real. El modelo es un XGBoost a medida con los datos propios de la compañía, por lo que se aloja en SageMaker AI en lugar de llamarse desde una API administrada de un FM.

### Quién es responsable de qué

El plan nombra un responsable por etapa: el equipo de ingeniería de datos es responsable de la recopilación y la preparación, el científico de datos del entrenamiento y la evaluación, el gerente de operaciones aprueba los modelos en el registro, y el equipo de plataforma se encarga del despliegue y la monitorización. Una responsabilidad clara es lo que convirtió un cuaderno en un producto.

### Ejemplo resuelto: hacer auditable el ciclo de vida en cada traspaso

El cuaderno de la empresa de servicios públicos es un experimento, todavía no un proceso de producción. Al definir el problema, documenta el plazo para detectar fallos, la frecuencia de puntuación y la medida de negocio, de modo que el flujo de datos y la evaluación respondan al mismo objetivo. Asigna una persona responsable a cada fuente de datos y conserva una instantánea reproducible o una referencia de versión. La preparación debe documentar las combinaciones, los valores faltantes y los cálculos de características para que la siguiente ejecución produzca datos de entrada comparables. Los registros de entrenamiento deben vincular el código, los datos y los parámetros con el artefacto del modelo. La evaluación debe usar ejemplos reservados y la métrica que refleje el costo operativo de los fallos no detectados frente a las inspecciones innecesarias. Antes de la implementación, registra quién revisa el resultado y aprueba su promoción. Tras el lanzamiento, registra la versión del modelo con cada puntuación y supervisa tanto los datos de entrada como la calidad del modelo frente a la referencia. Un cambio detectado debe crear una tarea de revisión, no volver a entrenar y sustituir silenciosamente el artefacto implementado. La tabla de responsabilidades del equipo debe abarcar la recopilación, las características, el entrenamiento, la aprobación, la operación del punto de conexión o del procesamiento por lotes y el reentrenamiento. Estos registros permiten al equipo de operaciones explicar qué modelo produjo una lista semanal, reproducirla y revertir una versión deficiente. También revelan si el resultado del modelo sigue justificando el costo de recopilar y procesar datos.

### Revisión de lanzamiento: conserva una forma de revertir los cambios

La empresa de servicios públicos debe comparar los resultados de la opción candidata con el proceso operativo actual, no solo con las métricas del cuaderno. Documenta el tamaño semanal previsto de la lista, el costo de enviar equipos a transformadores en buen estado y el riesgo de no detectar un fallo inminente. Conserva disponible el modelo aprobado anteriormente para poder revertir el lanzamiento si la nueva versión produce un cambio inesperado. Cada lista de puntuaciones debe indicar la versión del modelo y la hora de generación. Las observaciones del personal de campo deben volver al equipo como evidencia etiquetada solo después de validarlas. Estas decisiones vinculan la supervisión técnica con una persona responsable del servicio y con una respuesta práctica ante cambios de calidad.

:::predict El modelo de transformadores parecía prometedor en un cuaderno, pero nadie puede identificar a la persona responsable en producción ni reproducir su entrenamiento; ¿qué evidencias del ciclo de vida debería exigir la segunda fase?
Exige un flujo reproducible y con versiones, desde la recopilación y preparación de los datos hasta las características, las etiquetas, el entrenamiento, el ajuste y la evaluación con datos reservados. Registra el modelo para que una persona identificada lo apruebe, anota la versión implementada junto a las puntuaciones, asigna responsables de la supervisión y el reentrenamiento, y define la métrica operativa que justifica mantenerlo en uso.
:::
```oca-lab
{
  "id": "aif-c01-transformer-lifecycle-release",
  "type": "branch",
  "title": "Convierte el cuaderno de transformadores en un modelo de producción controlado",
  "start": "repeat",
  "nodes": {
    "repeat": {
      "prompt": "La empresa de servicios públicos tiene un cuaderno prometedor, pero no puede reproducir el entrenamiento ni identificar a la persona responsable del modelo. ¿Qué debería establecer primero el plan de la segunda fase?",
      "choices": [
        {
          "label": "Versiona los datos, el código, las características y la configuración de entrenamiento en un flujo reproducible, con responsables identificados para cada etapa.",
          "verdict": "best",
          "outcome": "El equipo puede reproducir una ejecución e identificar a la persona responsable en cada traspaso.",
          "explain": "Un cuaderno por sí solo no documenta un proceso de producción reproducible. Vincular las entradas, el código, la configuración y las responsabilidades permite rastrear el entrenamiento.",
          "next": "promote"
        },
        {
          "label": "Implementa directamente el resultado del cuaderno y deja que cada equipo de campo decida qué lista de puntuaciones está vigente.",
          "verdict": "avoid",
          "outcome": "Distintos equipos podrían actuar según artefactos de modelos sin seguimiento, sin evaluación reproducible ni una persona responsable.",
          "explain": "La producción requiere una versión conocida del modelo, una implementación controlada y responsabilidades claras. La distribución informal no aporta evidencias del ciclo de vida."
        }
      ]
    },
    "promote": {
      "prompt": "La ejecución reproducible produce un modelo candidato. ¿Qué control debe realizarse antes de que los equipos usen sus puntuaciones semanales?",
      "choices": [
        {
          "label": "Evalúa el modelo con datos reservados frente a la métrica de fallos acordada, registra la opción candidata y exige la aprobación de una persona identificada antes de implementarla.",
          "verdict": "best",
          "outcome": "El artefacto promovido cuenta con evidencias documentadas y una persona aprobadora responsable.",
          "explain": "La evaluación con datos reservados comprueba la capacidad de generalización, y el registro junto con la aprobación hace auditable la elección para producción. La métrica debe reflejar el objetivo operativo declarado."
        },
        {
          "label": "Promueve la ejecución más reciente porque una fecha de entrenamiento reciente demuestra que es más precisa.",
          "verdict": "avoid",
          "outcome": "Un modelo más reciente podría llegar a los equipos sin pruebas de que su calidad cumple los requisitos de la empresa de servicios públicos.",
          "explain": "La fecha reciente no es un resultado de evaluación. Compara el rendimiento de la opción candidata con datos no vistos y conserva un registro de aprobación antes de promoverla."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Saltarse el planteamiento del problema.** Sin un objetivo claro y una métrica de éxito, el equipo no puede juzgar si el modelo es lo bastante bueno.
- **Filtrar datos de prueba al entrenamiento.** Si el conjunto de prueba influye en el entrenamiento o en el diseño de características, las puntuaciones de evaluación parecen mejores que el rendimiento real.
- **Tratar el despliegue como el final.** Los modelos se degradan cuando cambian los datos. La monitorización y el reentrenamiento forman parte del ciclo de vida.
- **Entrenar un modelo fundacional desde cero.** Parta de un modelo preentrenado y adáptelo; el preentrenamiento completo cuesta mucho más.
- **Confundir Ground Truth con Model Monitor.** Ground Truth etiqueta los datos antes del entrenamiento. Model Monitor vigila los modelos después del despliegue.
:::

:::exam-lens Enfoque del examen
- Ordenar las etapas del flujo de ML y decir qué produce cada una.
- Nombrar el servicio de AWS que apoya una etapa dada (Ground Truth, Feature Store, Data Wrangler, Model Registry, Model Monitor, Pipelines).
- Describir los orígenes de los modelos: modelos preentrenados de código abierto, modelos ajustados y entrenamiento a medida.
- Comparar un servicio de API administrado con una API autoalojada para usar un modelo en producción.
- Reconocer dónde encajan Amazon Bedrock, SageMaker AI, Amazon Quick y Kiro.
:::

## Resumen

- El ciclo de vida del ML va desde el objetivo de negocio, pasando por datos, características, entrenamiento, evaluación y despliegue, hasta la monitorización, y vuelve al inicio.
- SageMaker AI cubre la mayoría de las etapas: Ground Truth, Feature Store, entrenamiento, Model Registry, endpoints, Model Monitor, Pipelines.
- Los modelos vienen de fuentes preentrenadas, del ajuste fino o del entrenamiento a medida.
- Las APIs administradas eliminan el trabajo de infraestructura; los endpoints autoalojados dan más control con más esfuerzo.
- Asigne un responsable a cada etapa para que el modelo siga mantenido.
