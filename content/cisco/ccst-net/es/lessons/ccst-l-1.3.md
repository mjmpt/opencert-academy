---
id: ccst-l-1.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-1.3
lang: es
title: Alcance de LAN, WAN, MAN, CAN, PAN y WLAN
summary: Distinguir LAN, WAN, MAN, CAN, PAN y WLAN por geografía y propiedad, y relacionar topologías físicas y lógicas comunes.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc894.txt
  title: Transmission of IP Datagrams over Ethernet Networks (RFC 894)
  checked: 2026-12-09
  expect:
  - Standard for the Transmission of IP Datagrams over Ethernet Networks
  - Ethernet
- url: https://man7.org/linux/man-pages/man8/ip.8.html
  title: ip(8) Linux manual page
  checked: 2026-12-09
  expect:
  - network devices
  - routing
- url: https://www.kernel.org/doc/html/latest/networking/index.html
  title: Networking (Linux Kernel Documentation)
  checked: 2026-12-09
  expect:
  - Networking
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
Un pequeño comercio tiene una caja registradora, un equipo de oficina administrativa y un terminal de tarjetas en una tienda. También tiene una segunda tienda al otro lado de la ciudad en la misma red de proveedor y un servidor de almacén al que el personal accede mediante una VPN. Un técnico recién incorporado llama a todo la red y pregunta por qué el terminal de tarjetas funciona durante una caída de internet mientras que el servidor del almacén no. El alcance explica la diferencia. El tráfico local dentro de la tienda permanece en el equipamiento local. El tráfico remoto cruza rutas del proveedor o de VPN. El examen espera palabras de alcance precisas: PAN en el escritorio, LAN dentro de un edificio, CAN en un campus, MAN en una ciudad, WAN en áreas extensas y WLAN para cobertura local inalámbrica.
:::

## Lo que necesita saber

### Términos de alcance según geografía y control

Una red de área personal, o PAN, cubre unos pocos metros alrededor de una persona, típicamente enlaces Bluetooth entre un teléfono, auriculares, reloj y laptop. Una red de área local, o LAN, cubre un edificio o un sitio contiguo bajo una sola administración. Una red de área de campus, o CAN, une varios edificios de una misma organización, como un campus universitario con su propia fibra entre edificios. Una red de área metropolitana, o MAN, abarca una ciudad, a menudo construida por un proveedor como servicio para varios clientes. Una red de área amplia, o WAN, abarca regiones o países y normalmente utiliza circuitos de proveedor, internet o túneles VPN sobre ellos.

El alcance trata de cobertura y administración, no de una única tecnología. Una LAN puede ser cableada, inalámbrica o ambas. Una LAN doméstica usa las mismas ideas de reenvío que una LAN de oficina. Un enlace WAN puede ser fibra dedicada, internet de banda ancha, datos celulares o una ruta satelital. La propiedad importa para el diagnóstico. Dentro de una LAN la organización posee switches, cableado y direccionamiento. A través de una WAN el proveedor posee partes de la ruta, por lo que la evidencia debe reunirse en los puntos de entrega y los tickets deben nombrar el circuito o servicio.

WLAN significa LAN inalámbrica. Es una LAN cuya capa de acceso utiliza radio, normalmente IEEE 802.11 Wi-Fi. La palabra WLAN no significa área amplia, a pesar de incluir la letra W. Una WLAN dentro de una tienda sigue siendo una LAN. Los datos móviles celulares son un servicio WAN inalámbrico de un operador. Una PAN Bluetooth, una WLAN Wi-Fi, una LAN Ethernet cableada y una WAN de proveedor son cuatro alcances distintos que pueden aparecer al mismo tiempo en una misma laptop.

### Topología física frente a topología lógica

La topología física describe cómo están dispuestos realmente los dispositivos y los cables. La topología lógica describe cómo fluyen las tramas. Una topología física en estrella conecta cada dispositivo a un switch central, que es el patrón normal en oficinas y hogares. Una topología en bus usaba históricamente un cable compartido con terminadores. Un anillo pasa los datos alrededor de un bucle. Una malla conecta muchos dispositivos con múltiples rutas. Las topologías física y lógica pueden diferir: dispositivos cableados en estrella hacia un switch siguen compartiendo un dominio de difusión, por lo que lógicamente la Ethernet temprana se comportaba como un medio compartido aunque el cableado pareciera una estrella.

