---
id: sap-l-3.4
exam: sap-c03
lang: es
title: "Optimización de costes de almacenamiento y bases de datos: ciclos de vida, clases y economía de motores"
summary: "['El precio de la clase de almacenamiento solo nunca decide el coste total.', 'Las reglas de ciclo de vida deben respetar duraciones mínimas de cargo.', 'Los snapshots y volúmenes huérfanos son valor puro sin facturar.', 'Aurora I/O optimized intercambia precio de almacenamiento por cero cargos de E/S.', 'El modo de facturación de DynamoDB sigue la predictibilidad del tráfico.']"
---

## Escenario

Los cargos de almacenamiento y bases de datos superan ahora al cómputo. Un bucket S3 guarda siete años de objetos en la clase de acceso frecuente, miles de snapshots EBS desadjuntos se acumulan, una tabla DynamoDB paga tarifas bajo demanda por tráfico estable plano, y los cargos de E/S de Aurora sorprenden a la revisión financiera. Usted necesita economía de ciclo de vida y de motores que alinee cada conjunto de datos con el comportamiento de almacenamiento correcto más barato.

## Lo que necesita saber

### Clases de almacenamiento S3 y transiciones de ciclo de vida

Amazon S3 ofrece clases de almacenamiento según líneas de coste de acceso y recuperación. S3 Standard sirve datos de acceso frecuente. S3 Intelligent-Tiering mueve objetos entre acceso frecuente y poco frecuente automáticamente según patrones de acceso, con una cuota de supervisión por objeto que encaja en patrones impredecibles. S3 Standard-IA y S3 One Zone-IA intercambian resiliencia entre zonas por menor precio de almacenamiento en datos que pueden recrearse o no necesitan redundancia de zona. S3 Glacier Instant Retrieval, Flexible Retrieval y Deep Archive bajan el coste para datos fríos con cuotas de recuperación y latencia apropiadas para acceso de archivo. Las reglas de ciclo de vida transicionan objetos por edad, caducan datos cuyo periodo de retención terminó, y abortan cargas multipart incompletas que en caso contrario facturan invisiblemente.

El diseño de ciclo de vida parte de la medición de acceso. El análisis de clases de almacenamiento de S3 y el registro de accesos muestran qué prefijos se enfrían y cuándo, para que las transiciones ocurran a la edad que los datos prueban en lugar de unos noventa días adivinados. Las duraciones mínimas de cargo por clase castigan transiciones tempranas fuera, así que una regla que mueve objetos a una clase de archivo a los treinta y cinco días mientras usuarias aún los recuperan mensualmente puede costar más que quedarse. Los abortos de carga multipart, la limpieza de versiones nocurrent, y las decisiones de alcance de replicación completan la higiene de la factura de almacenamiento. El examen espera que las personas candidatas calculen el coste total incluyendo efectos de recuperación y eliminación temprana, no solo el precio de almacenamiento.

La economía de recuperación merece modelado explícito porque las clases de archivo invierten la intuición habitual de que almacenar más barato es siempre más barato. Un conjunto leído mensualmente en porciones grandes puede costar más desde una clase Glacier con cuotas de recuperación que desde almacenamiento de acceso poco frecuente, mientras un conjunto escrito una vez y leído durante auditorías encaja en Deep Archive pese a la recuperación lenta. La automatización de Intelligent Tiering elimina la carga de previsión para patrones impredecibles con una cuota de supervisión por objeto que penaliza entornos de muchos objetos pequeños, así que la distribución de tamaño de objetos se une a la decisión de ciclo de vida. El versionado y la replicación multiplican cada decisión de clase, porque las versiones nocurrent y las copias réplica heredan el comportamiento de clase de almacenamiento mediante sus propias reglas y pueden retener en silencio precios de acceso frecuente para datos que el ciclo de vida principal movió. Los incompletos de carga multipart son la partida invisible clásica, acumulando cargos de almacenamiento por cargas abandonadas por trabajos fallidos hasta que existe una regla de aborto. Una revisión de almacenamiento que informa coste por bucket sin artefactos de clase, versión y subida aún no ha hallado la factura. El patrón profesional informa el coste total por conjunto de datos entre clases y copias, luego ajusta transiciones desde la edad de acceso medida en lugar de adivinanzas de calendario.

