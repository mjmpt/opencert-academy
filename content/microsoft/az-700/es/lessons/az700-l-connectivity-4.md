---
id: az700-l-connectivity-4
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-4
lang: es
title: Arquitectura de Virtual WAN, SKU y servicios del hub
summary: Elija una arquitectura de Virtual WAN e implemente gateways de hub a escala según las necesidades de conectividad de sucursales y de
  la nube.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide
  checked: '2026-12-12'
  expect:
  - Design and implement an Azure Virtual WAN architecture
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-about
  title: What is Azure Virtual WAN?
  checked: '2026-12-12'
  expect:
  - Azure Virtual WAN is a networking service that brings many networking
  - Connectivity automation from Virtual WAN Partner devices
- url: https://learn.microsoft.com/en-us/azure/virtual-wan/virtual-wan-site-to-site-portal
  title: Create a site-to-site connection using Virtual WAN
  checked: '2026-12-12'
  expect:
  - use Virtual WAN to connect to your resources
  - Create a virtual WAN Configure virtual hub Basic settings
- url: https://learn.microsoft.com/en-us/cli/azure/network/vhub?view=azure-cli-latest
  title: Azure CLI virtual hub reference
  checked: '2026-12-12'
  expect:
  - az network vhub list List virtual hubs. Extension GA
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
Un minorista opera 140 tiendas, una fuerza laboral remota y cargas de trabajo en varias regiones de Azure. Cada tienda tiene un dispositivo SD-WAN administrado, y el equipo de seguridad quiere inspección centralizada para el tráfico seleccionado. El diseño actual usa gateways VPN configurados individualmente y muchas rutas mantenidas manualmente. El equipo de plataforma está evaluando Virtual WAN y debe decidir qué SKU, diseño de hubs y escala de gateways se ajustan a los requisitos del servicio.
:::

## Lo que necesita saber

### Virtual WAN es una arquitectura de orquestación y tránsito

Azure Virtual WAN integra la conectividad de sucursales, la VPN para usuarios remotos, ExpressRoute, el tránsito de VNet, el enrutamiento y los servicios de seguridad en una arquitectura basada en hubs. Un recurso de Virtual WAN es el contenedor global del plano de control. Un hub virtual es una construcción de red regional administrada por Microsoft que aloja gateways y un enrutador de hub. Las redes virtuales y los sitios de sucursal se conectan a los hubs como spokes.

Virtual WAN es útil cuando una organización necesita administrar de forma centralizada la conectividad de muchas sucursales, usuarios y redes de Azure. Automatiza partes del modelo de conectividad, pero no elimina el diseño de rutas, la planificación de direcciones, las dependencias de proveedores ni las pruebas operativas. Un hub no es lo mismo que una VNet administrada por el cliente. El espacio de direcciones del hub debe planificarse para que no entre en conflicto con las redes conectadas.

### Basic y Standard están pensados para arquitecturas distintas

Basic está diseñado para una arquitectura limitada de VPN de sitio a sitio. Standard admite las capacidades más amplias de Virtual WAN que se usan en diseños de tránsito de producción, incluidos varios tipos de gateway, conectividad de VNet y enrutamiento avanzado del hub. Confirme la matriz de características actual antes de elegir un SKU, ya que la disponibilidad de servicios individuales puede cambiar.

El tipo de Virtual WAN es una decisión de ciclo de vida. Un diseño que necesita conectividad transitiva entre VNets, integración con ExpressRoute, acceso de usuarios remotos o enrutamiento avanzado del hub generalmente requiere Standard. No dé por sentado que una WAN Basic podrá ofrecer después todas las características de Standard sin una migración. Decida según los servicios requeridos y el patrón de conectividad, no simplemente según el número de sitios.

### Los hubs son regionales y la capacidad de los gateways se configura explícitamente

