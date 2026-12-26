---
id: sap-l-1.2b
exam: sap-c03
exam_version: exam guide for SAP-C03 (no version number or date shown on the guide pages read)
objective_ids:
- sap-1.2
lang: es
title: 'Arquitecturas de AI generativa con Amazon Bedrock: recuperación, herramientas y elección de modelo'
summary: Bedrock ofrece una API unificada a modelos fundacionales de terceros. La recuperación aporta hechos de la empresa y citas que el modelo
  por sí solo no tiene. Las llamadas a herramientas las propone el modelo, pero su código las valida y ejecuta. Los conjuntos de evaluación detectan
  regresiones en precisión, cita y comportamiento de rechazo. El filtrado por inquilino debe ocurrir en el momento de la recuperación, antes de
  que el contexto llegue al modelo.
origin: ai-draft
sources:
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/what-is-bedrock.html
  title: Amazon Bedrock overview (AWS)
  checked: 2026-12-10
  expect:
  - bedrock
- url: https://docs.aws.amazon.com/bedrock/latest/userguide/guardrails.html
  title: Amazon Bedrock Guardrails (AWS)
  checked: 2026-12-10
  expect:
  - guardrails
- url: https://docs.aws.amazon.com/opensearch-service/latest/developerguide/what-is.html
  title: What is Amazon OpenSearch Service (AWS)
  checked: 2026-12-10
  expect:
  - opensearch service
- url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
  title: What is AWS Lambda (AWS)
  checked: 2026-12-10
  expect:
  - aws lambda
- url: https://docs.aws.amazon.com/apigateway/latest/developerguide/welcome.html
  title: What is Amazon API Gateway (AWS)
  checked: 2026-12-10
  expect:
  - api gateway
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
Una organización de soporte quiere un asistente de chat que responda desde sus propios manuales y pueda consultar el estado de un pedido llamando una API interna. La dirección pide un diseño que no entrene un modelo con datos de la empresa, que cite fuentes, que rechace preguntas fuera de los manuales y que pueda cambiar el modelo subyacente sin reconstruir la aplicación. Usted necesita ubicar recuperación, llamada a herramientas y controles de seguridad en torno a un modelo fundacional.
:::

## Lo que necesita saber

### Modelos fundacionales mediante una API administrada

Amazon Bedrock da acceso a modelos fundacionales de proveedores líderes mediante una API unificada, incluidos modelos de generación de texto, embeddings y traducción. La aplicación envía un prompt y parámetros a un modelo elegido y recibe la salida generada. La elección del modelo es una decisión de arquitectura con compromisos en calidad, latencia, longitud de contexto, idiomas admitidos y coste por token. Como los modelos de proveedor cambian con el tiempo, la aplicación debe referenciar modelos mediante configuración, registrar qué modelo produjo cada respuesta y evaluar un reemplazo candidato en un conjunto de pruebas fijo antes de promoverlo. Bedrock también ofrece capacidades administradas como Knowledge Bases para recuperación y Agents para tareas guiadas por herramientas, lo que reduce el trabajo indiferenciado de integración.

Un prompt es una interfaz. Contiene la instrucción de la tarea, el contexto recuperado, el historial de conversación y restricciones de formato de salida. El contexto largo no es gratis: cada token enviado en cada solicitud añade coste y latencia, así que la recuperación debe seleccionar los pasajes que importan en lugar de llenar el prompt con manuales completos. Las respuestas en streaming mejoran la latencia percibida en interfaces de chat. Los tiempos de espera y reintentos necesitan cuidado porque una llamada al modelo es más lenta y menos predecible que una consulta a base de datos, y un reintento puede duplicar una acción de herramienta si la herramienta no es idempotente. La capa de API ante el modelo autentica personas usuarias, impone aislamiento por inquilino y límites de tasa, y registra el uso por cliente para asignación de coste.

### Generación aumentada por recuperación y llamada a herramientas

