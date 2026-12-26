---
id: aif-l-5.1b
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-5.1
lang: es
title: 'Ingeniería de datos segura, linaje de datos y fundamentación: procedencia, privacidad y control de alucinaciones'
summary: Cómo documentar de dónde vienen los datos de IA (linaje, catalogación, citas de fuentes, model cards), las buenas prácticas de ingeniería
  de datos segura (calidad, tecnologías de mejora de la privacidad, control de acceso, integridad), y cómo detectar alucinaciones y fundamentar
  las salidas con RAG, validación y puntuaciones de confianza.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/glue/latest/dg/catalog-and-crawler.html
  title: AWS Glue Data Catalog
  checked: 2026-11-24
  expect:
  - data catalog
- url: https://docs.aws.amazon.com/lake-formation/latest/dg/what-is-lake-formation.html
  title: What is AWS Lake Formation?
  checked: 2026-11-24
  expect:
  - lake formation
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html
  title: Amazon SageMaker Model Cards
  checked: 2026-11-24
  expect:
  - model cards
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails-contextual-grounding-check.html
  title: Contextual grounding check (Amazon Bedrock Guardrails)
  checked: 2026-11-24
  expect:
  - contextual grounding
  - grounding score
- url: https://docs.aws.amazon.com/comprehend/latest/dg/how-pii.html
  title: Detecting PII entities (Amazon Comprehend)
  checked: 2026-11-24
  expect:
  - pii
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain5.html
  title: AIF-C01 exam guide, Domain 5 (AWS)
  checked: 2026-11-24
  expect:
  - data lineage
  - confidence scoring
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
El asistente de investigación interno de una empresa farmacéutica responde preguntas de los científicos a partir de informes de estudios y artículos publicados. Un auditor que se prepara para una inspección regulatoria hace tres preguntas que el equipo no puede contestar: "¿De qué documentos se construyó la base de conocimiento de este modelo, y quién los aprobó? ¿Cómo saben que nadie modificó un informe de estudio después de su aprobación? Y cuando el asistente da una cifra de dosis, ¿cómo saben que no se la ha inventado?" El responsable de la plataforma de datos tiene un mes para poner en marcha controles de procedencia, protección de datos y fundamentación.
:::

## Lo que necesita saber
### Citas de fuentes y documentación del origen de los datos

- El **linaje de datos** registra de dónde proceden los datos, cada transformación aplicada y adónde fueron: informe de estudio bruto -> texto analizado -> fragmentos -> embeddings -> base de conocimiento. El linaje permite rastrear una respuesta hasta su fuente y encontrar todo lo afectado si una fuente resulta errónea.
- La **catalogación de datos** mantiene un inventario de conjuntos de datos con su esquema, responsable, clasificación y ubicación. **AWS Glue Data Catalog** almacena metadatos sobre los datos de Amazon S3 y de otros almacenes; **AWS Lake Formation** añade permisos centralizados y de grano fino por encima.
- Las **citas de fuentes** en las respuestas de RAG muestran qué documentos y pasajes respaldan cada afirmación, para que los usuarios puedan comprobarlos. Amazon Bedrock Knowledge Bases devuelve citas junto con las respuestas generadas.
- Las **Amazon SageMaker Model Cards** documentan las fuentes de datos de entrenamiento de un modelo, su uso previsto y su evaluación, lo que vincula el modelo con su linaje de datos.

### Buenas prácticas de ingeniería de datos segura

- **Evaluar la calidad de los datos**: comprobar la completitud, la exactitud, los duplicados y la actualidad antes de usar los datos para el entrenamiento o la recuperación. Los datos malos producen salidas malas y a veces dañinas.
- **Tecnologías de mejora de la privacidad**: reducir la exposición de los datos personales manteniendo los datos útiles. Ejemplos: enmascarar o redactar la PII (Amazon Comprehend puede detectar entidades PII; Amazon Macie encuentra datos sensibles en S3), la tokenización o la seudonimización, la agregación y la privacidad diferencial.
- **Control de acceso a los datos**: mínimo privilegio sobre buckets, catálogos y almacenes vectoriales; roles separados para la ingestión, el entrenamiento y la consulta; permisos de grano fino con Lake Formation.
- **Integridad de los datos**: asegurar que los datos no se alteren sin detección. Use versionado, sumas de comprobación o hashes registrados en la aprobación, almacenamiento de escritura única cuando sea necesario (como S3 Object Lock) y registros de auditoría de los cambios.

### Detección de alucinaciones y fundamentación

Una **alucinación** es una salida fluida que no está respaldada por hechos ni por fuentes. Técnicas para reducirlas y detectarlas:

