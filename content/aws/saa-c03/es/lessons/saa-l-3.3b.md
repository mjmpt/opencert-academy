---
id: saa-l-3.3b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.3]
lang: es
title: "Rendimiento de bases de datos: réplicas de lectura, caché, gestión de conexiones y migración"
summary: "Diagnostique la presión en la base de datos con evidencia de consultas y conexiones, y verifique la ruta de lectura y el corte de migración."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/USER_ReadRepl.html
    title: "Working with Amazon RDS DB instance read replicas"
    checked: 2026-12-23
    expect: ["read replica", "asynchronous"]
  - url: https://docs.aws.amazon.com/AmazonElastiCache/latest/dg/Strategies.html
    title: "Caching strategies for Memcached"
    checked: 2026-12-23
    expect: ["lazy loading", "write-through"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/DAX.consistency.html
    title: "DAX and DynamoDB consistency models"
    checked: 2026-12-23
    expect: ["strongly consistent", "negative caching"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.html
    title: "Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["connection", "pinning"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html
    title: "Troubleshooting for Amazon RDS Proxy"
    checked: 2026-12-23
    expect: ["describe-db-proxy-targets", "targethealth", "available"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Tasks.Creating.html
    title: "Creating an AWS DMS task"
    checked: 2026-12-23
    expect: ["ongoing replication", "schema conversion"]
  - url: https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html
    title: "AWS DMS data validation"
    checked: 2026-12-23
    expect: ["validation", "source", "target"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Las búsquedas de tarifas se atascan al comenzar la promoción
Un sitio de viajes recibe diez veces su tráfico normal al inicio de una oferta. Las solicitudes de búsqueda vuelven a consultar las mismas rutas. La aplicación abre muchas conexiones nuevas a la base de datos. El equipo de pagos también observa que el resumen de una reserva puede mostrar brevemente un estado anterior después de una compra correcta. Además, está previsto migrar una base de informes de Oracle a Aurora PostgreSQL. El ticket del cambio requiere evidencia para las mejoras de rendimiento y la migración.
:::

## Diagnostique por separado la consulta, la ruta de lectura y el pool de conexiones

Use CloudWatch Database Insights para bases de datos compatibles. Revise cuándo aumentó la carga y qué operaciones contribuyeron. Compare la carga y las esperas de la base con la latencia y los errores de la aplicación. Si una sentencia SQL representa una parte desproporcionada del trabajo, examine su plan y acceso a los datos. Si las búsquedas repetidas de tarifas generan carga, pruebe una caché acotada para rutas cuya obsolescencia sea aceptable. Si se leen muchas filas distintas y la aplicación puede tolerar el retraso de replicación, envíe el trabajo apropiado a una réplica de lectura. Si aumenta el número de conexiones mientras la base ejecuta poco trabajo útil, mida el tiempo para obtener y reutilizar conexiones antes de ampliar el cómputo.

| Síntoma | Cambio que se debe probar | Evidencia |
|---|---|---|
| Muchas lecturas idénticas | Caché de aplicación, como ElastiCache | Menor carga de lectura y resultados antiguos dentro del límite aceptado |
| Muchas lecturas distintas que toleran retraso | Réplica de lectura o endpoint lector de Aurora | Rendimiento de informes y retraso de réplica dentro de los requisitos |
| Se abre una sesión nueva por cada solicitud | RDS Proxy o pool de conexiones en la aplicación | Menos sesiones en la base con el mismo rendimiento de la aplicación |
| La respuesta se retrasa tras confirmar una compra al leer su resumen | Leer el resultado autorizado desde el escritor | La confirmación refleja la reserva almacenada |
| Hay que copiar cambios durante una migración de motor | DMS con conversión de esquema compatible y CDC | Conciliación del destino y retraso medido antes del corte |

Una réplica de lectura de RDS recibe actualizaciones de forma asíncrona. Puede descargar lecturas de la instancia principal, pero también acumular retraso cuando tiene carga. Los endpoints de lectores de Aurora distribuyen conexiones entre lectores aptos. Revise cómo funciona el pool del cliente para que unas pocas conexiones de larga duración no concentren demasiadas consultas en un único lector. Un endpoint lector no garantiza que la confirmación de una reserva vea la escritura recién confirmada. Lea la reserva confirmada desde el escritor o devuelva los valores autorizados de la transacción original. Mantenga las búsquedas y los informes en una réplica cuando sus requisitos de frescura toleren el retraso observado.

## Limite el efecto de los resultados obsoletos en caché

Para tarifas que el negocio permite mostrar con hasta 120 segundos de antigüedad, guarde la respuesta con las entradas que determinan el resultado. Una entrada de caché por ruta puede tener que distinguir cabina, moneda y fecha de viaje. Si cambia una tarifa mientras sigue almacenada la respuesta anterior, la búsqueda aún puede mostrar el importe antiguo. Confirme la tarifa actual al comprar y explique al viajero cualquier cambio antes de aceptar el pago. Mida la tasa de aciertos y las lecturas al origen después de un arranque en frío. Si todas las entradas populares vencen a la vez, el origen puede recibir una ráfaga de lecturas.

DynamoDB Accelerator (DAX) usa una caché en memoria para accesos repetidos a DynamoDB. Un acierto de caché en una solicitud eventualmente coherente puede reducir la latencia. DAX reenvía a DynamoDB las lecturas fuertemente coherentes y no almacena su respuesta. También puede guardar en caché respuestas vacías. Si un lector consulta un elemento inexistente antes de que se escriba, compruebe cuándo puede verlo una solicitud posterior. Adapte la caché a la coherencia requerida y a los patrones de acceso en frío y en caliente, y mida la respuesta de extremo a extremo.

Suponga que el sitio procesa 1.000 búsquedas de rutas cacheables por minuto. En un intervalo estable, ochocientas reutilizan una tarifa almacenada. Eso deja unas 200 consultas en el almacén de datos subyacente, antes de contar recargas u operaciones sin caché. Al comenzar la oferta, una caché fría puede enviar la mayoría de las búsquedas al almacén hasta que se llenen las entradas. Precargue rutas representativas durante una prueba y compare la carga cuando vencen. Mantenga separada la comprobación de la confirmación de reserva respecto a la búsqueda de tarifas. Así el equipo puede distinguir las mejoras aparentes en búsquedas cacheadas de las que afectan a las compras.

## Verifique el destino de RDS Proxy con el ejemplo documentado de CLI

La [guía de solución de problemas de RDS Proxy](https://docs.aws.amazon.com/AmazonRDS/latest/UserGuide/rds-proxy.troubleshooting.html) usa `describe-db-proxy-targets` para revisar la conexión del proxy con una base de datos. La adaptación de solo lectura siguiente selecciona la identidad del destino, el rol y su estado de salud. Sustituya el nombre de un proxy existente en su sandbox y su Región.

```bash
aws rds describe-db-proxy-targets --region eu-west-1 \
  --db-proxy-name fares-training \
  --query 'Targets[].{Resource:RdsResourceId,Role:Role,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

Esta proyección simulada muestra que el escritor registrado está disponible para el proxy. El estado de salud por sí solo no demuestra que el cliente de reservas pueda conectarse al proxy ni que el escritor cumpla su objetivo de latencia de consulta.

```json
[
  {"Resource":"fares-training-writer","Role":"READ_WRITE","State":"AVAILABLE","Reason":null}
]
```

RDS Proxy mantiene conexiones reutilizables con la base. Algunos comportamientos de la aplicación fijan una sesión a una conexión de base de datos. Antes de confiar en el pool para absorber picos, mida las conexiones en la base y la espera de conexión en la aplicación con el controlador y el patrón de consultas reales. En un sandbox, compare una conexión directa con el endpoint proxy previsto durante la misma ráfaga. Después, ejecute un checkout representativo y compruebe que termina cuando el endpoint de la base cambia tras una conmutación por error aprobada.

Si la base tiene 300 sesiones y la comparación con el proxy las reduce a 100 mientras el sitio completa el mismo número de reservas, revise el tiempo de espera de conexión y los errores para confirmar que la mejora se mantiene durante todo el ensayo. Una espera más larga en una capa anterior puede hacer que la base parezca menos ocupada mientras los clientes agotan su tiempo de espera. Si se pierde la conexión al completar una reserva, use su identificador estable para comprobar si la transacción se confirmó antes de repetir el checkout. Esa lectura determina qué respuesta da la aplicación al cliente y si hace falta un reintento.

```oca-walkthrough
{
  "id": "saa-l-3-3b-proxy-check",
  "mode": "flow",
  "platform": "Amazon RDS Proxy",
  "title": "Siga una solicitud de reserva a través del proxy",
  "caption": "Investigación simulada basada en la guía de solución de problemas de AWS RDS Proxy.",
  "trademark": "Amazon RDS y AWS son marcas comerciales de Amazon.com, Inc. o de sus filiales. OpenCert Academy no está afiliada a AWS.",
  "nodes": [
    {"id": "app", "label": "Aplicación", "sub": "Conectarse al endpoint del proxy"},
    {"id": "pool", "label": "Pool de conexiones", "sub": "Revisar espera y fijación"},
    {"id": "writer", "label": "Escritor de la base", "sub": "Inspeccionar TargetHealth"},
    {"id": "booking", "label": "Resultado de reserva", "sub": "Confirmar el pedido guardado"}
  ],
  "steps": [
    {"label": "Compruebe el endpoint del cliente", "note": "La configuración de conexión debe usar el endpoint proxy previsto. Un destino válido aún puede ser inaccesible desde esta ruta del cliente.", "activeNodes": ["app"]},
    {"label": "Mida el pool bajo carga", "note": "Compare el número de conexiones en la base con la espera de conexión en la aplicación. Más sesiones fijadas dejan menos conexiones disponibles para reutilizar.", "activeNodes": ["pool"]},
    {"label": "Lea el estado del destino", "note": "Revise TargetHealth del escritor. AVAILABLE significa que el proxy puede conectarse al destino.", "activeNodes": ["writer"]},
    {"label": "Verifique la transacción", "note": "Use el identificador único de la reserva para verificar que la aplicación confirmó exactamente la compra esperada.", "activeNodes": ["booking"]}
  ]
}
```

## Valide una migración antes de detener el origen

Para migrar de Oracle a Aurora PostgreSQL, evalúe la compatibilidad del esquema y los procedimientos almacenados antes de cargar los datos. AWS DMS Schema Conversion puede ayudar a convertir objetos compatibles e informar de los elementos que requieren cambios manuales. Una carga completa con captura de datos de cambios (CDC) puede seguir aplicando cambios del origen después de la transferencia inicial, para los motores y configuraciones compatibles. Mida la latencia del origen y del destino. Mantenga el tráfico de la aplicación en el origen hasta que el esquema y los datos de destino superen las comprobaciones de corte.

Use la [validación de datos de AWS DMS](https://docs.aws.amazon.com/dms/latest/userguide/CHAP_Validating.html) cuando corresponda y compruebe de forma independiente los totales del negocio y los registros representativos. En el corte, pause las escrituras mediante el procedimiento acordado, confirme que los cambios llegaron al destino y pruebe un informe con resultados conocidos. Registre el retraso, los registros discrepantes y la decisión de continuar o detenerse. Si la prueba falla, siga el plan de recuperación ensayado para el origen y verifique cómo se gestionarán las escrituras hechas en el destino durante la ventana de corte. La tarea de replicación configurada ayuda a reducir la interrupción. La duración del corte también depende del trabajo necesario para validar y reconectar la aplicación.

Para esta base de informes, compare el número de entradas vendidas por fecha y moneda, además de la suma de compras confirmadas. Incluya en el conjunto de prueba del origen una reserva tardía y otra cancelada. Compruebe los predicados equivalentes en la consulta convertida y compare los resultados con la misma hora de corte del origen. Una diferencia en el recuento puede revelar cambios en los filtros del origen o en el tratamiento de zonas horarias durante la conversión, incluso después de que la réplica se haya puesto al día.

:::exam-lens Elija un cambio que resuelva el cuello de botella observado
Use evidencia de consultas para ajustar la base de datos, una caché para lecturas repetidas, una réplica para lecturas que toleren retraso y un proxy ante la presión de conexiones. En una migración, distinga la conversión del esquema, el traslado de registros, la aplicación de cambios y la validación de la nueva ruta de lectura o escritura.
:::
