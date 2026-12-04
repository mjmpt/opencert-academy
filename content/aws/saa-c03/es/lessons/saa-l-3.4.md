---
id: saa-l-3.4
exam: saa-c03
lang: es
title: "Diseño de la arquitectura de red: distribución de VPC, direccionamiento IP, enrutamiento, peering y Transit Gateway"
summary: "Planifique los rangos CIDR de las VPC y las capas de subredes, y conecte muchas VPC con peering, Transit Gateway y servicios compartidos."
---

## Escenario

Un minorista pasa de una cuenta de AWS a doce, y cada equipo creó su propia VPC con el mismo rango 10.0.0.0/16. Ahora el equipo de servicios compartidos no puede conectar las VPC, porque las direcciones solapadas no pueden enrutarse. Mientras tanto, la red local debe llegar a todas las VPC, y una malla rápida de peering necesitaría decenas de conexiones. Le piden crear un plan de direccionamiento y una topología que escale hasta cincuenta VPC.

## Lo que necesita saber
### Direccionamiento de VPC

Una VPC tiene un bloque CIDR IPv4 de entre /16 y /28 (y puede tener bloques CIDR secundarios), además de un bloque IPv6 opcional. Las subredes toman una parte del rango de la VPC y viven en una AZ. AWS reserva cinco direcciones IP en cada subred (las cuatro primeras y la última), así que una /24 tiene 251 direcciones utilizables. Reglas de planificación:

- **No solapar** los rangos entre VPC ni con las redes locales que vaya a conectar. Use los rangos privados de RFC 1918: 10.0.0.0/8, 172.16.0.0/12 y 192.168.0.0/16.
- Planifique el crecimiento: asigne bloques mayores de los necesarios (una /16 por VPC, una /20 o /24 por subred) y reserve rangos por cuenta y Región en un plan central de gestión de direcciones IP. **Amazon VPC IP Address Manager (IPAM)** registra y asigna CIDR entre cuentas y Regiones.
- Use **subredes separadas por capa y por AZ**: públicas, de aplicación, de datos y, a veces, subredes de endpoints y de administración. Dimensione las subredes según el número de ENI, porque servicios como Lambda dentro de una VPC, los pods de EKS y los endpoints de interfaz consumen direcciones.
- Considere IPv6: las VPC de doble pila evitan NAT para el tráfico IPv6 saliente usando una puerta de enlace de internet solo de salida.

### Enrutamiento

Cada subred está asociada a una tabla de rutas. La ruta `local` es automática. Añada rutas hacia una puerta de enlace de internet, una puerta de enlace NAT, una conexión de peering de VPC, un transit gateway, una puerta de enlace privada virtual, un endpoint de VPC o una interfaz de red. Gana la **coincidencia de prefijo más largo**. Las rutas no son transitivas en el peering: si A tiene peering con B y B con C, A no puede llegar a C a través de B. Las asociaciones de borde y las tablas de rutas de gateway permiten colocar dispositivos de inspección en la ruta.

### Peering de VPC

Una **conexión de peering de VPC** es un enlace privado uno a uno entre dos VPC, en la misma cuenta o en cuentas y Regiones distintas. El tráfico se mantiene en la red de AWS sin cuello de botella de puerta de enlace ni de ancho de banda, y el peering dentro de la misma Región no tiene cuota horaria (aplican cargos de transferencia de datos entre AZ y entre Regiones). Límites: no se admiten CIDR solapados, no hay enrutamiento transitivo, no hay enrutamiento de borde a borde a través de la VPN o la puerta de enlace de internet del par, y cada lado necesita rutas y reglas de grupos de seguridad. El peering encaja con un número pequeño de VPC. Con N VPC, una malla completa necesita N(N-1)/2 conexiones, lo que se vuelve inmanejable (50 VPC necesitarían 1.225).

### AWS Transit Gateway

Un **transit gateway** es un concentrador regional que conecta VPC, conexiones VPN y puertas de enlace de Direct Connect, en un modelo de concentrador y radios (*hub and spoke*). Cada VPC crea un **adjunto**. El enrutamiento se controla mediante **tablas de rutas del transit gateway**, que permiten la segmentación, por ejemplo separar producción de desarrollo u obligar al tráfico a pasar por una VPC de inspección. Propiedades:

- Enrutamiento transitivo entre adjuntos, si las tablas de rutas lo permiten.
- Admite **peering entre Regiones** entre transit gateways, y multidifusión.
- Se comparte entre cuentas con AWS RAM.
- Cobra por hora de adjunto y por GB procesado.
- Escala a miles de VPC, con alto ancho de banda por adjunto de VPC (con un límite por adjunto).

