---
id: saa-l-2.1c
exam: saa-c03
lang: es
title: "Contenedores en AWS: ECS, EKS, Fargate, ECR y migración de aplicaciones a contenedores"
summary: "Decida cuándo usar contenedores, orquéstelos con ECS o EKS y planifique la migración de una aplicación existente a contenedores."
---

## Escenario

Un banco ejecuta una aplicación Java en un par de instancias EC2 grandes. Las publicaciones de versiones tardan un fin de semana, las instancias están inactivas el 70 por ciento del tiempo y una actualización de dependencias rompió producción una vez, porque los servidores de prueba y de producción eran distintos. El equipo de arquitectura quiere empaquetar la aplicación como contenedores, ejecutar varios servicios en paralelo, escalar cada servicio por separado y evitar gestionar una flota de servidores. Algunos desarrolladores ya conocen Kubernetes.

## Lo que necesita saber
### Por qué contenedores

Un contenedor empaqueta una aplicación con sus bibliotecas y se ejecuta como un proceso aislado sobre un núcleo de sistema operativo compartido. Los contenedores arrancan en segundos, tienen menos sobrecarga que las máquinas virtuales, se ejecutan igual en cualquier sitio y permiten agrupar muchos servicios en un mismo host. Encajan de forma natural con los microservicios: servicios pequeños y desplegables de forma independiente, cada uno con su propio ciclo de escalado y de publicación. Una imagen de contenedor es inmutable. Desplegar significa sustituir los contenedores en ejecución por una imagen nueva, lo que respalda la **infraestructura inmutable**.

### Amazon ECR

Amazon Elastic Container Registry almacena, analiza y gestiona imágenes de contenedor. Admite repositorios privados y públicos, análisis de imágenes (con Inspector), políticas de ciclo de vida para caducar las imágenes antiguas, etiquetas inmutables y replicación entre Regiones y cuentas. ECS, EKS, Fargate y Lambda descargan imágenes de contenedor desde él.

### Amazon ECS

Amazon Elastic Container Service es el orquestador nativo de AWS. Conceptos:

- **Definición de tarea**: el plano (imágenes, CPU, memoria, puertos, entorno, roles de IAM, registro de logs).
- **Tarea**: una instancia en ejecución de una definición de tarea. Un **servicio** mantiene un número deseado de tareas en marcha, sustituye las que fallan e se integra con balanceadores de carga y con Application Auto Scaling.
- **Clúster**: grupo lógico de tareas y servicios.
- **Tipos de lanzamiento y capacidad**: **Fargate** (sin servidor, sin instancias que gestionar), **EC2** (gestiona las instancias de contenedores, lo que da control sobre los tipos de instancia, las GPU, los precios Spot y Reserved) y ECS Anywhere para servidores locales.
- El **rol de tarea** da a los contenedores permisos de AWS. El **rol de ejecución de tarea** permite a ECS descargar imágenes y escribir logs.
- El modo de red `awsvpc` da a cada tarea su propia interfaz de red y su propio grupo de seguridad.

### Amazon EKS

Amazon Elastic Kubernetes Service ejecuta un plano de control de Kubernetes gestionado. Las cargas de trabajo se ejecutan como pods en grupos de nodos gestionados (EC2), en Fargate, o en EKS Auto Mode, que gestiona los nodos por usted. Elija EKS cuando necesite las API de Kubernetes, manifiestos y gráficos de Helm existentes, portabilidad con otras nubes o clústeres locales, o el ecosistema de Kubernetes. EKS Distro y EKS Anywhere ejecutan la misma distribución fuera de AWS. Los roles de IAM para cuentas de servicio o EKS Pod Identity dan a cada pod sus propios permisos de AWS.

### ECS frente a EKS y Fargate frente a EC2

| Pregunta | Elija |
|---|---|
| El camino más sencillo, solo AWS, equipo pequeño | ECS |
| Conocimientos de Kubernetes, portabilidad multinube o híbrida | EKS |
| Sin gestión de servidores, carga variable | Fargate (con ECS o EKS) |
| Uso alto y constante, GPU, precios Spot, tipos de instancia concretos | Capacidad EC2 |
| Aplicación web sencilla de un solo contenedor con configuración mínima | AWS App Runner |

### Migrar aplicaciones a contenedores

Un camino práctico de migración:

