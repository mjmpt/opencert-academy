---
id: saa-l-4.4
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-4.4]
lang: es
title: "Redes optimizadas en costes: puertas de enlace NAT, endpoints de VPC, transferencia de datos y CloudFront"
summary: "Trace las rutas de datos facturadas, elija los endpoints y el diseño de salida, y verifique el ahorro sin perder la disponibilidad que requiere el servicio."
origin: ai-draft
sources:
  - url: https://aws.amazon.com/vpc/pricing/
    title: "Amazon VPC pricing"
    checked: 2026-12-23
    expect: ["regional nat gateway pricing", "data processing"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "automatic mode"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["no additional charge", "dynamodb"]
  - url: https://aws.amazon.com/privatelink/pricing/
    title: "AWS PrivateLink pricing"
    checked: 2026-12-23
    expect: ["interface endpoint pricing", "data processing"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html
    title: "AWS CLI reference: describe-vpc-endpoints"
    checked: 2026-12-23
    expect: ["vpcendpointtype", "routetableids"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html
    title: "AWS CLI reference: ec2 describe-route-tables"
    checked: 2026-12-23
    expect: ["destinationprefixlistid", "natgatewayid", "state"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html
    title: "Gateway endpoints for Amazon S3"
    checked: 2026-12-23
    expect: ["route tables", "prefix list", "gateway endpoint"]
  - url: https://aws.amazon.com/cloudfront/pricing/
    title: "Amazon CloudFront pricing"
    checked: 2026-12-23
    expect: ["pay-as-you-go", "flat-rate"]
  - url: https://docs.aws.amazon.com/cost-management/latest/userguide/ce-what-is.html
    title: "Analyzing costs with AWS Cost Explorer"
    checked: 2026-12-23
    expect: ["cost explorer", "usage"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief El movimiento interno de datos aparece en la factura de red
Una empresa de publicación ejecuta trabajadores de renderizado en tres AZ. La mayoría lee las entradas de vídeo desde S3 en la misma Región y envía los resultados a un servicio de terceros. El informe de red muestra procesamiento NAT y transferencia entre AZ. El ticket del cambio pide eliminar tránsito innecesario, mantener la salida durante un fallo de AZ y verificar que los cambios reduzcan el uso realmente facturado.
:::

## Trace los bytes antes de cambiar la topología

Identifique el origen del tráfico, el destino y el siguiente salto. Los mismos bytes pueden generar cargos de procesamiento en un servicio de red y cargos de transferencia al cruzar un límite. Por ejemplo, una carga a S3 desde un trabajador privado que usa una puerta de enlace NAT puede incurrir en procesamiento NAT aunque la transferencia ordinaria en la misma Región no tenga cargo. Enrutar a través de AZ hacia una puerta de enlace NAT zonal puede sumar otro cargo. Etiquete los recursos y desglose Cost Explorer por servicio, Región, tipo de uso y periodo. Compare la facturación con las observaciones de tráfico y los bytes de las tareas de copia, ya que el aumento del tamaño de los archivos de entrada o una repetición por lotes puede parecer una regresión de topología.

| Tráfico | Opción que se debe evaluar | Aspecto de coste o disponibilidad |
|---|---|---|
| Trabajador EC2 hacia un endpoint de S3 o DynamoDB compatible en la Región | Endpoint de puerta de enlace de VPC | Enruta el tráfico de servicio elegible sin procesamiento NAT y sin cargo adicional por endpoint de puerta de enlace |
| Acceso privado a otro servicio de AWS compatible | Endpoint de interfaz de VPC | Revise las horas por AZ, los bytes procesados y la transferencia de datos |
| Salida IPv4 al servicio público de un socio | Puerta de enlace NAT adecuada o salida existente autorizada | Verifique horas NAT, procesamiento, transferencia y redundancia |
| Distribución de recursos públicos reutilizables | CloudFront con una política de caché adecuada | Compare solicitudes, transferencia, comportamiento de caché y plan aplicable |
| Tráfico masivo entre el sitio local y AWS | Direct Connect, VPN u otra opción adecuada | Compare costes de conexión, volúmenes de transferencia, capacidad redundante y plazo de entrega |

Una ruta a un endpoint de puerta de enlace de S3 se aplica a las tablas de rutas asociadas. La ruta de lista de prefijos administrada por AWS puede dirigir el tráfico del servicio compatible en la Región. Las solicitudes a otros destinos pueden seguir usando su ruta actual. Compruebe la política de permisos del endpoint y los permisos del bucket para la acción que necesita el trabajador de renderizado. Un endpoint de puerta de enlace sirve para los orígenes de VPC compatibles. Evalúe otro tipo de endpoint si se requiere acceso desde una red local o una conexión donde los endpoints de puerta de enlace no admitan esa ruta.

Los endpoints de interfaz pueden evitar el paso por NAT para API compatibles y satisfacer un requisito de acceso privado, con independencia del coste. La [guía de precios de AWS PrivateLink](https://aws.amazon.com/privatelink/pricing/) describe las horas del endpoint por AZ y el procesamiento de datos. Desplegar endpoints separados para muchos servicios en varias VPC puede costar más de lo previsto. Compare el número de endpoints, su ubicación por AZ, los bytes procesados y los cargos adicionales de transferencia con la referencia. Incluya la accesibilidad de dependencias y el comportamiento de políticas; no elija un endpoint únicamente por su cargo nominal por datos.

## Inspeccione el endpoint que utilizan realmente los trabajadores de renderizado

El [ejemplo de AWS CLI de endpoints](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-vpc-endpoints.html#examples) utiliza `describe-vpc-endpoints` para consultar los endpoints de una VPC. La [referencia de CLI de tablas de rutas](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-route-tables.html) documenta `describe-route-tables` y los campos de destino de ruta, objetivo, estado y asociación. La [guía de endpoints de puerta de enlace de S3](https://docs.aws.amazon.com/vpc/latest/privatelink/vpc-endpoints-s3.html) explica que las tablas de rutas asociadas reciben una ruta de lista de prefijos del servicio cuyo destino es el endpoint de puerta de enlace. Este ejercicio de terminal de solo lectura adapta esos comandos documentados al endpoint existente del entorno aislado y a dos trabajadores de renderizado simulados. Los ID, las asociaciones y la salida son ilustrativos, no recursos activos.

El primer hito confirma `VpcEndpointType`, el estado y `RouteTableIds`. El segundo inspecciona las tablas de rutas asociadas realmente a la subred de cada trabajador. La proyección de rutas conserva `DestinationPrefixListId` y `DestinationCidrBlock`, además de `GatewayId`, `NatGatewayId` y `State`. Esta distinción muestra la ruta del servicio S3 y la ruta predeterminada de salida en una misma tabla.

```oca-lab
{
  "id": "saa-l-4-4-s3-route-path-audit",
  "type": "terminal",
  "title": "Trace la ruta de un trabajador de renderizado a S3",
  "prompt": "Inspeccione el endpoint de puerta de enlace de S3 y las rutas reales de las dos subredes de renderizado. Determine por qué un trabajador sigue enviando tráfico a través de NAT. Todos los comandos son de solo lectura; los recursos y la salida son simulados.",
  "promptText": "aws-readonly$",
  "hostTitle": "AWS CLI v2 | Auditoría de rutas de VPC",
  "envBadge": "Simulación de solo lectura | eu-west-1",
  "welcome": "AWS CLI simulada. Los identificadores y las respuestas son datos de entrenamiento, no recursos activos. Los comandos indicados son de solo lectura.",
  "helpText": "Use Pista para ver el comando exacto del hito actual. Este laboratorio simula únicamente describe-vpc-endpoints y describe-route-tables.",
  "trademark": "Amazon VPC, Amazon S3 y AWS son marcas comerciales de Amazon.com, Inc. o sus filiales. OpenCert Academy no está afiliada a AWS.",
  "commands": {
    "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json": "{\n  \"Endpoint\": \"vpce-0123456789abcdef0\",\n  \"Service\": \"com.amazonaws.eu-west-1.s3\",\n  \"Type\": \"Gateway\",\n  \"State\": \"available\",\n  \"RouteTables\": [\n    \"rtb-0123456789abcdef0\",\n    \"rtb-0fedcba9876543210\"\n  ]\n}",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  },\n  {\n    \"RouteTable\": \"rtb-0abc1234def567890\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0bbb2222ccc333ddd\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]",
    "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json": "[\n  {\n    \"RouteTable\": \"rtb-0123456789abcdef0\",\n    \"VPC\": \"vpc-0123456789abcdef0\",\n    \"Associations\": [\n      {\n        \"Subnet\": \"subnet-0aaa1111bbb222ccc\",\n        \"Main\": false\n      }\n    ],\n    \"Routes\": [\n      {\n        \"CIDR\": \"10.80.0.0/16\",\n        \"PrefixList\": null,\n        \"Gateway\": \"local\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": null,\n        \"PrefixList\": \"pl-63a5400a\",\n        \"Gateway\": \"vpce-0123456789abcdef0\",\n        \"NAT\": null,\n        \"State\": \"active\"\n      },\n      {\n        \"CIDR\": \"0.0.0.0/0\",\n        \"PrefixList\": null,\n        \"Gateway\": null,\n        \"NAT\": \"nat-0123456789abcdef0\",\n        \"State\": \"active\"\n      }\n    ]\n  }\n]"
  },
  "tasks": [
    {
      "id": "inspect-s3-gateway-endpoint",
      "prompt": "Hito 1: confirme el tipo y el estado del endpoint de S3 y anote sus RouteTables asociadas. ¿Esto demuestra que ambas subredes usan el endpoint?",
      "hint": "aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints[0].{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds}' --output json",
      "accept": [
        "^aws ec2 describe-vpc-endpoints --region eu-west-1 --vpc-endpoint-ids vpce-0123456789abcdef0 --query 'VpcEndpoints\\[0\\]\\.\\{Endpoint:VpcEndpointId,Service:ServiceName,Type:VpcEndpointType,State:State,RouteTables:RouteTableIds\\}' --output json$"
      ],
      "success": "El endpoint está disponible y es de tipo Gateway. RouteTables enumera las tablas asociadas al endpoint. Aún debe identificar qué tabla de rutas está asociada realmente a cada subred de trabajo.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables",
          "why": "Primero confirme el tipo del endpoint y sus RouteTables asociadas. Use describe-vpc-endpoints antes de inspeccionar cada subred."
        }
      ]
    },
    {
      "id": "trace-worker-route-tables",
      "prompt": "Hito 2: compare las tablas de rutas asociadas con render-a y render-b. Encuentre la ruta activa de lista de prefijos de S3 y explique por qué render-b sigue saliendo por NAT.",
      "hint": "aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables[].{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations[].{Subnet:SubnetId,Main:Main},Routes:Routes[].{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State}}' --output json",
      "accept": [
        "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 rtb-0abc1234def567890 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$"
      ],
      "success": "render-a está asociado a una tabla que contiene una ruta activa de lista de prefijos de S3 con GatewayId vpce-0123456789abcdef0. render-b está asociado a otra tabla de rutas: no tiene esa ruta y su destino 0.0.0.0/0 usa la puerta de enlace NAT. Siguiente paso posible: asociar la tabla de render-b con el endpoint mediante un cambio aprobado y repetir estas comprobaciones de solo lectura. No cambie recursos en este laboratorio.",
      "diagnostics": [
        {
          "match": "^aws ec2 describe-route-tables --region eu-west-1 --route-table-ids rtb-0123456789abcdef0 --query 'RouteTables\\[\\]\\.\\{RouteTable:RouteTableId,VPC:VpcId,Associations:Associations\\[\\]\\.\\{Subnet:SubnetId,Main:Main\\},Routes:Routes\\[\\]\\.\\{CIDR:DestinationCidrBlock,PrefixList:DestinationPrefixListId,Gateway:GatewayId,NAT:NatGatewayId,State:State\\}\\}' --output json$",
          "why": "Este resultado es válido, pero solo cubre la tabla de rutas de render-a. No dice nada sobre la subred de render-b. Incluya los dos ID de tabla y compare Associations.Subnet con el destino de cada Routes."
        },
        {
          "match": "^aws ec2 describe-vpc-endpoints",
          "why": "El endpoint indica qué tablas de rutas están asociadas a él, no qué tabla usa cada trabajador. Inspeccione ahora las tablas de rutas de ambas subredes."
        }
      ]
    }
  ]
}
```



En el resultado simulado, `render-a` está asociado a una tabla que contiene la ruta activa de lista de prefijos de S3 hacia `vpce-0123456789abcdef0`. `render-b` utiliza otra tabla explícita. Su única ruta no local es `0.0.0.0/0` hacia una puerta de enlace NAT, por lo que las solicitudes al endpoint público de S3 siguen esa ruta predeterminada. El estado `available` del endpoint no instala su ruta en todas las tablas de la VPC. La lista `RouteTables` del comando del endpoint debe incluir la tabla que usa un trabajador para que este utilice el endpoint de puerta de enlace.

La configuración simulada muestra asociaciones explícitas de subred. Si una subred no tiene una asociación explícita, usa implícitamente la tabla de rutas principal de la VPC; `describe-route-tables` no devuelve el ID de esa subred para la asociación implícita. Compruebe la asociación `Main` e inspeccione la tabla principal antes de concluir que falta una ruta. En un cambio real, la corrección candidata consiste en asociar la tabla del trabajador con el endpoint de puerta de enlace de S3, verificar la ruta de lista de prefijos insertada y probar una lectura de objeto autorizada. Este laboratorio no realiza cambios. La ruta del endpoint tiene prioridad para el tráfico S3 coincidente en la misma Región; si no está presente, la ruta predeterminada activa envía ese tráfico a NAT. Registre por separado el uso restante de NAT para los destinos que aún necesitan salida pública.

## Incluya el requisito de recuperación por AZ en el modelo de costes

Se puede colocar una puerta de enlace NAT zonal en cada AZ y configurar las rutas de las subredes privadas hacia la puerta de enlace local. Así se evita depender de otra AZ para la salida y se puede evitar la transferencia entre AZ hacia NAT. Una puerta de enlace NAT regional puede tener un único ID y ampliarse a las AZ donde haya cargas, en modo automático. AWS cobra la tarifa por hora en cada AZ donde esté configurada la puerta de enlace NAT regional, además del procesamiento de datos y las tarifas de transferencia aplicables. Un solo ID no significa que se cobre una sola hora para tres AZ compatibles.

Suponga que el estudio calcula que un endpoint de puerta de enlace de S3 puede redirigir 8.000 GB mensuales del procesamiento NAT actual. Modele por separado el procesamiento NAT evitado para esos bytes y el tráfico entre AZ o hacia Internet que quede. Si el servicio del socio todavía requiere NAT, las horas de puerta de enlace NAT siguen formando parte del diseño. Compare con un modelo que permita usar cada AZ de forma independiente y pruebe después un trabajador en cada AZ desde las rutas de S3 y del socio. Una estimación que concentra toda la salida en una sola puerta de enlace puede incumplir el objetivo de recuperación.

Una distribución de CloudFront puede reducir las solicitudes públicas de vista previa de vídeo que llegan al origen. Analice el volumen de solicitudes, los bytes servidos, los aciertos de caché, la carga del origen y el plan de precios de CloudFront elegido. Asigne responsables claros para la transferencia entre Regiones y el tráfico privado entre AZ. Antes de consolidar un flujo, determine si satisface una necesidad de resiliencia, latencia o movimiento de datos. Evalúe la nueva topología frente al plazo de entrega original y el nuevo informe de costes.

:::exam-lens Identifique el salto facturado y el límite de fallo requerido
Use endpoints de puerta de enlace para el tráfico elegible de S3 y DynamoDB desde la VPC. Compare los cargos de los endpoints de interfaz con las necesidades de NAT y conectividad privada. Una puerta de enlace NAT regional simplifica la configuración de rutas y contabiliza horas por AZ compatible. Verifique la ruta completa y su disponibilidad antes de afirmar que hay ahorro total.
:::

## Revise la factura después del cambio de rutas

Antes del despliegue, seleccione dos horas comparables del proceso de renderizado. Registre los trabajos completados, los bytes recuperados de S3, los bytes NAT y los enviados a API externas. Cambie la ruta de una subred de trabajadores y repita la misma carga. Valide que el rol aún pueda leer los recursos aprobados y escribir los resultados esperados. Completar más trabajos puede aumentar los cargos totales de transferencia aunque mejore el coste de red por trabajo.

Compruebe el acceso al endpoint privado desde una segunda AZ. Durante una prueba de fallo, ejecute las mismas comprobaciones de lectura y escritura con un trabajador en la subred alternativa. Si alguna falla, examine la asociación de la tabla de rutas y la política del endpoint antes de mover las cargas restantes. Después del cambio, revise los cargos por hora y el tráfico, y calcule el coste mensual esperado con la demanda observada. Si la factura aún muestra procesamiento NAT, identifique por separado los flujos a API externas o repositorios de paquetes que siguen la ruta predeterminada y contabilícelos.
