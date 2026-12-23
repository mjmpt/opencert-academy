---
id: saa-l-2.2c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.2]
lang: es
title: "Capa de datos resiliente: RDS Multi-AZ, Aurora, DynamoDB, durabilidad de S3 y RDS Proxy"
summary: "Elija opciones de protección de datos y conmutación por error, y verifique que la aplicación pueda reconectarse y proteger los pedidos confirmados."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/Concepts.MultiAZ.html
    title: "Configuring and managing a Multi-AZ deployment for Amazon RDS"
    checked: 2026-12-23
    expect: ["multi-az", "standby"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Concepts.AuroraHighAvailability.html
    title: "High availability for Amazon Aurora"
    checked: 2026-12-23
    expect: ["six storage nodes", "replica"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html
    title: "Amazon Aurora endpoint connections"
    checked: 2026-12-23
    expect: ["reader endpoint", "describe-db-clusters"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-global-database.html
    title: "Using Amazon Aurora Global Database"
    checked: 2026-12-23
    expect: ["global database", "switchover"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/GlobalTables.html
    title: "DynamoDB global tables"
    checked: 2026-12-23
    expect: ["multi-region eventual consistency", "multi-region strong consistency"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/PointInTimeRecovery_Howitworks.html
    title: "Enable point-in-time recovery in DynamoDB"
    checked: 2026-12-23
    expect: ["recoveryperiodindays", "35 days"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["rds proxy", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonS3/latest/userguide/DataDurability.html
    title: "Data protection in Amazon S3"
    checked: 2026-12-23
    expect: ["99.999999999%", "availability"]
  - url: https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html
    title: "Amazon EBS Multi-AZ volumes"
    checked: 2026-12-23
    expect: ["standby replica", "synchronously replicates"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Los pedidos quedaron fuera de línea tras el reinicio de la base de datos
Un minorista tiene una capa web sin estado y una única base de datos RDS for MySQL. Durante el mantenimiento, la base de datos se reinicia. Los servidores web abren conexiones a la vez y el pago permanece no disponible durante 20 minutos. El equipo debe acortar la recuperación ante un fallo de la instancia de base de datos preservando los pedidos confirmados. También debe demostrar que una restauración posterior puede recuperarse de una actualización masiva errónea.
:::

## Asigne un requisito de recuperación a cada almacén de datos

Una fila de pedido representa una transacción que debe sobrevivir a un host de base de datos fallido. Una sesión puede tener un requisito de recuperación distinto si el cliente puede volver a iniciar sesión. Un objeto de factura necesita retención duradera y una forma de recuperar una versión anterior si un operador lo sobrescribe. Comience con una expectativa separada de pérdida y recuperación para cada elemento. Esto permite comparar una política de almacenamiento con el comportamiento real esperado por el negocio.

La durabilidad se refiere a si los bytes almacenados sobreviven. La disponibilidad se refiere a si una solicitud de esos bytes tiene éxito cuando se realiza. Amazon S3 Standard está diseñado para un 99.999999999 por ciento de durabilidad y un 99.99 por ciento de disponibilidad al año. S3 Standard puede soportar la pérdida de toda una AZ. S3 One Zone-IA almacena datos de forma redundante en una sola AZ y encaja en datos que el equipo puede recrear si esa AZ se pierde. Para el historial de facturas del minorista, elija una clase que cumpla el requisito de AZ y habilite S3 Versioning si el equipo necesita versiones anteriores tras una sobrescritura. Pruebe cómo un operador localiza y restaura una versión previa. Los controles de retención y eliminación son decisiones separadas según lo que deba conservar el archivo de facturas.

Una instancia EC2 con un volumen EBS de una sola AZ sigue sujeta al límite de AZ de ese volumen. Un snapshot aporta un punto de recuperación para crear otro volumen. Montar un volumen desde un snapshot no reproduce pedidos creados después de ese punto. Los volúmenes Multi-AZ compatibles de tipo gp3 e io2 pueden replicar de forma síncrona hacia una AZ en espera. La [guía de volúmenes EBS Multi-AZ](https://docs.aws.amazon.com/ebs/latest/userguide/ebs-multi-az-volumes.html) explica cómo conmutar el volumen, montarlo en una instancia en espera y reiniciar la aplicación. La réplica en espera no puede usarse para lecturas ni escrituras hasta la conmutación por error. Si varias instancias necesitan archivos compartidos activos entre AZ, evalúe un sistema de archivos Regional Amazon EFS o una implementación Multi-AZ adecuada de Amazon FSx para el protocolo que admite la aplicación.

## Seleccione la disposición de la base de datos y el endpoint

Una implementación de instancia de base de datos RDS Multi-AZ tiene una copia en espera síncrona en una AZ distinta. RDS puede conmutar por error a esa copia. Las lecturas de aplicación usan la base de datos principal porque la copia en espera existe para conmutación. Si el requisito incluye atender lecturas desde instancias en espera, un clúster de base de datos RDS Multi-AZ para motores compatibles ofrece un escritor y dos réplicas en espera legibles en tres AZ. Compruebe el motor, la versión y la Región antes de elegir esa opción. Una réplica de lectura asíncrona es otra forma de descargar lecturas, con su propio retraso de replicación y comportamiento de promoción.

Aurora replica el volumen del clúster entre nodos de almacenamiento en múltiples AZ aunque el clúster tenga una sola instancia de base de datos. Para la conmutación de cómputo, coloque una Aurora Replica en una AZ distinta de la del escritor. Aurora puede promover una réplica existente. Sin ella puede tener que crear una instancia de reemplazo, lo que tarda más. Use el endpoint de clúster para escrituras de pedidos. Se conecta al escritor actual y permite a las aplicaciones reconectarse con el mismo endpoint tras una promoción. Use el endpoint de lector para informes que toleren retraso de replicación. Balancea conexiones hacia réplicas, de modo que un cliente con una conexión persistente no debe esperar que cada consulta salte a una réplica diferente.

Aurora Global Database añade Regiones secundarias para lecturas y recuperación ante desastres. La replicación desde la Región principal es asíncrona. Un cambio planificado (switchover) y una conmutación por error no planificada son operaciones distintas. En un ejercicio de interrupción, determine la última transacción recuperada y el tiempo para reanudar escrituras en la Región seleccionada. Un diseño de almacenamiento que aporta alta disponibilidad dentro de la Región principal tiene un límite de fallo distinto al de este diseño entre Regiones.

## Inspeccione la configuración de conexión antes de probar la conmutación

La [guía de endpoints de Aurora](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.Endpoints.html#Aurora.Endpoints.Viewing) muestra cómo recuperar atributos de endpoint usando `describe-db-clusters`. Esta versión de solo lectura limita la inspección a un clúster de entorno aislado y selecciona sus endpoints y miembros. Sustituya `orders-training` y la Región por los valores de su entorno aislado.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier orders-training \
  --query 'DBClusters[0].{Endpoint:Endpoint,ReaderEndpoint:ReaderEndpoint,Members:DBClusterMembers[].{Instance:DBInstanceIdentifier,Writer:IsClusterWriter}}' \
  --output json
```

Registre el miembro marcado como escritor y los endpoints antes del ejercicio. Tras una conmutación por error aprobada en el entorno aislado, inspeccione la salida de nuevo. Compruebe que el miembro seleccionado tenga ahora el rol de escritor y que la configuración de conexión de la aplicación siga usando el endpoint de clúster o su proxy previsto. Registre qué instancia y AZ alojaron cada miembro. La lista de miembros por sí sola no demuestra que las instancias estuvieran en AZ separadas ni que el pago de cara al cliente se haya recuperado.

RDS Proxy agrupa y reutiliza conexiones de base de datos. Esto puede evitar que una ráfaga de conexiones efímeras agote la base de datos y reducir la interrupción cuando las conexiones deban moverse a un nuevo escritor. Algunos comportamientos de aplicación fijan (pinning) una sesión de cliente a una conexión. Mida el recuento de conexiones y el pinning con el controlador y patrón de consultas reales antes de suponer que toda solicitud puede compartir un pool pequeño. Una transacción interrumpida aún puede devolver un error. Cuando su resultado sea incierto, consulte el ID estable de envío del cliente antes de reintentar. Mantenga una restricción en la base de datos para impedir dos pedidos con el mismo ID de envío.

Considere un pago que registra el pedido y luego pierde la conexión antes de recibir la confirmación del commit. Si el reintento usa el mismo ID de envío, el servicio puede comprobar si el pedido existe y devolver ese resultado al comprador. Si la réplica de informes va atrasada, una consulta allí puede omitir el pedido recién confirmado. Use el endpoint de escritor para comprobar el resultado. Instrumente por separado los errores de adquisición de conexión y ejecución de transacción para ver si el retraso se debe al pool, a una promoción o a una consulta pesada.

## Separe conmutación por error, replicación y recuperación a un punto en el tiempo

Para sesiones de DynamoDB que requieran acceso en varias Regiones, decida el modo de coherencia de las tablas globales al crearlas. La coherencia eventual multirregión (MREC) replica de forma asíncrona y resuelve cambios simultáneos con comportamiento de última escritura gana. La coherencia fuerte multirregión (MRSC) es una opción distinta con requisitos sobre la disposición de réplicas y Regiones. Verifique las Regiones compatibles y asegúrese de que las operaciones y el presupuesto de latencia se ajusten al modo elegido. Una tabla de sesiones de una sola Región aún puede usar la recuperación a un punto en el tiempo (PITR) de DynamoDB. Configure una ventana de recuperación de 1 a 35 días. Al restaurar a una nueva tabla, pruebe cómo llegará la aplicación a la nueva tabla y confirme sus ajustes antes de atender solicitudes.

Una actualización SQL errónea puede reflejarse en las copias redundantes casi al instante. Ensaye restaurar a un punto conocido previo a una actualización de formación intencionalmente errónea en una base aislada. Compare una muestra de ID de pedido y totales con los valores esperados. En el ejercicio separado de conmutación por error, capture la hora del último pedido confirmado, la primera reconexión, la primera escritura exitosa posterior al fallo y el número de envíos duplicados. Esto produce evidencia separada para la recuperación de infraestructura, de datos y de la experiencia del cliente.

:::exam-lens Elija el mecanismo para el fallo descrito
Use una implementación en espera para conmutación automática, una réplica legible o endpoint de lector para tráfico de lectura y un punto de recuperación para pérdida lógica de datos. Añada RDS Proxy cuando la presión de conexiones sea parte del fallo. Pregunte si la resiliencia deseada debe abarcar AZ o Regiones enteras antes de elegir el modo de base de datos.
:::
