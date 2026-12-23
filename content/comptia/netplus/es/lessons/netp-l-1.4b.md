---
id: netp-l-1.4b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.4]
lang: es
title: "Protocolos de servicio y tipos de tráfico"
summary: "Protocolos de directorio, archivos, correo, acceso remoto y bases de datos en contexto, y los tipos de tráfico unicast, multicast, broadcast y anycast."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol (IETF)"
    checked: 2026-11-23
    expect: ["lease"]
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc5424
    title: "RFC 5424, The Syslog Protocol (IETF)"
    checked: 2026-11-23
    expect: ["severity"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Tormenta de broadcast causada por transmisión de video multicast mal configurada
Llegan tres incidencias en una misma mañana. Un portátil nuevo no encuentra una impresora que sigue funcionando en el portátil antiguo. Un flujo de vídeo hacia una sala de formación envía los mismos datos a 40 receptores y satura el conmutador de acceso. Los servidores de nombres de un proveedor de DNS responden desde distintos centros de datos según dónde estén los usuarios. Las causas son tipos de tráfico distintos: un descubrimiento broadcast que se detiene en un router, un multicast que se inunda porque nadie lo gestiona, y el enrutamiento anycast. Esta lección sitúa los servicios en sus protocolos y explica los cuatro tipos de tráfico.
:::

## Comparar tráfico unicast, broadcast, multicast y anycast

### Tipos de tráfico

| Tipo | Se envía a | Ejemplos | Notas |
|---|---|---|---|
| Unicast | Un host concreto | Navegación web, SSH | La mayor parte del tráfico |
| Broadcast | Todos los hosts de la red local | Petición ARP, DHCP discover | Solo IPv4. IPv6 no tiene broadcast. Se detiene en los routers |
| Multicast | Un grupo de hosts interesados | Distribución de vídeo, hellos de protocolos de enrutamiento | IPv4 `224.0.0.0/4`, IPv6 `ff00::/8` |
| Anycast | El más cercano de varios hosts que comparten una dirección | Resolutores DNS públicos, CDN | El enrutamiento elige la instancia más cercana |

La dirección broadcast de Ethernet es `ff:ff:ff:ff:ff:ff`. Un grupo multicast como `224.0.0.5` (todos los routers OSPF) se asocia a una MAC que empieza por `01:00:5e`. Los conmutadores inundan el multicast por todos sus puertos salvo que **IGMP snooping** les permita reenviarlo solo a los puertos con receptores interesados. IPv6 usa multicast de forma intensiva, por ejemplo `ff02::1` para todos los nodos y `ff02::2` para todos los routers, y la RFC 4291 define los ámbitos multicast y de enlace local.

### Protocolos de servicio en contexto

**Direccionamiento y nombres**
- **DHCP** (UDP 67/68) asigna durante un periodo una dirección, máscara, puerta de enlace y servidor DNS (RFC 2131). La secuencia es Discover, Offer, Request, Acknowledge (DORA).
- **DNS** (UDP/TCP 53) resuelve nombres a direcciones.
- **NTP** (UDP 123) distribuye la hora.

**Acceso remoto y archivos**
- **SSH** (TCP 22) para shell segura, con SFTP y SCP funcionando sobre él.
- **Telnet** (TCP 23) y **FTP** (TCP 20, 21) envían las credenciales en texto plano.
- **RDP** (TCP 3389) para el escritorio remoto de Windows.
- **SMB** (TCP 445) para compartir archivos e impresoras en Windows. **NFS** (TCP/UDP 2049) para recursos compartidos de Unix.
- **TFTP** (UDP 69) para arrancar y cargar firmware sin autenticación.

**Correo**
- **SMTP** (25, o 587 para envío) envía. **POP3** (110) descarga y normalmente borra. **IMAP** (143) mantiene el correo en el servidor y sincroniza las carpetas. Las versiones seguras usan 465 o 587 con TLS, 995 y 993.

**Directorio y autenticación**
- **LDAP** (389) consulta un directorio y **LDAPS** (636) lo cifra. **Kerberos** (88) proporciona autenticación basada en tickets. **RADIUS** (UDP 1812/1813) y **TACACS+** (TCP 49) autentican a administradores y al acceso a la red.

**Gestión y registro**
- **SNMP** (UDP 161 para sondeo, 162 para traps) monitoriza dispositivos. **Syslog** (UDP 514) reenvía registros, con niveles de gravedad de 0 (emergencia) a 7 (depuración) según la RFC 5424.

**Voz y tiempo real**
- **SIP** (5060/5061) establece las llamadas, **RTP** transporta el audio y el vídeo. Ambos son sensibles al jitter.

### Puertos de bases de datos comunes
Microsoft SQL Server 1433, Oracle 1521, MySQL 3306, PostgreSQL 5432.

### Servicios de capa 3 y descubrimiento
ICMP proporciona diagnóstico (echo request y echo reply, destino inalcanzable, tiempo excedido). ARP asocia IPv4 con MAC. En IPv6, Neighbor Discovery (ICMPv6) sustituye a ARP y además anuncia los routers.

## Relacionar protocolos de servicio empresarial con patrones de tráfico

**Incidencia 1: la impresora.** El portátil antiguo descubre la impresora mediante un protocolo basado en broadcast (como la búsqueda de nombres NetBIOS o multicast mDNS). El portátil nuevo está en otra VLAN. Los broadcasts y el multicast de enlace local no cruzan el router, así que el descubrimiento falla. La solución es usar la IP o el nombre DNS de la impresora, o configurar un relé de descubrimiento.

```
C:\> arp -a
Interface: 10.10.10.55 --- 0x7
  Internet Address      Physical Address      Type
  10.10.10.1            00-aa-bb-11-22-33     dynamic
  10.10.10.255          ff-ff-ff-ff-ff-ff     static
  224.0.0.22            01-00-5e-00-00-16     static
```

Las dos últimas líneas muestran la dirección de broadcast y un grupo multicast IGMP asociado al prefijo MAC `01-00-5e`.

**Incidencia 2: el flujo.** Enviar en unicast 4 Mbps a 40 receptores necesita 160 Mbps desde el emisor. El multicast solo necesita 4 Mbps desde el emisor, porque la red replica el flujo. Pero sin IGMP snooping el conmutador trata el multicast desconocido como broadcast y lo inunda por todos los puertos, incluidos los PC que no se habían suscrito. Activar el snooping y un consultor IGMP lo soluciona:

```
ip igmp snooping
ip igmp snooping vlan 40
show ip igmp snooping groups
Vlan  Group          Type  Ports
40    239.10.10.10   igmp  Gi1/0/12, Gi1/0/14
```

**Incidencia 3: anycast.** Varios centros de datos anuncian la misma dirección, por ejemplo `192.0.2.53`, desde distintas ubicaciones mediante BGP. El tráfico de cada usuario sigue la ruta más corta hacia una instancia cercana. Si un centro de datos cae, su anuncio se retira y los usuarios se desplazan automáticamente. Anycast sirve muy bien para intercambios cortos y sin estado, como DNS.

Una consulta con dig confirma la identidad del servidor que responde si el proveedor ofrece un nombre de diagnóstico, y `traceroute` muestra distintos últimos saltos desde distintas ciudades.

### Leer un intercambio DHCP

En un cliente que acaba de unirse a la red, los cuatro pasos DORA se ven así en una captura. Fíjese en que los dos primeros mensajes son broadcasts, porque el cliente todavía no tiene dirección:

```
1 0.0.0.0        > 255.255.255.255  DHCP Discover  (client MAC aa:bb:cc:00:11:22)
2 10.10.10.2     > 255.255.255.255  DHCP Offer     (offers 10.10.10.55, lease 8 hours)
3 0.0.0.0        > 255.255.255.255  DHCP Request   (asks for 10.10.10.55)
4 10.10.10.2     > 255.255.255.255  DHCP ACK       (gateway 10.10.10.1, DNS 10.10.10.2)
```

Si el servidor DHCP está en otra red, el router necesita un **relé DHCP** (`ip helper-address` en dispositivos estilo Cisco) que convierta el broadcast en unicast hacia el servidor. Sin él, los clientes de esa VLAN recurren a una dirección privada automática en `169.254.0.0/16` y no pueden llegar a nada fuera de su segmento.

### Elegir el tipo de tráfico

| Objetivo | Usa |
|---|---|
| Hablar con un solo host | Unicast |
| Descubrir hosts en un segmento | Broadcast (IPv4) o multicast (IPv6) |
| Enviar un flujo a muchos | Multicast |
| Llegar a la más cercana de muchas réplicas | Anycast |

Ante lentitud inalámbrica, revise protocolos ruidosos como mDNS, NetBIOS y SSDP consumiendo tiempo aire.

:::predict ¿Por qué IPv6 reemplaza los broadcasts de IPv4 por grupos multicast?
Multicast entrega paquetes solo a nodos suscritos en vez de interrumpir a cada host de la subred.
:::

:::warning Evitar reenviar multicast sin control por enlaces WAN de bajo ancho de banda
- **Esperar broadcasts a través de VLAN.** Cada VLAN es un dominio de broadcast. Los routers detienen los broadcasts.
- **Multicast sin IGMP snooping.** Se comporta como broadcast en los conmutadores.
- **Buscar broadcast en IPv6.** IPv6 lo sustituyó por multicast.
- **Elegir POP3 para usuarios con varios dispositivos.** IMAP mantiene una única vista en todos los dispositivos.
- **Enviar credenciales por Telnet, FTP o HTTP.** Usa SSH, SFTP o FTPS, y HTTPS.
- **Tratar anycast como balanceo de carga para sesiones.** Un cambio de ruta a mitad de sesión puede mover una conexión TCP a otra instancia, así que anycast encaja con intercambios cortos y sin estado.
:::

:::exam-lens Distinguir tipos de entrega de tráfico y servicios de red
- Identifique unicast, broadcast, multicast y anycast a partir de una descripción y dé un ejemplo.
- Asocie un protocolo con su función y su puerto, incluidas las alternativas seguras.
- Explique qué hacen DHCP DORA, IGMP snooping y ARP.
- Predice si el descubrimiento broadcast o multicast funciona a través de VLAN y routers.
- Elija entre POP3 e IMAP, o entre RADIUS y TACACS+, a partir de un requisito.

Puntos clave:

- Unicast es uno a uno, broadcast uno a todos en el segmento, multicast uno a un grupo y anycast uno al más cercano.
- IPv6 usa multicast y no tiene broadcast.
- DHCP usa DORA, DNS resuelve nombres, NTP sincroniza la hora, SNMP monitoriza y syslog recoge registros.
- Los protocolos seguros (SSH, HTTPS, LDAPS, SNMPv3, IMAPS) sustituyen a los de texto plano.
- IGMP snooping evita que el multicast inunde todos los puertos del conmutador.
:::
