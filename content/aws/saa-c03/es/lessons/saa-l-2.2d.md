---
id: saa-l-2.2d
exam: saa-c03
lang: es
title: "Infraestructura inmutable, automatización, cuotas y monitorización para la fiabilidad"
summary: "Mantenga la infraestructura coherente con código y automatización, gestione las cuotas de servicio, y use monitorización y trazas para detectar fallos pronto, también en aplicaciones heredadas."
---

## Escenario

La flota de producción de una empresa de software se ha desviado: tres servidores ejecutan versiones ligeramente distintas de las bibliotecas, porque los ingenieros los parchearon a mano. Un despliegue fallido la semana pasada dejó la aplicación caída, la reversión tardó dos horas y la alarma de monitorización saltó solo cuando los clientes llamaron. En un simulacro, la Región de reserva no pudo lanzar sus instancias porque la cuota de la cuenta para esa familia de instancias era solo de 5. Le piden que la plataforma sea repetible, observable y esté preparada para escalar en una emergencia.

## Lo que necesita saber
### Infraestructura inmutable

En una infraestructura **mutable** cambia los servidores en su sitio: los parchea, los edita, los reinicia. Con el tiempo se desvían y se convierten en copos de nieve, únicos. En una infraestructura **inmutable** nunca modifica un servidor en ejecución. Construye una imagen nueva, lanza instancias nuevas a partir de ella y elimina las antiguas. Ventajas: entornos idénticos, reversión sencilla (conserva la imagen anterior), ausencia de desviaciones de configuración y artefactos probados. En AWS, esto significa AMI de referencia (*golden AMI*) construidas con EC2 Image Builder, imágenes de contenedor en ECR, y plantillas de lanzamiento referenciadas por los grupos de Auto Scaling. Una versión nueva se despliega con una **actualización de instancias** de un ASG, con un despliegue azul/verde (CodeDeploy, Elastic Beanstalk, ECS) o con DNS ponderado y despliegues canary. Revertir significa volver a la imagen anterior.

### Infraestructura como código y automatización

**AWS CloudFormation** crea, actualiza y elimina **pilas** (*stacks*) a partir de plantillas en JSON o YAML. Gestiona las dependencias, admite conjuntos de cambios para previsualizar las actualizaciones, reversión ante fallos y **detección de desviaciones** para encontrar cambios manuales. **StackSets** despliega pilas en varias cuentas y Regiones. AWS CDK genera plantillas a partir de lenguajes de programación. Otras herramientas de automatización: AWS Systems Manager (runbooks de Automation, Patch Manager, State Manager, Session Manager), la remediación de AWS Config y la autorreparación de Auto Scaling. Automatizar la construcción y la recuperación de la infraestructura garantiza la integridad: los entornos de la Región principal y de la Región de DR salen de la misma plantilla, así que coinciden.

### Cuotas de servicio y limitación de tasa

Cada servicio de AWS tiene **cuotas** (antes llamadas límites) por cuenta y Región, algunas ajustables y otras fijas. Ejemplos: cuotas de vCPU de EC2 por grupo de familias de instancias, VPC por Región, IP elásticas, concurrencia de Lambda. **Service Quotas** permite ver y solicitar aumentos, y configurar alarmas de CloudWatch sobre el uso. Los servicios también **limitan** (*throttle*) las llamadas a la API y las solicitudes, y responden con errores como HTTP 429 o `ThrottlingException`. Los diseños fiables piden las cuotas con antelación, sobre todo en una Región de reserva en la que solo esperas escalar durante un desastre, usan reintentos con retroceso exponencial y variación aleatoria (*jitter*), y usan colas o cachés para suavizar las ráfagas. Los SDK de AWS reintentan automáticamente con retroceso.

### Monitorización y visibilidad de la carga de trabajo

La fiabilidad necesita mediciones y alertas.

- **Amazon CloudWatch** recopila métricas, registros y eventos, y genera **alarmas**. Use alarmas compuestas para reducir el ruido, paneles para las vistas operativas, Logs Insights para las consultas y filtros de métricas para convertir patrones de registros en métricas. Los **canaries** de Synthetics ejecutan comprobaciones programadas sobre los endpoints, y RUM y Application Signals añaden vistas de usuario real y de nivel de servicio.
- **AWS X-Ray** traza las solicitudes entre servicios, mostrando un mapa de servicios, la latencia por segmento y los errores. Encuentre qué llamada posterior es lenta. También se admite el rastreo basado en OpenTelemetry.
- **AWS CloudTrail** registra la actividad de la API. **AWS Config** sigue la configuración.
- **AWS Health** y el panel de salud muestran los eventos que afectan a sus recursos, como los mantenimientos programados. Trusted Advisor ofrece comprobaciones, incluidas recomendaciones sobre cuotas de servicio y tolerancia a fallos.
- **Métricas basadas en los objetivos de negocio**: elija indicadores que importen al negocio, como la tasa de éxito de compra, la latencia p99, la antigüedad de la cola o el consumo del presupuesto de errores, y no solo la CPU.

