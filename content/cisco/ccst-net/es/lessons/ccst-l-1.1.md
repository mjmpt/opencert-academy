---
id: ccst-l-1.1
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.1
lang: es
title: Modelos, tramas, paquetes y direccionamiento
summary: Explicar los modelos TCP/IP y OSI y cómo las tramas, los paquetes, los segmentos, el direccionamiento y los puertos transportan datos
  entre puntos finales.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc9293.txt
  title: Transmission Control Protocol (RFC 9293)
  checked: 2026-12-09
  expect:
  - Transmission Control Protocol
  - three-way handshake
- url: https://www.rfc-editor.org/rfc/rfc768.txt
  title: User Datagram Protocol (RFC 768)
  checked: 2026-12-09
  expect:
  - User Datagram Protocol
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://www.rfc-editor.org/rfc/rfc826.txt
  title: Ethernet Address Resolution Protocol (RFC 826)
  checked: 2026-12-09
  expect:
  - Address Resolution Protocol
  - Ethernet address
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
Un ticket de mesa de ayuda indica que una laptop puede abrir una carpeta compartida en un servidor de la misma oficina, pero no puede acceder a un portal de proveedores en internet. La primera línea del ticket señala una dirección IP válida en la laptop. Un técnico nuevo siente la tentación de reinstalar el navegador. En su lugar, el técnico sénior solicita la dirección de la laptop, la máscara de subred, la puerta de enlace predeterminada y el resultado de un ping hacia la puerta de enlace. Esos cuatro datos apuntan a un problema en una capa específica. Enviar datos requiere una cadena de decisiones: qué aplicación habla primero, qué protocolo de transporte lleva los bytes, qué dirección de red encuentra al host remoto y qué trama local entrega cada salto. El trabajo de nivel inicial en Cisco comienza por nombrar cada capa correctamente para ubicar el fallo en la capa adecuada en lugar de adivinar.
:::

## Lo que necesita saber

### Dos modelos que describen la misma tarea

El modelo OSI divide la comunicación en siete capas denominadas Aplicación, Presentación, Sesión, Transporte, Red, Enlace de datos y Física. El modelo TCP/IP utilizado en la práctica tiene cuatro capas denominadas Aplicación, Transporte, Internet y Acceso a la red. Las preguntas del examen suelen intercambiar los nombres, así que fije la equivalencia: las capas de Aplicación, Presentación y Sesión de OSI se agrupan dentro de la capa de Aplicación de TCP/IP. Transporte de OSI corresponde a Transporte de TCP/IP. Red de OSI corresponde a Internet de TCP/IP. Enlace de datos y Física de OSI juntas corresponden a Acceso a la red de TCP/IP. Los modelos son herramientas didácticas. Los protocolos reales no siempre llenan cada casilla de OSI, y un solo protocolo real puede abarcar más de una capa en la práctica.

Las reglas nemotécnicas ayudan bajo presión de tiempo, pero la función importa más que la memoria literal. Las capas superiores de OSI preparan los datos para los usuarios y las aplicaciones. La capa de transporte mueve conversaciones entre procesos. La capa de red mueve paquetes entre redes. Las capas inferiores mueven tramas a través de un enlace local y convierten bits en señales sobre el medio. Cuando una pregunta menciona una dirección MAC, piense en Enlace de datos. Cuando menciona una dirección IP y enrutamiento, piense en Red. Cuando menciona puertos y entrega confiable, piense en Transporte. Cuando menciona servicios HTTP, DNS o DHCP, piense en Aplicación. Ese reflejo resuelve la mayoría de las preguntas de identificación de capas.

Tramas, paquetes, segmentos y datos son nombres para los mismos bytes en distintas etapas. Una aplicación crea datos. TCP divide los datos en segmentos y agrega encabezados de transporte. IP coloca cada segmento dentro de un paquete con direcciones IP de origen y destino. Ethernet coloca cada paquete dentro de una trama con direcciones MAC de origen y destino para el siguiente salto en la red local. La palabra segmento corresponde a TCP, paquete corresponde a IP, trama corresponde a Ethernet y otras tecnologías de enlace, y bit corresponde a la señal física. UDP usa el término datagrama en el nivel de transporte, aunque las opciones del examen suelen aceptar paquete como término general.

### Direccionamiento en cada capa