### Economía de bloques, archivos y snapshots

Los precios de volúmenes EBS siguen tipo y tamaño: io2 Block Express e io2 para cargas de IOPS altos, gp3 para precio rendimiento equilibrado con opciones de rendimiento, precios heredados gp2, y opciones HDD frías sc1 o st1 donde los IOPS no justifican coste SSD. Los volúmenes desadjuntos y snapshots envejecidos son desperdicio puro con informes dedicados, y el ciclo de vida de snapshots mediante políticas de AWS Backup o Data Lifecycle Manager los caduca por regla. Redimensionar volúmenes hacia abajo exige trabajo de sistema de archivos, así que dimensionar correctamente al crear desde IOPS y rendimiento medidos importa más que corregir después. El instance store incluido con ciertas instancias es efímero y se cobra dentro de la instancia, lo que encaja en caché y datos de trabajo temporal pero nunca en almacenamiento duradero por accidente.

Los sistemas de archivos llevan su propia economía. EFS cobra por almacenamiento por clase hacia acceso poco frecuente automáticamente con comportamiento estilo Intelligent-Tiering, más cargos de rendimiento bajo modos aprovisionado o elástico. Los precios de FSx for Windows incluyen capacidad de servidor de archivos y almacenamiento de copias. La palanca de diseño es asignar la necesidad de protocolo a servicio, medir el rendimiento realmente consumido, y caducar recursos compartidos obsoletos. La economía de copias se une a la misma revisión: el almacenamiento de copias en bóvedas por servicio lleva cargos por GB mes, las copias entre Regions los duplican, y la retención más allá de la necesidad regulatoria es desperdicio pagado con un sabor de riesgo de auditoría.

### Economía de motores de bases de datos y modos de capacidad

Los precios relacionales separan horas de cómputo, GB mes de almacenamiento y E/S. Aurora añade cargos de E/S por millón de solicitudes, mitigados por la opción optimizada en E/S que sube el precio de almacenamiento y elimina cargos de E/S por solicitud para clústeres pesados en E/S. Los despliegues Multi AZ duplican aproximadamente el coste de instancia para el standby, tasado como seguro frente a fallo de zona que debe justificarse por carga en lugar de aplicarse en todas partes por hábito. La capacidad reservada descuenta formas estables de base de datos. Las réplicas de lectura añaden coste completo de instancia y almacenamiento, así que la separación de informes se valora con honestidad frente a la alternativa de una copia de warehouse.

La economía de DynamoDB gira en torno a modo de facturación y forma de acceso. Los precios bajo demanda eliminan la planificación de capacidad y encajan en tráfico con picos o impredecible con mayor coste por solicitud. Los precios aprovisionados con escalado automático encajan en volumen alto estable donde la capacidad reservada mediante reservas de capacidad descuenta la línea base. Las clases de almacenamiento para elementos de acceso poco frecuente de DynamoDB recortan el coste de almacenamiento frío de tablas. Las horas de nodo de ElastiCache dominan el coste de caché, así que las decisiones de dimensionamiento de nodos y modo clúster siguen memoria y rendimiento medidos. Los precios de Redshift por horas de nodo o uso administrado de almacenamiento premian pausar clústeres de desarrollo y elegir formas de grupo de trabajo RA3 o sin servidor según la carga. La economía de motores es un cálculo por carga, y la respuesta profesional muestra la aritmética de medidores.

## Cómo funciona en la práctica

