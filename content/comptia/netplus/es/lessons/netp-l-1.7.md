---
id: netp-l-1.7
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.7]
lang: es
title: "Direccionamiento IPv4 y subnetting"
summary: "Clases de direcciones, rangos privados y especiales, notación CIDR, máscaras de subred y la aritmética para dividir una red en subredes."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc1918
    title: "RFC 1918, Address Allocation for Private Internets (IETF)"
    checked: 2026-11-23
    expect: ["private internets"]
  - url: https://www.rfc-editor.org/rfc/rfc4632
    title: "RFC 4632, Classless Inter-domain Routing (CIDR) (IETF)"
    checked: 2026-11-23
    expect: ["prefix"]
  - url: https://www.rfc-editor.org/rfc/rfc3927
    title: "RFC 3927, Dynamic Configuration of IPv4 Link-Local Addresses (IETF)"
    checked: 2026-11-23
    expect: ["169.254"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Nueva planta agota direcciones IPv4 en una red /24 plana
Una empresa en crecimiento tiene asignado el bloque `192.168.10.0/24` para su oficina y necesita cuatro redes separadas: 50 empleados, 25 servidores e impresoras, 12 invitados y una red de gestión con 6 dispositivos. El ingeniero de red debe dividir ese único `/24` en subredes de los tamaños adecuados, sin solapamientos, y dejar espacio para crecer. Hacerlo mal significa dispositivos que no se alcanzan entre sí o un bloque que se queda sin direcciones en seis meses.
:::

## Calcular máscaras IPv4, bloques CIDR y hosts utilizables

### Anatomía de una dirección IPv4

Una dirección IPv4 tiene 32 bits, escritos como cuatro octetos en decimal, como `192.168.10.37`. La **máscara de subred** indica qué bits identifican la red y cuáles identifican el host. `255.255.255.0` tiene 24 unos seguidos de 8 ceros, que se escribe **/24** en notación CIDR (enrutamiento entre dominios sin clases, RFC 4632). Todo lo que forma la parte de red debe coincidir para que dos hosts estén en la misma subred. Un host que detecta que el destino está fuera de su subred envía el paquete a su puerta de enlace predeterminada.

### Clases y rangos privados

El direccionamiento con clases es histórico, pero los nombres siguen apareciendo en el examen.

| Clase | Primer octeto | Máscara por defecto | Uso |
|---|---|---|---|
| A | 1 a 126 | /8 | Redes muy grandes |
| B | 128 a 191 | /16 | Redes medianas |
| C | 192 a 223 | /24 | Redes pequeñas |
| D | 224 a 239 | no aplica | Multicast |
| E | 240 a 255 | no aplica | Reservada |

`127.0.0.0/8` es loopback (`127.0.0.1` apunta al propio host).

Las **direcciones privadas** (RFC 1918) no se enrutan por Internet público y las reutiliza cualquier organización:

| Rango | CIDR | Direcciones |
|---|---|---|
| 10.0.0.0 a 10.255.255.255 | 10.0.0.0/8 | 16.777.216 |
| 172.16.0.0 a 172.31.255.255 | 172.16.0.0/12 | 1.048.576 |
| 192.168.0.0 a 192.168.255.255 | 192.168.0.0/16 | 65.536 |

Otros rangos especiales: `169.254.0.0/16` es de enlace local, se asigna automáticamente cuando falla DHCP (APIPA, RFC 3927). `100.64.0.0/10` es espacio de direcciones compartido para NAT de operador. `224.0.0.0/4` es multicast. `0.0.0.0` significa "este host" o "cualquiera", y `255.255.255.255` es el broadcast limitado.

### El método de subnetting

Para cualquier longitud de prefijo `n`:

- **Bits de host** = 32 menos n.
- **Direcciones por subred** = 2^(bits de host).
- **Hosts utilizables** = 2^(bits de host) menos 2 (la dirección de red y la de broadcast están reservadas).
- **Tamaño de bloque** (incremento) = 256 menos el octeto significativo de la máscara.

| Prefijo | Máscara | Tamaño de bloque | Hosts utilizables |
|---|---|---|---|
| /24 | 255.255.255.0 | 256 | 254 |
| /25 | 255.255.255.128 | 128 | 126 |
| /26 | 255.255.255.192 | 64 | 62 |
| /27 | 255.255.255.224 | 32 | 30 |
| /28 | 255.255.255.240 | 16 | 14 |
| /29 | 255.255.255.248 | 8 | 6 |
| /30 | 255.255.255.252 | 4 | 2 |
| /31 | 255.255.255.254 | 2 | 2 (punto a punto, RFC 3021) |

Para encontrar la red, el broadcast y el rango de un host como `192.168.10.77/26`: el tamaño de bloque es 64, así que las subredes empiezan en 0, 64, 128 y 192. El 77 cae en el bloque que empieza en 64. La dirección de red es `192.168.10.64`, el broadcast es `192.168.10.127` (el bloque siguiente menos 1), y el rango utilizable va de `.65` a `.126`.

```oca-lab
{
  "id": "netp-l-1-7-subnet-26",
  "type": "subnet",
  "title": "Calcular una subred IPv4 /26 de sucursal",
  "prompt": "Obtenga máscara de subred, dirección de red, broadcast y hosts utilizables para el bloque indicado.",
  "trademark": "Laboratorio simulado en navegador alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "cidr": "192.168.10.64/26",
  "questions": [
    {
      "field": "mask",
      "label": "Máscara de subred (decimal con puntos)",
      "answer": "255.255.255.192",
      "explain": "26 bits de red ocupan 2 bits en el último octeto: 128 + 64 = 192."
    },
    {
      "field": "network",
      "label": "Dirección de red",
      "answer": "192.168.10.64",
      "explain": "Tamaño de bloque 64, por lo que .64 inicia la segunda /26."
    },
    {
      "field": "broadcast",
      "label": "Dirección de broadcast",
      "answer": "192.168.10.127",
      "explain": "La siguiente subred inicia en .128, así que broadcast es .127."
    },
    {
      "field": "hosts",
      "label": "Direcciones de host utilizables",
      "answer": "62",
      "explain": "64 direcciones menos red (.64) y broadcast (.127) dan 62."
    }
  ]
}
```

## Verificar los ID de red, las direcciones de broadcast y los rangos de hosts

Ordene los requisitos de mayor a menor y asigne a cada uno el bloque más pequeño que quepa (máscara de subred de longitud variable, VLSM).

| Red | Hosts necesarios | Prefijo | Bloque | Subred |
|---|---|---|---|---|
| Personal | 50 | /26 (62 utilizables) | 64 | 192.168.10.0/26 |
| Servidores | 25 | /27 (30 utilizables) | 32 | 192.168.10.64/27 |
| Invitados | 12 | /28 (14 utilizables) | 16 | 192.168.10.96/28 |
| Gestión | 6 | /29 (6 utilizables) | 8 | 192.168.10.112/29 |

Verifique que no haya solapamientos: Personal abarca de .0 a .63, servidores de .64 a .95, invitados de .96 a .111 y gestión de .112 a .119. El espacio restante, de `192.168.10.120` a `.255`, queda libre para crecer. Tenga en cuenta que la red de gestión necesita exactamente 6 hosts además de una dirección para la puerta de enlace, así que 6 hosts utilizables no bastan al contarla. Un ingeniero cuidadoso elegiría /28, que ofrece 14 direcciones utilizables.

Ahora compruebe el resultado en un host. En Windows:

```
C:\> ipconfig
Ethernet adapter Ethernet:
   IPv4 Address. . . . . . . . . . . : 192.168.10.37
   Subnet Mask . . . . . . . . . . . : 255.255.255.192
   Default Gateway . . . . . . . . . : 192.168.10.1
```

`192.168.10.37`, con máscara `.192`, está en el bloque que empieza en 0, por lo que la red es `192.168.10.0` y la puerta de enlace `.1` pertenece a la misma subred. Si la puerta de enlace fuera `192.168.10.65`, el host no podría alcanzarla directamente.

En Linux, la misma información aparece con:

```
$ ip -br addr
eth0   UP   192.168.10.37/26
$ ip route
default via 192.168.10.1 dev eth0
192.168.10.0/26 dev eth0 proto kernel scope link src 192.168.10.37
```

Una fórmula rápida para el número de subredes: si toma prestados `b` bits de la parte de host, obtiene 2^b subredes. Dividir un `/24` en `/26` toma prestados 2 bits, así que hay 4 subredes de 64 direcciones.

### ¿Misma subred o no?

| Host A | Host B | Máscara | ¿Misma subred? |
|---|---|---|---|
| 10.1.1.30 | 10.1.1.40 | /27 | No (30 está en .0 a .31, 40 está en .32 a .63) |
| 172.16.5.10 | 172.16.6.10 | /23 | No (172.16.4.0 a 172.16.5.255 es un único /23, así que 6.10 queda fuera) |
| 192.168.1.200 | 192.168.1.250 | /26 | Sí (ambos en .192 a .255) |

Fíjese en la segunda fila: con /23 los bloques son 4.0 a 5.255 y 6.0 a 7.255, así que 5.10 y 6.10 están en subredes distintas aunque parezcan cercanas. Calcule siempre el bloque, nunca lo suponga.

Verifique tamaño de bloque y límites de máscara antes de crear ámbitos DHCP para evitar solapamientos.

:::predict ¿Cuántas direcciones IPv4 utilizables caben en una subred /26?
Una /26 deja 6 bits de host (64 direcciones totales). Restando red y broadcast quedan 62 hosts utilizables.
:::

:::warning Evitar asignar la dirección de red o broadcast a una interfaz de servidor
- **Olvidar restar dos.** La dirección de red y la de broadcast no se pueden asignar a hosts (salvo en /31 punto a punto).
- **Subredes solapadas.** Asigne primero las más grandes y compruebe que cada bloque empieza en un múltiplo de su tamaño.
- **Usar una puerta de enlace equivocada.** La puerta de enlace debe estar dentro de la subred del host.
- **Dimensionar solo para hoy.** Planifica entre un 25 y un 50 por ciento de crecimiento.
- **Confundir direcciones privadas y APIPA.** Una dirección `169.254.x.x` significa que DHCP falló, no que la red sea privada por diseño.
- **Leer mal las máscaras.** `255.255.255.224` es /27, no /28. Memorice la tabla o cuente los bits.
:::

:::exam-lens Realizar cálculos CIDR y de hosts sin errores
- Determine la red, el broadcast, la primera y la última dirección utilizable a partir de una IP y una máscara.
- Elija una máscara de subred para un número dado de hosts o subredes.
- Reconoce direcciones RFC 1918, APIPA, loopback y multicast.
- Decida si dos hosts están en la misma subred.
- Convierte entre máscaras en notación decimal con puntos y notación CIDR.

Puntos clave:

- Una dirección IPv4 tiene 32 bits, divididos por la máscara en parte de red y parte de host.
- Los hosts utilizables son 2^(bits de host) menos 2, y el tamaño de bloque es 256 menos el octeto significativo de la máscara.
- La RFC 1918 define 10/8, 172.16/12 y 192.168/16 como espacio privado.
- VLSM asigna a cada red el bloque más pequeño que quepa, empezando por las más grandes.
- `169.254.0.0/16` indica que DHCP ha fallado, y 127.0.0.0/8 es loopback.
:::
