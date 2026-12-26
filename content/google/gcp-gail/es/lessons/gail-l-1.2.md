---
id: gail-l-1.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-1.2
lang: es
title: 'Datos para la IA generativa: calidad, tipos, embeddings y recuperación'
summary: Cómo las dimensiones de calidad de los datos, los formatos estructurados y no estructurados, los conjuntos de datos etiquetados y no
  etiquetados, y los embeddings vectoriales determinan la precisión y el costo de la IA generativa en Google Cloud.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/embeddings
  title: Embeddings APIs overview
  checked: 2026-12-13
  expect:
  - capture the meaning
  - Semantic search
  - Outlier Detection
  - text and multimodal embedding models
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/vector-search/overview
  title: Vector Search
  checked: 2026-12-13
  expect:
  - Dense embeddings
  - Sparse embeddings
  - Hybrid search
  - Dataset size and restricts
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tuning/supervised-tuning
  title: About supervised fine-tuning for Gemini models
  checked: 2026-12-13
  expect:
  - Extractive question answering
  - 1GB for JSONL
  - us and eu multi-region endpoints
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/build/rag-engine/use-feature-store-with-rag
  title: Use Agent Platform Feature Store in RAG Engine
  checked: 2026-12-13
  expect:
  - approximate nearest neighbors
  - BigQuery table or view
  - CreateRagCorpus API
- url: https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing
  title: Google Cloud pricing for Gemini Enterprise Agent Platform
  checked: 2026-12-13
  expect:
  - Vector Search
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
Un minorista de ropa en línea presenta su primer piloto de IA generativa a la dirección tras tres semanas de pruebas, y los resultados son decepcionantes. Los compradores que buscan "Black summer dress" no encuentran productos sin mangas pertinentes cuyos títulos solo enumeran códigos de marca. Mientras tanto, una prueba separada de ajuste fino para clasificar el catálogo produce etiquetas erráticas porque los equipos de merchandising dan formato a las hojas de cálculo de manera distinta según la región. Los revisores de seguridad también plantean preocupaciones sobre las claves de cifrado gestionadas por el cliente y la residencia de datos para el ajuste fino y la recuperación. Antes de escalar el gasto, el equipo directivo del minorista necesita una comprensión clara de cómo la calidad de los datos, los tipos de datos, los registros etiquetados frente a los no etiquetados y los embeddings determinan los resultados de la IA generativa.
:::

## Lo que necesita saber

### Dimensiones de calidad y accesibilidad de los datos

Los modelos de base no pueden compensar datos faltantes, inconsistentes o inaccesibles. En Google Cloud, los líderes de negocio evalúan los conjuntos de datos empresariales según seis dimensiones de calidad y accesibilidad:

- **Completitud.** Los atributos faltantes degradan tanto la recuperación como el ajuste. En el ejemplo del chatbot de libros con la API de Embeddings, indexar solo los títulos de los libros coloca cerca a dos libros con títulos similares aunque sus tramas sean distintas; añadir resúmenes y géneros hace que las distancias semánticas sean precisas. De igual manera, los esquemas RAG de Feature Store exigen que `corpus_id`, `file_id` y `chunk_id` no sean nulos.
- **Consistencia.** Un formato uniforme evita comportamientos erráticos. Al preparar datos etiquetados para el ajuste fino supervisado, las salidas deben seguir convenciones coherentes, como reemplazar los nombres de los interlocutores por `#Person1` y `#Person2` para eliminar la información de identificación personal (PII) en los resúmenes de chats.
- **Relevancia.** Los pipelines de recuperación fallan cuando los índices contienen archivos obsoletos o fuera de tema. Vector Search usa conjuntos de datos de verdad fundamental para medir el recall (el porcentaje de los verdaderos vecinos más cercanos devueltos; por ejemplo, 19 de 20 equivale a un recall del 95%) y admite Streaming Update para la ingesta en tiempo real.
- **Disponibilidad.** Los equipos deben verificar dónde se pueden procesar y almacenar los datos. En Gemini Enterprise Agent Platform, los trabajos de ajuste fino supervisado solo se ejecutan en los endpoints multirregión `us` y `eu`, y la región global no admite Customer-Managed Encryption Keys (CMEK, claves de cifrado gestionadas por el cliente) ni Data Residency Zones (DRZ). RAG Engine admite VPC-SC y CMEK, aunque no admite la residencia de datos ni los controles de seguridad AXT.
- **Costo.** El tamaño del conjunto de datos y los filtros determinan el gasto en infraestructura. El precio de Vector Search incluye el alojamiento en máquinas virtuales, además de la creación y las actualizaciones de índices. El costo real depende de la configuración. Consulte la [página actual de precios de Google Cloud](https://cloud.google.com/products/gemini-enterprise-agent-platform/pricing) y estime la configuración prevista. El tamaño del conjunto de datos y los restricts (reglas de filtrado) afectan el uso de memoria y el número de fragmentos. El ajuste fino supervisado factura los tokens de entrenamiento multiplicando los tokens del conjunto de datos por las épocas.
- **Formato.** Los servicios de Google Cloud imponen límites de formato estrictos. El ajuste fino supervisado usa archivos JSONL de hasta 1 GB (hasta 10M de ejemplos solo de texto o 300K multimodales, y 131,072 tokens de entrada y salida por ejemplo de entrenamiento), mientras que RAG Engine con Feature Store lee fragmentos y embeddings `ARRAY<FLOAT64>` de una tabla o vista de BigQuery.

### Datos estructurados frente a no estructurados, y datos etiquetados frente a no etiquetados

Las iniciativas de IA empresarial combinan dos distinciones independientes: la estructura de los datos y las etiquetas de supervisión.

- **Datos estructurados** siguen un esquema definido con campos tipados, filas y columnas, como una tabla de BigQuery que contiene `corpus_id`, `file_id`, `chunk_id`, `chunk_data_type`, `chunk_data`, `file_original_uri` y `embeddings`, o un archivo JSONL de registros de clasificación con formato.
- **Datos no estructurados** carecen de un esquema tabular fijo y representan la mayor parte del contenido de clientes y operaciones: descripciones de productos, reseñas de clientes, chats de soporte, PDF, fotografías de productos, grabaciones de audio y archivos de video.
- **Datos etiquetados** asocian entradas con salidas objetivo verificadas. El ajuste fino supervisado en Gemini Enterprise Agent Platform requiere conjuntos de datos etiquetados para enseñar a Gemini formatos de salida específicos, etiquetas de clasificación, reglas de resumen, respuesta a preguntas extractiva (devolver subcadenas exactas del contexto) o personajes de chat, en datos de texto, imagen, audio, video y documentos.
- **Datos no etiquetados** no tienen una respuesta objetivo asignada por humanos. Las organizaciones alimentan modelos de embeddings con texto, imágenes y videos no etiquetados para impulsar la búsqueda semántica, la agrupación, la detección de valores atípicos y la generación aumentada por recuperación (RAG) sin crear antes etiquetas de entrenamiento manuales.

### Uso de embeddings para convertir datos no estructurados en vectores buscables

Los embeddings son representaciones numéricas de texto, imágenes o videos que capturan el significado semántico y las relaciones como arrays de números de punto flotante llamados vectores. La longitud del array es la dimensionalidad del vector. Al medir la distancia numérica entre dos vectores (como la distancia de producto punto en Feature Store), las aplicaciones cuantifican qué tan parecidos son dos elementos, incluso cuando no comparten palabras clave exactas.

Gemini Enterprise Agent Platform admite modelos de embeddings de texto y multimodales:

- **Embeddings de texto** impulsan la búsqueda semántica (ordenar pasajes por significado), la clasificación, la agrupación, la detección de valores atípicos (encontrar los registros menos relacionados con un conjunto) y las interfaces conversacionales.
- **Embeddings multimodales** convierten imágenes, texto y videos en vectores para que las aplicaciones realicen clasificación de imágenes, búsqueda de similitud visual, recomendaciones de productos y búsqueda de contenido de video (asociar consultas de texto con fotogramas de video ordenados, o asociar una imagen con videos similares).

En el comercio minorista en línea, los embeddings multimodales procesan las fotos de productos en vectores de imagen (que capturan el estilo, la paleta de colores y el corte), mientras convierten las descripciones y reseñas de productos en vectores de texto. Al combinarlos, un cliente puede buscar "Black summer dress" en lenguaje natural y recuperar vestidos negros sin mangas que coinciden visualmente, lo que impulsa la participación y las conversiones.

### Almacenamiento y recuperación de embeddings con Vector Search, Feature Store y RAG Engine

Generar vectores es solo la mitad del flujo de trabajo; las aplicaciones deben indexarlos y filtrarlos con baja latencia. Vector Search en Gemini Enterprise Agent Platform se basa en el algoritmo ScaNN de Google Research (y en SOAR para la redundancia controlada), la misma tecnología que impulsa Google Search, YouTube y Google Play. Clientes como eBay y Mercari usan Vector Search para recomendaciones de catálogo a gran escala.

Vector Search admite tres modos de recuperación: embeddings densos (arrays mayormente no nulos que capturan el significado semántico), embeddings dispersos (arrays de alta dimensionalidad con pocos valores no nulos que representan la sintaxis para la coincidencia de palabras clave) y búsqueda híbrida (que combina embeddings densos y dispersos para que coincidan tanto la intención semántica como los códigos exactos de producto o los términos de nicho). Los índices también admiten restricts (filtrado de atributos booleanos, numéricos y de texto) y pueden automatizarse mediante Agent Platform Pipelines.

Para la RAG empresarial a gran escala, los equipos pueden usar Agent Platform Feature Store como base de datos vectorial dentro de RAG Engine. Al crear un esquema de tabla de BigQuery, aprovisionar un `FeatureOnlineStore` optimizado, enlazar un `FeatureView` (usando `DOT_PRODUCT_DISTANCE` para los vecinos más cercanos aproximados) y llamar a la API `CreateRagCorpus`, los desarrolladores conectan directamente la API `generateContent` de Gemini con una recuperación empresarial de baja latencia.

| Categoría de datos | Ejemplo empresarial concreto | Mecanismo de Google Cloud | Uso principal de negocio |
|---|---|---|---|
| Datos estructurados | Tabla de BigQuery con IDs tipados y columnas de metadatos | BigQuery, Feature Store, restricts de Vector Search | Filtrado, servicio de características, uniones exactas de metadatos |
| Datos no estructurados | Fotos de productos, PDF, reseñas, audio, video | API de Embeddings, RAG Engine, Vector Search | Búsqueda semántica, búsqueda multimodal, preguntas y respuestas fundamentadas |
| Datos etiquetados | Pares JSONL que asocian tickets de soporte con etiquetas de categoría | Ajuste fino supervisado en Agent Platform | Clasificación, resumen que protege la PII, QA extractiva |
| Datos no etiquetados | Descripciones de catálogo sin procesar y documentos de ayuda históricos | Embeddings de texto y multimodales, agrupación, corpus de RAG | Recuperación sin etiquetas, agrupación, detección de valores atípicos |

## Cómo funciona en la práctica

Para corregir el piloto fallido del minorista en línea, el líder de datos separa el problema de recuperación del problema de ajuste y estandariza los formatos de datos subyacentes antes de volver a ejecutar las evaluaciones.

```text
Plan de corrección de datos minoristas (Agent Platform)

1. Corregir búsqueda de "vestido negro de verano" (datos no estructurados y sin etiquetas)
   * Generar embeddings de texto para descripciones/reseñas y embeddings de imagen para fotos.
   * Guardar texto de fragmentos, metadatos y embeddings FLOAT64 en BigQuery -> FeatureOnlineStore.
   * Habilitar búsqueda híbrida (embeddings densos + dispersos) + restricciones (in_stock = true, price).
   * Conectar FeatureView con RAG Engine mediante la API CreateRagCorpus para un chat fundamentado.

2. Corregir errores de clasificación regional (datos estructurados y etiquetados)
   * Estandarizar etiquetas de categoría entre regiones en un esquema (hasta 1 GB JSONL).
   * Verificar <= 131,072 tokens por ejemplo y reservar una división de validación (máx. 5,000 filas).
   * Ejecutar ajuste fino supervisado en un endpoint multirregional us o eu con thinking configurado en low.

3. Comprobación de gobernanza
   * Mantener artefactos ajustados en una multirregión us o eu (evitar global si se requiere CMEK/DRZ).
   * Habilitar VPC-SC y CMEK en RAG Engine; excluir PII sensible del JSONL de entrenamiento.
```

Al combinar embeddings multimodales con búsqueda híbrida y limpiar el conjunto de datos JSONL etiquetado, el minorista mejora la relevancia de búsqueda para consultas en lenguaje natural y reduce los errores de clasificación.

:::predict Una búsqueda de una chaqueta azul devuelve un artículo casi idéntico que está discontinuado. La descripción anterior es precisa y los dos artículos tienen embeddings similares. ¿Dónde debe intervenir el minorista?
Filtre los candidatos según la disponibilidad actual y los identificadores de producto antes de redactar la respuesta. Pruebe con artículos parecidos que difieran en su estado de existencias. La similitud semántica mide la relevancia y no puede certificar que un artículo esté a la venta.
:::

:::warning Errores comunes
- **Ajustar un modelo cuando la recuperación es el verdadero problema.** Añadir ejemplos de entrenamiento etiquetados no indexará catálogos de productos cambiantes; utilice embeddings, Vector Search y RAG Engine para el inventario dinámico.
- **Indexar campos escasos sin contexto.** Generar embeddings solo a partir de títulos cortos difumina los elementos distintos; incluya descripciones, resúmenes y atributos para separar los significados en el espacio vectorial.
- **Sobrecargar Vector Search con filtros sin restricciones.** Los restricts excesivos aumentan el consumo de memoria y el número de fragmentos, lo que eleva de forma inesperada los costos de alojamiento.
- **Ignorar los límites de cifrado regional.** Ejecutar el ajuste fino supervisado en el endpoint global elude el soporte de CMEK y DRZ, y los adaptadores ajustados globales se almacenan en la región de EE. UU.
- **Dejar activada la generación controlada en modelos ajustados.** Aplicar restricciones de generación controlada en la inferencia sobre un modelo Gemini con ajuste fino supervisado provoca desalineación de datos y reduce la calidad.
:::

:::exam-lens Enfoque del examen
- Conozca las seis dimensiones de calidad y accesibilidad de los datos (completitud, consistencia, relevancia, disponibilidad, costo y formato) y cómo afectan a los resultados de RAG y del ajuste.
- Distinga los datos estructurados (tablas de BigQuery, registros JSONL) de los no estructurados (documentos, reseñas, imágenes, audio, video), y los datos etiquetados de los no etiquetados.
- Entienda qué son los embeddings (arrays vectoriales numéricos que capturan la distancia semántica) y cuándo usar embeddings de texto frente a multimodales.
- Contraste los embeddings densos (similitud semántica), los embeddings dispersos (sintaxis de palabras clave) y la búsqueda híbrida en Vector Search, junto con ScaNN, el recall y los restricts.
- Reconozca cuándo encaja el ajuste fino supervisado (tareas bien definidas con datos JSONL etiquetados) frente a cuándo encaja RAG Engine con Feature Store (corpus empresariales grandes y cambiantes).
:::

## Resumen

- La calidad de los datos en completitud, consistencia, relevancia, disponibilidad, costo y formato determina directamente si los resultados de la IA generativa son precisos y asequibles.
- Los datos estructurados siguen esquemas tipados como las tablas de BigQuery, mientras que los datos no estructurados abarcan texto libre, imágenes, audio y video.
- Los datos etiquetados alimentan los trabajos de ajuste fino supervisado para clasificación, resumen y respuestas extractivas, mientras que los datos no etiquetados impulsan los embeddings, la agrupación y los corpus de RAG.
- Los embeddings de texto y multimodales convierten el contenido no estructurado en vectores para que Vector Search (basado en ScaNN) y Feature Store ejecuten búsquedas semánticas e híbridas a escala.
- Los equipos deben verificar las reglas de región de los endpoints, CMEK, VPC-SC y los límites de formato JSONL antes de lanzar canalizaciones de ajuste o RAG en producción.