1. **Evalúe** la aplicación. ¿No tiene estado? ¿Dónde guarda los datos de sesión, los archivos y la configuración? Las partes con estado deben salir del contenedor: las sesiones a ElastiCache o DynamoDB, los archivos a S3 o EFS, la configuración a Parameter Store o Secrets Manager.
2. **Contenerice**: escriba un Dockerfile, construya la imagen y súbala a ECR. AWS App2Container puede analizar aplicaciones Java y .NET en servidores y generar imágenes de contenedor y artefactos de despliegue.
3. **Despliegue** en ECS o EKS detrás de un Application Load Balancer, usando despliegues continuos o azul/verde (CodeDeploy admite azul/verde en ECS).
4. **Escale** con el autoescalado del servicio según la CPU, la memoria o el número de solicitudes por destino.
5. **Observe** con CloudWatch Container Insights y X-Ray.

Las cargas con estado también son posibles: los volúmenes de EFS se conectan a ECS y EKS (incluido Fargate) para archivos compartidos, y los volúmenes de EBS pueden conectarse a tareas de ECS y pods de EKS. Las bases de datos suelen quedarse en servicios gestionados como RDS.

### Principios de diseño de microservicios

Cada servicio es dueño de sus datos y expone una API o eventos. Los servicios son **sin estado** siempre que sea posible, de modo que cualquier copia puede atender cualquier solicitud y sustituirlas es barato. Se comunican mediante balanceadores de carga, colas o eventos (lecciones anteriores). Se despliegan y escalan de forma independiente. Use una malla de servicios o AWS Cloud Map para el descubrimiento de servicios cuando haga falta, y ECS Service Connect para un descubrimiento sencillo dentro de ECS.

## Cómo funciona en la práctica

Contenerizar la aplicación del banco:

1. Escriba un Dockerfile que compile el JAR en una imagen de ejecución ligera. Construya y suba:

```bash
aws ecr create-repository --repository-name bank/payments
aws ecr get-login-password | docker login --username AWS --password-stdin 111122223333.dkr.ecr.eu-west-1.amazonaws.com
docker build -t bank/payments .
docker tag bank/payments:latest 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
docker push 111122223333.dkr.ecr.eu-west-1.amazonaws.com/bank/payments:1.0.0
```

2. Registre una definición de tarea con 1 vCPU y 2 GB de memoria, un rol de tarea que permita leer un secreto y un controlador de logs para CloudWatch Logs.
3. Cree un servicio de ECS en Fargate con tres tareas en subredes privadas de tres zonas de disponibilidad, detrás de un grupo de destino de ALB con comprobaciones de estado.
4. Asocie un escalado por seguimiento de destino sobre el número de solicitudes del ALB por destino.
5. Traslade el almacén de sesiones a ElastiCache y los archivos subidos a S3 para que las tareas sigan sin estado.
6. Use CodeDeploy azul/verde para que una versión defectuosa se revierta automáticamente.

El equipo que quiera Kubernetes puede seguir los mismos pasos en EKS con perfiles de Fargate, y el manifiesto de Deployment sustituye a la definición de tarea.

## Errores comunes

- **Guardar estado dentro del contenedor.** Desaparece cuando se sustituye la tarea.
- **Un contenedor enorme con muchos procesos.** Divídalo por responsabilidad para que cada parte escale y falle por separado.
- **Elegir EKS sin conocimientos de Kubernetes.** ECS es más sencillo cuando no se necesita portabilidad.
- **Olvidar los roles.** El rol de tarea es para la aplicación. El rol de ejecución es para el propio ECS.
- **Tareas en subredes públicas con IP públicas.** Usa subredes privadas y un ALB.
- **Ejecutar contenedores como root con la etiqueta `latest` mutable.** Fije las versiones y use etiquetas inmutables.

## Enfoque del examen

- Decida si una carga de trabajo debe usar contenedores, y ECS frente a EKS.
- Elija Fargate para no gestionar servidores y EC2 para control o coste en cargas constantes.
- Explique cómo migrar una aplicación: externalizar el estado, construir en ECR, desplegar detrás de un balanceador de carga.
- Aplique roles de tarea y redes privadas para la seguridad.
- Conecte contenedores mediante colas, eventos y balanceadores de carga para lograr un acoplamiento débil.

## Resumen

- Los contenedores empaquetan las aplicaciones para un despliegue coherente, rápido y denso, y encajan con los microservicios.
- ECR almacena las imágenes. ECS es el orquestador nativo de AWS. EKS ejecuta Kubernetes gestionado.
- Fargate elimina la gestión de nodos. La capacidad EC2 ofrece opciones de control y de coste.
- La migración exige externalizar el estado y la configuración antes de contenerizar.
- Los roles de tarea y las subredes privadas aseguran los contenedores.
- Las imágenes inmutables permiten despliegues y reversiones seguros.
