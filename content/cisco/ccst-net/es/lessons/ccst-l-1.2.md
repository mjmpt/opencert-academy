---
id: ccst-l-1.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.2
lang: es
title: Ancho de banda, rendimiento, latencia y retardo
summary: Separar el ancho de banda del rendimiento y explicar la latencia, el retardo, la fluctuación (jitter), las pruebas de velocidad y los
  resultados de Iperf.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://man7.org/linux/man-pages/man8/ping.8.html
  title: ping(8) Linux manual page
  checked: 2026-12-09
  expect:
  - send ICMP ECHO_REQUEST to network hosts
  - ICMP protocol
review:
  expert:
    by: ''
    date: ''
  second:
    by: ''
    date: ''
status: draft
---

:::brief Escenario
Una clínica informa que su prueba de velocidad de internet muestra 300 Mbit/s de descarga, pero el personal dice que la aplicación de citas se siente lenta en horas pico. Los archivos terminan llegando, pero las pantallas se congelan durante dos segundos seguidos. El ticket no contiene errores ni advertencias de pérdida de paquetes. El técnico debe explicar por qué un resultado alto en la prueba de velocidad puede coexistir con una mala experiencia de usuario. La respuesta consiste en separar la capacidad de la tasa alcanzada, y la tasa de la capacidad de respuesta. El ancho de banda describe un límite máximo. El rendimiento describe la tasa realmente entregada. La latencia y el retardo describen tiempo. La fluctuación (jitter) describe la variación en ese tiempo. Una ruta rápida pero variable puede seguir sintiéndose inutilizable.
:::

## Lo que necesita saber

### El ancho de banda es capacidad, el rendimiento es resultado

El ancho de banda es la tasa máxima de datos que un enlace o ruta puede transportar, normalmente medida en bits por segundo con prefijos como kbit/s, Mbit/s o Gbit/s. Un enlace Ethernet de 1 Gbit/s tiene un ancho de banda de mil millones de bits por segundo antes de la sobrecarga y la contención. El rendimiento (throughput) es la tasa realmente alcanzada en una transferencia específica durante un intervalo específico. El rendimiento siempre es igual o inferior al menor ancho de banda a lo largo de la ruta, y las sobrecargas, retransmisiones, límites del servidor, velocidad del disco y tráfico competidor lo reducen aún más. Cuando una pregunta da una velocidad de enlace y una tasa de transferencia observada, la tasa observada es el rendimiento.

Goodput es un término más estricto para referirse únicamente a los datos útiles de aplicación, excluyendo encabezados de protocolo y retransmisiones. Las preguntas de nivel inicial pueden usar rendimiento de forma amplia, pero la distinción importa cuando una transferencia de archivo grande llena un enlace rápido y aun así un administrador informa una tasa útil menor. Los encabezados consumen capacidad. Las retransmisiones TCP consumen capacidad sin entregar nada nuevo. Una ruta puede estar ocupada y seguir entregando un goodput modesto. Nombrar la métrica evita conclusiones falsas a partir de una luz de enlace o una velocidad de interfaz negociada.

Los bits y los bytes provocan errores evitables. Las tasas de red usan bits por segundo. Los tamaños de archivo en disco suelen usar bytes. Un byte equivale a ocho bits. Un enlace de 100 Mbit/s no puede mover un archivo de 100 MB en un segundo. Mueve como máximo 12.5 MB por segundo antes de la sobrecarga. Los gestores de descargas que muestran MB por segundo junto a una especificación en Mbit por segundo describen la misma transferencia en unidades distintas. Convierta siempre las unidades antes de comparar una prueba de velocidad con un temporizador de copia de archivos.

### Latencia, retardo, tiempo de ida y vuelta y fluctuación (jitter)

