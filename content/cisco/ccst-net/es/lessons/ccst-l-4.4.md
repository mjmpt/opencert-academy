---
id: ccst-l-4.4
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-4.4
lang: es
title: Conceptos básicos de enrutamiento
summary: Explique las puertas de enlace predeterminadas, la entrega local frente a la remota y los switches de capa 2 frente a los de capa 3 en
  el enrutamiento básico.
origin: ai-draft
sources:
- url: https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ipconfig
  title: ipconfig (Windows Commands)
  checked: 2026-12-09
  expect:
  - subnet mask
  - default gateway
  - Dynamic Host Configuration Protocol (DHCP)
- url: https://www.rfc-editor.org/rfc/rfc1918.txt
  title: Address Allocation for Private Internets (RFC 1918)
  checked: 2026-12-09
  expect:
  - private address space
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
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
Un empleado traslada un portátil de la planta baja a un escritorio del primer piso. El cable es más largo, el punto de pared es nuevo y el empleado llama para decir que Internet sigue funcionando pero el servidor de archivos del equipo no. El servidor de archivos está en la subred de la planta baja. El escritorio nuevo está en una subred del primer piso cuya puerta de enlace es un switch de capa 3 para un área heredada. La mitad de la historia es direccionamiento. La otra mitad es la capa del dispositivo. El enrutamiento decide entre redes. La conmutación decide dentro de una. El examen evalúa esa frase con muchos disfraces.
:::

## Lo que necesita saber

### La entrega local no necesita router

Un host compara la dirección IP de destino con su propia dirección y máscara. Si el destino cae dentro de la red local, el host resuelve la dirección MAC de destino directamente con ARP en IPv4 o descubrimiento de vecinos en IPv6 y envía tramas directo al par. Los switches reenvían esas tramas dentro del dominio de difusión. No participa ninguna puerta de enlace predeterminada. Por lo tanto, los servidores de archivos, impresoras y puntos de acceso de la misma subred funcionan durante caídas de router, un dato de aislamiento útil durante incidentes.

Si el destino cae fuera de la red local, el host envía los paquetes a su puerta de enlace predeterminada. La trama del primer salto va hacia la dirección MAC de la puerta de enlace. La puerta de enlace lee la dirección IP de destino, consulta su tabla de enrutamiento y reenvía el paquete hacia el siguiente salto. Cada router repite la decisión y reconstruye la cabecera de capa de enlace. El router final entrega el paquete en la LAN de destino a la dirección MAC de destino o puerta de enlace de esa LAN. Local frente a remoto es una comparación de máscara por paquete, no una propiedad del dispositivo.

Los errores de configuración de puerta de enlace predeterminada se presentan exactamente como predice la lógica del escenario. Una dirección de puerta de enlace equivocada envía el tráfico remoto a un host o a un espacio vacío que no puede enrutar. Una puerta de enlace ausente deja funcionando el tráfico local mientras falla todo lo remoto. Una dirección de puerta de enlace dentro de una subred distinta a la máscara del host viola el diseño básico incluso cuando algunos sistemas operativos la aceptan. La prueba del ticket es sencilla: haga ping a la puerta de enlace, luego haga ping a un host remoto por dirección y después pruebe el servicio por nombre.

### Tablas de enrutamiento y decisiones de siguiente salto

Una tabla de enrutamiento enumera redes de destino, longitudes de prefijo o máscaras, direcciones de siguiente salto, interfaces de salida y valores de preferencia llamados métricas o distancia administrativa según la terminología del fabricante. Las rutas conectadas describen subredes directamente conectadas. Las rutas estáticas son introducidas por administradores para rutas conocidas. Los protocolos dinámicos aprenden rutas de los vecinos. La ruta predeterminada 0.0.0.0/0 coincide con todo destino no cubierto por un prefijo más largo. La coincidencia de prefijo más largo es la regla rectora: la ruta más específica gana sin importar el orden en una tabla impresa.

Los routers reenvían entre dominios de difusión y entre ámbitos de direcciones de capa de red. Decrementan el campo de tiempo de vida de IPv4. Al llegar a cero el paquete se descarta y puede devolverse un mensaje ICMP de tiempo excedido, comportamiento que aprovecha traceroute. IPv6 utiliza un límite de saltos con propósito paralelo. Los routers también participan en NAT en los límites y listas de control de acceso que filtran tráfico enrutado. Por lo tanto, un dispositivo de capa 3 cambia tanto la ruta como a veces el tratamiento del paquete, a diferencia de un switch puro.

La asimetría merece respeto. El tráfico de retorno necesita una ruta de vuelta. Las reglas unidireccionales de firewall, el estado de NAT y las rutas asimétricas de proveedor rompen la simetría de la conversación incluso cuando los pings salientes parecen salir correctamente. Los tickets que registran solo pruebas salientes pasan por alto fallas de la ruta de retorno. Pruebe ambos sentidos con extremos nombrados y registre dónde se detienen las respuestas. Traceroute desde cada lado, recopilado con guía del ingeniero, convierte la asimetría de rumor en coordenadas.

### Switches de capa 2 frente a switches de capa 3

