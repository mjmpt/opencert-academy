---
id: netp-l-1.1b
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: es
title: "Modelo TCP/IP, encapsulamiento y formato en el cable"
summary: "Cómo se envuelven los datos al bajar por la pila, cómo se corresponde el modelo TCP/IP con OSI y qué contienen los encabezados de una trama capturada."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["fragment"]
  - url: https://www.rfc-editor.org/rfc/rfc768
    title: "RFC 768, User Datagram Protocol (IETF)"
    checked: 2026-11-23
    expect: ["datagram"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["handshake"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Una captura revela fragmentación MTU y banderas de reinicio
Un ingeniero de seguridad le pregunta a un técnico junior por qué una regla de firewall que bloquea el "puerto 445" también parece afectar el tráfico que el técnico creía que era "solo IP". El técnico abre una captura de paquetes y ve una trama Ethernet que contiene un paquete IPv4, que contiene un segmento TCP, que contiene un mensaje SMB. Para explicar el comportamiento del firewall, el técnico tiene que leer el anidamiento de afuera hacia adentro. Esta lección muestra cómo se construye ese anidamiento y cómo se relaciona el modelo TCP/IP con las siete capas de OSI.
:::

## Seguir la encapsulación en la pila TCP/IP de cuatro capas

### El modelo TCP/IP

TCP/IP se diseñó antes de que OSI estuviera terminado, y es lo que usa Internet. Suele mostrarse con cuatro capas (algunos libros dividen la inferior para tener cinco).

| Capa TCP/IP | Capas OSI que cubre | Ejemplos |
|---|---|---|
| Aplicación | 5, 6, 7 | HTTP, DNS, SMTP, SSH, DHCP |
| Transporte | 4 | TCP, UDP |
| Internet | 3 | IPv4, IPv6, ICMP |
| Enlace (acceso a la red) | 1, 2 | Ethernet, Wi-Fi, ARP |

Cuando una pregunta dice "capa de Internet", se refiere a la capa 3 de OSI. Cuando dice "capa de enlace", se refiere a las capas 1 y 2 juntas.

### Encapsulamiento

Cuando una aplicación envía datos, cada capa agrega su propio encabezado (y a veces un tráiler) alrededor de lo que recibió de la capa superior. Esto es el encapsulamiento.

1. La aplicación produce datos, por ejemplo una solicitud HTTP.
2. TCP agrega un encabezado con los puertos de origen y destino, un número de secuencia, un número de acuse de recibo, banderas y ventana. Los datos más el encabezado TCP forman un **segmento**.
3. IP agrega un encabezado con las direcciones IP de origen y destino, el TTL y el número de protocolo. El resultado es un **paquete**.
4. Ethernet agrega un encabezado con las direcciones MAC de destino y origen y un EtherType, y un tráiler con la secuencia de verificación de trama. El resultado es una **trama**.
5. La capa física envía la trama como **bits**.

El receptor hace el proceso inverso (desencapsulamiento): verifica el FCS, quita el encabezado Ethernet, lee el encabezado IP, lo quita, lee el encabezado TCP y entrega los datos a la aplicación del puerto correcto.

### Los encabezados que importan

**Trama Ethernet II**

| Campo | Tamaño | Función |
|---|---|---|
| MAC de destino | 6 bytes | Siguiente salto en el enlace local |
| MAC de origen | 6 bytes | Emisor de esta trama |
| EtherType | 2 bytes | Tipo de carga: 0x0800 IPv4, 0x86DD IPv6, 0x0806 ARP |
| Carga | De 46 a 1500 bytes | El paquete |
| FCS | 4 bytes | Detecta corrupción |

La carga máxima de Ethernet estándar es de 1500 bytes. Ese valor es la unidad máxima de transmisión (MTU).

**Encabezado IPv4** (RFC 791) tiene al menos 20 bytes. Campos que debe reconocer: versión, longitud del encabezado, DSCP/ECN (prioridad), longitud total, identificación, banderas y desplazamiento de fragmento (se usa cuando un paquete se divide), TTL, protocolo (1 ICMP, 6 TCP, 17 UDP), suma de verificación del encabezado, y dirección de origen y de destino.

**Encabezado TCP** (RFC 9293) tiene al menos 20 bytes: puerto de origen, puerto de destino, número de secuencia, número de acuse de recibo, banderas (SYN, ACK, FIN, RST, PSH, URG), tamaño de ventana y suma de verificación. **UDP** (RFC 768) tiene solo 8 bytes: puerto de origen, puerto de destino, longitud y suma de verificación.

### Las direcciones MAC cambian en cada salto, las IP no

Cuando un host envía un paquete a un destino de otra red, la dirección IP de destino se mantiene igual en todo el trayecto. La MAC de destino cambia en cada router: el host dirige la trama a la MAC de su puerta de enlace predeterminada, la puerta la vuelve a enmarcar para el siguiente enlace, y así sucesivamente. Por eso un switch solo necesita aprender las MAC locales, y un router solo necesita conocer las redes.

### Fragmentación y MTU

Si un paquete es más grande que la MTU del enlace, IPv4 puede fragmentarlo (RFC 791 define el desplazamiento de fragmento y la bandera de "no fragmentar"). IPv6 no permite que los routers fragmenten; el emisor debe dimensionar los paquetes según la MTU de la ruta. Los túneles como las VPN agregan encabezados, así que la MTU efectiva se reduce. Un síntoma común de una MTU demasiado grande es que los pings pequeños funcionan y las transferencias de archivos grandes se cuelgan.

### El saludo de tres vías

TCP inicia una conexión con SYN, SYN-ACK, ACK. El cliente envía un SYN con un número de secuencia inicial. El servidor responde con SYN-ACK. El cliente envía ACK y los datos pueden fluir. El cierre de la conexión usa FIN y ACK de cada lado, y un RST la reinicia de forma abrupta. UDP no tiene saludo.

```oca-walkthrough
{
  "id": "netp-l-1-1b-tcp-handshake",
  "mode": "flow",
  "platform": "Capa de transporte TCP/IP",
  "title": "Saludo TCP de tres vías antes de transferir datos",
  "caption": "Sincronizar números de secuencia garantiza entrega fiable y ordenada antes del flujo de datos.",
  "trademark": "Diagrama ilustrativo alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "nodes": [
    {
      "id": "syn",
      "label": "1. SYN",
      "sub": "Cliente -> Servidor"
    },
    {
      "id": "synack",
      "label": "2. SYN-ACK",
      "sub": "Servidor -> Cliente"
    },
    {
      "id": "ack",
      "label": "3. ACK",
      "sub": "Cliente -> Servidor"
    },
    {
      "id": "est",
      "label": "ESTABLISHED",
      "sub": "Datos fluyen"
    }
  ],
  "steps": [
    {
      "label": "1. Cliente envía SYN",
      "note": "Solicita conexión y propone su número de secuencia inicial (ISN).",
      "activeNodes": [
        "syn"
      ]
    },
    {
      "label": "2. Servidor responde SYN-ACK",
      "note": "Confirma ISN+1 del cliente y propone su propia secuencia.",
      "activeNodes": [
        "synack"
      ]
    },
    {
      "label": "3. Cliente envía ACK",
      "note": "Confirma ISN+1 del servidor completando el saludo.",
      "activeNodes": [
        "ack"
      ]
    },
    {
      "label": "4. Sesión ESTABLISHED",
      "note": "Ambos extremos controlan bytes, ventanas y retransmisiones.",
      "activeNodes": [
        "est"
      ]
    }
  ]
}
```

## Examina encabezados, indicadores y límites de MTU en el tráfico

Esta es una captura simplificada de un cliente que abre una página web, con el formato que imprimiría una herramienta como `tcpdump`:

```
10:02:11.104 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [S],  seq 1000, win 64240, length 0
10:02:11.131 IP 93.184.216.34.443 > 192.168.1.50.51514: Flags [S.], seq 7000, ack 1001, win 65535, length 0
10:02:11.131 IP 192.168.1.50.51514 > 93.184.216.34.443: Flags [.],  ack 7001, win 64240, length 0
```

Interpretación: el cliente usa el puerto de origen efímero (51514) y el puerto de destino conocido 443. `[S]` es SYN, `[S.]` es SYN-ACK y `[.]` es ACK. El número ACK del cliente es el número de secuencia del servidor más uno.

Para ver la encapsulación en un host Windows, puedes usar `pktmon` o expandir el árbol del paquete en Wireshark. Enumera Frame, Ethernet II, Internet Protocol Version 4, Transmission Control Protocol y luego el protocolo de aplicación, en el orden exacto de encapsulación.

Para comprobar la MTU de la ruta, usa un ping con la opción de no fragmentar. En Windows, la carga útil es 28 bytes menor que la MTU (20 de IP más 8 de ICMP):

```
C:\> ping -f -l 1472 www.example.com
Pinging www.example.com [93.184.216.34] with 1472 bytes of data:
Reply from 93.184.216.34: bytes=1472 time=24ms TTL=56
C:\> ping -f -l 1473 www.example.com
Packet needs to be fragmented but DF set.
```

Así que la MTU de la ruta es 1500 (1472 + 28). En Linux el equivalente es `ping -M do -s 1472 www.example.com`.

### OSI frente a TCP/IP de un vistazo

| Pregunta | OSI | TCP/IP |
|---|---|---|
| Capas | 7 | 4 (o 5) |
| Origen | Modelo de referencia de la ISO | Protocolos de Internet en uso |
| Sesión y presentación | Capas separadas | Parte de la aplicación |
| Se usa para | Enseñar, nombrar capas | Suite de protocolos real |

Cuando haya lentitud intermitente en túneles VPN, inspeccione el bit Don't Fragment y los mensajes ICMP Packet Too Big.

:::predict En el saludo TCP de tres vías, ¿qué banderas envía el servidor de vuelta al cliente en el segundo paquete?
El servidor responde con SYN y ACK activos (SYN-ACK), confirmando el número de secuencia del cliente más uno y enviando su propia secuencia inicial.
:::

:::warning Evitar mezclar la fiabilidad de TCP con la ligereza de UDP
- **Esperar que la MAC de destino coincida con el host de destino.** Para hosts remotos, la MAC de la trama es la de la puerta de enlace.
- **Olvidar la sobrecarga de los encabezados.** Con una MTU de 1500 bytes quedan 1480 para la carga IP y 1460 para datos TCP con encabezados de 20 bytes. Los encabezados de VPN y de túneles reducen esto aún más.
- **Llamar paquete a cualquier unidad.** El examen puede pedir específicamente "segmento", "trama" o "datagrama".
- **Creer que UDP no sirve.** DNS, DHCP, voz, NTP y streaming dependen de él. Es rápido y la aplicación maneja la pérdida.
- **Leer el número de ACK como el último byte recibido.** Es el siguiente byte que el receptor espera.
- **Bloquear ICMP en todas partes.** Bloquear los mensajes ICMP de "se necesita fragmentación" rompe el descubrimiento de MTU de la ruta y provoca cuelgues.
:::

:::exam-lens Rastrear encapsulación, campos de encabezado y estado del saludo
- Relacione las capas OSI con las cuatro capas de TCP/IP.
- Describa el encapsulamiento y nombra la PDU en cada paso.
- Identifique qué campo de encabezado contiene información de MAC, IP y puerto, y cuáles cambian salto a salto.
- Explique el saludo de tres vías de TCP y la diferencia con UDP.
- Reconoce un problema de MTU a partir de sus síntomas.

Puntos clave:

- TCP/IP tiene capas de Aplicación, Transporte, Internet y Enlace que agrupan las siete capas de OSI.
- Al bajar, los datos se envuelven como segmento, paquete, trama y bits; al subir, se desenvuelven.
- Las direcciones MAC se reescriben en cada salto por router, mientras que las direcciones IP se mantienen de extremo a extremo.
- La MTU estándar de Ethernet es de 1500 bytes, y los túneles y las VPN reducen el tamaño útil.
- TCP usa SYN, SYN-ACK, ACK para iniciar; UDP no tiene saludo y solo tiene un encabezado de 8 bytes.
:::
