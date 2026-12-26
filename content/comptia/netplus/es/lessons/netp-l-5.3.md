---
id: netp-l-5.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.3]
lang: es
title: "Solución de problemas de servicios de red: direccionamiento, DHCP, DNS, enrutamiento y VLAN"
summary: "Cómo diagnosticar problemas comunes de servicio: conflictos de IP, máscaras y puertas de enlace incorrectas, agotamiento de DHCP y servidores no autorizados, fallos de DNS, errores en VLAN y troncales, bucles de enrutamiento y rutas faltantes, bloqueos por ACL y problemas de NTP."
origin: ai-draft
sources:
  - url: https://bind9.readthedocs.io/en/v9.20.19/manpages.html
    title: "ISC BIND 9 dig command reference"
    checked: 2026-12-23
    expect: ["dig", "timeout for a query"]
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/nslookup
    title: "nslookup (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["nslookup"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
    title: "ipconfig (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ipconfig"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Usuarios alcanzan IP internas pero no resuelven nombres de dominio
El técnico de TI de un hotel tiene cinco tickets abiertos en un mismo turno: un huésped dice "conectado, sin internet"; la impresora de recepción no responde desde que se unió una laptop nueva; los usuarios de la sala de conferencias reciben direcciones de un rango desconocido 192.168.0.x; la nueva VLAN para los televisores inteligentes no tiene conectividad alguna; y el personal remoto alcanza el sistema de reservas por IP, pero no por nombre. Cada ticket es un problema de servicio distinto. Esta lección explica cómo identificarlos rápidamente.
:::

## Aislar agotamiento DHCP, fallos DNS, gateway y problemas VLAN

### Problemas de direccionamiento

| Síntoma | Causa probable | Verificación |
|---|---|---|
| Dirección 169.254.x.x | DHCP inalcanzable | Servidor DHCP, relay, ámbito, VLAN |
| Alcanza hosts locales, pero no otras subredes | Puerta de enlace predeterminada incorrecta o faltante | `ipconfig`, puerta de enlace alcanzable |
| Algunos hosts locales inalcanzables | Máscara de subred incorrecta | Comparar la máscara con el plan de subredes |
| Conectividad intermitente, advertencias de "IP duplicada" | Conflicto de dirección IP | Tabla ARP, reservas DHCP, asignaciones estáticas |
| Dirección de un rango inesperado | Servidor DHCP no autorizado | DHCP snooping, localizar el dispositivo por MAC |
| Clientes nuevos no reciben dirección, los demás sí | Ámbito DHCP agotado | Uso del ámbito, tiempo de concesión |

### Problemas de DNS

- El nombre falla, pero la IP funciona: el servidor DNS es inalcanzable, se configuró un servidor DNS incorrecto, falta un registro o hay una caché obsoleta.
- Respuesta incorrecta: registro desactualizado, configuración de split-horizon incorrecta, envenenamiento de caché.
- Primer acceso lento: tiempos de espera en un servidor DNS primario caído antes de que responda el secundario.
- Herramientas: `nslookup`, `dig`, `ipconfig /flushdns`, revisar el TTL.

### Problemas de VLAN y conmutación

- Puerto en la **VLAN incorrecta** (puerto de acceso mal configurado): el dispositivo obtiene una dirección de otra subred o no obtiene ninguna.
- VLAN **ausente de la lista de permitidas** del troncal: los dispositivos de esa VLAN en un conmutador remoto no pueden alcanzar la puerta de enlace.
- **Discrepancia de VLAN nativa**: el tráfico se filtra entre VLAN y los conmutadores registran errores.
- VLAN no creada en un conmutador, o la SVI está apagada.
- **Spanning tree** bloquea el puerto equivocado después de un cambio de topología, lo que provoca una ruta subóptima.

### Problemas de enrutamiento

- **Ruta faltante**: el router no tiene camino hacia una subred; traceroute se detiene en ese router.
- **Bucle de enrutamiento**: traceroute muestra los mismos saltos repetidos hasta que el TTL expira.
- **Enrutamiento asimétrico**: el tráfico sale por una ruta y regresa por otra, lo que a menudo rompe los firewalls con estado.
- **Ruta predeterminada incorrecta** o falta una ruta de regreso desde el lado remoto.
- Los vecinos de enrutamiento dinámico no se forman (área no coincidente, temporizadores, autenticación).

### Otros problemas de servicio

- **Regla de ACL o de firewall** que bloquea un puerto: el ping funciona, pero la aplicación falla. Pruebe el puerto con `Test-NetConnection` o `nc`.
- **NTP**: una hora incorrecta rompe la autenticación Kerberos, los certificados y los registros.
- **Problemas de certificados**: los certificados vencidos o con nombres que no coinciden impiden que los servicios HTTPS funcionen.
- **Agotamiento del pool de NAT o PAT**: las nuevas sesiones de salida fallan en las horas de mayor carga.

