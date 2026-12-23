---
id: saa-l-3.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-3.4]
lang: es
title: "Diseño de arquitectura de red: distribución VPC, direccionamiento IP, enrutamiento, peering y Transit Gateway"
summary: "Planifique el espacio de direcciones y siga el tráfico en ambos sentidos por una conexión de peering de VPC o Transit Gateway."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-cidr-blocks.html
    title: "VPC CIDR blocks"
    checked: 2026-12-23
    expect: ["cidr block", "overlap"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html
    title: "Subnet CIDR blocks"
    checked: 2026-12-23
    expect: ["first four ip addresses", "last ip address"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-tables-priority.html
    title: "How VPC route priority works"
    checked: 2026-12-23
    expect: ["longest prefix match", "static routes"]
  - url: https://docs.aws.amazon.com/vpc/latest/peering/vpc-peering-basics.html
    title: "How VPC peering connections work"
    checked: 2026-12-23
    expect: ["transitive peering", "limitations"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-transit-gateways.html
    title: "Transit gateways in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["route table", "route propagation"]
  - url: https://docs.aws.amazon.com/vpc/latest/tgw/tgw-vpc-attachments.html
    title: "Amazon VPC attachments in AWS Transit Gateway"
    checked: 2026-12-23
    expect: ["availability zone", "attachment"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["--filters", "destinationcidrblock"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---
:::brief Un servicio compartido funciona desde una VPC, pero falla desde otra
Un minorista añade VPC para una aplicación nueva y un entorno de pruebas. Ambos deben llegar a un servicio interno de facturación, pero los dos entornos deben permanecer aislados entre sí. Cuando la aplicación de pruebas se traslada a una subred nueva, DNS sigue resolviendo el endpoint de facturación, pero el cliente no completa la solicitud. El ticket de cambio pide un diseño de conectividad escalable y pruebas de que el tráfico de respuesta llega a la aplicación.
:::

## Reservar el espacio de direcciones antes de crear adjuntos

Elija bloques CIDR que no se solapen entre las VPC conectadas ni con las redes locales a las que vaya a enrutar el tráfico. Use Amazon VPC IP Address Manager o un plan centralizado y actualizado para registrar las asignaciones y el crecimiento. Cada subred pertenece a una sola AZ. Distribuya cada capa entre AZ distintas si debe sobrevivir a la interrupción de una AZ y reserve espacio para escalar, interfaces de balanceadores de carga, endpoints de VPC y despliegues que ejecuten temporalmente dos versiones. Documente las subredes privadas necesarias para cada capa y especifique la tabla de rutas prevista.

Una subred pública tiene una ruta a una puerta de enlace de Internet para el tráfico de Internet. Una instancia también necesita una dirección adecuada y controles de red apropiados para comunicarse con un par externo. Una subred privada puede llegar a destinos IPv4 externos permitidos mediante una puerta de enlace NAT si el diseño de rutas y salida lo requiere. Una subred de base de datos puede usar una tabla de rutas independiente, limitada a las redes necesarias. En la asignación IPv4 estándar de subredes de AWS, AWS reserva las cuatro primeras direcciones y la última de cada subred. Una subred IPv4 /26 contiene 64 direcciones, de las que se pueden asignar 59. La cantidad de direcciones de interfaz disponibles puede limitar un despliegue aunque haya cuota suficiente de instancias.

Para el minorista, elija `10.40.0.0/16` para la VPC de la aplicación y `10.60.0.0/16` para facturación. Reserve otro bloque para pruebas. Divida las subredes de la aplicación de modo que quede espacio para futuras capas. Documente quién administra cada rango y cuáles pueden anunciarse en el concentrador de rutas compartido. Un rango solapado puede no causar problemas mientras dos VPC estén aisladas. Al conectarlas, una ruta no puede identificar de forma fiable cuál es propietaria del rango de destino. Planifique una renumeración o acceso a nivel de servicio antes de depender de CIDR solapados en un adjunto al concentrador.

Este ejercicio adapta la regla de direcciones reservadas de la [guía de dimensionamiento de subredes de AWS](https://docs.aws.amazon.com/vpc/latest/userguide/subnet-sizing.html). La subred privada y el plan de lanzamiento son ilustrativos. No se crean recursos de AWS.

```oca-lab
{
  "id": "saa-l-3-4-vpc-addresses",
  "type": "subnet",
  "title": "Comprobar la capacidad de direcciones de una subred de AWS",
  "prompt": "El lanzamiento usa 10.40.10.0/26 como subred IPv4 estándar de AWS. Calcule cuántas direcciones se pueden asignar y cuál es el intervalo utilizable.",
  "trademark": "Amazon VPC and AWS are trademarks of Amazon.com, Inc. or its affiliates. OpenCert Academy is not affiliated with AWS.",
  "cidr": "10.40.10.0/26",
  "questions": [
    {"field":"usable","label":"Direcciones IPv4 asignables","answer":"59","explain":"La /26 contiene 64 direcciones. AWS reserva las cuatro primeras y la última, por lo que quedan 59 asignables."},
    {"field":"first","label":"Primera dirección IPv4 asignable","answer":"10.40.10.4","explain":"Las direcciones terminadas en .0, .1, .2 y .3 están reservadas en esta subred."},
    {"field":"last","label":"Última dirección IPv4 asignable","answer":"10.40.10.62","explain":"La subred termina en 10.40.10.63. AWS reserva esa última dirección, así que .62 es la última asignable."}
  ]
}
```

Si la subred de una AZ tiene 44 interfaces que usan direcciones, las 15 direcciones libres deben cubrir tanto la nueva flota como cualquier creación simultánea de interfaces. Un cambio que añade 18 interfaces antes de eliminar las antiguas necesita tres direcciones más de las disponibles. Ajuste la ubicación o el orden gradual del despliegue antes de la ventana de cambio. Incluya en el informe la disponibilidad real de la subred y la secuencia del despliegue.

## Elegir un modelo de conexión adecuado a la topología

| Necesidad | Diseño | Qué verificar |
|---|---|---|
| Dos VPC necesitan tráfico privado directo | VPC peering | Peering aceptado y entradas recíprocas en las tablas de rutas |
| Muchas VPC necesitan un concentrador regional de rutas | AWS Transit Gateway | Rutas de subred al concentrador y tablas y adjuntos correctos en el concentrador |
| Los equipos de aplicaciones necesitan un servicio compartido y redes separadas | Considere AWS PrivateLink | Configuración del endpoint y del servicio sin enrutar todos los rangos CIDR de las VPC de aplicaciones entre sí |
| Una VPC debe llegar a dos pares | Dos conexiones de peering distintas o un diseño de tránsito | Qué rutas existen realmente, especialmente si una VPC intermediaria transportaría tráfico |

VPC peering es una conexión uno a uno. Si la VPC de aplicaciones tiene peering con la VPC de facturación y esta tiene peering con la VPC de pruebas, no se crea una ruta desde aplicaciones hasta pruebas a través de facturación. Con un concentrador, un adjunto se asocia a una tabla de rutas de Transit Gateway. La tabla asociada determina el reenvío del tráfico que llega por ese adjunto. La propagación controla a qué tablas de Transit Gateway se anuncian las rutas de ese adjunto. Estos controles pueden ser distintos. Use tablas separadas cuando producción y pruebas compartan algunos servicios, pero no deban tener rutas generales entre sí.

Para un adjunto de VPC, seleccione subredes de adjunto en las AZ que necesiten conectividad con Transit Gateway. Compruebe las rutas de las subredes de origen, la tabla de rutas de Transit Gateway asociada al adjunto de origen y las rutas de respuesta necesarias en las subredes de la VPC receptora. Una ruta de destino coincidente en la subred de origen es solo un paso. Si el tráfico de vuelta usa otra tabla de rutas de Transit Gateway, esa tabla debe contener el destino inverso. Pruebe desde cada subred prevista, ya que la ruta de la tabla principal de una VPC puede no coincidir con la tabla asociada a una subred específica.

## Inspeccionar las rutas de la subred sin modificarlas

El [ejemplo de tabla de rutas de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html#examples) usa `describe-route-tables` para consultar metadatos de rutas. Esta adaptación de solo lectura selecciona una tabla existente del entorno de pruebas y muestra rutas y asociaciones de subredes. Sustituya el ID ilustrativo de la tabla y la Región.

```bash
aws ec2 describe-route-tables --region eu-west-1 \
  --route-table-ids rtb-0123456789abcdef0 \
  --query 'RouteTables[0].{VPC:VpcId,Subnets:Associations[].SubnetId,IPv4:Routes[?DestinationCidrBlock!=null].{Destination:DestinationCidrBlock,TransitGateway:TransitGatewayId,State:State}}' \
  --output json
```

Para la simulación, suponga que la tabla de la subred de aplicaciones incluye una ruta a `10.60.0.0/16` mediante Transit Gateway y otra ruta `0.0.0.0/0` para la salida general. Un paquete destinado a `10.60.20.15` coincide con la ruta específica /16. AWS suele elegir la coincidencia del prefijo más largo. Una ruta más específica a `10.60.20.0/24` tendría prioridad y podría redirigir el tráfico del servicio. Revise el estado y el destino de la ruta. Si una subred no tiene asociación explícita, compruebe también la tabla principal de la VPC. Una tabla asociada a otra subred puede parecer correcta mientras el endpoint de pruebas usa una tabla distinta.

Si la subred de origen puede enrutar a facturación, pero la subred de facturación no tiene una ruta de vuelta a `10.40.0.0/16`, una lista de rutas en un solo sentido puede parecer correcta aunque la conexión agote el tiempo de espera. Inspeccione la tabla de la VPC de facturación y la tabla de Transit Gateway asociada a su adjunto. Dibuje la ruta en ambas direcciones e identifique la asociación que se usa al entrar en el concentrador. Compruebe las reglas de seguridad solo después de confirmar el recorrido real del cliente. Mantenga una lista separada de comprobaciones de acceso al servicio si el nombre resuelve varias direcciones.

Inicie la prueba de aceptación desde un cliente en cada subred de aplicaciones prevista. Resuelva el nombre del servicio, compare el destino con la ruta y verifique una solicitud de facturación esperada. Si solo falla la subred de pruebas, compare su asociación de rutas efectiva y la ruta de respuesta con las de la subred de aplicaciones que sí funciona. Después, revise las reglas del grupo de seguridad y las ACL de red de la subred para el tráfico previsto. Registre la subred de origen, la dirección de destino, la interfaz o el adjunto y la respuesta correcta de la aplicación. Antes de cerrar el cambio, compruebe que solo estén disponibles las comunicaciones aprobadas.

:::exam-lens Seguir la selección de rutas en ambas direcciones
El plan de direcciones determina qué redes pueden conectarse. El peering conecta un par de VPC, mientras que Transit Gateway puede proporcionar un concentrador de rutas segmentado. Siga la asociación de la subred de origen en cada búsqueda de destino y después de vuelta al cliente. Compruebe la capacidad de la subred por separado de la accesibilidad de una ruta de red.
:::
