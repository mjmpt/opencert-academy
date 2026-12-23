---
id: clf-l-3.3
exam: clf-c02
lang: es
title: "Cómputo en AWS: EC2, contenedores, Lambda, Auto Scaling y balanceadores de carga"
summary: "Familias de instancias de EC2, cuándo usar contenedores o sin servidor, cómo trabajan juntos Auto Scaling y Elastic Load Balancing, y las opciones de plataforma más sencillas."
---

## Escenario

Una empresa de medios ejecuta tres cargas de trabajo en servidores antiguos. Un front end web tiene un tráfico que se triplica cada día a la hora de comer y cae casi a cero por la noche. Un trabajo nocturno de transcodificación de vídeo necesita CPUs potentes durante unas dos horas. Un pequeño fragmento de código redimensiona cada imagen que suben los editores, unas cientos de veces al día. Los servidores tienen que reemplazarse, y el arquitecto tiene un ticket: "Elija la opción de cómputo adecuada de AWS para cada carga de trabajo, y haga que el front end web sobreviva a un fallo de servidor sin que nadie tenga que ser avisado".

## Lo que necesita saber
### Amazon EC2

**Amazon Elastic Compute Cloud (Amazon EC2)** le da servidores virtuales llamados **instancias**. Elige una **Amazon Machine Image (AMI)** con el sistema operativo, un **tipo de instancia** con la CPU y la memoria, el almacenamiento, la red y un grupo de seguridad. Usted administra el sistema operativo y todo lo que hay en él. EC2 encaja con cargas de trabajo que necesitan control total, un sistema operativo específico o software que espera un servidor.

### Familias de instancias

Los tipos de instancia se agrupan en familias según lo que hacen bien.

| Familia | Fortaleza | Cargas de trabajo típicas |
|---|---|---|
| **Uso general** | Equilibrio de CPU, memoria y red | Servidores web, bases de datos pequeñas, desarrollo |
| **Optimizadas para cómputo** | Alto rendimiento de CPU | Procesamiento por lotes, codificación de vídeo, servidores de juegos, modelado científico |
| **Optimizadas para memoria** | Mucha memoria para conjuntos de datos que se mantienen en memoria | Bases de datos en memoria, análisis de big data en tiempo real |
| **Optimizadas para almacenamiento** | Entrada/salida de disco local, alta y rápida | Almacenes de datos, procesamiento de registros, grandes bases de datos transaccionales |
| **Computación acelerada** | GPU u otros aceleradores de hardware | Aprendizaje automático, renderizado gráfico, procesamiento de vídeo |

El trabajo de transcodificación encaja con una instancia optimizada para cómputo. El front end web encaja con uso general.

### Contenedores

Un contenedor empaqueta una aplicación con sus bibliotecas para que funcione igual en cualquier sitio. AWS ofrece:

- **Amazon Elastic Container Service (Amazon ECS)**: el servicio propio de AWS para orquestar contenedores.
- **Amazon Elastic Kubernetes Service (Amazon EKS)**: Kubernetes administrado, para equipos que ya usan Kubernetes o quieren su ecosistema.
- **AWS Fargate**: un motor de cómputo sin servidor para contenedores en ECS y EKS. Define la CPU y la memoria de cada tarea y no administra las instancias EC2 que hay debajo.
- **Amazon Elastic Container Registry (Amazon ECR)**: almacena las imágenes de los contenedores.

Con ECS o EKS puede ejecutar contenedores en instancias EC2 que administra, o en Fargate, donde AWS administra los servidores.

### Cómputo sin servidor: AWS Lambda

**AWS Lambda** ejecuta su código sin aprovisionar ni administrar servidores. Una función se inicia cuando llega un evento, como una subida de archivo a S3, una llamada a la API o una programación. Lambda escala ejecutando más copias en paralelo, y paga por el número de solicitudes y por el tiempo de cómputo usado. Las Lambda Event Functions bajo demanda admiten hasta 30 minutos por invocación. En Lambda Managed Instances las invocaciones asíncronas y las asignaciones de fuentes de eventos compatibles admiten hasta 90 minutos, excepto las de Amazon MQ y Amazon DocumentDB. El máximo para invocaciones síncronas es de 30 minutos. El código que redimensiona imágenes es un caso clásico de Lambda: se ejecuta unas cientos de veces al día y se factura por las solicitudes y el tiempo de ejecución en el modelo bajo demanda del ejemplo.

### Comparar opciones de cómputo

| Opción | Lo que usted administra | Escalado | Ideal para |
|---|---|---|---|
| **EC2** | SO, parches, entorno de ejecución, aplicación | Grupos de Auto Scaling | Control total, servidores de larga duración |
| **ECS o EKS sobre EC2** | Instancias y contenedores | Escalado del clúster y del servicio | Contenedores con control sobre los hosts |
| **Fargate** | Solo contenedores | Por tarea | Contenedores sin servidores que administrar |
| **Lambda** | Solo código | Automático, por solicitud | Tareas cortas y dirigidas por eventos |

### Amazon EC2 Auto Scaling

Un **grupo de Auto Scaling** mantiene en ejecución un número fijo de instancias sanas. Define un mínimo, un máximo y una capacidad deseada. Si una instancia falla una comprobación de estado, el grupo la reemplaza. Las **políticas de escalado** agregan o quitan instancias, por ejemplo para mantener la CPU media cerca del 50 por ciento. Una **plantilla de lanzamiento (launch template)** indica al grupo qué AMI, tipo de instancia y grupo de seguridad usar.

