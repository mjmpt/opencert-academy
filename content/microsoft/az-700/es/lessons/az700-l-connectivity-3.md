---
id: az700-l-connectivity-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-3
lang: es
title: Modelos de circuitos de ExpressRoute, dimensionamiento y resiliencia
summary: Asocie un requisito de conectividad privada con un modelo de ExpressRoute, un nivel de circuito y un diseño resiliente.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement ExpressRoute to meet requirements
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-introduction
  title: Azure ExpressRoute overview
  checked: '2026-12-12'
  expect:
  - extend your on-premises networks into the Microsoft cloud
  - Each ExpressRoute circuit consists of two connections
  - Microsoft recommends that you establish connection to two ExpressRoute circuits
- url: https://learn.microsoft.com/en-us/azure/expressroute/expressroute-circuit-peerings
  title: ExpressRoute circuits and routing domains
  checked: '2026-12-12'
  expect:
  - ExpressRoute circuits connect your on-premises infrastructure to Microsoft
  - Each circuit has a fixed bandwidth
  - New ExpressRoute circuits can include two independent peerings
- url: https://learn.microsoft.com/en-us/cli/azure/network/express-route?view=azure-cli-latest
  title: Azure CLI ExpressRoute reference
  checked: '2026-12-12'
  expect:
  - List all ExpressRoute circuits for the current subscription
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Un hospital regional está migrando sus sistemas de programación de citas de pacientes a Azure. El equipo de redes necesita conectividad privada predecible desde dos centros de datos, acceso a Azure en otra región geopolítica para la recuperación y un diseño capaz de resistir una interrupción del proveedor o de la ubicación de emparejamiento. El equipo de adquisiciones ha recibido cotizaciones para ExpressRoute Local, Standard, Premium y ExpressRoute Direct, pero esos nombres describen decisiones diferentes.
:::

## Lo que necesita saber

### Los modelos de conectividad describen la conexión del proveedor

Un circuito de ExpressRoute es una conexión lógica de capa 3 entre una red del cliente y Microsoft a través de un proveedor de conectividad o de un modelo directo admitido. El circuito no es un cable físico que Azure instala en el centro de datos. Seleccione un modelo de conectividad según dónde se conecta el borde del cliente con la red de Microsoft y qué parte suministra la conexión cruzada.

Entre los arreglos habituales con proveedores se incluyen una VPN IP de cualquier punto a cualquier punto, Ethernet punto a punto y una conexión cruzada virtual mediante un intercambio en una instalación de coubicación. En cada caso, el proveedor debe admitir la ubicación de ExpressRoute y el ancho de banda del circuito solicitados. El proveedor aprovisiona su parte, mientras Azure expone el recurso de circuito y su clave de servicio. Una clave de servicio identifica el circuito para el aprovisionamiento. No es una contraseña y no debe tratarse como una credencial de seguridad.

ExpressRoute Direct es un modelo de conexión diferente. El cliente se conecta a Microsoft en una ubicación de emparejamiento admitida mediante puertos dedicados. Direct puede admitir mayor capacidad agregada y ofrece al cliente más control sobre la creación de circuitos en el puerto. También transfiere más responsabilidad operativa al cliente, incluida la conectividad física, la utilización de puertos y la planificación de redundancia. Un puerto Direct no sustituye la comprobación de la disponibilidad regional ni de las opciones exactas de ancho de banda en la documentación vigente.

### Separe el nivel del circuito de su ancho de banda

El ancho de banda del circuito es la capacidad configurada que comparten los emparejamientos habilitados en ese circuito. No significa que cada emparejamiento reciba esa capacidad completa de manera independiente. El rendimiento de las aplicaciones puede ser menor debido a la sobrecarga del protocolo, la capacidad de la puerta de enlace, las limitaciones locales, la limitación del proveedor o la carga de un circuito compartido.

El nivel de SKU controla el alcance geográfico y las capacidades relacionadas. Local está diseñado para conectarse a una región de Azure asociada con la ubicación de ExpressRoute cercana. Standard proporciona conectividad dentro de la región geopolítica asociada con la ubicación de emparejamiento. Premium amplía el alcance a través de límites geopolíticos y admite un límite de rutas mayor. Estas opciones no crean un circuito físico adicional. Si el diseño necesita alcance entre regiones, seleccione el nivel adecuado y verifique la región de destino y la compatibilidad del servicio antes de implementarlo.

ExpressRoute Direct no es simplemente un nivel superior. Direct describe el modelo de conexión física. Local, Standard y Premium describen el alcance del circuito. No seleccione Direct solo porque una carga de trabajo necesite conectividad entre geografías, y no suponga que Premium proporciona diversidad física.

### Distinga la redundancia integrada de la resiliencia del sitio

Un circuito de ExpressRoute tiene conexiones redundantes con los enrutadores de borde de Microsoft en su ubicación de emparejamiento. Esto protege contra el fallo de un único dispositivo de borde de Microsoft. No protege contra una interrupción del proveedor, la pérdida del enrutador del cliente, un problema en el edificio ni la pérdida de la ubicación de emparejamiento. Por lo tanto, un solo circuito no equivale a un diseño de recuperación ante desastres de extremo a extremo.

