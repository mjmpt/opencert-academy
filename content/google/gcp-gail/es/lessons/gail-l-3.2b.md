---
id: gail-l-3.2b
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.2
lang: es
title: 'Prompting avanzado: razonamiento paso a paso, entradas multimodales e iteración de prompts'
summary: Mejora de la exactitud en tareas complejas con razonamiento paso a paso, diseño y resolución de problemas de prompts multimodales, combinación
  del razonamiento con llamadas a funciones e iteración sistemática de prompts.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/explain-reasoning
  title: Instruct the model to explain its reasoning
  checked: 2026-12-13
  expect:
  - Think step by step
  - thinking process
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/design-multimodal-prompts
  title: Design multimodal prompts
  checked: 2026-12-13
  expect:
  - multimodal inputs
  - Troubleshoot a multimodal prompt
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/tools/function-calling
  title: Introduction to function calling
  checked: 2026-12-13
  expect:
  - Multimodal function calling
  - thought signatures
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-design-strategies
  title: Overview of prompting strategies
  checked: 2026-12-13
  expect:
  - Prompt iteration strategies
  - Incorrect Chain of Thought
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/capabilities/content-generation-parameters
  title: Content generation parameters
  checked: 2026-12-13
  expect:
  - custom values for token sampling parameters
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
Una empresa de logística de almacenes puso a prueba un flujo de trabajo multimodal de Gemini para inspeccionar fotos de estanterías y señalar los SKU con poco stock para reabastecerlos. En las primeras pruebas, el modelo dio recuentos de stock erróneos, leyó mal las etiquetas de los palés y, en ocasiones, inventó cantidades de reabastecimiento cuando se le pedía revisar las imágenes de las estanterías y activar herramientas de inventario en un solo paso. El director de operaciones pregunta cómo corregir el prompt sin reentrenar un modelo, cómo diagnosticar si los fallos vienen de una lectura errónea de las imágenes o de un cálculo incorrecto, y cómo conectar de forma segura el razonamiento visual con las API de inventario externas.
:::

## Lo que necesita saber

### Cadena de pensamiento y razonamiento paso a paso

Para la lógica compleja, los problemas verbales o los textos ambiguos, pedir a un modelo una respuesta final directa suele producir predicciones superficiales o erróneas. El **prompting de cadena de pensamiento (CoT)** indica al modelo que explique su razonamiento paso a paso antes de dar la respuesta final. Recorrer los pasos intermedios mejora la exactitud y los matices, y permite a los revisores inspeccionar cómo llegó el modelo a su conclusión.

La documentación de Google Cloud destaca dos reglas prácticas para los prompts de razonamiento:

- **Separe el razonamiento de la respuesta final.** Pida al modelo una salida JSON o secciones delimitadas con XML (por ejemplo, un array `think` para los pasos intermedios y un campo `answer` para la conclusión final), de modo que las aplicaciones posteriores puedan analizar el veredicto con limpieza.
- **Mantenga el razonamiento antes de la conclusión final.** Evite el **orden incorrecto de la cadena de pensamiento (CoT)**, en el que los ejemplos few-shot muestran la respuesta final estructurada antes del razonamiento paso a paso. El modelo necesita generar primero sus tokens de razonamiento para que esos pasos informen la respuesta final.

Tenga en cuenta, además, que cuando se usan modelos con capacidades **Thinking** integradas, las instrucciones explícitas paso a paso a veces resultan innecesarias o menos eficaces que dejar que el Thinking nativo genere los pasos de razonamiento. Los equipos deben probar ambos enfoques con métricas de evaluación.

### Diseño y resolución de problemas de prompts multimodales

Los modelos Gemini aceptan **entradas multimodales**, como texto, imágenes, audio, vídeo y PDF. Como las entradas visuales y de audio contienen mucho detalle, los prompts poco especificados dan lugar a resúmenes genéricos o a datos omitidos. El diseño eficaz de prompts multimodales aplica cinco prácticas básicas:

- **Use instrucciones específicas.** En lugar de "describa esta imagen", indique al modelo exactamente qué campos debe extraer (como las horas y las ciudades de un panel de aeropuerto).
- **Añada ejemplos few-shot multimodales.** Muestre pares de imagen y salida de ejemplo para que el modelo aprenda reglas de formato exactas, como devolver solo el nombre de la ciudad y no la ciudad más el país.
- **Divida las tareas visuales y de razonamiento complejas.** En los problemas visuales de matemáticas o de recuento, descomponga el prompt en subpasos secuenciales (analice primero la fórmula o cuente los elementos y después calcule) o pida explícitamente que razone paso a paso.
- **Especifique el formato de salida.** Solicite tablas Markdown u objetos JSON para la extracción estructurada.
- **Céntrese en la parte relevante de la imagen.** Indique al modelo qué tabla impresa, etiqueta de caja o región es más importante, y pídale que describa la imagen antes de responder.