Cada capa que reenvía tráfico necesita una dirección adaptada a su alcance. Una dirección MAC es una dirección de hardware grabada en una interfaz de red, escrita normalmente como seis pares de dígitos hexadecimales como 00:1A:2B:3C:4D:5E. Los switches aprenden direcciones MAC para reenviar tramas dentro de una LAN. Una dirección MAC es local al enlace. Cambia salto a salto conforme un paquete atraviesa routers, porque cada router crea una nueva trama para el enlace siguiente. Una dirección IP es lógica y jerárquica. Los routers usan la dirección IP de destino para elegir la red siguiente, y la dirección IP de destino normalmente permanece igual desde el origen hasta el host final.

Un número de puerto identifica un proceso o servicio en un host, por ejemplo el puerto 443 para HTTPS o el puerto 53 para DNS. Los números de puerto van de 0 a 65535. Los puertos bien conocidos están por debajo de 1024. Una dirección IP más un puerto suele denominarse punto final de socket. Una conversación completa se identifica mediante el par de puntos finales y el protocolo de transporte. Esa distinción explica por qué dos pestañas del navegador pueden comunicarse con la misma dirección del servidor web al mismo tiempo: la dirección IP del servidor es compartida, mientras que los puertos de origen difieren. Las preguntas sobre conexiones simultáneas suelen evaluar los puertos de origen.

El direccionamiento también explica la sobrecarga de encapsulación. Cada capa agrega un encabezado y algunas agregan un tráiler. Ethernet agrega un tráiler para la comprobación de trama. TCP retransmite los segmentos perdidos. La fragmentación IP puede dividir un paquete grande en paquetes más pequeños cuando un enlace no puede transportar el tamaño original. La sobrecarga es el precio de la confiabilidad, el enrutamiento y la entrega local. En una LAN de oficina pequeña la sobrecarga rara vez es el fallo reportado. En un enlace WAN limitado puede importar para los cálculos de rendimiento y para problemas de unidad máxima de transmisión (MTU).

### Encapsulación en un viaje a través de un router

Siga una solicitud web desde la laptop hasta el router y al servidor. El navegador construye una solicitud HTTP. TCP segmenta la solicitud y agrega puertos de origen y destino además de información de secuencia. IP agrega las direcciones de origen y destino. La laptop compara la dirección IP de destino con su propia subred. Como el servidor es remoto, la laptop envía la trama a la dirección MAC de la puerta de enlace predeterminada, que aprende mediante ARP. El router lee el paquete IP, decrementa el valor de tiempo de vida (TTL), elige el siguiente salto y construye una nueva trama Ethernet hacia ese salto. Las capas por encima de IP permanecen intactas mientras la capa de enlace se reconstruye en cada router.

Este recorrido explica una regla de diagnóstico común. Si un dispositivo puede alcanzar su puerta de enlace pero no internet, el enlace local y la entrega de tramas funcionan, por lo que el fallo se ubica en el enrutamiento de capa de red, la directiva de firewall, NAT o una ruta del proveedor. Si un dispositivo no puede alcanzar su puerta de enlace, el fallo suele ubicarse en el cable, la asociación Wi-Fi, el puerto del switch, la VLAN o la asignación de direcciones antes de que comience el enrutamiento. El lenguaje de capas convierte un fallo vago en una lista corta. Los escenarios del examen recompensan esa ubicación disciplinada.

Los dispositivos también corresponden a capas. Un hub repite bits y no comprende direcciones. Un switch reenvía tramas usando direcciones MAC en Enlace de datos. Un router reenvía paquetes usando direcciones IP en la capa de Red. Un switch de capa 3 enruta paquetes y conmuta tramas. Un firewall que filtra por puerto opera principalmente en Transporte y capas superiores, mientras que un dispositivo que filtra por dirección IP opera en Red. Nombrar la capa del dispositivo evita respuestas que usen tablas MAC para enrutar entre subredes o enrutamiento IP para reenviar tramas dentro de un mismo dominio de difusión.

## Cómo funciona en la práctica

Usted se encuentra en un escritorio con una laptop Windows que debe alcanzar un servidor de archivos en 192.168.10.25 desde una laptop en 192.168.10.40 con máscara 255.255.255.0. Compruebe la dirección con ipconfig y luego confirme la entrega local con ping y la caché ARP.

```
Sesión de trabajo en Windows
ipconfig
ping 192.168.10.25
arp -a

Sesión de trabajo en Linux
ip address show
ping -c 4 192.168.10.25
ip neighbor show
```

