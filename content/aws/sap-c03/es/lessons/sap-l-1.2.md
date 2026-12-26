---
id: sap-l-1.2
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.2
lang: es
title: Integración de servicios administrados de AI y ML en arquitecturas de producción
summary: Los servicios administrados de AI convierten tareas estándar de extracción y análisis en llamadas a API. SageMaker sirve para modelos
  personalizados entrenados con sus datos y desplegados como endpoints. Los umbrales de confianza y las colas de revisión humana protegen la calidad
  ante entradas inciertas. Guardar los resultados una vez evita repetir el coste de llamadas y hace los resultados reproducibles. El diseño de
  coste y privacidad pertenece a la integración, no a lo posterior.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/comprehend/latest/dg/what-is.html
  title: What is Amazon Comprehend (AWS)
  checked: 2026-12-10
  expect:
  - comprehend
- url: https://docs.aws.amazon.com/rekognition/latest/dg/what-is.html
  title: What is Amazon Rekognition (AWS)
  checked: 2026-12-10
  expect:
  - rekognition
- url: https://docs.aws.amazon.com/textract/latest/dg/what-is.html
  title: What is Amazon Textract (AWS)
  checked: 2026-12-10
  expect:
  - textract
- url: https://docs.aws.amazon.com/transcribe/latest/dg/what-is.html
  title: What is Amazon Transcribe (AWS)
  checked: 2026-12-10
  expect:
  - transcribe
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/whatis.html
  title: What is Amazon SageMaker AI (AWS)
  checked: 2026-12-10
  expect:
  - sagemaker
- url: https://docs.aws.amazon.com/lexv2/latest/dg/what-is.html
  title: What is Amazon Lex V2 (AWS)
  checked: 2026-12-10
  expect:
  - lex v2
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
Una empresa de logística recibe correos de clientes, documentos aduaneros como imágenes y grabaciones de llamadas. El personal analista abre cada elemento a mano, copia campos a una hoja de cálculo y etiqueta el sentimiento para un informe mensual. La empresa quiere automatización para extraer campos de documentos, etiquetar sentimiento y entidades, detectar etiquetas en imágenes de paquetes dañados y convertir voz a texto en llamadas, sin construir modelos por su cuenta. Usted necesita una arquitectura que llame servicios administrados de AI dentro del flujo de aplicación existente y que gestione fallos, coste y privacidad con sensatez.
:::

## Lo que necesita saber

### Los servicios administrados de AI sustituyen la construcción de modelos

Amazon Comprehend ofrece procesamiento de lenguaje natural como sentimiento, entidades, frases clave y detección de información personal en texto. Amazon Rekognition analiza imágenes y video para etiquetas, rostros y texto en escenas. Amazon Textract extrae texto, tablas y pares clave valor de documentos escaneados y formularios. Amazon Transcribe convierte voz en grabaciones de audio o video a texto y puede identificar hablantes. Amazon Polly convierte texto a voz natural, y Amazon Lex construye interfaces conversacionales para bots de chat y voz. Estos servicios aceptan una llamada a API y devuelven salida estructurada, así que el equipo integrador no diseña ningún modelo: diseña preparación de entrada, convenciones de llamada, validación de salida y almacenamiento.

El trabajo de arquitectura se desplaza a los bordes. Las entradas se normalizan primero: los documentos se convierten a un formato y tamaño admitidos, el audio usa un códec admitido y las imágenes quedan bien orientadas. Las salidas se validan contra campos esperados y umbrales de confianza, y los elementos con baja confianza van a una cola de revisión humana en lugar de fallar el flujo. Los resultados se guardan con el identificador del objeto origen para que una persona analista pueda rastrear un número de factura extraído hasta el escaneo. Las API por lotes encajan en trabajos atrasados de documentos con menor coste unitario y latencia relajada. Las API síncronas encajan en una carga interactiva donde la persona usuaria espera los campos extraídos. Elegir entre ambas es una decisión de latencia y volumen, no de calidad del modelo.

### Modelos personalizados con SageMaker cuando los servicios administrados no encajan

Amazon SageMaker es la plataforma administrada para construir, entrenar y desplegar modelos personalizados. Se usa cuando la tarea es específica de sus datos, cuando un servicio administrado carece de las etiquetas o el idioma necesarios, o cuando usted necesita control sobre características y evaluación. Un flujo típico prepara datos en S3, ejecuta entrenamiento en un notebook o en un trabajo de entrenamiento, evalúa el modelo con datos reservados, despliega un endpoint tras una API de invocación y supervisa deriva de datos y calidad de predicción tras el lanzamiento. Los servicios administrados siguen siendo mejores para tareas estándar como sentimiento genérico o formatos de documento estándar, porque asumen la carga de entrenamiento y escalado y el proveedor los actualiza.

