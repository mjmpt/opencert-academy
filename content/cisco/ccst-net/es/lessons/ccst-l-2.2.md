---
id: ccst-l-2.2
exam: ccst-net
exam_version: objective domain PDF 'CCST Networking Objective Domain' (version and date not stated in the PDF)
objective_ids:
- ccst-2.2
lang: es
title: Formatos de subred IPv4 y notación de barra
summary: Identificar formatos de subred IPv4 mediante máscaras de subred, notación de barra, direcciones de red y difusión, dominios de difusión
  y método de cálculo.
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
- url: https://man7.org/linux/man-pages/man8/ip-address.8.html
  title: ip-address(8) Linux manual page
  checked: 2026-12-09
  expect:
  - protocol address management
  - ip address command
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
Un técnico hereda un armario de switches sin documentación. Un equipo muestra 192.168.10.77 con máscara 255.255.255.0. Otro muestra 192.168.11.20 con la misma máscara. Una impresora en 192.168.10.250 rechaza el tráfico del segundo equipo pero funciona para el primero. Un principiante supone que la impresora está dañada. La aritmética de subredes indica otra cosa: el primer equipo y la impresora comparten una red, el segundo equipo está en la red vecina y el tráfico entre ellos necesita un router. La notación de barra comprime esa aritmética en un solo número, y el examen espera conversión fluida entre máscaras y longitudes de prefijo.
:::

## Lo que necesita saber

### Red, difusión y rango de hosts utilizables

Una dirección IPv4 tiene 32 bits escritos como cuatro octetos decimales. Una máscara de subred marca qué bits pertenecen a la parte de red y cuáles pertenecen a la parte de host. Un bit de máscara en 1 significa red. Un bit de máscara en 0 significa host. La dirección de red tiene todos los bits de host en cero. La dirección de difusión (broadcast) tiene todos los bits de host en uno. Las direcciones de host utilizables se sitúan entre ambas en subredes ordinarias. Por ejemplo, 192.168.10.0/24 tiene máscara 255.255.255.0, red 192.168.10.0, difusión 192.168.10.255 y hosts utilizables de 192.168.10.1 a 192.168.10.254.

La notación de barra indica el conteo de bits de red. /24 significa 24 bits de red y 8 bits de host, lo que da 256 direcciones en total y 254 utilizables de forma ordinaria. /25 significa 25 bits de red y 7 bits de host, lo que da 128 direcciones y 126 utilizables, y divide una antigua /24 en las redes .0 y .128. /16 da 65536 direcciones. /30 da 4 direcciones con 2 utilizables, un tamaño clásico para enlaces de router punto a punto. Cantidades mayores de hosts requieren números de prefijo menores, porque se destinan menos bits de máscara a la parte de red.

Los hosts deben coincidir en dirección y máscara juntas. Un host en 192.168.10.77/24 cree que 192.168.10.250 es local. Un host en 192.168.11.20/24 cree que la misma impresora es remota y envía sus tramas a una puerta de enlace predeterminada. Si no existe ruta de router, la comunicación falla incluso con un cableado perfecto. Las máscaras discordantes son un fallo sutil clásico: un lado dice local, el otro lado dice remoto, y una dirección del tráfico puede seguir pareciendo funcionar a través de un router mientras la otra falla.

### Dominios de difusión y el papel de la máscara

Un dominio de difusión es el conjunto de interfaces que reciben una trama de difusión de capa 2. Los switches reenvían difusiones por todos los puertos de la misma VLAN. Los routers no reenvían difusiones ordinarias entre subredes. Una subred normalmente equivale a un dominio de difusión, aunque un diseño de VLAN puede asignar varias subredes a un dominio de difusión como mala práctica. Por lo tanto, las solicitudes de difusión DHCP permanecen dentro de la subred local a menos que un agente de retransmisión las reenvíe. Un equipo que solo funciona tras configurar una dirección estática puede estar fallando en la entrega de difusión DHCP a través de un límite enrutado sin retransmisión.

La división en subredes divide una red grande en dominios de difusión más pequeños para limitar el tráfico de difusión, mejorar la estructura de direccionamiento y alinearse con sitios físicos. Hay costos asociados: cada subred nueva necesita interfaces de router o direcciones de puerta de enlace, los planes de direcciones deben evitar superposiciones y la sumarización exige planificación para las tablas de enrutamiento. El enmascaramiento de subred de longitud variable (VLSM) asigna distintas longitudes de prefijo a distintas necesidades, como /24 para una VLAN de usuarios, /27 para un grupo pequeño de servidores y /30 para enlaces de router. Las preguntas del examen recompensan calcular el tamaño de bloque desde el octeto interesante.

El octeto interesante es el primer octeto donde la máscara no es ni 0 ni 255. El tamaño de bloque equivale a 256 menos el valor de la máscara en ese octeto. Con la máscara 255.255.255.192 el tamaño de bloque es 64, por lo que las redes comienzan en .0, .64, .128 y .192 en el último octeto. Con la máscara 255.255.224.0 el tamaño de bloque es 32 en el tercer octeto. Los límites de red siempre caen en múltiplos del tamaño de bloque. Esa única regla resuelve la mayoría de las preguntas sin calculadora.

