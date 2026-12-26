---
id: az700-l-connectivity-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-connectivity-1
lang: es
title: Diseño de puertas de enlace VPN de sitio a sitio de Azure
summary: Selecciona un modelo de VPN de sitio a sitio, la configuración de la puerta de enlace y el diseño de disponibilidad, y luego soluciona
  problemas de sus rutas y de la ruta del túnel.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/credentials/certifications/resources/study-guides/az-700
  title: AZ-700 study guide (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Design a site-to-site VPN connection
  - Select an appropriate virtual network gateway stock-keeping unit
  - Diagnose and resolve virtual network gateway connectivity issues
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/vpn-gateway-about-vpn-gateway-settings
  title: About VPN Gateway (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - A virtual network gateway is composed of two or more Azure-managed VMs
  - The gateway type determines how the virtual network gateway is used
  - Route-based VPN gateways are built on a different platform
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/tutorial-site-to-site-portal
  title: Create a site-to-site VPN connection (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - Create a local network gateway
  - Azure VPN gateway and your on-premises VPN device
  - In this tutorial, you use the Azure portal
- url: https://learn.microsoft.com/en-us/azure/vpn-gateway/about-gateway-skus
  title: About gateway SKUs (Microsoft Learn)
  checked: '2026-12-12'
  expect:
  - SKU that satisfies your requirements based on the types of workloads
  - They have zone-redundant options and are recommended for all new deployments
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
Un distribuidor regional de repuestos está trasladando a Azure sus sistemas de inventario y despacho. Su centro de datos tiene dos circuitos de Internet y un par de firewalls perimetrales, mientras que la aplicación de Azure debe seguir accesible durante el mantenimiento planificado de cualquiera de los dispositivos perimetrales. En una revisión del diseño se descubre que la conexión propuesta con una sola puerta de enlace VPN dejaría un punto único de fallo oculto. Debes elegir la configuración de la puerta de enlace, seleccionar una SKU adecuada y crear la conexión de sitio a sitio (S2S) del lado de Azure sin confundir la redundancia de la puerta de enlace con la disponibilidad completa de la aplicación.
:::

## Lo que debes saber

### Traza la conexión antes de elegir los recursos

Una VPN S2S usa un túnel IPsec a través de la Internet pública entre una puerta de enlace de red virtual de Azure y un dispositivo VPN perimetral del cliente. La puerta de enlace de Azure se implementa en una `GatewaySubnet` dedicada. El dispositivo del cliente se representa en Azure mediante una puerta de enlace de red local. La puerta de enlace de red local es un objeto de configuración. Registra la dirección IP pública del dispositivo VPN remoto y los prefijos de direcciones privadas accesibles detrás de ese dispositivo. No es un dispositivo virtual ni crea el túnel por sí sola.

La puerta de enlace de red virtual de Azure es el punto de conexión VPN administrado. Pertenece a una red virtual y está asociada con la subred de puerta de enlace de esa red. El dispositivo VPN debe tener un punto de conexión público accesible desde Azure y una configuración IPsec/IKE compatible. Ambos lados necesitan propuestas coincidentes, una clave compartida u otro material de autenticación configurado, y selectores de tráfico coherentes o un comportamiento de intercambio de rutas compatible. El túnel puede aparecer como conectado aunque el tráfico de la aplicación falle porque los prefijos anunciados, las rutas efectivas, las reglas de seguridad o el firewall del host sean incorrectos.

Considera la ruta como una secuencia: subred de la aplicación, ruta efectiva, puerta de enlace VPN de Azure, ruta de Internet cifrada, puerta de enlace del cliente, ruta remota y destino. Prueba cada límite. Así evitarás un error habitual de soporte: cambiar repetidamente la configuración criptográfica cuando el fallo real es un prefijo superpuesto o una ruta de retorno ausente.

### Distingue la resiliencia de las instancias de la puerta de enlace de la resiliencia del sitio

Una SKU de puerta de enlace VPN determina las capacidades y características de escala. Selecciónala según el rendimiento requerido, la cantidad de túneles, la compatibilidad con las funciones y el diseño de disponibilidad que se muestran en la documentación actual de Azure. No la elijas solo por su nombre. Las familias de SKU y sus capacidades cambian, y algunas funciones de puerta de enlace requieren una generación o un modelo de implementación específicos. Confirma la tabla de funciones actual antes de implementar en producción y verifica que la SKU prevista admita tanto el tipo de VPN requerido como el modo de redundancia.

Para diseñar la disponibilidad, distingue entre activo-en espera y activo-activo. En la configuración activo-en espera, Azure opera una instancia principal y otra en espera. Una conmutación por error planificada o no planificada cambia cuál de las instancias gestiona el tráfico. En la configuración activo-activo, ambas instancias de la puerta de enlace pueden establecer túneles, y el dispositivo del cliente debe establecer un túnel con cada instancia de Azure. El perímetro del cliente también debe tener dispositivos o interfaces redundantes si el diseño afirma ofrecer disponibilidad de extremo a extremo. Dos instancias de Azure conectadas a un firewall del cliente sin alimentación no protegen el extremo remoto.

La implementación de una puerta de enlace con redundancia de zona aborda los fallos de zonas de disponibilidad cuando es compatible. Es una dimensión de diseño distinta a la de tener dos dispositivos perimetrales del cliente. Un diseño resiliente registra el tipo de fallo que se pretende tolerar: mantenimiento de una instancia, interrupción de una zona de Azure, fallo de un dispositivo del cliente o pérdida de un circuito de Internet. Luego asigna cada tipo de fallo a una ruta alternativa probada. Evita prometer una conmutación por error sin interrupciones sin comprobar la convergencia de las rutas y el comportamiento de reintento de la propia aplicación.

### Elige deliberadamente VPN basada en directivas o basada en rutas

Una VPN basada en rutas usa el reenvío IP y las rutas para determinar qué tráfico entra en el túnel. Es el modelo general de puerta de enlace VPN de Azure y admite una amplia variedad de topologías y funciones, incluido el enrutamiento dinámico y varias conexiones cuando la configuración seleccionada las permite. Una VPN basada en directivas usa selectores de tráfico, a veces llamados dominios de cifrado, para especificar los rangos de direcciones locales y remotas protegidos por el túnel. Se ajusta a algunos dispositivos antiguos y a casos de interoperabilidad específicos, pero admite menos funciones.

Si el firewall del socio admite VPN basada en rutas, usa ese modo, salvo que un requisito documentado indique lo contrario. Si el socio exige selectores basados en directivas, comprueba la configuración basada en directivas compatible con Azure y sus restricciones antes de comprometerte. No supongas que la palabra “directiva” se refiere a la directiva de Azure Firewall. Son conceptos distintos: uno describe la selección de tráfico IPsec y el otro regula las reglas del firewall.

### Requisitos previos de direccionamiento y enrutamiento

La red virtual de Azure, el sitio remoto y todas las redes de tránsito deben tener espacios de direcciones sin superposición para el enrutamiento habitual. Los prefijos de direcciones de la puerta de enlace de red local describen las redes al otro lado del túnel. Un error en los prefijos puede hacer que Azure envíe tráfico al túnel mientras el dispositivo remoto envía las respuestas a otro destino. Mantén una fuente de información oficial revisada para los prefijos remotos y los puntos de conexión públicos, y actualízala mediante el control de cambios cuando cambie la red del sitio.

Una conexión basada en rutas puede usar el Protocolo de puerta de enlace de frontera (BGP) si tanto la configuración de la puerta de enlace de Azure como el dispositivo del cliente lo admiten. BGP intercambia rutas y puede reducir el mantenimiento manual de prefijos, pero no corrige una mala planificación de direcciones ni elimina la necesidad de comprobar los anuncios, el estado del par y la selección de rutas. Si no usas BGP, configura correctamente los prefijos de la puerta de enlace de red local y mantenlos actualizados cuando cambien las redes remotas.

## Cómo funciona en la práctica

El distribuidor tiene una red virtual de Azure `vnet-hub` con el rango de direcciones `10.80.0.0/16`. El centro de datos usa `10.20.0.0/16` y su firewall perimetral tiene la dirección pública `198.51.100.24`. IPAM confirma que no hay superposición con otras redes conectadas. El equipo de redes ha elegido un diseño basado en rutas y una SKU de puerta de enlace cuya tabla de funciones actual cumple los requisitos de rendimiento y activo-activo. La siguiente secuencia de la CLI de Azure ilustra los recursos del lado de Azure. Sustituye los valores de ejemplo por parámetros de implementación aprobados y consulta la referencia actual de la CLI antes de usarlos durante una ventana de cambios.

Primero, crea la subred de puerta de enlace dedicada. La puerta de enlace requiere una subred con el nombre reservado:

```bash
az network vnet subnet create \
  --resource-group rg-network \
  --vnet-name vnet-hub \
  --name GatewaySubnet \
  --address-prefixes 10.80.255.0/27
```

Crea un recurso de IP pública y la puerta de enlace de red virtual. El ejemplo usa VpnGw2AZ, que Microsoft documenta en su tutorial actual de la CLI para puertas de enlace basadas en rutas. Antes de la implementación, confirma la disponibilidad y la capacidad regionales en la tabla de SKU actual.

```bash
az network public-ip create \
  --resource-group rg-network \
  --name pip-vpngw-hub \
  --sku Standard \
  --allocation-method Static

az network vnet-gateway create \
  --resource-group rg-network \
  --name vpngw-hub \
  --vnet vnet-hub \
  --gateway-type Vpn \
  --vpn-type RouteBased \
  --sku VpnGw2AZ \
  --public-ip-addresses pip-vpngw-hub
```

Crea la puerta de enlace de red local con el punto de conexión público remoto y los prefijos que hay detrás. El prefijo de dirección aquí corresponde a la red del centro de datos remoto, no a la dirección pública del firewall:

```bash
az network local-gateway create \
  --resource-group rg-network \
  --name lng-datacenter \
  --gateway-ip-address 198.51.100.24 \
  --local-address-prefixes 10.20.0.0/16
```

Luego crea la conexión y proporciona una clave compartida protegida mediante el método aprobado de gestión de secretos. No pongas una clave de producción en el historial del shell ni en un archivo incluido en el repositorio. Una implementación operativa segura debe usar el almacén de secretos de la organización o un flujo de trabajo interactivo seguro. La estructura del comando siguiente deja el valor en una variable solicitada al ejecutar el comando, en lugar de incluir una clave de ejemplo:

```bash
read -s -p 'VPN shared key: ' VPN_SHARED_KEY
az network vpn-connection create \
  --resource-group rg-network \
  --name conn-hub-datacenter \
  --vnet-gateway1 vpngw-hub \
  --local-gateway2 lng-datacenter \
  --shared-key "$VPN_SHARED_KEY"
unset VPN_SHARED_KEY
```

Para una configuración activo-activo, planifica los dos puntos de conexión públicos de Azure y establece un túnel desde cada punto de conexión hasta el dispositivo del cliente, siguiendo las instrucciones de configuración de Azure del proveedor del dispositivo. Configura ambos lados con parámetros IPsec/IKE coincidentes. Valida el estado del túnel y el tráfico en ambas direcciones. Desde una máquina virtual de Azure, inspecciona la ruta efectiva hacia un destino del centro de datos y luego prueba el puerto de la aplicación. En el dispositivo del cliente, comprueba la ruta correspondiente, los contadores de las directivas de seguridad y la ruta de retorno. Registra qué túnel transportó cada prueba.

### Compara las opciones de implementación

| Opción | Cuándo es adecuada | Comprobación operativa |
| --- | --- | --- |
| VPN basada en rutas | El dispositivo admite un diseño IPsec enrutado moderno o se necesita enrutamiento dinámico | Confirma la SKU, la compatibilidad con BGP y los anuncios de rutas |
| VPN basada en directivas | Un requisito de interoperabilidad depende de selectores de tráfico específicos | Verifica las restricciones de Azure y la simetría exacta de los selectores |
| Activo-en espera | Es aceptable una configuración más sencilla del cliente y se prueban las conmutaciones por error | Confirma el comportamiento de la instancia en espera y la tolerancia de la aplicación a los reintentos |
| Activo-activo | Ambas instancias de Azure deben transportar túneles al mismo tiempo | Configura ambos puntos de conexión de Azure y rutas redundantes del cliente |
| Prefijos estáticos | Los rangos remotos cambian rara vez y se gestionan mediante el control de cambios | Actualiza los prefijos de la puerta de enlace de red local tras cada cambio aprobado |
| BGP | Se admite el intercambio de rutas y reduce el mantenimiento manual de rutas | Verifica el estado del par, las rutas anunciadas y las rutas seleccionadas |

:::predict El diseño S2S propuesto por el distribuidor usa una conexión de puerta de enlace VPN, y cualquiera de los firewalls perimetrales podría estar en mantenimiento. ¿Qué diseño de puerta de enlace y conexión se debe validar?
Use una puerta de enlace VPN activa-activa con redundancia de zona y represente ambos perímetros locales mediante conexiones compatibles. Después, verifique las rutas y la conmutación por error a través de cada ruta. La resiliencia de las instancias de la puerta de enlace no demuestra por sí sola la disponibilidad de la aplicación, así que pruebe el servicio completo durante una ventana controlada de mantenimiento perimetral.
:::

:::warning Errores habituales
- **Tratar la puerta de enlace de red local como si fuera el dispositivo remoto.** Es metadato de Azure sobre el punto de conexión remoto y sus prefijos. El dispositivo VPN físico o virtual sigue necesitando su propia configuración.
- **Elegir una SKU de puerta de enlace basándose en un diagrama antiguo.** Vuelve a comprobar la región actual y la matriz de capacidades. Valida juntos los requisitos de rendimiento, cantidad de túneles, BGP y redundancia.
- **Considerar altamente disponible un único túnel.** Identifica los dominios de fallo tanto del lado de Azure como del lado del cliente. Prueba la ruta alternativa durante una ventana controlada.
- **Usar selectores basados en directivas cuando se requieren funciones basadas en rutas.** Confirma el requisito del socio y las limitaciones de Azure antes de elegir un modo.
- **Dejar prefijos remotos obsoletos en la puerta de enlace de red local.** El establecimiento del túnel no garantiza que el enrutamiento sea correcto. Compara las tablas de rutas de Azure y remotas después de cada cambio de red.
- **Cambiar la configuración de IKE antes de comprobar la conectividad.** Comprueba la accesibilidad del punto de conexión público, el tráfico UDP/IPsec, la superposición de direcciones y las rutas antes de ajustar las propuestas.
:::

:::exam-lens Enfoque del examen
- Asocia la puerta de enlace de red virtual con el lado de Azure y la puerta de enlace de red local con la descripción del punto de conexión remoto.
- Compara los selectores basados en directivas con el reenvío basado en rutas y reconoce las diferencias de compatibilidad de funciones.
- Selecciona una SKU de puerta de enlace VPN compatible actualmente solo después de comprobar que cumple los requisitos de funciones y escala.
- Distingue entre activo-activo, activo-en espera y resiliencia de zona, incluido el requisito del perímetro del cliente.
- Soluciona los problemas del túnel, el intercambio de rutas, la ruta efectiva, la directiva de seguridad y la ruta de retorno mediante comprobaciones independientes.
- Incluye Azure Extended Network en el alcance del objetivo S2S y reconoce cuándo corresponde aplicar un escenario de extensión documentado.
:::

## Resumen

- Una VPN S2S de Azure conecta una puerta de enlace de red virtual administrada con un dispositivo VPN del cliente mediante IPsec.
- La puerta de enlace de red local registra la dirección pública remota y los prefijos privados accesibles.
- La SKU de la puerta de enlace, el modo del túnel, el método de enrutamiento y el diseño de disponibilidad deben elegirse en conjunto.
- La VPN basada en rutas es el modelo general. La VPN basada en directivas cubre necesidades de interoperabilidad más específicas.
- El modo activo-activo requiere túneles coincidentes con ambas instancias de Azure y un perímetro del cliente compatible.
- Un túnel conectado puede seguir sin transportar tráfico de la aplicación si las rutas, los prefijos o las rutas de retorno son incorrectos.