### Elastic Load Balancing

**Elastic Load Balancing (ELB)** reparte el tráfico entrante entre destinos sanos en varias zonas de disponibilidad.

| Balanceador de carga | Capa | Uso |
|---|---|---|
| **Application Load Balancer** | HTTP y HTTPS (capa 7) | Aplicaciones web; enrutamiento por ruta o nombre de host |
| **Network Load Balancer** | TCP y UDP (capa 4) | Rendimiento muy alto, IP estáticas, protocolos que no son HTTP |
| **Gateway Load Balancer** | Tráfico de red hacia dispositivos | Cortafuegos y herramientas de inspección de terceros |

Auto Scaling y ELB funcionan en pareja: el grupo agrega y reemplaza instancias, y el balanceador envía tráfico solo a las sanas.

### Opciones de plataforma más sencillas

- **AWS Elastic Beanstalk**: sube el código de la aplicación, y el servicio aprovisiona y administra por usted las instancias, el balanceador de carga y Auto Scaling. Aun así puede ver y cambiar los recursos subyacentes.
- **Amazon Lightsail**: servidores virtuales sencillos con un paquete mensual fijo, para sitios web pequeños y aplicaciones simples.
- **AWS Batch**: ejecuta trabajos de cómputo por lotes a cualquier escala y administra el cómputo por usted.

## Cómo funciona en la práctica

El arquitecto escribe el plan de cómputo.

```text
Carga de trabajo    Elección                              Motivo
Front end web       EC2 de uso general en un grupo de     Pico a la hora de comer, debe sobrevivir
                    Auto Scaling, mín. 2, máx. 10,        al fallo de una instancia o de una AZ
                    detrás de un Application Load Balancer
Transcodificación   EC2 optimizada para cómputo, iniciada  Dos horas de CPU intensiva cada noche
de vídeo            por programación, terminada al acabar
Redimensionar      AWS Lambda activada por subida a S3   Corta, dirigida por eventos, inactiva la mayor parte del día
imágenes
```

### Construir el nivel web

1. Cree una plantilla de lanzamiento con la AMI web, un tipo de instancia de uso general y el grupo de seguridad web.
2. Cree un grupo de Auto Scaling en dos zonas de disponibilidad con mínimo 2, deseado 2 y máximo 10.
3. Añada una política de seguimiento de destino: mantener la CPU media en el 50 por ciento.
4. Cree un Application Load Balancer en subredes públicas y asocie el grupo de destinos del grupo.

```text
aws autoscaling create-auto-scaling-group --auto-scaling-group-name web-asg --launch-template LaunchTemplateName=web-lt --min-size 2 --max-size 10 --desired-capacity 2 --vpc-zone-identifier "subnet-0aa1,subnet-0bb2" --target-group-arns arn:aws:elasticloadbalancing:eu-west-1:111122223333:targetgroup/web-tg/0123456789abcdef
```

A la hora de comer sube la CPU, la política agrega instancias, y el balanceador empieza a enviar tráfico a cada nueva instancia cuando supera las comprobaciones de estado. Por la noche, el grupo vuelve a dos. Si una instancia falla, el grupo la reemplaza y nadie es avisado.

### La función de imágenes

La función de Lambda está conectada al bucket de subida mediante una notificación de evento de S3. Cada subida ejecuta la función una vez. No hay servidor que parchear, y el costo mensual corresponde a unos cientos de invocaciones cortas.

## Errores comunes

- **Ejecutar código corto y dirigido por eventos en una instancia EC2 siempre encendida.** AWS administra los servidores de Lambda. Si activas Provisioned Concurrency, se cobra por separado.
- **Ejecutar dos horas de transcodificación de vídeo en una sola invocación.** Usa EC2, Fargate, AWS Batch o divide el trabajo.
- **Confundir Auto Scaling con el balanceo de carga.** Auto Scaling cambia el número de instancias. ELB reparte el tráfico entre ellas.
- **Pensar que Fargate es un orquestador de contenedores separado.** Fargate es el motor de cómputo sin servidor para ECS y EKS.
- **Colocar todas las instancias en una sola zona de disponibilidad.** Reparte el grupo de Auto Scaling en al menos dos AZ para tener alta disponibilidad.

## Enfoque del examen

- Relacionar una carga de trabajo con una familia de instancias de EC2.
- Elegir entre EC2, contenedores en ECS o EKS, Fargate y Lambda para una necesidad descrita.
- Explicar cómo los grupos de Auto Scaling dan elasticidad y reemplazan las instancias fallidas.
- Describir qué hace Elastic Load Balancing y cuándo usar un Application o un Network Load Balancer.
- Reconocer Elastic Beanstalk y Lightsail como formas más sencillas de ejecutar aplicaciones.

## Resumen

- EC2 ofrece servidores virtuales agrupados en familias: uso general, cómputo, memoria, almacenamiento y aceleradas.
- ECS y EKS ejecutan contenedores; Fargate los ejecuta sin servidores que administrar.
- Lambda ejecuta código dirigido por eventos. Comprueba el tiempo máximo del tipo de invocación que utilices.
- Auto Scaling ajusta y repara el número de instancias; ELB reparte el tráfico entre destinos sanos.
- Elastic Beanstalk y Lightsail simplifican la ejecución de una aplicación cuando no necesita control total.
