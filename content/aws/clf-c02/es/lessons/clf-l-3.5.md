---
id: clf-l-3.5
exam: clf-c02
lang: es
title: "Redes en AWS: VPC, subredes, grupos de seguridad, ACL de red y Route 53"
summary: "Cómo se organiza una VPC, cómo llega el tráfico a las subredes públicas y privadas, la diferencia entre los grupos de seguridad con estado y las ACL de red sin estado, y cómo el DNS y los servicios de borde dirigen a los usuarios."
---

## Escenario

Una empresa SaaS está trasladando su portal de clientes a AWS. Los servidores web deben ser accesibles desde internet a través de un balanceador de carga. La base de datos nunca debe ser accesible desde internet. Los servidores de base de datos, aun así, necesitan descargar parches del sistema operativo. El equipo de seguridad también quiere bloquear un rango de IP hostil en toda la subred web después de un ataque el mes pasado, y el equipo de producto quiere que los clientes accedan al portal en `portal.example.com` con conmutación automática si el sitio principal cae. El ingeniero de red dibuja el diseño antes de que empiece el ticket de construcción.

## Lo que necesita saber
### Amazon VPC

Una **nube privada virtual (VPC)** es una red virtual aislada lógicamente en una Región, con un rango de direcciones IP que usted elige, como `10.0.0.0/16`. Dentro crea **subredes**, cada una con una parte del rango. **Cada subred vive en exactamente una zona de disponibilidad**, así que un diseño de alta disponibilidad usa subredes en al menos dos AZ.

| Componente | Función |
|---|---|
| **Subred** | Un rango de direcciones IP en una AZ donde coloca los recursos |
| **Tabla de rutas** | Reglas que deciden a dónde va el tráfico de una subred |
| **Puerta de enlace de internet (internet gateway)** | Conecta la VPC con internet en ambos sentidos |
| **Puerta de enlace NAT (NAT gateway)** | Permite que las instancias en subredes privadas inicien conexiones salientes a internet, bloqueando las conexiones iniciadas desde fuera |
| **Punto de enlace de VPC (VPC endpoint)** | Conexión privada desde la VPC a servicios de AWS como S3, sin cruzar internet |

### Subredes públicas y privadas

- Una **subred pública** tiene una ruta hacia una puerta de enlace de internet. Aquí van los balanceadores de carga y los bastiones (bastion hosts).
- Una **subred privada** no tiene ruta hacia una puerta de enlace de internet. Aquí van los servidores de aplicaciones y las bases de datos. Si necesitan salida, por ejemplo para descargar parches, su tabla de rutas envía el tráfico de internet a una puerta de enlace NAT en una subred pública.

### Grupos de seguridad y ACL de red

| | Grupo de seguridad | ACL de red |
|---|---|---|
| Se aplica a | Instancia o interfaz de red | Subred |
| Estado | **Con estado**: el tráfico de respuesta se permite automáticamente | **Sin estado**: el tráfico de respuesta necesita su propia regla |
| Reglas | Solo reglas de permiso | Reglas de permiso y de denegación |
| Evaluación | Todas las reglas se evalúan juntas | Las reglas se evalúan en orden numérico, gana la primera coincidencia |
| Por defecto | Grupo nuevo: no se permite entrada, toda la salida está permitida | La ACL por defecto permite todo el tráfico de entrada y salida |
| Uso típico | "La base de datos acepta 5432 solo desde el grupo de seguridad web" | "Denegar 203.0.113.0/24 para toda la subred" |

Los grupos de seguridad son el control principal. Las ACL de red añaden una capa para toda la subred, por ejemplo para denegar un rango de direcciones, algo que los grupos de seguridad no pueden hacer porque no tienen reglas de denegación.

### Conectar redes

- El **emparejamiento de VPC (VPC peering)** conecta dos VPC de forma privada. El emparejamiento no es transitivo: si A se empareja con B y B con C, A no puede llegar a C a través de B.
- **AWS Transit Gateway** actúa como un centro que conecta muchas VPC y redes locales.
- **AWS Site-to-Site VPN** y **AWS Direct Connect** conectan un centro de datos u oficina con AWS, y se tratan en la lección de despliegue.
- **AWS PrivateLink** expone un servicio de forma privada a otras VPC.

### DNS y red de borde

- **Amazon Route 53** es un servicio DNS de alta disponibilidad. Registra nombres de dominio, responde consultas DNS y ejecuta **comprobaciones de estado (health checks)**. Las políticas de enrutamiento incluyen simple, ponderada, por latencia, de conmutación por error (failover) y por geolocalización.
- **Amazon CloudFront** es la red de distribución de contenido que guarda en caché el contenido en las ubicaciones de borde.
- **AWS Global Accelerator** da a su aplicación dos **direcciones IP estáticas** y envía el tráfico de los usuarios por la red global de AWS hasta el punto de conexión sano más cercano. Ayuda a aplicaciones que no son HTTP y a usuarios que necesitan direcciones IP fijas.

