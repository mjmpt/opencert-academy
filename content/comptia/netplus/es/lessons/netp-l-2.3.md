---
id: netp-l-2.3
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.3]
lang: es
title: "Dispositivos y tecnologías inalámbricas: estándares 802.11, canales, antenas y seguridad"
summary: "Cómo elegir y configurar Wi-Fi: generaciones 802.11, bandas de 2,4, 5 y 6 GHz, anchura de canal y planificación, antenas, puntos de acceso autónomos y gestionados por controlador, WPA2 y WPA3, y autenticación empresarial."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/11/
    title: "IEEE 802.11 Wireless LAN Working Group"
    checked: 2026-11-24
    expect: ["802.11"]
  - url: https://www.wi-fi.org/discover-wi-fi/security
    title: "Wi-Fi security (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wpa3"]
  - url: https://www.wi-fi.org/discover-wi-fi/wi-fi-certified-6
    title: "Wi-Fi CERTIFIED 6 (Wi-Fi Alliance)"
    checked: 2026-11-24
    expect: ["wi-fi 6"]
  - url: https://csrc.nist.gov/glossary/term/wpa3
    title: "WPA3 (NIST CSRC glossary)"
    checked: 2026-11-24
    expect: ["wpa3"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief AP de sala de juntas sufre interferencia cocanal en 2,4 GHz
Una clínica dental se queja de que el Wi-Fi de las salas de tratamiento se corta cada tarde, y de que la red de invitados de la sala de espera es "igual que la nuestra". Una visita al local muestra un único router de consumo en la oficina, configurado en el canal 6 de 2,4 GHz con anchura de 40 MHz, una contraseña WPA2 compartida escrita en la pared y un microondas en la cocina del personal, justo al lado. La propietaria quiere una cobertura fiable para las tabletas en cinco salas, una red de invitados separada y mejor seguridad. El técnico debe elegir y configurar el equipo inalámbrico.
:::

## Comparar estándares 802.11, canales, antenas y seguridad WPA3

### Generaciones 802.11

| Estándar | Nombre Wi-Fi | Bandas | Notas |
|---|---|---|---|
| 802.11n | Wi-Fi 4 | 2,4 y 5 GHz | MIMO, canales de 40 MHz |
| 802.11ac | Wi-Fi 5 | 5 GHz | Canales más anchos (80/160 MHz), MU-MIMO en bajada |
| 802.11ax | Wi-Fi 6 / 6E | 2,4 y 5 GHz (6E añade 6 GHz) | OFDMA, target wake time, mejor en zonas densas |
| 802.11be | Wi-Fi 7 | 2,4, 5 y 6 GHz | Canales de 320 MHz en 6 GHz, operación multienlace |

Los antiguos 802.11a, b y g son heredados. Una red funciona a la velocidad que permiten sus funciones comunes más lentas, y los clientes muy antiguos pueden frenar un punto de acceso.

### Bandas y canales

- **2,4 GHz**: mayor alcance y mejor paso a través de paredes, pero está saturada y solo tiene tres canales de 20 MHz sin solapamiento en la mayoría de regiones (**1, 6 y 11**). Los microondas, el Bluetooth y los monitores de bebés generan interferencias. Use aquí una anchura de 20 MHz.
- **5 GHz**: muchos más canales, menos interferencia, menor alcance. Algunos canales son canales **DFS** que deben cambiar si se detecta un radar.
- **6 GHz** (Wi-Fi 6E y 7): mucho espectro limpio y canales anchos, el alcance más corto, y exige WPA3.
- **Anchura de canal**: los canales más anchos (40, 80, 160, 320 MHz) dan más velocidad por cliente, pero menos canales sin solapamiento y más interferencia. En edificios muy ocupados suelen funcionar mejor canales más estrechos en más puntos de acceso.
- El **direccionamiento de banda (band steering)** empuja a los clientes de doble banda hacia 5 o 6 GHz.

### Señal, cobertura y antenas

La potencia de la señal se mide en dBm (cuanto más cerca de 0, más fuerte; unos -67 dBm es un objetivo habitual para voz y vídeo). La **relación señal-ruido** importa tanto como la potencia. Las antenas **omnidireccionales** cubren todo alrededor del AP; las antenas **direccionales** (de parche, Yagi, parabólicas) concentran la energía para pasillos, almacenes o enlaces entre edificios. Un **estudio de cobertura** (pasivo y activo, a menudo con mapas de calor) localiza zonas muertas, interferencias y el número adecuado de puntos de acceso antes de la instalación. Planifique la **capacidad** (número de clientes y su tráfico), no solo la cobertura.

### Tipos de punto de acceso

- Los APs **autónomos** se configuran uno a uno; sirven para sedes muy pequeñas.
- Los APs **gestionados por controlador** (ligeros) son administrados por un controlador de LAN inalámbrica, en local o en la nube, para una configuración central, itinerancia y planificación de canales y potencia.
- Los APs de **malla (mesh)** se conectan entre sí de forma inalámbrica donde no es posible el cableado, a costa de rendimiento.
- La mayoría de los APs empresariales toman la **PoE** del conmutador.

### SSID y seguridad

- Cada **SSID** es una red inalámbrica distinta, a menudo asignada a su propia VLAN (personal, invitados, IoT). Demasiados SSID desperdician tiempo de aire en las balizas.
- **WPA2-Personal** (clave precompartida, AES-CCMP) es habitual, pero una contraseña compartida es difícil de rotar.
- **WPA3-Personal** sustituye el handshake PSK por **SAE**, que resiste la adivinación offline de contraseñas.
- **WPA2 o WPA3-Enterprise** usa **802.1X** con un servidor RADIUS, de modo que cada usuario o dispositivo tiene sus propias credenciales (EAP-TLS con certificados es el método común más robusto).
- Las **redes de invitados** usan aislamiento de clientes, un portal cautivo y una VLAN separada con acceso solo a Internet.
- Evite WEP, WPA (TKIP) y el PIN de WPS, que están rotos.

### Itinerancia y comportamiento del cliente

Son los clientes, no los puntos de acceso, quienes deciden cuándo cambiar de AP. Un portátil a menudo sigue conectado a un AP lejano hasta que la señal es muy débil, lo que se llama **cliente pegajoso (sticky client)**. Tres enmiendas ayudan: **802.11k** da a los clientes una lista de APs vecinos, **802.11v** permite que la red sugiera un AP mejor, y **802.11r** (transición rápida de BSS) acorta la reautenticación para que las llamadas de voz sobrevivan al cambio. Configure una **velocidad mínima de datos** razonable para que los clientes lejanos se desplacen a APs más cercanos, y mantenga las celdas solapadas en torno al 15 a 20 por ciento para que siempre haya un siguiente AP al que moverse. Pruebe la itinerancia caminando con una llamada de voz activa.

## Planificar cobertura solapada sin saturar el tiempo aire

El plan del técnico para la clínica:

1. **Estudio**: un recorrido rápido con una aplicación de estudio muestra -78 dBm en las salas de tratamiento 4 y 5, y una fuerte interferencia en 2,4 GHz cerca de la cocina.
2. **Equipo**: tres puntos de acceso Wi-Fi 6 de techo, gestionados desde un controlador en la nube, alimentados por un pequeño conmutador PoE.
3. **Canales**: 2,4 GHz en los canales 1, 6 y 11 a 20 MHz con potencia de transmisión reducida; 5 GHz con canales de 40 MHz y asignación automática de canal y potencia.
4. **SSID y VLAN**:

| SSID | Seguridad | VLAN | Acceso |
|---|---|---|---|
| Clinic-Staff | WPA3/WPA2-Enterprise (802.1X, RADIUS) | 10 | Sistemas internos |
| Clinic-Devices | WPA3-Personal, clave única | 20 | Solo tabletas de imagen |
| Clinic-Guest | Abierta con portal cautivo, aislamiento de clientes | 30 | Solo Internet |

5. Los **puertos del conmutador** hacia los APs son troncales que transportan las VLAN 10, 20 y 30, con la VLAN de gestión como nativa.

Tras la instalación, la señal en cada sala está entre -55 y -63 dBm, y los cortes de la tarde desaparecen: el microondas sigue afectando a 2,4 GHz, pero ahora las tabletas usan 5 GHz.

Priorice 5 GHz y 6 GHz con potencia moderada en oficinas densas y use WPA3-Enterprise (802.1X).

:::predict ¿Qué tres canales no solapados deben asignarse a puntos de acceso 2,4 GHz adyacentes?
Los canales 1, 6 y 11 no se solapan en operación de 20 MHz en 2,4 GHz.
:::

:::warning Evitar fijar máxima potencia de transmisión en despliegues interiores densos
- **Canales de 40 MHz en 2,4 GHz.** Se solapan con casi toda la banda. Use 20 MHz allí.
- **Canales distintos de 1, 6 y 11 en 2,4 GHz.** El solapamiento parcial causa más interferencia que compartir canal.
- **Potencia de transmisión máxima en todas partes.** Los clientes se quedan pegados a APs lejanos y cambian mal de punto. Ajuste la potencia con el estudio.
- **Una sola contraseña compartida para el personal.** Quien se marcha conserva el acceso. Use 802.1X o claves por dispositivo.
- **SSID de invitados en la VLAN interna.** Los visitantes llegan a los sistemas internos. Sepárelos y aíslelos.
- **Saltarse el estudio de cobertura.** Las paredes, el cristal, el metal y el agua cambian la cobertura. Mida antes y después.
:::

:::exam-lens Elegir bandas inalámbricas, anchos de canal, antenas y autenticación
- Compare los estándares 802.11, las bandas y las anchuras de canal, y elíjalos para un escenario.
- Planifique canales (1, 6, 11 en 2,4 GHz), potencia y ubicación de los APs a partir de un estudio de cobertura.
- Elija antenas y tipos de AP: autónomo, gestionado por controlador, malla.
- Configure SSID, asignación a VLAN, WPA2 y WPA3 Personal y Enterprise, aislamiento de invitados y portales cautivos.

Puntos clave:

- Wi-Fi 6, 6E y 7 añaden eficiencia y espectro; 6 GHz exige WPA3.
- 2,4 GHz tiene tres canales limpios; 5 y 6 GHz ofrecen más capacidad con menor alcance.
- Los estudios de cobertura, la elección de antenas y el ajuste de potencia determinan la cobertura real.
- Los APs gestionados por controlador centralizan la configuración y la itinerancia.
- Use WPA3 o 802.1X Enterprise, asigne los SSID a VLAN y aísle a los invitados.
:::