Un switch de capa 2 reenvía tramas por dirección MAC dentro de uno o más dominios de difusión VLAN. Aprende direcciones MAC de origen por puerto, inunda tramas unicast desconocidas y de difusión dentro de la VLAN y filtra destinos conocidos. No mantiene una tabla de enrutamiento IP para subredes ordinarias de hosts, aunque puede poseer una dirección de administración para gestionarlo. Esa dirección de administración sirve para alcanzar el switch, no para enrutar tráfico de hosts. Confundir el direccionamiento de administración con el servicio de puerta de enlace es un error recurrente de nivel inicial.

Un switch de capa 3 enruta paquetes entre VLAN en hardware a velocidad de cable en diseños modernos. Las interfaces enrutadas transportan subredes IP directamente. Las interfaces virtuales conmutadas proporcionan a cada VLAN una dirección de puerta de enlace en el switch. Las rutas estáticas conectan el switch con routers centrales o firewalls. Los puertos de acceso siguen conmutando tramas dentro de una VLAN. Por lo tanto, un mismo chasis realiza ambas tareas en diferentes tipos de interfaz. Las preguntas de examen consultan qué dispositivo enruta entre VLAN. La respuesta es el switch de capa 3 o router que atiende esas puertas de enlace de VLAN.

La elección depende de la escala y la política. Los sitios pequeños enrutan en un router o firewall en el borde y conmutan todo localmente en capa 2. Los diseños de campus enrutan entre VLAN de edificios en switches de capa 3 de distribución y mantienen los switches de borde en capa 2. Los diseños en la nube colocan el enrutamiento en dispositivos virtuales y entramados de proveedor. La regla de nivel inicial sigue siendo portátil: las tramas dentro de un dominio de difusión necesitan conmutación, los paquetes entre subredes necesitan enrutamiento y la dirección de puerta de enlace nombra al dispositivo que realiza la segunda tarea.

## Cómo funciona en la práctica

Demuestre la entrega local frente a la remota desde una PC Windows. Haga ping a una impresora de la misma subred, a la puerta de enlace y a un servidor de oficina remota por dirección.

```
Pruebas de entrega en Windows
ipconfig
ping 192.168.20.50
ping 192.168.20.1
ping 10.30.5.25
tracert 10.30.5.25
```

Una respuesta de la impresora demuestra entrega local sin router. Una respuesta de la puerta de enlace demuestra preparación para enrutamiento de primer salto. Una respuesta de 10.30.5.25 demuestra la ruta enrutada completa y la ruta de retorno. `tracert` muestra cada salto de enrutamiento por dirección, confirmando dónde cruza redes el paquete. Si la impresora responde y la puerta de enlace no, el cableado, la VLAN o el direccionamiento de puerta de enlace tienen la falla. Si la puerta de enlace responde y el servidor remoto no, las tablas de enrutamiento, los firewalls, los túneles o la LAN remota toman las siguientes comprobaciones.

| Punto de decisión | Comportamiento del host | Dispositivo implicado | Significado de falla |
| --- | --- | --- | --- |
| Destino en subred local | Resuelve MAC del par directo | Solo switches | Falla de enlace, VLAN o par |
| Destino remoto | Trama hacia MAC de puerta de enlace | Router o switch de capa 3 | Falla de puerta de enlace o enrutamiento |
| Puerta de enlace responde, remoto mudo | El paquete sale bien | Dispositivos más allá del primer salto | Ruta, firewall, túnel, LAN remota |
| Lo local funciona durante caída del router | Sin puerta de enlace en la ruta | Ninguno para ese flujo | Comportamiento esperado, úselo como evidencia |

:::predict Una laptop llega a la impresora 192.168.20.50 y a la puerta de enlace 192.168.20.1, pero el servidor remoto 10.30.5.25 no responde. ¿Qué función de red debería investigarse a continuación?
Hay evidencia de que la conmutación local y el primer salto funcionan, así que investiga la ruta enrutada, las políticas y la ruta de retorno con el ingeniero de redes.
:::

:::warning Errores comunes
- Enviar tráfico de la misma subred a la puerta de enlace en las explicaciones.
- Tratar una dirección IP de administración de switch como puerta de enlace de hosts.
- Olvidar las rutas de retorno cuando las pruebas salientes tienen éxito.
- Leer tablas de enrutamiento de arriba abajo en lugar de prefijo más largo primero.
- Culpar al cable del escritorio trasladado cuando solo cambió el direccionamiento remoto.
:::

:::exam-lens Enfoque del examen
- La comparación de máscara decide local frente a remoto por paquete.
- La puerta de enlace predeterminada recibe tramas para destinos remotos.
- La coincidencia de prefijo más largo elige la ruta.
- Los switches de capa 2 reenvían tramas dentro de las VLAN.
- Los switches de capa 3 enrutan entre VLAN y subredes.
:::

## Resumen

- El éxito local durante una caída de router es oro para el diagnóstico.
- Una puerta de enlace equivocada o ausente rompe únicamente el tráfico remoto.
- Las tablas de enrutamiento contienen rutas conectadas, estáticas y aprendidas.
- Las rutas de retorno deben probarse explícitamente.
- Traceroute ubica fallas enrutadas salto a salto.
