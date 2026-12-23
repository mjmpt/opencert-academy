---
id: saa-l-2.1b
exam: saa-c03
lang: es
title: "Arquitecturas sin servidor: Lambda, Fargate, API Gateway y Step Functions"
summary: "Decida cuándo usar cómputo sin servidor y diseñe APIs y flujos de trabajo con Lambda, API Gateway y Step Functions."
---

## Escenario

Una startup construye el backend de una aplicación para compartir fotos. El tráfico es muy irregular: casi nada por la noche y grandes picos después de los correos de marketing. El equipo de cuatro personas no tiene personal de operaciones. Las fotos subidas deben redimensionarse, analizarse e indexarse, y el flujo de registro de nuevos usuarios incluye varios pasos que pueden fallar y deben reintentarse. Quieren no tener servidores que parchear, costes que sigan al uso y un diseño que escale sin planificar capacidad.

## Lo que necesita saber
### Qué significa sin servidor

Un servicio sin servidor no tiene servidores que aprovisionar o parchear, escala automáticamente con la demanda, tiene alta disponibilidad integrada y cobra por el uso y no por la capacidad inactiva. Los principales bloques sin servidor en AWS son Lambda (cómputo), Fargate (contenedores), API Gateway (APIs), Step Functions (flujos de trabajo), DynamoDB, S3, SQS, SNS, EventBridge y Aurora Serverless.

### AWS Lambda

Lambda ejecuta su código en respuesta a eventos, en funciones. Propiedades clave:

- **Desencadenadores**: eventos de S3, API Gateway, SQS, SNS, EventBridge, DynamoDB Streams, Kinesis y más.
- **Configuración**: memoria de 128 MB a 10.240 MB. La CPU se asigna en proporción a la memoria, así que una función limitada por CPU suele ser más rápida y a veces más barata con más memoria. Las Lambda Event Functions bajo demanda admiten hasta 30 minutos por invocación. Lambda Managed Instances admite hasta 90 minutos para invocaciones asíncronas y de asignaciones de orígenes de eventos compatibles. Almacenamiento efímero de hasta 10.240 MB en `/tmp`.
- **Concurrencia**: cada solicitud simultánea necesita un entorno de ejecución. Una cuenta tiene una cuota regional de concurrencia por defecto (1.000 por Región, que puede aumentarse). La **concurrencia reservada** garantiza y limita la parte de una función. La **concurrencia aprovisionada** mantiene los entornos inicializados para eliminar la latencia del arranque en frío.
- **Arranques en frío**: la primera solicitud en un entorno nuevo paga un retraso de inicialización. Reduzca el retraso con paquetes más pequeños, entornos de ejecución más ligeros, concurrencia aprovisionada o SnapStart en los entornos compatibles.
- **Tipos de invocación**: síncrona (API Gateway espera), asíncrona (S3 y SNS, con reintentos y una DLQ o un destino en caso de fallo) y asignación de origen de eventos (Lambda consulta SQS, Kinesis y DynamoDB Streams).
- **Acceso desde VPC**: una función puede conectarse a subredes privadas para llegar a una base de datos RDS. Use RDS Proxy para no agotar las conexiones a la base de datos.
- **Capas e imágenes de contenedor** empaquetan las dependencias. Las funciones Lambda no tienen estado, así que el estado vive en DynamoDB, S3 o ElastiCache.

Lambda encaja con trabajos cortos, dirigidos por eventos y con picos. Para procesos que necesitan una ejecución continua más larga, compare el tiempo permitido por el modo de invocación con el de una tarea de Fargate.

### AWS Fargate

Fargate es un motor de cómputo sin servidor para contenedores en ECS y EKS. Defina la CPU y la memoria por tarea o pod, y AWS lo ejecuta sin que gestione instancias EC2. Encaja con servicios de larga duración, con tareas que superan los límites de Lambda, y con equipos que ya usan contenedores.

### Amazon API Gateway

API Gateway crea, publica y protege APIs a cualquier escala.

| Tipo | Uso |
|---|---|
| API REST | Conjunto completo de funciones: claves de API, planes de uso, validación de solicitudes, caché, WAF, políticas de recursos, APIs privadas |
| API HTTP | Menor coste y latencia, autorizadores JWT, funciones más sencillas |
| API WebSocket | Comunicación bidireccional, chat y paneles en vivo |

Se integra con Lambda, backends HTTP, otros servicios de AWS y recursos de VPC mediante enlaces de VPC. Funciones que conviene conocer: limitación de tasa (límite por defecto a nivel de cuenta con excepciones por etapa y por método), una **caché** de respuestas para las APIs REST, etapas y despliegues canary, autorizadores (IAM, Cognito, Lambda), y transformación de solicitudes y respuestas. API Gateway devuelve HTTP 429 cuando se aplica la limitación.

### AWS Step Functions

