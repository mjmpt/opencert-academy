---
id: netp-l-3.2
exam: netplus
lang: es
title: "Monitorización de red: SNMP, registros, datos de flujo y métricas de rendimiento"
summary: "Cómo monitorizar una red: versiones de SNMP, MIB y traps, syslog y SIEM, NetFlow e IPFIX, captura de paquetes, duplicación de puertos y las métricas que importan (utilización, errores, latencia, jitter, disponibilidad)."
---

## Escenario

Un centro de llamadas informa de "voz entrecortada todas las mañanas entre las 09:00 y las 10:00". El equipo de red no tiene más monitorización que las comprobaciones de ping, que muestran que todo está "arriba". El responsable pide al equipo que encuentre la causa y configure una monitorización para enterarse de los problemas antes que los agentes. Esta lección cubre las herramientas que hacen observable una red y las cifras que explican las quejas de los usuarios.

## Lo que necesita saber
### Qué medir

| Métrica | Significado | Señal de aviso típica |
|---|---|---|
| Disponibilidad (uptime) | Si el dispositivo o el enlace está activo y responde | Por debajo del objetivo del SLA |
| Utilización del ancho de banda | Porcentaje de la capacidad del enlace que se usa | Sostenida por encima del 70 al 80 % |
| Rendimiento (throughput) | Datos reales entregados por segundo | Menor de lo esperado para el enlace |
| Latencia | Retardo para que un paquete cruce la red | Por encima de unos 150 ms en un sentido para voz |
| Jitter | Variación de la latencia entre paquetes | Por encima de unos 30 ms para voz |
| Pérdida de paquetes | Paquetes que nunca llegan | Por encima del 1 % perjudica la voz y el vídeo |
| Errores de interfaz | Errores CRC, runts, giants, descartes | Cualquier crecimiento constante |
| CPU y memoria | Recursos del dispositivo | Uso alto sostenido |
| Temperatura y energía | Entorno | Por encima de los umbrales del fabricante |

### SNMP

El **Protocolo Simple de Gestión de Red (SNMP)** permite que un **gestor** (el sistema de monitorización) lea datos de **agentes** en los dispositivos. Los datos se organizan en una **Base de Información de Gestión (MIB)**, y cada valor tiene un **identificador de objeto (OID)**. Operaciones: **Get** (leer un valor), **Set** (cambiar uno), **Walk** (recorrer un árbol) y **Trap** o **Inform** (el agente avisa al gestor). SNMP usa UDP **161** para las consultas y **162** para los traps.

- **SNMPv1 y v2c** usan **cadenas de comunidad** enviadas en texto plano. v2c añadió la recuperación en bloque (bulk).
- **SNMPv3** añade el **modelo de seguridad basado en usuario** con autenticación y cifrado (authPriv). Use v3 siempre que sea posible.

### Registros: syslog y SIEM

Los dispositivos envían mensajes de evento con **syslog** (UDP o TCP **514**, TLS en el 6514) a un servidor central. Cada mensaje tiene una **instalación (facility)** y una **gravedad** de 0 (emergencia) a 7 (depuración). La recogida central permite buscar eventos entre dispositivos y conservarlos aunque un dispositivo se reinicie. Un **SIEM** recoge registros de muchas fuentes, los correlaciona, lanza alertas y conserva el historial para las investigaciones.

### Datos de flujo

**NetFlow** (de Cisco) e **IPFIX**, el estándar, exportan resúmenes de los flujos de tráfico: direcciones y puertos de origen y destino, protocolo, bytes y paquetes, y marcas de tiempo. Un colector de flujos muestra **quién habla con quién y cuánto**, sin capturar el contenido. sFlow muestrea paquetes para obtener una visión similar.

### Captura de paquetes y duplicación

Los **analizadores de paquetes** (Wireshark, tcpdump) graban y decodifican paquetes para una resolución de problemas detallada. Para capturar tráfico que no va dirigido a su máquina, use la **duplicación de puertos** (SPAN) en un conmutador, que copia el tráfico de un puerto o de una VLAN a un puerto de monitorización, o un **TAP** de red, un dispositivo físico que copia el tráfico en línea.

### Otras herramientas de monitorización

- **Monitorización basada en API** y **telemetría en continuo (streaming)** de los dispositivos modernos.
- **Pruebas sintéticas** (sondas programadas que miden el tiempo de respuesta desde distintas sedes).
- Herramientas de **descubrimiento de red** que mapean dispositivos y enlaces.
- **Alertas** con umbrales y escalado, además de paneles para ver tendencias.

### Qué alertar

