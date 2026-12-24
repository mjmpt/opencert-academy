---
id: clf-l-3.7
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.7]
lang: es
title: "Servicios de IA y aprendizaje automático en AWS"
summary: "Servicios de IA listos para usar para documentos, texto, imágenes, voz y chat, Amazon SageMaker AI para crear sus propios modelos, y Amazon Bedrock y Amazon Q para la IA generativa."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/cloud-practitioner-02-domain3.html
    title: "CLF-C02 exam guide, Domain 3: Cloud Technology and Services"
    checked: 2026-12-24
    expect: ["amazon sagemaker ai, amazon lex"]
  - url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
    title: "What is Amazon SageMaker AI? (AWS documentation)"
    checked: 2026-12-24
    expect: ["SageMaker AI", "Build, train, and deploy ML and foundation models"]
  - url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
    title: "What is Amazon Bedrock? (AWS documentation)"
    checked: 2026-12-24
    expect: ["foundation models"]
  - url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
    title: "What is Amazon Lex V2? (AWS documentation)"
    checked: 2026-12-24
    expect: ["conversational interfaces"]
  - url: https://docs.aws.amazon.com/decision-guides/latest/decision-guides/bedrock-or-sagemaker.html
    title: "Amazon Bedrock or Amazon SageMaker AI? (AWS Decision Guide)"
    checked: 2026-12-24
    expect: ["Amazon Bedrock", "Amazon SageMaker AI"]
  - url: https://docs.aws.amazon.com/textract/latest/dg/sync.html
    title: "Process single-page documents synchronously with Amazon Textract (AWS documentation)"
    checked: 2026-12-24
    expect: ["single-page documents", "JPEG, PNG, PDF, and TIFF"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estrategia de automatización con IA para reclamaciones de seguros
Una aseguradora procesa a mano 5.000 formularios de reclamación escaneados en PDF cada día, desea ofrecer notificación telefónica de siniestros fuera de horario, necesita clasificar las quejas de clientes según el sentimiento emocional, quiere resúmenes de expedientes para los tramitadores y dispone de dos científicos de datos encargados de crear un modelo propio de detección de fraude. Elegir la capa adecuada entre las **API de IA listas para usar de AWS**, la **IA generativa (Bedrock / Q)** y **Amazon SageMaker AI** evita construir infraestructura de ML personalizada cuando una API llave en mano ya resuelve el trabajo.
:::

## Tres niveles de IA y aprendizaje automático en AWS

| Nivel de IA | Quién lo usa | Infraestructura y conocimientos de ML necesarios | Servicios de AWS |
|---|---|---|---|
| **1. Servicios de IA listos para usar** | Desarrolladores de aplicaciones que llaman a una API administrada | **Cero experiencia en ML**; pago por llamada a la API | **Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate, Kendra** |
| **2. Servicios de IA generativa** | Desarrolladores, administradores de TI y usuarios de negocio | Diseño de instrucciones, RAG e integración por API (sin administrar clústeres de GPU) | **Amazon Bedrock** (API de modelos fundacionales), **Amazon Q** (asistente de IA para desarrollo y negocio) |
| **3. Plataforma de ML personalizada** | Científicos de datos e ingenieros de ML | Crear, entrenar, ajustar y desplegar modelos propios con sus propios conjuntos de datos | **Amazon SageMaker AI** |

## Guía rápida de selección de servicios de IA para CLF-C02

| Requisito de negocio | Servicio exacto de AWS | Diferenciador en una línea |
|---|---|---|
| Extraer texto impreso o manuscrito, **formularios y tablas** de PDF escaneados | **Amazon Textract** | Va más allá del OCR básico y devuelve campos estructurados clave-valor |
| Analizar **sentimiento**, frases clave, entidades o idioma en texto | **Amazon Comprehend** | Procesamiento de lenguaje natural (NLP) para el significado y la clasificación de correos de clientes molestos |
| Analizar **imágenes y vídeo** (objetos, escenas, rostros, contenido no seguro) | **Amazon Rekognition** | Verificación por visión artificial (por ejemplo, comprobar fotos de daños en vehículos) |
| Crear **chatbots conversacionales** (voz y texto) | **Amazon Lex** | El mismo motor conversacional que Alexa; se integra con Amazon Connect |
| Convertir **texto en voz natural** | **Amazon Polly** | Lee en voz alta el estado de una reclamación por línea telefónica |
| Convertir **voz grabada en texto** | **Amazon Transcribe** | Convierte audio de centros de atención en transcripciones que se pueden buscar |
| Traducir texto entre idiomas | **Amazon Translate** | Traducción automática neuronal rápida |
| **Búsqueda empresarial de documentos** en lenguaje natural | **Amazon Kendra** | Búsqueda inteligente sobre repositorios internos de pólizas |
| Crear apps de IA generativa con **modelos fundacionales** mediante una sola API | **Amazon Bedrock** | Acceso sin servidor a modelos fundacionales de Amazon y de terceros, bases de conocimiento RAG y agentes |
| **Asistente de IA generativa** listo para usar para código o conocimiento interno | **Amazon Q** | **Q Developer** (código y diagnóstico de AWS) y **Q Business** (preguntas y respuestas empresariales con control de acceso) |
| Crear, entrenar, ajustar y desplegar **modelos de ML personalizados** | **Amazon SageMaker AI** | Cuadernos administrados, trabajos de entrenamiento, ajuste y puntos de conexión de inferencia (por ejemplo, puntuación propia de fraude) |

## Automatizar la recepción de reclamaciones con supervisión responsable de IA

```bash
# Extraer formularios y tablas de una reclamación sintética de una sola página en el bucket de entrenamiento.
aws textract analyze-document \
  --region eu-west-1 \
  --document '{"S3Object":{"Bucket":"oca-training-claims-example","Name":"sample/claim-48213.pdf"}}' \
  --feature-types FORMS TABLES \
  --query '{Pages:DocumentMetadata.Pages,BlockTypes:Blocks[].BlockType}' \
  --output json
```

Confirme que la salida informa de una página y contiene los tipos de bloque de Textract relevantes para los campos de formulario y las tablas esperados. Este comando solicita un análisis facturable cuando se ejecuta contra AWS. Use una cuenta de entrenamiento autorizada y un documento sintético de una sola página en un bucket de la misma Región. El procesamiento de varias páginas utiliza el flujo de trabajo asíncrono. Dirija los campos ausentes o de baja confianza a un empleado y mantenga los valores extraídos como datos en borrador para el proceso de reclamaciones. En el modelo propio de fraude en **SageMaker AI**, los tramitadores humanos revisan las alertas antes de tomar una decisión sobre el siniestro. Compare los errores del modelo entre grupos representativos como parte de la revisión de aprobación.

:::predict Prevea antes de comprobar: un arquitecto de atención al cliente necesita (1) convertir llamadas telefónicas grabadas en transcripciones de texto, (2) detectar qué correos de clientes expresan enojo y (3) crear un asistente de IA generativa que resuma expedientes largos de reclamaciones usando modelos fundacionales sin administrar GPU. Nombre los tres servicios exactos de AWS.
**1. Amazon Transcribe** (voz a texto), **2. Amazon Comprehend** (análisis de sentimiento y NLP) y **3. Amazon Bedrock** (API sin servidor de modelos fundacionales para resúmenes y aplicaciones de IA generativa).
:::

:::warning Confusiones comunes del examen sobre IA y ML
- **Elegir SageMaker AI cuando ya existe una API de IA llave en mano**: nunca entrene un modelo propio de OCR o traducción cuando **Textract** o **Translate** resuelven el problema de inmediato.
- **Confundir Lex, Polly y Transcribe**: **Lex** = chatbot conversacional; **Polly** = texto a voz (habla); **Transcribe** = voz a texto (escucha).
- **Confundir Textract con Comprehend**: **Textract** extrae texto, formularios y tablas de documentos; **Comprehend** extrae *significado y sentimiento* del texto.
- **Suponer que Bedrock entrena modelos fundacionales desde cero**: Bedrock expone **modelos fundacionales** preentrenados mediante API que usted puede personalizar o respaldar con datos de la empresa.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.7 IA/ML)
- Relacione al instante todas las API listas para usar: **Textract** (documentos y formularios), **Comprehend** (NLP y sentimiento), **Rekognition** (imagen y vídeo), **Lex** (chatbots), **Polly** (texto a voz), **Transcribe** (voz a texto), **Translate** (traducción) y **Kendra** (búsqueda empresarial inteligente).
- Distinga **Amazon Bedrock** (API sin servidor para **modelos fundacionales**), **Amazon Q** (asistente de IA para desarrollo y negocio) y **Amazon SageMaker AI** (crear, entrenar y desplegar modelos de ML personalizados).
:::