### Secuencia de solución de problemas de servicios

Cuando un usuario dice "la red está caída", revisa los servicios en el orden en que los usa un cliente:

1. **Enlace**: ¿la interfaz está activa, a la velocidad correcta?
2. **Dirección**: ¿el cliente tiene una dirección en la subred correcta, con la máscara correcta? Una dirección APIPA o un rango inesperado apunta a DHCP.
3. **Puerta de enlace**: ¿el cliente puede hacer ping a su puerta de enlace predeterminada? Si no puede, revisa la VLAN, la SVI y ARP.
4. **Más allá de la puerta de enlace**: ¿puede alcanzar una IP de otra subred o de internet? Si no puede, revisa las rutas, las ACL y el NAT.
5. **Nombres**: ¿la resolución de nombres funciona y devuelve la dirección correcta? Si no, revise la configuración de DNS, los registros y las cachés.
6. **Aplicación**: ¿el puerto está abierto y el servicio responde? Pruebe el puerto y lea los registros de la aplicación.

El primer paso que falla indica qué servicio examinar. Escriba el resultado de cada paso en el ticket para que un escalamiento se base en hechos.

En este ticket simulado del hotel, `198.51.100.10` es un destino de prueba en otra subred y `10.10.20.53` es el resolvedor interno. Confirma la dirección IPv4 y el prefijo de la interfaz. Dos respuestas ICMP de la dirección numérica demuestran alcance a ese destino sin consultar DNS. A continuación, BIND `dig` consulta directamente el resolvedor indicado. Un tiempo de espera agotado significa que el equipo no recibió respuesta DNS. `NXDOMAIN` sería una respuesta del servidor que indica que el nombre no existe. Entrega al equipo de redes la dirección de destino, el resolvedor y el tiempo de espera para que revise el servicio y la ruta DNS.

```oca-lab
{
  "id": "netp-l-5-3-service-terminal",
  "type": "terminal",
  "title": "Aislar un fallo de servicio DHCP y DNS",
  "prompt": "Comprueba la asignación IPv4, el alcance por dirección IP y el resolvedor interno del equipo de prácticas.",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ipaddr",
      "prompt": "Muestra la dirección IPv4 de eth0 y compárala con la subred esperada 10.10.20.0/24.",
      "hint": "ip -4 addr show dev eth0",
      "accept": [
        "^ip \\-4 addr show dev eth0$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500 qdisc fq_codel state UP group default qlen 1000\n    inet 10.10.20.45/24 brd 10.10.20.255 scope global dynamic eth0\n       valid_lft 3540sec preferred_lft 3540sec",
      "success": "eth0 tiene la dirección 10.10.20.45/24 dentro de la subred esperada."
    },
    {
      "id": "pingip",
      "prompt": "Envía dos ping a la dirección IP numérica de prueba sin consultar el nombre.",
      "hint": "ping -n -c 2 198.51.100.10",
      "accept": [
        "^ping \\-n \\-c 2 198\\.51\\.100\\.10$"
      ],
      "output": "PING 198.51.100.10 (198.51.100.10) 56(84) bytes of data.\n64 bytes from 198.51.100.10: icmp_seq=1 ttl=60 time=12.4 ms\n64 bytes from 198.51.100.10: icmp_seq=2 ttl=60 time=12.8 ms\n\n--- 198.51.100.10 ping statistics ---\n2 packets transmitted, 2 received, 0% packet loss, time 1001ms\nrtt min/avg/max/mdev = 12.400/12.600/12.800/0.200 ms",
      "success": "Las dos consultas ICMP recibieron respuesta. El destino es accesible por IP.",
      "diagnostics": [
        {
          "match": "^ping \\-n \\-c 2 portal\\.example\\.com$",
          "why": "Falló la resolución del nombre antes de que ping comprobara el alcance. Usa la dirección IP numérica para aislar ICMP."
        }
      ]
    },
    {
      "id": "dig",
      "prompt": "Pide al resolvedor 10.10.20.53 el registro IPv4 de portal.example.com. Usa un intento con un segundo de espera.",
      "hint": "dig @10.10.20.53 portal.example.com A +time=1 +tries=1",
      "accept": [
        "^dig @10\\.10\\.20\\.53 portal\\.example\\.com A \\+time=1 \\+tries=1$"
      ],
      "output": ";; communications error to 10.10.20.53#53: timed out\n\n; <<>> DiG 9.20.24 <<>> @10.10.20.53 portal.example.com A +time=1 +tries=1\n; (1 server found)\n;; global options: +cmd\n;; no servers could be reached",
      "success": "No llegó respuesta del resolvedor indicado. Comprueba el servicio y la ruta DNS antes de cambiar la dirección del equipo."
    }
  ],
  "hostTitle": "hotel-frontdesk: Linux network diagnostics",
  "promptText": "netops@hotel-frontdesk$",
  "envBadge": "Linux / BIND dig",
  "welcome": "Estación Linux simulada. Las direcciones, el resolvedor y las salidas pertenecen a la red de prácticas del hotel.",
  "commands": {
    "ping -n -c 2 portal.example.com": "ping: portal.example.com: Temporary failure in name resolution"
  }
}
```