### Método de cálculo sin calculadora

Paso uno: decida la cantidad necesaria de hosts. Sume dos para red y difusión a menos que la pregunta indique un caso especial. Paso dos: elija los bits de host de modo que dos elevado al número de bits de host, menos dos, cubra la necesidad. Sesenta hosts necesitan siete bits de host porque 2 elevado a 7 menos 2 equivale a 126, mientras que seis bits dan solo 62. Paso tres: la longitud de prefijo equivale a 32 menos los bits de host. Paso cuatro: halle la red aplicando la máscara a la dirección, o verifique una red candidata comprobando que sea múltiplo del tamaño de bloque.

Las comprobaciones prácticas de límites detectan errores. La dirección 192.168.10.130 con máscara /25 pertenece a la red 192.168.10.128, difusión 192.168.10.255, utilizables .129 a .254. La misma dirección con /24 pertenece a la red 192.168.10.0. La dirección 10.20.30.40 con máscara 255.255.255.224 tiene tamaño de bloque 32 en el último octeto, por lo que su red es .32 y la difusión es .63. Escribir red, difusión, primera utilizable y última utilizable para cada subred evita errores por uno en el papel del examen y en las notas del ticket.

Los hábitos de documentación reflejan el método. Registre dirección, longitud de prefijo, máscara, puerta de enlace, red y difusión para cada subred. Registre qué direcciones están reservadas para dispositivos de red, servidores, impresoras y grupos DHCP. Reserve rangos para que DHCP nunca entregue la dirección de la puerta de enlace. La mayoría de los incidentes de direccionamiento en sitios pequeños son fallos de documentación agravados por un error tipográfico de máscara en un dispositivo. La calculadora de subredes es una herramienta de verificación, nunca un sustituto de comprender los límites de bloque.

## Cómo funciona en la práctica

Use Windows para leer una dirección y una máscara activas, y luego aplique la regla del tamaño de bloque para hallar a mano sus direcciones de red y difusión.

```
Comprobar la dirección en Windows
ipconfig

Cálculo manual para 192.168.10.130 con máscara 255.255.255.192
Tamaño del bloque en el último octeto: 256 menos 192 es igual a 64
Redes: .0, .64, .128, .192
130 cae dentro del bloque .128
Red 192.168.10.128, difusión 192.168.10.191
Rango utilizable .129 a .190
```

La máscara 255.255.255.192 es un /26. Los bits de host equivalen a seis, dando 64 direcciones totales y 62 utilizables. La dirección .130 cae dentro de la red .128. Un par en .70 cae en la red .64, por lo que el tráfico entre .130 y .70 cruza un router a pesar de caer dentro de la misma costumbre previa de /24. El cálculo explica el comportamiento de la impresora del escenario sin tocar la impresora. La salida activa de ipconfig aporta los datos de entrada de dirección y máscara. La aritmética de bloques aporta el veredicto.

| Prefijo | Máscara | Direcciones totales | Hosts utilizables |
| --- | --- | --- | --- |
| /16 | 255.255.0.0 | 65536 | 65534 |
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /30 | 255.255.255.252 | 4 | 2 |

:::predict Evidencia: 192.168.10.77/24 llega a 192.168.10.250, mientras que 192.168.11.20/24 no. ¿Qué dispositivo gestiona el tráfico del segundo PC hacia la impresora?
El segundo PC considera remota a la impresora porque su red /24 es 192.168.11.0 y la impresora está en 192.168.10.0/24. Envía el tráfico a su puerta de enlace predeterminada. Confirma que la puerta de enlace tenga una ruta a la subred de la impresora y que la ruta de retorno de la impresora use una puerta de enlace válida. Las direcciones y máscaras ya demuestran que no están en la misma subred; cambiar la impresora no repararía la falta de una ruta entre redes.
:::

:::warning Errores comunes
- Tratar la dirección de red o la dirección de difusión como una dirección de host ordinaria.
- Usar valores predeterminados de clase en lugar de la máscara indicada.
- Olvidar restar dos por red y difusión al dimensionar subredes.
- Suponer que los mismos tres primeros octetos siempre significan misma subred. La máscara decide.
- Entregar direcciones estáticas dentro del grupo DHCP y crear fallos de dirección duplicada.
:::

:::exam-lens Enfoque del examen
- Los bits en 1 de la máscara son bits de red. Los bits en 0 son bits de host.
- El número tras la barra cuenta los bits de red sobre 32.
- El tamaño de bloque equivale a 256 menos el valor de la máscara en el octeto interesante.
- Los hosts utilizables normalmente equivalen al total de direcciones menos dos.
- Una subred normalmente equivale a un dominio de difusión, y los routers detienen las difusiones.
:::

## Resumen

- Cada subred necesita identificar red, difusión, primera utilizable y última utilizable.
- La longitud de prefijo y la máscara son dos notaciones para un mismo límite.
- El dimensionamiento de hosts suma dos y luego redondea hacia arriba a una potencia de dos.
- Las máscaras discordantes crean creencias locales unilaterales que fallan en la práctica.
- Los grupos DHCP deben excluir puertas de enlace y direcciones de infraestructura reservadas.
