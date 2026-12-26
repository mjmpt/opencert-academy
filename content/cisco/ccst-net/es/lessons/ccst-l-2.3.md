---
id: ccst-l-2.3
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.3
lang: es
title: Direcciones IPv6 y formatos de prefijo
summary: Identificar tipos de direcciones IPv6 y formatos de prefijo, incluida la compresión, el alcance local de enlace, bucle invertido, unicast
  global y autoconfiguración.
origin: ai-draft
sources:
- url: https://www.rfc-editor.org/rfc/rfc8200.txt
  title: Internet Protocol Version 6 Specification (RFC 8200)
  checked: 2026-12-09
  expect:
  - Internet Protocol Version 6
  - IPv6 header
- url: https://www.rfc-editor.org/rfc/rfc4861.txt
  title: Neighbor Discovery for IP Version 6 (RFC 4861)
  checked: 2026-12-09
  expect:
  - Neighbor Discovery
  - IPv6
- url: https://www.rfc-editor.org/rfc/rfc4862.txt
  title: IPv6 Stateless Address Autoconfiguration (RFC 4862)
  checked: 2026-12-09
  expect:
  - Stateless Address Autoconfiguration
  - IPv6 addresses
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
Una laptop moderna muestra dos direcciones en una interfaz: una dirección hexadecimal larga que comienza por 2400 y una dirección más corta que comienza por fe80. Un técnico principiante califica la segunda como inválida porque no se parece a las direcciones memorizadas de IPv4. Ambas son válidas. Una es una dirección unicast global enrutada a través de redes. La otra es local de enlace, utilizable únicamente en el enlace local y emparejada con el descubrimiento de vecinos. IPv6 elimina NAT del diseño normal, amplía el espacio de direcciones más allá de lo contable y escribe direcciones en una forma hexadecimal más amplia que recompensa conocer las reglas de compresión.
:::

## Lo que necesita saber

### Formato, compresión y ceros iniciales

Una dirección IPv6 tiene 128 bits escritos como ocho grupos de cuatro dígitos hexadecimales separados por dos puntos, como 2001:0db8:0000:0000:0000:ff00:0042:8329. Los ceros iniciales dentro de un grupo pueden omitirse, por lo que 2001:db8:0:0:0:ff00:42:8329 es la misma dirección. Una secuencia de grupos consecutivos de ceros puede reemplazarse por dos puntos dobles, una sola vez en una dirección. La dirección toda de ceros escrita como :: es la dirección no especificada. La dirección de bucle invertido (loopback) es ::1. Los errores de compresión en preguntas de examen incluyen usar :: dos veces, lo que vuelve ambigua la dirección, o estirar un único grupo de ceros hacia :: cuando ceros explícitos serían más claros.

Los dígitos hexadecimales van de 0 a 9 y de a a f en cada cuarteto de bits. Cada grupo contiene 16 bits. Ocho grupos dan los 128 bits completos. La notación mixta con una dirección IPv4 final aparece en contextos de transición y debe reconocerse sin temor. Las mayúsculas o minúsculas no importan en los grupos hexadecimales. Un prefijo indica los bits iniciales de red, escritos como dirección barra longitud, como 2001:db8:85a3::/48 para una asignación estilo sitio o 2400:cb00:2048:1::/64 para una sola LAN. Las LAN usan comúnmente /64, lo que deja 64 bits de identificador de interfaz para los hosts.

El pensamiento en prefijos reemplaza al pensamiento en máscaras de subred. Comparar los primeros N bits decide si dos direcciones comparten una red. Una LAN /64 significa que los primeros cuatro grupos forman la parte de red en asignaciones típicas. Los hosts construyen identificadores de interfaz mediante autoconfiguración sin estado, extensiones de privacidad o asignación por DHCPv6. El personal de soporte lee el prefijo para decidir entrega local frente a remota y luego usa descubrimiento de vecinos para resolver el siguiente salto local de enlace.

### Tipos y alcances de direcciones

