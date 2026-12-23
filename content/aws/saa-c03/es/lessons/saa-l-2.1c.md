---
id: saa-l-2.1c
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-2.1]
lang: es
title: "Contenedores en AWS: ECS, EKS, Fargate, ECR y migración de aplicaciones a contenedores"
summary: "Elija una plataforma de contenedores en AWS y diagnostique cómo una publicación coloca, inicia y verifica nuevas tareas de servicio."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/Welcome.html
    title: "What is Amazon Elastic Container Service?"
    checked: 2026-12-23
    expect: ["task definition", "cluster"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/what-is-eks.html
    title: "What is Amazon EKS?"
    checked: 2026-12-23
    expect: ["kubernetes", "auto mode"]
  - url: https://docs.aws.amazon.com/eks/latest/userguide/fargate.html
    title: "Simplify EKS compute management with AWS Fargate"
    checked: 2026-12-23
    expect: ["fargate profile", "daemonsets"]
  - url: https://docs.aws.amazon.com/AmazonECR/latest/userguide/what-is-ecr.html
    title: "What is Amazon Elastic Container Registry?"
    checked: 2026-12-23
    expect: ["container images", "repository"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/task_execution_IAM_role.html
    title: "Amazon ECS task execution IAM role"
    checked: 2026-12-23
    expect: ["task execution role", "logs"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/fargate-task-networking.html
    title: "Amazon ECS task networking options for Fargate"
    checked: 2026-12-23
    expect: ["elastic network interface", "vpc endpoint"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/deployment-circuit-breaker.html
    title: "How the Amazon ECS deployment circuit breaker detects failures"
    checked: 2026-12-23
    expect: ["deployment circuit breaker", "rollback"]
  - url: https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html
    title: "Amazon ECS examples using AWS CLI"
    checked: 2026-12-23
    expect: ["describe-services", "deployment"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Una publicación de pagos debe reemplazar nodos de forma segura
Un banco ejecuta un servicio de pagos en Java sobre dos instancias EC2. Pruebas y producción usan distintas versiones de librerías tras parches manuales. La siguiente publicación empaqueta las dependencias en una imagen de contenedor. Los operadores deben explicar por qué una versión antigua sigue recibiendo tráfico aunque la nueva imagen ya existe en Amazon ECR.
:::

## Elija quién posee la programación y el cómputo

Una imagen de contenedor empaqueta la aplicación y sus dependencias de tiempo de ejecución. El contenedor se ejecuta sobre un kernel y una arquitectura de CPU compatibles. Publique una nueva imagen desde una compilación repetible. Use un digest o una etiqueta de versión inmutable para que el despliegue y la reversión puedan referirse a un artefacto identificable. Una tarea aún puede depender de configuración externa, permisos de acceso y servicios de datos alcanzables. Incluya esas dependencias en el registro de publicación porque dos tareas que ejecutan la misma imagen pueden comportarse distinto cuando cambian esas entradas.

Amazon ECS usa una definición de tarea para describir los contenedores, recursos, red, permisos y registro. Una tarea es la unidad en ejecución creada a partir de la definición. Un servicio ECS gestiona el número deseado de tareas y su reemplazo. Los servicios ECS pueden registrar tareas en un grupo de destino de balanceador de carga para que la aplicación siga accesible durante los reemplazos. Un clúster ECS agrupa tareas y servicios junto con su configuración de cómputo.

Amazon EKS ofrece un plano de control Kubernetes administrado. Selecciónelo cuando las cargas de trabajo existentes dependan de API, manifiestos y herramientas de Kubernetes o cuando el equipo ya opera Kubernetes. El cómputo puede incluir grupos de nodos administrados de EKS, EKS Auto Mode o cargas elegibles en Fargate. Un pod en EKS Fargate debe coincidir con un perfil de Fargate. Si la aplicación requiere DaemonSets, contenedores privilegiados o pods respaldados por EBS, elija una opción de cómputo compatible distinta de EKS Fargate.

| Requisito del taller | Elección | Qué sigue gestionando el equipo |
|---|---|---|
| Ejecutar un servicio integrado con AWS sin administrar hosts | ECS en Fargate | Definición de tarea, recursos, rutas de red y comportamiento del servicio |
| Usar manifiestos Kubernetes existentes con cargas a nivel de nodo | EKS con cómputo de nodos compatible | Manifiestos de carga Kubernetes y configuración del servicio |
| Controlar la selección de instancias EC2 en una flota ECS | ECS en capacidad EC2 | La capacidad EC2 y su ciclo de vida, además de las definiciones de tarea |
| Almacenar y distribuir una imagen de contenedor versionada | Amazon ECR | Compilación de la imagen, comportamiento del repositorio y referencias de publicación |

## Planifique el acceso para la descarga y para la aplicación

Amazon ECR almacena imágenes. El rol de ejecución de tareas de ECS permite al agente realizar operaciones requeridas como descargar desde un repositorio privado de ECR o escribir registros del contenedor. El rol de tarea concede permisos a la aplicación que se ejecuta dentro del contenedor. Por ejemplo, una tarea de pagos puede tener el rol de ejecución necesario para descargar la imagen y el rol de tarea separado necesario para leer la configuración de la aplicación. Compruebe qué identidad realiza una operación fallida antes de modificar una política.

Las tareas de Fargate usan redes a nivel de tarea con una interfaz de red elástica. Una tarea en una subred privada necesita una ruta hacia los servicios a los que llama. Una combinación adecuada de VPC endpoints o salida NAT puede respaldar la descarga de la imagen, los registros y otras dependencias. Si la descarga de la imagen falla, compruebe si la tarea puede resolver y alcanzar el registro y los endpoints de almacenamiento de capas requeridos. Luego compruebe el rol de ejecución para los permisos de descarga. Si la tarea inicia pero no puede leer un elemento de DynamoDB, investigue el rol de tarea y la ruta de red usada por la aplicación en ejecución.

Externalice el estado antes de reemplazar la primera tarea de producción. Para el banco, una tarea puede iniciar un pago y otra tarea distinta atender la siguiente solicitud HTTP. El ID de transacción y su estado actual pertenecen a un servicio duradero. Almacene las sesiones de usuario de forma central si la continuidad lo exige y guarde los archivos subidos en un servicio compartido adecuado. Migrar a contenedores puede dejar inicialmente la aplicación Java como un único servicio. Divídala cuando la propiedad de las publicaciones, el escalado y los límites de datos justifiquen el cambio.

## Inspeccione el servicio ECS antes de reemplazar nada

La [guía de ECS para AWS CLI](https://docs.aws.amazon.com/cli/latest/userguide/cli_ecs_code_examples.html) muestra `describe-services` para un servicio. Esta adaptación de solo lectura selecciona un clúster de formación con nombre y un servicio de pagos. Sustituya por nombres reales del entorno aislado. La consulta proyecta la definición de tarea activa, los despliegues y el evento más reciente del servicio.

```bash
aws ecs describe-services --region eu-west-1 \
  --cluster payments-training --services payment-api \
  --query 'services[0].{Desired:desiredCount,Running:runningCount,TaskDefinition:taskDefinition,Deployments:deployments[].{Status:status,Rollout:rolloutState,Definition:taskDefinition,Running:runningCount},Event:events[0].message}' \
  --output json
```

En esta simulación la revisión antigua sigue ejecutando dos tareas. El nuevo despliegue principal aún no ha iniciado sus tareas de destino. La aparición de la nueva revisión en la respuesta demuestra que ECS aceptó la actualización. No demuestra que los nuevos contenedores puedan atender pagos.

```json
{
  "Desired": 2,
  "Running": 2,
  "TaskDefinition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42",
  "Deployments": [
    {"Status": "PRIMARY", "Rollout": "IN_PROGRESS", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:42", "Running": 0},
    {"Status": "ACTIVE", "Rollout": "COMPLETED", "Definition": "arn:aws:ecs:eu-west-1:111122223333:task-definition/payment-api:41", "Running": 2}
  ],
  "Event": null
}
```

El ejemplo omite un evento para resaltar que el estado proyectado por sí solo no identifica la causa. Compruebe los eventos del servicio, luego el motivo de la tarea detenida y los registros de la aplicación. Una imagen que no puede descargarse requiere una corrección distinta de un contenedor que inicia y luego falla la comprobación de estado del grupo de destino. La imposibilidad de colocar tareas adicionales podría indicar en cambio direcciones utilizables o capacidad de cómputo insuficientes. Compare los resultados del grupo de destino para las nuevas tareas con las líneas de registro del contenedor del mismo intervalo. Conserve la revisión y el ID de tarea en el registro del incidente.

Amplíe el ejercicio con dos definiciones de tarea desechables. En una, apunte la referencia de imagen a una etiqueta de versión que el equipo haya omitido intencionadamente en el repositorio de formación. En la otra, use una imagen publicada correctamente que escuche en un puerto distinto al de la comprobación de estado configurada. Compare las etapas de fallo observadas. El primer ejemplo no puede iniciar el contenedor esperado. El segundo inicia un contenedor cuyo destino nunca queda saludable. Revierta a la definición de tarea funcional y compruebe que la aplicación alcance el número saludable previsto de tareas. Este ensayo ayuda al operador a reconocer si el próximo fallo está en la entrega de la imagen o en la ruta de solicitud.

## Verifique el despliegue desde un cliente de pagos

Para una actualización continua de ECS, un disyuntor de despliegue (deployment circuit breaker) puede detectar un despliegue que no logra estabilizarse. Si la reversión automática está habilitada y existe un despliegue previo completado, ECS puede restaurarlo. El equipo aún debe comprobar el resultado visible para el cliente. Una nueva tarea puede pasar una comprobación de estado ligera pero usar un esquema de base de datos incompatible. Ejecute un pago sintético en el entorno de formación antes de permitir que el cambio avance. Conserve su ID de transacción y verifique que la aplicación pueda leer la transacción almacenada cuando las solicitudes pasen a la nueva revisión. Repita con la versión de reversión.

Suponga que dos tareas ejecutan la imagen anterior y el grupo puede admitir una tarea adicional durante la actualización. Una tercera tarea puede recibir solicitudes cuando pase sus comprobaciones pertinentes. El servicio puede entonces retirar una tarea antigua manteniendo la capacidad prevista. Si la nueva revisión falla su comprobación de estado, confirme que los destinos anteriores saludables sigan disponibles y use el evento del servicio para identificar la etapa fallida. Asegúrese de que una política de escalado mida la demanda del servicio, como una métrica relevante de solicitudes, y deje capacidad tanto para el despliegue como para la reversión.

Registre juntos el digest de imagen y la revisión de definición de tarea. Compruebe la versión de destino registrada tras revertir para que la prueba verifique el artefacto al que realmente llegaron los clientes.

:::exam-lens Distinga registro, orquestador y capacidad
ECR guarda la imagen, ECS o EKS programan la carga de trabajo y Fargate o la capacidad de nodos la ejecutan. Elija la combinación compatible con las interfaces y necesidades operativas de la aplicación. Diagnostique una publicación por el límite observado: descarga, ubicación, inicio del contenedor, estado del balanceador o una solicitud de negocio fallida.
:::
