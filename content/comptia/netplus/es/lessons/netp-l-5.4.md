---
id: netp-l-5.4
exam: netplus
lang: es
title: "Solución de problemas de rendimiento: congestión, latencia, inalámbrico y QoS"
summary: "Cómo diagnosticar redes lentas: saturación de ancho de banda, latencia, jitter y pérdida de paquetes, cuellos de botella, incompatibilidades de dúplex y MTU, interferencia inalámbrica, roaming y cobertura, y QoS para proteger voz y video."
---

## Escenario

Una agencia de diseño se mudó a una oficina nueva. Desde la mudanza, las videollamadas se congelan por la tarde, las subidas de archivos grandes al proveedor de almacenamiento en la nube avanzan a rastras, y los usuarios del otro extremo del piso abierto dicen que el Wi-Fi es "inutilizable". La directora general pregunta si necesitan un plan de internet más rápido. El ingeniero de red debe medir antes de comprar y encontrar dónde se pierde el rendimiento.

## Lo que necesita saber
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

## Cómo funciona en la práctica

El ingeniero mide durante una semana:

1. **Utilización de la WAN**: las gráficas muestran el enlace de internet de 300 Mbps al 98 por ciento desde las 14:00 hasta las 17:00. Los datos de flujo muestran la causa: el respaldo en la nube del servidor de render, programado a las 14:00 después de la mudanza.
2. **Latencia bajo carga**:

```
Inactivo: ping 1.1.1.1  prom 9 ms   jitter 1 ms
14:30:    ping 1.1.1.1  prom 212 ms jitter 65 ms  pérdida 3 %
```

Las videollamadas se congelan porque los paquetes de voz y video esperan detrás del tráfico del respaldo.

3. **MTU**: las subidas al proveedor de almacenamiento se cuelgan con archivos grandes. Una prueba con el bit de no fragmentar:

```
C:\> ping -f -l 1472 storage.example.net
Packet needs to be fragmented but DF set.
C:\> ping -f -l 1400 storage.example.net
Reply from 203.0.113.50: bytes=1400 time=22ms
```

El enlace del nuevo proveedor tiene una MTU menor (PPPoE), y el firewall bloquea los mensajes ICMP "fragmentation needed", lo que rompe el descubrimiento de MTU de la ruta (path MTU discovery). **Solución**: permitir ese tipo de ICMP y configurar TCP MSS clamping en el firewall.

4. **Wi-Fi en el otro extremo**: un estudio muestra -79 dBm y dos APs de la oficina vecina en el mismo canal de 5 GHz. **Solución**: agregar un AP, mover otro lejos de un gabinete metálico, usar canales de 40 MHz en frecuencias que no se solapen, y bajar la potencia de transmisión del AP cercano a la entrada para mejorar el roaming.
5. **QoS**: el firewall marca el tráfico de medios de Teams y Zoom con DSCP EF y le da una cola prioritaria en la WAN; el respaldo se limita con shaping a 150 Mbps durante el horario laboral y se traslada a las 20:00.

Después de los cambios, la latencia de la tarde se mantiene por debajo de 25 ms, las llamadas son limpias, y la directora conserva el plan de internet actual.

## Errores comunes

- **Comprar ancho de banda antes de medir.** El problema puede ser un trabajo programado, la MTU o el Wi-Fi.
- **Medir solo en reposo.** Los problemas aparecen bajo carga; pruebe entonces.
- **Bloquear todo el ICMP.** El descubrimiento de MTU de la ruta se rompe y las transferencias grandes se cuelgan.
- **QoS en un solo dispositivo.** La prioridad debe aplicarse en el enlace congestionado.
- **Potencia máxima en los APs.** Los clientes hacen roaming mal. Ajuste la potencia con un estudio.
- **Ignorar los clientes heredados.** Los dispositivos viejos frenan toda la celda.
- **Culpar al Wi-Fi por cualquier lentitud.** Las pruebas por cable desde el mismo lugar indican si el problema está en la radio o en la red que hay detrás. Pruebe ambas cosas antes de cambiar canales o comprar puntos de acceso.

## Enfoque del examen

- Distingue ancho de banda, rendimiento, latencia, jitter y pérdida de paquetes, y cómo afecta cada uno a las aplicaciones.
- Identifique congestión, cuellos de botella, incompatibilidades de dúplex y MTU, bucles y bufferbloat.
- Diagnostique problemas de rendimiento inalámbrico: interferencia, señal, SNR, solapamiento de canales, densidad de clientes, roaming.
- Explique QoS: clasificación, marcado DSCP y CoS, colas, policing y shaping.

## Resumen

- Mida la utilización, la latencia, el jitter y la pérdida, sobre todo bajo carga.
- La congestión y los cuellos de botella son las causas más comunes de lentitud.
- Los problemas de MTU hacen que las transferencias grandes se cuelguen; mantenga funcionando el descubrimiento de MTU de la ruta.
- El rendimiento Wi-Fi depende de la señal, los canales, la interferencia y la densidad de clientes.
- QoS protege el tráfico en tiempo real en enlaces congestionados, pero no agrega capacidad.
