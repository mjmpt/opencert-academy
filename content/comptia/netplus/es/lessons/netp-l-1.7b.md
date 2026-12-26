---
id: netp-l-1.7b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: es
title: "IPv4 en la práctica: NAT, planificación de subredes y direccionamiento IPv6"
summary: "Planificación práctica de direcciones con NAT y sumarización, y después los tipos de dirección IPv6, su notación y la autoconfiguración que espera el examen."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc4291
    title: "RFC 4291, IP Version 6 Addressing Architecture (IETF)"
    checked: 2026-11-23
    expect: ["link-local"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration (IETF)"
    checked: 2026-11-23
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc3022
    title: "RFC 3022, Traditional IP Network Address Translator (IETF)"
    checked: 2026-11-23
    expect: ["network address translator"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Una fusión empresarial provoca subredes RFC 1918 solapadas
A la empresa de la lección anterior le han dicho que su proveedor de Internet ya ofrece IPv6 y que un socio solo se conectará por IPv6. El ingeniero tiene que elaborar un plan IPv6 junto al diseño IPv4 existente, explicar por qué los hosts IPv4 siguen llegando a Internet con direcciones privadas y decidir cómo obtendrán sus direcciones IPv6 los hosts. Mientras tanto, un compañero pregunta por qué no se pueden unir dos oficinas de sucursal: ambas usan `192.168.1.0/24`.
:::

## Planificar VLSM, traducción NAT y direccionamiento IPv6

### NAT y PAT

La traducción de direcciones de red (RFC 3022) reescribe las direcciones de las cabeceras de los paquetes al cruzar un equipo de frontera, de modo que los hosts privados pueden usar un número menor de direcciones públicas.

| Tipo | Correspondencia | Uso |
|---|---|---|
| NAT estático | Una privada a una pública, permanente | Publicar un servidor interno |
| NAT dinámico | Privada a un grupo de direcciones públicas | Raro hoy en día |
| PAT (sobrecarga de NAT) | Muchas privadas a una pública, separadas por puerto | Casi todo el Internet de hogares y oficinas |
| Redirección de puertos | Puerto público a un host y puerto internos | Publicar un servicio detrás de PAT |

Una tabla de traducciones PAT podría verse así:

```
Router# show ip nat translations
Pro  Inside global         Inside local          Outside global
tcp  203.0.113.5:40001     192.168.10.37:51514   93.184.216.34:443
tcp  203.0.113.5:40002     192.168.10.40:49722   93.184.216.34:443
```

Los dos hosts internos aparecen como `203.0.113.5`, pero con puertos de origen distintos. NAT rompe el direccionamiento extremo a extremo real y complica los protocolos que incrustan direcciones, pero también oculta la estructura interna. Por sí solo no es un control de seguridad.

### Planificación y sumarización

- Los rangos privados solapados entre sedes o empresas fusionadas exigen renumerar o usar NAT entre ellas. Elija desde el principio partes distintas del espacio RFC 1918 para cada sede, por ejemplo `10.1.0.0/16` para la sede 1 y `10.2.0.0/16` para la sede 2.
- La **sumarización de rutas** (supernetting) representa varias subredes contiguas con un único prefijo. Las cuatro redes `192.168.4.0/24` a `192.168.7.0/24` se resumen en `192.168.4.0/22`, ya que los primeros 22 bits son comunes. Los resúmenes reducen las tablas de enrutamiento y ocultan la inestabilidad.
- Un **/31** se admite en enlaces punto a punto (RFC 3021), y un **/32** identifica un único host, como un loopback.
- Los **rangos de documentación** para ejemplos son `192.0.2.0/24`, `198.51.100.0/24` y `203.0.113.0/24`.

### Fundamentos de IPv6

IPv6 usa direcciones de 128 bits escritas como ocho grupos de cuatro dígitos hexadecimales, por ejemplo `2001:0db8:0000:0000:0000:ff00:0042:8329`. Se aplican dos reglas de acortamiento:

1. Los ceros a la izquierda de un grupo pueden omitirse: `2001:db8:0:0:0:ff00:42:8329`.
2. Una sola secuencia de grupos consecutivos con todos los ceros puede sustituirse por `::`, una sola vez: `2001:db8::ff00:42:8329`.

La longitud de prefijo de IPv6 funciona como CIDR, por ejemplo `2001:db8:1::/48`. Una subred LAN normal es una `/64`: 64 bits de prefijo de red y 64 bits de identificador de interfaz. No hay broadcast ni necesidad de ahorrar direcciones dentro de una subred.

### Tipos de dirección IPv6

| Tipo | Prefijo | Función |
|---|---|---|
| Unicast global | `2000::/3` | Enrutable en Internet |
| Local única (ULA) | `fc00::/7` (en uso como `fd00::/8`) | Privada, como RFC 1918 |
| Enlace local | `fe80::/10` | Válida solo en un enlace, siempre presente, usada para descubrimiento de vecinos y saltos siguientes de protocolos de enrutamiento |
| Loopback | `::1/128` | El propio host |
| No especificada | `::/128` | Todavía sin dirección |
| Multicast | `ff00::/8` | Uno a muchos, por ejemplo `ff02::1` para todos los nodos |
| Anycast | Asignada desde el espacio unicast | El más cercano de varios |

El prefijo de documentación es `2001:db8::/32`.

### Cómo obtienen direcciones IPv6 los hosts

- **SLAAC** (autoconfiguración de direcciones sin estado, RFC 4862): un router envía un Router Advertisement con un prefijo, y el host construye su propio identificador de interfaz, a partir de la dirección MAC (EUI-64) o de forma aleatoria para preservar la privacidad.
- **DHCPv6 con estado**: un servidor asigna direcciones y opciones.
- **DHCPv6 sin estado**: SLAAC para la dirección, DHCPv6 para opciones como el DNS.
- **Configuración estática** para servidores y routers.

Neighbor Discovery (que usa ICMPv6) sustituye a ARP: un Neighbor Solicitation pregunta "¿quién tiene esta dirección?" y un Neighbor Advertisement responde.

### Mecanismos de coexistencia

| Mecanismo | Idea |
|---|---|
| Doble pila (dual stack) | Los hosts ejecutan IPv4 e IPv6 a la vez |
| Túneles | Paquetes IPv6 encapsulados dentro de IPv4 a través de una ruta solo IPv4 |
| NAT64 / DNS64 | Clientes solo IPv6 llegan a servidores solo IPv4 |

```oca-lab
{
  "id": "netp-l-1-7b-subnet-28",
  "type": "subnet",
  "title": "Calcular un bloque VLSM /28 para servidores",
  "prompt": "Verifique los límites exactos de una pequeña subred DMZ de 14 hosts antes de actualizar NAT.",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cidr": "10.20.30.16/28",
  "questions": [
    {
      "field": "mask",
      "label": "Máscara de subred (decimal con puntos)",
      "answer": "255.255.255.240",
      "explain": "28 bits de red dejan 4 de host (bloque 16): 256 menos 16 = 240."
    },
    {
      "field": "first",
      "label": "Primera IP de host utilizable",
      "answer": "10.20.30.17",
      "explain": "Una dirección por encima del ID de red 10.20.30.16."
    },
    {
      "field": "last",
      "label": "Última IP de host utilizable",
      "answer": "10.20.30.30",
      "explain": "Una dirección por debajo del broadcast 10.20.30.31."
    },
    {
      "field": "broadcast",
      "label": "Dirección de broadcast",
      "answer": "10.20.30.31",
      "explain": "El siguiente bloque /28 inicia en .32."
    }
  ]
}
```

## Comparar rangos privados, PAT y estructura de prefijos IPv6

**Resolver el solapamiento.** Ambas sucursales usan `192.168.1.0/24`. La solución permanente es renumerar una sucursal como `192.168.2.0/24`. Si no es posible renumerar, la sede central puede ejecutar NAT entre ellas, de modo que la sucursal B aparezca como `10.99.2.0/24` para la sucursal A. El ingeniero elige renumerar y planifica una ventana de cambios.

**Mostrar IPv6 en un cliente.** Después de que el ISP delega `2001:db8:a100::/48`, el ingeniero asigna `2001:db8:a100:10::/64` a la VLAN del personal. Un host de esa VLAN muestra:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv6 Address. . . . . . . . . . . : 2001:db8:a100:10:5c3f:1b2a:9e44:7d10
   Temporary IPv6 Address. . . . . . : 2001:db8:a100:10:a1b2:c3d4:e5f6:0718
   Link-local IPv6 Address . . . . . : fe80::5c3f:1b2a:9e44:7d10%7
   Default Gateway . . . . . . . . . : fe80::1%7
```

Observaciones: la dirección global comparte el prefijo `/64`. La dirección temporal es una dirección de privacidad que cambia y es used for outgoing connections. The link-local address begins with `fe80` and the zone `%7` identifies the interface. The default gateway is a link-local address, which is normal.

On Linux:

```
$ ip -6 addr show dev eth0
inet6 2001:db8:a100:10:5c3f:1b2a:9e44:7d10/64 scope global dynamic mngtmpaddr
inet6 fe80::5c3f:1b2a:9e44:7d10/64 scope link
$ ping -6 -c 2 2001:db8:a100:10::1
```

**Comprobación de sumarización.** Las subredes `10.1.0.0/24`, `10.1.1.0/24`, `10.1.2.0/24` y `10.1.3.0/24` se convierten en `10.1.0.0/22`, porque 4 subredes de 256 direcciones suman 1024 direcciones, y 1024 corresponde a 10 bits de host, así que 32 menos 10 es /22. El router de la sucursal anuncia una ruta en lugar de cuatro.

### IPv4 e IPv6 comparados

| Característica | IPv4 | IPv6 |
|---|---|---|
| Longitud de dirección | 32 bits | 128 bits |
| Notación | Decimal con puntos | Hexadecimal, separada por dos puntos |
| Broadcast | Sí | No, multicast en su lugar |
| Resolución | ARP | Neighbor Discovery |
| Configuración | DHCP, estática | SLAAC, DHCPv6, estática |
| Cabecera | Variable, con checksum | Fija de 40 bytes, sin checksum |
| Necesidad de NAT | Alta | No necesaria |

Mantenga una herramienta IPAM única con cada bloque CIDR asignado, reservas y grupos NAT.

:::predict ¿Cuál es la representación comprimida válida más corta de `2001:0db8:0000:0000:0000:ff00:0042:8329`?
Al omitir ceros iniciales y comprimir la secuencia más larga de ceros queda `2001:db8::ff00:42:8329`.
:::

:::warning Evitar usar `::` dos veces dentro de la misma dirección IPv6
- **Usar `::` dos veces.** Solo puede aparecer una vez en una dirección.
- **Usar un prefijo distinto de /64 en una LAN.** SLAAC requiere /64.
- **Pensar que NAT es un cortafuegos.** Añade también un cortafuegos con estado en IPv6, ya que los hosts reciben direcciones globales.
- **Olvidar que las direcciones de enlace local necesitan zona.** En un host con varias interfaces, indique la interfaz (`%7`, `%eth0`).
- **Desactivar IPv6 para "arreglar" un problema.** Puede romper funciones y oculta el fallo real. Diagnostíquelo como corresponde.
- **Solapar rangos de sucursales.** Mantenga un registro de gestión de direcciones IP (IPAM) de cada prefijo asignado.
:::

:::exam-lens Aplicar dimensionamiento VLSM, NAT/PAT y notación IPv6
- Identifique un tipo de dirección IPv6 a partir de su prefijo.
- Acorte o expanda una dirección IPv6 correctamente.
- Explique SLAAC, DHCPv6 y el papel de los Router Advertisements.
- Distingue NAT estático, NAT dinámico y PAT.
- Resume subredes contiguas y reconoce la doble pila, los túneles y NAT64.

Puntos clave:

- PAT permite que muchos hosts privados compartan una dirección pública usando puertos de origen distintos.
- Resumir subredes contiguas da tablas de enrutamiento más pequeñas.
- IPv6 tiene direcciones de 128 bits, no tiene broadcast y usa /64 como subred normal.
- Los tipos de dirección que hay que conocer son enlace local, local única y unicast global.
- Los hosts se configuran con SLAAC o DHCPv6, y Neighbor Discovery sustituye a ARP.
:::