El diseño del endpoint importa tanto como la precisión del modelo. Un endpoint en tiempo real cobra mientras funciona, así que el tiempo inactivo entre solicitudes es una decisión de coste que puede favorecer una opción de inferencia sin servidor o una transformación por lotes para puntuación externa. La aplicación debe llamar el endpoint mediante una capa de API con autenticación, límites de solicitud y tiempos de espera, y debe guardar en caché o almacenar predicciones que no cambiarán. La conectividad privada mediante VPC endpoints mantiene el tráfico de inferencia fuera de internet público cuando la política lo exige. El versionado y la evaluación en sombra protegen producción: despliegue una versión nueva del modelo en una porción del tráfico, compare sus salidas y promueva o revierta según calidad medida, no según esperanzas.

### Tratamiento de datos, coste y control de calidad en torno a llamadas de AI

Los servicios de AI procesan datos de negocio, así que el diseño del flujo de datos forma parte de la arquitectura. Clasifique las entradas antes de enviarlas: un documento con datos personales necesita las mismas decisiones de cifrado, control de acceso y retención que el sistema origen. Use roles de IAM para la carga llamante con permisos limitados a las acciones y recursos concretos del servicio. Guarde entradas y salidas sin procesar en S3 con reglas de ciclo de vida, porque volver a ejecutar la extracción tras un cambio de prompt o de modelo necesita los artefactos originales. Redacte o tokenice campos sensibles antes de una llamada cuando la tarea no los necesita, por ejemplo detectar entidades sin conservar nombres en el almacén de salidas.

El coste sigue a las llamadas y al volumen de datos, así que diséñelo explícitamente. El procesamiento por lotes, la deduplicación por hash de contenido y el cacheo de resultados estables reducen cargos repetidos. Los umbrales de confianza equilibran automatización frente a coste de revisión humana. El control de calidad es una función de producción, no una fase de proyecto: muestre salidas para precisión, siga tasas de rechazo por tipo de documento y alarme cuando cambien los formatos de entrada y caiga la calidad de extracción. Una actualización del modelo del proveedor también puede cambiar las salidas, así que guardar la versión del modelo y del servicio con cada resultado, y reglas de reprocesamiento para versiones cambiadas, mantiene los resultados explicables meses después.

## Cómo funciona en la práctica

Conecte el flujo de documentos mediante Textract y Comprehend desde la cola de admisión existente. El bloque de comandos extrae texto y campos de una factura escaneada y luego etiqueta el correo del cliente que llegó con ella.

```bash
aws textract analyze-document --document file://invoice-scan.png --feature-types TABLES FORMS
aws comprehend detect-sentiment --text "The parcel arrived damaged and nobody replied to my email." --language-code en
```

Paso 1: la admisión escribe cada documento y grabación en S3 con un registro manifiesto que contiene cliente, canal y hora de llegada. Un evento desde S3 o desde la cola existente inicia un flujo de Step Functions por elemento, para que reintentos y pausas de revisión humana no bloqueen otros elementos.

Paso 2: el flujo llama Textract para escaneos, Transcribe para grabaciones y Rekognition para fotos de paquetes. Cada llamada escribe la salida sin procesar en un bucket de resultados indexado por el objeto origen. Un paso de validación comprueba campos obligatorios y valores de confianza, y enruta elementos con baja confianza a una cola de revisión con un enlace a la imagen origen.

Paso 3: el canal de correo llama Comprehend para sentimiento, entidades y detección de datos personales antes del almacenamiento. Los datos personales hallados en texto libre se enmascaran en la copia analítica mientras la copia operativa permanece bajo un control de acceso más estricto.

Paso 4: la generación de informes lee las salidas validadas y almacenadas en lugar de volver a llamar servicios de AI. Siga el coste por mil documentos y la tasa de revisión humana por tipo de documento, y alarme cuando cualquiera de ambos se mueva bruscamente tras un cambio de formato o de modelo.

### Comparación