La generación aumentada por recuperación, o RAG, fundamenta las respuestas en sus documentos. Los documentos se dividen en fragmentos, se convierten a embeddings y se guardan en un índice con capacidad vectorial como Amazon OpenSearch Service. En tiempo de consulta, la pregunta de la persona usuaria se convierte a embedding, se recuperan los fragmentos más relevantes y esos fragmentos entran en el prompt con instrucciones de responder desde ellos y citar fuentes. La frescura es un problema de diseño de ingesta: cuando cambia un manual, sus fragmentos deben sustituirse antes de que las respuestas queden obsoletas. El control de acceso también debe filtrar la recuperación por inquilino, porque un prompt que contiene el documento de otro cliente es una fuga de datos aunque el modelo nunca lo imprima deliberadamente.

Agents y la llamada a herramientas extienden el patrón de responder a actuar. El modelo propone una llamada a herramienta con argumentos, su aplicación valida esos argumentos contra un esquema y los permisos de quien llama, ejecuta la herramienta y devuelve el resultado al modelo. Una consulta de estado de pedido, un resumen de ticket o una comprobación de elegibilidad de reembolso pueden ser herramientas. Proteja el límite con rigor: el modelo nunca recibe credenciales, la ejecución de herramientas corre bajo el rol de la aplicación, y las herramientas que mutan exigen lógica explícita de confirmación en código. Si la calidad de recuperación es pobre, corrija fragmentación, metadatos y recuperación top-k antes de ajustar prompts, porque el modelo no puede citar pasajes que nunca recibió.

### Evaluación, coste y comportamiento ante fallos

Los sistemas generativos fallan con suavidad y seguridad aparente, así que la evaluación es un componente de producción. Construya un conjunto de pruebas con preguntas representativas y pasajes fuente esperados y comportamiento de rechazo esperado. Mida corrección de respuesta, precisión de citas, rechazo en preguntas fuera de alcance y tasa de salida insegura antes de cada cambio de modelo o prompt. En producción, muestre conversaciones en vivo para revisión, siga señales de retroalimentación de personas usuarias y alarme ante picos de tasa de rechazo que sugieran que la recuperación se rompió tras una actualización documental. Las versiones de prompt y modelo pertenecen a cada registro, para poder rastrear una semana mala hasta un cambio concreto.

El coste sigue a tokens de entrada y salida, llamadas de embedding para ingesta, capacidad del vector store y tasas de invocación del modelo. Las palancas de diseño incluyen contexto recuperado menor, caché de preguntas repetidas, enrutamiento de preguntas simples a un modelo menor y procesamiento por lotes para resumen externo. El comportamiento ante fallos necesita respuestas explícitas: si el modelo agota el tiempo, devuelva un mensaje amable y registre la solicitud; si la recuperación no devuelve nada relevante, rechace o escale a una persona humana en lugar de improvisar; si una llamada a herramienta falla, informe el fallo con honestidad en lugar de inventar un estado. Estos comportamientos separan un prototipo demostrable de un sistema de soporte que una empresa puede operar.

## Cómo funciona en la práctica

Construya el asistente con API Gateway ante funciones Lambda que llaman Bedrock, con OpenSearch guardando los fragmentos de manual. El bloque de comandos invoca un modelo mediante la API de ejecución de Bedrock.

```bash
aws bedrock-runtime invoke-model \
  --cli-binary-format raw-in-base64-out \
  --model-id amazon.nova-lite-v1:0 \
  --body file://request.json \
  --region us-east-1
cat request.json
```

Paso 1: ingiera manuales en fragmentos con metadatos de producto, versión y grupo de acceso. Convierta los fragmentos a embeddings y cárguelos en OpenSearch, y conecte el trabajo de ingesta a eventos de cambio documental para que los manuales actualizados sustituyan fragmentos obsoletos.

Paso 2: coloque API Gateway ante el endpoint de chat. Autentique a la persona usuaria, aplique limitación y invoque una función Lambda que convierta la pregunta a embedding, recupere los fragmentos coincidentes principales filtrados por el grupo de acceso de la persona usuaria, y construya el prompt con instrucciones de cita.

