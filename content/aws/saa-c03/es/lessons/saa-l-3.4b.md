---
id: saa-l-3.4b
exam: saa-c03
lang: es
title: "Red de borde e híbrida: CloudFront, Global Accelerator, elección del balanceador de carga, VPN y Direct Connect"
summary: "Elija servicios de borde, balanceadores de carga y conectividad híbrida para reducir la latencia y escalar el acceso a la red."
---

## Escenario

Un estudio de videojuegos multijugador aloja servidores en Fráncfort y en Virginia. Los jugadores de Asia ven 250 ms de latencia y pérdidas de paquetes esporádicas por internet público. El sitio web de marketing del estudio mezcla contenido estático y dinámico, y se sirve desde una única Región. La oficina del estudio también necesita una conexión privada, estable y rápida con sus VPC de AWS para los artefactos de compilación, de varios terabytes al día. Debe elegir las opciones adecuadas de borde, balanceo de carga y conectividad híbrida.

## Lo que necesita saber
### Amazon CloudFront

CloudFront es una red de distribución de contenido con cientos de ubicaciones de borde. Almacena en caché contenido HTTP y HTTPS, y también acelera las solicitudes dinámicas terminando la conexión del visitante cerca y usando la red de AWS hasta el origen. Úselo para sitios web, APIs, streaming de vídeo, descargas de software y contenido estático de S3. Funciones: políticas de caché y de solicitudes al origen, TTL, invalidaciones, URL y cookies firmadas, cifrado a nivel de campo, grupos de orígenes para la conmutación por error, compatibilidad con WebSocket, Lambda@Edge y CloudFront Functions, integración con WAF y Shield, y control de acceso de origen para S3. Es una buena respuesta para la latencia HTTP y para reducir la carga sobre los orígenes.

### AWS Global Accelerator

Global Accelerator proporciona dos direcciones IP **anycast** estáticas que dan entrada a su aplicación. El tráfico entra en la red global de AWS en la ubicación de borde más cercana y viaja por la red troncal hasta el endpoint sano: un ALB, un NLB, instancias EC2 o IP elásticas en una o varias Regiones. Admite TCP y UDP, así que encaja con juegos, VoIP e IoT. Las comprobaciones de estado y los **diales de tráfico** desplazan el tráfico entre Regiones en segundos, sin los retrasos de la caché de DNS. Mejora el rendimiento y la conmutación rápida para protocolos que no son HTTP, y para HTTP que necesita IP estáticas.

| Necesidad | CloudFront | Global Accelerator |
|---|---|---|
| Almacenar en caché contenido HTTP estático y dinámico | Sí | Sin caché |
| Protocolos | HTTP, HTTPS, WebSocket | TCP, UDP |
| IP anycast estáticas | No (nombres DNS) | Sí, dos |
| Conmutación regional rápida sin TTL de DNS | Grupos de orígenes | Sí, integrada |
| Uso habitual | Sitios web, medios, APIs | Juegos, VoIP, protocolos que no son HTTP, listas de IP permitidas fijas |

### Elegir el balanceador de carga

Para el backend del sitio de marketing, un ALB con enrutamiento por ruta es lo adecuado. Para el tráfico UDP y TCP de los servidores de juego con IP estáticas, use un NLB, opcionalmente detrás de Global Accelerator. Gateway Load Balancer encaja con dispositivos de inspección. Coloque los balanceadores en subredes públicas si son de cara a internet, y en subredes privadas si son internos. Active varias AZ, el balanceo entre zonas cuando proceda y la terminación TLS con certificados de ACM. Use grupos de destino ponderados para los despliegues azul/verde y canary.

### Site-to-Site VPN

AWS Site-to-Site VPN crea túneles IPsec sobre internet entre su red y una puerta de enlace privada virtual o un transit gateway. Cada conexión tiene dos túneles en AZ distintas para la redundancia. Es rápida de configurar y de bajo coste. El rendimiento está limitado por túnel (un túnel estándar hasta unos 1,25 Gbps), y la calidad depende de internet. Con un transit gateway, el **enrutamiento multitrayecto de igual coste (ECMP)** puede agregar varios túneles para más ancho de banda. El enrutamiento usa BGP (dinámico) o rutas estáticas. **VPN acelerada** envía el túnel a través de las ubicaciones de borde de Global Accelerator para un mejor rendimiento. **AWS Client VPN** es una VPN gestionada para usuarios individuales. En conexiones mediante Transit Gateway o AWS Cloud WAN, un túnel Large Bandwidth Tunnel compatible admite hasta 5 Gbps. Compruebe el rendimiento real del enlace.

### AWS Direct Connect

Direct Connect proporciona una conexión de red privada dedicada desde su centro (o desde una ubicación de un socio) hasta AWS, con latencia y ancho de banda constantes: conexiones dedicadas de 1, 10 o 100 Gbps (y más donde se ofrezcan), y conexiones alojadas de socios a velocidades menores. Use interfaces virtuales:

- **VIF privada**: hacia una VPC mediante una puerta de enlace privada virtual o una puerta de enlace de Direct Connect.
- **VIF de tránsito**: hacia transit gateways mediante una puerta de enlace de Direct Connect.
- **VIF pública**: hacia servicios públicos de AWS como S3, con IP públicas.

Una **puerta de enlace de Direct Connect** se conecta a VPC de varias Regiones. Direct Connect **no está cifrado por defecto**. Para cifrar, ejecute una VPN sobre él, o use MACsec en las conexiones dedicadas compatibles. Para la resiliencia, AWS recomienda conexiones redundantes en ubicaciones distintas, y una VPN como respaldo. El plazo para una conexión nueva puede ser de semanas.

| Opción | Tiempo de configuración | Ancho de banda | Constancia | Cifrado |
|---|---|---|---|---|
| Site-to-Site VPN | Minutos a horas | Hasta 1,25 Gbps por túnel estándar o 5 Gbps por Large Bandwidth Tunnel compatible | Variable (internet) | IPsec |
| Direct Connect | Semanas | De 1 a 100 Gbps por conexión | Constante | Opcional (MACsec o VPN) |
| VPN sobre Direct Connect | Semanas | Límites por túnel | Constante | IPsec |

### AWS PrivateLink y endpoints

PrivateLink da acceso privado a servicios de AWS, a sus propios servicios y a SaaS desde una VPC mediante endpoints de interfaz. El tráfico no sale a internet y no hay cambios en las tablas de rutas más allá del endpoint. Combina un NLB (o GWLB) como frontal del servicio en la VPC del proveedor.

## Cómo funciona en la práctica

Para el estudio de videojuegos:

1. Cree un Global Accelerator con dos listeners (UDP 7777 y TCP 443), grupos de endpoints en Fráncfort y Virginia que apunten a NLB, y un dial de tráfico del 100 por ciento en cada uno. Los jugadores usan las dos IP estáticas.
2. Ponga CloudFront delante del sitio de marketing, con un origen de S3 para los recursos estáticos y un origen de ALB para las páginas dinámicas. Añada una ACL web de WAF.
3. Para la oficina, pida una conexión dedicada de Direct Connect de 10 Gbps en una ubicación cercana, con una VIF de tránsito hacia una puerta de enlace de Direct Connect asociada al transit gateway.
4. Cree una VPN Site-to-Site hacia el mismo transit gateway como vía de respaldo con BGP, y use una preferencia local mayor en la ruta de Direct Connect.
5. Vigile `ConnectionState` y el estado de los túneles en CloudWatch.

```bash
aws globalaccelerator create-accelerator --name game-accel --ip-address-type IPV4 --enabled
aws ec2 create-vpn-connection --type ipsec.1 --customer-gateway-id cgw-0abc --transit-gateway-id tgw-0abc
```

Estimación de la transferencia: 5 TB al día son 40 x 10^12 bits, repartidos entre 86.400 segundos, unos 460 Mbps sostenidos. Un único enlace de Direct Connect de 1 Gbps basta de media, pero deja poco margen, así que usa 10 Gbps.

## Errores comunes

- **Usar CloudFront para el tráfico UDP de los juegos.** Gestiona HTTP y HTTPS. Use Global Accelerator y NLB.
- **Suponer que Direct Connect está cifrado.** Añade MACsec o una VPN si se exige.
- **Un único enlace de Direct Connect.** Construya redundancia en ubicaciones distintas, con una VPN de respaldo.
- **Confiar en la conmutación por DNS para cambios rápidos.** Los resolvers guardan en caché. Global Accelerator cambia sin esperar.
- **Usar una VPN para un rendimiento constante de varios gigabits.** Usa Direct Connect, o como mucho ECMP sobre varios túneles.
- **Olvidar la preferencia de rutas BGP.** Ambos caminos anuncian los mismos prefijos, así que el tráfico puede tomar el equivocado.

## Enfoque del examen

- Elija CloudFront o Global Accelerator según el protocolo, la necesidad de caché y las IP estáticas.
- Seleccione el balanceador de carga adecuado para el enrutamiento de capa 7, la capa 4 y las IP estáticas.
- Elija entre VPN, Direct Connect o ambas combinadas según la velocidad, el coste, el tiempo de configuración y el cifrado.
- Use PrivateLink para el acceso privado a servicios.
- Diseñe para escalar a medida que crecen los usuarios y el ancho de banda.

## Resumen

- CloudFront almacena en caché y acelera el contenido HTTP desde ubicaciones de borde.
- Global Accelerator ofrece IP anycast estáticas y conmutación rápida para TCP y UDP.
- ALB para la capa 7, NLB para la capa 4 y las IP estáticas, GWLB para dispositivos.
- Site-to-Site VPN es rápida y cifrada. Direct Connect es privado y constante, pero no está cifrado por defecto.
- Combine Direct Connect con una VPN como respaldo o para cifrar.
- PrivateLink expone servicios de forma privada sin conectividad de red completa.
