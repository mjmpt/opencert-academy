---
id: clf-l-3.3
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.3]
lang: es
title: "Cómputo en AWS: EC2, contenedores, Lambda, Auto Scaling y balanceadores de carga"
summary: "Familias de instancias de EC2, cuándo usar contenedores o sin servidor, cómo trabajan juntos Auto Scaling y Elastic Load Balancing, y las opciones de plataforma más sencillas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/ec2/latest/instancetypes/instance-types.html
    title: "Amazon EC2 instance types (AWS documentation)"
    checked: 2026-11-24
    expect: ["General purpose", "Compute optimized", "Memory optimized", "Storage optimized", "Accelerated computing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/welcome.html
    title: "What is AWS Lambda? (AWS documentation)"
    checked: 2026-11-24
    expect: ["without provisioning or managing servers"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html
    title: "Configure Lambda Event Function timeout (AWS documentation)"
    checked: 2026-12-23
    expect: ["1,800 seconds (30 minutes)", "5,400 seconds (90 minutes)"]
  - url: https://aws.amazon.com/lambda/pricing/
    title: "AWS Lambda pricing (AWS documentation)"
    checked: 2026-12-23
    expect: ["Provisioned Concurrency Pricing"]
  - url: https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html
    title: "Process Amazon S3 event notifications with Lambda (AWS documentation)"
    checked: 2026-12-23
    expect: ["Amazon S3 invokes your function asynchronously"]
  - url: https://docs.aws.amazon.com/AmazonECS/latest/developerguide/AWS_Fargate.html
    title: "AWS Fargate for Amazon ECS (AWS documentation)"
    checked: 2026-11-24
    expect: ["Fargate"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/what-is-amazon-ec2-auto-scaling.html
    title: "What is Amazon EC2 Auto Scaling? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Auto Scaling group"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/userguide/what-is-load-balancing.html
    title: "What is Elastic Load Balancing? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Application Load Balancer", "Network Load Balancer"]
  - url: https://docs.aws.amazon.com/elasticloadbalancing/latest/application/target-group-health-checks.html
    title: "Health checks for Application Load Balancer target groups (AWS documentation)"
    checked: 2026-12-23
    expect: ["fails open"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/autoscaling/describe-auto-scaling-groups.html
    title: "Inspect an Auto Scaling group (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--auto-scaling-group-names", "LifecycleState", "DesiredCapacity"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/elbv2/describe-target-health.html
    title: "Inspect Application Load Balancer target health (AWS CLI v2)"
    checked: 2026-12-24
    expect: ["--target-group-arn", "Target.ResponseCodeMismatch"]
  - url: https://docs.aws.amazon.com/elasticbeanstalk/latest/dg/Welcome.html
    title: "What is AWS Elastic Beanstalk? (AWS documentation)"
    checked: 2026-11-24
    expect: ["Elastic Beanstalk"]
  - url: https://docs.aws.amazon.com/aws-certification/latest/cloud-practitioner-02/clf-02-revisions.html
    title: "CLF-C02 exam guide revisions (AWS certification documentation)"
    checked: 2026-12-24
    expect: ["1.3", "October 29, 2026"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/autoscaling-load-balancer.html
    title: "Use Elastic Load Balancing with an Auto Scaling group (AWS documentation)"
    checked: 2026-12-24
    expect: ["automatically deregistered", "health checks"]
  - url: https://docs.aws.amazon.com/autoscaling/ec2/userguide/getting-started-elastic-load-balancing.html
    title: "Prepare to attach Elastic Load Balancing (AWS documentation)"
    checked: 2026-12-24
    expect: ["same AWS account, VPC, and Region", "takes care of registering"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Modernización del cómputo en una plataforma de medios
Una empresa de medios está retirando servidores antiguos que alojan tres cargas de trabajo muy distintas: un front end web cuyo tráfico se triplica cada mediodía y cae casi a cero por la noche, un lote nocturno de transcodificación de vídeo de 2 horas intensivo en CPU y un script breve que redimensiona las imágenes subidas por los editores unos cientos de veces al día. Asignar cada carga de trabajo a la familia adecuada de **Amazon EC2**, a **Auto Scaling + Elastic Load Balancing**, a **contenedores/Fargate** o a **AWS Lambda** elimina las alertas nocturnas de servidores y el gasto en cómputo inactivo.
:::

## Cómo trabajan juntos Elastic Load Balancing, EC2 Auto Scaling y Lambda

```oca-walkthrough
{
  "id": "clf-l-3-3-compute-flow",
  "mode": "flow",
  "platform": "AWS Elastic & Serverless Compute",
  "title": "Combinar Application Load Balancer con EC2 Auto Scaling y AWS Lambda dirigida por eventos",
  "caption": "Sitio de medios ilustrativo. Un Application Load Balancer comprueba los destinos web, un grupo de Auto Scaling mantiene la capacidad y las subidas a S3 activan una Lambda Event Function.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    { "id": "alb", "role": "Capa 7 HTTP/HTTPS", "label": "Application Load Balancer" },
    { "id": "asg", "role": "Mín. 2 / Máx. 10", "label": "EC2 Auto Scaling (Multi-AZ)" },
    { "id": "s3", "role": "Activador de eventos", "label": "Bucket de subida S3" },
    { "id": "lam", "role": "Event Function bajo demanda", "label": "AWS Lambda Resize" }
  ],
  "edges": [
    { "from": "alb", "to": "asg", "label": "destinos registrados" },
    { "from": "asg", "to": "s3", "label": "editor sube imagen" },
    { "from": "s3", "to": "lam", "label": "invocación por evento" }
  ],
  "steps": [
    {
      "label": "1. Enrute el tráfico HTTP entre destinos sanos (Elastic Load Balancing)",
      "note": "Un Application Load Balancer puede enrutar solicitudes HTTP por host o ruta. Normalmente enruta hacia destinos sanos. Si todos los destinos registrados en un grupo de destinos fallan las comprobaciones de estado en las zonas habilitadas, el balanceador puede fallar en abierto y enrutar hacia esos destinos.",
      "activeNodes": ["alb"],
      "states": { "alb": "Comprobaciones activas" },
      "badge": "ELB reparte el tráfico; Auto Scaling cambia el número de instancias"
    },
    {
      "label": "2. Escale al mediodía y repare fallos automáticamente (EC2 Auto Scaling)",
      "note": "El grupo lanza instancias a partir de una plantilla en dos zonas de disponibilidad. En este ejemplo tiene un mínimo de dos, un máximo de diez y un objetivo de CPU configurado por separado del 50 por ciento. Las comprobaciones de estado del grupo pueden activar el reemplazo de instancias no saludables.",
      "activeNodes": ["alb", "asg"],
      "activeEdge": "alb->asg",
      "states": { "asg": "2 -> 8 -> 2 instancias" },
      "badge": "Verifique que cada reemplazo quede en estado saludable"
    },
    {
      "label": "3. Redimensione una imagen tras una subida a S3 (AWS Lambda)",
      "note": "La notificación de subida invoca la Lambda Event Function bajo demanda configurada. Su tiempo de espera máximo es de 30 minutos. Este diseño usa cargos bajo demanda por solicitud y cómputo, y la tarea de imagen necesita mucho menos que el máximo.",
      "activeNodes": ["s3", "lam"],
      "activeEdge": "s3->lam",
      "states": { "lam": "Pago por solicitud y ms" },
      "badge": "La transcodificación de dos horas se ejecuta como un lote separado"
    }
  ]
}
```

## Elegir la familia de instancias EC2 adecuada

| Familia de instancias EC2 | Fortaleza de hardware | Cargas de trabajo clásicas del CLF-C02 |
|---|---|---|
| **Uso general** | Equilibrio de CPU, memoria y red | Servidores web, bases de datos pequeñas, desarrollo y pruebas |
| **Optimizadas para cómputo** | CPUs de alto rendimiento | Procesamiento por lotes, **transcodificación de vídeo**, servidores de juegos, modelado científico |
| **Optimizadas para memoria** | Gran proporción de RAM respecto a CPU | Bases de datos en memoria, análisis de big data en tiempo real |
| **Optimizadas para almacenamiento** | Altas IOPS secuenciales de lectura y escritura en NVMe/SSD local | Almacenes de datos, procesamiento de registros, bases de datos locales transaccionales intensivas |
| **Computación acelerada** | **GPU** de hardware o aceleradores especializados | Entrenamiento e inferencia de aprendizaje automático, renderizado gráfico 3D |

## Contenedores, sin servidor y accesos rápidos de plataformas administradas

| Servicio | Qué hace | ¿Quién administra los servidores subyacentes? |
|---|---|---|
| **Amazon ECS** | Orquestador nativo de contenedores de AWS | El cliente (en EC2) o AWS (en **Fargate**) |
| **Amazon EKS** | Plano de control administrado de **Kubernetes** | El cliente (en EC2) o AWS (en **Fargate**) |
| **AWS Fargate** | **Motor de cómputo sin servidor** para contenedores en ECS y EKS (NO es un orquestador aparte) | **AWS** (usted define solo CPU y RAM de cada tarea) |
| **Amazon ECR** | Registro privado administrado de imágenes de contenedores | **AWS** |
| **AWS Lambda** | Funciones sin servidor dirigidas por eventos. Las Event Functions bajo demanda pueden ejecutarse hasta 30 minutos por invocación. | AWS administra la infraestructura de cómputo bajo demanda |
| **AWS Elastic Beanstalk** | PaaS administrada: suba el código y AWS aprovisiona EC2, ELB y Auto Scaling automáticamente permitiéndole inspeccionar los recursos subyacentes | AWS automatiza la orquestación; los recursos subyacentes siguen visibles |
| **Amazon Lightsail** | Servidores virtuales sencillos con tarifa mensual fija predecible | Sitios web simples y aplicaciones pequeñas |
| **AWS Batch** | Programación dinámica administrada de cómputo por lotes a gran escala | AWS aprovisiona y escala el cómputo para cada trabajo por lotes |

## Inspeccionar la capacidad web y el estado de los destinos por separado

El sandbox del equipo de medios ya tiene un grupo de Auto Scaling llamado `web-asg`. Use la cuenta de entrenamiento confirmada y `eu-west-1` para ambas lecturas. El primer comando muestra los ajustes de capacidad, los estados del ciclo de vida de las instancias y los grupos de destinos asociados. El segundo usa el ARN del grupo esperado para comprobar si el balanceador de carga puede utilizar cada instancia. Sustituya el nombre del grupo y el ARN del grupo de destinos correspondientes únicamente al inspeccionar un sandbox autorizado.

```bash
aws autoscaling describe-auto-scaling-groups \
  --region eu-west-1 --auto-scaling-group-names web-asg \
  --query 'AutoScalingGroups[0].{Desired:DesiredCapacity,Min:MinSize,Max:MaxSize,Instances:Instances[].{Id:InstanceId,Lifecycle:LifecycleState},TargetGroups:TargetGroupARNs}' \
  --output json

aws elbv2 describe-target-health \
  --region eu-west-1 \
  --target-group-arn arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef \
  --query 'TargetHealthDescriptions[].{Id:Target.Id,State:TargetHealth.State,Reason:TargetHealth.Reason}' \
  --output json
```

El ticket espera capacidad deseada 2, mínimo 2 y máximo 10. Suponga que la primera lectura muestra dos instancias en `InService`. La segunda lectura muestra una en `healthy` con motivo nulo y la otra en `unhealthy` con `Target.ResponseCodeMismatch`. La comprobación de preparación falla. Inspeccione la ruta de comprobación de estado y la respuesta HTTP de la aplicación antes de aprobar la versión. Un resultado nulo en la primera lectura exige comprobar la cuenta, la Región y el nombre antes de buscar grupos no relacionados. Cuando todos los destinos registrados fallan las comprobaciones de estado, el balanceador de carga puede fallar en abierto. Use una comprobación de solicitud de aplicación independiente para verificar la experiencia que reciben los usuarios.

Con las comprobaciones de estado de Elastic Load Balancing habilitadas, Auto Scaling puede usar la salud del balanceador además de las comprobaciones predeterminadas de EC2. El sandbox utiliza un período de gracia de 600 segundos para dar tiempo a que las aplicaciones se inicialicen antes de que el grupo use los fallos de salud para reemplazar instancias. Elija ese valor a partir del tiempo real de inicialización observado. El período de gracia no hace que el balanceador envíe tráfico a un destino que todavía no ha superado sus comprobaciones iniciales. El objetivo de CPU del recorrido guiado requiere una política de seguimiento de destino configurada aparte.

## Configurar el tiempo de espera de la función para la carga de imágenes

La [guía de tiempo de espera de AWS Lambda](https://docs.aws.amazon.com/lambda/latest/dg/configuration-timeout.html) fija el límite para una invocación de Event Function bajo demanda en 1.800 segundos. El tiempo de espera configurado y el máximo son distintos. Elija un tiempo de espera después de probar archivos habituales y las entradas más grandes que espere aceptar. Deje margen para una lectura lenta en S3 o una imagen más grande, y revise las métricas de error y duración tras el despliegue. Un llamador síncrono puede tener su propio tiempo de espera de respuesta más corto. Un ajuste que permite seguir ejecutándose a la función no prolonga una conexión aguas arriba. Este escenario de imágenes usa notificaciones asíncronas de S3, de modo que evita hacer esperar a quien sube el archivo por la imagen redimensionada.

AWS documenta hasta 90 minutos para invocaciones asíncronas y asignaciones de fuentes de eventos elegibles en Lambda Managed Instances. Ese límite ampliado excluye las asignaciones de Amazon MQ y Amazon DocumentDB, y las invocaciones síncronas siguen sujetas al máximo de 30 minutos. La transcodificación de dos horas supera ambos límites. Un trabajo por lotes administrado encaja en esa carga cuando su entrada es duradera y el procesamiento puede programarse por separado. Mantenga el consumidor de imágenes y la transcodificación nocturna separados para que un lote largo no retrase una nueva subida ni influya en la señal de escalado de la capa web.

La función de imágenes de este ejemplo usa cómputo bajo demanda común. El número de solicitudes y la duración de ejecución contribuyen a sus cargos. Provisioned Concurrency tiene un cargo independiente mientras está configurada. Otros recursos como S3 pueden generar costos independientemente de con qué frecuencia se ejecute la función. Incluya toda la canalización al comparar el costo del antiguo servidor de medios con el diseño propuesto.

Escriba las imágenes redimensionadas en un bucket de destino distinto en este diseño. Si la función vuelve a escribir en el mismo bucket y sus escrituras coinciden con el filtro de notificación, esa salida puede invocar la función de nuevo. La [guía de AWS sobre notificaciones de S3](https://docs.aws.amazon.com/lambda/latest/dg/with-s3.html) documenta este riesgo y describe cómo filtrar las notificaciones de eventos a un prefijo de entrada específico.

## Verifique la elección de cómputo con una pequeña comprobación de aceptación

Para el front end de medios, el Application Load Balancer es el punto de entrada de solicitudes y el grupo de Auto Scaling posee la capacidad EC2. El grupo puede lanzar y registrar instancias en las dos zonas de disponibilidad seleccionadas, reemplazar una instancia cuando las comprobaciones informen de un problema y ajustar la capacidad dentro de su mínimo y máximo. El ALB no crea capacidad EC2 por sí solo; el grupo de Auto Scaling no enruta solicitudes HTTP por host o ruta. La plantilla de lanzamiento aporta la configuración de la instancia, mientras que el grupo de destinos registra a dónde envía las solicitudes el agente de escucha. Mantenga esas responsabilidades separadas en el ticket.

Antes de un despliegue en el sandbox, confirme que el grupo de destinos y el grupo de Auto Scaling usen la misma cuenta, VPC y Región. Compruebe que el agente de escucha apunte al grupo de destinos y que el grupo de seguridad de la instancia permita los puertos del agente de escucha y de comprobación de estado desde el balanceador de carga. Un estado saludable de EC2 no equivale a un destino de aplicación saludable. Registre el estado de registro y de salud del destino después de que la instancia alcance `InService`; si el destino sigue no saludable, inspeccione el arranque de la aplicación y la ruta de comprobación de estado antes de ampliar el acceso de red. El ejemplo actual usa un período de gracia de 600 segundos para dar tiempo al arranque. Ese es un valor del escenario, no una recomendación universal.

El recuento deseado de dos en el ejemplo es una capacidad inicial, no una política automática de escalado por CPU. El mínimo impide reducir la escala por debajo de la línea base declarada; el máximo limita el crecimiento. Para responder a la demanda del mediodía, el propietario debe configurar y probar por separado una política de escalado con una señal y un comportamiento de enfriamiento adecuados. Si no existe ninguna política, fijar un máximo de diez no hace que el grupo escale a ocho. Cuando aumenten las solicitudes al mediodía, verifique tanto el recuento de instancias como los destinos saludables. Por la noche, confirme que la reducción de escala no elimine toda la capacidad de servicio. La alarma de hosts saludables del balanceador identifica una pérdida de destinos activos. Una comprobación de solicitud de aplicación muestra si los usuarios pueden completar la operación.

La conversión de vídeo de dos horas es una carga por lotes con un inicio y un registro de finalización definidos. Una sola invocación normal bajo demanda de Lambda no puede ejecutarse durante dos horas: su tiempo de espera máximo configurado es de 1.800 segundos, o 30 minutos. Según la excepción documentada, AWS Lambda Managed Instances permite invocaciones asíncronas y asignaciones de fuentes de eventos elegibles hasta 5.400 segundos, o 90 minutos; las asignaciones de Amazon MQ y Amazon DocumentDB están excluidas, y un llamador síncrono puede dejar de esperar antes. Noventa minutos siguen siendo menos que el trabajo de dos horas. AWS Batch es un encaje conceptual mejor para un trabajo programado intensivo en CPU porque administra la programación del cómputo por lotes en lugar de mantener abierta una función de eventos. Una tarea de contenedor puede ser útil cuando la aplicación ya está empaquetada y necesita su propio entorno de ejecución, pero no convierte automáticamente una tarea larga en una función sin servidor.

Para unos cientos de subidas de imágenes repartidas durante el día, un evento de S3 puede invocar Lambda bajo demanda. La aplicación no necesita un servidor EC2 consultando continuamente. Mantenga las subidas de origen separadas de la salida redimensionada, o aplique un filtro de prefijo de entrada, para que las propias escrituras de la función no disparen otra invocación. Ajuste el tiempo de espera con archivos grandes realistas y lecturas lentas, no solo con una muestra promedio. Un tiempo de espera de la función puede terminar la invocación, mientras que un servicio síncrono delante puede tener su propio límite de respuesta más corto. Si llega un evento durante un error transitorio, use nombres de salida idempotentes y el manejo adecuado de reintentos o fallos para que una repetición no cree duplicados confusos.

El operador puede verificar la configuración con comandos `describe` de solo lectura antes de aprobar un cambio. Para un grupo existente, inspeccione la capacidad deseada, mínima y máxima, los grupos de destinos asociados y los estados de las instancias. Para un grupo de destinos de ALB, inspeccione el estado de los destinos y sus códigos de motivo. Para la función de imágenes, inspeccione el tiempo de espera y la memoria configurados, y compárelos con las métricas de duración y error. Una comprobación de configuración en verde no demuestra una subida correcta, así que use una imagen de prueba inocua y verifique el objeto resultante exactamente una vez. Mantenga la evidencia de la transcodificación de dos horas separada de la prueba de imágenes dirigida por eventos.

La distinción del examen trata sobre responsabilidad y adecuación, no sobre implementar una flota de producción. EC2 ofrece control sobre la máquina virtual y exige que el cliente administre el sistema operativo invitado y la aplicación. Los contenedores empaquetan una aplicación; ECS o EKS orquestan tareas o pods. Fargate aporta cómputo sin servidor para contenedores, no orquestación. Lambda ejecuta código en respuesta a eventos sin administrar instancias de servidor. Elastic Beanstalk automatiza un despliegue común de plataforma mientras expone los recursos subyacentes de AWS. Lightsail ofrece una opción más sencilla de servidor virtual en paquete. AWS Batch programa trabajo por lotes. Elija la opción más sencilla que encaje con la duración, el patrón de eventos, la necesidad de control y el tiempo de inactividad previsto de la carga de trabajo.

:::predict Prevé antes de comprobar: un equipo quiere ejecutar microservicios en contenedores usando **Amazon ECS** sin aprovisionar, parchear ni dimensionar instancias host EC2 subyacentes. ¿Qué motor de cómputo de AWS debe combinar con ECS?
**AWS Fargate.** Fargate es el **motor de cómputo sin servidor** para contenedores que se ejecutan en **Amazon ECS** o **Amazon EKS**: usted especifica la CPU y la memoria del contenedor por tarea y AWS administra toda la infraestructura host subyacente.
:::

:::warning Trampas comunes del examen sobre cómputo
- **Colocar la transcodificación de dos horas en una sola invocación de Event Function.** Use un trabajo por lotes o divida el trabajo en unidades más cortas y reanudables.
- **Confundir Auto Scaling con Elastic Load Balancing**: **Auto Scaling** agrega, quita o reemplaza instancias; **ELB** distribuye el tráfico entrante entre instancias saludables.
- **Llamar orquestador a Fargate**: **ECS** y **EKS** orquestan contenedores; **Fargate** es el motor de cómputo sin servidor que ejecuta sus contenedores sin hosts EC2.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.3)
- Asocie las **cinco familias de EC2**: uso general, optimizadas para cómputo, optimizadas para memoria, optimizadas para almacenamiento y computación acelerada (GPU).
- Distinga **ECS** (orquestación de contenedores), **EKS** (Kubernetes administrado), **Fargate** (cómputo sin servidor para contenedores), **ECR** (registro de imágenes) y **Lambda** (funciones dirigidas por eventos).
- Separe **Application Load Balancer** (capa 7 HTTP/HTTPS), **Network Load Balancer** (capa 4 TCP/UDP, IP estáticas) y **Gateway Load Balancer** (dispositivos de inspección de terceros), además de **Elastic Beanstalk**, **Lightsail** y **AWS Batch**.
:::
