---
id: netp-l-5.2
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-5.2]
lang: es
title: "Resolución de problemas de cableado e interfaces físicas"
summary: "Cómo encontrar y arreglar problemas de capa 1: fallos de cable y categorías, atenuación, diafonía e interferencias, problemas de fibra, incompatibilidades de transceptores, contadores de interfaz (CRC, runts, giants), problemas de PoE y estado de los puertos."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet"
    checked: 2026-11-24
    expect: ["ethernet"]
  - url: https://www.ieee802.org/3/bt/
    title: "IEEE 802.3bt DTE Power via MDI over 4-Pair (IEEE 802.3 WG)"
    checked: 2026-11-24
    expect: ["4-pair"]
  - url: https://www.man7.org/linux/man-pages/man8/ethtool.8.html
    title: "ethtool(8), Linux manual page"
    checked: 2026-12-23
    expect: ["ethtool"]
  - url: https://man7.org/linux/man-pages/man8/ip.8.html
    title: "ip(8), Linux manual page"
    checked: 2026-12-23
    expect: ["statistics"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Estación cae a 100 Mbps half-duplex con errores CRC crecientes
Una oficina de un almacén informa de que tres PC cerca de la zona de carga "se caen de la red" durante el día, y una nueva cámara de seguridad en la pared del muelle no se enciende. El conmutador muestra que los puertos de los PC suben y bajan. El responsable del almacén dice que los cables "han funcionado bien durante años", pero el mes pasado se movieron las carretillas elevadoras y se instaló un nuevo motor de cinta transportadora. El técnico sospecha de problemas físicos y tiene que demostrarlo.
:::

## Diagnosticar circuitos abiertos, cortos, atenuación, duplex y diafonía

### Señales de un problema de capa 1

- Luces de enlace apagadas, ámbar o parpadeando.
- Ciclos de **arriba/abajo** de la interfaz en los registros del conmutador.
- Velocidad negociada más baja de la esperada (100 Mbps en lugar de 1 Gbps).
- **Contadores de error** de la interfaz que van en aumento.
- Problemas que dependen de la hora, del clima, del movimiento o de las máquinas cercanas.

### Contadores de interfaz

| Contador | Significado | Causa habitual |
|---|---|---|
| Errores CRC / errores FCS | Las tramas llegaron dañadas | Cable malo, interferencias, conector defectuoso, desajuste de dúplex |
| Runts | Tramas más pequeñas de 64 bytes | Colisiones, desajuste de dúplex, NIC defectuosa |
| Giants | Tramas más grandes del tamaño permitido | Desajuste de MTU, tramas jumbo solo en un lado |
| Colisiones tardías | Colisiones después de los primeros 64 bytes | Desajuste de dúplex, cable demasiado largo |
| Descartes de entrada o salida | Tramas descartadas en los búferes | Congestión (no física), QoS |
| Oscilaciones del enlace (flaps) | El puerto cambia de estado repetidamente | Conector suelto, cable dañado, problemas de energía en el dispositivo |

Borre los contadores, espere y vuelva a comprobarlos: los errores antiguos de un suceso pasado pueden confundirle.

### Problemas del cable de cobre

- **Categoría incorrecta**: Cat 5e admite 1 Gbps hasta 100 m; Cat 6 admite 10 Gbps hasta unos 55 m; Cat 6A admite 10 Gbps hasta 100 m.
- **Longitud superior a 100 m** en Ethernet de par trenzado causa errores y enlaces fallidos.
- **Atenuación**: la señal se debilita con la distancia.
- **Diafonía**: la señal de un par se filtra en otro (diafonía de extremo cercano NEXT, de extremo lejano FEXT), a menudo por pares destrenzados en las terminaciones.
- **EMI e interferencias**: los motores, los fluorescentes y los cables de energía cerca de los cables de datos corrompen la señal. Mantenga la distancia o use cable apantallado (STP) con una puesta a tierra correcta.
- **Terminaciones defectuosas**: pinout incorrecto (T568A en un extremo y T568B en el otro forma un cruzado), pares divididos, pines dañados.
- **Daños físicos**: cables aplastados, doblados o cortados, entrada de agua.

### Problemas de fibra

- **Conectores sucios**: el fallo más común en fibra. Inspeccione y limpie antes que nada.
- **Radio de curvatura superado**: la luz se escapa.
- **Tipo incorrecto**: el monomodo y el multimodo no se mezclan; el multimodo OM3 y el OM4 tienen alcances distintos.
- **TX/RX invertidos**: un hilo transmite hacia el transmisor del otro dispositivo.
- **Incompatibilidad de transceptores**: módulos SFP con distintas longitudes de onda o estándares en cada extremo (por ejemplo 10GBASE-SR en un extremo y LR en el otro), u ópticas de terceros no compatibles.
- **Pérdida de señal**: compruebe los presupuestos de pérdida en **dB** y los niveles de luz (lecturas DOM en `show interfaces transceiver`).

### Problemas de PoE

- **Presupuesto superado**: el conmutador no puede alimentar a todos los dispositivos.
- **Estándar incorrecto**: una cámara que necesita 802.3at (PoE+, hasta unos 30 W en el origen) o 802.3bt (4 pares, más potencia) en un puerto que solo proporciona 802.3af.
- **Cables largos o de mala calidad** aumentan la caída de tensión.

### Herramientas

Probadores de cable y **certificadores** (mapa de hilos, longitud, NEXT, aprobado o suspendido según la categoría), **tonificador y sonda** para seguir cables, **reflectómetro en el dominio del tiempo (TDR)** para encontrar la distancia a un fallo, **reflectómetro óptico (OTDR)** para fibra, **medidores de luz** y **endoscopios de inspección de fibra**, **conectores de bucle (loopback)**, y las propias herramientas de diagnóstico de cable del conmutador.

### Lista de comprobación de capa 1

Antes de las pruebas más profundas: compruebe la luz de enlace y el estado del puerto; vuelva a encajar ambos extremos; pruebe un latiguillo que sepa que funciona; pruebe otro puerto del conmutador; compruebe la velocidad y el dúplex; lea y borre los contadores de error; en fibra, inspeccione y limpie los dos conectores y confirme que los tipos de transceptor coinciden. Estas comprobaciones tardan minutos y resuelven una gran parte de los problemas físicos.

```oca-lab
{
  "id": "netp-l-5-2-phy-terminal",
  "type": "terminal",
  "title": "Diagnosticar una interfaz física degradada",
  "prompt": "Inspecciona la velocidad/duplex del enlace y los contadores de errores de eth0 para aislar un problema de cableado o de duplex. Resultados simulados. Estos comandos solo leen el estado de la interfaz; no cambian la configuración del enlace.",
  "trademark": "Laboratorio simulado en el navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cwd": "/home/netops",
  "tasks": [
    {
      "id": "ethtool",
      "prompt": "Comprueba la velocidad negociada, el duplex y la detección del enlace en eth0.",
      "hint": "ethtool eth0",
      "accept": [
        "^ethtool\\s+eth0\\s*$"
      ],
      "output": "Settings for eth0:\n  Speed: 100Mb/s\n  Duplex: Half\n  Auto-negotiation: off\n  Link detected: yes",
      "diagnostics": [
        {
          "match": "ping",
          "why": "Inspecciona los parámetros físicos con ethtool eth0 antes de hacer pruebas de capa 3."
        }
      ]
    },
    {
      "id": "iplink",
      "prompt": "Inspecciona los errores agregados RX/TX y las colisiones de eth0.",
      "hint": "ip -s link show eth0",
      "accept": [
        "^ip\\s+-s\\s+link\\s+show\\s+eth0\\s*$"
      ],
      "output": "2: eth0: <BROADCAST,MULTICAST,UP,LOWER_UP> mtu 1500\n    RX: bytes packets errors dropped missed mcast\n    9482100 10122 412 0 0 0\n    TX: bytes packets errors dropped carrier collsns\n    4819900 9911 0 0 0 289",
      "diagnostics": [
        {
          "match": "^ip\\s+addr",
          "why": "Inspecciona los parámetros físicos con ethtool eth0 antes de hacer pruebas de capa 3."
        }
      ]
    }
  ],
  "hostTitle": "netops@phy-lab:~ - bash (SSH)",
  "promptText": "[netops@phy-lab ~]$",
  "envBadge": "RHEL 9 | CLI simulado de solo lectura"
}
```

## Usar probadores de cable, OTDR, bucles de retorno y contadores de interfaz

Investigación del técnico:

1. **Contadores de interfaz** en los tres puertos de PC:

```
switch# show interfaces GigabitEthernet1/0/14 counters errors
Port    Align-Err  FCS-Err  Xmit-Err  Rcv-Err  UnderSize
Gi1/0/14     212     4180         0     4392        37
switch# show logging | include 1/0/14
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to down
%LINK-3-UPDOWN: Interface GigabitEthernet1/0/14, changed state to up
```

Hay muchos errores FCS y oscilaciones del enlace en los tres puertos, que comparten una misma bandeja de cables.

2. **Recorrer el tendido**: ahora la bandeja pasa junto al cable de alimentación del nuevo motor de la cinta transportadora durante 8 metros. Los cables son Cat 5e sin apantallar.
3. **Probar**: un certificador de cable indica valores NEXT fuera de los límites en dos de los tres tendidos. Una prueba TDR en el tercero muestra un fallo a 63 m, donde una carretilla elevadora aplastó la bandeja.
4. **Corregir**: desviar los cables por una bandeja separada, a 30 cm como mínimo del cable de alimentación del motor; sustituir el tendido dañado por Cat 6A; volver a terminar ambos extremos según T568B y certificar de nuevo los tres tendidos.
5. **Cámara**: `show power inline` indica que el puerto suministra 15.4 W (clase 802.3af), pero la cámara necesita PoE+ de unos 25 W. Se traslada el puerto a un switch compatible con PoE+.

```
switch# show power inline GigabitEthernet1/0/22
Interface Admin  Oper   Power  Device  Class  Max
Gi1/0/22  auto   faulty 0.0    n/a     n/a    15.4
```

6. **Verificar**: contadores borrados, ningún error nuevo tras una jornada laboral completa, cámara transmitiendo.

Compare siempre ambos extremos en paralelo: velocidad, dúplex, autonegociación y potencia óptica RX.

En un endpoint Linux, las dos primeras comprobaciones son de solo lectura y proporcionan una referencia antes de volver a conectar o sustituir el hardware:

```
$ ethtool eth0
Speed: 100Mb/s
Duplex: Half
Auto-negotiation: off
Link detected: yes
$ ip -s link show dev eth0
RX: bytes packets errors dropped missed mcast
   9482100 10122 412 0 0 0
TX: bytes packets errors dropped carrier collsns
   4819900 9911 0 0 0 289
```

Esta es una muestra simulada de un ticket, no un formato obligatorio para todos los drivers. El enlace está físicamente activo, pero half-duplex y los contadores crecientes de errores y colisiones justifican revisar el puerto del switch y todo el canal de cableado. Compara `ethtool eth0` en ambos extremos cuando el otro endpoint también sea Linux, y revisa el duplex y los contadores negociados del switch. No fuerces full-duplex en un solo lado como solución rápida: una configuración desigual puede causar más colisiones. Si ambos extremos negocian correctamente y los errores continúan, prueba los latiguillos y el tendido de pared con un certificador; después inspecciona el entorno en busca de daños o EMI. Registra los valores iniciales y compara un intervalo nuevo. Evita interpretar totales históricos como una avería actual.

:::predict ¿Qué suele causar colisiones tardías y errores FCS/CRC crecientes en un puerto de cobre?
Incompatibilidad de dúplex (full frente a half) o daño físico en cable / EMI.
:::

:::warning Evitar ignorar contadores CRC o errores de entrada en enlaces aparentemente activos
- **Sustituir conmutadores antes de probar los cables.** La mayoría de los enlaces que oscilan se deben a problemas de cable o de conector.
- **Ignorar los contadores antiguos.** Bórrelos y mida los errores nuevos.
- **Cables de datos junto a cables de energía o motores.** Mantenga la separación o use cable apantallado con una puesta a tierra correcta.
- **No limpiar la fibra.** Un conector sucio parece bien y falla. Inspeccione y limpie primero.
- **Tipos de transceptor mezclados.** Los dos extremos de un enlace de fibra deben usar ópticas y tipo de fibra compatibles.
- **Puertos PoE insuficientes.** Compruebe la clase del dispositivo y el estándar PoE del puerto.
- **Olvidar el latiguillo y el extremo del dispositivo.** Los técnicos suelen probar el enlace permanente en la pared y se saltan los latiguillos cortos y la NIC del dispositivo. Pruebe el canal completo desde el puerto del conmutador hasta el dispositivo, y cambie primero los latiguillos porque son los que más fallan.
:::

:::exam-lens Relacionar síntomas físicos con cables, ópticas y herramientas de prueba
- Interprete el estado de las interfaces y sus contadores: CRC, runts, giants, colisiones tardías, descartes y oscilaciones.
- Identifique problemas de cobre: límites de categoría y de longitud, atenuación, diafonía, EMI, pinout incorrecto, daños.
- Identifique problemas de fibra: conectores sucios, radio de curvatura, TX/RX invertidos, transceptores y tipos de fibra incompatibles.
- Diagnostique los desajustes de presupuesto y de estándar de PoE.
- Elija la herramienta adecuada: certificador, probador, tonificador, TDR, OTDR, medidor de luz.

Puntos clave:

- Los problemas de capa 1 se manifiestan como enlaces que oscilan, velocidades bajas y contadores de error.
- El cobre falla por longitud, categoría, diafonía, interferencias y terminaciones defectuosas.
- La fibra falla por suciedad, curvaturas, hilos invertidos y ópticas incompatibles.
- Los problemas de PoE proceden de presupuestos y estándares.
- Pruebe con la herramienta adecuada antes de sustituir hardware.
:::
