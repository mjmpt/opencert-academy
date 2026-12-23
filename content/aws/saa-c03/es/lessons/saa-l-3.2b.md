---
id: saa-l-3.2b
exam: saa-c03
lang: es
title: "Cómputo por lotes, big data y por eventos: dimensionado de Lambda, AWS Batch, EMR y Fargate"
summary: "Elija el cómputo gestionado para cargas por lotes, analíticas y dirigidas por eventos, y dimensione Lambda y los contenedores para cumplir los objetivos de rendimiento."
---

## Escenario

Una empresa de analítica de marketing tiene cuatro cargas de trabajo: el procesamiento nocturno de 40.000 archivos de imagen con un contenedor propio, un trabajo de Spark sobre varios terabytes de datos de clics, una función que redimensiona las imágenes al subirlas en menos de un segundo, y un servicio de API de larga duración. El equipo ejecuta ahora un gran clúster de EC2 las 24 horas para todo eso, y paga por el tiempo inactivo. Debe asociar cada carga de trabajo con el servicio de cómputo gestionado adecuado y dimensionarlo.

## Lo que necesita saber
### Elegir el modelo de cómputo

| Forma de la carga | Servicio | Por qué |
|---|---|---|
| Corta, disparada por eventos, irregular, hasta 30 minutos con Event Functions bajo demanda | AWS Lambda | Sin servidores, escala por solicitud |
| Servicios de contenedores de larga duración | ECS o EKS sobre Fargate | Sin gestión de nodos, sin límite de tiempo |
| Cola de muchos trabajos independientes, contenedores o scripts, planificadores por lotes | AWS Batch | Colas de trabajos, planificación y gestión de capacidad |
| Frameworks de big data (Spark, Hive, Presto, Hadoop) | Amazon EMR | Clústeres gestionados, EMR Serverless, EMR en EKS |
| Control total y constante, hardware especial | EC2 | Máxima flexibilidad |
| Orquestación de pasos entre servicios | Step Functions | Máquinas de estados con reintentos |

### Dimensionar AWS Lambda

Lambda tiene un mando principal de rendimiento: la **memoria**, de 128 MB a 10.240 MB. La potencia de CPU, el ancho de banda de red y (por encima de un umbral) el número de vCPU escalan con la memoria. Una función limitada por CPU suele funcionar más rápido con más memoria, y como la facturación es memoria por duración, el coste total puede mantenerse igual o bajar. Encuentre el mejor punto probando varios ajustes, o usando AWS Lambda Power Tuning o Compute Optimizer para Lambda. Otras palancas:

- La **concurrencia aprovisionada** mantiene entornos inicializados preparados, eliminando los arranques en frío en rutas sensibles a la latencia.
- La **concurrencia reservada** reserva capacidad para una función y la limita, protegiendo los sistemas posteriores.
- **SnapStart** acelera los arranques en frío en los entornos compatibles, reanudando desde una instantánea.
- **Arquitectura**: arm64 (Graviton) suele ser más barato y más rápido.
- **Inicialización fuera del manejador**: cree los clientes del SDK y las conexiones a bases de datos una vez por entorno.
- **Tiempo de espera y reintentos**: defina el tiempo de espera ligeramente por encima de la duración esperada. En las invocaciones asíncronas, configura los intentos de reintento y una DLQ o un destino en caso de fallo.
- **Tamaño de lote de la asignación de origen de eventos**: para SQS y Kinesis, lotes más grandes mejoran el rendimiento.

### Fargate y contenedores para el rendimiento

Los tamaños de tarea de Fargate combinan vCPU y memoria (por ejemplo, 1 vCPU con 2 a 8 GB). Elija el tamaño más pequeño que cumpla la necesidad medida. Use el autoescalado del servicio según la CPU, la memoria o el número de solicitudes del ALB. Fargate Spot ofrece precios más bajos para tareas interrumpibles. Para GPU o tipos de instancia concretos, use ECS sobre capacidad EC2.

### AWS Batch

Batch ejecuta trabajos de cómputo por lotes como contenedores sobre capacidad gestionada de EC2, Spot o Fargate. Defina una **definición de trabajo** (imagen de contenedor, vCPU, memoria, comando), **colas de trabajos** con prioridades y **entornos de cómputo**. Batch lanza el número adecuado de instancias para vaciar la cola, y vuelve a cero cuando termina. Los **trabajos en matriz** (*array jobs*) ejecutan miles de copias de un trabajo con un índice. Las dependencias entre trabajos y la integración con Step Functions construyen canalizaciones. Encaja con el procesamiento nocturno de imágenes: envíe los 40.000 elementos como un trabajo en matriz y use Spot para ahorrar.

### Amazon EMR