La latencia es el tiempo que tardan los datos en viajar desde el origen hasta el destino. El retardo suele usarse como sinónimo en el material de nivel inicial, aunque los ingenieros a veces dividen el retardo en partes de procesamiento, encolamiento, transmisión y propagación. El tiempo de ida y vuelta (RTT) medido por ping incluye el trayecto de regreso, por lo que equivale aproximadamente al doble del trayecto en un solo sentido más el procesamiento en ambos extremos. Un ping a una puerta de enlace local suele responder en menos de unos pocos milisegundos. Un ping a través de un continente puede tardar decenas o cientos de milisegundos. La voz y el escritorio remoto interactivo sufren cuando crece la latencia, aunque el rendimiento siga siendo alto.

La fluctuación (jitter) es la variación en la latencia entre paquetes sucesivos. Un retardo estable de 50 ms puede ser más fácil de manejar que un retardo que oscila entre 5 ms y 120 ms, porque los búferes de jitter y la temporización de la conversación esperan llegadas predecibles. La pérdida de paquetes es una métrica separada. La reproducción multimedia, la voz y las videollamadas se degradan primero por el jitter y la pérdida, mientras que una transferencia masiva de archivos sufre principalmente por menor rendimiento y tiempo de retransmisión. Las preguntas del examen que mencionan voz entrecortada con una prueba de velocidad rápida suelen apuntar a jitter o pérdida en lugar de ancho de banda.

El retardo también tiene un piso físico. Las señales viajan por fibra a aproximadamente dos tercios de la velocidad de la luz en el vacío, y la electrónica agrega tiempo de procesamiento. El retardo de encolamiento crece cuando el búfer de salida de un router se llena más rápido de lo que el enlace lo vacía. Bufferbloat describe colas grandes que mantienen el rendimiento alto mientras la latencia se dispara bajo carga. Una prueba de velocidad ejecutada en una ruta inactiva puede mostrar baja latencia. La misma prueba iniciada mientras las subidas saturan el enlace puede mostrar una latencia mucho mayor. Las condiciones importan tanto como los números.

### Las pruebas de velocidad e Iperf responden preguntas distintas

Una prueba de velocidad en navegador suele medir el rendimiento hacia un servidor de pruebas del proveedor, a menudo sobre múltiples conexiones TCP paralelas, e informa descarga, subida y una cifra de latencia basada en ping. Responde una pregunta de consumidor sobre el enlace de acceso en condiciones de prueba. No demuestra que un servidor de oficina concreto, un túnel VPN o una aplicación funcionen bien. Los resultados varían según el servidor de prueba elegido, la hora del día, la calidad del Wi-Fi, la capacidad del dispositivo y si la prueba usa un flujo o muchos flujos paralelos.

Iperf mide el rendimiento entre dos puntos finales bajo condiciones controladas. Un servidor ejecuta iperf3 en modo servidor y un cliente ejecuta pruebas con duración, dirección, flujos paralelos elegidos y, en ocasiones, datagramas UDP con una tasa objetivo. Iperf en la LAN puede aislar si una transferencia lenta se debe a la red local o a la ruta de internet. Iperf hacia una sucursal puede comparar dos direcciones por separado. Las pruebas UDP pueden informar jitter y pérdida directamente, algo que las pruebas TCP ocultan mediante retransmisión y control de congestión.

La interpretación exige disciplina. Ejecute la misma prueba desde el mismo punto final, hacia el mismo par, con una carga similar, y registre el número de flujos y la duración. Un solo flujo TCP puede verse limitado por el tiempo de ida y vuelta y el tamaño de ventana en una ruta larga aunque quede capacidad disponible. Varios flujos paralelos pueden llenar la ruta y mostrar la capacidad con mayor claridad. Compare cableado contra Wi-Fi desde el mismo cliente. Compare pruebas LAN contra pruebas de internet. Cambie una sola variable a la vez y escriba el resultado en el ticket para que el siguiente técnico pueda reproducirlo.

## Cómo funciona en la práctica

Usted sospecha del enlace de acceso de la clínica. Ejecute una prueba Iperf cableada entre el equipo de la clínica y un servidor local, y luego repítala hacia un par en una sucursal.

