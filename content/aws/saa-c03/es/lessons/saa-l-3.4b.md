---
id: saa-l-3.4b
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: es
title: "Redes de borde e híbridas: CloudFront, Global Accelerator, balanceadores de carga, VPN y Direct Connect"
summary: "Elija rutas de red independientes para el borde y la conectividad híbrida, y verifique el tráfico, la disponibilidad y la conmutación de cada una."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/AmazonCloudFront/latest/DeveloperGuide/Introduction.html
    title: "What is Amazon CloudFront?"
    checked: 2026-12-23
    expect: ["edge location", "origin"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/what-is-global-accelerator.html
    title: "What is AWS Global Accelerator?"
    checked: 2026-12-23
    expect: ["static ip", "anycast"]
  - url: https://docs.aws.amazon.com/global-accelerator/latest/dg/about-endpoint-groups-traffic-dial.html
    title: "Use traffic dials to adjust traffic flow to Regions"
    checked: 2026-12-23
    expect: ["traffic dial", "new connections"]
  - url: https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html
    title: "Tunnel options for AWS Site-to-Site VPN"
    checked: 2026-12-23
    expect: ["1.25 gbps", "5 gbps", "transit gateway"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html
    title: "AWS Direct Connect Resiliency Toolkit"
    checked: 2026-12-23
    expect: ["maximum resiliency", "failover test"]
  - url: https://docs.aws.amazon.com/directconnect/latest/UserGuide/monitoring-cloudwatch.html
    title: "Monitor AWS Direct Connect with CloudWatch"
    checked: 2026-12-23
    expect: ["connectionstate", "connectionbpsingress"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html
    title: "AWS CLI reference: directconnect describe-connections"
    checked: 2026-12-23
    expect: ["connectionstate", "bandwidth"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/concepts.html
    title: "AWS PrivateLink concepts"
    checked: 2026-12-23
    expect: ["endpoint network interfaces", "endpoint policies"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Tres rutas de tráfico tienen tres plazos distintos
Un proveedor de piezas publica su catálogo web en todo el mundo, ofrece una integración TCP a distribuidores y envía a AWS cinco terabytes decimales de registros de almacén al día. Los clientes esperan descargar imágenes con rapidez. Los distribuidores permiten direcciones de entrada fijas y quieren reconectar si falla una Región. El equipo del almacén necesita recibir los datos antes del procesamiento matutino incluso durante un incidente de conectividad.
:::

## Elegir el servicio de borde según el protocolo y el punto de entrada

| Necesidad | Opción | Verificación |
|---|---|---|
| Entregar objetos HTTP reutilizables cerca de los visitantes | Amazon CloudFront | Comportamiento de caché, solicitudes al origen y tiempo de respuesta del cliente |
| Presentar direcciones IP globales fijas a aplicaciones compatibles | AWS Global Accelerator | Direcciones de entrada, estado de los endpoints y conexión nueva correcta tras la conmutación |
| Enrutar solicitudes HTTP por nombre de host o ruta dentro de una Región | Application Load Balancer | Regla de escucha y estado de los destinos para cada ruta |
| Llevar un flujo TCP a un destino regional que exige una dirección fija | Network Load Balancer | Protocolo del listener, direcciones y conexión real de un cliente |
| Exponer un servicio privado a otra VPC | Endpoint AWS PrivateLink adecuado | Resolución DNS, política del endpoint si se admite y solicitudes de servicio autorizadas |

CloudFront almacena en caché las respuestas HTTP aptas cerca de los visitantes. Una imagen de producto con una versión en la URL puede tener una caché más larga. La respuesta del estado de un pedido autenticado necesita un comportamiento y una autorización adecuados. Mida por separado las visitas a caché y la carga del origen: la baja latencia de un objeto almacenado no indica cómo funciona una solicitud que no está en caché. Use un ALB detrás del borde si la aplicación necesita enrutar HTTP a varios grupos de destino.

Un acelerador estándar de Global Accelerator ofrece direcciones de entrada anycast estáticas. La red de AWS envía el tráfico correspondiente a un endpoint regional según su estado, la ubicación del cliente y la configuración del acelerador. Puede servir para que los distribuidores usen una dirección global fija con TCP. No almacena respuestas HTTP en caché. Pruebe ambas direcciones estáticas y una conexión nueva desde una red representativa de los distribuidores. Un cliente con una conexión TCP de larga duración quizá tenga que reconectar cuando un endpoint deje de estar disponible. Incluya ese comportamiento en la medición del tiempo.

Un selector de tráfico controla el porcentaje del tráfico que ya se habría dirigido a un grupo regional de endpoints. No es un porcentaje de todas las solicitudes que recibe el acelerador. Al modificarlo, el ajuste se aplica a conexiones nuevas; las existentes no se terminan para mover el tráfico. En un entorno de pruebas, compare el destino de una conexión nueva con el de otra que ya estaba establecida. Confirme que el estado del endpoint coincide con el recorrido de la aplicación. Cambiar el selector no corrige un endpoint que no implemente el protocolo requerido.

## Dimensionar el enlace híbrido según el rendimiento utilizable

Con cinco terabytes decimales al día, el tráfico medio de la carga útil es de unos 463 megabits por segundo si se distribuye durante 24 horas. Si solo se puede transferir en una ventana de seis horas, la media es de unos 1,85 gigabits por segundo antes de la sobrecarga. Esta segunda cifra es el mínimo pertinente para cumplir el plazo del almacén. Observe el disco de origen, la sobrecarga del protocolo y los reintentos. Otras aplicaciones pueden consumir parte del ancho de banda durante la misma ventana. Reserve capacidad para recuperar transferencias interrumpidas y pruebe el respaldo con el conjunto de datos real.

AWS Site-to-Site VPN puede ser la ruta primaria o de respaldo según los requisitos de latencia y capacidad. Cada conexión incluye dos túneles. Pruébelos por separado y verifique que los equipos o la conectividad sean independientes si la necesidad incluye sobrevivir a un fallo de un dispositivo local. La [guía de túneles VPN de AWS](https://docs.aws.amazon.com/vpn/latest/s2svpn/VPNTunnels.html) documenta hasta 1,25 Gbps para un túnel estándar y hasta 5 Gbps para un Large Bandwidth Tunnel elegible conectado a Transit Gateway o Cloud WAN. Los máximos publicados pueden diferir del rendimiento utilizable. La topología del adjunto, el ancho de banda disponible y la política de rutas determinan qué diseño de respaldo cumple la ventana de seis horas.

AWS Direct Connect puede proporcionar conectividad dedicada con capacidad elegida para la carga. Use el [Resiliency Toolkit](https://docs.aws.amazon.com/directconnect/latest/UserGuide/resiliency_toolkit.html) para comparar modelos de redundancia y ensayar la conmutación. Dos circuitos que comparten ubicación, equipo o recorrido del proveedor pueden fallar juntos. Inspeccione la ruta física, la interfaz virtual y el estado de enrutamiento. Después, pruebe la ruta redundante desde un cliente del almacén. Si Direct Connect sustituye a una VPN por Internet como ruta normal de datos, verifique por separado los requisitos de protección del tráfico de la organización frente a la capacidad física.

## Inspeccionar los metadatos de conexión durante la ventana de cambio

La [referencia AWS CLI describe-connections](https://docs.aws.amazon.com/cli/latest/reference/directconnect/describe-connections.html) documenta el estado, el ancho de banda del puerto y la ubicación que devuelve cada conexión. Esta variante de solo lectura selecciona una conexión del entorno de pruebas. Sustituya el ID ilustrativo y use la Región propietaria.

```bash
aws directconnect describe-connections --region eu-west-1 \
  --connection-id dxcon-01234567 \
  --query 'connections[].{Id:connectionId,State:connectionState,PortBandwidth:bandwidth,Location:location}' \
  --output json
```

Esta proyección simulada muestra el estado de conexión y un ancho de banda nominal del puerto. La ubicación es un código ilustrativo. El resultado no indica el ancho de banda utilizable para transferir datos del almacén ni el estado de una interfaz virtual.

```json
[
  {"Id":"dxcon-01234567","State":"available","PortBandwidth":"10Gbps","Location":"example-dx-site"}
]
```

Compare los dos circuitos antes de un ensayo de conmutación aprobado. En la ruta física, la métrica de CloudWatch `ConnectionState` vale uno cuando la conexión está activa y cero cuando está interrumpida. Revise el estado de la interfaz virtual y las rutas BGP que el router local anuncia y recibe para el destino de AWS. Después, transfiera un conjunto conocido de registros del almacén y mida los bytes, el tiempo transcurrido y la finalización verificada. Repita la transferencia por la ruta redundante o mida una muestra representativa para estimar el tiempo de recuperación. Registre la ruta elegida y el momento en que la aplicación vuelve a ser utilizable.

Suponga que la ruta de respaldo está disponible tras dos minutos, pero solo sostiene 700 megabits por segundo. Transferir toda la carga diaria a ese ritmo tardaría más de quince horas. Reconectar con rapidez podría cumplir un objetivo breve de disponibilidad de red, pero aun así incumplir el plazo matutino del almacén. Pruebe una alternativa que transfiera primero los registros críticos y envíe el resto cuando haya capacidad. Registre por separado el tiempo de finalización verificado de cada grupo en el plan de continuidad.

## Usar acceso privado a un servicio cuando no se necesita un enrutamiento más amplio

Si una carga de otra VPC solo necesita el servicio de validación de distribuidores, un endpoint de interfaz configurado con AWS PrivateLink puede dar acceso al servicio sin abrir conectividad completa entre VPC. Cree interfaces de red del endpoint en las subredes requeridas y verifique los nombres DNS que resuelve la aplicación en cada red. Compruebe quién puede utilizar el endpoint y cómo identifica el servicio a los llamadores autorizados. Distinga una respuesta correcta del endpoint privado de otra enrutada por una conexión más amplia, como un adjunto de Transit Gateway.

Las rutas de borde y almacén pueden fallar de forma independiente. Simule la indisponibilidad de un endpoint, compruebe que una conexión nueva de distribuidor llega a la Región de recuperación y compare el tiempo con el requisito del socio. En el ensayo híbrido, pruebe el transporte de respaldo con el volumen esperado. Cierre el ticket con el comportamiento observado de la aplicación y medidas separadas para enrutamiento, reconexión y transferencia.

:::exam-lens Relacionar el cuello de botella con la ruta
CloudFront almacena contenido HTTP en caché. Global Accelerator proporciona entradas estáticas y dirige conexiones nuevas a endpoints regionales. Site-to-Site VPN y Direct Connect conectan redes, mientras que PrivateLink da acceso a un servicio concreto. Verifique el rendimiento real y la diversidad de rutas antes de depender de un enlace de respaldo para cumplir un plazo.
:::
