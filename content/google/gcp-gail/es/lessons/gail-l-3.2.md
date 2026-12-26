---
id: gail-l-3.2
exam: gcp-gail
exam_version: English exam guide PDF, no version number or date printed (guide uses current names such as Gemini Enterprise and Agent Platform)
objective_ids:
- gail-3.2
lang: es
title: 'Fundamentos del prompt engineering: zero-shot, few-shot, roles, encadenamiento y plantillas'
summary: Conceptos básicos de prompt engineering en Gemini Enterprise Agent Platform, como el prompting zero-shot, one-shot y few-shot, el role
  prompting mediante instrucciones del sistema, la descomposición de tareas y las plantillas de prompt.
origin: ai-draft
sources:
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/introduction-prompt-design
  title: Introduction to prompting
  checked: 2026-12-06
  expect:
  - Prompt design
  - prompt engineering
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-design-strategies
  title: Overview of prompting strategies
  checked: 2026-12-06
  expect:
  - content and structure
  - Prompt health checklist
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/few-shot-examples
  title: Include few-shot examples
  checked: 2026-12-06
  expect:
  - zero-shot prompts
  - few-shot prompts
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/system-instructions
  title: Use system instructions
  checked: 2026-12-06
  expect:
  - System instructions
  - persona or role
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/break-down-prompts
  title: Break down complex tasks into simpler prompts
  checked: 2026-12-06
  expect:
  - Chain prompts
  - Aggregate responses
- url: https://docs.cloud.google.com/gemini-enterprise-agent-platform/models/prompts/prompt-templates
  title: Use prompt templates
  checked: 2026-12-06
  expect:
  - replaceable variables
  - prompt formats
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
El equipo de operaciones de atención al cliente de una empresa de telecomunicaciones creó un único megaprompt para leer las transcripciones semanales de encuestas, extraer las quejas, clasificarlas en facturación o caída de red, traducir las entradas en español y redactar planes de acción ejecutivos. Los resultados eran erráticos: los nombres de las claves JSON cambiaban entre ejecuciones, los resúmenes se desviaban del tono y añadir instrucciones extra solo hacía que el modelo omitiera categorías. En una revisión de operaciones, el responsable del equipo necesita reorganizar el flujo de trabajo con técnicas estructuradas de prompt engineering compatibles con Gemini Enterprise Agent Platform, para que los analistas no técnicos puedan probar variaciones de forma fiable.
:::

## Lo que necesita saber

### Qué significan el diseño de prompts y el prompt engineering

Un prompt es una solicitud en lenguaje natural enviada a un modelo de lenguaje para generar una respuesta, como texto, código o datos estructurados. El **diseño de prompts** es la práctica de redactar prompts que produzcan el resultado deseado, mientras que el **prompt engineering** es el proceso iterativo y basado en pruebas de actualizar los prompts y evaluar las respuestas hasta que la calidad cumple los objetivos de negocio.

Según la guía de Google Cloud, dos dimensiones determinan la eficacia de un prompt: **contenido y estructura**. El contenido abarca los cuatro componentes básicos del prompt: una **tarea** obligatoria (pregunta o instrucción), **instrucciones del sistema** opcionales, **ejemplos few-shot** opcionales y **contexto** opcional (como tablas o documentos). La estructura abarca cómo se ordena, etiqueta y separa el contenido con delimitadores (como etiquetas de estilo XML, por ejemplo `<INSTRUCTIONS>` o `<CONTEXT>`), para que el modelo analice cada parte con claridad. Aunque estén presentes todos los datos, un orden deficiente o la falta de delimitadores suele reducir la exactitud.

### Prompting zero-shot, one-shot y few-shot

Los equipos controlan cuánta orientación recibe un modelo al decidir si incluyen en el prompt ejemplos de entrada y salida:

- **Prompts zero-shot (sin ejemplos).** Piden al modelo que realice una tarea con instrucciones claras y sin ejemplos. El zero-shot funciona bien en tareas sencillas en las que Gemini ya entiende el objetivo, como una clasificación básica o una extracción simple.
- **Prompts one-shot.** Incluyen un único ejemplo ilustrativo de entrada y salida. Un ejemplo concreto fija convenciones de formato (como las claves JSON en minúsculas) sin añadir muchos tokens.
- **Prompts few-shot.** Incluyen varios ejemplos de prompt y respuesta que muestran qué aspecto tiene una buena respuesta. Los ejemplos few-shot son especialmente eficaces para imponer un formato de salida, una redacción, un alcance o un tono matizado coherentes.

Al redactar prompts few-shot, acompañe siempre los ejemplos con instrucciones explícitas para que el modelo no infiera patrones no deseados. Utilice marcado similar a XML, como `<EXAMPLE>`, para separar bien los ejemplos, mantenga un formato coherente en todos ellos y experimente con el número de ejemplos: muy pocos no logran orientar el comportamiento, mientras que demasiados pueden hacer que el modelo se sobreajuste a las muestras.

### Role prompting con instrucciones del sistema

Las **instrucciones del sistema** son directivas que el modelo procesa antes de cualquier entrada del usuario, transmitidas en el parámetro dedicado `systemInstruction`. A diferencia del texto mezclado dentro de un único mensaje del usuario, una instrucción del sistema se aplica a toda la solicitud y persiste a lo largo de varios turnos de la conversación.

Las empresas usan las instrucciones del sistema para el **role prompting** y el control de políticas, entre otros fines:

- **Definir una persona o un rol.** Indicar al modelo que actúe como analista de facturación, tutor de matemáticas o especialista de atención al cliente.
- **Fijar el formato de salida, el estilo y el tono.** Exigir tablas Markdown, salida JSON, redacción concisa o un nivel de lectura formal.
- **Imponer reglas e idioma.** Especificar restricciones (como devolver solo código sin comentarios), inyectar contexto como una fecha de corte del conocimiento o asegurar que el modelo responda en el mismo idioma que las consultas no inglesas.

Tenga en cuenta una frontera de seguridad importante: aunque las instrucciones del sistema ayudan a orientar el comportamiento del modelo, no impiden por completo los jailbreaks ni las fugas de datos. No coloque secretos, credenciales ni datos internos sensibles en las instrucciones del sistema, y combínelas con filtros de seguridad y Model Armor cuando trabaje con usuarios no confiables.

### Descomponer tareas: encadenamiento y agregación en paralelo

Pedir a un único prompt que extraiga datos, clasifique categorías, traduzca texto y redacte recomendaciones en una sola pasada suele sobrecargar al modelo. Dividir los flujos complejos en subtareas centradas mejora el control, la depuración y la exactitud. La documentación de Google Cloud describe dos patrones de descomposición:

- **Encadenar prompts (secuencial).** Divida un flujo de trabajo dependiente en pasos ordenados, en los que la salida de un prompt se convierte en la entrada del siguiente. Por ejemplo, el Prompt 1 extrae problemas y sentimientos de opiniones de clientes sin procesar, el Prompt 2 clasifica esos problemas extraídos en categorías JSON y el Prompt 3 genera recomendaciones operativas adaptadas a cada categoría.
- **Agregar respuestas (paralelo).** Cuando las subtareas no dependen unas de otras, ejecute los prompts en paralelo y combine sus resultados en un prompt de agregación final. Por ejemplo, el Prompt 1a resume los registros de ventas de tiendas mientras que el Prompt 1b resume la popularidad en streaming, y el Prompt 2 fusiona ambas salidas en una única recomendación de compra.

### Plantillas de prompt reutilizables e higiene del prompt

Una vez que un prompt funciona bien, los equipos suelen querer probar cómo se comporta con decenas de nombres de producto, regiones o segmentos de clientes sin reescribir los prompts a mano. Una **plantilla de prompt** es un prompt reutilizable que contiene variables reemplazables entre llaves, sin espacios dentro del nombre de la variable (por ejemplo, `Do {animal_name} {animal_activity}?`). Las plantillas permiten a los analistas probar sistemáticamente múltiples entradas de datos con estructuras coherentes. Tenga presentes dos limitaciones documentadas: **las instrucciones del sistema no son compatibles como variable reemplazable en las plantillas de prompt**, y **las plantillas de prompt no admiten prompts multimodales**.