| Técnica | Cómo funciona |
|---|---|
| Fundamentación RAG | Recuperar pasajes de confianza e indicar al modelo que responda solo a partir de ellos, con citas |
| Comprobación de fundamentación contextual (Bedrock Guardrails) | Puntúa cada respuesta por fundamentación (respaldada por la fuente) y relevancia (responde la consulta); las respuestas por debajo de sus umbrales se bloquean o se marcan |
| Comprobaciones de razonamiento automatizado (Bedrock Guardrails) | Valida las respuestas frente a un conjunto de reglas lógicas y resalta las afirmaciones sin respaldo |
| Validación de la salida | Código que comprueba la respuesta: las cifras coinciden con la fuente, existen los campos obligatorios, el formato es válido |
| Puntuación de confianza | Usar puntuaciones (de fundamentación, de similitud en la recuperación) para decidir si responder, añadir una advertencia o derivar a una persona |
| Revisión humana | Los expertos revisan las respuestas de alto riesgo antes de usarlas |

Los umbrales de la comprobación de fundamentación van de 0 a 0,99. Un umbral más alto bloquea más contenido sin fundamento, pero también puede bloquear algunas respuestas aceptables, así que ajústelo con ejemplos reales.

### Quién es responsable de cada control

Los controles de procedencia y de fundamentación fallan cuando nadie es responsable de ellos. Asigne un responsable a cada uno: el equipo de calidad es responsable de la aprobación de documentos y del registro de aprobación; el equipo de la plataforma de datos, del catálogo, de la configuración de Object Lock y de las comprobaciones de hash; el equipo de seguridad, de los hallazgos de Macie y de las revisiones de acceso; y el equipo de la aplicación, de los umbrales de las barreras de protección y del validador de salidas. Cada responsable informa de las excepciones con una periodicidad fija, por ejemplo un resumen semanal de los archivos en cuarentena, las discrepancias de hash y las respuestas bloqueadas. Las respuestas bloqueadas merecen lectura: un pico puede indicar un documento que falta, un ajuste de fragmentación incorrecto o un tipo nuevo de pregunta que el corpus no cubre.

## Cómo funciona en la práctica

El responsable de la plataforma de datos implanta los controles.

```text
Asistente de investigación: controles de procedencia y fundamentación (AUD-512)

Linaje y catálogo
  s3://rd-approved-docs/ : solo documentos con aprobación de calidad
  Cada documento: archivo de metadatos (doc_id, study_id, version, approver, approved_date, sha256)
  La tabla "approved_docs" de Glue Data Catalog enumera todos los archivos con responsable y clasificación
  Lake Formation: los científicos leen el catálogo; solo el rol de calidad puede escribir en el prefijo aprobado
  La model card del asistente enumera la base de conocimiento, las fuentes de datos y la programación de sincronización

Integridad
  S3 Versioning + Object Lock (modo de cumplimiento) en el prefijo aprobado
  Un trabajo nocturno recalcula el sha256 y lo compara con el registro de aprobación -> alerta si no coincide

Privacidad
  Datos a nivel de paciente excluidos del corpus; escaneo de Macie en cada nueva subida
  Detección de PII de Comprehend sobre el texto analizado; cualquier coincidencia -> cuarentena para revisión

Fundamentación
  Base de conocimiento de Bedrock con citas (doc_id, versión, página)
  Fundamentación contextual de Guardrails: umbral de fundamentación 0,85, relevancia 0,7
  Validador de salida: cada cifra de la respuesta debe aparecer en un fragmento citado
  Si falla la fundamentación o no se encuentra fuente -> "Ninguna fuente aprobada responde esta pregunta."
```

### Lo que ve el auditor en una respuesta

```text
Pregunta: ¿dosis diaria máxima probada en el estudio RX-221 fase II?
Respuesta: La dosis diaria más alta probada fue el valor de la tabla 4 del informe de RX-221
           fase II (versión 3), página 37. [doc RX221-P2-CSR v3, p.37]
Puntuación de fundamentación 0,94, relevancia 0,91 -> aprobada
Validador: cifra encontrada en el fragmento citado -> aprobada
Linaje: RX221-P2-CSR v3, aprobado por calidad el 2026-05-02, sha256 coincide con el registro de aprobación
```

Las tres preguntas del auditor tienen ahora pruebas: el catálogo y la model card muestran qué documentos se usaron y quién los aprobó; Object Lock y las comprobaciones de hash muestran que los documentos no se alteraron; las citas, las puntuaciones de fundamentación y el validador muestran que la cifra procede de la fuente aprobada.

### Revisión guiada de la procedencia de una respuesta sobre dosis

