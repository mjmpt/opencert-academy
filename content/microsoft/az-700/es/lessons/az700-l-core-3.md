---
id: az700-l-core-3
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-3
lang: es
title: Conectar VNets y controlar el tráfico con emparejamiento y rutas
summary: Use el emparejamiento de VNet, la transitividad de puerta de enlace, el encadenamiento de servicios y las rutas definidas por el usuario
  para crear y solucionar rutas de tráfico deliberadas.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-network-peering-overview
  title: Virtual network peering (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - keeping all traffic on Microsoft's private backbone infrastructure
- url: https://learn.microsoft.com/en-us/azure/virtual-network/virtual-networks-udr-overview
  title: User-defined routes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - You can override some of the Azure system routes with custom routes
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
Un proveedor regional de atención médica está trasladando su aplicación de reclamaciones a Azure. La VNet de la aplicación debe llegar a una VNet de servicios compartidos y enviar el tráfico que requiere inspección a través de un dispositivo de firewall en el hub. Un diseño de emparejamiento directo parece funcionar en un diagrama, pero el tráfico de una spoke no puede llegar a una segunda spoke a través del hub. Antes de la ventana de cambio, debe dejar explícito el modelo de reenvío.
:::

## Lo que necesita saber

### El emparejamiento proporciona conectividad privada directa

El emparejamiento de redes virtuales de Azure conecta dos VNets a través de la red troncal de Microsoft. Las VNets siguen siendo recursos separados, pero sus espacios de direcciones pasan a ser accesibles mediante la relación de emparejamiento, según las rutas efectivas y las reglas de seguridad. El emparejamiento resulta útil cuando las cargas de trabajo necesitan conectividad privada de baja latencia sin una puerta de enlace VPN entre las VNets. No combina los espacios de direcciones, los límites de subred ni los grupos de seguridad de red.

El emparejamiento no es transitivo. Si la VNet A se empareja con la VNet de hub B, y B se empareja con la VNet C, A no obtiene automáticamente una ruta a C a través de B. Este comportamiento evita que se confunda un diagrama con dos líneas de emparejamiento con un enrutador de propósito general. Si las spokes deben comunicarse, implemente un diseño explícito de reenvío, como un dispositivo virtual de red (NVA) en el hub con rutas definidas por el usuario, o use una arquitectura de conectividad administrada que admita la propagación de rutas requerida.

Antes de crear un emparejamiento, confirme que ambas VNets usan prefijos de los rangos asignados por la organización y que la configuración de conexión admite la dirección de tráfico prevista. El emparejamiento se representa mediante recursos emparejados. Cada lado tiene su propia configuración y estado, así que coordine la aprobación cuando la propiedad esté dividida entre equipos.

### Transitividad de puerta de enlace y encadenamiento de servicios

Un emparejamiento puede permitir que una VNet use una puerta de enlace de su par. La VNet propietaria de la puerta de enlace habilita la transitividad de puerta de enlace en su emparejamiento. La VNet que la consume habilita el uso de la puerta de enlace remota. Esto se denomina transitividad de puerta de enlace. Puede centralizar la conectividad con redes locales, pero no convierte el hub en un enrutador de tránsito de propósito general para todas las spokes emparejadas.

El encadenamiento de servicios envía el tráfico de una spoke a través de un servicio en otra VNet, a menudo un firewall o NVA. El emparejamiento proporciona la ruta privada entre las VNets; las tablas de rutas determinan si una subred envía el tráfico pertinente al dispositivo. La interfaz de red del dispositivo también debe tener habilitado el reenvío de IP y su sistema operativo o configuración de dispositivo virtual debe reenviar paquetes. Una ruta al dispositivo no basta si este no puede reenviar el tráfico o si la ruta de retorno es distinta.

Para la transitividad de puerta de enlace, revise ambos lados del emparejamiento y los anuncios de rutas de la puerta de enlace. Para el encadenamiento de servicios mediante NVA, revise la tabla de rutas de la spoke, la configuración de reenvío del dispositivo, los grupos de seguridad de red, la directiva del firewall y la ruta de retorno. Estos controles resuelven problemas distintos. El emparejamiento establece la accesibilidad, una ruta elige el siguiente salto y el dispositivo aplica su propio comportamiento de reenvío e inspección.

### Administre la topología a escala con Azure Virtual Network Manager

Azure Virtual Network Manager centraliza la agrupación y configuración de VNets en suscripciones y tenants. Los grupos de red definen qué VNets participan en una topología. Una configuración de conectividad puede definir una topología de malla o de hub y spokes y, después, implementarse en el ámbito previsto. Esto resulta útil cuando una organización necesita administrar una topología de manera uniforme en muchas suscripciones, en lugar de crear cada emparejamiento manualmente.

Una configuración de hub y spokes establece conectividad entre las spokes y un hub. Según la configuración seleccionada, las spokes también pueden recibir conectividad directa entre sí, y una spoke puede usar la puerta de enlace del hub. Esta es una configuración explícita de topología administrada, no un cambio a la regla general de que el emparejamiento por sí solo no es transitivo. Revise la pertenencia a los grupos, las opciones de topología, el ámbito de implementación y las conexiones resultantes antes del despliegue. Virtual Network Manager coordina la conectividad; las UDR y los dispositivos siguen determinando la inspección del tráfico y la selección de rutas cuando se requiere.

### Las rutas definidas por el usuario controlan los siguientes saltos de las subredes

Azure crea rutas del sistema para las redes conectadas y el comportamiento de la plataforma. Una tabla de rutas con rutas definidas por el usuario (UDR) puede reemplazar las rutas del sistema aplicables a una subred. Una ruta consta de un prefijo de dirección y un tipo de siguiente salto, además de una dirección de siguiente salto cuando se requiere. Asocie la tabla de rutas a la subred cuyo tráfico saliente debe seguir esa ruta. Las tablas de rutas no se asocian a toda una VNet como una única directiva de enrutamiento.

Entre los tipos habituales de siguiente salto están Virtual network, Virtual network gateway, Internet y Virtual appliance. Una ruta a un dispositivo virtual especifica la dirección IP privada del dispositivo. El siguiente salto elegido debe coincidir con la ruta prevista y ser accesible. Por ejemplo, una ruta predeterminada de 0.0.0.0/0 a un firewall del hub envía el tráfico IPv4 que no coincide con otra ruta hacia ese firewall, mientras que una ruta más específica puede conservar una ruta directa para un prefijo determinado. La coincidencia con el prefijo más largo elige la ruta aplicable más específica; las opciones con prefijos iguales siguen el comportamiento de selección de rutas de Azure y deben revisarse en las rutas efectivas.

El túnel forzado es un diseño de enrutamiento en el que el tráfico dirigido a Internet se envía a una red local o a un punto de inspección, en lugar de ir directamente a Internet. Una UDR puede dirigir 0.0.0.0/0 a una puerta de enlace de red virtual o a un NVA, pero confirme los requisitos de los servicios de la plataforma para la subred. Algunos servicios administrados requieren rutas o puntos de conexión de servicio específicos, y la configuración de propagación de rutas puede afectar el conjunto de rutas efectivas. No suponga que una ruta predeterminada reemplaza todo comportamiento específico de la plataforma.

La propagación de rutas aprendidas por la puerta de enlace se puede habilitar o deshabilitar en una tabla de rutas. Deshabilitar la propagación puede impedir que las rutas de la puerta de enlace aparezcan en las rutas efectivas de la subred. Esto resulta útil en diseños deliberadamente aislados, pero también puede interrumpir la conectividad prevista. Revise las rutas efectivas de una interfaz de red después de asociar una tabla. La lista de rutas configuradas es solo una entrada. La vista de rutas efectivas muestra el resultado combinado pertinente para esa interfaz.

### Solucione problemas siguiendo la ruta del paquete

Comience con las direcciones IP de origen y destino, y la subred de cada interfaz. Identifique la ruta prevista en el origen y, después, verifique la ruta efectiva y el siguiente salto. Compruebe si el emparejamiento está conectado y si sus rangos de direcciones se superponen. Si la ruta apunta a un firewall, confirme que este tenga una ruta hacia adelante y que su directiva de seguridad permita el flujo. Por último, pruebe la ruta de retorno. Una ruta saliente correcta no demuestra que el destino pueda responder mediante una ruta compatible.

Las herramientas de Network Watcher ayudan a aislar las distintas capas. IP flow verify evalúa si las reglas del grupo de seguridad de red permiten o deniegan un paquete para una interfaz y un flujo especificados. Next hop indica el siguiente salto que Azure selecciona desde la interfaz de red de una VM para una dirección de destino. Connection troubleshoot prueba la conectividad entre una VM de Azure y un destino, y puede informar de un problema en la ruta. Use la herramienta cuya pregunta coincida con el fallo. Un resultado que indique que el NSG permite el tráfico no demuestra que el DNS resuelva el nombre, que el firewall permita el tráfico o que el destino esté escuchando en el puerto.

## Cómo funciona en la práctica

Una subred de spoke en 10.42.1.0/24 debe enviar tráfico a la base de datos de reclamaciones en 10.80.4.10 a través de un NVA del hub en 10.40.1.4. El hub y la spoke están emparejados, y la tabla de rutas de la spoke está asociada a la subred de la aplicación. Una ruta para el prefijo de la base de datos dirige los paquetes al NVA. En Azure CLI, la tabla de rutas y la ruta se pueden crear así:

```bash
az network route-table create \
  --resource-group rg-network-prod \
  --name rt-claims-spoke \
  --location eastus

az network route-table route create \
  --resource-group rg-network-prod \
  --route-table-name rt-claims-spoke \
  --name claims-db-via-hub-nva \
  --address-prefix 10.80.4.0/24 \
  --next-hop-type VirtualAppliance \
  --next-hop-ip-address 10.40.1.4

az network vnet subnet update \
  --resource-group rg-claims-prod \
  --vnet-name vnet-claims-east \
  --name snet-app \
  --route-table rt-claims-spoke
```

Los comandos crean y asocian recursos del plano de control. No configuran el reenvío de paquetes en el NVA, no autorizan el tráfico en el firewall ni crean el emparejamiento. Esas tareas son elementos de cambio separados. Antes del despliegue, verifique que 10.40.1.4 sea la interfaz prevista del dispositivo, que el prefijo de la ruta no sea más amplio de lo necesario y que el NVA tenga una ruta hacia 10.80.4.0/24.

Después de la asociación, inspeccione las rutas efectivas de la interfaz de la VM en el portal, en el área de soporte y solución de problemas de la interfaz de red, o consulte la tabla de rutas mediante Azure CLI. Next hop de Network Watcher puede confirmar el siguiente salto seleccionado para un destino. Ejecute IP flow verify por separado si un NSG puede estar bloqueando el paquete. Incluya la IP de origen, la IP de destino, el protocolo y el puerto de destino en el ticket para que la prueba se pueda repetir.

La revisión prueba después un flujo representativo en ambas direcciones. Desde la VM, un intento de conexión TCP a la dirección de la base de datos debe atravesar el NVA. En el NVA, los registros deben mostrar el origen y el destino correspondientes. La subred de la base de datos debe tener una ruta de retorno a la spoke, ya sea mediante el comportamiento de emparejamiento previsto o mediante una ruta correspondiente al dispositivo, según la topología. Si el paquete de respuesta evita un firewall con estado, la conexión original puede fallar aunque se haya aceptado el paquete de ida.

| Opción de diseño | Cuándo usarla | Qué revisar antes de aprobar |
| --- | --- | --- |
| Emparejamiento directo de VNet | Dos VNets necesitan conectividad privada y no necesitan un salto de tránsito | Prefijos que no se superponen, estados de ambos emparejamientos, NSG y rutas efectivas |
| Transitividad de puerta de enlace | Una spoke debe usar la puerta de enlace VPN o ExpressRoute de un par | Transitividad habilitada en el lado de la puerta de enlace y uso de la puerta de enlace remota habilitado en el lado de la spoke |
| Encadenamiento de servicios mediante NVA | El tráfico debe pasar por una inspección o un dispositivo personalizado | Asociación de UDR, reenvío de IP, directiva del dispositivo y ruta de retorno simétrica |
| UDR a una puerta de enlace | Una subred necesita una ruta deliberada hacia una puerta de enlace local | Propagación de rutas de la puerta de enlace, objetivo de túnel forzado y restricciones específicas de los servicios |

:::predict La red spoke de reclamaciones `10.42.1.0/24` tiene una ruta a `10.80.4.0/24` a través de la NVA del hub `10.40.1.4`, pero la conexión falla después de que la ruta de ida llega al dispositivo. ¿Qué debería comprobar el responsable del cambio antes de ajustar la ruta?

Confirme que la tabla de rutas está asociada a la subred de origen, que la interfaz y la directiva de la NVA permiten el flujo previsto, y que la ruta de retorno del lado de la base de datos atraviesa la ruta de inspección compatible del hub. Compare las rutas efectivas y la evidencia del dispositivo en ambas direcciones. Una entrada de ruta o el estado del emparejamiento por sí solos no demuestran la conectividad de extremo a extremo.
:::

:::warning Errores comunes
- Suponer que el emparejamiento con el hub conecta automáticamente las spokes. El emparejamiento no es transitivo, así que agregue una arquitectura de enrutamiento explícita.
- Tratar el emparejamiento como un firewall. Los grupos de seguridad de red y las reglas del dispositivo siguen controlando el tráfico.
- Agregar una UDR y olvidar asociar su tabla de rutas a la subred de origen. En ese caso, la ruta no tiene efecto en esa subred.
- Enviar tráfico a un NVA sin habilitar el reenvío ni permitir el flujo en su directiva. Compruebe el dispositivo y la configuración de la interfaz en Azure.
- Solucionar problemas solo en la ruta de ida. La inspección con estado suele necesitar una ruta de retorno compatible.
- Tratar un resultado de NSG que permite el tráfico como prueba de conectividad de extremo a extremo. Revise por separado el DNS, el enrutamiento, la directiva del firewall, el estado del servicio de escucha y la ruta de respuesta.
:::

:::exam-lens Enfoque del examen
- Reconocer que el emparejamiento de VNet no es transitivo y requiere espacios de direcciones que no se superpongan.
- Elegir la configuración de transitividad de puerta de enlace cuando una spoke debe usar la puerta de enlace de un par.
- Usar UDR para seleccionar el siguiente salto del tráfico de una subred e identificar dónde debe asociarse la tabla de rutas.
- Distinguir el emparejamiento directo del encadenamiento de servicios a través de un NVA.
- Elegir diagnósticos de Network Watcher según si la pregunta trata sobre el filtrado de NSG, el siguiente salto seleccionado o la conectividad de extremo a extremo.
:::

## Resumen

- El emparejamiento crea conectividad privada directa, pero no proporciona tránsito automático a través de un hub.
- La transitividad de puerta de enlace comparte conectividad de puerta de enlace mediante configuraciones explícitas de emparejamiento.
- Las UDR cambian el siguiente salto del tráfico de una subred cuando se asocia su tabla de rutas.
- El enrutamiento de NVA requiere reenvío, directivas y una ruta de retorno válida.
- Las herramientas de Network Watcher responden a preguntas de diagnóstico distintas. Use el resultado que corresponda a la capa sospechada.
