---
id: netp-l-1.5
exam: netplus
exam_version: "V9 (N10-009), launched 2024-06-20"
objective_ids: [netp-1.5]
lang: es
title: "Medios de transmisión: cobre, fibra e inalámbrico"
summary: "Categorías de par trenzado, coaxial, fibra monomodo y multimodo, velocidades, distancias y cuándo elegir cada medio."
origin: ai-draft
sources:
  - url: https://www.ieee802.org/3/
    title: "IEEE 802.3 Ethernet Working Group (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://standards.ieee.org/ieee/802.3/10422/
    title: "IEEE 802.3 Standard for Ethernet (IEEE)"
    checked: 2026-11-23
    expect: ["ethernet"]
  - url: https://www.rfc-editor.org/rfc/rfc826
    title: "RFC 826, Ethernet Address Resolution Protocol (IETF)"
    checked: 2026-11-23
    expect: ["ethernet"]
review:
  expert: { by: "", date: "" }
  second: { by: "", date: "" }
status: draft
---

:::brief Cortes de Wi-Fi en almacén causados por EMI cerca de motores
Una empresa está cableando una nueva planta. El contratista de instalaciones ha presupuestado cable de categoría 5e porque es barato. El técnico de red sabe que el edificio alojará puntos de acceso Wi-Fi 6, enlaces ascendentes de 10 Gbps hacia la sala de servidores y cámaras que necesitan alimentación por el propio cable. Una segunda incidencia del centro de datos informa de que un enlace de 10 Gbps entre dos edificios funciona con un latiguillo corto, pero falla a largo plazo. Los dos casos se reducen a elegir el medio adecuado para la distancia, la velocidad y el entorno.
:::

## Comparar cobre par trenzado, fibra monomodo y fibra multimodo

### Cobre de par trenzado

El par trenzado es el cable estándar para equipos de sobremesa, teléfonos y puntos de acceso. Los pares de hilos de cobre se trenzan entre sí para que la interferencia de un hilo se cancele en su pareja. Trenzados más apretados dan mejor rendimiento. Ethernet sobre par trenzado usa conectores 8P8C (llamados habitualmente RJ45) y una longitud máxima de canal de **100 metros** (328 pies), formada por hasta 90 m de cable horizontal permanente más los latiguillos.

| Categoría | Uso típico en Ethernet | Ancho de banda | Notas |
|---|---|---|---|
| Cat 5 | 100 Mbps | 100 MHz | Obsoleto |
| Cat 5e | 1 Gbps (1000BASE-T) | 100 MHz | Mínimo para nuevas instalaciones gigabit |
| Cat 6 | 1 Gbps, 10 Gbps hasta unos 55 m | 250 MHz | Común en nuevas instalaciones |
| Cat 6a | 10 Gbps (10GBASE-T) hasta 100 m | 500 MHz | Más grueso, normalmente apantallado |
| Cat 7 y 8 | 25/40 Gbps en tramos cortos (Cat 8, hasta 30 m) | De 600 MHz a 2 GHz | Conmutador superior de rack en centros de datos |

- **UTP** (sin apantallar) es el más barato y el más flexible. Los cables **STP/FTP/S/FTP** (apantallados) añaden lámina o trenza para resistir la interferencia electromagnética (EMI) y la diafonía, y necesitan una puesta a tierra adecuada.
- El cable de **núcleo sólido** sirve para tramos permanentes tras las paredes. El **cableado flexible** (de hilos finos) es más maleable y se usa para los latiguillos.
- Las cubiertas con clasificación **plenum** (CMP) desprenden menos humo tóxico y son obligatorias en espacios de climatización. Las **PVC** (CMR, de montante) se usan en el resto de lugares.

### Cable coaxial

El coaxial tiene un conductor central, aislante, una pantalla trenzada y una cubierta. Lleva la televisión por cable y el servicio de módem de cable hasta el hogar, normalmente con conectores de tipo **F**. El RG-6 es el tipo residencial habitual, y el RG-59 se usa en tramos cortos de baja frecuencia. El coaxial resiste bien la interferencia, pero no se usa para el cableado LAN nuevo.

### Cable de fibra óptica

La fibra transporta pulsos de luz por un núcleo de vidrio, así que es inmune a la EMI, no pierde señal por fugas y admite distancias largas y velocidades muy altas.

| Tipo | Tamaño del núcleo | Fuente de luz | Alcance típico | Uso |
|---|---|---|---|---|
| Multimodo (MMF) OM3 / OM4 | 50 micras | Láser VCSEL (850 nm) | 10 Gbps hasta unos 300 a 400 m | Dentro de un edificio o campus |
| Monomodo (SMF) OS2 | 9 micras | Láser (1310 o 1550 nm) | De 10 km a 80 km y más | Entre edificios, redes metropolitanas, WAN |

El multimodo tiene un núcleo más ancho, así que la luz sigue varios caminos y se dispersa (dispersión modal), lo que limita la distancia. El monomodo permite un solo camino, así que las señales viajan mucho más lejos con menos pérdida. El color de la cubierta a menudo indica el tipo: naranja o aqua para multimodo, amarillo para monomodo, aunque el examen espera que lea las etiquetas y no confíe solo en el color.

### Inalámbrico como medio

Wi-Fi, la red móvil y los enlaces de radio punto a punto comparten un medio abierto a la interferencia. Son adecuados para la movilidad y para lugares difíciles de cablear. Ofrecen un rendimiento más bajo y variable, y necesitan más seguridad que los enlaces cableados.

### Conexión directa y otro cableado

