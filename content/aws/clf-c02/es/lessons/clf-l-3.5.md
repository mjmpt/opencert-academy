---
id: clf-l-3.5
exam: clf-c02
exam_version: "exam guide revision 1.3 (2026-10-29), latest on the revisions page"
objective_ids: [clf-3.5]
lang: es
title: "Redes en AWS: VPC, subredes, grupos de seguridad, ACL de red y Route 53"
summary: "Cómo se organiza una VPC, cómo llega el tráfico a las subredes públicas y privadas, la diferencia entre los grupos de seguridad con estado y las ACL de red sin estado, y cómo el DNS y los servicios de borde dirigen a los usuarios."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/what-is-amazon-vpc.html
    title: "What is Amazon VPC? (AWS documentation)"
    checked: 2026-11-24
    expect: ["subnet", "internet gateway"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control traffic to your AWS resources using security groups (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateful"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network access control lists (AWS documentation)"
    checked: 2026-11-24
    expect: ["stateless"]
  - url: https://docs.aws.amazon.com/Route53/latest/DeveloperGuide/Welcome.html
    title: "What is Amazon Route 53? (AWS documentation)"
    checked: 2026-11-24
    expect: ["DNS", "health checking"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator? (AWS documentation)"
    checked: 2026-11-24
    expect: ["static IP addresses"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpcs.html
    title: "describe-vpcs (AWS CLI Command Reference)"
    checked: 2026-12-24
    expect: ["Describes your VPCs", "VpcId"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Diseño de arquitectura VPC para un portal SaaS
Una empresa SaaS está construyendo su VPC de producción en `eu-west-1` con cuatro reglas firmes: los clientes acceden a `portal.example.com` con conmutación por error DNS automatizada, un rango de IP hostil (`203.0.113.0/24`) debe bloquearse explícitamente en el perímetro de la subred, los servidores web están en privado mientras descargan parches del SO hacia el exterior y la base de datos PostgreSQL tiene cero exposición a internet. Combinar en capas **Route 53**, **subredes públicas y privadas**, **NAT Gateway**, **Network ACLs** y **Security Groups** cumple cada requisito con claridad.
:::

## Seguir el tráfico a través de una arquitectura Amazon VPC

Una **Amazon VPC** abarca una sola **Región de AWS** con un bloque CIDR elegido (como `10.0.0.0/16`), dividido en **subredes** donde **cada subred vive dentro de exactamente una zona de disponibilidad**.

```oca-walkthrough
{
  "id": "clf-l-3-5-vpc-traffic-flow",
  "mode": "flow",
  "platform": "Amazon VPC Multi-Tier Networking",
  "title": "Cómo Route 53, IGW, Network ACLs, Security Groups y NAT Gateway protegen una app de 3 capas",
  "caption": "Route 53 resuelve el nombre de host al ALB público configurado. El Internet Gateway transporta el tráfico público, las Network ACLs filtran en los límites de subred y los Security Groups con estado restringen el acceso de ALB a aplicación y base de datos. Los servidores privados pueden iniciar conexiones salientes mediante el NAT Gateway.",
  "trademark": "Diagrama arquitectónico original de OpenCert Academy basado en documentación de AWS. Amazon Web Services y AWS son marcas comerciales de Amazon.com, Inc. o sus afiliadas. OpenCert Academy no está afiliada ni respaldada por Amazon Web Services.",
  "nodes": [
    { "id": "r53", "role": "DNS global", "label": "Route 53 + IGW" },
    { "id": "pub", "role": "Subred pública", "label": "NACL + ALB + NAT GW" },
    { "id": "app", "role": "Subred privada", "label": "Capa de app (SG permite ALB)" },
    { "id": "db", "role": "Subred aislada", "label": "Capa BD (solo puerto 5432)" }
  ],
  "edges": [
    { "from": "r53", "to": "pub", "label": "HTTPS 443" },
    { "from": "pub", "to": "app", "label": "SG a SG 8080" },
    { "from": "app", "to": "db", "label": "SG a SG 5432" }
  ],
  "steps": [
    {
      "label": "1. Resuelva portal.example.com con conmutación basada en estado (Route 53 + IGW)",
      "note": "Route 53 devuelve la respuesta DNS configurada para el ALB. Cuando el principal falla su evaluación de estado configurada, el enrutamiento de conmutación puede devolver el registro secundario. Los clientes se conectan al ALB público a través del Internet Gateway (IGW).",
      "activeNodes": ["r53"],
      "states": { "r53": "Comprobación = Saludable" },
      "badge": "Las subredes públicas tienen una ruta 0.0.0.0/0 -> IGW"
    },
    {
      "label": "2. Deniegue explícitamente un CIDR hostil en el borde de la subred (Network ACL)",
      "note": "Como los Security Groups solo admiten reglas de permiso, agregue la regla 90 (Deny 203.0.113.0/24) sin estado en la Network ACL antes de la regla 100 (Allow all) en las subredes públicas que alojan el ALB y el NAT Gateway.",
      "activeNodes": ["r53", "pub"],
      "activeEdge": "r53->pub",
      "states": { "pub": "Regla 90 bloquea atacante" },
      "badge": "Las NACL son sin estado, a nivel de subred, numeradas y admiten Deny explícito"
    },
    {
      "label": "3. Encadene Security Groups con estado y enrute parches vía NAT Gateway",
      "note": "La subred privada de aplicación no tiene ruta directa al IGW. Su ruta 0.0.0.0/0 apunta al NAT Gateway para que los hosts inicien conexiones salientes, por ejemplo para descargar parches del SO. El NAT Gateway no filtra el tráfico según su finalidad. sg-web permite entrada en 8080 solo desde sg-alb.",
      "activeNodes": ["pub", "app"],
      "activeEdge": "pub->app",
      "states": { "app": "Solo salida vía NAT GW" },
      "badge": "Los Security Groups son con estado (el tráfico de retorno se permite automáticamente)"
    },
    {
      "label": "4. Aísle la base de datos dentro de subredes privadas sin salida",
      "note": "Las subredes de BD tienen cero rutas a internet; sg-db acepta el puerto 5432 exclusivamente desde sg-web. Use VPC Endpoints cuando las subredes privadas necesiten acceder a S3 o DynamoDB sin cruzar internet.",
      "activeNodes": ["app", "db"],
      "activeEdge": "app->db",
      "states": { "db": "Cero rutas a internet" },
      "badge": "Defensa en profundidad: enrutamiento privado + Security Groups encadenados"
    }
  ]
}
```

## Security Groups frente a Network ACLs (tabla imprescindible del CLF-C02)

| Característica | Security Group | Network ACL (NACL) |
|---|---|---|
| **Se asocia a** | **Instancia / ENI** | **Subred** |
| **Estado** | **Con estado** (el tráfico de retorno se permite automáticamente) | **Sin estado** (debe permitir explícitamente los puertos efímeros de retorno) |
| **Tipos de reglas** | **Solo reglas de permiso** (no puede denegar explícitamente una IP) | **Reglas de permiso Y de denegación** |
| **Orden de evaluación** | Evalúa **todas las reglas** en conjunto | Evalúa en **orden ascendente de número de regla** (gana la primera coincidencia) |
| **Comportamiento por defecto** | Un SG nuevo deniega toda entrada y permite toda salida | La NACL por defecto permite toda entrada y salida |

## Servicios de red entre VPC, DNS y borde

| Servicio | Alcance / capa | Función principal |
|---|---|---|
| **VPC Peering** | Enlace privado 1 a 1 entre dos VPC | Enrutamiento privado de baja latencia (**no transitivo**: A-B y B-C no enlaza A-C) |
| **AWS Transit Gateway** | Concentrador regional central de red | Conecta decenas o cientos de VPC y enlaces locales VPN/Direct Connect sin crear una malla compleja |
| **VPC Endpoints / AWS PrivateLink** | Conexión privada sobre la red troncal de AWS | Acceda a S3, DynamoDB o servicios de socios de forma privada sin IGW ni NAT Gateway |
| **Amazon Route 53** | DNS global y registrador de dominios | Registro de dominios, enrutamiento DNS (simple, ponderado, latencia, conmutación, geolocalización) y **comprobaciones de estado** |
| **Amazon CloudFront** | Caché de borde CDN HTTP/HTTPS | Almacena contenido web y multimedia en ubicaciones de borde cercanas a los usuarios globales |
| **AWS Global Accelerator** | Capa de red (TCP/UDP) con **2 direcciones IP anycast estáticas** | Enrutamiento global rápido y determinista con conmutación instantánea sobre la red troncal de AWS para cargas no HTTP o con IP fija |

Confirme la identidad de la VPC y su CIDR principal con una lectura acotada:

```bash
aws ec2 describe-vpcs \
  --vpc-ids vpc-0123456789abcdef0 \
  --query 'Vpcs[0].{Id:VpcId,Cidr:CidrBlock,State:State}' \
  --region eu-west-1 \
  --output json
```

```json
{
  "Id": "vpc-0123456789abcdef0",
  "Cidr": "10.30.0.0/16",
  "State": "available"
}
```

## Diagnostique toda la ruta antes de cambiar una regla

El ejemplo de la CLI es una lectura de inventario deliberadamente estrecha. Confirma un ID de VPC, su bloque CIDR principal y su estado en `eu-west-1`. No muestra qué subredes existen, qué tabla de rutas está asociada a cada subred, si un grupo de seguridad permite el origen ni si el DNS resuelve al punto de conexión previsto. Una VPC marcada como `available` puede seguir conteniendo una base de datos inaccesible. No convierta este resultado en una afirmación de que el portal es accesible.

Ante un tiempo de espera agotado en el portal, siga la ruta desde el llamador hasta la base de datos y recopile evidencia en cada límite. Primero confirme que `portal.example.com` resuelve al punto de conexión público esperado y que cualquier registro de comprobación de estado o conmutación de Route 53 tiene el destino previsto. Después identifique la subred del balanceador de carga e inspeccione la tabla de rutas asociada. Una subred pública necesita una ruta hacia el Internet Gateway y una ruta de dirección pública adecuada para tráfico originado en internet. Una subred privada de aplicación suele usar un NAT Gateway para actualizaciones de paquetes salientes, pero esa ruta no permite que internet inicie una conexión hacia la aplicación. La subred de la base de datos no debe tener una ruta pública solo porque la aplicación necesite acceder a ella.

Luego pruebe los controles de seguridad para la tupla de cinco elementos exacta: dirección de origen, puerto de origen, dirección de destino, puerto de destino y protocolo. Un grupo de seguridad en la ENI de la base de datos debe permitir TCP 5432 desde el grupo de seguridad de la aplicación cuando el diseño usa esa cadena. Los grupos de seguridad son con estado, así que el tráfico de respuesta para una conexión permitida se rastrea automáticamente. Una ACL de red es sin estado y se asocia a una subred, así que sus reglas ordenadas de entrada y salida deben permitir tanto los paquetes de ida como los de vuelta. Una ACL personalizada que permite entrada en 5432 pero bloquea la ruta de respuesta puede seguir provocando un tiempo de espera agotado. La NACL no sustituye a restringir el grupo de seguridad de la base de datos.

Use la observación para distinguir las causas probables. Si el DNS devuelve una dirección errónea, cambiar una ruta no arreglará al cliente. Si la aplicación resuelve bien pero sus paquetes nunca llegan al balanceador, inspeccione la ruta pública, la asignación de direcciones y la ACL de entrada de la subred. Si el balanceador está sano pero la aplicación no puede abrir TCP 5432, verifique la ruta de aplicación a base de datos, ambos grupos de seguridad, los puertos de retorno de la NACL y el estado del servicio de escucha de la base de datos. Registre las marcas de tiempo y los detalles de origen y destino para comparar los registros. Un saludo TCP correcto demuestra conectividad de transporte desde esa ubicación de prueba, pero no demuestra que la aplicación tenga credenciales válidas ni que su consulta sea correcta.

Antes de un cambio, capture la asociación actual de la tabla de rutas y el orden de las reglas. Haga un único cambio aprobado cada vez y repita la misma prueba desde el mismo origen. Si el resultado empeora, revierta ese cambio concreto en lugar de abrir todo el tráfico entrante. Evite usar `0.0.0.0/0` para administración de bases de datos como atajo de diagnóstico. Un permiso amplio puede ocultar el error real de la ruta mientras expone un servicio a orígenes no previstos. Tras la recuperación, registre qué control bloqueaba la ruta y añada una comprobación de regresión a la revisión de despliegue.

Para el registro de la ventana de cambios, incluya la subred y la AZ del cliente, la dirección de destino resuelta, la hora de la prueba, el ID de la tabla de rutas, los ID de los grupos de seguridad implicados y los números de regla de la NACL. Compare una solicitud antes y otra después con el mismo cliente y destino. Una captura breve de paquetes o un registro de conexiones puede mostrar si el SYN llegó al destino y si volvió una respuesta, pero no sustituye comprobar la autenticación de la aplicación ni la salud de la base de datos. Fije una condición objetiva de parada, como no lograr un saludo correcto en una ventana de prueba de cinco minutos, e indique quién puede aprobar la reversión. Vuelva a comprobar una segunda subred tras arreglar la primera ruta para que una corrección en una sola AZ no parezca una reparación completa. Conserve una instantánea de consola o CLI de las asociaciones y reglas anteriores antes de editarlas. Esto ofrece al operador un plan de cambios estrecho y reversible, y hace útil la evidencia para el siguiente ingeniero de guardia.

:::predict Prevé antes de comprobar: un ingeniero de seguridad necesita **bloquear explícitamente** todos los paquetes entrantes desde un único CIDR abusivo (`203.0.113.0/24`) en toda una subred pública. ¿Debe añadir la regla de denegación en el **Security Group** o en la **Network ACL**?
**En la Network ACL.** Los **Security Groups admiten solo reglas de permiso** y no pueden crear reglas explícitas de denegación. Las **Network ACLs** operan en el límite de la subred y evalúan reglas numeradas de permiso y denegación en orden ascendente.
:::

:::warning Trampas del examen sobre redes VPC y de borde
- **Pensar que un NAT Gateway permite que internet inicie conexiones hacia instancias privadas**: NAT Gateway permite únicamente conexiones **iniciadas desde dentro hacia fuera**.
- **Olvidar las reglas de tráfico de retorno en Network ACLs personalizadas**: las NACL son **sin estado**, por lo que deben coincidir tanto las reglas de entrada como las de salida de retorno.
- **Confundir CloudFront con Global Accelerator**: **CloudFront** almacena en caché contenido HTTP en ubicaciones de borde; **Global Accelerator** ofrece **dos direcciones IP estáticas** y enruta tráfico TCP/UDP sobre la red global de AWS.
:::

:::exam-lens Puntos de verificación del dominio 3 del CLF-C02 (clf-3.5)
- Domine los elementos básicos de VPC: **VPC** (1 Región), **Subred** (1 AZ), **Internet Gateway** (internet bidireccional para subred pública), **NAT Gateway** (internet solo saliente para subred privada) y **VPC Endpoint** (acceso privado a servicios de AWS).
- Domine **Security Groups** (nivel de instancia, **con estado**, **solo permiso**) frente a **Network ACLs** (nivel de subred, **sin estado**, **permiso y denegación** numerados).
- Separe **VPC Peering** (1 a 1 no transitivo) de **Transit Gateway** (concentrador central), y **Route 53** (DNS y comprobaciones de estado) de **CloudFront** (caché CDN) y **Global Accelerator** (IP estáticas sobre la red de AWS).
:::