| Servicio | Funciona en | Ideal para |
|---|---|---|
| Route 53 | DNS | Nombres, conmutación basada en el estado, enrutamiento por latencia |
| CloudFront | Caché HTTP en el borde | Contenido web estático y dinámico cerca de los usuarios |
| Global Accelerator | Capa de red, IP anycast estáticas | Conmutación rápida entre Regiones, aplicaciones TCP o UDP |

## Cómo funciona en la práctica

El ingeniero de red documenta la distribución.

```text
VPC portal-prod  10.0.0.0/16  eu-west-1

Subred            AZ          CIDR          Ruta 0.0.0.0/0 hacia  Aloja
public-a          eu-west-1a  10.0.0.0/24   puerta de enlace de internet  ALB, puerta NAT
public-b          eu-west-1b  10.0.1.0/24   puerta de enlace de internet  ALB
app-a             eu-west-1a  10.0.10.0/24  puerta NAT            servidores web
app-b             eu-west-1b  10.0.11.0/24  puerta NAT            servidores web
db-a              eu-west-1a  10.0.20.0/24  ninguna               base de datos principal
db-b              eu-west-1b  10.0.21.0/24  ninguna               base de datos en espera

Grupos de seguridad
  sg-alb   entrada 443 desde 0.0.0.0/0
  sg-web   entrada 8080 solo desde sg-alb
  sg-db    entrada 5432 solo desde sg-web
ACL de red en las subredes públicas
  regla 90  denegar todo desde 203.0.113.0/24
  regla 100 permitir todo (se mantiene el comportamiento por defecto)
```

### Por qué la base de datos está segura

Las subredes de la base de datos no tienen ruta hacia internet, así que nada en internet puede llegar a ellas. Incluso dentro de la VPC, el grupo de seguridad de la base de datos acepta el puerto 5432 solo desde las instancias del grupo de seguridad web. Dos capas independientes la protegen. Los servidores web de las subredes de aplicaciones descargan parches a través de la puerta NAT, pero nadie desde fuera puede iniciar una conexión hacia ellos.

### Bloquear el rango hostil

Los grupos de seguridad no pueden denegar, así que el ingeniero añade la regla 90 a la ACL de red de las subredes públicas. Como las reglas de las ACL se evalúan en orden, la denegación de la regla 90 se aplica antes que el permiso de la regla 100.

### DNS con conmutación por error

En Route 53, el ingeniero crea un registro de conmutación por error para `portal.example.com`. El primario apunta al balanceador de carga de eu-west-1 con una comprobación de estado; el secundario apunta a una página estática de mantenimiento en otra Región. Si la comprobación de estado falla, Route 53 responde con el secundario.

```text
aws ec2 describe-route-tables --filters Name=vpc-id,Values=vpc-0abc123 --query "RouteTables[].Routes[]"
```

El ingeniero ejecuta esto después de la construcción para confirmar que solo las subredes públicas enrutan hacia la puerta de enlace de internet.

## Errores comunes

- **Poner una base de datos en una subred pública "por comodidad".** Use subredes privadas y referencias a grupos de seguridad.
- **Esperar que un grupo de seguridad deniegue un rango de IP.** Los grupos de seguridad solo permiten; use una ACL de red para denegar.
- **Olvidar el tráfico de retorno en una ACL de red.** Las ACL son sin estado; permite el rango de puertos efímeros para las respuestas.
- **Pensar que una puerta NAT permite que internet llegue a las instancias privadas.** Permite solo conexiones salientes.
- **Suponer que el emparejamiento de VPC es transitivo.** Usa Transit Gateway para conexiones en forma de centro entre muchas VPC.

## Enfoque del examen

- Describir una VPC, las subredes, las tablas de rutas, las puertas de enlace de internet y las puertas NAT.
- Distinguir grupos de seguridad (con estado, a nivel de instancia, solo permiten) de ACL de red (sin estado, a nivel de subred, permiten y deniegan).
- Ubicar los recursos correctamente en subredes públicas o privadas.
- Saber usar Route 53 para DNS, registro de dominios y enrutamiento basado en el estado.
- Elegir CloudFront o Global Accelerator para la entrega en el borde y el enrutamiento global rápido.

## Resumen

- Una VPC es su red aislada en una Región; cada subred está en una zona de disponibilidad.
- Las subredes públicas enrutan hacia una puerta de enlace de internet; las privadas usan una puerta NAT solo para salida.
- Los grupos de seguridad son cortafuegos con estado de solo permiso en las instancias; las ACL de red son reglas de subred sin estado con denegación.
- El emparejamiento de VPC une dos VPC; Transit Gateway une muchas redes a través de un centro.
- Route 53 gestiona el DNS y la conmutación por error; CloudFront guarda en caché en el borde; Global Accelerator da IP estáticas sobre la red de AWS.