Paso 3: la función Lambda llama Bedrock, transmite o devuelve la respuesta, y guarda pregunta, identificadores de fragmentos recuperados, identificador del modelo y respuesta para evaluación. Las llamadas a herramientas pasan por una función de validación que comprueba argumentos y permiso de quien llama antes de invocar cualquier API interna.

Paso 4: ejecute el conjunto de evaluación contra el despliegue de staging. Promueva un cambio de modelo o prompt solo cuando precisión de citas y comportamiento de rechazo permanezcan dentro de umbrales acordados, y conserve la configuración anterior para una reversión instantánea.

### Comparación

| Enfoque | Úselo cuando | Riesgo principal por controlar |
| --- | --- | --- |
| Solo prompt, sin recuperación | Redacción genérica o resumir texto aportado | Respuestas inventadas sin hechos de la empresa |
| RAG sobre sus documentos | Las respuestas deben venir de manuales y citar fuentes | Fragmentos obsoletos o recuperación entre inquilinos |
| Agent con herramientas | El asistente debe consultar o actuar sobre sistemas | Argumentos de herramienta no validados o efectos secundarios |
| Ajuste fino de un modelo | El estilo o formato debe aprenderse en profundidad | Coste y deriva, rara vez necesario para fundamentar hechos |
| Ruta de escalado humano | La pregunta está fuera de alcance o tiene baja confianza | Respuestas erróneas silenciosas en lugar de rechazo |

### Revisión resuelta: hacer visibles la evidencia y la autoridad en el límite del asistente

El asistente de soporte tiene dos responsabilidades distintas: responder una pregunta sobre un manual usando material recuperado y consultar el pedido de un cliente mediante una herramienta interna. Mantén explícitas esas rutas. Recupera fragmentos con metadatos de producto, versión y grupo de acceso, y luego filtra según el grupo permitido para el usuario que inició sesión antes de que el modelo reciba contexto alguno. La respuesta debe citar los identificadores de las fuentes recuperadas para que quien revise pueda comprobar si la afirmación se basa en la revisión correcta del manual. La invocación de herramientas requiere una lista de permitidos y validación de esquema independientes: el modelo puede proponer un identificador de pedido, pero la aplicación verifica la autorización de quien realiza la solicitud y valida el identificador antes de llamar a la API interna. Devuelve solo los campos de estado mínimos necesarios para el soporte. Define cómo rechazar una pregunta sin un fragmento aplicable o con recuperación de baja confianza, y prueba que el asistente indique que no puede respaldar la respuesta en vez de improvisar. Conserva casos de evaluación para versiones obsoletas del manual, consultas entre grupos, argumentos de herramienta mal formados y cambios de modelo. Así, la precisión de las fuentes y el control de acceso son criterios de aceptación independientes.

:::predict Un agente de soporte pide un pedido ajeno a su grupo de clientes asignado. La recuperación devuelve un fragmento pertinente del manual y el modelo propone una llamada a una API interna. ¿Qué debe permitir la aplicación?
Puede usar el manual solo si el fragmento está permitido para el grupo de acceso del usuario que inició sesión. Debe autorizar por separado la consulta del pedido y validar los argumentos de la herramienta antes de llamar a la API. Una recuperación pertinente no concede acceso a los registros de clientes. Si falla cualquiera de las comprobaciones, rechaza la solicitud o elévala para revisión, y registra el motivo para la evaluación.
:::

