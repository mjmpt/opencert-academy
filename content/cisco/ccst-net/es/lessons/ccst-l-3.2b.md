---
id: ccst-l-3.2b
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.2
lang: es
title: Resolución de problemas inalámbricos por banda, canal y ubicación
summary: Resuelva problemas de Wi-Fi por banda, canal, ubicación y capacidad del cliente, incluidas las interferencias, la itinerancia y las pruebas
  comparativas por cable.
origin: ai-draft
sources:
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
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
Un ala de clínica informa un Wi-Fi perfecto por la mañana y velocidades que colapsan por la tarde. Los puntos de acceso nunca se reinician. Las contraseñas nunca cambian. Las barras de señal lucen idénticas a ambas horas. La ubicación y la interferencia cuentan la historia: el horno microondas en la sala de personal se enciende junto a una celda de 2.4 GHz, los inquilinos vecinos comienzan transmisiones vespertinas en canales superpuestos y un escáner heredado arrastra su celda a la velocidad más lenta para todos los que comparten el tiempo de aire. La resolución de problemas inalámbricos es trabajo detectivesco ambiental. Banda, canal, ubicación, hora y mezcla de clientes forman el conjunto de evidencias que separa las fallas de radio de las fallas de aplicación.
:::

## Lo que necesita saber

### Primero la evidencia de banda y canal

Identifique la banda y el canal en uso antes de debatir el rendimiento. En Windows, `netsh wlan show interfaces` informa la red conectada, la banda, el canal, el porcentaje de señal y las tasas actuales. En Linux, la salida de `iw dev` con `link` muestra la señal en dBm, la tasa de transmisión y detalles relacionados con la frecuencia. En macOS, las vistas del menú Wi-Fi con la tecla Option muestran el canal y la banda en versiones compatibles. Un cliente atascado en 2.4 GHz en un hogar de doble banda a menudo necesita revisar la preferencia de banda o la dirección del punto de acceso porque la banda más lenta ganó la asociación desde una posición de habitación desfavorable.

El ancho de canal intercambia tasa máxima por congestión. Los canales anchos de 40 MHz en 2.4 GHz garantizan colisiones por solapamiento en áreas densas. La selección automática de canal en los puntos de acceso puede saltar en horas pico y confundir las líneas de tiempo de las quejas. Los planes fijos que utilizan los canales sin solapamiento de 2.4 GHz, 1, 6 y 11 en muchos dominios regulatorios, ofrecen un comportamiento predecible. Los planes de 5 GHz utilizan más canales con menor solapamiento vecino y menor alcance. La banda de 6 GHz añade espectro limpio para clientes compatibles a corto alcance. Registre el plan en lugar de admirar una sola prueba de velocidad hecha junto al punto de acceso.

La intensidad de señal en dBm necesita contexto. Valores alrededor de -50 dBm son fuertes a corta distancia. Valores cercanos a -70 dBm son manejables para muchos usos con adaptación de velocidad. Valores más allá de -80 dBm provocan tasas bajas y reintentos. El piso de ruido y la relación señal a ruido deciden la usabilidad tanto como la fuerza bruta. Una señal fuerte en un canal saturado sigue entregando poco rendimiento. Por lo tanto, la evidencia inalámbrica combina la señal con la utilización del canal, los conteos de reintentos y la tasa del cliente donde las herramientas los exponen.

### Patrones de ubicación, interferencia y tiempo

Recorra la geografía de la queja. Pruebe el mismo dispositivo junto al punto de acceso, en el escritorio con falla y en puntos intermedios. Una falla que sigue a la ubicación señala cobertura, paredes o interferencia local. Una falla que sigue al dispositivo entre ubicaciones señala la radio del cliente, controladores, perfiles o ahorro de energía. Una falla que sigue al horario señala congestión, carga vecina, ciclos de electrodomésticos o tareas programadas. Los hornos microondas filtran energía en la banda de 2.4 GHz durante su uso. El audio Bluetooth y los teléfonos inalámbricos antiguos comparten esa misma vecindad. Estanterías metálicas, espejos, acuarios y muros reforzados atenúan las señales de maneras específicas según el patrón físico.