Los enlaces punto a punto transportan tráfico entre exactamente dos puntos finales, como dos routers unidos por un circuito dedicado o dos edificios unidos por un par de fibra. Los diseños multipunto comparten un medio entre muchas estaciones. La Ethernet conmutada moderna es multipunto a escala de LAN con un switch arbitrando tramas, mientras que cada enlace de acceso es lógicamente punto a punto entre host y switch. Las opciones del examen suelen evaluar esa distinción con diagramas. Cuente los cables para la forma física. Siga la ruta de la trama para el comportamiento lógico.

La elección de topología equilibra costo, resiliencia y simplicidad. El cableado en estrella es económico de ampliar y una toma dañada rara vez afecta a otras tomas. Los diseños en anillo y malla añaden redundancia de ruta a mayor costo y complejidad. Las cadenas en margarita de pequeños switches son habituales bajo escritorios, pero crean puntos únicos de fallo donde un switch desenchufado aísla todo lo que está aguas abajo. En un ticket, un diagrama que muestra switches de escritorio en cadena explica caídas intermitentes de toda una fila mejor que cualquier ajuste individual del host.

### Dispositivos y límites en cada alcance

Dentro de una LAN, los switches de capa 2 reenvían tramas por dirección MAC y los dispositivos de capa 3 enrutan entre subredes. Los puntos de acceso sirven de puente para clientes Wi-Fi hacia la LAN cableada. Dentro de una CAN, los switches de edificio se conectan mediante enlaces troncales y el enrutamiento decide entre subredes del campus. Dentro de una MAN o WAN, los routers del proveedor y los routers de borde del cliente se encuentran en un punto de demarcación. El cliente controla el equipamiento del lado cercano. El proveedor controla el servicio más allá de la entrega. Conocer el límite le indica al técnico qué puede comprobarse localmente y qué debe escalarse con detalles del circuito.

El direccionamiento sigue al alcance. Una LAN usa rangos de direcciones privadas entregados por DHCP local. Cada sitio en una WAN necesita un plan de enrutamiento para que sus subredes sean alcanzables y no se superpongan. Dos sucursales que usan ambas 192.168.1.0/24 no pueden enrutar entre sí solo por IP sin maniobras con NAT. Por eso los diseños VPN asignan subredes distintas por sitio. El trabajo de renumeración durante fusiones suele provenir de rangos privados superpuestos elegidos de forma independiente en cada sitio.

Los servicios en la nube difuminan la geografía sin eliminar el alcance. Una laptop en una LAN de tienda llega a una aplicación en la nube a través de una ruta WAN o de internet. Desde el asiento del usuario se siente local. Desde el asiento de la red cruza la puerta de enlace predeterminada, un firewall, NAT y una ruta del proveedor. Las palabras de alcance mantienen el diagnóstico honesto: indique qué alcance cubrió cada prueba, como emparejamiento PAN, asociación WLAN, conmutación LAN o enrutamiento WAN.

## Cómo funciona en la práctica

Dibuje la ruta del comercio en texto a continuación. La caja registradora alcanza al terminal de tarjetas local en la LAN de la tienda. El equipo de oficina administrativa alcanza al servidor del almacén a través de la VPN de internet.

```
LAN de la tienda
Caja registradora 192.168.20.11
Terminal de tarjetas 192.168.20.12
Computadora administrativa 192.168.20.20 /24
Puerta de enlace predeterminada 192.168.20.1

A través de la WAN
Servidor del almacén 10.30.0.25 dentro de la VPN
Subred remota 10.30.0.0/24
Extremo del túnel en el borde del proveedor
```

