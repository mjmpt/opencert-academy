---
id: netp-l-5.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.5]
lang: es
title: "Herramientas y comandos de solución de problemas de red"
summary: "Qué herramienta usar para cada problema: ping, traceroute, nslookup y dig, ipconfig e ip, arp, netstat y ss, tcpdump y Wireshark, nmap, iperf, analizadores Wi-Fi, herramientas de cable y espectro, y comandos show de los dispositivos."
origin: ai-draft
sources:
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ping
    title: "ping (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["ping"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/tracert
    title: "tracert (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["tracert"]
  - url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/netstat
    title: "netstat (Microsoft Learn)"
    checked: 2026-11-24
    expect: ["netstat"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-11-24
    expect: ["ip"]
  - url: https://man7.org/linux/man-pages/man8/ss.8.html
    title: "ss(8), Linux manual page"
    checked: 2026-11-24
    expect: ["socket"]
  - url: https://man7.org/linux/man-pages/man8/traceroute.8.html
    title: "traceroute(8), Linux manual page"
    checked: 2026-11-24
    expect: ["traceroute"]
  - url: https://learn.microsoft.com/en-us/powershell/module/nettcpip/test-netconnection?view=windowsserver2025-ps
    title: "Test-NetConnection (NetTCPIP) (Microsoft Learn)"
    checked: 2026-12-23
    expect: ["TcpTestSucceeded"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Pérdida intermitente de paquetes exige verificación CLI salto por salto
Una nueva técnica de red junior se une a un proveedor de servicios gestionados. En su primera semana recibe tickets como "el servidor está lento", "no podemos llegar al sitio del socio", "¿está abierto el puerto 443 en el nuevo firewall?" y "el Wi-Fi se cae en el almacén". Conoce los nombres de los comandos, pero no sabe cuál responde a cada pregunta. Su mentor le da una regla: primero nombra la pregunta, luego elige la herramienta que responde exactamente a esa pregunta. Esta lección es ese conjunto de herramientas.
:::

## Elegir ping, traceroute, dig, arp, ss, tcpdump y nmap

### Herramientas de línea de comandos

| Pregunta | Windows | Linux / macOS |
|---|---|---|
| ¿Cuál es mi dirección, máscara, puerta de enlace y DNS? | `ipconfig /all` | `ip addr`, `ip route`, `resolvectl status` (o `ifconfig` en sistemas antiguos) |
| ¿Puedo alcanzar ese host? | `ping` | `ping` |
| ¿Qué ruta siguen los paquetes y dónde se detienen? | `tracert`, `pathping` (agrega la pérdida por salto) | `traceroute`, `mtr` |
| ¿El nombre se resuelve, y a qué? | `nslookup` | `dig`, `nslookup`, `host` |
| ¿Qué MAC está detrás de esa IP en mi segmento? | `arp -a` | `ip neigh` |
| ¿Qué conexiones y puertos en escucha tiene este host? | `netstat -ano` | `ss -tulpn`, `netstat` |
| ¿Está abierto un puerto TCP en un host remoto? | `Test-NetConnection host -Port 443` | `nc -zv host 443`, `nmap -p 443 host` |
| ¿Cuál es mi nombre de host y mi MAC? | `hostname`, `getmac` | `hostname`, `ip link` |
| Liberar o renovar DHCP, vaciar DNS | `ipconfig /release`, `/renew`, `/flushdns` | `dhclient`, `resolvectl flush-caches` |

### Herramientas de análisis y descubrimiento

- **Analizadores de protocolos** (Wireshark, tcpdump) capturan y decodifican paquetes: handshakes TCP, retransmisiones, respuestas DNS, errores TLS. Use filtros de visualización como `tcp.analysis.retransmission` o `dns`.
- **Escáneres de puertos** (nmap) encuentran puertos abiertos y servicios; úselos solo en sistemas que esté autorizado a escanear.
- **Probadores de rendimiento** (iperf3) miden el ancho de banda real entre dos extremos.
- **Analizadores Wi-Fi** muestran los SSID, los canales, la intensidad de señal y la interferencia; los **analizadores de espectro** muestran la interferencia que no es Wi-Fi.
- **Probadores de velocidad** miden el rendimiento de internet, pero los resultados dependen del servidor de prueba.
- **Recolectores NetFlow/IPFIX**, **monitores SNMP** y **servidores syslog** para el historial (véase la lección de monitoreo).

### Herramientas de hardware

Probador y certificador de cable, toner y sonda, TDR y OTDR, medidor de luz, cámara de inspección de fibra, conectores de bucle (loopback), multímetro, y pinzas de crimpado y herramientas de punch-down para reparaciones (véase la lección de cableado).

### Comandos de los dispositivos de red

La mayoría de los conmutadores y routers tienen comandos "show" similares. Los nombres varían según el fabricante, pero estos son comunes en las CLI de estilo Cisco:

| Comando | Muestra |
|---|---|
| `show interfaces` / `show interfaces status` | Estado del enlace, velocidad, dúplex, errores |
| `show ip interface brief` | Direcciones de las interfaces y estado activo/inactivo |
| `show mac address-table` | Qué MAC está en qué puerto |
| `show vlan brief`, `show interfaces trunk` | Pertenencia a VLAN y troncales |
| `show ip route` | Tabla de enrutamiento |
| `show arp` | Asignaciones de IP a MAC |
| `show cdp neighbors` / `show lldp neighbors` | Dispositivos conectados directamente |
| `show spanning-tree` | Puente raíz, roles y estados de los puertos |
| `show logging` | Eventos recientes |
| `show power inline` | Estado de PoE |
| `show running-config` | Configuración actual |

**LLDP** (IEEE 802.1AB) y **CDP** (Cisco) permiten que los dispositivos anuncien su nombre, puerto y capacidades a sus vecinos, lo que ayuda a encontrar a dónde va un cable.

### Crear el hábito

Mantenga una lista personal con los comandos que más usa y ejemplos de sus salidas en una red sana. Conocer cómo se ve una salida normal de `traceroute`, `show interfaces` o `ss` en su propia red es lo que le permite detectar la línea anormal con rapidez durante un incidente.

```oca-lab
{
  "id": "netp-l-5-5-tools-terminal",
  "type": "terminal",
  "title": "Ejecutar diagnósticos CLI multicapa",
  "prompt": "Inspecciona vecinos ARP, sockets en escucha y resultados DNS. Resultados simulados; no se cambia ninguna configuración ni se envía una consulta DNS desde este laboratorio.",
  "trademark": "Laboratorio simulado en el navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "arp",
      "prompt": "Muestra vecinos IP-a-MAC de capa 2 en eth0.",
      "hint": "ip neigh show dev eth0",
      "accept": [
        "^ip\\s+neigh\\s+show\\s+dev\\s+eth0\\s*$"
      ],
      "output": "192.0.2.1 dev eth0 lladdr 00:1a:2b:3c:4d:5e REACHABLE"
    },
    {
      "id": "ss",
      "prompt": "Lista sockets TCP y UDP en escucha con puertos numéricos.",
      "hint": "ss -tuln",
      "accept": [
        "^ss\\s+-tuln\\s*$"
      ],
      "output": "Netid State  Recv-Q Send-Q Local Address:Port Peer Address:Port\\nudp   UNCONN 0      0      0.0.0.0:68       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:22       0.0.0.0:*\\ntcp   LISTEN 0      128    0.0.0.0:443      0.0.0.0:*"
    },
    {
      "id": "dig",
      "prompt": "Resuelve el registro A de app.example.com y muestra solo las respuestas.",
      "hint": "dig app.example.com A +noall +answer",
      "accept": [
        "^dig\\s+app\\.example\\.com\\s+A\\s+\\+noall\\s+\\+answer\\s*$"
      ],
      "output": "app.example.com. 300 IN A 203.0.113.25"
    }
  ],
  "hostTitle": "netops@diag-lab:~ - bash (SSH)",
  "promptText": "[netops@diag-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulado de solo lectura"
}
```

## Interpretar correctamente las salidas de CLI durante incidentes activos

Los primeros tickets de la técnica junior, resueltos con la herramienta adecuada:

1. **«No puedo acceder al sitio del socio»**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

La ruta se detiene después del router del proveedor. `pathping` confirma una pérdida del 100 por ciento en el salto 4. Ella abre un ticket con el proveedor y adjunta el traceroute.

2. **«¿Está abierto el puerto 443 en el firewall nuevo?»**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Resuelto con un solo comando, sin suposiciones.

3. **"Servidor lento"**: en el servidor Linux, `ss -tn state established | wc -l` muestra 4,800 conexiones, y `ss -tnp` muestra que la mayoría pertenecen a una sola IP de cliente. Una captura en Wireshark muestra que el cliente reintenta en bucle cerrado una llamada de API fallida. El equipo de la aplicación corrige el cliente.
4. **"El Wi-Fi se cae en el almacén"**: un analizador Wi-Fi muestra una señal de -80 dBm cerca de los racks y un AP del vecino en el mismo canal. El ticket pasa al equipo inalámbrico con capturas de pantalla.
5. **"¿En qué puerto está la impresora de etiquetas?"**: a partir de la dirección MAC de la impresora (en su página de configuración), `show mac address-table address 0011.2233.4455` muestra `Gi1/0/17`, y `show lldp neighbors` confirma la ruta del enlace ascendente.

Confirme si un salto simplemente limita respuestas ICMP TTL-Exceeded antes de atribuirle la caída.

Para un ticket de Windows que indica que un portal no está disponible, prueba el destino y el puerto TCP exactos desde el equipo afectado:

```
PS C:\> Test-NetConnection portal.example.com -Port 443
ComputerName     : portal.example.com
RemoteAddress    : 203.0.113.25
RemotePort       : 443
TcpTestSucceeded : False
```

Este es un ejemplo simulado. `TcpTestSucceeded : False` significa que la conexión TCP no se completó desde ese origen en ese momento; no demuestra que el firewall sea la causa. Comprueba la resolución de nombres, la ruta y la interfaz de origen seleccionada, el servicio que escucha y la política en cada límite. Si la consulta devuelve una dirección distinta de la esperada por el equipo de aplicaciones, resuelve primero DNS. Si DNS es correcto pero la ruta pasa por una VPN de respaldo, compara con un equipo que sí funciona y documenta las direcciones de origen antes de pedir al equipo del firewall que revise los logs. Una prueba de puerto exitosa solo demuestra que se completó el handshake TCP, no que TLS, la autenticación o la aplicación web estén sanos. Si el handshake funciona pero el portal sigue fallando, usa el navegador o la comprobación de salud de la aplicación aprobada y guarda el estado y la hora en el ticket.

Para una comprobación autorizada en un switch, captura una referencia antes de cambiar nada: registra el prompt y el nivel de privilegios del dispositivo, ejecuta los comandos de solo lectura `show interfaces status` y `show logging` que correspondan, y pega las líneas relevantes en el ticket de cambio. En Linux, `ss -tuln` muestra sockets en escucha, pero no demuestra que un firewall remoto los permita. `ip neigh` solo muestra información de vecinos del enlace local. `dig app.example.com A` consulta un registro A, mientras que `dig app.example.com AAAA` consulta IPv6; una respuesta DNS correcta no demuestra que el servicio sea accesible. Así se evita atribuir a una herramienta más evidencia de la que realmente ofrece.

:::predict ¿Qué herramienta captura paquetes en vivo en una interfaz para inspeccionar encabezados?
`tcpdump` captura paquetes sin procesar para revisar encabezados, banderas y retransmisiones.
:::

:::warning Evitar asumir que un tiempo agotado ICMP en traceroute implica pérdida de tráfico
- **Usar ping como única prueba.** El ICMP puede estar bloqueado o tratarse de forma distinta a la aplicación. Pruebe el puerto real.
- **Leer los tiempos de espera de traceroute como fallos.** Algunos routers no responden a las sondas de traceroute, pero reenvían el tráfico. Observe dónde se detiene la ruta en realidad.
- **Escanear sin permiso.** Los escaneos de puertos pueden ir en contra de la política o de la ley. Obtenga autorización.
- **Capturar en la interfaz equivocada o sin SPAN.** Solo ve parte del tráfico.
- **Pruebas de velocidad contra un servidor cualquiera.** Los resultados varían; use iperf3 entre sus propios extremos para obtener cifras reales.
- **No guardar las salidas.** Pega las salidas de los comandos en el ticket; son la evidencia.
- **Ejecutar comandos en el dispositivo equivocado.** En un incidente con mucha presión es fácil escribir en la ventana SSH incorrecta. Ponga nombres de host y prompts descriptivos en cada dispositivo, y revise el prompt antes de ejecutar algo que cambie el estado, como borrar contadores o apagar interfaces.
:::

:::exam-lens Asociar comandos de diagnóstico a capas OSI y evidencia de síntomas
- Elija el comando correcto para cada pregunta: ipconfig o ip, ping, tracert o traceroute, pathping o mtr, nslookup o dig, arp, netstat o ss.
- Elija las herramientas de análisis: analizador de protocolos, escáner de puertos, iperf, analizadores Wi-Fi y de espectro.
- Conoce los comandos show comunes de los dispositivos y lo que revelan LLDP y CDP.
- Relacione las herramientas de hardware con los problemas físicos.

Puntos clave:

- Nombre primero la pregunta y luego elija la herramienta que la responde.
- Direccionamiento: ipconfig o ip; alcance: ping; ruta: traceroute; nombres: nslookup o dig.
- Conexiones y puertos: netstat o ss, Test-NetConnection, nc, nmap.
- Las capturas de paquetes muestran lo que realmente ocurre en el cable.
- Los comandos show de los dispositivos y LLDP o CDP revelan puertos, VLAN, rutas y vecinos.
- Pegue las salidas de los comandos en el ticket, porque son la evidencia para la siguiente persona que trabaje en él.
:::