Un registro útil de respuestas vincula la pregunta del usuario con la fuente aprobada exacta, no solo con el nombre de una base de conocimientos. Un científico debe poder ver qué informe y versión respaldan una afirmación, mientras que el equipo de la plataforma puede rastrear el informe durante el análisis, la división en fragmentos, la generación de embeddings, la indexación y la recuperación. Mantenga en los metadatos un identificador de documento y una versión estables para que una cita siga distinguiéndose después de una nueva carga. Registre junto con la fuente al responsable que la aprobó, la fecha, la clasificación y la referencia de integridad. Si se sustituye una fuente, el flujo de trabajo debe mostrar cuándo se incorporó la nueva versión al índice y cuándo dejó la versión anterior de ser apta para la recuperación.

Los controles de ingeniería de datos protegen tanto la ciencia como la privacidad. Valide el tipo de documento, los campos obligatorios, los duplicados y la vigencia antes de incorporarlo. Separe el archivo original aprobado del texto derivado y los embeddings para que una persona revisora pueda reproducir el proceso. Limite el acceso de escritura al prefijo aprobado y conceda a los roles de consulta solo los permisos de lectura que necesiten. Si los informes contienen datos a nivel de paciente que están fuera del corpus previsto para el asistente, póngalos en cuarentena o exclúyalos antes de indexarlos. Una entrada del catálogo de datos debe indicar al responsable, la clasificación, la ubicación y el uso permitido. Los hashes y el almacenamiento inmutable pueden ayudar a detectar una edición no aprobada, pero que un hash coincida solo demuestra igualdad con el archivo registrado, no que la fuente sea científicamente correcta.

La fundamentación se basa en una cadena de verificaciones. La recuperación debe devolver pasajes fiables con referencias a las fuentes. Una comprobación contextual de fundamentación puede comparar una respuesta con esos pasajes, mientras que un validador de salida puede verificar el formato obligatorio y si una afirmación numérica aparece en un fragmento citado. Estas comprobaciones cubren distintos tipos de fallos. Una puntuación alta de similitud no demuestra que se haya recuperado la versión correcta del documento, y que un número aparezca en un pasaje no demuestra que ese pasaje respalde la oración que lo rodea. La revisión humana sigue siendo importante para las respuestas de alto riesgo, especialmente cuando la fuente es ambigua o un valor podría confundirse con una recomendación.

Los umbrales deben ajustarse con ejemplos reales que gestione el equipo de la aplicación. Para cada pregunta representativa, registre la fuente esperada, la respuesta aceptable, la cita, la puntuación de fundamentación, la puntuación de pertinencia, el resultado del validador y si una persona debe revisarla. Incluya casos sin fuente, versiones obsoletas, documentos contradictorios, valores con formato incorrecto y textos que parezcan una respuesta pero carezcan de respaldo. Un umbral bajo puede dejar pasar resultados con poca fundamentación; uno demasiado alto puede bloquear respuestas aceptables. El sistema debe indicar claramente cuando no hay evidencia aprobada disponible, en vez de completar la respuesta con lo que recuerda el modelo.

Trate las respuestas bloqueadas como evidencia operativa. Un aumento en la tasa de bloqueos puede indicar que faltan fuentes, que los fragmentos están mal formados, que los permisos excluyen el material adecuado o que los usuarios hacen un nuevo tipo de pregunta. Asigne responsables para investigar estos patrones y publique un resumen de excepciones con una periodicidad definida. Conserve la pregunta y los metadatos de diagnóstico necesarios, pero reduzca al mínimo el contenido sensible de las instrucciones en los registros. Los equipos de plataforma de datos, seguridad, QA y aplicación deben saber qué control mantiene cada uno y cómo se escala una comprobación fallida.

La ficha del modelo complementa la trazabilidad de las fuentes, pero no la sustituye. Puede indicar la base de conocimientos, los tipos de fuentes de datos, el uso previsto, los resultados de evaluación y las limitaciones conocidas. El catálogo y los registros de documentos identifican los archivos y responsables concretos. Vincule estos registros mediante identificadores estables y haga visible el calendario de sincronización. Cuando se retire o corrija un informe, el responsable debe poder identificar qué fragmentos indexados y respuestas anteriores podrían verse afectados. Un registro de cambios y un proceso repetible de reindexación permiten al equipo determinar el alcance y verificar que el material corregido sea la única versión apta.

:::predict Un científico solicita una cifra de dosis. La puntuación de fundamentación de la respuesta es 0.89, superior al umbral configurado de 0.85, pero la comprobación de integridad del informe de estudio citado no coincide con su registro de aprobación. ¿Debe mostrar el asistente la respuesta?
No. Una puntuación de fundamentación aprobatoria no demuestra que la fuente citada sea el informe aprobado y sin cambios. Ponga en cuarentena o retire de la recuperación la fuente cuya integridad no coincide, conserve la evidencia de la discrepancia y pida al responsable del documento que verifique la versión aprobada antes de volver a incorporarla. El asistente debe ocultar la cifra hasta que pueda citar una fuente apta y superar las comprobaciones de integridad y salida. Registre la decisión y vuelva a probar la respuesta con la versión corregida.
:::