La caja y el terminal de tarjetas comparten un dominio de difusión, por lo que las tramas locales no necesitan router. El servidor del almacén está en una subred distinta detrás de un router y un túnel, así que el equipo envía los paquetes a su puerta de enlace predeterminada. Si el terminal de tarjetas falla mientras el switch de la LAN de la tienda muestra luces de enlace, pruebe la toma local y el puerto del switch. Si solo falla el servidor del almacén, pruebe la puerta de enlace, el túnel, las reglas de firewall y la ruta del proveedor. Las etiquetas de alcance convierten una queja vaga de red en comprobaciones separadas de LAN y WAN con distintos responsables.

| Alcance | Cobertura habitual | Medios típicos | Control |
| --- | --- | --- | --- |
| PAN | Metros alrededor de una persona | Radio Bluetooth | Dispositivos personales |
| LAN | Un edificio o sitio | Ethernet, Wi-Fi | Propietario del sitio |
| CAN | Varios edificios cercanos | Troncal de fibra | Una organización |
| MAN | Área de una ciudad | Servicio de fibra de proveedor | Proveedor y cliente |
| WAN | Región, país, globo | Circuitos dedicados, internet, VPN | Proveedor y cliente |

### Revisión de ticket resuelto: identifica el alcance de la red antes de rastrear la ruta

Que el terminal de pago siga funcionando durante una interrupción de internet concuerda con una ruta local que no necesita la conexión remota al almacén. Los dispositivos de los escritorios y el equipo local pertenecen a la LAN de la tienda; si se usa cobertura inalámbrica, esta es WLAN. La segunda tienda, al otro lado de la ciudad, puede conectarse mediante una ruta metropolitana gestionada por un proveedor, mientras que el almacén al que se accede por VPN forma parte de una conexión lógica de área extensa. Estos términos describen el alcance, pero por sí solos no demuestran la ruta física. Dibuja por separado los dispositivos y enlaces físicos, el túnel lógico y la red del proveedor. Después, indica qué servicio es local a la tienda y cuál depende del proveedor o de la VPN. Si la autorización del terminal también se completa durante la interrupción, registra si usó un modo de transacción local u otra ruta, en vez de darlo por hecho. Una explicación útil para soporte indica a quien llama qué límite falló y cuál sigue disponible. Evita afirmar que todos los dispositivos están en una sola red solo porque pertenecen a la misma organización. Las etiquetas de alcance ayudan a elegir el equipo adecuado e identificar dónde debe comenzar la siguiente prueba.

:::predict El terminal de pago sigue funcionando durante una interrupción de internet, pero no se puede acceder a un servidor del almacén a través de VPN. ¿Qué distinción debería explicar el técnico?
El terminal puede usar una ruta local de la tienda, mientras que el acceso al almacén depende de una ruta remota por VPN o del proveedor. Identifica por separado la LAN y la conexión lógica de área extensa, y documenta la topología física aparte de la superposición VPN antes de asignar el límite del fallo.
:::

:::warning Errores comunes
- Llamar WLAN a todo servicio inalámbrico, incluidos los datos celulares WAN.
- Escuchar la palabra estrella y responder bus lógico sin verificar el comportamiento del switch.
- Usar subredes superpuestas en dos sitios y luego culpar al túnel VPN.
- Escalar al proveedor por un fallo en una toma local antes del punto de entrega.
- Tratar una aplicación en la nube como local de la LAN porque el icono está en el escritorio.
:::

:::exam-lens Enfoque del examen
- PAN es alcance personal, LAN es un sitio, CAN es un campus, MAN es un área metropolitana y WAN es área amplia.
- WLAN es una LAN inalámbrica, limitada a cobertura local.
- La topología física cuenta el cableado, la topología lógica sigue el flujo de tramas.
- Ethernet cableada en estrella a través de un switch es el patrón moderno común de LAN.
- Los planes de subred deben ser únicos por sitio para el enrutamiento WAN.
:::

## Resumen

- La geografía, la propiedad y el plan de direccionamiento definen el alcance.
- Una laptop puede usar rutas PAN, WLAN, LAN y WAN al mismo tiempo.
- La alcanzabilidad hacia la puerta de enlace prueba la LAN. La alcanzabilidad más allá de ella prueba el enrutamiento y los servicios WAN.
- Los enlaces punto a punto unen dos puntos finales, mientras que las LAN conmutadas comparten un dominio de difusión.