```
En el servidor de prueba
iperf3 -s

En la computadora de la clínica, hacia el servidor local durante 10 segundos
iperf3 -c 192.168.10.25 -t 10

Prueba en la dirección inversa
iperf3 -c 192.168.10.25 -t 10 -R
```

Un resultado cercano a 940 Mbit/s hacia el servidor local demuestra que la ruta LAN cableada puede transportar tráfico gigabit después de la sobrecarga normal. Un resultado de 60 Mbit/s hacia el par de la sucursal con la prueba inversa cercana a 300 Mbit/s apunta a una ruta asimétrica o a un segmento limitado en un sentido. Una prueba de velocidad en navegador no puede dar esa evidencia direccional y específica de un par. Si Iperf en la LAN es rápido y las pruebas hacia internet son lentas, escale con evidencia sobre la ruta del proveedor. Si ambas son lentas desde un equipo pero rápidas desde otro, investigue ese punto final, su cable, la velocidad de interfaz negociada y el tráfico local en segundo plano.

| Métrica | Qué describe | Unidad | Herramienta típica |
| --- | --- | --- | --- |
| Ancho de banda | Capacidad máxima de un enlace | bit/s | Especificación de interfaz |
| Rendimiento | Tasa de transferencia alcanzada | bit/s | Iperf, temporizador de copia de archivos |
| Latencia | Tiempo de viaje en un sentido o ida y vuelta | ms | Ping |
| Fluctuación (jitter) | Variación en el retardo | ms | Iperf UDP, herramientas de voz |
| Pérdida de paquetes | Proporción de paquetes no entregados | porcentaje | Ping, Iperf UDP |

### Revisión de ticket resuelto: trata la prueba de velocidad como una medición

El resultado de 300 Mbit/s informa de la capacidad alcanzada por esa prueba en ese momento. No demuestra que las solicitudes individuales de la aplicación de programación tengan tiempos de ida y vuelta cortos o estables durante el periodo de mayor actividad. Las pausas de dos segundos indican que el técnico debe comparar la capacidad de respuesta y sus variaciones al reproducir la transacción del usuario. Registra cuándo ocurre la demora, la conexión del cliente, el destino y si afecta a otros usuarios. Una prueba de latencia puede mostrar cambios en el tiempo de respuesta; la fluctuación de latencia describe cuánto varía la demora entre muestras. Una herramienta de caudal como Iperf puede medir una ruta controlada entre extremos, pero su resultado no corresponde a una transacción de la aplicación y no debe presentarse como tal. Compara un periodo tranquilo con la franja concurrida reportada y mantén iguales los extremos y la duración de la prueba. Si el caudal sigue siendo alto mientras aumentan la latencia o su fluctuación, la evidencia explica por qué un archivo puede acabar llegando aunque las pantallas interactivas se queden detenidas. Si ambas mediciones parecen normales, pero la solicitud de programación sigue lenta, recopila tiempos desde la aplicación y deriva el ticket al responsable del servicio. No equipares el resultado de una sola descarga con la experiencia integral del usuario.

