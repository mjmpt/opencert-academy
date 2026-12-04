---
id: aif-l-1.2b
exam: aif-c01
lang: es
title: "Servicios administrados de IA de AWS, y cuándo elegir ML tradicional o un modelo fundacional"
summary: "Qué hace cada uno de Amazon Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize y SageMaker AI, y cómo la regulación, la explicabilidad y las operaciones deciden entre ML clásico y un FM."
---

## Escenario

El centro de contacto de una aseguradora quiere modernizarse. El documento del proyecto enumera seis necesidades: convertir en texto cada llamada grabada, detectar si el cliente estaba enfadado, traducir cartas de clientes que escriben en portugués o polaco, leer formularios de siniestro que llegan como PDF escaneados, ofrecer un bot de voz que pueda registrar por teléfono un primer aviso de siniestro, y puntuar cada reclamación según su riesgo de fraude. La responsable de TI tiene un equipo pequeño sin científicos de datos. Su pregunta en la revisión de arquitectura: "¿cuáles de estas podemos comprar como servicio listo de AWS, cuáles necesitan un modelo a medida, y dónde tiene sentido un modelo fundacional?"

## Lo que necesita saber
### Servicios administrados de IA: preentrenados, llamados por API

AWS ofrece servicios de IA que llegan con modelos ya entrenados por AWS. Envía datos a una API y obtiene un resultado. No necesita experiencia en ML, datos de entrenamiento ni servidores. Estos son los servicios que el examen espera que reconozca:

| Servicio | Qué hace | Uso en el centro de contacto |
|---|---|---|
| Amazon Transcribe | Reconocimiento automático de voz: de voz a texto | Transcribir las llamadas grabadas |
| Amazon Comprehend | PLN: sentimiento, entidades, frases clave, detección de idioma, detección de datos personales (PII), clasificación personalizada | Detectar clientes enfadados, encontrar números de póliza en el texto |
| Amazon Translate | Traducción automática neuronal entre idiomas | Traducir las cartas de los clientes |
| Amazon Polly | Texto a voz: voces naturales | Leer las respuestas en voz alta en el bot de voz |
| Amazon Lex | Crear interfaces conversacionales (chatbots y bots de voz) con intenciones y ranuras | Bot de primer aviso de siniestro por teléfono |
| Amazon Rekognition | Análisis de imagen y video: objetos, rostros, texto en imágenes, moderación de contenido | Revisar fotos de daños en vehículos |
| Amazon Textract | Extraer texto impreso y manuscrito, formularios y tablas de documentos | Leer formularios de siniestro escaneados |
| Amazon Personalize | Recomendaciones personalizadas en tiempo real a partir de datos de interacción | Sugerir coberturas adicionales relevantes |

Estos servicios suelen ser el camino más rápido y barato cuando el problema coincide con lo que hacen. Varios se pueden combinar: Transcribe convierte una llamada en texto, Comprehend puntúa el sentimiento y Translate se encarga de otros idiomas.

### Amazon SageMaker AI: construir el suyo

**Amazon SageMaker AI** es la plataforma para crear, entrenar y desplegar sus propios modelos de ML. Úsela cuando ningún servicio administrado encaja, por ejemplo un modelo de fraude entrenado con su propio historial de reclamaciones. Cubre la preparación de datos, el entrenamiento, el ajuste de hiperparámetros, el despliegue en endpoints y la monitorización. Requiere más habilidades que los servicios administrados, pero da control total sobre los datos, el algoritmo y el modelo.

### Modelos fundacionales

Un **modelo fundacional (FM)** es un modelo muy grande preentrenado con datos amplios que puede realizar muchas tareas mediante instrucciones: resumir, responder preguntas, redactar, clasificar y más. En AWS se accede a los FM mediante **Amazon Bedrock** (API administrada) o **SageMaker JumpStart** (despliegue de modelos en su propio entorno de SageMaker). Los FM son flexibles, pero son más grandes, más lentos por llamada y más difíciles de explicar que un modelo pequeño para una tarea concreta.

### ¿ML tradicional o modelo fundacional?

La guía del examen nombra tres factores de decisión: las exigencias regulatorias, los requisitos de explicabilidad y las restricciones operativas.

| Factor | Apunta a ML tradicional | Apunta a un modelo fundacional |
|---|---|---|
| Regulación | Decisiones que los reguladores auditan (crédito, siniestros, contratación) necesitan un modelo documentado y estable | Redactar y resumir cuando una persona revisa el resultado |
| Explicabilidad | Debe mostrar qué entradas impulsaron una decisión | Basta una respuesta plausible y revisada |
| Forma de los datos | Datos estructurados y tabulares con etiquetas | Texto no estructurado, imágenes, preguntas abiertas |
| Operaciones | Latencia estricta, alto volumen, costo bajo por llamada, salida predecible | Muchas tareas distintas, arranque rápido sin datos de entrenamiento |
| Salida | Una puntuación, una clase, un número | Lenguaje natural o contenido generado |