| Técnica | Cómo guía al modelo | Mejor caso de uso empresarial | Advertencia o limitación clave |
|---|---|---|---|
| Zero-shot | Solo instrucciones de la tarea, sin ejemplos | Resúmenes sencillos, preguntas y respuestas generales, pruebas base rápidas | La estructura o las claves de la salida pueden variar entre ejecuciones |
| One-shot | Instrucciones más un ejemplo de entrada y salida | Corregir de forma económica un esquema JSON o un formato de etiquetas concreto | Un único ejemplo puede no cubrir entradas de casos límite |
| Few-shot | Instrucciones más varios ejemplos delimitados con XML | Tono matizado, formato estricto, alcance complejo | Demasiados ejemplos pueden provocar sobreajuste y añaden tokens |
| Role prompting (instrucciones del sistema) | Define persona, tono, reglas e idioma mediante `systemInstruction` | Voz de marca coherente en chats de varios turnos | No detiene los jailbreaks; nunca guarde secretos dentro |
| Encadenamiento de prompts | Divide un trabajo de varios pasos en prompts secuenciales o paralelos | Flujos de varias etapas (extraer, clasificar, recomendar) | Añade llamadas de orquestación y latencia de extremo a extremo |
| Plantillas de prompt | Sustituye los marcadores `{variable_name}` en las pruebas | Probar en lote formatos con entradas empresariales variadas | No puede parametrizar instrucciones del sistema ni archivos multimodales |

Cuando los prompts no rinden lo esperado, Google Cloud recomienda revisar una **lista de comprobación de salud del prompt**: elimine erratas, errores gramaticales y jerga sin definir; sustituya calificativos vagos como "breve" por restricciones medibles como "3 frases o menos"; elimine las instrucciones contradictorias, redundantes o irrelevantes; evite la manipulación explícita o la presión artificial; y proteja los límites en torno a la entrada no confiable del usuario para reducir el riesgo de inyección de prompts.

## Cómo funciona en la práctica

El equipo de operaciones de la empresa de telecomunicaciones sustituye su megaprompt único por una instrucción del sistema, una plantilla de extracción y una cadena secuencial de tres pasos:

```text
Instrucción del sistema (se aplica a cada paso):
"Eres un analista de operaciones de atención al cliente de telecomunicaciones. Responde con precisión en JSON usando claves en minúsculas."

Paso 1: plantilla de prompt (extraer problemas y sentimiento)
"Extrae los problemas principales y el sentimiento de {feedback_batch}. Enfócate en interrupciones del servicio,
problemas de facturación e interacciones de soporte. Devuelve una lista separada por punto y coma."

Paso 2: clasificación few-shot (entrada = salida del Paso 1)
"Clasifica cada problema extraído en: service_reliability, pricing_concerns, support_quality.
<EXAMPLE>
INPUT: Llamadas interrumpidas durante el viaje nocturno; negativo
OUTPUT: {"issue": "Dropped calls during evening commute", "category": "service_reliability"}
</EXAMPLE>
Entrada: {step_1_output}"

Paso 3: generar recomendaciones (entrada = JSON del Paso 2)
"Para cada categoría en {step_2_json}, escribe un elemento de acción operativa específico."
```

Cada paso es lo bastante pequeño para inspeccionarlo, depurarlo y probarlo de forma independiente, mientras que las variables de plantilla permiten a los analistas cambiar los lotes semanales de opiniones regionales sin editar las instrucciones básicas.

:::predict Un prompt extrae un número de cuenta, clasifica una queja y redacta una respuesta. Las respuestas se dirigen a la cuenta equivocada incluso cuando la categoría es correcta. ¿Dónde debe colocarse un punto de control?
Valide el número extraído con el caso autorizado antes de redactar. Deténgase si no coincide. Pruebe la extracción por separado de la clasificación para que una categoría correcta no oculte un identificador incorrecto.
:::