La monitorización genera muchos más datos de los que las personas pueden leer, así que decide qué merece una alerta:

- **Disponibilidad**: un dispositivo de núcleo, un enlace ascendente o un circuito de Internet caído.
- **Saturación**: utilización por encima de un umbral durante un tiempo sostenido (por ejemplo el 80 por ciento durante 10 minutos), no picos aislados.
- **Errores**: contadores de error de interfaz que no dejan de subir.
- **Calidad**: latencia, jitter o pérdida por encima de los objetivos para voz y vídeo.
- **Entorno**: fallos de temperatura, de fuente de alimentación o de ventiladores.
- **Eventos de seguridad**: cambios de configuración, inicios de sesión fallidos, infracciones de seguridad de puerto.

Cada alerta necesita un responsable y una primera acción documentada. Las alertas en las que nadie actúa deben ajustarse o eliminarse, porque enseñan a la gente a ignorar el sistema de alertas. Los paneles, los informes y las tendencias de capacidad cubren todo lo que es útil pero no urgente.

## Cómo funciona en la práctica

El equipo configura la monitorización e investiga:

1. **SNMPv3** en todos los conmutadores y routers, consultado cada minuto para contadores de interfaz, CPU y memoria:

```
snmp-server group MON v3 priv
snmp-server user nms MON v3 auth sha <auth-pass> priv aes 128 <priv-pass>
snmp-server host 10.0.99.20 version 3 priv nms
```

2. **Syslog** hacia un servidor central con gravedad 6 (informativa) y superiores.
3. **Exportación IPFIX** desde el router de Internet hacia un colector de flujos.
4. **Pruebas sintéticas de voz** entre el centro de llamadas y el proveedor de VoIP cada minuto, midiendo latencia, jitter y pérdida.

A la mañana siguiente, las gráficas muestran:

```
09:00-10:00  Utilización del enlace WAN 96 %   jitter 48 ms   pérdida 2,1 %
Flujo principal: 10.1.20.33 -> CDN de actualizaciones, 410 Mbps, TCP 443
```

Los datos de flujo muestran que un servidor de actualizaciones de software descarga actualizaciones grandes para todos los PC de los agentes a las 09:00, saturando el enlace WAN. Los paquetes de voz se encolan detrás de ellas, lo que causa jitter y pérdida. La solución: mover la programación de actualizaciones a las 02:00 y añadir una política de **QoS** que dé prioridad a la voz. Ahora las alertas saltan cuando la utilización de la WAN se mantiene por encima del 80 por ciento durante 10 minutos o cuando el jitter supera los 30 ms.

## Errores comunes

- **Monitorizar solo con ping.** Un dispositivo puede responder al ping mientras sus enlaces están saturados o con errores. Monitorice utilización, errores, latencia y jitter.
- **SNMPv2c con la comunidad "public" por defecto.** Cualquiera de la red puede leer los datos del dispositivo. Use SNMPv3 con autenticación y privacidad.
- **Registros guardados solo en los dispositivos.** Se pierden al reiniciar y son difíciles de buscar. Envíelos a un servidor central.
- **Capturar en el puerto equivocado.** Sin SPAN ni TAP, solo ve su propio tráfico.
- **Alertas por cada pico.** Los equipos empiezan a ignorarlas. Alerte por umbrales sostenidos y eventos importantes.
- **Sin línea base.** Sin historial no puede saber si una utilización del 60 por ciento es normal.
- **Monitorizar el sistema de monitorización desde sí mismo.** Si el servidor de monitorización o su ruta de red fallan, nadie recibe alertas. Añada una comprobación externa de latido, como un servicio en la nube que espera un mensaje cada pocos minutos y avisa cuando deja de llegar.

## Enfoque del examen

- Elija herramientas de monitorización para un escenario: SNMP (versiones, MIB, OID, traps), syslog, SIEM, datos de flujo, captura de paquetes, duplicación de puertos.
- Conoce los puertos: SNMP 161/162, syslog 514.
- Interprete las métricas: utilización, rendimiento, latencia, jitter, pérdida y errores de interfaz.
- Explique las alertas, las líneas base y los paneles.

## Resumen

- Monitorice la disponibilidad, la utilización, los errores, la latencia, el jitter y la pérdida, no solo el ping.
- SNMPv3 lee los datos del dispositivo de forma segura; los traps envían alertas.
- Syslog y SIEM centralizan y correlacionan los eventos.
- NetFlow e IPFIX muestran quién habla con quién; la captura de paquetes con SPAN o TAP muestra los detalles.
- Las líneas base y los umbrales de alerta sensatos convierten los datos en avisos tempranos.
