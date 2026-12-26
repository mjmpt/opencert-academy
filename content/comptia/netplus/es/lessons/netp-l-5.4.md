---
id: netp-l-5.4
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.4]
lang: es
title: "Solución de problemas de rendimiento: congestión, latencia, inalámbrico y QoS"
summary: "Cómo diagnosticar redes lentas: saturación de ancho de banda, latencia, jitter y pérdida de paquetes, cuellos de botella, incompatibilidades de dúplex y MTU, interferencia inalámbrica, roaming y cobertura, y QoS para proteger voz y video."
origin: ai-draft
sources:
  - url: https://csrc.nist.gov/glossary/term/latency
    title: "Latency (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["latency"]
  - url: https://csrc.nist.gov/glossary/term/jitter
    title: "Jitter (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["jitter"]
  - url: https://www.rfc-editor.org/rfc/rfc2474
    title: "RFC 2474, Definition of the Differentiated Services Field (DS Field)"
    checked: 2026-11-24
    expect: ["differentiated services"]
  - url: https://www.wi-fi.org/discover-wi-fi
    title: "Discover Wi-Fi (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi"]
  - url: https://www.rfc-editor.org/rfc/rfc6349
    title: "RFC 6349, Framework for TCP Throughput Testing"
    checked: 2026-12-23
    expect: ["TCP Throughput Testing"]
  - url: https://software.es.net/iperf/invoking.html
    title: "ESnet iperf3 command reference"
    checked: 2026-12-23
    expect: ["reverse", "parallel", "5201"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Respaldos nocturnos saturan la WAN generando jitter en VoIP
Una agencia de diseño se mudó a una oficina nueva. Desde la mudanza, las videollamadas se congelan por la tarde, las subidas de archivos grandes al proveedor de almacenamiento en la nube avanzan a rastras, y los usuarios del otro extremo del piso abierto dicen que el Wi-Fi es "inutilizable". La directora general pregunta si necesitan un plan de internet más rápido. El ingeniero de red debe medir antes de comprar y encontrar dónde se pierde el rendimiento.
:::

## Diagnosticar congestión, jitter, pérdida de paquetes, latencia y QoS

### Los cuatro números del rendimiento

- **Ancho de banda**: capacidad de un enlace (por ejemplo, 500 Mbps).
- **Rendimiento (throughput)**: lo que realmente obtiene, que siempre es menor por la sobrecarga, la congestión y el comportamiento del protocolo.
- **Latencia**: retardo. Se mide como tiempo de ida y vuelta con ping; afecta a las aplicaciones interactivas y al rendimiento de TCP en distancias largas.
- **Jitter**: variación de la latencia; perjudica la voz y el video.
- **Pérdida de paquetes**: los paquetes perdidos provocan retransmisiones en TCP y cortes en la voz y el video.

### Causas comunes

| Causa | Síntoma | Verificación |
|---|---|---|
| Congestión (enlace saturado) | Lentitud en horas pico, descartes en las colas de salida | Utilización de la interfaz y descartes de salida |
| Cuello de botella | Un segmento lento (un enlace de 100 Mbps en una ruta de 1 Gbps) | Velocidad de cada salto |
| Incompatibilidad de dúplex | Transferencias lentas, colisiones tardías | Dúplex de la interfaz y errores |
| Incompatibilidad de MTU | Las transferencias grandes se cuelgan, las pequeñas funcionan | Ping con no fragmentar y tamaños grandes |
| Tormenta de broadcast o bucle | Todo lento, CPU alta en los conmutadores | Contadores de broadcast, spanning tree |
| Interferencia inalámbrica | Wi-Fi lento e inestable | Espectro y utilización del canal |
| Señal débil o banda incorrecta | Velocidades bajas lejos de los puntos de acceso | Intensidad de señal, banda utilizada |
| Demasiados clientes por AP | Lentitud en horas pico | Clientes por AP, tiempo de aire (airtime) |
| Clientes pegajosos y roaming | Los dispositivos se quedan en un AP lejano | Registros de roaming, velocidades mínimas de datos |
| Bufferbloat | Picos de latencia durante las subidas | Latencia bajo carga |

### Rendimiento inalámbrico

- **Interferencia**: otras redes Wi-Fi en los mismos canales (canal compartido y canal adyacente) y fuentes que no son Wi-Fi (microondas, Bluetooth, algunas cámaras) en 2.4 GHz.
- **Señal y SNR**: busca una señal fuerte (alrededor de -67 dBm o mejor para aplicaciones en tiempo real) y una buena relación señal-ruido.
- **Utilización del canal y tiempo de aire**: los clientes heredados lentos consumen más tiempo de aire.
- **Ubicación de antenas y densidad de APs**: los APs detrás de gabinetes metálicos o pilares de concreto dejan zonas muertas.
- **Roaming**: los APs con la potencia configurada demasiado alta mantienen a los clientes conectados desde lejos; 802.11k, v y r ayudan a los clientes a cambiar de AP.

### Calidad de servicio

**QoS** da prioridad al tráfico que lo necesita cuando un enlace está congestionado:

- **Clasificación y marcado**: etiquetan los paquetes, por ejemplo con valores **DSCP** en la cabecera IP (Expedited Forwarding, EF = 46, para voz; clases Assured Forwarding para datos de negocio). En la capa 2, valores **CoS** 802.1p en las etiquetas VLAN.
- **Colas**: colas prioritarias para la voz, colas ponderadas para las demás clases.
- **Policing y shaping**: limitan el tráfico a una tasa (policing descarta el exceso; shaping lo almacena en búfer).
- QoS funciona solo donde está configurado de extremo a extremo y no crea ancho de banda que no existe.

### Pruebas rápidas para tickets de rendimiento

Un conjunto corto de pruebas separa los problemas de red de los problemas de aplicación: haga ping a la puerta de enlace y a un servidor cercano (latencia dentro del sitio), haga ping a una dirección pública (latencia hacia internet), ejecute iperf3 entre dos de sus propios hosts (rendimiento real en la ruta), revise la utilización y los descartes de la interfaz en cada salto, y compare los resultados en horas tranquilas y en horas pico. Si todo esto está bien, la lentitud probablemente está en la aplicación o en el servidor.

Para que un ticket se pueda repetir, registra primero la ruta, la ventana de prueba, el MTU, los sistemas operativos de ambos extremos y la velocidad esperada del enlace. En el extremo remoto, inicia `iperf3 -s` (el puerto predeterminado del servidor es TCP 5201) y prueba desde el cliente con `iperf3 -c 192.0.2.30 -t 30`; usa `iperf3 -c 192.0.2.30 -t 30 -R` para medir en sentido inverso. `iperf3 -c 192.0.2.30 -t 30 -P 4` compara cuatro flujos paralelos con uno solo, pero úsalo únicamente si el plan de pruebas aprobado permite esa carga. Estos comandos generan tráfico, así que prográmalos en una ruta administrada y evita saturar un enlace de producción. Un resultado simulado de 285 Mbit/s en un circuito de 300 Mbit/s puede ser razonable tras el overhead; 72 Mbit/s en un sentido y 286 Mbit/s en el otro apuntan a una cola direccional, una limitación del host o una ruta asimétrica. La RFC 6349 recomienda registrar las condiciones de prueba y separar los problemas de red de los límites de los endpoints TCP; una sola cifra de velocidad no basta para culpar al operador.

Después compara la latencia en periodos tranquilos y ocupados, la utilización de interfaces, los descartes de cola y los informes de la aplicación. Si el retardo aumenta solo cuando el enlace de backup se llena, limita o reprograma el backup y asigna el tráfico sensible a la latencia a la cola configurada. Si la utilización es baja pero un AP tiene mucha ocupación de canal y mala señal, investiga airtime, ubicación y roaming en vez de comprar capacidad WAN. Repite las mismas mediciones después del cambio y adjunta los valores antes y después al ticket. Mantén las marcas DSCP dentro de la política de la organización y verifica que cada salto administrado conserve y mapee la clase como se espera; una marca en el cliente no garantiza prioridad de extremo a extremo.

```oca-lab
{
  "id": "netp-l-5-4-perf-terminal",
  "type": "terminal",
  "title": "Diagnosticar latencia WAN y síntomas de la ruta",
  "prompt": "Mide la latencia de ida y vuelta e inspecciona la ruta numérica hasta el gateway de voz. Resultados simulados; este laboratorio del navegador no envía paquetes.",
  "trademark": "Laboratorio simulado en el navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ping",
      "prompt": "Mide RTT y pérdida hasta el gateway de voz 192.0.2.10.",
      "hint": "ping -n -c 4 192.0.2.10",
      "accept": [
        "^ping\\s+-n\\s+-c\\s+4\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "PING 192.0.2.10 (192.0.2.10) 56(84) bytes of data.\\n64 bytes from 192.0.2.10: icmp_seq=1 ttl=63 time=18.2 ms\\n64 bytes from 192.0.2.10: icmp_seq=2 ttl=63 time=61.4 ms\\n64 bytes from 192.0.2.10: icmp_seq=3 ttl=63 time=116.7 ms\\n64 bytes from 192.0.2.10: icmp_seq=4 ttl=63 time=182.1 ms\\n\\n--- 192.0.2.10 ping statistics ---\\n4 packets transmitted, 4 received, 0% packet loss, time 3004ms\\nrtt min/avg/max/mdev = 18.2/94.6/182.1/63.4 ms"
    },
    {
      "id": "trace",
      "prompt": "Traza la ruta numérica a 192.0.2.10 con una sonda por salto.",
      "hint": "traceroute -n -q 1 192.0.2.10",
      "accept": [
        "^traceroute\\s+-n\\s+-q\\s+1\\s+192\\.0\\.2\\.10\\s*$"
      ],
      "output": "traceroute to 192.0.2.10 (192.0.2.10), 30 hops max, 60 byte packets\\n 1  10.10.1.1  1.2 ms\\n 2  198.51.100.1  168.4 ms\\n 3  192.0.2.10  172.0 ms"
    }
  ],
  "hostTitle": "netops@wan-lab:~ - bash (SSH)",
  "promptText": "[netops@wan-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulado de solo lectura"
}
```

## Distinguir la contención del tiempo de aire inalámbrico de los cuellos de botella de la WAN

El ingeniero mide durante una semana:

1. **Utilización de la WAN**: las gráficas muestran que el enlace de internet de 300 Mbps llega al 98 por ciento entre las 14:00 y las 17:00. Los datos de flujo revelan la causa: la copia de seguridad en la nube del servidor de renderizado, programada a las 14:00 después de la mudanza.
2. **Latencia bajo carga**:

```
Reposo:  ping 1.1.1.1  avg 9 ms   mdev 1 ms
14:30:  ping 1.1.1.1  avg 212 ms mdev 65 ms loss 3 %
```

El `ping` de Linux muestra `mdev`, un resumen de la variación entre muestras de ida y vuelta. Es un síntoma útil, pero no equivale a la medición del jitter RTP a nivel de aplicación. Las videollamadas se congelan porque los paquetes de voz y vídeo esperan detrás del tráfico de backup.

3. **MTU**: las cargas de archivos grandes al proveedor de almacenamiento se quedan colgadas. Una prueba con el bit «no fragmentar» muestra:

```
C:\> ping -f -l 1472 storage.example.net
Packet needs to be fragmented but DF set.
C:\> ping -f -l 1400 storage.example.net
Reply from 203.0.113.50: bytes=1400 time=22ms
```

El enlace del nuevo proveedor tiene una MTU menor (PPPoE), y el firewall bloquea los mensajes ICMP "fragmentation needed", lo que rompe el descubrimiento de MTU de la ruta (path MTU discovery). **Solución**: permitir ese tipo de ICMP y configurar TCP MSS clamping en el firewall.

4. **Wi-Fi en el otro extremo**: un estudio muestra -79 dBm y dos puntos de acceso de la oficina vecina en el mismo canal de 5 GHz. **Solución**: agregar un punto de acceso, alejar otro de un gabinete metálico, usar canales de 40 MHz en frecuencias que no se solapen y reducir la potencia de transmisión del punto de acceso cercano a la entrada para mejorar el roaming.
5. **QoS**: el firewall marca el tráfico multimedia de Teams y Zoom con DSCP EF y le asigna una cola prioritaria en la WAN; limita el tráfico de respaldo a 150 Mbps durante el horario laboral y lo traslada a las 20:00.

Después de los cambios, la latencia de la tarde se mantiene por debajo de 25 ms, las llamadas son limpias, y la directora conserva el plan de internet actual.

Compare las gráficas actuales contra líneas base capturadas en horario saludable.

Una respuesta lenta en un salto intermedio, por sí sola, no demuestra un impacto de extremo a extremo. Algunos routers limitan las respuestas TTL-expired; compara los saltos posteriores con la latencia y la pérdida en el destino antes de abrir un ticket con el operador.

:::predict ¿Qué métrica mide la variación en el retardo de llegada que degrada las llamadas de voz?
El jitter mide la variación del retardo; valores altos provocan audio entrecortado.
:::

:::warning Evitar suponer que ampliar ancho de banda corrige alta latencia satelital o inalámbrica
- **Comprar ancho de banda antes de medir.** El problema puede ser un trabajo programado, la MTU o el Wi-Fi.
- **Medir solo en reposo.** Los problemas aparecen bajo carga; pruebe entonces.
- **Bloquear todo el ICMP.** El descubrimiento de MTU de la ruta se rompe y las transferencias grandes se cuelgan.
- **QoS en un solo dispositivo.** La prioridad debe aplicarse en el enlace congestionado.
- **Potencia máxima en los APs.** Los clientes hacen roaming mal. Ajuste la potencia con un estudio.
- **Ignorar los clientes heredados.** Los dispositivos viejos frenan toda la celda.
- **Culpar al Wi-Fi por cualquier lentitud.** Las pruebas por cable desde el mismo lugar indican si el problema está en la radio o en la red que hay detrás. Pruebe ambas cosas antes de cambiar canales o comprar puntos de acceso.
:::

:::exam-lens Vincular síntomas de rendimiento con congestión, colas y QoS
- Distingue ancho de banda, rendimiento, latencia, jitter y pérdida de paquetes, y cómo afecta cada uno a las aplicaciones.
- Identifique congestión, cuellos de botella, incompatibilidades de dúplex y MTU, bucles y bufferbloat.
- Diagnostique problemas de rendimiento inalámbrico: interferencia, señal, SNR, solapamiento de canales, densidad de clientes, roaming.
- Explique QoS: clasificación, marcado DSCP y CoS, colas, policing y shaping.

Puntos clave:

- Mida la utilización, la latencia, el jitter y la pérdida, sobre todo bajo carga.
- La congestión y los cuellos de botella son las causas más comunes de lentitud.
- Los problemas de MTU hacen que las transferencias grandes se cuelguen; mantenga funcionando el descubrimiento de MTU de la ruta.
- El rendimiento Wi-Fi depende de la señal, los canales, la interferencia y la densidad de clientes.
- QoS protege el tráfico en tiempo real en enlaces congestionados, pero no agrega capacidad.
:::