Para cargas de trabajo con requisitos de alta disponibilidad, evalúe un segundo circuito en otra ubicación de ExpressRoute, una ruta de otro proveedor, equipos de borde del cliente diversos y rutas independientes de alimentación o de edificios. Microsoft recomienda dos circuitos en dos ubicaciones de emparejamiento para lograr la máxima resiliencia. Una ruta VPN independiente también puede proporcionar una ruta de respaldo, pero su capacidad y comportamiento de enrutamiento deben incluirse en el plan de recuperación. Un circuito redundante que comparte el mismo conducto o punto de agregación del proveedor puede no ofrecer la independencia física prevista.

### Global Reach, FastPath y Direct resuelven problemas diferentes

Global Reach conecta las instalaciones del cliente a través de circuitos de ExpressRoute para que el tráfico pueda pasar entre sitios locales mediante la red de Microsoft. Esto no significa que todas las redes virtuales de Azure queden conectadas automáticamente ni aumenta por sí mismo el ancho de banda del circuito.

FastPath es una opción para ciertas conexiones de puerta de enlace de ExpressRoute. Permite que el tráfico apto llegue a los recursos de la red virtual sin atravesar la ruta de datos de la puerta de enlace de la red virtual. Compruebe los SKU de puerta de enlace admitidos, la configuración del circuito y los límites de la característica antes de depender de ella. No elimina la necesidad de una conexión de puerta de enlace ni hace que todas las rutas sean aptas.

ExpressRoute Direct proporciona al cliente puertos dedicados hacia Microsoft. No es la característica que conecta dos redes locales; ese caso de uso corresponde a Global Reach. Premium es el nivel que se debe evaluar para el alcance entre geografías, mientras que los circuitos redundantes en ubicaciones separadas abordan la resiliencia ante la pérdida de una ubicación.

| Requisito | Opción de diseño que se debe evaluar | Lo que no garantiza |
| --- | --- | --- |
| Región de Azure cercana y modelo de transferencia de datos local | Nivel de circuito Local en una ubicación admitida | Resiliencia ante la pérdida de una ubicación |
| Alcance entre regiones de una misma zona geopolítica | Nivel Standard | Alcance a través de límites geopolíticos |
| Alcance a través de límites geopolíticos | Nivel Premium y necesidades de límite de rutas | Diversidad adicional de rutas físicas |
| Conectar dos sitios del cliente mediante Microsoft | Global Reach en circuitos aptos | Conectividad con Azure VNet por sí sola |
| Omitir la ruta de datos de una puerta de enlace apta | Compatibilidad y requisitos previos de FastPath | Conectividad universal sin puerta de enlace |
| Conexión mediante puerto dedicado de alta capacidad | ExpressRoute Direct | Recuperación ante desastres automática |
| Resistir la pérdida de una ubicación de emparejamiento | Circuitos independientes en ubicaciones diferentes | Independencia si las rutas del proveedor convergen |

### Planifique el enrutamiento y el alcance del servicio

ExpressRoute usa Border Gateway Protocol para intercambiar rutas dinámicamente. La ruta de emparejamiento privado se usa para los espacios de direcciones de Azure virtual network. Microsoft peering es para servicios públicos de Microsoft admitidos y requiere su propia planificación de enrutamiento y direcciones. Elija únicamente los emparejamientos que correspondan al requisito. Habilitar Microsoft peering no hace que una ruta privada de VNet esté disponible mediante ese emparejamiento.

El proveedor, el nivel del circuito y la ubicación de emparejamiento limitan adónde puede llegar el tráfico. La arquitectura debe enumerar los prefijos de origen, los prefijos de destino, los anuncios de rutas y las rutas de conmutación por error previstas. Confirme que los espacios de direcciones no se superpongan con las redes conectadas. BGP no puede hacer seguros los prefijos superpuestos ambiguos. Para un diseño de recuperación, documente qué ruta se retira cuando falla un circuito y qué ruta alternativa debe asumir el tráfico.

## Cómo funciona en la práctica

El hospital tiene un centro de datos principal cerca de una ubicación de ExpressRoute admitida y un centro de datos de recuperación en otra área metropolitana. Las cargas de trabajo de Azure se ejecutan en dos regiones. La revisión comienza con los requisitos, no con una suposición sobre el SKU.