La salida de ipconfig muestra la dirección IPv4, la máscara de subred y la puerta de enlace predeterminada. Un ping exitoso a un servidor de la misma subred demuestra la entrega IP y la entrega de tramas en el enlace local. La caché ARP muestra la dirección MAC emparejada con la dirección IP del servidor, lo que demuestra que funcionó la resolución de Enlace de datos. ip neighbor show es el equivalente en Linux para la misma caché. Si el ping falla en la misma subred, compruebe el estado del cable o del enlace Wi-Fi, el estado del puerto del switch, la pertenencia a la VLAN y si la dirección y la máscara pertenecen a la misma subred antes de culpar a la aplicación del servidor.

| Capa | Protocolo o elemento típico | Dirección utilizada | Ejemplo de dispositivo |
| --- | --- | --- | --- |
| Aplicación | HTTP, DNS, DHCP | Nombre de servicio y puerto | Proceso de servidor web |
| Transporte | TCP, UDP | Número de puerto | Pila del sistema operativo |
| Red | IPv4, IPv6, ICMP | Dirección IP | Router |
| Enlace de datos | Ethernet, Wi-Fi | Dirección MAC | Switch |
| Física | Cobre, fibra, radio | Señal en el medio | Cable o punto de acceso |

### Revisión de ticket resuelto: sigue en orden la decisión sobre el destino

La laptop puede abrir una carpeta compartida en un servidor local, por lo que su interfaz de red no está simplemente desconectada. Esa observación no demuestra que funcione la ruta a internet, porque un destino local y un portal de proveedor pueden usar direcciones de destino y siguientes saltos distintos. Registra la dirección y la máscara de la laptop, y luego determina si el nombre del portal del proveedor se resuelve en una dirección. Comprueba la puerta de enlace predeterminada y confirma que la laptop pueda comunicarse con ella. Si se alcanza la puerta de enlace, pero no la dirección remota, averigua si está disponible la ruta más allá de la red local y si el fallo también ocurre al usar la dirección IP en vez del nombre. Relaciona cada prueba con la capa que mide: reintentar una aplicación no corrige una máscara incorrecta, y un ping correcto a la puerta de enlace no demuestra que la aplicación remota esté funcionando. Un ticket claro registra la dirección de origen, el destino, la prueba, el resultado y la hora. Esa evidencia acota quién debe atender el siguiente paso sin cambiar la configuración antes de tiempo. Así, el técnico puede distinguir entre un problema de direccionamiento local, uno de ruta enrutada y un fallo específico de la aplicación, en vez de reinstalar un navegador basándose en un solo síntoma.

:::predict La laptop abre la carpeta compartida de la oficina, pero no el portal del proveedor. Tiene una IP válida, pero en el ticket faltan la máscara, la puerta de enlace y la prueba de conexión a esta. ¿Qué debería recopilar el técnico a continuación?
Registra toda la configuración de direcciones, verifica que se alcance la puerta de enlace predeterminada y compara la resolución de nombres con una prueba a una IP remota. Estos resultados separan los fallos de direccionamiento local y siguiente salto de los fallos de DNS o de la aplicación. Que la carpeta compartida funcione no demuestra que se pueda acceder a internet.
:::

:::warning Errores comunes
- Llamar paquete a una trama en la capa de enlace, o segmento en la capa de red, lo que hace perder el punto del examen.
- Suponer que la dirección MAC de destino permanece sin cambios al cruzar un router. Se reconstruye en cada salto.
- Confundir números de puerto con direcciones IP cuando una pregunta describe dos pestañas usando un mismo servidor.
- Tratar el modelo OSI como una caja físicamente separada por capa dentro de un sistema operativo real.
- Culpar a la capa de aplicación cuando ya falla el ping hacia la propia puerta de enlace.
:::

:::exam-lens Enfoque del examen
- Indique las capas de TCP/IP y relacione cada capa OSI con su equivalente en TCP/IP.
- Nombre la unidad en cada capa: datos, segmento o datagrama, paquete, trama, bit.
- Asocie direcciones MAC con Enlace de datos, direcciones IP con Red y puertos con Transporte.
- Explique por qué la IP de origen permanece constante a través de los routers mientras las direcciones MAC cambian en cada salto.
- Use la alcanzabilidad de la puerta de enlace para separar problemas de enlace de problemas de enrutamiento.
:::

## Resumen

- TCP/IP tiene cuatro capas: Aplicación, Transporte, Internet y Acceso a la red.
- Los datos de TCP pasan a ser segmentos, IP transporta paquetes y Ethernet transporta tramas.
- Un switch reenvía por dirección MAC, un router reenvía por dirección IP y un número de puerto identifica un servicio en un host.
- Un paquete remoto se encapsula en una trama dirigida a la dirección MAC de la puerta de enlace en el primer enlace.
- Cada router reconstruye la trama mientras mantiene intacto el destino del paquete IP.