## Revise una solicitud de IA antes de elegir un servicio

El equipo de reclamaciones presenta una solicitud de cambio para un asistente que resuma documentos de pólizas y sugiera qué partes de un expediente requieren revisión humana. El producto solicitado necesita un modelo fundacional existente, recuperación desde documentos aprobados de la empresa y una forma de controlar la respuesta. No necesita que la empresa invente una nueva arquitectura de modelo. Amazon Bedrock es el servicio inicial que conviene evaluar porque ofrece acceso administrado a modelos fundacionales y herramientas para crear aplicaciones de IA generativa. El equipo debe seguir configurando el modelo, los datos de respaldo, el acceso y las salvaguardas. Que sea «administrado» no significa que la respuesta siempre sea correcta ni que puedan enviarse reclamaciones sensibles sin revisión de políticas.

Otro ticket pide al grupo de ciencia de datos predecir el fraude a partir de resultados históricos de reclamaciones de la propia aseguradora, atributos estructurados y etiquetas aprobadas. Amazon SageMaker AI admite una ruta más amplia de desarrollo de modelos: preparación de datos, entrenamiento, ajuste, evaluación y despliegue. El equipo puede comparar candidatos con un conjunto de reserva y monitorear el rendimiento en las categorías de reclamación pertinentes. Un trabajo de entrenamiento en SageMaker AI no decide la política de la aseguradora para rechazar una reclamación. Un revisor humano sigue siendo responsable de las decisiones desfavorables conforme al proceso de la empresa.

