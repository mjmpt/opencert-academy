---
id: aif-l-1.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-1.1
lang: es
title: 'IA, ML, aprendizaje profundo, IA generativa y IA agéntica: los términos básicos'
summary: Cómo se relacionan los principales términos de IA, qué son modelos, algoritmos, entrenamiento e inferencia, los tipos de datos y de aprendizaje,
  y las cuatro formas de ejecutar inferencia en AWS.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain1.html
  title: AIF-C01 exam guide, Domain 1 (AWS)
  checked: 2026-11-24
  expect:
  - agentic ai
  - batch, real-time, asynchronous, serverless
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/deploy-model.html
  title: Deploy models for inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/async-inference.html
  title: Asynchronous inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - asynchronous inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/serverless-endpoints.html
  title: Serverless Inference (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - serverless inference
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/batch-transform.html
  title: Batch transform (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - batch transform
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
El director de operaciones de un banco minorista escucha "IA", "ML", "IA generativa" y "agentes" en cada presentación de proveedores. Tiene tres solicitudes de proyecto sobre la mesa para el próximo ciclo de planificación. La primera es una puntuación de fraude para pagos con tarjeta, que se revisa mientras el cliente espera en la caja. La segunda es una herramienta que redacta respuestas a los correos de los clientes para que los agentes las aprueben. La tercera es un asistente que puede subir o bajar el límite de una tarjeta por sí solo después de un chat. Antes de firmar nada, abre un ticket con el equipo de nube: "Dígame cuál de estos es IA, cuál es ML, cuál es IA generativa y cómo funcionaría cada uno en producción". Esta lección da al equipo de nube el vocabulario para responder ese ticket.
:::

## Lo que necesita saber
### Cómo se relacionan los términos

Los términos principales forman un conjunto de círculos anidados. Cada círculo interior es un caso particular del que lo rodea.

- **Inteligencia artificial (IA)** es el término más amplio. Abarca cualquier técnica que permite a una máquina realizar tareas que normalmente requieren inteligencia humana: reconocer voz, detectar objetos en una foto, hacer una recomendación, planear una ruta. Un motor de reglas escrito a mano también puede considerarse IA.
- **Aprendizaje automático (ML, por sus siglas en inglés)** es un subconjunto de la IA. En lugar de que una persona escriba cada regla, un modelo **aprende patrones a partir de datos**. Le muestra miles de pagos con tarjeta anteriores marcados como fraude o no fraude, y aprende cómo suele verse un fraude.
- **Aprendizaje profundo** es un subconjunto del ML que usa **redes neuronales** con muchas capas. Cada capa aprende un rasgo más abstracto que la anterior. El aprendizaje profundo impulsa la **visión por computadora** (entender imágenes y video) y el **procesamiento del lenguaje natural (NLP)** (entender y producir lenguaje humano).
- **IA generativa** es aprendizaje profundo usado para **crear contenido nuevo**: texto, imágenes, audio, video o código. Los **modelos de lenguaje grandes (LLM)** son modelos generativos de texto. Se entrenan con cantidades muy grandes de datos y pueden responder preguntas, resumir y redactar.
- **IA agéntica** se construye sobre la IA generativa. Un **agente** usa un modelo para planear pasos hacia un objetivo, llamar a herramientas o APIs, revisar los resultados y decidir qué hacer después, con cierta autonomía.

Aplicado al ticket del director: la puntuación de fraude es ML clásico. El redactor de respuestas es IA generativa. El asistente de límites de tarjeta es IA agéntica, y necesita los controles más estrictos porque actúa, no solo produce texto.

### Modelo, algoritmo, entrenamiento e inferencia

- Un **algoritmo** es el método de aprendizaje, como la regresión lineal, un árbol de decisión o una arquitectura de red neuronal.
- Un **modelo** es lo que obtiene después de ejecutar ese algoritmo sobre datos de entrenamiento. Es un archivo de parámetros aprendidos que puede hacer predicciones.
- El **entrenamiento** es el proceso de construir el modelo a partir de datos. Suele ser caro y se hace de vez en cuando.
- La **inferencia** es usar el modelo entrenado con datos nuevos para obtener una predicción o una respuesta generada. Ocurre cada vez que un usuario envía una solicitud.

Una trampa frecuente en el examen es tratar la inferencia como si fuera entrenamiento. La inferencia nunca cambia el modelo; solo lo usa.

### Ajuste, sesgo y equidad

- **Sobreajuste (overfitting)**: el modelo funciona muy bien con los datos de entrenamiento pero mal con datos nuevos. Memorizó el ruido en lugar de aprender el patrón general. Señales: alta precisión en entrenamiento y baja precisión en validación.
- **Subajuste (underfitting)**: el modelo funciona mal tanto con los datos de entrenamiento como con datos nuevos. Es demasiado simple o no se entrenó lo suficiente.
- Un **buen ajuste** está entre ambos extremos: generaliza a datos que no ha visto.
- **Sesgo** tiene dos significados. En estadística es un error sistemático, a menudo vinculado al subajuste. En IA responsable significa un trato injusto hacia un grupo de personas. **Equidad** significa que los resultados no perjudican a un grupo sin una razón válida.

### Tipos de datos

| Tipo de dato | Ejemplo en el banco | Notas |
|---|---|---|
| Etiquetado | Pagos anteriores marcados como fraude o no fraude | Necesario para el aprendizaje supervisado |
| Sin etiquetar | Historial bruto de transacciones de clientes | Se usa para agrupamiento y preentrenamiento |
| Estructurado / tabular | Filas y columnas en una tabla de pagos | El ML clásico maneja bien este tipo |
| Series temporales | Retiros diarios de efectivo por cajero | El orden en el tiempo importa; se usa para pronósticos |
| No estructurado: texto | Correos de clientes, registros de chat | NLP y LLM |
| No estructurado: imagen | Cheques escaneados, fotos de identificación | Visión por computadora |

### Tipos de aprendizaje

- El **aprendizaje supervisado** aprende a partir de ejemplos etiquetados. El modelo de fraude es supervisado: cada fila de entrenamiento tiene la respuesta correcta.
- El **aprendizaje no supervisado** encuentra estructura en datos sin etiquetar, como agrupar clientes en segmentos según su patrón de gasto, o marcar registros inusuales.
- El **aprendizaje por refuerzo** aprende por ensayo y error. Un agente realiza acciones en un entorno, recibe recompensas o penalizaciones, y aprende una política que obtiene la mayor recompensa a lo largo del tiempo. Los robots, los juegos y algunos sistemas de recomendación lo usan. Una idea relacionada, el aprendizaje por refuerzo a partir de retroalimentación humana, se usa para alinear los LLM con las preferencias de las personas.

### Cuatro formas de ejecutar inferencia

Amazon SageMaker AI documenta cuatro opciones principales de despliegue. El examen enumera las mismas cuatro.

| Opción | Cómo funciona | Cuándo encaja |
|---|---|---|
| Inferencia en tiempo real | Un endpoint persistente responde cada solicitud en milisegundos | Tráfico constante, se necesita baja latencia (revisión de fraude en la caja) |
| Inferencia sin servidor | AWS aprovisiona y escala el cómputo por usted, y se reduce a cero cuando no hay uso | Tráfico intermitente o impredecible que tolera un arranque en frío |
| Inferencia asíncrona | Las solicitudes se ponen en cola y los resultados llegan después a Amazon S3 | Cargas grandes o procesos largos, cuando no hace falta casi tiempo real |
| Transformación por lotes | Ejecuta el modelo sobre un conjunto completo de datos, sin endpoint persistente | Puntuar millones de registros durante la noche |

## Cómo funciona en la práctica

El equipo de nube responde al ticket del director con una clasificación breve y un plan de despliegue para cada proyecto.

```text
Ticket CHG-4471: clasificar solicitudes de IA

1. Puntuación de fraude con tarjeta
   Categoría: aprendizaje automático (supervisado, clasificación binaria)
   Datos: etiquetados, tabulares (importe, comercio, país, hora)
   Inferencia: endpoint en tiempo real, objetivo menor de 100 ms por llamada
   Reentrenamiento: mensual, con los últimos 12 meses de pagos etiquetados

2. Redactor de respuestas a correos
   Categoría: IA generativa (LLM)
   Datos: texto no estructurado (correo del cliente + documentos de políticas)
   Inferencia: llamadas bajo demanda a un modelo fundacional; una persona aprueba cada borrador
   Riesgo: detalles de políticas inventados -> fundamentar las respuestas en los documentos de políticas

3. Asistente de límite de tarjeta
   Categoría: IA agéntica (LLM + herramientas)
   Herramientas: leer la cuenta, API de cambio de límite
   Control: el cambio de límite requiere un paso de aprobación humana
   Inferencia: bajo demanda, más un registro de auditoría de cada llamada a herramienta

4. Lista nocturna de abandono (solicitud extra de marketing)
   Categoría: aprendizaje automático (supervisado)
   Inferencia: transformación por lotes sobre todos los clientes, resultados a S3 a las 02:00
```

### Por qué cada opción de inferencia

La puntuación de fraude debe responder mientras espera la terminal de la tarjeta, y el tráfico es constante durante el día, así que un endpoint en tiempo real es la opción natural. La lista de abandono no necesita respuestas en segundos. Ejecutarla como trabajo por lotes evita pagar un endpoint que permanece inactivo 23 horas al día. Si marketing pide después puntuación bajo demanda unas pocas veces al día, la inferencia sin servidor evitaría el costo de inactividad y aun así respondería solicitudes individuales. Si el equipo algún día puntúa documentos escaneados grandes que tardan minutos cada uno, la inferencia asíncrona permitiría que quien llama envíe el trabajo y recoja el resultado de Amazon S3 más tarde.

### Explicárselo al director

El equipo añade una línea a la respuesta: los tres proyectos son IA. Dos usan aprendizaje automático de alguna forma. Solo el segundo y el tercero son generativos, y solo el tercero actúa por su cuenta. Ese orden también sigue el riesgo: a más autonomía, más controles.

### Ejemplo resuelto: plantear cada solicitud como una decisión operativa

Las tres solicitudes de la directora se diferencian por lo que ocurre después de generar un resultado. Para la puntuación de fraude, identifica los datos de entrada disponibles durante el pago, el plazo para tomar la decisión y la etiqueta del resultado que el banco podrá confirmar más adelante. Un modelo que responde después de la decisión en caja no sirve operativamente, aunque su puntuación sin conexión parezca sólida. Para el borrador del correo, identifica qué documentos de políticas se pueden proporcionar como contexto y qué revisión realiza el agente antes de enviarlo. Para la solicitud de cambio del límite de la tarjeta, enumera cada acción de herramienta propuesta, sus límites de autorización y la aprobación necesaria antes de modificar un dato financiero. Estos detalles convierten categorías generales en una descripción de producción: datos, momento de inferencia, responsable y consecuencias de un error. El mismo tipo de modelo puede entrañar distintos riesgos si solo ofrece recomendaciones o si un sistema puede actuar según su resultado. Pide al equipo que documente cómo evaluará la calidad con datos que no se usaron para el entrenamiento y cómo podrá detectar fallos después del lanzamiento. Una respuesta basada en vocabulario solo es útil si permite anticipar el comportamiento del sistema y sus controles operativos.

:::predict El banco solicita una puntuación de fraude con tarjeta durante el pago, un borrador de respuesta por correo para que lo apruebe un agente y un asistente que pueda cambiar límites de tarjeta después de conversar; ¿cómo debería clasificarlos y restringirlos el equipo de nube?
Clasifica la puntuación de fraude como aprendizaje automático supervisado para una predicción de baja latencia, el borrador de respuesta como IA generativa con revisión humana y el asistente que cambia límites como IA con capacidad de actuar. Exige una aprobación previa y un registro de auditoría para cada cambio de límite propuesto, porque el asistente puede invocar una herramienta de acción.
:::

:::warning Errores comunes
- **Llamar "IA generativa" a todo proyecto de IA.** Una puntuación de fraude o un pronóstico de demanda es ML clásico. La IA generativa trata de crear contenido.
- **Confundir entrenamiento con inferencia.** El entrenamiento construye el modelo; la inferencia lo usa. Las decisiones de costo y escalado son distintas para cada uno.
- **Elegir un endpoint en tiempo real para trabajos nocturnos.** La transformación por lotes puntúa un conjunto completo de datos sin dejar ningún endpoint en ejecución.
- **Esperar que la inferencia sin servidor no tenga arranque en frío.** Se reduce a cero, así que la primera solicitud después de un periodo inactivo puede tardar más.
- **Usar datos sin etiquetar para una tarea supervisada.** El aprendizaje supervisado necesita la respuesta correcta en cada ejemplo de entrenamiento. Sin etiquetas, primero hay que etiquetar o usar un método no supervisado.
- **Tomar una alta precisión en entrenamiento como éxito.** Evalúa el rendimiento con datos reservados para detectar el sobreajuste.
:::

:::exam-lens Enfoque del examen
- Ordenar la IA, el ML, el aprendizaje profundo, la IA generativa y la IA agéntica en la relación correcta, y distinguirlos a partir de una descripción breve.
- Definir modelo, algoritmo, entrenamiento, inferencia, sobreajuste, subajuste, sesgo y equidad.
- Clasificar los datos como etiquetados o sin etiquetar, estructurados o no estructurados, y reconocer datos tabulares, de series temporales, de imagen y de texto.
- Asociar un problema con aprendizaje supervisado, no supervisado o por refuerzo.
- Elegir inferencia en tiempo real, sin servidor, asíncrona o por lotes según la latencia, el tráfico y el tamaño de la carga.
:::

## Resumen

- La IA contiene al ML, el ML contiene al aprendizaje profundo, y la IA generativa y la IA agéntica se construyen sobre el aprendizaje profundo.
- Un modelo es el resultado entrenado de un algoritmo; la inferencia es usarlo con datos nuevos.
- El sobreajuste memoriza los datos de entrenamiento; el subajuste es demasiado simple; busca un modelo que generalice.
- El aprendizaje supervisado necesita etiquetas, el no supervisado encuentra estructura, y el de refuerzo aprende de recompensas.
- Tiempo real para latencia baja y constante, sin servidor para tráfico irregular, asíncrona para trabajos grandes o lentos, y por lotes para conjuntos completos de datos.
