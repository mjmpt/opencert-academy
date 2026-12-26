---
id: az700-l-security-1
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-security-1
lang: es
title: Aplicar y solucionar problemas de los controles de seguridad de red de Azure
summary: Usa NSG y ASG para filtrar el tráfico de las cargas de trabajo, diagnostica las decisiones con la verificación de flujo IP y selecciona
  de forma adecuada las capacidades de seguridad de Bastion y VNet Manager.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/virtual-network/network-security-groups-overview
  title: Azure network security groups overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - A network security group contains security rules
  - lower numbers have higher priority
  - Rules are processed in priority order
- url: https://learn.microsoft.com/en-us/azure/virtual-network/application-security-groups
  title: Application security groups (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - network interfaces assigned to an application security group
  - group virtual machines and define network security policies based on those groups
- url: https://learn.microsoft.com/en-us/azure/network-watcher/diagnose-vm-network-traffic-filtering-problem
  title: Diagnose a virtual machine network traffic filtering problem (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Using the IP flow verify results, you determine the security rule
  - effective security rules for a network interface to determine
- url: https://learn.microsoft.com/en-us/azure/bastion/bastion-overview
  title: What is Azure Bastion? (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - supports all VMs in the virtual network using private IP addresses
  - your virtual machines don't need a public IP address
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-manage
  title: Manage Virtual Network Flow Logs (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - Create a flow log for your virtual network, subnet, or network interface
  - This flow log is saved in an Azure storage account
- url: https://learn.microsoft.com/en-us/azure/network-watcher/vnet-flow-logs-overview
  title: Virtual Network Flow Logs overview (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - log information about IP traffic flowing through a virtual network
  - Virtual network flow logs are a feature of Azure Network Watcher
- url: https://learn.microsoft.com/en-us/azure/virtual-network-manager/concept-security-admins
  title: Security admin rules in Azure Virtual Network Manager (Microsoft Learn)
  checked: 2026-12-13
  expect:
  - security admin rules have a higher priority than NSGs
  - are evaluated before NSG rules
  - traffic evaluation terminates after the security admin rule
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
Una empresa de software tiene tres niveles de aplicación distribuidos en varias redes virtuales de Azure. Una nueva implementación coloca máquinas virtuales web y de API en subredes distintas, y la comprobación de estado de la API falla después de un cambio en un grupo de seguridad de red. El equipo de seguridad también quiere que los administradores se conecten a máquinas Linux y Windows sin dejar abiertos puertos de administración públicos. Debes localizar la regla que bloquea el tráfico, corregir la directiva de tráfico y describir qué controles se aplican de forma local y central.
:::

## Lo que necesitas saber

### Los grupos de seguridad de red filtran los flujos

Un grupo de seguridad de red (NSG) contiene reglas de seguridad de entrada y salida. Una regla coincide con propiedades del tráfico como el origen, el destino, el protocolo, el rango de puertos, la dirección y la acción de acceso. La prioridad determina el orden de evaluación. Se evalúa primero la prioridad con el valor numérico más bajo. Cuando una regla coincidente determina la acción, las reglas posteriores no la anulan. Por tanto, es posible que nunca se aplique una regla de permiso específica ubicada después de una regla de denegación más amplia.

Azure proporciona reglas predeterminadas en un NSG. Las reglas personalizadas pueden tener precedencia sobre esas reglas predeterminadas si se evalúan primero por su prioridad. Revisa el conjunto de reglas efectivas en lugar de considerar solo las entradas personalizadas del recurso. Los NSG se pueden asociar a una subred y a una interfaz de red. Cuando se aplican ambos niveles, el tráfico debe superar los controles pertinentes en cada punto. Un permiso en un nivel no anula una denegación en otro nivel.

El comportamiento con estado es importante al analizar un flujo. Si se permite una conexión entrante, el tráfico de respuesta de esa conexión se gestiona como parte del flujo establecido. No deduzcas que cada dirección inversa requiere una regla de entrada amplia coincidente. Para conexiones nuevas iniciadas en la dirección inversa, evalúa por separado las reglas de esa dirección.

### Los grupos de seguridad de aplicaciones hacen que las reglas sigan los roles

Un grupo de seguridad de aplicaciones (ASG) permite hacer referencia a las interfaces de red de máquinas virtuales por rol de aplicación en las reglas de NSG. En lugar de repetir direcciones IP privadas que cambian en varias reglas, coloca las interfaces en grupos como `asg-web` y `asg-api`, y luego usa esos grupos como orígenes o destinos en las reglas compatibles. Una regla puede expresar que las cargas de trabajo web pueden acceder a las cargas de trabajo de API en el puerto de aplicación, mientras que el resto del tráfico entrante permanece denegado.

Los ASG no son firewalls por sí solos. Son referencias de agrupación que utilizan las reglas de NSG. Simplifican las directivas para cargas de trabajo que cambian o se escalan, pero las interfaces de red y las reglas deben seguir estando configuradas correctamente. Confirma que las interfaces estén asociadas a los ASG previstos y que la regla utilice la dirección y el puerto de destino correctos.

Para la implementación, crea el NSG, agrega las reglas de entrada o salida aprobadas y luego asocia el NSG a la subred o interfaz de red prevista. Agrega interfaces de red a un ASG solo si pertenecen a la misma red virtual que las interfaces existentes del grupo. Después, haz referencia al grupo en una regla de NSG. Comprueba tanto la asociación de la regla como la pertenencia de las interfaces. Una regla correctamente escrita no tiene efecto en una máquina virtual que está fuera de su ámbito o que no pertenece al ASG al que se hace referencia.

### Diagnostica antes de cambiar reglas

La verificación de flujo IP de Network Watcher evalúa un flujo específico, similar a una tupla de cinco elementos, según la configuración de seguridad de red efectiva de una máquina virtual. Indicas la dirección, el protocolo, las direcciones local y remota, y los puertos. El resultado señala si el tráfico probado está permitido o denegado e identifica la regla responsable. Es un diagnóstico puntual para la máquina virtual y el flujo indicados. No demuestra el estado de la aplicación, la resolución correcta de nombres ni que exista un proceso en escucha.

Las reglas de seguridad efectivas muestran las reglas aplicadas a una interfaz de red después de que Azure combina las asociaciones de NSG pertinentes y las reglas predeterminadas. Úsalas cuando necesites inspeccionar el conjunto completo de reglas. La solución de problemas de conexión de Network Watcher puede ayudar con un diagnóstico de conectividad más amplio. Para registrar el tráfico de forma continua, usa los registros de flujo de Virtual Network. Puedes seleccionar como destino una red virtual, una subred o una interfaz de red, y elegir una cuenta de Storage para los registros. El proveedor de recursos Microsoft.Insights debe estar registrado para habilitar el registro. Un registro de flujo proporciona datos sobre el tráfico de red e información de evaluación que ayudan a localizar flujos inesperados o denegados. Interpreta conjuntamente la hora, las direcciones de origen y destino, los puertos, el protocolo, la dirección y el contexto de la decisión. Usa el registro para investigar tendencias o confirmar el tráfico observado, no como sustituto de probar la decisión actual del NSG con la verificación de flujo IP.

El flujo de trabajo del portal es Network Watcher, Logs, Flow logs, Create. Selecciona Virtual network como tipo de registro, elige el destino, selecciona la cuenta de Storage, configura la retención cuando esté disponible, revisa y crea el registro. Los registros de flujo de NSG tienen prevista su retirada para el September 30, 2027. Microsoft documenta la migración a los registros de flujo de Virtual Network, por lo que los nuevos diseños deben usar la capacidad actual de registro de flujo de VNet cuando cumpla los requisitos de supervisión.

### Bastion cambia la ruta de acceso administrativo

Azure Bastion proporciona acceso a máquinas virtuales desde el navegador o mediante un cliente nativo, a través de sus direcciones IP privadas. El administrador se conecta al servicio Bastion, que llega a la máquina virtual de destino dentro de la red virtual. Así se evita asignar una IP pública a cada máquina virtual y exponer SSH o RDP directamente a Internet. El NSG y el enrutamiento de la máquina virtual deben seguir permitiendo el flujo de administración previsto desde Bastion hasta la máquina virtual. Bastion no elimina la necesidad de usar identidades con privilegios mínimos, autorización adecuada ni una configuración segura de las cargas de trabajo.

Mantén claros los roles: Bastion es un servicio de conectividad administrativa, no un equilibrador de carga de aplicaciones de uso general ni un sustituto de NSG. Proporciona una ruta de acceso controlada para los administradores. Usa NSG para gobernar los flujos de red y controles de identidad para decidir quién puede iniciar una sesión de Bastion.

### Las reglas de administración de seguridad de VNet Manager proporcionan una directiva central

Azure Virtual Network Manager puede aplicar reglas de administración de seguridad a través de grupos de red seleccionados. Estas reglas se evalúan antes que las reglas de NSG y admiten las acciones Allow, Always Allow y Deny. Deny detiene el flujo antes de la evaluación del NSG. Always Allow permite el flujo y detiene cualquier evaluación posterior del NSG. Allow pasa el tráfico a la evaluación del NSG, donde un NSG aún puede denegarlo. Su función es aplicar controles centrales en los ámbitos de red administrados. Los NSG siguen siendo útiles para el filtrado específico de cargas de trabajo. Si una regla central deniega un flujo, un permiso de NSG local no puede hacer que ese flujo tenga éxito.

| Necesidad | Control principal | Qué evalúa o proporciona | Pista para el diagnóstico |
| --- | --- | --- | --- |
| Permitir un puerto entre niveles de carga de trabajo | NSG, opcionalmente con ASG | Propiedades del flujo y grupos por rol de aplicación | La verificación de flujo IP identifica una regla coincidente |
| Evitar mantener listas de IP de máquinas virtuales en las reglas de los niveles | ASG a los que hacen referencia las reglas de NSG | Pertenencia de las interfaces de red a grupos de aplicaciones | Inspecciona la pertenencia al ASG y las reglas efectivas |
| Denegación central en redes virtuales administradas | Regla de administración de seguridad de VNet Manager | Directiva central antes de la evaluación del NSG | Revisa el ámbito y la acción de la regla de administración |
| Acceso administrativo seguro a una máquina virtual | Azure Bastion junto con los controles de red de la máquina virtual | Ruta de sesión a la dirección privada de la máquina virtual | Comprueba la configuración de Bastion y las reglas del lado de la máquina virtual |
| Inspeccionar las reglas aplicadas a la interfaz de una máquina virtual | Reglas de seguridad efectivas | Reglas combinadas de los NSG aplicables | Compara la lista efectiva con las asociaciones previstas |

## Cómo funciona en la práctica

Supongamos que `vm-web-01` en `10.20.1.4` debe llamar a `vm-api-01` en `10.20.2.5` por TCP 8443. La directiva del NSG debe permitir este flujo específico y denegar el resto del tráfico entrante no relacionado. Antes de editar, identifica si el NSG está en la subred de la API, en la NIC de la API o en ambas. Inspecciona las reglas efectivas de la NIC de la API y registra las reglas de administración de seguridad de VNet Manager que cubran su grupo de red.

En el portal, abre Network Watcher, elige IP flow verify, selecciona la máquina virtual de la API y su interfaz de red y, después, indica la dirección inbound, TCP, la IP local `10.20.2.5`, el puerto local `8443`, la IP remota `10.20.1.4` y el puerto de origen del cliente utilizado para la prueba. El resultado indica el nombre de la regla que permitió o denegó el flujo. Si muestra una regla de denegación, compara su prioridad y ámbito con el requisito aprobado de tráfico de web a API. No agregues un permiso amplio desde `VirtualNetwork` o `Internet` solo para que la prueba aparezca como correcta.

Una regla de NSG puede usar ASG para representar la relación entre niveles. Por ejemplo, una regla de entrada en el lado de la API puede establecer `asg-web` como origen y `asg-api` como destino, con TCP y el puerto de destino 8443. Las interfaces deben pertenecer a esos grupos. Si la regla utiliza direcciones explícitas, documenta cómo se mantendrán los cambios de dirección. Mantén una postura de denegación independiente para todos los demás orígenes, según la directiva de la organización.

Después del cambio de regla aprobado, vuelve a ejecutar la verificación de flujo IP para la misma tupla. Luego prueba la ruta real de la aplicación. Confirma que DNS resuelva el nombre de la API a la dirección prevista, que el proceso de API esté en escucha en 8443 y que los firewalls del host y la autorización de la aplicación permitan la solicitud. La verificación de flujo IP solo responde cuál es la evaluación de seguridad de red de Azure para los datos de entrada indicados. No demuestra que el servicio esté en buen estado.

Para una sesión de administración, implementa o utiliza Azure Bastion en el diseño de la red virtual de destino. Un usuario selecciona la máquina virtual y se conecta mediante Bastion usando la dirección privada de la máquina virtual. Elimina las IP públicas innecesarias y las reglas de administración directa desde Internet solo después de confirmar la ruta de Bastion y los requisitos de acceso operativo. Si VNet Manager aplica una regla de denegación permanente al flujo de administración, inspecciona esa directiva central antes de ajustar el NSG de la máquina virtual. Un cambio en un NSG local no puede anular una denegación central que se evalúa primero.

### Orden disciplinado para solucionar problemas

1. Confirma las direcciones de origen y destino, el protocolo, los puertos y la dirección del flujo de la aplicación que falla.
2. Ejecuta la verificación de flujo IP en la máquina virtual de destino y registra la regla y la acción indicadas.
3. Inspecciona las reglas de seguridad efectivas y las asociaciones de NSG de la subred y de la NIC.
4. Comprueba si se aplica una regla de administración de seguridad de VNet Manager antes de las reglas del NSG.
5. Cambia solo la regla que entra en conflicto con el requisito de comunicación aprobado.
6. Vuelve a probar el flujo exacto y luego valida DNS, el enrutamiento, el firewall del host, el proceso en escucha y la autorización de la aplicación.

Este orden vincula el diagnóstico con la conexión real. También evita agregar reglas para tráfico no relacionado o confundir una decisión de permiso de red con el buen estado de una aplicación.

:::predict IP flow verify indica que el flujo de la API está permitido por su NSG, pero el paquete no llega al servicio. La VNet pertenece a un grupo de redes con reglas de seguridad administradas centralmente. ¿Qué debería revisar el ingeniero antes de editar el NSG?
Revisen el alcance y la acción de la regla de administración de seguridad de VNet Manager que corresponda. Después, comparen las reglas de seguridad efectivas de la interfaz de la API con el flujo previsto. Una denegación central se evalúa antes que las reglas del NSG, por lo que un permiso local no puede anularla. Si la evaluación de seguridad permite el flujo, continúen con las comprobaciones de ruta, firewall del host, agente de escucha y aplicación. Conserven la tupla exacta y el resultado en vez de agregar una regla amplia al NSG.
:::

:::warning Errores habituales
- **Interpretar la prioridad al revés.** Los valores numéricos de prioridad más bajos de los NSG se evalúan primero. Comprueba el orden efectivo de las reglas antes de insertar una nueva.
- **Revisar solo un NSG.** Las asociaciones de subred y NIC pueden afectar al flujo. Revisa las reglas efectivas en la interfaz de destino.
- **Usar ASG como si fueran firewalls independientes.** Los ASG solo proporcionan referencias a grupos de aplicaciones para las reglas. Crea o actualiza las reglas de NSG que los usan.
- **Suponer que la verificación de flujo IP prueba la aplicación.** Comprueba la decisión de seguridad de Azure para el flujo indicado. Verifica DNS, el enrutamiento, el firewall del host y el estado del servicio por separado.
- **Abrir SSH o RDP a Internet por comodidad.** Prefiere Bastion o una ruta de administración privada aprobada y conserva solo los flujos necesarios.
- **Intentar anular una directiva central con un permiso de NSG.** Las reglas de administración de seguridad de VNet Manager se evalúan antes que los NSG. Revisa su ámbito y acción.
- **Diseñar nueva telemetría alrededor de registros de flujo de NSG que se retirarán.** Ten en cuenta la retirada anunciada para el September 30, 2027 y evalúa los registros de flujo de VNet para los nuevos diseños.
:::

:::exam-lens Enfoque del examen
- Determina qué regla de NSG coincide con un flujo según la dirección, las direcciones, el protocolo, el puerto y la prioridad.
- Usa ASG para expresar las relaciones entre cargas de trabajo sin codificar de forma fija la dirección de cada máquina virtual.
- Interpreta la verificación de flujo IP y las reglas de seguridad efectivas sin tratarlas como pruebas del estado de la aplicación.
- Selecciona Bastion para proporcionar acceso administrativo sin exponer directamente las máquinas virtuales a la administración pública.
- Reconoce que las reglas de administración de seguridad de VNet Manager se evalúan antes que las reglas de NSG.
- Ten en cuenta la retirada de los registros de flujo de NSG al seleccionar capacidades de supervisión.
:::

## Resumen

- Los NSG filtran los flujos de red entrantes y salientes con reglas priorizadas.
- Los ASG permiten que las reglas de NSG hagan referencia a interfaces de red por rol de aplicación.
- La verificación de flujo IP identifica la regla de permiso o denegación coincidente para un flujo probado.
- Las reglas efectivas muestran la directiva de NSG aplicada a una interfaz de red.
- Bastion proporciona conectividad administrativa a las direcciones privadas de las máquinas virtuales.
- Las reglas de administración de seguridad de VNet Manager se aplican de forma central antes que los NSG.
- Los registros de flujo de NSG tienen una fecha de retirada documentada de September 30, 2027.