Cree hubs en las regiones de Azure donde la organización necesita tránsito de red. Implemente los tipos de gateway necesarios en cada hub, como VPN de sitio a sitio, VPN de punto a sitio o ExpressRoute. Un hub puede alojar varios tipos de gateway. Cada gateway tiene su propia configuración de unidades de escala y comportamiento de capacidad. Las unidades de escala no son una medida universal compartida entre tipos de gateway, así que use las recomendaciones de dimensionamiento correspondientes al servicio específico.

Calcule el número de sucursales, la concurrencia de usuarios remotos, el rendimiento, el número de rutas y la carga de conmutación por error prevista. Un gateway dimensionado únicamente para la utilización promedio puede resultar insuficiente durante un incidente regional. Incluya el número de túneles VPN y las capacidades de los dispositivos de sucursal conectados. La presencia de un gateway en un hub no hace que todos los spokes sean accesibles hasta que se configuren las asociaciones, la propagación y la intención de enrutamiento.

### Seleccione deliberadamente los tipos de arquitectura y los servicios

La topología de Virtual WAN puede organizarse en torno a un único hub o a varios hubs regionales. Un único hub reduce el número de componentes, pero crea un dominio de fallo y distancia más amplio. Varios hubs pueden acercar el tránsito a las cargas de trabajo y las sucursales, pero requieren decisiones claras sobre las políticas de enrutamiento y entre hubs.

El conjunto de servicios puede incluir conectividad VPN, ExpressRoute, tránsito de VNet, Azure Firewall y dispositivos virtuales de red de terceros. Elija los servicios según los flujos de tráfico. Por ejemplo, una tienda puede conectarse mediante SD-WAN a un hub VPN, mientras que una VNet de aplicación de Azure se conecta al mismo hub para el tránsito. Si la inspección es obligatoria, enrute el tráfico pertinente a través de la ruta seleccionada de firewall o NVA y verifique el enrutamiento de retorno.

| Necesidad | Elemento de diseño de Virtual WAN | Pregunta de diseño |
| --- | --- | --- |
| Conectividad entre sucursales y Azure | Gateway VPN de sitio a sitio o automatización de socios | ¿Cuántos sitios y túneles deben admitirse? |
| Acceso de empleados remotos | Gateway de punto a sitio | ¿Qué autenticación y escala de clientes se requieren? |
| Acceso mediante circuito privado | Gateway de ExpressRoute | ¿Qué circuitos, regiones y rutas se necesitan? |
| Tránsito de VNet | Hub Standard y conexiones de VNet | ¿Qué spokes pueden comunicarse y a través de qué ruta? |
| Inspección centralizada | Azure Firewall o integración compatible con NVA | ¿Qué prefijos de ruta deben atravesar la inspección? |
| Recuperación regional | Varios hubs y rutas alternativas probadas | ¿Qué ocurre si un hub o una región no está disponible? |

## Cómo funciona en la práctica

El minorista comienza con dos hubs de Virtual WAN Standard cerca de sus principales regiones de Azure. El equipo de redes inventaría las ubicaciones de las tiendas, los tipos de dispositivos de sucursal, la concurrencia de usuarios, los prefijos de las aplicaciones y las dependencias regionales. Identifica qué tiendas usan automatización de socios y cuáles requieren túneles de sitio a sitio configurados manualmente.

El equipo de plataforma crea el recurso de Virtual WAN y los hubs regionales con espacios de direcciones que no se superponen. Implementa los gateways VPN y ExpressRoute necesarios, y selecciona las unidades de escala según las recomendaciones actuales de capacidad y los picos medidos. Cada VNet se conecta al hub previsto. Luego, el equipo define las asociaciones y la propagación de rutas para que las rutas de tiendas, VNets y usuarios remotos solo sean visibles donde se necesitan.

Una hoja de trabajo operativa puede registrar el diseño:

```text
SKU de WAN: Standard
Región del concentrador: North Europe, prefijo del concentrador: 10.250.0.0/23
Conectividad de sucursal: SD-WAN del socio a la puerta de enlace VPN de sitio a sitio
Conectividad de Azure: VNets spoke conectadas al concentrador regional
Inspección: prefijos de Internet y este-oeste seleccionados a través de NVA
Validación: ruta de sucursal, ruta efectiva de VNet, ruta de retorno y conmutación por error
```