Las direcciones unicast globales son enrutables a través de internet, tomadas actualmente de 2000::/3 en la práctica, con asignaciones conocidas que comienzan por 2001:, 2400: y 2600:. Las direcciones locales de enlace comienzan por fe80::/10 y son válidas únicamente en un enlace. Toda interfaz IPv6 tiene una dirección local de enlace. Los nombres locales de enlace a menudo necesitan un identificador de zona en algunos sistemas cuando existen varias interfaces, escrito con un signo de porcentaje y nombre de interfaz en ejemplos estilo Linux. El bucle invertido ::1 nunca sale del host. La dirección no especificada :: aparece como origen antes de que exista una dirección. Las direcciones de multidifusión comienzan por ff00::/8 y sirven para entrega a grupos como solicitud de router y descubrimiento de vecinos.

Las direcciones locales únicas de fc00::/7 sirven para direccionamiento de tipo privado dentro de una organización. Son globalmente únicas en sentido estadístico aunque no se enrutan en la internet pública. Los ejemplos de documentación suelen usar 2001:db8::/32, un prefijo de documentación reservado que nunca debe aparecer en producción. Las preguntas del examen usan prefijos de documentación en escenarios, así que reconozca el bloque reservado por su comportamiento en lugar de tratar toda dirección 2001 como de documentación. Las direcciones globales de producción provienen de asignaciones de proveedor.

Las direcciones anycast comparten una misma dirección entre un grupo de servidores, y el enrutamiento entrega el tráfico al miembro más cercano. La difusión (broadcast) no existe en IPv6. Las funciones que antes atendía la difusión, notablemente la resolución de direcciones y el descubrimiento de routers, pasaron a grupos de multidifusión gestionados por el descubrimiento de vecinos. Un técnico que busca una dirección de difusión en los ajustes IPv6 no encontrará ninguna, por diseño. La detección de direcciones duplicadas sigue ejecutándose antes de usar una dirección, escuchando conflictos en el enlace.

### Asignación de direcciones y descubrimiento de vecinos

La autoconfiguración de direcciones sin estado, SLAAC, permite que un host construya una dirección global a partir de un prefijo anunciado por el router más un identificador de interfaz formado por sí mismo. Los routers anuncian prefijos en mensajes de anuncio de router (Router Advertisement). Los hosts también forman una dirección local de enlace de inmediato y ejecutan detección de direcciones duplicadas. DHCPv6 puede suministrar direcciones con estado, suministrar únicamente detalles DNS mientras SLAAC suministra direcciones, o ejecutarse en modo sin estado para otros parámetros según las banderas. Los valores de la bandera Managed y de la bandera Other configuration en los anuncios indican a los hosts qué modo seguir.

El descubrimiento de vecinos reemplaza a ARP con mensajes ICMPv6. La solicitud de vecino (Neighbor Solicitation) pregunta quién posee una dirección en el enlace. El anuncio de vecino (Neighbor Advertisement) responde con la dirección de capa de enlace. La solicitud de router pide prefijos y valores predeterminados a los routers. El anuncio de router los suministra periódicamente y bajo demanda. Los mensajes Redirect informan a un host de un mejor primer salto en el mismo enlace. El ping para IPv6 sigue usando eco ICMPv6, y las reglas de firewall que bloquean todo ICMPv6 pueden romper el descubrimiento y el manejo de mensajes de ruta, a diferencia de muchas costumbres de IPv4.

Los hosts de doble pila ejecutan IPv4 e IPv6 juntos. Las preferencias Happy Eyeballs en resolvedores y navegadores pueden probar IPv6 primero y retroceder a IPv4. Por tanto, un sitio con IPv6 roto puede mostrar demoras mientras IPv4 responde bien, o a la inversa. Los pasos de soporte reflejan la lógica IPv4 vestida de IPv6: lea las direcciones globales y locales de enlace, lea la ruta predeterminada, haga ping a la dirección local de enlace o global de la puerta de enlace, pruebe la resolución de nombres e inspeccione las entradas de la caché de vecinos. Los comandos ip -6 address show e ip -6 neighbor show en Linux hacen visible cada alcance.