La itinerancia complica las historias basadas en habitaciones. Los clientes modernos se mueven entre puntos de acceso conforme cambia el panorama de señal, a veces aferrándose a una celda debilitada más allá de su alcance útil hasta que las condiciones fuerzan el cambio. Los clientes de voz sufren cortes durante las transiciones. La dirección de banda puede empujar clientes compatibles hacia celdas de 5 GHz o 6 GHz. Los ajustes de tasa mínima y las funciones de equidad de tiempo de aire protegen las celdas frente a clientes lentos lejanos a costa de cobertura en el borde. Las notas del ticket deben indicar la ubicación del punto de acceso cuando se conozca, la banda del cliente y si el desplazamiento cambió el síntoma.

Los datos de estudio de vecinos pertenecen a casos crónicos. Los escaneos de ocupación de canal desde una herramienta portátil muestran redes competidoras y cargas de canal. Los patrones entre visitas matutinas y vespertinas convierten anécdotas en horarios. Colocar el punto de acceso cerca del centro del techo, lejos de conductos metálicos y esquinas de la sala, supera los aumentos de potencia que exportan interferencia a los vecinos. Las antenas direccionales resuelven pasillos y naves de almacén donde las celdas omnidireccionales desperdician energía a través de las paredes. La planificación física de radio es trabajo de instalaciones guiado por evidencia de red.

### Líneas base por cable y comprobaciones de capacidad del cliente

Cada investigación inalámbrica merece una línea base por cable. Conecte el mismo dispositivo por Ethernet cuando sea posible y repita la tarea que falla. Si pasa, la ruta inalámbrica tiene la falla. Si falla de forma idéntica, la aplicación, el servidor, DNS o la identidad toman la siguiente rama. Las pruebas mediante punto de acceso celular ofrecen una segunda línea base independiente para personal móvil. Las líneas base protegen a los equipos inalámbricos de heredar caídas de servidor disfrazadas de quejas de Wi-Fi, un clásico frecuente en soporte técnico.

La capacidad del cliente limita cada resultado. Una tableta antigua de una sola banda no puede usar canales de 5 GHz por muy limpio que sea el plan. Un dispositivo con un solo flujo espacial negocia tasas más bajas que un par de tres flujos situado al lado. Los modos de ahorro de energía en teléfonos pueden retrasar el tráfico en segundo plano hasta que la pantalla se active. Los certificados caducados en redes inalámbricas empresariales imitan fallas de cobertura mientras los intentos de asociación fallan en la autenticación. Las vistas de perfiles que listan redes guardadas exponen conexiones automáticas a redes equivocadas tras un viaje. Cada dato de capacidad resulta barato de registrar y costoso de redescubrir por rumor.

Los criterios de cierre reflejan el trabajo cableado. Repita la tarea original en la ubicación y el horario donde fallaba. Capture banda, canal, señal, tasa e identidad del punto de acceso en las notas. Confirme la itinerancia a lo largo de la ruta de la queja cuando el movimiento importe. Documente los cambios del plan de canales, ajustes de dirección y correcciones del perfil de cliente junto al ticket. Los entornos inalámbricos cambian a medida que llegan vecinos y se mueven electrodomésticos, de modo que la evidencia fechada protege a los futuros equipos de volver a discutir la física ya resuelta.

## Cómo funciona en la práctica

Audite el estado inalámbrico de la tableta de la clínica en la sala de personal y luego repita la tarea por cable en la misma sala.

```
Comandos de auditoría en Windows
netsh wlan show interfaces
netsh wlan show profiles

Comandos de auditoría en Linux
iw dev wlan0 link
ip address show

Patrón de referencia
Tarea por Wi-Fi en el escritorio con fallos durante la hora del almuerzo
Tarea por cable en el mismo escritorio unos minutos después
Tarea por Wi-Fi junto al punto de acceso
```

La salida de la interfaz nombra la banda, el canal, la señal y las tasas negociadas para la asociación que falla. El historial de perfiles expone redes candidatas que el cliente podría preferir de forma inesperada. El éxito por cable en el mismo escritorio aísla las condiciones de radio respecto al estado de la aplicación. El éxito junto al punto de acceso con falla en el escritorio localiza cobertura o interferencia. El horario del almuerzo unido a la asociación en 2.4 GHz apunta a patrones de electrodomésticos y congestión que merecen revisar el plan de canales. La evidencia de ubicación, hora y banda ahora coincide en una rama del árbol de fallas.

