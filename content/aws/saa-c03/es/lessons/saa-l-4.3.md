---
id: saa-l-4.3
exam: saa-c03
lang: es
title: "Bases de datos optimizadas en coste: modos de capacidad, opciones sin servidor, capacidad reservada y el motor adecuado"
summary: "Cómo reducir el coste de las bases de datos en AWS eligiendo el motor adecuado, el modo de capacidad de DynamoDB, Aurora Serverless v2, instancias reservadas, réplicas de lectura y caché, y dimensionando el almacenamiento y las copias de seguridad."
---

## Escenario

Una startup de software como servicio ejecuta tres bases de datos. Una instancia grande de RDS para PostgreSQL da servicio a la aplicación principal; la CPU promedia un 20 por ciento, pero sube a final de mes con los informes. Una tabla de DynamoDB para los datos de sesión está aprovisionada para el tráfico pico todo el tiempo, aunque el tráfico solo es alto durante el horario laboral europeo. Y un clúster Aurora de desarrollo funciona 24/7 aunque los desarrolladores lo usan unas pocas horas al día. Los fundadores quieren reducir la factura de bases de datos sin ralentizar el producto.

## Lo que necesita saber
### Elige primero el motor adecuado

La optimización más barata es usar la base de datos adecuada para cada carga de trabajo:

| Necesidad | Buena opción | Por qué |
|---|---|---|
| Relacional, transacciones, combinaciones | Amazon RDS o Aurora | Motores SQL gestionados |
| Clave-valor o documentos a cualquier escala | Amazon DynamoDB | Sin servidor, pago por solicitud o por capacidad |
| Analítica sobre grandes conjuntos de datos | Amazon Redshift, o Athena sobre S3 | Columnar o consulta en el lugar |
| Caché de lecturas frecuentes | Amazon ElastiCache | En memoria, reduce la carga de la base de datos |
| Series temporales, grafos, registros contables | Servicios de propósito específico | Evita forzarlos en un único motor |

Ejecutar analítica sobre la base de datos OLTP de producción suele obligar a una instancia sobredimensionada. Pasar los informes a una réplica de lectura o a servicios analíticos puede reducir el tamaño del principal.

### Modos de capacidad de DynamoDB

- **Bajo demanda**: paga por cada solicitud de lectura y de escritura; no hay que planificar la capacidad. Bueno para cargas desconocidas, irregulares o nuevas.
- **Aprovisionada**: defina unidades de capacidad de lectura y de escritura, y use **autoescalado** para seguir un uso objetivo. Más barata para tráfico previsible y constante. La **capacidad reservada** ofrece un descuento adicional para un rendimiento aprovisionado comprometido.
- Clases de tabla: **Standard** y **Standard-Infrequent Access** (menor coste de almacenamiento para tablas que se guardan más de lo que se leen).
- **TTL** elimina automáticamente los elementos caducados sin coste de escritura, lo que encaja con las sesiones.

### Opciones relacionales

- **Dimensione** las instancias con CloudWatch y Performance Insights.
- Las **instancias reservadas** de RDS y Aurora dan descuentos por 1 o 3 años de uso constante.
- **Aurora Serverless v2** escala la capacidad en unidades de capacidad de Aurora (ACU) finas, entre un mínimo y un máximo, de modo que paga por lo que usa. Es útil para cargas variables y de desarrollo.
- Las **réplicas de lectura** descargan el tráfico de lectura para que el principal pueda ser más pequeño; las réplicas cuestan dinero, así que añádalas solo ante una carga de lectura real.
- **Almacenamiento**: almacenamiento gp3 en RDS cuando proceda; elimine las instantáneas manuales que ya no se necesiten; defina la retención de copias automáticas según lo que exija la política.
- **Detenga** las instancias de RDS que no son de producción cuando no se usen (se reinician automáticamente tras un periodo, así que programa las paradas).

### Caché

**ElastiCache** (Redis OSS, Valkey o Memcached) almacena en memoria las lecturas frecuentes. Una caché puede reducir el tamaño de la instancia de base de datos y el número de réplicas de lectura, y mejorar la latencia. **DynamoDB Accelerator (DAX)** almacena en caché las lecturas de DynamoDB. La caché añade coste y complejidad, así que úsela cuando los patrones de lectura se repitan.

## Cómo funciona en la práctica

El plan de la startup:

```text
RDS PostgreSQL principal (db.r6g.4xlarge, 20% de CPU):
  - Performance Insights: los informes de final de mes causan los picos
  - Añadir una réplica de lectura para informes; apuntar la herramienta de BI a ella
  - Dimensionar el principal a db.r6g.2xlarge tras probar; comprar una RI de 1 año para el principal
Tabla de sesiones en DynamoDB (aprovisionada para el pico, 24/7):
  - Pasar a aprovisionada con autoescalado (objetivo 70%), o a bajo demanda si el tráfico es irregular
  - Activar TTL en expires_at para que las sesiones antiguas se borren sin coste
Clúster Aurora de desarrollo:
  - Convertir a Aurora Serverless v2 con mínimo 0,5 ACU y máximo 8 ACU
  - Escalado programado o parada fuera del horario laboral donde se admita
Lecturas del catálogo de productos (muy consultado):
  - ElastiCache delante de RDS para la API del catálogo; tasa de aciertos de caché medida del 85%
```

Activar TTL de DynamoDB con la CLI:

```text
aws dynamodb update-time-to-live --table-name Sessions \
  --time-to-live-specification "Enabled=true, AttributeName=expires_at"
```

### Medir antes y después

Registre las métricas de referencia (CPU, IOPS de lectura y escritura, capacidad consumida, tasa de aciertos de caché) y el coste mensual de cada base de datos antes de los cambios. Tras cada paso, compare ambos. Un cambio de base de datos que ahorra dinero pero aumenta la latencia para los clientes no es una victoria, así que vigile los tiempos de respuesta de la aplicación junto con la factura.

### Transferencia de datos y copias de seguridad

Los costes de las bases de datos incluyen más que las instancias. La replicación entre AZ, las réplicas de lectura entre Regiones, las copias de instantáneas a otras Regiones y la transferencia de datos a los clientes añaden cargos. Mantenga las réplicas de lectura en la misma Región salvo que haya una necesidad de recuperación ante desastres o de latencia, y defina la retención de copias según los objetivos de recuperación, y no "todo el tiempo posible".

### Almacenamiento, E/S y licencias

El coste de las bases de datos también viene del almacenamiento y de la E/S. **Aurora** ofrece dos configuraciones de almacenamiento: Aurora Standard, que cobra las solicitudes de E/S, y **Aurora I/O-Optimized**, que elimina los cargos por solicitud de E/S a cambio de un precio de instancia y de almacenamiento más alto; las cargas intensivas en E/S suelen ahorrar con I/O-Optimized. En RDS, elija el tipo de almacenamiento según las IOPS medidas, y evite aprovisionar IOPS que no usa. Los motores comerciales añaden costes de licencia: el precio **con licencia incluida** las agrupa, mientras que **traer su propia licencia** usa licencias existentes. Pasar las cargas adecuadas de motores comerciales a motores de código abierto como PostgreSQL o MySQL, o a Aurora, puede eliminar por completo los costes de licencia, aunque hay que sopesar el esfuerzo de la migración.

### Archivar los datos antiguos

Las filas antiguas que casi nunca se consultan pueden sacarse de la base de datos activa y llevarse a un almacenamiento más barato, como exportaciones a S3 consultadas con Athena. Así el principal es más pequeño, lo que reduce los costes de instancia, de almacenamiento y de copias de seguridad, y a menudo mejora el rendimiento de los datos actuales.

### Responsable y revisión

Asigne un responsable a cada base de datos y revise su coste y su utilización cada trimestre con esa persona. Revise la cobertura de instancias reservadas, las réplicas de lectura sin uso, la retención de copias de seguridad, las instantáneas manuales y el crecimiento del almacenamiento. La mayor parte del desperdicio viene de recursos creados para un proyecto corto que nadie recordó eliminar, así que etiquete las bases de datos con un proyecto y una fecha de caducidad siempre que sea posible.

Registre las decisiones de cada revisión en el informe de costes del responsable.

## Errores comunes

- **Aprovisionar DynamoDB para el pico 24/7** en lugar de usar autoescalado o bajo demanda.
- **Ejecutar informes sobre el principal**, lo que obliga a una instancia sobredimensionada.
- **Comprar RI antes de dimensionar.**
- **Añadir réplicas de lectura apenas usadas.**
- **Mantener bases de datos de desarrollo funcionando todo el tiempo.**
- **Ignorar TTL** en los datos que caducan de forma natural.

## Enfoque del examen

- Elija el motor de base de datos y el modo de capacidad que minimicen el coste de una carga.
- Compare DynamoDB bajo demanda, aprovisionada con autoescalado y capacidad reservada.
- Use Aurora Serverless v2, las RI de RDS, las réplicas de lectura y el dimensionado.
- Aplique caché con ElastiCache o DAX cuando reduzca el coste de la base de datos.

## Resumen

- Elija primero el motor adecuado y después optimice las instancias.
- DynamoDB bajo demanda encaja con tráfico irregular; aprovisionada con autoescalado encaja con tráfico constante.
- Aurora Serverless v2 encaja con cargas variables y de desarrollo.
- Las réplicas de lectura y las cachés permiten que el principal sea más pequeño.
- Use TTL, la retención de copias de seguridad y la programación para eliminar el desperdicio.
