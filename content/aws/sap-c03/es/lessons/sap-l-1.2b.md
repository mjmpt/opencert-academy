---
id: sap-l-1.2b
exam: sap-c03
lang: es
title: "Arquitecturas de AI generativa con Amazon Bedrock: recuperación, herramientas y elección de modelo"
summary: "['Bedrock ofrece una API unificada a modelos fundacionales de terceros.', 'La recuperación aporta hechos de la empresa y citas que el modelo por sí solo no tiene.', 'Las llamadas a herramientas las propone el modelo, pero su código las valida y ejecuta.', 'Los conjuntos de evaluación detectan regresiones en precisión, cita y comportamiento de rechazo.', 'El filtrado por inquilino debe ocurrir en el momento de la recuperación, antes de que el contexto llegue al modelo.']"
---

## Escenario

Una organización de soporte quiere un asistente de chat que responda desde sus propios manuales y pueda consultar el estado de un pedido llamando una API interna. La dirección pide un diseño que no entrene un modelo con datos de la empresa, que cite fuentes, que rechace preguntas fuera de los manuales y que pueda cambiar el modelo subyacente sin reconstruir la aplicación. Usted necesita ubicar recuperación, llamada a herramientas y controles de seguridad en torno a un modelo fundacional.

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

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Llenar cada prompt con manuales completos, lo que eleva coste y latencia y entierra el pasaje relevante.
- Recuperar documentos sin filtrado por inquilino, lo que puede colocar datos de otro cliente en el contexto del prompt.
- Permitir que el modelo ejecute herramientas directo con credenciales de la aplicación y sin validación de argumentos.
- Promover un modelo nuevo por afirmaciones comerciales en lugar de un conjunto de evaluación fijo con la versión anterior conservada para reversión.
- Tratar un tiempo agotado o una recuperación vacía como motivo para improvisar una respuesta.

## Enfoque del examen

- Use Bedrock para llamar modelos fundacionales sin entrenarlos ni alojarlos.
- Fundamente respuestas factuales con recuperación sobre documentos fragmentados y filtrados por acceso, y exija citas.
- Valide cada llamada a herramienta en código y ejecute herramientas bajo el rol de la aplicación, nunca con credenciales aportadas por el modelo.
- Evalúe cambios de modelo y prompt en un conjunto de pruebas fijo antes de promoverlos.
- Diseñe el coste mediante tamaño de contexto, caché y enrutamiento de modelos, y registre la versión del modelo por respuesta.

## Resumen

- Bedrock ofrece una API unificada a modelos fundacionales de terceros.
- La recuperación aporta hechos de la empresa y citas que el modelo por sí solo no tiene.
- Las llamadas a herramientas las propone el modelo, pero su código las valida y ejecuta.
- Los conjuntos de evaluación detectan regresiones en precisión, cita y comportamiento de rechazo.
- El filtrado por inquilino debe ocurrir en el momento de la recuperación, antes de que el contexto llegue al modelo.
