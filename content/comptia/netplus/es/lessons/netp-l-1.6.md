---
id: netp-l-1.6
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.6]
lang: es
title: "Topologías, arquitecturas y tipos de red"
summary: "Topologías físicas y lógicas, diseños de tres capas y spine-leaf, flujos de tráfico y los tipos de red comunes desde PAN hasta WAN."
origin: ai-draft
sources:
  - url: https://www.rfc-editor.org/rfc/rfc7348
    title: "RFC 7348, VXLAN (IETF)"
    checked: 2026-11-23
    expect: ["virtual extensible"]
  - url: https://www.ieee802.org/1/pages/802.1w.html
    title: "IEEE 802.1w Rapid Spanning Tree (IEEE)"
    checked: 2026-11-23
    expect: ["spanning"]
  - url: https://csrc.nist.gov/glossary/term/software_defined_networking
    title: "Software-defined networking (NIST CSRC glossary)"
    checked: 2026-11-23
    expect: ["software"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Fallo del switch núcleo aísla tres edificios en una estrella heredada
Una empresa ha crecido más allá de su único conmutador de armario. Ahora tiene tres plantas, un centro de datos con 40 servidores y dos sedes remotas. El director de sistemas pide un diseño que sobreviva al fallo de cualquier conmutador, que añada capacidad sin rediseñar y que mantenga rápido el tráfico entre servidores (este-oeste). El ingeniero sopesa un diseño de campus jerárquico para los usuarios frente a una red spine-leaf para los servidores, y necesita explicar la disposición física y lógica en términos que la junta directiva pueda seguir.
:::

## Comparar topologías estrella, malla, anillo, bus, spine-leaf y WAN

### Topología física frente a lógica

La **topología física** es cómo están cableados los dispositivos. La **topología lógica** es cómo fluyen los datos. Una red cableada en estrella con un concentrador (hub) es físicamente una estrella pero lógicamente un bus, porque cada trama llega a todos los puertos. La Ethernet conmutada moderna es una estrella tanto física como lógica.

| Topología | Descripción | Fortaleza | Debilidad |
|---|---|---|---|
| Estrella | Cada dispositivo se conecta a un conmutador central | Fácil de gestionar, un fallo afecta a un solo dispositivo | El centro es un punto único de fallo |
| Bus | Un cable compartido | Barata, obsoleta | Una rotura detiene todo, colisiones |
| Anillo | Cada dispositivo se conecta a dos vecinos | Acceso predecible (token ring, FDDI, SONET) | Una rotura puede aislar nodos salvo que sea anillo doble |
| Malla (completa) | Cada nodo se conecta con todos los demás | Muy redundante | El coste y el número de cables crecen como n(n-1)/2 |
| Malla parcial | Algunos enlaces redundantes | Equilibrio entre coste y resiliencia | Requiere más planificación |
| Estrella jerárquica (hub and spoke) | Las sucursales se conectan a un sitio central | WAN sencilla, control central | El tráfico de las sucursales pasa por el centro, que es un cuello de botella |
| Punto a punto | Dos dispositivos directamente | Sencilla | No escala |

Una malla completa de 5 sedes necesita 5 x 4 / 2 = 10 enlaces, y 10 sedes necesitan 45.

### Diseño jerárquico de tres capas

Las redes de campus usan tradicionalmente tres capas.

- **Acceso**: conecta los dispositivos finales, proporciona PoE, VLAN y seguridad de puerto.
- **Distribución**: agrega los conmutadores de acceso, aplica políticas, enruta entre VLAN y se conecta al núcleo.
- **Núcleo**: columna vertebral de alta velocidad sin políticas, rápida y redundante.

Un **núcleo colapsado** (de dos capas) fusiona distribución y núcleo en sedes pequeñas y medianas, algo habitual. Cada conmutador de acceso se conecta a dos conmutadores de distribución para eliminar puntos únicos de fallo.

### Arquitectura spine-leaf

Los centros de datos prefieren una red de dos capas. Cada conmutador **leaf** se conecta con todos los conmutadores **spine**, y los servidores se conectan a los leaf.

```
        [Spine1]   [Spine2]
        /  |   \  /   |   \
   [Leaf1] [Leaf2] [Leaf3] [Leaf4]
     servers  servers servers servers
```

Cualquier servidor llega a cualquier otro con el mismo número de saltos (leaf, spine, leaf). Escala añadiendo spines para ancho de banda y leaves para puertos, y usa enrutamiento ECMP (multicamino de igual coste) por todos los spines. Las superposiciones como VXLAN (RFC 7348) estiran los segmentos de capa 2 sobre esta infraestructura enrutada.

### Flujos de tráfico

- El tráfico **norte-sur** va entre los clientes y el centro de datos o Internet (entra y sale de la sede).
- El tráfico **este-oeste** va entre servidores dentro del centro de datos. La virtualización y los microservicios lo aumentaron mucho, por eso spine-leaf (de longitud de camino igual) sustituyó a la estructura de tres capas en los centros de datos.

### Tipos de red según la escala

| Tipo | Alcance | Ejemplo |
|---|---|---|
| PAN | Los dispositivos de una persona | Auriculares Bluetooth |
| LAN | Un edificio o campus | Ethernet y Wi-Fi de oficina |
| WLAN | LAN inalámbrica | Wi-Fi de oficina |
| CAN | Campus | Edificios universitarios |
| MAN | Una ciudad | Anillo de fibra municipal |
| WAN | Entre ciudades y países | MPLS, VPN por Internet, SD-WAN |
| SAN | Red de almacenamiento | Fibre Channel o iSCSI |
| SDWAN | Superposición WAN controlada por software | Conexiones de sucursales por banda ancha y MPLS |

Otras categorías que debe reconocer: **SD-WAN** elige rutas por aplicación sobre varios enlaces, **SASE** combina SD-WAN con seguridad en la nube, y **MPLS** es un servicio de proveedor que reenvía por etiquetas con rutas garantizadas. Una **superposición VPN** funciona sobre Internet. La **interconexión de centros de datos (DCI)** une centros de datos.

### Redundancia y bucles

Los enlaces redundantes en una red de capa 2 crean bucles. Spanning Tree (IEEE 802.1D, y su versión rápida 802.1w) bloquea algunos puertos para dejar un árbol sin bucles y los desbloquea si falla un enlace. Los diseños enrutados evitan los bucles con el protocolo de enrutamiento y el TTL.

## Elegir arquitecturas que eliminen puntos únicos de fallo

Para el requisito del director de sistemas, el ingeniero elige:

1. **Campus (usuarios):** cada planta tiene dos conmutadores de acceso en pila. Cada pila tiene un enlace ascendente hacia cada uno de dos conmutadores de distribución (núcleo colapsado). La capa 3 está en el par de distribución con un protocolo de redundancia de primer salto.
2. **Centro de datos (servidores):** dos spines y cuatro leaves. Cada leaf tiene dos enlaces ascendentes (uno por spine) de 40 Gbps. Los servidores se conectan a dos leaves con agregación de enlaces.
3. **Sedes remotas:** SD-WAN en estrella hacia la sede central, con dos enlaces de Internet por sede y una ruta hacia la nube.

El estado de spanning tree muestra qué enlace ascendente está inactivo en un conmutador de acceso del campus:

```
Switch# show spanning-tree vlan 10
Interface   Role  Sts   Cost  Prio.Nbr Type
Gi1/0/49    Root  FWD   4     128.49   P2p
Gi1/0/50    Altn  BLK   4     128.50   P2p
```

`Gi1/0/50` está bloqueado (puerto alternativo), así que el bucle queda evitado, pero el segundo enlace está inactivo hasta que falla el primero. En la red spine-leaf ambos enlaces ascendentes transportan tráfico a la vez, una ventaja del enrutamiento frente al puenteo.

Cálculo de capacidad para la red: con cuatro leaves que tienen cada uno dos enlaces ascendentes de 40 Gbps, cada leaf tiene 80 Gbps de subida. Si un leaf tiene 24 servidores a 10 Gbps (240 Gbps), la relación de sobresuscripción es 240:80 = 3:1. Una relación de 3:1 es aceptable para cargas de trabajo generales, mientras que las redes de almacenamiento suelen buscar 1:1.

### Elegir un diseño

| Situación | Usa |
|---|---|
| Oficina pequeña, un solo conmutador | Estrella |
| Campus con muchas plantas | Tres capas o núcleo colapsado |
| Centro de datos, mucho tráfico de servidor a servidor | Spine-leaf |
| Muchas sucursales, servicios centrales | Estrella jerárquica o SD-WAN |
| Máxima resiliencia entre pocas sedes críticas | Malla completa o parcial |

Acompañe los diagramas con rutas explícitas de respaldo, velocidades de enlace y circuitos eléctricos separados.

:::predict ¿Por qué los centros de datos modernos prefieren spine-leaf frente al árbol clásico de tres capas?
Spine-leaf mantiene la latencia este-oeste predecible (máximo dos saltos entre leaves) y escala añadiendo switches spine.
:::

:::warning Evitar ignorar el tráfico este-oeste en clústeres virtualizados
- **Confundir topología física y lógica.** Un concentrador hace que una estrella se comporte como un bus.
- **Dejar un único punto de fallo.** Un conmutador de distribución o un enlace WAN único anula la redundancia del resto.
- **Usar bucles de capa 2 sin spanning tree.** Una tormenta de broadcast puede tumbar la red en segundos.
- **Ignorar la sobresuscripción.** Demasiados puertos de acceso por enlace ascendente provocan congestión.
- **Aplicar tres capas a un centro de datos.** El tráfico de servidor a servidor que cruza el núcleo crea retardos irregulares.
- **Usar malla completa en redes grandes.** El número de enlaces crece con el cuadrado del número de nodos.
:::

:::exam-lens Relacionar topologías físicas y lógicas con resiliencia y flujo de tráfico
- Identifique topologías y su comportamiento ante fallos a partir de un diagrama o una descripción.
- Describa las funciones de acceso, distribución y núcleo, y el núcleo colapsado.
- Explique spine-leaf y por qué encaja con el tráfico este-oeste.
- Distingue LAN, WAN, MAN, PAN, SAN y WLAN, y reconoce SD-WAN y MPLS.
- Calcule el número de enlaces de una malla completa.

Puntos clave:

- Las topologías en estrella dominan las LAN cableadas, y la malla añade resiliencia a cambio de un coste mayor.
- Los diseños de tres capas sirven para campus, y spine-leaf para centros de datos.
- El tráfico este-oeste prefiere caminos de igual longitud, y el norte-sur cruza el borde.
- Spanning tree bloquea las rutas redundantes de capa 2; el enrutamiento usa todas ellas.
- Los tipos de red se nombran según su alcance, desde PAN hasta WAN.
:::
