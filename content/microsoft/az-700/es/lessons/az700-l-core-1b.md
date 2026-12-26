---
id: az700-l-core-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-1
lang: es
title: Planificar subredes delegadas y recursos de IP pública
summary: Ajustar los límites de las subredes a los requisitos de los servicios de Azure, distinguir entre subredes compartidas y dedicadas, y
  planificar prefijos de IP pública y prefijos de direcciones personalizados.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/subnet-delegation-overview
  title: Subnet delegation overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - enables you to designate a specific subnet
- url: https://learn.microsoft.com/en-us/azure/virtual-network/ip-services/public-ip-address-prefix
  title: Public IP address prefixes (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - is a reserved range of public IP addresses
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
Un proveedor de atención médica está estandarizando los planes de subredes para una nueva región de Azure. Su equipo de plataforma quiere colocar un servicio de aplicación delegado, Private Endpoints, Azure Firewall y una Application Gateway en una sola subred grande para simplificar la administración de direcciones. El arquitecto de seguridad rechaza la propuesta porque la propiedad de los servicios y los requisitos de las políticas son distintos, y solicita un plan revisado que también admita listas de permitidos de salida estables.
:::

## Lo que necesitas saber

### Alcance de la guía de estudio para el direccionamiento IP

La guía de estudio de AZ-700 del 27 de julio de 2026 incluye la segmentación de red y los espacios de direcciones, la creación de VNet, las subredes para gateways, Private Endpoints, service endpoints, firewalls, Application Gateway, servicios de plataforma integrados con VNet y Azure Bastion. También menciona la delegación de subredes, las subredes compartidas o dedicadas, los prefijos de IP pública, los prefijos de direcciones IP personalizados, la creación de IP públicas y su asociación a recursos. Estas decisiones están relacionadas, pero cada una tiene una restricción distinta. Una subred no es intercambiable con otra solo porque su rango CIDR tenga espacio suficiente.

Crea un plan de direcciones que registre el propósito, propietario, prefijo, grupo de seguridad de red, tabla de rutas, delegación y condición de compartida o dedicada de cada subred. Un breve registro de diseño evita que un equipo posterior consuma direcciones que necesita un servicio administrado. También facilita la revisión cuando cambia la huella del servicio.

### Subredes delegadas

La delegación de subred otorga a un servicio de Azure designado permiso para crear recursos específicos del servicio en una subred. Es una asociación explícita entre una subred y un espacio de nombres de delegación de servicio. La delegación puede permitir que un servicio de plataforma aplique la configuración de red que necesita y puede limitar los demás recursos que se pueden colocar allí. Las operaciones de servicio admitidas y las restricciones exactas dependen del servicio. Consulta la documentación de redes actual del servicio antes de seleccionar un prefijo o agregar otros recursos.

La delegación no es lo mismo que un service endpoint. Un service endpoint extiende la identidad de una subred a un servicio de Azure compatible a través de la red troncal de Azure y permite que las reglas de red restrinjan ese servicio a las VNet seleccionadas. La delegación reserva una relación de subred para un servicio implementado en la VNet. Private Endpoint crea una NIC privada en tu VNet para una instancia de servicio específica. Estos mecanismos resuelven problemas distintos de ubicación y acceso a la red.

Algunos servicios integrados requieren una subred delegada dedicada. Otros admiten una subred compartida o imponen condiciones específicas para compartirla. Nunca deduzcas que una subred se puede compartir a partir de la capacidad genérica de colocar varios recursos en ella. Lee los requisitos específicos del servicio y comprueba si las políticas de red, las tablas de rutas, los NSG o la configuración de delegación son compatibles con los demás servicios que se alojarán allí.

### Límites de subredes dedicadas

Una subred dedicada separa los recursos cuyos requisitos de servicio o propietarios de cambios son distintos. Azure Firewall usa una subred con un nombre especial, AzureFirewallSubnet, y la implementación de Application Gateway requiere una subred para sus instancias. Azure Bastion usa AzureBastionSubnet. Los nombres específicos de estas subredes de servicio y sus tamaños mínimos deben consultarse en la documentación actual del servicio. No son simples etiquetas para cualquier rango disponible.

Una subred de gateway también es distinta de una subred de cargas de trabajo. Un gateway de red virtual se implementa en la subred llamada GatewaySubnet. No coloques allí cargas de trabajo no relacionadas. Reserva capacidad para el escalado del gateway y los cambios de SKU, y sigue los requisitos actuales para grupos de seguridad de red y tablas de rutas. Private Endpoints tienen sus propias direcciones de interfaz de red, por lo que al dimensionar su subred debes tener en cuenta la cantidad de endpoints y el crecimiento. Las políticas de red de Private Endpoint se pueden configurar en el ámbito de la subred, lo que afecta a la aplicación de los NSG y las tablas de rutas.

Las subredes compartidas reducen la cantidad de prefijos y pueden ser adecuadas cuando los servicios de Azure admiten explícitamente compartirlas y el modelo de seguridad es uniforme. Las subredes dedicadas simplifican la delegación, el control de rutas, la solución de problemas y la separación de la autoridad para realizar cambios. También consumen espacio de direcciones y pueden generar demasiados rangos pequeños. Elige según las restricciones documentadas del servicio y los límites reales de las políticas, en lugar de aplicar una regla general.

### Prefijos de IP pública

Un Public IP Prefix es un rango contiguo reservado de direcciones públicas en una región de Azure. El prefijo permite asignar recursos de IP pública Standard estáticos desde un bloque conocido. Los recursos creados a partir del prefijo se pueden asignar a recursos de Azure compatibles en la misma región y suscripción. Cuando se elimina una IP pública individual del prefijo, vuelve al rango reservado para reutilizarse más adelante. El prefijo permanece reservado hasta que se elimina el recurso de prefijo.

Los tamaños de prefijo se especifican como longitudes CIDR. La documentación de Microsoft enumera tamaños IPv4 /28 (16 direcciones), /29 (8), /30 (4) y /31 (2), con tamaños IPv6 correspondientes. Elige el rango más pequeño que cubra la cantidad conocida de endpoints y el crecimiento planificado a corto plazo. El tamaño completo del prefijo cuenta para la cuota regional de IP públicas, incluso antes de crear direcciones individuales. No se puede cambiar el tamaño del prefijo después de crearlo, por lo que un cambio en la cantidad puede requerir otro prefijo y un plan de transición.

Un prefijo es útil cuando varios endpoints públicos deben pertenecer a un rango conocido, como un conjunto de direcciones de máquinas virtuales que un socio debe incluir en su lista de permitidos. No asigna automáticamente IP públicas a todos los recursos. Crea recursos de IP pública individuales a partir del prefijo y asócialos a recursos compatibles. Antes de la implementación, comprueba el SKU, la región, el comportamiento de las zonas de disponibilidad, el tipo de recurso y la cuota.

### Prefijos de direcciones IP personalizados

Un Custom IP Prefix, conocido comúnmente como traer tu propia IP (BYOIP), permite que una organización incorpore a Azure un rango IPv4 o IPv6 público de su propiedad. Es distinto de un Public IP Prefix propiedad de Azure. BYOIP requiere pasos de validación y aprovisionamiento. Microsoft debe verificar que controlas el rango de direcciones antes de anunciarlo desde Azure. El aprovisionamiento no es inmediato, así que debe formar parte de un plan de migración con una ventana de transición y un método de reversión.

Un prefijo personalizado puede conservar la reputación de las direcciones, las listas de permitidos de clientes existentes o un rango independiente del proveedor cuando las cargas de trabajo se migran a Azure. Su uso no implica que todos los servicios de Azure acepten una dirección de ese rango. Confirma el modelo de implementación y los tipos de recursos compatibles. Planifica el estado de origen y anuncio, y no migres una dirección hasta que el plan de enrutamiento externo y DNS esté listo.

### Comparación de opciones de subred y direcciones públicas

| Opción | Propósito principal | Comprobación de diseño |
| --- | --- | --- |
| Subred delegada | Alojar un servicio de plataforma de Azure compatible con su delegación | Espacio de nombres del servicio, prefijo mínimo, límites para compartir y de políticas |
| Subred de servicio dedicada | Aislar un gateway, firewall, Bastion o Application Gateway | Nombre de subred requerido, restricciones de tamaño, rutas y NSG |
| Subred compartida | Colocar servicios compatibles bajo un límite de políticas común | Compatibilidad explícita con el uso compartido y propiedad clara |
| Azure Public IP Prefix | Reservar un rango contiguo de direcciones públicas propiedad de Azure | La cuota se consume por el rango completo y el tamaño del prefijo es inmutable |
| Custom IP Prefix | Anunciar desde Azure el rango público propio de una organización | Validación de propiedad, estado de aprovisionamiento y compatibilidad del servicio |

## Cómo funciona en la práctica

El equipo de plataforma recibe un /20 aprobado para la VNet regional. Reserva prefijos separados para el gateway, el firewall, Application Gateway, Azure Bastion y Private Endpoints. El propietario del servicio confirma los nombres y tamaños actuales en la documentación de servicios de Microsoft. Una aplicación administrada recibe una subred delegada solo después de confirmar el espacio de nombres del proveedor y las reglas para compartirla. El registro de la subred especifica qué equipo puede cambiar su NSG y su tabla de rutas.

El equipo de salida tiene tres máquinas virtuales que necesitan direcciones públicas estables para la lista de permitidos de un socio. Más adelante prevé necesitar dos más. Elige un Public IP Prefix /29, que proporciona ocho direcciones, después de comprobar la cuota regional y que el tipo de recurso seleccionado admite direcciones de un prefijo. Luego, el equipo crea recursos de IP pública estáticos a partir del prefijo y los conecta a las NIC previstas. El rango completo de ocho direcciones del prefijo consume cuota, aunque hoy solo existan tres IP públicas individuales.

Un ejemplo de creación de prefijo con Azure CLI es:

```bash
az network public-ip prefix create \
  --resource-group rg-network-prod \
  --name pip-prefix-partner-egress \
  --location eastus \
  --length 29 \
  --sku Standard \
  --version IPv4
```

El comando crea el prefijo, no los recursos de IP pública individuales de las VM. El operador comprueba el estado de aprovisionamiento que devuelve el comando y luego crea los recursos de IP pública estáticos necesarios a partir del prefijo, usando los parámetros documentados de `public-ip create` compatibles con la versión instalada de Azure CLI. El operador asocia cada dirección a la NIC prevista de la VM solo después de la revisión de seguridad. Un prefijo no es por sí solo un diseño de NAT de salida, y una dirección pública de nivel de instancia puede no ser adecuada para un servicio que requiere SNAT de salida administrado.

Para BYOIP, el equipo no sustituye directamente el espacio de direcciones privadas de una VNet por su rango de direcciones existente. Confirma la propiedad del prefijo público y sigue el proceso de incorporación de Custom IP Prefix. El equipo espera a que se completen la validación y el aprovisionamiento antes de anunciar el rango desde Azure. Solo entonces implementa los recursos de IP pública compatibles y programa los cambios de DNS externo y firewall. Así evita un periodo en el que una dirección se haya retirado de un proveedor, pero aún no sea accesible desde el otro.

:::predict La VNet regional tiene un `/20` aprobado; tres VM necesitan una salida estable permitida por la lista de acceso del socio y hay otras dos previstas. ¿Qué debería verificar el responsable antes de elegir el prefijo de IP pública?

Confirme que un prefijo de IP pública `/29` proporciona ocho direcciones, verifique la cuota regional y la compatibilidad con direcciones derivadas del prefijo en el tipo de recurso elegido; después, reserve las subredes delegadas y de servicio por separado para los fines documentados. Registre qué equipo es responsable de los cambios en las directivas de subred y asocie únicamente los recursos de salida aprobados.
:::

:::warning Errores comunes
- Tratar la delegación, los service endpoints y Private Endpoints como sinónimos. Asocia cada requisito con el mecanismo de red pertinente.
- Colocar recursos no relacionados en una subred reservada para un servicio de Azure con nombre específico. Antes de la implementación, confirma la regla del servicio sobre el uso de una subred dedicada.
- Suponer que todos los servicios permiten compartir subredes. Comprueba los requisitos exactos del servicio y el límite de políticas previsto.
- Dimensionar un Public IP Prefix solo para las direcciones necesarias hoy. El tamaño del prefijo es fijo y su tamaño completo cuenta para la cuota.
- Suponer que un Public IP Prefix crea recursos de IP pública individuales. Crea y asocia las direcciones individuales por separado.
- Tratar BYOIP como un cambio inmediato de dirección. Completa la validación de propiedad y el aprovisionamiento de Azure antes de cambiar los anuncios externos.
:::

:::exam-lens Enfoque del examen
- Ajustar la subred, delegación y requisitos de uso dedicado o compartido de un servicio al escenario.
- Distinguir la delegación de subred de un service endpoint y un Private Endpoint.
- Reconocer cuándo conviene un rango público contiguo y conocido, y tener en cuenta la cuota según el tamaño del prefijo.
- Elegir entre Azure Public IP Prefix y Custom IP Prefix según quién sea propietario del rango público.
- Identificar la necesidad de asociar recursos de IP pública individuales a recursos compatibles después de crear el prefijo.
:::

## Resumen

- El objetivo de julio de 2026 cubre la planificación de subredes específicas de servicios y el ciclo de vida de los recursos de IP pública.
- La delegación es una relación de subred específica de un servicio, con restricciones definidas por el proveedor.
- Las subredes dedicadas pueden simplificar las políticas y satisfacer los requisitos del servicio; compartirlas depende de las condiciones aplicables.
- Azure Public IP Prefix reserva un rango fijo y carga su tamaño completo a la cuota.
- Custom IP Prefix incorpora a Azure un rango público propio tras su validación y aprovisionamiento.
- La creación del prefijo, la creación de IP públicas individuales y su asociación a recursos son acciones separadas.
