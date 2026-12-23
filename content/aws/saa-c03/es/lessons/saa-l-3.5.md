---
id: saa-l-3.5
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.5]
lang: es
title: "Ingesta y streaming de datos: Kinesis, Firehose, MSK y patrones de ingesta"
summary: "Elija un patrón de ingesta, dimensione un flujo según los registros y los bytes, y gestione un lote de productor parcialmente correcto."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/streams/latest/dev/introduction.html
    title: "What is Amazon Kinesis Data Streams?"
    checked: 2026-12-23
    expect: ["data streams", "shard"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/service-sizes-and-limits.html
    title: "Amazon Kinesis Data Streams quotas and limits"
    checked: 2026-12-23
    expect: ["1,000 records/sec", "10 mib"]
  - url: https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html
    title: "Develop Kinesis Data Streams producers"
    checked: 2026-12-23
    expect: ["failedrecordcount", "partition key"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html
    title: "AWS CLI reference: kinesis put-records"
    checked: 2026-12-23
    expect: ["raw-in-base64-out", "partitionkey"]
  - url: https://docs.aws.amazon.com/firehose/latest/dev/what-is-this-service.html
    title: "What is Amazon Data Firehose?"
    checked: 2026-12-23
    expect: ["apache iceberg", "deliver"]
  - url: https://docs.aws.amazon.com/msk/latest/developerguide/what-is-msk.html
    title: "What is Amazon MSK?"
    checked: 2026-12-23
    expect: ["apache kafka", "msk serverless"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Las lecturas de los contadores saturan la base al inicio de cada minuto
Dos millones de contadores envían una lectura cada minuto. La empresa necesita alertas en segundos y una copia duradera para análisis posteriores. Hoy cada solicitud abre una conexión a una base de datos relacional. Los trabajadores se ralentizan cuando muchos dispositivos informan a la vez. El ticket pide consumidores independientes para alertas y archivado, una forma de volver a procesar trabajo pendiente y capacidad suficiente tanto para la cantidad de registros como para el volumen de datos.
:::

## Elegir quién lee el evento y cuándo debe llegar

Una carga por lotes puede aceptar una exportación diaria y procesar un archivo completo. Una carga de streaming debe actuar mientras llegan los eventos. Defina por separado el plazo de las alertas y el destino del archivo. El consumidor de alertas quizá deba examinar cada lectura en segundos. Un proceso de entrega a S3 puede agrupar varios eventos en objetos mayores si los analistas pueden esperar el búfer. Guarde el ID del dispositivo, el ID del evento y la hora medida por el dispositivo para detectar repeticiones e interpretar eventos tardíos.

| Necesidad | Servicio o patrón | Qué verificar |
|---|---|---|
| Varios consumidores necesitan reproducir datos y usar puntos de control independientes | Kinesis Data Streams o Amazon MSK | Cada consumidor puede reanudar dentro del periodo de retención configurado |
| Los productores y consumidores existentes usan las API de Kafka | Amazon MSK | Claves, temas y particiones, grupos de consumidores y compatibilidad del cliente |
| Entregar datos almacenados en búfer a un destino S3 | Amazon Data Firehose | Tiempos de entrega, resultados de conversión de formato y registros no entregados |
| Unir lecturas con umbrales y calcular una ventana móvil | Consumidor de procesamiento de streaming, como Managed Service for Apache Flink | Resultado para lecturas tardías o duplicadas y regla de retraso de la ventana |
| Asignar una unidad de trabajo a uno de varios trabajadores | Amazon SQS | Confirmación y procesamiento seguro frente a repeticiones |

Kinesis Data Streams conserva datos para que consumidores independientes puedan leerlos dentro del periodo de retención. Compruebe si los consumidores comparten el rendimiento de lectura o utilizan enhanced fan-out, con rendimiento y coste propios. Amazon MSK conserva el protocolo y el ecosistema Kafka para aplicaciones existentes. Los offsets de grupos de consumidores forman parte de su modelo de reproducción. Amazon Data Firehose administra la entrega a destinos compatibles y puede transformar o convertir datos admitidos. Conserve el flujo u otra fuente autoritativa para consumidores de aplicaciones que necesiten reproducción independiente. El búfer de entrega de Firehose tiene tiempos distintos a los de un consumidor sensible a la latencia que lee directamente del flujo.

## Dimensionar ambos límites de rendimiento y comprobar la distribución

Dos millones de registros por minuto equivalen a unos 33 333 registros por segundo si los envíos se distribuyen uniformemente. Con 500 bytes por registro, son aproximadamente 16,7 millones de bytes por segundo. En modo aprovisionado, cada shard admite hasta 1 000 registros por segundo o 1 MB por segundo de escritura. El límite de registros exige al menos 34 shards, aunque unos 17 bastarían para el cálculo de bytes decimales solamente. Es un mínimo antes de añadir capacidad para picos, reintentos o claves de partición desiguales. Si al inicio del minuto llega el doble de la tasa media y el volumen crece en proporción, la estimación sube a 67 shards solo por el límite de registros.

Una clave de partición basada en el ID del dispositivo ofrece muchos valores distintos. Compruebe la distribución observada. Un único dispositivo que envía con frecuencia inusual todavía puede concentrar una carga desproporcionada en su shard. Use un identificador coherente para asociar eventos que deben procesarse juntos y conserve una marca de tiempo o secuencia por dispositivo para detectar llegadas fuera de orden. AWS documenta una carga útil de hasta 10 MiB por registro de Kinesis y describe los registros grandes como capacidad de ráfaga. Use los límites de escritura sostenida y la distribución real de tamaños para decidir cómo transportar muestras grandes. El modo bajo demanda cambia la forma de administrar capacidad, pero sigue siendo necesario considerar cuotas, claves sobrecargadas y crecimiento previsto.

Al medir capacidad, registre la tasa media y el mayor pico breve. Un servicio que recibe 33 333 lecturas por segundo de media todavía puede recibir un lote mucho mayor si los dispositivos se sincronizan en el mismo minuto. Si la flota lo permite, escalone los envíos y compare el pico resultante. Mantenga capacidad libre para que un consumidor recupere su acumulación. Registre por separado el throttling del productor y la antigüedad de la lectura pendiente más antigua, para que un aumento de capacidad de escritura no oculte un consumidor de alertas lento.

## Ejecutar el ejemplo por lotes del proveedor con registros de entrenamiento

El [ejemplo AWS CLI de Kinesis PutRecords](https://docs.aws.amazon.com/cli/latest/reference/kinesis/put-records.html#examples) envía en una llamada registros con distintas claves de partición. Esta adaptación usa un flujo que el alumno ya creó en un entorno de pruebas y dos eventos desechables de contadores. Sustituya el nombre ilustrativo del flujo y la Región. La opción de entrada sin codificación permite que el contenedor JSON transporte cada registro como una cadena que la CLI envía como datos binarios.

```bash
aws kinesis put-records --region eu-west-1 --stream-name meter-training \
  --cli-binary-format raw-in-base64-out \
  --records '[{"Data":"{\"eventId\":\"E-001\",\"kwh\":1.82}","PartitionKey":"meter-4417"},{"Data":"{\"eventId\":\"E-002\",\"kwh\":2.04}","PartitionKey":"meter-7025"}]'
```

La [guía de productores de AWS](https://docs.aws.amazon.com/streams/latest/dev/developing-producers-with-sdk.html) muestra un lote con operaciones correctas y fallidas. Esta salida simulada usa la misma forma de respuesta. La primera entrada se procesó correctamente. La segunda devolvió un error de rendimiento del shard. El orden de la respuesta permite al cliente relacionar cada resultado con la entrada original.

```json
{
  "FailedRecordCount": 1,
  "Records": [
    {"SequenceNumber": "21269319989900637946712965403778482371", "ShardId": "shardId-000000000001"},
    {"ErrorCode": "ProvisionedThroughputExceededException", "ErrorMessage": "Write capacity exceeded"}
  ]
}
```

Vuelva a enviar la entrada fallida después del retraso de reintento aplicable y conserve su ID de evento. Reintentar todo el lote puede duplicar entradas ya aceptadas. Si el cliente pierde la respuesta completa, el resultado es incierto. Por eso los consumidores deben procesar cada evento de forma segura frente a repeticiones mediante su ID. Un registro posterior puede llegar al flujo antes de que se reintente otro anterior. Use un diseño de orden apropiado para requisitos que no toleren ese reordenamiento.

```oca-lab
{
  "id": "saa-l-3-5-batch-retry",
  "type": "branch",
  "title": "Gestionar un lote de Kinesis parcialmente correcto",
  "prompt": "El ejemplo de AWS CLI devuelve un número de secuencia y un error de rendimiento. Decida qué enviar después y cómo debe tratar las repeticiones el consumidor.",
  "trademark": "Amazon Kinesis and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "start": "response",
  "nodes": {
    "response": {
      "prompt": "E-001 se procesó y E-002 devolvió un error de rendimiento. ¿Qué vuelve a enviar?",
      "choices": [
        {"label":"Reintentar E-002 con el mismo ID de evento después de esperar","verdict":"best","explain":"La respuesta identifica la entrada fallida. Mantenga el ID de evento en todos los intentos.","next":"duplicate"},
        {"label":"Volver a enviar ambos eventos de inmediato","verdict":"avoid","explain":"El evento aceptado puede entregarse de nuevo y los reintentos inmediatos pueden añadir presión.","next":"response"}
      ]
    },
    "duplicate": {
      "prompt": "Tras una interrupción de red, un consumidor recibe E-002 dos veces. ¿Cómo debe aplicar el efecto?",
      "choices": [
        {"label":"Comparar E-002 con el registro duradero de procesamiento","verdict":"best","explain":"Un ID estable permite detectar una entrega repetida antes de escribir otro resultado."},
        {"label":"Tratar la segunda entrega como otra lectura del dispositivo","verdict":"avoid","explain":"Una entrega repetida puede ser un reintento del evento original. Compruebe el ID antes de aplicarlo.","next":"duplicate"}
      ]
    }
  }
}
```

## Observar las dos rutas de consumidores durante el pico

Registre los registros de productor limitados, la antigüedad de los datos en cada consumidor de alertas y los datos pendientes de archivo más antiguos. Una operación de productor correcta no garantiza que ambas salidas hayan procesado el registro. Envíe por la canalización una ventana de prueba con IDs conocidos. Compare las alertas con las lecturas fuera de rango previstas y cuente los IDs esperados en el archivo. Vuelva a ejecutar un subconjunto desde una posición guardada del consumidor sin generar alertas duplicadas. Incluya una lectura posterior a la ventana de tiempo prevista y compruebe que la aplicación la trata según la política acordada.

Limite el acceso a las operaciones previstas del productor y de los consumidores. Si un destino puede rechazar un registro después de que el origen lo acepte, conserve el estado duradero del evento o un proceso de conciliación posterior. Defina objetivos de retención y recuperación que permitan ponerse al día dentro de la ventana de reproducción. Registre por separado el tiempo hasta la alerta, hasta el objeto archivado y los resultados de reproducción.

Use un conjunto de entrenamiento con una lectura dentro del rango, otra por encima del umbral de alerta y un evento duplicado. Si la prueba de umbral genera una alerta y el archivo contiene dos IDs de evento distintos, confirme que corresponden a las lecturas previstas. Repita con una entrada retrasada deliberadamente. Documente si actualiza una ventana calculada o entra en un proceso separado para datos tardíos.

:::exam-lens Comprobar por separado reproducción, entrega y capacidad
Use un flujo retenido cuando los consumidores necesiten puntos de control y reproducción. Use Firehose cuando el trabajo que se desea automatizar sea entregar a un destino compatible. Dimensione un flujo aprovisionado según registros y bytes por segundo; después, compruebe el sesgo y las tasas máximas. Inspeccione cada resultado de una escritura por lotes.
:::
