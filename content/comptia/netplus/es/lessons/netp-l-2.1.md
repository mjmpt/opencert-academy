---
id: netp-l-2.1
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-2.1]
lang: es
title: "Tecnologías de enrutamiento: estático, dinámico y tipos de protocolo"
summary: "Cómo los routers construyen y usan la tabla de enrutamiento, y en qué se diferencian las rutas estáticas, RIP, OSPF, EIGRP y BGP."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc2328
    title: "RFC 2328, OSPF Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["link-state"]
  - url: https://www.rfc-editor.org/rfc/rfc4271
    title: "RFC 4271, A Border Gateway Protocol 4 (IETF)"
    checked: 2026-11-23
    expect: ["autonomous system"]
  - url: https://www.rfc-editor.org/rfc/rfc2453
    title: "RFC 2453, RIP Version 2 (IETF)"
    checked: 2026-11-23
    expect: ["distance vector"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fallo de ruta estática por defecto detiene el tráfico del ISP de respaldo
Una empresa tiene una sede central y tres sucursales. El router de cada sucursal tiene una ruta predeterminada hacia la sede central, y el router de la sede central tiene una ruta estática hacia cada LAN de sucursal. Ahora el negocio añade una cuarta sucursal y un segundo enlace WAN. Una vez activo el nuevo enlace, el tráfico hacia la sucursal 2 pasa por la sucursal 3, y un usuario se queja de que el acceso a los archivos es lento. Las rutas estáticas ya no pueden seguir el ritmo de la topología. El ingeniero tiene que elegir entre añadir más rutas estáticas o usar un protocolo de enrutamiento dinámico, y después escoger el adecuado.
:::

## Comparar enrutamiento estático, vector distancia, estado de enlace y vector ruta

### Cómo decide un router

Un router reenvía cada paquete buscando el destino en su **tabla de enrutamiento**. La tabla se construye a partir de tres fuentes: redes conectadas directamente, rutas estáticas y rutas aprendidas dinámicamente. Para cada destino, el router elige la **coincidencia de prefijo más largo** (la ruta más específica). Si ninguna coincide, usa la **ruta predeterminada** `0.0.0.0/0`, o descarta el paquete y envía un ICMP de "destino inalcanzable".

Una entrada de la tabla de enrutamiento contiene el prefijo, el siguiente salto (o la interfaz de salida), la métrica y el origen (distancia administrativa).

### Enrutamiento estático

Un administrador introduce cada ruta a mano.

- **Ventajas**: sencillo, predecible, sin sobrecarga de protocolo, seguro.
- **Inconvenientes**: no se adapta a los fallos, cuesta mantenerlo a medida que crece y es propenso a errores.
- **Uso**: redes terminales con una sola salida, una ruta predeterminada hacia el proveedor de Internet, una ruta de respaldo (**ruta estática flotante**) con una distancia administrativa mayor que solo aparece cuando desaparece la principal.

### Enrutamiento dinámico

Los routers intercambian información y calculan las rutas automáticamente. Los protocolos se diferencian en cómo aprenden y en lo que miden.

| Protocolo | Tipo | Ámbito | Métrica | Notas |
|---|---|---|---|---|
| RIP v2 | Vector de distancia | IGP | Número de saltos (máximo 15) | Convergencia lenta, redes pequeñas, UDP 520 |
| OSPF | Estado de enlace | IGP | Coste (basado en el ancho de banda) | Estándar abierto, áreas, convergencia rápida, protocolo IP 89 |
| EIGRP | Vector de distancia avanzado | IGP | Compuesta de ancho de banda y retardo | Originalmente de Cisco, hoy documentado |
| IS-IS | Estado de enlace | IGP | Métrica | Usado en grandes redes de proveedores |
| BGP | Vector de ruta | EGP | Atributos de ruta y política | Enrutamiento de Internet entre sistemas autónomos, TCP 179 |

- Un **protocolo de pasarela interior (IGP)** funciona dentro del sistema autónomo de una organización. Un **protocolo de pasarela exterior (EGP)**, que en la práctica es BGP, conecta sistemas autónomos.
- Los protocolos de **vector de distancia** aprenden las rutas de las tablas de sus vecinos y solo conocen la distancia y la dirección. Los de **estado de enlace** (OSPF) inundan la topología para que cada router construya un mapa completo y ejecuten el algoritmo de la ruta más corta primero (RFC 2328). El **vector de ruta** (BGP, RFC 4271) transporta la lista de sistemas autónomos por los que ha pasado una ruta, lo que evita bucles y permite aplicar políticas.
- La **convergencia** es el tiempo que tardan todos los routers en ponerse de acuerdo tras un cambio. El estado de enlace y BGP bien ajustado convergen más rápido que el RIP clásico.

### Distancia administrativa

Cuando dos protocolos ofrecen una ruta al mismo prefijo, gana la distancia administrativa (AD) más baja. Estos son valores por defecto habituales en plataformas comunes:

| Origen | AD |
|---|---|
| Conectada | 0 |
| Estática | 1 |
| eBGP | 20 |
| EIGRP | 90 |
| OSPF | 110 |
| IS-IS | 115 |
| RIP | 120 |
| iBGP | 200 |

Los valores varían según el fabricante, pero el orden es lo que espera el examen.

### Métrica frente a distancia

La AD elige entre **orígenes**. La métrica elige entre **caminos** dentro de un mismo protocolo. Si hay empate en la métrica, los routers pueden repartir la carga entre rutas de **multicamino de igual coste (ECMP)**.

### Lo esencial de OSPF

Los routers OSPF establecen relaciones de vecindad en un enlace mediante paquetes Hello (multicast `224.0.0.5`) y después intercambian anuncios de estado de enlace. Las redes grandes se dividen en **áreas** alrededor de un **área troncal 0**. En los segmentos de acceso múltiple se elige un router designado y uno de respaldo para reducir la inundación.

### Lo esencial de BGP

BGP establece sesiones sobre el puerto TCP 179. **eBGP** conecta sistemas autónomos distintos e **iBGP** funciona dentro de uno. La política usa atributos como la longitud de la ruta AS o la preferencia local. Las pequeñas empresas usan BGP sobre todo para conectarse a dos proveedores (multihoming) o a un proveedor de nube.

```oca-walkthrough
{
  "id": "netp-l-2-1-route-selection",
  "mode": "flow",
  "platform": "Motor de reenvío IPv4",
  "title": "Cómo selecciona un router la ruta ganadora",
  "caption": "La especificidad del prefijo siempre supera la distancia administrativa, que supera la métrica.",
  "trademark": "Diagrama ilustrativo alineado con los temas del examen CompTIA Network+ (N10-009). CompTIA y Network+ son marcas registradas de CompTIA, Inc. OpenCert Academy no está afiliada a CompTIA.",
  "nodes": [
    {
      "id": "lpm",
      "label": "1. Prefijo más largo",
      "sub": "/24 gana a /16"
    },
    {
      "id": "ad",
      "label": "2. Distancia admin (AD)",
      "sub": "Menor valor gana"
    },
    {
      "id": "metric",
      "label": "3. Métrica de protocolo",
      "sub": "Costo / saltos"
    },
    {
      "id": "fwd",
      "label": "4. Reenviar paquete",
      "sub": "Siguiente salto"
    }
  ],
  "steps": [
    {
      "label": "1. Comparar longitud de prefijo",
      "note": "Una ruta /24 siempre gana a una /16 para destinos coincidentes.",
      "activeNodes": [
        "lpm"
      ]
    },
    {
      "label": "2. Desempatar por AD",
      "note": "Con igual prefijo, Static (AD 1) gana a OSPF (AD 110) y RIP (AD 120).",
      "activeNodes": [
        "ad"
      ]
    },
    {
      "label": "3. Desempatar por métrica",
      "note": "Dentro del mismo protocolo gana la métrica más baja.",
      "activeNodes": [
        "metric"
      ]
    },
    {
      "label": "4. Instalar y reenviar",
      "note": "La ruta ganadora pasa a la tabla FIB y reenvía paquetes.",
      "activeNodes": [
        "fwd"
      ]
    }
  ]
}
```

## Seguir la selección de rutas con coincidencia de prefijo más largo y AD

Para la empresa, el ingeniero revisa la tabla de enrutamiento antes de decidir:

```
R-HQ# show ip route
S    10.2.0.0/24 [1/0] via 192.0.2.2
S    10.3.0.0/24 [1/0] via 192.0.2.6
C    10.1.0.0/24 is directly connected, GigabitEthernet0/1
S*   0.0.0.0/0 [1/0] via 198.51.100.1
```

Con un enlace nuevo, el ingeniero tendría que añadir varias rutas estáticas más en cada router, además de planificar cómo quitarlas si falla un enlace. En su lugar, habilita OSPF en los cinco routers:

```
router ospf 1
 router-id 1.1.1.1
 network 10.1.0.0 0.0.0.255 area 0
 network 192.0.2.0 0.0.0.255 area 0
 passive-interface GigabitEthernet0/1
```

`passive-interface` detiene los mensajes Hello en la LAN de usuarios y sigue anunciando la red. Tras la convergencia, la tabla muestra las rutas aprendidas:

```
O    10.2.0.0/24 [110/20] via 192.0.2.2, 00:02:14, GigabitEthernet0/0
O    10.3.0.0/24 [110/30] via 192.0.2.6, 00:02:14, GigabitEthernet0/2
```

`O` identifica las rutas OSPF, `110` es la distancia administrativa y `20` el coste. El ingeniero corrige la ruta lenta configurando el coste de la interfaz para que el enlace directo tenga un coste total menor. En los hosts y servidores Linux se verifica la misma lógica:

```
$ ip route
default via 10.1.0.1 dev eth0
10.1.0.0/24 dev eth0 proto kernel scope link src 10.1.0.25
$ ip route get 10.3.0.15
10.3.0.15 via 10.1.0.1 dev eth0 src 10.1.0.25
```

Para una ruta predeterminada de respaldo hacia un ISP secundario, el ingeniero añade una ruta estática flotante con AD 250:

```
ip route 0.0.0.0 0.0.0.0 203.0.113.1 250
```

Permanece fuera de la tabla mientras exista la ruta principal (AD 1 o aprendida por BGP), y toma el relevo automáticamente si esa ruta desaparece.

### Elegir un método de enrutamiento

| Situación | Elección |
|---|---|
| Una sola salida, sede terminal | Ruta predeterminada estática |
| Camino de respaldo para una ruta estática | Ruta estática flotante |
| Varias sedes, fabricantes mezclados | OSPF |
| Muy pequeña, heredada | RIP v2 |
| Conectar con proveedores o la nube, aplicar política | BGP |

Cuando un vecino OSPF no llega a FULL, revise IDs de área, claves y temporizadores hello/dead.

:::predict Un router aprende `10.10.0.0/16` por OSPF y `10.10.4.0/24` por RIP. ¿Qué ruta gana para `10.10.4.55`?
Gana la ruta `/24` de RIP porque la coincidencia de prefijo más largo siempre prevalece sobre la distancia administrativa.
:::

:::warning Evitar revisar la distancia administrativa antes que la longitud del prefijo
- **Olvidar la ruta de retorno.** Los paquetes llegan al destino, pero las respuestas no tienen por dónde volver.
- **Confundir AD y métrica.** La AD ordena los orígenes; la métrica ordena los caminos.
- **Rutas estáticas que apuntan al siguiente salto equivocado.** El siguiente salto debe ser alcanzable en una red conectada directamente.
- **Prefijos solapados o sin resumir.** La coincidencia de prefijo más largo elige la ruta más específica, lo que puede atraer tráfico de forma inesperada.
- **Ejecutar protocolos de enrutamiento en puertos de usuarios.** Usa interfaces pasivas y autenticación para evitar vecinos no autorizados.
- **Suponer que RIP escala.** El límite de 15 saltos restringe el diámetro de la red.
:::

:::exam-lens Distinguir familias de protocolos dinámicos, métricas y reglas de selección
- Explique la coincidencia de prefijo más largo, la ruta predeterminada y los orígenes de la tabla de enrutamiento.
- Compare el enrutamiento estático y el dinámico, y nombre un uso para las rutas estáticas flotantes.
- Clasifique RIP, OSPF, EIGRP y BGP como vector de distancia, estado de enlace o vector de ruta, y como IGP o EGP.
- Use la distancia administrativa y la métrica para predecir la ruta que se instala.
- Identifique áreas de OSPF y sistemas autónomos de BGP en un escenario.

Puntos clave:

- Los routers reenvían por coincidencia de prefijo más largo y recurren a la ruta predeterminada.
- Las rutas estáticas son sencillas pero no se adaptan; los protocolos dinámicos se adaptan, pero necesitan diseño.
- OSPF es un IGP de estado de enlace que usa el coste; BGP es un EGP de vector de ruta entre sistemas autónomos.
- La distancia administrativa elige el protocolo y la métrica elige el camino.
- Una ruta estática flotante es un respaldo con una distancia mayor.
:::