| Característica | Peering de VPC | Transit Gateway |
|---|---|---|
| Topología | Uno a uno | Concentrador y radios |
| Transitivo | No | Sí, según la tabla de rutas |
| Escala | Pocas VPC | Cientos o miles |
| Coste | Solo transferencia de datos (misma Región) | Cargo horario por adjunto más procesamiento de datos |
| Inspección centralizada | Difícil | Natural |
| Ancho de banda | Sin límite de puerta de enlace | Límite por adjunto |

### Otros patrones de conexión

**AWS PrivateLink** expone un servicio de una VPC a otras como endpoint de interfaz sin exponer toda la red, sin preocuparse por solapamientos de CIDR. Encaja con SaaS y con servicios compartidos que consumen muchas cuentas. **AWS Cloud WAN** gestiona redes globales entre Regiones mediante una política. Una **VPC compartida** (compartir subredes con RAM) permite que muchas cuentas usen una sola VPC, evitando el enrutamiento entre ellas. **Network Firewall** y **Gateway Load Balancer** insertan inspección en una VPC central.

### Ubicación de los recursos

Coloque los recursos donde cumplan los objetivos de latencia, cumplimiento normativo y coste: cerca de los usuarios, en una Región que cumpla la residencia de datos, en subredes de la capa adecuada, y en la misma AZ que los socios con mucho tráfico para reducir la transferencia entre AZ cuando la resiliencia lo permita.

## Cómo funciona en la práctica

Reparar la red del minorista:

1. Adopte un pool de IPAM de 10.0.0.0/8 con asignaciones de /16 por VPC. Plan: producción 10.16.0.0/12 y desarrollo 10.32.0.0/12, red local 10.0.0.0/16.
2. Vuelva a direccionar las VPC que se solapan (una reconstrucción, ya que no se puede cambiar el CIDR principal). Use CIDR secundarios solo para crecer.
3. Cree un transit gateway en la Región principal y compártalo con la organización mediante RAM.
4. Adjunte cada VPC y la puerta de enlace de la VPN Site-to-Site o de Direct Connect. Cree dos tablas de rutas: `prod` y `dev`. Asocie los adjuntos y propague las rutas para que producción llegue a los servicios compartidos y a la red local, pero no a desarrollo.
5. En cada VPC, añade una ruta para 10.0.0.0/8 hacia el transit gateway en la tabla de rutas de cada subred privada.

```bash
aws ec2 create-transit-gateway --description "org-hub" --options AmazonSideAsn=64512,DefaultRouteTableAssociation=disable,DefaultRouteTablePropagation=disable
aws ec2 create-transit-gateway-vpc-attachment --transit-gateway-id tgw-0abc --vpc-id vpc-0111 --subnet-ids subnet-0a subnet-0b
aws ec2 create-route --route-table-id rtb-0app1 --destination-cidr-block 10.0.0.0/8 --transit-gateway-id tgw-0abc
```

Cálculo de subredes: una /24 da 256 direcciones, menos 5 reservadas, así que 251 utilizables. Una /20 da 4.096, así que 4.091 utilizables.

## Errores comunes

- **CIDR solapados.** Bloquean las conexiones de peering, VPN y Transit Gateway. Planifique de forma centralizada.
- **Esperar que el peering sea transitivo.** Usa Transit Gateway o un peering directo.
- **Olvidar las rutas en ambos lados.** Un peering o un adjunto por sí solo no hace nada sin rutas y reglas de grupos de seguridad.
- **Subredes demasiado pequeñas.** Los pods, los endpoints y las ENI de Lambda consumen direcciones.
- **Una única tabla de rutas plana para todo.** Usa tablas de rutas de transit gateway separadas para imponer la segmentación.
- **Ignorar los cargos por procesamiento de datos del Transit Gateway.** El tráfico intenso este-oeste puede ser más barato por peering.

## Enfoque del examen

- Construya un plan de CIDR que evite solapamientos y deje espacio para crecer.
- Elija el peering de VPC para pocas VPC, y Transit Gateway para redes numerosas, híbridas y segmentadas.
- Use PrivateLink para compartir un servicio sin conectividad completa de red.
- Determine las capas de subredes y la ubicación de los recursos según la latencia y el cumplimiento.
- Diseñe un enrutamiento que escale a medida que crece el número de VPC.

## Resumen

- Planifique los CIDR sin solapamientos de forma centralizada. AWS reserva cinco direcciones por subred.
- Las tablas de rutas deciden los caminos del tráfico. Gana el prefijo más largo.
- El peering es sencillo, uno a uno y no transitivo.
- Transit Gateway es el concentrador escalable y transitivo, con segmentación por tablas de rutas.
- PrivateLink expone solo un servicio, no la red.
- Las VPC compartidas y Cloud WAN simplifican las redes multicuenta y globales.
