---
id: saa-l-3.2b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.2]
lang: es
title: "Procesamiento por lotes, big data y cómputo dirigido por eventos: tamaño de Lambda, AWS Batch, EMR y Fargate"
summary: "Elija un modelo de cómputo de AWS para eventos, programación por lotes o analítica distribuida, y mida su plazo y rendimiento."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/lambda/latest/dg/gettingstarted-limits.html
    title: "Lambda quotas"
    checked: 2026-12-23
    expect: ["30 minutes", "90 minutes", "10,240 mb"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/lambda-managed-instances-best-practices.html
    title: "Best practices for Lambda Managed Instances"
    checked: 2026-12-23
    expect: ["90 minutes", "synchronous invocations"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-memory.html
    title: "Configuring Lambda function memory"
    checked: 2026-12-23
    expect: ["10,240", "128 mb"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html
    title: "Lambda examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-function-configuration", "get-function-concurrency"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/what-is-batch.html
    title: "What is AWS Batch?"
    checked: 2026-12-23
    expect: ["batch", "fully managed"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/compute_environments.html
    title: "Compute environments for AWS Batch"
    checked: 2026-12-23
    expect: ["job queues", "compute environments"]
  - url: https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html
    title: "AWS Batch job timeouts"
    checked: 2026-12-23
    expect: ["timeout", "fargate"]
  - url: https://docs.aws.amazon.com/emr/latest/EMR-Serverless-UserGuide/emr-serverless.html
    title: "What is Amazon EMR Serverless?"
    checked: 2026-12-23
    expect: ["spark", "hive"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS"
    checked: 2026-12-23
    expect: ["fargate", "task definition"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tres cargas de medios comparten un plazo
Una empresa de medios recibe clips durante todo el día y publica un informe de calidad cada mañana. Cada clip nuevo necesita una comprobación ligera de metadatos. La transcodificación completa puede tardar más de una hora por archivo y debe terminar antes de la publicación. El equipo de informes agrega varios días de registros de eventos con Spark. Quiere reducir el trabajo de infraestructura, identificar qué archivo falló y poder reproducir las suposiciones de capacidad que sustentan su compromiso de entrega.
:::

## Mida la forma del trabajo antes de elegir el cómputo

| Requisito | Opción de cómputo | Consideración principal para el dimensionamiento |
|---|---|---|
| Validar metadatos de cada carga cuando llegan eventos | AWS Lambda Event Functions | Duración de invocación, memoria, concurrencia y comportamiento del origen de eventos |
| Programar muchos trabajos de contenedor relacionados con políticas de reintento y cola | AWS Batch | Orden de cola, capacidad del entorno de cómputo, vCPU y memoria por trabajo, y plazo |
| Ejecutar una tarea prolongada de contenedor de forma independiente | Amazon ECS en AWS Fargate | CPU y memoria de la tarea, inicio, estado de la aplicación y necesidad de un programador externo |
| Ejecutar una agregación Spark distribuida existente | Amazon EMR Serverless | Trabajadores, tareas paralelas, ubicación de los datos y costo de inicio y spill |

Para comprobar los metadatos, use una función Lambda pequeña con un origen de eventos adecuado para la carga. Registre la clave y la versión del objeto de entrada como identificador, de modo que el consumidor pueda reconocer un resultado anterior. Si un archivo no tiene un formato válido, el estado del trabajo debe permitir identificarlo. Una oleada repentina de cargas puede acumular eventos pendientes. En un flujo asíncrono, supervise la antigüedad y los errores de la cola o de la ruta de eventos. El número de cargas aceptadas correctamente no mide por sí solo el procesamiento terminado.

Una función Lambda Event Function bajo demanda permite hasta 30 minutos por invocación. Lambda Managed Instances permite hasta 30 minutos para llamadas síncronas y hasta 90 minutos para llamadas asíncronas y llamadas elegibles de mapeos de origen de eventos. La documentación de Lambda Managed Instances describe excepciones para mapeos de origen de eventos de Amazon MQ y Amazon DocumentDB. El cliente síncrono puede tener un límite de espera menor, por lo que el timeout de la función no define el tiempo de espera completo de la solicitud. Para una transcodificación continua que dure 100 minutos, elija una ruta basada en contenedores. Para trabajos elegibles que duren menos de 90 minutos, compare el costo y la operación de Managed Instances con los requisitos de duración, entorno de ejecución y manejo de eventos.

## Inspeccione una versión desplegada antes de ajustar la memoria

El [ejemplo de AWS CLI para get-function-configuration](https://docs.aws.amazon.com/cli/latest/userguide/cli_lambda_code_examples.html) inspecciona una versión publicada al añadir su número al nombre de la función. Esta adaptación de solo lectura selecciona el entorno de ejecución, la memoria y el timeout de la función de metadatos de medios. Use un perfil de sandbox ya configurado y sustituya la versión publicada de entrenamiento y la Región. La proyección evita mostrar la configuración de entorno de la función en la salida.

```bash
aws lambda get-function-configuration --region eu-west-1 \
  --function-name 'clip-metadata-training:2' \
  --query '{Version:Version,Runtime:Runtime,MemoryMB:MemorySize,TimeoutSeconds:Timeout}' \
  --output json
```

La versión importa porque la configuración candidata podría estar en una versión nueva publicada, mientras que el origen de eventos de producción todavía invoca la versión anterior o apunta a un alias. En el ejercicio, registre el destino del origen de eventos y la versión que se ejecutó realmente. El timeout configurado es un límite superior. Use la duración observada para evaluar el efecto del tamaño de memoria.

En Lambda bajo demanda, la CPU se asigna en proporción a la memoria. Suponga que una ejecución de entrenamiento con el mismo conjunto de entradas tarda 1,2 segundos con 512 MB y 0,5 segundos con 1.024 MB. En unidades simplificadas de memoria por duración, la primera configuración consume cerca de 0,6 GB-segundos y la segunda cerca de 0,5 GB-segundos. El cobro real puede incluir otros factores. Compare la memoria configurada con la duración facturada para archivos representativos. Incluya pruebas con la entrada más grande y errores causados por dependencias lentas. Aumentar memoria en una carga que espera una API posterior puede acelerar menos que hacerlo en una transformación limitada por CPU.

Use la concurrencia para calcular una estimación inicial. Si la función recibe 200 solicitudes por segundo y cada una se ejecuta en promedio durante medio segundo, bajo estas suposiciones la carga estable necesita unas 100 ejecuciones simultáneas. Añada margen para la variación y compruebe que el almacén de metadatos posterior pueda atender el tráfico. Si la concurrencia reservada limita la función a 80, parte del trabajo puede sufrir throttling o quedar almacenado en búfer, según la configuración de invocación y cola. Mida la antigüedad de la cola y la tasa de finalización junto con la concurrencia.

## Defina la cola por lotes y la evidencia de finalización

AWS Batch programa trabajos. Una definición de trabajo describe requisitos como la imagen del contenedor y sus recursos. Una cola de trabajos envía los trabajos presentados a su entorno de cómputo asociado. Elija capacidad compatible, como EC2 o Fargate, según el tipo de trabajo, el presupuesto operativo y el control necesario sobre las opciones de instancia. Use colas separadas si las prioridades de programación para publicaciones y reprocesamientos de menor prioridad son distintas. Revise la capacidad máxima y compruebe que los trabajos con requisitos específicos quepan en los recursos disponibles.

Mida por separado el tiempo de espera de capacidad y el de procesamiento. Un trabajo puede incumplir su plazo aunque el cómputo funcione correctamente, si el inicio o la espera en cola consumen la mayor parte del intervalo. Suponga que la última carga llega a las 03:00 y la publicación es a las 06:00. Quince minutos de espera, 100 minutos de procesamiento y 20 minutos de verificación suman 135 minutos y dejan 45 minutos para recuperarse. Una ejecución completa de nuevo podría incumplir el plazo. Guarde puntos de control recuperables o divida el trabajo si el codificador lo admite. Un reintento correcto debe evitar publicar un recurso parcial o duplicado.

Si cada codificador necesita cuatro vCPU y la cola debe ejecutar doce codificadores a la vez, el plan de cómputo necesita al menos 48 vCPU disponibles para esos trabajos. La estimación también supone que los trabajadores seleccionados satisfacen la memoria requerida por trabajo y que el almacenamiento de salida admite escrituras simultáneas. Supervise cuántos codificadores están en cola y en ejecución, además del tiempo de espera del trabajo más antiguo. Estos datos ayudan a distinguir una falta de capacidad de una entrada excepcionalmente grande y lenta.

Configure el timeout y los reintentos según el comportamiento documentado. La [guía de timeouts de AWS Batch](https://docs.aws.amazon.com/batch/latest/userguide/job_timeouts.html) distingue un intento fallido que puede volver a ejecutarse según la política de un trabajo que AWS Batch finaliza por superar el timeout. Este último no se reintenta. No se debe esperar que los trabajos en Fargate duren más de 14 días. Los trabajos de medios son más cortos, pero el equipo todavía necesita medir cancelaciones, reintentos y limpieza de resultados intermedios.

## Compruebe el resultado de Spark por separado del estado del cómputo

EMR Serverless proporciona un entorno de ejecución para marcos compatibles, como Spark y Hive, sin que el equipo tenga que operar un clúster. Para el informe de calidad, asigne a la aplicación Spark las entradas de S3, los permisos de ejecución y el formato de salida. Particionar la entrada por fecha puede reducir el trabajo cuando el análisis solo lee los últimos días. El rendimiento también depende de la distribución y el sesgo de los datos. El estado correcto de un trabajo solo confirma que la consulta terminó sin error. Compruebe los recuentos de filas y una agregación de referencia con un conjunto de datos pequeño y controlado.

Después, el equipo puede registrar la distribución de duración de las comprobaciones de metadatos, los trabajos de Batch más largos y antiguos, y la salida y hora de finalización del trabajo Spark. Haga un ejercicio con entradas tardías y presión de capacidad. Confirme si el diseño aún alcanza la hora de publicación o si debe aplicar una hora de corte acordada. Evalúe cada opción de cómputo según el factor limitante observado en su carga.

:::exam-lens Relacione duración de ejecución, empaquetado y programación
Lambda sirve para procesar eventos dentro de los límites de invocación y del cliente que llama. Fargate aporta cómputo para contenedores, y Batch añade programación de trabajos y colas. EMR Serverless encaja con marcos compatibles de analítica distribuida. Verifique el plazo sumando espera en cola, inicio, procesamiento y validación.
:::