:::predict La prueba de velocidad de la clínica indica 300 Mbit/s, pero las pantallas de programación se detienen dos segundos en las horas concurridas. ¿Qué mediciones deberían compararse antes de culpar al ancho de banda?
Reproduce la misma transacción de la aplicación en periodos tranquilos y concurridos, y registra la latencia y su variación. Después, usa una prueba controlada de Iperf entre extremos fijos para comprobar el caudal de la ruta. El resultado de la descarga muestra la capacidad alcanzada en una prueba, no la capacidad de respuesta de cada solicitud de la aplicación.
:::
```oca-lab
{
  "id": "ccst-12-clinic-throughput-latency",
  "type": "branch",
  "title": "Distingue la capacidad de la clínica de la demora interactiva",
  "start": "symptom",
  "nodes": {
    "symptom": {
      "prompt": "La prueba de velocidad de la clínica muestra 300 Mbit/s, pero las pantallas de programación se detienen dos segundos a la hora del almuerzo. ¿Qué debería determinar primero el técnico?",
      "choices": [
        {
          "label": "Repite una transacción de programación definida en horas concurridas y tranquilas, y registra la demora y su variación.",
          "verdict": "best",
          "outcome": "El ticket incorpora evidencia comparable sobre la demora que experimentan los usuarios.",
          "explain": "Una descarga de prueba de velocidad informa del caudal de esa prueba. Comparar la misma transacción de la aplicación en distintos periodos ayuda a evaluar el síntoma de latencia y fluctuación.",
          "next": "compare"
        },
        {
          "label": "Trata el resultado de 300 Mbit/s como prueba de que la aplicación y la red funcionan correctamente.",
          "verdict": "avoid",
          "outcome": "La pausa que reporta el usuario sigue sin explicación pese a la única medición de transferencia masiva.",
          "explain": "La capacidad y el caudal no indican con qué rapidez ni uniformidad termina una solicitud interactiva. Mide el síntoma directamente."
        }
      ]
    },
    "compare": {
      "prompt": "La transacción de la aplicación va lenta a la hora del almuerzo. ¿Qué segunda comprobación puede ayudar a distinguir el caudal de la ruta de la capacidad de respuesta de la aplicación?",
      "choices": [
        {
          "label": "Ejecuta Iperf entre los mismos extremos controlados y compara el caudal sin presentarlo como una medición de tiempos de la aplicación.",
          "verdict": "best",
          "outcome": "El equipo puede comparar una medición de la tasa de la ruta con la demora de la aplicación registrada por separado.",
          "explain": "Iperf mide el caudal entre extremos. Mantener ese resultado separado de la latencia de la aplicación evita confundir una prueba de transferencia masiva con la experiencia del usuario."
        },
        {
          "label": "Ejecuta otra prueba de descarga desde otra ubicación y usa su valor máximo como tiempo de respuesta de la aplicación.",
          "verdict": "avoid",
          "outcome": "Unos extremos distintos y una transferencia masiva no explican el tiempo de la solicitud de programación.",
          "explain": "Una comparación útil mantiene controlados los extremos y las condiciones. El tiempo de respuesta de la aplicación y el caudal son mediciones distintas."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Informar la velocidad del enlace como velocidad alcanzada cuando una transferencia claramente corre más lento.
- Comparar MB por segundo con Mbit por segundo sin la conversión por ocho.
- Culpar al ancho de banda por voz entrecortada cuando el jitter y la pérdida son los defectos reales.
- Confiar en una sola prueba de velocidad en navegador hacia un servidor distante como prueba sobre una aplicación local.
- Cambiar el servidor de prueba, la cantidad de flujos y el dispositivo a la vez, lo que hace incomparables los resultados.
:::

:::exam-lens Enfoque del examen
- El ancho de banda es capacidad, el rendimiento es tasa alcanzada y goodput cuenta solo los datos útiles.
- La latencia es tiempo, el jitter es variación en el tiempo y la pérdida son paquetes faltantes.
- El tiempo de ida y vuelta de ping no es latencia en un solo sentido.
- Iperf prueba un par y una dirección elegidos, a diferencia de una prueba genérica de velocidad en navegador.
- Los flujos paralelos y la duración de la prueba deben registrarse para una comparación justa.
:::

## Resumen

- La capacidad fija un techo, la tasa alcanzada queda por debajo y la capacidad de respuesta se mide en tiempo.
- Convierta bytes a bits multiplicando por ocho antes de comparar tasas.
- El jitter y la pérdida dañan la voz y el trabajo interactivo incluso cuando el rendimiento parece sólido.
- Iperf puede aislar rutas LAN, de sucursal y de internet con ajustes repetibles.
- Registre el par de prueba, la dirección, los flujos y la duración en el ticket.
