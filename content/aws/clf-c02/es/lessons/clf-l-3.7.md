---
id: clf-l-3.7
exam: clf-c02
lang: es
title: "Servicios de IA y aprendizaje automático en AWS"
summary: "Servicios de IA listos para usar para documentos, texto, imágenes, voz y chat, Amazon SageMaker AI para crear sus propios modelos, y Amazon Bedrock y Amazon Q para la IA generativa."
---

## Escenario

Una compañía de seguros recibe 5.000 formularios de siniestros al día en forma de PDF escaneados, y los empleados escriben los campos a mano en el sistema de siniestros. Los clientes quieren declarar un siniestro por teléfono fuera del horario de oficina. El equipo de quejas lee cada correo para encontrar a los clientes enfadados, y el equipo de ciencia de datos, formado por dos personas, quiere crear un modelo que prediga qué siniestros es probable que sean fraudulentos. El director de operaciones pregunta al arquitecto de nube qué servicios de AWS ayudan a cada grupo, y cuáles requieren conocimientos de aprendizaje automático.

## Lo que necesita saber
### Tres niveles de IA en AWS

AWS ofrece IA y aprendizaje automático en tres niveles. Cuanto más construye usted mismo, más control obtiene y más habilidades necesita.

| Nivel | Qué obtiene | Habilidades necesarias | Ejemplos |
|---|---|---|---|
| **Servicios de IA** | Un modelo entrenado detrás de una API para una tarea común | Los desarrolladores llaman a una API; no hacen falta conocimientos de ML | Textract, Comprehend, Rekognition, Lex, Polly, Transcribe, Translate |
| **Servicios de IA generativa** | Modelos fundacionales y asistentes | Diseño de instrucciones (prompts), integración en aplicaciones | Amazon Bedrock, Amazon Q |
| **Plataforma de ML** | Herramientas para construir, entrenar y desplegar sus propios modelos | Científicos de datos e ingenieros de ML | Amazon SageMaker AI |

### Servicios de IA listos para usar

| Servicio | Tarea | Ejemplo en seguros |
|---|---|---|
| **Amazon Textract** | Extraer texto impreso y manuscrito, formularios y tablas de documentos escaneados | Leer los campos del formulario de siniestro |
| **Amazon Comprehend** | Procesamiento de lenguaje natural: entidades, frases clave, sentimiento, idioma | Marcar los correos enfadados por sentimiento negativo |
| **Amazon Rekognition** | Analizar imágenes y vídeo: objetos, escenas, rostros, texto, contenido inseguro | Comprobar que las fotos de daños muestran un vehículo |
| **Amazon Lex** | Crear interfaces conversacionales (chatbots) con voz y texto | Declaración telefónica de siniestros fuera de horario |
| **Amazon Polly** | Convertir texto en voz realista | Leer en voz alta el estado del siniestro en la línea telefónica |
| **Amazon Transcribe** | Convertir voz en texto | Transcribir las llamadas grabadas para revisarlas |
| **Amazon Translate** | Traducir texto entre idiomas | Traducir los siniestros enviados en otros idiomas |
| **Amazon Kendra** | Búsqueda inteligente en documentos de la empresa | Buscar en los documentos de pólizas con preguntas |

Estos servicios se pagan según su uso. Envía datos a la API y obtiene resultados. No elige servidores ni entrena modelos, aunque algunos servicios le permiten añadir etiquetas o vocabularios personalizados.

### Amazon SageMaker AI

**Amazon SageMaker AI** es un servicio totalmente administrado para crear, entrenar y desplegar modelos de aprendizaje automático. Ofrece cuadernos para preparar datos, entrenamiento administrado en cómputo escalable, ajuste automático de modelos y puntos de conexión (endpoints) para servir predicciones. Los científicos de datos lo usan cuando ningún servicio listo para usar encaja, como un modelo de fraude entrenado con el historial de siniestros de la propia compañía. SageMaker AI quita el trabajo de construir y operar la infraestructura de ML; no quita la necesidad de entender los datos y el modelo.

### Amazon Bedrock

**Amazon Bedrock** da acceso a **modelos fundacionales** de Amazon y de otras empresas de IA mediante una sola API. Puede usarlos para generar texto, resumir, responder preguntas y crear agentes, sin administrar infraestructura. Puede personalizar los modelos con sus propios datos y conectarlos al conocimiento de la empresa mediante recuperación de información. Bedrock encaja en aplicaciones de IA generativa como redactar respuestas a clientes o resumir expedientes de siniestros largos.

### Amazon Q

**Amazon Q** es el asistente de IA generativa de AWS. **Amazon Q Developer** ayuda a desarrolladores y personal de TI a escribir, explicar y depurar código, y a entender los recursos de AWS. **Amazon Q Business** responde preguntas y completa tareas usando las fuentes de datos propias de una empresa, con controles de acceso.

