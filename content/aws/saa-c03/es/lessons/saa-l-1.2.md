---
id: saa-l-1.2
exam: saa-c03
exam_version: "exam guide revision 1.1 (2026-10-29)"
objective_ids: [saa-1.2]
lang: es
title: "Diseño seguro de VPC: subredes, grupos de seguridad, ACL de red, NAT y endpoints"
summary: "Diseñe una VPC de tres niveles y verifique las rutas de comunicación aprobadas por separado de las rutas de red que deben permanecer bloqueadas."
origin: ai-draft
sources:
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/route-table-options.html
    title: "Example VPC routing options"
    checked: 2026-12-23
    expect: ["internet gateway", "private subnet"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-security-groups.html
    title: "Control AWS resource traffic using security groups"
    checked: 2026-12-23
    expect: ["stateful", "security group"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/vpc-network-acls.html
    title: "Control subnet traffic with network ACLs"
    checked: 2026-12-23
    expect: ["stateless", "lowest numbered"]
  - url: https://docs.aws.amazon.com/vpc/latest/userguide/nat-gateways-regional.html
    title: "Regional NAT gateways for automatic multi-AZ expansion"
    checked: 2026-12-23
    expect: ["regional nat gateway", "availability zone"]
  - url: https://docs.aws.amazon.com/vpc/latest/privatelink/gateway-endpoints.html
    title: "Gateway endpoints"
    checked: 2026-12-23
    expect: ["gateway endpoint", "dynamodb"]
  - url: https://docs.aws.amazon.com/vpc/latest/reachability/what-is-reachability-analyzer.html
    title: "What is Reachability Analyzer?"
    checked: 2026-12-23
    expect: ["reachability analyzer", "configuration analysis tool"]
  - url: https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html
    title: "AWS CLI reference: describe-network-insights-analyses"
    checked: 2026-12-23
    expect: ["networkpathfound", "eni_sg_rules_mismatch"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Una aplicación de informes se traslada a subredes privadas
Un minorista sustituye un único servidor por un Application Load Balancer público, destinos de aplicación privados y un nivel aislado de PostgreSQL. El ticket de cambio permite que los clientes lleguen solo al balanceador de carga. Los destinos de aplicación deben llegar a la base de datos y a S3. Un operador debe demostrar que el flujo aprobado funciona y que el acceso directo a los recursos privados de aplicación y base de datos sigue restringido.
:::

## Defina las rutas de red esperadas antes de escribir reglas

Cree subredes separadas para el balanceador de carga, la aplicación y la base de datos en las AZ necesarias para el objetivo de disponibilidad. Una subred pública tiene una ruta hacia un internet gateway para el tráfico de internet. El acceso a internet también depende del direccionamiento y de las reglas de red. Coloque allí solo los recursos que requieran esa ruta pública. Los destinos de aplicación pueden usar direcciones IP privadas detrás del ALB. Una subred de base de datos puede usar una tabla de rutas aislada cuando necesita conectividad interna en la VPC y ninguna ruta general hacia internet.

| Origen | Destino | Qué permite el diseño |
|---|---|---|
| Clientes | Listener público del ALB | El punto de entrada HTTPS de la aplicación |
| ALB | Destinos de aplicación | El tráfico esperado de la aplicación y de comprobación de estado |
| Destinos de aplicación | Endpoint de PostgreSQL | El listener de base de datos desde el nivel de aplicación aprobado |
| Destinos de aplicación | S3 | Operaciones de objetos necesarias sobre el endpoint previsto y con un rol acotado |
| Operador de informes | Interfaz administrativa | Un método de acceso aprobado con permisos de corta duración y auditados |

Use security groups para describir el tráfico esperado entre niveles. Un security group de base de datos puede permitir el listener de PostgreSQL requerido desde el security group asignado a la aplicación. Así evita actualizar la regla de la base de datos cada vez que cambian las instancias en las subredes privadas. Compruebe el protocolo y el puerto del servicio en el ticket antes de añadir la regla. Revise también las reglas de salida en el origen. Cuando se permite tráfico, el seguimiento de conexiones del security group permite el tráfico de respuesta correspondiente. En una network ACL de subred, el tráfico de retorno sigue necesitando reglas en la dirección adecuada porque la ACL no guarda estado.

## Mantenga distintas las funciones de subred y de recurso

Una network ACL evalúa reglas ordenadas en el límite de la subred. Use números de regla más bajos para los casos que deben evaluarse antes y compruebe la primera regla coincidente en ambas direcciones. La respuesta a una conexión de cliente usa puertos distintos del puerto de escucha del servicio. Si usa ACL personalizadas, tenga en cuenta la ruta de respuesta esperada por los clientes. Un security group combina las reglas de permiso aplicables para el recurso y rastrea el tráfico coincidente. El diseño puede usar ambos, con una política de subred coherente y permisos de recurso precisos entre grupos.

Suponga que la aplicación puede abrir una conexión de base de datos desde una AZ pero no desde otra. Compare los security groups de origen, las ACL de subred y las asociaciones de rutas en ambas AZ. Compruebe quién posee el endpoint de base de datos y qué subred aloja el escritor actual. Si la denegación procede de una lista de permitidos documentada de la base de datos, actualice solo el grupo de aplicación o la política de subred previstos. Ampliar todas las reglas de entrada puede hacer que la solicitud funcione mientras expone servicios no relacionados. Conserve un registro claro de la ruta específica que requirió corrección.

## Elija una ruta privada de servicio o una salida controlada

Un gateway endpoint puede enrutar tráfico desde una VPC hacia servicios compatibles como S3 y DynamoDB sin requerir un NAT gateway para ese tráfico. Asócielo a las tablas de rutas de subred pertinentes y confirme que el proceso usa la Región y el endpoint de servicio aplicables. La carga de trabajo sigue necesitando permisos de IAM y de recurso. Use un interface endpoint cuando sea el método de acceso privado compatible para otro servicio. Confirme las interfaces de red del endpoint, el comportamiento DNS, los llamadores permitidos y cualquier política de endpoint aplicable. Una red conectada no prueba que exista permiso para leer un objeto.

Para conexiones IPv4 salientes hacia internet, evalúe un diseño de NAT gateway zonal o un Regional NAT gateway elegible. Asegúrese de que las AZ supervivientes conserven una ruta de salida aprobada durante un fallo. Una instancia privada puede entonces iniciar tráfico hacia un servicio externo aprobado sin requerir una dirección pública de entrada en la instancia. Para una carga de trabajo que requiera solo acceso IPv6 saliente, revise el enrutamiento del egress-only internet gateway para su subred IPv6 y sus reglas de red. Una base de datos sin dependencia de internet puede permanecer aislada. Dé a cada nivel de aplicación la salida específica que necesita y verifique los servicios dependientes en lugar de añadir automáticamente una ruta predeterminada amplia.

## Inspeccione un resultado aprobado de Reachability Analyzer

El [ejemplo de Reachability Analyzer de AWS CLI](https://docs.aws.amazon.com/cli/latest/reference/ec2/describe-network-insights-analyses.html#examples) distingue un análisis completado con éxito de una ruta alcanzable. Su resultado de ejemplo usa `ENI_SG_RULES_MISMATCH` cuando las reglas del security group seleccionado no permiten el puerto especificado. La siguiente adaptación de solo lectura consulta un análisis para una ruta de entorno aislado, como una interfaz de aplicación de prueba hacia una interfaz de base de datos de formación. Sustituya el ID de análisis ilustrativo. Use la Región donde se ejecutó el análisis.

```bash
aws ec2 describe-network-insights-analyses --region eu-west-1 \
  --network-insights-analysis-ids nia-02207aa13eb480c7a \
  --query 'NetworkInsightsAnalyses[0].{Status:Status,PathFound:NetworkPathFound,Explanations:Explanations[].ExplanationCode}' \
  --output json
```

Esta proyección ilustrativa muestra que el análisis terminó y que su ruta modelada quedó bloqueada. No muestra el estado del listener de la base de datos ni el resultado de una consulta SQL autenticada.

```json
{"Status":"succeeded","PathFound":false,"Explanations":["ENI_SG_RULES_MISMATCH"]}
```

Continúe inspeccionando el security group afectado y compárelo con el ticket. Reachability Analyzer modela la ruta configurada. Realice una verificación de aplicación independiente desde el destino de prueba aprobado tras el cambio de política. Una conexión exitosa necesita tanto una ruta de red como un servicio operativo y autorizado. Registre qué origen y destino se analizaron, el protocolo elegido y el resultado de una conexión normal de la aplicación. Use una segunda prueba negativa aprobada para confirmar que la subred pública no puede abrir una sesión directa de base de datos. Pruebe ambas mientras conserva el límite de fallo esperado.

:::exam-lens Distinga enrutamiento, filtrado de tráfico y acceso de aplicación
Las tablas de rutas eligen un siguiente salto. Los security groups y las network ACL controlan el tráfico en ámbitos distintos y gestionan el tráfico de retorno de forma diferente. Las rutas de endpoint y las políticas de IAM abordan decisiones separadas sobre cómo llegar a un servicio y qué puede hacer un principal al llegar.
:::

## Pruebe la ruta de retorno durante el ensayo

Registre un origen, destino, protocolo y puerto de destino para cada prueba positiva. Incluya la ruta de respuesta del cliente en la revisión de los controles de subred sin estado. Un flujo de ida sano con una respuesta descartada parece un servicio inaccesible desde el cliente. Un endpoint privado y una aplicación en ejecución pueden coexistir mientras un control de subred sigue impidiendo que la solicitud esperada tenga éxito.

Pruebe la conexión desde la instancia de aplicación seleccionada tras el análisis de configuración. Verifique que la negociación TLS tenga éxito con el nombre de host del servicio previsto y que la aplicación reciba la respuesta esperada ante una solicitud de formación permitida. Si la aplicación recibe un error de autorización, compruebe la identidad y las políticas de endpoint. Si recibe un tiempo de espera agotado, revise la resolución DNS y la ruta de red registrada para ese origen. Mantenga una prueba de la ruta bloqueada desde el borde hacia la base de datos en el registro de cambios.

Para el despliegue, cambie un nivel cada vez y conserve disponibles las reglas revisadas anteriores. Compruebe las solicitudes y el estado de los destinos del balanceador tras cada cambio. Una configuración que funciona en una AZ puede fallar cuando otra AZ con distinta asociación de subred gestiona la solicitud.
