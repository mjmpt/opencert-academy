---
id: netp-l-5.5
exam: netplus
lang: es
title: "Herramientas y comandos de solución de problemas de red"
summary: "Qué herramienta usar para cada problema: ping, traceroute, nslookup y dig, ipconfig e ip, arp, netstat y ss, tcpdump y Wireshark, nmap, iperf, analizadores Wi-Fi, herramientas de cable y espectro, y comandos show de los dispositivos."
---

## Escenario

Una nueva técnica de red junior se une a un proveedor de servicios gestionados. En su primera semana recibe tickets como "el servidor está lento", "no podemos llegar al sitio del socio", "¿está abierto el puerto 443 en el nuevo firewall?" y "el Wi-Fi se cae en el almacén". Conoce los nombres de los comandos, pero no sabe cuál responde a cada pregunta. Su mentor le da una regla: primero nombra la pregunta, luego elige la herramienta que responde exactamente a esa pregunta. Esta lección es ese conjunto de herramientas.

## Lo que necesita saber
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

## Cómo funciona en la práctica

Los primeros tickets de la técnica junior, resueltos con la herramienta adecuada:

1. **"No podemos llegar al sitio del socio"**:

```
C:\> tracert -d 198.51.100.20
  1    1 ms  10.0.0.1
  2    9 ms  203.0.113.1
  3   10 ms  192.0.2.45
  4    *        *        *     Request timed out.
```

La ruta se detiene después del router del proveedor. `pathping` confirma 100 por ciento de pérdida en el salto 4. Ella abre un ticket con el proveedor, adjuntando el traceroute.

2. **"¿Está abierto el puerto 443 en el nuevo firewall?"**:

```
PS> Test-NetConnection portal.example.com -Port 443
TcpTestSucceeded : True
```

Resuelto con un solo comando, sin suposiciones.

3. **"Servidor lento"**: en el servidor Linux, `ss -tn state established | wc -l` muestra 4,800 conexiones, y `ss -tnp` muestra que la mayoría pertenecen a una sola IP de cliente. Una captura en Wireshark muestra que el cliente reintenta en bucle cerrado una llamada de API fallida. El equipo de la aplicación corrige el cliente.
4. **"El Wi-Fi se cae en el almacén"**: un analizador Wi-Fi muestra una señal de -80 dBm cerca de los racks y un AP del vecino en el mismo canal. El ticket pasa al equipo inalámbrico con capturas de pantalla.
5. **"¿En qué puerto está la impresora de etiquetas?"**: a partir de la dirección MAC de la impresora (en su página de configuración), `show mac address-table address 0011.2233.4455` muestra `Gi1/0/17`, y `show lldp neighbors` confirma la ruta del enlace ascendente.

## Errores comunes

- **Usar ping como única prueba.** El ICMP puede estar bloqueado o tratarse de forma distinta a la aplicación. Pruebe el puerto real.
- **Leer los tiempos de espera de traceroute como fallos.** Algunos routers no responden a las sondas de traceroute, pero reenvían el tráfico. Observe dónde se detiene la ruta en realidad.
- **Escanear sin permiso.** Los escaneos de puertos pueden ir en contra de la política o de la ley. Obtenga autorización.
- **Capturar en la interfaz equivocada o sin SPAN.** Solo ve parte del tráfico.
- **Pruebas de velocidad contra un servidor cualquiera.** Los resultados varían; use iperf3 entre sus propios extremos para obtener cifras reales.
- **No guardar las salidas.** Pega las salidas de los comandos en el ticket; son la evidencia.
- **Ejecutar comandos en el dispositivo equivocado.** En un incidente con mucha presión es fácil escribir en la ventana SSH incorrecta. Ponga nombres de host y prompts descriptivos en cada dispositivo, y revise el prompt antes de ejecutar algo que cambie el estado, como borrar contadores o apagar interfaces.

## Enfoque del examen

- Elija el comando correcto para cada pregunta: ipconfig o ip, ping, tracert o traceroute, pathping o mtr, nslookup o dig, arp, netstat o ss.
- Elija las herramientas de análisis: analizador de protocolos, escáner de puertos, iperf, analizadores Wi-Fi y de espectro.
- Conoce los comandos show comunes de los dispositivos y lo que revelan LLDP y CDP.
- Relacione las herramientas de hardware con los problemas físicos.

## Resumen

- Nombre primero la pregunta y luego elija la herramienta que la responde.
- Direccionamiento: ipconfig o ip; alcance: ping; ruta: traceroute; nombres: nslookup o dig.
- Conexiones y puertos: netstat o ss, Test-NetConnection, nc, nmap.
- Las capturas de paquetes muestran lo que realmente ocurre en el cable.
- Los comandos show de los dispositivos y LLDP o CDP revelan puertos, VLAN, rutas y vecinos.
- Pegue las salidas de los comandos en el ticket, porque son la evidencia para la siguiente persona que trabaje en él.
