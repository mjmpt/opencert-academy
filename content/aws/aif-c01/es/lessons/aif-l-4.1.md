---
id: aif-l-4.1
exam: aif-c01
lang: es
title: "IA responsable: características, herramientas, riesgos legales, conjuntos de datos y sesgo"
summary: "Las características de la IA responsable (sesgo, equidad, inclusión, robustez, seguridad, veracidad), las herramientas que ayudan a aplicarlas como Amazon Bedrock Guardrails, la elección sostenible de modelos, los riesgos legales de la IA generativa, las características de los conjuntos de datos, el sesgo y la varianza, y cómo vigilar el sesgo."
---

## Escenario

Una plataforma de contratación usa ML para ordenar a los candidatos a un empleo y un asistente de IA generativa para redactar comentarios a los candidatos que no pasaron a la lista corta. Una periodista se pone en contacto con la empresa con un análisis: los candidatos mayores de 50 años aparecen con mucha menos frecuencia en los primeros puestos, y una candidata rechazada recibió un comentario que mencionaba una "falta de titulación reciente", algo que no figuraba en su solicitud. El director de riesgos abre un incidente y pide al responsable de IA una revisión completa de IA responsable: qué salió mal, cuál es la exposición legal y qué controles necesita la plataforma.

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

## Errores comunes

- **Quitar el atributo protegido y detenerse ahí.** Los proxies, como el código postal o el año de titulación, pueden transmitir el mismo sesgo.
- **Usar decisiones humanas pasadas como etiquetas sin comprobarlas.** El modelo aprende el sesgo antiguo.
- **Medir solo la exactitud global.** Calcula las métricas por subgrupo.
- **Confiar en los prompts para la seguridad.** Usa los filtros de Guardrails y las comprobaciones de fundamentación, además de la revisión humana para las salidas de alto impacto.
- **Ignorar el tamaño del modelo y la energía.** Un modelo más pequeño que cubre la necesidad es la opción más responsable.

## Enfoque del examen

- Definir sesgo, equidad, inclusión, robustez, seguridad y veracidad.
- Identificar herramientas como Amazon Bedrock Guardrails, SageMaker Clarify y A2I, y lo que hace cada una.
- Reconocer los riesgos legales de la IA generativa: reclamaciones de propiedad intelectual, salidas sesgadas, pérdida de confianza, riesgo para el usuario final y alucinaciones.
- Describir las buenas características de los conjuntos de datos y los efectos del sesgo y la varianza en los grupos.
- Describir formas de detectar y vigilar el sesgo: análisis de la calidad de las etiquetas, auditorías humanas y análisis por subgrupos.

## Resumen

- La IA responsable abarca la equidad, la inclusión, la robustez, la seguridad, la veracidad y más.
- Bedrock Guardrails filtra el contenido dañino, los temas denegados y los datos personales, y comprueba la fundamentación.
- Los conjuntos de datos deben ser diversos, curados, equilibrados y representativos.
- Los errores de sesgo y de varianza pueden afectar más a algunos grupos; el análisis por subgrupos lo revela.
- Los riesgos legales incluyen reclamaciones de propiedad intelectual, discriminación y daños por alucinaciones; la revisión humana los limita.
