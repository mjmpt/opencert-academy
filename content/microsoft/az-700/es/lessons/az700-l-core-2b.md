---
id: az700-l-core-2b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-core-2
lang: es
title: Diseñar Azure DNS Private Resolver para la resolución híbrida de nombres
summary: Usar puntos de conexión de entrada y salida, conjuntos de reglas de reenvío y vínculos de VNet para resolver espacios de nombres de Azure
  y locales en una red híbrida.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-overview
  title: Azure DNS Private Resolver overview (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - Azure DNS Private Resolver is a fully managed, highly available service
- url: https://learn.microsoft.com/en-us/azure/dns/dns-private-resolver-get-started-portal
  title: Create an Azure DNS Private Resolver (Microsoft Learn)
  checked: 2026-12-12
  expect:
  - walks you through the steps to create an Azure DNS Private Resolver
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
Un fabricante conecta su concentrador de Azure con dos centros de datos mediante ExpressRoute. El equipo de aplicaciones de Azure usa zonas DNS privadas, mientras que los centros de datos alojan zonas de fabricación y de directorio. Los administradores han estado manteniendo máquinas virtuales reenviadoras de DNS en cada región, y una actualización del servidor causó fallos intermitentes en la resolución. El equipo de red quiere un reenvío de DNS administrado con rutas claras en ambas direcciones.
:::

## Lo que debes saber

### Las dos direcciones del DNS híbrido

La resolución híbrida de nombres tiene dos direcciones de consulta distintas. Es posible que los clientes de Azure necesiten resolver nombres alojados localmente. Es posible que los clientes locales necesiten resolver nombres alojados en zonas DNS privadas de Azure. Un punto de conexión no resuelve automáticamente ambas direcciones. Azure DNS Private Resolver proporciona puntos de conexión y conjuntos de reglas administrados para que las consultas DNS atraviesen el límite entre Azure y la red local sin implementar máquinas virtuales reenviadoras de DNS.

Un punto de conexión de entrada proporciona una dirección accesible a la que los clientes DNS fuera de su red virtual pueden enviar consultas para la resolución DNS de Azure. Los resolutores locales pueden reenviar consultas de espacios de nombres privados seleccionados de Azure a este punto de conexión. El punto de conexión reside en una subred delegada para el servicio de resolución y tiene una dirección IP de esa subred. Los clientes siguen necesitando conectividad de red y reglas de firewall que permitan el tráfico DNS al punto de conexión.

Un punto de conexión de salida proporciona un origen para las consultas que Azure envía a servidores DNS externos conforme a las reglas de reenvío. Un conjunto de reglas de reenvío DNS contiene reglas específicas de dominio y las direcciones IP de los servidores DNS de destino. El conjunto de reglas se asocia a redes virtuales para que sus cargas de trabajo puedan usar el comportamiento de reenvío. Esta es la ruta que usan los clientes de Azure que necesitan resolver zonas corporativas alojadas en DNS local.

### VNet del servicio de resolución y ubicación de los puntos de conexión

El servicio de resolución está asociado a una VNet, y sus puntos de conexión se implementan en subredes delegadas. Planifica subredes dedicadas para los puntos de conexión de entrada y salida según los requisitos de implementación vigentes. No reutilices una subred que aloje cargas de trabajo no relacionadas. Antes de la implementación, confirma la delegación requerida, la disponibilidad de direcciones y las restricciones de subred en la documentación vigente de Azure DNS Private Resolver.

La VNet del servicio de resolución debe tener una ruta de red hacia los servidores DNS de destino y las redes de clientes que usan sus puntos de conexión. Esto puede hacerse mediante emparejamiento de VNet, VPN, ExpressRoute o una arquitectura de concentrador compatible. Un conjunto de reglas puede especificar los destinos DNS, pero no crea rutas ni permisos de firewall. Valida la accesibilidad de las direcciones y el tráfico DNS UDP y TCP a lo largo de la ruta real.

La dirección del punto de conexión de entrada del servicio de resolución debe tratarse como un destino DNS administrado para los clientes. Evita codificarla de forma fija en numerosas configuraciones individuales de máquinas virtuales cuando un resolutor local central puede reenviar las zonas pertinentes. El reenvío central simplifica la configuración de los clientes y facilita la auditoría de la ruta de consulta.

### Reglas y vínculos del conjunto de reglas

Una regla de reenvío asigna un sufijo de dominio a una o varias direcciones IP de servidores DNS. Por ejemplo, una regla para `corp.example` puede enviar las consultas de nombres bajo ese sufijo a los servidores DNS locales de la organización. La regla forma parte de un conjunto de reglas de reenvío asociado a un punto de conexión de salida. Luego, el conjunto de reglas se vincula a una o varias redes virtuales donde debe aplicarse el comportamiento de reenvío.

Las reglas se basan en sufijos. La regla coincidente más específica debe representar la ruta prevista para el espacio de nombres. Evita reglas superpuestas que envíen los mismos nombres a destinos distintos, a menos que se comprenda y se haya probado explícitamente el comportamiento de precedencia. Registra el dominio, los resolutores de destino, el equipo responsable y las redes virtuales vinculadas. Si se cambian los servidores de destino durante una migración del centro de datos, el registro permite ver el impacto de un cambio en el conjunto de reglas.

El vínculo del conjunto de reglas tiene un ámbito. Una VNet que no esté asociada al conjunto de reglas no lo usa solo por estar emparejada con una VNet vinculada. Vincula el conjunto de reglas a cada VNet cuyos clientes DNS de Azure necesiten el comportamiento de reenvío configurado, sujeto a las restricciones del servicio. Valida el funcionamiento desde una máquina virtual en cada VNet vinculada.

### Conectar la resolución de entrada con las zonas privadas

Para que los clientes locales resuelvan registros privados de Azure, sus servidores DNS reenvían el sufijo pertinente a la dirección IP del punto de conexión de entrada del servicio de resolución. El servicio puede resolver nombres mediante Azure DNS, incluidos los registros de zonas DNS privadas visibles para su VNet según el diseño de vínculos de zona. La zona DNS privada sigue necesitando registros correctos y los vínculos de VNet adecuados. El punto de conexión de entrada no crea una zona privada ni completa los registros que falten.

Para que los clientes de Azure resuelvan registros locales, asocia el conjunto de reglas de reenvío a la VNet y configura una regla para el sufijo corporativo que apunte a servidores DNS locales accesibles. Estas rutas de consulta se complementan. Un patrón habitual usa un punto de conexión de entrada en el concentrador para las consultas de la red local a Azure y un punto de conexión de salida junto con un conjunto de reglas para las consultas de Azure a la red local.

### Resiliencia y operaciones

El DNS suele ser una dependencia para el inicio de aplicaciones, la detección de servicios y la identidad. Implementa el servicio de resolución con la capacidad requerida para los puntos de conexión y una conectividad resiliente. Si hay varios centros de datos, configura como destinos servidores DNS accesibles mediante la topología de red prevista. Evita crear una dependencia única de una dirección del servicio de resolución accesible solo a través de un circuito o una ruta de firewall que pueda fallar.

Las comprobaciones operativas deben distinguir los tipos de fallo. Si el cliente no puede acceder a la IP del punto de conexión, revisa el enrutamiento y la directiva del firewall. Si llega al punto de conexión, pero recibe una respuesta sin resolver el nombre, revisa el vínculo de zona, el registro, el sufijo de la regla y el destino DNS. Si solo falla un radio, compara su asociación al conjunto de reglas y la ruta de red con las de un radio que funcione. Usa `nslookup` o `dig` desde clientes representativos y revisa la dirección del servidor que aparece en la salida.

Azure DNS Private Resolver es un servicio administrado, pero las dependencias de red siguen siendo responsabilidad del equipo de red: subredes de puntos de conexión, vínculos de VNet, propagación de rutas, emparejamientos, conectividad con los destinos DNS y estado de los servidores de destino. La supervisión debe incluir tanto los resultados de las consultas como el estado de la ruta de red subyacente.

### Comparar los enfoques de reenvío

| Patrón | Dirección de consulta | Punto de configuración | Uso habitual |
| --- | --- | --- | --- |
| Punto de conexión de entrada | De la red local a Azure DNS | El reenviador condicional local apunta a la IP de entrada | Resolver zonas privadas de Azure desde clientes de sucursales o centros de datos |
| Punto de conexión de salida y conjunto de reglas | De Azure a DNS local | La regla de dominio del conjunto apunta a servidores DNS corporativos; los vínculos de VNet asocian el conjunto de reglas | Resolver nombres de directorio o centros de datos desde cargas de trabajo de Azure |
| Máquina virtual reenviadora de DNS | Depende de la configuración de la máquina virtual | Sistema operativo y software DNS | Diseño de resolutor personalizado existente o funciones que el servicio administrado no cubre |

## Cómo funciona en la práctica

El fabricante implementa un DNS Private Resolver en la VNet del concentrador. Reserva una subred de entrada delegada y otra subred de salida delegada, después de confirmar los requisitos mínimos vigentes. El concentrador ya tiene rutas de ExpressRoute a dos servidores DNS de los centros de datos. La directiva de seguridad de red permite tráfico DNS desde el punto de conexión de salida a esos servidores de destino, y desde los centros de datos al punto de conexión de entrada.

El equipo crea un punto de conexión de salida y, a continuación, un conjunto de reglas de reenvío asociado a este. Añade una regla para `corp.example` que apunta a las direcciones de ambos servidores DNS de los centros de datos. El conjunto de reglas se vincula a la VNet del radio de aplicaciones. El vínculo de VNet es esencial: el emparejamiento por sí solo no aplicaría las reglas de reenvío DNS a los clientes DNS de Azure del radio.

Un flujo de trabajo representativo de Azure CLI usa comandos específicos de cada recurso. El conjunto exacto de parámetros puede variar a medida que evoluciona la CLI, por lo que los operadores primero consultan `az dns-resolver --help` para la versión instalada y usan los comandos de creación documentados. Una forma simplificada de crear el conjunto de reglas es:

```bash
az dns-resolver forwarding-ruleset create \
  --resource-group rg-network-hub \
  --name ruleset-corporate \
  --location eastus \
  --outbound-endpoints "[{id:/subscriptions/<subscription-id>/resourceGroups/rg-network-hub/providers/Microsoft.Network/dnsResolvers/dnsr-hub-east/outboundEndpoints/outbound-east}]"
```

Luego, el equipo crea una regla de reenvío para el sufijo corporativo, asocia el conjunto de reglas a la VNet del radio y comprueba los estados de aprovisionamiento de cada recurso. Como este servicio tiene varios recursos vinculados, implementar correctamente el servicio de resolución por sí solo no demuestra que funcione toda la ruta de consulta.

Para la ruta inversa, el administrador DNS local configura un reenviador condicional para el sufijo de la zona privada de Azure que apunta a la IP del punto de conexión de entrada. La zona DNS privada de Azure se vincula a la VNet del servicio de resolución de acuerdo con su diseño. El administrador prueba un registro privado desde un cliente local. Por separado, el ingeniero de aplicaciones de Azure prueba un registro corporativo desde una máquina virtual del radio vinculado. Ambas pruebas verifican la dirección devuelta y qué servidor respondió.

Durante una ventana de cambio controlada, el equipo compara los resultados de una consulta que se sabe que funciona con los de un nombre deliberadamente inexistente. La respuesta negativa prevista ayuda a distinguir un fallo de reenvío de un registro inexistente. El equipo registra la latencia, el servidor de destino y la VNet. Cuando el servidor DNS secundario del centro de datos no está disponible durante una prueba planificada, el equipo confirma que el servicio de resolución puede usar el otro destino accesible y que las búsquedas de nombres de la aplicación continúan.

:::predict Las VM reenviadoras regionales de DNS han causado fallos intermitentes de resolución, mientras que las cargas de trabajo de Azure y dos centros de datos necesitan resolver nombres privados en ambas direcciones. ¿Qué diseño administrado debería validar el equipo de red?

Valide Azure DNS Private Resolver en el hub con subredes delegadas independientes de entrada y salida, un punto de conexión de salida y un conjunto de reglas de reenvío para `corp.example` dirigido a los dos servidores DNS de los centros de datos. Vincule el conjunto de reglas a la red spoke de la aplicación y confirme que las rutas y las reglas de seguridad DNS permiten los flujos previstos. El emparejamiento por sí solo no aplica el conjunto de reglas de reenvío a la red spoke.
:::

:::warning Errores habituales
- Usar un punto de conexión de entrada para el reenvío de Azure a la red local. Los clientes de Azure necesitan un punto de conexión de salida y un conjunto de reglas de reenvío.
- Crear una regla de salida sin vincular su conjunto de reglas a la VNet del cliente. El emparejamiento no equivale a una asociación al conjunto de reglas.
- Reenviar un sufijo corporativo a un punto de conexión de entrada de Azure cuando los registros autoritativos solo existen en la red local. Elige servidores de destino que alojen la zona.
- Suponer que el punto de conexión de entrada crea o expone todos los registros DNS privados. Los vínculos de zona y los registros deben seguir siendo correctos.
- Olvidar las rutas o las reglas de firewall hacia los servidores DNS de destino. La configuración del servicio de resolución no proporciona conectividad de red.
- Probar solo desde el concentrador. Valida la resolución desde cada VNet y cada grupo de clientes que use el conjunto de reglas.
:::

:::exam-lens Enfoque del examen
- Elige puntos de conexión de entrada o salida según la dirección de la consulta.
- Sigue la relación entre el punto de conexión, el conjunto de reglas de reenvío, la regla, la asociación de VNet y el destino DNS.
- Distingue la asociación al conjunto de reglas del emparejamiento de VNet y de los vínculos de zonas privadas.
- Diagnostica los fallos de resolución y de conectividad teniendo en cuenta el cliente, el punto de conexión, la ruta, el conjunto de reglas y el servidor de destino.
- Diseña rutas de consulta tanto de Azure a la red local como de la red local a Azure cuando los requisitos exijan resolución bidireccional.
:::

## Resumen

- El DNS híbrido requiere planificar cada dirección de consulta por separado.
- Los puntos de conexión de entrada reciben consultas de clientes externos para la resolución DNS de Azure.
- Los puntos de conexión de salida y las reglas de reenvío envían consultas seleccionadas de Azure a servidores DNS externos.
- El conjunto de reglas de reenvío debe asociarse a cada VNet que necesite ese comportamiento.
- Los vínculos y registros de zonas DNS privadas siguen siendo necesarios para los nombres privados de Azure.
- Los puntos de conexión del servicio de resolución dependen de redes accesibles, servidores DNS de destino y tráfico DNS permitido.