```oca-lab
{
  "id": "aif-c01-provenance-grounding-review",
  "type": "branch",
  "title": "Verificar la integridad de la fuente y el respaldo de la afirmación",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El asistente cita el informe de estudio v2 para responder sobre una dosis, pero el catálogo indica que v2 se retiró y que v3 está aprobada. ¿Qué debe hacer el responsable de datos?",
      "choices": [
        {
          "label": "Ocultar la respuesta, conservar la evidencia de la discrepancia entre versiones y habilitar únicamente el informe aprobado después de una sincronización verificada.",
          "verdict": "best",
          "outcome": "El asistente deja de basarse en una fuente retirada mientras el responsable corrige y verifica la versión indexada.",
          "explain": "Citar un informe retirado no constituye una vía de evidencia aprobada. Confirme el registro del documento, retire o ponga en cuarentena la versión obsoleta, sincronice la fuente aprobada y vuelva a probar antes de presentar la afirmación.",
          "next": "second"
        },
        {
          "label": "Conservar la respuesta porque incluye una cita y superó la puntuación de fundamentación.",
          "verdict": "avoid",
          "outcome": "La respuesta sigue basándose en una fuente que ya no está aprobada.",
          "explain": "Una puntuación y una cita no prevalecen sobre el estado del catálogo ni sobre la comprobación de integridad de la fuente. Confirme cuál es la versión apta antes de permitir su recuperación."
        }
      ]
    },
    "second": {
      "prompt": "Después de indexar la versión aprobada, aparece un número en el pasaje citado, pero el texto que lo rodea describe una condición de estudio distinta. ¿Qué comprobación debe determinar si se puede publicar la respuesta?",
      "choices": [
        {
          "label": "Publicarla porque el validador de salida encontró el número en el pasaje.",
          "verdict": "avoid",
          "outcome": "Un número coincidente aún podría estar asociado a una condición o afirmación equivocada.",
          "explain": "La presencia de un valor es una comprobación de formato o de evidencia, no una prueba de que el pasaje respalde la oración. Revise el contexto que lo rodea y la fuente clínica pertinente."
        },
        {
          "label": "Verifique que el contexto citado respalde la afirmación exacta y derive la respuesta de alto riesgo a una persona cualificada si sigue siendo ambigua.",
          "verdict": "best",
          "outcome": "La respuesta se evalúa por su significado y contexto antes de que pueda influir en el trabajo científico.",
          "explain": "La fundamentación y la validación de salida cubren distintos tipos de fallos. Una persona revisora cualificada debe resolver la ambigüedad, en vez de considerar que un número coincidente basta como respaldo."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **No tener linaje desde la respuesta hasta la fuente.** Sin él no puede demostrar de dónde viene un dato ni corregir todas las salidas afectadas.
- **Suponer que RAG elimina las alucinaciones.** Las reduce; añada comprobaciones de fundamentación y validación.
- **Fijar umbrales de fundamentación sin probarlos.** Demasiado bajos dejan pasar errores; demasiado altos bloquean respuestas buenas.
- **Copiar datos sensibles a conjuntos de entrenamiento "de forma temporal".** Aplica enmascaramiento y control de acceso antes de que los datos salgan de su almacén gobernado.
- **Documentos fuente modificables.** Si los documentos aprobados pueden cambiar en silencio, cada respuesta construida sobre ellos queda en duda.
:::

:::exam-lens Enfoque del examen
- Describir el linaje de datos, la catalogación de datos, las citas de fuentes y las model cards para documentar el origen de los datos.
- Aplicar prácticas de ingeniería de datos segura: comprobaciones de calidad, tecnologías de mejora de la privacidad, control de acceso e integridad.
- Explicar la detección de alucinaciones y la fundamentación: fundamentación RAG, comprobaciones de fundamentación contextual, validación de salidas y puntuación de confianza.
:::

## Resumen

- El linaje y los catálogos muestran de dónde vienen los datos de IA y cómo se transformaron.
- Las citas y las model cards permiten a usuarios y auditores rastrear respuestas y modelos hasta sus fuentes.
- La ingeniería de datos segura abarca la calidad, las tecnologías de mejora de la privacidad, el acceso de mínimo privilegio y la integridad.
- La fundamentación RAG, las puntuaciones de fundamentación, la validación y la revisión humana reducen y detectan las alucinaciones.
- Ajuste los umbrales de fundamentación con ejemplos reales y derive las respuestas de baja confianza a personas.