Step Functions orquesta flujos de trabajo como **máquinas de estados** definidas en Amazon States Language. Los estados incluyen Task, Choice, Parallel, Map, Wait, Pass, Succeed y Fail. Los reintentos y capturas integrados, el manejo de errores y el historial visual de ejecuciones eliminan la necesidad de código de coordinación propio. Existen dos tipos de flujo:

| Tipo | Duración | Uso habitual |
|---|---|---|
| Standard | Hasta un año, ejecución del flujo exactamente una vez | Procesos de negocio de larga duración, aprobación humana |
| Express | Hasta cinco minutos, al menos una vez, tasas muy altas | Procesamiento de datos en streaming, IoT, manejo de eventos de gran volumen |

Step Functions se integra directamente con más de 200 servicios de AWS, así que muchos pasos no necesitan código Lambda. Úselo en lugar de encadenar funciones Lambda que se llaman entre sí, lo que crea acoplamiento y oculta los fallos.

### Otros bloques gestionados

AWS Transfer Family ofrece endpoints gestionados de SFTP, FTPS y FTP respaldados por S3 o EFS, de modo que una integración heredada con un socio no necesita ningún servidor. Amazon Cognito gestiona el inicio de sesión. AWS AppSync proporciona GraphQL gestionado. Elegir **servicios gestionados de propósito específico** elimina trabajo operativo: use DynamoDB en lugar de un almacén clave-valor autogestionado, y SQS en lugar de un broker propio.

## Cómo funciona en la práctica

Canal de procesamiento de fotos:

1. La aplicación móvil sube una foto a S3 con una URL prefirmada.
2. El evento de S3 invoca una función Lambda que crea miniaturas (memoria fijada en 1.024 MB tras las pruebas).
3. Se ejecuta un flujo Standard de Step Functions: analiza la imagen con Amazon Rekognition, bifurca según el resultado con un estado Choice, escribe los metadatos en DynamoDB y avisa al usuario mediante SNS. Cada tarea tiene un reintento con retroceso exponencial y un Catch que lleva a un manejador de fallos.
4. API Gateway (API HTTP con un autorizador JWT de Cognito) expone la lista de fotos desde una función Lambda que lee DynamoDB.
5. La concurrencia reservada de 200 en la función de miniaturas protege la base de datos y las demás funciones frente a una avalancha.

Fragmento de una máquina de estados con reintentos:

```json
{
  "StartAt": "ScanImage",
  "States": {
    "ScanImage": {
      "Type": "Task",
      "Resource": "arn:aws:states:::lambda:invoke",
      "Parameters": { "FunctionName": "scan-image", "Payload.$": "$" },
      "Retry": [{ "ErrorEquals": ["States.TaskFailed"], "IntervalSeconds": 2, "MaxAttempts": 3, "BackoffRate": 2 }],
      "Catch": [{ "ErrorEquals": ["States.ALL"], "Next": "NotifyFailure" }],
      "Next": "SaveMetadata"
    },
    "SaveMetadata": { "Type": "Succeed" },
    "NotifyFailure": { "Type": "Fail" }
  }
}
```

Definir la memoria y el tiempo de espera desde la CLI:

```bash
aws lambda update-function-configuration --function-name thumbnailer --memory-size 1024 --timeout 60
```

## Errores comunes

- **Usar Lambda para un trabajo que tarda una hora.** Compruebe el límite de tiempo de la modalidad de invocación antes de asignar un trabajo de larga duración. Fargate y Batch son opciones para trabajos que superan ese límite.
- **Dejar que Lambda escale hasta saturar una base de datos.** Miles de conexiones simultáneas pueden desbordar RDS. Use RDS Proxy o concurrencia reservada.
- **Guardar estado en la función.** Los entornos se reutilizan o se descartan cuando quieren. Use DynamoDB o S3.
- **Encadenar funciones con llamadas directas.** Usa Step Functions o colas.
- **Tratar las claves de API como autenticación.** Usa autorizadores.
- **Ignorar los arranques en frío en rutas sensibles a la latencia.** Usa concurrencia aprovisionada o un modelo de cómputo distinto.

## Enfoque del examen

- Decida cuándo encaja lo sin servidor, y cuándo encajan mejor los contenedores o las instancias.
- Dimensione Lambda con memoria, tiempo de espera y concurrencia, y conozca sus límites.
- Elija el tipo de API Gateway y un método de autorización.
- Elija Step Functions para la orquestación, y entre Standard y Express.
- Use Transfer Family y otros servicios gestionados en lugar de servidores propios.

## Resumen

- Los servicios sin servidor escalan automáticamente, no necesitan parches y cobran por uso.
- Lambda ejecuta código corto dirigido por eventos: hasta 30 minutos por invocación bajo demanda, hasta 10.240 MB, controles de concurrencia.
- Fargate ejecuta contenedores sin servidores y no tiene un límite de tiempo corto.
- API Gateway publica APIs REST, HTTP y WebSocket con limitación de tasa, caché y autorizadores.
- Step Functions coordina pasos con reintentos y manejo de errores.
- Use servicios gestionados de propósito específico para reducir la operación.