Cuando un prompt multimodal falla, los equipos deben determinar si el modelo malinterpretó el medio o si falló el razonamiento posterior. El prompting diagnóstico aísla la causa raíz: primero pregunte al modelo "Describa lo que hay en esta imagen" para comprobar la percepción y, después, añada "Explique por qué" para exponer los errores de razonamiento. En los modelos que admiten parámetros de muestreo personalizados, Google Cloud sugiere empezar con temperature 0.4 y reducirla si aparecen alucinaciones; también se puede ajustar `top-P` (por defecto 1.0) para controlar la aleatoriedad de los tokens. Al hacer referencia a entradas multimedia de Cloud Storage (`gs://`), asegúrese de que el Agent Platform Service Agent (y el llamador de la API de Interactions) tenga el permiso `roles/storage.objectViewer`.

### Razonamiento con herramientas externas mediante llamadas a funciones

Los prompts empresariales avanzados suelen combinar el razonamiento de varios pasos con la ejecución de herramientas externas. Mediante **llamadas a funciones** (function calling), los modelos Gemini pueden analizar texto, imágenes, vídeos, audio o PDF (**llamadas a funciones multimodales**) y decidir cuándo hace falta una herramienta externa para obtener datos en vivo o desencadenar una acción. En el caso de Gemini 3 y modelos posteriores, las aplicaciones pueden incluso incluir imágenes y PDF dentro de las cargas `functionResponse` que se devuelven al modelo.

Para mantener la exactitud del razonamiento con herramientas a lo largo de los turnos, Google Cloud recomienda:

- **Conserve las firmas de pensamiento (thought signatures).** Cuando un modelo devuelve una llamada a función junto con su razonamiento, conserve y devuelva las **firmas de pensamiento** (o use `previous_interaction_id` con estado en la API de Interactions), para que el modelo mantenga su estado de razonamiento a lo largo de los turnos con herramientas.
- **Use parámetros de muestreo compatibles y un conjunto de herramientas enfocado.** En los modelos que admiten muestreo personalizado, use una temperatura baja cuando importen argumentos de herramienta fiables. Compruebe el modelo de destino antes de establecer parámetros de muestreo. Mantenga activas solo las herramientas pertinentes; Google sugiere un máximo de 10 a 20 como orientación, no como límite estricto de la plataforma. Escriba descripciones y esquemas de funciones claros.
- **Valide las acciones de alto impacto.** Confirme siempre con un usuario humano antes de ejecutar funciones que actualicen una base de datos o realicen pedidos.

### Iteración sistemática de prompts y lista de comprobación de salud del prompt

La ingeniería de prompts eficaz se basa en una iteración estructurada y no en las suposiciones. Las **estrategias de iteración de prompts** de Google Cloud organizan la resolución de problemas en torno a una **lista de comprobación de salud del prompt** clara:

| Área del problema | Qué revisar durante la iteración | Corrección recomendada |
|---|---|---|
| Claridad de redacción | Erratas, gramática deficiente, acrónimos sin definir, palabras vagas como "breve" | Corrija la ortografía, defina la jerga y establezca límites medibles (p. ej., 3 frases o menos) |
| Instrucciones y ejemplos | Manipulación explícita, reglas contradictorias, texto redundante o irrelevante | Elimine la presión emocional, audite las contradicciones y empareje los ejemplos con reglas |
| Orden del razonamiento | Ejemplos que colocan las respuestas finales antes de los pasos de razonamiento | Coloque el razonamiento paso a paso antes de la respuesta estructurada final |
| Diseño del prompt y del sistema | Tareas sobrecargadas en una sola pasada, formatos no estándar, reglas de casos límite ausentes | Divida en subtareas; salida en JSON, Markdown o YAML; gestione explícitamente las entradas que falten |
| Seguridad y acceso multimodal | Texto de usuario sin sanear dentro de los prompts; HTTP 403 en entradas `gs://` | Envuelva la entrada no confiable con salvaguardas; conceda `roles/storage.objectViewer` |

Probar un solo cambio cada vez frente a casos de evaluación fijos garantiza que los equipos sepan si la redacción, el foco visual, la estructura del razonamiento o los ajustes de parámetros mejoraron realmente los resultados.

## Cómo funciona en la práctica

El equipo de logística aplica el prompting diagnóstico y la iteración paso a paso para corregir su prompt de inspección de estanterías:

