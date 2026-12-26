---
id: ccst-l-3.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-3.2
lang: es
title: Tecnologías Wi-Fi, celulares y cableadas
summary: Diferencie las tecnologías de red Wi-Fi, celulares y cableadas, incluidas las bandas 802.11, el cobre, la fibra y las fuentes de interferencia.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
  - Ethernet
- url: https://www.wireshark.org/docs/wsug_html_chunked/ChapterCapture.html
  title: Capturing Live Network Data (Wireshark User Guide)
  checked: 2026-12-09
  expect:
  - Capturing live network data
  - capture engine
  - network interfaces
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
Una tableta de almacén funciona rápido en el Wi-Fi del muelle de carga, se vuelve lenta cerca del horno microondas en la sala de descanso y funciona perfectamente con datos celulares fuera del edificio. La computadora de escritorio de la oficina junto a la tableta nunca cambia de velocidad porque va por cable. Misma organización, tres tecnologías, tres comportamientos. Ethernet cableado aísla el tráfico dentro de un cable. Wi-Fi comparte el espectro radioeléctrico con vecinos y electrodomésticos. La red celular circula por una red de operador diseñada para la movilidad en áreas amplias. El examen exige conocimiento de bandas, conciencia sobre interferencias y una explicación clara de dónde encaja cada tecnología.
:::

## Lo que necesita saber

### Fortalezas del cobre y la fibra cableados

Ethernet por par trenzado ofrece una ruta guiada privada entre extremos. La señal permanece dentro del cable, la captación de interferencias se limita mediante el trenzado y las opciones de blindaje, y los enlaces conmutados en dúplex completo evitan colisiones entre estaciones. La negociación de velocidad es visible en la configuración de la interfaz. La fibra amplía las ventajas del cableado a mayores distancias y entre edificios con inmunidad al ruido eléctrico. Las fallas cableadas suelen ser binarias y locales: hay enlace o no hay enlace, errores por cable dañado o un error en el panel de parcheo. Esa previsibilidad explica por qué los servidores, las impresoras y los propios puntos de acceso prefieren enlaces ascendentes cableados.

Los límites del cableado son físicos. Los cables deben llegar hasta los dispositivos, los tendidos tienen límites de distancia y los cables expuestos en áreas públicas sufren daños o desconexiones. Mover un escritorio implica mover una toma de red o añadir un switch. La movilidad es nula. El costo por punto de red aumenta cuando los edificios son antiguos o el acceso resulta difícil. Ninguno de esos límites importa para un servidor fijo. Todos importan para un escáner portátil, un portátil de visitante o una cámara montada donde nadie tenderá cable.

La latencia en Ethernet cableado saludable es baja y constante. La formación de colas en puertos de switch bajo congestión es la variable habitual. La fluctuación de retardo sigue siendo pequeña en comparación con la radio compartida. Para la calidad de voz, las transferencias de archivos y el tráfico de virtualización, las rutas cableadas proporcionan la línea base estable frente a la cual se juzgan los resultados inalámbricos. De aquí surge una regla de soporte técnico: demuestre el servicio primero por cable cuando un dispositivo ofrezca ambas opciones y luego depure la ruta de radio con un estado de aplicación comprobado.

### Bandas, canales e interferencias de Wi-Fi

Wi-Fi opera bajo el estándar IEEE 802.11. La banda de 2.4 GHz ofrece mayor alcance y mejor penetración en paredes con menos canales que se solapan en la práctica, dejando solo un pequeño conjunto de canales sin solapamiento para un diseño limpio, comúnmente 1, 6 y 11 en los dominios regulatorios que los permiten. La banda de 5 GHz ofrece más canales y canales más anchos para tasas más altas con un alcance efectivo menor. La banda de 6 GHz añade espectro nuevo para dispositivos de generación Wi-Fi 6E con canales anchos y corto alcance adecuados para salas densas. La dirección de banda puede mover automáticamente los clientes compatibles hacia bandas más rápidas.

Las fuentes de interferencia difieren según la banda. La banda de 2.4 GHz comparte espacio con hornos microondas, Bluetooth, teléfonos inalámbricos y redes vecinas. Los planes de canales saturados en apartamentos explican un Wi-Fi lento por la noche que se recupera al mediodía. La banda de 5 GHz enfrenta reglas de evitación de radar en algunos canales y atenuación por paredes y metal. La intensidad de señal por sí sola engaña: un canal fuerte pero congestionado entrega poco rendimiento. La utilización del canal, las tasas de reintento y el recuento de clientes forman parte de la evidencia inalámbrica junto con las barras de señal.

La capacidad inalámbrica es compartida y en la práctica semidúplex. Un punto de acceso atiende por turno a los clientes asociados y cada transmisión de un cliente puede ser escuchada por otros. La adaptación de velocidad reduce la velocidad de modulación conforme cae la calidad de señal, protegiendo el enlace a costa de tiempo de aire. Un cliente lejano a baja velocidad consume un tiempo de aire desproporcionado para todos los cercanos. La ubicación importa más que las competencias de potencia de transmisión entre puntos de acceso vecinos. Un enfoque de estudio de sitio supera las conjeturas en quejas inalámbricas crónicas.

### Redes celulares para movilidad de área amplia