AWS también cuenta con la plataforma más amplia **Amazon SageMaker**, que abarca capacidades de datos, analítica e IA. El nombre de servicio del examen **Amazon SageMaker AI** identifica el servicio de creación y despliegue de modelos. No describa toda la plataforma SageMaker solo como un cuaderno de entrenamiento ni use el nombre más amplio de la plataforma para insinuar que Bedrock y SageMaker AI son intercambiables. Amazon Bedrock se centra en crear aplicaciones y agentes con modelos fundacionales; SageMaker AI se utiliza para flujos de IA personalizada, aprendizaje automático predictivo y aprendizaje automático clásico con mayor control sobre el desarrollo del modelo. Un equipo puede usar ambos si un modelo creado o personalizado con SageMaker AI se sirve después mediante una ruta de aplicación generativa, pero esa es una decisión de diseño y no un requisito para todo proyecto.

### Aceptar, posponer o rechazar el alcance de IA propuesto

Para el piloto del asistente, defina un conjunto de aceptación antes de conectar documentos de reclamaciones. Use una pequeña muestra autorizada sin identificadores personales, verifique que cada respuesta cite o apunte al material de origen y pruebe preguntas sin respuesta en el corpus aprobado. Acepte el piloto solo si el asistente se niega a inventar cláusulas de póliza no respaldadas, el acceso se mantiene dentro del rol aprobado y los revisores humanos pueden distinguir las sugerencias generadas del texto fuente. Si una respuesta emite con seguridad una decisión sobre una reclamación sin evidencia, pause el despliegue y corrija la recuperación, la instrucción o el flujo de revisión.

Para el modelo propio de fraude, mantenga un ticket de validación independiente. Registre el conjunto de entrenamiento versionado, la fecha de división, la tasa esperada de revisión de falsos positivos y el umbral que deriva una reclamación a revisión manual. Compare un modelo base con el propuesto sobre registros reservados. Un resultado exitoso debe mejorar la métrica acordada sin crear una brecha grande e inexplicable para ningún grupo de clientes. Si la mejora aparece solo en los ejemplos de entrenamiento o si un segmento concreto presenta una tasa de falsos positivos sustancialmente más alta, rechace la versión e investigue el diseño de los datos y de la evaluación. La decisión de Cloud Practitioner consiste en seleccionar la categoría de servicio y el límite de supervisión, no en memorizar un algoritmo concreto.

:::warning La IA administrada sigue necesitando un responsable de decisión
Amazon Bedrock puede reducir el trabajo de infraestructura para aplicaciones con modelos fundacionales, y Amazon SageMaker AI puede administrar la infraestructura de desarrollo de modelos. Ninguno de los dos servicios sustituye la revisión de la empresa sobre derechos de datos, acceso, precisión, sesgo, privacidad y decisiones con consecuencias importantes. Mantenga el texto generado como una salida de apoyo hasta que un responsable lo verifique.
:::

:::exam-lens Elección de servicio para el objetivo clf-3.7
Use servicios listos para usar como Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate y Kendra cuando la capacidad solicitada ya exista como API administrada. Use Amazon Bedrock cuando el requisito sea una aplicación de IA generativa con modelos fundacionales. Use Amazon SageMaker AI cuando el requisito sea crear, entrenar, ajustar o desplegar un modelo personalizado. Reconozca que SageMaker es la plataforma más amplia y SageMaker AI es el servicio de IA designado. Elija el servicio menos complejo que cumpla la tarea y conserve la supervisión humana para las decisiones importantes.
:::
