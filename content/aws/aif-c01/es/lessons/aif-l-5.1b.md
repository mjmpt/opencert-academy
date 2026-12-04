---
id: aif-l-5.1b
exam: aif-c01
lang: es
title: "Ingeniería de datos segura, linaje de datos y fundamentación: procedencia, privacidad y control de alucinaciones"
summary: "Cómo documentar de dónde vienen los datos de IA (linaje, catalogación, citas de fuentes, model cards), las buenas prácticas de ingeniería de datos segura (calidad, tecnologías de mejora de la privacidad, control de acceso, integridad), y cómo detectar alucinaciones y fundamentar las salidas con RAG, validación y puntuaciones de confianza."
---

## Escenario

El asistente de investigación interno de una empresa farmacéutica responde preguntas de los científicos a partir de informes de estudios y artículos publicados. Un auditor que se prepara para una inspección regulatoria hace tres preguntas que el equipo no puede contestar: "¿De qué documentos se construyó la base de conocimiento de este modelo, y quién los aprobó? ¿Cómo saben que nadie modificó un informe de estudio después de su aprobación? Y cuando el asistente da una cifra de dosis, ¿cómo saben que no se la ha inventado?" El responsable de la plataforma de datos tiene un mes para poner en marcha controles de procedencia, protección de datos y fundamentación.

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

## Errores comunes

- **No tener linaje desde la respuesta hasta la fuente.** Sin él no puede demostrar de dónde viene un dato ni corregir todas las salidas afectadas.
- **Suponer que RAG elimina las alucinaciones.** Las reduce; añada comprobaciones de fundamentación y validación.
- **Fijar umbrales de fundamentación sin probarlos.** Demasiado bajos dejan pasar errores; demasiado altos bloquean respuestas buenas.
- **Copiar datos sensibles a conjuntos de entrenamiento "de forma temporal".** Aplica enmascaramiento y control de acceso antes de que los datos salgan de su almacén gobernado.
- **Documentos fuente modificables.** Si los documentos aprobados pueden cambiar en silencio, cada respuesta construida sobre ellos queda en duda.

## Enfoque del examen

- Describir el linaje de datos, la catalogación de datos, las citas de fuentes y las model cards para documentar el origen de los datos.
- Aplicar prácticas de ingeniería de datos segura: comprobaciones de calidad, tecnologías de mejora de la privacidad, control de acceso e integridad.
- Explicar la detección de alucinaciones y la fundamentación: fundamentación RAG, comprobaciones de fundamentación contextual, validación de salidas y puntuación de confianza.

## Resumen

- El linaje y los catálogos muestran de dónde vienen los datos de IA y cómo se transformaron.
- Las citas y las model cards permiten a usuarios y auditores rastrear respuestas y modelos hasta sus fuentes.
- La ingeniería de datos segura abarca la calidad, las tecnologías de mejora de la privacidad, el acceso de mínimo privilegio y la integridad.
- La fundamentación RAG, las puntuaciones de fundamentación, la validación y la revisión humana reducen y detectan las alucinaciones.
- Ajuste los umbrales de fundamentación con ejemplos reales y derive las respuestas de baja confianza a personas.