- El **cobre de conexión directa (DAC)** es un cable twinax corto con transceptores integrados en cada extremo. Se usa entre un conmutador y un servidor del mismo rack, hasta unos 7 m aproximadamente en los tipos pasivos.
- Los **cables ópticos activos (AOC)** llevan ópticas unidas a un cable de fibra fijo para tramos de decenas de metros.
- Los cables **serie y de consola** usan RJ45 a DB9 o USB para la gestión fuera de banda.

### Fibra bidireccional y dúplex

Los enlaces de fibra estándar usan dos hilos, uno para transmitir y otro para recibir (dúplex). Los transceptores **bidireccionales (BiDi)** envían y reciben en longitudes de onda distintas sobre un solo hilo, con lo que se reduce a la mitad el número de fibras.

## Seleccionar medios según distancia, ancho de banda e interferencias

Para la nueva planta el técnico elige:

1. **Cableado horizontal:** Cat 6a hasta cada mesa, cada toma de pared y cada ubicación de punto de acceso. Admite 10GBASE-T y los enlaces ascendentes multigigabit de Wi-Fi 6 (2.5 y 5 Gbps), y alimenta PoE de forma fiable dentro de los 100 m.
2. **Montante hasta la sala de servidores:** fibra multimodo OM4 para 40 m. Un módulo SFP+ de corto alcance de 10 Gbps es barato.
3. **Entre edificios:** OS2 monomodo, porque el tramo de 600 m supera los límites del multimodo para 10 Gbps.

Para el enlace del edificio que falla, el técnico lee los datos del transceptor en el conmutador:

```
Switch# show interfaces transceiver detail
Gi1/0/49   Temperature: 38.1 C
           Tx Power: -2.1 dBm   Rx Power: -14.8 dBm
           Type: 10GBASE-SR  (850 nm, multimode)
```

El transceptor es un módulo SR para multimodo a 850 nm, pero el cable entre edificios es monomodo y mide 600 m. La luz recibida es muy débil (-14.8 dBm), muy por debajo de la sensibilidad del módulo. Usar ópticas 10GBASE-LR compatibles (1310 nm, monomodo) sobre el cable monomodo lo soluciona. Un latiguillo corto funcionaba solo porque la pérdida en unos pocos metros es mínima.

Las reglas prácticas para el examen:

| Requisito | Medio |
|---|---|
| Sobremesa, teléfono, punto de acceso, hasta 100 m, PoE | Par trenzado, Cat 5e o superior (Cat 6a para 10G) |
| Entorno ruidoso (motores, luces) | Par trenzado apantallado o fibra |
| Entre edificios, larga distancia | Fibra monomodo |
| Dentro del rack, corta, 10/25/40G económica | DAC |
| Dentro de un edificio a 10G o más, de 100 a 400 m | Fibra multimodo |
| Televisión por cable o conexión coaxial del proveedor de Internet | Coaxial |

Puede confirmar desde un host lo que negoció un enlace:

```
PS C:\> Get-NetAdapter | Format-Table Name, LinkSpeed, FullDuplex
Name        LinkSpeed  FullDuplex
Ethernet    1 Gbps     True
```

Un enlace de 1 Gbps en un tramo Cat 6a que debería dar 10 Gbps apunta a un cable dañado, una mala terminación o un puerto del conmutador limitado a 1 Gbps.

Confirme requisitos ignífugos (plenum) antes de pasar cable por falsos techos de ventilación y archive certificaciones.

:::predict ¿Qué tipo de fibra soporta enlaces de campus de varios kilómetros con óptica láser?
La fibra monomodo (SMF) usa un núcleo estrecho y láser para alcanzar distancias mucho mayores.
:::

:::warning Evitar tender cableado de cobre estándar junto a líneas de alta tensión
- **Superar los 100 m en par trenzado.** La atenuación y el retardo hacen que los enlaces se caigan o negocien a menor velocidad.
- **Mezclar tipos de fibra.** El monomodo y el multimodo no son compatibles entre sí, y tampoco las longitudes de onda distintas.
- **Transceptores incompatibles.** SR necesita multimodo, LR necesita monomodo, y los dos extremos de un enlace deben ser del mismo tipo.
- **Tender el cable junto a líneas eléctricas.** La interferencia provoca errores CRC. Cruce los cables de potencia en ángulo recto o use apantallamiento.
- **Usar cable sin clasificación plenum en un espacio plenum.** Incumple el código de incendios.
- **Doblar la fibra en exceso.** Superar el radio mínimo de curvatura provoca pérdidas. Manipúlela con cuidado.
:::

:::exam-lens Ajustar categorías de cable, distancias y bandas inalámbricas al sitio
- Asocie un requisito (distancia, velocidad, EMI, tipo de edificio) con un medio de cobre o de fibra.
- Conozca el límite de 100 m y las velocidades de cada categoría.
- Distingue monomodo de multimodo por el núcleo, la fuente y la distancia.
- Sabe cuándo son adecuados el plenum, el apantallamiento o la conexión directa.
- Reconoce un par compatible de transceptor y fibra.

Puntos clave:

- El par trenzado cubre los últimos 100 m, con Cat 6a para 10 Gbps y PoE.
- El coaxial lleva el servicio del proveedor de cable y es raro en diseños LAN nuevos.
- La fibra multimodo sirve para tramos cortos dentro de edificios, y la monomodo para los largos.
- El apantallamiento, la fibra y las cubiertas plenum responden a necesidades de interferencia y de código de incendios.
- Los dos extremos de un enlace de fibra necesitan ópticas y tipo de fibra compatibles.
:::