| Necesidad | Primera opción | Pase a SageMaker cuando |
| --- | --- | --- |
| Sentimiento, entidades o frases clave en texto | API administrada de Amazon Comprehend | Se requieren etiquetas personalizadas o lenguaje de dominio |
| Campos y tablas de formularios escaneados | API administrada de Amazon Textract | Los formatos son muy personalizados y necesitan plantillas entrenadas |
| Etiquetas o texto en imágenes y video | API administrada de Amazon Rekognition | Los rostros u objetos necesitan un modelo entrenado a medida |
| Voz a texto para grabaciones | API administrada de Amazon Transcribe | El vocabulario o las reglas de hablantes necesitan personalización |
| Una predicción propia desde sus datos | El servicio administrado no encaja | Entrenamiento y alojamiento de endpoint con SageMaker |

### Revisión resuelta: mantener separados los resultados del servicio y los datos comerciales aprobados

En el flujo de logística, cada tipo de entrada se ajusta a un servicio administrado distinto: los formularios aduaneros escaneados requieren extracción de campos, las grabaciones requieren transcripción, las imágenes de paquetes requieren etiquetas y el texto de correo puede clasificarse por sentimiento o entidades. La decisión operativa no consiste solo en elegir qué API llamar. Conserva el objeto de origen y su identidad, guarda la respuesta del servicio como resultado derivado y valida los campos obligatorios antes de que la hoja de cálculo o el informe los utilice. Ante un vencimiento del tiempo de espera, reintenta el mismo elemento mediante un paso acotado del flujo de trabajo, en vez de reiniciar todo el lote diario. Un resultado de baja confianza o con formato incorrecto debe enviarse a una cola de revisión humana con la referencia del origen y el motivo, sin convertirse silenciosamente en un campo confiable. Haz seguimiento del volumen de solicitudes, el costo por tipo de documento, la tasa de reintentos y el porcentaje enviado a revisión. Para proteger la privacidad, limita el acceso a las entradas y salidas sin procesar al grupo operativo. Crea una copia de análisis con controles independientes y oculta los datos personales cuando corresponda. Esto permite rastrear el origen cuando un analista cuestiona un campo y evita que una respuesta del servicio se considere autoritativa sin validación.

:::predict Un escaneo aduanero se procesa dos veces después de un vencimiento temporal del tiempo de espera, y el informe generado ahora muestra dos envíos. ¿Cómo debe impedir el flujo de trabajo que lleguen datos incorrectos al informe?
Usa el objeto de origen y el ID del manifiesto como clave de procesamiento estable, haz idempotentes los reintentos y guarda por separado el resultado sin procesar del servicio y los campos validados. Exige comprobaciones de esquema y confianza antes de publicar un resultado. Envía las extracciones ambiguas o con formato incorrecto a revisión humana y haz que los informes lean solo el resultado validado.
:::

:::warning Errores comunes
- Llamar un servicio administrado de AI y escribir su salida sin procesar directo en el sistema de registro, sin comprobación de confianza ni ruta de revisión humana.
- Enviar datos personales sin clasificar a un almacén analítico porque el servicio de extracción los devolvió, en lugar de enmascarar y separar copias.
- Volver a ejecutar llamadas de AI en cada generación de informe en lugar de guardar las salidas una vez.
- Desplegar un endpoint personalizado de SageMaker sin supervisión de deriva, así la calidad decae sin aviso.
- Ignorar las diferencias de coste entre lotes y modo síncrono en trabajos atrasados grandes.
:::

:::exam-lens Enfoque del examen
- Asigne tareas estándar a servicios administrados de AI y reserve SageMaker para modelos personalizados.
- Diseñe preparación de entrada, validación, umbrales de confianza y revisión humana en torno a cada llamada de AI.
- Guarde entradas, salidas y versión del servicio juntos para poder reproducir y auditar cualquier resultado.
- Controle el coste con modos por lotes, deduplicación, caché y resultados almacenados.
- Use roles de IAM, cifrado y minimización de datos en cargas que procesan datos de negocio mediante servicios de AI.
:::

## Resumen

- Los servicios administrados de AI convierten tareas estándar de extracción y análisis en llamadas a API.
- SageMaker sirve para modelos personalizados entrenados con sus datos y desplegados como endpoints.
- Los umbrales de confianza y las colas de revisión humana protegen la calidad ante entradas inciertas.
- Guardar los resultados una vez evita repetir el coste de llamadas y hace los resultados reproducibles.
- El diseño de coste y privacidad pertenece a la integración, no a lo posterior.
