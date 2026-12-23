---
id: saa-l-3.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: es
title: "Elegir bases de datos de alto rendimiento: motores, relacionales frente a no relacionales y opciones especializadas"
summary: "Adapte el modelo de datos, el patrón de acceso y los requisitos de frescura a una base de datos y verifique el costo de una consulta representativa."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/Introduction.html
    title: "What is Amazon DynamoDB?"
    checked: 2026-12-23
    expect: ["key-value", "document"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html
    title: "DynamoDB read and write operations"
    checked: 2026-12-23
    expect: ["4 kb", "strongly consistent", "one-half read unit"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html
    title: "Amazon DynamoDB examples using AWS CLI"
    checked: 2026-12-23
    expect: ["get-item", "return-consumed-capacity"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/CHAP_Limits.html
    title: "Quotas and constraints for Amazon Aurora"
    checked: 2026-12-23
    expect: ["256 tib", "128 tib", "storage size limits"]
  - url: https://docs.aws.amazon.com/memorydb/latest/devguide/what-is-memorydb.html
    title: "What is Amazon MemoryDB?"
    checked: 2026-12-23
    expect: ["valkey", "redis oss"]
  - url: https://docs.aws.amazon.com/redshift/latest/mgmt/welcome.html
    title: "What is Amazon Redshift?"
    checked: 2026-12-23
    expect: ["data warehouse", "serverless"]
  - url: https://docs.aws.amazon.com/timestream/latest/developerguide/AmazonTimestreamForLiveAnalytics-availability-change.html
    title: "Amazon Timestream for LiveAnalytics availability change"
    checked: 2026-12-23
    expect: ["close new customer access", "6/20/25"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El lanzamiento de un juego combina cuatro cargas de base de datos
Un juego móvil necesita consultar perfiles por ID de jugador, mantener un registro de inventario de los artículos comprados, mostrar una clasificación y generar cada noche un informe de retención. El primer prototipo coloca todo en una instancia MySQL. El informe escanea tantos datos que retrasa las solicitudes de perfil durante el pico de la tarde. El ticket de arquitectura pide un modelo de datos separado y una comprobación de rendimiento para cada flujo.
:::

## Defina primero el contrato de lectura y escritura

Describa qué conoce la aplicación antes de solicitar los datos. Para buscar un perfil se conoce el ID del jugador y se lee un elemento. La clasificación consulta las cien puntuaciones principales y tolera una breve demora de actualización. Una compra debe registrar conjuntamente un pedido y un cambio de inventario. El informe de retención recorre el historial de eventos, agrupa registros y combina varios conjuntos de datos. Cada operación tiene una forma de solicitud y un requisito de coherencia distintos. Copiar el esquema de una operación a los demás sistemas puede encarecer las nuevas rutas de lectura y escritura o dificultar su verificación.

| Operación | Candidato | Motivo para evaluarlo |
|---|---|---|
| Consultar o actualizar un jugador mediante un identificador estable | DynamoDB | Acceso directo a un elemento y posibilidad de distribuir el tráfico entre muchas claves de jugador |
| Registrar una compra y conciliar el inventario relacionado | Amazon RDS o Amazon Aurora | Esquema relacional, joins, restricciones y semántica de transacciones |
| Clasificar puntuaciones con lecturas y cambios rápidos en memoria | ElastiCache con un motor compatible o MemoryDB | Determinar si el almacén es una caché adicional o si se necesita una base de datos en memoria persistente como sistema principal |
| Recorrer y agregar el historial de retención | Redshift o una arquitectura analítica con Athena y S3 | Ejecutar el análisis de forma independiente de las rutas de perfil y compra |

Amazon RDS ofrece motores relacionales administrados. Elija un motor según la compatibilidad con la aplicación, las funciones SQL y los requisitos de migración. Aurora admite compatibilidad con motores MySQL y PostgreSQL y utiliza un volumen de clúster distribuido. El máximo admitido para el volumen depende de la versión del motor. La documentación actual de AWS indica hasta 256 TiB para versiones compatibles y límites inferiores, como 128 TiB, para otras. Verifique la compatibilidad de extensiones y los límites de tamaño con la versión concreta que incluya el plan. Para una lectura que deba reflejar una compra recién confirmada, utilice el escritor del clúster.

Para una clasificación, un conjunto ordenado puede guardar una puntuación y ofrecer operaciones de rango. Compruebe qué ocurre cuando dos jugadores empatan y cuando una actualización llega duplicada. Decida si es posible reconstruir la clasificación a partir de un conjunto persistente de resultados de partidas. Una clasificación que puede reconstruirse puede residir detrás de una caché. Si un servicio con estado usa estructuras en memoria como base principal, necesita un diseño de durabilidad. Amazon MemoryDB ofrece compatibilidad con Valkey y Redis OSS. Compare el motor y las versiones de comandos elegidos con el cliente de la aplicación, y mida una consulta de rango representativa.

Los almacenes especializados pueden expresar directamente otros patrones de acceso. Amazon Neptune se adapta a recorridos entre relaciones. Amazon DocumentDB puede servir para cargas documentales compatibles con MongoDB, tras evaluar la compatibilidad de funciones. Amazon OpenSearch Service sirve para búsquedas y análisis de registros. Para métricas con marcas de tiempo, evalúe una oferta de series temporales. Amazon Timestream for LiveAnalytics dejó de aceptar clientes nuevos en junio de 2025, por lo que, al diseñar un despliegue nuevo, compruebe qué opción de series temporales está disponible.

## Mida la capacidad de lectura con una clave DynamoDB representativa

Modele la tabla de perfiles alrededor de la clave que ya conoce el servicio. Con una clave de partición `playerId`, una solicitud puede obtener el elemento de ese jugador. Si la tabla también tiene una clave de ordenación, proporcione ambas partes a `GetItem`. Si el equipo de soporte necesita listar muchos jugadores por otra clave, diseñe una ruta de consulta apropiada e incluya en el diseño su costo y sus efectos en las escrituras. No concentre todos los eventos de un día con mucha actividad en una sola clave. Tener muchos valores distintos solo ayuda si el tráfico se reparte de verdad entre ellos.

El [ejemplo de AWS CLI para GetItem de DynamoDB](https://docs.aws.amazon.com/cli/latest/userguide/cli_dynamodb_code_examples.html) recupera un elemento e informa de la capacidad de lectura consumida. La siguiente adaptación de solo lectura supone una tabla de entrenamiento existente con una clave de partición de tipo cadena `playerId` y sin clave de ordenación. Sustituya el nombre de la tabla, el ID de prueba y la Región. Para este cálculo, use un perfil desechable cuyo tamaño medido sea de 4 KB a 8 KB.

```bash
aws dynamodb get-item --region eu-west-1 --table-name PlayersTraining \
  --key '{"playerId":{"S":"player-991"}}' \
  --consistent-read --return-consumed-capacity TOTAL \
  --query 'ConsumedCapacity.{Table:TableName,Units:CapacityUnits}' \
  --output json
```

La [guía de lectura y escritura de DynamoDB](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/read-write-operations.html) describe unidades de lectura de 4 KB. Para un elemento de 6 KB, redondee hacia arriba a dos unidades. En este ejemplo, una lectura fuertemente coherente consume dos unidades. Una lectura eventualmente coherente del mismo elemento consume una, y una lectura transaccional de tamaño equivalente consume cuatro. En modo aprovisionado, unas 500 lecturas fuertemente coherentes por segundo de elementos así requieren 1.000 unidades de capacidad de lectura para esas solicitudes. El tráfico de otras partes de la tabla o de sus índices también consume capacidad. El comando de solo lectura proyecta el consumo real sin imprimir el perfil.

La capacidad bajo demanda es útil cuando resulta difícil predecir los patrones de llegada. Sigue sujeta a cuotas y comportamiento de escalado, así que pruebe el pico esperado y supervise las solicitudes limitadas y la latencia. El modo aprovisionado permite definir capacidad para una demanda estable y usar Auto Scaling. En ambos modos, modele la distribución del tamaño de elementos, el rendimiento máximo y las escrituras adicionales causadas por índices. Una prueba de carga con perfiles diminutos no representa una tabla de producción con atributos de inventario grandes.

Para el diseño del inventario, compare el costo de cargar un perfil junto con todos sus elementos históricos con el de usar una clave que recupere solo el equipamiento activo. Si las comprobaciones de límites y la mayoría de pantallas de juego solo necesitan ese equipamiento, puede convenir almacenarlo en un elemento distinto de los artículos cosméticos archivados. Mida el tamaño real de los atributos serializados. Compruebe si los datos del jugador caben bajo el primer límite de unidades de lectura y qué ocurre cuando el jugador añade artículos. Mantenga las reglas transaccionales o de validación para los cambios que afecten a varios elementos.

## Compruebe los límites entre servicios con transacciones y análisis

Durante el ensayo, cree un pago sintético y un cambio de inventario, y verifique que la aplicación registre ambos de forma conjunta según el contrato de transacción acordado. Verifique una lectura de perfil con la configuración de coherencia adecuada. Ejecute dos veces el mismo resultado de partida y confirme que la clasificación aplica la política de actualización prevista. Antes de probar datos de producción, ejecute la consulta de retención con un conjunto pequeño de eventos conocidos. Incluya el número de registros analizados y rechazados, y la hora de corte del informe. Esa evidencia permite revisar por separado el comportamiento de la base de datos y el análisis.

Para comparar la aplicación rediseñada con el prototipo anterior, ejecute el informe de retención durante el mismo tráfico controlado de jugadores que se usó en la prueba de referencia. Mida por separado la duración del informe y la latencia de las solicitudes de perfil. Antes de cambiar el tamaño de la base de perfiles, compruebe si se satura una dependencia compartida de ingesta. Confirme que el informe nocturno aislado sigue usando el historial esperado de compras y jugadores cuando llegan datos tardíos.

Si la consulta puntual tiene un objetivo de latencia de microsegundos, mida qué proporción de las lecturas se repite y puede tolerar coherencia eventual antes de elegir un acelerador. Un fallo de caché o una lectura fuertemente coherente puede requerir acceso a la tabla DynamoDB subyacente. Compare la carga mixta completa y las solicitudes almacenadas en caché. Si un elemento crece mucho con el tiempo, separe los datos que la ruta de perfil usa rara vez, siempre que el modelo de acceso lo permita, para que las lecturas repetidas sigan siendo pequeñas.

:::exam-lens Decida según el patrón de acceso y el requisito de corrección
Use almacenamiento relacional para las transacciones y joins que necesita la aplicación, DynamoDB para el acceso por claves diseñado y un motor analítico para escaneos grandes. Distintas formas de carga pueden usar representaciones distintas del mismo historial de eventos. Compruebe coherencia y tamaño de elemento antes de convertir una tasa de solicitudes en una estimación de capacidad.
:::
