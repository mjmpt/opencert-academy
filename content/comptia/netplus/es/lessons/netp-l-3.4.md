---
id: netp-l-3.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-3.4]
lang: es
title: "Servicios de red IPv4 e IPv6: DHCP, DNS, NTP y asignación de direcciones"
summary: "Cómo implementar los servicios básicos de red: ámbitos DHCP, opciones, reservas y relé, SLAAC y DHCPv6, registros DNS, zonas y seguridad, y sincronización horaria con NTP."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2131
    title: "RFC 2131, Dynamic Host Configuration Protocol"
    checked: 2026-11-24
    expect: ["dynamic host configuration protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc4862
    title: "RFC 4862, IPv6 Stateless Address Autoconfiguration"
    checked: 2026-11-24
    expect: ["stateless address autoconfiguration"]
  - url: https://www.rfc-editor.org/rfc/rfc1035
    title: "RFC 1035, Domain names: implementation and specification"
    checked: 2026-11-24
    expect: ["domain names"]
  - url: https://www.rfc-editor.org/rfc/rfc5905
    title: "RFC 5905, Network Time Protocol Version 4"
    checked: 2026-11-24
    expect: ["network time protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc8415
    title: "RFC 8415, Dynamic Host Configuration Protocol for IPv6 (DHCPv6)"
    checked: 2026-11-24
    expect: ["dhcpv6"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Equipos de sucursal obtienen direcciones APIPA 169.254.x.x
Una empresa abre una nueva planta de oficinas con 150 usuarios, 40 teléfonos IP, 20 impresoras y una red Wi-Fi de invitados. El primer día, los portátiles nuevos obtienen direcciones del rango 169.254, los teléfonos no encuentran su servidor de llamadas, los usuarios de una VLAN no pueden resolver los nombres internos, y el controlador de dominio registra errores de autenticación porque los conmutadores muestran una hora incorrecta. Cada síntoma apunta a un servicio básico de red. El técnico debe configurar DHCP, DNS y NTP correctamente, tanto para IPv4 como para IPv6.
:::

## Operar DHCP DORA, registros DNS, NTP y SLAAC en IPv6

### DHCP para IPv4

El **Protocolo de Configuración Dinámica de Host (DHCP)** asigna la configuración IP de forma automática. El intercambio es **DORA**: **Discover** (el cliente envía un broadcast), **Offer** (el servidor propone una dirección), **Request** (el cliente la solicita) y **Acknowledge** (el servidor la confirma). Los clientes usan UDP 68 y los servidores UDP 67.

- Un **ámbito (scope)** es un rango de direcciones para una subred, con **exclusiones** para los dispositivos estáticos.
- Una **reserva** siempre da a un dispositivo (identificado por su dirección MAC) la misma dirección, útil para las impresoras.
- El **tiempo de concesión (lease)** controla cuánto tiempo conserva el cliente la dirección; los clientes la renuevan a mitad de la concesión. Las concesiones cortas van bien en redes de invitados; las largas, en oficinas estables.
- Las **opciones** entregan la configuración: puerta de enlace predeterminada (opción 3), servidores DNS (opción 6), nombre de dominio (opción 15), servidores NTP (opción 42), y opciones de fabricante como un servidor de llamadas o un servidor TFTP para teléfonos (por ejemplo la opción 150 en algunos sistemas telefónicos, o la opción 66).
- Un cliente que no puede llegar a un servidor DHCP se asigna una dirección **APIPA** (enlace local) en **169.254.0.0/16**, que solo funciona en el segmento local.

**Relé DHCP**: el Discover de DHCP es un broadcast y no cruza los routers. Un router o un conmutador de capa 3 con un **agente de relé** (a menudo configurado como dirección "IP helper") lo reenvía en unicast a un servidor DHCP central y le indica en qué subred se originó la solicitud.

### Asignación de direcciones IPv6

- **SLAAC** (autoconfiguración de direcciones sin estado): el router envía **Router Advertisements** con el prefijo; el host construye su propia dirección (con un identificador de interfaz aleatorio o basado en privacidad) y usa el router como puerta de enlace.
- **DHCPv6 sin estado**: SLAAC para la dirección, DHCPv6 para opciones adicionales como los servidores DNS.
- **DHCPv6 con estado**: el servidor asigna las direcciones, como DHCP para IPv4.
- Las banderas M y O de los Router Advertisements indican a los hosts qué método usar. Cada interfaz IPv6 tiene además una dirección de **enlace local** en **fe80::/10**.

### DNS

El **Sistema de Nombres de Dominio** asocia nombres con direcciones y mucho más, por los puertos UDP y TCP **53**.

| Registro | Finalidad |
|---|---|
| A / AAAA | Nombre a dirección IPv4 / IPv6 |
| CNAME | Alias a otro nombre |
| MX | Servidores de correo de un dominio |
| TXT | Texto, usado para SPF, DKIM y verificación de dominios |
| PTR | Dirección a nombre (búsqueda inversa) |
| NS | Servidores de nombres de una zona |
| SOA | Inicio de autoridad: número de serie de la zona y temporizadores |
| SRV | Ubicación de un servicio (host y puerto), usado por Active Directory y VoIP |

**Zonas**: zonas **directas** (nombres a direcciones) y **inversas** (direcciones a nombres). Un servidor **primario** guarda la copia editable; los servidores **secundarios** obtienen copias mediante **transferencia de zona**. Los resolutores **recursivos** buscan respuestas en nombre de los clientes; los servidores **autoritativos** responden por sus propias zonas. El **TTL** define cuánto tiempo se guardan en caché las respuestas. El **DNS de horizonte dividido (split-horizon)** da a los usuarios internos respuestas internas. Funciones de seguridad: **DNSSEC** firma los registros para que los resolutores comprueben su autenticidad; **DNS sobre HTTPS (DoH)** y **DNS sobre TLS (DoT, puerto 853)** cifran las consultas.

### NTP

El **Protocolo de Tiempo de Red (NTP, UDP 123)** sincroniza los relojes. El **estrato (stratum)** describe la distancia a un reloj de referencia: el estrato 0 es el reloj (GPS, atómico), los servidores de estrato 1 se conectan directamente a él, y así sucesivamente. La hora correcta importa para la autenticación (Kerberos rechaza diferencias de reloj grandes), la correlación de registros, los certificados y las tareas programadas. Use al menos dos o tres fuentes NTP internas que se sincronicen con servidores superiores de confianza; **NTS** (Network Time Security) añade autenticación.

### Gestión de direcciones IP

A medida que las redes crecen, las hojas de cálculo de direcciones quedan obsoletas. Una herramienta **IPAM** controla en un solo lugar las subredes, los ámbitos DHCP, las reservas y los registros DNS, a menudo integrándose con los servidores DHCP y DNS, y muestra qué direcciones están libres. Ayuda a evitar conflictos y acelera la planificación de nuevas VLAN.

```oca-walkthrough
{
  "id": "netp-l-3-4-dhcp-dora",
  "mode": "flow",
  "platform": "Flujo de concesión DHCPv4",
  "title": "Asignación de direcciones en cuatro pasos DHCP DORA",
  "caption": "Los clientes pasan de no tener IP a una configuración activa en cuatro paquetes.",
  "trademark": "Diagrama ilustrativo alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "nodes": [
    {
      "id": "disc",
      "label": "D: Discover",
      "sub": "Broadcast del cliente"
    },
    {
      "id": "off",
      "label": "O: Offer",
      "sub": "Oferta del servidor"
    },
    {
      "id": "req",
      "label": "R: Request",
      "sub": "Confirmación cliente"
    },
    {
      "id": "ack",
      "label": "A: Acknowledge",
      "sub": "Concesión activa"
    }
  ],
  "steps": [
    {
      "label": "1. DHCPDISCOVER",
      "note": "El cliente envía broadcast a 255.255.255.255 en UDP 67 (el relay reenvía por unicast).",
      "activeNodes": [
        "disc"
      ]
    },
    {
      "label": "2. DHCPOFFER",
      "note": "El servidor ofrece IP, máscara, duración y opciones en UDP 68.",
      "activeNodes": [
        "off"
      ]
    },
    {
      "label": "3. DHCPREQUEST",
      "note": "El cliente solicita formalmente la oferta seleccionada.",
      "activeNodes": [
        "req"
      ]
    },
    {
      "label": "4. DHCPACK",
      "note": "El servidor confirma la concesión junto con gateway y DNS.",
      "activeNodes": [
        "ack"
      ]
    }
  ]
}
```

## Implementar agentes de retransmisión e infraestructura de servicios redundante

El técnico configura los servicios para la nueva planta (VLAN 10 para usuarios, VLAN 20 para teléfonos, VLAN 30 para impresoras y VLAN 40 para invitados):

1. **Ámbitos DHCP** en el servidor central, uno por VLAN, con exclusiones para las primeras 20 direcciones. Concesiones de 8 días para usuarios y 4 horas para invitados. Reservas de impresoras por dirección MAC. Ámbito para teléfonos con la opción del servidor de llamadas.
2. **Agente de retransmisión** en el conmutador de capa 3, porque el servidor DHCP está en el centro de datos:

```
interface Vlan10
 ip address 10.10.10.1 255.255.255.0
 ip helper-address 10.0.5.10
interface Vlan20
 ip address 10.10.20.1 255.255.255.0
 ip helper-address 10.0.5.10
```

La falta del agente de retransmisión en la VLAN 10 causaba las direcciones 169.254.

3. **IPv6**: anuncios de router con el prefijo `2001:db8:10:10::/64`, la bandera O activada y DHCPv6 sin estado para entregar los servidores DNS.
4. **DNS**: zona interna `corp.example` con registros A y AAAA para los servidores, registros PTR en las zonas inversas y registros SRV creados por Active Directory. La VLAN de invitados usa únicamente resolutores públicos.
5. **NTP**: dos servidores NTP internos se sincronizan con fuentes públicas de estrato 1 y 2; todos los conmutadores y servidores los utilizan:

```
ntp server 10.0.5.20
ntp server 10.0.5.21
clock timezone UTC 0
```

Pruebas desde un cliente:

```
ipconfig /all          (dirección, puerta de enlace y DNS desde DHCP)
nslookup fileserver.corp.example
nslookup 10.0.5.30     (búsqueda inversa)
w32tm /query /status   (fuente de tiempo y desfase)
```

Configure agentes relay DHCP (`ip helper-address`) en routers remotos para reenviar solicitudes broadcast como unicast.

:::predict ¿Qué cuatro mensajes completan en orden una concesión DHCPv4 estándar?
Discover, Offer, Request y Acknowledge (DORA).
:::

:::warning Evitar crear grupos DHCP sin excluir IP estáticas de infraestructura
- **Sin relé DHCP en una VLAN nueva.** Los clientes recurren a direcciones APIPA. Configure la dirección helper.
- **Ámbitos que solapan direcciones estáticas.** Aparecen conflictos de direcciones. Excluye los rangos estáticos.
- **Registros PTR que faltan.** Algunas aplicaciones y registros dependen de las búsquedas inversas. Cree las zonas inversas.
- **TTL de DNS largos antes de una migración.** Los clientes conservan las direcciones antiguas durante horas. Baje los TTL con antelación.
- **Dispositivos sin NTP.** La autenticación falla y los registros no pueden correlacionarse. Apunte todo a las mismas fuentes de tiempo.
- **Servidores DHCP no autorizados.** Un router doméstico conectado reparte direcciones erróneas. Active DHCP snooping en los conmutadores.
:::

:::exam-lens Diagnosticar relays DHCP, tipos de registro DNS y asignación IPv6
- Configure ámbitos DHCP, exclusiones, reservas, tiempos de concesión, opciones y relé.
- Explique SLAAC, DHCPv6 con y sin estado, y el direccionamiento de enlace local.
- Elija tipos de registro DNS, tipos de zona y opciones de seguridad DNS (DNSSEC, DoH, DoT).
- Explique NTP, los niveles de estrato y por qué importa la sincronización horaria.
- Reconoce síntomas como las direcciones APIPA y los fallos de resolución de nombres.

Puntos clave:

- DHCP asigna la configuración IPv4 mediante DORA; los agentes de relé llevan las solicitudes a través de los routers.
- Los hosts IPv6 usan SLAAC, DHCPv6 sin estado o DHCPv6 con estado.
- Los registros DNS asocian nombres con direcciones y servicios; las zonas, los TTL y DNSSEC controlan el comportamiento y la confianza.
- NTP mantiene los relojes alineados para la autenticación, los registros y los certificados.
- Muchos problemas del primer día se deben a relés, registros o fuentes de tiempo que faltan.
:::
