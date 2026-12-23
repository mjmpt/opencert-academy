---
id: saa-l-4.3
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.3]
lang: es
title: "Bases de datos optimizadas en costes: modos de capacidad, opciones sin servidor y compromisos"
summary: "Mida la utilización de las bases de datos y la latencia de la aplicación antes de comparar capacidad bajo demanda, pausa sin servidor, caché y compromisos de precio."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/Database-Insights.html
    title: "CloudWatch Database Insights"
    checked: 2026-12-23
    expect: ["database insights", "performance"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/on-demand-capacity-mode.html
    title: "DynamoDB on-demand capacity mode"
    checked: 2026-12-23
    expect: ["previous peak", "read request units"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/capacity-mode.html
    title: "DynamoDB read/write capacity modes"
    checked: 2026-12-23
    expect: ["on-demand", "provisioned"]
  - url: https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/TTL.html
    title: "Using Time To Live in DynamoDB"
    checked: 2026-12-23
    expect: ["few days", "unix epoch time"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html
    title: "Scaling to zero ACUs with automatic pause and resume for Aurora serverless"
    checked: 2026-12-23
    expect: ["rds proxy", "zero acus"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html
    title: "AWS CLI reference: describe-db-clusters"
    checked: 2026-12-23
    expect: ["serverlessv2scalingconfiguration", "secondsuntilautopause"]
  - url: https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/Aurora.Overview.StorageReliability.html
    title: "Amazon Aurora storage"
    checked: 2026-12-23
    expect: ["i/o-optimized", "cluster volume"]
  - url: https://docs.aws.amazon.com/savingsplans/latest/userguide/plan-types.html
    title: "AWS Savings Plans types"
    checked: 2026-12-23
    expect: ["database savings plans", "dynamodb"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Se pagan tres bases de datos, pero solo una está ocupada de forma constante
Una empresa de software usa una base RDS PostgreSQL de producción, una tabla de sesiones DynamoDB y un clúster Aurora de desarrollo. La media mensual de CPU de producción parece baja, mientras que los informes financieros provocan picos a fin de mes. La tabla de sesiones tiene un pico entre semana y un periodo largo de poca actividad. Los desarrolladores usan Aurora unas horas al día. El ticket pide reducir costes sin aumentar los tiempos de espera de los clientes ni perder la capacidad de cerrar el mes.
:::

## Comparar qué impulsa el coste de cada carga

Revise cómputo, solicitudes, almacenamiento, E/S, movimiento de datos y copias retenidas. Incluya el coste previsto de una réplica adicional o una caché antes de atribuirle el ahorro de una base primaria menor. Reserve presupuesto para informes y conmutación por error bajo una carga activa representativa. Por ejemplo, una base con un 20 por ciento de CPU media puede tener el tamaño adecuado si durante el informe crítico se acerca a la saturación o si el verdadero cuello de botella es la presión de memoria. Use CloudWatch Database Insights y las métricas de la aplicación para identificar el trabajo que se ejecuta durante el pico. Antes de aumentar la base primaria, pruebe una consulta indexada o mueva el informe.

| Comportamiento de la carga | Candidato | Qué comparar |
|---|---|---|
| Transacciones previsibles con uso sostenido de recursos | RDS o Aurora aprovisionados y dimensionados, con opciones de precio aptas | CPU, esperas, E/S de almacenamiento y uso tras el pico de informes |
| Lecturas y escrituras inciertas o intermitentes en DynamoDB | Capacidad bajo demanda | Coste de la mezcla real de solicitudes, pico anterior y throttling medido |
| Base DynamoDB previsible con picos diarios | Capacidad aprovisionada con Auto Scaling o una programación adecuada | Unidades aprovisionadas y usadas, y capacidad durante los primeros minutos del pico |
| Clúster de desarrollo inactivo durante horas | Pausa y reanudación compatibles con Aurora Serverless v2 | Capacidad real, intervalo inactivo y latencia de reconexión |
| Lecturas repetidas que toleran datos antiguos en una primaria ocupada | Prueba de caché medida | Coste adicional, latencia, tasa de aciertos y efecto de los arranques en frío |

Algunos informes pueden ejecutarse en una réplica cuando el informe y su hora límite toleran actualizaciones asíncronas. Otros pueden moverse a una ruta analítica distinta, como un almacén de datos o una exportación S3 curada. En el ensayo de cierre de mes, verifique tanto los mismos totales del informe como el tiempo de respuesta de la aplicación. Una réplica añade cómputo y posiblemente otros cargos, así que compare el gasto combinado con la configuración anterior. Para un clúster Aurora, compare los cargos de E/S Aurora Standard con el coste total de instancia y almacenamiento de Aurora I/O-Optimized para la misma carga.

## Dimensionar la capacidad de sesiones a partir del historial de solicitudes

DynamoDB bajo demanda factura unidades de solicitudes de lectura y escritura. Use la elegibilidad y los precios actuales de la clase de tabla, los tamaños de elementos y la huella regional reales. Una aplicación puede consumir distintas unidades de solicitud con la misma tasa de eventos si crecen los elementos de sesión o un índice añade escrituras. El modo aprovisionado cobra la capacidad de rendimiento configurada. Auto Scaling puede seguir un uso objetivo, pero no conoce al instante un pico que empieza cada día laborable a la misma hora. Use el historial de tráfico para diseñar la ventana de capacidad y compárela con el throttling y la latencia observados. Bajo demanda se adapta al tráfico, aunque sigue teniendo un comportamiento de escalado y límites del servicio.

Active Time To Live (TTL) de DynamoDB para las sesiones que puedan caducar. Guarde la caducidad como un número de DynamoDB con segundos Unix epoch. La caducidad y la eliminación física son hechos distintos. La aplicación debe hacer cumplir la caducidad al leer, porque la eliminación por TTL puede tardar unos días. Incluya el almacenamiento retenido hasta que se ejecute la limpieza. Si la tabla se replica en otras Regiones, compruebe la compatibilidad con TTL y los cargos del modo global table elegido, incluidas las eliminaciones replicadas.

## Inspeccionar la configuración de pausa del clúster de desarrollo

AWS documenta [el escalado de Aurora a cero ACU](https://docs.aws.amazon.com/AmazonRDS/latest/AuroraUserGuide/aurora-serverless-v2-auto-pause.html) para configuraciones compatibles del motor. En clústeres aptos, defina una capacidad mínima de cero si la carga puede aceptar el tiempo de reanudación. Una capacidad mínima de 0,5 ACU mantiene un límite inferior distinto de cero. Algunas conexiones o configuraciones impiden la pausa automática, incluido un RDS Proxy asociado que mantiene conexiones abiertas. Revise la configuración real del clúster y la actividad observada; no suponga que una base de desarrollo detiene el cómputo solo porque se utiliza poco.

La [referencia AWS CLI describe-db-clusters](https://docs.aws.amazon.com/cli/latest/reference/rds/describe-db-clusters.html) documenta estos valores en `ServerlessV2ScalingConfiguration`. Esta variante de solo lectura supone que el clúster de entrenamiento ya existe. Sustituya el nombre ilustrativo y la Región por los valores de su entorno de pruebas.

```bash
aws rds describe-db-clusters --region eu-west-1 \
  --db-cluster-identifier dev-training \
  --query 'DBClusters[0].{Cluster:DBClusterIdentifier,Minimum:ServerlessV2ScalingConfiguration.MinCapacity,Maximum:ServerlessV2ScalingConfiguration.MaxCapacity,PauseAfterSeconds:ServerlessV2ScalingConfiguration.SecondsUntilAutoPause}' \
  --output json
```

Con una capacidad mínima de cero compatible y un intervalo de inactividad configurado, pruebe cuándo se pausa realmente la instancia. Revise Database Insights y las métricas de capacidad del clúster, y registre el tiempo desde la primera conexión hasta la primera consulta correcta tras la reanudación. Incluya en la comparación el almacenamiento, las copias de seguridad y cualquier otro coste continuo. Si una comprobación se reconecta cada minuto, puede cambiar el comportamiento de una base de desarrollo que de otro modo estaría inactiva. Pruebe el patrón de conexión equivalente a producción antes de decidir cuánto cómputo inactivo ahorra el cambio.

## Revisar compromisos cuando la carga se estabilice

Reserved DB Instances ofrece un descuento de facturación para uso RDS apto y coincidente, según sus condiciones. AWS también ofrece Database Savings Plans para uso cualificado en los servicios de base de datos indicados y generaciones de instancias actuales. Compare la cobertura de tarifas del plan y el uso apto con los cambios previstos de la organización. Un compromiso no elimina las demás partes de la factura. Valide la elegibilidad del uso actual y no incluya almacenamiento de objetos, instantáneas ni transferencia en la base comprometida. Guarde la previsión y las hipótesis junto con la aprobación.

Después de la prueba piloto, revise la respuesta de las consultas de fin de mes, la latencia de los usuarios, el consumo de DynamoDB y la capacidad del entorno de desarrollo. Compare costes para cargas y periodos de retención equivalentes. Una carga puede ser más barata en una línea de factura y aun así costar más si desplaza el procesamiento a otro servicio. Incluya caché, transferencias, escaneos analíticos e instantáneas retenidas antes de declarar ahorro. Confirme que el plan permite recuperar las copias que se conservan.

:::exam-lens Reducir gasto al identificar el recurso sin uso
Elija el modo de capacidad de DynamoDB según la demanda medida de solicitudes. Use el escalado y la pausa de Aurora Serverless v2 donde la carga y el clúster sean compatibles. Ajuste las lecturas económicas y las réplicas al patrón real de consultas. Deje el compromiso de precio para el final, una vez verificada la capacidad necesaria.
:::

## Incluir ventanas de mantenimiento y costes de los ejercicios de recuperación

Antes de comparar el gasto de bases de datos del mes siguiente, etiquete cada clúster de entrenamiento por carga y registre los periodos de facturación que incluyan una reproducción, una restauración de instantánea, una migración de esquema o una prueba de réplica. Durante la validación, un clúster puede procesar muchas más lecturas que en una noche normal. Combine esa actividad con el tráfico habitual al estimar el coste mensual. Conserve una segunda previsión basada en el crecimiento esperado de usuarios.

Para el clúster de desarrollo, mida el tiempo desde el primer intento de conexión tras un periodo inactivo hasta una consulta correcta. Defina por separado un criterio de aceptación para el tiempo de respuesta de la aplicación. Una pausa puede reducir el consumo de cómputo mientras un reintento retrasa la primera solicitud. Si el flujo de trabajo de desarrollo tolera la demora, conserve la configuración en ese entorno y verifique periódicamente que siguen produciéndose periodos inactivos.
