---
id: saa-l-2.1d
exam: saa-c03
lang: es
title: "Escalado y balanceo de carga: Auto Scaling, tipos de ELB y estrategias de escalado"
summary: "Elija el escalado horizontal o vertical, configure las políticas de Auto Scaling y seleccione el tipo adecuado de Elastic Load Balancing."
---

## Escenario

Una aplicación de venta de entradas funciona en una única instancia EC2 grande. Durante la apertura de la venta, la CPU llega al 100 por ciento y el sitio se bloquea. Un ingeniero propone comprar una instancia aún más grande. La arquitecta propone varias instancias más pequeñas detrás de un balanceador de carga, que se añaden cuando sube la carga y se eliminan cuando baja, sin que un cliente vea nunca una página de error. Un segundo requisito: un servicio de juegos en tiempo real sobre la misma plataforma necesita un balanceador de carga que gestione millones de conexiones TCP con direcciones IP estáticas.

## Lo que necesita saber
### Escalado vertical y horizontal

El **escalado vertical** (*scale up*) significa una instancia más grande: más CPU, memoria o almacenamiento. Es sencillo, pero tiene un límite superior, exige detener y arrancar la instancia para la mayoría de los cambios y deja un único punto de fallo. El **escalado horizontal** (*scale out*) añade más copias de un componente detrás de un balanceador de carga. Casi no tiene techo, mejora la disponibilidad entre zonas de disponibilidad y funciona mejor en capas sin estado. Las bases de datos son la excepción habitual: escalan primero hacia arriba, y hacia fuera mediante réplicas de lectura, fragmentación (*sharding*) o motores distribuidos.

### Amazon EC2 Auto Scaling

Un **grupo de Auto Scaling (ASG)** mantiene una flota de instancias EC2 entre un tamaño mínimo y uno máximo, alrededor de una capacidad deseada. Sustituye las instancias en mal estado, las reparte entre las subredes (zonas de disponibilidad) que elija y las registra en los grupos de destino de los balanceadores de carga. Lanza instancias a partir de una **plantilla de lanzamiento**, que define la AMI, el tipo de instancia, los grupos de seguridad y los datos de usuario. Una política de instancias mixtas combina capacidad bajo demanda y Spot, y varios tipos de instancia.

Políticas de escalado:

| Política | Cómo funciona | Uso |
|---|---|---|
| Seguimiento de destino (target tracking) | Mantiene una métrica cerca de un objetivo, como un 50 por ciento de CPU media o 1.000 solicitudes por destino | La opción por defecto, la más sencilla de operar |
| Escalado por pasos (step scaling) | Añade o quita capacidad por tramos según el tamaño de la alarma | Control fino de las reacciones |
| Escalado simple (simple scaling) | Un ajuste por alarma, con un periodo de espera (*cooldown*) | Heredado, usa las otras |
| Escalado programado (scheduled scaling) | Cambia la capacidad a horas fijas | Picos previsibles, como un lunes por la mañana |
| Escalado predictivo (predictive scaling) | Usa aprendizaje automático sobre el histórico para escalar antes de la demanda | Ciclos diarios o semanales regulares |

Ajustes útiles: **comprobaciones de estado** (estado de EC2 por defecto, y comprobaciones de ELB cuando el grupo está detrás de un balanceador de carga), tiempo de **calentamiento** (*warm-up*) para que una instancia nueva no cuente en las métricas antes de estar lista, periodos de **cooldown**, **actualización de instancias** para la sustitución progresiva tras un cambio de AMI, **ganchos de ciclo de vida** para ejecutar acciones al lanzar o terminar, y **pools calientes** (*warm pools*) de instancias ya inicializadas para escalar hacia fuera más rápido. Buenas métricas de escalado son el uso de CPU, el número de solicitudes por destino (`ALBRequestCountPerTarget`) y, para los trabajadores de colas, el backlog por instancia basado en la profundidad de la cola de SQS.

Otros servicios escalan con **Application Auto Scaling**: servicios de ECS, capacidad de DynamoDB, réplicas de Aurora, concurrencia aprovisionada de Lambda y más.

### Elastic Load Balancing

Elastic Load Balancing reparte el tráfico entre destinos en varias zonas de disponibilidad y comprueba su estado. Hay cuatro tipos.

| Tipo | Capa | Puntos fuertes | Uso habitual |
|---|---|---|---|
| Application Load Balancer (ALB) | 7 (HTTP, HTTPS, gRPC) | Enrutamiento por ruta y por host, reglas de cabecera y de consulta, redirecciones, autenticación con Cognito u OIDC, WebSockets, destinos Lambda, WAF | Aplicaciones web, microservicios, contenedores |
| Network Load Balancer (NLB) | 4 (TCP, UDP, TLS) | Rendimiento muy alto y latencia baja, una IP estática o IP elástica por zona, conserva la IP del cliente, PrivateLink | Juegos, IoT, protocolos que no son HTTP, IP fijas |
| Gateway Load Balancer (GWLB) | 3 (paquetes IP, GENEVE) | Inserción transparente de dispositivos virtuales de terceros, como cortafuegos e inspección | Dispositivos de seguridad |
| Classic Load Balancer | 4 y 7 | Heredado | Solo cargas de trabajo existentes |

