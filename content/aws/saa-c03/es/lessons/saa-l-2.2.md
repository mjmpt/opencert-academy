---
id: saa-l-2.2
exam: saa-c03
lang: es
title: "Fundamentos de alta disponibilidad: Regiones, zonas de disponibilidad, Route 53 y eliminación de puntos únicos de fallo"
summary: "Diseñe arquitecturas que sobrevivan al fallo de componentes y de zonas de disponibilidad usando varias zonas, balanceo de carga, comprobaciones de estado y enrutamiento de Route 53."
---

## Escenario

Una aseguradora regional ejecuta su portal de siniestros en una única instancia EC2 con una base de datos MySQL local en una sola zona de disponibilidad. El mes pasado, la zona sufrió un corte de energía y el portal estuvo caído cinco horas. La empresa fija ahora un objetivo de disponibilidad del 99,95 por ciento para el portal y le pide enumerar cada punto único de fallo y eliminarlo del diseño, sin pasar a una segunda nube.

## Lo que necesita saber
### Disponibilidad y tolerancia a fallos

La **disponibilidad** es la proporción de tiempo en la que un sistema funciona. Suele expresarse como porcentaje: un 99,9 por ciento permite unas 8,8 horas de caída al año, un 99,95 por ciento unas 4,4 horas y un 99,99 por ciento unos 53 minutos. La **alta disponibilidad (HA)** significa que el sistema sigue funcionando, quizá con una interrupción breve, cuando falla un componente. La **tolerancia a fallos** va más allá: el sistema continúa sin interrupción y sin pérdida de datos, normalmente a mayor coste. La **resiliencia** incluye la recuperación ante fallos y ante desastres. La disponibilidad esperada de un sistema formado por componentes en serie es el producto de sus disponibilidades, así que cada dependencia adicional en la ruta de la solicitud la reduce. Los componentes redundantes en paralelo la aumentan.

### Infraestructura global de AWS

Una **Región** es una zona geográfica con varias **zonas de disponibilidad (AZ)** aisladas. Una AZ es uno o más centros de datos con energía, refrigeración y redes independientes, conectados con las demás AZ de la Región mediante enlaces de baja latencia. La mayoría de los diseños reparten una carga de trabajo entre al menos dos AZ de una misma Región, y entre Regiones solo cuando el negocio exige recuperación ante desastres regional o latencia global. **Local Zones** y **Wavelength Zones** llegan a ciudades y redes de telecomunicaciones. Algunos servicios son zonales (una instancia EC2, un volumen EBS, una subred, una puerta de enlace NAT), otros son regionales por diseño y se reparten entre AZ por usted (S3, DynamoDB, SQS, Lambda, ELB), y otros son globales (IAM, Route 53, CloudFront).

### Puntos únicos de fallo que buscar

| Componente | Diseño débil | Diseño resiliente |
|---|---|---|
| Cómputo | Una instancia | ASG en 2 o más AZ detrás de un balanceador de carga |
| Base de datos | Instancia en una sola AZ | RDS Multi-AZ, Aurora con réplicas, DynamoDB |
| Balanceador de carga | Un único proxy autogestionado | ELB (gestionado, multi-AZ) |
| Ruta de salida | Una puerta de enlace NAT | Una puerta de enlace NAT por AZ |
| DNS | Un único servidor DNS | Route 53 |
| Almacenamiento | Almacenamiento de instancia o un volumen EBS | S3, EFS (multi-AZ) o datos de bloques replicados |
| Conectividad | Una VPN o un enlace de Direct Connect | Dos enlaces, idealmente en ubicaciones distintas |
| Personas y procesos | Pasos de recuperación manuales | Procedimientos automatizados y probados |

### Elastic Load Balancing y comprobaciones de estado

Un balanceador de carga envía el tráfico solo a los destinos sanos de las AZ habilitadas. Si una AZ falla, el balanceador deja de usar sus destinos, y el grupo de Auto Scaling lanza sustitutos en las AZ restantes. Asegúrese de que las AZ restantes tienen capacidad suficiente para absorber la carga: con dos AZ, cada una debe poder soportar el 100 por ciento del pico, o use tres AZ y ejecute cada una a un 67 por ciento aproximadamente. Las comprobaciones de estado deben probar las dependencias de forma superficial: una comprobación que llama a la base de datos puede provocar un fallo en cascada si la base de datos se ralentiza, mientras que una comprobación que solo confirma que el proceso está activo puede seguir enviando tráfico a una instancia rota. Elíjalas con cuidado.

### Amazon Route 53

Route 53 es un servicio DNS de alta disponibilidad con comprobaciones de estado. Políticas de enrutamiento:

| Política | Comportamiento | Uso |
|---|---|---|
| Simple | Un registro, uno o varios valores | Un único recurso |
| Ponderada (weighted) | Reparte el tráfico por proporción | Migraciones graduales, azul/verde, pruebas A/B |
| De latencia (latency) | Enruta a la Región con menor latencia | Aplicaciones globales con pilas regionales |
| De conmutación por error (failover) | Activo-pasivo. Principal mientras esté sano, si no, secundario | Recuperación ante desastres, sitio de respaldo estático |
| Por geolocalización (geolocation) | Según la ubicación del usuario | Localización de contenido, cumplimiento normativo |
| Por geoproximidad (geoproximity) | Por distancia, con sesgo | Desplazar carga entre Regiones |
| Respuesta multivalor (multivalue answer) | Hasta ocho registros sanos | Distribución sencilla en el cliente |
| Basada en IP (IP-based) | Según el CIDR del cliente | Enrutamiento por ISP o red corporativa |