El servicio celular utiliza espectro licenciado mediante estaciones base de operador y una red troncal diseñada para el desplazamiento entre celdas. Generaciones denominadas 4G LTE y 5G NR equilibran cobertura, velocidad y latencia según las clases de dispositivos. Un teléfono, una tableta, un router vehicular o un enlace de router de respaldo puede alcanzar Internet y redes VPN en cualquier lugar donde exista cobertura. La red celular es una tecnología WAN desde el punto de vista del campus. Se paga por suscripción y depende de la cobertura del operador, la congestión y las políticas de datos más que de los propietarios del edificio.

La red celular destaca para personal de campo, vehículos, sitios temporales, routers de conmutación por error y dispositivos de Internet de las cosas que deben informar desde ubicaciones dispersas. Pierde en costo a escala, cobertura interior en edificios blindados y consistencia de latencia frente a la fibra cableada. Los amplificadores de señal y las antenas externas cambian los casos en edificios. Los routers WAN duales pueden conmutar automáticamente el tráfico de banda ancha hacia la red celular ante una falla. Los tickets deben indicar si el tráfico circuló por Wi-Fi, Ethernet o red celular antes de que nadie declare lenta la aplicación.

El alcance de seguridad sigue a la tecnología. Las rutas celulares atraviesan infraestructura de operador fuera del control de la organización hasta que el tráfico llega a una puerta de enlace VPN o servicio en la nube. WPA protege las asociaciones Wi-Fi. El cifrado celular protege el enlace de radio hacia el operador. La confidencialidad organizacional aún necesita TLS o VPN sobre cualquiera de las opciones inalámbricas. Los puertos cableados requieren 802.1X o control físico para una disciplina de acceso equivalente. La elección tecnológica y la capa de seguridad nunca deben confundirse en las respuestas del examen.

## Cómo funciona en la práctica

Compare tecnologías desde un portátil Windows forzando una prueba cableada, una prueba Wi-Fi y una prueba por punto de acceso celular contra el mismo servidor. Registre interfaz y velocidad cada vez.

```
Comprobar la interfaz en Windows
netsh wlan show interfaces
ipconfig

Comprobar la radio en Linux
ip link show
iw dev wlan0 link

Patrón de prueba
Cableada: cronometrar una copia de archivo al servidor
Wi-Fi cerca del punto de acceso: repetir la medición
Wi-Fi junto al horno microondas: repetir la medición
Punto de acceso móvil: repetir la medición
```

El rendimiento de Wi-Fi cambia con la ubicación y la actividad de los electrodomésticos, mientras que los resultados cableados permanecen estables. La salida de `iw dev` en Linux muestra la señal y la tasa de transmisión para el punto de acceso asociado. Una prueba con punto de acceso celular demuestra el buen estado de la aplicación con independencia de las redes del edificio. Cuando solo falla la posición Wi-Fi de la sala de descanso, la interferencia y la congestión de canal pasan a lo más alto de la lista. Cuando todas las tecnologías fallan hacia un servidor, el servidor o su ruta tienen la falla.

| Tecnología | Alcance | Comportamiento de compartición | Mejor ajuste |
| --- | --- | --- | --- |
| Ethernet cableado en cobre | LAN | Ruta conmutada privada | Escritorios fijos y servidores |
| Fibra | LAN, CAN, WAN | Ruta guiada privada | Troncales y tendidos largos |
| Wi-Fi 802.11 | WLAN | Tiempo de aire de radio compartido | Clientes móviles en un edificio |
| Celular | WAN | Red compartida del operador | Enlaces de campo y respaldo |

:::predict Evidencia: la tableta del almacén se ralentiza cerca del microondas de la sala de descanso cuando usa Wi-Fi, funciona con datos móviles en el exterior y el ordenador de sobremesa cableado cercano mantiene un rendimiento estable. ¿Qué ruta debe investigar primero el técnico?
Investiga primero la banda Wi-Fi de la tableta, el canal y las condiciones de radio locales. El resultado con datos móviles demuestra que la tarea puede funcionar por otra vía de acceso, y el ordenador cableado ofrece una comparación local estable. Registra la ubicación de la tableta, la banda, el canal, la señal y la hora; después, repite la misma tarea por Ethernet si está disponible. El patrón respalda la hipótesis de un problema en la conexión inalámbrica, pero aún no identifica un ajuste específico del punto de acceso.
:::

:::warning Errores comunes
- Llamar WLAN al servicio celular porque no se ve ningún cable.
- Confiar en las barras de señal sin evidencia de utilización del canal o reintentos.
- Esperar alcance de 2.4 GHz con velocidad de 6 GHz en la misma sala.
- Culpar a la aplicación antes de contar con una prueba base por cable.
- Subir la potencia del punto de acceso hacia los vecinos y empeorar la congestión.
:::

:::exam-lens Enfoque del examen
- Los enlaces cableados son privados, guiados y estables.
- 2.4 GHz viaja más lejos. 5 GHz y 6 GHz ofrecen mayor capacidad y canales.
- Los microondas, Bluetooth y redes vecinas perturban la banda de 2.4 GHz.
- La red celular ofrece movilidad WAN de operador con costo por suscripción.
- Demuestre los servicios por cable antes de depurar rutas de radio.
:::

## Resumen

- La tecnología determina conjuntamente interferencia, compartición, movilidad y costo.
- La elección de banda intercambia alcance por capacidad de canal.
- El tráfico de voz y el tráfico masivo prefieren cableado o celdas limpias de 5 GHz.
- La evidencia incluye velocidad, señal, canal y ubicación.
- Una prueba base por cable aísla rápidamente el estado de la aplicación.