```text
Versión 1 (prompt fallido):
"Revisa esta foto de estante y vuelve a pedir todo lo que esté bajo."
-> Falla: el modelo contó mal las cajas y adivinó los umbrales de SKU.

Comprobación de diagnóstico (aislar percepción frente a razonamiento):
"Describe lo que aparece en esta imagen, centrándote en las etiquetas SKU impresas y la cantidad de cajas."
-> Resultado: el modelo leyó correctamente SKU-402, pero contó dos veces las cajas apiladas.

Versión 2 (multimodal paso a paso + uso de herramientas):
Instrucción del sistema: "Eres un auditor de inventario de almacén."
Configuración de generación para un modelo que admite temperatura personalizada: `temperature: 0`.
Prompt:
"1. Identifica cada etiqueta SKU visible en la fila delantera de la foto del estante.
 2. Cuenta paso a paso las cajas visibles por SKU antes de indicar los totales.
 3. Devuelve los recuentos en JSON con los campos 'think' y 'counts'.
 4. Llama a lookup_reorder_threshold(sku) para cada SKU antes de sugerir un pedido."
-> La aplicación ejecuta lookup_reorder_threshold, devuelve functionResponse + firma de pensamiento.
-> Un supervisor humano confirma cualquier orden de compra propuesta antes de escribir en la base de datos.
```

Separar la inspección visual, el recuento paso a paso, la consulta externa de umbrales y la aprobación humana elimina las cantidades de reabastecimiento inventadas.

:::predict Una imagen de un paquete muestra una caja rota. La nota que la acompaña dice que el sello está intacto, pero el sello queda fuera de cuadro. ¿Qué afirmación puede hacer el asistente a partir de la imagen?
Describa el desgarro visible y marque el estado del sello como no verificado. Atribuya la afirmación separada a la nota. Solicite otra vista si la decisión depende del estado del sello.
:::

:::warning Errores comunes
- **Poner la respuesta final antes del razonamiento en los ejemplos de CoT.** Los ejemplos invertidos enseñan al modelo a comprometerse con una respuesta antes de pensar en los pasos.
- **Omitir los diagnósticos visuales cuando fallan los prompts multimodales.** Modificar la redacción a ciegas desperdicia tiempo cuando el error real es una etiqueta recortada mal leída o la falta de permisos de lectura en Cloud Storage.
- **Dejar la temperatura alta durante la extracción estructurada o las llamadas a herramientas.** Una aleatoriedad alta aumenta las alucinaciones y los argumentos de herramienta mal formados; baje la temperatura hacia 0 cuando la precisión importa.
- **Eliminar las firmas de pensamiento entre llamadas a funciones de varios turnos.** Omitirlas rompe la continuidad en los modelos que dependen del razonamiento conservado entre pasos de herramienta.
- **Usar presión emocional o reglas en conflicto durante la iteración.** La adulación o las amenazas perjudican la calidad de los modelos actuales, y las instrucciones contradictorias confunden la selección de herramientas y el formato.
:::

:::exam-lens Enfoque del examen
- Sepa que explicar el razonamiento paso a paso (cadena de pensamiento) mejora la exactitud en tareas complejas, por qué el razonamiento debe preceder a la respuesta final y cómo separar los pasos de pensamiento en JSON o XML.
- Comprenda las buenas prácticas de diseño de prompts multimodales: instrucciones específicas, ejemplos visuales few-shot, división de los pasos visuales y de cálculo, foco en la imagen y prompting diagnóstico ("Describa lo que hay en esta imagen" seguido de "Explique por qué").
- Reconozca las llamadas a funciones multimodales, el papel de las firmas de pensamiento entre turnos de herramientas, la temperatura baja para llamadas a herramientas fiables y la validación humana antes de escribir en bases de datos.
- Aplique las estrategias de iteración de prompts de Google Cloud: corrija erratas y ambigüedades, elimine la manipulación explícita, resuelva las reglas contradictorias y divida los prompts sobrecargados.
- Recuerde los requisitos de acceso a `gs://` de Cloud Storage (`roles/storage.objectViewer`) y los ajustes de los parámetros de muestreo (temperatura y `top-P`) para la resolución de problemas multimodales.
:::

## Resumen

- Pedir a un modelo que piense paso a paso antes de dar una respuesta final estructurada mejora la exactitud y deja al descubierto los errores en tareas de lógica compleja.
- Los prompts multimodales funcionan cuando las instrucciones son específicas, las tareas visuales se dividen en pasos más pequeños, los formatos de salida son explícitos y los diagnósticos separan los errores de percepción de los errores de razonamiento.
- Las llamadas a funciones multimodales permiten a los modelos combinar la comprensión de medios con la ejecución de herramientas externas, conservando las firmas de pensamiento y exigiendo confirmación para las escrituras de alto impacto.
- La iteración sistemática de prompts usa una lista de comprobación de salud estructurada para corregir defectos de redacción, orden de razonamiento invertido, tareas sobrecargadas y ajustes de parámetros.