```oca-lab
{
  "id": "sap-c03-grounded-support-assistant",
  "type": "branch",
  "title": "Fundamentar las respuestas de soporte en evidencia autorizada",
  "start": "first",
  "nodes": {
    "first": {
      "prompt": "El asistente recupera un fragmento del manual de pedidos, pero sus metadatos indican que pertenece a otro grupo de acceso de soporte. ¿Qué debe hacer la capa de recuperación?",
      "choices": [
        {
          "label": "Conservar el fragmento porque es pertinente y confiar en que el modelo no repita detalles confidenciales.",
          "verdict": "avoid",
          "outcome": "El contenido no autorizado ya entró en el contexto del modelo, así que la redacción de la respuesta no puede restablecer el límite de acceso.",
          "explain": "Aplica la autorización durante la recuperación. Las instrucciones del prompt no sustituyen el filtrado de fragmentos según el grupo de acceso de quien realiza la solicitud."
        },
        {
          "label": "Excluye el fragmento para este usuario y luego responde solo con material permitido o indica que no hay evidencia disponible.",
          "verdict": "best",
          "outcome": "El asistente no revela un fragmento del manual de otro grupo y puede indicar con claridad cuándo carece de evidencia autorizada.",
          "explain": "La recuperación debe aplicar los metadatos del grupo de acceso antes de que el contexto llegue al modelo. Un pasaje pertinente no queda autorizado automáticamente para todos los usuarios que iniciaron sesión.",
          "next": "second"
        }
      ]
    },
    "second": {
      "prompt": "Hay una respuesta permitida del manual y el modelo propone una llamada a la API de estado de pedidos con un ID de pedido. ¿Qué comprobación debe hacerse antes de la llamada?",
      "choices": [
        {
          "label": "Llama a la API porque la recuperación del manual tuvo éxito y el modelo proporcionó un ID sintácticamente válido.",
          "verdict": "avoid",
          "outcome": "Un identificador que parece válido y la documentación autorizada no conceden permiso para consultar un pedido de cliente.",
          "explain": "La recuperación del manual y el acceso al pedido son decisiones separadas. Aplica la autorización de quien realiza la solicitud y valida el esquema de entrada de la API antes de enviar la petición."
        },
        {
          "label": "Valida el argumento de la herramienta y autoriza por separado a quien realiza la solicitud para consultar ese pedido antes de invocar la API interna.",
          "verdict": "best",
          "outcome": "La consulta interna se limita a solicitudes validadas que el usuario de soporte que inició sesión tiene permiso para realizar.",
          "explain": "La llamada a herramientas no transfiere la autorización al modelo. Antes de la consulta, la aplicación valida el argumento propuesto y comprueba los permisos de quien realiza la solicitud."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Llenar cada prompt con manuales completos, lo que eleva coste y latencia y entierra el pasaje relevante.
- Recuperar documentos sin filtrado por inquilino, lo que puede colocar datos de otro cliente en el contexto del prompt.
- Permitir que el modelo ejecute herramientas directo con credenciales de la aplicación y sin validación de argumentos.
- Promover un modelo nuevo por afirmaciones comerciales en lugar de un conjunto de evaluación fijo con la versión anterior conservada para reversión.
- Tratar un tiempo agotado o una recuperación vacía como motivo para improvisar una respuesta.
:::

:::exam-lens Enfoque del examen
- Use Bedrock para llamar modelos fundacionales sin entrenarlos ni alojarlos.
- Fundamente respuestas factuales con recuperación sobre documentos fragmentados y filtrados por acceso, y exija citas.
- Valide cada llamada a herramienta en código y ejecute herramientas bajo el rol de la aplicación, nunca con credenciales aportadas por el modelo.
- Evalúe cambios de modelo y prompt en un conjunto de pruebas fijo antes de promoverlos.
- Diseñe el coste mediante tamaño de contexto, caché y enrutamiento de modelos, y registre la versión del modelo por respuesta.
:::

## Resumen

- Bedrock ofrece una API unificada a modelos fundacionales de terceros.
- La recuperación aporta hechos de la empresa y citas que el modelo por sí solo no tiene.
- Las llamadas a herramientas las propone el modelo, pero su código las valida y ejecuta.
- Los conjuntos de evaluación detectan regresiones en precisión, cita y comportamiento de rechazo.
- El filtrado por inquilino debe ocurrir en el momento de la recuperación, antes de que el contexto llegue al modelo.
