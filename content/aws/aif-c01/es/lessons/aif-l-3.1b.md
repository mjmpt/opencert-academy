---
id: aif-l-3.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-3.1
lang: es
title: Generación aumentada por recuperación (RAG) y almacenes vectoriales en AWS
summary: Cómo RAG fundamenta un modelo fundacional en sus propios documentos, cómo Amazon Bedrock Knowledge Bases ejecuta el flujo, y qué bases
  de datos de AWS almacenan embeddings (OpenSearch Service, Aurora y RDS para PostgreSQL con pgvector, Neptune Analytics, S3 Vectors).
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base.html
  title: Amazon Bedrock Knowledge Bases
  checked: 2026-11-24
  expect:
  - knowledge bases
  - retrieval augmented generation
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/knowledge-base-setup.html
  title: Prerequisites for using a vector store you created for a knowledge base (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - neptune analytics
  - amazon s3 vectors
  - aurora
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/knn.html
  title: k-NN search (Amazon OpenSearch Service)
  checked: 2026-11-24
  expect:
  - vector
- url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/AuroraPostgreSQL.VectorDB.html
  title: Aurora PostgreSQL as a vector database (pgvector)
  checked: 2026-11-24
  expect:
  - pgvector
- url: https://docs.aws.amazon.com/neptune-analytics/latest/userguide/vector-index.html
  title: Vector indexing in Neptune Analytics
  checked: 2026-11-24
  expect:
  - vector search index
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/kb-chunking.html
  title: How content chunking works for knowledge bases (Amazon Bedrock)
  checked: 2026-11-24
  expect:
  - chunking
  - semantic chunking
  - hierarchical chunking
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
Los ingenieros de campo de una empresa manufacturera llaman a la mesa de ayuda decenas de veces al día con preguntas como "¿qué par de apriete para los tornillos M12 de la bomba modelo P-400?". Las respuestas están en 9.000 manuales de servicio en PDF, boletines y hojas de cálculo guardados en Amazon S3. Un chatbot piloto que usaba un modelo fundacional por sí solo dio valores de par seguros de sí mismos pero equivocados, porque el modelo nunca había visto los manuales. La directora de servicio abre un ticket de proyecto: "Las respuestas deben salir de nuestros documentos, mostrar de qué documento proceden y mantenerse al día cuando ingeniería publique un boletín nuevo".
:::

## Lo que necesita saber
### Qué es RAG

La **generación aumentada por recuperación (RAG)** combina búsqueda con generación. Cuando un usuario hace una pregunta, el sistema primero **recupera** los pasajes más relevantes de sus propios datos, después **aumenta** el prompt con esos pasajes, y el modelo **genera** una respuesta basada en ellos. Los pesos del modelo no cambian. Su conocimiento proviene del texto recuperado en el momento de la solicitud.

RAG resuelve tres problemas a la vez:

- **Conocimiento privado**: el modelo puede responder a partir de documentos con los que nunca fue entrenado.
- **Actualidad**: actualice los documentos y la siguiente respuesta refleja el cambio, sin reentrenar.
- **Trazabilidad**: la respuesta puede citar los pasajes de origen, para que los usuarios lo comprueben.

También reduce las alucinaciones, porque se le indica que responda a partir del texto suministrado, aunque no las elimina por completo.

### El flujo de RAG

**Ingestión (se hace de antemano y se repite cuando hay cambios):**

1. Leer los documentos de un origen de datos, como un bucket de S3.
2. **Analizar** (parsear) los documentos para obtener texto (PDF, Word, HTML, tablas).
3. **Fragmentar** el texto en pasajes.
4. Crear un **embedding** para cada fragmento con un modelo de embeddings.
5. Guardar los vectores, el texto de los fragmentos y los metadatos en un **almacén vectorial**.

**Consulta (en cada solicitud):**

1. Calcular el embedding de la pregunta del usuario con el mismo modelo de embeddings.
2. Buscar en el almacén vectorial los fragmentos más cercanos al vector de la pregunta (a menudo combinado con búsqueda por palabras clave, llamada búsqueda híbrida).
3. Opcionalmente, filtrar por metadatos, como el modelo de producto o la fecha del documento.
4. Poner los fragmentos principales en el prompt con la instrucción de responder solo a partir de ellos.
5. El FM genera la respuesta, con citas a los fragmentos.

### Amazon Bedrock Knowledge Bases

**Amazon Bedrock Knowledge Bases** es un servicio administrado de RAG. Le indica un origen de datos, elige un modelo de embeddings y un almacén vectorial, y se encarga del análisis, la fragmentación, el cálculo de embeddings, el almacenamiento y la recuperación. Las aplicaciones lo llaman para recuperar solo fragmentos, o para recuperar y generar una respuesta con citas en una sola llamada. Las estrategias de fragmentación incluyen la de tamaño fijo, la jerárquica y la semántica, o no fragmentar cuando cada archivo ya es un solo pasaje. Las aplicaciones de negocio incluyen mesas de ayuda internas, asistentes de políticas y de RR. HH., autoservicio para clientes, y búsqueda de contratos o de investigación.

### Almacenes vectoriales en AWS

| Almacén | Qué es | Motivo típico para elegirlo |
|---|---|---|
| Amazon OpenSearch Service y OpenSearch Serverless | Motor de búsqueda con búsqueda vectorial k-NN y búsqueda de texto completo | Búsqueda híbrida de palabras clave y vectores a escala; Knowledge Bases puede crear el índice por usted |
| Amazon Aurora PostgreSQL | Base de datos relacional con la extensión pgvector | Mantener los vectores junto a los datos relacionales y a SQL; el equipo ya usa PostgreSQL |
| Amazon RDS para PostgreSQL | PostgreSQL administrado que también admite pgvector | La misma idea que Aurora pero en RDS estándar |
| Amazon Neptune Analytics | Motor de análisis de grafos con un índice de búsqueda vectorial | Las relaciones importan (GraphRAG): piezas, conjuntos, proveedores |
| Amazon S3 Vectors | Buckets e índices vectoriales en Amazon S3 | Conjuntos vectoriales grandes con consultas poco frecuentes y a bajo costo |

Bedrock Knowledge Bases también admite algunos almacenes de terceros, como Pinecone, Redis Enterprise Cloud y MongoDB Atlas.

Algunos datos que conviene conocer de la documentación de AWS: la dimensión de los vectores del almacén debe coincidir con la del modelo de embeddings (por ejemplo, 1.024 para algunos modelos de embeddings de texto), un grafo de Neptune Analytics solo puede tener un índice vectorial y debe crearse junto con el grafo, y S3 Vectors está pensado para almacenamiento rentable cuando las consultas no son constantes.

### RAG frente al ajuste fino

| Pregunta | RAG | Ajuste fino |
|---|---|---|
| ¿Cambia el modelo? | No | Sí, se actualizan los pesos |
| Actualizar el conocimiento | Volver a sincronizar los documentos | Reentrenar |
| Citas a las fuentes | Natural | No disponible |
| Costo principal | Embeddings, almacén vectorial, prompts más largos | Trabajos de entrenamiento, almacenamiento del modelo, alojamiento |
| Mejor para | Hechos que cambian, documentos privados | Estilo, formato, comportamiento en la tarea |

## Cómo funciona en la práctica

El equipo de nube construye el asistente de manuales de servicio con Bedrock Knowledge Bases.

```text
Base de conocimiento: field-service-kb (cambio CHG-6120)

Origen de datos   s3://svc-manuals-prod/ (manuales PDF, boletines, hojas de especificaciones)
Archivos de metadatos  uno por documento: product_model, doc_type, published_date
Análisis          modelo de análisis de fundación para las tablas de las hojas de especificaciones
Fragmentación     jerárquica (secciones padre con fragmentos hijos más pequeños)
Embeddings        modelo de embeddings de texto, 1.024 dimensiones
Almacén vectorial Colección vectorial de OpenSearch Serverless (creación rápida)
Sincronización    cada noche, y bajo demanda cuando ingeniería publique un boletín
Recuperación      búsqueda híbrida, 6 fragmentos principales, filtro product_model = selección del usuario
Generación        FM con la instrucción: responder solo a partir de las fuentes, citar documento y página,
                  decir "no encontrado en los manuales" si las fuentes no contienen la respuesta
Acceso            rol de IAM para la aplicación; bucket de S3 privado; cifrado con KMS
```

### Una solicitud de ejemplo

```text
Pregunta: ¿par de apriete para tornillos M12 de la bomba P-400?
Filtro:   product_model = P-400
Recuperado: Manual de servicio P-400 rev. 7, sección 5.3 (tabla 5-2)
            Boletín SB-2026-14 (sustituye la tabla 5-2 para número de serie >= 40000)
Respuesta:  Para números de serie inferiores a 40000, usa el valor de la tabla 5-2 del
            Manual de servicio P-400 rev. 7. Para el número de serie 40000 y posteriores,
            el boletín SB-2026-14 da un valor actualizado. ¿Cuál es el número de serie de la bomba?
Fuentes:    [manual rev. 7 p.88] [SB-2026-14 p.1]
```

El modelo encontró tanto el manual como el boletín más nuevo, y pidió el número de serie en lugar de adivinarlo. Ese es el comportamiento que buscaba la directora.

### Elegir el almacén vectorial

El equipo eligió OpenSearch Serverless porque la búsqueda híbrida ayuda con códigos de pieza como "M12", que los embeddings por sí solos pueden no emparejar bien, y porque Knowledge Bases puede crear el índice vectorial automáticamente. Más adelante, el equipo de fiabilidad quiere preguntar "¿qué bombas comparten este sello con el modelo que falla?". Para esa pregunta de relaciones, planean una segunda base de conocimiento sobre Neptune Analytics.

:::predict ¿Qué evidencia debe considerar fiable el equipo de soporte cuando el manual y un boletín más reciente se contradicen sobre un P-400?
Los pasajes recuperados identifican el modelo del producto, la revisión del manual, el identificador del boletín y el rango de números de serie al que se aplica el boletín. Pida el número de serie de la bomba antes de indicar un valor de par de apriete. Si es inferior a 40000, cite la tabla del manual; si es 40000 o superior, cite el boletín. Si la recuperación omite alguna de las fuentes o no permite determinar el rango, indique que los pasajes disponibles no permiten establecer la respuesta y derive el ticket para verificar la fuente. Esta decisión se basa en los metadatos y el texto recuperados, no en la memoria general de un modelo. Una cita solo es útil si respalda el valor indicado y corresponde exactamente a esta variante del equipo. Antes de confiar en el documento para el trabajo de campo, el operador también debe confirmar en el registro de sincronización de la base de conocimientos que esté vigente.
:::

:::warning Errores comunes
- **Esperar que RAG cambie el modelo.** RAG añade contexto en el momento de la solicitud; los pesos del modelo siguen igual.
- **Dimensiones de embedding que no coinciden.** La dimensión del índice vectorial debe coincidir con el modelo de embeddings; si no, la ingestión falla.
- **Fragmentos demasiado grandes o demasiado pequeños.** Los fragmentos enormes diluyen la relevancia y gastan tokens; los diminutos pierden contexto. Pruebe la estrategia.
- **No dar una instrucción de "no lo sé".** Sin ella, el modelo puede rellenar huecos con suposiciones cuando la recuperación no encuentra nada.
- **Olvidar el control de acceso.** Una base de conocimiento puede exponer todos los documentos que indexó. Indexe solo lo que los usuarios pueden ver, o filtre por metadatos.
:::

:::exam-lens Enfoque del examen
- Definir RAG y explicar cómo fundamenta las respuestas en los datos de la empresa.
- Describir Amazon Bedrock Knowledge Bases y sus usos de negocio.
- Identificar los almacenes vectoriales de AWS: OpenSearch Service, Aurora y RDS para PostgreSQL (pgvector), Neptune Analytics, y otros que admite Knowledge Bases.
- Comparar RAG con el ajuste fino en actualidad, citas y costo.
:::

## Resumen

- RAG recupera pasajes relevantes, los añade al prompt, y el modelo responde a partir de ellos.
- La ingestión analiza, fragmenta, calcula embeddings y almacena los documentos; las consultas calculan el embedding de la pregunta y buscan por similitud.
- Bedrock Knowledge Bases gestiona todo el flujo de RAG y devuelve citas.
- OpenSearch, Aurora o RDS con pgvector, Neptune Analytics y S3 Vectors pueden almacenar embeddings.
- Use RAG para el conocimiento que cambia o es privado; ajuste el modelo para el comportamiento.