### Mejorar la fiabilidad de aplicaciones heredadas

Cuando no puede cambiar la aplicación, la envuelve con servicios de AWS:

| Problema | Opción |
|---|---|
| Un servidor único no puede escalar | Grupo de Auto Scaling de tamaño 1 con una plantilla de lanzamiento para autorrecuperarse, más instantáneas de EBS |
| Necesita una IP fija | Network Load Balancer con IP elásticas, o una IP elástica reasociada en la conmutación |
| Necesita archivos compartidos | EFS o FSx |
| Fallos de conexión a la base de datos en la conmutación | RDS Proxy |
| Sin alta disponibilidad integrada | Elastic Disaster Recovery, recuperación automática de EC2, o clústeres de conmutación de Windows Server en FSx o EC2 entre AZ |
| Dependencia fija de un sistema local | VPN o Direct Connect, Storage Gateway, Route 53 Resolver |

La **recuperación automática** de EC2 reinicia una instancia dañada en otro hardware con el mismo ID de instancia, las mismas direcciones IP y los mismos volúmenes EBS conectados. Se configura con una acción de alarma de CloudWatch sobre la comprobación de estado del sistema.

## Cómo funciona en la práctica

Hacer la plataforma repetible y observable:

1. Defina la VPC, el ASG, el ALB y las alarmas en una plantilla de CloudFormation guardada en Git. Revise los cambios mediante conjuntos de cambios en la canalización.
2. Construya una AMI de referencia cada semana con EC2 Image Builder. Actualice la versión de la plantilla de lanzamiento y después inicie una actualización de instancias del ASG con un porcentaje mínimo de instancias sanas del 90.
3. Use un despliegue azul/verde de CodeDeploy para la aplicación. Si el entorno nuevo falla sus comprobaciones de estado, el tráfico nunca se mueve.
4. Active la detección de desviaciones y una regla de Config que marque las instancias lanzadas fuera del ASG.
5. En la Región de reserva, solicita aumentos de cuota para la familia de vCPU que necesitarás, y añade una alarma de Service Quotas al 80 por ciento de uso.
6. Añada alarmas de CloudWatch sobre métricas de negocio (tasa de éxito de la compra) y sobre los 5xx del ALB, y trazado con X-Ray en la capa de API.

```bash
aws autoscaling start-instance-refresh --auto-scaling-group-name web-asg \
  --preferences '{"MinHealthyPercentage":90,"InstanceWarmup":120}'

aws service-quotas request-service-quota-increase --service-code ec2 \
  --quota-code L-1216C47A --desired-value 256
```

El último comando sube la cuota de instancias bajo demanda estándar en ejecución (compruebe el código en la consola o con `list-service-quotas`).

## Errores comunes

- **Parchear servidores a mano.** Se desvían. Construya una imagen y sustituya los servidores.
- **Olvidar las cuotas en la Región de DR.** Una recuperación que no puede lanzar instancias no es una recuperación.
- **Alarmas solo sobre la infraestructura.** Los clientes notan los errores y la latencia. Cree alarmas también sobre eso.
- **Reintentos sin retroceso.** Amplifican la caída. Use retroceso exponencial y variación aleatoria.
- **Desplegar plantillas sin conjuntos de cambios.** Una actualización puede sustituir una base de datos. Previsualice los cambios.
- **Sin trazado en los microservicios.** Sin él, encontrar la dependencia lenta lleva horas.

## Enfoque del examen

- Elija despliegues inmutables (nueva AMI o imagen, azul/verde) frente a los cambios en el sitio.
- Use CloudFormation, Systems Manager y Config para mantener la infraestructura coherente.
- Planifique las cuotas y el tratamiento de la limitación de tasa para los entornos de reserva.
- Elija CloudWatch, X-Ray, CloudTrail y Health para la visibilidad, y defina las métricas a partir de las necesidades del negocio.
- Mejore las aplicaciones heredadas con Auto Scaling de uno, autorrecuperación, EFS, NLB y RDS Proxy.

## Resumen

- La infraestructura inmutable sustituye los servidores en lugar de cambiarlos, lo que da repetibilidad y reversión rápida.
- CloudFormation y Systems Manager automatizan la creación, el parcheo y la detección de desviaciones.
- Las cuotas y la limitación de tasa deben planificarse, sobre todo en las Regiones de recuperación.
- Las alarmas de CloudWatch, las trazas de X-Ray y AWS Health dan aviso temprano.
- Defina las métricas de fiabilidad a partir de los objetivos de negocio.
- Las aplicaciones heredadas ganan fiabilidad al envolverlas con servicios, sin cambiar su código.