Esas direcciones y opciones de servicio son ejemplos, no comandos de implementación. Antes de crear recursos, el equipo verifica la disponibilidad regional, la capacidad de los prefijos del hub, las opciones de escala de los gateways, los permisos, las cuotas y la disponibilidad de los proveedores. Crea una sucursal piloto y un spoke de prueba, valida el tráfico en ambas direcciones y luego amplía la implementación en grupos controlados. La supervisión debe incluir el estado de los túneles, los cambios de rutas, las métricas de los gateways y la accesibilidad a nivel de aplicación.

### Revise el inventario de hubs con Azure CLI

El grupo de comandos de Virtual WAN se proporciona mediante la extensión de CLI virtual-wan. Enumere los hubs del grupo de recursos seleccionado antes de compararlos con el diseño regional:

```bash
az network vhub list --resource-group rg-network --output table
```

Este comando de inventario es de solo lectura. Compruebe la región y el prefijo de direcciones de cada hub con la hoja de trabajo de capacidad y el registro de IPAM.

### Caso práctico: convertir los requisitos de las tiendas en pruebas del hub

La cifra de 140 tiendas del minorista no basta, por sí sola, para determinar la capacidad. Recopile la cantidad de conexiones simultáneas, el ancho de banda previsto, la dirección del tráfico, la ubicación regional de las cargas de trabajo y los flujos que deben pasar por la inspección centralizada. Separe los requisitos de tránsito entre tiendas y Azure del acceso de usuarios remotos, ya que pueden usar servicios y directivas de puerta de enlace distintos. Defina qué tablas de rutas del hub reciben los prefijos de las tiendas y qué prefijos de cargas de trabajo pueden aprender; establezca un límite explícito para el tráfico que no debe transitar a otro segmento. Asocie cada carga de trabajo regional con el hub previsto e identifique cómo se comportan las rutas si una región o una ruta del proveedor deja de estar disponible. El equipo de plataforma debe preparar una prueba piloto con tiendas representativas y una carga de trabajo controlada, inspeccionar las rutas efectivas y registrar el rendimiento y la conmutación por error antes de ampliar el diseño. Valide la ruta de inspección con tráfico de prueba aprobado y confirme que el tráfico no seleccionado siga la ruta documentada. La escala y el SKU de la puerta de enlace deben basarse en estas mediciones y en las funciones del servicio, no en una equivalencia supuesta entre la cantidad de tiendas y las puertas de enlace. Así, compras obtiene una decisión justificable y operaciones, una lista de comprobación de migración que se puede repetir.