## Distinguir fallos de conectividad de fallos de resolución de nombres

El turno del técnico:

1. **Huésped: «sin internet»**: la laptop muestra `169.254.33.7`. Los demás huéspedes están bien. El ámbito DHCP de huéspedes muestra 250 de 250 direcciones arrendadas, con concesiones de 7 días. **Causa**: agotamiento del ámbito. **Solución**: reducir la concesión a 4 horas y ampliar el ámbito a /22.
2. **Impresora de recepción**: la laptop nueva se configuró con la IP estática de la impresora. `arp -a` en la puerta de enlace del conmutador muestra que la IP de la impresora alterna entre dos direcciones MAC. **Causa**: conflicto de IP. **Solución**: pasar la laptop a DHCP, asignar una reserva a la impresora y excluir esa dirección del ámbito.
3. **Sala de conferencias 192.168.0.x**: un huésped conectó un router de viaje. `show ip dhcp snooping binding` no muestra entradas porque DHCP snooping está desactivado en ese conmutador. **Solución**: retirar el router de viaje, activar DHCP snooping y marcar como confiable solo el enlace ascendente.
4. **VLAN de televisores inteligentes**: la VLAN existe en el conmutador de acceso, pero:

```
switch# show interfaces trunk
Port      Vlans allowed on trunk
Gi1/0/48  10,20,30
```

La VLAN 40 no está permitida en el troncal hacia el núcleo. **Solución**: `switchport trunk allowed vlan add 40`.

5. **Personal remoto por nombre**: en una laptop remota:

```
C:\> nslookup booking.hotel.example
Server:  dns.isp.example
*** dns.isp.example can't find booking.hotel.example: Non-existent domain
```

El perfil de VPN usa túnel dividido y no envía el servidor DNS interno. **Solución**: se actualizó el perfil de VPN para enviar los servidores DNS internos y el sufijo de dominio interno.

Cada solución se verifica con el usuario afectado, y el ticket anota la causa para la base de conocimiento.

Siga un orden repetible: confirme IP/máscara, gateway, ping externo por IP y finalmente consulta DNS con `dig` o `nslookup`.

:::predict Una portátil hace ping a `8.8.8.8` correctamente pero no resuelve `portal.example.com`. ¿Qué servicio revisa primero?
El enrutamiento y el gateway funcionan; inspeccione primero la configuración DNS, puerto 53 y registros.
:::

:::warning Evitar culpar al ISP cuando el ping a una IP numérica ya responde
- **Suponer que "sin internet" significa el enlace a internet.** Revisa primero la dirección del cliente.
- **Direcciones estáticas dentro de los rangos DHCP.** Aparecen conflictos. Exclúyalas o reserva la dirección.
- **Olvidar el troncal al agregar una VLAN.** La VLAN funciona solo en un conmutador.
- **Probar solo con ping.** ICMP puede pasar mientras el puerto de la aplicación está bloqueado. Pruebe el puerto.
- **Vaciar DNS solo en el cliente.** Los registros obsoletos pueden estar en el servidor o en una caché del resolvedor con un TTL largo.
- **Ignorar la ruta de regreso.** Una ruta que existe en un sentido no basta; revise ambas direcciones.
- **Cambiar varias configuraciones a la vez.** Cuando se editan al mismo tiempo una VLAN, una ruta y un registro DNS, no puede saber cuál arregló o rompió el servicio. Haga un solo cambio, pruébelo y luego siga.
:::

:::exam-lens Diagnosticar IP, DHCP, DNS, VLAN y gateway predeterminado
- Diagnostique direcciones APIPA, máscaras o puertas de enlace incorrectas, conflictos de IP, DHCP no autorizado y agotamiento de ámbitos.
- Diagnostique problemas de DNS: servidor incorrecto, registro faltante, caché obsoleta, DNS de túnel dividido.
- Diagnostique problemas de VLAN: VLAN de acceso incorrecta, listas permitidas del troncal, discrepancia de VLAN nativa.
- Diagnostique problemas de enrutamiento: rutas faltantes, bucles, caminos asimétricos.
- Reconoce problemas de ACL, NTP, certificados y agotamiento de NAT.

Puntos clave:

- Empiece por la configuración propia del cliente: dirección, máscara, puerta de enlace, DNS.
- Los problemas de DHCP se ven como direcciones APIPA, rangos extraños o ninguna dirección para los clientes nuevos.
- Los problemas de DNS se ven como "funciona por IP, no por nombre".
- Los problemas de VLAN suelen esconderse en la configuración del troncal.
- Los problemas de enrutamiento aparecen en traceroute; revise ambas direcciones.
:::