Las **comprobaciones de estado** vigilan endpoints, otras comprobaciones de estado o alarmas de CloudWatch. Los **registros de alias** apuntan a recursos de AWS (ELB, CloudFront, sitio web de S3, API Gateway) sin cargo por consulta y funcionan en el vértice de la zona. Un TTL bajo acelera la conmutación, porque los resolvers guardan las respuestas durante el TTL. Route 53 Application Recovery Controller añade controles de enrutamiento y comprobaciones de preparación para conmutaciones complejas.

### Diseñar para el fallo

Suponga que los componentes fallan. Use tiempos de espera, reintentos con retroceso exponencial y variación aleatoria (*jitter*), interruptores de circuito (*circuit breakers*) y degradación controlada (servir contenido en caché o reducido). Use la **estabilidad estática**: un sistema que sigue funcionando sin necesidad de llamar a las API del plano de control durante un fallo, por ejemplo, teniendo ya capacidad en ejecución en cada AZ en lugar de depender de lanzar instancias nuevas en una emergencia. Practique con simulacros (*game days*) y, cuando proceda, con AWS Fault Injection Service.

## Cómo funciona en la práctica

Rediseño del portal de siniestros:

1. Cree dos subredes privadas adicionales en otras dos AZ y una plantilla de lanzamiento para la aplicación.
2. Coloque un ASG en tres AZ (mínimo 3, máximo 9), registrado en un grupo de destino de ALB. Defina la comprobación de estado del balanceador en una ruta ligera `/health`.
3. Sustituya la MySQL local por RDS Multi-AZ (siguiente lección). Guarde los documentos subidos en S3.
4. Cree una puerta de enlace NAT en cada AZ y una tabla de rutas por AZ que apunte a su propia puerta de enlace NAT.
5. Cree un registro de alias en Route 53 hacia el ALB. Cree un segundo conjunto de registros para un sitio estático de mantenimiento en S3 como secundario de conmutación por error, vinculado a una comprobación de estado de Route 53 sobre el ALB.
6. Ejecute un simulacro: detenga todas las instancias de una AZ y confirme que el portal sigue activo y que el ASG se reequilibra.

Una comprobación de estado de conmutación por error de Route 53 desde la CLI:

```bash
aws route53 create-health-check --caller-reference portal-2026-11 \
  --health-check-config Type=HTTPS,FullyQualifiedDomainName=portal.example.com,ResourcePath=/health,RequestInterval=30,FailureThreshold=3
```

Estimar la disponibilidad: si la capa web (tres AZ) tiene un 99,99 por ciento, la capa de base de datos (Multi-AZ) un 99,95 por ciento, y ambas están en serie, la disponibilidad combinada es de aproximadamente un 99,94 por ciento. Por eso la capa de base de datos decide el resultado aquí.

## Errores comunes

- **Dos AZ dimensionadas al 60 por ciento cada una.** Si una falla, la otra tiene que asumir el 120 por ciento. Planifique la capacidad para la pérdida de una AZ.
- **Una dependencia compartida oculta en la ruta de la solicitud.** Una sola puerta de enlace NAT, un único servidor de licencias o un único reenviador DNS anula la redundancia.
- **Comprobaciones de estado demasiado profundas o demasiado superficiales.** Ajústelas para detectar fallos reales sin provocar cascadas.
- **TTL de DNS alto en los registros de conmutación por error.** Los clientes conservan la respuesta antigua durante minutos u horas.
- **Multi-Región por defecto.** Añade coste y complejidad. Úselo cuando los requisitos lo exijan.
- **No probar nunca la conmutación por error.** Los planes de recuperación sin probar suelen fallar.

## Enfoque del examen

- Identifique los puntos únicos de fallo y proponga el reemplazo gestionado y multi-AZ.
- Elija una política de enrutamiento de Route 53 según la necesidad de conmutación, latencia, reparto por pesos o geografía.
- Decida entre multi-AZ (disponibilidad) y multi-Región (recuperación ante desastres o latencia).
- Relacione los objetivos de disponibilidad con la arquitectura.
- Dimensione la capacidad para sobrevivir a la pérdida de una AZ.

## Resumen

- La disponibilidad es la proporción de tiempo en la que un sistema funciona. Las dependencias en serie la reducen, la redundancia la aumenta.
- Las Regiones contienen AZ aisladas. Reparte cada capa en al menos dos, preferiblemente tres.
- ELB con comprobaciones de estado y un grupo de Auto Scaling sustituye los destinos fallidos de forma automática.
- Route 53 ofrece conmutación por error con comprobaciones de estado, y enrutamiento ponderado, por latencia y geográfico.
- Cree una puerta de enlace NAT por AZ y elimine otros puntos únicos de fallo ocultos.
- Pruebe los fallos con regularidad.
