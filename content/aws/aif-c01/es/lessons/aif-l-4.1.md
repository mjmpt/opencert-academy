---
id: aif-l-4.1
exam: aif-c01
exam_version: exam guide revision 1.2 (2026-10-29)
objective_ids:
- aif-4.1
lang: es
title: 'IA responsable: características, herramientas, riesgos legales, conjuntos de datos y sesgo'
summary: Las características de la IA responsable (sesgo, equidad, inclusión, robustez, seguridad, veracidad), las herramientas que ayudan a aplicarlas
  como Amazon Bedrock Guardrails, la elección sostenible de modelos, los riesgos legales de la IA generativa, las características de los conjuntos
  de datos, el sesgo y la varianza, y cómo vigilar el sesgo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails
  checked: 2026-11-24
  expect:
  - guardrails
  - denied topics
  - sensitive information filters
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/clarify-configure-processing-jobs.html
  title: SageMaker Clarify processing jobs (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - clarify
- url: https://docs.aws.amazon.com/sagemaker/latest/dg/a2i-use-augmented-ai-a2i-human-review-loops.html
  title: Amazon Augmented AI for human review (Amazon SageMaker AI)
  checked: 2026-11-24
  expect:
  - human review
- url: https://docs.aws.amazon.com/aws-certification/latest/ai-practitioner-01/ai-practitioner-01-domain4.html
  title: AIF-C01 exam guide, Domain 4 (AWS)
  checked: 2026-11-24
  expect:
  - veracity
  - subgroup analysis
- url: https://docs.aws.amazon.com/wellarchitected/latest/sustainability-pillar/sustainability-pillar.html
  title: Sustainability Pillar (AWS Well-Architected)
  checked: 2026-11-24
  expect:
  - sustainability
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
Una plataforma de contratación usa ML para ordenar a los candidatos a un empleo y un asistente de IA generativa para redactar comentarios a los candidatos que no pasaron a la lista corta. Una periodista se pone en contacto con la empresa con un análisis: los candidatos mayores de 50 años aparecen con mucha menos frecuencia en los primeros puestos, y una candidata rechazada recibió un comentario que mencionaba una "falta de titulación reciente", algo que no figuraba en su solicitud. El director de riesgos abre un incidente y pide al responsable de IA una revisión completa de IA responsable: qué salió mal, cuál es la exposición legal y qué controles necesita la plataforma.
:::

## Lo que necesita saber
### Características de la IA responsable

La guía del examen enumera las características que hay que conocer:

- **Sesgo**: desviación sistemática en los datos o en la salida del modelo que perjudica a algunas personas o casos.
- **Equidad**: los resultados no perjudican a grupos (por ejemplo por edad, género o etnia) sin una razón válida y relacionada con el empleo.
- **Inclusión**: el sistema funciona para toda la gama de personas que lo usan: idiomas, capacidades, acentos, orígenes.
- **Robustez**: el sistema sigue funcionando correctamente cuando las entradas son ruidosas, inusuales o ligeramente modificadas, y resiste la manipulación.
- **Seguridad**: el sistema evita salidas dañinas y acciones dañinas.
- **Veracidad**: las salidas son verdaderas y exactas; el sistema no inventa hechos.

Otras dimensiones que suelen enumerarse junto a estas son la explicabilidad, la transparencia, la privacidad y la seguridad, la gobernanza y la controlabilidad.

### Herramientas que ayudan

- **Amazon Bedrock Guardrails** aplica salvaguardas configurables a los prompts y a las respuestas: filtros de contenido (odio, insultos, sexual, violencia, mala conducta, ataque por prompt), temas denegados, filtros de palabras, filtros de información sensible (bloquear o enmascarar datos personales), comprobaciones de fundamentación contextual (detectar respuestas no fundamentadas o irrelevantes) y comprobaciones de razonamiento automatizado. Puede aplicarse durante la invocación del modelo o mediante la API ApplyGuardrail.
- **Amazon SageMaker Clarify** detecta sesgos en los datos y en los modelos y explica las predicciones con atribuciones de características. AWS indica que Clarify ya no está abierto a nuevos clientes; los clientes existentes siguen usándolo.
- **Amazon Augmented AI (Amazon A2I)** añade flujos de revisión humana para predicciones de baja confianza o sensibles.
- **Las evaluaciones de Amazon Bedrock** pueden incluir métricas como la toxicidad y la robustez en la evaluación de modelos.

### Selección responsable de modelos

Elegir un modelo también es una decisión de responsabilidad. Considere el **impacto ambiental y la sostenibilidad**: los modelos grandes consumen más energía al entrenar y al ejecutarse. Si un modelo más pequeño cumple el listón de calidad, use menos recursos por solicitud. El Pilar de Sostenibilidad de AWS Well-Architected recomienda ajustar el tamaño de los recursos y usar los servicios administrados de forma eficiente. Considere también la documentación del proveedor sobre sus datos de entrenamiento, sus pruebas de seguridad y sus licencias.

### Riesgos legales de la IA generativa

| Riesgo | Ejemplo |
|---|---|
| Reclamaciones por infracción de propiedad intelectual | Texto o imágenes generados demasiado parecidos a obras protegidas por derechos de autor |
| Salidas del modelo con sesgo | Comentarios o decisiones que discriminan a un grupo protegido |
| Pérdida de la confianza de los clientes | Informes públicos sobre salidas injustas o equivocadas |
| Riesgo para el usuario final | Los usuarios actúan con consejos erróneos y sufren un daño |
| Alucinaciones | Afirmaciones falsas sobre personas o hechos reales, que pueden ser difamatorias o engañosas |

### Características de los buenos conjuntos de datos

- **Inclusión y diversidad**: los datos cubren los grupos y las situaciones que el modelo va a encontrar.
- **Fuentes de datos curadas**: orígenes conocidos y fiables con una recopilación documentada.
- **Conjuntos equilibrados**: ningún grupo o clase es tan raro que el modelo aprenda poco de él, ni tan dominante que sesgue los resultados.
- **Representativos del mundo real**, y no simplemente una copia de decisiones pasadas que ya estaban sesgadas.

### Sesgo y varianza

- **Sesgo alto** (en el sentido estadístico) significa que el modelo es demasiado simple y subajusta: es inexacto para todos, y a menudo peor para patrones minoritarios que nunca aprendió.
- **Varianza alta** significa que el modelo es demasiado sensible a los datos de entrenamiento y sobreajusta: funciona bien con los datos de entrenamiento y mal con datos nuevos.
- Ambos pueden **afectar a los grupos demográficos** de forma distinta. Un modelo entrenado sobre todo con un grupo puede ser exacto en conjunto e inexacto para los demás.

### Detectar y vigilar el sesgo, la fiabilidad y la veracidad

- **Analizar la calidad de las etiquetas**: comprobar si las etiquetas codifican sesgos humanos pasados, como decisiones de contratación históricas.
- **Auditorías humanas**: expertos revisan muestras de decisiones y de salidas de forma programada.
- **Análisis por subgrupos**: calcular las métricas (tasa de selección, precisión, recall) por separado para cada grupo y compararlas.
- **Monitorización en producción**: seguir la deriva de estas métricas por subgrupo a lo largo del tiempo.

## Cómo funciona en la práctica

Las conclusiones y las acciones salen de la revisión del responsable de IA.

```text
Revisión de IA responsable: incidente RISK-219

Hallazgo 1: modelo de clasificación
  Análisis por subgrupos (últimos 6 meses, 48.000 candidatos)
  Grupo de edad    Candidatos  Preseleccionados  Tasa de selección
  Menos de 30        14.200        2.130           15,0%
  De 30 a 49         25.600        3.580           14,0%
  50 o más            8.200          490            6,0%
  Proporción 50+ frente al grupo más alto: 6,0 / 15,0 = 0,40 (muy por debajo de la paridad)
  Causa raíz: etiquetas = preselecciones pasadas de reclutadores; característica "años desde la titulación"
  Acción: eliminar las características que hacen de proxy de la edad, reentrenar con etiquetas relacionadas con el puesto,
          recalcular las métricas por subgrupo antes de publicar, auditoría humana trimestral

Hallazgo 2: asistente de comentarios
  Se inventó "falta de titulación reciente" (no figura en la solicitud)
  Acción: fundamentar los comentarios solo en los criterios puntuados que se pasan al prompt
          Bedrock Guardrails: comprobación de fundamentación contextual en las respuestas,
          tema denegado "edad, género, etnia, salud",
          filtro de información sensible que enmascara los datos personales en los registros
          A2I: revisión humana de todos los comentarios durante la remediación de 60 días

Hallazgo 3: exposición legal
  Posible reclamación por discriminación, pérdida de confianza de los clientes
  Acción: revisión jurídica, notificar a los clientes afectados, publicar una declaración de equidad
```

### Por qué importan los proxies

El modelo nunca vio una columna de "edad". Aprendió la edad a partir de "años desde la titulación", que está correlacionada con ella. Quitar un atributo protegido no basta; también hay que encontrar y probar los proxies. El análisis por subgrupos fue lo que reveló el problema.

### Comprobar la corrección

Tras el reentrenamiento, el equipo vuelve a ejecutar el análisis por subgrupos sobre un conjunto reservado antes de publicar. La puerta de publicación exige que las tasas de selección entre grupos de edad estén dentro de un rango acordado, y que la precisión por grupo sea similar, para que la corrección no se limite a preseleccionar más personas al azar.

### Revisión guiada de subgrupos

Una revisión de IA responsable comienza por indicar qué decisión respalda el sistema, quiénes pueden verse afectados y qué evidencia existe para cada etapa. Es posible que un modelo de clasificación no tome la decisión final de contratación, pero su posición puede influir en las solicitudes que lee un reclutador. Un asistente de redacción quizá no seleccione candidatos, pero los comentarios inventados pueden dañar la reputación de una persona y generar riesgos legales. Por eso, la revisión debe incluir tanto la clasificación automatizada como las comunicaciones generadas. Para cada etapa, registre su responsable, uso previsto, población afectada, datos de entrada, resultado y control humano. No considere que una persona dentro del proceso sea una salvaguarda completa, salvo que pueda ver la evidencia, tenga tiempo para cuestionarla y pueda anular el resultado sin recibir una penalización.

Use un conjunto de evaluación reservado que se parezca a la población y a las condiciones operativas previstas en producción. Informe conjuntamente el rendimiento general y los resultados por subgrupo. La tasa de selección puede mostrar si los grupos pasan a la siguiente etapa con distintas frecuencias; la precisión y la exhaustividad ayudan a mostrar qué ocurre después de seleccionar o descartar a un grupo. Una sola cifra de exactitud general puede ocultar diferencias entre grupos, sobre todo cuando uno domina la muestra. Compruebe el tamaño de la muestra y la incertidumbre antes de comparar grupos pequeños. Si los resultados son inestables, recopile datos representativos o use una vía prudente de revisión humana, en vez de afirmar que una métrica ruidosa demuestra equidad.

La revisión del conjunto de datos debe examinar tanto las etiquetas como las características. Los resultados históricos pueden codificar preferencias humanas anteriores, mientras que los campos aparentemente neutrales pueden funcionar como sustitutos de características protegidas. Quitar una columna protegida no elimina todas las señales correlacionadas. Pregunte cómo se recopiló cada característica, si se relaciona con el puesto y si se aprobó su uso para la decisión. Revise los valores faltantes y la cobertura por grupo. Un modelo entrenado con personas seleccionadas anteriormente puede aportar menos información sobre quienes quedaron excluidos por el proceso previo. Mantenga la procedencia de los datos y la justificación de las etiquetas junto con el registro de evaluación, para que quienes revisen después puedan distinguir un problema del modelo de uno de los datos de origen.

La supervisión en producción debe reutilizar las medidas relevantes por subgrupo de la evaluación y asignar a alguien la investigación. Compare datos equivalentes a lo largo del tiempo, anote los cambios en el grupo de solicitantes o en el proceso y documente la respuesta que se aplicará al superar un límite acordado. Un hallazgo no demuestra automáticamente que haya discriminación, pero sí requiere análisis. La respuesta puede incluir pausar una etapa automatizada, comprobar si cambió una característica o etiqueta, revisar una muestra con personal cualificado y consultar al equipo legal o de cumplimiento. Conserve la versión afectada del modelo y la evidencia de la decisión para que el equipo pueda reproducir lo ocurrido. Si el problema implica texto generado, conserve las entradas de la instrucción y los campos de origen necesarios para la revisión, de acuerdo con la política de privacidad, y no exponga datos personales innecesarios en registros de acceso amplio.

El registro de publicación también debe identificar qué salvaguardas y pasos de revisión estaban activos para esa versión exacta. Un filtro de contenido puede reducir ciertos resultados dañinos o sensibles, y una comprobación de fundamentación puede señalar texto que no respalda la evidencia proporcionada, pero ninguno demuestra que una clasificación sea equitativa. Mantenga sus resultados junto a las medidas por subgrupo, en vez de combinarlos en una sola puntuación de «responsabilidad». Si un candidato impugna los comentarios, conserve los criterios de origen, el texto generado y el resultado de la revisión en el registro aprobado, para que el equipo determine si el sistema introdujo una afirmación falsa. Limite el acceso a ese registro porque puede contener información de solicitantes.

:::predict Un modelo de contratación reentrenado tiene una exactitud general similar a la de su predecesor, pero la revisión con datos reservados muestra menor precisión para solicitantes mayores de 50 años, mientras que las tasas de selección son más parecidas entre grupos. ¿Se cumple el criterio para publicar y qué debe hacer después el equipo de revisión?
No. Una exactitud general similar y un mejor equilibrio en las tasas de selección no demuestran que el modelo actualizado cumpla todos los criterios acordados de calidad por grupo. Examine el tamaño de la muestra del grupo afectado, las etiquetas, los efectos de las características y los tipos de error; compare el resultado con la versión anterior usando los mismos datos reservados, e involucre al responsable del modelo y al personal de revisión pertinente antes de publicarlo. Mantenga pausada la clasificación automatizada o bajo la vía aprobada de revisión humana hasta entender la diferencia y cumplir los criterios de publicación. Registre la decisión y la evidencia, en vez de describir una métrica como prueba de equidad.
:::

:::warning Errores comunes
- **Quitar el atributo protegido y detenerse ahí.** Los proxies, como el código postal o el año de titulación, pueden transmitir el mismo sesgo.
- **Usar decisiones humanas pasadas como etiquetas sin comprobarlas.** El modelo aprende el sesgo antiguo.
- **Medir solo la exactitud global.** Calcula las métricas por subgrupo.
- **Confiar en los prompts para la seguridad.** Usa los filtros de Guardrails y las comprobaciones de fundamentación, además de la revisión humana para las salidas de alto impacto.
- **Ignorar el tamaño del modelo y la energía.** Un modelo más pequeño que cubre la necesidad es la opción más responsable.
:::

:::exam-lens Enfoque del examen
- Definir sesgo, equidad, inclusión, robustez, seguridad y veracidad.
- Identificar herramientas como Amazon Bedrock Guardrails, SageMaker Clarify y A2I, y lo que hace cada una.
- Reconocer los riesgos legales de la IA generativa: reclamaciones de propiedad intelectual, salidas sesgadas, pérdida de confianza, riesgo para el usuario final y alucinaciones.
- Describir las buenas características de los conjuntos de datos y los efectos del sesgo y la varianza en los grupos.
- Describir formas de detectar y vigilar el sesgo: análisis de la calidad de las etiquetas, auditorías humanas y análisis por subgrupos.
:::

## Resumen

- La IA responsable abarca la equidad, la inclusión, la robustez, la seguridad, la veracidad y más.
- Bedrock Guardrails filtra el contenido dañino, los temas denegados y los datos personales, y comprueba la fundamentación.
- Los conjuntos de datos deben ser diversos, curados, equilibrados y representativos.
- Los errores de sesgo y de varianza pueden afectar más a algunos grupos; el análisis por subgrupos lo revela.
- Los riesgos legales incluyen reclamaciones de propiedad intelectual, discriminación y daños por alucinaciones; la revisión humana los limita.