| Elemento de evidencia | Señal favorable | Señal de falla | Siguiente acción |
| --- | --- | --- | --- |
| Banda y canal | Canal limpio de 5 GHz en uso | Solapamiento saturado en 2.4 GHz | Planificar canales o dirigir banda |
| Señal y tasa | Señal fuerte a tasa esperada | Señal débil a tasa baja | Revisar ubicación o itinerancia |
| Patrón de ubicación | Funciona en varios escritorios | Falla en un solo escritorio | Interferencia local o sombra |
| Patrón horario | Estable a lo largo de las horas | Colapsa al mediodía | Congestión o ciclo de aparato |
| Línea base por cable | La misma tarea pasa por cable | La misma tarea falla por cable | Salir de Wi-Fi, probar ruta de servicio |

:::predict Evidencia: el Wi-Fi de la clínica deja de funcionar bien a la hora del almuerzo en un escritorio, la tableta indica 2.4 GHz y la misma tarea se completa por Ethernet en ese escritorio. ¿Qué datos debe recopilar la siguiente visita?
Registra la banda del cliente, el canal, la señal, la velocidad negociada, la identidad del punto de acceso cuando esté disponible, la ubicación exacta del escritorio y la hora. Repite la misma tarea en el escritorio y junto al punto de acceso durante el almuerzo. El resultado por cable permite descartar un fallo general del servicio y atribuirlo a la ruta inalámbrica; la ubicación y la hora pueden ayudar a distinguir entre cobertura débil, congestión local e interferencias. Reúne las mediciones antes de cambiar el plan de canales.
:::
```oca-lab
{
  "id": "ccst-32b-wireless-evidence-v1",
  "type": "branch",
  "title": "Compara la conexión inalámbrica de la clínica",
  "start": "baseline",
  "nodes": {
    "baseline": {
      "prompt": "Una tableta de la clínica no completa una tarea por Wi-Fi a la hora del almuerzo, pero sí por Ethernet en el escritorio. ¿Qué debe concluir primero el técnico?",
      "choices": [
        {
          "label": "Se confirma que el servidor de aplicaciones es la causa.",
          "verdict": "avoid",
          "outcome": "La evidencia hace menos probable un fallo general del servicio.",
          "explain": "La misma tarea se completa mediante la conexión cableada."
        },
        {
          "label": "La conexión inalámbrica es el área de fallo más probable; registra datos de radio y ubicación.",
          "verdict": "best",
          "outcome": "Las siguientes comprobaciones se centran en la ruta de acceso afectada.",
          "explain": "El resultado por cable demuestra que la tarea puede completarse en ese momento.",
          "next": "measure"
        }
      ]
    },
    "measure": {
      "prompt": "La tableta está en 2.4 GHz en un escritorio y el fallo ocurre a la hora del almuerzo. ¿Qué comparación aportaría más datos útiles?",
      "choices": [
        {
          "label": "Registra la banda, el canal, la señal, la velocidad, la ubicación y la hora; después, repite la prueba en las cercanías.",
          "verdict": "best",
          "outcome": "Las notas permiten distinguir los efectos de la ubicación de los patrones horarios.",
          "explain": "Una comparación controlada aporta contexto a las mediciones de radio."
        },
        {
          "label": "Cambia los canales de inmediato y fíate del número de quejas posterior.",
          "verdict": "avoid",
          "outcome": "La causa y el efecto siguen sin estar claros.",
          "explain": "Un cambio sin una referencia registrada no permite explicar el patrón."
        }
      ]
    }
  }
}
```

:::warning Errores comunes
- Juzgar el Wi-Fi únicamente por las barras de señal.
- Probar solo junto al punto de acceso y declarar saludable la celda.
- Ignorar los límites de banda del cliente y las capacidades de un solo flujo.
- Cambiar canales a diario sin evidencia fechada.
- Culpar a las aplicaciones antes de tener resultados de línea base por cable.
:::

:::exam-lens Enfoque del examen
- Banda, canal, señal, tasa, ubicación y tiempo forman la evidencia inalámbrica.
- 2.4 GHz ofrece alcance con exposición a solapamiento e interferencias.
- 5 GHz y 6 GHz ofrecen capacidad a menor alcance.
- Los clientes hacen itinerancia y se aferran de formas que moldean los síntomas.
- Las líneas base por cable aíslan de manera decisiva las fallas de radio.
:::

## Resumen

- Recorra la geografía y los horarios durante las visitas inalámbricas.
- Los canales vecinos ocupados explican los patrones horarios.
- Las comprobaciones de capacidad fijan expectativas por dispositivo.
- El cierre repite la tarea en el lugar y la hora donde fallaba.
- Los estudios fechados protegen futuras investigaciones.