:::predict El minorista tiene 140 tiendas SD-WAN, cargas de trabajo en varias regiones y el requisito de inspeccionar de forma centralizada el tráfico seleccionado. Cada vez es más difícil mantener manualmente las numerosas rutas VPN. ¿Qué diseño de Virtual WAN debe validar el equipo?
Evalúe Virtual WAN Standard con hubs regionales y conectividad VPN/SD-WAN adecuada; luego defina las tablas de rutas y las rutas de inspección de seguridad para el tráfico seleccionado. Dimensione la escala de la puerta de enlace según los requisitos y pruebe la conectividad entre las tiendas y las cargas de trabajo, así como el comportamiento de inspección, antes de migrar las puertas de enlace configuradas manualmente.
:::
```oca-lab
{
  "id": "az700-connectivity-4-vwan-hub-review",
  "type": "branch",
  "title": "Planificar hubs de Virtual WAN para tiendas distribuidas",
  "start": "requirements",
  "nodes": {
    "requirements": {
      "prompt": "El minorista tiene 140 tiendas SD-WAN, varias regiones de Azure y tráfico seleccionado que debe inspeccionarse de forma centralizada. ¿Qué paso de diseño va primero?",
      "choices": [
        {
          "label": "Cree un único hub grande y propague todas las rutas a todos lados para reducir las tareas administrativas.",
          "verdict": "avoid",
          "outcome": "Una propagación amplia puede permitir tráfico entre segmentos que el requisito de seguridad pretendía aislar.",
          "explain": "La centralización debe incluir límites de enrutamiento explícitos. Defina las tablas de rutas y las rutas permitidas en vez de dar por sentado que una propagación universal es segura."
        },
        {
          "label": "Trace los prefijos de las tiendas y las cargas de trabajo, las necesidades de conexión regional, el tráfico simultáneo y los flujos que requieren inspección.",
          "verdict": "best",
          "outcome": "El plan del hub se basa en los requisitos de conectividad, segmentación y capacidad medible.",
          "explain": "La cantidad de tiendas por sí sola no determina la escala del hub ni la directiva de rutas. Haga un inventario de las rutas y los requisitos de inspección antes de elegir el SKU y la capacidad.",
          "next": "pilot"
        }
      ]
    },
    "pilot": {
      "prompt": "Ya se ha diseñado la distribución de los hubs. ¿Qué se debe demostrar antes de migrar todas las tiendas?",
      "choices": [
        {
          "label": "Migre primero todas las tiendas y use los tickets de soporte para detectar rutas incorrectas o deficiencias de inspección.",
          "verdict": "avoid",
          "outcome": "Un error de enrutamiento o inspección puede afectar a toda la infraestructura antes de que el equipo haya validado el diseño.",
          "explain": "La plataforma necesita una prueba controlada y representativa antes de una migración extensa. Verifique la conectividad, la segmentación y la conmutación por error en una prueba piloto."
        },
        {
          "label": "Pruebe rutas representativas de las tiendas y verifique las rutas efectivas, la inspección seleccionada, el rendimiento y la conmutación por error a la región prevista.",
          "verdict": "best",
          "outcome": "Antes de una migración amplia, operaciones dispone de evidencia observada sobre las rutas del servicio y el comportamiento de recuperación.",
          "explain": "Una prueba piloto comprueba si la configuración coincide con los requisitos reales de enrutamiento y seguridad. Registre los resultados frente a los objetivos definidos para la carga de trabajo y la conmutación por error."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Elegir Basic porque admite un sitio inicial y descubrir después que se necesitan capacidades de Standard. Identifique todos los servicios previstos a corto plazo antes de la implementación.
- Tratar Virtual WAN como una política de enrutamiento automática. Configure y verifique las asociaciones, la propagación y la intención de enrutamiento.
- Reutilizar para un hub un rango de VNet o de la red local. Reserve en IPAM un prefijo único para el hub.
- Dimensionar los gateways solo según el número de sitios. Incluya el rendimiento, los túneles, la concurrencia y la demanda de conmutación por error.
- Suponer que todas las características de Virtual WAN están disponibles en todas las regiones o SKU. Verifique la matriz de compatibilidad actual.
- Crear un único hub grande sin probar el impacto de su fallo regional. Defina rutas de recuperación y pruébelas.
:::

:::exam-lens Enfoque del examen
- Elija Basic o Standard según los requisitos de conectividad y enrutamiento.
- Asocie las necesidades de sucursales, usuarios remotos, circuitos privados y VNets con los servicios del hub.
- Elija hubs regionales y tipos de gateway según la topología.
- Evalúe la escala de los gateways según los requisitos de capacidad específicos del servicio.
- Identifique las consideraciones de planificación de direcciones, diseño de rutas y resiliencia regional.
:::

## Resumen

- Virtual WAN centraliza la conectividad en torno a un recurso global y hubs regionales.
- Standard admite capacidades de tránsito y enrutamiento de producción más amplias que Basic.
- Los hubs alojan servicios de gateway y conectan las redes de sucursales y Azure.
- La escala del gateway depende de su tipo y del perfil real del tráfico.
- El direccionamiento, las rutas, la inspección y la conmutación por error siguen siendo tareas explícitas de diseño.
- Pruebe la conectividad y valide las rutas de retorno antes de ampliar la implementación.