```oca-lab
{
  "id": "gail-3.2-review",
  "type": "branch",
  "title": "Separar dos fallas de prompt",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "La transcripción contiene dos números de cuenta. El registro del caso no coincide con ninguno. ¿Qué debe hacer el flujo de trabajo?",
      "choices": [
        {
          "label": "Pedir a un revisor autorizado que resuelva la discrepancia.",
          "verdict": "best",
          "outcome": "La redacción espera hasta que se verifique el caso.",
          "explain": "La transcripción por sí sola no puede elegir un destinatario seguro.",
          "next": "second"
        },
        {
          "label": "Elegir el último número mencionado.",
          "verdict": "avoid",
          "outcome": "El borrador puede referirse a otra cuenta.",
          "explain": "El orden de mención no tiene relación con la autorización."
        }
      ]
    },
    "second": {
      "prompt": "El caso está verificado. La categoría aún cambia entre ejecuciones para la misma queja. ¿Qué prueba aísla la clasificación?",
      "choices": [
        {
          "label": "Reescribir el párrafo de cierre.",
          "verdict": "avoid",
          "outcome": "La categoría anterior sigue siendo inestable.",
          "explain": "El párrafo de cierre se genera después de la clasificación."
        },
        {
          "label": "Usar transcripciones fijas con etiquetas revisadas y ejemplos de frontera.",
          "verdict": "best",
          "outcome": "El equipo puede comparar directamente los errores de categoría.",
          "explain": "La prueba mantiene estables la entrada y las decisiones de referencia."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- **Meter varias tareas distintas en un mismo prompt.** Combinar extracción, clasificación, traducción y redacción en una sola pasada reduce la exactitud; encadene pasos secuenciales o agregue pasos paralelos.
- **Dar ejemplos few-shot sin instrucciones claras.** Sin reglas explícitas, los modelos pueden aferrarse a patrones accidentales de los ejemplos en lugar de a la lógica prevista.
- **Usar espacios dentro de las variables de plantilla o intentar parametrizar entradas multimodales.** Los nombres de variable deben omitir los espacios dentro de las llaves, y las plantillas no admiten instrucciones del sistema ni archivos multimodales.
- **Dejar sin especificar el formato de salida.** Pedir "datos estructurados" sin indicar JSON, Markdown o XML provoca un formato incoherente que rompe los analizadores posteriores.
- **Incluir datos confidenciales o presión emocional en los prompts.** Las instrucciones del sistema no bloquean por sí solas las fugas, y las amenazas artificiales o la adulación empeoran el rendimiento de los modelos fundacionales actuales.
:::

:::exam-lens Enfoque del examen
- Defina el diseño de prompts frente al prompt engineering (refinamiento iterativo basado en pruebas) y distinga el contenido de la estructura (orden, etiquetado, delimitadores).
- Diferencie zero-shot (sin ejemplos), one-shot (un ejemplo) y few-shot (varios ejemplos con marcado similar a XML y riesgo de sobreajuste).
- Sepa qué controla `systemInstruction` (persona o rol, tono, formato, reglas, idioma de respuesta a lo largo de los turnos) y por qué los secretos no deben ir ahí.
- Identifique cuándo usar el encadenamiento secuencial de prompts frente a la agregación paralela de respuestas para descomponer flujos complejos.
- Conozca la sintaxis de las plantillas de prompt (`{variable_name}` sin espacios) y sus dos límites documentados (sin variables de instrucciones del sistema y sin compatibilidad multimodal).
:::

## Resumen

- Los prompts eficaces combinan contenido completo (tarea, contexto, instrucciones del sistema y ejemplos opcionales) con una estructura clara y delimitadores.
- Los prompts zero-shot, one-shot y few-shot intercambian longitud del prompt por un control más preciso del formato, la redacción y el tono.
- El role prompting mediante `systemInstruction` fija la persona, el formato y las reglas de idioma de forma persistente a lo largo de los turnos, sin sustituir los controles de seguridad.
- Dividir los trabajos complejos en cadenas secuenciales de prompts o en prompts paralelos agregados hace que las salidas sean más fáciles de depurar y más exactas.
- Las plantillas de prompt reutilizan marcadores `{variable_name}` para pruebas sistemáticas, mientras que las comprobaciones de salud del prompt detectan ambigüedades, reglas en conflicto y tareas sobrecargadas.