1. Enumere las regiones de Azure y los servicios de Microsoft a los que debe acceder cada sitio. Indique si el tráfico debe cruzar un límite geopolítico.
2. Pregunte a los proveedores qué ubicaciones de emparejamiento y rutas físicas pueden ofrecer desde cada sitio. Solicite pruebas de diversidad de rutas, no solo dos sesiones de BGP.
3. Estime el tráfico máximo en ambas direcciones. Incluya los picos de replicación, las copias de seguridad, la carga de conmutación por error y el crecimiento. Compare esa estimación con la capacidad del circuito y el rendimiento de la puerta de enlace.
4. Seleccione Local, Standard o Premium según el requisito de alcance geográfico. Evalúe Direct solo si la conexión y el modelo operativo requieren puertos dedicados.
5. Coloque dos circuitos en ubicaciones de emparejamiento separadas para la ruta de alta criticidad. Siempre que sea posible, utilice rutas diversas del proveedor y del borde del cliente.
6. Defina el emparejamiento privado, los anuncios de BGP, la autenticación y los filtros de rutas con ambos equipos de redes. Confirme que cada lado anuncia únicamente los prefijos previstos.
7. Pruebe el retiro de una ruta de circuito durante una ventana de cambio planificada. Registre la convergencia, el impacto en las aplicaciones y la ruta que transporta el tráfico tras la conmutación por error.

Un registro de diseño conciso podría ser así:

```text
Principal: circuito ER en la ubicación A, Premium, emparejamiento privado
Recuperación: circuito ER en la ubicación B, Premium, emparejamiento privado
Rutas del proveedor: diversidad física confirmada por el proveedor
Regiones de Azure: West Europe y East US
Prefijos locales: 10.40.0.0/16, 10.52.0.0/16
Prueba de conmutación por error: retira la sesión BGP principal del cliente y observa la ruta de recuperación
```

La lista de prefijos es ilustrativa. Sustitúyala por prefijos no superpuestos aprobados por el plan de direcciones IP de la empresa. El diseño no está completo hasta que los responsables acuerden los anuncios de rutas, la capacidad del circuito, la opción de puerta de enlace, las responsabilidades del proveedor y los criterios de aceptación de la conmutación por error.

### Inspeccione el inventario de circuitos con Azure CLI

Use la operación de lista de solo lectura de la CLI para comparar los circuitos planificados con el inventario de la suscripción. El comando no crea ni modifica recursos.

```bash
az network express-route list --resource-group rg-network --output table
```

Sustituya el grupo de recursos por el del entorno aprobado. Compare los nombres de los circuitos, las ubicaciones, los niveles y los estados del proveedor con el registro de diseño. Esta comprobación es un dato para la revisión, no una prueba de que las rutas del proveedor sean físicamente diversas.

:::predict El hospital necesita conectividad privada desde dos centros de datos, acceso a Azure en otra región geopolítica y resiliencia ante una interrupción del proveedor o del punto de interconexión. ¿Qué decisiones de ExpressRoute se deben tratar por separado?
Seleccione el nivel del circuito y el ancho de banda según el alcance del servicio y la capacidad; evalúe ExpressRoute Direct solo si encaja su modelo de puertos dedicados, y diseñe resiliencia separada de circuitos y ubicaciones para los fallos indicados. Confirme los requisitos de conectividad entre regiones y pruebe el enrutamiento; la redundancia de un solo circuito no protege frente a todos los fallos del sitio del proveedor.
:::

:::warning Errores comunes
- Tratar las dos conexiones con el borde de Microsoft de un circuito como protección frente a una interrupción del proveedor o del sitio. Use ubicaciones separadas y rutas diversas cuando el requisito incluya protección contra esos fallos.
- Confundir Premium con ExpressRoute Direct. Premium es un nivel de alcance; Direct es un modelo de conectividad física.
- Suponer que el ancho de banda del circuito está disponible de manera independiente para cada emparejamiento. Es compartido y el rendimiento de extremo a extremo tiene otras limitaciones.
- Seleccionar un nivel basándose únicamente en el nombre de una región. Compruebe la ubicación de emparejamiento, las regiones de Azure asociadas y los límites geográficos en la documentación vigente.
- Habilitar Global Reach cuando el requisito real sea el acceso a VNet. Global Reach conecta sitios del cliente; el acceso a VNet usa el emparejamiento del circuito y una conexión de puerta de enlace.
- Considerar resiliente un circuito porque tiene sesiones redundantes de BGP. Valide que las rutas del proveedor, del borde del cliente y del sitio sean independientes.
:::

:::exam-lens Enfoque del examen
- Elegir entre los modelos de conectividad de proveedores y ExpressRoute Direct según el requisito de conexión.
- Distinguir el alcance de Local, Standard y Premium.
- Asociar Global Reach y FastPath con sus casos de uso previstos.
- Diseñar resiliencia mediante circuitos separados y ubicaciones de emparejamiento diferentes.
- Tener en cuenta el ancho de banda compartido del circuito, el enrutamiento BGP y la planificación de prefijos.
:::

## Resumen

- ExpressRoute es una conexión privada de capa 3 que se proporciona mediante un proveedor o una conexión Direct.
- El nivel del circuito define el alcance; el ancho de banda del circuito define la capacidad compartida.
- La redundancia integrada de los dispositivos de borde no cubre todos los dominios de fallo.
- Las ubicaciones separadas y las rutas independientes son fundamentales para lograr la máxima resiliencia.
- Global Reach, FastPath y Direct cubren necesidades arquitectónicas distintas.
- Documente los prefijos anunciados y pruebe la conmutación por error en condiciones controladas.