Aplique reglas de ciclo de vida desde acceso medido, elimine snapshots y volúmenes huérfanos, y recalcule el precio de la tabla estable de DynamoDB. El bloque de comandos pone una regla de transición y caducidad de ciclo de vida en el bucket de archivo.

```bash
aws s3api put-bucket-lifecycle-configuration --bucket example-archive --lifecycle-configuration file://lifecycle.json
```

Paso 1: informe almacenamiento por bucket, prefijo, clase y edad desde inventario y análisis de clases de almacenamiento. Identifique datos calientes que prueban que Standard es correcto y datos fríos pagando precios de acceso frecuente durante años.

Paso 2: escriba reglas de ciclo de vida por patrón probado con transiciones que respeten duraciones mínimas, caducidad para datos con retención terminada, limpieza de versiones nocurrent, y reglas de aborto multipart. Vuelva a medir cuotas de recuperación tras el primer mes.

Paso 3: elimine volúmenes EBS desadjuntos y snapshots caducados por informe, coloque la creación de snapshots bajo políticas de Data Lifecycle Manager o AWS Backup con caducidad, y dimensione correctamente volúmenes gp3 desde IOPS y rendimiento medidos.

Paso 4: recalcule el precio de bases de datos: pruebe Aurora I/O optimized para el clúster pesado en E/S, evalúe el modo aprovisionado de DynamoDB con escalado automático y reservas de capacidad para la tabla estable, y desactive réplicas de informes fuera de ventanas de informes donde la carga lo permita.

### Comparación

| Conjunto de datos | Palanca de coste | Vigile |
| --- | --- | --- |
| Objetos fríos en clase Standard | Transición de ciclo de vida a clases IA o Glacier | Duración mínima y cuotas de recuperación |
| Patrón de acceso impredecible | S3 Intelligent-Tiering | Cuota de supervisión por objeto con conteos pequeños de objetos |
| Volúmenes y snapshots huérfanos | Informes de inventario y políticas de caducidad | Eliminar snapshots aún necesarios para recuperación |
| Clúster Aurora pesado en E/S | Opción de precios I/O optimized | Cruce de subida de precio de almacenamiento frente a ahorro de E/S |
| DynamoDB de volumen alto estable | Modo aprovisionado con escalado automático | Picos limitados sin planificación de margen |

La tabla es el atajo de decisión de esta lección. Vuelva a leer el escenario contra ella y nombre la fila que coincide con la restricción indicada en el ticket, no la fila que suena más familiar.

## Errores comunes

- Mover objetos a clases de archivo en una programación adivinada mientras las cuotas de recuperación superan el ahorro.
- Olvidar cargas multipart incompletas y versiones nocurrent que facturan invisiblemente.
- Mantener cada snapshot para siempre porque eliminar parece arriesgado, sin política de caducidad.
- Pagar tarifas bajo demanda de DynamoDB por tráfico plano que las reservas de capacidad descontarían.
- Aplicar Multi AZ y réplicas por hábito a cargas de desarrollo que no necesitan ninguna.

## Enfoque del examen

- Mida patrones de acceso antes de escribir transiciones de ciclo de vida.
- Incluya cuotas de recuperación, duraciones mínimas y efectos de eliminación temprana en la matemática de almacenamiento.
- Cadque por política volúmenes, snapshots, versiones y cargas multipart huérfanos.
- Elija opciones de precios de bases de datos desde formas medidas de E/S y tráfico.
- Dimensione correctamente volúmenes en bloques y nodos de caché desde datos de utilización.

## Resumen

- El precio de la clase de almacenamiento solo nunca decide el coste total.
- Las reglas de ciclo de vida deben respetar duraciones mínimas de cargo.
- Los snapshots y volúmenes huérfanos son valor puro sin facturar.
- Aurora I/O optimized intercambia precio de almacenamiento por cero cargos de E/S.
- El modo de facturación de DynamoDB sigue la predictibilidad del tráfico.