Funciones comunes a la familia: **balanceo entre zonas** (activado por defecto en ALB, opcional en NLB, con posibles cargos por transferencia de datos), **drenaje de conexiones** (retraso de desregistro) para terminar las solicitudes en curso, **sesiones persistentes** mediante cookies (úselas solo cuando el estado no pueda externalizarse), terminación TLS con certificados de ACM y **comprobaciones de estado** a nivel de grupo de destino.

### Principios de escalado que lo hacen funcionar

- Mantenga los servidores de aplicación **sin estado**. Ponga las sesiones en ElastiCache o DynamoDB, y los archivos en S3 o EFS.
- Escale según una métrica que refleje el cuello de botella real.
- Reparta la carga entre al menos dos zonas de disponibilidad. Configure el ASG para usar subredes en cada una.
- Pruebe la reducción de capacidad (*scale-in*) con el mismo cuidado que el aumento. La terminación debe ser ordenada.
- Recuerde los límites de los servicios posteriores: las bases de datos y las APIs de terceros también necesitan protección frente a una flota creciente.

## Cómo funciona en la práctica

Para la aplicación de venta de entradas:

1. Cree una plantilla de lanzamiento a partir de una AMI de referencia con la aplicación instalada y un script de datos de usuario que la arranque.
2. Cree un ALB en tres subredes públicas con un listener HTTPS, un certificado de ACM y un grupo de destino con comprobación de estado en `/health`.
3. Cree un ASG en tres subredes privadas: mínimo 3, deseado 3, máximo 30, asociado al grupo de destino y usando comprobaciones de estado de ELB.
4. Añada una política de seguimiento de destino sobre la CPU media del 50 por ciento y otra sobre `ALBRequestCountPerTarget` de 500.
5. Añada una acción programada que suba el mínimo a 12 treinta minutos antes de la hora conocida de apertura de la venta.
6. Cree un NLB con IP elásticas para el servicio de juegos, un listener TCP en el puerto del juego y un grupo de destino de servidores de juego.

```bash
aws autoscaling put-scaling-policy --auto-scaling-group-name tickets-asg \
  --policy-name cpu50 --policy-type TargetTrackingScaling \
  --target-tracking-configuration '{"PredefinedMetricSpecification":{"PredefinedMetricType":"ASGAverageCPUUtilization"},"TargetValue":50.0}'

aws autoscaling put-scheduled-update-group-action --auto-scaling-group-name tickets-asg \
  --scheduled-action-name onsale --start-time 2026-12-01T08:30:00Z --min-size 12
```

Durante un pico, sube el número de solicitudes del ALB, el seguimiento de destino añade instancias, estas superan la comprobación de estado tras el calentamiento y reciben tráfico. Cuando termina el pico, la reducción de capacidad elimina instancias tras el retraso de desregistro.

## Errores comunes

- **Escalar con la métrica equivocada.** La CPU no sirve para una capa limitada por E/S o por colas. Use el número de solicitudes o el backlog de la cola.
- **Usar sesiones persistentes como estrategia de estado.** La pérdida de una instancia elimina las sesiones y el reparto de carga queda desigual.
- **Usar un ALB cuando se necesitan IP estáticas.** Las IP del ALB cambian. Use un NLB (o Global Accelerator delante).
- **Una sola zona de disponibilidad en el ASG.** El fallo de una zona elimina toda la capacidad.
- **Reducción de capacidad agresiva.** Los periodos de cooldown cortos provocan oscilaciones. Use seguimiento de destino y un calentamiento razonable.
- **Sin calentamiento de instancias ni periodo de gracia de salud.** Las instancias nuevas se marcan como no sanas y se sustituyen en bucle.

## Enfoque del examen

- Elija el escalado horizontal para capas sin estado, y sepa dónde sigue siendo necesario el vertical.
- Seleccione la política correcta: seguimiento de destino, por pasos, programado o predictivo.
- Asocie el tipo de balanceador de carga al requisito: enrutamiento de capa 7, TCP con IP estáticas, inserción de dispositivos.
- Combine ASG, comprobaciones de estado de ELB y varias zonas de disponibilidad para la disponibilidad.
- Escale los trabajadores según la profundidad de la cola y mantenga las capas sin estado.

## Resumen

- Escale horizontalmente las capas sin estado y verticalmente las bases de datos, hasta que necesiten réplicas o fragmentación.
- Los grupos de Auto Scaling mantienen la capacidad entre un mínimo y un máximo, en varias zonas, a partir de una plantilla de lanzamiento.
- El seguimiento de destino es la política por defecto. El escalado programado y el predictivo cubren patrones conocidos.
- ALB enruta en capa 7, NLB en capa 4 con IP estáticas, GWLB inserta dispositivos.
- Use las comprobaciones de estado de ELB, el calentamiento y el drenaje de conexiones.
- Elija métricas de escalado que reflejen el cuello de botella real.