EMR proporciona frameworks de big data gestionados como Apache Spark, Hive, Presto/Trino, Flink y HBase. Opciones de despliegue: clústeres EMR en EC2 (de larga duración o transitorios), **EMR Serverless** (envía un trabajo, sin clústeres que gestionar) y EMR en EKS. Los datos suelen estar en S3 (el sistema de archivos de EMR, EMRFS), así que los clústeres pueden ser transitorios: arrancar, procesar, escribir los resultados y terminar. Use instancias Spot para los nodos de tareas. Frente a AWS Glue: Glue es ETL sin servidor con un catálogo de datos, y EMR da más control sobre el framework y el clúster.

### Computación distribuida en el borde

CloudFront Functions y Lambda@Edge ejecutan código en las ubicaciones de borde para reescribir cabeceras, redirigir y autorizar con latencia mínima. **AWS Local Zones**, **Wavelength** y **Outposts** acercan el cómputo a los usuarios o a los datos locales. AWS IoT Greengrass ejecuta funciones en dispositivos. Elíjalos cuando el requisito principal sea la latencia hasta el usuario o la localidad de los datos.

### Desacoplar para escalar de forma independiente

Coloque colas entre el productor y estos servicios de cómputo para que cada lado escale por separado. Una cola de SQS con Lambda como consumidor escala las funciones según el backlog. Una cola de SQS con un grupo de Auto Scaling escala EC2 según el backlog por instancia.

## Cómo funciona en la práctica

Para la empresa de analítica:

1. Lote de imágenes: construya el procesador de imágenes como contenedor, registre una definición de trabajo de Batch (2 vCPU, 4 GB), cree un entorno de cómputo basado en Spot y envíe un trabajo en matriz de 40.000 elementos.
2. Datos de clics: ejecute un clúster EMR transitorio (o EMR Serverless) que lee de S3, ejecuta Spark y escribe Parquet en S3.
3. Redimensionado de imágenes al subir: evento de S3 hacia Lambda a 1.024 MB en arm64, con concurrencia reservada para proteger la API posterior.
4. Servicio de API: servicio de ECS sobre Fargate con ALB y seguimiento de destino sobre el número de solicitudes.

```bash
aws batch submit-job --job-name resize-nightly --job-queue spot-queue \
  --job-definition resize:3 --array-properties size=40000
aws lambda update-function-configuration --function-name resizer --memory-size 1024 --architectures arm64
aws emr-serverless start-job-run --application-id 00abc123 --execution-role-arn arn:aws:iam::111122223333:role/emr-job \
  --job-driver '{"sparkSubmit":{"entryPoint":"s3://jobs/clicks.py"}}'
```

Mida la función Lambda con 512, 1.024, 2.048 y 3.008 MB. Si la duración con 2.048 MB es menor de la mitad de la duración con 1.024 MB, el ajuste más alto es también más barato, además de más rápido.

## Errores comunes

- **Ejecutar trabajos largos en Lambda.** Una Lambda Event Function bajo demanda puede ejecutarse hasta 30 minutos por invocación. En Lambda Managed Instances, las invocaciones asíncronas y las de asignaciones de orígenes de eventos compatibles pueden durar hasta 90 minutos. Para trabajos continuos más largos, compare Batch, Fargate o EMR.
- **Dejar la memoria por defecto de 128 MB.** También limita la CPU. Pruebe tamaños mayores.
- **Clústeres EMR persistentes para trabajos nocturnos.** Usa clústeres transitorios o EMR Serverless.
- **Olvidar los límites de concurrencia.** Una ráfaga de eventos puede agotar la concurrencia de la cuenta y limitar otras funciones.
- **Ignorar la gestión de interrupciones de Spot.** Batch reintenta, pero los trabajos deben ser idempotentes.
- **Abrir una conexión a la base de datos en cada invocación.** Reutiliza las conexiones o usa RDS Proxy.

## Enfoque del examen

- Elija entre Lambda, Fargate, Batch, EMR y EC2 para una carga descrita.
- Dimensione la memoria de Lambda para cumplir los objetivos de rendimiento y explique la relación con la CPU.
- Use correctamente la concurrencia aprovisionada y la reservada.
- Elija EMR para Spark y Hadoop, y Glue para ETL sin servidor.
- Desacople productores y consumidores con colas para que cada uno escale de forma independiente.

## Resumen

- Lambda es para trabajo corto dirigido por eventos. La memoria fija la CPU, y más memoria puede ser más barata por trabajo.
- Fargate ejecuta contenedores de larga duración sin servidores.
- Batch pone en cola y ejecuta trabajos en contenedores sobre capacidad gestionada o Spot.
- EMR ejecuta frameworks de big data, idealmente como clústeres transitorios o sin servidor.
- El cómputo en el borde reduce la latencia para los usuarios y los datos locales.
- Las colas permiten que productores y cómputo escalen de forma independiente.