### Cuál elegir

| Necesidad | Elige |
|---|---|
| Una tarea común como OCR, traducción o voz | Un servicio de IA (Textract, Translate, Transcribe) |
| Un chatbot o un bot de voz | Amazon Lex |
| Una aplicación de IA generativa con modelos fundacionales | Amazon Bedrock |
| Un asistente para desarrolladores o para el conocimiento de la empresa | Amazon Q |
| Un modelo personalizado entrenado con sus propios datos | Amazon SageMaker AI |

## Cómo funciona en la práctica

El arquitecto asocia la necesidad de cada equipo con un servicio.

```text
Equipo            Necesidad                          Servicio
Admisión de siniestros  Leer 5.000 formularios escaneados al día  Amazon Textract (formularios y tablas)
Centro de llamadas      Declaración de siniestros por voz fuera de horario  Bot de Amazon Lex, voz de Amazon Polly,
                                                                    a través del centro de contacto
Quejas                  Encontrar correos enfadados         Sentimiento de Amazon Comprehend
Ciencia de datos        Modelo de predicción de fraude      Amazon SageMaker AI
Gestores de siniestros  Resúmenes de expedientes largos     Modelo fundacional de Amazon Bedrock
```

### El flujo de admisión

1. Un PDF escaneado llega a un bucket de S3.
2. Un evento de S3 inicia una función de Lambda.
3. La función llama a Textract para analizar el documento en busca de formularios y tablas.
4. Textract devuelve pares de clave y valor, como "Número de póliza" y su valor, con una puntuación de confianza.
5. La función escribe los campos en la base de datos de siniestros. Los campos con baja confianza pasan a un empleado para revisión.

```text
aws textract analyze-document --document '{"S3Object":{"Bucket":"claims-inbox","Name":"2026/11/claim-48213.pdf"}}' --feature-types FORMS TABLES
```

Los empleados dejan de escribir cada campo y solo revisan los que son inciertos.

### El modelo de fraude

El equipo de ciencia de datos exporta dos años de siniestros etiquetados a S3, prepara las características en un cuaderno de SageMaker AI, entrena un modelo en cómputo administrado y lo despliega en un endpoint. El sistema de siniestros llama al endpoint para obtener una puntuación de riesgo de cada siniestro nuevo. El modelo necesita reentrenarse a medida que cambian los patrones de fraude, y el equipo lo programa cada trimestre.

### Uso responsable

El arquitecto añade dos reglas al diseño. Una persona revisa cualquier siniestro que el modelo marque antes de rechazarlo, y el equipo comprueba los resultados del modelo en distintos grupos de clientes para detectar sesgos injustos. AWS documenta prácticas de IA responsable tanto para Bedrock como para SageMaker AI, y el examen espera que sepa que la revisión humana y la monitorización siguen siendo responsabilidad suya.

## Errores comunes

- **Elegir SageMaker AI para una tarea que ya hace un servicio de IA.** Si Textract o Translate encajan, úselo; no hace falta entrenar nada.
- **Confundir Lex con Polly y Transcribe.** Lex construye la conversación. Polly habla texto. Transcribe convierte voz en texto.
- **Pensar que Bedrock entrena modelos desde cero.** Da acceso a modelos fundacionales existentes, que puede personalizar.
- **Confundir Comprehend con Textract.** Textract extrae texto de documentos. Comprehend encuentra el significado en el texto.
- **Suponer que la salida de la IA no necesita revisión.** Mantenga a una persona en el proceso para las decisiones que afectan a los clientes.

## Enfoque del examen

- Relacionar una tarea de negocio con un servicio de IA listo para usar, como Textract, Comprehend, Rekognition, Lex, Polly, Transcribe o Translate.
- Saber que SageMaker AI sirve para construir, entrenar y desplegar modelos personalizados.
- Reconocer Amazon Bedrock como el servicio para modelos fundacionales y aplicaciones de IA generativa.
- Identificar Amazon Q como el asistente de IA generativa para desarrolladores y usuarios de negocio.
- Entender que los servicios de IA no requieren experiencia en ML, mientras que SageMaker AI sí.

## Resumen

- Los servicios de IA de AWS exponen modelos entrenados mediante API para documentos, texto, imágenes, voz y chat.
- Textract lee documentos, Comprehend analiza texto, Rekognition analiza imágenes y vídeo.
- Lex construye chatbots; Polly habla; Transcribe escucha; Translate traduce.
- SageMaker AI construye, entrena y despliega modelos personalizados.
- Bedrock da acceso a modelos fundacionales; Amazon Q es el asistente de IA generativa.