## Cómo funciona en la práctica

Inspeccione los alcances IPv6 en Linux y luego compruebe la entrega local de enlace hacia el vecino puerta de enlace. Windows muestra los mismos alcances dentro de la salida de ipconfig.

```
Comprobaciones IPv6 en Linux
ip -6 address show
ip -6 route show
ip -6 neighbor show

Comprobación IPv6 en Windows
ipconfig

Ejemplo de dirección global
2400:cb00:2048:1:8d3:1ff:fe4e:5a7b /64
Ruta predeterminada mediante siguiente salto local de enlace fe80
```

Una dirección global que comienza por 2400 pertenece al espacio unicast global y es enrutable. El siguiente salto fe80 es local de enlace, lo cual es correcto para un primer salto en la LAN. La caché de vecinos debe listar la dirección MAC de la puerta de enlace frente a esa entrada local de enlace después de que circule tráfico. Hacer ping a una dirección global por nombre prueba los datos DNS AAAA más el descubrimiento. Los modos de fallo se separan limpiamente: ausencia de dirección global sugiere fallos de anuncio o asignación, dirección global sin ruta sugiere fallos de puerta de enlace, y vecino resuelto sin respuesta sugiere fallos de enlace o firewall.

| Tipo | Prefijo | Alcance | Propósito |
| --- | --- | --- | --- |
| Unicast global | 2000::/3 en la práctica | Enrutable en internet | Direccionamiento normal de hosts |
| Local de enlace | fe80::/10 | Un enlace | Primer salto y descubrimiento |
| Bucle invertido | ::1 | El propio host | Pruebas locales |
| Multidifusión | ff00::/8 | Entrega a grupo | Descubrimiento y servicios |
| Local única | fc00::/7 | Una organización | Direccionamiento de tipo privado |

:::predict Evidencia: el portátil tiene una dirección unicast global y una dirección local de enlace fe80 en la misma interfaz. ¿Qué dirección permite comunicarse con un dispositivo vecino en el enlace local y por qué fe80 no es inválida?
La dirección fe80 es válida para la comunicación en el enlace local y el descubrimiento de vecinos. Su alcance termina en ese enlace, así que no debe usarse para un destino al que se llega mediante un router. La dirección unicast global puede usarse para la comunicación enrutada cuando el prefijo y la ruta lo permiten. Registra ambas direcciones con su alcance en lugar de quitar la dirección local de enlace como si fuera un duplicado.
:::

:::warning Errores comunes
- Usar dos puntos dobles dos veces en una misma dirección.
- Tratar las direcciones locales de enlace fe80 como errores. Toda interfaz tiene una.
- Buscar una dirección de difusión en la configuración IPv6. IPv6 usa multidifusión en su lugar.
- Bloquear todo ICMPv6 en un firewall y romper el descubrimiento de vecinos.
- Confundir el prefijo de documentación 2001:db8::/32 con una asignación de producción.
:::

:::exam-lens Enfoque del examen
- IPv6 tiene 128 bits en ocho grupos hexadecimales.
- Los dos puntos dobles pueden aparecer una vez y comprimen grupos de ceros.
- Local de enlace fe80::/10 es automático en cada interfaz.
- SLAAC construye direcciones globales a partir de anuncios de router.
- El descubrimiento de vecinos reemplaza a ARP y usa ICMPv6.
:::

## Resumen

- La longitud de prefijo decide entrega local frente a remota.
- Los alcances global, local de enlace, bucle invertido, multidifusión y local único deben nombrarse correctamente.
- La detección de direcciones duplicadas protege cada dirección nueva.
- Los fallos de doble pila pueden ocultarse tras el retroceso entre familias de direcciones.
- Lea la caché de vecinos para demostrar la resolución de capa de enlace en IPv6.
