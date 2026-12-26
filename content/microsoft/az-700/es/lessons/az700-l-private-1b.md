---
id: az700-l-private-1b
exam: az-700
exam_version: Skills measured as of July 27, 2026
objective_ids:
- az700-private-1
lang: es
title: Integrar puntos de conexión privados con DNS y redes híbridas
summary: Planificar DNS privado, reenvío del resolver, rutas y acceso desde las instalaciones a puntos de conexión privados, conservando los nombres
  de host del servicio.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-dns
  title: Azure Private Endpoint DNS configuration (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - correctly configure your DNS settings to resolve the private endpoint IP address
  - A private DNS zone can be linked to your virtual network
  - DNS resolution and access control are independent
- url: https://learn.microsoft.com/en-us/azure/private-link/private-endpoint-overview
  title: What is a private endpoint? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - network interface that uses a private IP address
  - connections can be established in a single direction only
  - On-premises environments that use VPN or Express Route
- url: https://learn.microsoft.com/en-us/azure/private-link/private-link-overview
  title: What is Azure Private Link? (Microsoft Learn)
  checked: '2026-12-13'
  expect:
  - Azure Private Link enables you to access Azure PaaS Services
  - the service travels the Microsoft backbone network
  - Access services running in Azure from on-premises over ExpressRoute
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
Un fabricante tiene un punto de conexión privado para una cuenta de Azure Storage en su VNet de producción. Un sistema de compilación local llega a Azure a través del emparejamiento privado de ExpressRoute, pero el nombre de host del almacenamiento sigue resolviéndose en una dirección pública desde la red de compilación. El equipo de seguridad bloquea el acceso público, por lo que las compilaciones fallan a pesar de que la conectividad de la VNet funciona. Debe corregir la resolución DNS y verificar la ruta completa desde las instalaciones sin cambiar las cadenas de conexión de la aplicación.
:::

## Lo que debe saber

### La conectividad de los puntos de conexión privados tiene dos planos

El punto de conexión crea una interfaz IP privada en una subred y se conecta a un servicio de Azure compatible o a un servicio de Private Link. La ruta de red transporta los paquetes hasta esa dirección. DNS indica al cliente qué dirección debe usar para el nombre de host del servicio. Ambos deben estar configurados correctamente. Un cliente puede tener una ruta válida a la IP privada y aun así fallar porque resuelve la dirección pública del servicio. A la inversa, DNS puede devolver la dirección privada, pero una ruta ausente o una ruta de red bloqueada puede impedir la conexión.

En muchos servicios de Azure, las aplicaciones siguen usando el mismo FQDN público del servicio. El DNS público devuelve una cadena CNAME, y una zona DNS privada sustituye la resolución dentro de las redes virtuales vinculadas para que la cadena se resuelva en la dirección del punto de conexión privado. Esto conserva las cadenas de conexión de la aplicación y la validación del nombre de host TLS. No sustituya el nombre de host del servicio por una IP en la configuración de la aplicación. El certificado del servicio se emite para el nombre de host, no para la dirección privada.

La zona DNS privada debe usar el nombre de zona específico del servicio documentado por Microsoft. Un grupo de zonas en el punto de conexión privado puede mantener alineadas la asociación del punto de conexión y el registro DNS. Vincular la zona a una VNet permite que los clientes que usan la resolución DNS de Azure de esa VNet reciban el registro privado. La NIC del punto de conexión contiene los datos de FQDN y dirección privada necesarios para comprobar el registro. Una entrada en el archivo hosts es útil para una prueba acotada, pero no constituye un diseño DNS de producción.

### Planificar DNS para clientes híbridos

Los clientes locales no consultan automáticamente una zona DNS privada de Azure. La consulta DNS debe llegar a una ruta de resolución capaz de responder desde la zona de Azure vinculada. Una opción usa Azure DNS Private Resolver con un punto de conexión de entrada en una VNet accesible a través de VPN o ExpressRoute. El DNS local reenvía condicionalmente el sufijo DNS privado del servicio a la IP de entrada del resolver. Otro diseño compatible utiliza servidores DNS en Azure capaces de resolver la zona privada. La arquitectura debe incluir tanto la ruta de consulta como la ruta de datos.

Mantenga el reenvío específico. Un reenviador condicional para la zona de Private Link del servicio debe apuntar al resolver de Azure que puede ver la zona vinculada. No reenvíe todas las consultas DNS públicas a un resolver aislado, a menos que la arquitectura DNS admita explícitamente la recursión y la resolución pública. Evite sustituir una zona pública que siga siendo necesaria para otros puntos de conexión sin un plan para reenviar esos registros. Una sustitución amplia puede impedir que clientes no relacionados resuelvan correctamente el servicio.

La resolución DNS y la autorización son independientes. Una consulta pública puede revelar un CNAME hacia un espacio de nombres de Private Link, pero no revela la dirección del punto de conexión privado ni concede acceso al servicio. El servicio puede rechazar una conexión porque el acceso a la red pública está deshabilitado, un firewall excluye al cliente, un punto de conexión privado no está aprobado o la identidad de la aplicación carece de permisos. Diagnostique la capa que falló en lugar de tratar DNS como un control de acceso.

### Ruta de red desde las instalaciones

Para el acceso híbrido, la red del cliente necesita una ruta a la IP del punto de conexión privado a través de la VNet conectada de Azure. VPN o ExpressRoute proporciona el transporte, mientras que los anuncios de rutas, las rutas definidas por el usuario y la política del firewall determinan la accesibilidad. Las VNets emparejadas pueden proporcionar tránsito solo cuando el diseño lo admite; el emparejamiento no proporciona automáticamente tránsito arbitrario a través de otra VNet. Confirme la ruta efectiva desde la red del cliente y confirme que la política de seguridad permite el destino y el puerto del servicio.

Un punto de conexión privado usa una IP de una subred de su VNet. Planifique que el rango de direcciones sea accesible y no se superponga con las redes locales. Si existen varios puntos de conexión, mantenga sus direcciones dentro del prefijo de VNet anunciado y asegúrese de que el enrutamiento no envíe el destino a otro sitio. Una prueba de conexión desde una VM de Azure en la misma VNet no demuestra que un cliente local tenga la misma ruta o respuesta DNS.

Deben comprenderse las políticas de los puntos de conexión privados y los controles de red de la subred y el servicio de destino. El punto de conexión proporciona conectividad privada, pero también importan la configuración de acceso a la red del servicio y la aprobación de la conexión del punto de conexión. Un punto de conexión público deshabilitado puede coexistir con un acceso privado correcto una vez configurados correctamente el punto de conexión privado, DNS, la ruta y la autorización de la aplicación.

### Solucionar problemas por capas

Empiece con el FQDN exacto del servicio que utiliza la aplicación. Consúltelo desde el host local afectado y registre toda la cadena CNAME y la dirección final. Compare esa respuesta con la dirección de la NIC del punto de conexión privado. Si devuelve una dirección pública, revise el reenvío condicional, la accesibilidad del resolver, el estado del vínculo de la zona privada y el registro del grupo de zonas. No empiece por añadir una entrada estática al archivo hosts que oculte el problema subyacente del resolver.

Si el nombre se resuelve en una dirección privada, pruebe la ruta y el transporte. Confirme que la tabla de enrutamiento local incluye la subred del punto de conexión privado a través de la conexión con Azure. Compruebe los firewalls y los NSG cuando corresponda. Después pruebe el puerto del servicio de destino y revise el estado de conexión del punto de conexión. Por último, pruebe la autenticación y la autorización del servicio usando el nombre de host habitual. Esta secuencia separa los fallos de DNS, enrutamiento, aprobación del punto de conexión, política de red del servicio e identidad.

| Síntoma | Capa probable | Primera comprobación |
| --- | --- | --- |
| El host se resuelve en una IP pública | Reenvío DNS o vínculo de zona | Consultar desde el cliente afectado e inspeccionar el reenviador condicional |
| El host se resuelve en una IP privada, tiempo de espera | Ruta o filtrado de red | Ruta efectiva, ruta VPN o ExpressRoute y política del firewall |
| TCP conecta, pero el servicio deniega la solicitud | Aprobación del punto de conexión, política del servicio o identidad | Estado de conexión, firewall del servicio y permisos de la aplicación |
| El nombre TLS no coincide | La aplicación usó una IP o un nombre de host incorrecto | Restaurar el FQDN del servicio y verificar el nombre del certificado |
| La VM de Azure funciona, pero el acceso local falla | DNS o enrutamiento híbrido | Comparar la respuesta del resolver y la ruta desde las instalaciones |

## Cómo funciona en la práctica

El sistema de compilación se conecta a `stbuild01.blob.core.windows.net`. El punto de conexión privado está en la subred `snet-private` de `vnet-prod`. El punto de conexión tiene una dirección privada dentro de `10.50.8.0/24`. La zona DNS privada específica del servicio está vinculada a `vnet-prod`, y el grupo de zonas DNS del punto de conexión crea el registro esperado. La VM de Azure en esa VNet resuelve el nombre de host del almacenamiento en la dirección del punto de conexión privado.

El equipo de DNS implementa un punto de conexión de entrada de Azure DNS Private Resolver en una subred de resolver accesible. El equipo registra su IP privada y confirma que es accesible desde las instalaciones a través del emparejamiento privado de ExpressRoute. El DNS local agrega un reenviador condicional para el sufijo de Private Link correspondiente hacia ese punto de conexión de entrada. El equipo no reenvía todos los nombres de Internet a ese resolver. Después de la replicación, el host de compilación consulta el servidor DNS configurado y confirma que el resultado es la IP privada del punto de conexión.

El equipo de red comprueba que el prefijo de la subred del punto de conexión privado se anuncie o enrute de otro modo al centro de datos y que no se superponga con otro rango local. El firewall permite que la subred de compilación llegue al servicio de almacenamiento mediante el protocolo y el puerto documentados. La conexión del punto de conexión privado está aprobada, y la política de red de la cuenta de almacenamiento está configurada para el acceso privado previsto. La herramienta de compilación sigue usando el nombre de host original del almacenamiento, conservando la validación TLS.

La validación registra cada etapa:

```text
nslookup stbuild01.blob.core.windows.net
# Confirma que la respuesta final sea la dirección del punto de conexión privado.

tracert 10.50.8.12
# Confirma que la ruta entra en la ruta privada prevista de Azure.

curl -I https://stbuild01.blob.core.windows.net/
# Confirma que el servicio responde mediante el nombre de host y la directiva.
```

Los comandos son ejemplos de diagnóstico. La API de almacenamiento puede devolver una respuesta de autorización ante una solicitud no autenticada aunque DNS y el transporte funcionen. Esa respuesta es distinta de un tiempo de espera o un error de resolución de nombres. Registre el resolver, la dirección devuelta, el resultado de TCP, la aprobación del punto de conexión y el resultado de identidad de la aplicación en el ticket de cambio. Si DNS es correcto pero falla la ruta, contacte con el responsable de la ruta de red. Si el transporte funciona pero el servicio deniega el acceso, compruebe el firewall del servicio, el estado de conexión del punto de conexión y los permisos de identidad.

:::predict Un cliente híbrido puede enrutar a la subred del punto de conexión privado, pero `nslookup` del servicio de almacenamiento devuelve una dirección pública desde el resolvedor local. ¿Qué debería verificar a continuación el equipo de red?
Sigan la ruta DNS desde el cliente local, pasando por el resolvedor configurado y las reglas de reenvío, hasta los datos DNS privados de Azure. Confirmen que los registros de la zona privada y los vínculos del resolvedor sean visibles para ese cliente. Después, comparen la respuesta con una consulta desde la VNet conectada. Tener una ruta al punto de conexión privado no obliga al nombre del servicio a resolverse como privado. No codifiquen directamente la IP del punto de conexión en lugar de usar el diseño de resolución de nombres admitido.
:::

:::warning Errores habituales
- Suponer que una zona DNS privada de VNet es visible automáticamente para el DNS local. Configure un resolver accesible y el reenvío condicional.
- Codificar la IP privada de forma fija en una aplicación. Conserve el nombre de host del servicio para TLS y el enrutamiento del servicio.
- Tratar un CNAME público como prueba de que el tráfico usa la ruta pública del servicio. Siga toda la cadena de resolución e inspeccione la respuesta final.
- Tratar una resolución DNS correcta como autorización. Compruebe por separado la aprobación del punto de conexión, la política de red del servicio y la identidad.
- Probar solo desde una VM de Azure. Repita las pruebas de DNS y ruta desde la red real del cliente local.
- Sustituir una zona DNS pública activa por una privada sin tener en cuenta otros registros y clientes.
:::

:::exam-lens Enfoque del examen
- Planificar los vínculos de zonas DNS privadas y los grupos de zonas para resolver nombres de puntos de conexión.
- Conectar el DNS local a las zonas privadas de Azure mediante un resolver compatible y el reenvío condicional.
- Seguir la ruta desde el cliente híbrido hasta la dirección del punto de conexión privado a través de VPN o ExpressRoute.
- Distinguir los fallos de DNS, de ruta, de aprobación del punto de conexión, del firewall del servicio y las denegaciones de identidad.
- Conservar el FQDN del servicio para que TLS y el comportamiento de conexión de la aplicación sigan siendo válidos.
:::

## Resumen

- Un punto de conexión privado necesita tanto una ruta de red privada como una respuesta DNS correcta.
- Las zonas DNS privadas proporcionan la dirección privada mientras los clientes conservan el FQDN normal del servicio.
- Los clientes locales necesitan reenvío DNS a un resolver de Azure que pueda ver la zona vinculada.
- VPN o ExpressRoute, las rutas y la política del firewall transportan el tráfico hasta la subred del punto de conexión.
- La resolución de nombres no aprueba el punto de conexión ni autoriza el acceso a los datos.