Una puntuación de fraude sobre datos tabulares de reclamaciones es un problema clásico de ML: necesita resultados consistentes y auditables a escala. Resumir una llamada de 40 minutos para el gestor de siniestros es una buena tarea para un FM: la entrada no está estructurada, la salida es texto y una persona lo lee.

## Cómo funciona en la práctica

La revisión de arquitectura produce un mapa de servicios para las seis necesidades.

```text
Modernización del centro de contacto: mapa de servicios (revisión de arquitectura AR-212)

Necesidad                         Enfoque                 Servicio
Grabaciones de llamadas -> texto  Servicio administrado   Amazon Transcribe
Detección de cliente enfadado     Servicio administrado   Amazon Comprehend (sentimiento)
Cartas en portugués / polaco      Servicio administrado   Amazon Translate
Formularios de siniestro escaneados Servicio administrado Amazon Textract (formularios, tablas)
Bot de voz para primer aviso      Servicio administrado   Amazon Lex + Amazon Polly
Puntuación de riesgo de fraude    ML tradicional a medida Amazon SageMaker AI
Resumen de la llamada para el gestor Modelo fundacional   Amazon Bedrock (revisa una persona)

Habilidades necesarias: integración por API para 5 de 7 elementos; un ingeniero de ML (contratado) para el modelo de fraude.
```

### El flujo de la llamada, en orden

1. Una grabación de llamada llega a un bucket de Amazon S3.
2. Amazon Transcribe genera una transcripción.
3. Si el idioma no es inglés, Amazon Translate convierte la transcripción.
4. Amazon Comprehend devuelve el sentimiento y detecta entidades como números de póliza.
5. Un FM en Amazon Bedrock redacta un resumen breve de la llamada para el gestor de siniestros.
6. Los campos de la reclamación se envían al endpoint de fraude de SageMaker AI, que devuelve una puntuación de riesgo.

### Por qué el modelo de fraude no es un FM

El responsable de cumplimiento exige que cada reclamación rechazada o escalada pueda explicarse al cliente y al regulador. Un modelo de árboles con gradient boosting entrenado en SageMaker AI con reclamaciones etiquetadas da una puntuación estable, puede explicarse con atribuciones de características y cuesta una fracción de céntimo por llamada. Un FM podría recibir la instrucción de "valorar el riesgo de fraude", pero sus respuestas variarían entre ejecuciones, serían difíciles de explicar y costarían mucho más con un millón de reclamaciones al año.

## Errores comunes

- **Entrenar un modelo a medida para un problema ya resuelto.** La voz a texto, la traducción y el OCR ya existen como servicios administrados. Empiece por ahí.
- **Confundir Polly con Transcribe.** Transcribe convierte voz en texto. Polly convierte texto en voz.
- **Confundir Textract con Rekognition.** Textract lee documentos, formularios y tablas. Rekognition analiza imágenes y video en busca de objetos, rostros y escenas.
- **Usar un FM para una puntuación regulada.** Una salida no determinista y difícil de explicar encaja mal en decisiones auditadas sobre datos estructurados.
- **Olvidar Lex para los bots.** Lex proporciona intenciones, ranuras y gestión del diálogo; es el servicio administrado para interfaces conversacionales.

## Enfoque del examen

- Asociar una necesidad de negocio con Comprehend, Transcribe, Translate, Polly, Lex, Rekognition, Textract, Personalize o SageMaker AI.
- Explicar que los servicios administrados de IA vienen preentrenados y no necesitan experiencia en ML, mientras que SageMaker AI sirve para modelos a medida.
- Decidir entre ML tradicional y un FM usando regulación, explicabilidad y restricciones operativas.
- Reconocer flujos combinados, como Transcribe seguido de Comprehend.

## Resumen

- Los servicios administrados de IA ofrecen capacidades preentrenadas mediante una API, sin entrenamiento.
- Transcribe: voz a texto. Polly: texto a voz. Translate: idiomas. Comprehend: análisis de texto. Lex: bots. Rekognition: imágenes y video. Textract: documentos.
- SageMaker AI construye, entrena y aloja modelos a medida cuando ningún servicio administrado encaja.
- El ML tradicional sirve para puntuaciones estructuradas, reguladas, de alto volumen y que deben explicarse.
- Los modelos fundacionales sirven para tareas no estructuradas y abiertas en las que una persona revisa el resultado.
