---
id: saa-l-2.1b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: es
title: "Arquitecturas serverless: Lambda, Fargate, API Gateway y Step Functions"
summary: "Separe el manejo de solicitudes del procesamiento asíncrono de medios y verifique el comportamiento de reintentos en un flujo de trabajo de Step Functions."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-concurrency.html
    title: "Understanding Lambda function scaling"
    checked: 2026-12-23
    expect: ["reserved concurrency", "provisioned concurrency"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task"]
  - url: https://docs.aws.amazon.com/apigateway/latest/developerguide/http-api-vs-rest.html
    title: "Choose between REST APIs and HTTP APIs"
    checked: 2026-12-23
    expect: ["jwt", "api keys"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/choosing-workflow-type.html
    title: "Choosing workflow type in Step Functions"
    checked: 2026-12-23
    expect: ["at-most-once", "at-least-once"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html
    title: "Handling errors in Step Functions workflows"
    checked: 2026-12-23
    expect: ["maxdelayseconds", "backoffrate"]
  - url: https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html
    title: "Invoke an AWS Lambda function with Step Functions"
    checked: 2026-12-23
    expect: ["lambda:invoke", "payload"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html
    title: "AWS CLI reference: stepfunctions validate-state-machine-definition"
    checked: 2026-12-23
    expect: ["--definition", "diagnostics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Las cargas llegan más rápido de lo que los procesos pueden atenderlas
Un pequeño equipo de medios acepta cargas de fotos. Tras una campaña, el backend agota el tiempo de espera mientras crea miniaturas y analiza imágenes. El equipo necesita que los usuarios vean una carga duradera en estado pendiente y luego el resultado cuando termine el procesamiento. Debe gestionar repeticiones e inspeccionar trabajos fallidos sin mantener una flota de servidores web.
:::

## Decida cuándo puede salir el navegador

El usuario pide permiso para subir, envía el objeto a S3 usando la URL prefirmada devuelta y luego consulta el estado de procesamiento a la API. Guarde el estado de forma duradera con un ID de carga estable. El servicio puede confirmar el almacenamiento mientras muestra que el procesamiento está pendiente. Un proceso puede consumir una notificación de carga o un trabajo en cola y usar el ID para evitar crear varios registros públicos. Antes de iniciar otro trabajo tras un tiempo de espera, el proceso puede revisar qué pasos ya están registrados.

Use una HTTP API de Amazon API Gateway para una API de estado simple con autorizador JWT e integración Lambda. Si el requisito incluye planes de uso de API Gateway con claves API, caché administrada de API o funciones disponibles solo en REST API, elija una REST API. Las claves API identifican clientes para planes de uso y un autorizador controla el acceso. Use una WebSocket API si la aplicación necesita una conexión bidireccional para actualizaciones de progreso en vivo. Consultar periódicamente un endpoint de estado es una alternativa si el equipo no necesita una conexión persistente.

Planifique dónde se entera el cliente de la contrapresión. API Gateway puede limitar las solicitudes entrantes. Un llamador que recibe HTTP 429 puede esperar y reintentar con un límite. Una cola ofrece un lugar separado para guardar el trabajo aceptado hasta que los procesos estén listos. Mantenga visibles para el equipo las métricas de antigüedad de la cola y de fallos. Una respuesta exitosa de la API de carga no demuestra que el análisis en cola haya avanzado.

## Establezca límites para trabajos con picos y de larga duración

| Trabajo | Opción de AWS | Límite de diseño |
|---|---|---|
| Redimensionar una miniatura en segundos | Lambda | Elija memoria, tiempo de espera y concurrencia según el trabajo medido |
| Transcodificar un lote que puede tardar 100 minutos | Tarea de Fargate con ECS | Dimensione CPU y memoria y observe la finalización de la tarea |
| Esperar varios pasos y registrar fallos | Step Functions | Elija tipo de flujo de trabajo y defina el comportamiento de reintento y captura |
| Retener trabajos cuando el servicio posterior está saturado | SQS | Siga el trabajo pendiente y haga seguro repetir el proceso |

Una invocación bajo demanda de Lambda Event Function puede ejecutarse hasta 30 minutos. Lambda Managed Instances también admite hasta 30 minutos para invocaciones síncronas y hasta 90 minutos para invocaciones asíncronas y de mapeo de origen de eventos elegibles. Los mapeos de origen de eventos de Amazon MQ y Amazon DocumentDB son excepciones al límite de 90 minutos. Para funciones bajo demanda, la memoria configurada también determina la asignación de CPU. Pruebe un ajuste mayor de memoria en un entorno de formación y compare duración y costo de cómputo para el mismo conjunto de entradas antes de elegirlo. El almacenamiento temporal puede guardar archivos intermedios durante el procesamiento. Escriba los registros finales y objetos derivados de forma duradera para que un entorno de ejecución pueda reemplazarse sin perder estado de la aplicación.

La concurrencia reservada de Lambda reserva una parte de la concurrencia de la cuenta para una función y limita cuántas ejecuciones concurrentes puede tener esa función. Úsela para proteger una base de datos u otra dependencia cuando haya medido un nivel adecuado de concurrencia. La concurrencia aprovisionada inicializa entornos por adelantado para necesidades predecibles de inicio y conlleva un costo de capacidad. Si la API necesita respuestas rápidas de estado mientras las miniaturas llegan en ráfagas, pueden ser funciones diferentes con ajustes de concurrencia distintos. Confirme las cuotas de cuenta y Región antes de configurar reservas.

Fargate suministra cómputo para contenedores en servicios como Amazon ECS. El equipo aporta la imagen y los requisitos de tarea, como CPU y memoria, y AWS opera el cómputo subyacente. Una tarea de transcodificación ininterrumpida de 100 minutos puede ejecutarse como tarea de ECS porque supera la invocación única más larga de Event Function descrita arriba. Mantenga los registros de la aplicación y el estado del trabajo fuera del contenedor. Decida cómo sabrá el llamador que una tarea de Fargate se detuvo, cómo se escriben los resultados intermedios y qué trabajos fallidos pueden reintentarse.

## Adapte el ejemplo de reintento acotado del fabricante

La guía de AWS Step Functions incluye un [ejemplo de Retry con MaxDelaySeconds](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-error-handling.html) y un [ejemplo optimizado de invocación de Lambda](https://docs.aws.amazon.com/step-functions/latest/dg/connect-lambda.html). Combine esos patrones en un flujo de trabajo JSONPath de muestra. El nombre de la función y el flujo de carga son ilustrativos. Dé a un flujo real permiso para llamar a su función Lambda específica y verifique el contrato de respuesta de la función antes de desplegarlo.

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": {
        "FunctionName": "scan-image-training",
        "Payload.$": "$"
      },
      "Retry": [
        {
          "ErrorEquals": ["Lambda.TooManyRequestsException"],
          "IntervalSeconds": 2,
          "MaxAttempts": 3,
          "BackoffRate": 2,
          "MaxDelaySeconds": 5
        }
      ],
      "Catch": [
        {
          "ErrorEquals": ["States.ALL"],
          "ResultPath": "$.scanError",
          "Next": "ProcessingFailed"
        }
      ],
      "End": true
    },
    "ProcessingFailed": {
      "Type": "Fail",
      "Error": "ScanFailed"
    }
  }
}
```

Si Lambda limita la llamada en cada intento, las esperas antes de reintentar son dos, cuatro y cinco segundos. El presupuesto de reintentos es de tres intentos adicionales tras la invocación inicial. Cuando se agotan los reintentos, el bloque Catch guarda la salida de error en `scanError` sobre una entrada con forma de objeto y transfiere el control a `ProcessingFailed`. Una respuesta exitosa de la función finaliza este ejemplo. En el sistema completo, conecte su resultado exitoso a un paso que decida qué hacer con el análisis y establezca el estado correspondiente. Una imagen mal formada que siempre fallará la validación es un caso distinto de una limitación temporal. Reintentos adicionales sobre un fallo permanente consumen tiempo sin recuperar el trabajo.

Para comprobar la definición sin crear una máquina de estados, guarde el JSON como `photo-scan.asl.json` y use el [comando de validación documentado](https://docs.aws.amazon.com/cli/latest/reference/stepfunctions/validate-state-machine-definition.html). Use credenciales configuradas de AWS CLI v2 en su entorno aislado y su Región.

```bash
aws stepfunctions validate-state-machine-definition --region eu-west-1 \
  --type STANDARD --definition file://photo-scan.asl.json \
  --severity WARNING
```

Inspeccione el resultado y los mensajes de diagnóstico. Un resultado `OK` aún puede contener advertencias. Una validación sintáctica exitosa no prueba el rol de ejecución, la función real ni su respuesta. En un ejercicio aislado, pruebe el resultado exitoso y un fallo temporal controlado. Confirme que los eventos duplicados de una misma carga no publiquen varios registros. Use el mismo ID de carga en cada paso para que un reintento pueda identificar cualquier operación completada.

Use un objeto de formación conocido y registre la hora en que la API acepta su carga, la hora en que inicia la primera tarea del flujo y la hora en que la aplicación muestra un estado final. Durante el ejercicio de fallo, conserve el ID de carga de entrada, el nombre del error y el tiempo de los intentos. Así un operador puede distinguir una cola lenta de retrasos por reintentos una vez iniciado el flujo. Si el operador repite un trabajo, reutilice su ID y asegúrese de que pueda reconocerse una miniatura o registro de metadatos ya completado. Por ejemplo, una miniatura puede usar una clave basada en la versión del objeto de entrada y las dimensiones elegidas. Compruebe que el reintento no sobrescriba una salida más reciente cuando un usuario subió una imagen de reemplazo.

El ejemplo captura errores que puede manejar a nivel de tarea. Revise las reglas documentadas de coincidencia de errores antes de usar `States.ALL` como respaldo general. Mantenga una alarma para ejecuciones que terminen sin escribir un estado final de aplicación.

## Elija un tipo de flujo de trabajo según el proceso de negocio

Step Functions Standard ofrece historial duradero de ejecución, admite flujos de hasta un año y puede esperar actividades como una revisión. La ejecución del flujo Standard tiene semántica exactly-once, mientras que los reintentos configurados pueden invocar una tarea de nuevo de forma intencionada. Diseñe operaciones externas capaces de reconocer trabajo repetido. Los flujos Express duran hasta cinco minutos. Express asíncrono ofrece ejecución at-least-once. Express síncrono ofrece ejecución at-most-once. Sus requisitos de reintento, registro e integración merecen una comprobación separada antes de cambiar de tipo de flujo. Seleccione el tipo de flujo según la duración máxima, el patrón de integración y el efecto de negocio de una repetición.

:::exam-lens Relacione procesamiento, orquestación y admisión con requisitos separados
Una solicitud puede volver mientras el trabajo posterior continúa. Una función Lambda ejecuta una tarea, Step Functions coordina pasos y una cola amortigua el trabajo. Un trabajo que no cabe en el límite de tiempo de Lambda necesita un entorno de ejecución compatible con su duración. Cuando una pregunta pida reintentos confiables, verifique qué haría una repetición sobre los datos ya escritos.
:::
