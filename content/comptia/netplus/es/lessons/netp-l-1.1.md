---
id: netp-l-1.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.1]
lang: es
title: "El modelo OSI, capa por capa"
summary: "Qué hace cada una de las siete capas, qué dispositivos y protocolos viven en ella y cómo usar el modelo para localizar una falla."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc791
    title: "RFC 791, Internet Protocol (IETF)"
    checked: 2026-11-23
    expect: ["internet protocol"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, An Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc9293
    title: "RFC 9293, Transmission Control Protocol (IETF)"
    checked: 2026-11-23
    expect: ["transmission control protocol"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Incidencia: las transferencias expiran pese a tener LED de enlace en verde
A las 09:10 una sucursal informa que "Internet está caído". La mesa de ayuda tiene tres síntomas que aclarar. Un usuario no ve la luz de enlace en su laptop. Otro puede abrir `https://10.20.0.5` pero no `https://intranet`. Un tercero hace ping a la puerta de enlace, pero una aplicación web no responde por tiempo agotado. Tres síntomas distintos, tres capas distintas. El modelo de referencia de interconexión de sistemas abiertos (OSI) le da al equipo un vocabulario común para decir "es un problema de Capa 1" o "esto suena a Capa 7" y pasar a la herramienta correcta en menos de un minuto.
:::

## Seguir las responsabilidades de las siete capas OSI

### Por qué existe un modelo por capas

Una red tiene que mover bits por cobre, fibra o radio, direccionar dispositivos, elegir rutas, entregar datos de forma confiable y presentarlos a una aplicación. Ningún programa hace todo eso por sí solo. El modelo OSI divide el trabajo en siete capas. Cada capa se comunica con la capa de arriba y con la de abajo, y con la misma capa del otro host. Una capa solo necesita conocer la interfaz de sus vecinas, así que puede cambiar Wi-Fi por Ethernet en las capas 1 y 2 sin cambiar el navegador web de la capa 7.

El modelo es una referencia para enseñar y para resolver problemas. Las pilas reales, como TCP/IP, no coinciden exactamente con él, pero el examen y todos los fabricantes siguen usando los números de capa de OSI.

### Las siete capas

| Capa | Nombre | Función | Unidad de datos (PDU) | Ejemplos típicos |
|---|---|---|---|---|
| 7 | Aplicación | Servicios de red que usan las aplicaciones | Datos | HTTP, DNS, SMTP, SSH |
| 6 | Presentación | Codificación, compresión, formato de cifrado | Datos | Formato TLS, JPEG, ASCII/Unicode |
| 5 | Sesión | Abrir, mantener y cerrar diálogos | Datos | RPC, sesiones NetBIOS, sesiones SQL |
| 4 | Transporte | Entrega de extremo a extremo, puertos, confiabilidad | Segmento (TCP) / Datagrama (UDP) | TCP, UDP |
| 3 | Red | Direccionamiento lógico y enrutamiento | Paquete | IPv4, IPv6, ICMP, routers |
| 2 | Enlace de datos | Entrega local por dirección MAC, tramas y detección de errores | Trama | Ethernet, 802.11, switches, ARP |
| 1 | Física | Señales en el medio | Bits | Cables, fibra, radio, hubs, conectores |

Una ayuda para recordarlo, de abajo hacia arriba, es la frase en inglés "Please Do Not Throw Sausage Pizza Away" (en español, algo como "por favor, no tire pizza de salchicha"). De arriba hacia abajo puede usar "All People Seem To Need Data Processing". Use la que mejor le funcione, pero debe poder decir los números además de los nombres.

### Capa 1: Física

La capa 1 define voltajes, pulsos de luz, frecuencias de radio, asignación de pines, conectores y longitudes de cable. No entiende de direcciones ni de datos. Los hubs, repetidores, convertidores de medio, paneles de parcheo y el cableado son de capa 1. Las fallas aquí son las más básicas: un cable desconectado, una fibra doblada con demasiada fuerza, un puerto sin energía. El síntoma casi siempre es "sin enlace".

### Capa 2: Enlace de datos

La capa 2 mueve tramas entre dispositivos de la misma red local. Usa direcciones de control de acceso al medio (MAC), de 48 bits escritas como `00:1A:2B:3C:4D:5E`. Ethernet (IEEE 802.3) y Wi-Fi (IEEE 802.11) funcionan aquí. La capa 2 agrega un encabezado con la MAC de origen y de destino, y un tráiler con una secuencia de verificación de trama (FCS) para detectar corrupción. Los switches y puentes son dispositivos de capa 2. El protocolo de resolución de direcciones (ARP, RFC 826) une la capa 3 con la capa 2: pregunta "¿quién tiene 192.168.1.1?" y aprende la dirección MAC que responde.

La capa de enlace de datos suele dividirse en dos subcapas: el control de enlace lógico (LLC), hacia la capa de red, y el control de acceso al medio (MAC), hacia el medio.

### Capa 3: Red

La capa 3 le da a cada host una dirección lógica y elige una ruta a través de muchas redes. IPv4 (RFC 791) e IPv6 usan direcciones que pueden resumirse en redes. Los routers reenvían paquetes entre redes usando una tabla de enrutamiento. ICMP, el protocolo detrás de `ping` y `traceroute`, también está en esta capa. Los switches multicapa que enrutan son dispositivos de capa 3.

### Capa 4: Transporte

La capa 4 entrega datos entre aplicaciones de dos hosts. Los números de puerto identifican la aplicación. TCP (RFC 9293) está orientado a conexión: un saludo de tres vías, números de secuencia, acuses de recibo, retransmisión y control de flujo. UDP no tiene conexión y es liviano; se usa para consultas DNS, voz y video. Un firewall que filtra por puerto trabaja en la capa 4.

### Capas 5, 6 y 7

La capa 5 establece, mantiene y cierra sesiones, incluidos los puntos de control. La capa 6 traduce entre el formato de datos de la aplicación y lo que viaja por el cable: codificación de caracteres, compresión y el formato de cifrado (por ejemplo, el formato de registro TLS). La capa 7 es donde los servicios de red se encuentran con el software del usuario: HTTP para la web, SMTP para el correo, DNS para los nombres, SSH para las terminales remotas. La capa 7 no significa "la aplicación en sí"; significa el protocolo que la aplicación usa para comunicarse por la red.

En la práctica, las tres capas superiores suelen tratarse como un solo bloque. El examen aun así espera que ubique los protocolos, así que recuerde que TLS normalmente se describe en la capa 6 (a veces en la 5), y que DNS y HTTP son de capa 7.

### Comunicación entre pares y la PDU

Una capa del emisor construye una unidad de datos de protocolo (PDU) y la capa par del receptor la lee. La PDU de capa 4 es un segmento (TCP) o un datagrama (UDP); en la capa 3 es un paquete; en la capa 2, una trama; en la capa 1, bits. La siguiente lección explica cómo se agregan y quitan los encabezados (encapsulamiento y desencapsulamiento).

```oca-walkthrough
{
  "id": "netp-l-1-1-osi-encap",
  "mode": "flow",
  "platform": "Pila OSI de 7 capas",
  "title": "Encapsulación desde datos de aplicación hasta bits físicos",
  "caption": "Cada capa envuelve la carga superior con su propio encabezado (y tráiler en capa 2) antes de transmitir.",
  "trademark": "Diagrama ilustrativo alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "nodes": [
    {
      "id": "l7",
      "label": "Datos L7 a L5",
      "sub": "Carga HTTP / DNS"
    },
    {
      "id": "l4",
      "label": "Segmento L4",
      "sub": "Puertos TCP / UDP"
    },
    {
      "id": "l3",
      "label": "Paquete L3",
      "sub": "IP origen / destino"
    },
    {
      "id": "l2",
      "label": "Trama L2",
      "sub": "MAC + FCS"
    },
    {
      "id": "l1",
      "label": "Bits L1",
      "sub": "Cobre / fibra / RF"
    }
  ],
  "steps": [
    {
      "label": "1. Crear carga de aplicación",
      "note": "Las capas 7, 6 y 5 preparan los datos del usuario para el transporte.",
      "activeNodes": [
        "l7"
      ]
    },
    {
      "label": "2. Añadir encabezado L4",
      "note": "TCP o UDP añade puertos de origen y destino.",
      "activeNodes": [
        "l4"
      ]
    },
    {
      "label": "3. Añadir encabezado IP L3",
      "note": "La capa de red agrega direcciones IP lógicas para enrutamiento extremo a extremo.",
      "activeNodes": [
        "l3"
      ]
    },
    {
      "label": "4. Entramar para enlace local",
      "note": "La capa de enlace añade direcciones MAC, etiqueta VLAN si aplica y FCS.",
      "activeNodes": [
        "l2"
      ]
    },
    {
      "label": "5. Transmitir como señales",
      "note": "La capa física codifica bits como pulsos eléctricos, luz u ondas de radio.",
      "activeNodes": [
        "l1"
      ]
    }
  ]
}
```

## Aísla las fallas capa por capa durante una interrupción

Usa el modelo como una lista de comprobación de abajo hacia arriba. Empieza por la sucursal del escenario.

1. **Usuario 1: no hay luz de enlace.** Comprueba la capa 1. Cambia el cable de conexión, prueba otra toma de pared y revisa el LED del puerto del switch. Cambiar el cable restablece el enlace.
2. **Usuario 2: funciona `https://10.20.0.5`, pero no `https://intranet`.** La ruta IP (capas 1 a 4) funciona, ya que la página carga por dirección. El fallo está en la resolución de nombres de la capa 7. Confírmalo con:

```
C:\> nslookup intranet
Server:  UnKnown
Address:  10.20.0.2

*** UnKnown can't find intranet: Non-existent domain
```

El servidor DNS interno no tiene el registro o el cliente tiene un sufijo DNS incorrecto. La solución es un registro DNS, no cambiar un cable.

3. **Usuario 3: puede hacer ping a la puerta de enlace, pero la aplicación web agota el tiempo de espera.** Las capas 1 a 3 funcionan hasta la puerta de enlace. Prueba directamente el puerto de transporte:

```
PS C:\> Test-NetConnection app.example.internal -Port 443
ComputerName     : app.example.internal
RemoteAddress    : 10.30.4.20
RemotePort       : 443
TcpTestSucceeded : False
```

`TcpTestSucceeded : False` apunta a la capa 4: una regla de firewall o un servicio que no está escuchando. Separó los tres casos en tres capas sin adivinar.

Un segundo hábito es leer la capa a partir de la herramienta que informa el error. "Destination host unreachable" desde un router local es de capa 3. "Connection refused" significa un reinicio de capa 4 desde un host sin escucha. Un HTTP 503 es de capa 7, y la red funciona lo suficiente como para entregar un error del servidor.

### Dispositivos por capa

| Dispositivo | Capa | Decide según |
|---|---|---|
| Hub, repetidor, convertidor de medio | 1 | Nada (copia la señal) |
| Puente, switch de capa 2, punto de acceso inalámbrico | 2 | MAC de destino |
| Router, switch de capa 3 | 3 | IP de destino |
| Firewall con estado, balanceador de carga (basado en puerto) | 4 | IP y puerto |
| Proxy, firewall de aplicaciones web, filtro de contenido | 7 | URL, encabezados, contenido |

Durante una incidencia, cite tanto el número de capa como la PDU (bits, tramas, paquetes, segmentos, datos) para coordinar equipos con precisión.

:::predict Un switch descarta tramas porque un puerto está en la VLAN incorrecta. ¿Qué capa OSI toma esa decisión?
La capa 2 (Enlace de datos) gestiona tramas Ethernet, direcciones MAC y etiquetas VLAN 802.1Q.
:::

:::warning Evitar confundir puertos de transporte con direcciones de red
- **Confundir el modelo OSI con el modelo TCP/IP.** OSI tiene siete capas; TCP/IP tiene cuatro o cinco. En el examen, "capa 3" siempre significa la numeración de OSI.
- **Ubicar un switch en la capa 3.** Un switch básico reenvía por direcciones MAC y es de capa 2. Solo un switch multicapa (capa 3) enruta.
- **Tratar "la aplicación" como capa 7.** El navegador no es la capa 7. Lo es el protocolo HTTP que habla.
- **Saltarse la capa 1.** Una gran parte de las caídas reales son cables, SFP o energía. Revise la ruta física antes de cambiar la configuración.
- **Mezclar los nombres de las PDU.** Un segmento TCP va dentro de un paquete IP, que va dentro de una trama Ethernet. No llame paquete a todo cuando la pregunta pide la unidad de capa 2.
- **Culpar a la red por un error de capa 7.** Si recibe un código de error HTTP, los paquetes están fluyendo. Revise el servidor o la aplicación.
:::

:::exam-lens Asignar síntomas, PDU y dispositivos a la capa OSI exacta
- Nombre el número de cada capa, su función y su PDU.
- Ubique un dispositivo (hub, switch, router, firewall, proxy) o un protocolo (ARP, IP, ICMP, TCP, UDP, TLS, HTTP) en la capa correcta.
- Decida, a partir de un síntoma, en qué capa es más probable que esté la falla.
- Distingue una dirección MAC (capa 2) de una dirección IP (capa 3) y de un puerto (capa 4).
- Recuerde que el encapsulamiento baja por la pila en el emisor y el desencapsulamiento sube en el receptor.

Puntos clave:

- OSI tiene siete capas: Física, Enlace de datos, Red, Transporte, Sesión, Presentación y Aplicación.
- La capa 1 maneja señales, la capa 2 tramas locales y direcciones MAC, la capa 3 direccionamiento IP y enrutamiento, la capa 4 puertos y confiabilidad.
- Las PDU son bits, tramas, paquetes, segmentos o datagramas, y luego datos.
- Los hubs son de capa 1, los switches de capa 2, los routers de capa 3, y los proxies y firewalls web de capa 7.
- Resuelva problemas de abajo hacia arriba o por síntoma, y deje que el mensaje de error le indique la capa.
:::
